---
title: "Matumizi ya kila akaunti"
description: "ccam usage huonyesha vikomo vya saa 5, vya wiki na vya model vya akaunti zote za Claude Code; ccam statusline huweka akaunti na matumizi ndani ya Claude Code."
updated: 2026-12-27
order: 3
translation: machine
sourceHash: "964d690e841c"
---

`ccam usage` huonyesha, kwa akaunti zote kwa pamoja, kiasi kilichotumika cha kila kikomo: kikomo cha saa 5, kikomo cha wiki, na kikomo cha wiki cha kila model (kama Fable). Itumie kabla ya kuanza kazi ndefu, au Claude Code inapokuambia kikomo kinakaribia, ili uone ni akaunti ipi bado ina nafasi. `ccam statusline` huweka jina la akaunti na matumizi yake kwenye mstari wa hali (status line) wa Claude Code unapofanya kazi. Ili kuona tokeni na makadirio ya gharama yanayounda matumizi hayo, `ccam ccusage` huendesha [ccusage](https://ccusage.com) kwenye mazungumzo ya kila akaunti ([tazama hapa chini](#tokens-and-costs-ccam-ccusage)).

## Jinsi ya kutumia

### Akaunti zote kwa pamoja

```sh
ccam usage
ccam u
```

`ccam usage`, au kwa ufupi `ccam u`, hukagua kila akaunti na huonyesha kiasi ilichotumia cha kila kikomo. Haipokei hoja, na hukubali `--dry-run`, kwa kuwa haibadilishi chochote isipokuwa cache yake yenyewe.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Kila akaunti hupata mstari wenye namba yake, jina lake na muda uliopita tangu namba zake zipatikane; `(cached)` humaanisha kwamba namba zinatoka kwenye faili iliyohifadhiwa, si kwenye endpoint. Chini yake, kila kikomo hupata mstari wake unaoonyesha upau wa visanduku 20, asilimia, na muda uliobaki hadi dirisha lianze upya: `5-hour`, `Weekly` (model zote), kisha dirisha la wiki la kila model, kama `Fable`. Dirisha ambalo akaunti haina huonyesha `-`. Asilimia hugeuka manjano kwenye 80% na nyekundu kwenye 100%. Kwenye terminal, akaunti zote huonekana kwa pamoja kama `fetching…`, na mistari ya kila akaunti huchorwa inapojibu.

Ikiwa Claude Code ilikataa ombi kwa sababu dirisha lilikuwa limejaa, dirisha hilo huonyesha 100% hadi lianze upya, isipokuwa ukaguzi uliofanywa angalau dakika 5 baada ya kikomo uonyeshe tena nafasi ndani yake ([rekodi ya kikomo](#the-limit-record)).

Akaunti ambayo haijaingia huonyesha `not logged in → ccam login <name>`, na akaunti ya ufunguo wa API huonyesha `no limits (API)`. Taarifa za kuingia zilizoisha muda zimeelezwa [hapa chini](#expired-logins).

Mstari wa mwisho, unaoonekana tu ukiwa na akaunti zaidi ya moja, hutaja akaunti ambayo [`ccam next --auto`](/features/next) ingefungua, kwa kanuni karibu zile zile: huzingatia `auto_max_usage`, `auto_strategy`, [vipaumbele](/docs/account-selection#priority) wakati `use_priority = true`, vipindi vinavyoendeshwa, pamoja na shirika la akaunti uliyotumia mwisho, na haitaji kamwe akaunti yenye dirisha lililofikia 100% ([Jinsi ccam inavyochagua akaunti](/docs/account-selection#choosing-by-usage)). Tofauti na `ccam next --auto`, mstari huu haukagui taarifa za kuingia, hivyo akaunti inayotajwa humo inaweza kuwa na taarifa za kuingia zilizoisha muda. Kwa mkakati chaguo-msingi wa `headroom`, husomeka `→ Most headroom: <name>`; kwa `expiring`, `expiring-weekly` au `balance`, au kipaumbele kinapoamua uchaguzi, hutoa sababu, kama `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Ili kuendelea kama akaunti hiyo kikomo kikifikiwa, tazama [Kuendelea kikomo kikifikiwa](/features/next) na [Kubadili akaunti kiotomatiki](/features/auto-switch).

### Kufuatilia namba

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` huchora ripoti upya kila baada ya sekunde 60 hadi ubonyeze Ctrl+C, na `--watch=10` kila baada ya sekunde 10. Thamani ya 0 au chini yake pia humaanisha 60. Thamani huandikwa baada ya `=`: `--watch 10` hukataliwa, pamoja na kidokezo.

### Akaunti zenye nafasi kwanza

```sh
ccam usage --usable-first
```

`--usable-first` huorodhesha kwanza akaunti zenye nafasi, kisha zilizo kwenye kikomo, ikianza na ile itakayoweza kutumika tena mapema zaidi, kisha zile ambazo matumizi yake hayajulikani. Bila chaguo hilo akaunti huorodheshwa kwa mpangilio wa namba.

Mstari wa wiki humalizika kwa `ahead of pace` akaunti ikiwa imetumia pointi 15 au zaidi za wiki yake kuliko sehemu ya wiki iliyopita. Haionekani katika siku ya kwanza ya wiki.

### Maelezo zaidi na JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) huongeza mstari wa `source:` chini ya kila akaunti, unaoonyesha namba zake zilikotoka (endpoint ya matumizi, Claude Code, mstari wa hali, faili iliyohifadhiwa, au kikomo cha matumizi ambacho Claude Code iliripoti). Rekodi ya kikomo ikizishinda namba hizo, mstari kama `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset` hufuata.

`--json` huchapisha ripoti kwa JSON ili script ziweze kuisoma: `name`, `slot`, `status`, `limits` (pamoja na `credits` ikiwa akaunti imewasha credits za matumizi), `source`, `at`, `error`, na `limited` pamoja na `limited_windows` rekodi ya kikomo inapoweka madirisha kuwa 100%. Ikiwa hakuna akaunti yoyote, huchapisha `[]`.

### Kuchagua namba zinakotoka

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` huamua jinsi ccam inavyopata namba:

- `live` huuliza endpoint ya matumizi kwa taarifa za kuingia za kila akaunti. Ndiyo chaguo-msingi, isipokuwa `usage_source` katika `config.toml` iseme vinginevyo.
- `claude` huiachia Claude Code ikague matumizi, na ccam haitumi tokeni yoyote ([tazama hapa chini](#usage-from-claude-code-itself)).
- `cache` huonyesha namba zilizohifadhiwa tu, bila ombi lolote la mtandao.

Thamani nyingine yoyote hukataliwa kwa `--source must be live, claude or cache`. Ukaguzi uliofanywa chini ya sekunde 60 zilizopita hutumika tena badala ya kuuliza upya; `--no-cache` huuliza upya hata hivyo, isipokuwa kwa akaunti ambayo endpoint imeiambia isubiri baada ya maombi mengi mno ([Namba zinatoka wapi](#where-the-numbers-come-from)).

### Matumizi kutoka Claude Code yenyewe

Ukiweka `usage_source = "claude"` juu kabisa ya `config.toml` (kabla ya `[[group]]`, `[[profile]]` au `[[folder]]` ya kwanza), au ukitumia `--source claude`, ccam haisomi tokeni ya kuingia hata kidogo. Kwa kila akaunti, huanzisha `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` katika folda ya akaunti, na hutuma ombi la `get_usage` la Claude Code kupitia standard input (Claude Code 2.1.270 au toleo jipya zaidi). Claude Code hukagua matumizi kwa taarifa zake za kuingia na hujibu kwa madirisha ya saa 5, ya wiki na ya model.

`--safe-mode` huzuia hooks, seva za MCP na plugins za akaunti zisianze, na hakuna kipindi kinachohifadhiwa. Kila akaunti huhitaji Claude Code kuanzishwa mara moja (takriban sekunde moja), hivyo chanzo hiki ni cha polepole kuliko `live`. Akaunti zote huulizwa kwa wakati mmoja, kila moja ikiwa na muda wa kusubiri wa sekunde 20, na cache ya sekunde 60 hutumika kama kawaida.

Akaunti ambayo tokeni yake ya ufikiaji imeisha muda, au itaisha ndani ya dakika 5, hupewa sekunde 50, kwa sababu Claude Code huihuisha inapoanza, na uhuishaji uliokatizwa unaweza kupoteza taarifa za kuingia. ccam ikiacha ukaguzi, huipa uhuishaji kama huo sekunde 5 zaidi, kisha huiomba Claude Code itoke kwa SIGTERM, na Claude Code husubiri sekunde 2 zaidi ili imalize uhuishaji iliouanza (Windows haina SIGTERM, hivyo huko mchakato hukomeshwa).

Taarifa za kuingia zilizoisha muda kabisa huonyesha `` login expired → `ccam login <name>` `` bila kuanzisha Claude Code. Claude Code huliita ombi hili la majaribio; likiacha kujibiwa, ccam huonyesha namba zilizohifadhiwa na `ccam doctor` huripoti tatizo hilo. Claude Code ikijibu kwamba ukaguzi wake umeshindwa, ccam huonyesha namba zilizohifadhiwa pamoja na `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, badala ya kuonyesha mpango usio na vikomo.

Kwa `--dry-run`, ccam haianzishi Claude Code, kwa sababu Claude Code huandika kwenye folda ya akaunti; badala yake huonyesha namba zilizohifadhiwa. `usage_source` hupokea `live` au `claude`; `cache` ni chaguo la `--source` pekee.

### Matumizi kutoka kompyuta nyingine

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Kompyuta kadhaa zikiendesha akaunti zile zile, moja kati yake inaweza kukagua matumizi kwa ajili ya zote. `ccam usage import` husoma matokeo ya `ccam usage --json` kutoka faili, au kutoka standard input kwa `-`, na hulinganisha akaunti kwa barua pepe na shirika. Hakuna taarifa za kuingia zinazosomwa wala kutumwa. `--hold 10m` huizuia kompyuta inayopokea isikague yenyewe akaunti hizo kwa dakika 10 (si zaidi ya saa 1); `--hold 0` huukomesha zuio hilo. Matokeo yenye zaidi ya saa 1 tangu yatolewe hukataliwa, na kikomo ambacho Claude Code iliripoti kwenye kompyuta inayopokea hubaki.

## Taarifa za kuingia zilizoisha muda

Tokeni ya ufikiaji hudumu saa chache, na Claude Code huihuisha inapoanza. `ccam usage` haiihuishi kwa niaba yako, kwa sababu kuhuisha taarifa za kuingia wakati kipindi cha Claude Code kinazitumia kunaweza kukitoa kipindi hicho nje ya akaunti. Akaunti ambayo tokeni yake ya ufikiaji imeisha muda huonyesha ``access token expired; `ccam <name>` renews it when it starts``, juu ya namba zake zilizohifadhiwa ikiwa zipo: ianzishe mara moja tu kwa `ccam <name>`, na Claude Code itahuisha tokeni, au toa `--refresh`. [Dashibodi](/features/dashboard) huhuisha tokeni zilizoisha muda kama `--refresh` inavyofanya. Taarifa za kuingia zilizoisha muda kabisa, kwa sababu refresh token imeisha muda au Claude Code ilizifuta baada ya seva kuzikataa, huonyesha `` login expired → `ccam login <name>` `` na huhitaji kuingia upya.

```sh
ccam usage --refresh
```

`--refresh` huhuisha tokeni za ufikiaji zilizoisha muda. Taarifa za kuingia zilizohifadhiwa katika Keychain ya macOS huhuishwa na Claude Code, ambayo ccam huianzisha kwa muda mfupi katika folda ya akaunti; kwa hiyo hufanya kazi pia kwa akaunti zinazoendeshwa na zilizosajiliwa pale zilipo, na kwa kawaida huchukua sekunde chache (kwa upeo sekunde 50). Taarifa nyingine zote za kuingia ccam huzihuisha yenyewe, lakini kwa akaunti zisizo na kipindi cha Claude Code kinachoendeshwa tu, bila kujali kipindi hicho kilianzishwa vipi, na kamwe si katika `~/.claude` iliyosajiliwa pale ilipo; hilo linaweza kuchukua hadi sekunde 30 ([Kuhuisha tokeni](#renewing-tokens)). Haiwezi kutumika pamoja na `--dry-run`, kwa sababu huandika upya tokeni za kuingia: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## Matumizi kwenye mstari wa hali

```sh
ccam statusline install
```

Kisha Claude Code huonyesha jina la akaunti na matumizi yake kwenye mstari wa hali, kwa mfano:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Kila dirisha lina upau wa seli 8, zinazojazwa kwa nane za seli, kisha asilimia yake na, baada ya `↻`, muda uliobaki hadi lianze upya (`42m`, `1h52m`, `4d3h`). Upau na asilimia ni kijani chini ya 70%, njano kuanzia 70% na nyekundu kuanzia 90%; `NO_COLOR` ikiwekwa, havina rangi. `Fable` ni kikomo cha wiki cha Fable cha akaunti, kinachochukuliwa kutoka namba ambazo ccam imezihifadhi kwa akaunti hiyo (mstari wa hali hauulizi endpoint ya matumizi kamwe), na huonekana tu namba hizo zikikijumuisha na muda wake wa kuanza upya haujapita. ccam huififisha namba hizo zikiwa za zaidi ya saa 1, isipokuwa [rekodi ya kikomo](#the-limit-record) ikiishikilia kwa 100%; ufifishaji hubaki hata `NO_COLOR` ikiwekwa, ili namba ya zamani isionekane kama ya sasa. Kuanzia 90%, mstari huo pia hupendekeza `→ ccam next --auto --continue`, isipokuwa ccam inafunika amri yako mwenyewe ya mstari wa hali. Ikiwa akaunti tayari ina amri ya mstari wa hali, ccam huibakiza na huweka jina la akaunti mbele yake. Mstari wa hali pia huhifadhi namba zake, ambazo `ccam usage` huzitumia endpoint isipojibu ([mkusanyaji wa mstari wa hali](#the-status-line-collector)).

`ccam statusline install` haipokei chaguo lolote. Huandika amri `ccam statusline` katika `settings.json` ya kila akaunti. Amri hiyo husoma JSON ya mstari wa hali ya Claude Code kutoka standard input, na chaguo lake pekee ni `--wrap <command>`: amri ya mstari wa hali iliyopo, ambayo jina la akaunti huwekwa mbele ya mstari wa kwanza wa matokeo yake. Zote mbili hukataa `--dry-run` kwa `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Tokeni na gharama: `ccam ccusage`

`ccam usage` huonyesha kiasi ambacho akaunti imetumia cha kila kikomo, ilhali [ccusage](https://ccusage.com) huhesabu tokeni na makadirio ya gharama yaliyomo katika kumbukumbu za mazungumzo za Claude Code. Ikiendeshwa peke yake, hutafuta kumbukumbu hizo katika `~/.claude` na `~/.config/claude` tu (au katika folda ambazo `CLAUDE_CONFIG_DIR` inazitaja), hivyo akaunti pekee ya ccam inayoweza kuiona ni ile iliyosajiliwa pale ilipo, katika `~/.claude`. `ccam ccusage` huiendesha huku `CLAUDE_CONFIG_DIR` ikiwa imewekwa kuwa folda za akaunti zote zenye mazungumzo, ili ripoti moja izijumuishe zote:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

`ccam ccusage` peke yake huchapisha ripoti ya kila siku ya ccusage kwa akaunti zote. ccam husoma chaguo zake yenyewe kwanza, na kuanzia hoja ya kwanza isiyo yake, kila kitu huenda kwa ccusage kama ulivyokiandika: `daily --breakdown` huongeza gharama kwa kila model, na `claude monthly --json` hushughulikia Claude Code peke yake, kwa mwezi, kama JSON. `ccam ccusage -- --help` huonyesha msaada wa ccusage yenyewe. Hoja pekee ambayo ccam inaweza kubadilisha ni `--config`, kwa ajili ya `bun x` na `npx` (tazama hapa chini).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) huifanya ripoti ihusu akaunti unazozitaja pekee, kwa jina au kwa namba, zikitenganishwa kwa koma au kwa kurudia chaguo hilo. `blocks --active` huonyesha kipande (block) cha sasa cha saa 5, na kila akaunti ina chake, hivyo kwa amri hiyo taja akaunti moja tu.

ccam huendesha `ccusage` ikiwa imesakinishwa; isipokuwepo, hutumia `bun x ccusage`, na hilo likishindikana, `npx ccusage@latest`. Hizo mbili za mwisho huipakua kutoka npm. Amri hizi huanza katika folda ya ccam yenyewe (`~/.local/state/ccam/ccusage`), si katika folda uliyomo, hivyo mradi ulio katika folda hiyo hauwezi kuchagua kile zinachoendesha kupitia `node_modules/.bin` yake, `bin` katika `package.json` yake au registry katika `.npmrc` yake. `ccam --dry-run ccusage` huchapisha amri ambayo ingeendesha, pamoja na `cd` ya kuingia kwenye folda hiyo, badala ya kuiendesha. Isipopatikana yoyote kati ya hizo, hukuambia usakinishe Node.js, Bun au ccusage. Kwenye Linux na macOS, ccam hujibadilisha kuwa ccusage; kwenye Windows, ccam huisubiri na humaliza kwa msimbo wake wa kutoka. Ndani ya WSL, ccam huruka `ccusage`, `bun` au `npx` iliyo kwenye diski ya Windows, kwa sababu ingeendeshwa kama programu ya Windows bila folda za akaunti.

- Ripoti hujumuisha akaunti ambazo folda zake zina mazungumzo (folda ya `projects`). Mazungumzo ambayo akaunti kadhaa hushiriki kupitia kikundi huhesabiwa mara moja tu.
- Kwa `-a`, akaunti inayoshiriki historia yake kupitia kikundi huleta mazungumzo ya kikundi kizima, na ccam husema ni ya akaunti zipi: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- ccusage pia huripoti zana nyingine za kuandika msimbo inazozipata, kama Codex, isipokuwa utaje moja: `ccam ccusage claude daily` ni Claude Code peke yake.
- ccam inapoiendesha, ccusage husoma mipangilio yake (`ccusage.json`) kutoka `./.ccusage` na folda za akaunti pekee. `--config` hutaja faili nyingine: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Kwa kuwa `bun x` na `npx` huanza katika folda ya ccam yenyewe, ccam huzipa `./.ccusage/ccusage.json` kwa `--config` faili hiyo ikiwepo na hujataja nyingine, na hugeuza `--config` yenye njia isiyo kamili (relative) kuwa njia kamili. Hapo ccusage husoma njia nyingine zisizo kamili, kama `--pi-path`, kutoka kwenye folda ya ccam, hivyo ziandike kamili.
- ccusage ingesoma folda ambayo njia yake ina koma kana kwamba ni folda mbili, ndiyo maana ccam huikataa na hutaja akaunti husika; iache akaunti hiyo nje kwa kutumia `-a`.
- Kwa kuwa `ccusage` ni amri ya ccam, akaunti iitwayo ccusage huanzishwa kwa `ccam run ccusage`; `ccam doctor` hukuambia hivyo.

## Tokeni kwa kila prompt: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` hukokotoa tokeni zilizotumwa na kupokelewa katika saa 24 zilizopita, kwanza kwa kila akaunti kisha kwa kila mojawapo ya prompt 25 za mwisho, kutoka kwenye mazungumzo yaliyo kwenye kompyuta hii. `--hours` hutazama nyuma zaidi, `--limit` huweka idadi ya prompt inazoorodhesha (0 kwa jumla tu), na `-a` huiweka kwenye akaunti moja. Huonyesha namba, nyakati, models na majina ya folda za miradi, lakini kamwe si maandishi ya prompt wala ya jibu. Haihitaji programu nyingine; kwa gharama, tumia `ccam ccusage`.

Akaunti zinaposhiriki historia yao, ccam hutegemea akaunti ambayo Claude Code iliandika ndani ya mazungumzo na maelezo yake yenyewe ya kila mazungumzo iliyoyahamisha. Maombi ambayo akaunti yake haijulikani kwa yoyote kati ya hayo mawili huorodheshwa kama `?`. Mazungumzo unayoyaendeleza mwenyewe kama akaunti nyingine bado huhesabiwa kwa akaunti yaliyoanzia.

## Jinsi inavyofanya kazi

### Namba zinatoka wapi

Namba hutoka sehemu tatu:

- Endpoint ya matumizi ya Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, inayoitwa kwa taarifa za kuingia za kila akaunti. Haina nyaraka rasmi za umma na inaweza kubadilika; `ccam doctor` hukujulisha muundo wake unapobadilika.
- Thamani ambazo Claude Code hukabidhi amri yake ya mstari wa hali, ambazo `ccam statusline` huzihifadhi.
- Ukaguzi wa Claude Code yenyewe, kwa `usage_source = "claude"` ([tazama hapo juu](#usage-from-claude-code-itself)).

ccam hukagua akaunti zote kwa wakati mmoja, kila moja kwa ukaguzi wake, na huchora upya mistari ya akaunti mara tu inapojibu. Kuunganisha kunaweza kuchukua sekunde 2, na kila akaunti hupata sekunde 3 kwa jumla. Akaunti inayoshindwa, au isiyojibu kwa wakati, huonyesha namba zake zilizohifadhiwa, hivyo akaunti moja ya polepole haizuii nyingine kamwe. ccam haifuati redirects, kwa kuwa redirect ingepeleka tokeni mahali pengine, na husoma si zaidi ya MB 1 ya jibu.

<!-- motion:usage-fetch -->

`personal` na `work` hujibu kwa wakati na huonyesha namba za moja kwa moja. `side` huchukua zaidi ya sekunde 3, hivyo ccam huonyesha namba zake zilizohifadhiwa badala yake. Kisha ccam huchora sehemu moja kwa kila akaunti na huchagua akaunti inayotajwa kwenye mstari wa mwisho.

Kwa kila akaunti, ccam hufanya ukaguzi huu kwa mpangilio:

<!-- motion:usage-cache -->

1. Kwa `--source cache`, huenda moja kwa moja kwenye namba zilizohifadhiwa.
2. Isipokuwa `--no-cache` imewekwa, matokeo ya moja kwa moja yaliyo katika `~/.local/state/ccam/usage/<name>.json` na kupimwa chini ya sekunde 60 zilizopita hutumika, yakitathminiwa kwa hali ya sasa: dirisha lililoanza upya tangu hapo huonyesha 0%, na faili yenye tarehe ya baadaye kuliko saa ya kompyuta haihesabiwi kuwa mpya. Kuendesha `ccam usage` mara mbili mfululizo hugharimu ombi moja tu kwa kila akaunti.
3. ccam husoma taarifa za kuingia kutoka `.credentials.json` (au Keychain ya macOS) bila kuzibadilisha, na sehemu yake ya `claudeAiOauth` pekee. Ikiwa hakuna taarifa za kuingia za usajili wa Claude (subscription), akaunti huonyesha `not logged in`, au `no limits (API)` ikiwa `.claude.json` ina ufunguo wa API. Taarifa za kuingia ambazo refresh token yake imeisha muda, au ambazo Claude Code ilizifuta, huonyesha `` login expired → `ccam login <name>` `` na hazikaguliwi.
4. Tokeni ya ufikiaji iliyoisha muda haitumiki. Bila `--refresh`, akaunti huonyesha namba zake zilizohifadhiwa pamoja na ``access token expired; `ccam <name>` renews it when it starts``.
5. Vinginevyo ccam huita endpoint. 401 au 403 huhesabiwa kama taarifa za kuingia zilizoisha muda (`login expired: authentication failed (401)`), na hali nyingine yoyote, au jibu lisiloweza kusomwa, huhesabiwa kama hitilafu; katika hali zote mbili ccam hurudi kwenye namba zilizohifadhiwa. Ukaguzi uliokatizwa kwa Ctrl+C husema `cancelled`. 429 humaanisha endpoint imepokea maombi mengi mno kwa akaunti hii: ccam huandika `<name>.pause` pamoja na muda wa kuuliza tena (`Retry-After`, au dakika 5, si zaidi ya saa moja), huonyesha namba zilizohifadhiwa pamoja na `rate limited by the usage endpoint; asking again after 15:10`, na haiiti endpoint kwa akaunti hiyo hadi wakati huo, hata kwa `--no-cache`. Kuuliza tena papo hapo kungerefusha tu kizuizi hicho.
6. Jibu lililofanikiwa huandikwa kwenye `<name>.json` pamoja na muda lilipopimwa.

Kwa namba zilizohifadhiwa, ccam huchukua ukaguzi uliohifadhiwa wa karibuni zaidi (`<name>.json`, au `<name>.claude.json` kutoka kwenye ukaguzi wa Claude Code). Ikiwa `<name>.statusline.json` iliandikwa baada yake, madirisha ya saa 5 na ya wiki ya mstari wa hali hutumika badala ya yale ya ukaguzi huo; madirisha ya model, ambayo mstari wa hali hauna, hubaki kama ukaguzi ulivyoyahifadhi. Dirisha lililoanza upya tangu namba zihifadhiwe huonyesha 0%, kwa sababu asilimia ya zamani haina maana tena. Ndiyo sababu `personal` kwenye mfano huonyesha `0%` bila muda wa kuanza upya.

Endpoint ina miundo miwili ya majibu. Muundo mpya una safu (array) ya `limits` yenye maingizo ya `session` (saa 5), `weekly_all` na `weekly_scoped` (kwa kila model). Muundo wa zamani una vitu vya `five_hour`, `seven_day`, `seven_day_opus` na `seven_day_sonnet`. ccam husoma miundo yote miwili: safu ya `limits` hupewa kipaumbele, na vitu vya zamani hujaza kile ambacho safu hiyo haina. Jibu lisilo na kikomo chochote huripotiwa kama muundo uliobadilika, na `ccam doctor` hukujulisha kuhusu hilo.

### Rekodi ya kikomo

Claude Code inaposimamisha zamu kwenye kikomo cha matumizi, hook ya [plugin ya ccam](/docs/install#claude-code-plugin) husoma ombi lililokataliwa kutoka kwenye mazungumzo: ni dirisha lipi lililojaa (saa 5, wiki, Opus, Sonnet au Fable) na litaanza upya lini. Huandika taarifa hizo kwenye `~/.local/state/ccam/usage/<name>.limit.json`. ccam huipa rekodi hii kipaumbele kuliko kila kitu kingine inachojua, kutoka chanzo chochote: kila dirisha lililomo huhesabiwa kuwa 100% hadi lianze upya, hata namba zilizohifadhiwa ziwe za zamani au za chini kiasi gani, hivyo `ccam next --auto`, `ccam pick`, `--fallback` na [`auto_switch`](/features/auto-switch) hazichagui akaunti hiyo tena kabla ya hapo.

Kikomo kinaweza kuisha kabla ya muda wake wa kuanza upya, kwa mfano unapotumia uwekaji upya wa kikomo (`/limit-reset` katika Claude Code). Ndiyo maana ukaguzi wa endpoint ya matumizi, uwe wa ccam au wa Claude Code, uliofanywa dakika 5 au zaidi baada ya kikomo na unaoonyesha dirisha hilo chini ya 100%, hushinda rekodi kwa dirisha hilo. Mstari wa hali hauhesabiwi. Dakika hizo 5 huzuia akaunti iliyokataliwa punde tu isichaguliwe tena kwa namba ambazo bado hazionyeshi kikomo.

Ikiwa hakuna kingine kinachojulikana, akaunti huonyesha rekodi hiyo pekee (`source: the usage limit Claude Code reported` kwa `-v`). Hook haiandiki rekodi kwa vipindi visivyo na mtu anayevifuatilia (uendeshaji wa `-p` na vipindi vya chinichini), ingawa `ccam agent` hurekodi vikomo ambavyo uendeshaji wake wenyewe hufikia. Wala haiandiki rekodi shirika linaposimamisha matumizi (kwa mfano, likiishiwa matumizi au kikomo cha kikundi kikiwa $0), kwa kuwa wasimamizi wake wanaweza kuondoa zuio hilo wakati wowote. `ccam login` kwenye akaunti nyingine ya Claude huifuta rekodi; kufuta faili pia huiondoa.

### Kuhuisha tokeni

Refresh token huzungushwa: kila uhuishaji hutoa refresh token mpya na kuibatilisha ile ya zamani. Kama ccam ingehuisha taarifa za kuingia wakati Claude Code inaendeshwa kama akaunti ile ile, kipindi hicho kingetolewa nje ya akaunti. Ndiyo maana `ccam usage` husoma tokeni lakini haiziandiki kamwe, usipotoa `--refresh`.

ccam haiandiki kamwe kwenye Keychain ya macOS. Kwa taarifa za kuingia zilizoisha muda huko, huanzisha Claude Code katika folda ya akaunti kwa ombi lililoelezwa [hapo juu](#usage-from-claude-code-itself): Claude Code huhuisha taarifa hizo za kuingia inapoanza, chini ya kufuli zake yenyewe, hivyo vipindi vya akaunti vinavyoendeshwa hubaki vimeingia. Kisha ccam huuliza endpoint ya matumizi kwa tokeni iliyohuishwa. Uhuishaji mmoja tu wa taarifa za kuingia huendeshwa kwa wakati mmoja, na `ccam rename`, `remove` na `logout` hukataa wakati huo. Baada ya Ctrl+C, uhuishaji ulioanza hupewa sekunde 5 zaidi kabla ccam haijaiomba Claude Code itoke. Taarifa za kuingia zikiwa bado zimeisha muda baadaye, akaunti huonyesha `token not renewed: still expired after running Claude Code`.

Kwa taarifa za kuingia zilizo katika `.credentials.json`, ccam:

1. hukataa akaunti zilizosajiliwa pale zilipo kwa `ccam import`, kwa kuwa `claude` ya kawaida inaweza kutumia taarifa hizo za kuingia bila ccam kujua;
2. huchukua faili ya kufuli, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, ili michakato miwili ya ccam isihuishe tokeni ile ile kwa pamoja; kufuli ikiwa imeshikiliwa, akaunti huonyesha `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. `ccam rename`, `remove` na `logout` nazo huichukua, na hukataa wakati uhuishaji unaendelea;
3. baada ya kuchukua kufuli, hukataa ikiwa kipindi cha akaunti hiyo kinaendeshwa, bila kujali kilianzishwa vipi (kupitia ccam, `claude` ya kawaida, IDE, au kipindi cha chinichini na daemon iliyo nyuma yake, ambayo huhuisha taarifa za kuingia yenyewe), na huruka ombi ikiwa mchakato mwingine tayari umehuisha tokeni;
4. haitumi chochote wakati Claude Code imeshikilia kufuli zake za uhuishaji katika folda ya akaunti (`.oauth_refresh.lock`, `<folder>.lock`), kwani hilo humaanisha kwamba Claude Code inazihuisha taarifa hizo za kuingia wakati huo huo;
5. hutuma refresh token kwenye endpoint ya tokeni na husubiri jibu hadi sekunde 30, muda ambao Claude Code huupa uhuishaji wake. Ombi likishatumwa halikatizwi kamwe, hata kwa Ctrl+C: huenda seva imeshabadilisha refresh token, na jibu lake pekee ndilo lenye taarifa mpya za kuingia. Ctrl+C au hangup humaliza ukaguzi mwingine, na ccam hutoka (kwa 130 baada ya Ctrl+C) jibu likishahifadhiwa;
6. huhifadhi chini ya kufuli ya uandishi ya Claude Code (`.storage-write.lock`), na hubadilisha sehemu za tokeni pekee za `.credentials.json` kama ilivyo wakati huo: kile Claude Code ilichoandika katika muda huo (kuingia kwenye seva ya MCP) hubaki, taarifa za kuingia ambazo Claude Code ilizihuisha katika muda huo huachwa zilivyo, na kutoka kwenye akaunti hakutenguliwi kamwe. Jibu likitaja muda wa kuishi wa refresh token mpya, muda huo huhifadhiwa kama `refreshTokenExpiresAt`, jinsi Claude Code inavyofanya.

Uhuishaji usiofanikiwa husema sababu, kwenye mstari wa akaunti au juu ya namba zake zilizohifadhiwa: kwa mfano `token not renewed: a session is running`, au `login may be lost: …` wakati ombi lilitumwa lakini jibu lake halikuweza kutumika au kuhifadhiwa, pamoja na ushauri wa kuendesha `ccam login <name>` ikiwa baadaye Claude Code itakuomba uingie.

### Mkusanyaji wa mstari wa hali

Claude Code huendesha amri ya mstari wa hali na huipitishia hati ya JSON kupitia pipe. ccam husoma humo jina la model na `rate_limits`:

<!-- motion:usage-statusline -->

1. ccam hutambua akaunti kwa `CCAM_PROFILE`, kigezo ambacho ccam huweka inapoanzisha Claude Code, au, kisipokuwepo, kwa kulinganisha `CLAUDE_CONFIG_DIR` na folda za akaunti.
2. ccam husoma `rate_limits.five_hour` na `rate_limits.seven_day`. JSON haina vikomo hivi kwa akaunti za ufunguo wa API, wala kabla ya jibu la kwanza la kipindi; katika hali hizo hakuna kinachohifadhiwa.
3. ccam huandika `~/.local/state/ccam/usage/<name>.statusline.json`. `ccam usage` huitumia endpoint isipojibu.
4. ccam huchapisha `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. Model huachwa isipojulikana, na dirisha huachwa matumizi yake yasipojulikana; `Fable <bar> N% ↻<left>` hufuata namba zilizohifadhiwa zikiwa na dirisha hilo (na muda wa kuanza upya ambao haujapita), na sehemu ya `↻` huachwa dirisha lisipokuwa na muda unaojulikana wa kuanza upya mbele. Kwa `--wrap`, huendesha amri yako kupitia `sh -c` kwa ingizo lile lile na huchapisha matokeo yake jinsi Claude Code inavyoonyesha mstari wa hali: kila mstari usio mtupu, `[name]` ikiwa mbele ya mstari wa kwanza. Amri ikishindwa, huonyesha jina la akaunti peke yake. Kwenye Windows huendesha amri kama Claude Code inavyofanya: kwa Git Bash ikiwa imesakinishwa, vinginevyo kwa PowerShell.
5. Matumizi ya saa 5 au ya wiki yakifikia 90% au zaidi, na kukiwa na akaunti nyingine, mstari wa pili chini ya safu huonyesha `→ ccam next --auto --continue`, kwa mfano `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. Matokeo ya amri iliyofunikwa hayapati kidokezo hicho.

Amri iliyofunikwa haina kikomo chake cha muda: Claude Code huipa amri ya mstari wa hali dakika 10 na husimamisha uendeshaji wake sasisho jipya linapoanza, hivyo amri ya polepole huonekana kama ambavyo ingeonekana bila ccam. Claude Code inaposimamisha ccam, amri hiyo nayo husimama (kwenye Linux na macOS pamoja na kila mchakato iliouanzisha).

`ccam statusline install` huandika `statusLine` katika `settings.json` ya kila akaunti na huacha funguo nyingine za kitu hicho, kama `padding`, `refreshInterval` na `hideVimModeIndicator`, jinsi zilivyo. Akaunti ikiwa tayari ina amri ya mstari wa hali, ccam huihifadhi kama `--wrap '<old command>'`; kwenye Windows kama `--wrap-base64 <base64>`, ambayo haihitaji alama za nukuu katika shell yoyote kati ya hizo mbili. Ikiwa mstari wa hali tayari unaendesha ccam (kutoka njia nyingine, au ndani ya alama za nukuu kama toleo la zamani lilivyouandika), ccam huuandika upya badala ya kuufunika, na hubakiza amri ambayo mstari huo unaifunika.

Kwenye Windows, njia ya ccam huandikwa kwa mikwaju ya mbele na `~` kwa folda ya nyumbani (`~/.local/bin/ccam.exe statusline`), ambayo Git Bash na PowerShell zote mbili huielewa. Njia inayohitaji alama za nukuu huandikwa kamili kwa shell ambayo Claude Code hutumia: `'…'` kwa Git Bash, `& '…'` kwa PowerShell. `settings.json` inayoshirikiwa kupitia kikundi huandikwa mara moja tu, kupitia kiungo chake, na hivyo kila akaunti ya kikundi huipata. Ukiiendesha tena, huchapisha `(already set)` kwa faili ambazo tayari zinatumia ccam.

## Usalama na hali maalum

- `ccam usage` haibadilishi faili ya tokeni kamwe isipokuwa utoe `--refresh`. Tokeni ya ufikiaji ikiisha muda, endesha akaunti mara moja tu kwa `ccam <name>`, na Claude Code itaihuisha. Taarifa za kuingia zilizoisha muda kabisa huhitaji `ccam login <name>`.
- `--refresh` haigusi kamwe faili ya taarifa za kuingia ya akaunti inayoendeshwa (hata kama Claude Code ilianzishwa bila ccam) wala ya akaunti iliyosajiliwa pale ilipo, na huziachia Claude Code taarifa za kuingia zilizo katika Keychain. Uhuishaji uliokataliwa huonyesha namba zilizohifadhiwa na sababu (`token not renewed: …`).
- Endpoint ya matumizi haina nyaraka za umma na inaweza kubadilika. Ikibadilika, bado utaona namba zilizohifadhiwa, na `ccam doctor` huripoti badiliko la muundo.
- Ikiwa hakuna namba zilizohifadhiwa wala jibu, mstari wa akaunti huonyesha `lookup failed:` na sababu, kwa mfano `no saved usage` kwa `--source cache`.
- Faili za cache huhifadhi asilimia na nyakati za kuanza upya pekee, kamwe si tokeni.

## Zinazohusiana

- [Jinsi ccam inavyochagua akaunti](/docs/account-selection)
- [Kuendelea kikomo kikifikiwa](/features/next)
- [Kubadili akaunti kiotomatiki](/features/auto-switch)
- [Cha kufanya Claude Code ikifikia kikomo cha matumizi](/guides/usage-limit-workflow)
- [Marejeo ya amri](/docs/commands)
