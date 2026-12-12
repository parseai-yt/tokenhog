// Prints every demo frame with the website's renderer, for scripts/parity.sh.
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
const require = createRequire(import.meta.url);
const { render } = require("../site/render.js");
const catalog = JSON.parse(readFileSync(new URL("../catalog/catalog.json", import.meta.url)));
const cfg = { ...catalog.defaults, ...JSON.parse(process.argv[2] || "{}") };
for (const f of catalog.demo) console.log(render(catalog, cfg, f.view, 0));
