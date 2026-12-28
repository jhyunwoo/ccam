# ccam.dev decisions

Decisions taken while building the site, where they differ from or add to docs/WEBSITE_PLAN.md.

## Phase 0: checked on 2026-10-19

| Question | Finding | Decision |
| --- | --- | --- |
| vinext version | 1.2.1 (2026-10-15), React 19.3.1, Vite 8 | Use it; checked by building a three-locale export. |
| App Router `[locale]` + `output: "export"` | Works: every locale and page is pre-rendered to `dist/client/<path>/index.html` with `trailingSlash: true`. | Use `generateStaticParams` + `dynamicParams = false` (the plan's choice). |
| Client JavaScript | vinext's export ships the React runtime and client router on every page: about 135 KB gzip, five times the 25 KB budget. | `scripts/finalize.ts` removes React's runtime from the exported HTML. Pages have no client components; the plan's three islands are one 0.9 KB script. The plan already uses Speculation Rules and view transitions instead of a client router. |
| Deployment | `wrangler deploy` with Static Assets and a small Worker (the plan's default). The vinext static-export example keeps `wrangler.jsonc` outside the Vite root, so it lives in `site/deploy/`. | `html_handling: "drop-trailing-slash"` since 2026-12-15 (the export still writes `<path>/index.html`); before that `force-trailing-slash`, to match the export. |
| `@vinext/cloudflare deploy` comparison | Not run: needs Cloudflare login, which had expired. | Revisit after login; nothing in the site depends on the choice. |
| Locale aliases (`/zh-CN/` etc.) | Workers Static Assets reads `_redirects`. | Generated `_redirects` instead of Worker code; the Worker only serves `/install.sh` and `/latest`. |
| `/en/` vs `/` | Both would carry the same landing page. | `/en/` redirects to `/` (301); `/` is the English page and `x-default`. |
| Search keywords per language | Drafted from the plan's examples for en, ko, ja, zh-hans, es, vi, fr. Not checked against live search results. | Refine with Search Console data after launch. |
| Cloudflare AI crawler settings | Needs the dashboard (login). | Apply plan 9.4 when deploying. |

## Later decisions

- **Content format**: Markdown (`.md`) with front matter instead of MDX; pages need no components, and the same files become the `.md` copies for LLMs.
- **OG images**: SVG rendered with resvg instead of satori, because satori does not shape Arabic, Urdu or Indic scripts. Fonts are Noto, downloaded at build.
- **Fonts**: superseded by the 2026-10-19 redesign below. Latin-script locales use Latin-1 subsets; Vietnamese, Turkish, Polish, Filipino and Hausa use the system font so letters outside the subset never fall back mid-word.
- **CSP**: hash-based; inline scripts, the inlined stylesheet and the few `style` attributes are hashed at build. The `'inline-speculation-rules'` keyword was not accepted by the tested Chromium, so speculation rules are hashed too. Script hashes sit in `_headers`; style hashes sit in each page's own `<meta http-equiv="Content-Security-Policy">`, because the motion diagrams' 200-odd `style` hashes made the header line about 12,000 characters and Cloudflare rejects a `_headers` line over 2000 (check-static enforces it). The header's `style-src 'self' 'unsafe-inline'` carries no hash, so browsers honour it, and since both policies apply, the page's hashes are what limit styles.
- **Language coverage**: the plan's 30 languages reach 70.0% (conservative) to 85.6% (optimistic) of the world population by Unicode CLDR data. The conservative estimate cannot reach 80%: adding the 12 best further languages only raises it to 72.3%, because CLDR's per-country language shares are literacy-adjusted and below 100% even for national languages. The site publishes both numbers on `/languages`.
- **Cache purge after deploy**: not needed; Workers Static Assets serves each deployment atomically. HTML `s-maxage` only affects downstream caches.
- **Changelog**: built from GitHub Releases at build time; v0.1.0 (2026-10-19) is the first.
- **SEO audit fixes (2026-10-19)**: findings in `ccam.dev-audit/`.
  - The language banner is fixed to the bottom of the screen: shown after first paint at the top, it pushed the page down (CLS 0.111 on `/ar/` for an English browser).
  - `published` lives in English front matter only; translations read it from English. `metaTitle` (optional) is the search-result title when the short title used in headings and the sidebar says too little.
  - The changelog shows only `feat`, `fix` and `perf` commits outside the site, without hashes; prose a maintainer writes above goreleaser's list is kept. `.goreleaser.yaml` filters the same way for future release notes.
  - `check-html` fails titles wider than 60 and descriptions outside 70 to 160 (CJK counts double), breadcrumbs that repeat a URL, articles without author, publisher or dates, and FAQ answers that lose inline code.
  - No `Content-Signal` line in robots.txt: it is a draft, and Lighthouse's robots.txt audit may flag unknown directives.
- **SEO audit, 2026-10-20**: `html_handling` adds a missing trailing slash with a 307, so `_redirects` lists a 301 for every page without its slash. These static rules come before the locale-alias splats, because Cloudflare counts any rule after a splat against the 100 dynamic rules and skips the rest (check-static enforces it). Page titles read "<page> | ccam for Claude Code" (`site.titleSuffix`, localized) unless the title already names Claude Code or would pass 60 wide. `_headers` sends HSTS without `preload`. `apple-touch-icon.png` and `favicon.ico` are rendered from `favicon.svg` beside `icon-512.png`. Redirecting `http://` to `https://` is the zone's "Always Use HTTPS" setting, not something the deploy can set.
- **Merging the two SEO fixes, 2026-10-20**: the 2026-10-19 branch and the 2026-10-20 commit fixed overlapping findings.
  - Titles: `pageTitle` adds `site.titleSuffix` to `metaTitle` (or `title`) and drops it when the result is wider than 60. It measures width like `check-html` (`lib/width.ts`, CJK counts double), so a built title never fails the check.
  - HSTS stays without `preload`, as decided on 2026-10-20; the branch's second header with `preload` was dropped.
  - Section hubs: `/<locale>/<section>/` lists that section's pages with their descriptions (`docs.hubs` in messages). The crumb above a page title and its `BreadcrumbList` point to the hub, and a guide's crumb says "Guides" rather than its sidebar group.
  - The commands table links each command to the feature page that documents it, and each "How it works" step on the landing page links to its feature page; the install label links to the install page.
  - Sidebar group titles are `<p>`, so the page's `<h1>` is its first heading; the sidebar `nav` has its own label.
  - The landing headline keeps "Claude Code" on one line: its words rise one by one and could break between the two.
  - Footer: "© 2026 Moveto Team" and the repository address as a link on every page (check-static checks both); the WebSite JSON-LD carries the same holder and year. The copyright line is a name and a year, so it is not translated. Sidebar groups are separated by a hairline.
  - With the purpose-based sidebar (`lib/nav.ts`, `docs.groups`), `docs.sections` stays: section hubs, crumbs and their OG images are named after the URL's section, not the sidebar group.
  - Unchanged on purpose: Newsreader is preloaded on every page because the header wordmark uses it in every language; Inter is not preloaded (see "Display font" below); IndexNow needs `INDEXNOW_KEY` in the environment of `scripts/site.sh` (`scripts/indexnow.ts` exists).
- **Browser tests**: run with `scripts/site.sh --full` (there is no hosted CI since 2026-12-14). The WSL environment used for development does not produce frames in headless Chromium (`requestAnimationFrame` never fires, even on a blank page), so screenshots and frame-dependent checks time out locally.

## Redesign, 2026-10-19

The owner replaced the agent-written direction with `site/DESIGN.md` from `npx getdesign@latest add elevenlabs` (an analysis of ElevenLabs' marketing site). The site follows its tokens; these are the places it departs, and why.

- **Display font**: Waldenburg is licensed. The file's substitute, EB Garamond, has no weight 300, so the display face is Newsreader pinned to weight 300 at optical size 60 (21 KB, Latin-1). Body is Inter 400–600 (27 KB, Latin-1), as the file says. Only Newsreader is preloaded because the hero headline is the largest paint. Both use `font-display: optional`: a font that misses the first paint is used from the next page on, so a late font never shifts the layout (the first redesign build lost Lighthouse points to exactly that). (Replaced on 2026-12-27: both use `swap` with fallbacks measured to the same width, see "Home page after the critique".) Two font files exceed the plan's one-font budget (6.4); the owner's direction names two typefaces, and together they are 48 KB.
- **Contrast**: the file's muted text `#777169` (4.43:1 on `#f5f5f5`) and error `#dc2626` (4.43:1) miss AA, so text uses `#6b655e` (5.28:1) and `#b91c1c` (5.93:1).
- **Dark mode**: the file has no dark theme; dark tokens come from its own dark surfaces (`#0c0a09`, `#1c1917`) The theme toggle stays and shows a sun in light mode, a moon in dark mode.
- **Logo**: the agent-drawn gauge mark is gone from the header and OG images; the wordmark is "ccam" in the display face, as in the file's top nav. The favicon is the owner's choice: three left-aligned gauges, top and bottom longest, middle shorter, in Claude orange `#d97757`, the only place that colour appears.
- **Orbs**: removed at the owner's request on 2026-10-19 (DESIGN.md "Owner overrides"); the site is flat canvas, white cards and hairlines.
- **Docs and guides** (sidebar grouping superseded by "Docs structure and search, 2026-10-20" below): one list in the sidebar and one "Docs" entry in the header; URLs stay `/docs/` and `/guides/` so links and search results keep working. The list is always open from 768 px up; on phones it is in the header menu.
- **Motion**: the owner asked for striking animation on the landing page. Every animation moves transform, clip-path or filter, never the opacity of text, so contrast checks see full colour mid-animation; scroll reveals use CSS scroll-driven animations where supported and are simply absent elsewhere; everything stops under `prefers-reduced-motion`.
- **Docs**: three columns on wide screens (sections, article, on this page); below 80rem the table of contents folds into the article, below 60rem the section list becomes a sticky disclosure. Closed `details` are shown on desktop with `::details-content`, guarded by `@supports`.

## Feature pages, 2026-10-19

- **Section**: one page per ccam feature under `/features/<slug>/`, listed as a third sidebar group ("Features", in every locale's `docs.sections`; superseded by the groups below). The existing docs keep their task-oriented pages; feature pages hold every option and how the feature works inside, for developers.
- **Motion diagrams**: inline SVG drawn at build time by `lib/diagrams/<name>.ts` with the kit in `lib/motion.ts`, placed with `<!-- motion:<name> -->`. No script: the pieces share one CSS cycle (`--t`) and start at `--d`, moving only by transform and clip-path, so they follow the motion rule above and stand complete under `prefers-reduced-motion`. Timing travels in `style` attributes, which the CSP already hashes; a `<style>` per diagram would not be. The kit's CSS is about 1 KB in the shared stylesheet.
- **Diagram text is code only** (commands, paths, Go functions, syscalls): one diagram serves all 30 languages, and the page text around it explains it. `i18n-check` requires a translation to keep the English page's diagrams in order; the Markdown copies for LLMs drop the markers.
- **At most 400 units wide, flowing down**, so a phone shows a diagram at about full size; `figure()` refuses wider ones.
- **Review without frames**: `node scripts/motion-preview.ts [name] [--dark]` renders a diagram with resvg (dots at their destinations, highlights on), since headless Chromium under WSL draws no frames. The browser test that checks playback and reduced motion runs in CI.

## Docs structure and search, 2026-10-20

The owner found the sidebar hard to scan: one "Documentation" list mixed setup, reference and guides, and ten features sat in one flat group. The structure now follows developer docs such as Next.js and ccusage.

- **Groups by purpose, not by folder**: `lib/nav.ts` lists the sidebar in reading order: Getting started (install, quick start), Core features (accounts, launch, share, usage, next), More features (shortcuts, MCP, migrate, doctor, update), Guides (task pages), Reference (commands, `CLAUDE_CONFIG_DIR`, comparison, FAQ), Blog. Group names are `docs.groups` in each locale. URLs keep their section folder, so links, hreflang and search results are unchanged. `check-links` fails when an English page is missing from the list or listed twice.
- **One reading path**: previous and next follow the whole sidebar across groups; `llms.txt` uses the same groups and order.
- **Search**: `scripts/search.ts` writes `/search/<locale>.json` at build: each page split at its headings, with the same anchors the page uses (`lib/headings.ts`). The site script loads it the first time the dialog opens (`Ctrl K`, `⌘K`, `/` or the header button), so pages that are never searched download nothing. Every word must appear in the page title, heading or text of a section; headings weigh most, and at most three sections per page are shown. No search library: the index is 39 to 53 KB gzip per locale and substring matching works for scripts without spaces. Without JavaScript the button stays hidden.
- **Dialog**: native `<dialog>` with a combobox input and a listbox of options (no links inside options, which axe reports as nested interactive controls); Enter or a click opens the result. Strings (`nav.search`, `search.*`) are rendered into the HTML, not shipped as a bundle.

## Comparison page, 2026-10-20

`/compare/account-switchers` now argues for ccam as well as listing tools. Rules for what it says:

- **Facts from each project's own docs and source**, dated on the page. A claim that could not be checked in source is left out, not guessed.
- **Design, not bug counts**: the page says that tools which copy logins have to keep refresh tokens in step and that lost logins are a common fix in those projects. It does not list other projects' issues by number.
- **Speed is measured, not compared by name**: ccam's numbers come from `scripts/perf-check.sh`; the Python and Node.js start-up times are `python3 -c pass` and `node -e 0` under hyperfine on the same laptop. No other tool was installed or timed.
- **"Where other tools do more" stays**, and grows with each thing ccam lacks (Windows, automatic switching, folder-based accounts, menu bar, other agents, Homebrew, signed checksums).
- **2026-10-24, `auto_switch`**: ccam can now move an interactive session at a usage limit by itself (`auto_switch`, Linux and macOS, off by default). "Where other tools do more" keeps the tools that switch a running session at a threshold, before it stops, or by swapping its login; ccam's line says that it moves a session only after Claude Code has stopped it, and only with `auto_switch` on.
- **2026-12-26, Paradev, prices and features**: the page now covers Paradev, prices and licenses, a feature table, whether ccam has what each tool stands out for, and published speeds and download sizes. All tools were read again at their current source. A "–" means that neither documentation nor source shows a feature. Still no other tool was installed or timed; its speed is what its project publishes. Where Paradev's FAQ (it never proxies model calls) and its source (Managed accounts go through its router) differ, the page names both and links the source at a fixed commit. Paid prices come from paradev.com/pricing and need a check whenever the page is updated.

## Reading by LLMs, 2026-10-21

The owner asked for a site that an LLM can read and learn ccam from quickly. Already in place: `llms.txt` per locale, `llms-full.txt`, a Markdown copy of every docs page linked with `rel="alternate" type="text/markdown"`, and pages that render without JavaScript.

- **Usage in llms.txt itself**: `scripts/llms.ts` puts the install commands and twelve essential commands (usage from `data/commands.json`, descriptions from the locale's `commands` messages) before the page lists, with links to `llms-full.txt` and the command reference. The few connecting lines are English in every locale, since adding message keys would touch all 30 message files for text only LLMs read.
- **Home pages as Markdown**: each locale's `llms.txt` is also written as its home page's `index.md` (`/index.md`, `/<locale>/index.md`), and `lib/seo.ts` links it from the home page.
- **Content-Signal**: `robots.txt` says `search=yes, ai-input=yes, ai-train=yes` (the owner's choice). It is a stated preference, not enforcement. Lighthouse CI (`@lhci/cli` 0.15.1, the latest, bundles Lighthouse 12.6.1) does not know the directive yet, fails its robots-txt audit and drops every page's SEO score to 0.92; Lighthouse 13 accepts it. So `lighthouserc.json` skips that one audit, and `scripts/check-static.ts` checks robots.txt against Lighthouse 13's directive list instead (known directives only, group directives inside a User-agent group). Remove the skip when lhci ships Lighthouse 13.
- **No `Accept: text/markdown` negotiation**: it would put the Worker in front of every page view; the `.md` addresses and alternate links give the same content without that cost.

## Docs restructure, 2026-11-29

The owner could not find the features people use most, and the Korean pages read like translations. The docs now lead with those features, explain how ccam works and how it picks an account, and every language was rewritten from the restructured English.

- **Sidebar by use** (`lib/nav.ts`): Getting started (install, first setup); Core features (adding accounts, switching accounts, usage of every account, continuing at the limit, automatic switching, subagents on other accounts); How it works (how ccam works, how it picks an account, sharing); More features; Guides; Reference; Blog. `docs.groups.how` is new in every locale.
- **New pages**: `/docs/how-it-works` (a folder per account, the launch path, groups, where usage numbers come from, the plugin, when ccam keeps running, what it never does), `/docs/account-selection` (which commands choose, the rules in order, organizations, parallel work, waiting) and `/features/auto-switch`, split out of continuing at the limit.
- **Merged pages redirect**: `/docs/usage-limits` → `/features/usage` and `/docs/sharing` → `/features/share` (`lib/moved.ts`; three 301 rules per locale in `_redirects`, the `.md` copy included). The merged headings keep their text, so old anchors still land on the right section. `check-static` checks the rules and that the old files are gone.
- **Feature pages, 2026-10-19, superseded in part**: the feature pages are no longer written "for developers" first. Their Usage sections now explain each command for anyone who runs it, and the Options section is gone. Anchors dropped on purpose: `#options` on feature pages, `#switching` of the old usage-limits page, `/features/next#auto` and `/features/launch#shared-mcp-servers`; nothing on the site, in the CLI, the README or the plugin linked to them.
- **Usage sections explain one command at a time**: a small code block without comments, then what each command does and how ccam handles each option (default, options that exclude each other, the message it refuses with). Options tables were folded into these sections; no page linked to them. The command reference keeps its generated table and lists one explained line per example instead of commented blocks.
- **No Go identifiers in prose**: function, package and type names left the pages; behavior is described in the terms a user sees. Diagram labels keep their code names.
- **Widths for every locale**: `i18n-check` now checks title and description widths for every locale, English included (`--locale` narrows it; `CHECK_ALL=1` lists every error).
- **Translation**: English first, then Korean by hand, reviewed by the owner (`translation: reviewed`), then the other 28 languages by agents: three writers per language rewrote the pages from the English rather than editing the old translations, and a reviewer per language unified the terms and removed translationese. The writers reported their key terms, and the workflow listed conflicting renderings for the reviewer.

## Addresses without the trailing slash, 2026-12-15

- **Page addresses drop the trailing slash** at the owner's request: `/ko`, `/ko/features/dashboard`. `.md` copies keep their addresses. The export still writes `<path>/index.html` (`trailingSlash: true` only shapes the files), and `html_handling: "drop-trailing-slash"` serves it at `<path>`. vinext, like Next.js, ends same-origin canonical, hreflang and og:url addresses with a slash when `trailingSlash` is true, so `scripts/finalize.ts` drops it (check-hreflang compares canonical and og:url with the page address).
- **Old addresses**: `_redirects` sends `/<path>/` to `/<path>` with a static 301 for every page, replacing the 2026-10-20 rules that went the other way (Cloudflare's own redirect is a 307). Merged pages (`lib/moved.ts`) go to the new page's address in one step, with or without the slash. check-static requires the rules and fails on any rule that sends a page back to its slash; check-links fails on internal links that end with `/`.
- **The root is written `https://ccam.dev`** (owner's request): canonical, hreflang, og:url, JSON-LD, sitemaps and llms.txt (`abs("/")`). A browser always asks for the root as `/`, so `ccam.dev/` and `ccam.dev` are one address and nothing redirects; links inside the site keep `href="/"`. check-static fails on any built file that writes `https://ccam.dev/` for the root.
- **No redirect loops in browsers**: the old `/<path> → /<path>/` responses were sent with `Cache-Control: max-age=0` (checked on 2026-12-15), so no browser keeps them to loop against the new rule.
- **One step to a page**: `scripts/check-static.ts` fails the build when a static rule in `_redirects` sends an address to another rule's source (a chain or a loop), to an address ending in `/`, or to something the site does not serve.

## Strengths on the home page, 2026-12-26

- **A section "What ccam does well"** at the owner's request, after the demo and before "How it works": the demo shows the problem, this says why ccam, the steps say how. Six items, each a statement, one or two plain sentences and a link to the page that explains it; the last one leads to the comparison.
- **Hairlines instead of cards**, so it does not look like the guides below it. The chips above each title are commands and file names, the same in every language and hidden from screen readers; the order in `Landing.tsx` matches `landing.strengths`.
- **Only claims that always hold**: "Claude Code's requests never pass through ccam" instead of "nothing runs alongside", which `relay`, `auto_switch` and Windows make untrue; moving a conversation by itself is limited to Linux and macOS.
- **Orca, T3 Code and cc-switch** have a section of their own on the comparison page and are not in its tables: they do much more than switch accounts, and the tables are already ten tools wide.

## herdr and the Herdr app among the strengths, 2026-12-27

- **A block under the six strengths**, at the owner's request, says what ccam adds in herdr and the Herdr app: the account is visible, conversations come back after a restart, and another account's agent works in a window you watch. It is one statement with three points on the strengths' three columns, not a seventh item: a seventh would stand alone in its row and has no space for the three points. Only the statement links, to `/guides/herdr`.
- **Limits in the text**: the restore and the agent's window say "On Linux and macOS" (the Herdr app on Windows restores nothing, and `--pane` runs in the background there). The Herdr app shows the account as a terminal label, not in its sidebar.
- **Wording** in the 28 languages other than English and Korean follows each language's `guides/herdr`.

## The home page leads with separate accounts, 2026-12-27

- **Message**: work and personal accounts kept apart on one computer, the owner's choice for promoting ccam, instead of going on at a usage limit. The headline, the lede, the site description, the "In short" text and both READMEs say it; continuing at a limit stays among the strengths and in "How it works".
- **Demo**: `ccwork`, `ccpersonal`, `ccam usage`, two accounts that stay signed in, instead of a session that stops at its limit. The READMEs' recording (`docs/demo.gif`, made by `scripts/demo.sh`) tells the same story.
- **Wording**: never promise a way around a limit. In the other languages only the changed sentences were rewritten; the rest of the reviewed text stays.

## Home page after the critique, 2026-12-27

`/impeccable critique` scored the home page 24/40 and the owner asked for all of its P1 and P2 findings. What was decided along the way:

- **A short first screen** (the owner, 2026-12-28): the headline, the lede, the install command and "Get started". What follows here stands beside the second install box, at the end of the page.
- **A field of gauges behind the first screen** (the owner, 2026-12-28, found the background too plain): gauges like the three of the mark, work in ink on the start side and personal in the mark's clay on the end side. They start together in the middle, part to both sides of the headline ("kept apart"), and then fill and reset like usage windows, each side on its own clock; the pointer fills gauges on its own side only. They come to rest within five seconds, because motion that starts by itself and lasts longer needs a way to stop it (WCAG 2.2.2, level A) and the owner keeps the first screen free of controls; a moving pointer sets them going again until it rests. No orbs and no gradients (DESIGN.md, "Owner overrides"), and no gauge stands on the text: `site.js` measures every line and leaves room around it. One WebGL2 canvas with one draw call per frame, so it costs about 0.1 ms of script; it stops while the hero is off screen, is a still picture under reduced motion, and without WebGL2 or JavaScript the background is the plain canvas it was.
- **Whole letters in the headline** (2026-12-28): each word rises out of its own clip, and the clip was made for Latin, so it cut Urdu badly and Bengali, Hindi, Marathi and Telugu a little. It now clips above and below only, with 0.4em more room outside Latin, and Urdu lines stand at 1.7, because Nastaliq lines ran into each other at 1.2. A browser test compares the headline with and without its clips.
- **Trust next to the command**: under the install command the page says what is needed first, that the installer checks SHA-256 and leaves `~/.claude` alone, and how to remove ccam. The license, the version, the script's source and the other ways to install stood there for a day; the owner found the first screen too full and removed that row on 2026-12-28. The footer says that ccam is unofficial. Each statement was checked against `install.sh`, the FAQ and `ccam uninstall`.
- **One install box, twice** (`components/InstallCommand.tsx`): a choice of system and one command, in the hero and at the end of the page. It works without JavaScript (`:has()` on radio buttons; browsers without `:has()` show both commands). The script preselects Windows on Windows and keeps the two boxes in step. On phones the command wraps in full above the Copy button instead of scrolling sideways.
- **Copying that fails** selects the command and says which keys copy it; what the button shows is also announced to screen readers. The docs' copy buttons do the same.
- **The limit claim carries its condition**: "A limit does not end the conversation" links to the FAQ answer about account terms. The wording asks the reader to check and promises nothing.
- **Whose limit, whose account**: the second critique (28/40) found that the page promised to go on at a limit without saying that ccam stays among accounts of the same kind (`docs/account-selection`, "Staying in one organization"). The strength and the step say so now, as a protection: company work does not move to a personal account unless you allow it. The text beside the last install box also names `ccam import` for people who are signed in already, and the demo says that `ccwork` is a shortcut you create.
- **Demo as two windows** (the owner's choice): work is the dark window, personal the light one, side by side above one `ccam usage`, whose accounts keep the same columns and tones. It replaces the typed replay, which contradicted "at the same time", left the block empty for nine seconds, took its text out of the document while it ran and could not be paused. What moves now: the windows part while they scroll in (CSS scroll timeline, wide screens) and the usage bars fill once. The text never changes, and nothing moves under reduced motion.
- **"How it works" is three rows** (add, start, continue), then two commands under "Also useful"; `ccam usage` is in the demo already. The scrolling panel beside the steps is gone, and only the steps that follow each other have numbers.
- **herdr block**: kept, smaller, and it says what herdr and the Herdr app are. The second critique suggested moving it below "How it works" and cutting it to one sentence; the owner decided on 2026-12-28 that it stays as it is.
- **Header**: an opaque background. The build dropped the unprefixed `backdrop-filter`, so text showed through the translucent header in Chromium and Firefox.
- **Language banner**: a card in the corner on wide screens and a bar on phones (one row, two in a few languages at 320 px); while it shows, `scroll-padding`, room below the footer and a shorter "On this page" column keep the focused element clear of it. Its dismiss button is now in the suggested language, like the rest of it.
- **Search that cannot load** says so, links to the docs and tries again when the reader types.
- **Fonts**: both web fonts use `swap` now, because with `optional` the first page view and the next one showed different typefaces. The fallbacks' `size-adjust` comes from measured widths (Newsreader/Georgia 0.9589, Inter/Arial 1.0667). Measured with the fonts held back 700 ms: layout shift at most 0.004 on the home page and a docs page, at 390 and 1440 px.
