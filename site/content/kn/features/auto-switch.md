---
title: "ಸ್ವಯಂಚಾಲಿತ ಖಾತೆ ಬದಲಾವಣೆ"
description: "auto_switch ಆನ್ ಆಗಿದ್ದರೆ, ccam ಬಳಕೆಯ ಮಿತಿಯಲ್ಲಿ ನಿಂತ Claude Code ಸೆಷನ್ ಅನ್ನು ಅವಕಾಶ ಉಳಿದಿರುವ ನಿಮ್ಮ ಇನ್ನೊಂದು ಖಾತೆಗೆ ಸರಿಸಿ, ಸಂಭಾಷಣೆಯನ್ನು ಅಲ್ಲೇ ಮುಂದುವರಿಸುತ್ತದೆ."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

`auto_switch = true` ಇದ್ದರೆ (Linux ಮತ್ತು macOS), Claude Code ಬಳಕೆಯ ಮಿತಿಯಲ್ಲಿ ಸೆಷನ್ ಅನ್ನು ನಿಲ್ಲಿಸಿದಾಗ ccam ಅದನ್ನು ತಾನೇ ಇನ್ನೊಂದು ಖಾತೆಗೆ ಸ್ಥಳಾಂತರಿಸುತ್ತದೆ; ನೀವು ಯಾವ ಕಮಾಂಡ್ ಅನ್ನೂ ಕೊಡದೆ ಸಂಭಾಷಣೆ ಅಲ್ಲಿ ಮುಂದುವರಿಯುತ್ತದೆ. ಈ ಸೌಲಭ್ಯ ಡೀಫಾಲ್ಟ್ ಆಗಿ ಆಫ್ ಆಗಿರುತ್ತದೆ ಮತ್ತು ಇನ್ನೂ ಪ್ರಾಯೋಗಿಕ ಹಂತದಲ್ಲಿದೆ; ಆನ್ ಮಾಡುವುದು ನಿಮ್ಮ ಪ್ಲಾನ್‌ನ ನಿಯಮಗಳಿಗೆ ವಿರುದ್ಧವಾಗಿರಬಹುದು ([ಕೆಳಗೆ](#anthropic-s-terms)). ಆನ್ ಮಾಡದಿದ್ದರೆ, `ccam next --continue` ಅಥವಾ `/ccam:switch` ಬಳಸಿ ನೀವೇ ಖಾತೆ ಬದಲಾಯಿಸಬೇಕು ([ಮಿತಿ ತಲುಪಿದಾಗ ಮುಂದುವರಿಸುವುದು](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Team ಮತ್ತು Enterprise ಸೀಟುಗಳು.** Team ಮತ್ತು Enterprise ಸೀಟುಗಳಲ್ಲಿ `auto_switch` ನಿಮ್ಮ ಕೆಲಸವನ್ನು ಅದೇ ಸಂಸ್ಥೆಯ ಇನ್ನೊಂದು ಸೀಟಿಗೆ ಸರಿಸುತ್ತದೆ. ಇದು Anthropic ನ ನಿಯಮಗಳಿಗೆ ವಿರುದ್ಧವಾಗಿರಬಹುದು. ಇದನ್ನು ಅವಲಂಬಿಸುವ ಮೊದಲು [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) ಓದಿ, ನಿಮ್ಮ ಸಂಸ್ಥೆ ಮತ್ತು Anthropic ಬಳಿ ವಿಚಾರಿಸಿ.

## ಆನ್ ಮಾಡುವುದು

1. ಪ್ರತಿ ಖಾತೆಯಲ್ಲೂ [ccam ಪ್ಲಗಿನ್](/docs/install#claude-code-plugin) ಆನ್ ಮಾಡಿ; Claude Code 2.1.214 ಅಥವಾ ನಂತರದ ಆವೃತ್ತಿ ಬಳಸಿ. ಈ ಆವೃತ್ತಿಗಳು ತಮ್ಮ ಪ್ರೊಸೆಸ್ ID ಯನ್ನು ಪ್ಲಗಿನ್‌ನ ಹುಕ್‌ಗೆ ಕೊಡುತ್ತವೆ (`CLAUDE_PID`).
2. [ಡ್ಯಾಶ್‌ಬೋರ್ಡ್](/features/dashboard) ನಲ್ಲಿ Settings ಟ್ಯಾಬ್ ತೆರೆದು, `auto_switch` ಆರಿಸಿ, `Enter` ಒತ್ತಿ ದೃಢೀಕರಿಸಿ; ಅಥವಾ ನೀವೇ `config.toml` ನ ಮೇಲ್ಭಾಗದಲ್ಲಿ (ಮೊದಲ `[[group]]`, `[[profile]]` ಅಥವಾ `[[folder]]` ಗಿಂತ ಮೇಲೆ) ಈ ಸೆಟ್ಟಿಂಗ್ ಸೇರಿಸಿ:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. ಹೊಸ ಸೆಷನ್‌ಗಳನ್ನು ccam ಮೂಲಕ ಆರಂಭಿಸಿ: `ccam <name>`, ಶಾರ್ಟ್‌ಕಟ್ ಅಥವಾ ಡ್ಯಾಶ್‌ಬೋರ್ಡ್. `auto_switch` [ರಿಲೇ](/features/next#relay) ಅನ್ನೂ ಆನ್ ಮಾಡುತ್ತದೆ; ಹಾಗಾಗಿ ccam ತನ್ನ ಜಾಗವನ್ನು Claude Code ಗೆ ಬಿಟ್ಟುಕೊಡದೆ, ಪ್ರತಿ ಇಂಟರ್‌ಆಕ್ಟಿವ್ ಸೆಷನ್‌ನ ಜೊತೆಗೇ ರನ್ ಆಗುತ್ತಿರುತ್ತದೆ. ಇದಕ್ಕೆ ಪ್ರತಿ ಸೆಷನ್‌ಗೆ ಕಾಯುತ್ತಿರುವ ಒಂದು ccam ಪ್ರೊಸೆಸ್ ಬೇಕು.
4. `ccam doctor` ರನ್ ಮಾಡಿ. `auto_switch` ಆನ್ ಆಗಿರುವಾಗ, ccam ಪ್ಲಗಿನ್ ಇಲ್ಲದ ಖಾತೆಗಳ ಬಗ್ಗೆ ಮತ್ತು 2.1.214 ಕ್ಕಿಂತ ಹಳೆಯ Claude Code ಆವೃತ್ತಿಗಳ ಬಗ್ಗೆ ಅದು ಎಚ್ಚರಿಸುತ್ತದೆ; ಸೀಟುಗಳಿಗೆ Anthropic ನ ಸೀಟು ನಿಯಮವನ್ನು ನೆನಪಿಸುತ್ತದೆ ([ಪರಿಶೀಲನೆಗಳು](/features/doctor)).

Windows ನಲ್ಲಿ ccam ಈ ಸೆಟ್ಟಿಂಗ್ ಅನ್ನು ಕಡೆಗಣಿಸುತ್ತದೆ; `ccam doctor` ಇದನ್ನು ತಿಳಿಸುತ್ತದೆ. ಅಲ್ಲಿ `relay = true` ಇದ್ದರೆ, `/ccam:switch` ಮತ್ತು `/exit` ಬಳಸಿ ಸಂಭಾಷಣೆಯನ್ನು ಈಗಲೂ ಇನ್ನೊಂದು ಖಾತೆಗೆ ಸರಿಸಬಹುದು.

## ಮಿತಿ ತಲುಪಿದಾಗ ಏನಾಗುತ್ತದೆ

1. ಬಳಕೆಯ ಮಿತಿ ತಲುಪಿದ್ದರಿಂದ Claude Code ಉತ್ತರವನ್ನು ಅರ್ಧದಲ್ಲೇ ನಿಲ್ಲಿಸುತ್ತದೆ. ಪ್ಲಗಿನ್‌ನ ಹುಕ್ ಅವಕಾಶ ಇರುವ ಇನ್ನೊಂದು ಖಾತೆಯನ್ನು ಆರಿಸಿ, Claude Code ಅನ್ನು ಕೊನೆಗೊಳಿಸುತ್ತದೆ.
2. ಸೆಷನ್‌ನ ಜೊತೆಗೇ ರನ್ ಆಗುತ್ತಿರುವ ccam ಅಧಿಸೂಚನೆಯನ್ನು ಬೆಂಬಲಿಸುವ ಟರ್ಮಿನಲ್‌ಗಳಲ್ಲಿ ಡೆಸ್ಕ್‌ಟಾಪ್ ಅಧಿಸೂಚನೆ ತೋರಿಸುತ್ತದೆ. ಉದಾಹರಣೆಗೆ: `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ಮೇಲಿನ ಉದಾಹರಣೆಯ ಮೊದಲ ಸಾಲನ್ನು ccam ಮುದ್ರಿಸಿ, ಆರಿಸಿದ ಖಾತೆಯಾಗಿ ಆ ಸೆಷನ್‌ಗಾಗಿ `ccam next --continue` ರನ್ ಮಾಡುತ್ತದೆ. ಆ ಕಮಾಂಡ್ ಉಳಿದ ಎರಡು ಸಾಲುಗಳನ್ನು ಮುದ್ರಿಸಿ, ರಿಲೇ ಮಾಡುವಂತೆಯೇ ಸೆಷನ್‌ನ ಆಯ್ಕೆಗಳು, ಅನುಮತಿ ಮೋಡ್, effort ಮಟ್ಟ ಮತ್ತು ಏಜೆಂಟ್ ಸಹಿತ Claude Code ಅನ್ನು ಆರಂಭಿಸುತ್ತದೆ.
4. ಹೊಸ ಸೆಷನ್ ಒಂದು ನಿಗದಿತ ಸಂದೇಶದೊಂದಿಗೆ ಆರಂಭವಾಗುತ್ತದೆ. ಸ್ಥಳಾಂತರದಲ್ಲಿ ccam ನಿಮ್ಮ ಪರವಾಗಿ ಕಳುಹಿಸುವ ಸಂದೇಶ ಇದೊಂದೇ (`/ccam:switch` ನಂತರದ ಸ್ಥಳಾಂತರದಲ್ಲಿ ಏನನ್ನೂ ಕಳುಹಿಸುವುದಿಲ್ಲ):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

ಮಿತಿ ತಲುಪಿದ್ದು subagent ಆಗಿದ್ದರೆ, ಹಳೆಯ ಸೆಷನ್ ಜೊತೆಗೇ subagent ಗಳು, workflow ಗಳು ಮತ್ತು ಹಿನ್ನೆಲೆ ಕಮಾಂಡ್‌ಗಳೂ ನಿಂತುಹೋಗಿರುವುದರಿಂದ ಸಂದೇಶ ಇದರ ಬದಲು ಹೀಗಿರುತ್ತದೆ:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

ಹೊಸ ಖಾತೆಯೂ ತನ್ನ ಮಿತಿ ತಲುಪಿದರೆ, ಅಲ್ಲೂ ಇದೇ ನಡೆಯುತ್ತದೆ. ಮಿತಿ ದಾಖಲೆಗಳಿಂದಾಗಿ ಈ ಸರಪಳಿ ಯಾವ ಖಾತೆಗೂ ಅದರ ರೀಸೆಟ್‌ಗೆ ಮೊದಲು ಮರಳುವುದಿಲ್ಲ. ಹಾಗಾಗಿ ಎಲ್ಲಾ ಖಾತೆಗಳೂ ತುಂಬಿದಾಗ ಸೆಷನ್ ಕೊನೆಯ ಖಾತೆಯಲ್ಲೇ ಉಳಿಯುತ್ತದೆ.

ಆರಂಭವಾದ ಸ್ಥಳಾಂತರವನ್ನು ನಿಲ್ಲಿಸಲು, Claude Code ಮುಚ್ಚುತ್ತಿರುವಾಗ Ctrl+C ಒತ್ತಿ: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam ಸೆಷನ್ ಅನ್ನು ಯಾವಾಗ ಸ್ಥಳಾಂತರಿಸುತ್ತದೆ

ಈ ಎಲ್ಲಾ ಷರತ್ತುಗಳೂ ಈಡೇರಿದಾಗ ಮಾತ್ರ ccam ಸೆಷನ್ ಅನ್ನು ಸ್ಥಳಾಂತರಿಸುತ್ತದೆ:

1. ಸೆಷನ್ ಅನ್ನು ccam [`--no-auto-switch`](#keep-one-session-on-its-account) ಇಲ್ಲದೆ ಟರ್ಮಿನಲ್‌ನಲ್ಲಿ ಆರಂಭಿಸಿರಬೇಕು; ccam ಅದರ ಜೊತೆಗೇ ರನ್ ಆಗುತ್ತಿರಬೇಕು. `auto_switch` ಆನ್ ಮಾಡಿದ ಮೇಲೆ ನೀವು ಆರಂಭಿಸುವ ಇಂಟರ್‌ಆಕ್ಟಿವ್ ಸೆಷನ್‌ಗಳು ಈ ಷರತ್ತನ್ನು ಪೂರೈಸುತ್ತವೆ. ಅದಕ್ಕೂ ಮೊದಲು ಆರಂಭವಾದ ಅಥವಾ ccam ನ ಹಳೆಯ ಆವೃತ್ತಿ ಆರಂಭಿಸಿದ ಸೆಷನ್‌ಗೆ ಬರುವ ಅಧಿಸೂಚನೆ ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` ಎಂದು ಕೊನೆಗೊಳ್ಳುತ್ತದೆ. ಯಾರೂ ಗಮನಿಸದ ಸೆಷನ್‌ಗಳು (`-p` ರನ್‌ಗಳು ಮತ್ತು ಹಿನ್ನೆಲೆ ಸೆಷನ್‌ಗಳು), `claude remote-control` ಮತ್ತು ccam ಇಲ್ಲದೆ ಆರಂಭಿಸಿದ Claude Code ಎಂದೂ ಸ್ಥಳಾಂತರವಾಗುವುದಿಲ್ಲ.
2. ಖಾತೆಯಲ್ಲಿ ccam ಪ್ಲಗಿನ್ ಆನ್ ಆಗಿರಬೇಕು; ಖಾತೆ Claude Code 2.1.214 ಅಥವಾ ನಂತರದ ಆವೃತ್ತಿಯನ್ನು ರನ್ ಮಾಡುತ್ತಿರಬೇಕು.
3. ನಿರಾಕರಿಸಿದ ವಿನಂತಿಯನ್ನು Claude Code ರೀಸೆಟ್ ಸಮಯದ ಜೊತೆ ಸಂಭಾಷಣೆಗೆ ಬರೆದಿರಬೇಕು; ಆ ಮಿತಿ ಖಾತೆಯ 5 ಗಂಟೆಯ, ವಾರದ, Opus, Sonnet ಅಥವಾ Fable ಮಿತಿ ಆಗಿರಬೇಕು.
   - Fable ಮಾಡೆಲ್ ತನ್ನ ವಾರದ ಪಾಲನ್ನು ಮುಗಿಸಿದಾಗ Claude Code `You've hit your Fable limit` ಅಥವಾ `You're out of usage credits` ಎಂದು ಹೇಳುತ್ತದೆ; ನಿರಾಕರಿಸಿದ ವಿನಂತಿ Fable ವಾರವನ್ನು ಹೆಸರಿಸುತ್ತದೆ. ಅದು Fable ಮಿತಿ; ಮುಂದಿನ ಖಾತೆಯಲ್ಲಿ ಅದರದೇ Fable ವಾರದಲ್ಲಿ ಅವಕಾಶ ಇರಬೇಕು.
   - ಖರ್ಚಿನ ಮಿತಿ, ಬೇರೆ ಯಾವುದೇ ವಿನಂತಿಯಲ್ಲಿ ಬಳಕೆಯ ಕ್ರೆಡಿಟ್‌ಗಳು ಮುಗಿಯುವುದು, ಸಂಸ್ಥೆ ಹಾಕಿದ ತಡೆ, ಸರ್ವರ್‌ನ ಅಲ್ಪಾವಧಿ ನಿರ್ಬಂಧ ಮತ್ತು API ಕೀಯ ವಿನಂತಿಗಳ ಮಿತಿ, ಇವುಗಳಲ್ಲಿ ಯಾವುದೂ ಸೆಷನ್ ಅನ್ನು ಸ್ಥಳಾಂತರಿಸುವುದಿಲ್ಲ.
   - ಮುಖ್ಯ ಸಂಭಾಷಣೆ ಆ ಏಜೆಂಟ್‌ಗಾಗಿ ಕಾಯುತ್ತಾ ಕುಳಿತಿದ್ದರೂ, subagent ಅಥವಾ workflow ಏಜೆಂಟ್‌ನ ಮಿತಿಯೂ ಲೆಕ್ಕಕ್ಕೆ ಬರುತ್ತದೆ. ಅದು Opus, Sonnet ಅಥವಾ Fable ನ ವಾರದ ಮಿತಿ ಆಗಿದ್ದರೆ, ಸಂಭಾಷಣೆಯೇ ಆ ಮಾಡೆಲ್‌ನಲ್ಲಿ ನಡೆಯುತ್ತಿದ್ದಾಗ ಮಾತ್ರ ಸೆಷನ್ ಸ್ಥಳಾಂತರವಾಗುತ್ತದೆ.
4. ಖಾತೆಯ ಪ್ಲಾನ್ ccam ಗೆ ತಿಳಿದಿರಬೇಕು: ಅದರ `.claude.json` ನಿಂದ ಅಥವಾ `ccam login` ದಾಖಲಿಸಿದ್ದರಿಂದ. ತಿಳಿಯದಿದ್ದರೆ ಅಧಿಸೂಚನೆ `ccam does not know personal's plan, so auto_switch leaves this session.` ಎಂದು ಕೊನೆಗೊಳ್ಳುತ್ತದೆ.
5. ಸೆಷನ್ Remote Control ಗೆ ಸಂಪರ್ಕಗೊಂಡಿರಬಾರದು. ಇನ್ನೊಂದು ಖಾತೆಯಾಗಿ ಮತ್ತೆ ಆರಂಭವಾದರೆ, ನೀವು ಸೆಷನ್ ಅನ್ನು ನಿಯಂತ್ರಿಸುತ್ತಿರುವ ಆ್ಯಪ್‌ಗೆ ಅದು ಮತ್ತೆ ಸಂಪರ್ಕಗೊಳ್ಳುವುದಿಲ್ಲ. ಹಾಗಾಗಿ ಸೆಷನ್ ಇದ್ದಲ್ಲೇ ಉಳಿಯುತ್ತದೆ; ಅಧಿಸೂಚನೆ ಇದನ್ನು ತಿಳಿಸುತ್ತದೆ.
6. ಮಿತಿ ರೀಸೆಟ್ ಆಗಲು ಇನ್ನೂ 15 ನಿಮಿಷಕ್ಕಿಂತ ಹೆಚ್ಚು ಸಮಯ ಇರಬೇಕು. ಅದಕ್ಕಿಂತ ಕಡಿಮೆ ಕಾಯಬೇಕಿದ್ದರೆ ccam ಸೆಷನ್ ಅನ್ನು Claude Code ಗೇ ಬಿಡುತ್ತದೆ: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. ಮಿತಿ ತಲುಪಿದ ಮೇಲೆ ನೀವು ಯಾವ ಪ್ರಾಂಪ್ಟ್ ಅನ್ನೂ ಟೈಪ್ ಮಾಡಿರಬಾರದು.
8. ಇನ್ನೊಂದು ಖಾತೆಯಲ್ಲಿ ಅವಕಾಶ ಇರಬೇಕು ([ಕೆಳಗೆ](#which-account-it-moves-to)).

## ಯಾವ ಖಾತೆಗೆ ಸ್ಥಳಾಂತರಿಸುತ್ತದೆ

[`ccam next --auto`](/docs/account-selection#choosing-by-usage) ಮಾಡುವಂತೆಯೇ ccam `auto_max_usage`, `auto_strategy` ಮತ್ತು ಸಂಭಾಷಣೆಯ ಮಾಡೆಲ್ ಬಳಸಿ ಖಾತೆಯನ್ನು ಆರಿಸುತ್ತದೆ; ಆದರೆ ನೀವು ಬಿಡುತ್ತಿರುವ ಖಾತೆಯದೇ ಬಗೆಯ ಖಾತೆಗಳ ನಡುವೆ ಮಾತ್ರ: ಅದೇ Team ಅಥವಾ Enterprise ಸಂಸ್ಥೆಯ ಇನ್ನೊಂದು ಸೀಟು ಅಥವಾ ಇನ್ನೊಂದು ವೈಯಕ್ತಿಕ ಪ್ಲಾನ್ (Pro ಅಥವಾ Max). `cross_org` ಮತ್ತು `--cross-org` ಇಲ್ಲಿ ಅನ್ವಯಿಸುವುದಿಲ್ಲ. ಜೊತೆಗೆ ಆ ಖಾತೆಗೆ Claude Code ನವೀಕರಿಸಬಲ್ಲ ಲಾಗಿನ್ ಇರಬೇಕು, ಅದರ ಪ್ಲಾನ್ ccam ಗೆ ತಿಳಿದಿರಬೇಕು, ಬಳಕೆಯ ಕ್ರೆಡಿಟ್‌ಗಳು ಆಫ್ ಆಗಿರಬೇಕು, Claude Code ನಲ್ಲಿ ಈ ಫೋಲ್ಡರ್ ಅನ್ನು ನಂಬಿರಬೇಕು ಮತ್ತು ಸಂಭಾಷಣೆ ಏಜೆಂಟ್ ಆಗಿ ನಡೆಯುತ್ತಿದ್ದರೆ ಆ ಏಜೆಂಟ್ ಅನ್ನು ಹಂಚಿಕೊಂಡಿರಬೇಕು. ಎಲ್ಲಾ ಷರತ್ತುಗಳ ಪಟ್ಟಿ [ccam ಖಾತೆಯನ್ನು ಹೇಗೆ ಆಯ್ಕೆಮಾಡುತ್ತದೆ](/docs/account-selection#when-auto-switch-chooses) ಪುಟದಲ್ಲಿದೆ.

[ಮಿತಿ ದಾಖಲೆ](/features/usage#the-limit-record) ಇರುವ ಅವಧಿಯನ್ನು ccam ತುಂಬಿದೆ ಎಂದೇ ಎಣಿಸುತ್ತದೆ. ಕಳೆದ 2 ನಿಮಿಷಗಳಲ್ಲಿ ಬೇರೊಂದು ಸೆಷನ್ ಬಂದು ಸೇರಿದ ಖಾತೆ ಉಳಿದವುಗಳ ನಂತರ ಬರುತ್ತದೆ.

## ಏನೂ ಸ್ಥಳಾಂತರವಾಗದಿದ್ದಾಗ

ಬೇರೆ ಯಾವ ಖಾತೆಯಲ್ಲೂ ಅವಕಾಶ ಇಲ್ಲದಿದ್ದಾಗ ಏನೂ ಸ್ಥಳಾಂತರವಾಗುವುದಿಲ್ಲ: Claude Code ಎಂದಿನಂತೆ ಮಿತಿಯನ್ನು ನಿಭಾಯಿಸುತ್ತದೆ; ಸೆಷನ್‌ನಲ್ಲೇ ಕಾಯುತ್ತದೆ ಅಥವಾ ತನ್ನ ಆಯ್ಕೆಗಳನ್ನು ಮುಂದಿಡುತ್ತದೆ. ಯಾವ ಖಾತೆ ಮೊದಲು ಮತ್ತೆ ಲಭ್ಯವಾಗುತ್ತದೆ ಎಂಬುದನ್ನು ಅಧಿಸೂಚನೆ ತಿಳಿಸುತ್ತದೆ. ಉದಾಹರಣೆಗೆ: `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` ಸೀಟುಗಳಿಗೆ ಅದು `None of your other accounts in Acme has room now` ಎನ್ನುತ್ತದೆ.

ಮೇಲೆ ಕೊನೆಯಲ್ಲಿ ಹೇಳಿದ ಖಾತೆಯ ಷರತ್ತುಗಳು ಅವಕಾಶ ಇರುವ ಎಲ್ಲಾ ಖಾತೆಗಳನ್ನೂ ಹೊರಗಿಟ್ಟರೆ, ಅಧಿಸೂಚನೆ ಆ ಖಾತೆಯನ್ನೂ ಕಾರಣವನ್ನೂ ಹೆಸರಿಸುತ್ತದೆ:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

ಸಂಭಾಷಣೆ ಏಜೆಂಟ್ ಆಗಿ ನಡೆಯುತ್ತಿದೆ ಎಂಬುದು ಹುಕ್‌ಗೆ `agent` ಸೆಟ್ಟಿಂಗ್‌ನಿಂದ ತಿಳಿಯುತ್ತದೆ; ಅಥವಾ Claude Code ಆಗಾಗ (ಸೆಷನ್ ಮುಗಿಯುವಾಗಲೂ) ಸಂಭಾಷಣೆಗೆ ಬರೆಯುವ, ಏಜೆಂಟ್‌ನ ಹೆಸರಿರುವ ಸಾಲಿನಿಂದ. ಇಲ್ಲಿಯವರೆಗೆ ಸೆಷನ್‌ನ `--agent` ಮಾತ್ರ ಏಜೆಂಟ್ ಅನ್ನು ಹೆಸರಿಸಿದ್ದು, ಆರಿಸಿದ ಖಾತೆ ಏಜೆಂಟ್‌ಗಳನ್ನು ಹಂಚಿಕೊಳ್ಳದಿದ್ದರೆ, `ccam next --continue` ಏನನ್ನೂ ಆರಂಭಿಸದೆ ಟಿಪ್ಪಣಿಯನ್ನು ಉಳಿಸಿಕೊಳ್ಳುತ್ತದೆ. ಆಗ ಎರಡನೇ ಡೆಸ್ಕ್‌ಟಾಪ್ ಅಧಿಸೂಚನೆ ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` ಎಂದು ಹೇಳುತ್ತದೆ. ಸ್ಟ್ಯಾಂಡರ್ಡ್ ಎರರ್‌ನಲ್ಲಿನ ದೋಷ ಸಂದೇಶ ಇದನ್ನೂ ಸೇರಿಸುತ್ತದೆ: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``

## ಒಂದು ಸೆಷನ್ ಅನ್ನು ಅದರ ಖಾತೆಯಲ್ಲೇ ಇರಿಸುವುದು

ಸ್ಥಳಾಂತರದಲ್ಲಿ Claude Code ಮತ್ತೆ ಆರಂಭವಾಗುತ್ತದೆ, ಮತ್ತು ಆ ಕ್ಷಣದಲ್ಲಿ ರನ್ ಆಗುತ್ತಿರುವ ಏಜೆಂಟ್‌ಗಳು ಮತ್ತು ವರ್ಕ್‌ಫ್ಲೋಗಳು ನಿಲ್ಲುತ್ತವೆ. ದೀರ್ಘವಾದ ಸೆಕ್ಯುರಿಟಿ ಸ್ಕ್ಯಾನ್‌ನಂತಹ, ಒಂದೇ ಖಾತೆಯ ಒಂದೇ ಸೆಷನ್‌ನಲ್ಲಿ ಉಳಿಯಬೇಕಾದ ಕೆಲಸಕ್ಕೆ, ಸೆಷನ್ ಅನ್ನು `--no-auto-switch` ಜೊತೆ ಆರಂಭಿಸಿ:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

ಈ ಆಯ್ಕೆ ಖಾತೆಯ ಹೆಸರಿನ ಮೊದಲು ಬರಬೇಕು, ಹಾಗಾಗಿ `ccwork` ನಂತಹ ಶಾರ್ಟ್‌ಕಟ್ ಅದನ್ನು ತೆಗೆದುಕೊಳ್ಳಲಾರದು; ಬದಲಿಗೆ `ccam --no-auto-switch work` ಬಳಸಿ. ಇದು ಆ ಸೆಷನ್‌ಗೆ ಮಾತ್ರ ಅನ್ವಯಿಸುತ್ತದೆ: ಉಳಿದವುಗಳಿಗೆ `auto_switch` ಆನ್ ಆಗಿಯೇ ಇರುತ್ತದೆ. ಈಗಾಗಲೇ ರನ್ ಆಗುತ್ತಿರುವ ಸೆಷನ್‌ಗೆ ಇದನ್ನು ಸೇರಿಸಲು ಆಗುವುದಿಲ್ಲ: `/exit` ಟೈಪ್ ಮಾಡಿ, ನಂತರ ಎರಡನೇ ಕಮಾಂಡ್‌ನಿಂದ ಸಂಭಾಷಣೆಯನ್ನು ಮುಂದುವರಿಸಿ.

ಬಳಕೆಯ ಮಿತಿ ತಲುಪಿದಾಗ ಸೆಷನ್ ಇದ್ದಲ್ಲೇ ಉಳಿಯುತ್ತದೆ, ಮತ್ತು ಅಧಿಸೂಚನೆ ಇದನ್ನು ತಿಳಿಸುತ್ತದೆ: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` ಆಮೇಲೆ ಮಿತಿಯನ್ನು Claude Code ತಾನೇ ನಿಭಾಯಿಸುತ್ತದೆ; ಆವೃತ್ತಿ 2.1.234 ರಿಂದ ಅದು ಸೆಷನ್‌ನಲ್ಲೇ ಕಾದು, 5 ಗಂಟೆಯ ರೀಸೆಟ್ ನಂತರ ಮುಂದುವರಿಯುತ್ತದೆ. ಆದರೆ ಸೆಷನ್ Remote Control ಗೆ ಸಂಪರ್ಕಗೊಂಡಿದ್ದರೆ ಹಾಗೆ ಆಗುವುದಿಲ್ಲ: ಆಗ ರೀಸೆಟ್ ನಂತರ ಒಂದು ಪ್ರಾಂಪ್ಟ್ ಕಳುಹಿಸಿ. ccam ಎಂದಿನಂತೆ ಮಿತಿಯನ್ನು ದಾಖಲಿಸುತ್ತದೆ, ಹಾಗಾಗಿ ಅಲ್ಲಿಯವರೆಗೆ ಸ್ವಯಂಚಾಲಿತ ಆಯ್ಕೆಗಳು ಈ ಖಾತೆಯನ್ನು ಬಿಟ್ಟುಬಿಡುತ್ತವೆ.

`/ccam:switch` ಅಥವಾ `ccam next --continue` ಬಳಸಿ ನೀವೇ ಸಂಭಾಷಣೆಯನ್ನು ಈಗಲೂ ಸ್ಥಳಾಂತರಿಸಬಹುದು. `/ccam:switch` ನಂತರ ರಿಲೇ ಹೊಸ ಖಾತೆಯಲ್ಲೂ ಸೆಷನ್ ಅನ್ನು `--no-auto-switch` ಜೊತೆ ಆರಂಭಿಸುತ್ತದೆ; `ccam next --continue` ಅದು ಇಲ್ಲದೆ ಆರಂಭಿಸುತ್ತದೆ. `--no-auto-switch` ಮತ್ತು `--fallback` ಒಟ್ಟಿಗೆ ಕೆಲಸ ಮಾಡುವುದಿಲ್ಲ.

## ಸ್ಥಳಾಂತರದ ಬೆಲೆ

- Claude Code ಮತ್ತೆ ಆರಂಭವಾಗುತ್ತದೆ; ಇದಕ್ಕೆ ಕೆಲವು ಸೆಕೆಂಡ್ ಹಿಡಿಯುತ್ತದೆ.
- Claude ಆರಂಭಿಸಿದ ಹಿನ್ನೆಲೆ ಶೆಲ್‌ಗಳು, ಡೆವ್ ಸರ್ವರ್‌ಗಳು ಮತ್ತು ಏಜೆಂಟ್‌ಗಳು ಹಳೆಯ ಸೆಷನ್ ಜೊತೆಗೇ ನಿಲ್ಲುತ್ತವೆ.
- [`ccam next --continue`](/features/next#continue) ನಲ್ಲಿರುವಂತೆಯೇ, ಹೊಸ ಖಾತೆ ತನ್ನ ಮೊದಲ ಉತ್ತರದಲ್ಲೇ ಇಡೀ ಸಂಭಾಷಣೆಯನ್ನು ಮತ್ತೆ ಓದುತ್ತದೆ; ಸಂಭಾಷಣೆ ಎಷ್ಟು ದೊಡ್ಡದು ಎಂಬುದನ್ನು ccam ತಿಳಿಸುತ್ತದೆ. ಸ್ಥಳಾಂತರ ಎಂದೂ [`--brief`](/features/next#brief) ಬಳಸುವುದಿಲ್ಲ.

## ಇದು ಎಂದೂ ಮಾಡದ ಕೆಲಸಗಳು

Claude Code ಮಿತಿಯನ್ನು ವರದಿ ಮಾಡುವ ಮೊದಲು `auto_switch` ಎಂದೂ ಖಾತೆ ಬದಲಾಯಿಸುವುದಿಲ್ಲ. ಹಿನ್ನೆಲೆಯಲ್ಲಿ ನಿಮ್ಮ ಬಳಕೆಯ ಮೇಲೆ ಅದು ಕಣ್ಣಿಡುವುದಿಲ್ಲ; ಯಾವ ಲಾಗಿನ್ ಅನ್ನೂ ನಕಲಿಸುವುದಿಲ್ಲ, ನವೀಕರಿಸುವುದಿಲ್ಲ ಅಥವಾ ಬೇರೆಡೆಗೆ ಕೊಡುವುದಿಲ್ಲ.

## Anthropic ನ ನಿಯಮಗಳು

Team ಮತ್ತು Enterprise ಸೀಟುಗಳಲ್ಲಿ `auto_switch` ನಿಮ್ಮ ಕೆಲಸವನ್ನು ಅದೇ ಸಂಸ್ಥೆಯ ಇನ್ನೊಂದು ಸೀಟಿಗೆ ಸರಿಸುತ್ತದೆ. Anthropic ನ ಸಹಾಯ ಕೇಂದ್ರ ಹೀಗೆ ಹೇಳುತ್ತದೆ: "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (Team ಪ್ಲಾನ್‌ನ ಪ್ರತಿ ಸೀಟು ಹೆಸರಿಸಿದ ಒಬ್ಬ ವ್ಯಕ್ತಿಗೆ ಸೇರಿದ್ದು, ಆ ವ್ಯಕ್ತಿ ಮಾತ್ರ ಅದನ್ನು ಬಳಸಬಹುದು), ಮತ್ತು "Users can't route their work through another user's account to use that user's remaining usage" (ಇನ್ನೊಬ್ಬ ಬಳಕೆದಾರರ ಉಳಿದ ಬಳಕೆಯನ್ನು ಉಪಯೋಗಿಸಲು ಬಳಕೆದಾರರು ತಮ್ಮ ಕೆಲಸವನ್ನು ಅವರ ಖಾತೆಯ ಮೂಲಕ ನಡೆಸುವಂತಿಲ್ಲ) ([Team ಪ್ಲಾನ್‌ಗಳು](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); [Enterprise ಪ್ಲಾನ್‌ಗಳಿಗೂ](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0) ಇದೇ ಅನ್ವಯಿಸುತ್ತದೆ).

ವೈಯಕ್ತಿಕ ಪ್ಲಾನ್‌ಗಳ (Pro, Max) ವಿಷಯದಲ್ಲಿ, ಮಿತಿ ತಲುಪಿದಾಗ ನಿಮ್ಮದೇ ಖಾತೆಗಳು ಒಂದರ ಕೆಲಸವನ್ನು ಇನ್ನೊಂದು ತಾನಾಗಿ ವಹಿಸಿಕೊಳ್ಳಬಹುದೇ ಎಂಬುದನ್ನು Anthropic ನ ನಿಯಮಗಳು ಹೇಳುವುದಿಲ್ಲ. Anthropic ಸ್ಪಷ್ಟವಾಗಿ ಅನುಮತಿಸದ ಹೊರತು, [ಗ್ರಾಹಕ ನಿಯಮಗಳು (Consumer Terms)](https://www.anthropic.com/legal/consumer-terms) ಸೇವೆಗಳನ್ನು "through automated or non-human means, whether through a bot, script, or otherwise" (ಬಾಟ್, ಸ್ಕ್ರಿಪ್ಟ್ ಅಥವಾ ಬೇರೆ ಯಾವುದೇ ರೀತಿಯ ಸ್ವಯಂಚಾಲಿತ ಅಥವಾ ಮಾನವೇತರ ವಿಧಾನಗಳ ಮೂಲಕ) ಬಳಸುವುದನ್ನು ನಿಷೇಧಿಸುತ್ತವೆ; ಸ್ಥಳಾಂತರದ ವೇಳೆ ccam ನಿಮ್ಮ ಪರವಾಗಿ ಮೇಲಿನ ನಿಗದಿತ ಸಂದೇಶಗಳಲ್ಲಿ ಒಂದನ್ನು ಕಳುಹಿಸುತ್ತದೆ. 2026 ರ ನವೆಂಬರ್ 12 ರಿಂದ ಜಾರಿಯಲ್ಲಿರುವ [ಬಳಕೆಯ ನೀತಿ (Usage Policy)](https://www.anthropic.com/legal/aup) ನಿಷೇಧಿಸುವ ವಿಷಯಗಳ ಪಟ್ಟಿಯಲ್ಲಿ "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (ನಮ್ಮ ಉತ್ಪನ್ನಗಳಲ್ಲಿ ಇರುವ ಸಾಮರ್ಥ್ಯಗಳು, ನಿರ್ಬಂಧಗಳು ಅಥವಾ ಸುರಕ್ಷತಾ ಕ್ರಮಗಳನ್ನು ಉದ್ದೇಶಪೂರ್ವಕವಾಗಿ ತಪ್ಪಿಸುವುದು ಅಥವಾ ಅವುಗಳಿಗೆ ಅಡ್ಡಿಪಡಿಸುವುದು) ಎಂಬುದೂ ಇದೆ.

`auto_switch` ಈ ನಿಯಮಗಳಿಗೆ ಅನುಗುಣವಾಗಿದೆ ಎಂದು ccam ಹೇಳಿಕೊಳ್ಳುವುದಿಲ್ಲ. ಇದನ್ನು ಆನ್ ಮಾಡಬೇಕೇ ಎಂಬ ನಿರ್ಧಾರ ನಿಮ್ಮದು, ಅದರ ಅಪಾಯವೂ ನಿಮ್ಮದೇ: ನಿಯಮಗಳ ಉಲ್ಲಂಘನೆ ಆಗಿದೆ ಎಂದು Anthropic ಭಾವಿಸಿದರೆ, ಅದು ಖಾತೆಯನ್ನು, ಇಲ್ಲವೇ Team ಅಥವಾ Enterprise ಸಂಸ್ಥೆಯ ಪ್ರವೇಶವನ್ನೇ ಅಮಾನತುಗೊಳಿಸಬಹುದು.

## ಸಂಬಂಧಿತ

- [ಮಿತಿ ತಲುಪಿದಾಗ ಮುಂದುವರಿಸುವುದು](/features/next)
- [ccam ಖಾತೆಯನ್ನು ಹೇಗೆ ಆಯ್ಕೆಮಾಡುತ್ತದೆ](/docs/account-selection)
- [ಎಲ್ಲಾ ಖಾತೆಗಳ ಬಳಕೆ](/features/usage)
- [ಪರಿಶೀಲನೆ ಮತ್ತು ದುರಸ್ತಿ](/features/doctor)
