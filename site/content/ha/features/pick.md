---
title: "Zaɓar asusu don rubutun umarni"
description: "ccam pick yana buga asusun da ya fi sarari don rubutun umarni, ya ba workers da aka fara tare asusai daban-daban, sannan ya fita da 75 idan babu mai sarari."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` yana buga sunan asusun da ya fi sarari a cikin asusan da aka shiga da su, don rubutun umarni ya fara Claude Code da shi. Workers da aka fara a lokaci ɗaya kowannensu yana samun asusu dabam muddin akwai isassun asusai masu sarari, don haka tarin ayyukan `claude -p` yana rarrabuwa a kan asusanka maimakon ya shanye asusu ɗaya.

## Amfani

### Fara aiki a asusun da aka zaɓa

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` yana buga sunan asusun kaɗai, don haka `ccam "$(ccam pick)"` yana fara Claude Code da wannan asusun. Lambobin fita: `0` tare da suna a standard output, `75` (`EX_TEMPFAIL`) idan babu asusun da ke da sarari ko babu wanda aka shiga da shi, `1` don sauran kurakurai, kamar flag da ba daidai ba. A rubutun umarni, ka duba `75`, ko ka bar aikin ya jira da `--wait` (a ƙasa).

**Kujerun Team da Enterprise.** Zaɓin asusu na atomatik (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` a dashboard, da kuma [`auto_switch`](/features/auto-switch) da zarar ka kunna shi) yana kuma sauyawa tsakanin kujerun ƙungiyar Claude Team ko Enterprise ɗaya, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi.

### Rarraba ayyukan da ke gudana tare

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Kowane `ccam pick` yana tuna zaɓinsa na minti 2, kuma zaɓi na gaba yana ajiye wannan asusun a gefe muddin wasu asusai suna da sarari. Saboda haka ayyuka ukun da ke sama suna farawa a asusu uku daban-daban idan asusu uku suna da sarari ([Yadda yake aiki](#how-it-works)).

### Ganin dalilin zaɓar asusu

```sh
ccam pick --json
```

`--json` yana buga asusun, amfaninsa na awa 5 da na mako, inda lambobin suka fito, da dalilin da ya sa aka zaɓe shi:

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Canza yadda yake zaɓa

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: yana ƙirga tagar mako ta wannan model ɗin ma, kamar `opus`, don kada a zaɓi asusun da ya gama kason Opus ɗinsa don aikin Opus.
- `--max-usage <1-100>`: asusan da amfaninsu ke ƙasa da wannan suna zuwa farko. Idan babu shi, `auto_max_usage` ne ke aiki; idan kuma babu wannan, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` yana ɗaukar wanda ya fi ƙarancin amfanin mako a cikin asusan da amfaninsu na awa 5 bai fi mafi ƙanƙanta da maki 3 ba; `expiring` yana ɗaukar wanda tagarsa ta awa 5 za ta fi saurin sake saitawa; `expiring-weekly` yana ɗaukar wanda tagarsa ta mako za ta fi saurin sake saitawa; `balance` kuma yana ɗaukar wanda ya fi yawan kason mako da ya rage ga kowace rana, yana fifita wanda zamansa masu gudana suka fi ƙaranci. Idan babu shi, `auto_strategy` ne ke aiki; in ba haka ba, `headroom`.
- `--cross-org`: yana zaɓa daga asusan wasu ƙungiyoyi ma. Idan babu shi, `cross_org` ne ke yanke hukunci, kuma a kashe yake sai idan ka saita shi.

`ccam --dry-run pick` yana zaɓa ta irin wannan hanya, amma ba ya rubuta zaɓin, don haka zaɓi na gaba zai iya sake ɗaukar wannan asusun.

### Idan babu asusun da ke da sarari

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` yana jiran asusun farko ya sake saitawa maimakon ya fita da lamba 75, har zuwa awa 5 ko tsawon lokacin da ka bayar. Ƙimar tana zuwa bayan `=`: ccam yana ƙin `--wait 30m` da shawarar `--wait takes its value after '=': --wait=30m`.

Idan asusun ya kai iyakarsa a tsakiyar aikin, `--fallback` kafin sunan asusun yana sake gudanar da aikin da wani asusu ([Sake gudanarwa a iyaka](/features/next#run-again-at-the-limit)).

## Yadda yake aiki

1. ccam yana lissafa asusan da aka shiga da su (asusan API key da shigar Console ba su da iyaka, don haka ba sa ciki) a cikin ƙungiyar asusun da wannan foldar za ta fara (duba [ƙungiyoyi](/docs/account-selection#staying-in-one-organization)); folda da aka shiga da asusun Claude ɗaya da na wancan asusun ma ba ta ciki.
2. Yana ɗaukar kulle (`~/.local/state/ccam/picks.lock`), don zaɓuɓɓukan da ke gudana a lokaci ɗaya su faru ɗaya bayan ɗaya.
3. Yana neman amfanin kowane asusu a lokaci ɗaya, kamar yadda `ccam usage` ke yi, tare da cache na daƙiƙa 60. Tagar da Claude Code ya ce ta cika tana ƙirguwa a 100% har zuwa sake saitinta ([rikodin iyaka](/features/usage#the-limit-record)), don haka asusun da ya kai iyakarsa yanzu-yanzu ba ya shiga ciki, ko da lambobinsa da aka ajiye suna nuna sarari.
4. Da farko yana ware asusan da aka zaɓa cikin minti 2 da suka wuce, ko ta `ccam pick`, ko ta `ccam agent`, ko kuma ta [`auto_switch`](/features/auto-switch) lokacin da ya matsar da zama zuwa can (`~/.local/state/ccam/picks/<name>`; zaɓin da lokacinsa na nan gaba ne ba ya ƙirguwa). Sannan [ƙa'idodin zaɓi](/docs/account-selection#choosing-by-usage) na `ccam next --auto` suna zaɓa a cikin sauran: waɗanda ke ƙasa da `auto_max_usage` da farko, bisa dabarar, kuma ba sa taɓa zaɓar asusun da ya kai 100%. Idan hakan ya tsallake asusun da ƙa'idodin za su zaɓa in ba don shi ba, `reason` na `--json` yana faɗin haka: `30% of its 5 hours used; work was picked a moment ago`.
5. Idan an zaɓi kowane asusu mai sarari kwanan nan, workers na gaba suna zuwa inda kowannensu zai fi samun sarari: ccam yana raba sararin da asusu ke da shi (har zuwa `auto_max_usage`) da adadin workers da aka tura can cikin minti 2 da suka wuce, har da sabon. Idan akwai sarari na maki 80, 80 da 40 cikin ɗari, workers goma suna rabuwa 4, 4 da 2.
6. Yana rubuta zaɓin, ya saki kullen, sannan ya buga sunan.

Tazarar minti 2 tana da muhimmanci domin amfanin sabon aiki yana ɗaukar ɗan lokaci kafin ya bayyana a lambobin: in babu ita, workers biyar da aka fara tare duk za su ga asusu ɗaya a matsayin wanda ya fi sarari.

## Tsaro da yanayi na musamman

- `ccam pick` yana karanta amfani ne kawai, ya kuma rubuta lokacin zaɓi; ba ya sabunta ko karanta token fiye da abin da `ccam usage` ke yi.
- Zaɓi ba ya keɓe asusun. Rubutun umarni biyu za su iya farawa a asusu ɗaya bayan minti 2; ka yi amfani da `--fallback` don aikin ya ci gaba idan wannan asusun ya kai iyakarsa.
- Jira da `--wait` ba ya riƙe kulle, don haka sauran zaɓuɓɓuka suna ci gaba a wannan lokacin.
- `ccam pick` ba ya mayar da asusun da aka saita wa foldar da [`ccam folder`](/features/folder) haka kawai: yana zaɓa bisa amfani, kuma yana amfani da asusun foldar ne kawai don sanin ƙungiyar da zai tsaya a cikinta.

## Masu alaƙa

- [Yadda ccam ke zaɓar asusu](/docs/account-selection)
- [Sake gudanarwa a iyaka](/features/next#run-again-at-the-limit)
- [Subagents a kan wasu asusai](/features/agent)
- [Amfanin kowane asusu](/features/usage)
- [Asusan API key](/features/api)
