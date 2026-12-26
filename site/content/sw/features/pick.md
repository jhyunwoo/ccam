---
title: "Kuchagua akaunti kwa ajili ya script"
description: "ccam pick huchapisha akaunti yenye nafasi kubwa zaidi kwa script, huwapa workers wanaoanzishwa pamoja akaunti tofauti, na hutoka kwa 75 kukiwa hakuna nafasi."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` huchapisha jina la akaunti iliyoingia yenye nafasi kubwa zaidi, ili script iweze kuanzisha Claude Code kwa akaunti hiyo. Workers wanaoanzishwa kwa wakati mmoja kila mmoja hupata akaunti tofauti maadamu akaunti za kutosha zina nafasi, hivyo kundi la kazi za `claude -p` husambaa kwenye akaunti zako badala ya kumaliza nafasi ya akaunti moja.

## Jinsi ya kutumia

### Kuanzisha kazi kwenye akaunti iliyochaguliwa

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` huchapisha jina la akaunti pekee, hivyo `ccam "$(ccam pick)"` huanzisha Claude Code kama akaunti hiyo. Misimbo ya kutoka (exit codes): `0` pamoja na jina kwenye standard output, `75` (`EX_TEMPFAIL`) wakati hakuna akaunti yenye nafasi au hakuna iliyoingia, na `1` kwa hitilafu nyingine, kama flag isiyo sahihi. Katika script, kagua `75`, au iache kazi isubiri kwa `--wait` (tazama hapa chini).

**Viti vya Team na Enterprise.** Akaunti zinapochaguliwa kiotomatiki (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kitufe `n` cha dashibodi na, ukishaiwasha, [`auto_switch`](/features/auto-switch)), ccam hubadili pia kati ya viti vya shirika lile lile la Claude Team au Enterprise, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.

### Kugawa kazi zinazoendeshwa sambamba

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Kila `ccam pick` hukumbuka uchaguzi wake kwa dakika 2, na uchaguzi unaofuata huiacha nje akaunti hiyo maadamu nyingine zina nafasi. Kwa hiyo kazi tatu zilizo hapo juu huanza kwenye akaunti tatu tofauti ikiwa akaunti tatu zina nafasi ([Jinsi inavyofanya kazi](#how-it-works)).

### Kuona kwa nini akaunti ilichaguliwa

```sh
ccam pick --json
```

`--json` huchapisha akaunti, matumizi yake ya saa 5 na ya wiki, chanzo cha namba na sababu ya kuchaguliwa kwake:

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

### Kubadilisha jinsi inavyochagua

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: huhesabu pia dirisha la wiki la model hiyo, kama `opus`, ili akaunti iliyomaliza kiwango chake cha Opus isichaguliwe kwa kazi ya Opus.
- `--max-usage <1-100>`: akaunti zilizo chini ya kiwango hiki cha matumizi hutangulizwa. Bila chaguo hili, `auto_max_usage` hutumika, la sivyo 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` huchagua akaunti yenye matumizi ya chini zaidi ya wiki kati ya zile zilizo ndani ya pointi 3 kutoka matumizi ya chini zaidi ya saa 5, `expiring` huchagua ile ambayo dirisha lake la saa 5 litaanza upya mapema zaidi, `expiring-weekly` huchagua ile ambayo dirisha lake la wiki litaanza upya mapema zaidi, na `balance` huchagua ile iliyobakiwa na kiwango kikubwa zaidi cha wiki kwa kila siku, huku akaunti zenye vipindi vichache vinavyoendeshwa zikitangulizwa. Bila chaguo hili, `auto_strategy` hutumika, la sivyo `headroom`.
- `--cross-org`: huchagua pia akaunti za mashirika mengine. Bila chaguo hili, `cross_org` ndiyo huamua, na huwa imezimwa usipoiwasha.

`ccam --dry-run pick` huchagua kwa njia ile ile lakini hairekodi uchaguzi, hivyo uchaguzi unaofuata unaweza kuchagua akaunti ile ile.

### Hakuna akaunti yenye nafasi

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` husubiri hadi akaunti ya kwanza ianze upya badala ya kutoka kwa msimbo 75, kwa muda usiozidi saa 5 au muda unaoutaja. Thamani huandikwa baada ya `=`: `--wait 30m` hukataliwa pamoja na kidokezo `--wait takes its value after '=': --wait=30m`.

Akaunti ikifikia kikomo chake katikati ya kazi, `--fallback` iliyowekwa kabla ya jina la akaunti huendesha kazi tena kama akaunti nyingine ([Endesha tena kikomo kikifikiwa](/features/next#run-again-at-the-limit)).

## Jinsi inavyofanya kazi

1. ccam huorodhesha akaunti zilizoingia (akaunti za ufunguo wa API na zilizoingia kupitia Console hazina vikomo, hivyo huachwa nje) ndani ya shirika la akaunti ambayo folda hii ingeanzisha (tazama [mashirika](/docs/account-selection#staying-in-one-organization)); folda iliyoingia kwenye akaunti ile ile ya Claude ambayo akaunti hiyo imeingia nayo huachwa nje pia.
2. Huchukua kufuli (`~/.local/state/ccam/picks.lock`), ili chaguzi zinazoendeshwa kwa wakati mmoja zifanyike moja baada ya nyingine.
3. Huangalia matumizi ya kila akaunti kwa wakati mmoja, kwa njia ile ile ambayo `ccam usage` hufanya, pamoja na cache ya sekunde 60. Dirisha ambalo Claude Code iliripoti kuwa limejaa huhesabiwa kuwa 100% hadi lianze upya ([rekodi ya kikomo](/features/usage#the-limit-record)), hivyo akaunti iliyofikia kikomo chake sasa hivi huachwa nje hata kama namba zake zilizohifadhiwa bado zinaonyesha nafasi.
4. Akaunti zilizochaguliwa ndani ya dakika 2 zilizopita, iwe na `ccam pick`, na `ccam agent`, au na [`auto_switch`](/features/auto-switch) ilipohamishia kipindi huko (`~/.local/state/ccam/picks/<name>`; uchaguzi wenye muhuri wa muda wa wakati ujao hauhesabiwi), huachwa nje kwanza, na [kanuni za uchaguzi](/docs/account-selection#choosing-by-usage) za `ccam next --auto` huchagua kati ya zilizobaki: zilizo chini ya `auto_max_usage` kwanza, kwa mkakati, na kamwe si akaunti iliyo kwenye 100%. Hatua hii ikiruka akaunti ambayo kanuni zingeichagua vinginevyo, `reason` ya `--json` husema hivyo: `30% of its 5 hours used; work was picked a moment ago`.
5. Ikiwa kila akaunti yenye nafasi ilichaguliwa hivi karibuni, workers wanaofuata huenda pale ambapo kila mmoja anabakiwa na nafasi kubwa zaidi: ccam hugawanya nafasi iliyonayo akaunti (hadi `auto_max_usage`) kwa idadi ya workers waliotumwa huko ndani ya dakika 2 zilizopita, akiwemo mpya. Zikiwa na nafasi ya pointi za asilimia 80, 80 na 40, workers kumi hugawanyika 4, 4 na 2.
6. Uchaguzi hurekodiwa na kufuli huachiliwa, kisha jina huchapishwa.

Muda huu wa dakika 2 ni muhimu kwa sababu matumizi ya kazi mpya huchukua muda kabla ya kuonekana kwenye namba: bila hivyo, workers watano wanaoanzishwa pamoja wote wangeona akaunti ile ile kuwa yenye nafasi kubwa zaidi.

## Usalama na hali maalum

- `ccam pick` husoma matumizi na huandika muda wa uchaguzi tu; kamwe haihuishi wala haisomi tokeni zaidi ya kile ambacho `ccam usage` hufanya.
- Uchaguzi haushikilii akaunti. Script mbili bado zinaweza kuanza kwenye akaunti ile ile baada ya dakika 2; tumia `--fallback` ili kazi iendelee akaunti hiyo ikifikia kikomo chake.
- Kusubiri kwa `--wait` hakushikilii kufuli, kwa hiyo chaguzi nyingine huendelea wakati huo.
- `ccam pick` hairudishi tu akaunti ya folda iliyowekwa kwa [`ccam folder`](/features/folder): huchagua kwa matumizi, na hutumia akaunti ya folda ili tu kujua ibaki ndani ya shirika lipi.

## Zinazohusiana

- [Jinsi ccam inavyochagua akaunti](/docs/account-selection)
- [Endesha tena kikomo kikifikiwa](/features/next#run-again-at-the-limit)
- [Subagents kwenye akaunti nyingine](/features/agent)
- [Matumizi ya kila akaunti](/features/usage)
- [Akaunti za ufunguo wa API](/features/api)
