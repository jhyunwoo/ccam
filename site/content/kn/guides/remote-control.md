---
title: "ccam ಜೊತೆ Remote Control ಬಳಸುವುದು"
description: "ccam <name> rc ಬಳಸಿ ಯಾವುದೇ ಖಾತೆಯಾಗಿ Claude Code Remote Control ಆರಂಭಿಸಿ: ಅನ್ವಯಿಸುವ ಆಯ್ಕೆಗಳು, ಹಂಚಿಕೊಂಡ MCP ಸರ್ವರ್‌ಗಳ ನಕಲು ಏಕೆ, ಸಮಸ್ಯೆಗಳ ಪರಿಹಾರ."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` Claude Code ನ Remote Control ಅನ್ನು `work` ಖಾತೆಯಾಗಿ ಆರಂಭಿಸುತ್ತದೆ. ಆಗ ಈ ಕಂಪ್ಯೂಟರ್‌ನಲ್ಲಿರುವ ಸೆಷನ್‌ಗಳನ್ನು claude.ai/code ನಿಂದ ಅಥವಾ Claude ಮೊಬೈಲ್ ಆ್ಯಪ್‌ನಿಂದ ನಿಯಂತ್ರಿಸಬಹುದು. ಇದು `claude rc` ನಂತೆಯೇ ಕೆಲಸ ಮಾಡುತ್ತದೆ; ವ್ಯತ್ಯಾಸ ಒಂದೇ. Remote Control ಸೆಷನ್‌ಗಳು ಸರ್ವರ್‌ಗಳನ್ನು ಖಾತೆಯ `.claude.json` ನಿಂದ ಮಾತ್ರ ಓದುತ್ತವೆ. ಹಾಗಾಗಿ ಖಾತೆ MCP ಸರ್ವರ್‌ಗಳನ್ನು ಹಂಚಿಕೊಳ್ಳುತ್ತಿದ್ದರೆ, ಅವನ್ನು ಆ ಫೈಲ್‌ಗೆ ನಕಲಿಸಬೇಕೇ ಎಂದು ccam ಒಮ್ಮೆ ಕೇಳುತ್ತದೆ.

## ಆರಂಭಿಸುವುದು

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` Remote Control ಅನ್ನು `work` ಖಾತೆಯಾಗಿ ಆರಂಭಿಸುತ್ತದೆ; `ccam 2 rc` ಕೊಟ್ಟರೆ, `ccam list` ನಲ್ಲಿ 2 ನೇ ಸಂಖ್ಯೆಯಲ್ಲಿರುವ ಖಾತೆಯಾಗಿ ಆರಂಭವಾಗುತ್ತದೆ. `remote-control` ಎಂಬುದು `rc` ನ ಪೂರ್ಣ ಹೆಸರು. [ಶಾರ್ಟ್‌ಕಟ್](/features/shortcuts) ಕೂಡ ಹೀಗೆಯೇ ಕೆಲಸ ಮಾಡುತ್ತದೆ: `ccwork rc` ಎಂದರೆ `ccam work rc`. ನೀವು ಕೆಲಸ ಮಾಡಬೇಕಾದ ಫೋಲ್ಡರ್‌ನಲ್ಲೇ ಕಮಾಂಡ್ ರನ್ ಮಾಡಿ. ನಂತರ claude.ai/code ಅಥವಾ Claude ಆ್ಯಪ್ ತೆರೆಯಿರಿ; ಅದು `work` ಬಳಸುವ ಅದೇ Claude ಖಾತೆಯಿಂದ ಸೈನ್ ಇನ್ ಆಗಿರಬೇಕು.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` ನಂತರದ ಆಯ್ಕೆಗಳು ಬದಲಾಗದೆ Remote Control ಗೆ ಹೋಗುತ್ತವೆ: `--name laptop` claude.ai/code ನಲ್ಲಿ ಕಾಣುವ ಸೆಷನ್‌ಗೆ ಹೆಸರು ಕೊಡುತ್ತದೆ; `--spawn worktree` ಪ್ರತಿ ಹೊಸ ಸೆಷನ್ ಅನ್ನು ಅದರದೇ git worktree ನಲ್ಲಿ ಆರಂಭಿಸುತ್ತದೆ ([Remote Control ಆಯ್ಕೆಗಳು](#remote-control-options)).

```sh
ccam --dry-run work rc
```

ಖಾತೆಯ ಹೆಸರಿಗಿಂತ ಮೊದಲು `--dry-run` ಕೊಟ್ಟರೆ, ccam ಕಮಾಂಡ್ ಅನ್ನು ರನ್ ಮಾಡುವ ಬದಲು ಮುದ್ರಿಸುತ್ತದೆ ([ccam ಆಯ್ಕೆಗಳು](#ccam-options-and-settings)).

## ಆಯ್ಕೆಗಳು

ಇಲ್ಲಿ ಎರಡು ಬಗೆಯ ಆಯ್ಕೆಗಳು ಬರುತ್ತವೆ. ccam ನ ಸ್ವಂತ ಆಯ್ಕೆಗಳು ಖಾತೆಯ ಹೆಸರಿಗಿಂತ ಮೊದಲು ಬರುತ್ತವೆ, ಇಲ್ಲವೇ ccam ನ ಸೆಟ್ಟಿಂಗ್‌ಗಳಲ್ಲಿ ಇರುತ್ತವೆ. Remote Control ನ ಆಯ್ಕೆಗಳು `rc` ನಂತರ ಬಂದು, ಬದಲಾಗದೆ Claude Code ಗೆ ತಲುಪುತ್ತವೆ.

### ccam ಆಯ್ಕೆಗಳು ಮತ್ತು ಸೆಟ್ಟಿಂಗ್‌ಗಳು

| ಆಯ್ಕೆ ಅಥವಾ ಸೆಟ್ಟಿಂಗ್ | ಏನು ಮಾಡುತ್ತದೆ | ಡೀಫಾಲ್ಟ್ |
| --- | --- | --- |
| `--dry-run` (ಖಾತೆಯ ಹೆಸರಿಗಿಂತ ಮೊದಲು) | ಎನ್ವಿರಾನ್‌ಮೆಂಟ್ ಮತ್ತು ಕಮಾಂಡ್ ಅನ್ನು, MCP ಸೂಚನೆ ಇದ್ದರೆ ಅದನ್ನೂ ಮುದ್ರಿಸುತ್ತದೆ. ಏನನ್ನೂ ಕೇಳುವುದಿಲ್ಲ, ನಕಲಿಸುವುದೂ ಇಲ್ಲ | ಆಫ್ |
| `~/.config/ccam/config.toml` ನ ಮೇಲ್ಭಾಗದಲ್ಲಿ `mcp_strategy = "sync"` | Remote Control ಆಗಿರಲಿ ಇಲ್ಲದಿರಲಿ, ಪ್ರತಿ ಆರಂಭಕ್ಕೂ ಮೊದಲು ಗುಂಪಿನ ಸರ್ವರ್‌ಗಳನ್ನು `.claude.json` ಗೆ ನಕಲಿಸುತ್ತದೆ; ಹಾಗಾಗಿ ccam ಏನನ್ನೂ ಕೇಳುವುದೇ ಇಲ್ಲ | `"flag"` |
| `ccam group leave <group> work` | ಖಾತೆಯ ಜೊತೆ MCP ಹಂಚಿಕೊಳ್ಳುವ ಗುಂಪಿನಿಂದ ಅದನ್ನು ಹೊರತೆಗೆಯುತ್ತದೆ. ಗುಂಪಿನ ಸರ್ವರ್‌ಗಳು ಖಾತೆಯ ಸ್ವಂತ ಸರ್ವರ್‌ಗಳಾಗಿ ಅದರ `.claude.json` ಗೆ ನಕಲಾಗುತ್ತವೆ; ಹಾಗಾಗಿ Remote Control ಗೆ ಅವು ಸಿಗುತ್ತವೆ, ccam ಏನನ್ನೂ ಕೇಳುವುದೂ ಇಲ್ಲ. `--fresh` ಕೊಟ್ಟರೆ ಖಾತೆಯಲ್ಲಿ ಅದರ ಸ್ವಂತ ಸರ್ವರ್‌ಗಳು ಮಾತ್ರ ಉಳಿಯುತ್ತವೆ | `default` ಗುಂಪಿನಲ್ಲಿ |

ಖಾತೆ MCP ಸರ್ವರ್‌ಗಳನ್ನು ಹಂಚಿಕೊಳ್ಳುತ್ತಿದ್ದು, ಅದರ `.claude.json` ನಲ್ಲಿ ಗುಂಪಿನ ಈಗಿನ ಪಟ್ಟಿ ಇಲ್ಲದಿದ್ದರೆ ಅಥವಾ ನಕಲಿಸಿದ ಸರ್ವರ್ ಅಲ್ಲಿಂದ ಕಾಣೆಯಾಗಿದ್ದರೆ, ccam `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]` ಎಂದು ಕೇಳುತ್ತದೆ. `y` ಒತ್ತಿದರೆ ಸರ್ವರ್‌ಗಳು ನಕಲಾಗುತ್ತವೆ; `N` ಅಥವಾ Enter ಒತ್ತಿದರೆ ಅವು ಇಲ್ಲದೆಯೇ Remote Control ಆರಂಭವಾಗುತ್ತದೆ.

### Remote Control ಆಯ್ಕೆಗಳು

`rc` ನಂತರದ ಎಲ್ಲವೂ Claude Code ಗೆ ಸೇರಿದ್ದು. ಕೆಳಗಿನವು Claude Code 2.1.304 ನಲ್ಲಿ `claude remote-control` ನ ಆಯ್ಕೆಗಳು; ನಿಮ್ಮ ಆವೃತ್ತಿಯ ಪಟ್ಟಿಯನ್ನು `ccam work rc --help` ಮುದ್ರಿಸುತ್ತದೆ.

| ಆಯ್ಕೆ | ಏನು ಮಾಡುತ್ತದೆ |
| --- | --- |
| `--name <name>` | claude.ai/code ನಲ್ಲಿ ಕಾಣುವ ಸೆಷನ್‌ನ ಹೆಸರು |
| `--remote-control-session-name-prefix <prefix>` | ತಾನಾಗಿ ರಚನೆಯಾಗುವ ಸೆಷನ್ ಹೆಸರುಗಳ ಆರಂಭದಲ್ಲಿ ಬರುವ ಪದ (ಡೀಫಾಲ್ಟ್: ಹೋಸ್ಟ್ ಹೆಸರು) |
| `-c`, `--continue` | ಈ ಫೋಲ್ಡರ್‌ಗಾಗಿ Remote Control ಕೊನೆಯದಾಗಿ ದಾಖಲಿಸಿದ ಸೆಷನ್‌ಗೆ ಮತ್ತೆ ಸೇರುತ್ತದೆ (ಸುಮಾರು 4 ಗಂಟೆಗಳ ಒಳಗೆ) |
| `--session-id <id>` | ನಿರ್ದಿಷ್ಟ ಸೆಷನ್‌ಗೆ ಮತ್ತೆ ಸೇರುತ್ತದೆ |
| `--permission-mode <mode>` | ಹೊಸ ಸೆಷನ್‌ಗಳ ಅನುಮತಿ ಮೋಡ್: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` ಅಥವಾ `plan` |
| `--spawn <mode>` | `same-dir` (ಡೀಫಾಲ್ಟ್), `worktree` (ಪ್ರತಿ ಸೆಷನ್‌ಗೆ ಒಂದು git worktree) ಅಥವಾ `session` (ಒಂದೇ ಸೆಷನ್; ಅದು ಮುಗಿದಾಗ Remote Control ಕೂಡ ನಿಲ್ಲುತ್ತದೆ) |
| `--capacity <N>` | `same-dir` ಮತ್ತು `worktree` ಮೋಡ್‌ಗಳಲ್ಲಿ ಒಂದೇ ಸಮಯದಲ್ಲಿ ನಡೆಯಬಹುದಾದ ಗರಿಷ್ಠ ಸೆಷನ್‌ಗಳು (ಡೀಫಾಲ್ಟ್ 32) |
| `--[no-]create-session-in-dir` | ಆರಂಭದಲ್ಲೇ ಈಗಿನ ಫೋಲ್ಡರ್‌ನಲ್ಲಿ ಮೊದಲ ಸೆಷನ್ ರಚಿಸುತ್ತದೆ (ಡೀಫಾಲ್ಟ್ ಆನ್) |
| `--[no-]chrome` | ಹೊಸ ಸೆಷನ್‌ಗಳಿಗೆ Claude in Chrome (ಡೀಫಾಲ್ಟ್ ಆಫ್) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | ಡೀಬಗ್ ಮತ್ತು ವಿವರವಾದ ಔಟ್‌ಪುಟ್ |

Claude Code ನ ಕಮಾಂಡ್ ಅನ್ನು ccam ಕೂಡ Claude Code ಓದುವ ರೀತಿಯಲ್ಲೇ ಓದುತ್ತದೆ: ಆಯ್ಕೆಗಳನ್ನು ಅವುಗಳ ಮೌಲ್ಯಗಳ ಸಹಿತ ದಾಟಿ ಹೋಗುತ್ತದೆ. ಹಾಗಾಗಿ `ccam work rc --name laptop` ಮತ್ತು `ccam work --model opus rc` ಎರಡೂ Remote Control ಅನ್ನು ಆರಂಭಿಸುತ್ತವೆ. ccam ಗೆ ಗೊತ್ತಿಲ್ಲದ ಆಯ್ಕೆಯನ್ನು ಅದು ಮೌಲ್ಯವಿಲ್ಲದ ಆಯ್ಕೆ ಎಂದು ಎಣಿಸುತ್ತದೆ; ಹಾಗಾಗಿ ಸುರಕ್ಷಿತವಾಗಿರಲು `rc` ಅನ್ನು ಖಾತೆಯ ಹೆಸರಿನ ತಕ್ಷಣ ನಂತರ ಇಡಿ.

## ccam ಏನು ಮಾಡುತ್ತದೆ

ಆರಂಭ ಎಂದಿನ ಹಂತಗಳಲ್ಲೇ ನಡೆಯುತ್ತದೆ ([ಖಾತೆ ಬದಲಾಯಿಸುವುದು](/features/launch)); ಬದಲಾವಣೆ ಇರುವುದು MCP ಹಂತದಲ್ಲಿ ಮಾತ್ರ:

<!-- motion:launch-rc -->

1. ಯಾವುದೇ ಆರಂಭದಲ್ಲಿ ಮಾಡುವಂತೆ, ccam ಖಾತೆಯನ್ನು ಹುಡುಕಿ, ಅದರ ಹಂಚಿಕೆ ಲಿಂಕ್‌ಗಳನ್ನು ಪರಿಶೀಲಿಸಿ, `claude` ಎಲ್ಲಿದೆ ಎಂದು ಕಂಡುಹಿಡಿಯುತ್ತದೆ.
2. ಕಮಾಂಡ್ `rc` ಅಥವಾ `remote-control` ಎಂದು ಗುರುತಿಸಿ, `--mcp-config` ಅನ್ನು ಸೇರಿಸುವುದಿಲ್ಲ.
3. ಖಾತೆ MCP ಸರ್ವರ್‌ಗಳನ್ನು ಹಂಚಿಕೊಳ್ಳುತ್ತಿದ್ದರೆ, ಗುಂಪಿನ `mcp.json` ಅನ್ನು `~/.local/state/ccam/mcp/work/` ನಲ್ಲಿರುವ `sync-stamp` ಜೊತೆ ಹೋಲಿಸಿ, ಗುಂಪಿನ ಪ್ರತಿ ಸರ್ವರ್ ಇನ್ನೂ `.claude.json` ನಲ್ಲಿ ಇದೆಯೇ ಎಂದು ಪರಿಶೀಲಿಸುತ್ತದೆ. `.claude.json` ನಲ್ಲಿ ಈಗಿನ ಸರ್ವರ್‌ಗಳು ಈಗಾಗಲೇ ಇದ್ದರೆ ಅಥವಾ ಗುಂಪಿನಲ್ಲಿ ಸರ್ವರ್‌ಗಳೇ ಇಲ್ಲದಿದ್ದರೆ, ನೇರವಾಗಿ ಹಂತ 6 ಕ್ಕೆ ಹೋಗುತ್ತದೆ.
4. ಇಲ್ಲದಿದ್ದರೆ, ಸೆಷನ್‌ಗಳಿಗೆ ಸಿಗದೇ ಹೋಗುವ ಸರ್ವರ್‌ಗಳನ್ನು ಹೆಸರಿಸುತ್ತದೆ:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. `y` ಒತ್ತಿದರೆ, `.claude.json` ನ ಬ್ಯಾಕಪ್ ಉಳಿಸಿ, Claude Code ನ ಸ್ವಂತ ಲಾಕ್ ಹಿಡಿದು, ಗುಂಪಿನ ಸರ್ವರ್‌ಗಳನ್ನು `mcpServers` ಗೆ ಸೇರಿಸುತ್ತದೆ; ಖಾತೆಯ ಉಳಿದ ಸರ್ವರ್‌ಗಳು ಹಾಗೆಯೇ ಇರುತ್ತವೆ. ಗುಂಪಿನ ಸರ್ವರ್‌ನದೇ ಹೆಸರಿನ ಸ್ವಂತ ಸರ್ವರ್ ಖಾತೆಯಲ್ಲಿ ಇದ್ದರೆ, ccam ಖಾತೆಯ ಸರ್ವರ್ ಅನ್ನೇ ಉಳಿಸಿ, ಆ ವಿಷಯ ತಿಳಿಸುತ್ತದೆ. `N` ಒತ್ತಿದರೆ, ಟರ್ಮಿನಲ್ ಇಲ್ಲದಿದ್ದರೆ ಅಥವಾ ಖಾತೆ ರನ್ ಆಗುತ್ತಿದ್ದರೆ, ಏನನ್ನೂ ಬದಲಾಯಿಸದೆ ಅದನ್ನೇ ತಿಳಿಸುತ್ತದೆ:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. ಸೆಷನ್ ಅನ್ನು ದಾಖಲಿಸಿ, `CLAUDE_CONFIG_DIR` ಅನ್ನು ಖಾತೆಯ ಫೋಲ್ಡರ್‌ಗೆ ಹೊಂದಿಸಿ, `exec` ಮೂಲಕ ತನ್ನ ಜಾಗದಲ್ಲಿ `claude rc` ಅನ್ನು ರನ್ ಮಾಡುತ್ತದೆ.

ಆಮೇಲೆ Remote Control ಸರ್ವರ್ ಆಗಿ ರನ್ ಆಗುತ್ತಲೇ ಇರುತ್ತದೆ. ಅದು ನಿಮಗಾಗಿ ಆರಂಭಿಸುವ ಪ್ರತಿ ಸೆಷನ್ ಆ ಪ್ರೊಸೆಸ್‌ನ ಚೈಲ್ಡ್ ಪ್ರೊಸೆಸ್; ಹಾಗಾಗಿ ಪ್ರತಿ ಸೆಷನ್ `work` ಆಗಿಯೇ ರನ್ ಆಗುತ್ತದೆ: `work` ನ ಲಾಗಿನ್, ಸೆಟ್ಟಿಂಗ್‌ಗಳು ಮತ್ತು ಸಂಭಾಷಣೆಯ ಇತಿಹಾಸದೊಂದಿಗೆ. ಅದರ ಬಳಕೆಯೂ `work` ನ ಬಳಕೆಯ ಮಿತಿಗೇ ಎಣಿಕೆಯಾಗುತ್ತದೆ. ccam ಆರಂಭಿಸಿದ Remote Control ಸರ್ವರ್ ರನ್ ಆಗುತ್ತಿರುವವರೆಗೆ, ccam ಆ ಖಾತೆಯನ್ನು ರನ್ ಆಗುತ್ತಿರುವ ಖಾತೆ ಎಂದೇ ಪರಿಗಣಿಸುತ್ತದೆ. ಸಾಮಾನ್ಯ `claude remote-control` ನಿಂದ ಆರಂಭಿಸಿದ ಸರ್ವರ್ ಅದರಲ್ಲಿ ಸೆಷನ್‌ಗಳಿರುವವರೆಗೆ ಮಾತ್ರ ಲೆಕ್ಕಕ್ಕೆ ಬರುತ್ತದೆ; ಇನ್ನೂ ಒಂದೂ ಸೆಷನ್ ಇಲ್ಲದ ಅಂಥ ಸರ್ವರ್ ccam ಗೆ ಕಾಣುವುದಿಲ್ಲ.

ಡ್ರೈ ರನ್‌ನಲ್ಲಿ ಈ ವ್ಯತ್ಯಾಸ ಕಾಣುತ್ತದೆ. ಸಾಮಾನ್ಯ ಆರಂಭದಲ್ಲಿ ಗುಂಪಿನ ಸರ್ವರ್‌ಗಳು ಆರ್ಗ್ಯುಮೆಂಟ್ ಆಗಿ ಹೋಗುತ್ತವೆ; Remote Control ನಲ್ಲಿ ಹೋಗುವುದಿಲ್ಲ:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## ಇದು ಹೀಗೇಕೆ ಕೆಲಸ ಮಾಡುತ್ತದೆ

**Remote Control `--mcp-config` ಅನ್ನು ಒಪ್ಪುವುದಿಲ್ಲ.** ಸಾಮಾನ್ಯ ಆರಂಭಗಳಲ್ಲಿ ccam ಗುಂಪಿನ ಸರ್ವರ್‌ಗಳನ್ನು `--mcp-config=<path>` ಆಗಿ Claude Code ಗೆ ಕೊಡುತ್ತದೆ; Claude Code ನ ಫೈಲ್‌ಗಳಿಗೆ ಏನನ್ನೂ ಬರೆಯುವುದಿಲ್ಲ. `claude remote-control` ತನ್ನ ಕಮಾಂಡ್ ಹೆಸರಿಗಿಂತ ಮೊದಲು ಬಂದ ಆ ಆಯ್ಕೆಯನ್ನು ನಿರಾಕರಿಸುತ್ತದೆ, ಹೆಸರಿನ ನಂತರ ಬಂದರೂ ಒಪ್ಪುವುದಿಲ್ಲ. ಹಾಗಾಗಿ ccam 0.6.0 ಕ್ಕಿಂತ ಮೊದಲು, MCP ಸರ್ವರ್‌ಗಳನ್ನು ಹಂಚಿಕೊಳ್ಳುತ್ತಿದ್ದ ಪ್ರತಿ ಖಾತೆಗೂ `ccam work rc` ವಿಫಲವಾಗುತ್ತಿತ್ತು. ಈಗ ccam ಆ ಆಯ್ಕೆಯನ್ನು ಸೇರಿಸುವುದಿಲ್ಲ.

**ಅದರ ಸೆಷನ್‌ಗಳು ಸರ್ವರ್‌ಗಳನ್ನು `.claude.json` ನಿಂದ ಮಾತ್ರ ಓದುತ್ತವೆ.** Remote Control ಆರಂಭಿಸುವ ಸೆಷನ್‌ಗಳಿಗೆ ಕಮಾಂಡ್ ಲೈನ್‌ನ ಆಯ್ಕೆಗಳು ಸಿಗುವುದಿಲ್ಲ. ಬಳಕೆದಾರ ಮಟ್ಟದ MCP ಸರ್ವರ್‌ಗಳು ಅವಕ್ಕೆ ಸಿಗುವುದು ಖಾತೆಯ `.claude.json` ನಲ್ಲಿ ಮಾತ್ರ. ಆ ಫೈಲ್‌ನಲ್ಲಿ ಖಾತೆಯ ಲಾಗಿನ್ ವಿವರಗಳು ಮತ್ತು ಫೋಲ್ಡರ್‌ವಾರು ಸ್ಥಿತಿಯೂ ಇರುತ್ತವೆ. ಹಾಗಾಗಿ `settings.json` ಗೆ ಮಾಡುವಂತೆ ccam ಅದನ್ನು ಹಂಚಿಕೊಂಡ ನಕಲಿಗೆ ಲಿಂಕ್ ಮಾಡಲು ಆಗುವುದಿಲ್ಲ. ಹಂಚಿಕೊಂಡ ಪಟ್ಟಿಯನ್ನು ಸೆಷನ್‌ಗಳಿಗೆ ತಲುಪಿಸಲು ಇರುವ ದಾರಿ ಒಂದೇ: ಸರ್ವರ್‌ಗಳನ್ನು ಆ ಫೈಲ್‌ಗೆ ನಕಲಿಸುವುದು.

**ಬರೆಯುವ ಮೊದಲು ccam ಕೇಳುತ್ತದೆ.** ಡೀಫಾಲ್ಟ್ ಫ್ಲ್ಯಾಗ್ ವಿಧಾನದಲ್ಲಿ, ಆರಂಭದ ಸಮಯದಲ್ಲಿ ccam `.claude.json` ಅನ್ನು ಮುಟ್ಟುವುದಿಲ್ಲ. ಅಲ್ಲಿ ಬರೆಯಲೇಬೇಕಾದ ಆರಂಭ Remote Control ಒಂದೇ. ಹಾಗಾಗಿ ccam ಮೊದಲು ಕೇಳಿ, ಬ್ಯಾಕಪ್ ಇಡುತ್ತದೆ; `mcpServers` ಬಿಟ್ಟು ಬೇರೇನನ್ನೂ ಮುಟ್ಟುವುದಿಲ್ಲ. (ಆರಂಭದ ಹೊರಗೆ ಅಲ್ಲಿ ಬರೆಯುವ ಕೆಲಸಗಳು ಇನ್ನೂ ಇವೆ: MCP ಹಂಚಿಕೆಯನ್ನು ಬಿಡುವುದು ಅಥವಾ ಸೇರುವುದು ಮತ್ತು `ccam mcp import`. ಅವುಗಳ ಯೋಜನೆಗಳು ಇದನ್ನು ಮೊದಲೇ ತಿಳಿಸುತ್ತವೆ.)

**ಖಾತೆ ರನ್ ಆಗುತ್ತಿರುವಾಗ ccam ಬರೆಯುವುದಿಲ್ಲ.** ಸೆಷನ್ ನಡೆಯುತ್ತಿರುವಾಗ Claude Code `.claude.json` ಅನ್ನು ಮತ್ತೆ ಮತ್ತೆ ಬರೆಯುತ್ತದೆ. ಹೊರಗಿನಿಂದ ಮಾಡಿದ ಬದಲಾವಣೆ ಕಳೆದುಹೋಗುತ್ತದೆ, ಇಲ್ಲವೇ Claude Code ನ ಬರಹ ಅದನ್ನು ಅಳಿಸಿಹಾಕುತ್ತದೆ. ಅದಕ್ಕಾಗಿಯೇ ಖಾತೆಯ ಯಾವುದೇ ಸೆಷನ್ ರನ್ ಆಗುತ್ತಿದ್ದರೆ ccam ನಕಲಿಸುವುದಿಲ್ಲ; ಇನ್ನೊಂದು Remote Control ಸರ್ವರ್ ಮತ್ತು ccam ಇಲ್ಲದೆ ಆರಂಭಿಸಿದ Claude Code ಕೂಡ ಇದರಲ್ಲಿ ಸೇರುತ್ತವೆ.

**ಪ್ರತಿ ಬದಲಾವಣೆಗೆ ಒಮ್ಮೆ ಮಾತ್ರ ಕೇಳುತ್ತದೆ.** ನಕಲಿಸಿದ ಮೇಲೆ, ಗುಂಪಿನ `mcp.json` ನ ಮಾರ್ಪಾಡು ಸಮಯ `sync-stamp` ನಲ್ಲಿ ಉಳಿಯುತ್ತದೆ. ಆ ಫೈಲ್ ಬದಲಾದಾಗ (ಉದಾಹರಣೆಗೆ `ccam mcp add` ನಂತರ) ಅಥವಾ ನಕಲಿಸಿದ ಸರ್ವರ್ `.claude.json` ನಿಂದ ಕಾಣೆಯಾದಾಗ ಮಾತ್ರ ccam ಮತ್ತೆ ಕೇಳುತ್ತದೆ. ನೀವು `N` ಎಂದು ಉತ್ತರಿಸಿದರೆ ನಕಲು ಇನ್ನೂ ಆಗಿರುವುದಿಲ್ಲ; ಹಾಗಾಗಿ ಪ್ರತಿ Remote Control ಆರಂಭದಲ್ಲೂ ccam ಕೇಳುತ್ತದೆ.

**`ccam mcp` ನಕಲುಗಳನ್ನು ನವೀಕೃತವಾಗಿ ಇಡುತ್ತದೆ.** ಹೆಸರು ಒಂದೇ ಆದಾಗ `.claude.json` ನಲ್ಲಿನ ನಮೂದಿಗೆ `--mcp-config` ಗಿಂತ ಆದ್ಯತೆ. ಹಾಗಾಗಿ ಹಳೆಯ ನಕಲು ಉಳಿದರೆ, ಸಾಮಾನ್ಯ ಆರಂಭಗಳಲ್ಲೂ ಅದು ಹೊಸ ವ್ಯಾಖ್ಯಾನವನ್ನು ಮರೆಮಾಡುತ್ತದೆ. ಆದ್ದರಿಂದ ರನ್ ಆಗುತ್ತಿಲ್ಲದ ಪ್ರತಿ ಖಾತೆಯ ನಕಲನ್ನು `ccam mcp add`, `add-json`, `remove`, `import` ಹಾಗೂ `ccam migrate` ನವೀಕರಿಸುತ್ತವೆ; ನಕಲು ಬದಲಾದಾಗ ಅದನ್ನು ತಿಳಿಸುತ್ತವೆ:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**ಟರ್ಮಿನಲ್ ಇಲ್ಲದಿದ್ದರೆ ಉತ್ತರ "ಇಲ್ಲ".** Remote Control ಹಲವು ಬಾರಿ ಸ್ಕ್ರಿಪ್ಟ್, ಸೇವೆ ಅಥವಾ `nohup` ನಿಂದ ರನ್ ಆಗುತ್ತದೆ; ಅಲ್ಲಿ ಉತ್ತರಿಸಲು ಯಾರೂ ಇರುವುದಿಲ್ಲ. ಆಗ ccam ಕಾಯುತ್ತ ಕೂರದೆ, ಸರ್ವರ್‌ಗಳಿಲ್ಲದೆಯೇ ಆರಂಭಿಸುತ್ತದೆ.

## ಸಮಸ್ಯೆಗಳು ಮತ್ತು ಪರಿಹಾರಗಳು

### Remote Control ಸೆಷನ್‌ಗಳಲ್ಲಿ ಹಂಚಿಕೊಂಡ MCP ಸರ್ವರ್‌ಗಳು ಇಲ್ಲ

ಕಾರಣ ಇವುಗಳಲ್ಲಿ ಒಂದು: ಪ್ರಶ್ನೆಗೆ `N` ಎಂಬ ಉತ್ತರ ಸಿಕ್ಕಿತ್ತು, ಟರ್ಮಿನಲ್ ಇರಲಿಲ್ಲ ಅಥವಾ ಖಾತೆ ರನ್ ಆಗುತ್ತಿತ್ತು. Remote Control ನಿಲ್ಲಿಸಿ, ಖಾತೆಯ ಇತರ ಸೆಷನ್‌ಗಳನ್ನು ಮುಚ್ಚಿ, ಟರ್ಮಿನಲ್‌ನಲ್ಲಿ `ccam work rc` ಅನ್ನು ಮತ್ತೆ ರನ್ ಮಾಡಿ; `y` ಎಂದು ಉತ್ತರಿಸಿ. ಈ ಪ್ರಶ್ನೆಯೇ ಬೇಡವೆಂದರೆ `~/.config/ccam/config.toml` ನಲ್ಲಿ `mcp_strategy = "sync"` ಹೊಂದಿಸಿ. ಸೆಷನ್ ನಡೆಯುತ್ತಿರುವಾಗ ಅದರಲ್ಲಿರುವ ಸರ್ವರ್‌ಗಳು ಬದಲಾಗುವುದಿಲ್ಲ; ಹಾಗಾಗಿ ನಕಲಿಸಿದ ಮೇಲೆ ಹೊಸ ಸೆಷನ್ ಆರಂಭಿಸಿ.

### "Account work is running, so its .claude.json is left alone"

`work` ನ ಯಾವುದೋ ಸೆಷನ್ ಇನ್ನೂ ತೆರೆದಿದೆ: ಸಾಮಾನ್ಯ `ccam work`, ಶಾರ್ಟ್‌ಕಟ್ ಅಥವಾ ಇನ್ನೊಂದು Remote Control ಸರ್ವರ್. ಅದನ್ನು ಮುಚ್ಚಿ, `ccam work rc` ಅನ್ನು ಮತ್ತೆ ರನ್ ಮಾಡಿ. ಬೇರೆ ಖಾತೆ ನಡೆಸುತ್ತಿರುವ ಸೆಷನ್‌ಗಳು ಲೆಕ್ಕಕ್ಕೆ ಬರುವುದಿಲ್ಲ.

### ccam ಪ್ರತಿ ಸಲವೂ ಕೇಳುತ್ತದೆ

ನೀವು ಇನ್ನೂ ಸರ್ವರ್‌ಗಳನ್ನು ನಕಲಿಸಿಲ್ಲ. ಒಮ್ಮೆ `y` ಎಂದು ಉತ್ತರಿಸಿ ಅಥವಾ `mcp_strategy = "sync"` ಹೊಂದಿಸಿ. Remote Control ನಲ್ಲಿ ಈ ಸರ್ವರ್‌ಗಳು ಎಂದಿಗೂ ಬೇಡವಾದರೆ, ಅವನ್ನು ಉಳಿಸಿಕೊಳ್ಳದೆ ಆ ಖಾತೆಯ MCP ಹಂಚಿಕೆಯನ್ನು ನಿಲ್ಲಿಸಿ: `ccam group leave default work --fresh`. ಇಲ್ಲವೇ, ಆ ಖಾತೆ ಇಲ್ಲದ ಪ್ರತ್ಯೇಕ ಗುಂಪಿನಲ್ಲಿ MCP ಇಡಿ. ಬರೀ `ccam group leave` ಆದರೆ ಗುಂಪಿನ ಸರ್ವರ್‌ಗಳು ಖಾತೆಯ `.claude.json` ಗೆ ನಕಲಾಗುತ್ತವೆ; ಹಾಗಾಗಿ Remote Control ಗೆ ಅವು ಸಿಗುತ್ತವೆ.

### `ccam work rc` ತಕ್ಷಣ `--mcp-config` ಬಗ್ಗೆ ದೋಷ ತೋರಿಸಿ ವಿಫಲವಾಗುತ್ತದೆ

ನಿಮ್ಮ ccam 0.6.0 ಗಿಂತ ಹಳೆಯದು; ಅದು Remote Control ಗೆ `--mcp-config` ಕೊಡುತ್ತದೆ. `ccam update` ರನ್ ಮಾಡಿ. ಈಗಿನ ccam ನಲ್ಲೂ ಇದೇ ದೋಷ ಬಂದರೆ, ಮೌಲ್ಯವಿರುವ ಯಾವುದೋ ಅಪರಿಚಿತ ಆಯ್ಕೆ `rc` ಗಿಂತ ಮೊದಲು ಬಂದಿದ್ದು, ccam ಆ ಮೌಲ್ಯವನ್ನೇ ಕಮಾಂಡ್ ಎಂದು ತಪ್ಪಾಗಿ ತಿಳಿದಿದೆ ಎಂದರ್ಥ. `rc` ಅನ್ನು ಖಾತೆಯ ಹೆಸರಿನ ತಕ್ಷಣ ನಂತರ ಇಡಿ.

### `ccam mcp` ನಿಂದ ಮಾಡಿದ ಬದಲಾವಣೆ Remote Control ಗೆ ತಲುಪುವುದಿಲ್ಲ

`ccam mcp add` ಮತ್ತು `remove` ರನ್ ಆಗುತ್ತಿಲ್ಲದ ಖಾತೆಗಳಲ್ಲಿ ಮಾತ್ರ ನಕಲುಗಳನ್ನು ನವೀಕರಿಸಿ, ಅದನ್ನು ತಿಳಿಸುತ್ತವೆ: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control ನಿಲ್ಲಿಸಿ ಮತ್ತೆ ಆರಂಭಿಸಿ; ಬದಲಾದ `mcp.json` ಅನ್ನು ಗಮನಿಸಿ ccam ಮತ್ತೆ ಕೇಳುತ್ತದೆ.

### ಗುಂಪಿನ ಸರ್ವರ್ ಬದಲು ನನ್ನದೇ ಸರ್ವರ್ ಬಳಕೆಯಾಗುತ್ತಿದೆ

ಗುಂಪಿನ ಸರ್ವರ್‌ನದೇ ಹೆಸರಿನ ಸ್ವಂತ ಸರ್ವರ್ ಖಾತೆಯಲ್ಲಿ ಇದ್ದರೆ, ನಕಲಿಸುವಾಗ ccam ಅದನ್ನು ಹಾಗೆಯೇ ಬಿಟ್ಟು ತಿಳಿಸುತ್ತದೆ: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. ಗುಂಪಿನ ಸರ್ವರ್ ಬೇಕಿದ್ದರೆ ಖಾತೆಯದನ್ನು ತೆಗೆದುಹಾಕಿ (`claude mcp remove -s user <name>`). ನಿಮ್ಮ ಆವೃತ್ತಿಯೇ ಎಲ್ಲಾ ಖಾತೆಗಳಿಗೂ ಬೇಕಿದ್ದರೆ, `ccam mcp import work <server> --force` ಬಳಸಿ ಅದನ್ನು ಗುಂಪಿಗೆ ಸರಿಸಿ. `.claude.json` ನ ಬ್ಯಾಕಪ್‌ಗಳು `~/.local/state/ccam/mcp/work/backups/` ನಲ್ಲಿ ಇರುತ್ತವೆ; ಅಲ್ಲಿ ಇತ್ತೀಚಿನ ಐದು ಮಾತ್ರ ಉಳಿಯುತ್ತವೆ.

### ನಕಲಿಸಿದ ಸರ್ವರ್‌ಗಳನ್ನು ತೆಗೆದುಹಾಕಬೇಕು

`ccam mcp remove <server>` ಸರ್ವರ್ ಅನ್ನು ಗುಂಪಿನಿಂದಲೂ ಪ್ರತಿಯೊಂದು ನಕಲಿನಿಂದಲೂ ತೆಗೆದುಹಾಕುತ್ತದೆ. ನಕಲಿಸುವ ಮೊದಲಿನ ಸ್ಥಿತಿಗೆ ಮರಳಬೇಕಿದ್ದರೆ, ಖಾತೆಯ ಯಾವ ಸೆಷನ್ ಕೂಡ ರನ್ ಆಗುತ್ತಿಲ್ಲದಾಗ `~/.local/state/ccam/mcp/work/backups/` ನಲ್ಲಿರುವ ಇತ್ತೀಚಿನ ಬ್ಯಾಕಪ್ ಅನ್ನು ಮರುಸ್ಥಾಪಿಸಿ.

### Remote Control ಫೋಲ್ಡರ್ ಅನ್ನು ನಂಬಬೇಕೇ ಎಂದು ಕೇಳುತ್ತದೆ, ಅಥವಾ ಟರ್ಮಿನಲ್ ಇಲ್ಲದಿದ್ದರೆ ನಿಂತುಹೋಗುತ್ತದೆ

ಫೋಲ್ಡರ್ ನಂಬಿಕೆ ಪ್ರತಿ ಖಾತೆಯ `.claude.json` ನಲ್ಲಿ ಪ್ರತ್ಯೇಕವಾಗಿ ಉಳಿಯುತ್ತದೆ. ಹಾಗಾಗಿ `personal` ಆಗಿ ನೀವು ನಂಬಿದ ಫೋಲ್ಡರ್ `work` ಗೆ ಹೊಸದು. ಆ ಫೋಲ್ಡರ್‌ನಲ್ಲಿ ಒಮ್ಮೆ `ccam work` ರನ್ ಮಾಡಿ ಒಪ್ಪಿಗೆ ಕೊಡಿ; ನಂತರ ಅಲ್ಲೇ Remote Control ಆರಂಭಿಸಿ.

### "You must be logged in with a Claude account that has a subscription"

Remote Control ಗೆ Claude ಚಂದಾದಾರಿಕೆಯ ಲಾಗಿನ್ ಬೇಕು. `ccam list` ನಲ್ಲಿ ಖಾತೆಯ ಇಮೇಲ್ ನೋಡಿ; ಬೇಕಿದ್ದರೆ `ccam login work` ಬಳಸಿ ಮತ್ತೆ ಸೈನ್ ಇನ್ ಮಾಡಿ.

### ಸೆಷನ್ ಫೋನ್‌ನಲ್ಲಿ ಕಾಣುವುದಿಲ್ಲ

Claude ಆ್ಯಪ್ ಅಥವಾ claude.ai/code ಬೇರೆ Claude ಖಾತೆಯಿಂದ ಸೈನ್ ಇನ್ ಆಗಿದೆ. `work` ಗೆ `ccam list` ತೋರಿಸುವ ಇಮೇಲ್ ಜೊತೆ ಅದನ್ನು ಹೋಲಿಸಿ ನೋಡಿ.

### ಈ ಫೋಲ್ಡರ್‌ನಲ್ಲಿ ಇನ್ನೊಂದು Claude Code ಸೆಷನ್ ಸಂಭಾಷಣೆಯ ಇತಿಹಾಸವನ್ನು ಹಂಚಿಕೊಳ್ಳುತ್ತಿದೆ ಎಂದು ccam ಎಚ್ಚರಿಸುತ್ತದೆ

ಅದೇ ಇತಿಹಾಸದ ಗುಂಪಿನಲ್ಲಿರುವ ಇನ್ನೊಂದು ಖಾತೆ ಇದೇ ಫೋಲ್ಡರ್‌ನಲ್ಲಿ ರನ್ ಆಗುತ್ತಿದೆ. ಎರಡೂ ಖಾತೆಗಳಿಂದ ಒಂದೇ ಸಂಭಾಷಣೆಯನ್ನು ಮುಂದುವರಿಸುವ ಸೆಷನ್‌ಗಳು ಇತಿಹಾಸವನ್ನು ಬೆರೆಸಿಬಿಡಬಹುದು. ಅವು ಬೇರೆ ಬೇರೆ ಸಂಭಾಷಣೆಗಳಲ್ಲಿ ಕೆಲಸ ಮಾಡುತ್ತವೆ ಎಂದಾದರೆ ಮಾತ್ರ `y` ಎಂದು ಉತ್ತರಿಸಿ; ಇಲ್ಲವೇ Remote Control ಅನ್ನು ಬೇರೆ ಫೋಲ್ಡರ್‌ನಲ್ಲಿ ಆರಂಭಿಸಿ.

## ಸಂಬಂಧಿತ

- [ಖಾತೆ ಬದಲಾಯಿಸುವುದು](/features/launch)
- [ಹಂಚಿಕೊಂಡ MCP ಸರ್ವರ್‌ಗಳು](/features/mcp)
- [ಖಾತೆಗಳ ನಡುವೆ ಹಂಚಿಕೆ](/features/share)
- [ಖಾತೆಗಳನ್ನು ಸೇರಿಸುವುದು](/features/accounts)
