---
title: "Kutumia herdr na Herdr app na ccam"
description: "Tumia ccam kwenye herdr au Herdr app: ona akaunti ya kila kidirisha au terminal, rudisha mazungumzo baada ya kuanza upya, na ukabidhi kazi kwa akaunti nyingine."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) na Herdr app zote huweka vipindi kadhaa vya Claude Code kwenye skrini moja. ccam hufanya kazi na zote mbili, hivyo kila kipindi huhifadhi akaunti yake. Unapata mambo matatu:

- Unaweza kujua kila kipindi kinaendeshwa kama akaunti gani.
- Baada ya kuanza upya, kipindi hurudi kama akaunti ile ile, kwenye mazungumzo yale yale.
- Kipindi kinaweza kukabidhi kazi kwa akaunti zako nyingine, kwenye dirisha ambamo unamtazama agent akifanya kazi.

Bila ccam, hakuna lolote kati ya haya linalotokea:

- Kila kipindi ni `claude` tu, kwa hiyo huwezi kutofautisha akaunti.
- Baada ya kuanza upya, herdr hufungua kipindi kwa `claude --resume` ya kawaida. Hiyo hutumia `~/.claude`, si folda ya akaunti, kwa hiyo mazungumzo hayapatikani au hufunguka chini ya akaunti isiyo sahihi.
- Baada ya kuanza upya, Herdr app hurudisha terminal kama shell tupu.
- Kazi iliyokabidhiwa kwa akaunti nyingine huendeshwa bila wewe kuiona.

## Unatumia ipi?

Ni programu mbili tofauti.

| | herdr | Herdr app |
| --- | --- | --- |
| Ni nini | Multiplexer ya terminal kwa ajili ya agents wanaoandika msimbo. Amri yake ni `herdr`. | Programu ya desktop. Injini yake ni herdr-core. Amri zake ni `herdr-app` na `hc`. |
| Claude Code huendeshwa katika | Kidirisha (pane) | Terminal (kichupo) |
| Uko ndani yake wakati | `echo $HERDR_ENV` inachapisha `1` | `echo $HC_TERMINAL_ID` inachapisha anwani kama `t1w` |

herdr ikiendeshwa ndani ya terminal ya Herdr app, ccam huichukulia kama herdr. Ukurasa huu hutoa hatua zinazofanana mara moja, na huweka alama kwenye zile zinazotofautiana.

Mifano hutumia akaunti mbili, `c2` na `c3`. Tumia majina ya akaunti zako mwenyewe. `ccam list` huyaonyesha.

## Kusanidi

Fanya hivi mara moja kwenye kila kompyuta ambapo herdr au Herdr app inaendeshwa, kwa mpangilio ulio hapa chini. Kipindi kisicho kwenye herdr wala Herdr app hakiathiriwi, na hakuna mpangilio wa kuwasha.

### Kagua matoleo

Endesha haya kwenye shell:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 au toleo jipya zaidi.** 0.20.0 inatosha kwa herdr. Herdr app inahitaji 0.21.0. Endesha `ccam update` ili upate ccam ya hivi karibuni.
- **herdr 0.9.2 au toleo jipya zaidi.** herdr ya zamani hupuuza amri ya kurejesha. `herdr status` huonyesha matoleo mawili, la mteja na la seva inayoendeshwa chini ya `server:`. La seva ndilo linalohesabiwa. Baada ya `herdr update` yanaweza kutofautiana hadi seva ianze upya.
- **Herdr app.** Mwongozo huu umejaribiwa na Herdr app 0.1.21 na injini yake, herdr-core 0.1.23. `hc --version` huchapisha toleo la herdr-core.

Unahitaji mstari wa ile unayoitumia tu.

### Hakikisha vidirisha vinaipata ccam

Hook za plugin huendesha `ccam hook herdr`, na urejeshaji huendesha `ccam run …` kwenye shell mpya ndani ya kidirisha. Zote mbili zinahitaji `ccam` iwe kwenye `PATH` ya shell ambayo herdr au Herdr app huianzisha. Fungua kidirisha au terminal mpya na uendeshe:

```sh
command -v ccam
```

Inapaswa kuchapisha njia, kama `/home/you/.local/bin/ccam`. Isipochapisha kitu, ongeza folda ambamo ccam ipo kwenye `PATH` katika faili ya kuanzia ya shell yako, kama `~/.zshrc` au `~/.bashrc`. Script ya usakinishaji huweka ccam katika `~/.local/bin`, na `go install` katika `~/go/bin`. Kisha fungua kidirisha kipya: kile kilichokuwa wazi tayari hubaki na `PATH` yake ya zamani.

Kwenye Herdr app, `herdr-core` au `hc` lazima pia ziwe kwenye `PATH` hiyo (`command -v hc`). herdr haihitaji kingine, kwa sababu huiambia kila kidirisha mahali ilipo `herdr` yake.

### Sakinisha plugins

Anzisha kipindi kwa ccam, kwa mfano `ccam c2`, na usakinishe plugins ndani ya Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` huweka jina la akaunti kwenye upau wa kando wa herdr au kwenye lebo ya terminal, na hutuma amri ya kurejesha. Huendesha `ccam hook herdr` kipindi kinapoanza na zamu inapoisha.
- `ccam` ni ya kukabidhi kazi kwa akaunti zako nyingine kwenye dirisha lao wenyewe ([hapa chini](#hand-work-to-your-other-accounts)). Skill yake humwambia Claude Code lini na jinsi ya kufanya hivyo. Iache ukitaka jina na urejeshaji tu.

Zisakinishe mara moja. Akaunti zinazoshiriki viendelezi kupitia kikundi, kama kikundi cha `default` kinavyofanya, zote huzipakia ([Plugin ya Claude Code](/docs/install#claude-code-plugin)). Ili kuona akaunti zipi huzipakia, endesha `ccam ext` kwenye shell:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Jina la kikundi kama `default` linamaanisha akaunti hupakia plugin kutoka kwenye kikundi hicho, na `account` kutoka kwenye folda yake yenyewe. `-` inamaanisha akaunti haipakii: anzisha akaunti hiyo (`ccam c4`) na usakinishe plugins huko pia. `(off)` inamaanisha plugin imesakinishwa lakini imezimwa. Iwashe kwenye `/plugin` ndani ya kipindi cha akaunti hiyo.

Kipindi kilichokuwa kinaendeshwa ulipoanza kusakinisha plugins huenda kisizipakie hadi kianze tena.

### Acha muunganisho wa Claude Code wa herdr

herdr ina muunganisho wake wa Claude Code (`herdr integration install claude`). Usiutumie pamoja na ccam. Pia hufungua tena vidirisha, kwa hiyo vyote viwili vingejaribu. Amri ya ccam huja kwanza. Lakini kidirisha ambacho ccam haijakiripoti bado, kwa mfano kinachosubiri zamu yake ya kwanza iishe, hurudi kwenye `claude --resume` ya herdr yenyewe. Hiyo hufungua chini ya `~/.claude`, pengine kama akaunti isiyo sahihi.

Muunganisho huo ni hook ya `SessionStart` inayoendesha `herdr-agent-state.sh`. herdr huiandika kwenye folda ya Claude Code ya shell uliyoisakinishia. Kutoka kwenye shell ya kawaida hiyo ni `~/.claude`, ambayo `claude` ya kawaida pekee huisoma, kwa hiyo huko haidhuru vipindi vya ccam. Kutoka kwenye shell ndani ya kipindi cha ccam, kama zana ya Bash ya Claude Code yenyewe, ni folda ya akaunti hiyo. `ccam migrate` pia hunakili hook hiyo pamoja na `~/.claude/settings.json`. Ili kuipata kwenye akaunti zako:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Kila faili inayochapishwa hupakia muunganisho huo. Ifungue na ufute kipengee cha `SessionStart` ambacho amri yake huendesha `herdr-agent-state.sh`. Faili ikishirikiwa kupitia kikundi, njia ni kiungo kuelekea `~/.local/share/ccam/groups/`, na badiliko hutumika kwa kila akaunti ya kikundi hicho. Mfano huo unashughulikia akaunti ambazo ccam iliziunda. Akaunti uliyoisajili kwa `ccam import` hubaki na folda yake ya awali, ambayo `ccam list --json` huonyesha.

### Anzisha kila kipindi kwa ccam

Fungua kidirisha au terminal na uanzishe Claude Code kwa ccam, kama kawaida. Kwenye herdr, kwa vitufe vya chaguo-msingi, `ctrl+b` kisha `v` au `-` hugawanya kidirisha, na `ctrl+b` kisha `c` hufungua kichupo.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` huanzisha akaunti ya `c2`. `ccam "$(ccam pick)"` huanzisha akaunti yenye nafasi kubwa zaidi, hivyo vidirisha vinavyofunguliwa kimoja baada ya kingine husambaa kwenye akaunti zako ([Kuchagua akaunti kwa ajili ya script](/features/pick)).

Kipindi ambacho ccam imekianzisha pekee ndicho chenye akaunti. `claude` ya kawaida si ya ccam, na ccam haifanyi lolote kwa ajili yake. Hiyo inajumuisha kichupo cha Claude kwenye menyu ya + ya Herdr app, kinachoanzisha `claude` ya kawaida. Kwenye Herdr app, endesha `ccam c2` kwenye terminal, au fungua kichupo kinachoianzisha kwa ajili yako:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Hii hufungua kichupo kiitwacho `c2`, katika folda ya sasa, kinachoendesha `ccam c2`. Ukimwomba Claude Code akufungulie Claude Code nyingine, skill ya plugin ya ccam hufanya vivyo hivyo, hivyo kipindi kipya kina akaunti.

Kwenye herdr, usianzishe Claude Code kwa `herdr agent start --kind claude`. Huandika `claude` ya kawaida kwenye kidirisha, kwa hiyo kipindi hicho hakina akaunti, na ccam haikiwekei jina la upau wa kando wala amri ya kurejesha.

### Hakikisha inafanya kazi

Anzisha `ccam c2` kwenye kidirisha au terminal, tuma prompt moja, na usubiri jibu.

- **Kwenye herdr,** jina la kidirisha kwenye upau wa kando hubadilika kutoka `claude` kuwa `claude · c2`.
- **Kwenye Herdr app,** endesha `hc get $HC_TERMINAL_ID` kwenye terminal hiyo. Andika `!` kwanza ili kuiendesha kutoka kwenye kisanduku cha prompt cha Claude Code. Matokeo yanapaswa kuwa na `"ccam.account":"c2"` chini ya `labels`. Yanapaswa pia kuwa na `"keep":true`, ambayo terminal huihitaji ili irudi baada ya kuanza upya ([hapa chini](#get-the-conversation-back-after-a-restart)).

Ili kujaribu urejeshaji kwenye herdr, simamisha seva yake kwa `herdr server stop` na uendeshe `herdr` tena. Hii humaliza kila programu kwenye kila kidirisha cha herdr, kwa hiyo ifanye wakati hakuna kingine kinachoendeshwa huko. Kidirisha kinapaswa kufunguka kama `ccam run c2 --resume …` kwenye mazungumzo yale yale. Kujitenga kwa `ctrl+b` kisha `q` hakusimamishi chochote, kwa hiyo hakuhitaji urejeshaji. herdr hufungua tena vidirisha vya agent isipokuwa `~/.config/herdr/config.toml` ikiizima:

```toml
[session]
resume_agents_on_restore = false
```

Ondoa mstari huo ukiwa nao. Herdr app hurejesha injini yake inapoanza upya tena au kompyuta inapowashwa upya.

Kitu kikikosekana, tazama [Matatizo na suluhisho](#problems-and-fixes).

## Kuona akaunti ambayo kipindi kinatumia

**Kwenye herdr,** jina la kidirisha kwenye upau wa kando hubadilika kutoka `claude` kuwa `claude · c2` ndani ya sekunde chache. Ni maandishi yale yale ambayo ccam huweka kwenye kichwa cha terminal. herdr huondoa jina Claude Code inapotoka.

**Kwenye Herdr app,** terminal hupata lebo (label), `ccam.account=c2`. Endesha hii kwenye terminal ili kuiona:

```sh
hc get $HC_TERMINAL_ID
```

Upau wa kando wa programu bado huonyesha jina la kichupo au kichwa cha Claude Code kwa kipindi chako mwenyewe, kwa sababu Herdr app haina mahali pa programu kuweka jina la akaunti hapo. Akaunti huonekana kwenye safu za usaidizi za agents ([hapa chini](#hand-work-to-your-other-accounts)). Kipindi kikiendelea kama akaunti nyingine, kwa mfano kikomo cha matumizi kikifikiwa, lebo hubadilika pamoja nacho.

## Kurudisha mazungumzo baada ya kuanza upya

Zamu ikiisha, ccam huiambia herdr au Herdr app jinsi ya kufungua kipindi tena. Inapoanza upya, huendesha amri hii katika folda ya kipindi:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Mazungumzo hufunguka kama `c2`, na unarudi ulipokuwa.

- **Kwenye herdr,** hili hutokea herdr inapoanza upya. Kila kidirisha ambacho ccam ilikiripoti hufunguka tena kwa amri yake.
- **Kwenye Herdr app,** hili hutokea injini ya programu inapoanza upya au kompyuta inapowashwa upya, na kwa terminal iliyohifadhiwa (kept) tu. Terminal iliyohifadhiwa ambayo ccam haikuiripoti hufunguka tena kama shell tupu kwenye folda yake. Terminal isiyohifadhiwa haitarejeshwa.

Terminal unazozifungua kwenye dirisha la programu huhifadhiwa. Ile iliyofunguliwa kwa njia nyingine, kwa mfano kutoka kwa programu ya simu, huenda isihifadhiwe. `hc get $HC_TERMINAL_ID` huonyesha kama terminal imehifadhiwa, na hii huiwasha:

```sh
hc keep $HC_TERMINAL_ID
```

### Kinachorejeshwa wakati wa kurejesha

Kipindi hurudi kama kilivyokuwa:

- **Hali ya ruhusa na kiwango cha juhudi (effort).** Hali ambayo kipindi kilikuwa nayo zamu ilipoisha, ikiwemo ile uliyobadilisha kwa Shift+Tab, na kiwango chake cha juhudi. ccam huandika `default` pia, ili mpangilio wa `permissions.defaultMode` wa akaunti usikipe kipindi kilichorejeshwa hali nyingine.
- **Chaguo za kuanza ambazo `--resume` haizirejeshi.** Chaguo ulizotoa ulipoanzisha kipindi, kama `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` na chaguo za zana na za system prompt. Prompt, `--worktree` na chaguo zinazochagua mazungumzo huachwa. Seva za MCP zinazoshirikiwa hazihitaji chaguo katika amri, kwa sababu `ccam run` huziongeza tena.
- **`--no-auto-switch`.** Kipindi ulichokianzisha kwa chaguo hili hubaki [kwenye akaunti yake](/features/auto-switch#keep-one-session-on-its-account) hata baada ya kurejesha.
- **Hali ya bypass tu kama kipindi kingeweza kuingia katika hali hiyo.** Hurejea ikiwa kipindi kilianza katika hali ya `bypassPermissions` (`--dangerously-skip-permissions` au `--permission-mode bypassPermissions`) au kwa `--allow-dangerously-skip-permissions`. Kipindi kilichoanza bila chaguo hizo hurejeshwa bila bypass, faili ya mazungumzo ikisema chochote. ccam husoma hili kutoka kwenye chaguo za kuanza za mchakato wa Claude Code wenyewe, si kutoka kwenye pembejeo ya hook, vigezo vyake vya mazingira wala faili ya mazungumzo, ambavyo amri inayoendeshwa kwenye kipindi inaweza kughushi au kuhariri.
- **Windows hurejesha kidogo.** ccam haiwezi kusoma chaguo za kuanza za mchakato mwingine huko, kwa hiyo amri hubeba hali ya ruhusa na effort lakini hakuna chaguo za kuanza, na kamwe bypass. Herdr app kwenye Windows hupata lebo bila kurejesha.

ccam huunda amri kwa njia ile ile inayotumia kwa ajili ya kuhamia akaunti nyingine (`relay`, `auto_switch`), kwa hiyo urejeshaji na uhamisho hushughulikia chaguo zile zile kwa njia ile ile. Chaguo likivunja mipaka ya amri ya kurejesha (`'` katika system prompt kwenye herdr, au zaidi ya hoja 64 kwenye yoyote kati ya hizo mbili), amri hubakiza hali ya ruhusa, effort na `--no-auto-switch` tu.

## Kukabidhi kazi kwa akaunti zako nyingine

Kutoka kwenye kipindi cha Claude Code kwenye herdr au Herdr app, `ccam agent --pane "<task>"` huendesha kazi kama Claude Code shirikishi kwenye dirisha lake lenyewe, kama mojawapo ya akaunti zako. Akaunti ya kipindi chenyewe inaweza kuwa ndiyo. Unamtazama agent akifanya kazi, unajibu maombi yake ya ruhusa, na jibu lake hurudi kwenye kipindi chako.

Si mara nyingi utaandika amri hii mwenyewe. Plugin ya `ccam` ikiwa imesakinishwa, mwambie Claude Code kwa maneno ya kawaida, kwa mfano "kagua badiliko hili kwenye mojawapo ya akaunti zangu nyingine, na uniruhusu nitazame". Skill ya plugin humfanya Claude Code aanzishe agent kwa `--pane`, kwenye herdr na kwenye Herdr app. `/ccam:agent-driven-development` hufanya hivyo kwa kila kazi ya mpango. Plugin ya `ccam-herdr` haihitajiki kwa hili.

**Kwenye herdr,** agent hufunguka kwenye kidirisha kipya kando ya chako, bila kuchukua focus. Upau wa kando humwita `claude · c3 · agent`. herdr huonyesha arifa anapokusubiri. Kidirisha hubaki wazi agent anapomaliza, na kazi ya nyongeza inaweza kukitumia tena.

**Kwenye Herdr app,** agent hufunguka kwenye terminal msaidizi chini ya kipindi chako. Upau wa kando humwonyesha kama safu iliyopewa jina la akaunti, `c3`. Ikiwa terminal yenye jina hilo tayari iko wazi, safu ni `c3-2`.

- Bofya safu ili kuona agent anachofanya na kujibu maombi yake ya ruhusa.
- Anapokusubiri, programu huweka alama kwenye kichupo chake na space yake kuwa vinakuhitaji.
- Akishajibu, ccam humaliza kazi yake na kuondoa terminal, kwa hiyo safu hupotea. Kipindi chako hupata jibu.
- Kikomo cha matumizi kikifikiwa, agent huendelea kama akaunti nyingine kwenye terminal mpya, na ccam huondoa ile ya zamani.
- Uendeshaji ukishindwa au ukiusimamisha, terminal hubaki ili uisome kwa `hc read <terminal>`.
- Kazi ya nyongeza kwa `--resume` hufungua terminal mpya.

Kipindi chako huona mistari hii kwenye Herdr app:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Mstari wa pili huonekana agent anaposimama kwa ombi la ruhusa. Kwenye herdr, mistari hii miwili hutaja kidirisha badala ya terminal: `ccam: agent runs as c3 in herdr pane w1:p4; session …` na `ccam: the agent in pane w1:p4 is waiting for you`.

Ukimwomba Claude Code aanzishe Claude Code nyingine, huianzisha kupitia ccam na si kwa `hc run … claude`, hivyo agent hupata akaunti na vikomo vya ccam. Kwenye Herdr app, ccam hugusa terminal ilizozifungua yenyewe tu. Kamwe haisimamishi wala kuanzisha upya injini ya programu. [Katika herdr](/features/agent#in-herdr) inaeleza jinsi `--pane` inavyofanya kazi kwa ukamilifu.

## Vikwazo

- **Kabla ya zamu ya kwanza kuisha.** Claude Code huandika faili ya mazungumzo baada ya prompt yako ya kwanza, na mazungumzo yasiyokuwepo hayawezi kuendelezwa. Kuanza upya kabla ya hapo hakurejeshi kipindi. Lebo ya akaunti au jina la upau wa kando tayari lipo.
- **Mara tu baada ya `/clear`.** Kipindi kipya hakina faili ya mazungumzo bado, kwa hiyo amri ya awali ya kurejesha hubaki hadi zamu inayofuata iishe. Kuanza upya katikati hufungua mazungumzo ya kabla ya `/clear`.
- **Vipindi vya `claude -w`.** Claude Code huhifadhi mazungumzo chini ya worktree, na amri ya kurejesha huendeshwa katika folda ya kipindi, kwa hiyo `--resume` huenda isiyapate. Chaguo la `--worktree` halibebwi.
- **Kidirisha ambamo Claude Code ilitoka awali (herdr).** herdr inaweza kuacha jina lililotumwa kipindi kipya kinapoanza katika kidirisha kama hicho. Jina huonekana baada ya zamu ya kwanza kuisha.
- **Kipindi kilichofunguliwa kwa `--resume` au `--continue` (herdr).** ccam hutuma amri mwanzoni, lakini herdr inaweza kuwa haijaitambua Claude Code bado na ikaikataa. ccam huituma tena mwishoni mwa zamu ya kwanza. Kuanza upya kabla ya hapo hakurejeshi kidirisha.
- **herdr ya zamani.** Kabla ya 0.9.2, herdr hupuuza amri ya kurejesha.
- **Terminal iliyotengenezwa kabla Herdr app haijazipa terminal tokeni.** Terminal kama hiyo hupata lebo, lakini ccam haiwezi kusaini rekodi ya kurejesha kwa ajili yake. Fungua terminal mpya.
- **Mtumaji mwingine wa rekodi za kurejesha (Herdr app).** Claude Code au programu nyingine ikianza kutuma rekodi yake ya kurejesha kwa kipindi kile kile, ya hivi karibuni zaidi hushinda. ccam hutuma moja baada ya kila zamu, kwa hiyo kwa kawaida ya ccam ndiyo hubaki.

Haya yanafuata nyaraka na msimbo chanzo wa herdr 0.9.5 na herdr-core 0.1.23. Kila moja inaweza kubadilisha jinsi inavyopokea ripoti.

## Matatizo na suluhisho

### Hitilafu ya hook inaonekana kila kipindi kinapoanza na kila zamu inapoisha

Plugin ni mpya kuliko ccam yako, ambayo bado haijui `ccam hook herdr` (`ccam hook --help` huonyesha hooks ambazo ccam yako inazo). Endesha `ccam update`.

### Upau wa kando bado unaonyesha `claude` (herdr)

Hakikisha kwamba `echo $HERDR_ENV` inachapisha `1` kwenye kidirisha, kwamba ulianzisha kipindi kwa `ccam <name>` (`claude` ya kawaida si ya ccam), na kwamba akaunti inapakia plugin: `ccam ext` huiorodhesha. Kwenye kidirisha ambacho Claude Code ilitoka awali, jina huonekana zamu ya kwanza inapoisha ([Vikwazo](#limits)).

### Terminal haina lebo ya `ccam.account` (Herdr app)

Hakikisha kwamba `echo $HC_TERMINAL_ID` inachapisha anwani, kwamba ulianzisha kipindi kwa `ccam <name>` na si kutoka kichupo cha Claude cha menyu ya +, na kwamba akaunti inapakia plugin (`ccam ext`). Lebo inahitaji `herdr-core` au `hc` kwenye `PATH` ambayo Claude Code huiona. Shell uliyoifikia kwa ssh kutoka terminal ya programu ina `HC_TERMINAL_ID` lakini huenda isiwe na hizo mbili, na hapo ccam haifanyi lolote.

### Baada ya kuanza upya, kidirisha kilifunguka kama akaunti isiyo sahihi, au hakikufunguka kabisa (herdr)

Mazungumzo hayakuwa na zamu iliyoisha bado, au herdr ni ya zamani kuliko 0.9.2, au `resume_agents_on_restore = false` iko kwenye usanidi wa herdr ([hapo juu](#check-that-it-works)), au muunganisho wa Claude Code wa herdr wenyewe ulifungua kidirisha ambacho ccam haikuwa imekiripoti ([hapo juu](#leave-out-herdr-s-claude-code-integration)). Ili kuendelea kwa mkono, endesha `ccam c2 --resume` katika folda ya kidirisha.

### Baada ya kuanza upya terminal ni shell tupu, au imetoweka (Herdr app)

Shell tupu inamaanisha mazungumzo hayakuwa na zamu iliyoisha bado, au terminal ilitengenezwa kabla programu haijazipa terminal tokeni, au kipindi hakikuanzishwa na ccam. Terminal iliyotoweka haikuhifadhiwa: endesha `hc keep $HC_TERMINAL_ID` wakati ujao ([hapo juu](#get-the-conversation-back-after-a-restart)). Ili kuendelea kwa mkono, endesha `ccam c2 --resume` katika folda.

### Kipindi kilichorejeshwa hakina chaguo moja

Amri hubeba chaguo ambazo mchakato wa Claude Code ulianzishwa nazo. Chaguo ulilolitoa baadaye, kwa mfano kwa `/add-dir`, si miongoni mwao. Amri inayovunja mipaka ya amri ya kurejesha (tazama [Kinachorejeshwa wakati wa kurejesha](#what-a-restore-brings-back)) hubakiza hali ya ruhusa na effort tu.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` hutoka kwa msimbo 2 na ujumbe huu isipoendeshwa kutoka kwenye kipindi cha Claude Code ndani ya herdr au Herdr app. Anzisha kipindi kwenye kidirisha au terminal. Kwenye Herdr app, `herdr-core` au `hc` lazima pia ziwe kwenye `PATH`.

### Terminal msaidizi ilibaki wazi (Herdr app)

ccam hubakiza terminal ya agent aliyeshindwa au uliyemsimamisha, ili uone sababu. Isome kwa `hc read t5k`, na uiondoe kwa `hc rm t5k` ukimaliza. ccam yenyewe huondoa terminal baada ya jibu, au agent anapoendelea kama akaunti nyingine kikomo cha matumizi kikifikiwa.

### ccam haikuweza kuanzisha agent kwenye terminal (Herdr app)

ccam husema mojawapo ya mambo matatu:

- `herdr-core could not start the agent in a Herdr terminal (…)` au `the Herdr terminal did not start ccam`. Hakuna kilichoendeshwa kwenye terminal. ccam huondoa terminal iliyoifungua na badala yake huendesha kazi chinichini, kama `ccam agent` inavyofanya bila `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam ilianza kwenye terminal lakini ikashindwa kabla Claude Code haijaendeshwa, kwa mfano kwa sababu `claude` haikupatikana. ccam hutoka kwa msimbo `1` na kuiacha terminal, ambayo huonyesha hitilafu.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam hutoka kwa msimbo `1` na kuiacha terminal ili uisome.

## ccam hufanya nini

`ccam hook herdr` huendeshwa mwanzoni mwa kipindi na mwishoni mwa kila zamu. Husimama kwa kipindi kisicho na mtu anayekifuatilia (`claude -p`, vipindi vya chinichini), kwa workers wa `ccam agent`, kwa zamu ya subagent, na kwa kipindi ambacho ccam haikukianzisha.

- **Kwenye herdr,** huendesha `herdr pane report-metadata … --display-agent "claude · c2"` kwa ajili ya jina, na, faili ya mazungumzo ikiwepo na kuwa ya akaunti, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` kwa ajili ya amri ya kurejesha.
- **Kwenye Herdr app,** huendesha `hc label <terminal> ccam.account=c2`, na huandika rekodi ya kurejesha ya amri ile ile kwenye terminal ya Claude Code. Rekodi husainiwa kwa tokeni ya terminal yenyewe, hivyo programu huipokea kutoka kwa programu iliyo kwenye terminal hiyo tu.

Kila mwito wa `herdr` au `hc` hupewa sekunde 2, hitilafu yoyote hupuuzwa, na hook haichapishi chochote, kwa hiyo programu isiyokuwepo au iliyo polepole haionekani kamwe kama hitilafu ya hook. Huweka jina, lebo na amri ya kurejesha tu. Hali ambayo programu huonyesha kwa Claude Code (working, idle, blocked) bado ni ya programu yenyewe: ccam haiiripoti kamwe. Claude Code inapotoka, zote mbili husahau amri ya kurejesha. Kuituma tena kila zamu hakuna madhara, na ndivyo ripoti iliyokataliwa inavyopata fursa nyingine.

## Zinazohusiana

- [Kubadili akaunti](/features/launch)
- [Subagents kwenye akaunti nyingine: katika herdr](/features/agent#in-herdr)
- [Kuchagua akaunti kwa ajili ya script](/features/pick)
- [Kuendelea kikomo kikifikiwa](/features/next)
- [Sakinisha ccam](/docs/install)
