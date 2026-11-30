---
title: "Kukagua na kurekebisha"
description: "Kagua viungo vya kushiriki, ruhusa za faili, taarifa za kuingia na toleo la Claude Code kwa ccam doctor, na urekebishe kilicho salama kwa ccam doctor --fix."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` hukagua usakinishaji wako wa ccam: programu ya Claude Code, folda ya kila akaunti pamoja na taarifa zake za kuingia na viungo vyake vya kushiriki, seva za MCP zinazoshirikiwa, endpoint ya matumizi na amri zako za njia fupi. `ccam doctor --fix` hurekebisha kile kinachoweza kurekebishwa bila kupoteza data, na kabla ya kuondoa faili yoyote mahali pake, huihamishia kwenye folda ya nakala rudufu. Iendeshe pale `ccam <name>` inaposimama kwa sababu ya tatizo la kiungo cha kushiriki, baada ya kurejesha faili kwa mkono, au baada ya kusasisha Claude Code.

## Jinsi ya kutumia

### Kukagua kila kitu

```sh
ccam doctor
```

`ccam doctor` huendesha kila ukaguzi bila kubadilisha chochote, na haipokei hoja. Mstari wa kwanza huonyesha alama ya kila akaunti kwa pamoja, ili uone matatizo yalipo kabla ya kusoma kitu kingine. Chini yake kila akaunti hupata kisanduku chake, na matokeo yasiyohusu akaunti yoyote (Claude Code, vigezo vya mazingira, plugins, seva za MCP, njia fupi, kanuni za folda, vikundi na mipangilio, `auto_switch`) huwekwa kwenye kisanduku cha `General`. Kichwa cha kisanduku huonyesha alama mbaya zaidi ya akaunti na idadi ya matatizo yake. Kila mstari ndani yake ni eneo moja lililokaguliwa, daima `Folder`, `Login` na `Share links` kwa mpangilio huo, kisha mengine yoyote. Kila eneo lina alama: `✔` sawa, `ℹ` taarifa, `⚠` onyo, `✘` hitilafu. Folda isiyo na tatizo lolote huonyesha `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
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

`ccam doctor --fix` repairs what it can.
```

Kwenye terminal, visanduku hulingana na upana wa terminal, ujumbe mrefu huendelea kwenye mstari unaofuata, na rangi za terminal yenyewe hutumika (`NO_COLOR` huzizima). Kisanduku hakiwi chembamba kuliko safu wima 29, kwa hiyo hakuna neno linalokatwa kwenye terminal nyembamba. Matokeo yakipelekwa kwenye pipe au faili, hayana rangi, na hakuna ujumbe unaogawanywa wala unaokatwa, hivyo `ccam doctor | grep settings.json` hupata mstari mzima; katika hali hiyo kila kisanduku huwa na upana wa mstari mrefu zaidi. Kichupo cha Health cha dashibodi huonyesha visanduku hivyo hivyo.

Msimbo wa kutoka (exit code) ni `1` ikiwa angalau tokeo moja la `✘` limebaki bila kurekebishwa, na `0` vinginevyo. Maonyo na taarifa kamwe hayafanyi uendeshaji ushindwe. Uendeshaji ukishindwa bila `--fix`, ccam humalizia kwa mstari mtupu na `` `ccam doctor --fix` repairs what it can. ``. Usanidi usioweza kupakiwa nao humalizika kwa `1` na hitilafu inayoanza na `ccam:`.

### Kurekebisha kilicho salama kurekebisha

```sh
ccam doctor --fix
```

`--fix` huendesha ukaguzi ule ule, kisha hurekebisha kile kinachowezekana bila kupoteza data: faili inazozibadilisha huhamishiwa kwanza kwenye folda ya nakala rudufu, na kila aina ya urekebishaji imeorodheshwa chini ya [Jinsi inavyofanya kazi](#how-it-works). Kila tokeo lililorekebishwa huishia kwa `→ fixed` na halihesabiwi tena kuwa tatizo:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Kuona urekebishaji mapema

```sh
ccam --dry-run doctor --fix
```

Kwa `--dry-run`, ccam huendesha kila ukaguzi lakini hairekebishi chochote, hata ukiongeza `--fix`. Huchapisha matokeo ya `ccam doctor` na huongeza kile ambacho `--fix` ingeweka kando:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Jinsi inavyofanya kazi

Ukaguzi huendeshwa kwa mpangilio usiobadilika, na matokeo huonekana katika kisanduku kimoja kwa kila akaunti. ccam hupakia `~/.config/ccam/config.toml` na huendesha ukaguzi; kila tokeo hutaja akaunti linayohusu na eneo lililokaguliwa, na ccam hupanga matokeo hayo katika visanduku. Uendeshaji wa majaribio (dry run) haurekebishi chochote kamwe, hata ukiwa na `--fix`.

<!-- motion:doctor-checks -->

Sehemu ya katikati huendeshwa mara moja kwa kila akaunti. Hizi ndizo hatua za ukaguzi, na kile ambacho `--fix` hufanya katika kila moja:

1. **Toleo la Claude Code**. Hutafuta programu ya `claude` kama uanzishaji unavyofanya na huendesha `claude --version`. Programu isiyopatikana, `claude_bin` isiyo faili inayoweza kuendeshwa, au `--version` inayoshindwa ni hitilafu. Hakuna urekebishaji.
2. **Taarifa za kuingia kwenye mazingira**. Huonya ikiwa `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` au `ANTHROPIC_AUTH_TOKEN` imewekwa: kila akaunti inayoanzishwa kutoka shell hiyo huirithi, na Claude Code huipa kipaumbele kuliko taarifa za kuingia za akaunti yenyewe. Hakuna urekebishaji; iondoe mwenyewe.
3. **Folda**. Folda ya akaunti isiyokuwepo ni hitilafu na humaliza ukaguzi wa akaunti hiyo. Ruhusa zenye biti yoyote ya group au other ni onyo; `--fix` huendesha `chmod 0700`. `~/.claude` iliyosajiliwa pale ilipo yenye `.claude.json` yake yenyewe kando ya `~/.claude.json` ni taarifa: katika hali hiyo `ccam main` na `claude` ya kawaida kila moja huhifadhi taarifa zake za kuingia na seva zake za MCP. Windows haina biti za ruhusa, kwa hiyo huko ukaguzi huu na ukaguzi wa `0600` ulio hapa chini huachwa; folda iliyo ndani ya wasifu wako wa mtumiaji hulindwa na orodha yake ya ufikiaji.
4. **Faili ya taarifa za kuingia**. `.credentials.json` hukaguliwa kwa `lstat`. Kiungo cha ishara (symlink) ni hitilafu, kwa sababu kila akaunti lazima iwe na tokeni yake, na hakirekebishwi. Ruhusa tofauti na `0600` ni onyo; `--fix` huendesha `chmod 0600`.

   Kisha taarifa za kuingia husomwa (kwenye macOS, kutoka Keychain kwanza). Taarifa za kuingia zisipokuwepo, au faili ya kuingia isiyo na taarifa ndani yake, ni onyo linalokuelekeza kwa `ccam login <name>`. Refresh token iliyoisha muda, au taarifa za kuingia ambazo Claude Code ilizifuta baada ya seva kuzikataa, ni hitilafu `` login expired → `ccam login <name>` ``; tokeni ya ufikiaji iliyoisha muda huripotiwa kama taarifa tu, kwa sababu Claude Code huihuisha katika uanzishaji unaofuata. Taarifa za kuingia zilizohifadhiwa katika Windows Credential Manager nazo huripotiwa kama taarifa, kwa sababu ccam haiwezi kuzisoma. Taarifa halali za kuingia huonyesha barua pepe ambayo folda imeingia nayo sasa, pamoja na mpango (`login valid (dev@company.com, Claude Team · Acme)`). Hakuna hata moja kati ya haya linalorekebishwa; `ccam login --expired` hukuongoza kuingia upya kwenye kila akaunti inayohitaji.
5. **Viungo vya kushiriki**. Hulinganisha kila njia ambayo kipengele kinaweza kushiriki na vikundi vya akaunti, kwa kutumia `lstat` na `readlink` pekee. Huripoti aina tano: kiungo kinachokosekana, kiungo kinachoelekea mahali pengine, faili halisi mahali panapostahili kiungo, kiungo kilichobaki cha kipengele ambacho sasa ni cha akaunti peke yake, na kiungo sahihi kinachoelekea folda ya kikundi isiyokuwepo (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; uanzishaji haukagui hili). Kiungo kinachokosekana na folda ya kikundi isiyokuwepo ni maonyo, aina nyingine ni hitilafu.

   Unakili wa kurudisha data kutoka kwenye kikundi uliosimama nusu njia pia huripotiwa: `--fix` huweka mahali pake nakala kamili iliyoandaliwa, lakini ikiwa uanzishaji umeunda upya njia hiyo tangu wakati huo, hutaja folda yenye nakala kamili ili ushughulikie jambo hilo mwenyewe. Njia zilizoongezwa kwenye kipengele katika toleo la baadaye la ccam (`file-history/`, `tasks/` na `paste-cache/` kwa historia, `keybindings.json` kwa mipangilio) ni onyo tu wakati akaunti bado ina nakala yake yenyewe: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Uanzishaji hausimami kwa sababu ya njia hizo.
6. **Maingizo yasiyojulikana**. Huorodhesha majina yaliyo katika ngazi ya juu ya folda ya akaunti ambayo ccam haiyajui, kama kidokezo kwamba mpangilio wa folda wa Claude Code umebadilika. Ni taarifa tu.
7. **Njia za plugins**. Rejista za plugins (`installed_plugins.json`, `known_marketplaces.json`) huhifadhi njia kamili (absolute paths). Katika `plugins/` ya kila kikundi, njia zinazopitia folda ya akaunti moja huvunjika akaunti hiyo ikiondolewa au ikibadilishwa jina. `--fix` huziandika upya ili zielekee folda ya kikundi, kwa uandishi mmoja usiogawanyika wa faili ya rejista.
8. **Seva za MCP**. Hupakia `mcp.json` ya kila kikundi mara moja tu. Faili isiyoweza kusomwa ni hitilafu; seva yenye ufafanuzi batili ni onyo. Seva zilizo katika `~/.claude.json` ya `claude` ya kawaida ambazo hakuna akaunti inayozipakia ni onyo linalotaja amri `ccam migrate --mcp` inayozinakili (pamoja na `--group <a|b>` ikiwa vikundi kadhaa vinashiriki MCP). Seva ambazo akaunti moja tu ya kikundi inazo ni taarifa, pamoja na amri `ccam mcp import` inayozishiriki. Akaunti ambayo haijaingia kwenye seva za MCP ambazo akaunti nyingine zimeingia hupata onyo la kuingia kwa `/mcp` (ccam kamwe hainakili kuingia kwa seva hizo). Hakuna urekebishaji.
9. **Muundo wa jibu la matumizi**. Huuliza endpoint ya matumizi, bila kutumia cache, kwa akaunti moja baada ya nyingine hadi moja ijibu, ndani ya muda mmoja wa kusubiri usiozidi sekunde 4. Kwa `usage_source = "claude"`, badala yake huiuliza Claude Code kwa akaunti moja. Jibu lisipoweza tena kuchanganuliwa, huonya kwamba `ccam usage` itatumia cache ya mstari wa hali badala yake; ikiwa hakuna akaunti iliyojibu, husema hivyo kama taarifa (`could not check the usage response format: …`). Huu ndio ukaguzi pekee unaotumia mtandao.
10. **Njia fupi**. Hufanyika tu ikiwa akaunti ina njia fupi. Viungo vinavyokosekana katika `~/.local/bin` ni onyo, vivyo hivyo njia fupi ambazo ccam iliziunda lakini bado zinaendesha toleo la zamani la ccam, lililobadilishwa au kuhamishwa (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). `--fix` huunda na kuhuisha viungo ambavyo ccam iliviunda na kuvirekodi katika `~/.local/state/ccam/shortcuts.json` pekee, na kamwe haigusi faili nyingine. Onyo huishia kwa `→ fixed` pale tu kila kimoja cha viungo hivyo kilipoundwa; kimoja kikishindikana, sababu huongezwa. Njia fupi inayoendesha ccam nyingine ambayo bado imesakinishwa hufanya kazi, kwa hiyo `ccam doctor` huiorodhesha kama taarifa tu; `--fix` huielekeza kwenye programu hii ya ccam. Folda ya bin isiyo kwenye `PATH` ni onyo na hairekebishwi.
11. **Kanuni za folda**. Hufanyika tu ikiwa kuna maingizo ya [`ccam folder`](/features/folder). Ingizo ambalo akaunti yake haipo ni hitilafu, na ingizo ambalo folda yake imeondolewa ni onyo. Hakuna hata moja kati ya hayo linalorekebishwa, kwa sababu kuondoa ingizo kungebadilisha akaunti inayoanzishwa hapo.
12. **Vikundi na mipangilio**. Mwanachama wa kikundi ambaye si akaunti, akaunti ambayo jina lake sasa limekuwa amri ya ccam (ianzishe kwa `ccam run <name>` au ibadilishe jina), `theme` au `usage_source` isiyojulikana, na mistari ya `config.toml` ambayo ccam haiisomi ni maonyo. Aina hiyo ya mwisho kwa kawaida ni mpangilio uliowekwa chini ya jedwali la `[[group]]`, `[[profile]]` au `[[folder]]`, hivyo ukawa sehemu ya jedwali hilo (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`). Amri zinazobadilisha usanidi hukataa kufanya kazi hadi tatizo hilo lirekebishwe. Hakuna urekebishaji.
13. **Kuingia**. Husoma kutoka `.claude.json` ya kila folda ni akaunti gani imeingia humo. Folda ambayo sasa imeingia kwa akaunti tofauti na ile ambayo `ccam login` iliirekodi (kwa mfano baada ya `/login` ndani ya kipindi) ni onyo; akaunti isiyo na rekodi ya kuingia, kama iliyosajiliwa pale ilipo au iliyoundwa na toleo la zamani la ccam, hulinganishwa kwa barua pepe yake iliyorekodiwa. Folda iliyoingia kwa akaunti ya Claude sawa na ya folda nyingine nayo ni onyo: folda hizo mbili hushiriki vikomo vya matumizi. Folda yenye tokeni ya kuingia sawa na ya folda nyingine, yaani folda iliyonakiliwa (ikiwemo `~/.claude` ya `claude` ya kawaida), ni hitilafu, kwa sababu ile itakayoihuisha kwanza huitoa nyingine kwenye akaunti; endesha `ccam login <name>` ili kuipa tokeni yake. Hakuna urekebishaji.
14. **`auto_switch`**. Hufanyika tu ikiwa `auto_switch = true`. Kisanduku cha `General` hupata taarifa inayoeleza `auto_switch` hufanya nini, pamoja na kiungo cha [maelezo yake](/features/auto-switch). Kwa kila mpango wenye viti miongoni mwa akaunti (Claude Team, Claude Enterprise), mstari mmoja huzitaja akaunti hizo, husema kwamba `auto_switch` huhamisha kipindi kati ya viti vya shirika moja, hunukuu kanuni ya Anthropic kuhusu viti pamoja na kiungo cha kituo cha msaada, na hukuachia uamuzi. Matoleo ya Claude Code ya zamani kuliko 2.1.214, ambayo hayaziambii hooks mchakato wake (`CLAUDE_PID`), ni onyo hapo, kwa sababu hakuna kipindi kinachoweza kuhamishwa.

    Akaunti isiyo na plugin ya ccam, au yenye plugin iliyozimwa, hupata onyo katika kisanduku chake pamoja na amri inayorekebisha tatizo ndani ya Claude Code: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (au `/plugin enable ccam@ccam`). Akaunti za ufunguo wa API haziguswi na ukaguzi huu. Kwenye Windows mstari pekee ni `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Hakuna urekebishaji.

Kabla ya akaunti, **badiliko la vikundi** lililosimama nusu njia ni hitilafu katika kisanduku cha `General`: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` hulikamilisha kwa mpangilio uliopangwa, pamoja na majibu yaliyotolewa kwa migongano yake; hadi wakati huo, ccam haianzishi badiliko jingine la vikundi, haibadilishi jina la akaunti wala haiondoi akaunti. Hadi badiliko hilo likamilike, ccam huunda tu viungo vinavyokosekana kwa akaunti zinazohusika. Lisipoweza kukamilishwa, hitilafu husema kwamba kuondoa faili hiyo ni kuacha sehemu iliyobaki ya badiliko.

`ccam --dry-run doctor --fix` huonyesha mpangilio huo (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) na kile ambacho sehemu ya kila akaunti ingeweka kando. Badiliko la vikundi ambalo mchakato mwingine wa ccam unalitekeleza sasa hivi ni taarifa, na wakati linaendelea, `--fix` hairekebishi kiungo chochote cha kushiriki (`its share links are not repaired while another ccam changes the groups; …`). `--fix` hushikilia `~/.local/state/ccam/group-change.lock` wakati inarekebisha, na husoma `config.toml` upya baada ya kukamilisha badiliko.

### Kurekebisha viungo vya kushiriki

Wakati wa kuanzisha akaunti, ccam huunda papo hapo kiungo kinachokosekana, lakini husimama kwa chochote kinachoweza kupoteza data na hukuelekeza hapa:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Kwa tatizo lolote la kiungo cha kushiriki, `--fix` hupanga upya jinsi akaunti inavyoshiriki, ikitumia mipangilio yake ya sasa kama hali ya zamani na pia kama hali mpya, kisha hutekeleza mpango huo. ccam hupata kila hatua kutokana na kilichopo kwenye diski, na hivyo hupata mpango ule ule ambao badiliko la `ccam group` lingetoa. Kwa hiyo urekebishaji hufuata kanuni zile zile za kujiunga na kikundi.

<!-- motion:doctor-repair -->

Hapa `settings.json` ni faili halisi. Kwa kuwa kikundi tayari kina `settings.json` tofauti, mgongano huchukua chaguo-msingi lake, `keep group`, kwa hiyo nakala ya kikundi hubaki. Faili ya akaunti huhamishiwa `.ccam-backup/<time>/settings.json` ndani ya folda ya akaunti, na ccam huunganisha njia hiyo na kikundi kwa kiungo. `--fix` hueleza hivyo: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Hali nyingine:

- Ikiwa kikundi bado hakina nakala, faili ya akaunti huhamia kwenye kikundi na kuwa maudhui yake ya kwanza.
- Kwa folda, faili ambazo kikundi hakina huhamia kwenye kikundi. Faili zinazofanana kabisa na nakala ya kikundi hufutwa, na zile zinazotofautiana huenda kwenye nakala rudufu, zikitajwa katika ujumbe (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Folda ya kikundi isiyokuwepo huundwa kwanza.
- Kwa `history.jsonl`, chaguo-msingi ni `merge by line`: mistari ya kikundi, kisha mistari yako mipya. Nakala ya awali ya kikundi huhifadhiwa katika `.ccam-backup/<time>/group/`.
- Kiungo kinachoelekea kikundi kingine hubadilishwa. Kiungo kinachoelekea folda iliyo nje ya ccam huenda kwenye nakala rudufu, na maudhui yake huwa mwanzo wa kikundi ikiwa kikundi ni tupu.
- Kiungo kilichobaki cha kipengele ambacho sasa ni cha akaunti peke yake huondolewa, na akaunti hupata nakala ya maudhui ya kikundi.

Mbali na kuondoa viungo na kufuta faili zinazofanana kabisa na nakala ya kikundi, kila hatua huhamisha data kwenda kwenye kikundi au kwenye folda ya nakala rudufu. Hakuna kinachopotea.

## Usalama na hali maalum

- `ccam doctor` peke yake haibadilishi chochote kamwe. Katika script, tumia `--dry-run` pamoja na `--fix` ili kuwa na uhakika.
- Kwa akaunti inayoendeshwa, bila kujali Claude Code ilianzishwa vipi, `doctor --fix` huunda tu viungo na folda za vikundi zinazokosekana, jambo lisilopoteza chochote. Kikibaki kitu kingine, huongeza `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, kwa sababu kipindi huendelea kuandika kwenye faili ambazo urekebishaji ungezihamisha.
- Urekebishaji wa kushiriki ukishindwa, ccam huripoti `could not repair share links: <error>` kwa akaunti hiyo na huruka ukaguzi wake wa maingizo yasiyojulikana. Akaunti nyingine bado hukaguliwa.
- Badiliko la `ccam group` likishindwa nusu njia, vikundi vipya tayari vimehifadhiwa na badiliko limeandikwa katika `~/.local/state/ccam/group-change.json`. ccam hukuambia ulikamilishe kwa `ccam doctor --fix`, ambayo hutekeleza sehemu iliyobaki, zikiwemo hatua za MCP.
- `.credentials.json` iliyo kiungo cha ishara (symlink), taarifa za kuingia zilizoisha muda na taarifa za kuingia zilizo kwenye mazingira huripotiwa, lakini hazibadilishwi kamwe.
- Rejista za plugins huandikwa upya kwa hatua moja isiyogawanyika, lakini nakala zake hazihifadhiwi katika `.ccam-backup/`.

## Zinazohusiana

- [Kushiriki kati ya akaunti](/features/share)
- [Kunakili usanidi uliopo](/features/migrate)
- [Marejeo ya amri](/docs/commands)
