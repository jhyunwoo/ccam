import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { after, test } from "node:test";

const script = new URL("../scripts/i18n-check.ts", import.meta.url).pathname;
const dirs: string[] = [];
after(() => dirs.forEach((d) => rmSync(d, { recursive: true, force: true })));

const fine = "A description that is long enough for search results, between seventy and 160 wide.";

// A minimal English-only site: pages, messages and the glossary i18n-check reads.
function site(pages: { file: string; title?: string; description?: string }[], hubs: Record<string, string> = {}): string {
  const dir = mkdtempSync(join(tmpdir(), "i18n-check-"));
  dirs.push(dir);
  mkdirSync(join(dir, "i18n"));
  writeFileSync(join(dir, "i18n/glossary.yaml"), "keep: []\n");
  mkdirSync(join(dir, "messages"));
  writeFileSync(join(dir, "messages/en.json"), JSON.stringify({ docs: { hubs } }));
  for (const p of pages) {
    const file = join(dir, "content/en", p.file);
    mkdirSync(dirname(file), { recursive: true });
    writeFileSync(file, `---\ntitle: ${p.title ?? "Page"}\ndescription: ${p.description ?? fine}\nupdated: 2026-11-29\norder: 1\ntranslation: source\n---\n\nBody.\n`);
  }
  return dir;
}

const run = (dir: string, env: Record<string, string> = {}) =>
  spawnSync(process.execPath, [script, "--locale", "en"], { cwd: dir, env: { ...process.env, CHECK_ALL: "", ...env }, encoding: "utf8" });

test("an English description outside 70-160 wide fails", () => {
  const r = run(site([{ file: "docs/a.md", description: "Too short." }]));
  assert.equal(r.status, 1);
  assert.match(r.stderr, /content\/en\/docs\/a\.md: description is 10 wide \(70-160\)/);
});

test("a title too wide for the ' | ccam' suffix fails", () => {
  const r = run(site([{ file: "docs/a.md", title: "x".repeat(54) }]));
  assert.equal(r.status, 1);
  assert.match(r.stderr, /content\/en\/docs\/a\.md: title is 61 wide with " \| ccam" \(max 60\)/);
});

test("a section hub description outside 70-160 wide fails", () => {
  const r = run(site([{ file: "docs/a.md" }], { docs: "Short." }));
  assert.equal(r.status, 1);
  assert.match(r.stderr, /messages\/en\.json: docs\.hubs\.docs is 6 wide \(70-160\)/);
});

test("widths inside the limits pass", () => {
  const r = run(site([{ file: "docs/a.md", title: "x".repeat(53) }], { docs: fine }));
  assert.equal(r.status, 0, r.stderr);
  assert.match(r.stdout, /i18n: ok/);
});

test("CHECK_ALL prints every problem instead of the first 50", () => {
  const dir = site(Array.from({ length: 51 }, (_, i) => ({ file: `docs/p${i}.md`, description: "Too short." })));
  const lines = (s: string) => s.split("\n").filter((l) => l.startsWith("  content/en/")).length;
  assert.equal(lines(run(dir).stderr), 50);
  assert.equal(lines(run(dir, { CHECK_ALL: "1" }).stderr), 51);
});
