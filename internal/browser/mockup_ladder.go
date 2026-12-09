package browser

// MockupLadderWidths is the shared width ladder of the mockup, the screens' checks, and
// the catalog (docs/visual/mockup.md). Pairs sit on both sides of the Р-3 thresholds.
var MockupLadderWidths = []int{1351, 1191, 1190, 1008, 1007, 820, 641, 640, 460, 390}

// MockupLadderProbeJS checks one painted frame: no horizontal scroll of the
// frame or of any box inside it (a scrolling .tc-main hid a too-wide bar),
// in-flow siblings do not overlap, text stays in its box except ellipsis,
// a widget holds its own content and a date or time field is no wider than it (Р-65), and in drawer mode every tappable has a 44 px hit zone (same idea as tapHitJS).
const MockupLadderProbeJS = `(() => {
  const root = document.querySelector(".tc-root");
  const frame = document.querySelector(".frame");
  const issues = [];
  if (!root || !frame) return {issues: ["missing .tc-root or .frame"], taps: [], mode: ""};

  const cls = (el) => {
    let c = "";
    try { c = el.getAttribute("class") || ""; } catch (e) {}
    if (typeof c !== "string" || !c || c.indexOf("[object") === 0) return el.tagName || "?";
    return c;
  };
  const hScroll = Math.max(root.scrollWidth - root.clientWidth, frame.scrollWidth - frame.clientWidth);
  if (hScroll > 2) issues.push("h-scroll " + Math.round(hScroll) + "px");
  for (const el of root.querySelectorAll("*")) {
    const ox = getComputedStyle(el).overflowX;
    if (ox !== "auto" && ox !== "scroll") continue;
    // A table in a text scrolls sideways by design: what does not fit after
    // wrapping between words, or a row kept to one line (tc-doc__table); so
    // does a block of code, kept as written (tc-doc__code).
    if (el.classList && (el.classList.contains("tc-doc__scroll") || el.classList.contains("tc-doc__code"))) continue;
    const d = el.scrollWidth - el.clientWidth;
    if (d > 2) issues.push("inner h-scroll " + cls(el).split(" ")[0] + " " + Math.round(d) + "px");
  }
  const frameR = frame.getBoundingClientRect();
  const flowKids = (el) => {
    const out = [];
    for (const k of el.children) {
      const tag = (k.tagName || "").toUpperCase();
      if (tag === "SVG" || tag === "PATH" || tag === "USE" || tag === "IMG" || tag === "BR" ||
          tag === "B" || tag === "STRONG" || tag === "EM" || tag === "I" || tag === "CODE" ||
          tag === "KBD" || tag === "SPAN") continue;
      const cs = getComputedStyle(k);
      if (cs.display === "none" || cs.visibility === "hidden" || cs.display === "inline") continue;
      if (cs.position === "absolute" || cs.position === "fixed") continue;
      const r = k.getBoundingClientRect();
      if (r.width < 0.5 || r.height < 0.5) continue;
      out.push(k);
    }
    return out;
  };
  const walkOverlap = (el) => {
    const kids = flowKids(el);
    for (let i = 0; i < kids.length; i++) {
      const a = kids[i].getBoundingClientRect();
      for (let j = i + 1; j < kids.length; j++) {
        const b = kids[j].getBoundingClientRect();
        const ox = Math.min(a.right, b.right) - Math.max(a.left, b.left);
        const oy = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
        if (ox > 2 && oy > 2) {
          issues.push("overlap " + cls(kids[i]).split(" ")[0] + " / " + cls(kids[j]).split(" ")[0]);
        }
      }
      walkOverlap(kids[i]);
    }
  };
  walkOverlap(root);

  const skipText = (el) => {
    const tag = (el.tagName || "").toUpperCase();
    if (tag === "SVG" || tag === "PATH" || tag === "USE" || tag === "INPUT" ||
        tag === "TEXTAREA" || tag === "IMG" || tag === "BR" || tag === "LABEL" ||
        tag === "B" || tag === "STRONG" || tag === "KBD") return true;
    const cs = getComputedStyle(el);
    if (cs.display === "none" || cs.visibility === "hidden") return true;
    // What a closed details hides keeps a box but is not shown.
    if (el.checkVisibility && !el.checkVisibility({contentVisibilityAuto: true, visibilityProperty: true})) return true;
    if (cs.textOverflow === "ellipsis") return true;
    if (el.classList && el.classList.contains("tc-doc__code")) return true; // scrolls by design
    if (cs.overflow === "hidden" || cs.overflowX === "hidden" || cs.overflow === "clip") return true;
    if (el.matches("button, a[href], input, textarea, select, .tc-tag, .tc-btn, .tc-seg__opt")) return true;
    if (!el.childElementCount && !(el.textContent || "").trim()) return true;
    return false;
  };
  const walkText = (el) => {
    if (!skipText(el) && !el.childElementCount) {
      if (el.scrollWidth > el.clientWidth + 1) {
        issues.push("text " + cls(el).split(" ")[0]);
      }
    }
    for (const k of el.children) walkText(k);
  };
  walkText(root);


  const body = root.querySelector(".tc-shell__body");
  const mode = body ? getComputedStyle(body).getPropertyValue("--tc-shell-mode").trim() : "";
  const taps = [];
  if (mode === "drawer") {
    const sels = root.querySelectorAll(
      "button, a[href], input, textarea, select, .tc-check, .tc-tick, .tc-tickrow__tick, .tc-close, .tc-nav__item, .tc-seg__opt"
    );
    const vw = window.innerWidth, vh = window.innerHeight;
    for (const el of sels) {
      const cs = getComputedStyle(el);
      if (cs.display === "none" || cs.visibility === "hidden") continue;
      // What a closed details hides keeps its box: checkVisibility sees it.
      if (el.checkVisibility && !el.checkVisibility({contentVisibilityAuto: true, visibilityProperty: true})) continue;
      const r = el.getBoundingClientRect();
      if (r.width < 0.5 || r.height < 0.5) continue;
      if (r.bottom < 0 || r.top > vh || r.right < 0 || r.left > vw) continue;
      const cx = r.x + r.width / 2, cy = r.y + r.height / 2;
      const mid = document.elementFromPoint(cx, cy);
      if (!mid || !(el === mid || el.contains(mid) || mid.contains(el))) continue;
      let miss = "";
      for (const [x, y] of [[cx - 21, cy], [cx + 21, cy], [cx, cy - 21], [cx, cy + 21]]) {
        if (x < 0 || y < 0 || x >= vw || y >= vh) continue;
        if (x < frameR.left || x > frameR.right || y < frameR.top || y > frameR.bottom) continue;
        const hit = document.elementFromPoint(x, y);
        // no element answers a point on the viewport's very edge: not a miss
        if (!hit) continue;
        if (el === hit || el.contains(hit) || hit.contains(el)) continue;
        // a tag field's typing line answers a press on all of its field that
        // is not a control of its own: its empty place, a tag that only shows
        // (tc.js; the owner, 14.11)
        if (el.classList.contains("tc-in__add")) {
          const tags = el.closest(".tc-in--tags");
          const own = hit.closest && hit.closest("label, a[href], button, input, textarea, select");
          if (tags && tags.contains(hit) && !(own && tags.contains(own))) continue;
        }
        // a details' summary is a button too: a drop's trigger, «⋯»
        // a group's heading is a safe press too: its rubric, its count
        if (hit.closest && hit.closest("button, summary, a[href], input, textarea, select, label, .tc-check, .tc-tick, .tc-tickrow__tick, .tc-close, .tc-nav__item, .tc-seg__opt, .tc-menu, .tc-menu__item, .tc-scrim, .tc-sheet, .tc-field, .tc-range, .tc-search, .tc-rubric, .tc-list__group, .tc-overlay")) continue;
        miss = Math.round(x - cx) + "," + Math.round(y - cy) + " hit=" + cls(hit).split(/\s+/).slice(0, 2).join(".");
        break;
      }
      if (miss) {
        taps.push(cls(el).split(/\s+/).slice(0, 2).join(".") + " @" + miss);
      }
    }
  }
  // (after the taps: the hit zones are put away while the widgets are measured)
  // A widget holds its own (Р-65): a field of a fixed form (a date, a time),
  // a button, an option of a switch, a tag, a badge, a pick shows all it has
  // inside its box, unless it declares an ellipsis. Measured on the widget,
  // not against the frame: a frame drawn wrong is wrong here too. A text
  // field scrolls its value by nature and is not asked. The hit zone of a
  // phone (an ::after of 44 px) is bigger than the widget on purpose: it is
  // put away while the widgets are measured.
  const noZones = document.createElement("style");
  noZones.textContent = ".tc-root *::after{content:none !important}";
  document.head.appendChild(noZones);
  for (const el of root.querySelectorAll("input[type=date], input[type=time], input[type=datetime-local], .tc-btn, .tc-seg__opt, .tc-tag, .tc-badge, .tc-in.is-pick, select")) {
    const cs = getComputedStyle(el);
    if (cs.display === "none" || cs.visibility === "hidden") continue;
    if (el.checkVisibility && !el.checkVisibility({contentVisibilityAuto: true, visibilityProperty: true})) continue;
    // an ellipsis is a declared cut — but not for a field of a date or a
    // time: the browser draws it and cuts nothing
    if (cs.textOverflow === "ellipsis" && el.tagName !== "INPUT") continue;
    const d = el.scrollWidth - el.clientWidth;
    if (d > 1) issues.push("holds " + cls(el).split(" ").join(".") + " " + d + "px");
  }
  // ... and is no wider than its content where the content is fixed: a
  // field of a date or a time is its value and its icon, not the width a
  // context gave it (the owner, 16.10: a date field of 140 px with room to
  // spare).
  for (const el of root.querySelectorAll("input[type=date], input[type=time], input[type=datetime-local]")) {
    const cs = getComputedStyle(el);
    if (cs.display === "none" || cs.visibility === "hidden") continue;
    if (el.checkVisibility && !el.checkVisibility({contentVisibilityAuto: true, visibilityProperty: true})) continue;
    const was = el.offsetWidth;
    const keep = el.style.width;
    el.style.width = "max-content";
    const own = el.offsetWidth;
    el.style.width = keep;
    if (was - own > 2) issues.push("wide " + cls(el).split(" ").join(".") + " " + (was - own) + "px");
  }
  // ... and is seen whole (Р-65): the nearest ancestor that cuts (overflow
  // hidden or clip) does not hide a part of it. An ancestor that scrolls
  // shows it by scrolling and is the end of the question.
  for (const el of root.querySelectorAll(".tc-btn, .tc-seg, .tc-in, .tc-tag, .tc-badge, .tc-check, select, input:not([type=hidden])")) {
    const cs = getComputedStyle(el);
    if (cs.display === "none" || cs.visibility === "hidden") continue;
    if (el.checkVisibility && !el.checkVisibility({contentVisibilityAuto: true, visibilityProperty: true})) continue;
    const r = el.getBoundingClientRect();
    if (r.width < 1 || r.height < 1) continue;
    for (let a = el.parentElement; a && a !== document.body; a = a.parentElement) {
      const ox = getComputedStyle(a).overflowX;
      if (ox === "auto" || ox === "scroll") break;
      if (ox !== "hidden" && ox !== "clip") continue;
      const ar = a.getBoundingClientRect();
      const cut = Math.max(r.right - ar.right, ar.left - r.left);
      if (cut > 1) issues.push("cut " + cls(el).split(" ").join(".") + " by " + cls(a).split(" ")[0] + " " + Math.round(cut) + "px");
      break;
    }
  }
  noZones.remove();
  return {issues: issues.slice(0, 12), taps: taps.slice(0, 8), mode};
})()`
