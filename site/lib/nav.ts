// The docs sidebar, in reading order: start, the features people use most,
// how ccam works and picks accounts, the features around them, task guides,
// then reference detail.
// Groups only decide where a page is listed; URLs keep their section folder.
// Every English page must appear here exactly once (scripts/check-links.ts).
export const nav = [
  { key: "start", pages: ["docs/install", "docs/quick-start", "docs/skills"] },
  { key: "core", pages: ["features/accounts", "features/launch", "features/usage", "features/next", "features/auto-switch", "features/agent"] },
  { key: "how", pages: ["docs/how-it-works", "docs/account-selection", "features/share"] },
  { key: "more", pages: ["features/shortcuts", "features/folder", "features/dashboard", "features/mcp", "features/migrate", "features/pick", "features/agents", "features/api", "features/ext", "features/doctor", "features/update"] },
  { key: "guides", pages: ["guides/herdr", "guides/multiple-claude-code-accounts", "guides/vs-code", "guides/usage-limit-workflow", "guides/remote-control"] },
  { key: "reference", pages: ["docs/commands", "guides/claude-config-dir", "compare/aliases", "compare/account-switchers", "docs/faq", "docs/privacy"] },
  { key: "blog", pages: ["blog/introducing-ccam"] },
] as const;

export type GroupKey = (typeof nav)[number]["key"];
