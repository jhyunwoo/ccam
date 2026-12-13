# Account priority: translate the next and usage pages

Spec: commit 17989238 ("docs(site): next and usage pages mention account priority").
Its changes to two English pages are the source text:

- `site/content/en/features/next.md`: four sentences gain a clause about
  `use_priority` (the intro's "in number order", step 2 of "How it works",
  step 3 for `--auto`, and the fallback step about accounts whose usage
  cannot be looked up), and `use_priority` joins the list of settings in
  the sentence after "How it works".
- `site/content/en/features/usage.md`: the paragraph about the last line
  names priorities among the rules, and says the reason is shown when a
  priority decided the choice.

`git show 17989238 -- site/content/en` shows exactly what changed. Each task
brings the same two pages up to date in its languages.

## Global Constraints

- Follow `.claude/agents/translate-<code>.md` for each language `<code>`: it
  is that language's translator brief (sources to read first, rules the
  checks enforce, register, terms, grammar). It is an update, not a new
  translation: change only the parts the English change touches, and leave
  every other sentence of the existing translation as it is.
- Use the word for "priority" that the same language's
  `site/content/<code>/docs/account-selection.md` already uses in its
  Priority section, so the term is the same across pages.
- Touch only `site/content/<code>/features/next.md` and
  `site/content/<code>/features/usage.md` for the task's languages. Never edit
  English pages, other locales, `site/messages/`, Go code or anything else.
- Front matter of each page: set `updated: 2026-12-13` and `sourceHash:` to
  the output of `node scripts/i18n-check.ts --hash content/en/features/<slug>.md`
  (run in `site/`), in double quotes like the existing pages. Leave
  `translation:` as the page already has it.
- Inline code spans, code blocks, link targets and the `#priority` anchor
  stay exactly as in English.
- Done means: in `site/`, `node scripts/i18n-check.ts --locale <code>` prints
  `i18n: ok` for every language of the task (stale warnings for other pages
  are fine). The site's dependencies are already installed; do not run
  `pnpm install`.
- One commit per language, subject `docs(site): <code> next and usage pages on account priority`,
  ending with the line `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
  Stage only that language's two files (never `git add -A`; an untracked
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
