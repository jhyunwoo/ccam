---
title: "Skills na plugins"
metaTitle: "Skills na plugins za ccam kwa Claude Code"
description: "Sakinisha plugins za ccam za Claude Code, na uone kila skill na amri inafanya nini, inafaa lini, na cha kumwambia Claude ili ianze."
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` ni amri unayoiandika kwenye terminal. Plugins zake huileta ndani ya Claude Code, ili uweze kuuliza kwa maneno ya kawaida: "akaunti ipi ina nafasi?", "tumia akaunti zangu nyingine kwa kazi hii", "kwa nini skill hii haipo hapa?" Kisha Claude huendesha amri sahihi ya `ccam` kwa niaba yako.

Kuna plugins tatu. Watu wengi huhitaji ya kwanza tu.

| Plugin | Inatumika kwa nini | Inaongeza nini |
| --- | --- | --- |
| `ccam` | Kufanya kazi na akaunti zako ndani ya Claude Code | skill ya `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` na arifa kwenye kikomo cha matumizi |
| `ccam-agents` | Kutazama agents wanaofanya kazi kwa kipindi chako | kidirisha (pane) kando ya mazungumzo, `/ccam-agents` |
| `ccam-herdr` | Kutumia ccam kwenye herdr au Herdr app | majina ya akaunti kwenye utepe wa pembeni (sidebar) wa herdr na kwenye terminal za Herdr app, mazungumzo yanayorudi baada ya kuanza upya |

Skill ni seti ya maagizo ambayo Claude huisoma ombi lako linapolingana nayo, kwa hiyo huhitaji kukumbuka jina lake. Kinachoanza na `/` unakiandika mwenyewe. Claude anaweza pia kuanzisha `/ccam:usage`, `/ccam:ext` na `/ccam:agent-driven-development` mwenyewe ombi lako likifaa. `/ccam:switch` huendeshwa tu unapoiandika.

## Ni ipi ninayohitaji?

| Unataka | Tumia |
| --- | --- |
| kuona akaunti ipi ina nafasi | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), au muulize Claude |
| kuendelea na mazungumzo haya kwenye akaunti nyingine | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| akaunti zako nyingine zifanye sehemu za kazi kubwa | [skill ya `ccam`](#the-ccam-skill-ask-in-plain-words): "tumia akaunti zangu nyingine kwa kazi hii" |
| kutekeleza mpango ulioandikwa, kukiwa na mapitio baada ya kila kazi | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| kujua kwa nini skill au seva ya MCP haipo kwenye akaunti moja | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| kuona agents wanaoendeshwa, na kila mmoja anaendeshwa kama akaunti ipi | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| kutofautisha akaunti zako kwenye herdr au Herdr app | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Sakinisha plugins

Unahitaji ccam yenyewe kwanza ([Sakinisha ccam](/docs/install)), na `ccam` lazima iwe kwenye `PATH` ambayo Claude Code inaiona. Amri zilizo hapa chini zinahitaji Claude Code 2.1.292 au toleo jipya zaidi; `claude update` hukupa toleo jipya zaidi.

### 1. Sakinisha

Anzisha Claude Code kwa ccam, kwa mfano `ccam work`, na uandike hili kwenye prompt yake:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Ongeza hizo nyingine mbili tu ukizitaka:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Unaweza pia kusakinisha kutoka kwenye shell. ccam hupitisha kila kitu kilicho baada ya jina la akaunti kwa Claude Code:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Kipindi kilichokuwa wazi tayari huenda kisipakie plugin hadi uanzishe kipindi hicho tena.

### 2. Angalia akaunti zipi zinayo

Akaunti zinazoshiriki viendelezi na `settings.json` kupitia kikundi, kama kikundi cha `default` kinavyofanya, zote hupakia plugin uliyoisakinisha mara moja. `ccam ext` huonyesha akaunti zipi zinayo:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` humaanisha kwamba akaunti hupata plugin kutoka kwenye kikundi hicho, na `account` humaanisha kwamba akaunti inayo kwenye folda yake yenyewe. `-` humaanisha kwamba haina plugin hiyo: anzisha akaunti hiyo (`ccam side`) na uisakinishe humo pia. `(off)` humaanisha kwamba imesakinishwa lakini imezimwa; iwashe kwa `/plugin` kwenye kipindi cha akaunti hiyo.

### 3. Sasisha au ondoa

Ili kupata toleo jipya, andika `/plugin`, fungua plugin hiyo kwenye kichupo cha **Installed** na uchague **Update now**, au endesha hili kwenye shell:

```sh
ccam work plugin update ccam@ccam
```

Plugins hutoka kwenye repository ile ile ya ccam, na skill mpya inaweza kutumia chaguo jipya la ccam, kwa hiyo endesha pia `ccam update`.

Ili kuondoa plugin, andika hili kwenye kipindi. Ili kuizima kwa muda, tumia kichupo cha **Installed**.

```text
/plugin uninstall ccam@ccam
```

Anzisha kipindi tena baada ya sasisho. Akaunti zinazoshiriki plugin kupitia kikundi hushiriki pia mabadiliko haya: unachosasisha, kuzima au kuondoa kwenye mojawapo hubadilika kwa zote.

## Skill ya ccam: uliza kwa maneno ya kawaida

Hii ndiyo skill utakayotumia zaidi, na huhitaji kuiita. Claude huisoma unapozungumzia akaunti zako, kikomo cha matumizi au kazi sambamba. Humfundisha Claude amri ipi ya `ccam` inayojibu swali lako, na zipi anazopaswa kuziacha kwako.

**Itumie wakati**

- unakaribia kuanza jambo kubwa na unataka kujua akaunti ipi ina nafasi kwa ajili yake;
- kazi moja ni kubwa kiasi kwamba ingemaliza kikomo cha saa 5 cha akaunti hii;
- una kazi kadhaa zinazojitegemea, kama kurekebisha tests kwenye packages tatu;
- unataka maoni ya pili kuhusu badiliko kutoka kwa agent ambaye hajaona mazungumzo yako;
- skill au seva ya MCP inafanya kazi kwenye akaunti moja lakini si kwenye nyingine.

**Cha kusema**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

Kwa ombi la pili na la tatu, Claude huanzisha agents kwa [`ccam agent`](/features/agent). Kila mmoja huendeshwa kama akaunti yako nyingine, katika folda ile ile na kwa hali ile ile ya ruhusa ya kipindi chako, na matumizi yake huhesabiwa kwenye akaunti hiyo. Claude husubiri majibu yao na kuyaunganisha.

**Kabla ya kugawa kazi**

- **Ruhusu agents wafanye mabadiliko.** Agent hawezi kukuomba ruhusa. Katika hali ya ruhusa ya chaguo-msingi anaweza kusoma, lakini haruhusiwi kubadilisha faili wala kuendesha tests. Ikiwa anapaswa kufanya hivyo, badili kipindi chako kuwa `acceptEdits` au `auto` kwanza kwa kubonyeza Shift+Tab. Katika `acceptEdits`, agent huendesha tu amri ambazo kanuni zako za `permissions.allow` zinaruhusu.
- **Jua akaunti zipi zinaweza kusaidia.** ccam hutumia akaunti za aina moja tu: kutoka kiti cha Team au Enterprise, viti vingine vya shirika lile lile; kutoka mpango wa binafsi, mipango yako mingine ya binafsi. Akaunti za ufunguo wa API hazitumiki.
- **Soma masharti.** Kuendesha kazi kwenye kiti kingine kunaweza kukiuka masharti ya Anthropic. Soma kwanza [Maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts).

Ili Claude afanye hivi bila kuombwa kila mara, andika hilo kwenye `CLAUDE.md` yako:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Mambo ya kujua**

- Agent haoni mazungumzo yako. Claude humwandikia kazi inayojitosheleza, kwa hiyo kadiri unavyoeleza wazi unachotaka, ndivyo matokeo yanavyokuwa bora.
- Agents wanaobadilisha faili ile ile kwa wakati mmoja huandika juu ya kazi ya wenzao. Omba sehemu zisizoingiliana.
- Kwenye herdr na Herdr app, kila agent hufunguka kwenye kidirisha au terminal yake mwenyewe. Hapo unaweza kujibu maswali yake ya ruhusa, na anaweza pia kuendeshwa kama akaunti unayoitumia.
- Kukabidhi kazi kuna gharama yake ya muda na matumizi. Kwa kazi ndogo, mwachie Claude aifanye moja kwa moja.
- Skill humfanya Claude apendekeze amri zinazoingia kwenye akaunti au kuhamisha faili, kama `ccam add`, `ccam login` au `ccam migrate`, badala ya kuziendesha. Pia humwambia Claude asiwashe kamwe [kubadili akaunti kiotomatiki](/features/auto-switch) kwa niaba yako.

## /ccam:usage: ona matumizi ya kila akaunti

Claude hukagua matumizi ya saa 5 na ya wiki ya akaunti zako zote na kukuambia kwa sentensi moja au mbili ni akaunti ipi ina nafasi kubwa zaidi, zipi zinakaribia kikomo na kikomo hicho kitaanza upya lini.

**Itumie wakati** unataka kukagua haraka bila kuacha mazungumzo: kabla ya kazi ndefu, kabla ya kukabidhi kazi kwa akaunti nyingine, au majibu yanapoanza kutaja kikomo.

```text
/ccam:usage
```

**Mambo ya kujua**

- Ili kuona jedwali kamili, andika `! ccam usage` kwenye prompt ya Claude Code au endesha `ccam usage` kwenye shell. Hii hufanya kazi pia kwenye kikomo, Claude asipoweza tena kuandika muhtasari.
- Ili kuweka namba mbele yako wakati wote, ziweke kwenye [mstari wa hali](/features/usage#usage-in-the-status-line).

## /ccam:switch: endelea kwenye akaunti nyingine

Hukabidhi mazungumzo haya kwa akaunti nyingine. Unaendelea pale ulipoishia, na mazungumzo yote.

**Itumie wakati**

- akaunti hii imefikia kikomo chake, au inakaribia, na hutaki kusubiri hadi kikomo kianze upya;
- ulianzisha mazungumzo kama akaunti isiyo sahihi na unataka kuendelea nayo kama akaunti sahihi. Ya asili hubaki kwenye akaunti ya kwanza, isipokuwa akaunti hizo mbili zishiriki historia yao.

```text
/ccam:switch
/ccam:switch side
```

Kisha andika `/exit` na uendeshe hili katika folda ile ile:

```sh
ccam next --continue
```

Usipotaja akaunti, ccam huchukua inayofuata kwa mpangilio, hata kama imekaribia kujaa. Ili kwenda kwa ile yenye nafasi kubwa zaidi, endesha hili badala yake:

```sh
ccam next --auto --continue
```

**Mambo ya kujua**

- Hufanya kazi hata kwenye kikomo, kwa sababu humaliza zamu kabla ya chochote kutumwa kwa Claude.
- Ni wewe tu unayeweza kuiendesha. Claude hawezi kubadili akaunti peke yake kwa amri hii.
- ccam huuliza kwanza akaunti uliyoitaja ikiwa iko nje ya shirika la mazungumzo haya, kwa mfano mpango wa binafsi unapofanya kazi kwenye kiti cha Team.
- Ukiweka `relay = true` katika `config.toml`, ccam hufanya `/exit` na amri ya pili kwa niaba yako kwenye Linux na macOS ([Relay](/features/next#relay)).
- Kwa mazungumzo marefu sana, `ccam next --continue --brief` huanzisha mazungumzo mapya kutoka kwa muhtasari, jambo linalopunguza sana matumizi ya akaunti nyingine.

Plugin pia hukujulisha kipindi kinaposimama kwenye kikomo, kwa arifa ya desktop kwenye terminal zinazoitumia. Tazama [Kuendelea kikomo kikifikiwa](/features/next#inside-claude-code).

## /ccam:ext: tambua kinachokosekana

Claude hukagua skills, amri, plugins, seva za MCP na hooks ambazo kila akaunti hupakia, na kila kimoja kinatoka wapi. Kisha hukuambia kipi kimeharibika na amri ipi ya kukirekebisha.

**Itumie wakati**

- skill, amri au seva ya MCP inafanya kazi kwenye akaunti moja lakini si kwenye nyingine;
- umesakinisha kitu sasa hivi na unataka kujua akaunti zipi zimekipata;
- seva ya MCP inakuomba uingie tena kwenye akaunti moja.

```text
/ccam:ext
```

**Mambo ya kujua**

- Hutazama tu. Kwa orodha kamili, endesha `ccam ext` kwenye shell. Ili kurekebisha viungo vilivyoharibika, endesha `ccam doctor --fix`; ili kushiriki seva ambayo akaunti moja iliiongeza yenyewe, endesha `ccam mcp import <account> <server>`.
- [Kukagua viendelezi](/features/ext) huelezea kila safu wima na kila tatizo inaloweza kuripoti.

## /ccam:agent-driven-development: tekeleza mpango

Hutekeleza mpango wa utekelezaji ulioandikwa kazi kwa kazi, kwa kutumia akaunti zako nyingine. Kwa kila kazi, agent mmoja huandika msimbo, huujaribu na kuufanyia commit, na agent mwingine huupitia. Matatizo muhimu hurekebishwa na kupitiwa tena kabla ya kazi inayofuata kuanza, kwa hadi raundi tano. Madogo, na yoyote yanayobaki wazi baada ya hapo, huandikwa kwa ajili ya mwisho, wakati agent mmoja zaidi anapopitia branch nzima.

**Itumie wakati**

- una mpango wenye kazi kadhaa zisizotegemeana kwa karibu;
- kazi ni ndefu mno kwa kikomo cha akaunti moja;
- unataka kila hatua ipitiwe na agent ambaye hakuiandika.

**Tumia njia nyingine wakati** hakuna mpango bado (mwombe Claude aandike mmoja kwanza), badiliko ni dogo, au kazi zimeungana sana hivi kwamba lazima zifanywe kwa mkupuo mmoja. Mapitio baada ya kila kazi hugharimu matumizi zaidi kuliko kufanya kila kitu kwenye mazungumzo moja.

**Jinsi ya kuitumia**

1. Uwe na mpango kwenye faili, ndani ya git repository yenye commit moja angalau. Kila kazi inahitaji kichwa kama `## Task 1: Add the parser`, chenye neno la Kiingereza `Task`. Unaweza kumwomba Claude: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Soma mpango na uurekebishe. Baada ya hapo, Claude huufuata bila kuuliza kila hatua.
3. Weka hali ya ruhusa kuwa `acceptEdits`, `auto` au `bypassPermissions` kwa kubonyeza Shift+Tab. Agents hupewa hali ile ile ya kipindi chako, na kwenye hali ya chaguo-msingi hawaruhusiwi kubadilisha faili. Katika `acceptEdits`, akaunti pia zinahitaji kanuni za `permissions.allow` kwa amri zako za tests na za commit.
4. Ianzishe:

```text
/ccam:agent-driven-development docs/plan.md
```

**Mambo ya kujua**

- Hufanya kazi kwenye git worktree tofauti au kwenye branch, si kwenye `main`, isipokuwa ukubali hilo.
- Husimama na kuuliza kabla ya jambo lolote lisiloweza kutenduliwa, linalohusu usalama au linalovuka branch yake, kama merge au push kwenye branch inayoshirikiwa, na pia mpango ukiwa na utata mno wa kuufuata. Mengine yote huyaamua yenyewe. Mwishoni huorodhesha maamuzi hayo na kuuliza branch ifanywe nini.
- Maendeleo huhifadhiwa katika `.ccam/add/` ndani ya repository yako, ambayo git huipuuza. Ili kuendelea baada ya mapumziko, andika amri ile ile tena katika folda ile ile.
- Akaunti zile zile zinaweza kusaidia kama ilivyo kwa [skill ya `ccam`](#the-ccam-skill-ask-in-plain-words), na masharti yale yale yanatumika.
- Ikiwa hakuna akaunti nyingine yenye nafasi, subagent wa kipindi chenyewe hufanya hatua hiyo moja badala yake.
- Imetokana na skill ya plugin ya superpowers (subagent-driven development). Huhitaji plugin hiyo.

## Plugin ya ccam-agents: tazama agents

Hufungua kidirisha kando ya mazungumzo kinachoonyesha agents wanaofanya kazi kwa kipindi hiki kama mti: agents kwenye akaunti zako nyingine, pamoja na akaunti anayoendeshwa kama kila mmoja, na subagents wa Claude Code wenyewe. Kila mmoja ana hali yake, muda aliokwisha kuendeshwa na kazi yake. Mstari wa hali huonyesha idadi ya wanaoendeshwa.

**Itumie wakati** unakabidhi kazi kwa agents kadhaa kwa wakati mmoja, au unatekeleza mpango, na unataka kuona kinachoendelea bila kumuuliza Claude.

```text
/ccam-agents
```

**Mambo ya kujua**

- Kidirisha hufunguka chenyewe agent wa kwanza anapoanza, wakati terminal ina upana wa angalau safu wima 144. Amri hukifungua kwa upana wowote.
- Kinahitaji toleo la Claude Code linalounga mkono mods. Bila hilo, `ccam agent --list` huchapisha agents walioendeshwa kwenye akaunti zako nyingine.
- [Kidirisha cha agents](/docs/install#agents-pane) huelezea alama.

## Plugin ya ccam-herdr: majina na urejeshaji

Kwa watu wanaoendesha vipindi kadhaa kando kwa kando kwenye herdr au Herdr app. Utepe wa pembeni wa herdr huonyesha kila kipindi kinaendeshwa kama akaunti ipi. Herdr app huweka akaunti kama lebo kwenye terminal, ambayo `hc get $HC_TERMINAL_ID` huichapisha; utepe wake wa pembeni hauionyeshi. Baada ya kuanza upya, kipindi ambacho kimemaliza angalau zamu moja hurudi kama akaunti ile ile, katika mazungumzo yale yale (si kwenye Herdr app kwenye Windows).

**Itumie wakati** unaweka akaunti kadhaa wazi kwa wakati mmoja kwenye herdr au Herdr app. Nje ya programu hizo mbili haifanyi chochote.

Hakuna amri ya kuandika: hufanya kazi kuanzia kipindi kinachofuata unachoanzisha kwa `ccam <name>`. [Kutumia herdr na Herdr app na ccam](/guides/herdr) ina matoleo inayoyahitaji na ukaguzi wa kuthibitisha kwamba inafanya kazi.

## Yote kwa pamoja

**Kabla ya kazi kubwa.** Andika `/ccam:usage`. Ikiwa akaunti hii imekaribia kujaa, anzisha kazi kwenye nyingine (`ccam side`), au mwombe Claude agawe kazi kwenye akaunti zako nyingine.

**Kikomo katikati ya kazi yako.** Andika `/ccam:switch`, kisha `/exit`, kisha endesha `ccam next --auto --continue`. Ili ccam ifanye yote haya kwa niaba yako, soma kwanza kuhusu [kubadili akaunti kiotomatiki](/features/auto-switch), ikiwemo yale ambayo masharti ya Anthropic yanasema.

**Kipengele kinachochukua siku nzima.** Mwombe Claude mpango, usome, kisha endesha `/ccam:agent-driven-development`. Ukiwa umesakinisha `ccam-agents`, unaweza kufuata maendeleo kwenye kidirisha.

**Seva mpya ya MCP ambayo akaunti moja tu inayo.** Andika `/ccam:ext`, kisha endesha amri ambayo Claude anapendekeza.

## Skill isipoitikia

1. Andika `/` na utafute `ccam:` kwenye orodha. Ikiwa hakuna kitu, plugin haijapakiwa: endesha `ccam ext` kwenye shell na uangalie sehemu ya `Plugins`.
2. Anzisha kipindi tena. Plugin iliyosakinishwa au kusasishwa wakati kipindi kilikuwa wazi huenda haijapakiwa bado.
3. Andika `! ccam version` kwenye prompt ya Claude Code. Amri isipopatikana, ongeza folda ya ccam kwenye `PATH` yako ([Sakinisha ccam](/docs/install)) na uanzishe Claude Code tena.
4. Ikiwa Claude anafanya kazi mwenyewe ingawa ulitaka akaunti zako nyingine ziifanye, sema hivyo kwa jina: "tumia `ccam agent`". Unaweza pia kuandika `/ccam:ccam` ili Claude asome skill.
5. Endesha `ccam doctor`. Hutafuta viungo vilivyoharibika, taarifa za kuingia na njia za plugins.
