---
title: "Gabatar da ccam"
description: "Dalilin samuwar ccam, abin da yake yi wa masu amfani da asusun Claude Code da dama, da yadda yake guje wa kawo maka cikas."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam ƙaramin kayan aikin command-line ne ga mutanen da ke amfani da asusun Claude Code fiye da ɗaya a kwamfuta ɗaya: asusunka na kanka da na aiki, ko asusai da dama don dogon project ɗaya.

## Matsalar

Claude Code yana tallafa wa asusai da dama ta [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir): folda ɗaya ga kowane asusu. A aikace, kowace folda tana zaman kanta, kamar tsibiri. Sai ka sake shirya saituna, `CLAUDE.md`, sabobin MCP, agents da skills a kowace folda, sannan ka riƙa daidaita su da hannu. Tattaunawa tana zama a inda aka fara ta. Kuma idan wani asusu ya kai iyakar amfaninsa, ba za ka sani ba sai ka gwada.

## Abin da ccam ke yi

- `ccam add` yana ƙirƙirar foldar, ya gudanar da shiga, kuma idan kana so, ya ba asusun gajeren umarni da kai da kanka ka sa masa suna, kamar `ccwork`.
- `ccam work` da `ccwork` suna fara Claude Code da wannan asusun, kuma suna miƙa kowane argument ba tare da canji ba.
- ccam yana raba sabobin MCP, saituna, `CLAUDE.md` da extensions ta mahaɗai, abu bayan abu da asusu bayan asusu. Ba ya taɓa raba bayanan shiga.
- `ccam usage` yana nuna amfanin awa 5 da na mako na kowane asusu; `ccam next --continue` yana ci gaba da tattaunawar a asusu na gaba.

## Ba ya kawo cikas

Kayan aikin da kake gudanarwa kafin kowane zama bai kamata ya ci wani abu da za ka lura da shi ba. ccam yana karanta fayil ɗin saiti ɗaya, ya duba kowane mahaɗin da ake rabawa da system call ɗaya ko biyu, sannan ya maye gurbin kansa da `claude`. Yana ƙara kusan millisecond 4, kuma ta tsohuwa ba ya gudana yayin da kake aiki.

Yana kuma kula da fayilolinka. Kowane canji ga rabawa yana buga shiri kafin ya fara, kuma yana ajiye fayilolin asali a foldar ajiya. `ccam doctor` yana duba mahaɗai, izini da bayanan shiga, ya kuma gyara abin da zai iya gyarawa ba tare da haɗari ba.

## Gwada shi

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

[Saitin farko](/docs/quick-start) yana bi da kai wajen ƙara asusu biyu, [yadda ake amfani da asusun Claude Code da dama](/guides/multiple-claude-code-accounts) kuma yana bayyana hanyar, da ccam da kuma ba tare da shi ba.

ccam aikin open source ne da ba na hukuma ba: ba shi da alaƙa da Anthropic, kuma Anthropic ba ta amince da shi ba. Ko an yarda ka yi amfani da asusu fiye da ɗaya ya dogara ne da sharuɗɗan da suka shafi kowanne. Ana maraba da ra'ayoyinka da fassarori a [GitHub](https://github.com/jhyunwoo/ccam).
