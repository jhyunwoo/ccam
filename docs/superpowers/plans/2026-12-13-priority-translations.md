# Account priority: translate the changed site pages

Spec: commit bbf2aed7 ("feat: account priority for automatic choices"). Its
changes to three English pages are the source text:

- `site/content/en/docs/account-selection.md`: a new `## Priority` section
  (prose, a `toml` code block, a bullet list), one new bullet under "Taking
  turns", one sentence changed in the intro, one line added to the settings
  code block, one row added to the settings table.
- `site/content/en/features/dashboard.md`: one sentence added after the
  auto_switch paragraph, two rows (`p`, `P`) added to the Accounts keys table.
- `site/content/en/docs/commands.md`: one sentence added to the bullet on how
  `next --auto`, `--fallback`, `ccam pick` and `ccam agent` choose.

`git show bbf2aed7 -- site/content/en` shows exactly what changed. Each
task brings the same three pages up to date in its languages.

## Global Constraints

- Follow `.claude/agents/translate-<code>.md` for each language `<code>`: it
  is that language's translator brief (sources to read first, rules the
  checks enforce, register, terms, grammar). It is an update, not a new
  translation: change only the parts the English change touches, and leave
  every other sentence of the existing translation as it is.
- Touch only `site/content/<code>/docs/account-selection.md`,
  `site/content/<code>/features/dashboard.md` and
  `site/content/<code>/docs/commands.md` for the task's languages. Never edit
  English pages, other locales, `site/messages/`, Go code or anything else.
- Front matter of each page: set `updated: 2026-12-13` and `sourceHash:` to
  the output of `node scripts/i18n-check.ts --hash content/en/<section>/<slug>.md`
  (run in `site/`), in double quotes like the existing pages. Leave
  `translation:` as the page already has it.
- Inline code spans, code blocks (byte for byte, including the `toml`
  comments `# used first` and `# each account's priority = N counts (lower first)`),
  link targets and the `#priority` anchor stay exactly as in English. The new
  heading `## Priority` is translated like the other headings.
- Done means: in `site/`, `node scripts/i18n-check.ts --locale <code>` prints
  `i18n: ok` for every language of the task (stale warnings for other pages
  are fine). The site's dependencies are already installed; do not run
  `pnpm install`.
- One commit per language, subject `docs(site): <code> pages on account priority`,
  ending with the line `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
  Stage only that language's three files (never `git add -A`; an untracked
  `.claude/settings.json` must stay uncommitted).

## Task 1: CJK

Languages: `ko`, `ja`, `zh-hans`, `zh-hant`.

## Task 2: Western European

Languages: `de`, `fr`, `es`, `it`, `pt-br`.

## Task 3: Eastern European and Turkish

Languages: `pl`, `ru`, `uk`, `tr`.

## Task 4: Arabic script, Hindi, Bengali

Languages: `ar`, `fa`, `ur`, `hi`, `bn`.

## Task 5: Other Indian languages

Languages: `mr`, `gu`, `ta`, `te`, `kn`.

## Task 6: Southeast Asian and African

Languages: `id`, `vi`, `th`, `fil`, `sw`, `ha`.
