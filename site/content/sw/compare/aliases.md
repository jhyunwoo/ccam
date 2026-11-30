---
title: "ccam ikilinganishwa na alias za shell"
description: "Alias za shell zenye CLAUDE_CONFIG_DIR zikilinganishwa na ccam kwa kuendesha akaunti kadhaa za Claude Code, kipengele kwa kipengele."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Alias moja ya shell kwa kila akaunti ndiyo njia rahisi zaidi ya kuendesha akaunti kadhaa za Claude Code. ccam hufanya jambo hilo hilo kwa ndani, na huongeza kushiriki, kubadili akaunti na kufuatilia matumizi.

## Usanidi kwa alias

Ongeza mstari mmoja kwa kila akaunti ya ziada katika `~/.bashrc` au `~/.zshrc`, fungua terminal mpya na uendeshe alias mara moja tu ili kuingia:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` hubaki kuwa akaunti yako ya kwanza na `claude-work` huanzisha ya pili. Hii ndiyo njia inayoelezwa katika [nyaraka za Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## Usanidi kwa ccam

Sakinisha ccam na uongeze akaunti, hapa pamoja na amri yake ya njia fupi:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` na `ccwork` huanzisha akaunti, na zote mbili hufanya kazi pia ndani ya script.

## Kando kwa kando

| | Alias ya shell | ccam |
| --- | --- | --- |
| Taarifa tofauti za kuingia | Ndiyo | Ndiyo |
| Usanidi kwa kila akaunti | Hariri `~/.bashrc`, kisha ingia | `ccam add` |
| Hufanya kazi katika script na programu nyingine | Hapana, alias zipo ndani ya shell pekee | Ndiyo, `ccam work` na njia fupi kama `ccwork` ni amri halisi |
| Mipangilio, `CLAUDE.md` na viendelezi vinavyoshirikiwa | Nakili au unganisha kwa mkono | Ndiyo, huchaguliwa kwa kila kipengele, pamoja na nakala rudufu |
| Seva za MCP zinazoshirikiwa | Kwa mkono, kwa kila akaunti | `ccam mcp add` mara moja |
| Kuendeleza mazungumzo katika akaunti nyingine | Hapana | `ccam next --continue` |
| Matumizi ya kila akaunti | Hapana | `ccam usage` |
| Kuchagua akaunti yenye nafasi kubwa zaidi | Hapana | `ccam next --auto` |
| Kuendesha tena kazi ya `-p` kama akaunti nyingine kikomo kikifikiwa | Hapana | `ccam --fallback` |
| Akaunti kwa kila folda ya mradi | Hapana | `ccam folder` |
| Jina la akaunti kwenye mstari wa hali | Hapana | `ccam statusline install` |
| Kurekebisha viungo vilivyovunjika | Kwa mkono | `ccam doctor --fix` |
| Programu ya ziada | Hakuna | Faili moja ya programu (static binary) |

Chagua alias ikiwa una akaunti mbili na hutaki zishiriki chochote. Chagua ccam ikiwa unataka akaunti zako zifanye kazi kama usanidi mmoja. Unaweza kuanza na alias na kuhamia ccam baadaye: `ccam import` husajili folda zilizopo za `~/.claude-*` pale zilipo.

[Jinsi ya kutumia akaunti kadhaa kwenye kompyuta moja](/guides/multiple-claude-code-accounts) hueleza njia zote mbili hatua kwa hatua, na [ccam na vibadilisha akaunti vingine](/compare/account-switchers) hulinganisha ccam na zana zinazobadilisha taarifa za kuingia ndani ya folda moja.
