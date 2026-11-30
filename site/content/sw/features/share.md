---
title: "Kushiriki kati ya akaunti"
description: "Vikundi vya ccam hushiriki seva za MCP, settings.json, CLAUDE.md, viendelezi na historia ya mazungumzo kati ya akaunti za Claude Code, si taarifa za kuingia."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Kila akaunti hubaki na taarifa zake za kuingia. Kila kitu kingine kinaweza kushirikiwa kupitia **vikundi**: kikundi hutaja vipengele kinavyoshiriki na akaunti zilizomo, na ccam huunganisha faili za kila akaunti iliyomo na folda moja, `~/.local/share/ccam/groups/<group>/`; kwa njia hii badiliko unalofanya katika akaunti moja huonekana katika zote.

## Kinachoweza kushirikiwa

| Kipengele | Kinachoshirikiwa |
| --- | --- |
| `mcp` | Seva za MCP: `mcp.json` ya kikundi, ambayo Claude Code hupewa inapoanza ([Seva za MCP zinazoshirikiwa](/features/mcp)) |
| `settings` | `settings.json`: ruhusa, hooks, model, mstari wa hali (status line) |
| `memory` | `CLAUDE.md` ya jumla |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | Historia ya mazungumzo: `projects/` na `history.jsonl`, ili akaunti nyingine iweze kuendeleza mazungumzo |

Akaunti yako ya kwanza huunda kikundi cha `default`, ambacho hushiriki kila kitu isipokuwa historia ya mazungumzo, na akaunti zinazofuata hujiunga nacho usiposema vinginevyo. Ikiwa hakuna kikundi chochote cha akaunti kinachoshiriki kipengele fulani, kipengele hicho hubaki katika folda ya akaunti yenyewe.

Faili za kuingia, `.credentials.json` na `.claude.json`, hazishirikiwi kamwe. ccam huunganisha njia zilizo kwenye orodha maalum pekee, na faili hizi mbili hazimo.

## Vikundi

Ili kuendeleza mazungumzo ya akaunti moja katika akaunti nyingine, ongeza historia kwenye kikundi. Hili ndilo badiliko linalofanywa mara nyingi zaidi:

```sh
ccam group set default --add history
```

Kisha kila akaunti katika `default` hushiriki historia moja ya mazungumzo. Akaunti inaweza kuwa katika vikundi kadhaa, lakini kila kipengele hutoka kwenye kikundi kimoja tu. Ili kushiriki historia kati ya `work` na `side` pekee, bila akaunti zako nyingine, iache historia nje ya `default` na uziwekee akaunti hizo mbili kikundi tofauti. Katika `config.toml`, mpangilio huo huonekana hivi:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` huonyesha kile akaunti inachoshiriki na kupitia kikundi kipi. Kichupo cha **Groups** kwenye [dashibodi](/features/dashboard) hufanya mabadiliko hayo hayo; bonyeza `s` kwenye akaunti ili kuchagua vikundi vyake.

## Jinsi ya kutumia

Akaunti hutajwa kwa jina au kwa namba, na vipengele kama orodha ya `mcp`, `settings`, `memory`, `extensions` na `history` iliyotenganishwa kwa koma. Unapoongeza akaunti, `ccam add --group <group>` (unaweza kuirudia) au `--no-group` huchagua vikundi vyake ([Kuongeza akaunti](/features/accounts)).

### Kuona vikundi

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (au `ccam group list`) huorodhesha vikundi, kile kila kimoja kinachoshiriki na akaunti zake. `ccam group show default` huongeza folda ya kikundi na seva zake za MCP. `ccam share work` huangalia kutoka upande mwingine: kile akaunti moja inachoshiriki, na kupitia kikundi kipi.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Kuunda kikundi

```sh
ccam group add team --items history --members work,side
```

`ccam group add` huunda kikundi kinachoshiriki vipengele vilivyotajwa kwa `--items` kati ya akaunti zilizotajwa kwa `--members`. Unaweza kuacha `--members` na kuongeza akaunti baadaye kwa `ccam group join`. Nakala za akaunti za vipengele hivyo huhamia kwenye folda ya kikundi: nakala ya kwanza huijaza, na nyingine huunganishwa ndani yake, huku kila faili inayotofautiana ikihifadhiwa katika nakala rudufu ya akaunti ([Akaunti inapoanza kushiriki](#when-an-account-starts-sharing)). `--from <account>` huchagua nakala ya akaunti ipi iingie kwanza; bila chaguo hilo, akaunti chaguo-msingi hutangulia, kisha nyingine kwa namba.

### Kubadilisha kile kikundi kinachoshiriki

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add` hufanya kila akaunti katika kikundi ianze kushiriki vipengele hivyo, na `--remove` huzifanya ziache; chaguo hizi mbili zinaweza kutolewa pamoja. `--items` huweka orodha nzima badala yake, na haiwezi kuchanganywa nazo. Akaunti inayoacha kushiriki kipengele hubaki na nakala ya maudhui ya kikundi, na kwa `--fresh` huanza bila nakala hiyo (folda iliyosajiliwa pale ilipo bado hubaki na nakala). `--from` hutumika kama ilivyo katika `ccam group add`.

### Kuongeza na kutoa akaunti

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` huweka `personal` katika `team`, nayo huanza kushiriki vipengele vya kikundi. Akaunti ambayo tayari hupata mojawapo ya vipengele hivyo kutoka kikundi kingine hukataliwa; `--replace` huitoa kwanza kwenye kikundi hicho. `ccam group leave team side` huitoa `side`: hubaki na nakala ya vipengele vya kikundi, seva za MCP zikiwemo, au kwa `--fresh` huanza bila hivyo ([Akaunti inapoacha kushiriki](#when-an-account-stops-sharing)). Amri zote mbili hupokea akaunti kadhaa kwa pamoja.

### Kubadilisha jina na kuondoa kikundi

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` hubadilisha jina la kikundi katika usanidi pekee, hivyo hakuna kinachohamishwa. `ccam group remove pair --leave` hutoa akaunti za kikundi, kila moja ikiwa na nakala ya vipengele vyake, kisha huondoa kikundi; bila `--leave`, kikundi ambacho bado kina akaunti hukataliwa ([maelezo zaidi](#renaming-removing-and-the-old-format)).

### Mipango, maswali na uendeshaji wa majaribio

```sh
ccam --dry-run group set default --add history
```

Kila amri inayohamisha data huchapisha mpango, huuliza kuhusu kila faili inayotofautiana na nakala ya kikundi, na huuliza `Proceed? [y/N]` kabla ya kubadilisha chochote:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` huchapisha mpango bila kubadilisha chochote; `ccam group rename`, ambayo haihamishi chochote, huikataa. `--prefer group|mine|merge` huamua kila mgongano kwa njia moja badala ya kuuliza. `-y` au `--yes` huendesha bila kuuliza, na hapo migongano hufuata `--prefer`, au chaguo-msingi la kila faili ([migongano](#how-it-works)).

## Akaunti inapoanza kushiriki

Akaunti inapoanza kushiriki kipengele (inapojiunga na kikundi, au kikundi chake kinapoongeza kipengele hicho), ccam:

1. huchapisha mpango wa kila faili itakayohamisha, kunakili au kuunganisha kwa kila akaunti, na huuliza kabla ya kuanza;
2. huhamisha faili za akaunti kwenda folda ya kikundi ikiwa kikundi bado kiko tupu, au huongeza faili ambazo kikundi bado hakina;
3. faili ile ile ikitofautiana, huuliza kama ubaki na toleo la kikundi, utumie lako, au uunganishe JSON;
4. huhifadhi faili yako asili katika `.ccam-backup/<time>/` ndani ya folda ya akaunti;
5. huweka kiungo kinachoelekea kwenye kikundi mahali pa faili asili.

Kwa kuwa jina la kila faili ya mazungumzo ni ID ya kipindi chake, historia za akaunti kadhaa huungana bila migongano.

ccam haibadilishi akaunti wakati Claude Code inaendeshwa kama akaunti hiyo, bila kujali ilianzishwa vipi (vipindi vya chinichini vikiwemo), kwa sababu kipindi huendelea kuandika kwenye faili zinazohamishwa. Funga kipindi hicho kwanza. ccam hukagua tena kabla tu ya kuhifadhi, hivyo hugundua pia kipindi kilichoanza ccam ikisubiri jibu lako.

## Akaunti inapoacha kushiriki

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` hutoa akaunti moja kwenye kikundi, na `ccam group set default --remove history` hufanya kikundi kizima kiache kushiriki kipengele. Kwa njia zote mbili, kiungo huondolewa na akaunti hupata nakala yake ya maudhui ya sasa ya kikundi; seva za MCP za kikundi huingia katika `.claude.json` ya akaunti yenyewe, kando ya seva zake. Ili ianze ikiwa tupu badala yake, ongeza `--fresh`; hapo mpango huorodhesha seva za MCP zitakazoacha kupakiwa. Folda iliyosajiliwa pale ilipo, kama `~/.claude`, daima hubaki na nakala. Kikundi huendelea kuhifadhi maudhui yake kwa akaunti nyingine.

## Nakili usanidi uliopo

Ikiwa ulitumia Claude Code kabla ya ccam, mipangilio yako iko katika `~/.claude` na seva zako za MCP ziko katika `~/.claude.json`. `ccam migrate` huzinakili kwenye kikundi, ili kila akaunti inayoshiriki vipengele hivyo izipate:

```sh
ccam migrate
```

ccam huonyesha kile itakachonakili na huuliza kwanza. Husoma `~/.claude` tu, kamwe hainakili taarifa za kuingia, na hunakili historia ya mazungumzo ukiongeza `--history` tu. [Kunakili usanidi uliopo](/features/migrate) hueleza orodha ya kuteua, chaguo zake na kuingia kwenye seva za MCP.

## Seva za MCP

Claude Code huhifadhi seva za MCP katika `.claude.json` pamoja na taarifa za kuingia, na ndiyo sababu faili hiyo haiwezi kushirikiwa. Badala yake, ccam huhifadhi seva za kikundi katika `mcp.json` yake na huanzisha Claude Code kwa `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Seva unayoiongeza ndani ya kipindi kwa `claude mcp add` hubaki katika akaunti hiyo; akaunti inapoanza tena, ccam huitaja pamoja na amri inayoihamishia kwenye kikundi (`ccam mcp import work gh`). Kwa seva zinazotumia OAuth, kuingia huhifadhiwa katika taarifa za kuingia za kila akaunti, hivyo ingia kwa `/mcp` mara moja tu katika kila akaunti. [Seva za MCP zinazoshirikiwa](/features/mcp) hueleza amri, mkakati wa `sync` na Remote Control.

## Akaunti mbili katika folda moja

Akaunti zinazoshiriki historia ya mazungumzo huandika kwenye faili zile zile. Ukianzisha kipindi cha pili cha Claude Code katika folda ambamo akaunti nyingine ya kikundi hicho tayari inaendeshwa, ccam hukuonya na kukuuliza kama uendelee.

## Jinsi inavyofanya kazi

Faili zinazohusika:

- `~/.config/ccam/config.toml`: maingizo ya `[[group]]`: `name`, `items`, `members` na, jina la folda likiwa tofauti, `dir`.
- `~/.local/share/ccam/profiles/<name>/`: `CLAUDE_CONFIG_DIR` ya akaunti.
- `~/.local/share/ccam/groups/<folder>/`: nakala zinazoshirikiwa.

`config.toml` inaposomwa, ccam hubainisha folda moja kwa kila kipengele cha kila akaunti, kutokana na vikundi vyake. Hatua hii huchukua takriban 25 µs kwa akaunti tano, hivyo uanzishaji bado husoma `config.toml` pekee. Usanidi ambao akaunti ingepata kipengele kimoja kutoka vikundi viwili ni hitilafu, na hakuna kinachoanza hadi urekebishwe.

Badiliko hufanywa kwenye nakala ya usanidi:

1. Amri huhariri nakala hiyo, nayo hukagua kanuni.
2. ccam hulinganisha usanidi wa zamani na mpya na, kwa kila akaunti ambayo vipengele vyake vinabadilika, huunda mpango. Mipango huundwa mmoja baada ya mwingine, na kila mmoja huona kile ambacho mipango iliyotangulia itaweka kwenye folda za vikundi, hivyo ni akaunti ya kwanza tu inayohamishia nakala yake ndani. Nakala ya kwanza ya kikundi hutoka, kwa mpangilio huu: folda ya kikundi (ikiwa tayari ina nakala), akaunti ya `--from`, akaunti chaguo-msingi, kisha akaunti nyingine kwa namba.
3. ccam hukataa ikiwa mojawapo ya akaunti hizo inaendeshwa, bila kujali Claude Code ilianzishwa vipi (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), na kwenye Windows isiyo na Developer Mode ikiwa faili ingehitaji kiungo.
4. ccam hutatua migongano (kwa kuuliza, au kwa `--prefer`), huchapisha mpango na hukuomba uthibitishe.
5. Kabla tu ya kuhifadhi, ccam hukagua tena. Ikiwa akaunti ilianza wakati ccam ikisubiri majibu yako, badiliko husimama; husimama pia ikiwa mchakato mwingine wa ccam ulibadilisha vikundi hivyo hivyo wakati huo (`the groups changed while this plan waited; nothing was moved, make the change again`). Usanidi mpya huhifadhiwa kabla ya kitu chochote kuhamishwa, na badiliko hurekodiwa katika `~/.local/state/ccam/group-change.json`. Hatua ikisimama katikati, rekodi hiyo hubaki: `ccam doctor --fix` hukamilisha badiliko kwa mpangilio wake, kwa majibu uliyotoa, hatua za MCP zikiwemo, na hadi hapo hakuna badiliko jingine la vikundi linaloanza (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Hatua za MCP huendeshwa kwanza. Akaunti zinapoacha kushiriki viendelezi kupitia kikundi, orodha za plugins za kikundi huelekezwa kwenye folda ya kikundi popote njia zake zinapopita kwenye folda ya akaunti (`group plugin lists:` katika mpango). Kisha mipango huendeshwa kwa mpangilio. Kila hatua huhamisha data kwenda kwenye kikundi au kwenye folda ya nakala rudufu; faili zinazofanana kabisa na nakala ya kikundi pekee ndizo hufutwa badala ya kuwekwa kwenye nakala rudufu.

ccam huhifadhi orodha ya njia zinazoruhusiwa kwa kila kipengele. Kitu chochote kisichokuwamo hakiwezi kamwe kufika kwenye kikundi. ccam pia hutaja `.credentials.json` na `.claude.json` kuwa faili zisizoshirikiwa kamwe, na husimama kwa hitilafu ya ndani ikiwa mojawapo itaonekana kwenye orodha hiyo. Kipengele cha `mcp` hakina njia: orodha ya seva iko ndani ya `.claude.json`, ndiyo maana [kushiriki MCP](/features/mcp) hufanyika kupitia `mcp.json` ya kikundi.

Hiki ndicho kinachotokea kwa folda moja, `projects/`, `side` inapoanza kushiriki historia na kikundi tayari kina maudhui:

<!-- motion:share-on -->

Ikiwa kikundi bado hakina chochote kwenye njia hiyo, akaunti ndiyo ya kwanza kuishiriki, na folda yake huhamishiwa huko kama ilivyo. Vinginevyo kila faili ambayo kikundi hakina huhamishiwa kwenye kikundi; faili zilizopo pande zote mbili hubaki katika folda ya akaunti, huku kikundi kikibaki na toleo lake. Faili zinazofanana kabisa na za kikundi hufutwa, na mpango hutaja zile zinazotofautiana (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Kisha folda ya akaunti huhamishiwa `.ccam-backup/<time>/` ndani ya folda ya akaunti, na kiungo huwekwa mahali pake. Ikiwa ingizo la kikundi lenyewe ni kiungo kinachoelekea kwenye ingizo la akaunti inayojiunga, maudhui ya akaunti huingia kwenye kikundi mahali pa kiungo hicho. Kwa kuwa jina la kila faili ya mazungumzo ni ID ya kipindi chake, historia za akaunti kadhaa huungana bila kugongana. Rejista za `plugins/` huhifadhi njia kamili zinazopita kwenye folda ya akaunti; ccam huzielekeza kwenye folda ya kikundi na huunganisha maingizo ya akaunti kwenye rejista ambayo kikundi tayari kinayo.

Kuondoka hufanya kinyume chake:

<!-- motion:share-off -->

Kwanza ccam hunakili maudhui ya sasa ya kikundi kwenda `.ccam-backup/incomplete-<name>` katika folda ya akaunti, na huweka nakala hiyo mahali pa kiungo pale tu unakili unapokamilika. Unakili ukikatika, kiungo hubaki pale pale na `ccam doctor --fix` hunakili tena (mpango wa ukamilishaji wa aina hiyo huonyesha `restore <entry>: … (copied back from the group before a stop)`). Kikundi huendelea kuhifadhi maudhui yake kwa akaunti nyingine.

- ccam huondoa kiungo ikiwa tu bado kinaelekea ndani ya folda ya vikundi kama kilivyokuwa mpango ulipoundwa. Njia iliyobadilika tangu hapo, kama faili halisi mahali kiungo kilipokuwa, huachwa kama ilivyo na badiliko husimama.
- Kwa `--fresh`, unakili huo hurukwa.
- Akaunti inayohamishia kipengele kwenye kikundi ambacho folda yake bado iko tupu huleta nakala ya kile ilichoona, na kwa njia hiyo hubaki na faili zake. Nakala hiyo huandaliwa katika `<group>/.ccam-incomplete-<name>` hadi ikamilike.
- Akaunti inayoacha kushiriki MCP hubaki na seva za kikundi: huingia katika `.claude.json` yake (nakala rudufu huhifadhiwa), isipokuwa pale ambapo akaunti tayari ina seva yenye jina hilo hilo, ambayo hubaki kama ilivyo. Kwa `--fresh`, badala yake mpango huorodhesha seva zitakazoacha kupakiwa. Ikijiunga tena, nakala ambazo hakuna aliyezibadilisha huondolewa.
- Kuacha `extensions` pia huelekeza orodha za plugins za kikundi kwenye folda ya kikundi pale njia zake zilipopita kwenye folda ya akaunti inayoondoka; kwa akaunti nyingine, njia zilizoandikwa upya huelekea kwenye plugins zile zile.

Faili moja iliyopo pande zote mbili ikiwa na maudhui tofauti ni mgongano:

<!-- motion:share-conflict -->

Kwa faili moja moja kama `settings.json`, unachagua mwenyewe; ndani ya folda, nakala ya kikundi hubaki, na mpango hutaja faili zinazotofautiana. Chaguo hutegemea faili; la kwanza ndilo chaguo-msingi:

| Faili | Chaguo |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Faili nyingine za `.json` | `keep group`, `use mine`, `merge JSON` |
| Nyingine zote | `keep group`, `use mine` |

`merge JSON` huunganisha vitu (objects) kwa kina, huunganisha safu (arrays) bila marudio, na hubakiza thamani ya kikundi pale pande zote mbili zinapoweka ufunguo mmoja kwa thamani tofauti, ili akaunti nyingine zisione badiliko lolote. Kila chaguo isipokuwa `keep group` kwanza huhifadhi nakala ya kikundi katika `.ccam-backup/<time>/group/` ya akaunti. Faili yako mwenyewe daima huenda kwenye nakala rudufu.

Katika kila uanzishaji, ccam hulinganisha kila njia iliyo kwenye orodha na vikundi vya akaunti kwa kutumia `lstat` na `readlink` pekee. Kiungo kinachokosekana huundwa papo hapo. Faili halisi mahali panapostahili kiungo, kiungo kinachoelekea mahali pasipo sahihi, au kiungo kilichopitwa na wakati husimamisha uanzishaji na hukuelekeza kwa `ccam doctor --fix`.

### Kubadilisha jina, kuondoa na muundo wa zamani

- `ccam group rename` hubadilisha usanidi pekee. Folda hubaki na jina lake na kikundi hulirekodi kama `dir`, hivyo hakuna kinachohamishwa wala kinachoweza kupotea.
- `ccam group remove` hukataa kikundi chenye akaunti usipoongeza `--leave`. Ukiiongeza, kila akaunti hubaki na nakala, na folda huhamishiwa `~/.local/share/ccam/trash/` isipokuwa kikundi kingine kinaitumia.
- Kabla ya vikundi kuwepo, `config.toml` ilihifadhi jedwali la `[profile.share]` kwa kila akaunti. ccam husoma muundo huo kama vikundi bila kuhamisha chochote. Inapohifadhi kwa mara ya kwanza, huandika muundo mpya na huhifadhi faili ya zamani kama `config.toml.bak`. Vipengele vinavyoshirikiwa na akaunti zile zile huwa kikundi kimoja chenye jina la folda; vingine hupewa majina kama `default-history` na huendelea kutumia folda ile ile.

### Kwenye Windows

Windows huunda viungo vya ishara (symbolic links) katika Developer Mode pekee (Settings > System > For developers) au kwa msimamizi (administrator). Bila haki hiyo, folda inayoshirikiwa huwa directory junction, ambayo kwa Claude Code hufanya kazi vivyo hivyo. Faili inayoshirikiwa (`settings.json`, `CLAUDE.md`, `history.jsonl`) inaweza kuwa kiungo cha ishara tu, hivyo badiliko la kikundi linalohitaji kiungo kama hicho hukataliwa kabla ya kitu chochote kuhamishwa. Kwa sababu hiyo hiyo, `ccam add` ya kwanza huko huunda kikundi cha `default` chenye `mcp` na `extensions` pekee na hukujulisha hivyo, na `ccam add --group` kwenda kikundi kinachoshiriki mipangilio, kumbukumbu (memory) au historia hukataliwa.

## Kitu kikiharibika

```sh
ccam doctor
ccam doctor --fix
```

Ikiwa njia inayoshirikiwa imegeuka kuwa faili ya kawaida, kwa mfano baada ya kurejesha nakala rudufu kwa mkono, ccam husimama kabla ya kuanzisha Claude Code na hukuelekeza kwa `ccam doctor --fix`. Urekebishaji huiunganisha njia hiyo na kikundi tena: faili huwa nakala ya kikundi ikiwa kikundi hakina nakala; vinginevyo kikundi hubaki na nakala yake, na yako huhamishiwa kwenye nakala rudufu ambayo `--fix` huitaja. `ccam doctor --fix` pia hukamilisha badiliko la kikundi lililosimama katikati ([Kukagua na kurekebisha](/features/doctor)).

## Usalama na hali maalum

- **Akaunti zinazoendeshwa.** Badiliko hukataliwa wakati Claude Code inaendeshwa kama mojawapo ya akaunti linazozihamisha, kwa sababu kipindi huendelea kuandika kwenye faili hizo, iwe ccam ilikianzisha au la (`claude` ya kawaida, IDE, vipindi vya chinichini). Ukaguzi hurudiwa kabla tu ya kuhifadhi. Kuondoka na kujiunga huathiri akaunti iliyotajwa pekee; kuacha `extensions` pia huandika upya njia katika orodha za plugins za kikundi, bila kubadilisha maana yake kwa akaunti nyingine. `--dry-run` bado huchapisha mpango.
- **Nakala rudufu.** Kila mpango hupata folda yake ya `.ccam-backup/<time>/` ndani ya folda ya akaunti. ccam haizifuti kamwe.
- **Viungo vyako mwenyewe.** Ikiwa njia tayari ni kiungo ulichokiunda mwenyewe, kwa mfano kinachoelekea kwenye hazina (repository) ya dotfiles, na kikundi kiko tupu, ccam hunakili lengo la kiungo kwenda kwenye kikundi na huhamishia kiungo chenyewe kwenye nakala rudufu. Lengo hilo haliguswi.
- **Folda zilizosajiliwa pale zilipo.** Akaunti iliyosajiliwa pale ilipo kwa `ccam import` (kama `~/.claude`) hubadilika pale pale, na `claude` ya kawaida nayo huona badiliko; mpango husema hivyo. Inapoacha kikundi, daima hubaki na nakala, hata kwa `--fresh`, na `ccam remove` huitoa kwenye vikundi vyake kwa njia hiyo kabla ya kuisahau akaunti. Wakati iko katika kikundi, faili zake zinazoshirikiwa hukaa katika folda ya kikundi; kwa hiyo ondoa akaunti (au iondoe kwenye vikundi) kabla ya kufuta `~/.local/share/ccam`.
- **Akaunti mbili katika folda moja.** Akaunti zinazoshiriki historia huandika kwenye faili zile zile. Akaunti ya pili inapoanza katika folda ambamo moja tayari inaendeshwa, ccam huonya na kuuliza.
- **Kuhariri kwa mkono.** Ikiwa `members` inaorodhesha jina ambalo si la akaunti, ccam hulipuuza na `ccam doctor` huliripoti. Majina `local`, `on`, `off` na `none` hayawezi kuwa majina ya vikundi.

## Zinazohusiana

- [Seva za MCP zinazoshirikiwa](/features/mcp)
- [Kunakili usanidi uliopo](/features/migrate)
- [Dashibodi](/features/dashboard)
- [Jinsi ccam inavyofanya kazi](/docs/how-it-works)
- [Marejeo ya amri](/docs/commands)
