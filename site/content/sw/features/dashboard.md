---
title: "Dashibodi"
description: "ccam kwenye terminal hufungua dashibodi ya skrini nzima: akaunti, vikundi, kanuni za folda, viendelezi na ukaguzi. Kila badiliko huonyesha mpango kwanza."
updated: 2026-11-29
order: 10
translation: machine
sourceHash: "6892c905c43c"
---

`ccam` ikiendeshwa bila hoja hufungua dashibodi ya skrini nzima, mradi standard input na output ni terminal; vinginevyo huchapisha `ccam list`. Dashibodi huonyesha kila akaunti pamoja na matumizi na vikundi vyake, na hufanya kazi zile zile za amri: kuanzisha, kuongeza, kuingia, kubadilisha vikundi, kuweka kanuni za folda, kuorodhesha vipindi vya chinichini, kukagua na kurekebisha. Ukianzisha akaunti au ukifungua kipindi cha chinichini, dashibodi hufungwa. Ukiongeza akaunti au ukiingia, huiachia terminal kwa muda mfupi, kisha hurudi.

```console
 ccam v0.14.0 · 3 accounts · 2 groups      ✔ default · ▸ this folder · • running

  Accounts   Agents   Groups   Folders   Extensions   Health    auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Mstari ulio chini ya majina ya vichupo hueleza kwa sentensi moja kichupo cha sasa ni cha nini. Kwenye terminal pana zaidi, kichupo cha Accounts huonyesha pia barua pepe ya kila akaunti. Kwenye kila kichupo, mwisho wa mstari wa vichupo huonyesha kama [`auto_switch`](/features/auto-switch) imewashwa (Linux na macOS; Windows huipuuza). Ikiwa imewashwa, kichupo cha Health huorodhesha kile inachohitaji bado: Claude Code 2.1.214 au mpya zaidi, na plugin ya ccam iliyowashwa katika kila akaunti inayoingia kwa usajili wa Claude.

Kila inapofunguliwa, dashibodi huuliza GitHub chinichini kama kuna toleo jipya la ccam. Fremu ya kwanza haisubiri jibu hilo, na ukiwa nje ya mtandao hakuna kinachoonyeshwa. Toleo jipya likiwepo, mstari ulio chini ya kichwa hulipendekeza:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` huuliza kwanza, kisha husasisha kama [`ccam update`](/features/update) inavyofanya: toleo huthibitishwa kwa checksum zake za SHA-256, kisha huwekwa mahali pa ccam kwa hatua moja. Dashibodi uliyomo bado ni toleo la zamani, kwa hiyo ifunge na uanzishe `ccam` tena. Sasisho lisipoweza kufanyika hapa, kwa mfano kwa ccam iliyosakinishwa kutoka kifurushi cha `.deb`, dashibodi huonyesha ushauri ule ule wa `ccam update` na huendelea kulipendekeza toleo hilo.

Fremu ya kwanza huchorwa kutoka `config.toml` pekee, kwa muda ulio chini sana ya ms 100; namba za matumizi hujazwa kadiri kila akaunti inavyojibu. Kila kikomo kina safu wima yake: dirisha la saa 5, dirisha la wiki la model zote, na dirisha la wiki la Fable peke yake; `-` humaanisha kwamba akaunti haina dirisha hilo. Safu wima huonyesha asilimia iliyotumika na muda uliobaki hadi dirisha lianze upya (`1h 40m`, `3d 6h`), na muda huo hupungua wakati dashibodi iko wazi. Terminal yenye upana wa takriban safu wima 94 au zaidi huchora pia upau kabla ya asilimia. Asilimia hugeuka manjano ikifika 80% na nyekundu ikifika 100%. `↻` huonyesha akaunti yenye uwekaji upya wa kikomo usiotumika bado, ambao `/limit-reset` ya Claude Code inaweza kuutumia. ccam hujua hili tu kutokana na kile Claude Code ilichohifadhi kwenye folda ya akaunti mara ya mwisho ilipoendeshwa humo ndani ya siku tatu. Kwa hiyo akaunti isiyo na alama hii bado inaweza kuwa nao, na dashibodi haiwezi kujua ni ngapi. Ukaguzi wa matumizi ukishindwa, thamani zilizo kwenye cache huonyeshwa kwa rangi hafifu. Dirisha ambalo Claude Code iliripoti kuwa limejaa huonyesha 100% hadi lianze upya. Tokeni ya ufikiaji iliyoisha muda huonyesha `⚠ token expired` kwa rangi hafifu (Claude Code huihuisha inapoanza tena, na kwa akaunti isiyoendeshwa `r` huihuisha papo hapo, kama `ccam usage --refresh` inavyofanya), ilhali `⚠ login expired` humaanisha kwamba akaunti inahitaji `ccam login`.

## Vichupo

| Kichupo | Kinachoonyesha | Vitufe |
| --- | --- | --- |
| Accounts | namba, jina, barua pepe, matumizi ya saa 5, ya wiki na ya Fable pamoja na muda hadi kila dirisha lianze upya, ilipotumika mwisho, vikundi; `✔` akaunti chaguo-msingi, `▸` akaunti ya folda hii, `•` inaendeshwa (hata Claude Code iliyoanzishwa bila ccam: `claude` ya kawaida, IDE, vipindi vya chinichini na daemon yake), `↻` ina uwekaji upya wa kikomo ambao haujatumika | hapa chini |
| Agents | orodha ile ile ya [`ccam agents`](/features/agents): vipindi vya chinichini na vipindi vilivyo wazi vya kila akaunti, pamoja na hali, folda na muda wa kuanza (hapa chini) | `enter` fungua (kama `ccam attach`), `x` simamisha, `r` pakia upya |
| Groups | kila kikundi, kile kinachoshiriki na akaunti zake, pamoja na akaunti zisizo katika kikundi chochote | `enter` hariri, `n` kipya, `e` badilisha jina, `x` ondoa |
| Folders | kanuni za [`ccam folder`](/features/folder) na ile inayotumika hapa, hata ukiwa umeifikia folda kupitia kiungo cha ishara (symbolic link); kanuni mpya huhifadhiwa viungo vikiwa vimefuatwa hadi njia halisi | `n` tumia akaunti hapa, `enter` badilisha, `x` ondoa |
| Extensions | kile ambacho [`ccam ext`](/features/ext) huonyesha: kila kiendelezi mara moja tu pamoja na vikundi kinakotoka, `off:` akaunti ambazo plugin haijawashwa ndani yake, seva za akaunti yenyewe zinazotumika kwa folda hii pekee, `This folder's project`, na matatizo yasiyohusu akaunti yoyote | `r` pakia upya |
| Health | ripoti ya [`ccam doctor`](/features/doctor), kisanduku kimoja kwa kila akaunti (hapa chini) | `f` rekebisha kisanduku kilichochaguliwa, `F` rekebisha vyote (`doctor --fix`), `↑`/`↓` hama kati ya visanduku |

`←`/`→` au `Tab` hubadili kichupo, na `?` huorodhesha vitufe vya kichupo cha sasa. `r` huonyesha upya matumizi bila kupitia cache fupi, huhuisha tokeni za ufikiaji zilizoisha muda, na hupakia upya vichupo vya Agents, Extensions na Health. `q` au `Esc` hufunga dashibodi. Kufunga husubiri uhuishaji ambao tayari umetumwa: huenda seva imeshabadilisha refresh token, na jibu lake pekee ndilo lenye taarifa za kuingia.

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
  Accounts   Agents   Groups   Folders   Extensions   Health    auto_switch off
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
