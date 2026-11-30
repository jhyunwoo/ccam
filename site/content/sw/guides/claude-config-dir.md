---
title: "CLAUDE_CONFIG_DIR imefafanuliwa"
description: "CLAUDE_CONFIG_DIR hufanya nini katika Claude Code, folda yake ina nini, macOS huweka wapi taarifa za kuingia, na faili zipi zinashirikika kati ya akaunti."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` huiambia Claude Code itumie folda ipi badala ya `~/.claude`. Kila kitu kinachohusu akaunti moja mahususi huhifadhiwa humo: taarifa za kuingia, mipangilio, seva za MCP, plugins na historia ya mazungumzo. Ukiielekeza kwenye folda tofauti, unapata akaunti tofauti.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## Je, CLAUDE_CONFIG_DIR inaungwa mkono rasmi?

Ndiyo. Claude Code huiorodhesha miongoni mwa [vigezo vyake vya mazingira](https://code.claude.com/docs/en/env-vars) kama njia ya kubadilisha folda ya usanidi, "inayofaa kwa kuendesha akaunti kadhaa sambamba", na [mwongozo wake wa uthibitishaji](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) huitumia kuingia kwa akaunti kadhaa. Unaweza kuiweka katika shell yako au katika mipangilio ya mtumiaji, lakini si katika mipangilio ya mradi.

## Kuna nini ndani ya folda?

Imekaguliwa kwa Claude Code 2.1.309:

| Njia | Yaliyomo | Inashirikika |
| --- | --- | --- |
| `.credentials.json` | Tokeni za kuingia (Linux, Windows), tokeni za OAuth za MCP | Hapana |
| `.claude.json` | Maelezo ya akaunti, seva za MCP za mtumiaji, hali ya kila mradi | Hapana (seva za MCP hushirikiwa kwa njia nyingine) |
| `settings.json` | Ruhusa, hooks, model, mstari wa hali, plugins | Ndiyo |
| `CLAUDE.md` | Maelekezo ya jumla | Ndiyo |
| `agents/`, `commands/`, `skills/`, `plugins/` | Viendelezi | Ndiyo |
| `projects/` | Mazungumzo kama faili za `.jsonl`, kumbukumbu ya kila mradi | Ndiyo |
| `history.jsonl` | Historia ya maagizo (prompts) | Ndiyo |
| `sessions/`, `shell-snapshots/`, `cache/` na nyingine | Hali ya wakati wa uendeshaji | Hapana |

## Ni nini huwachanganya watu?

**Bila `CLAUDE_CONFIG_DIR`, `.claude.json` haimo ndani ya `~/.claude`.** Katika hali hiyo Claude Code huihifadhi kama `~/.claude.json`, kando ya folda. Ukianza kutumia `CLAUDE_CONFIG_DIR=~/.claude`, Claude Code hutafuta `~/.claude/.claude.json` badala yake na haioni akaunti yako. `ccam import` hushughulikia hili kwa kuziunganisha faili hizo mbili kwa kiungo. Ikiwa `~/.claude` tayari ina `.claude.json` yake yenyewe, kutokana na uendeshaji wa awali wenye `CLAUDE_CONFIG_DIR=~/.claude`, ccam huziacha faili zote mbili na husema hivyo, kwa sababu ni wewe tu unayejua ipi ni sahihi.

**Kwenye macOS taarifa za kuingia ziko katika Keychain, si kwenye folda.** Claude Code huzihifadhi chini ya jina `Claude Code-credentials`. `CLAUDE_CONFIG_DIR` ikiwa imewekwa, jina hilo huishia pia kwa `-` na tarakimu 8 za kwanza za heksadesimali za SHA-256 ya njia ya folda. Jina la akaunti la kipengele hicho cha Keychain ni `$USER`. Kwa hiyo folda tofauti hupata maingizo tofauti katika Keychain, na folda inayohamishwa au kubadilishwa jina hupoteza taarifa zake za kuingia; ndiyo sababu kwenye macOS `ccam rename` hubakiza jina la folda. Keychain ikikataa kuandikiwa, Claude Code hutumia `.credentials.json` iliyo ndani ya folda badala yake, kama [nyaraka zake](https://code.claude.com/docs/en/authentication#credential-management) zinavyoeleza.

**Si kila aina ya kuingia huhifadhiwa kwenye folda.** Kuingia kwa Claude Console bila ufunguo wa API huhifadhiwa nje ya folda, kwa hiyo folda tofauti haziwezi kutenganisha akaunti mbili zilizoingia kwa njia hiyo. Taarifa za kuingia za claude.ai na funguo za API huhifadhiwa kwa kila folda.

## Folda iko wapi kwenye Windows?

Kwa chaguo-msingi ni `%USERPROFILE%\.claude`. Taarifa za kuingia ziko katika `.credentials.json` ndani yake, au katika Windows Credential Manager ikiwa Claude Code imewekwa kuitumia, chini ya jina linalotokana na njia ya folda kama kwenye macOS. Weka `CLAUDE_CONFIG_DIR` kuwa folda nyingine kwa kila akaunti ya ziada, kwa njia ile ile ya Linux na macOS.

## Je, folda zinaweza kushiriki faili?

Viungo vya ishara (symbolic links) hufanya kazi: Claude Code husoma na kuandika kupitia `settings.json` au folda ya `projects/` iliyounganishwa kwa kiungo, na huacha kiungo kikiwa kilivyo. Seva za MCP ni tofauti, kwa sababu huhifadhiwa katika `.claude.json` pamoja na taarifa za kuingia; badala yake zipitishe kwa `--mcp-config`.

ccam imejengwa juu ya kanuni hizi hizi. Tazama [kushiriki](/features/share) ili kujua jinsi inavyounganisha folda, na [mwongozo wa akaunti kadhaa](/guides/multiple-claude-code-accounts) kwa picha kamili.
