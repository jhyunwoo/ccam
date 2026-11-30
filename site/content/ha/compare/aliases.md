---
title: "Kwatanta ccam da shell alias"
description: "Shell alias masu amfani da CLAUDE_CONFIG_DIR da kuma ccam: yadda kowanne ke gudanar da asusun Claude Code da dama, fasali bayan fasali."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Hanya mafi sauƙi ta gudanar da asusun Claude Code da dama ita ce shell alias ɗaya ga kowane asusu. A ciki, ccam ma haka yake yi, sannan ya ƙara rabawa, sauyawa da bin diddigin amfani.

## Saitin alias

Ka ƙara layi ɗaya ga kowane ƙarin asusu a `~/.bashrc` ko `~/.zshrc`, ka buɗe sabon terminal, sannan ka gudanar da alias ɗin sau ɗaya don ka shiga:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` yana ci gaba da zama asusunka na farko, `claude-work` kuma yana fara na biyu. Wannan ita ce hanyar da [takardun Claude Code suka bayyana](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## Saitin ccam

Ka girka ccam, sannan ka ƙara asusun, a nan tare da nasa gajeren umarni:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` da `ccwork` suna fara asusun, kuma dukansu suna aiki a rubutun umarni ma.

## Gefe da gefe

| | Shell alias | ccam |
| --- | --- | --- |
| Shiga daban ga kowane asusu | E | E |
| Saitin kowane asusu | Gyara `~/.bashrc`, sannan shiga | `ccam add` |
| Aiki a rubutun umarni da sauran shirye-shirye | A'a, alias yana aiki a shell kaɗai | E, `ccam work` da gajerun umarni kamar `ccwork` umarnai ne na gaske |
| Raba saituna, `CLAUDE.md` da extensions | Kwafa ko mahaɗi, da hannu | E, kana zaɓa abu bayan abu, tare da kwafin ajiya |
| Raba sabobin MCP | Da hannu, a kowane asusu | `ccam mcp add` sau ɗaya |
| Ci gaba da tattaunawa a wani asusu | A'a | `ccam next --continue` |
| Amfanin kowane asusu | A'a | `ccam usage` |
| Zaɓar asusun da ya fi sarari | A'a | `ccam next --auto` |
| Sake gudanar da aikin `-p` da wani asusu a iyaka | A'a | `ccam --fallback` |
| Asusu ga kowace foldar project | A'a | `ccam folder` |
| Sunan asusu a layin matsayi | A'a | `ccam statusline install` |
| Gyaran mahaɗan da suka lalace | Da hannu | `ccam doctor --fix` |
| Ƙarin software | Babu | Static binary ɗaya |

Ka zaɓi alias idan kana da asusu biyu kuma ba ka son su raba komai. Ka zaɓi ccam idan kana son asusan su zama kamar saiti ɗaya. Za ka iya farawa da alias, ka koma ccam daga baya: `ccam import` yana yi wa foldojin `~/.claude-*` da kake da su rajista a inda suke.

[Yadda ake amfani da asusai da dama a kwamfuta ɗaya](/guides/multiple-claude-code-accounts) yana bayyana hanyoyin biyu mataki-mataki, [ccam da sauran masu sauya asusu](/compare/account-switchers) kuma yana kwatanta ccam da kayan aikin da ke musanya shiga ɗaya.
