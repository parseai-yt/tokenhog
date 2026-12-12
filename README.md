<div align="center">

<img src="docs/logo.svg" alt="" width="72">

# TokenHog

**See what is eating your Claude Code limits, as it happens.**

A status line for Claude Code that shows what each message costs, how much of your 5-hour and weekly limit is left, and which step is the most expensive.

[![ci](https://github.com/parseai-yt/tokenhog/actions/workflows/ci.yml/badge.svg)](https://github.com/parseai-yt/tokenhog/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/parseai-yt/tokenhog)](https://github.com/parseai-yt/tokenhog/releases)
[![license](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[Website](https://parseai-yt.github.io/tokenhog/) · [Install](#install) · [What it shows](#what-it-shows) · [Warnings](#warnings)

<br>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/hero-dark.png">
  <img src="docs/hero-light.png" alt="Claude Code with TokenHog: the line under the prompt shows context used, the 5-hour limit, cost per message, the current task and the most expensive step" width="100%">
</picture>

```sh
curl -fsSL https://parseai-yt.github.io/tokenhog/install.sh | sh
```

Free and open source. Runs locally, sends nothing anywhere. `tokenhog uninstall` puts your old line back.

</div>

## Why TokenHog

- **One quiet line, not a dashboard.** It says nothing when all is well and speaks up when something is not.
- **Finds the expensive step.** Shows which tool call is using the most of your session, like `🔥 Bash npm test payments 21%`.
- **Warns before it costs.** Cost per message, loops and a cold cache, all on by default.
- **Set up in a minute.** Pick a theme and parts [on the website](https://parseai-yt.github.io/tokenhog/), copy one command. `tokenhog uninstall` puts your old line back.

You find out too late that a session went wrong.
Claude reruns the same failing test five times.
You come back from lunch and your next message quietly rewrites a 150k-token cache.
Context fills up and compaction lands in the middle of the work.
TokenHog puts all of that in the one line under your prompt, while it happens.

## Install

```sh
curl -fsSL https://parseai-yt.github.io/tokenhog/install.sh | sh
```

Or pick parts, theme and order on [the website](https://parseai-yt.github.io/tokenhog/) and copy the command it gives you.
Your choices travel with the command.

- macOS and Linux, Intel and Apple silicon.
- One program in `~/.local/bin`, checked against the release checksum before it runs.
- Edits only the `statusLine` key of `~/.claude/settings.json` (or the one in `$CLAUDE_CONFIG_DIR`), and backs that file up first.
- **Already have a status line?** It stays as the first row, with TokenHog below it. `tokenhog install --replace` shows only TokenHog.
- `tokenhog uninstall` puts back exactly what you had. If you changed your status line since installing, it leaves your change alone.
- A symlinked `settings.json`, such as one kept in a dotfiles repo, stays a link.
- The first install also keeps a full copy of your settings as `settings.json.before-tokenhog`.

## What it shows

| Part | It answers |
|---|---|
| `context ▰▰▰▱▱▱▱▱ 38%` | How full is the conversation, and how close is compaction? |
| `5h ▰▰▰▱▱▱▱▱ 41%` | How much of my 5-hour limit is left, and when does it reset? |
| `per msg ▃▂▃▂█ 612k` | How many tokens did each of my messages send? Calm below your average, yellow above it, red for the biggest. |
| `◐ Reproducing the failure ▱▱▱ 0/3` | What is Claude doing, and how far through its to-do list is it? |
| `🔥 Bash npm test payments 24%` | Which step is the most expensive this session? |
| `🔁 Bash looping ×4` | Is something wasting tokens right now? |

Also available: cache timer, model, 7-day limit, session cost, git branch.
When the line is wider than your terminal, the least important parts drop first.

### In a real session

A flaky test, a loop, a fix, a coffee break and a cold cache, as the line shows them:

<img src="docs/demo.gif" alt="TokenHog through a Claude Code session: a flaky test, a loop, a fix, a coffee break, a cold cache" width="100%">

## Warnings

Nothing shows when all is well. When something costs you, one line says so.

| Warning | When it shows | What to do |
|---|---|---|
| `🔁 Bash looping ×4` | The same tool call ran 3 times and keeps failing, or nothing was edited in between | Stop it and point it somewhere else |
| `✖ 4 errors in a row` | Tools keep failing | Step in before the fifth try |
| `⏳ cache cold in 8m` | You have been away and the prompt cache is about to expire | Send something now, or accept the rewrite |
| `❄ cache cold · next msg rewrites 142k` | The cache expired | `/clear` if the next task is new work |
| `⚠ compaction soon` | Context is nearly full | Wrap up or `/compact` on your terms |
| `⚠ 5h limit nearly used` | Most of your 5-hour limit is gone | Check the reset time next to the bar |

## Change it

```sh
tokenhog set theme tokyo-night
tokenhog set parts context,limit,tokens,task,hog,health
tokenhog config      # your settings, and a link to edit them on the website
tokenhog preview     # every theme with sample data
tokenhog top         # what cost the most in your latest session
```

**Themes:** synthwave, tokyo-night, catppuccin, dracula, rose-pine, gruvbox, radiant, neon, aurora, ocean, sunset, nord, mono, daylight.
**Styles:** pills, rounded (needs a Nerd Font), plain.
Settings live in `~/.config/tokenhog/config.json`.

## How it works

Claude Code runs `tokenhog` on every refresh with the session as JSON on standard input.
Context, limits and the cache timer come from that JSON.
Tasks, tools, errors and costs come from the session transcript, which TokenHog reads incrementally.
The first refresh of a long session reads it once, about 140 ms for 15 MB.
Every later refresh reads only the new lines, about 5 ms.

"Most expensive step" weighs each call by Claude's relative prices (output 5, cache write 1.25, input 1, cache read 0.1) and charges a tool for the tokens its result added to the next call.
It is an estimate for spotting the expensive step, not a bill.

## FAQ

**Does it slow Claude Code down?**
No. A redraw takes about 5 ms and it never blocks Claude.

**Does it send my data anywhere?**
No. It makes no network requests. It reads only files Claude Code already writes on your machine.

**What if something breaks?**
The line shows what went wrong instead of disappearing, and `tokenhog uninstall` restores your previous setup.

**Windows?**
Not yet.

## Develop

| Path | What it is |
|---|---|
| `catalog/catalog.json` | Themes, parts, defaults and the demo session, shared by the program and the website |
| `internal/engine/` | Transcript reading, the view, the renderer, the settings.json editor |
| `site/` | The website. `render.js` is a port of the Go renderer |
| `scripts/build-site.sh` | Copy the catalog into the site after editing it |
| `scripts/parity.sh` | Check the website draws exactly what the program draws |
| `scripts/install-check.sh [SHELL]` | Run the installer and uninstall in a throwaway home |
| `scripts/site-check.mjs` | Open the website in headless Chrome and check what a visitor sees |
| `scripts/demo.tape` | Record `docs/demo.gif` with [vhs](https://github.com/charmbracelet/vhs) |
| `scripts/build-release.sh VERSION` | Build release archives and checksums into `dist/` |

```sh
gofmt -l . && go vet ./... && go test -race -count=1 ./... && sh scripts/parity.sh && sh scripts/install-check.sh && node scripts/site-check.mjs
```

Pushing a tag such as `v0.1.0` runs every check, publishes the release, then publishes `site/` to GitHub Pages.
The website only changes with a release, so it never offers a theme or part the released program does not have.

Ideas and bugs: [open an issue](https://github.com/parseai-yt/tokenhog/issues/new).

## License

MIT
