(function () {
  const C = window.CATALOG;
  const P = window.Tokenhog;
  const $ = (id) => document.getElementById(id);
  const reduced = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const wait = (ms) => new Promise((r) => setTimeout(r, ms));
  const esc = (s) => s.replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));

  let cfg = { ...C.defaults, parts: [...C.defaults.parts] };
  const fromHash = location.hash.match(/[#&]c=([A-Za-z0-9_-]+)/);
  if (fromHash) {
    try {
      const merged = { ...C.defaults, ...P.readCode(fromHash[1]) };
      delete merged.keep;
      const int = (v, lo, hi) => Number.isInteger(v) && v >= lo && v <= hi;
      if (Object.hasOwn(C.themes, merged.theme) && Object.hasOwn(C.styles, merged.style) && Object.hasOwn(C.bars, merged.bar) &&
          ["auto", "truecolor", "256"].includes(merged.color) && typeof merged.shimmer === "boolean" &&
          int(merged.bar_cells, 3, 20) && int(merged.warn_at, 1, 99) && int(merged.alert_at, merged.warn_at + 1, 100) &&
          Array.isArray(merged.parts) && new Set(merged.parts).size === merged.parts.length &&
          merged.parts.every((p) => C.parts.some((x) => x.id === p))) cfg = merged;
    } catch (err) {
      console.warn("tokenhog: the settings in this link could not be read, showing the defaults", err);
    }
  }

  const PHRASES = [
    { text: "what costs the most", frame: 3, part: "hog", tone: "miss" },
    { text: "how much limit I have left", frame: 6, part: "limit", tone: "warn" },
    { text: "what each message costs", frame: 2, part: "tokens", tone: "hit" },
    { text: "my weekly limit", frame: 6, part: "week", tone: "hit" },
    { text: "how full my context is", frame: 6, part: "context", tone: "warn" },
    { text: "when Claude starts looping", frame: 2, part: "health", tone: "alert" },
    { text: "when my cache goes cold", frame: 4, part: "health", tone: "warn" },
    { text: "what Claude is working on", frame: 1, part: "task", tone: "hit" },
  ];
  const VERBS = ["", "Reading files", "Running tests", "Editing", "", "", "Writing docs"];
  let lastDark = C.themes[cfg.theme].light ? "synthwave" : cfg.theme;
  const shown = () => (C.themes[cfg.theme].light ? { ...cfg, theme: lastDark } : cfg);
  const toneColor = (tone) => C.themes[shown().theme][tone];

  // status line
  const pieces = (view, c) => P.pieceList(C, c, view, 0);
  function drawStatus(el, view, c = shown(), hl = null) {
    el.innerHTML = pieces(view, c).map((x) =>
      `<span class="piece${x.rounded ? " rounded" : ""}${x.id === hl ? " hl" : ""}" data-id="${x.id}"` +
      (x.rounded ? ` style="background:${C.themes[c.theme].pill}"` : "") + `>${x.html}</span>`).join("");
    el.classList.toggle("focus", !!hl);
  }
  function fitLine(el, floor = 12.5) {
    el.classList.remove("wrap-ok");
    el.style.fontSize = "";
    if (innerWidth <= 680) return;
    let size = parseFloat(getComputedStyle(el).fontSize);
    while (el.scrollWidth > el.clientWidth + 1 && size > floor) el.style.fontSize = (size -= 0.5) + "px";
    if (el.scrollWidth > el.clientWidth + 1) el.classList.add("wrap-ok");
  }

  // a Claude Code terminal
  function term(el, title) {
    el.innerHTML = `<div class="term-bar"><i></i><i></i><i></i><span>${title}</span></div>` +
      `<div class="term-body"><div class="t-log"></div><div class="t-spin" hidden></div><div class="t-input">&gt; </div>` +
      `<div class="line-slot"><div class="t-plain">? for shortcuts</div><div class="status"></div></div>` +
      `<div class="t-hint"><b>▸▸ auto mode on</b> · <i>1 shell</i></div></div>`;
    return { log: el.querySelector(".t-log"), line: el.querySelector(".status"), spin: el.querySelector(".t-spin") };
  }
  function rows(frame) {
    const out = [];
    for (let i = 0; i <= frame; i++) {
      for (const [kind, text] of C.demo[i].say) {
        if (kind === "you") out.push(`<div class="t-you">${esc(text)}</div>`);
        else if (kind === "dim") out.push(`<div class="t-dim">${esc(text)}</div>`);
        else {
          const [name, arg, res] = text.split(/\s{2,}/);
          out.push(`<div class="t-tool">${esc(name)}(${esc(arg || "")})</div>`);
          if (res) out.push(`<div class="t-res ${kind}">${esc(res)}</div>`);
        }
      }
    }
    return out;
  }
  const showLog = (log, frame, n) => (log.innerHTML = rows(frame).slice(-n).join(""));

  function tint() {
    const th = C.themes[shown().theme];
    const s = document.documentElement.style;
    const bg = "#141826";
    s.setProperty("--term", bg);
    s.setProperty("--term-ink", th.text);
    s.setProperty("--term-muted", th.dim);
    s.setProperty("--term-line", P.blend([bg, th.sep], 0.7));
    for (const k of ["ok", "hit", "warn", "alert"]) s.setProperty("--" + k, th[k]);
    s.setProperty("--grad", `linear-gradient(90deg, ${th.gradient.join(", ")})`);
    s.setProperty("--on-tone", th.light ? "#fff" : "#101318");
  }

  // hero: the sentence completes itself and points at its part
  const H = { i: 0, visible: true, run: 0, term: null, base: null, x: 100 };
  async function typeSay(text, run) {
    const el = $("say");
    el.classList.add("typing");
    while (el.textContent.length) {
      if (H.run !== run) return false;
      el.textContent = el.textContent.slice(0, -1);
      await wait(18);
    }
    for (let n = 1; n <= text.length; n++) {
      if (H.run !== run) return false;
      el.textContent = text.slice(0, n);
      await wait(42);
    }
    el.classList.remove("typing");
    return true;
  }
  const LOG_ROWS = 4;
  const withPart = (part) => (cfg.parts.includes(part) ? shown() : { ...shown(), parts: [...cfg.parts, part] });
  function showPhrase(p) {
    $("watch").style.setProperty("--tone", toneColor(p.tone));
    if (H.frame !== p.frame) {
      for (const t of [H.term, H.base]) showLog(t.log, p.frame, LOG_ROWS);
      H.frame = p.frame;
    }
    drawStatus(H.term.line, C.demo[p.frame].view, withPart(p.part), p.part);
    fitLine(H.term.line);
    H.base.line.innerHTML = H.term.line.innerHTML;
    H.base.line.className = H.term.line.className;
    H.base.line.style.fontSize = H.term.line.style.fontSize;
    spinFor(p.frame);
  }
  async function streamTo(p, run) {
    if (H.frame === p.frame) return true;
    const before = p.frame > 0 ? rows(p.frame - 1) : [];
    const fresh = rows(p.frame).slice(before.length);
    for (const t of [H.term, H.base]) t.log.innerHTML = before.slice(-LOG_ROWS).join("");
    spinFor(p.frame);
    for (const row of fresh) {
      await wait(380);
      if (H.run !== run) return false;
      for (const t of [H.term, H.base]) {
        t.log.insertAdjacentHTML("beforeend", row);
        while (t.log.children.length > LOG_ROWS) t.log.firstChild.remove();
      }
    }
    H.frame = p.frame;
    await wait(200);
    return H.run === run;
  }
  const SPIN = { verb: "", s: 0, tok: 0, k: 0 };
  function spinFor(frame) {
    if (SPIN.verb !== VERBS[frame]) Object.assign(SPIN, { verb: VERBS[frame], s: 1, tok: 1.2 + frame * 0.7 });
    for (const t of [H.term, H.base]) t.spin.hidden = !SPIN.verb;
    drawSpin();
  }
  function drawSpin() {
    if (!SPIN.verb) return;
    const g = "·✢✳✶✻✽"[SPIN.k % 6];
    const html = `<span class="g">${g}</span> ${SPIN.verb}… <span class="m">(${SPIN.s}s · ↑ ${SPIN.tok.toFixed(1)}k tokens · esc to interrupt)</span>`;
    for (const t of [H.term, H.base]) t.spin.innerHTML = html;
  }
  function tickSpin() {
    setInterval(() => {
      if (!H.visible || document.hidden || !SPIN.verb) return;
      SPIN.k += 1;
      if (SPIN.k % 7 === 0) {
        SPIN.s += 1;
        SPIN.tok += 0.2 + Math.random() * 0.9;
      }
      drawSpin();
    }, 140);
  }
  function drawArrow(animate) {
    const svg = $("arrow"), path = $("arrow-path"), casing = $("arrow-case");
    const piece = H.term.line.querySelector(".piece.hl");
    if (!piece || innerWidth <= 680) return [path, casing, $("arrow-head")].forEach((x) => x.setAttribute("d", ""));
    const box = $("watch").getBoundingClientRect();
    const a = $("say").getBoundingClientRect(), b = piece.getBoundingClientRect();
    const cmp = $("compare").getBoundingClientRect();
    if (b.left + b.width / 2 < cmp.left + (cmp.width * H.x) / 100) return [path, casing, $("arrow-head")].forEach((x) => x.setAttribute("d", ""));
    const right = Math.max(...[...document.querySelectorAll("#hero-title > span")].map((s) => s.getBoundingClientRect().right)) - box.left;
    const sx = a.right - box.left + 14, sy = a.top + a.height / 2 - box.top;
    const bend = Math.min(right + 70, box.width - 10);
    const lastInRow = ![...H.term.line.children].some((x) => x !== piece && Math.abs(x.offsetTop - piece.offsetTop) < 4 && x.offsetLeft > piece.offsetLeft);
    let d;
    if (lastInRow) {
      const ex = b.right - box.left + 12, ey = b.top + b.height / 2 - box.top;
      d = `M ${sx} ${sy} C ${bend} ${sy}, ${bend} ${ey}, ${ex} ${ey}`;
    } else {
      const ex = b.left + b.width / 2 - box.left, ey = b.top - box.top - 8;
      d = `M ${sx} ${sy} C ${bend} ${sy}, ${bend} ${ey - 150}, ${ex} ${ey}`;
    }
    for (const el of [path, casing]) el.setAttribute("d", d);
    const len = path.getTotalLength();
    const e = path.getPointAtLength(len), q = path.getPointAtLength(Math.max(0, len - 10));
    const ux = (e.x - q.x) / 10, uy = (e.y - q.y) / 10, nx = -uy, ny = ux;
    const tip = [e.x + ux * 5, e.y + uy * 5], back = [e.x - ux * 11, e.y - uy * 11];
    $("arrow-head").setAttribute("d", `M ${tip[0]} ${tip[1]} L ${back[0] + nx * 9} ${back[1] + ny * 9} L ${back[0] + ux * 4} ${back[1] + uy * 4} L ${back[0] - nx * 9} ${back[1] - ny * 9} Z`);
    svg.classList.remove("draw");
    for (const el of [path, casing]) {
      el.style.strokeDasharray = len;
      el.style.strokeDashoffset = animate ? len : 0;
    }
    if (animate) {
      path.getBoundingClientRect();
      svg.classList.add("draw");
      for (const el of [path, casing]) el.style.strokeDashoffset = 0;
    }
  }
  async function heroLoop() {
    const run = ++H.run;
    while (H.run === run) {
      const p = PHRASES[H.i];
      for (const id of ["arrow-path", "arrow-case", "arrow-head"]) $(id).setAttribute("d", "");
      $("watch").style.setProperty("--tone", toneColor(p.tone));
      const [typed] = await Promise.all([typeSay(p.text, run), sweep(H.x, 100, 450).then(() => streamTo(p, run))]);
      if (!typed || H.run !== run) return;
      showPhrase(p);
      await sweep(100, 0, 1100);
      if (H.run !== run) return;
      drawArrow(true);
      await wait(3200);
      if (H.run !== run) return;
      H.i = (H.i + 1) % PHRASES.length;
    }
  }
  function setSplit(x) {
    H.x = Math.max(0, Math.min(100, x));
    const c = $("compare");
    c.style.setProperty("--x", H.x + "%");
    c.style.setProperty("--xn", H.x / 100);
    $("cmp-range").value = Math.round(H.x);
  }
  function buildCompare() {
    const c = $("compare"), r = $("cmp-range");
    r.addEventListener("input", () => {
      H.dragged = true;
      c.classList.remove("idle");
      setSplit(+r.value);
      drawArrow(false);
    });
  }
  function sweep(from, to, ms) {
    return new Promise((done) => {
      const t0 = performance.now();
      const run = (t) => {
        if (H.dragged) return done();
        const p = Math.min(1, (t - t0) / ms), e = p < 0.5 ? 4 * p * p * p : 1 - Math.pow(-2 * p + 2, 3) / 2;
        setSplit(from + (to - from) * e);
        if (p < 1) requestAnimationFrame(run);
        else done();
      };
      requestAnimationFrame(run);
    });
  }

  function buildHero() {
    H.base = term($("hero-base"), "claude · demo session");
    H.term = term($("hero-term"), "claude · demo session");
    buildCompare();
    showPhrase(PHRASES[0]);
    if (!reduced) tickSpin();
    if (reduced) {
      setSplit(0);
      return drawArrow(false);
    }
    setSplit(100);
    let started = false;
    H.visible = false;
    new IntersectionObserver(([e]) => {
      const on = e.isIntersecting;
      H.visible = on;
      if (!on) {
        H.run++;
        $("say").textContent = PHRASES[H.i].text;
        $("say").classList.remove("typing");
        return;
      }
      if (started) return heroLoop();
      started = true;
      const run = ++H.run;
      sweep(100, 0, 1500).then(async () => {
        if (H.run !== run) return;
        $("compare").classList.add("idle");
        drawArrow(true);
        await wait(3600);
        if (H.run !== run) return;
        H.i = 1;
        heroLoop();
      });
    }, { threshold: 0.5 }).observe($("compare"));
  }

  // the first screen: the line itself, every part named
  const ORDER = ["hog", "limit", "tokens", "week", "context", "task", "health", "cache", "cost", "model", "branch"];
  function drawShot() {
    const line = $("shot-line");
    drawStatus(line, C.demo[3].view, shown(), SHOT.id);
    [...line.children].forEach((p, i) => p.style.setProperty("--i", i));
    fitLine(line, 11);
    drawPulse();
    placeCallouts();
  }
  const SHOT_LABELS = { context: "Context used", limit: "5-hour limit", week: "Weekly limit", tokens: "Cost per message", task: "Current task", hog: "Most expensive step", health: "Warnings", cache: "Cache time left", model: "Model", cost: "Session cost", branch: "Git branch" };
  function placeCallouts() {
    drawTagArrow();
    const box = $("callouts"), line = $("shot-line");
    box.innerHTML = "";
    if (innerWidth > 680) {
      const b0 = box.getBoundingClientRect();
      let edge = -Infinity;
      const items = cfg.parts.map((id) => {
        const piece = line.querySelector(`.piece[data-id="${id}"]`);
        if (!piece) return null;
        const r = piece.getBoundingClientRect(), co = document.createElement("span");
        co.className = "co";
        co.dataset.id = id;
        co.textContent = SHOT_LABELS[id];
        box.append(co);
        return { co, x: r.left + r.width / 2 - b0.left, w: co.offsetWidth };
      }).filter(Boolean);
      for (const it of items) {
        it.left = Math.max(it.x - it.w / 2, edge + 12, 0);
        edge = it.left + it.w;
      }
      const over = edge - b0.width;
      for (const it of items) it.co.style.left = it.left - Math.max(0, over) + "px";
    }
    focusShot(SHOT.id);
  }
  function drawPulse() {
    const svg = $("pulse-bg"), h = $("hero").getBoundingClientRect(), f = document.querySelector(".pl-frame").getBoundingClientRect();
    const W = document.documentElement.clientWidth, mid = 80;
    svg.style.setProperty("--pulse-y", f.top + f.height / 2 - h.top - mid + "px");
    const beat = 260, gutter = document.querySelector(".shot-term").getBoundingClientRect().left / 2;
    let x0 = gutter - 171;
    while (x0 > 0) x0 -= beat;
    let d = `M ${x0} ${mid}`;
    for (let x = x0; x < W; x += beat) {
      d += ` L ${x + 120} ${mid} q 8 -10 16 0 L ${x + 146} ${mid} l 6 10 l 10 -58 l 10 74 l 7 -26 L ${x + 196} ${mid} q 12 -14 24 0 L ${x + beat} ${mid}`;
    }
    for (const p of svg.querySelectorAll("path")) p.setAttribute("d", d);
    const len = Math.round(svg.querySelector(".p-run").getTotalLength());
    svg.style.setProperty("--len", len);
    const g = C.themes[shown().theme].gradient;
    $("pulse-g").innerHTML = g.map((col, i) => `<stop offset="${(i / (g.length - 1)) * 100}%" stop-color="${col}"/>`).join("");
  }
  function drawTagArrow() {
    const [shaft, head] = $("tag-arrow").children;
    if (innerWidth <= 680) return [shaft, head].forEach((x) => x.setAttribute("d", ""));
    const s0 = $("shot").getBoundingClientRect(), t = $("pl-tag").getBoundingClientRect();
    const term = document.querySelector(".shot-term").getBoundingClientRect(), line = $("shot-line").getBoundingClientRect();
    const last = [...$("shot-line").children].pop().getBoundingClientRect();
    const sx = t.right - s0.left + 2, sy = t.top + t.height / 2 - s0.top;
    const gx = Math.min(term.right - s0.left + 22, document.documentElement.clientWidth - s0.left - 10);
    const ex = last.right - s0.left + 10, ey = line.top + line.height / 2 - s0.top;
    shaft.setAttribute("d", `M ${sx} ${sy} C ${gx} ${sy}, ${gx} ${sy}, ${gx} ${sy + 30} L ${gx} ${ey - 26} C ${gx} ${ey}, ${gx - 8} ${ey}, ${ex + 4} ${ey}`);
    head.setAttribute("d", `M ${ex - 2} ${ey} L ${ex + 9} ${ey - 6} L ${ex + 9} ${ey + 6} Z`);
  }
  // the headline names one part at a time and the line shows it
  const SHOT = { id: null, i: 0 };
  const WORDS = { hog: "the most expensive step", limit: "your 5-hour limit", tokens: "what each message costs", week: "your weekly limit", context: "how full your context is", task: "what Claude is working on", health: "when Claude starts looping", cache: "when your cache goes cold", cost: "what the session costs", model: "which model is running", branch: "which branch you're on" };
  const walk = () => ORDER.filter((id) => cfg.parts.includes(id));
  function focusShot(id) {
    SHOT.id = id;
    $("shot").classList.toggle("focused", !!id);
    for (const p of $("shot-line").querySelectorAll(".piece")) p.classList.toggle("hl", p.dataset.id === id);
    $("shot-line").classList.toggle("focus", !!id);
    for (const el of $("callouts").children) el.classList.toggle("on", el.dataset.id === id);
  }
  function rotateWord() {
    const list = walk(), id = list[SHOT.i % list.length], text = WORDS[id];
    const w = $("hero-word");
    w.textContent = text;
    w.classList.remove("in");
    void w.offsetWidth;
    w.classList.add("in");
    focusShot(id);
  }
  function buildWords() {
    const shot = $("shot");
    if (reduced) {
      shot.dataset.stage = "run";
      return rotateWord();
    }
    const stage = (name, ms) => new Promise((done) => setTimeout(() => { shot.dataset.stage = name; done(); }, ms));
    shot.dataset.stage = "empty";
    focusShot(null);
    stage("drop", 700)
      .then(() => stage("all", cfg.parts.length * 140 + 650))
      .then(() => stage("run", 2600))
      .then(() => {
        rotateWord();
        setInterval(() => {
          if (document.hidden) return;
          SHOT.i++;
          rotateWord();
        }, 3200);
      });
  }


  // make it yours: every theme and part, drifting, and the controls
  const DRIFT_PARTS = [["context", "limit", "tokens", "hog"], ["model", "branch", "context", "cost"], ["limit", "week", "task", "health"], ["tokens", "hog", "cache", "model"], ["context", "limit", "week", "cost"], ["task", "hog", "health", "branch"]];
  const nice = (id) => id.split("-").map((w) => w[0].toUpperCase() + w.slice(1)).join(" ");
  function buildDrift() {
    const dark = Object.keys(C.themes).filter((t) => !C.themes[t].light);
    $("drift").innerHTML = "";
    DRIFT_PARTS.forEach((parts, r) => {
      const row = document.createElement("div");
      row.className = "drift-row" + (r % 2 ? " rev" : "");
      row.style.setProperty("--dur", 80 + r * 9 + "s");
      for (let copy = 0; copy < 2; copy++) {
        for (let k = 0; k < 4; k++) {
          const line = document.createElement("div");
          line.className = "status";
          drawStatus(line, C.demo[1 + ((r + k) % 6)].view, { ...cfg, theme: dark[(r * 4 + k) % dark.length], parts });
          row.append(line);
        }
      }
      $("drift").append(row);
    });
  }
  function buildMake() {
    $("hand-t").textContent = `Pick from ${Object.keys(C.themes).length} themes and ${C.parts.length} parts`;
    $("themes").innerHTML = Object.keys(C.themes).map((t) =>
      `<button type="button" class="chip" data-theme="${t}"><i class="sw" style="background:linear-gradient(90deg,${C.themes[t].gradient.join(",")})"></i>${nice(t)}</button>`).join("");
    $("parts").innerHTML = C.parts.map((x) => `<button type="button" class="chip" data-part="${x.id}" title="${x.about}">${SHOT_LABELS[x.id]}</button>`).join("");
    $("themes").addEventListener("click", (e) => {
      const b = e.target.closest("[data-theme]");
      if (!b) return;
      cfg.theme = b.dataset.theme;
      if (!C.themes[cfg.theme].light) lastDark = cfg.theme;
      changed();
    });
    $("parts").addEventListener("click", (e) => {
      const b = e.target.closest("[data-part]");
      if (!b) return;
      const id = b.dataset.part, on = cfg.parts.includes(id);
      if (on && cfg.parts.length === 1) return;
      const next = on ? cfg.parts.filter((x) => x !== id) : [...cfg.parts, id];
      cfg.parts = C.parts.map((x) => x.id).filter((x) => next.includes(x));
      changed();
    });
  }
  function drawMake() {
    const th = C.themes[cfg.theme];
    drawStatus($("make-line"), C.demo[3].view, cfg);
    $("make-preview").style.background = th.light ? th.term : "";
    $("make-note").hidden = !th.light;
    $("make-cmd").textContent = command();
    for (const b of $("themes").children) b.setAttribute("aria-pressed", b.dataset.theme === cfg.theme);
    for (const b of $("parts").children) b.setAttribute("aria-pressed", cfg.parts.includes(b.dataset.part));
  }
  function buildMode() {
    const b = $("mode"), root = document.documentElement, saved = localStorage.getItem("tokenhog-mode");
    if (saved === "light" || saved === "dark") root.dataset.mode = saved;
    const dark = () => root.dataset.mode ? root.dataset.mode === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
    const label = () => b.setAttribute("aria-label", dark() ? "Switch to light page" : "Switch to dark page");
    label();
    b.addEventListener("click", () => {
      root.dataset.mode = dark() ? "light" : "dark";
      localStorage.setItem("tokenhog-mode", root.dataset.mode);
      label();
      drawPulse();
    });
  }
  function changed() {
    drawAll();
    const code = P.shareCode(cfg);
    history.replaceState(null, "", code === P.shareCode(C.defaults) ? location.pathname : "#c=" + code);
  }

  // install
  const BASE = location.protocol.startsWith("http") ? new URL("./", location.href).href : "https://parseai-yt.github.io/tokenhog/";
  const command = () => {
    const code = P.shareCode(cfg);
    return `curl -fsSL ${BASE}install.sh | sh` + (code !== P.shareCode(C.defaults) ? ` -s -- ${code}` : "");
  };
  function installText() {
    const cmd = command();
    $("term-text").textContent = cmd;
    $("hero-cmd").textContent = cmd;
    $("claude-text").textContent =
      `Install the TokenHog status line for Claude Code with my settings. Run this in a terminal:\n\n${cmd}\n\n` +
      `It downloads one program to ~/.local/bin, saves my settings to ~/.config/tokenhog/config.json and sets statusLine ` +
      `in my Claude Code settings.json, keeping the rest of that file. Show me what it printed.`;
  }
  const OUT = [
    ["dim", "Downloading tokenhog (latest, darwin/arm64), usually a few seconds"],
    ["line"],
    ["k", "  <b>Installed</b>   ~/.local/bin/tokenhog"],
    ["k", "  <b>Settings</b>    ~/.config/tokenhog/config.json"],
    ["k", "  <b>Claude Code</b> ~/.claude/settings.json now runs it"],
    ["k", " "],
    ["k", "  It shows from your next message. Change it any time: <b>tokenhog config</b>"],
  ];
  const IT = { body: null, shown: false };
  async function playInstall() {
    const body = IT.body;
    body.innerHTML = `<div class="o cmdline"></div>`;
    const cmdEl = body.firstChild;
    const cmd = command();
    const step = Math.max(2, Math.ceil(cmd.length / 90));
    for (let n = 1; n <= cmd.length; n += reduced ? cmd.length : step) {
      cmdEl.textContent = cmd.slice(0, n);
      if (!reduced) await wait(14);
    }
    cmdEl.textContent = cmd;
    for (const [kind, html] of OUT) {
      if (!reduced) await wait(kind === "line" ? 700 : 260);
      const div = document.createElement("div");
      if (kind === "line") {
        div.className = "status";
        drawStatus(div, C.demo[3].view);
      } else {
        div.className = "o " + kind;
        div.innerHTML = html;
      }
      body.appendChild(div);
    }
    IT.shown = true;
  }
  function buildInstall() {
    const el = $("install-term");
    el.innerHTML = `<div class="term-bar"><i></i><i></i><i></i><span>zsh</span></div><div class="term-body"></div>`;
    IT.body = el.querySelector(".term-body");
    const io = new IntersectionObserver(([e]) => {
      if (!e.isIntersecting) return;
      io.disconnect();
      playInstall();
    }, { threshold: 0.4 });
    io.observe(el);
  }

  function tabs() {
    const pairs = [["tab-term", "pane-term"], ["tab-claude", "pane-claude"]];
    pairs.forEach(([t]) => $(t).addEventListener("click", () => {
      pairs.forEach(([tt, pp]) => {
        $(tt).setAttribute("aria-selected", String(tt === t));
        $(pp).hidden = tt !== t;
      });
    }));
    document.querySelectorAll(".copy").forEach((b) => b.addEventListener("click", async () => {
      const text = $(b.dataset.copy).textContent;
      const label = b.textContent;
      try {
        await navigator.clipboard.writeText(text);
        b.textContent = "Copied";
      } catch (err) {
        console.warn("tokenhog: clipboard blocked, selecting the text instead", err);
        getSelection().selectAllChildren($(b.dataset.copy));
        b.textContent = "Selected, press Cmd+C";
      }
      b.classList.add("done");
      setTimeout(() => {
        b.textContent = label;
        b.classList.remove("done");
      }, 1800);
    }));
  }

  // star count, only shown when GitHub answers with one
  async function loadStars() {
    try {
      const res = await fetch("https://api.github.com/repos/parseai-yt/tokenhog");
      if (!res.ok) throw new Error(`GitHub answered ${res.status}`);
      const n = (await res.json()).stargazers_count;
      if (typeof n !== "number") throw new Error("no star count in the answer");
      if (n < 25) return;
      $("star-count").textContent = n >= 1000 ? (n / 1000).toFixed(1) + "k" : String(n);
      $("star-count").hidden = false;
    } catch (err) {
      console.warn("tokenhog: star count unavailable, showing the button without it", err);
    }
  }

  function drawAll() {
    tint();
    drawShot();
    drawMake();
    showPhrase(PHRASES[H.i]);
    drawArrow(false);
    installText();
  }

  tint();
  buildHero();
  buildInstall();
  buildDrift();
  buildMake();
  buildMode();
  tabs();
  loadStars();
  drawAll();
  buildWords();
  document.fonts.ready.then(() => {
    drawShot();
  });
  let rz;
  addEventListener("resize", () => {
    clearTimeout(rz);
    rz = setTimeout(() => {
      fitLine(H.term.line);
      drawShot();
      drawPulse();
      drawArrow(false);
    }, 120);
  });
})();
