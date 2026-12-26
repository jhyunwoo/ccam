---
title: "Maraming Claude Code account sa VS Code"
description: "Bigyan ng sariling Claude account ang bawat folder sa Claude Code extension ng VS Code: isang VS Code profile bawat ccam account. Alamin ang gumagana at hindi."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

`~/.claude` ang ginagamit ng Claude Code extension para sa VS Code, anuman ang mga account sa ccam. Kapag may isang VS Code profile bawat account, bumubukas ang bawat folder gamit ang sarili nitong account:

- Puwedeng magpatakbo ng dalawang account nang sabay ang dalawang window.
- Natatandaan ng VS Code ang profile ng folder, kahit pagkatapos ng restart.
- Ginagamit ng extension ang login na nasa ccam na. Hindi mo kailangang mag-log in ulit.

Sa integrated terminal ng VS Code, hindi mo kailangan ang alinman dito: gumagana roon ang `ccam work` gaya ng sa anumang terminal.

## I-set up ito

Gawin ito nang isang beses bawat account. Ginagamit ng halimbawa ang account na `work` at ang folder na `~/code/company`.

**1. Hanapin ang folder ng account.** Ipi-print ito ng `ccam list --json` bilang `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Gumawa ng VS Code profile.** Buksan ang Command Palette, patakbuhin ang **Profiles: New Profile…**, pangalanan itong `work` at kumopya mula sa Default na profile para makasama ang mga extension at settings mo.

**3. Ituro ang profile sa account.** Sa window na gumagamit ng bagong profile, patakbuhin ang **Preferences: Open User Settings (JSON)** at idagdag ito, gamit ang path mula sa hakbang 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Isulat ang buong path: hindi pinapansin ng extension ang `~` at ang mga relative path. Sa Windows, doblehin ang bawat backslash: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Buksan ang folder gamit ang profile.**

```sh
code --profile work ~/code/company
```

Sa unang beses mo lang kailangan ang `--profile`. Mula noon, binubuksan ng VS Code ang folder na iyon gamit ang profile na `work`, paano mo man ito buksan.

**5. Tingnan kung tama ang account.** Sa panel ng Claude Code, i-type ang `/` at piliin ang **Status**. Ipinapakita nito ang account kung saan ka naka-log in.

## Ang mga gumagana roon

| | Sa VS Code |
| --- | --- |
| Login | Sariling login ng account, kapareho ng sa `ccam work` |
| Shared na settings, `CLAUDE.md`, mga skill, plugin at kasaysayan ng usapan | Oo, naka-link ang mga ito sa folder ng account ([pag-share](/features/share)) |
| Mga shared na MCP server | Pagkatapos lang kopyahin ng ccam ang mga ito sa `.claude.json` ng account, tingnan sa ibaba |
| Paglipat ng usapan sa ibang account | Hindi. Mula sa bersyon 2.1.347, [tumatanggi](https://github.com/anthropics/claude-code/issues/117760) ang extension na ituloy ang usapan sa ilalim ng ibang login; nag-aalok ito ng kopya |
| `auto_switch`, `relay`, `ccam folder` | Hindi, gumagana ang mga ito kapag ang ccam ang nagsisimula ng Claude Code |
| [Mga API key account](/features/api) | Hindi, ipinapasa ng ccam ang settings ng mga ito kapag sinisimulan nito ang Claude Code |

**Mga MCP server.** Karaniwang ipinapasa ng ccam ang mga shared na server kapag sinisimulan nito ang Claude Code, pero dito, ang VS Code ang nagsisimula. Ilagay ang `mcp_strategy = "sync"` sa itaas ng `~/.config/ccam/config.toml` at isara ang mga VS Code window at session ng account na iyon, dahil hindi nagsusulat ang ccam sa account na ginagamit. Pagkatapos, patakbuhin ang `ccam work` nang isang beses: kokopyahin ng ccam ang mga shared na server sa `.claude.json` ng account. Ganito rin ang gawin pagkatapos mong baguhin ang mga shared na server.

## Ang mga dapat iwasan

- **Switch account sa extension.** Inila-log in nito ang mismong folder sa ibang account, kaya iyon na rin ang account na gagamitin ng `ccam work`. Sa halip, magbukas ng folder gamit ang ibang profile.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Mukha itong gumagana. Pero makukuha rin ang account na iyon ng bawat folder na bubuksan mo mamaya sa parehong VS Code, at pagkatapos ng restart, wala na ang account.
- **`claudeCode.claudeProcessWrapper`.** Kapag may wrapper, nagsisimula ang mga session sa default na permission mode, at hindi na kayang magbura ng mga session o magbasa ng terminal ng extension.
- **Ang `.vscode/settings.json` ng project.** Hindi pinapansin ng VS Code ang `claudeCode.environmentVariables` doon.

Sinubukan sa VS Code 1.151 at sa Claude Code extension 2.1.358 sa macOS.
