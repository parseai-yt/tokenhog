window.CATALOG = {
 "name": "tokenhog",
 "parts": [
  {
   "id": "context",
   "group": "room",
   "name": "Context",
   "about": "How full the conversation is, so you know when compaction is coming"
  },
  {
   "id": "limit",
   "group": "room",
   "name": "5-hour limit",
   "about": "How much of your plan's 5-hour limit is used, with the reset time when it gets high"
  },
  {
   "id": "tokens",
   "group": "waste",
   "name": "Tokens per message",
   "about": "One bar per message you send: tokens sent to the model to answer it. Calm when below your average, yellow above it, red for the biggest"
  },
  {
   "id": "task",
   "group": "progress",
   "name": "Task",
   "about": "The to-do item Claude is on and how far through the list it is"
  },
  {
   "id": "hog",
   "group": "waste",
   "name": "Most expensive step",
   "about": "The file, command or tool that has cost the most this session"
  },
  {
   "id": "health",
   "group": "waste",
   "name": "Warnings",
   "about": "One warning when tokens are being wasted: a loop, repeated errors, a cold cache, compaction, the limit"
  },
  {
   "id": "cache",
   "group": "waste",
   "name": "Cache timer",
   "about": "Minutes until the prompt cache goes cold and your next message pays full price"
  },
  {
   "id": "model",
   "group": "progress",
   "name": "Model",
   "about": "Which model is answering"
  },
  {
   "id": "week",
   "group": "room",
   "name": "7-day limit",
   "about": "How much of your weekly limit is used"
  },
  {
   "id": "cost",
   "group": "room",
   "name": "Session cost",
   "about": "Cost so far: real money on an API key, an estimate on a plan"
  },
  {
   "id": "branch",
   "group": "progress",
   "name": "Git branch",
   "about": "The branch of the folder Claude is working in"
  }
 ],
 "bars": {
  "blocks": [
   "▰",
   "▱"
  ],
  "line": [
   "━",
   "─"
  ],
  "dots": [
   "●",
   "○"
  ],
  "shade": [
   "█",
   "░"
  ]
 },
 "styles": {
  "pills": "Each part on its own background",
  "rounded": "Rounded pills, needs a Nerd Font in your terminal",
  "plain": "Parts separated by thin lines"
 },
 "defaults": {
  "theme": "synthwave",
  "style": "pills",
  "bar": "blocks",
  "shimmer": true,
  "color": "auto",
  "parts": [
   "context",
   "limit",
   "tokens",
   "task",
   "hog",
   "health"
  ],
  "bar_cells": 8,
  "warn_at": 60,
  "alert_at": 80
 },
 "themes": {
  "synthwave": {
   "opus": "#ff7edb",
   "sonnet": "#72f1b8",
   "haiku": "#fede5d",
   "label": "#b6b1d4",
   "text": "#fdfdfd",
   "dim": "#848bbd",
   "sep": "#495495",
   "empty": "#3b2d55",
   "ok": "#72f1b8",
   "warn": "#fede5d",
   "alert": "#fe4450",
   "hit": "#36f9f6",
   "miss": "#ff8b39",
   "pill": "#241b2f",
   "gradient": [
    "#36f9f6",
    "#ff7edb",
    "#ff8b39",
    "#fede5d"
   ],
   "title": [
    "#ff7edb",
    "#ff8b39",
    "#fede5d"
   ]
  },
  "tokyo-night": {
   "opus": "#bb9af7",
   "sonnet": "#7aa2f7",
   "haiku": "#9ece6a",
   "label": "#7aa2f7",
   "text": "#c0caf5",
   "dim": "#565f89",
   "sep": "#3b4261",
   "empty": "#3b4261",
   "ok": "#9ece6a",
   "warn": "#e0af68",
   "alert": "#f7768e",
   "hit": "#7dcfff",
   "miss": "#ff9e64",
   "pill": "#24283b",
   "gradient": [
    "#7dcfff",
    "#7aa2f7",
    "#bb9af7",
    "#f7768e"
   ],
   "title": [
    "#7aa2f7",
    "#bb9af7"
   ]
  },
  "catppuccin": {
   "opus": "#cba6f7",
   "sonnet": "#89b4fa",
   "haiku": "#a6e3a1",
   "label": "#89b4fa",
   "text": "#cdd6f4",
   "dim": "#7f849c",
   "sep": "#45475a",
   "empty": "#45475a",
   "ok": "#a6e3a1",
   "warn": "#f9e2af",
   "alert": "#f38ba8",
   "hit": "#94e2d5",
   "miss": "#fab387",
   "pill": "#313244",
   "gradient": [
    "#94e2d5",
    "#89b4fa",
    "#cba6f7",
    "#f5c2e7",
    "#f38ba8"
   ],
   "title": [
    "#cba6f7",
    "#f5c2e7"
   ]
  },
  "dracula": {
   "opus": "#bd93f9",
   "sonnet": "#8be9fd",
   "haiku": "#50fa7b",
   "label": "#8be9fd",
   "text": "#f8f8f2",
   "dim": "#6272a4",
   "sep": "#6272a4",
   "empty": "#565a70",
   "ok": "#50fa7b",
   "warn": "#f1fa8c",
   "alert": "#ff5555",
   "hit": "#8be9fd",
   "miss": "#ffb86c",
   "pill": "#44475a",
   "gradient": [
    "#50fa7b",
    "#8be9fd",
    "#bd93f9",
    "#ff79c6"
   ],
   "title": [
    "#bd93f9",
    "#ff79c6"
   ]
  },
  "rose-pine": {
   "opus": "#c4a7e7",
   "sonnet": "#9ccfd8",
   "haiku": "#31748f",
   "label": "#9ccfd8",
   "text": "#e0def4",
   "dim": "#6e6a86",
   "sep": "#403d52",
   "empty": "#403d52",
   "ok": "#9ccfd8",
   "warn": "#f6c177",
   "alert": "#eb6f92",
   "hit": "#9ccfd8",
   "miss": "#f6c177",
   "pill": "#26233a",
   "gradient": [
    "#31748f",
    "#9ccfd8",
    "#c4a7e7",
    "#ebbcba",
    "#eb6f92"
   ],
   "title": [
    "#c4a7e7",
    "#ebbcba"
   ]
  },
  "gruvbox": {
   "opus": "#d3869b",
   "sonnet": "#83a598",
   "haiku": "#b8bb26",
   "label": "#83a598",
   "text": "#ebdbb2",
   "dim": "#928374",
   "sep": "#504945",
   "empty": "#504945",
   "ok": "#b8bb26",
   "warn": "#fabd2f",
   "alert": "#fb4934",
   "hit": "#8ec07c",
   "miss": "#fe8019",
   "pill": "#3c3836",
   "gradient": [
    "#b8bb26",
    "#fabd2f",
    "#fe8019",
    "#fb4934"
   ],
   "title": [
    "#fabd2f",
    "#fe8019"
   ]
  },
  "radiant": {
   "opus": "#c084fc",
   "sonnet": "#60a5fa",
   "haiku": "#34d399",
   "label": "#94a3b8",
   "text": "#e2e8f0",
   "dim": "#64748b",
   "sep": "#334155",
   "empty": "#2a3548",
   "ok": "#34d399",
   "warn": "#fbbf24",
   "alert": "#fb7185",
   "hit": "#22d3ee",
   "miss": "#f59e0b",
   "pill": "#0f172a",
   "gradient": [
    "#22d3ee",
    "#818cf8",
    "#c084fc",
    "#f472b6"
   ],
   "title": [
    "#22d3ee",
    "#c084fc",
    "#f472b6"
   ]
  },
  "neon": {
   "opus": "#ff4ecd",
   "sonnet": "#00e5ff",
   "haiku": "#39ff14",
   "label": "#7df9ff",
   "text": "#f5f5ff",
   "dim": "#8a8ab0",
   "sep": "#3a1d5c",
   "empty": "#2e1a4a",
   "ok": "#39ff14",
   "warn": "#ffe600",
   "alert": "#ff3864",
   "hit": "#00e5ff",
   "miss": "#ff9f1c",
   "pill": "#14051f",
   "gradient": [
    "#39ff14",
    "#00e5ff",
    "#ff4ecd",
    "#ff3864"
   ],
   "title": [
    "#00e5ff",
    "#ff4ecd"
   ]
  },
  "aurora": {
   "opus": "#af87ff",
   "sonnet": "#5fafff",
   "haiku": "#87d787",
   "label": "#87afaf",
   "text": "#d0d0d0",
   "dim": "#6c6c6c",
   "sep": "#444444",
   "empty": "#3a3a3a",
   "ok": "#5fd787",
   "warn": "#ffd700",
   "alert": "#ff5f5f",
   "hit": "#5fd7d7",
   "miss": "#ffaf00",
   "pill": "#262626",
   "gradient": [
    "#00d787",
    "#5fd787",
    "#87d787",
    "#d7d700",
    "#ffd700",
    "#ffaf00",
    "#ff8700",
    "#ff5f5f"
   ],
   "title": [
    "#af87ff",
    "#5fafff"
   ]
  },
  "ocean": {
   "opus": "#afafff",
   "sonnet": "#87d7ff",
   "haiku": "#87ffff",
   "label": "#5f87af",
   "text": "#afd7ff",
   "dim": "#5f5f87",
   "sep": "#005f87",
   "empty": "#303030",
   "ok": "#5fd7d7",
   "warn": "#ffd787",
   "alert": "#ff8787",
   "hit": "#5fafff",
   "miss": "#ffaf87",
   "pill": "#1c1c1c",
   "gradient": [
    "#008787",
    "#00afaf",
    "#00d7d7",
    "#5fd7ff",
    "#87d7ff",
    "#afd7ff",
    "#d7d7ff",
    "#ffd7ff"
   ],
   "title": [
    "#00d7d7",
    "#87d7ff"
   ]
  },
  "sunset": {
   "opus": "#ff87ff",
   "sonnet": "#ffaf87",
   "haiku": "#d7d787",
   "label": "#d787af",
   "text": "#ffd7d7",
   "dim": "#af8787",
   "sep": "#875f5f",
   "empty": "#3a3a3a",
   "ok": "#d7d787",
   "warn": "#ffaf5f",
   "alert": "#ff005f",
   "hit": "#ffafaf",
   "miss": "#ff8700",
   "pill": "#262626",
   "gradient": [
    "#875fff",
    "#af5fff",
    "#d75fff",
    "#ff5fff",
    "#ff5faf",
    "#ff875f",
    "#ffaf5f",
    "#ffd75f"
   ],
   "title": [
    "#ff5fff",
    "#ffaf5f"
   ]
  },
  "nord": {
   "opus": "#af87af",
   "sonnet": "#87afd7",
   "haiku": "#87af87",
   "label": "#8787af",
   "text": "#d7d7ff",
   "dim": "#5f5f87",
   "sep": "#5f5f5f",
   "empty": "#444444",
   "ok": "#87af87",
   "warn": "#d7af5f",
   "alert": "#d75f5f",
   "hit": "#87afaf",
   "miss": "#d7875f",
   "pill": "#303030",
   "gradient": [
    "#5f8787",
    "#5f87af",
    "#5f87d7",
    "#87afaf",
    "#87afd7",
    "#afd7d7",
    "#d7af5f",
    "#d7875f"
   ],
   "title": [
    "#87afd7",
    "#afd7d7"
   ]
  },
  "mono": {
   "opus": "#eeeeee",
   "sonnet": "#eeeeee",
   "haiku": "#eeeeee",
   "label": "#808080",
   "text": "#d0d0d0",
   "dim": "#6c6c6c",
   "sep": "#444444",
   "empty": "#3a3a3a",
   "ok": "#bcbcbc",
   "warn": "#ffd700",
   "alert": "#ff5f5f",
   "hit": "#bcbcbc",
   "miss": "#ffd700",
   "pill": "#262626",
   "gradient": [
    "#808080",
    "#8a8a8a",
    "#949494",
    "#9e9e9e",
    "#a8a8a8",
    "#b2b2b2",
    "#bcbcbc",
    "#c6c6c6"
   ],
   "title": [
    "#eeeeee"
   ]
  },
  "daylight": {
   "opus": "#7c3aed",
   "sonnet": "#2563eb",
   "haiku": "#15803d",
   "label": "#5b4f8a",
   "text": "#2a2238",
   "dim": "#6b6580",
   "sep": "#c8c2d6",
   "empty": "#d6d1e2",
   "ok": "#15803d",
   "warn": "#b45309",
   "alert": "#d1345b",
   "hit": "#0e7490",
   "miss": "#c2410c",
   "pill": "#ece8f3",
   "gradient": [
    "#0e7490",
    "#7c3aed",
    "#c026d3",
    "#d1345b"
   ],
   "title": [
    "#7c3aed",
    "#c026d3"
   ],
   "light": true,
   "term": "#faf8fc"
  }
 },
 "demo": [
  {
   "title": "You ask",
   "say": [
    [
     "you",
     "fix the flaky payment retry test"
    ]
   ],
   "view": {
    "model": "Opus 5.5",
    "family": "opus",
    "branch": "fix/retry",
    "ctx": 9,
    "limit": 18,
    "week": 6,
    "cost": 0.42,
    "cache": {
     "warm": true,
     "left": 3540,
     "ttl": 3600
    },
    "turns": [
     180000,
     95000,
     210000,
     120000,
     41000
    ]
   }
  },
  {
   "title": "Claude plans and reads",
   "say": [
    [
     "tool",
     "TodoWrite  3 steps"
    ],
    [
     "tool",
     "Read  payments/retry.py"
    ],
    [
     "tool",
     "Read  tests/test_retry.py"
    ]
   ],
   "view": {
    "model": "Opus 5.5",
    "family": "opus",
    "branch": "fix/retry",
    "ctx": 21,
    "limit": 24,
    "week": 7,
    "cost": 1.1,
    "cache": {
     "warm": true,
     "left": 3480,
     "ttl": 3600
    },
    "task": {
     "text": "Reproducing the failure",
     "done": 0,
     "total": 3,
     "active": true
    },
    "hog": {
     "label": "Read retry.py",
     "pct": 9
    },
    "turns": [
     180000,
     95000,
     210000,
     120000,
     196000
    ]
   }
  },
  {
   "title": "It starts looping",
   "say": [
    [
     "err",
     "Bash  npm test payments   ✖ exit 1"
    ],
    [
     "err",
     "Bash  npm test payments   ✖ exit 1"
    ],
    [
     "err",
     "Bash  npm test payments   ✖ exit 1"
    ],
    [
     "err",
     "Bash  npm test payments   ✖ exit 1"
    ]
   ],
   "view": {
    "model": "Opus 5.5",
    "family": "opus",
    "branch": "fix/retry",
    "ctx": 38,
    "limit": 41,
    "week": 9,
    "cost": 2.85,
    "cache": {
     "warm": true,
     "left": 3420,
     "ttl": 3600
    },
    "task": {
     "text": "Reproducing the failure",
     "done": 0,
     "total": 3,
     "active": true
    },
    "hog": {
     "label": "Bash npm test payments",
     "pct": 24
    },
    "problems": [
     {
      "level": "alert",
      "text": "🔁 Bash looping ×4"
     },
     {
      "level": "alert",
      "text": "✖ 4 errors in a row"
     }
    ],
    "turns": [
     180000,
     95000,
     210000,
     120000,
     612000
    ]
   }
  },
  {
   "title": "You step in, it fixes it",
   "say": [
    [
     "you",
     "stop, the clock is mocked wrong, look at conftest"
    ],
    [
     "tool",
     "Edit  conftest.py"
    ],
    [
     "ok",
     "Bash  npm test payments   ✔ 42 passed"
    ]
   ],
   "view": {
    "model": "Opus 5.5",
    "family": "opus",
    "branch": "fix/retry",
    "ctx": 47,
    "limit": 52,
    "week": 10,
    "cost": 3.41,
    "cache": {
     "warm": true,
     "left": 3360,
     "ttl": 3600
    },
    "task": {
     "text": "Adding a regression test",
     "done": 2,
     "total": 3,
     "active": true
    },
    "hog": {
     "label": "Bash npm test payments",
     "pct": 21
    },
    "turns": [
     180000,
     95000,
     210000,
     120000,
     612000,
     240000
    ]
   }
  },
  {
   "title": "You get coffee",
   "say": [
    [
     "dim",
     "… 52 minutes idle"
    ]
   ],
   "view": {
    "model": "Opus 5.5",
    "family": "opus",
    "branch": "fix/retry",
    "ctx": 47,
    "limit": 52,
    "week": 10,
    "cost": 3.41,
    "cache": {
     "warm": true,
     "left": 480,
     "ttl": 3600
    },
    "task": {
     "text": "Adding a regression test",
     "done": 2,
     "total": 3,
     "active": true
    },
    "hog": {
     "label": "Bash npm test payments",
     "pct": 21
    },
    "problems": [
     {
      "level": "warn",
      "text": "⏳ cache cold in 8m"
     }
    ],
    "turns": [
     180000,
     95000,
     210000,
     120000,
     612000,
     240000
    ]
   }
  },
  {
   "title": "The cache goes cold",
   "say": [
    [
     "dim",
     "… 61 minutes idle"
    ]
   ],
   "view": {
    "model": "Opus 5.5",
    "family": "opus",
    "branch": "fix/retry",
    "ctx": 47,
    "limit": 52,
    "week": 10,
    "cost": 3.41,
    "cache": {
     "warm": false,
     "left": 0,
     "ttl": 3600
    },
    "task": {
     "text": "Adding a regression test",
     "done": 2,
     "total": 3,
     "active": true
    },
    "hog": {
     "label": "Bash npm test payments",
     "pct": 21
    },
    "problems": [
     {
      "level": "alert",
      "text": "❄ cache cold · next msg rewrites 142k"
     }
    ],
    "turns": [
     180000,
     95000,
     210000,
     120000,
     612000,
     240000
    ]
   }
  },
  {
   "title": "Long session, near the edge",
   "say": [
    [
     "you",
     "great, now update the docs"
    ],
    [
     "tool",
     "Write  docs/payments.md"
    ]
   ],
   "view": {
    "model": "Opus 5.5",
    "family": "opus",
    "branch": "fix/retry",
    "ctx": 86,
    "limit": 83,
    "reset": 4320,
    "week": 31,
    "cost": 7.92,
    "cache": {
     "warm": true,
     "left": 3540,
     "ttl": 3600
    },
    "task": {
     "text": "all done",
     "done": 3,
     "total": 3,
     "active": false
    },
    "hog": {
     "label": "Bash npm test payments",
     "pct": 17
    },
    "problems": [
     {
      "level": "alert",
      "text": "⚠ 5h limit nearly used"
     },
     {
      "level": "alert",
      "text": "⚠ compaction soon"
     },
     {
      "level": "warn",
      "text": "↻ cache rebuilt +142k"
     }
    ],
    "turns": [
     180000,
     95000,
     210000,
     120000,
     612000,
     240000,
     310000,
     820000
    ]
   }
  }
 ],
 "groups": {
  "room": "Room left",
  "waste": "Token waste",
  "progress": "Where it is"
 }
};
