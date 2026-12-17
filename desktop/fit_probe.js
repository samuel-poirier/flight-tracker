function fitProbe(vw, vh) {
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
  function hits(a, b) {
    return a.left < b.right - 0.5 && a.right > b.left + 0.5 && a.top < b.bottom - 0.5 && a.bottom > b.top + 0.5;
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
        if (hits(a, row[j].getBoundingClientRect())) {
          bad.push({ kind: "bar-bar" });
        }
      }
    }
  }
  if (document.querySelector(".sheet")) {
    for (const week of document.querySelectorAll(".week")) {
      const style = getComputedStyle(week);
      const rect = week.getBoundingClientRect();
      if (style.display === "none" || style.visibility === "hidden" || rect.height < 8 || rect.top < -1 || rect.bottom > vh + 1) {
        bad.push({
          kind: "week-hidden",
          height: Math.round(rect.height),
          top: Math.round(rect.top),
          bottom: Math.round(rect.bottom)
        });
      }
    }
  }
  return {
    title: document.title,
    scrollWidth: doc.scrollWidth,
    scrollHeight: doc.scrollHeight,
    bad: bad.slice(0, 16)
  };
}
