---
title: "Kutumia Remote Control na ccam"
description: "Anzisha Remote Control ya Claude Code kama akaunti yoyote kwa ccam <name> rc: chaguo zinazotumika, kwa nini ccam huuliza kama inakili seva za MCP, na utatuzi."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` huanzisha Remote Control ya Claude Code kama akaunti ya `work`, ili uweze kudhibiti vipindi vilivyo kwenye kompyuta hii kutoka claude.ai/code au programu ya simu ya Claude. Hufanya kazi kama `claude rc`, isipokuwa kwa jambo moja: ikiwa akaunti inashiriki seva za MCP, ccam huuliza mara moja tu kama izinakili kwenye `.claude.json` ya akaunti, kwa sababu vipindi vya Remote Control husoma seva kutoka faili hiyo pekee.

## Kuianzisha

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` huanzisha Remote Control kama akaunti ya `work`, na `ccam 2 rc` kama akaunti yenye namba 2 katika `ccam list`. `remote-control` ni jina refu la `rc`. [Njia fupi](/features/shortcuts) hufanya kazi vivyo hivyo: `ccwork rc` ni sawa na `ccam work rc`. Endesha amri katika folda unayotaka kufanyia kazi, kisha fungua claude.ai/code au programu ya Claude ukiwa umeingia kwa akaunti ile ile ya Claude ambayo `work` hutumia.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Chaguo zinazofuata `rc` hupelekwa kwa Remote Control bila kubadilishwa: `--name laptop` hukipa jina kipindi kinachoonyeshwa katika claude.ai/code, na `--spawn worktree` huanzisha kila kipindi kipya katika git worktree yake ([Chaguo za Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` kabla ya akaunti huchapisha amri badala ya kuiendesha ([Chaguo za ccam](#ccam-options-and-settings)).

## Chaguo

Hapa kuna aina mbili za chaguo: za ccam yenyewe, zinazowekwa kabla ya jina la akaunti au katika mipangilio ya ccam, na za Remote Control, zinazowekwa baada ya `rc` na kuifikia Claude Code bila kubadilishwa.

### Chaguo na mipangilio ya ccam

| Chaguo au mpangilio | Kinachofanya | Chaguo-msingi |
| --- | --- | --- |
| `--dry-run` (kabla ya akaunti) | Huchapisha mazingira na amri, pamoja na ilani ya MCP ikiwepo. Haiulizi wala hainakili | imezimwa |
| `mcp_strategy = "sync"` juu kabisa ya `~/.config/ccam/config.toml` | Hunakili seva za kikundi kwenye `.claude.json` kabla ya kila uanzishaji, uwe wa Remote Control au la, kwa hiyo hakuna swali linaloulizwa kamwe | `"flag"` |
| `ccam group leave <group> work` | Huitoa akaunti katika kikundi kinachoshiriki nayo MCP. Seva za kikundi hunakiliwa kwenye `.claude.json` yake kama seva zake yenyewe, hivyo Remote Control inazipata bila swali lolote; kwa `--fresh` huanza na seva za akaunti yenyewe pekee | ndani ya `default` |

Akaunti ikiwa inashiriki seva za MCP na `.claude.json` yake haina orodha ya sasa ya kikundi, au seva iliyonakiliwa imeondoka humo, ccam huuliza `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` huzinakili; `N` au Enter huanzisha bila seva hizo.

### Chaguo za Remote Control

Kila kitu kinachofuata `rc` ni cha Claude Code. Hizi ni chaguo za `claude remote-control` katika Claude Code 2.1.304; `ccam work rc --help` huchapisha orodha ya toleo lako.

| Chaguo | Kinachofanya |
| --- | --- |
| `--name <name>` | Jina la kipindi kinachoonyeshwa katika claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Kiambishi awali cha majina ya vipindi yanayotengenezwa (chaguo-msingi: jina la kompyuta, yaani host name) |
| `-c`, `--continue` | Unganisha tena na kipindi ambacho Remote Control ilikirekodi mwisho kwa folda hii, ndani ya takriban saa 4 |
| `--session-id <id>` | Unganisha tena na kipindi mahususi |
| `--permission-mode <mode>` | Hali ya ruhusa kwa vipindi vipya: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` au `plan` |
| `--spawn <mode>` | `same-dir` (chaguo-msingi), `worktree` (git worktree moja kwa kila kipindi) au `session` (kipindi kimoja; hutoka kinapoisha) |
| `--capacity <N>` | Idadi ya juu ya vipindi vinavyoendeshwa kwa wakati mmoja katika hali za `same-dir` na `worktree` (chaguo-msingi 32) |
| `--[no-]create-session-in-dir` | Unda kipindi cha kwanza katika folda ya sasa wakati wa kuanza (chaguo-msingi: imewashwa) |
| `--[no-]chrome` | Claude in Chrome kwa vipindi vipya (chaguo-msingi: imezimwa) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Matokeo ya utatuzi (debug) na ya kina (verbose) |

ccam husoma amri ya Claude Code kama Claude Code yenyewe inavyoisoma, ikiruka chaguo pamoja na thamani zake, kwa hiyo `ccam work rc --name laptop` na `ccam work --model opus rc` zote mbili huanzisha Remote Control. Chaguo ambalo ccam hailijui huhesabiwa kuwa halina thamani; ili kuwa salama, weka `rc` mara tu baada ya jina la akaunti.

## ccam hufanya nini

Uanzishaji hufuata njia ya kawaida ([Kubadili akaunti](/features/launch)), isipokuwa badiliko moja katika hatua ya MCP:

<!-- motion:launch-rc -->

1. ccam hupata akaunti, hukagua viungo vyake vya kushiriki na hutafuta `claude`, kama katika uanzishaji wowote.
2. Huona kwamba amri ni `rc` au `remote-control`, kwa hiyo huacha `--mcp-config` nje.
3. Ikiwa akaunti inashiriki seva za MCP, hulinganisha `mcp.json` ya kikundi na `sync-stamp` iliyo katika `~/.local/state/ccam/mcp/work/`, na hukagua kwamba kila seva ya kikundi bado imo katika `.claude.json`. `.claude.json` ikiwa tayari ina seva za sasa, au kikundi hakina seva yoyote, huruka moja kwa moja hadi hatua ya 6.
4. Vinginevyo hutaja seva ambazo vipindi vingezikosa:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Ukijibu `y`, huhifadhi nakala rudufu ya `.claude.json`, huchukua kufuli ya Claude Code yenyewe, huongeza seva za kikundi kwenye `mcpServers` na huacha seva nyingine za akaunti zilivyo. Ikiwa akaunti ina seva yake yenye jina sawa na seva ya kikundi, ccam huibakiza seva ya akaunti na husema hivyo. Ukijibu `N`, kukiwa hakuna terminal, au wakati akaunti inaendeshwa, haibadilishi chochote na husema hivyo:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Hurekodi kipindi, huweka `CLAUDE_CONFIG_DIR` kuwa folda ya akaunti, kisha hujibadilisha kuwa `claude rc` kupitia `exec`.

Baada ya hapo Remote Control huendelea kuendeshwa kama seva. Kila kipindi inachokuanzishia ni mchakato mtoto wa mchakato huo, hivyo huendeshwa kama `work`: kwa taarifa za kuingia, mipangilio na historia ya mazungumzo ya `work`, na matumizi yake huhesabiwa kwenye kikomo cha matumizi cha `work`. Muda wote seva ya Remote Control ambayo ccam iliianzisha inaendeshwa, ccam huichukulia akaunti kuwa inaendeshwa. Seva iliyoanzishwa kwa `claude remote-control` ya kawaida huhesabiwa tu wakati ina vipindi; ccam haiwezi kuona seva ambayo bado haina kipindi chochote.

Uendeshaji wa majaribio (dry run) huonyesha tofauti hiyo. Uanzishaji wa kawaida hubeba seva za kikundi kama hoja, lakini Remote Control haifanyi hivyo:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Kwa nini inafanya kazi hivi

**Remote Control haipokei `--mcp-config`.** Katika uanzishaji wa kawaida, ccam huikabidhi Claude Code seva za kikundi kama `--mcp-config=<path>` na kamwe haiandiki faili za Claude Code. `claude remote-control` hukataa chaguo hilo kabla ya jina la amri yake na haipokei chaguo lolote baada yake, ndiyo sababu kabla ya ccam 0.6.0, `ccam work rc` ilishindwa kwa kila akaunti iliyoshiriki seva za MCP. Sasa ccam huacha chaguo hilo nje.

**Vipindi vyake husoma seva kutoka `.claude.json` pekee.** Vipindi ambavyo Remote Control huanzisha havirithi chaguo kutoka kwenye mstari wa amri. Mahali pekee vinapopata seva za MCP za mtumiaji ni `.claude.json` ya akaunti. Faili hiyo pia huhifadhi taarifa za kuingia za akaunti na hali ya kila folda, kwa hiyo ccam haiwezi kuiunganisha na nakala inayoshirikiwa kama inavyofanya kwa `settings.json`. Kunakili seva ndani yake ndiyo njia pekee ya kuvipa vipindi orodha inayoshirikiwa.

**ccam huuliza kabla ya kuandika.** Kwa mkakati wa chaguo-msingi wa flag, ccam haiigusi `.claude.json` wakati wa uanzishaji. Remote Control ndiyo uanzishaji pekee unaoilazimu kuandika humo, hivyo huuliza kwanza, huhifadhi nakala rudufu, na haigusi chochote isipokuwa `mcpServers`. (Nje ya uanzishaji, hatua hizi nazo huandika humo, na mipango yake husema hivyo: akaunti inapoacha kushiriki MCP au inapojiunga tena, na `ccam mcp import`.)

**Haiandiki wakati akaunti inaendeshwa.** Claude Code huandika upya `.claude.json` wakati wa kipindi, na badiliko lililofanywa kutoka nje lingepotea au kufutwa na maandishi mapya. Ndiyo maana ccam huruka kunakili wakati kipindi chochote cha akaunti kinaendeshwa, ikiwemo seva nyingine ya Remote Control na Claude Code iliyoanzishwa bila ccam.

**Huuliza mara moja kwa kila badiliko.** Baada ya kunakili, `sync-stamp` huhifadhi muda ambao `mcp.json` ya kikundi ilibadilishwa mara ya mwisho. ccam huuliza tena pale tu faili hiyo inapobadilika, kwa mfano baada ya `ccam mcp add`, au seva iliyonakiliwa inapoondoka kwenye `.claude.json`. Ukijibu `N`, bado hakuna nakala, kwa hiyo huuliza katika kila uanzishaji wa Remote Control.

**`ccam mcp` huweka nakala zikiwa za kisasa.** Majina yakigongana, ingizo lililo katika `.claude.json` hushinda `--mcp-config`, kwa hiyo nakala ya zamani ingeficha ufafanuzi mpya zaidi hata katika uanzishaji wa kawaida. Ndiyo sababu `ccam mcp add`, `add-json`, `remove` na `import`, pamoja na `ccam migrate`, husasisha nakala za kila akaunti isiyoendeshwa, na husema hivyo nakala inapobadilika:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Bila terminal, jibu ni hapana.** Mara nyingi Remote Control huendeshwa kutoka script, huduma (service) au `nohup`, ambapo hakuna mtu wa kujibu swali. Katika hali hiyo ccam huanzisha bila seva hizo badala ya kusubiri.

## Matatizo na suluhisho

### Seva za MCP zinazoshirikiwa hazipo katika vipindi vya Remote Control

Swali lilijibiwa `N`, hapakuwa na terminal, au akaunti ilikuwa inaendeshwa. Simamisha Remote Control, funga vipindi vingine vya akaunti, kisha endesha `ccam work rc` tena katika terminal na ujibu `y`. Ili usiulizwe tena, weka `mcp_strategy = "sync"` katika `~/.config/ccam/config.toml`. Seva zilizomo tayari katika kipindi hazibadiliki wakati kipindi kinaendelea, kwa hiyo anzisha kipindi kipya baada ya kunakili.

### "Account work is running, so its .claude.json is left alone"

Kipindi cha `work` bado kiko wazi: `ccam work` ya kawaida, njia fupi, au seva nyingine ya Remote Control. Kifunge kisha uendeshe `ccam work rc` tena. Vipindi vinavyoendeshwa na akaunti nyingine havihesabiwi.

### ccam huuliza kila mara

Bado hujanakili seva. Jibu `y` mara moja tu, au weka `mcp_strategy = "sync"`. Ikiwa hutaki kamwe seva hizo katika Remote Control, acha kushiriki MCP na akaunti hiyo bila kuzibakiza: `ccam group leave default work --fresh`, au weka MCP katika kikundi chake peke yake ambacho akaunti hiyo haimo. `ccam group leave` ya kawaida hunakili seva za kikundi kwenye `.claude.json` ya akaunti, kwa hiyo Remote Control inazipata.

### `ccam work rc` hushindwa papo hapo kwa hitilafu inayohusu `--mcp-config`

ccam yako ni ya zamani kuliko 0.6.0 na hupitisha `--mcp-config` kwa Remote Control. Endesha `ccam update`. Kwa ccam ya sasa, hitilafu hiyo hiyo humaanisha kwamba chaguo lisilojulikana lenye thamani lilikuja kabla ya `rc`, na ccam ikadhani thamani hiyo ndiyo amri; weka `rc` mara tu baada ya jina la akaunti.

### Badiliko lililofanywa kwa `ccam mcp` halifiki kwa Remote Control

`ccam mcp add` na `remove` husasisha nakala katika akaunti zisizoendeshwa pekee, na husema hivyo: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Simamisha Remote Control na uianzishe tena; ccam huona `mcp.json` iliyobadilika na huuliza tena.

### Seva yangu mwenyewe inatumika badala ya ile ya kikundi

Ikiwa akaunti ina seva yake yenye jina sawa na seva ya kikundi, unakili huiacha mahali pake na husema hivyo: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Ili kutumia seva ya kikundi, ondoa ya akaunti (`claude mcp remove -s user <name>`); ili kuipa kila akaunti seva yako, ihamishie kwenye kikundi kwa `ccam mcp import work <server> --force`. Nakala rudufu za `.claude.json` ziko katika `~/.local/state/ccam/mcp/work/backups/`, ambayo huhifadhi tano za hivi karibuni zaidi.

### Nataka kuondoa seva zilizonakiliwa

`ccam mcp remove <server>` huondoa seva kwenye kikundi na kwenye kila nakala. Ili kurudi kwenye hali ya kabla ya kunakili, rejesha nakala rudufu ya hivi karibuni zaidi kutoka `~/.local/state/ccam/mcp/work/backups/` wakati hakuna kipindi cha akaunti hiyo kinachoendeshwa.

### Remote Control huuliza kama uiamini folda, au hutoka bila terminal

Uamuzi wa kuiamini folda huhifadhiwa kwa kila akaunti katika `.claude.json`, kwa hiyo folda uliyoiamini ukiwa `personal` ni mpya kwa `work`. Endesha `ccam work` mara moja tu katika folda hiyo na ukubali, kisha anzisha Remote Control hapo.

### "You must be logged in with a Claude account that has a subscription"

Remote Control inahitaji akaunti iliyoingia kwa usajili wa Claude. Angalia barua pepe ya akaunti katika `ccam list`, na uingie tena kwa `ccam login work` ikihitajika.

### Kipindi hakionekani kwenye simu

Programu ya Claude au claude.ai/code imeingia kwa akaunti tofauti ya Claude. Ilinganishe na barua pepe ambayo `ccam list` huonyesha kwa `work`.

### ccam huonya kwamba kipindi kingine cha Claude Code kinashiriki historia ya mazungumzo katika folda hii

Akaunti nyingine iliyo katika kikundi kile kile cha historia inaendeshwa katika folda ile ile. Vipindi vinavyoendeleza mazungumzo yale yale kutoka akaunti zote mbili vinaweza kuchanganya historia. Jibu `y` ikiwa tu vitafanya kazi kwenye mazungumzo tofauti, au anzisha Remote Control katika folda nyingine.

## Zinazohusiana

- [Kubadili akaunti](/features/launch)
- [Seva za MCP zinazoshirikiwa](/features/mcp)
- [Kushiriki kati ya akaunti](/features/share)
- [Kuongeza akaunti](/features/accounts)
