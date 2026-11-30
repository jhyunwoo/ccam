---
title: "Ang ccam kumpara sa mga shell alias"
description: "Paghahambing ng shell alias na may CLAUDE_CONFIG_DIR at ng ccam sa pagpapatakbo ng maraming Claude Code account, bawat feature."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Pinakasimpleng paraan ng pagpapatakbo ng maraming Claude Code account ang isang shell alias bawat account. Ganoon din ang ginagawa ng ccam sa ilalim, at nagdadagdag pa ito ng pag-share, pag-switch at pagsubaybay sa usage.

## Ang setup gamit ang alias

Magdagdag ng isang linya para sa bawat karagdagang account sa `~/.bashrc` o `~/.zshrc`, magbukas ng bagong terminal, at patakbuhin nang isang beses ang alias para mag-log in:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Nananatiling una mong account ang `claude`, at sinisimulan ng `claude-work` ang pangalawa. Ito ang paraang [inilalarawan sa dokumentasyon ng Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## Ang setup gamit ang ccam

I-install ang ccam at idagdag ang account; sa halimbawang ito, may sarili pa itong shortcut command:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

Sinisimulan ng `ccam work` at `ccwork` ang account, at gumagana rin ang dalawa sa mga script.

## Magkatabing paghahambing

| | Shell alias | ccam |
| --- | --- | --- |
| Magkahiwalay na login | Oo | Oo |
| Setup bawat account | I-edit ang `~/.bashrc`, mag-log in | `ccam add` |
| Gumagana sa mga script at ibang program | Hindi, sa shell lang ang mga alias | Oo, totoong command ang `ccam work` at ang mga shortcut gaya ng `ccwork` |
| Shared na settings, `CLAUDE.md`, extension | Kopyahin o i-link nang mano-mano | Oo, pinipili bawat item, may backup |
| Shared na MCP server | Mano-mano, bawat account | `ccam mcp add` nang isang beses |
| Ituloy ang usapan sa ibang account | Hindi | `ccam next --continue` |
| Usage ng bawat account | Wala | `ccam usage` |
| Piliin ang account na may pinakamaraming natitira | Hindi | `ccam next --auto` |
| Patakbuhin ulit ang `-p` job bilang ibang account sa limit | Hindi | `ccam --fallback` |
| Account para sa bawat project folder | Hindi | `ccam folder` |
| Pangalan ng account sa status line | Hindi | `ccam statusline install` |
| Pag-aayos ng mga sirang link | Mano-mano | `ccam doctor --fix` |
| Dagdag na software | Wala | Isang static binary |

Piliin ang mga alias kung dalawa ang account mo at wala kang gustong i-share sa pagitan nila. Piliin ang ccam kung gusto mong parang iisang setup lang ang mga account. Puwede kang magsimula sa mga alias at lumipat sa ccam kalaunan: inirerehistro ng `ccam import` ang mga dati nang `~/.claude-*` folder kung nasaan ang mga ito.

Hakbang-hakbang na ipinapaliwanag ng [Paano gumamit ng maraming account sa iisang computer](/guides/multiple-claude-code-accounts) ang dalawang paraan, at ikinukumpara naman ng [ccam at iba pang account switcher](/compare/account-switchers) ang ccam sa mga tool na nagpapalit ng iisang login.
