---
title: "Abin da za a yi idan Claude Code ya kai iyakar amfani"
description: "Ka jira iyakar ta sake saitawa, ko ka ci gaba da tattaunawar a wani asusun Claude Code nan take. Yadda iyakar awa 5 da ta mako ke aiki, mataki-mataki."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Idan asusu ya kai iyakar amfaninsa (abin da ake yawan kira rate limit), kana da zaɓi biyu: ka jira har iyakar ta sake saitawa, ko ka ci gaba da wannan tattaunawar yanzu a wani asusu naka. Da ccam, zaɓi na biyu umarni ɗaya ne kawai: `ccam next --auto --continue`.

## Waɗanne iyakoki Claude Code ke da su?

A tsare-tsaren Pro da Max, Claude Code yana da [iyakar zama ta awa 5 da iyakar mako](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Claude a yanar gizo da a manhajoji yana raba waɗannan iyakoki biyu da Claude Code, kuma duk amfani yana ƙirguwa a kan duka biyun lokaci ɗaya. Idan ɗayansu ya ƙare, Claude Code [yana nuna saƙo](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) kamar "You've hit your session limit · resets 3:45pm". Sauya model ba ya taimakawa, domin iyakokin sun shafi dukan model.

## Zaɓi na 1: jira sake saitin

Idan asusu ɗaya kake da shi, ka jira. Sababbin sigogin Claude Code [suna jira a cikin zaman da ke buɗe](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset), sannan su ci gaba da aikin da kansu da zarar iyakar ta sake saitawa. `/usage` a cikin Claude Code yana nuna yawan abin da ka yi amfani da shi daga iyakokin tsarinka.

## Zaɓi na 2: ci gaba a wani asusu yanzu

Idan kana da asusu na biyu, za ka iya ci gaba da wannan tattaunawar nan take. Ka saita shi sau ɗaya:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Daga yanzu layin matsayi yana nuna asusun da amfaninsa na awa 5 yayin da kake aiki, don kada iyaka ta zo maka ba zato ba tsammani.

Idan an kai iyakar, ka fita daga Claude Code (`/exit`), sannan ka gudanar da:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

Ka buɗe tattaunawar a asusun da ya fi sarari:

```sh
ccam next --auto --continue
```

Claude Code yana farawa da asusun `work`, tare da tattaunawa mafi sabo ta foldar da kake ciki, da duk abin da aka faɗa a cikinta zuwa yanzu. Raba tarihi (`ccam group set default --add history` a sama) yana nufin asusun biyu suna aiki a kan tattaunawa ɗaya. Idan babu shi, Claude Code yana kwafar tattaunawar zuwa `work`, kuma ccam yana gaya maka tokens nawa amsar farko za ta sake karantawa.

Idan kana da [plugin ɗin ccam](/docs/install#claude-code-plugin) a Claude Code, duk lokacin da zama ya tsaya a iyakarsa, plugin ɗin yana nuna sanarwa, ya kuma rubuta cewa tagar ta cika, don kada `ccam next --auto` ya sake zaɓar wannan asusun kafin sake saitinsa. `/ccam:switch` (ko `/ccam:switch work`) yana rubuta bayani game da tattaunawar don `ccam next --continue`, don haka umarnin zai ci gaba da ainihin wannan tattaunawar.

**Kujerun Team da Enterprise.** Zaɓin asusu na atomatik (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` a dashboard, da kuma [`auto_switch`](/features/auto-switch) da zarar ka kunna shi) yana kuma sauyawa tsakanin kujerun ƙungiyar Claude Team ko Enterprise ɗaya, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi.

## Shin ccam yana sauya asusu ta atomatik?

Sai idan ka kunna hakan.

- Ta tsohuwa, ccam ba ya gudana yayin da kake aiki: yana fara Claude Code, sannan ya maye gurbin kansa da shi, don haka kai ne kake yanke shawarar lokacin sauyawa. `ccam next --auto` yana zaɓar asusun da ya fi sarari, a cikin ƙungiyar Team ko Enterprise ɗaya, ko a cikin tsare-tsaren kai ([yadda ccam ke zaɓa](/docs/account-selection#choosing-by-usage)).
- Da `relay = true` a `config.toml`, ccam yana gudana tare da zaman maimakon ya maye gurbin kansa. Saboda haka `/ccam:switch` yana ci gaba da tattaunawar da kansa, yana riƙe zaɓuɓɓukan zaman, yanayin izininsa, matakin ƙoƙarinsa da agent ɗinsa. Kafin ya matsar da tattaunawar zuwa asusun wata ƙungiya, ccam yana tambayarka.
- Da `auto_switch = true` (Linux da macOS; na gwaji ne), ccam yana kuma yin sauyawar da kansa: idan Claude Code ya dakatar da zaman a iyakarsa, kuma wani asusu irin nasa yana da sarari, ccam yana rufe zaman, sannan ya ci gaba da tattaunawar a can ([sharuɗɗa da abin da sauyawa ke jawowa](/features/auto-switch)).

Wasu kayan aikin kuma suna musanya shigar zaman da ke gudana maimakon haka; [ccam da sauran masu sauya asusu](/compare/account-switchers) yana bayyana bambancin.

## Abubuwan da za ka tuna

- Ka gudanar da `ccam next --continue` a foldar da ka yi aiki a cikinta, domin Claude Code yana ajiye tattaunawa daban ga kowace foldar project.
- Ka guji gudanar da asusu biyu a kan tattaunawa ɗaya a lokaci guda. ccam yana gargaɗinka idan ka gwada.
- Idan ba a raba tarihi ba, Claude Code yana kwafar tattaunawar zuwa ɗayan asusun, kuma daga nan kowane kwafi yana bin hanyarsa. Checkpoints ɗin da `/rewind` ke dawo da code daga cikinsu suna zama a asusun farko.
- Saƙon farko a sabon asusun zai iya cinye iyakarsa fiye da yadda aka saba, domin wannan asusun bai riga ya ajiye tattaunawar a cache ba. `ccam next --continue --brief` yana fara shi da taƙaitawa maimakon haka.
- Ko an yarda ka sauya tsakanin asusai ta wannan hanya ya dogara ne da sharuɗɗan da suka shafi kowane asusu.

Duba [Amfanin kowane asusu](/features/usage) da [Ci gaba idan an kai iyaka](/features/next) don ganin kowane zaɓi.
