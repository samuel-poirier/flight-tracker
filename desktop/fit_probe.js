function fitScroller() {
  const body = document.body;
  if (body && body.scrollHeight > body.clientHeight + 1) return body;
  return document.scrollingElement || document.documentElement;
}

function fitProbe(vw, vh) {
  const bad = [];
  const scroller = fitScroller();
  const scrollWidth = Math.max(scroller.scrollWidth, document.documentElement.scrollWidth);
  const scrollHeight = Math.max(scroller.scrollHeight, document.documentElement.scrollHeight);
  if (scrollWidth > vw + 1) {
    bad.push({
      kind: "horizontal",
      scrollWidth: scrollWidth,
      clientWidth: scroller.clientWidth
    });
  }
  const touch = getComputedStyle(scroller).touchAction;
  if (touch !== "pan-y") {
    bad.push({ kind: "touch-action", value: touch, tag: scroller.tagName });
  }

  function hits(a, b) {
    return a.left < b.right - 0.5 && a.right > b.left + 0.5 && a.top < b.bottom - 0.5 && a.bottom > b.top + 0.5;
  }
  function ownText(el) {
    for (const node of el.childNodes) {
      if (node.nodeType === 3 && node.textContent.trim()) return node.textContent.trim();
    }
    return "";
  }
  function pageTop(el) {
    let y = 0;
    let node = el;
    for (let i = 0; node && i < 40; i++) {
      y += node.offsetTop || 0;
      node = node.offsetParent;
    }
    return y;
  }
  function blocked(el) {
    const style = getComputedStyle(el);
    if (style.display === "none" || style.visibility === "hidden" || el.offsetHeight < 8) return "hidden";
    const top = pageTop(el);
    const bottom = top + el.offsetHeight;
    let node = el.parentElement;
    while (node) {
      if (node === scroller) break;
      const oy = getComputedStyle(node).overflowY;
      if (oy === "hidden" || oy === "clip") {
        const boxTop = pageTop(node);
        const boxBottom = boxTop + node.clientHeight;
        if (bottom <= boxTop + 1 || top >= boxBottom - 1) return "clipped";
      }
      node = node.parentElement;
    }
    if (bottom > scroller.scrollHeight + 2) return "outside";
    return "";
  }

  const nodes = document.querySelectorAll("body *");
  for (const el of nodes) {
    if (el.closest(".sr-only")) continue;
    const tag = el.tagName;
    if (tag === "SCRIPT" || tag === "STYLE") continue;
    const style = getComputedStyle(el);
    if (style.display === "none" || style.visibility === "hidden") continue;
    const rect = el.getBoundingClientRect();
    if (rect.width >= 1 && rect.height >= 1 && (rect.left < -1 || rect.right > vw + 1)) {
      bad.push({
        kind: "horizontal-clip",
        tag: tag,
        className: String(el.className).slice(0, 80),
        left: Math.round(rect.left),
        right: Math.round(rect.right)
      });
    }
    const scrollsY = (style.overflowY === "auto" || style.overflowY === "scroll") && el.scrollHeight > el.clientHeight + 1;
    const scrollsX = (style.overflowX === "auto" || style.overflowX === "scroll") && el.scrollWidth > el.clientWidth + 1;
    const nested = el !== scroller && el !== document.documentElement && el !== document.body && (scrollsY || scrollsX);
    if (nested) {
      bad.push({ kind: "nested-scroll", tag: tag, className: String(el.className).slice(0, 80) });
    }
    const text = ownText(el);
    if (text) {
      const size = parseFloat(style.fontSize);
      if (size < 19.5) {
        bad.push({ kind: "type", fontSize: Math.round(size * 10) / 10, text: text.slice(0, 40) });
      }
      if (rect.height < 8) {
        bad.push({ kind: "text-flat", text: text.slice(0, 40), height: Math.round(rect.height) });
      }
    }
    if (el !== scroller && el !== document.documentElement && el !== document.body) {
      const clipsY = style.overflowY === "hidden" || style.overflowY === "clip";
      const clipsX = style.overflowX === "hidden" || style.overflowX === "clip";
      const scrolling = style.overflowY === "auto" || style.overflowY === "scroll" ||
        style.overflowX === "auto" || style.overflowX === "scroll";
      if (!scrolling && (clipsX || clipsY) &&
          ((clipsY && el.scrollHeight > el.clientHeight + 2) || (clipsX && el.scrollWidth > el.clientWidth + 2))) {
        bad.push({
          kind: "clip",
          tag: tag,
          className: String(el.className).slice(0, 80),
          scrollWidth: el.scrollWidth,
          clientWidth: el.clientWidth,
          scrollHeight: el.scrollHeight,
          clientHeight: el.clientHeight
        });
      }
    }
    if (el.matches("a, button, input, select, textarea, summary, [role='button']") &&
        (rect.width < 47.5 || rect.height < 47.5)) {
      bad.push({
        kind: "hit",
        tag: tag,
        className: String(el.className).slice(0, 80),
        width: Math.round(rect.width),
        height: Math.round(rect.height)
      });
    }
    if (bad.length > 24) break;
  }

  const bars = [...document.querySelectorAll(".bar")];
  for (const num of document.querySelectorAll(".num")) {
    const nr = num.getBoundingClientRect();
    if (nr.width < 1) continue;
    for (const bar of bars) {
      if (hits(nr, bar.getBoundingClientRect())) {
        bad.push({ kind: "num-bar", day: (num.textContent || "").trim() });
        break;
      }
    }
  }
  for (const week of document.querySelectorAll(".week")) {
    const row = [...week.querySelectorAll(".bar")];
    for (let i = 0; i < row.length; i++) {
      const a = row[i].getBoundingClientRect();
      for (let j = i + 1; j < row.length; j++) {
        if (hits(a, row[j].getBoundingClientRect())) bad.push({ kind: "bar-bar" });
      }
    }
  }
  if (/next flights/i.test(document.title)) {
    if (scrollHeight > vh + 1) {
      bad.push({ kind: "next-scroll", scrollHeight: scrollHeight, clientHeight: scroller.clientHeight });
    }
    for (const card of document.querySelectorAll("article.card")) {
      const rect = card.getBoundingClientRect();
      if (rect.top < -0.5 || rect.bottom > vh + 0.5 || rect.left < -0.5 || rect.right > vw + 0.5) {
        bad.push({
          kind: "card-out",
          top: Math.round(rect.top),
          bottom: Math.round(rect.bottom),
          left: Math.round(rect.left),
          right: Math.round(rect.right)
        });
      }
      const qr = card.querySelector(".qr");
      if (!qr) continue;
      const box = qr.getBoundingClientRect();
      if (box.width < 8 || box.top < -0.5 || box.bottom > vh + 0.5 || box.left < -0.5 || box.right > vw + 0.5) {
        bad.push({
          kind: "qr-out",
          top: Math.round(box.top),
          bottom: Math.round(box.bottom),
          left: Math.round(box.left),
          right: Math.round(box.right),
          width: Math.round(box.width),
          height: Math.round(box.height)
        });
      }
    }
  }
  if (/timeline/i.test(document.title)) {
    for (const track of document.querySelectorAll(".track")) {
      const labels = [...track.querySelectorAll(".iata, .lab b, .dur, .t, .leg-meta b, .leg-time, .leg-wait, .wait .lab")]
        .filter((el) => getComputedStyle(el).display !== "none" && getComputedStyle(el).visibility !== "hidden");
      for (const el of labels) {
        const text = (el.textContent || "").trim();
        if (!text) continue;
        if (el.getClientRects().length > 1) {
          bad.push({ kind: "label-wrap", text: text.slice(0, 40) });
        }
      }
      for (let i = 0; i < labels.length; i++) {
        for (let j = i + 1; j < labels.length; j++) {
          if (labels[i].contains(labels[j]) || labels[j].contains(labels[i])) continue;
          if (hits(labels[i].getBoundingClientRect(), labels[j].getBoundingClientRect())) {
            bad.push({
              kind: "label-overlap",
              a: (labels[i].textContent || "").trim().slice(0, 24),
              b: (labels[j].textContent || "").trim().slice(0, 24)
            });
          }
        }
      }
    }
    const up = document.querySelector("[data-scroll-up]");
    const down = document.querySelector("[data-scroll-down]");
    if (!up || !down) {
      bad.push({ kind: "scroll-missing" });
    } else {
      const buttons = [["up", up], ["down", down]];
      const content = document.querySelectorAll(".pairing, .earlier, .later, .empty, header.top, .nav-btn, .home-chip, .month-label, .p-when, .p-route, .status, .iata, .lab, .leg-meta, .leg-time, .leg-wait, .mini, .layover");
      for (const pair of buttons) {
        const name = pair[0];
        const btn = pair[1];
        const rect = btn.getBoundingClientRect();
        const style = getComputedStyle(btn);
        if (style.display === "none" || style.visibility === "hidden") {
          bad.push({ kind: "scroll-hidden", name: name });
        }
        if (rect.width < 64 || rect.height < 64) {
          bad.push({ kind: "scroll-size", name: name, width: Math.round(rect.width), height: Math.round(rect.height) });
        }
        if (rect.left < vw * 0.7 || rect.right > vw + 1 || rect.top < -1 || rect.bottom > vh + 1) {
          bad.push({
            kind: "scroll-place",
            name: name,
            left: Math.round(rect.left),
            right: Math.round(rect.right),
            top: Math.round(rect.top),
            bottom: Math.round(rect.bottom)
          });
        }
        for (const el of content) {
          if (btn.contains(el) || el.contains(btn)) continue;
          const box = el.getBoundingClientRect();
          if (box.width < 1 || box.height < 1) continue;
          if (hits(rect, box)) {
            bad.push({
              kind: "scroll-overlap",
              name: name,
              className: String(el.className).slice(0, 40),
              text: (el.textContent || "").trim().slice(0, 24)
            });
          }
        }
      }
      const max = scroller.scrollHeight - scroller.clientHeight;
      const atTop = scroller.scrollTop <= 0;
      const atBottom = max <= 1 || scroller.scrollTop >= max - 1;
      if (atTop && !up.disabled) bad.push({ kind: "scroll-up-enabled-at-top", scrollTop: scroller.scrollTop });
      if (!atTop && max > 1 && up.disabled) bad.push({ kind: "scroll-up-stuck", scrollTop: scroller.scrollTop });
      if (atBottom && !down.disabled) bad.push({ kind: "scroll-down-enabled-at-end", scrollTop: scroller.scrollTop });
      if (!atBottom && down.disabled) bad.push({ kind: "scroll-down-stuck", scrollTop: scroller.scrollTop });
    }
  }
  for (const el of document.querySelectorAll(".week, .sheet, footer, .card, .pairing, .empty")) {
    const why = blocked(el);
    if (why) {
      bad.push({ kind: "unreachable", why: why, className: String(el.className).slice(0, 40) });
    }
  }
  return {
    title: document.title,
    scrollWidth: scrollWidth,
    scrollHeight: scrollHeight,
    clientHeight: scroller.clientHeight,
    bad: bad.slice(0, 16)
  };
}
