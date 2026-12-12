// Opens the website in headless Chrome at a laptop size and runs the checks
// in scripts/site-check.js: once plainly, and once from a link carrying bad
// settings, which must fall back to the defaults.
//   node scripts/site-check.mjs        CHROME=/path/to/chrome to choose a browser
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const chromePath = process.env.CHROME || ["/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/usr/bin/google-chrome", "/usr/bin/chromium"].find(existsSync);
if (!chromePath) throw new Error("no Chrome found, set CHROME to its path");

const work = mkdtempSync(join(tmpdir(), "tokenhog-site-"));
cpSync(join(root, "site"), work, { recursive: true });
cpSync(join(root, "scripts", "site-check.js"), join(work, "site-check.js"));
const page = join(work, "index.html");
const html = readFileSync(page, "utf8");
if (!/<script src="app\.js[^"]*"><\/script>/.test(html)) throw new Error("index.html no longer loads app.js the way this check expects");
writeFileSync(page, html.replace(/(<script src="app\.js[^"]*"><\/script>)/, '$1<script src="site-check.js"></script>'));

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const port = 9300 + Math.floor(Math.random() * 600);
const chrome = spawn(chromePath, ["--headless=new", "--no-sandbox", `--remote-debugging-port=${port}`, `--user-data-dir=${join(work, ".profile")}`, "about:blank"], { stdio: "ignore", detached: true });

async function connect() {
  for (let i = 0; i < 100; i++) {
    try {
      const list = await (await fetch(`http://127.0.0.1:${port}/json`)).json();
      const tab = list.find((t) => t.type === "page");
      if (tab) {
        const ws = new WebSocket(tab.webSocketDebuggerUrl);
        await new Promise((ok, bad) => { ws.onopen = ok; ws.onerror = bad; });
        return ws;
      }
    } catch (err) {
      if (i === 99) throw err; // Chrome is still starting until then
    }
    await sleep(200);
  }
  throw new Error("Chrome did not open a page");
}

let failed = false;
try {
  const ws = await connect();
  let id = 0;
  const waits = {};
  ws.onmessage = (m) => { const d = JSON.parse(m.data); if (d.id && waits[d.id]) waits[d.id](d); };
  const send = (method, params = {}) => new Promise((r) => { const n = ++id; waits[n] = r; ws.send(JSON.stringify({ id: n, method, params })); });
  await send("Emulation.setDeviceMetricsOverride", { width: 1288, height: 640, deviceScaleFactor: 1, mobile: false });
  const bad = Buffer.from(JSON.stringify({ theme: "constructor", bar_cells: 1e8, warn_at: -5 })).toString("base64url");
  for (const [name, hash] of [["plain", ""], ["bad link", `#c=${bad}`]]) {
    await send("Page.navigate", { url: "about:blank" });
    await send("Page.navigate", { url: `file://${page}${hash}` });
    let lines = null;
    for (let t = 0; t < 60 && !lines; t++) {
      await sleep(1000);
      lines = (await send("Runtime.evaluate", { expression: "window.siteChecks || null", returnByValue: true })).result.result?.value ?? null;
    }
    lines ??= ["FAIL the checks did not finish within 60s"];
    console.log(`\n${name}:`);
    for (const l of lines) console.log("  " + l);
    if (lines.some((l) => !l.startsWith("PASS"))) failed = true;
  }
  ws.close();
} finally {
  const exited = new Promise((r) => chrome.once("exit", r));
  process.kill(-chrome.pid, "SIGKILL"); // the whole group: Chrome's helpers write the profile too
  await exited;
  try {
    rmSync(work, { recursive: true, force: true, maxRetries: 10, retryDelay: 300 });
  } catch (err) {
    // the checks themselves are done, so a leftover temp folder only gets a warning
    console.warn(`could not remove ${work}: ${err.message}`);
  }
}
process.exit(failed ? 1 : 0);
