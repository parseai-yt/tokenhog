// Runs inside the website, loaded by scripts/site-check.mjs, and writes its
// results to window.siteChecks. Each check is something a visitor would notice.
const out = [], errs = [];
window.addEventListener("error", (e) => errs.push(e.message));
setTimeout(() => out.push((document.getElementById("shot").dataset.stage === "drop" ? "PASS " : "FAIL ") + "parts drop in first"), 900);
const ok = (n, c) => out.push((c ? "PASS " : "FAIL ") + n);
const $ = (s) => document.querySelector(s);
const hl = () => ($("#hero-term .piece.hl") || {}).dataset?.id;
setTimeout(() => {
  ok("h1 names a part and lights it", $("h1").textContent.includes("in Claude Code, as it happens") && !!$("#shot-line .piece.hl"));
  ok("top line shows the default parts on one row", (() => { const p = [...document.querySelectorAll("#shot-line .piece")]; return p.length >= 5 && new Set(p.map((x) => x.offsetTop)).size === 1; })());
  ok("every part has its label and one is lit", document.querySelectorAll("#callouts .co").length === document.querySelectorAll("#shot-line .piece").length && document.querySelectorAll("#callouts .co.on").length === 1);
  ok("labels do not overlap", (() => { const r = [...document.querySelectorAll("#callouts .co")].map((x) => x.getBoundingClientRect()); return r.every((a, i) => i === 0 || a.left >= r[i - 1].right); })());
  ok("install command on the first screen", $(".hero .get").getBoundingClientRect().bottom <= innerHeight);
  ok("default command is short", $("#hero-cmd").textContent === "curl -fsSL https://parseai-yt.github.io/tokenhog/install.sh | sh");
  ok("no horizontal scroll", document.documentElement.scrollWidth <= document.documentElement.clientWidth);
  ok("plain side shows the default hint", getComputedStyle($("#hero-base .t-plain")).display !== "none");
  ok("all themes offered", document.querySelectorAll("#themes .chip").length === Object.keys(CATALOG.themes).length);
  $("#watch").scrollIntoView();
  setTimeout(() => {
    ok("loop starts on cost and arrow is drawn", hl() === "hog" && ($("#arrow-path").getAttribute("d") || "").startsWith("M"));
    setTimeout(() => {
      ok("phrase moves on to the limit", $("#say").textContent === "how much limit I have left" && hl() === "limit");
      $('[data-theme="dracula"]').click();
      $('[data-part="cost"]').click();
      ok("theme pick recolours the page", getComputedStyle(document.documentElement).getPropertyValue("--ok").trim() === CATALOG.themes.dracula.ok);
      ok("session cost part adds $", $("#make-line").textContent.includes("$"));
      ok("command carries the picks", $("#make-cmd").textContent.includes(" -s -- ") && $("#hero-cmd").textContent.includes(" -s -- "));
      $("#install").scrollIntoView();
      setTimeout(() => {
        ok("install prints its result", $("#install-term").textContent.includes("now runs it"));
        ok("no script errors", errs.length === 0);
        window.siteChecks = out.concat(errs.map((e) => "FAIL script error: " + e));
      }, 4500);
    }, 7000);
  }, 3000);
}, 5800);
