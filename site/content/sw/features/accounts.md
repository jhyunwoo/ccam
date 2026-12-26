---
title: "Kuongeza akaunti"
description: "Ongeza akaunti za Claude Code kwa ccam add, ingia kwenye mashine ya mbali, sajili folda zilizopo kwa ccam import, na orodhesha, badilisha jina au ondoa akaunti."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Kila akaunti ya ccam ni folda tofauti ya usanidi wa Claude Code, yenye taarifa zake za kuingia. `ccam add` huunda akaunti na kukuongoza kuingia, na `ccam import` husajili folda uliyo nayo tayari, kama `~/.claude`. Ukurasa huu pia unaeleza jinsi ya kuorodhesha akaunti, kuzibadilisha majina na kuziondoa.

## Jinsi ya kutumia

Popote amri inapopokea `<name|number>`, unaweza kutoa jina la akaunti au namba yake (safu ya `#` katika `ccam list`). `ccam list` na `ccam completion` hazibadilishi chochote, hivyo hukubali `--dry-run`. Amri zinazobadilisha akaunti (`add`, `login`, `logout`, `use`, `rename`, `remove` na `import`) huikataa kwa `` --dry-run is not supported by `ccam add`; nothing was changed `` (ujumbe hutaja amri husika).

### Kuongeza akaunti

```sh
ccam add
```

Ukiendesha `ccam add` kwenye terminal bila chaguo lolote, hufungua msaidizi wa usanidi (wizard) unaopitia hatua hizi:

1. jina la akaunti, isipokuwa uwe umeshalitoa;
2. jinsi akaunti itakavyoingia: kuingia kwa akaunti ya Claude sasa, ufunguo wa API (API key), au kuingia kwa akaunti ya Claude baadaye;
3. vikundi vya kujiunga navyo, huku `default` ikiwa imeteuliwa (vikundi visipokuwepo bado, huonyesha kile kikundi cha `default` kitakachoshiriki);
4. `Create a shortcut command for work? [y/N]`;
5. muhtasari wa kuthibitisha.

`Esc` hurudi hatua moja nyuma. Baada ya muhtasari, ccam huunda akaunti, na ukiwa umechagua kuingia kwa akaunti ya Claude sasa, huanzisha `claude auth login`, inayofungua ukurasa wa kuingia kwenye kivinjari chako.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Chaguo lolote kati ya `--group`, `--no-group`, `--shortcut` au `--no-login`, au kuendesha bila terminal (kwa mfano, kutoka kwenye pipe), huruka msaidizi wa usanidi, na hapo jina la akaunti linahitajika. ccam hushughulikia kila chaguo hivi:

- `--shortcut <command>`: kabla ya kuunda chochote, ccam hukagua jina la amri kwa [kanuni za njia fupi](/features/shortcuts), kisha huunda amri hiyo katika `~/.local/bin` kama hatua ya mwisho. Bila chaguo hili, hakuna njia fupi inayoundwa.
- `--group <group>`: akaunti hujiunga na kikundi hiki badala ya `default`. Lirudie ili ujiunge na vikundi kadhaa. ccam huunda `default` kisipokuwepo, lakini hukataa kikundi kingine chochote ambacho bado hakipo na hukuelekeza kwa `ccam group add`.
- `--no-group`: akaunti haijiungi na kikundi chochote wala haishiriki chochote.
- `--no-login`: ccam huunda akaunti bila kuingia. Ingia baadaye kwa `ccam login <name>`.
- `--api --key-from <source>`: akaunti hutumia ufunguo wa API badala ya kuingia kwa akaunti ya Claude ([akaunti za ufunguo wa API](/features/api)).

Jina la akaunti lina herufi 1 hadi 32 kati ya `a-z`, `0-9`, `-` na `_`, na huanza kwa herufi au tarakimu. Haliwezi kuwa tarakimu peke yake, kwa sababu `ccam 2` humaanisha akaunti namba 2. Pia haliwezi kuwa amri ya ccam (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), ili `ccam <name>` isiwe na utata kamwe.

Akaunti ya kwanza unayoongeza huwa akaunti chaguo-msingi. Bila `--group`, akaunti mpya hujiunga na kikundi cha `default`. Akaunti ya kwanza hukiunda, na kikundi hicho hushiriki seva za MCP, mipangilio, `CLAUDE.md` na viendelezi; tazama [kushiriki kati ya akaunti](/features/share). Kwenye Windows, faili zinaweza kuunganishwa kwa viungo katika Developer Mode pekee. Bila Developer Mode, akaunti ya kwanza huunda `default` yenye `mcp` na `extensions` tu na husema hivyo (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`), na ccam hukataa `--group` inayotaja kikundi kinachoshiriki mipangilio, kumbukumbu (memory) au historia.

### Kuingia kwenye mashine ya mbali

Ukiwa kwenye SSH, sehemu ya kivinjari ya `claude auth login` inaweza kushindwa. Claude Code husubiri kuingia kukamilike kupitia seva ya callback iliyo kwenye mashine ya mbali (`http://localhost:<port>/callback`), lakini kivinjari kinachokamilisha kuingia kiko kwenye kompyuta yako. Huko anwani hiyo haielekei popote, na kivinjari huonyesha hitilafu kama `ERR_CONNECTION_REFUSED`. Hata hivyo anwani hiyo bado ina msimbo wa matumizi ya mara moja, hivyo ccam inaweza kuufikisha:

<!-- motion:accounts-relay -->

ccam haikabidhi terminal yako kwa Claude Code. Badala yake huunganisha standard input ya Claude Code na pipe, na hunakili humo kila mstari unaoandika; kwa njia hiyo msimbo unaoubandika kwenye ombi la `Paste code here` la Claude Code bado hufika. Mstari ukiwa anwani ya callback, ccam huikubali tu ikiwa host ni `localhost`, `127.0.0.1` au `[::1]`, port imetajwa, njia ni `/callback`, na `code` na `state` zote mbili zipo; `http://` unaweza kuiacha. Kisha ccam hutuma ombi kwa anwani hiyo kwenye seva, kama kivinjari kingefanya, kwa muda wa kusubiri wa sekunde 10 na bila kufuata redirects. Ombi hufika kwenye seva ya callback ya `claude auth login` inayosubiri (mstari wa vistari kwenye mchoro). Claude Code hupokea msimbo na kuhifadhi taarifa za kuingia, kwenye Linux katika `.credentials.json` ndani ya folda ya akaunti. Mstari uliobandikwa hauwezi kamwe kuifanya ccam iwasiliane na host nyingine.

Kabla kuingia hakujaanza, ccam huchapisha:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Ikifaulu, huchapisha `→ Passed the sign-in to Claude Code on this machine.`

Kuingia kunaposubiri ingizo kwenye terminal, ccam huzima mwangwi (echo) na hali ya mstari (line mode) ya terminal, na huonyesha `*` kwa kila herufi unayoandika, ili msimbo au anwani ya callback unayobandika isionekane kwenye skrini. ccam yenyewe hushughulikia uhariri wa mstari: `Enter` hutuma mstari, `Backspace` hufuta herufi moja, na `Ctrl+D` kwenye mstari mtupu humaliza ingizo. Terminal hurudishwa katika hali yake kuingia kunapoisha, na pia kwa `Ctrl+C`, `SIGTERM` au `SIGHUP`, ambazo bado humaliza ccam. Ikiwa hakuna terminal kwenye standard input na standard error, mistari hunakiliwa kama inavyokuja.

### Kusajili folda uliyo nayo tayari

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` husajili folda pale ilipo, kama `dir` katika `config.toml`, badala ya kuunda mpya. Haiihamishi wala haiinakili kamwe: refresh token iliyonakiliwa ingefanya nakala hizo zitoane nje ya akaunti.

Bila hoja ya folda, hutafuta folda za `~/.claude` na `~/.claude-*` ambazo bado hazijasajiliwa na huuliza kuhusu kila moja; `-y` au `--yes` husajili kila folda inayopatikana bila kuuliza. Jina hutokana na folda (`~/.claude` huwa `main`, `~/.claude-work` huwa `work`, `~/.claude-2` huwa `acct2`). Ikiwa ccam haiwezi kupata jina kutoka kwenye folda, au jina hilo tayari limechukuliwa, huorodhesha folda hiyo pamoja na amri ya `--name` unayopaswa kuendesha. Folda iliyopatikana ikishindwa kusajiliwa, huripotiwa kama `Skipped <path>: <reason>`, na nyingine husajiliwa.

`ccam import ~/.claude-ops --name ops` husajili folda hiyo moja kama `ops`; bila `--name`, jina hutokana na folda kama ilivyoelezwa hapo juu. `--name` hutumika pamoja na folda tu, hivyo `ccam import --name ops` hukataliwa kwa `--name needs a folder: ccam import <folder> --name ops`.

ccam huuliza maswali yake yote kwanza, kisha hupakia upya `config.toml` na kusajili folda, ili mabadiliko ambayo amri nyingine za ccam zilihifadhi wakati huo yasipotee. Mistari ya `✓` huja baada ya kuhifadhi.

Bila `CLAUDE_CONFIG_DIR`, Claude Code huweka `.claude.json` katika folda yako ya nyumbani, kando ya `~/.claude`. Hivyo ukisajili `~/.claude` isiyo na `.claude.json` yake yenyewe, ccam huunda kiungo `~/.claude/.claude.json` kinachoelekea `~/.claude.json`. Hapo `claude` ya kawaida na `ccam main` huona akaunti ile ile.

Ikiwa `~/.claude` ina `.claude.json` yake yenyewe kando ya `~/.claude.json`, ccam huziacha zote mbili na husema hivyo. `ccam main` ingetumia ile ya ndani na `claude` ya kawaida ile ya nje, na taarifa zao za kuingia na seva zao za MCP zingebaki tofauti. Ili ubaki na moja tu, weka kiungo mahali pa faili ya ndani ([doctor](/features/doctor) pia huripoti hali hii).

Folda ikiwa na taarifa za kuingia zile zile za akaunti iliyokwisha kusajiliwa (folda iliyonakiliwa), ccam husema hivyo: ile itakayozihuisha kwanza huitoa nyingine nje ya akaunti; kwa hiyo endesha `ccam login <name>` kabla ya kuitumia.

Akaunti zinazosajiliwa kwa njia hii hazimo katika kikundi chochote hadi uziongeze kwenye kimoja (`ccam group join <group> <name>`), na hakuna njia fupi inayoundwa.

### Kuorodhesha akaunti na kuweka chaguo-msingi

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (au `ccam ls`) huonyesha namba, jina, njia fupi, barua pepe, vikundi na lini akaunti ilitumika mwisho, huku `*` ikiwa mbele ya akaunti chaguo-msingi. Barua pepe ni ile ambayo folda imeingia nayo sasa (kutoka `.claude.json` yake); ikitofautiana na ile ccam iliyoirekodi, ile iliyorekodiwa huonyeshwa baada yake kama `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

Akaunti zikiwa za mashirika zaidi ya moja, `ccam list` huongeza safu ya `Organization` (mipango ya binafsi huonyesha `personal`).

`ccam list --json` huchapisha akaunti kwa JSON ili script ziweze kuzisoma. Kila akaunti ni kitu (object) chenye `slot`, `shortcut`, `name`, `email` (ya taarifa za kuingia za sasa, kama kwenye jedwali), `default`, `dir`, `last_used` (huachwa nje ikiwa akaunti haijawahi kuanzishwa), `groups`, `share`, `plan` na `org`. `share` huonyesha, kwa kila kipengele (`mcp`, `settings`, `memory`, `extensions`, `history`), kikundi kinachokitoa, au `"local"`.

`ccam use 2` hufanya akaunti namba 2 kuwa chaguo-msingi, yaani akaunti inayoanza usipotaja jina la akaunti na hakuna [folda](/features/folder) iliyowekewa akaunti. Hubadilisha `default` katika `config.toml` tu, na haipokei chaguo lolote.

### Kuingia tena na kutoka kwenye akaunti

```sh
ccam login work
ccam login --expired
```

`ccam login work` hukuwezesha kuingia tena kwenye akaunti iliyopo `work`, kwa njia ile ile ya `ccam add` ([Jinsi inavyofanya kazi](#how-it-works), hatua ya 5 na ya 6). Claude Code huichukulia barua pepe kama kidokezo tu kwa ukurasa wa kuingia, hivyo unaweza kujikuta umeingia kwenye akaunti ya Claude tofauti na ile ya awali. ccam hulinganisha taarifa mpya za kuingia na `[profile.login]` na hukujulisha (`ccam: this login is other@company.com, but work was dev@company.com before.`). Huzibakiza taarifa mpya za kuingia na hukuambia jinsi ya kurudi kwenye hali ya awali: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Kuingia kwenye akaunti nyingine ya Claude pia hufuta [rekodi ya kikomo](/features/usage#the-limit-record) ya akaunti, kwa kuwa vikomo vilivyomo vilikuwa vya akaunti ile nyingine. Akaunti nyingine ya ccam ikiwa imeingia kwenye akaunti ile ile ya Claude, ccam huonya kwamba akaunti hizo mbili hushiriki vikomo vya matumizi.

`ccam login --expired` huanzisha kuingia, moja baada ya nyingine, kwa kila akaunti ambayo haijawahi kuingia au ambayo taarifa zake za kuingia zimeisha muda: refresh token yake imeisha muda, au Claude Code ilizifuta baada ya seva kuzikataa. Kabla kivinjari cha kwanza hakijafunguka, hukagua kwamba `config.toml` inaweza kuhifadhiwa. `--expired` ndilo chaguo pekee la `ccam login`.

```sh
ccam logout side
```

`ccam logout side` huendesha `claude auth logout` ndani ya akaunti na hufuta barua pepe iliyohifadhiwa. Rekodi ya kuingia hubaki, ili kuingia kunakofuata kulinganishwe nayo. Claude Code hubatilisha taarifa za kuingia na hufuta kila kitu inachohifadhi kwa akaunti hiyo, pamoja na kuingia kwenye seva za MCP. Ndiyo maana ccam hukuonya na kukuuliza kwanza ikiwa:

- taarifa za kuingia zinajumuisha kuingia kwenye seva za MCP;
- akaunti inaendeshwa (vipindi vyake navyo hutolewa nje ya akaunti);
- folda ya akaunti nyingine ina taarifa zile zile za kuingia (folda iliyonakiliwa); kutoka kutazibatilisha pia.

Kwa mfano:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` au `--yes` hutoka kwenye akaunti bila kuuliza. Ili kuingia kama akaunti nyingine ya Claude, `ccam login <name>` peke yake inatosha, na haiondoi kuingia kwenye seva za MCP.

### Kubadilisha majina na kuondoa akaunti

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` huipa akaunti `side` jina `personal`. Folda yake, hali ambayo ccam huhifadhi chini ya jina lake na maelezo ya vipindi vyake huhamia jina jipya. Ikiwa ilikuwa akaunti chaguo-msingi, hubaki hivyo, na amri yake ya njia fupi hubaki na jina lake na huendelea kufanya kazi. Haipokei chaguo lolote.

`ccam remove personal` huuliza kwanza. Kisha, ikiwa ccam ndiyo iliyounda folda ya akaunti, hutoka kwenye akaunti hiyo, huhamisha folda kwenda folda ya taka katika `~/.local/share/ccam/trash/` na hufuta njia fupi ya akaunti. `-y` au `--yes` huondoa bila kuuliza. Akaunti iliyosajiliwa kwa `ccam import` hubaki na folda yake na taarifa zake za kuingia ([Usalama na hali maalum](#safety-and-edge-cases)).

Amri zote mbili hukataa wakati Claude Code inaendeshwa kama akaunti hiyo. [Kubadilisha jina na kuondoa](#rename-and-remove) huorodhesha kinachohamishwa, kwa mpangilio gani, na ni lini folda hubaki na jina lake la zamani.

### Ukamilishaji wa amri kwenye shell

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` huchapisha script ya ukamilishaji ya zsh inayokamilisha pia majina ya akaunti; mfano huu huihifadhi katika folda ya kwanza ya `fpath` ya zsh. `bash`, `fish` na `powershell` hufanya kazi vivyo hivyo, na shell nyingine yoyote hushindwa kwa `only bash, zsh, fish and powershell are supported`.

## Jinsi inavyofanya kazi

Kuongeza akaunti huunda folda yake, huiunga na vikundi vyake, huhifadhi usanidi, huingia na kuunda njia fupi, kwa mpangilio huo. Unapoendesha `ccam add work --shortcut ccwork`, ccam hupitia hatua hizi:

<!-- motion:accounts-add -->

1. ccam hukagua jina na njia fupi kabla ya kuunda chochote.
2. ccam huunda `~/.local/share/ccam/profiles/work/` yenye ruhusa `0700` na huipa akaunti namba ndogo kabisa iliyo wazi; kwa njia hii namba ya akaunti iliyoondolewa hutumika tena. Akaunti ya kwanza huwa chaguo-msingi.
3. Akaunti hujiunga na vikundi vyake (`default`, isipokuwa `--group` au `--no-group` iseme vinginevyo; akaunti ya kwanza huunda `default`), na ccam huunganisha folda mpya iliyo tupu na vikundi hivyo kwa viungo, kwa mfano `settings.json` kwenda `groups/default/settings.json`. Hatua hii ikishindwa, folda mpya huondolewa, kwa sababu folda iliyobaki ingezuia kila jaribio jipya kwa `folder already exists`.
4. Akaunti huhifadhiwa katika `~/.config/ccam/config.toml` kupitia faili ya muda, `fsync` na `rename`, ili hitilafu ya ghafla isiache kamwe usanidi ulioandikwa nusu.
5. ccam huanzisha `claude auth login` huku `CLAUDE_CONFIG_DIR` ikiwa ni folda ya akaunti, pamoja na `--email` yenye barua pepe ya mwisho ya akaunti, ili ukurasa wa kuingia ujazwe tayari. Kuingia kukishindwa, akaunti hubaki; ccam huchapisha hitilafu na kukuambia uendeshe `ccam login work` baadaye.
6. ccam husoma `oauthAccount` kutoka `profiles/work/.claude.json`: barua pepe, ID za akaunti na za shirika, jina la shirika na mpango (`claude_max`, `claude_team` …). Faili hiyo inaweza kuwa na ukubwa wa megabaiti kadhaa, hivyo ccam hutafuta ufunguo huo mmoja tu badala ya kuchanganua faili nzima. Taarifa hizi ccam huzihifadhi katika `[profile.login]` ndani ya `config.toml`.
7. ccam huunda kiungo `~/.local/bin/ccwork` kinachoelekea binary ya ccam, inayotafuta `argv[0]` katika `config.toml` inapoanza, na hurekodi kiungo hicho katika `~/.local/state/ccam/shortcuts.json`. Kiungo kisipoweza kuundwa, akaunti bado huongezwa, ccam hueleza sababu (`Could not create shortcuts: …`) na muhtasari huonyesha `shortcut: ccwork (not created; see above)`.

Kuingia kunaweza kuchukua dakika kadhaa, na wakati huo mchakato mwingine wa ccam unaweza kuhifadhi usanidi. Ndiyo maana amri zinazosubiri hupakia upya `config.toml`, hufanya badiliko lao moja (hapa, barua pepe) kisha huhifadhi. Kwa sababu hiyo hiyo, `ccam remove` hupakia upya baada ya swali lake.

### Kubadilisha jina na kuondoa

`ccam rename` na `ccam remove` hushughulikia folda ya akaunti, pamoja na vitu ambavyo ccam huhifadhi mahali pengine chini ya jina la akaunti. Vitu hivyo ni:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- cache za matumizi, `~/.local/state/ccam/usage/<name>.json` na `<name>.statusline.json`;
- rekodi ya kikomo, `<name>.limit.json`;
- maelezo ya vipindi katika `~/.local/state/ccam/handoff/<name>/`.

`ccam remove work` huvishughulikia kwa mpangilio huu:

<!-- motion:accounts-remove -->

1. `ccam remove` kwanza hukataa ikiwa akaunti inaendeshwa, kisha huuliza, na hukagua tena baada ya jibu lako (ili kugundua kipindi kilichoanzishwa swali likiwa bado wazi).
2. Kabla ya kubadilisha chochote, hukagua kwamba `config.toml` inaweza kuhifadhiwa.
3. Ikiwa akaunti inashiriki viendelezi, ccam huandika upya `installed_plugins.json` na `known_marketplaces.json` za kikundi, kwa sababu Claude Code huhifadhi njia kamili za plugins, na njia hizo zinaweza kupita kwenye folda ya akaunti hii.
4. Kisha ccam hutoka kwenye akaunti inayosimamiwa (ile ambayo ccam iliunda folda yake, tofauti na ile iliyosajiliwa kwa `ccam import`): `claude auth logout` huendeshwa katika folda yake, ili taarifa za kuingia ambazo bado ni halali zisibaki kwenye folda ya taka (au, kwenye macOS, katika kipengele cha Keychain chenye jina la folda, ambacho akaunti ya baadaye yenye jina hilo ingekirithi). Hatua hii hurukwa kwa akaunti ya ufunguo wa API, na pia folda ya akaunti nyingine inapokuwa na taarifa zile zile za kuingia, kwa kuwa kutoka kungezibatilisha nazo. Kutoka kukishindwa, ccam huripoti, na uondoaji huendelea.
5. ccam huhamisha folda kwenda `~/.local/share/ccam/trash/<name>-<time>/`, huondoa akaunti kwenye `config.toml`, hufuta njia zilizoorodheshwa hapo juu ili akaunti ya baadaye yenye jina lile lile isizirithi, na huondoa kiungo cha njia fupi: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Ikiwa mwishowe `config.toml` haiwezi kuhifadhiwa, folda hurudishwa kutoka kwenye folda ya taka. Ili kurejesha akaunti iliyoondolewa, rudisha folda yake kutoka kwenye folda ya taka kisha uingie tena.

`ccam rename` hubadilisha jina la folda na huandika upya njia za plugins katika `plugins/` yake, ili zielekee folda mpya badala ya ile ya zamani. Huhamishia njia zilizoorodheshwa hapo juu kwenye jina jipya, na ikiwa akaunti ilikuwa chaguo-msingi, hubaki hivyo. Pia husasisha maelezo ya vipindi, ili `ccam next --continue` iendelee kuyapata. Amri ya njia fupi hubaki na jina lake. Ikishindwa kuandika upya njia za plugins, au `config.toml` isipoweza kuhifadhiwa, folda hurudishiwa jina lake la zamani.

Kwenye macOS, na kwenye Windows Claude Code inapohifadhi taarifa za kuingia katika Credential Manager, folda yenyewe hubaki na jina lake la zamani. Sababu ni kwamba taarifa za kuingia na kuingia kwenye seva za MCP huhifadhiwa chini ya njia ya folda, na folda iliyohamishwa ingetolewa nje ya akaunti. Hapo usanidi hurekodi folda kama `folder` kando ya jina jipya, na ccam husema `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Usalama na hali maalum

- `ccam rename` na `ccam remove` hukataa wakati akaunti inaendeshwa, kwa ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, kwa sababu kipindi kinaendelea kuandika ndani ya folda. Ukaguzi huu huiona Claude Code bila kujali ilivyoanzishwa: kupitia ccam, `claude` ya kawaida, IDE, vipindi vya chinichini na daemon yake.
- `ccam rename`, `ccam remove` na `ccam logout` hukataa wakati mchakato mwingine wa ccam unahuisha au unabadilisha taarifa za kuingia za akaunti hiyo: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Badiliko la vikundi likiwa linaendelea katika mchakato mwingine wa ccam, `ccam rename` na `ccam remove` hukataa kwa `another ccam process is changing the groups right now; try again when it is done`; badiliko likiwa limesimama nusu njia, hukataa kwa ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- Kwa akaunti iliyosajiliwa pale ilipo, `ccam remove` huacha folda na taarifa zake za kuingia zilivyo, ili `claude` ya kawaida iendelee kuzitumia. Ikiwa akaunti iko katika vikundi, kwanza huviacha kama `ccam group leave` inavyofanya: kila kipengele kinachoshirikiwa huwa nakala ya kile cha kikundi ndani ya folda, na seva za MCP za kikundi huingia katika `.claude.json` yake. Kisha usajili wake huondolewa: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Nakala rudufu za `.claude.json` yake ambazo ccam iliziunda huhamia `<folder>/.ccam-backup/mcp-<time>`; zisipoweza kuhamishwa, hubaki katika `~/.local/state/ccam/mcp/<name>/backups`, na ujumbe husema hivyo. `~/.claude` yako haihamishiwi kwenye folda ya taka.
- Akaunti mbili haziwezi kuwa na folda moja: `config.toml` inayotaja folda ile ile mara mbili hushindwa kupakiwa.
- `ccam add` hukataa jina ambalo folda yake tayari ipo katika `profiles/`, na hukuelekeza kwa `ccam import`. Kwenye macOS pia husimama ikiwa Keychain bado ina taarifa za kuingia, au za kuingia kwenye seva za MCP, chini ya njia ya folda mpya, zilizoachwa na toleo la zamani la ccam, na hutaja amri ya `security delete-generic-password` inayoziondoa. `config.toml` isipoweza kuhifadhiwa, folda mpya huondolewa tena.
- `ccam import` hukataa folda iliyokwisha kusajiliwa, njia isiyo folda, na jina lililokwisha kuchukuliwa. ccam pia huonya folda inapokuwa nakala ya `~/.claude` (taarifa zile zile za kuingia), hata kama `~/.claude` yenyewe haijasajiliwa.
- `ccam logout` huuliza kwanza akaunti inapoendeshwa; `ccam login` haikagui hilo.
- ccam isipoweza kuifikishia Claude Code taarifa za kuingia, kwa mfano baada ya kuingia kumalizika, huchapisha `ccam: could not pass the sign-in to Claude Code:` pamoja na sababu. Hitilafu ya HTTP kwa kawaida humaanisha msimbo umeisha muda; anza kuingia upya.

## Zinazohusiana

- [Usanidi wa kwanza](/docs/quick-start)
- [Kubadili akaunti](/features/launch)
- [Amri za njia fupi](/features/shortcuts)
- [Kushiriki kati ya akaunti](/features/share)
- [Akaunti za ufunguo wa API](/features/api)
