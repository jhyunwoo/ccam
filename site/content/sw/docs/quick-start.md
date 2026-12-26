---
title: "Usanidi wa kwanza"
metaTitle: "Kuanza: ongeza na ubadili akaunti za Claude Code"
description: "Sanidi ccam tangu mwanzo: ongeza akaunti zako za Claude Code, leta mipangilio yako, ipe kila moja njia fupi kama ccwork, washa plugin na uangalie matumizi."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Ukurasa huu unakuongoza kuanzia usakinishaji mpya hadi pale unapoweza kubadili akaunti kwa neno moja tu. Kwanza [sakinisha ccam](/docs/install); inahitaji Claude Code. Ikiwa tayari unatumia Claude Code, soma [Tayari unatumia ~/.claude?](#already-using-claude) mwishoni mwa ukurasa huu kabla ya kuanza.

## 1. Ongeza akaunti yako ya kwanza

```sh
ccam add
```

Msaidizi wa usanidi (wizard) hukuuliza jina, kama `personal` au `work`, vipengele ambavyo akaunti itashiriki na akaunti zako nyingine, na kama ungependa kuunda amri ya njia fupi (tazama hatua ya 3). Kisha huendesha `claude auth login`, inayofungua kivinjari ili uingie. Kwenye mashine ya mbali, kivinjari chako kinaweza kuishia kwenye ukurasa wa `http://localhost:…/callback` usiofunguka; bandika anwani hiyo kwenye terminal, na ccam itakamilisha kuingia. Kuingia kukikamilika, utaona:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Leta mipangilio yako iliyopo

Ikiwa umewahi kutumia Claude Code, mipangilio yako, `CLAUDE.md` na viendelezi viko katika `~/.claude`, na seva zako za MCP ziko katika `~/.claude.json`. Baada ya akaunti ya kwanza, msaidizi wa usanidi (wizard) hujitolea kuvinakili kwenye kikundi cha `default` kinachoshirikiwa, ili kila akaunti ivipate. Ikiwa ulikataa, au uliongeza akaunti bila wizard, endesha mwenyewe:

```sh
ccam migrate
```

Kwa vyovyote vile, ccam huonyesha kile itakachonakili na huuliza kwanza. Husoma `~/.claude` tu, na kamwe hainakili taarifa za kuingia. Historia ya mazungumzo hunakiliwa tu ukiongeza `--history`. Kwa undani zaidi, tazama [kunakili usanidi uliopo](/features/share#copy-an-existing-setup).

## 3. Ongeza akaunti ya pili

```sh
ccam add work
```

Safari hii msaidizi wa usanidi huruka swali la jina, kwa kuwa umelitoa kwenye mstari wa amri, na huonyesha vikundi vya kujiunga, huku `default` ikiwa imeteuliwa. Sasa ipe akaunti amri yake ya njia fupi, kama `ccwork`, ili uweze kuianzisha kwa neno moja. Baada ya vikundi, msaidizi wa usanidi huuliza:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Bonyeza `y`, kisha andika jina, au bonyeza Enter ili kutumia jina lililopendekezwa:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Kisha ingia kwenye kivinjari kwa akaunti hiyo nyingine. ccam huthibitisha akaunti na njia yake fupi:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Badili akaunti

`ccam work` huanzisha Claude Code kama akaunti ya work. Ikiwa uliruka swali la njia fupi, unaweza kuiongeza wakati wowote:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Sasa kila moja ya amri hizi huanzisha Claude Code kama akaunti ya work (`2` ni namba yake katika `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

Ukiendesha `ccam` peke yake, [dashibodi](/features/dashboard) hufunguka: nenda kwenye akaunti kwa vitufe vya mishale au kwa namba yake, kisha bonyeza Enter. [Kubadili akaunti](/features/launch) huonyesha njia zote za kuanzisha akaunti.

Kila kitu kinachofuata njia fupi au jina la akaunti hupelekwa kwa Claude Code bila kubadilishwa, hivyo unaendelea kutumia chaguo unazozijua:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Washa plugin na mstari wa hali

Hatua mbili zaidi hurahisisha kushughulikia vikomo vya matumizi. Kwanza, sakinisha plugin ya ccam ndani ya Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Plugin hukujulisha kipindi kinaposimama kwenye kikomo cha matumizi na hurekodi kikomo hicho ili ccam isichague akaunti hiyo tena mapema mno. Pia huongeza `/ccam:switch`, na kupitia `ccam agent` Claude anaweza kukabidhi sehemu za kazi kwa akaunti zako nyingine. Isakinishe mara moja tu: kikundi cha `default` hushiriki viendelezi na `settings.json`, hivyo kila akaunti iliyomo huipata plugin. `ccam ext` huonyesha akaunti zinazoipakia. [Skills na plugins](/docs/skills) huelezea kila skill na amri inafaa kwa nini.

Kisha weka jina la akaunti na matumizi yake kwenye mstari wa hali (status line) wa Claude Code:

```sh
ccam statusline install
```

Sasa mstari wa hali huonyesha, kwa mfano, `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (upau na muda wa kuanza upya kwa kila kikomo), hivyo kikomo hakitakushtukiza.

## 6. Chagua cha kushiriki

Kwa chaguo-msingi, seva za MCP, `settings.json`, `CLAUDE.md` ya jumla na viendelezi (agents, commands, skills na plugins) hushirikiwa kati ya akaunti kupitia kikundi cha `default`. Historia ya mazungumzo haishirikiwi. Iongeze kwenye kikundi ikiwa unataka kuendeleza mazungumzo kutoka akaunti moja hadi nyingine:

```sh
ccam group set default --add history
```

Kabla ya kubadilisha chochote, ccam huonyesha kile itakachohamisha kwa kila akaunti. Kwa undani zaidi, tazama [kushiriki kati ya akaunti](/features/share).

## 7. Angalia matumizi na uendelee kikomo kikifikiwa

```sh
ccam usage
ccam next --continue
```

`ccam usage` huonyesha matumizi ya saa 5 na ya wiki ya kila akaunti ([Matumizi ya kila akaunti](/features/usage)). Akaunti ikifikia kikomo chake, `ccam next --continue` hufungua mazungumzo yale yale kwenye akaunti inayofuata, na `/ccam:switch` hufanya hivyo ukiwa ndani ya Claude Code ([Kuendelea kikomo kikifikiwa](/features/next)). Kwenye Linux na macOS, [kubadili akaunti kiotomatiki](/features/auto-switch) kunaweza kukuhamishia mazungumzo hayo. Kazi ikiwa ndefu, Claude anaweza pia kukabidhi sehemu zake kwa akaunti zako nyingine kwa [`ccam agent`](/features/agent).

## Tayari unatumia ~/.claude?

Isajili badala ya kuingia tena:

```sh
ccam import
```

Folda hubaki pale ilipo, na `claude` ya kawaida huendelea kufanya kazi kama awali.
