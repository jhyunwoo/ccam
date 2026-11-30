---
title: "Vipindi vya chinichini vya kila akaunti"
description: "ccam agents huonyesha agents wa chinichini na vipindi wazi vya Claude Code vya akaunti zako zote katika jedwali moja; ccam attach hufungua kimoja kwa ID yake."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code huhifadhi vipindi vya chinichini (`claude --bg`, agent view) kwa kila akaunti kivyake: `claude agents` huonyesha tu vipindi vya akaunti inayotumika wakati huo. `ccam agents` huuliza akaunti zote kwa wakati mmoja na huviorodhesha pamoja, na `ccam attach <id|name>` hufungua kipindi cha chinichini kama akaunti iliyokianzisha, yoyote ile.

## Jinsi ya kutumia

### Kuanzisha kipindi cha chinichini

```sh
ccam work --bg "fix the flaky test"
```

`--bg` ni chaguo la Claude Code yenyewe. ccam huipitisha kama hoja nyingine yoyote iliyo baada ya jina la akaunti, hivyo kipindi huendeshwa chinichini kama `work`.

### Kuorodhesha vipindi vya kila akaunti

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` huuliza akaunti zote kwa wakati mmoja na huorodhesha vipindi vyote katika jedwali moja, vipya zaidi kwanza:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` ni hali ya kipindi cha chinichini (`working`, `blocked`, `done`, `failed`, `stopped`) na kile ambacho mchakato wake unafanya (`busy`, `waiting`, `idle`); kipindi shirikishi kilicho wazi huonyesha `open`.

`--all` huorodhesha pia vipindi vya chinichini vilivyokamilika, vilivyoshindwa au vilivyosimamishwa. `--json` huchapisha vipindi kama JSON kwa ajili ya script, kila kimoja na `account` yake.

### Kufungua kipindi

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` hufungua kipindi cha chinichini kama akaunti iliyokianzisha. Mwanzo (prefix) wa kipekee wa ID unatosha, kama katika mstari wa pili, na neno lisilo mwanzo wa ID hulinganishwa na majina ya vipindi bila kujali herufi kubwa au ndogo, kama katika mstari wa tatu.

Kila kitu kilicho baada ya ID huenda kwa `claude attach` bila kubadilishwa, flags zikiwemo: `ccam attach 49ec --dry-run` huipa Claude Code `--dry-run`. Ili kuchapisha amri badala yake, weka `--dry-run` kabla ya ID (`ccam --dry-run attach 49ec` au `ccam attach --dry-run 49ec`).

## Jinsi inavyofanya kazi

1. Kwa kila akaunti, ccam huendesha `claude agents --json` (pamoja na `--all` ikiwa umeitoa) kwa `CLAUDE_CONFIG_DIR` ya akaunti hiyo, sambamba, kila moja ikiwa na muda wa kusubiri usiozidi sekunde 15. Hatua hii husoma orodha ya vipindi ya akaunti yenyewe na haianzishi huduma ya chinichini ya Claude Code.
2. Kila ingizo hupewa jina la akaunti, na orodha hupangwa kwa muda wa kuanza, vipya zaidi kwanza. Akaunti isiyojibu hutajwa kwenye standard error na huachwa nje, kisha ccam hutoka kwa msimbo 1, ili script isidhani kimakosa kwamba kushindwa ni orodha tupu.
3. `ccam attach` hutafuta `jobs/<id>` katika folda ya kila akaunti, mahali ambapo Claude Code huhifadhi kipindi cha chinichini, na huendesha `claude attach <id>` kama akaunti hiyo, kwa njia ile ile ambayo `ccam <name>` huanzisha Claude Code. Neno lisilo mwanzo wa ID hulinganishwa na majina ya vipindi bila kujali herufi kubwa au ndogo; neno linalofanana na ID halichukuliwi kamwe kuwa jina.

## Usalama na hali maalum

- ID za vipindi vya chinichini ni za akaunti moja: `claude attach` ikiendeshwa kama akaunti nyingine haiwezi kuzipata, na hilo ndilo tatizo ambalo `ccam attach` hutatua.
- Ikiwa vipindi vya akaunti mbili vina mwanzo ule ule wa ID au neno lile lile katika jina, `ccam attach` huviorodhesha na huomba ID au jina refu zaidi.
- ccam hupitisha seva zake za MCP zinazoshirikiwa kwa Claude Code kupitia `--mcp-config=<file>` katika hoja moja, ambayo `claude agents` na `claude attach` huikubali; vipindi vya chinichini huendelea kutumia faili hiyo vinapoanza upya.
- Huduma ya chinichini ya akaunti ya ufunguo wa API huchukua ufunguo kutoka kwenye shell iliyoianzisha. Anzisha kipindi cha kwanza cha chinichini cha akaunti kama hiyo kupitia ccam (`ccam gw --bg …`), ili huduma iwe na ufunguo.

## Zinazohusiana

- [Kubadili akaunti](/features/launch)
- [Kuchagua akaunti kwa ajili ya script](/features/pick)
- [Dashibodi](/features/dashboard)
