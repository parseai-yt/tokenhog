// Plays the demo session in a terminal, each status line drawn by the real
// tokenhog binary. Used by scripts/demo.tape to record docs/demo.gif.
//   node scripts/demo.mjs [path/to/tokenhog] [settings JSON]
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";

const bin = process.argv[2] || "./build/tokenhog";
const cfg = process.argv[3] ? [process.argv[3]] : [];
const lines = execFileSync(bin, ["demo-ansi", ...cfg], { encoding: "utf8" }).trimEnd().split("\n");
const demo = JSON.parse(readFileSync(new URL("../catalog/catalog.json", import.meta.url))).demo;

const dim = (s) => `\x1b[2m${s}\x1b[22m`;
const mark = { tool: "\x1b[37m⏺\x1b[39m", ok: "\x1b[32m⏺\x1b[39m", err: "\x1b[31m⏺\x1b[39m", dim: dim("⏺") };
const rule = dim("─".repeat(Math.min(process.stdout.columns || 100, 160)));
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

let said = "";
for (let i = 0; i < demo.length; i++) {
  const f = demo[i];
  const shown = [];
  for (const [kind, text] of f.say) {
    if (kind === "you") said = text;
    else shown.push(`${mark[kind] || mark.tool} ${kind === "dim" ? dim(text) : text}`);
  }
  const out = [
    "",
    dim(`  ${i + 1}/${demo.length}  ${f.title}`),
    "",
    ...shown.slice(-3).map((s) => "  " + s),
    ...Array(3 - Math.min(3, shown.length)).fill(""),
    rule,
    `\x1b[35m>\x1b[39m ${said}`,
    rule,
    lines[i],
    `  \x1b[33m▸▸ auto mode on\x1b[39m ${dim("(shift+tab to cycle)")}`,
  ];
  process.stdout.write("\x1b[?25l\x1b[2J\x1b[H" + out.join("\n") + "\n");
  await sleep(2600);
}
