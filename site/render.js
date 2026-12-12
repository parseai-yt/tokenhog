// Port of internal/engine/render.go. It writes the same escape codes as the Go
// program, byte for byte (scripts/parity.sh checks), and toHTML turns them into spans.
(function (root) {
  const SPARK = [..."▁▂▃▄▅▆▇█"];

  function rgb(hex) {
    const h = String(hex).replace("#", "");
    if (h.length !== 6) return [255, 255, 255];
    const n = parseInt(h, 16);
    return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
  }
  const hex2 = (n) => n.toString(16).padStart(2, "0");

  function blend(stops, t) {
    t = Math.max(0, Math.min(1, t));
    if (stops.length === 1) return stops[0];
    const pos = t * (stops.length - 1);
    const i = Math.min(Math.floor(pos), stops.length - 2);
    const f = pos - i;
    const a = rgb(stops[i]), b = rgb(stops[i + 1]);
    return "#" + a.map((x, k) => hex2(Math.round(x + (b[k] - x) * f))).join("");
  }

  const ago = (s) =>
    s < 60 ? `${s}s` : s < 3600 ? `${Math.floor(s / 60)}m` : `${Math.floor(s / 3600)}h${String(Math.floor((s % 3600) / 60)).padStart(2, "0")}`;

  const short = (n) =>
    n >= 1e6 ? `${(Math.round(n / 1e5) / 10).toFixed(1)}M` : n >= 1000 ? `${Math.floor((n + 500) / 1000)}k` : String(n);

  function turnRoles(t) {
    const sum = t.reduce((a, b) => a + b, 0);
    const top = Math.max(...t);
    return t.map((n) => (t.length < 3 ? "hit" : n === top ? "alert" : n > sum / t.length ? "warn" : "hit"));
  }

  function clip(text, n) {
    const t = String(text).split(/\s+/).filter(Boolean).join(" ");
    const r = [...t];
    return r.length <= n ? t : r.slice(0, n - 1).join("") + "…";
  }

  function painter(catalog, cfg, phase) {
    const th = catalog.themes[cfg.theme];
    const [full, empty] = catalog.bars[cfg.bar];
    const hex = (role) => (role.startsWith("#") ? role : th[role] || th.text);
    const code = (role, layer) => `\x1b[${layer};2;${rgb(hex(role)).join(";")}m`;
    const paint = (role, text) => code(role, 38) + text + "\x1b[39m";
    const stop = (stops, t) =>
      cfg.shimmer && stops.length > 1 ? blend([...stops, stops[0]], (t + phase) % 1) : blend(stops, t);
    const glow = (text, stops) => {
      const r = [...text];
      const n = Math.max(1, r.length - 1);
      return r.map((ch, i) => paint(stop(stops, i / n), ch)).join("");
    };
    const bar = (pct, cells) => {
      pct = Math.max(0, Math.min(100, pct));
      const filled = Math.round((pct / 100) * cells);
      let s = "";
      for (let i = 0; i < filled; i++) s += paint(stop(th.gradient, i / Math.max(1, cells - 1)), full);
      if (filled < cells) s += paint("empty", empty.repeat(cells - filled));
      return s;
    };
    const level = (n) => (n >= cfg.alert_at ? "alert" : n >= cfg.warn_at ? "warn" : "ok");
    const meter = (label, n, extra) => paint("label", label) + " " + bar(n, cfg.bar_cells) + " " + paint(level(n), `${n}%`) + extra;

    function part(id, v) {
      switch (id) {
        case "model":
          return v.model ? paint(v.family || "text", "◆ ") + glow(v.model, th.title) : "";
        case "branch":
          return v.branch ? paint("dim", "⎇ ") + paint("text", v.branch) : "";
        case "context":
          return v.ctx == null ? "" : meter("context", v.ctx, "");
        case "limit":
          if (v.limit == null) return "";
          return meter("5h", v.limit, v.limit >= cfg.warn_at && v.reset > 0 ? paint("dim", " resets " + ago(v.reset)) : "");
        case "week":
          return v.week == null ? "" : meter("7d", v.week, "");
        case "cost":
          return v.cost == null ? "" : paint("label", "cost") + " " + paint("text", "$" + v.cost.toFixed(2));
        case "cache": {
          const c = v.cache;
          if (!c) return "";
          if (!c.warm) return paint("label", "cache") + " " + paint("alert", "❄ cold");
          const share = c.left / c.ttl;
          return paint("label", "cache") + " " + paint(share < 0.1 ? "alert" : share < 0.3 ? "warn" : "ok", "⏱ " + ago(c.left));
        }
        case "task": {
          const t = v.task;
          if (!t || !t.total) return "";
          let mark = paint("dim", "○"), text = clip(t.text, 28);
          if (t.active) mark = paint("warn", "◐");
          else if (t.done === t.total) (mark = paint("ok", "✔")), (text = "all done");
          return mark + " " + paint("text", text) + " " + bar((t.done / t.total) * 100, Math.min(t.total, 8)) + " " + paint("dim", `${t.done}/${t.total}`);
        }
        case "tokens": {
          const t = v.turns;
          if (!t || !t.length) return "";
          const roles = turnRoles(t);
          const top = Math.max(...t);
          const chart = t.map((n, i) => paint(roles[i], SPARK[top > 0 ? Math.min(7, Math.floor((n / top) * 7)) : 0])).join("");
          const last = t.length - 1;
          return paint("label", "per msg") + " " + chart + " " + paint(roles[last], short(t[last]));
        }
        case "hog":
          return v.hog ? paint("miss", "🔥 ") + glow(clip(v.hog.label, 30), [th.miss, th.alert]) + " " + paint("warn", `${v.hog.pct}%`) : "";
        case "health": {
          const p = v.problems || [];
          if (!p.length) return "";
          return paint(p[0].level, p[0].text) + (p.length > 1 ? paint("dim", ` +${p.length - 1}`) : "");
        }
      }
      return "";
    }

    function join(parts) {
      if (cfg.style === "pills" || cfg.style === "rounded") {
        const bg = code("pill", 48);
        const [l, r] = cfg.style === "rounded" ? [paint("pill", "\ue0b6"), paint("pill", "\ue0b4")] : ["", ""];
        return parts.map((s) => l + bg + " " + s + bg + " \x1b[0m" + r).join(" ");
      }
      return parts.join(paint("sep", "  │  "));
    }

    const drawn = (v) => cfg.parts.map((id) => part(id, v)).filter(Boolean);
    return {
      render: (v) => join(drawn(v)),
      pieces: (v) => drawn(v).map((s) => join([s])),
      ids: (v) => cfg.parts.filter((id) => part(id, v)),
      sep: () => paint("sep", "│"),
    };
  }

  function render(catalog, cfg, view, phase = 0) {
    return painter(catalog, cfg, phase).render(view);
  }

  // toHTMLWrapped draws each part as its own unbreakable piece, so a narrow
  // window wraps the line between parts instead of cutting it off.
  function pieceList(catalog, cfg, view, phase = 0) {
    const p = painter(catalog, cfg, phase);
    const rounded = cfg.style === "rounded";
    const ids = p.ids(view);
    return p.pieces(view).map((s, i) => ({
      id: ids[i],
      rounded,
      html: toHTML(rounded ? s.replace(/\x1b\[38;2;[0-9;]*m[\ue0b4\ue0b6]\x1b\[39m/g, "") : s),
    }));
  }

  // toHTMLWrapped draws each part as its own unbreakable piece, so a narrow
  // window wraps the line between parts instead of cutting it off.
  function toHTMLWrapped(catalog, cfg, view, phase = 0) {
    const sep = cfg.style === "plain" ? `<span class="piece-sep">${toHTML(painter(catalog, cfg, phase).sep())}</span>` : "";
    const bg = catalog.themes[cfg.theme].pill;
    return pieceList(catalog, cfg, view, phase)
      .map((x) => `<span class="piece${x.rounded ? " rounded" : ""}"${x.rounded ? ` style="background:${bg}"` : ""}>${x.html}</span>`)
      .join(sep);
  }

  const esc = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");

  // toHTML turns the escape codes render writes into coloured spans.
  function toHTML(ansi) {
    let fg = null, bg = null, out = "";
    const re = /\x1b\[([0-9;]*)m/g;
    let last = 0, m;
    const emit = (text) => {
      if (!text) return;
      const style = (fg ? `color:${fg};` : "") + (bg ? `background:${bg};` : "");
      out += style ? `<span style="${style}">${esc(text)}</span>` : esc(text);
    };
    while ((m = re.exec(ansi))) {
      emit(ansi.slice(last, m.index));
      last = re.lastIndex;
      const p = m[1].split(";").map(Number);
      if (p[0] === 0) fg = bg = null;
      else if (p[0] === 39) fg = null;
      else if (p[0] === 38 && p[1] === 2) fg = `rgb(${p[2]},${p[3]},${p[4]})`;
      else if (p[0] === 48 && p[1] === 2) bg = `rgb(${p[2]},${p[3]},${p[4]})`;
    }
    emit(ansi.slice(last));
    return out;
  }

  function shareCode(cfg) {
    const ordered = {
      theme: cfg.theme, style: cfg.style, bar: cfg.bar, shimmer: cfg.shimmer, color: cfg.color,
      parts: cfg.parts, bar_cells: cfg.bar_cells, warn_at: cfg.warn_at, alert_at: cfg.alert_at,
    };
    const bytes = new TextEncoder().encode(JSON.stringify(ordered));
    let bin = "";
    bytes.forEach((b) => (bin += String.fromCharCode(b)));
    return btoa(bin).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  }

  function readCode(code) {
    const b64 = code.replace(/-/g, "+").replace(/_/g, "/");
    const bin = atob(b64 + "===".slice((b64.length + 3) % 4));
    return JSON.parse(new TextDecoder().decode(Uint8Array.from(bin, (c) => c.charCodeAt(0))));
  }

  const api = { render, toHTML, toHTMLWrapped, pieceList, shareCode, readCode, blend, short, turnRoles };
  if (typeof module !== "undefined") module.exports = api;
  else root.Tokenhog = api;
})(this);
