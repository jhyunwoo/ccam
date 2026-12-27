---
title: "API ಕೀ ಖಾತೆಗಳು"
description: "ccam add --api ಬಳಸಿ Anthropic API ಅಥವಾ ಗೇಟ್‌ವೇಗಾಗಿ API ಕೀ ಖಾತೆ ಸೇರಿಸಿ; ccam ಕೀಯನ್ನು ಆರಂಭದಲ್ಲಿ ವೇರಿಯಬಲ್ ಅಥವಾ ಕಮಾಂಡ್‌ನಿಂದ ಓದುತ್ತದೆ, ಎಲ್ಲೂ ಉಳಿಸುವುದಿಲ್ಲ."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API ಕೀ ಖಾತೆಯಲ್ಲಿ Claude Code ಆರಂಭವಾಗುವುದು Claude ಚಂದಾದಾರಿಕೆಯ ಲಾಗಿನ್‌ನಿಂದಲ್ಲ, API ಕೀಯಿಂದ. ಕೀ Anthropic ನ API ಗೆ ಇರಬಹುದು ಅಥವಾ ಅದೇ Messages ಸ್ವರೂಪವನ್ನು ಬೆಂಬಲಿಸುವ ಯಾವುದೇ ಎಂಡ್‌ಪಾಯಿಂಟ್‌ಗೆ ಇರಬಹುದು; ಉದಾಹರಣೆಗೆ LiteLLM ಅಥವಾ OpenRouter ಗೇಟ್‌ವೇ. ccam ಕೀಯನ್ನು ಎಲ್ಲೂ ಉಳಿಸುವುದಿಲ್ಲ. ಖಾತೆ ಆರಂಭವಾದ ಪ್ರತಿ ಬಾರಿಯೂ ಅದನ್ನು ಎನ್ವಿರಾನ್‌ಮೆಂಟ್ ವೇರಿಯಬಲ್‌ನಿಂದ ಅಥವಾ ಪಾಸ್‌ವರ್ಡ್ ಮ್ಯಾನೇಜರ್‌ನಂತಹ ಕಮಾಂಡ್‌ನಿಂದ ಓದಿ, ಆ Claude Code ಪ್ರೊಸೆಸ್‌ಗೆ ಮಾತ್ರ ಕೊಡುತ್ತದೆ.

## ಬಳಸುವ ವಿಧಾನ

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

API ಕೀ ಖಾತೆ ಉಳಿದ ಖಾತೆಗಳಂತೆಯೇ ಗುಂಪುಗಳನ್ನು ಸೇರುತ್ತದೆ. ಡೀಫಾಲ್ಟ್ ಆಗಿ ಅದು `default` ಗುಂಪಿಗೆ ಸೇರುತ್ತದೆ; ಆ ಗುಂಪು ಸೆಟ್ಟಿಂಗ್‌ಗಳು, `CLAUDE.md`, ವಿಸ್ತರಣೆಗಳು ಮತ್ತು MCP ಸರ್ವರ್‌ಗಳನ್ನು ಹಂಚಿಕೊಳ್ಳುತ್ತದೆ. ಶಾರ್ಟ್‌ಕಟ್‌ಗಳು, `ccam folder` ಮತ್ತು `ccam ext` ಕೂಡ ಇಂತಹ ಖಾತೆಯ ಜೊತೆ ಕೆಲಸ ಮಾಡುತ್ತವೆ.

## ಆಯ್ಕೆಗಳು

| ಆಯ್ಕೆ | ಏನು ಮಾಡುತ್ತದೆ | ಡೀಫಾಲ್ಟ್ |
| --- | --- | --- |
| `--api` | ಲಾಗಿನ್ ಮಾಡುವ ಬದಲು API ಕೀ ಖಾತೆಯನ್ನು ಸೇರಿಸುತ್ತದೆ | ಆಫ್ |
| `--key-from env:NAME` | `NAME` ಎಂಬ ಎನ್ವಿರಾನ್‌ಮೆಂಟ್ ವೇರಿಯಬಲ್‌ನಿಂದ ಕೀಯನ್ನು ಓದುತ್ತದೆ | |
| `--key-from command:COMMAND` | `COMMAND` ಅನ್ನು ರನ್ ಮಾಡಿ, ಅದು ಮುದ್ರಿಸುವ ಮೊದಲ ಸಾಲನ್ನು ಕೀಯಾಗಿ ಬಳಸುತ್ತದೆ. ಕಮಾಂಡ್ `sh -c` ಮೂಲಕ ರನ್ ಆಗುತ್ತದೆ; Windows ನಲ್ಲಿ ನೀವು ಟೈಪ್ ಮಾಡಿದಂತೆಯೇ, ಉದ್ಧರಣ ಚಿಹ್ನೆಗಳನ್ನು ಬದಲಾಯಿಸದೆ `cmd /d /s /c "…"` ಒಳಗೆ ರನ್ ಆಗುತ್ತದೆ | |
| `--base-url <url>` | ಎಂಡ್‌ಪಾಯಿಂಟ್ (`ANTHROPIC_BASE_URL`) | Anthropic ನ API |
| `--auth api-key\|bearer` | ಕೀಯನ್ನು `ANTHROPIC_API_KEY` (`x-api-key`) ಆಗಿ ಅಥವಾ `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`; ಗೇಟ್‌ವೇಗಳು ಸಾಮಾನ್ಯವಾಗಿ ಕೇಳುವುದು ಇದನ್ನೇ) ಆಗಿ ಕಳುಹಿಸುತ್ತದೆ | `api-key` |
| `--model <model>` | ಮಾಡೆಲ್ (`ANTHROPIC_MODEL`) | Claude Code ನ ಡೀಫಾಲ್ಟ್ |

ಈ ಸೆಟ್ಟಿಂಗ್‌ಗಳು `config.toml` ನಲ್ಲಿ ಉಳಿಯುತ್ತವೆ:

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## ಇದು ಹೇಗೆ ಕೆಲಸ ಮಾಡುತ್ತದೆ

ಖಾತೆಯ ಪ್ರತಿ ಆರಂಭದಲ್ಲೂ, ಎಂದಿನ ಪರಿಶೀಲನೆಗಳು ಮುಗಿದ ಮೇಲೆ ಮತ್ತು Claude Code ಆರಂಭವಾಗುವ ಮೊದಲು, ccam ಹೀಗೆ ಮಾಡುತ್ತದೆ:

1. ಕೀಯನ್ನು ಓದುತ್ತದೆ: `env:` ಆದರೆ ಎನ್ವಿರಾನ್‌ಮೆಂಟ್‌ನಿಂದ, `command:` ಆದರೆ ಆ ಕಮಾಂಡ್ ಅನ್ನು 30 ಸೆಕೆಂಡ್ ಟೈಮ್‌ಔಟ್‌ನೊಂದಿಗೆ ರನ್ ಮಾಡಿ. ಕಮಾಂಡ್ ಟರ್ಮಿನಲ್‌ನಲ್ಲಿ ಪಾಸ್‌ವರ್ಡ್ ಕೇಳಬಹುದು; ಅದರ ಎರರ್ ಔಟ್‌ಪುಟ್ ಕೂಡ ಟರ್ಮಿನಲ್‌ನಲ್ಲೇ ಕಾಣುತ್ತದೆ. ಕೀ ಖಾಲಿಯಾಗಿದ್ದರೆ ಆರಂಭ ಅಲ್ಲೇ ನಿಲ್ಲುತ್ತದೆ; ಕೀ ಎಲ್ಲಿ ಸಿಗಬೇಕಿತ್ತು ಎಂದು ಸಂದೇಶ ತಿಳಿಸುತ್ತದೆ.
2. Claude Code ಹೇಗೆ ಸೈನ್ ಇನ್ ಆಗಬೇಕು, ಯಾವ ಪ್ರೊವೈಡರ್ ಬಳಸಬೇಕು ಎಂದು ನಿರ್ಧರಿಸುವ ವೇರಿಯಬಲ್‌ಗಳು ಎನ್ವಿರಾನ್‌ಮೆಂಟ್‌ನಲ್ಲಿ ಮೊದಲೇ ಇದ್ದರೆ, ಅವೆಲ್ಲವನ್ನೂ ತೆಗೆದುಹಾಕುತ್ತದೆ:
   - ಕೀಗಳು ಮತ್ತು ಟೋಕನ್‌ಗಳು: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - ಎಂಡ್‌ಪಾಯಿಂಟ್: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - ಪ್ರೊವೈಡರ್ ಆಯ್ಕೆಯ ಸ್ವಿಚ್‌ಗಳು: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   ಹೀಗಾಗಿ ಬೇರೆ ಕೆಲಸಕ್ಕಾಗಿ ನಿಮ್ಮ ಶೆಲ್‌ನಲ್ಲಿ ಹೊಂದಿಸಿದ ಕೀ ಈ ಖಾತೆಗೆ ತಲುಪುವುದಿಲ್ಲ; ಚಂದಾದಾರಿಕೆಯ ಲಾಗಿನ್ ಕೂಡ ಈ ಖಾತೆಯ ಕೀಯನ್ನು ಹಿಂದಿಕ್ಕುವುದಿಲ್ಲ.
3. ನೀವು ಕೊಟ್ಟಿದ್ದರೆ `ANTHROPIC_BASE_URL` ಮತ್ತು `ANTHROPIC_MODEL` ಅನ್ನು ಹೊಂದಿಸಿ, ಕೀಯನ್ನು `ANTHROPIC_API_KEY` ಅಥವಾ `ANTHROPIC_AUTH_TOKEN` ಆಗಿ ಕೊಡುತ್ತದೆ.

ಚಂದಾದಾರಿಕೆಯ ಲಾಗಿನ್ ಇರುವ ಖಾತೆಗಳ ಎನ್ವಿರಾನ್‌ಮೆಂಟ್ ಮೊದಲಿನಂತೆಯೇ ಇರುತ್ತದೆ. ಇಂಟರ್‌ಆಕ್ಟಿವ್ ಸೆಷನ್‌ನಲ್ಲಿ, ಎನ್ವಿರಾನ್‌ಮೆಂಟ್‌ನಲ್ಲಿ ಸಿಕ್ಕ ಕೀಯನ್ನು ಬಳಸಬೇಕೇ ಎಂದು Claude Code ಒಮ್ಮೆ ಕೇಳಬಹುದು.

## Setup-token ಖಾತೆಗಳು

`claude setup-token` ಕಮಾಂಡ್ Claude ಚಂದಾದಾರಿಕೆಗೆ ದೀರ್ಘಕಾಲ ಉಳಿಯುವ ಟೋಕನ್ ಅನ್ನು ಮುದ್ರಿಸುತ್ತದೆ; ಬ್ರೌಸರ್ ಮೂಲಕ ಸೈನ್ ಇನ್ ಮಾಡಲಾಗದ ಕಂಪ್ಯೂಟರ್‌ಗಳಿಗಾಗಿ ಇದು. ಅಂಥ ಟೋಕನ್‌ನೊಂದಿಗೆ ccam ಖಾತೆಯನ್ನು ಆರಂಭಿಸಬಲ್ಲದು:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API ಕೀಯಂತೆಯೇ ccam ಟೋಕನ್ ಅನ್ನು ಉಳಿಸುವುದಿಲ್ಲ. ಪ್ರತಿ ಆರಂಭದಲ್ಲೂ ಅದನ್ನು ಓದಿ, ಎನ್ವಿರಾನ್‌ಮೆಂಟ್‌ನಲ್ಲಿ ಮೊದಲೇ ಇರುವ ಅದೇ ವೇರಿಯಬಲ್‌ಗಳನ್ನು ತೆಗೆದುಹಾಕಿದ ಮೇಲೆ, ಆ Claude Code ಗೆ `CLAUDE_CODE_OAUTH_TOKEN` ಆಗಿ ಕೊಡುತ್ತದೆ.

- ಬಳಕೆಯ ಎಂಡ್‌ಪಾಯಿಂಟ್ ಇಂಥ ಟೋಕನ್‌ಗೆ ಉತ್ತರಿಸುವುದಿಲ್ಲ. `ccam usage` ಕಮಾಂಡ್ Claude Code ಸ್ಟೇಟಸ್ ಲೈನ್‌ನಲ್ಲಿ ಅಥವಾ ಮಿತಿಯಲ್ಲಿ ವರದಿ ಮಾಡಿದ್ದನ್ನು ತೋರಿಸುತ್ತದೆ; ಅಲ್ಲಿಯವರೆಗೆ `usage not known yet` ಎಂದು ತೋರಿಸುತ್ತದೆ.
- ಸ್ವಯಂಚಾಲಿತ ಆಯ್ಕೆಗಳು ಈ ಖಾತೆಯನ್ನು ಆರಿಸುವುದು ಅದರ 5 ಗಂಟೆಯ ಬಳಕೆ ತಿಳಿದಿದ್ದರೆ ಮಾತ್ರ, ಮತ್ತು `--cross-org` ಅಥವಾ `cross_org = true` ಇದ್ದಾಗ ಮಾತ್ರ; ಏಕೆಂದರೆ ಟೋಕನ್ ಯಾರ ಚಂದಾದಾರಿಕೆಯದು ಎಂದು ccam ಗೆ ತಿಳಿಯುವುದಿಲ್ಲ. `auto_switch` ಯಾವ ಸೆಷನ್ ಅನ್ನೂ ಈ ಖಾತೆಗೆ ಅಥವಾ ಈ ಖಾತೆಯಿಂದ ಸರಿಸುವುದಿಲ್ಲ.

## ಸುರಕ್ಷತೆ ಮತ್ತು ವಿಶೇಷ ಸಂದರ್ಭಗಳು

- ccam ಕೀಯನ್ನು `config.toml`, ಕ್ಯಾಶ್ ಅಥವಾ ಲಾಗ್‌ಗೆ ಎಂದಿಗೂ ಬರೆಯುವುದಿಲ್ಲ. `ccam --dry-run gw` ಕೂಡ ಕೀಯನ್ನು ಓದುವುದಿಲ್ಲ: ಡ್ರೈ ರನ್ `command:` ಮೂಲವನ್ನು ರನ್ ಮಾಡುವುದಿಲ್ಲ. ಕೀಯ ಬದಲು ಅದು ಎಂಡ್‌ಪಾಯಿಂಟ್, ಮಾಡೆಲ್ ಮತ್ತು ಕೀ ಎಲ್ಲಿಂದ ಬರುತ್ತದೆ ಎಂಬುದನ್ನು ತೋರಿಸುತ್ತದೆ:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  ccam ತೆಗೆದುಹಾಕುವ ವೇರಿಯಬಲ್ ನಿಮ್ಮ ಎನ್ವಿರಾನ್‌ಮೆಂಟ್‌ನಲ್ಲಿ ಇದ್ದರೆ, ಅದು ಕಮಾಂಡ್‌ನ ಮೊದಲಲ್ಲೇ `env -u <name>` ಆಗಿ ಕಾಣುತ್ತದೆ. `env:` ಮೂಲದ ವೇರಿಯಬಲ್ ಖಾಲಿಯಾಗಿದ್ದರೆ, ನಿಜವಾದ ಆರಂಭದಂತೆಯೇ ಡ್ರೈ ರನ್ ಕೂಡ ವಿಫಲವಾಗುತ್ತದೆ.
- `env:` ಮೂಲವನ್ನು `ccam add --api` ತಕ್ಷಣ ಪರಿಶೀಲಿಸಿ, ವೇರಿಯಬಲ್ ಖಾಲಿಯಾಗಿದ್ದರೆ ಎಚ್ಚರಿಸುತ್ತದೆ. `command:` ಮೂಲವನ್ನು ಖಾತೆ ಆರಂಭವಾಗುವವರೆಗೆ ರನ್ ಮಾಡುವುದಿಲ್ಲ.
- API ಕೀ ಖಾತೆಗೆ ಲಾಗಿನ್ ಇಲ್ಲ; ಹೀಗಾಗಿ `ccam login` ಮತ್ತು `ccam logout` ಅದನ್ನು ನಿರಾಕರಿಸುತ್ತವೆ. `ccam doctor` ಅದರ ಎಂಡ್‌ಪಾಯಿಂಟ್ ಮತ್ತು ಕೀಯ ಮೂಲವನ್ನು ತೋರಿಸಿ, `env:` ವೇರಿಯಬಲ್ ಖಾಲಿಯಾಗಿದ್ದರೆ ಎಚ್ಚರಿಸುತ್ತದೆ.
- `ccam usage` ಅಂತಹ ಖಾತೆಗೆ `no limits (API)` ಎಂದು ತೋರಿಸುತ್ತದೆ. API ಕೀಗೆ ಹೋಲಿಸಲು 5 ಗಂಟೆಯ ಅಥವಾ ವಾರದ ಮಿತಿ ಇಲ್ಲ. ಹೀಗಾಗಿ `ccam next --auto`, `--fallback` ಮತ್ತು `ccam pick` ಚಂದಾದಾರಿಕೆ ಖಾತೆಗಳಲ್ಲಿ ಮಾತ್ರ ಆರಿಸುತ್ತವೆ.
- ಹಂಚಿಕೊಂಡ `settings.json` ನಲ್ಲಿ `env` ಬ್ಲಾಕ್ ಅಥವಾ `apiKeyHelper` ಇದ್ದರೆ, ಅದು API ಕೀ ಖಾತೆಗಳೂ ಸೇರಿದಂತೆ ಗುಂಪಿನ ಪ್ರತಿ ಖಾತೆಗೂ ಅನ್ವಯಿಸುತ್ತದೆ. ಪ್ರೊವೈಡರ್ ಸೆಟ್ಟಿಂಗ್‌ಗಳನ್ನು ಹಂಚಿಕೊಂಡ ಸೆಟ್ಟಿಂಗ್‌ಗಳಲ್ಲಿ ಇಡಬೇಡಿ; ಇಲ್ಲವೇ API ಕೀ ಖಾತೆಯನ್ನು `settings` ಹಂಚಿಕೊಳ್ಳದ ಗುಂಪಿಗೆ ಸೇರಿಸಿ.
- ಕೀ ಅಥವಾ ಟೋಕನ್ ತನ್ನ ಖಾತೆಯಲ್ಲೇ ಉಳಿಯುತ್ತದೆ: ಈ ಖಾತೆಯ ಸೆಷನ್ ಒಳಗಿಂದ ನೀವು ಇನ್ನೊಂದು ಖಾತೆಯನ್ನು ಆರಂಭಿಸಿದರೆ, ccam ಅದನ್ನು ಮುಂದಕ್ಕೆ ಕೊಡುವುದಿಲ್ಲ.

## ಸಂಬಂಧಿತ

- [ಖಾತೆಗಳನ್ನು ಸೇರಿಸುವುದು](/features/accounts)
- [ಖಾತೆ ಬದಲಾಯಿಸುವುದು](/features/launch)
- [ಕಮಾಂಡ್ ಉಲ್ಲೇಖ](/docs/commands)
