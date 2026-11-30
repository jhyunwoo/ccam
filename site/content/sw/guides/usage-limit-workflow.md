---
title: "Cha kufanya Claude Code ikifikia kikomo cha matumizi"
description: "Subiri kikomo kianze upya, au endelea na mazungumzo yale yale sasa hivi kwenye akaunti nyingine ya Claude Code. Vikomo vya saa 5 na vya wiki, hatua kwa hatua."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Akaunti inapofikia kikomo chake cha matumizi (mara nyingi huitwa rate limit), una njia mbili: kusubiri hadi kikomo kianze upya, au kuendelea na mazungumzo yale yale sasa hivi kwenye akaunti nyingine uliyo nayo. Kwa ccam, njia ya pili ni amri moja tu: `ccam next --auto --continue`.

## Claude Code ina vikomo gani?

Katika mipango ya Pro na Max, Claude Code ina [kikomo cha saa 5 (session limit) na kikomo cha wiki](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Vikomo vyote viwili hushirikiwa na Claude kwenye wavuti na kwenye programu zake, na matumizi huhesabiwa katika vyote viwili kwa wakati mmoja. Kimoja kikiisha, Claude Code [huonyesha ujumbe](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) kama "You've hit your session limit · resets 3:45pm". Kubadili model hakusaidii, kwa sababu vikomo hivi vinahusu model zote.

## Njia ya 1: subiri kikomo kianze upya

Ikiwa una akaunti moja, subiri. Matoleo ya karibuni ya Claude Code [husubiri ndani ya kipindi kilicho wazi](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) na huendelea yenyewe na kazi kikomo kikishaanza upya. `/usage` ndani ya Claude Code huonyesha kiasi ulichotumia cha vikomo vya mpango wako.

## Njia ya 2: endelea kwenye akaunti nyingine sasa hivi

Ikiwa una akaunti ya pili, unaweza kuendelea na mazungumzo yale yale papo hapo. Sanidi mara moja tu:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Sasa mstari wa hali (status line) huonyesha akaunti na matumizi yake ya saa 5 unapofanya kazi, kwa hiyo kikomo hakitakushtukiza.

Kikomo kikifikiwa, toka kwenye Claude Code (`/exit`), kisha:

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

Fungua mazungumzo katika akaunti yenye nafasi kubwa zaidi:

```sh
ccam next --auto --continue
```

Claude Code huanza kama `work` ikiwa na mazungumzo ya hivi karibuni zaidi ya folda ya sasa, pamoja na kila kitu kilichosemwa hadi sasa. Kushiriki historia (`ccam group set default --add history` hapo juu) humaanisha kwamba akaunti zote mbili hufanya kazi kwenye mazungumzo yale yale. Bila hivyo, Claude Code huyanakili mazungumzo kwenye `work`, na ccam hukuambia jibu la kwanza litalazimika kusoma tena tokeni ngapi.

Ukiwa na [plugin ya ccam](/docs/install#claude-code-plugin) ndani ya Claude Code, kipindi kinachosimama kwenye kikomo chake huonyesha arifa na hurekodi dirisha lililojaa, ili `ccam next --auto` isiichague akaunti hiyo tena kabla dirisha halijaanza upya. `/ccam:switch` (au `/ccam:switch work`) huandika maelezo ya mazungumzo kwa ajili ya `ccam next --continue`, ili iendeleze mazungumzo hayo hayo hasa.

**Viti vya Team na Enterprise.** Akaunti zinapochaguliwa kiotomatiki (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kitufe `n` cha dashibodi na, ukishaiwasha, [`auto_switch`](/features/auto-switch)), ccam hubadili pia kati ya viti vya shirika lile lile la Claude Team au Enterprise, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.

## Je, ccam hubadili akaunti kiotomatiki?

Hufanya hivyo tu ukiwasha kipengele hicho.

- Kwa chaguo-msingi, ccam haiendeshwi unapofanya kazi: huanzisha Claude Code kwa kujibadilisha kuwa programu hiyo, kwa hiyo wewe ndiye unayeamua wakati wa kubadili. `ccam next --auto` huchagua akaunti yenye nafasi kubwa zaidi, ndani ya shirika moja la Team au Enterprise au miongoni mwa mipango ya binafsi ([jinsi ccam inavyochagua](/docs/account-selection#choosing-by-usage)).
- Ukiweka `relay = true` katika `config.toml`, badala yake ccam huendelea kuendeshwa kando ya kipindi, ili `/ccam:switch` iendeleze mazungumzo yenyewe, ikibakiza chaguo za kipindi, hali ya ruhusa, kiwango cha juhudi (effort) na agent. Kabla ya kuhamisha mazungumzo kwenda akaunti ya shirika jingine, ccam hukuuliza.
- Ukiweka `auto_switch = true` (Linux na macOS; bado ni ya majaribio), ccam yenyewe hubadili akaunti pia: Claude Code ikisimamisha kipindi kwenye kikomo chake, na akaunti nyingine ya aina hiyo hiyo ikiwa na nafasi, ccam humaliza kipindi na huendeleza mazungumzo huko ([masharti na gharama](/features/auto-switch)).

Baadhi ya zana nyingine badala yake hubadilisha taarifa za kuingia za kipindi kinachoendelea; [ccam na vibadilisha akaunti vingine](/compare/account-switchers) hueleza tofauti.

## Mambo ya kuzingatia

- Endesha `ccam next --continue` katika folda ile ile uliyokuwa ukifanyia kazi, kwa sababu mazungumzo huhifadhiwa kwa kila folda ya mradi.
- Epuka kuendesha akaunti mbili kwenye mazungumzo yale yale kwa wakati mmoja. ccam hukuonya ukijaribu.
- Bila historia inayoshirikiwa, mazungumzo hunakiliwa kwenye akaunti nyingine na nakala hizo mbili hufuata njia zao. Checkpoints ambazo `/rewind` hutumia kurejesha msimbo hubaki kwenye akaunti ya kwanza.
- Ujumbe wa kwanza kwenye akaunti mpya unaweza kutumia sehemu kubwa kuliko kawaida ya kikomo chake, kwa sababu akaunti hiyo bado haijahifadhi mazungumzo kwenye cache. `ccam next --continue --brief` badala yake huianzisha kwa muhtasari mfupi.
- Kama unaruhusiwa kubadili kati ya akaunti kwa namna hii au la, hilo hutegemea masharti yanayohusu kila akaunti.

Tazama [Matumizi ya kila akaunti](/features/usage) na [Kuendelea kikomo kikifikiwa](/features/next) kwa kila chaguo.
