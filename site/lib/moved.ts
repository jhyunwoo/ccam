// Pages merged into another page. The old address of each, in every
// language, redirects to the new one (scripts/finalize.ts, checked by
// scripts/check-static.ts), so links and search results keep working.
export const moved: { from: string; to: string }[] = [
  { from: "docs/usage-limits", to: "features/usage" },
  { from: "docs/sharing", to: "features/share" },
];
