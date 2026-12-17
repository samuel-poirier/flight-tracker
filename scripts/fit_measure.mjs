// Measure each page in a 1024x600 viewport and write a PNG.
// Vertical scrolling is allowed. The check fails on horizontal overflow,
// type under 20px, a hit target under 48px, or a bar covering a day number.

import { spawn } from "node:child_process";
import { mkdtemp, readFile, writeFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const WIDTH = 1024;
const HEIGHT = 600;
const chromeBin = process.env.CHROME || "google-chrome";
const probePath = join(dirname(fileURLToPath(import.meta.url)), "../desktop/fit_probe.js");
const probeSource = await readFile(probePath, "utf8");
const measure = `${probeSource}\nfitProbe(${WIDTH}, ${HEIGHT})`;

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function launchChrome() {
  return new Promise((resolve, reject) => {
    const proc = spawn(chromeBin, [
      "--headless=new",
      "--disable-gpu",
      "--hide-scrollbars",
      "--no-sandbox",
      "--force-device-scale-factor=1",
      `--window-size=${WIDTH},${HEIGHT}`,
      `--user-data-dir=${process.env.FIT_CHROME_DIR}`,
      "--remote-debugging-port=0",
      "about:blank",
    ], { stdio: ["ignore", "ignore", "pipe"] });
    let buf = "";
    const timer = setTimeout(() => reject(new Error("chrome did not open a debugging port")), 20000);
    proc.stderr.on("data", (chunk) => {
      buf += chunk.toString();
      const match = buf.match(/DevTools listening on ws:\/\/127\.0\.0\.1:(\d+)\//);
      if (match) {
        clearTimeout(timer);
        resolve({ proc, port: match[1] });
      }
    });
    proc.on("exit", (code) => reject(new Error(`chrome exited ${code}`)));
  });
}

function connect(url) {
  const ws = new WebSocket(url);
  let id = 0;
  const pending = new Map();
  return new Promise((resolve, reject) => {
    ws.addEventListener("open", () => {
      resolve({
        ws,
        send(method, params = {}) {
          const mine = ++id;
          ws.send(JSON.stringify({ id: mine, method, params }));
          return new Promise((done) => pending.set(mine, done));
        },
      });
    });
    ws.addEventListener("message", (ev) => {
      const msg = JSON.parse(ev.data);
      if (msg.id && pending.has(msg.id)) {
        pending.get(msg.id)(msg);
        pending.delete(msg.id);
      }
    });
    ws.addEventListener("error", () => reject(new Error("devtools socket failed")));
  });
}

async function evaluate(client) {
  const measured = await client.send("Runtime.evaluate", {
    expression: measure,
    returnByValue: true,
  });
  return measured.result.result.value;
}

async function writeShot(client, file) {
  const shot = await client.send("Page.captureScreenshot", { format: "png" });
  await writeFile(file, Buffer.from(shot.result.data, "base64"));
}

async function scrollTop(client) {
  const reply = await client.send("Runtime.evaluate", {
    expression: "fitScroller().scrollTop",
    returnByValue: true,
  });
  return reply.result.result.value || 0;
}

async function swipeUp(client) {
  const before = await scrollTop(client);
  const x = Math.round(WIDTH / 2);
  const y0 = 460;
  const y1 = 140;
  await client.send("Input.dispatchTouchEvent", {
    type: "touchStart",
    touchPoints: [{ x, y: y0, id: 1 }],
  });
  for (let step = 1; step <= 8; step++) {
    const y = Math.round(y0 + (y1 - y0) * (step / 8));
    await client.send("Input.dispatchTouchEvent", {
      type: "touchMove",
      touchPoints: [{ x, y, id: 1 }],
    });
    await sleep(20);
  }
  await client.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
  await sleep(250);
  const after = await scrollTop(client);
  return after > before + 1;
}

async function ready(send) {
  for (let i = 0; i < 80; i++) {
    const reply = await send("Runtime.evaluate", {
      expression: "document.readyState",
      returnByValue: true,
    });
    if (reply.result.result.value === "complete") return;
    await sleep(100);
  }
  throw new Error("page did not finish loading");
}

async function main() {
  const outDir = process.argv[2];
  const pages = JSON.parse(process.argv[3]);
  if (!outDir || !Array.isArray(pages)) {
    throw new Error("usage: fit_measure.mjs OUT_DIR JSON");
  }
  process.env.FIT_CHROME_DIR = await mkdtemp(join(tmpdir(), "fit-chrome-"));
  const chrome = await launchChrome();
  let failed = false;
  try {
    const list = await fetch(`http://127.0.0.1:${chrome.port}/json/list`).then((r) => r.json());
    const page = list.find((item) => item.type === "page");
    const client = await connect(page.webSocketDebuggerUrl);
    await client.send("Page.enable");
    await client.send("Runtime.enable");
    await client.send("Emulation.setDeviceMetricsOverride", {
      width: WIDTH,
      height: HEIGHT,
      deviceScaleFactor: 1,
      mobile: false,
    });
    await client.send("Emulation.setTouchEmulationEnabled", { enabled: true, maxTouchPoints: 1 });
    for (const item of pages) {
      await client.send("Page.navigate", { url: item.url });
      await ready(client.send.bind(client));
      await sleep(item.waitMs || 400);
      await client.send("Runtime.evaluate", {
        expression: "document.scrollingElement.scrollTop = 0; if (document.body) document.body.scrollTop = 0;",
        returnByValue: true,
      });
      const value = await evaluate(client);
      await writeShot(client, join(outDir, item.name));
      const problems = [...(value.bad || [])];
      const taller = value.scrollHeight > value.clientHeight + 1;
      if (taller) {
        const moved = await swipeUp(client);
        if (!moved) problems.push({ kind: "touch-scroll" });
        await client.send("Runtime.evaluate", {
          expression: "fitScroller().scrollTop = fitScroller().scrollHeight;",
          returnByValue: true,
        });
        await sleep(150);
        const bottom = await evaluate(client);
        problems.push(...(bottom.bad || []));
        const bottomName = item.name.replace(/\.png$/, "-bottom.png");
        await writeShot(client, join(outDir, bottomName));
        console.log(`${bottomName} scrolled ${bottom.scrollWidth}x${bottom.scrollHeight}`);
      }
      const capped = problems.slice(0, 12);
      if (capped.length) {
        failed = true;
        console.error(`${item.name} fails the 1024x600 check (${value.scrollWidth}x${value.scrollHeight})`);
        for (const problem of capped) console.error(`  ${JSON.stringify(problem)}`);
      } else {
        console.log(`${item.name} readable ${value.scrollWidth}x${value.scrollHeight} ${value.title}`);
      }
    }
    client.ws.close();
  } finally {
    chrome.proc.kill("SIGTERM");
    await sleep(200);
    await rm(process.env.FIT_CHROME_DIR, { recursive: true, force: true }).catch(() => {});
  }
  if (failed) process.exit(1);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
