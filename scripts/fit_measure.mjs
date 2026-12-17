// Measure each page in a 1024x600 viewport and write a PNG.
// Exits 1 when a view scrolls or draws outside that rectangle.

import { spawn } from "node:child_process";
import { mkdtemp, writeFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

const WIDTH = 1024;
const HEIGHT = 600;
const chromeBin = process.env.CHROME || "google-chrome";

const measure = `(() => {
  const vw = ${WIDTH};
  const vh = ${HEIGHT};
  const doc = document.documentElement;
  const bad = [];
  if (doc.scrollWidth > vw || doc.scrollHeight > vh) {
    bad.push({
      kind: "document",
      scrollWidth: doc.scrollWidth,
      scrollHeight: doc.scrollHeight,
      clientWidth: doc.clientWidth,
      clientHeight: doc.clientHeight
    });
  }
  const nodes = document.querySelectorAll("body *");
  for (const el of nodes) {
    if (el.closest(".sr-only")) continue;
    const style = getComputedStyle(el);
    if (style.display === "none" || style.visibility === "hidden") continue;
    const rect = el.getBoundingClientRect();
    if (rect.width < 1 || rect.height < 1) continue;
    const box = rect.left < -1 || rect.top < -1 || rect.right > vw + 1 || rect.bottom > vh + 1;
    const scrolls = (style.overflowY === "auto" || style.overflowY === "scroll" ||
        style.overflowX === "auto" || style.overflowX === "scroll") &&
      (el.scrollHeight > el.clientHeight + 1 || el.scrollWidth > el.clientWidth + 1);
    if (box || scrolls) {
      bad.push({
        kind: box ? "box" : "scroll",
        tag: el.tagName,
        className: String(el.className).slice(0, 80),
        left: Math.round(rect.left),
        top: Math.round(rect.top),
        right: Math.round(rect.right),
        bottom: Math.round(rect.bottom)
      });
      if (bad.length > 8) break;
    }
  }
  return {
    title: document.title,
    scrollWidth: doc.scrollWidth,
    scrollHeight: doc.scrollHeight,
    bad
  };
})()`;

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
    for (const item of pages) {
      await client.send("Page.navigate", { url: item.url });
      await ready(client.send.bind(client));
      await sleep(item.waitMs || 400);
      const measured = await client.send("Runtime.evaluate", {
        expression: measure,
        returnByValue: true,
      });
      const value = measured.result.result.value;
      const shot = await client.send("Page.captureScreenshot", { format: "png" });
      const file = join(outDir, item.name);
      await writeFile(file, Buffer.from(shot.result.data, "base64"));
      const problems = value.bad || [];
      if (problems.length) {
        failed = true;
        console.error(`${item.name} overflows 1024x600 (${value.scrollWidth}x${value.scrollHeight})`);
        for (const problem of problems) console.error(`  ${JSON.stringify(problem)}`);
      } else {
        console.log(`${item.name} fits ${value.scrollWidth}x${value.scrollHeight} ${value.title}`);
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
