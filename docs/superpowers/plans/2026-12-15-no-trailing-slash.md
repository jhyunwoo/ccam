# Site Addresses Without the Trailing Slash Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every ccam.dev page address drops its trailing slash (`/ko`, `/ko/features/dashboard`), and every old address reaches the new one with one 301.

**Architecture:** Built files stay `<path>/index.html`. Cloudflare serves them at the slash-less address (`html_handling: "drop-trailing-slash"`), the path helpers and the few hand-written paths drop the slash, and `scripts/finalize.ts` writes `/<path>/ /<path> 301` for every page instead of the reverse. The build checks pin the new form before the code changes.

**Tech Stack:** vinext static export (Next.js APIs), Node build/check scripts, Cloudflare Workers Static Assets, Playwright; Go for `ccam doctor`.

**Spec:** docs/superpowers/specs/2026-12-15-no-trailing-slash-design.md

## Global Constraints

- Site rules (site/CLAUDE.md): Next.js public APIs only; every page generated at build time; no React client components; write the check first, then make the pages pass it.
- Program output stays English (CLAUDE.md); the doctor line changes only its URL.
- `/` stays `/`; `/en/` and `/en` keep redirecting to `/`; `.md` copies keep their addresses.
- `_redirects`: static rules before the first splat; at most 2000 static rules (check-static enforces it).
- Before push: `scripts/ci.sh`. Deploy only with `scripts/site.sh` from a clean `main` equal to `origin/main`. No release.

## Review Focus

- An old address with the slash (page, section hub, landing page, a merged page from `lib/moved.ts`) reaches its new address in exactly one 301: no chain through another redirect, no loop.
- `/<path>#<id>` links from content and search results land on the heading.
- `/ko` serves the Korean landing page, its Markdown alternate `/ko/index.md` exists, and `/` is unchanged.
- A section hub (`/ko/features`) and a page under it (`/ko/features/dashboard`) are both served with 200.
- Non-page paths (`/install.sh`, `/latest`, `/og/*.png`, `/sitemap-index.xml`, `/llms.txt`, `/ko/features/dashboard.md`) behave as before.

---

### Task 1: The site's addresses drop the trailing slash

**Files:**
- Checks first: `site/scripts/check-links.ts`, `site/scripts/check-static.ts`, `site/tests/site.spec.ts`
- Modify: `site/lib/paths.ts`, `site/lib/seo.ts`, `site/app/[locale]/changelog/page.tsx`, `site/app/[locale]/languages/page.tsx`, `site/components/Shell.tsx`, `site/scripts/lib.ts`, `site/scripts/finalize.ts`, `site/scripts/serve.ts`, `site/deploy/wrangler.jsonc`, `site/next.config.mjs` (comment only), `docs/site-decisions.md`

**Interfaces:**
- Produces: `homePath("en") === "/"`, `homePath("ko") === "/ko"`, `pagePath("ko", "features") === "/ko/features"`, `pagePath("ko", "features", "dashboard") === "/ko/features/dashboard"`.

- [ ] **Step 1: Write the failing checks**

`check-links.ts`:
- An internal `href` whose path (before `#`/`?`) ends with `/` and is not `/` is an error: `` `${file}: href=${url} ends with /` ``.
- The `#fragment` check runs when `htmlFile(path)` exists (not when the path ends with `/`).
- `ok(path)` accepts a path only when it is a file or a folder with `index.html`.

`check-static.ts`, for every built `<dir>/index.html` except the root, `en` and `404`:
- the static rules contain `/<dir>/ /<dir> 301`, else `` `_redirects lacks /${dir}/ /${dir} 301` ``;
- they do not contain `/<dir> /<dir>/ 301`, else `` `_redirects sends /${dir} back to /${dir}/ (a loop)` ``.

Merged pages expect `/<code>/<from>/ /<code>/<to> 301`, `/<code>/<from> /<code>/<to> 301` and `/<code>/<from>.md /<code>/<to>.md 301`.

`tests/site.spec.ts`, new test:

```ts
test("an old address with the slash moves to the one without it in one step", async ({ request }) => {
  for (const [from, to] of [["/ko/", "/ko"], ["/ko/features/", "/ko/features"], ["/en/docs/install/", "/en/docs/install"], ["/ko/docs/sharing/", "/ko/features/share"], ["/ko/docs/sharing", "/ko/features/share"], ["/en/", "/"]]) {
    const res = await request.get(from, { maxRedirects: 0 });
    expect(res.status(), from).toBe(301);
    expect(res.headers().location, from).toBe(to);
  }
  for (const path of ["/ko", "/ko/features", "/ko/features/dashboard", "/ko/index.md", "/ko/features/dashboard.md"]) {
    expect((await request.get(path, { maxRedirects: 0 })).status(), path).toBe(200);
  }
});
```

- [ ] **Step 2: Run the checks on the current build to see them fail**

Run: `cd site && node scripts/check-links.ts; node scripts/check-static.ts; pnpm exec playwright test -g "old address" --project light`
Expected:
- check-links: FAIL, `... ends with /`.
- check-static: FAIL, `_redirects lacks /ko/ /ko 301` and `sends /ko back to /ko/`.
- Playwright: FAIL, `/ko/` gives 200 or a 307 rather than a 301 to `/ko`.

- [ ] **Step 3: Make the site pass**

- `lib/paths.ts`: `homePath` and `pagePath` without the trailing slash (Interfaces above).
- `lib/seo.ts` `markdownAlternate`:
  - Pages match `^/<locale>/<section>/<slug>$` → `/<locale>/<section>/<slug>.md`.
  - Landing pages map `/` → `/index.md` and `/<locale>` → `/<locale>/index.md`.
- Hand-written `/${x}/changelog/` and `/${x}/languages/` become `/${x}/changelog` and `/${x}/languages`. They are in the changelog page, the languages page, `scripts/lib.ts` `routes()` and the footer in `Shell.tsx`.
- `scripts/finalize.ts`:
  - Each page rule becomes `/${dir}/ /${dir} 301`.
  - Merged-page targets lose their slash.
  - The comment says `drop-trailing-slash` answers with a 307, so these are the permanent redirects.
- `deploy/wrangler.jsonc`: `"html_handling": "drop-trailing-slash"`. The comment says the files stay `<path>/index.html` and are served at `<path>`.
- `next.config.mjs`: keep `trailingSlash: true` and add a comment that it only makes the export write `<path>/index.html`.
  - If the built canonical tags still end with `/` (check-hreflang fails), log a ruling and decide.
- `scripts/serve.ts`: copies drop-trailing-slash.
  - `/x/` → 307 to `/x` when `x/index.html` exists (not for `/`).
  - `/x` serves `x/index.html` with 200.
  - Fix the header comment to match.
- `tests/site.spec.ts`: update the existing slash paths to the new form.
  - `pages()` returns `${path}`.
  - The banner test's locale regex becomes `^\/(ko|ja|de|es)$` and takes the language with `slice(1)`.
  - The pager `href` becomes `/en/features/accounts`.
  - The search URL regex becomes `\/[a-z-]+#`.
  - The 404 test uses `/en/docs/nope`.
- `docs/site-decisions.md`: row "Deployment" now says `drop-trailing-slash`. Add a 2026-12-15 bullet:
  - Addresses drop the slash at the user's request.
  - Old addresses get static 301s.
  - The old 301s were sent with `max-age=0`, so no browser keeps `/x → /x/`.

- [ ] **Step 4: Build and run every site check**

Run: `scripts/site.sh --no-deploy` (from the repo root)
Expected: `site: ok (not deployed)` (static, budget, hreflang, links, html, i18n, worker tests all ok).

- [ ] **Step 5: Run the browser tests that cover addresses**

Run: `cd site && pnpm exec playwright test --project light --grep-invert "loads under the CSP"`
Expected: all pass, including "old address".

- [ ] **Step 6: Commit**

```bash
git add site docs/site-decisions.md
git commit -m "feat(site): page addresses drop the trailing slash; old ones move with a 301"
```

### Task 2: Links outside the site use the new addresses

**Files:**
- Test: `internal/doctor/doctor_test.go` (the auto_switch line, around line 1011)
- Modify: `internal/doctor/doctor.go:394`, `README.md`, `README.ko.md`, `plugins/ccam/skills/ccam/SKILL.md`

- [ ] **Step 1: Change the test's expected line to `https://ccam.dev/en/features/next#auto-switch`**

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/doctor/ -run TestAutoSwitchChecks`
Expected: FAIL (the line still has `/next/#auto-switch`).

- [ ] **Step 3: Change `doctor.go` and the other links**

- `doctor.go:394` drops the slash before `#auto-switch`.
- Remove the slash at the end of each page address in these files, keeping anchors:
  - README.md: `/en/features/next/#auto-switch`, `/en/compare/account-switchers/`, `/en/guides/herdr/` ×2.
  - README.ko.md: the same with `/ko/`.
  - SKILL.md:118: `/en/features/next/#auto-switch`.

- [ ] **Step 4: Run the tests and confirm no old address is left**

Run:
- `go test ./internal/doctor/ ./internal/e2e/`
- `grep -rnE 'https://ccam\.dev/[a-z-]+[a-z0-9/-]*/(#|\)|$| )' README.md README.ko.md plugins internal cmd`

Expected: the tests pass, and grep prints nothing.

- [ ] **Step 5: Commit**

```bash
git add internal/doctor README.md README.ko.md plugins/ccam/skills/ccam/SKILL.md
git commit -m "docs: links to ccam.dev use the addresses without the trailing slash"
```

## Final checks

- `scripts/ci.sh` → `ci: ok`.
- `cd site && pnpm exec playwright test` (all pages, three projects) → all pass.
- After merge and `scripts/site.sh`, on the live site:
  - `curl -sI https://ccam.dev/ko/` → `301`, `location: /ko`.
  - `curl -sI https://ccam.dev/ko` → `200`.
  - The canonical tag on `https://ccam.dev/ko/features/dashboard` is `https://ccam.dev/ko/features/dashboard`.
