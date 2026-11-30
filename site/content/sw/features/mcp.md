---
title: "Seva za MCP zinazoshirikiwa"
description: "Weka orodha moja ya seva za MCP kwa kila kikundi (ccam mcp add, add-json, list, remove, import), ipitishwe kwa --mcp-config au isawazishwe kwa kila akaunti."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Tumia `ccam mcp` kuongeza seva ya MCP mara moja tu kwa akaunti zako zote, na `ccam mcp import` kushiriki na akaunti nyingine seva uliyoiongeza ndani ya kipindi kimoja. Claude Code huhifadhi seva za MCP za mtumiaji katika `.claude.json`, faili ile ile inayohifadhi taarifa za kuingia za akaunti, kwa hiyo faili hiyo haiwezi kushirikiwa kati ya akaunti. Badala yake, ccam huhifadhi seva zinazoshirikiwa katika faili ya kikundi, `mcp.json`, na huikabidhi kila akaunti ya kikundi wakati wa uanzishaji.

## Jinsi ya kutumia

`ccam mcp list` haibadilishi chochote na hukubali `--dry-run`; `add`, `add-json`, `remove` na `import` huikataa na hazibadilishi chochote. `-h` au `--help` baada ya yoyote kati ya hizo huonyesha msaada wake.

### Kuongeza seva

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` huongeza seva ya ndani (stdio): Claude Code huendesha amri iliyo baada ya `--`, pamoja na hoja zake. `-e` au `--env KEY=VALUE` huipa amri hiyo kigezo cha mazingira, na unaweza kuirudia.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` huongeza seva ya mbali ambayo Claude Code huifikia kupitia mtandao. `--transport` huweka njia ya mawasiliano: `http`, ambayo ndiyo chaguo-msingi, au `sse`. `--header 'Name: value'` hutuma kichwa cha HTTP (header) pamoja na kila ombi, kama tokeni, na unaweza kuirudia. `add` huhitaji ama amri baada ya `--` ama `--url`; vinginevyo hushindwa kwa `a command to run (after --) or --url is required`. `--header` hutumika kwa seva za `--url` pekee, na `--env` kwa seva za amri pekee.

Badiliko hutumika kuanzia uanzishaji unaofuata wa kila akaunti; vipindi vinavyoendeshwa huendelea na seva vilizoanza nazo:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Kuongeza jina ambalo kikundi tayari kinalo hubadilisha ufafanuzi wake na huchapisha `updated` badala ya `added`. Seva huifikia akaunti ikiwa tu akaunti iko katika kikundi hicho na kikundi kinashiriki MCP (`ccam group set <group> --add mcp`); kikundi kisiposhiriki MCP, `add` husema hivyo.

### Kuongeza seva kutoka JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` hupokea JSON ya aina ile ile ambayo `claude mcp add-json` hupokea. Ufafanuzi lazima uwe object yenye `command` au `url`.

### Kuchagua kikundi

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` au `--group` huweka seva katika kikundi kingine. Bila chaguo hilo, `add`, `add-json` na `remove` hutumia kikundi kinachoshiriki MCP ikiwa kipo kimoja tu; vinginevyo hutumia `default`. `import` daima hutumia kikundi ambacho akaunti hiyo hushiriki MCP kupitia kwacho, na `list` huonyesha kila kikundi, kwa hiyo `-g` haibadilishi chochote kwa amri hizo mbili.

### Kuorodhesha na kuondoa seva

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` huonyesha seva za kila kikundi:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Chini ya vikundi, hutaja kila seva isiyozifikia akaunti nyingine:

- `only in account work: pg` kwa seva ambayo akaunti iliiongeza kwa ajili yake yenyewe;
- `only in account side, for /home/me/code/app only: notes` kwa seva iliyoongezwa kwa folda moja (`claude mcp add` ya kawaida, tazama hapa chini);
- `account work has its own …, used in its sessions in place of the group's` wakati seva ya akaunti yenyewe ina jina la seva ya kikundi;
- `.mcp.json` ya folda hii, pamoja na akaunti ambazo bado hazijaiidhinisha (`waiting for approval in`);
- seva zilizo `in no account, only in ~/.claude.json (plain claude's)`, pamoja na amri ya [`ccam migrate --mcp`](/features/migrate) inayozinakili.

`ccam mcp remove ctx` huondoa seva kwenye kikundi, na pia kwenye nakala ambazo uanzishaji wa Remote Control uliziweka katika `.claude.json` za akaunti.

### Kushiriki seva za akaunti yenyewe

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` huhamisha seva ambazo `work` pekee inazo, zikiwemo zile ilizo nazo kwa folda moja tu, kwenda kwenye kikundi ambacho inashiriki MCP kupitia kwacho, kisha huziondoa kwenye `.claude.json` yake baada ya kuhifadhi nakala rudufu. Seva ambayo jina lake tayari linatumiwa na kikundi kwa ufafanuzi tofauti hurukwa. `--force` badala yake huweka ufafanuzi wa akaunti mahali pa ule wa kikundi, baada ya kuhifadhi `mcp.json` ya zamani, na `--keep-local` huacha maingizo katika `.claude.json` ya akaunti ([jinsi inavyofanyika](#leaving-and-joining)).

## Jinsi inavyofanya kazi

Faili zinazohusika:

- `~/.local/share/ccam/groups/<group>/mcp.json`: seva zinazoshirikiwa, `{"mcpServers": {…}}`, muundo ambao `--mcp-config` husoma. Huandikwa kupitia faili ya muda na kubadilisha jina, ikiwa na ruhusa `0600`, kwa sababu maingizo ya seva mara nyingi hubeba funguo za API, na chini ya kufuli `<group>/.mcp.json.lock` tu, ili amri mbili za `ccam mcp add` zikiendeshwa kwa wakati mmoja, seva za zote mbili zibaki.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: faili ya Claude Code yenyewe yenye seva za akaunti. ccam husoma thamani ya `mcpServers` pekee, kwa kutafuta ufunguo huo mmoja, na kamwe haichanganui faili nzima katika njia ya uanzishaji.
- `~/.local/state/ccam/mcp/<name>/`: faili ya `seen`, `sync-stamp` (pamoja na hash ya kila nakala ambayo ccam iliandika, ili iweze kutofautisha nakala ambayo hakuna aliyeibadilisha na ile uliyoihariri), `sync-checked` (kile ambacho mkakati wa sync uliona mara ya mwisho), `kept` (seva ambazo akaunti ilibaki nazo ilipoacha kushiriki MCP) na nakala rudufu za `.claude.json`.

Kuna mikakati miwili, inayowekwa kwa `mcp_strategy` katika `~/.config/ccam/config.toml`. Chaguo-msingi ni mkakati wa flag:

<!-- motion:mcp-flag -->

1. ccam hupata kikundi cha MCP cha akaunti na hukagua kwa `stat` moja kwamba `mcp.json` ya kikundi ipo, bila kuichanganua.
2. ccam huweka `--mcp-config=<path>` mara tu baada ya `claude`, kabla ya hoja zako, ili `--mcp-config` au `--strict-mcp-config` zako bado zitumike pamoja nayo.
3. ccam hukagua kama `.claude.json` ya akaunti imebadilika tangu uanzishaji uliopita, na hapo tu ndipo huchanganua seva zake.
4. ccam hujibadilisha kuwa Claude Code (`exec`).

Hoja hiyo huwekwa mara tu baada ya `claude`, kabla ya hoja zako:

<!-- motion:launch-mcp -->

Njia hupitishwa kama hoja moja, `--mcp-config=<path>`, si kama mbili. `--mcp-config` ya Claude Code hupokea thamani kadhaa, kwa hiyo `claude --mcp-config a.json "prompt"` ingesoma prompt kama faili ya pili ya usanidi na kushindwa kwa `MCP config file not found`. Muundo wa hoja moja huepuka tatizo hili, kwa hiyo prompt au amri ndogo inayofuata hufanya kazi. ccam husoma amri ndogo ya Claude Code kutoka kwenye hoja kwa njia ile ile ambayo Claude Code hufanya, ikiruka chaguo pamoja na thamani zake, na huiacha flag hiyo pale ambapo Claude Code huikataa: kwa `remote-control` au `rc` (tazama hapa chini), kwa amri ya kipindi cha chinichini iliyotolewa kwanza (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), na kwa `ccam work mcp list`, `get` na `remove`. Kwa amri hizo tatu, badala yake ccam hutaja seva za kikundi kwenye standard error:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Kila amri ndogo nyingine na kila kipindi hupata flag hiyo. Claude Code hupakia seva za `--mcp-config` pamoja na zile za akaunti yenyewe; majina yakigongana, ingizo lililo katika `.claude.json` hushinda. Mkakati wa flag huandika `.claude.json` katika hali hizi tu: kwa ajili ya Remote Control, akaunti inapoacha kushiriki MCP au inapojiunga tena ([hapa chini](#leaving-and-joining)), na kwa `ccam mcp import`.

`claude remote-control` (`rc`) haipokei `--mcp-config`, na vipindi vyake husoma seva kutoka `.claude.json` pekee. Kwa `ccam work rc`, ccam huiacha flag hiyo na, ikiwa kwenye terminal, huuliza kama unataka inakili seva za kikundi kwenda `.claude.json`, pamoja na nakala rudufu, kama mkakati wa `sync` unavyofanya. Huendelea kuuliza hadi nakala iwepo, kisha huuliza tena tu baada ya `mcp.json` ya kikundi kubadilika au seva iliyonakiliwa kutoweka ([Remote Control](/guides/remote-control#what-ccam-does)). Kwa kuwa nakala kama hiyo hushinda `--mcp-config` majina yanapogongana, `ccam mcp add`, `add-json`, `remove` na `import` husasisha nakala zilizo kwenye akaunti nyingine za kikundi:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

Mstari wa `✓ Updated` huonekana tu nakala inapobadilika. Nakala iliyoundwa na toleo la zamani la ccam husasishwa kwa njia hiyo hiyo, na vivyo hivyo nakala iliyopo baada ya `ccam migrate`.

Seva iliyoongezwa ndani ya kipindi kwa `claude mcp add` huingia katika `.claude.json` ya akaunti hiyo pekee. `claude mcp add` ya kawaida hutumia local scope: seva hupakiwa kwa akaunti hiyo moja katika folda hiyo moja (`-s user` huifanya ipatikane kwa akaunti katika kila folda). ccam haiwezi kuona hili linapotokea, kwa sababu wakati huo mchakato wa ccam umeshajibadilisha kuwa Claude Code; ndiyo maana hukagua katika uanzishaji unaofuata. Faili ya `seen` huhifadhi muda ambao `.claude.json` ilibadilishwa mara ya mwisho, pamoja na majina ya seva yaliyokwisha kuripotiwa. Muda unapotofautiana, ccam hulinganisha majina na kikundi na huchapisha kidokezo mara moja tu kwa kila seva mpya, bila kusubiri jibu lako, kwa mikakati yote miwili:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

Kidokezo hicho pia hutaja seva ya akaunti yenyewe yenye jina la seva ya kikundi, kwa kuwa ile ya akaunti ndiyo hushinda katika vipindi vyake.

Kwa `mcp_strategy = "sync"`, seva huonekana katika `claude mcp list` na `/mcp` kama seva za kawaida za mtumiaji, na ccam huziandika katika `.claude.json` ya kila akaunti kabla ya uanzishaji:

<!-- motion:mcp-sync -->

1. ccam hulinganisha muda ambao `mcp.json` ya kikundi ilibadilishwa mwisho na `sync-stamp`, na pia `.claude.json` ya akaunti na kile ilichoona mara ya mwisho. Ikiwa hakuna kati ya hizo kilichobadilika, hakuna kingine kinachofanyika. Vinginevyo hukagua pia kwamba kila seva ya kikundi bado iko katika `.claude.json`, na hurudisha nakala iliyotoweka (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Huchukua kufuli ya Claude Code yenyewe, yaani folda `.claude.json.lock` iliyo kando ya faili, inayoundwa kwa `mkdir`. Husubiri hadi sekunde 2 na huichukulia kufuli iliyoundwa zaidi ya sekunde 10 zilizopita kuwa imepitwa na wakati, kama maktaba ya kufuli ya Claude Code inavyofanya.
3. Huhifadhi `.claude.json` ya sasa katika `backups/` ndani ya folda ya hali (state) na hubakiza nakala 5 za karibuni zaidi.
4. Huweka kila seva ya kikundi katika `mcpServers`, huondoa seva ilizoandika awali ambazo kikundi hakina tena, na huandika faili kwa hatua moja isiyogawanyika (atomic), ikiwa na ruhusa zake za awali, pale tu kitu kimebadilika. Hubadilisha au huondoa tu nakala ilizoandika yenyewe ambazo hakuna aliyezibadilisha tangu hapo. Ikiwa akaunti ina seva yake yenye jina sawa na seva ya kikundi, ccam huiacha seva ya akaunti na husema hivyo mara moja tu: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Hurekodi stamp mpya pamoja na hash ya kila nakala, na Claude Code huanza bila `--mcp-config`.

Usawazishaji hurukwa, kwa ujumbe `ccam: account work is already running, skipping MCP sync`, wakati kipindi cha akaunti kinaendeshwa, bila kujali Claude Code ilianzishwa vipi, kwa sababu Claude Code huandika upya `.claude.json` inapoendeshwa. Usawazishaji ukishindwa, ccam huchapisha `ccam: MCP sync failed (launching anyway): …` na huanzisha Claude Code hata hivyo.

### Kuacha na kujiunga

Akaunti inayoacha kushiriki MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) hubaki na seva za kikundi: mpango huzinakili katika `.claude.json` yake, pamoja na nakala rudufu, na seva zake zenye majina hayo hubaki. Kwa `--fresh` haipati seva yoyote, na mpango huorodhesha seva zitakazoacha kupakiwa. Ikijiunga tena na kikundi chenye seva hizo, nakala ilizobaki nazo ambazo hakuna aliyezibadilisha huondolewa, ili mabadiliko ya baadaye ya kikundi yaifikie.

`ccam mcp import` huhamisha seva za akaunti yenyewe kwenda kwenye kikundi chake:

<!-- motion:mcp-import -->

ccam husoma seva za akaunti, zile za akaunti yenyewe na zile ilizo nazo kwa folda moja tu, na hulinganisha kila moja na seva ya kikundi yenye jina hilo hilo, bila kujali mpangilio wa funguo wala nafasi tupu (whitespace). Seva ya folda huwa seva ya kikundi kwa kila folda (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); jina moja lenye fafanuzi mbili tofauti za folda hukataliwa. Seva za plugins hazijumuishwi, kwa kuwa plugin yenyewe huzileta. Seva ambayo kikundi hakina, au kinayo kwa ufafanuzi ule ule, hunakiliwa. Iliyo tofauti hurukwa, kwa sababu ufafanuzi wa kikundi ndio unaotumiwa na kila akaunti nyingine:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Kwa `--force`, seva ya kikundi hubadilishwa, na `mcp.json` ya awali kwanza huhifadhiwa katika `.ccam-backup/<time>/mcp.json` ndani ya folda ya kikundi. Kisha ccam huondoa maingizo yaliyonakiliwa kutoka `.claude.json` ya akaunti, ya akaunti yenyewe na ya folda, kwa uandishi mmoja, chini ya kufuli ile ile na baada ya kuhifadhi nakala rudufu katika folda ya hali. ccam huiweka `mcp.json` ya kikundi chini ya kufuli tangu inaposoma faili hadi maingizo hayo yaondolewe, ili mtu yeyote asiondoe seva hiyo kwenye kikundi katikati. Hili ni muhimu kwa sababu ingizo la akaunti lingeshinda la kikundi majina yakigongana. Kwa `--keep-local`, maingizo hubaki katika `.claude.json` ya akaunti.

## Usalama na hali maalum

- **Kuingia kwenye seva.** Kwa seva zinazoingia kwa OAuth, tokeni huhifadhiwa katika `.credentials.json` ya kila akaunti (`mcpOAuth`), si katika orodha ya seva, kwa hiyo kushiriki seva hakushiriki kuingia kwake. Ingia kwa `/mcp` mara moja tu katika kila akaunti. ccam hainakili kamwe kuingia huko, wala [`ccam migrate`](/features/migrate) haifanyi hivyo: refresh token iliyonakiliwa humtoa kwenye seva kila mwenye nakala nyingine ya tokeni hiyo. [`ccam ext`](/features/ext) na `ccam doctor` hutaja seva ambazo akaunti haijaingia ilhali akaunti nyingine imeingia, na `ccam next --continue` husema ni zipi ambazo akaunti mpya haina. Kikundi hakipokei kamwe faili ya kuingia.
- **Akaunti zinazoendeshwa.** `import` hunakili kwenda kwenye kikundi lakini huacha maingizo ya akaunti inayoendeshwa na husema hivyo; iendeshe tena baada ya kipindi kuisha. Usawazishaji huruka akaunti zinazoendeshwa. Zote mbili hugundua pia vipindi vya Claude Code vilivyoanzishwa bila ccam.
- **Nakala za Remote Control.** Nakala ya akaunti inayoendeshwa haiguswi: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Kwa `mcp_strategy = "sync"` hakuna kinachohitaji kusasishwa, kwa sababu kila uanzishaji husawazisha.
- **Faili zilizoharibika.** Ikiwa `.claude.json` si JSON halali, usawazishaji huiacha bila kuigusa na huripoti hitilafu. Kufuli isipopatikana ndani ya sekunde 2, ccam huripoti `could not lock … (Claude Code is writing the file)`.
- **Akaunti zisizoshiriki MCP.** `import` hukataa na hukuambia uiweke akaunti kwanza katika kikundi kinachoshiriki MCP (`ccam group join <group> side`).
- **Majina ya vikundi.** `-g` hupokea jina la kikundi tu; jina hilo huwa folda chini ya `groups/`, kwa hiyo majina kama `../x` hukataliwa.

## Zinazohusiana

- [Kushiriki kati ya akaunti](/features/share)
- [Kunakili usanidi uliopo](/features/migrate)
- [Kutumia Remote Control na ccam](/guides/remote-control)
- [Marejeo ya amri](/docs/commands)
