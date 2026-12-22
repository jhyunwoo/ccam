---
title: "Dashibodi"
description: "ccam kwenye terminal hufungua dashibodi ya skrini nzima: akaunti, vikundi, kanuni za folda, viendelezi na ukaguzi. Kila badiliko huonyesha mpango kwanza."
updated: 2026-12-22
order: 10
translation: machine
sourceHash: "0d72b4ad7953"
---

`ccam` ikiendeshwa bila hoja hufungua dashibodi ya skrini nzima, mradi standard input na output ni terminal; vinginevyo huchapisha `ccam list`. Dashibodi huonyesha kila akaunti pamoja na matumizi na vikundi vyake, na hufanya kazi zile zile za amri: kuanzisha, kuongeza, kuingia, kubadilisha vikundi, kuweka kanuni za folda, kuorodhesha vipindi vya chinichini, kukagua na kurekebisha. Ukianzisha akaunti au ukifungua kipindi cha chinichini, dashibodi hufungwa. Ukiongeza akaunti au ukiingia, huiachia terminal kwa muda mfupi, kisha hurudi.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Mstari ulio chini ya majina ya vichupo hueleza kwa sentensi moja kichupo cha sasa ni cha nini. Kwenye terminal pana zaidi, kichupo cha Accounts huonyesha pia barua pepe ya kila akaunti. Kwenye terminal yenye upana wa takriban safu wima 100 au zaidi, mwisho wa mstari wa vichupo huonyesha kwenye kila kichupo kama [`auto_switch`](/features/auto-switch) imewashwa (Linux na macOS; Windows huipuuza); [kichupo cha Settings](#the-settings-tab) huiwasha au kuizima. Ikiwa imewashwa, kichupo cha Health huorodhesha kile inachohitaji bado: Claude Code 2.1.214 au mpya zaidi, na plugin ya ccam iliyowashwa katika kila akaunti inayoingia kwa usajili wa Claude. Wakati [vipaumbele](/docs/account-selection#priority) vimewashwa, mstari wa vichupo huonyesha pia `priority on` pale penye nafasi, na kichupo cha Accounts huongeza safu wima ya `Prio` (`-` kwa kisicho na kipaumbele). Akaunti zinapochaguliwa kwa [mkakati](/docs/account-selection#choosing-by-usage) usiokuwa wa chaguo-msingi, mstari wa vichupo huutaja pale penye nafasi: `by weekly reset`, `by 5-hour reset` au `by balance`. Terminal nyembamba huondoa `priority on` kwanza, kisha mkakati.

Kila inapofunguliwa, dashibodi huuliza GitHub chinichini kama kuna toleo jipya la ccam. Fremu ya kwanza haisubiri jibu hilo, na ukiwa nje ya mtandao hakuna kinachoonyeshwa. Toleo jipya likiwepo, mstari ulio chini ya kichwa hulipendekeza:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` huuliza kwanza, kisha husasisha kama [`ccam update`](/features/update) inavyofanya: toleo huthibitishwa kwa checksum zake za SHA-256, kisha huwekwa mahali pa ccam kwa hatua moja. Dashibodi uliyomo bado ni toleo la zamani, kwa hiyo ifunge na uanzishe `ccam` tena. Sasisho lisipoweza kufanyika hapa, kwa mfano kwa ccam iliyosakinishwa kutoka kifurushi cha `.deb`, dashibodi huonyesha ushauri ule ule wa `ccam update` na huendelea kulipendekeza toleo hilo.

Fremu ya kwanza huchorwa kutoka `config.toml` pekee, kwa muda ulio chini sana ya ms 100; namba za matumizi hujazwa kadiri kila akaunti inavyojibu. Kila kikomo kina safu wima yake: dirisha la saa 5, dirisha la wiki la model zote, na dirisha la wiki la Fable peke yake; `-` humaanisha kwamba akaunti haina dirisha hilo. Safu wima huonyesha asilimia iliyotumika na muda uliobaki hadi dirisha lianze upya (`1h 40m`, `3d 6h`), na muda huo hupungua wakati dashibodi iko wazi. Terminal yenye upana wa takriban safu wima 94 au zaidi huchora pia upau kabla ya asilimia. Asilimia hugeuka manjano ikifika 80% na nyekundu ikifika 100%. `↻` huonyesha akaunti yenye uwekaji upya wa kikomo usiotumika bado, ambao `/limit-reset` ya Claude Code inaweza kuutumia. ccam hujua hili tu kutokana na kile Claude Code ilichohifadhi kwenye folda ya akaunti mara ya mwisho ilipoendeshwa humo ndani ya siku tatu. Kwa hiyo akaunti isiyo na alama hii bado inaweza kuwa nao, na dashibodi haiwezi kujua ni ngapi. Ukaguzi wa matumizi ukishindwa, thamani zilizo kwenye cache huonyeshwa kwa rangi hafifu. Dirisha ambalo Claude Code iliripoti kuwa limejaa huonyesha 100% hadi lianze upya.

Akaunti ambayo tokeni yake ya ufikiaji imeisha muda, kama hutokea baada ya saa chache bila matumizi, huonyesha kwanza thamani zake zilizo kwenye cache kwa rangi hafifu; wakati huo ccam huhuisha tokeni, kama [`ccam usage --refresh`](/features/usage#expired-logins) inavyofanya, kisha huonyesha thamani za sasa. Tokeni ikishindwa kuhuishwa, thamani hubaki hafifu, au `⚠ token expired` hafifu huonekana ikiwa hakuna thamani. Nje ya Keychain ya macOS, kwa mfano, ccam haihuishi taarifa za kuingia za akaunti inayoendeshwa. Folda ya akaunti nyingine ikiwa na taarifa zile zile za kuingia, ccam huzihuisha tu unapobonyeza `r`, kwa kuwa uhuishaji huifanya akaunti hiyo nyingine itolewe (logged out). `⚠ login expired` humaanisha kwamba akaunti inahitaji `ccam login`.

Kukiwa na akaunti mbili au zaidi, mstari ulio juu ya jedwali huonyesha ni kiasi gani cha vikomo vya akaunti zote kimetumika: kwa kila dirisha, wastani wa asilimia za akaunti zinazoliripoti, na akaunti iliyofikia kikomo ikihesabiwa kama 100%. `All accounts (2 of 3)` humaanisha kwamba akaunti moja haina data (bado inapakia, imetoka kwenye akaunti, au ni ya ufunguo wa API); Fable huhesabu akaunti zenye dirisha la Fable pekee. Kwenye terminal nyembamba kuliko takriban safu wima 75, mstari huu huonyesha asilimia bila upau, na chini ya takriban safu wima 62 huanza na `All (2 of 3)`. Akaunti zote zisipotosha kwenye skrini, mstari huu na vichwa vya safu wima hubaki juu yake, na `↑ 2 more` na `↓ 1 more` huhesabu akaunti zilizo nje ya mwonekano.

## Vichupo

| Kichupo | Kinachoonyesha | Vitufe |
| --- | --- | --- |
| Accounts | namba, jina, barua pepe, matumizi ya saa 5, ya wiki na ya Fable pamoja na muda hadi kila dirisha lianze upya, ilipotumika mwisho, vikundi; `✔` akaunti chaguo-msingi, `▸` akaunti ya folda hii, `•` inaendeshwa (hata Claude Code iliyoanzishwa bila ccam: `claude` ya kawaida, IDE, vipindi vya chinichini na daemon yake), `↻` ina uwekaji upya wa kikomo ambao haujatumika | hapa chini |
| Agents | orodha ile ile ya [`ccam agents`](/features/agents): vipindi vya chinichini na vipindi vilivyo wazi vya kila akaunti, pamoja na hali, folda na muda wa kuanza (hapa chini) | `enter` fungua (kama `ccam attach`), `x` simamisha, `r` pakia upya |
| Groups | kila kikundi, kile kinachoshiriki na akaunti zake, pamoja na akaunti zisizo katika kikundi chochote | `enter` hariri, `n` kipya, `e` badilisha jina, `x` ondoa |
| Folders | kanuni za [`ccam folder`](/features/folder) na ile inayotumika hapa, hata ukiwa umeifikia folda kupitia kiungo cha ishara (symbolic link); kanuni mpya huhifadhiwa viungo vikiwa vimefuatwa hadi njia halisi | `n` tumia akaunti hapa, `enter` badilisha, `x` ondoa |
| Extensions | kile ambacho [`ccam ext`](/features/ext) huonyesha: kila kiendelezi mara moja tu pamoja na vikundi kinakotoka, `off:` akaunti ambazo plugin haijawashwa ndani yake, seva za akaunti yenyewe zinazotumika kwa folda hii pekee, `This folder's project`, na matatizo yasiyohusu akaunti yoyote | `r` pakia upya |
| Sign-ins | seva za MCP ambazo kila akaunti bado inahitaji kuingia kwazo, pamoja na kiungo cha kuingia na hali yake (hapa chini) | `enter` fungua kiungo, `o` fungua viungo vyote vinavyosubiri, `p` bandika redirect URL, `x` ruka, `r` kagua tena |
| Health | ripoti ya [`ccam doctor`](/features/doctor), kisanduku kimoja kwa kila akaunti (hapa chini) | `f` rekebisha kisanduku kilichochaguliwa, `F` rekebisha vyote (`doctor --fix`), `↑`/`↓` hama kati ya visanduku |
| Settings | kama [vipaumbele](/docs/account-selection#priority) vimewashwa, jinsi [akaunti zinavyochaguliwa kwa matumizi](/docs/account-selection#choosing-by-usage) na kama [`auto_switch`](/features/auto-switch) imewashwa (hapa chini) | `↑`/`↓` hama, `enter` washa au zima, au chagua |

`←`/`→` au `Tab` hubadili kichupo, na `?` huorodhesha vitufe vya kichupo cha sasa. `r` huonyesha upya matumizi bila kupitia cache fupi, huhuisha tokeni za ufikiaji zilizoisha muda, na hupakia upya vichupo vya Agents, Extensions, Sign-ins na Health. `q` au `Esc` hufunga dashibodi. Kufunga, au kuanzisha akaunti, husubiri uhuishaji ambao tayari umetumwa: huenda seva imeshabadilisha refresh token, na jibu lake pekee ndilo lenye taarifa za kuingia.

## Vitufe kwenye kichupo cha Accounts

| Kitufe | Kinachofanya |
| --- | --- |
| `Enter` | Anzisha Claude Code kama akaunti iliyochaguliwa |
| `1`–`9` | Nenda kwenye akaunti yenye namba hiyo; kwa akaunti ya 12 andika `1` `2` haraka. Kuanzisha ni kwa `Enter` tu |
| `↑`/`↓`, `k`/`j` | Sogea juu au chini |
| `n` | Anzisha akaunti ambayo [`ccam next --auto`](/features/next) ingeichagua ([jinsi inavyochagua](/docs/account-selection#choosing-by-usage)) |
| `o` | Anzisha kwa chaguo: `--continue`, `--resume`, hoja nyingine, au uendeshaji wa majaribio (dry run) |
| `u` | Maelezo ya matumizi: madirisha ya saa 5, ya wiki na ya model pamoja na nyakati zake za kuanza upya, kama akaunti ina uwekaji upya wa kikomo ambao haujatumika, na namba zinatoka wapi |
| `a` | Ongeza akaunti (kwa msaidizi wa usanidi ulioelezwa hapa chini) |
| `l` | Ingia tena |
| `s` | Chagua vikundi vya akaunti |
| `d` | Ifanye akaunti chaguo-msingi |
| `f` | Itumie katika folda ya sasa |
| `e` | Ibadilishe jina |
| `c` | Weka au ondoa amri yake ya njia fupi |
| `p` | Weka [kipaumbele](/docs/account-selection#priority) chake: 1 au zaidi, namba ndogo hutumika kwanza; acha tupu kwa kutokuwa nacho. Vipaumbele huhesabiwa tu vikiwa vimewashwa kwenye [kichupo cha Settings](#the-settings-tab) |
| `x` | Iondoe (huuliza kwanza, huku No ikiwa imechaguliwa) |

## Kichupo cha Health

Unapofungua kichupo cha Health, huendesha ukaguzi wa [`ccam doctor`](/features/doctor) na huchora mwonekano ule ule: mstari wa kwanza wenye alama ya kila akaunti, kisha kisanduku kimoja kwa kila akaunti. Kila mstari ndani ya kisanduku ni eneo moja lililokaguliwa, kuanzia `Folder`, `Login` na `Share links`, na kila mmoja una alama: `✔` sawa, `ℹ` taarifa, `⚠` onyo au `✘` hitilafu. Hivyo unaona papo hapo ni akaunti ipi yenye tatizo na tatizo liko wapi. Matokeo yasiyohusu akaunti yoyote huwekwa kwenye kisanduku cha `General`.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` hukupeleka kutoka kisanduku kimoja hadi kingine, na kisanduku kilichochaguliwa huwa na mpaka wa rangi ya msisitizo. `f` hurekebisha kisanduku kilichochaguliwa pekee, kwa njia ile ile ya `ccam doctor --fix`: kwenye kisanduku cha akaunti hurekebisha akaunti hiyo peke yake, na kwenye kisanduku cha `General` hurekebisha matokeo yasiyohusu akaunti yoyote (njia za plugins na njia fupi). Akaunti nyingine zote hukaguliwa tena tu. Huuliza kwanza (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), na kisanduku kisicho na cha kurekebisha husema tu `nothing to repair in <name>`. `F` hurekebisha kila kitu kwa pamoja, kama `ccam doctor --fix`, na `r` hukagua tena.

## Kichupo cha Agents

Kichupo cha Agents huonyesha kile ambacho [`ccam agents`](/features/agents) huchapisha: vipindi vya chinichini na vipindi vilivyo wazi vya kila akaunti, pamoja na akaunti inayomiliki kila kipindi. Huiuliza Claude Code ya kila akaunti kwa wakati mmoja (`claude agents --json`, kila moja ikisubiriwa kwa muda usiozidi sekunde 15) unapofungua kichupo kwa mara ya kwanza, unapobonyeza `r`, baada ya kusimamisha kipindi na baada ya usanidi kubadilika. Hadi zote zijibu, kichupo husema `Asking every account's Claude Code for its sessions…`.

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` ni hali ya kipindi cha chinichini na kile mchakato wake unachofanya, au `open` kwa kipindi shirikishi, kama katika `ccam agents`. Akaunti isipoweza kuulizwa, mstari wa `✘` chini ya orodha huonyesha kile Claude Code ilichosema, kama kwa `lab` hapo juu, ambayo mwonekano wake wa agents (agent view) umezimwa. Vipindi vya chinichini vilivyokwisha haviorodheshwi (`ccam agents --all` huviorodhesha). Akaunti zote zikiwa zimejibu na hakuna hata moja yenye kipindi, kichupo husema ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` Kwenye terminal nyembamba, kichupo huondoa `Started`, kisha `Name`, kisha `Folder`, na hufupisha njia ndefu za folda kuanzia kushoto.

`Enter` kwenye kipindi cha chinichini hufunga dashibodi na hufungua kipindi hicho katika terminal hii kama akaunti yake, kwa namna ile ile ya `ccam attach <id>`. Dashibodi hairudi (ndani ya Claude Code, `←` hukupeleka kwenye mwonekano wake wa agents na `Ctrl+Z` kwenye shell). Kipindi kilicho wazi hakina ID, kwa hiyo `Enter` na `x` husema tu kwamba kipindi cha chinichini kinahitajika. `x` huuliza kwanza, huku `No, keep it` ikiwa imechaguliwa: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Ukikubali, ccam huendesha `claude stop <id>` kama akaunti hiyo, husema ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` au sababu ya kushindwa, kisha husoma orodha upya.

## Kichupo cha Sign-ins

Kila akaunti huhifadhi taarifa zake yenyewe za kuingia kwenye seva za MCP, kwa hiyo seva inayopakiwa na akaunti tano huhitaji kuingia mara tano. Kichupo cha Sign-ins huorodhesha kuingia huko kote kwenye skrini moja na hukuanzishia. Unapofungua kichupo, na unapobonyeza `r`, ccam huendesha `claude mcp list` kama kila akaunti kwa wakati mmoja katika folda ya sasa, kila moja ikisubiriwa kwa muda usiozidi sekunde 60, na huchukua seva ambazo huripotiwa kama `Needs authentication`: seva za akaunti yenyewe, seva za mradi wa folda zilizoidhinishwa, seva za plugins na connectors za claude.ai. Seva ambazo akaunti huzipata kutoka kwa kikundi tu, kikundi hicho kikiwa na mpangilio wa chaguo-msingi `mcp_strategy = "flag"`, haziorodheshwi, kwa sababu ccam huzikabidhi kwa Claude Code inapoanzisha kipindi tu, na `claude mcp list` na `claude mcp login` hazizioni. Seva za kikundi zilizonakiliwa ndani ya `.claude.json` ya akaunti, kwa `mcp_strategy = "sync"` au kwa ajili ya Remote Control, huorodheshwa ([kushiriki MCP](/features/mcp#how-it-works)).

Mistari hujitokeza kadiri kila akaunti inavyojibu, chini ya `Checking 3 accounts…`. Akaunti zote zikishajibu, ccam huendesha `claude mcp login <server> --no-browser` kama akaunti ya kila mstari, sita kwa wakati mmoja; mistari mingine huonyesha `queued` hadi nafasi ipatikane.

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Kila kiungo ni hyperlink ya terminal, ambayo terminal nyingi huifungua kwa Ctrl+click au Cmd+click. `Enter` hufungua kiungo kilichochaguliwa kwenye kivinjari, na `o` huuliza kwanza, kisha hufungua viungo vyote vinavyosubiri; ccam haifungui kichupo cha kivinjari yenyewe. Claude Code husubiri kivinjari kwa dakika tano, na hali ya mstari huonyesha muda huo ukipungua. Muda ukiisha, ccam huanzisha kuingia upya na mstari hupata kiungo kipya, mradi dashibodi ibaki wazi.

Baada ya kuidhinisha kwenye kivinjari, mstari hubadilika kuwa `✓ signed in`. ccam hutambua hili kutokana na tokeni ambayo akaunti imehifadhi, si kutokana na jinsi kuingia kulivyoisha. Kuingia hubatilisha kwanza tokeni iliyopo ya seva, kwa hiyo ccam huanzisha kuingia kwa seva ambayo akaunti haina tokeni yake tu, na hukagua hilo tena kabla ya kila uanzishaji; isipoweza kusoma taarifa za kuingia za akaunti, mstari hushindwa badala yake. Seva ambayo akaunti tayari ina tokeni yake kabla ccam haijaanzisha kuingia kokote kwa ajili yake, kama vile anwani ya seva imebadilika tangu tokeni ilipohifadhiwa, haipati kiungo: mstari wake unasema `has a token already; sign in again with /mcp in Claude Code`.

Mstari ulioshindwa huonyesha `✗` na sentensi moja inayoeleza sababu. Muda kuisha mara tatu mfululizo, kila mara chini ya dakika mbili na nusu tangu kuanza, pia humaliza mstari kwa njia hii. `x` huruka kuingia huko hadi ukaguzi unaofuata, na `r` hukagua kila akaunti tena na kuanzisha upya mistari iliyoshindwa na iliyorukwa.

Connector ya claude.ai huja pamoja na akaunti ya Claude, kwa hiyo akaunti zilizo akaunti moja ya Claude hushiriki mstari mmoja wa connector. Kiungo chake huingia kwa akaunti yoyote ya claude.ai ambayo kivinjari kimeingia nayo wakati huo, kwa hiyo mstari husema ipi itumike (`sign in to claude.ai as me@work.example first`), na `o` huacha viungo vya connectors: fungua kila kimoja kwa `Enter`. ccam haiwezi kuona kuingia kwa connector kukikamilika. Hali hubadilika kutoka `open link` kuwa `opened` mara `Enter` inapokuwa imekifungua, ukaguzi unaofuata hauorodheshi tena connector iliyokwisha kuingia, na connector hufanya kazi kuanzia Claude Code itakapoanza tena.

Kwenye mashine unayoifikia kupitia SSH, kivinjari huendeshwa kwenye kompyuta nyingine. Baada ya kuidhinisha, kivinjari huenda kwenye anwani ya `http://localhost:…/callback?code=…&state=…` ambayo haifunguki, na kichupo husema `On a remote machine, press p and paste the address from the browser after approving.` `p` hupokea anwani hiyo na kuipitisha kwa kuingia kunakosubiri. ccam hukagua kwanza kwamba anwani hiyo ni ya kiungo cha sasa cha mstari uliochaguliwa, na hukataa anwani ya mstari mwingine au ya kiungo kilichoisha muda kwa `this redirect URL belongs to another sign-in or an expired link`. Connector haina anwani ya kubandika.

Michakato ya kuingia huendelea unapotazama vichupo vingine. Husimama dashibodi inapofungwa, hata inapokabidhi terminal ili kuongeza akaunti au kuingia. Akaunti ambayo haikuweza kukaguliwa hupata mstari chini ya orodha, kama `could not check: claude mcp list did not finish within 1m0s`. Kusipokuwa na kinachohitaji kuingia, kichupo husema `Every account is signed in to every MCP server it loads.`

## Kichupo cha Settings

Kichupo cha Settings huhifadhi chaguo zinazotumika kwa akaunti zote, si kwa akaunti moja. `↑`/`↓` husogeza kati ya mistari yake sita, na `Enter` hubadilisha mstari uliochaguliwa. Kila badiliko huhifadhiwa kwenye `config.toml` papo hapo, na mstari wa hali husema kilichobadilika.

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` huwasha au huzima `use_priority`. Namba ya akaunti huwekwa kwa `p` kwenye kichupo cha Accounts, na namba hizo huhesabiwa tu wakati mpangilio huu umewashwa ([Kipaumbele](/docs/account-selection#priority)). Mstari wa hali husema `priority is on: the lowest number with room goes first` au `priority is off: accounts are chosen by usage alone`.
- Mistari minne iliyo chini ya `Choose accounts by` ni [mikakati](/docs/account-selection#choosing-by-usage), na ule wenye alama ndio unaotumika. `Enter` kwenye mstari mwingine huuchagua na kuuhifadhi kama `auto_strategy`: `Most room now` ni `headroom`, `Weekly reset soonest` ni `expiring-weekly`, `5-hour reset soonest` ni `expiring` na `Even weekly use` ni `balance`. Kwa kuwa `headroom` ndiyo chaguo-msingi, kuchagua `Most room now` huondoa `auto_strategy` kwenye faili. Mstari wa hali husema, kwa mfano, `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` kwenye mstari wenye alama haiandiki chochote. `config.toml` ikiwa na `auto_strategy` ambayo ccam haiijui, hakuna mstari wenye alama, na kuchagua mstari wowote huibadilisha.
- `auto_switch` huwasha au huzima mpangilio wa jina hilo (Linux na macOS). `Enter` huuzima papo hapo. Kuuwasha huuliza kwanza, kwa sababu huhamisha vipindi vyako kati ya akaunti, na kama hilo linaendana na masharti ya Anthropic ni uamuzi wako ([maelezo](/features/auto-switch#anthropic-s-terms)). Hutumika kwa vipindi vitakavyoanza baada ya hapo. Windows huupuuza mpangilio huo: mstari hufifishwa na husema `ignored on Windows`, na `Enter` husema hivyo na haihifadhi chochote.

## Kubadilisha vikundi

Kwenye kichupo cha Groups, `Enter` hufungua kihariri: vipengele viko upande wa kushoto na akaunti upande wa kulia; `Tab` hubadili upande na `Space` huwasha au huzima. Kipengele ambacho mojawapo ya akaunti tayari inakipata kutoka kikundi kingine hufifishwa pamoja na sababu yake, vivyo hivyo akaunti ambayo ingepata kipengele kimoja mara mbili. Kipengele kinaweza kutoka kwenye kikundi kimoja tu. `Enter` huonyesha mpango:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Faili ikitofautiana na nakala ya kikundi, ccam huuliza kwanza ufanye nini (kubaki na ya kikundi, kutumia yako au kuziunganisha). Kisha badiliko huendeshwa chinichini kwa msimbo ule ule wa [`ccam group`](/features/share): usanidi huhifadhiwa kwanza, data ya kila akaunti huhamishwa kwa mpangilio, na faili asili huhamishiwa `.ccam-backup/`. Akaunti inayoacha kushiriki MCP hubaki na seva za kikundi ndani ya `.claude.json` yake.

Badiliko ambalo lingehamisha data ya akaunti inayoendeshwa hukataliwa, na ccam hutaja jina la akaunti hiyo, hata kama akaunti ilianzishwa wakati mpango ulikuwa bado wazi. Mpango uliopitwa na wakati kwa sababu mchakato mwingine wa ccam ulibadilisha vikundi hukataliwa kwa ujumbe `the groups changed while this plan waited; nothing was moved, make the change again`. Mchakato mwingine wa ccam ukiwa unabadilisha vikundi, badiliko jipya, kubadilisha jina au kuondoa akaunti husema `another ccam process is changing the groups right now`. Baada ya badiliko lililosimama nusu njia, vitendo hivyo husubiri hadi badiliko hilo likamilishwe kwa `F` kwenye kichupo cha Health (au kwa `ccam doctor --fix`).

## Kuongeza akaunti

`a` hufungua msaidizi wa usanidi (wizard) ule ule ambao `ccam add` hutumia kwenye terminal:

1. Jina la akaunti.
2. Jinsi inavyoingia: kwa usajili wa Claude sasa hivi (kwenye kivinjari), kwa [ufunguo wa API](/features/api), au kwa usajili wa Claude baadaye.
3. Kwa ufunguo wa API: mahali ambapo ccam husoma ufunguo kila inapoanzisha akaunti (`env:NAME` au `command:COMMAND`), endpoint, jinsi ufunguo unavyotumwa, na model.
4. Vikundi vya kujiunga navyo, huku `default` ikiwa imeteuliwa (kama bado hakuna kikundi, kile ambacho kikundi cha `default` kitashiriki).
5. Amri ya njia fupi, ukiitaka.
6. Muhtasari wa kuthibitisha.

`Esc` hurudi hatua moja nyuma, na kwenye hatua ya kwanza hufunga msaidizi wa usanidi.

## Kuondoa akaunti

`x` huuliza kabla ya kufanya chochote, huku No ikiwa imechaguliwa, na hueleza kuondoa kutafanya nini: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Akaunti ya ufunguo wa API haina taarifa za kuingia za kubatilisha, na ikiwa akaunti nyingine inatumia taarifa zile zile za kuingia, ccam haitoki kwenye akaunti hiyo. Akaunti iliyosajiliwa pale ilipo (imported) hubaki na folda yake: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Rangi

Rangi hufuata majukumu ya rangi katika kiolesura cha terminal cha Claude Code, ili ccam ionekane inaendana nayo. Kila kikundi hupata rangi inayotokana na jina lake. ccam huiuliza terminal rangi ya mandharinyuma yake, kisha huchagua mandhari ya mwanga au ya giza. Unaweza kuchagua mandhari mwenyewe juu kabisa ya `config.toml`, kabla ya `[[group]]`, `[[profile]]` au `[[folder]]` ya kwanza:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Mandhari za `-daltonized` ni kwa ajili ya watu wasioweza kutofautisha rangi nyekundu na kijani, na mandhari za `-ansi` hutumia rangi 16 za terminal yenyewe. `NO_COLOR` huzima rangi.

## Kunakili kilichoongezwa kwenye ~/.claude

Baadhi ya zana husakinisha skills, plugins, hooks au seva za MCP kwenye `~/.claude` na `~/.claude.json`, ambako `claude` ya kawaida huzisoma lakini akaunti za ccam hazizisomi. Dashibodi inapofunguliwa, ccam hulinganisha faili hizo na ilichoona mara ya mwisho, chinichini. Kitu kipya kikiweza kuzifikia akaunti, huuliza mara moja, wakati hakuna dirisha jingine lililofunguliwa:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` huvinakili. Kila kipengele huenda kwenye kikundi kinachokishiriki, hivyo wanachama wake wote hukipata mara moja, na kwenye folda ya kila akaunti isiyopata kipengele hicho kutoka kwa kikundi chochote. Mstari wa hali husema ni akaunti zipi zilikipata.
- `2` huandika kile `~/.claude` inachokishikilia sasa na haunakili chochote: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` hufunga dirisha na haandiki chochote, hivyo dashibodi inayofuata huuliza tena.

Mara ya kwanza, ccam haina rekodi bado, kwa hiyo dirisha hupewa kichwa `Copy from ~/.claude` na huorodhesha ambacho `~/.claude` ina na akaunti hazina. Kama hakuna kitakachobadilika, dashibodi haiulizi chochote.

Kinachonakiliwa: `settings.json`, `keybindings.json`, `CLAUDE.md`, folda `agents`, `commands`, `skills`, `plugins`, `output-styles` na `rules`, pamoja na seva za MCP za mtumiaji za `~/.claude.json`: vipengele ambavyo [kikundi](/features/share) kinaweza kushiriki, bila historia ya mazungumzo. Haifuti kilichoondolewa kwenye `~/.claude`, na huacha nje `hooks/`, `skills/synced/` na tokeni za kuingia.

- Faili ambayo akaunti iliibadilisha hubaki kama ilivyo. ccam huibadilisha faili tu wakati nakala ya akaunti bado ni ile ambayo ccam iliiona mwisho katika `~/.claude`; vinginevyo mstari wa hali humalizika kwa `1 file differs in the accounts and stays as it is`. `settings.json` na `keybindings.json` huunganishwa badala yake: funguo mpya huongezwa na thamani za akaunti yenyewe hushinda. Njia zilizo katika rejista za plugin huelekezwa kwenye folda ya kikundi au ya akaunti.
- Marketplace ya plugin (`plugins/marketplaces/<name>`) ni checkout moja, kwa hiyo ccam huisasisha yote au haigusi kabisa: tu wakati akaunti bado ina yote kama ccam ilivyoiona mwisho katika `~/.claude`. Akaunti ikibadilisha faili yoyote yake, marketplace nzima hubaki kama akaunti ilivyo; akaunti ikikosa marketplace ambayo ccam iliiona hapo awali, hakuna sehemu yake inayonakiliwa. Marketplace mpya katika `~/.claude` hufikia kila akaunti.
- Faili inayobadilishwa au kuunganishwa hunakiliwa kwanza kwenye `.ccam-backup/<time>/` katika folda ya kikundi hicho au ya akaunti hiyo.
- `.claude.json` ya akaunti inayoendeshwa haiandikwi wakati Claude Code inaweza kuiandika pia: seva zake za MCP husubiri, mstari wa hali husema `MCP servers wait until no session runs in side`, na dashibodi inayofuata baada ya kipindi kuisha huuliza tena.
- `~/.claude` na `~/.claude.json` husomwa tu. ccam huweka rekodi yake katika `~/.local/state/ccam/claude-home.json`.

## Usalama na hali maalum

- Dashibodi huendesha msimbo ule ule wa amri, kwa hiyo kila kanuni inazingatiwa: mpango kabla data haijahamishwa, kukataa kugusa akaunti zinazoendeshwa, nakala rudufu, na tokeni za kuingia ambazo haziondoki kamwe kwenye akaunti yake.
- Dashibodi haina uendeshaji wa majaribio (dry run): `ccam --dry-run` bila jina huchapisha jinsi akaunti ya folda hii ingeanzishwa, na `o` kwenye akaunti hutoa uendeshaji wa majaribio wa uanzishaji huo mmoja.
- Terminal hurudishwa katika hali yake ya kawaida kabla Claude Code haijaanza au ukurasa wa kuingia haujafunguka.
- Skrini ikiwa ndogo mno kwa kidirisha, safu za kichupo huondolewa kwanza; mistari mirefu hukatwa kwa `…` badala ya kuhamia mstari unaofuata. Kwenye skrini fupi, mistari mitupu na maelezo ya kichupo huondolewa baadaye, ili mstari wa vidokezo vya vitufe uendelee kuonekana. Chini ya safu wima 40 au mistari 8, dashibodi huonyesha tu `Too small: ccam needs 40x8 (now 36x7)`.
- Ukibonyeza `Ctrl+C` katikati ya badiliko, uondoaji wa akaunti, sasisho au urekebishaji, ccam husubiri kazi hiyo ikamilike: mstari wa hali husema `ccam quits when it is done.`
- Baada ya `U` kusasisha ccam, pendekezo la toleo jipya halirudi tena dashibodi inaporudi kutoka kuongeza akaunti au kuingia.

## Zinazohusiana

- [Kushiriki kati ya akaunti](/features/share)
- [Kubadili akaunti](/features/launch)
- [Kuongeza akaunti](/features/accounts)
- [Matumizi ya kila akaunti](/features/usage)
