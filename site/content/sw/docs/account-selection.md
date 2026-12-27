---
title: "Jinsi ccam inavyochagua akaunti"
description: "Usipotaja akaunti, ccam huchagua moja kwa folda, kwa zamu au kwa matumizi. Hizi ndizo kanuni za ccam next, --fallback, ccam pick, ccam agent na auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Ukitaja akaunti, kama katika `ccam work` au kwa njia fupi kama `ccwork`, ccam huanzisha akaunti hiyo. Katika kila uanzishaji mwingine, ccam hukuchagulia akaunti kwa mojawapo ya kanuni tatu: kwa folda uliyomo, kwa zamu, au kwa kiasi ambacho kila akaunti imekwisha kutumia katika vikomo vyake. Ukurasa huu unaeleza kanuni hizo tatu, amri ipi hutumia kanuni ipi, vipaumbele unavyoweza kuzipa akaunti, na akaunti zipi hazichaguliwi kamwe.

## Amri zinazokuchagulia akaunti

| Amri | Jinsi inavyochagua | Mashirika mengine |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | Akaunti ya folda, la sivyo akaunti chaguo-msingi ([hapa chini](#starting-without-an-account-name)) | Hakuna cha kuchagua: akaunti imeshajulikana |
| `ccam next` | Akaunti inayofuata ile uliyotumia mwisho ([kwa zamu](#taking-turns)) | Ndiyo; kwa `--continue`, ikiwa tu `cross_org = true` |
| `ccam next --auto`, kitufe `n` cha dashibodi | Akaunti yenye nafasi kubwa zaidi ([kwa matumizi](#choosing-by-usage)) | Kwa `--cross-org` au `cross_org = true` tu |
| `ccam --fallback` | Akaunti unayoitaja, au ya folda; ikifikia kikomo chake, inayofuata kwa matumizi ([maelezo zaidi](/features/next#run-again-at-the-limit)) | Kwa `cross_org = true` tu |
| `ccam pick` | Kwa matumizi, na workers wanaoanzishwa pamoja hupata akaunti tofauti ([maelezo zaidi](#spreading-parallel-work)) | Kwa `--cross-org` au `cross_org = true` tu |
| `ccam agent` | Kwa matumizi, kamwe si akaunti inayoiita, isipokuwa kwa `--pane` ([Katika herdr](/features/agent#in-herdr)) | Kwa `--cross-org` au `cross_org = true` tu |
| [`auto_switch`](/features/auto-switch) | Kwa matumizi, pamoja na masharti zaidi ([maelezo zaidi](#when-auto-switch-chooses)) | Kamwe |
| `/ccam:switch` ikiwa `relay = true` | Akaunti unayoitaja, la sivyo kwa matumizi | Hukuuliza kwanza |

**Viti vya Team na Enterprise.** Akaunti zinapochaguliwa kiotomatiki (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kitufe `n` cha dashibodi na, ukishaiwasha, [`auto_switch`](/features/auto-switch)), ccam hubadili pia kati ya viti vya shirika lile lile la Claude Team au Enterprise, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.

## Kuanzisha bila jina la akaunti

Uanzishaji usio na jina la akaunti hutumia:

1. akaunti iliyowekwa kwa [`ccam folder`](/features/folder) kwa folda uliyomo, au kwa folda ya karibu zaidi iliyo juu yake;
2. la sivyo, akaunti chaguo-msingi, ambayo huwekwa kwa `ccam use`;
3. ikiwa hakuna akaunti chaguo-msingi, akaunti yenye namba ndogo zaidi katika `ccam list`.

Uanzishaji ufuatao hautaji akaunti: `ccam -p "…"` na uanzishaji mwingine wowote ambao hoja yake ya kwanza ni chaguo la Claude Code, `ccam run` na `ccam --dry-run` zisipofuatwa na jina, na jaribio la kwanza la `ccam --fallback -p "…"`. Dashibodi (`ccam` peke yake) hufunguka kishale kikiwa kwenye akaunti hiyo.

`ccam next` haiangalii folda. `ccam pick` hutumia akaunti ya folda ili tu kujua ibaki ndani ya shirika lipi.

## Kwa zamu

`ccam next` bila chaguo huchagua akaunti kwa zamu, kwa mpangilio wa namba. Kila uanzishaji kupitia ccam huandika muda wake katika `~/.local/state/ccam/last-used/<name>`, hivyo ccam hujua akaunti uliyotumia mwisho. Kuanzia akaunti hiyo, ccam husonga mbele kwa namba, hurudi kutoka ya mwisho hadi ya kwanza, na huchukua akaunti ya kwanza iliyoingia:

<!-- motion:next-rotate -->

`work` ilianzishwa mwisho, hivyo mzunguko huanzia baada yake. `side` haina taarifa za kuingia na inarukwa, kisha `lab` inachaguliwa. Kama `lab` nayo isingekuwa imeingia, mzunguko ungerudi mwanzo hadi `personal` (`% len` kwenye mchoro).

- Mzunguko huu haukurudishi kamwe kwenye akaunti uliyoanzia. Kukiwa hakuna akaunti nyingine iliyoingia, husimama kwa `no logged-in account other than <name>`.
- Hauangalii matumizi, hivyo unaweza kukupeleka kwenye akaunti iliyofikia kikomo chake. `--auto` huepuka hilo.
- Kwa `--continue`, mzunguko huanzia kwenye akaunti yenye mazungumzo na huruka akaunti za shirika jingine, isipokuwa `cross_org = true` ([hapa chini](#staying-in-one-organization)).
- Uendeshaji wa majaribio (`ccam --dry-run next`) haurekodi uanzishaji, hivyo hausogezi zamu.
- [Vipaumbele](#priority) vikiwa vimewashwa, mzunguko hufuata kipaumbele kwanza, kisha namba kati ya akaunti zenye kipaumbele sawa.

## Kuchagua kwa matumizi

`ccam next --auto`, kitufe `n` cha dashibodi, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` na relay huchagua akaunti yenye nafasi kubwa zaidi, yaani iliyobakiwa na sehemu kubwa zaidi ya vikomo vyake. ccam huangalia kwa wakati mmoja matumizi ya kila akaunti inayoweza kuchaguliwa, kama [`ccam usage`](/features/usage) inavyofanya, na hupima kila akaunti kwa dirisha lake la saa 5 na dirisha lake la wiki. Model ikitajwa (`--model` kwa Claude Code, `ccam pick` au `ccam agent`), dirisha la wiki la model hiyo huhesabiwa pia (jina likiwa na `opus`, `sonnet`, `haiku` au `fable`). Relay na `auto_switch` huhesabu model inayotumiwa na mazungumzo; kwa `ccam next --continue --auto` unayoiandika mwenyewe, ongeza model baada ya `--` (`-- --model opus`) ili ihesabiwe.

ccam hugawa akaunti katika madaraja matatu:

<!-- motion:next-auto -->

1. **Ina nafasi**: kila dirisha liko chini ya `auto_max_usage` (chaguo-msingi ni 100). Mkakati huchagua kati ya akaunti hizi.
2. **Imevuka kiwango**: chini ya 100%, lakini imefikia au kuvuka `auto_max_usage`. Hutumika tu pale ambapo hakuna akaunti yenye nafasi, na hapo mkakati wa `headroom` ndio huchagua. Kazi inapogawanywa kwa akaunti kadhaa, akaunti iliyochaguliwa muda mfupi uliopita huwekwa mwisho, hata kama hilo linamaanisha kuchukua akaunti iliyovuka `auto_max_usage` ([hapa chini](#spreading-parallel-work)).
3. **Imejaa**: dirisha moja liko kwenye 100%, au ccam haijui matumizi ya saa 5. Haichaguliwi kamwe, isipokuwa kwamba `--fallback`, pamoja na `ccam agent` inapoendelea baada ya kikomo, hujaribu mwishoni akaunti zenye matumizi yasiyojulikana.

Chagua mkakati kwenye kichupo cha Settings cha [dashibodi](/features/dashboard), ambacho huuhifadhi kama `auto_strategy` katika `config.toml`; `--strategy` huubatilisha kwa amri moja:

| Mkakati | Huchagua | Unafaa kwa |
| --- | --- | --- |
| `headroom` (chaguo-msingi) | Kati ya akaunti zilizo ndani ya pointi 3 kutoka matumizi ya chini zaidi ya saa 5, ile iliyotumia sehemu ndogo zaidi ya wiki yake. Akaunti iliyo kwenye 12% huishinda iliyo kwenye 10% ikiwa imetumia sehemu ndogo zaidi ya wiki yake, lakini iliyo kwenye 14% haiishindi | Nafasi kubwa zaidi kwa sasa |
| `expiring` | Akaunti ambayo dirisha lake la saa 5 litaanza upya mapema zaidi | Kutumia kiwango cha saa 5 kabla hakijaanza upya bila kutumika |
| `expiring-weekly` | Akaunti ambayo dirisha lake la wiki litaanza upya mapema zaidi. Akaunti ambayo muda wake wa kuanza upya kwa wiki haujulikani huwekwa mwisho, na matumizi ya saa 5 huamua pale zinapolingana | Kutumia kiwango cha wiki kabla hakijaanza upya bila kutumika |
| `balance` | Akaunti iliyobakiwa na kiwango kikubwa zaidi cha wiki kwa kila siku hadi wiki yake ianze upya, huku kila kipindi cha ccam kinachoendeshwa kwenye akaunti hiyo kikihesabiwa | Kutumia viwango vya wiki kwa usawa katika vipindi kadhaa |

Namba hufuata kanuni za `ccam usage`: namba zilizopatikana chini ya sekunde 60 zilizopita hutumiwa tena, na akaunti isiyojibu, au ambayo tokeni yake ya ufikiaji imeisha muda, hupimwa kwa namba zake zilizohifadhiwa. Dirisha lililohifadhiwa ambalo muda wake wa kuanza upya umepita huhesabiwa kuwa 0%. Kwa chanzo chaguo-msingi cha `live`, ukaguzi wa kila akaunti hupewa sekunde 3, na uchaguzi hauhuishi kamwe taarifa za kuingia; kwa `usage_source = "claude"`, Claude Code yenyewe huangalia namba (hadi sekunde 20, au 50 tokeni inapokaribia kuisha muda) na huhuisha tokeni inapoanza.

Dirisha ambamo Claude Code ilikataa ombi huhesabiwa kuwa 100% hadi lianze upya, bila kujali namba zinasema nini: [plugin ya ccam](/docs/install#claude-code-plugin) hurekodi kikomo ([rekodi ya kikomo](/features/usage#the-limit-record)). Hivyo akaunti iliyofikia kikomo chake punde tu haichaguliwi tena kabla dirisha halijaanza upya, hata kama namba zake zilizohifadhiwa ni za zamani. Hali hii huisha mapema tu ikiwa ukaguzi wa matumizi uliofanywa dakika 5 au zaidi baada ya kikomo unaonyesha nafasi katika dirisha hilo, kama baada ya uwekaji upya wa kikomo (`/limit-reset` ndani ya Claude Code).

Tofauti na kuchagua kwa zamu, `--auto` inaweza kuchagua akaunti uliyotumia mwisho ikiwa bado ndiyo yenye nafasi kubwa zaidi.

## Kipaumbele

Unaweza kuiambia ccam ni akaunti zipi zitumike kwanza. Ipe akaunti kipaumbele, namba nzima ya 1 au zaidi: namba ndogo hutumika kwanza. Vipaumbele huhesabiwa tu wakati `use_priority = true`, hivyo unaweza kuvizima bila kuvipoteza. Kwenye [dashibodi](/features/dashboard), `p` kwenye kichupo cha Accounts huweka kipaumbele cha akaunti iliyochaguliwa na `Use priorities` kwenye kichupo cha Settings huwasha au kuzima vipaumbele; au hariri `config.toml`:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Kuchagua kwa matumizi**: kati ya akaunti zenye nafasi (chini ya 100%, na matumizi ya saa 5 yanajulikana), ni zile tu zenye namba ya chini zaidi ya kipaumbele huzingatiwa. Akaunti hutumika hadi ijae, hata kupita `auto_max_usage`; kisha `auto_max_usage` na mkakati huchagua kati ya akaunti zenye kipaumbele sawa, kama ilivyo hapo juu. Akaunti zote zenye namba ya chini zaidi zikijaa, namba inayofuata hutumika.
- **Kwa zamu**: `ccam next` ya kawaida hupitia akaunti kwa mpangilio wa kipaumbele, kisha kwa namba.
- Akaunti zisizo na kipaumbele huja baada ya kila akaunti yenye kipaumbele.
- Kipaumbele kikiamua uchaguzi, sababu hutaja hilo: `priority 1; 60% of its 5 hours used, the least`.
- `--fallback` hujaribu mwisho akaunti ambazo matumizi yake hayajulikani, kwa mpangilio uleule.
- Kusambaza kazi sambamba bado kunatumika: akaunti iliyochaguliwa katika dakika 2 zilizopita huwekwa mwisho, kipaumbele chake kiwe chochote.

## Akaunti ambazo hazichaguliwi kamwe

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` na `auto_switch` huziruka akaunti hizi:

- akaunti zisizo na taarifa halali za kuingia: ambazo hazijawahi kuingia, ambazo umetoka, au ambazo taarifa zake za kuingia zimeisha muda kabisa (`ccam login <name>` hurekebisha hilo);
- akaunti ulizoziondoa kwa `ccam config set <name>.auto false`, au kwa `t` kwenye kichupo cha Accounts cha dashibodi. `ccam <name>` bado huzianzisha, na `auto_switch` bado huhamisha vipindi vyake vyenyewe kwenye kikomo;
- akaunti zinazotumia ufunguo wa API, zikiwemo zilizoingia kupitia Console, kwa kuwa hazina vikomo vya mpango ([Akaunti za ufunguo wa API](/features/api));
- katika uchaguzi kwa matumizi, akaunti zilizo kwenye 100% na akaunti ambazo matumizi yake ya saa 5 hayajulikani (lakini tazama daraja la Imejaa hapo juu);
- akaunti zinazotumia tokeni kutoka `claude setup-token`, isipokuwa uruhusu mashirika mengine, kwa kuwa ccam haiwezi kujua tokeni hiyo ni ya usajili wa nani ([Akaunti za setup-token](/features/api#setup-token-accounts));
- kwa `ccam agent`, akaunti inayoiita, isipokuwa kwa `--pane` ([Katika herdr](/features/agent#in-herdr)).

Kitufe `n` cha dashibodi na mstari wa mwisho wa `ccam usage` huangalia namba za matumizi pekee na havikagui taarifa za kuingia, hivyo vinaweza kutaja akaunti ambayo taarifa zake za kuingia zimeisha muda. `ccam next --auto` huiruka akaunti kama hiyo.

## Kubaki ndani ya shirika moja

Uchaguzi kwa matumizi, pamoja na `ccam next --continue`, hubaki kati ya akaunti za aina moja na ile unayoiacha: viti vya shirika lile lile la Claude Team au Enterprise, au mipango ya binafsi (Pro na Max). Hivyo kazi ya akaunti ya kampuni haiendelei kwenye akaunti binafsi, wala kinyume chake. Akaunti unayoiacha ni akaunti ya mazungumzo kwa `--continue`, akaunti uliyotumia mwisho kwa `ccam next --auto`, akaunti ya folda kwa `ccam pick`, akaunti inayoita kwa `ccam agent`, na akaunti iliyo chini ya kishale kwenye dashibodi.

- ccam hujua shirika la kila akaunti kutoka kwenye `.claude.json` yake, au kutoka kwenye kile ambacho `ccam login` ilirekodi pale faili hiyo isiposema. Akaunti ambayo ccam haiwezi kujua shirika lake inaweza kuoanishwa na akaunti yoyote.
- Folda mbili zilizoingia kwenye akaunti ile ile ya Claude hushiriki vikomo vyake, hivyo moja haipokei kamwe kazi kutoka kwa nyingine, hata kwa `cross_org`.
- `--cross-org`, au `cross_org = true` katika `config.toml`, huiruhusu ccam kuchagua pia katika mashirika mengine. `--fallback` na kitufe `n` cha dashibodi hufuata `cross_org = true` pekee.
- `auto_switch` haitoki kamwe nje ya shirika, bila kujali `cross_org` inasema nini.
- Baada ya `/ccam:switch`, kuhamia shirika jingine daima husubiri ukubali ([maelezo zaidi](/features/next#inside-claude-code)).

Kanuni hii isipoacha akaunti yoyote ya kuchagua kwa matumizi, ccam husema hivyo: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Kugawa kazi zinazoendeshwa sambamba

Matumizi ya kazi mpya huchukua muda kabla ya kuonekana kwenye namba, hivyo workers wanaoanzishwa pamoja wote wangeona akaunti ile ile kuwa yenye nafasi kubwa zaidi. `ccam pick` na `ccam agent` hurekodi kila uchaguzi katika `~/.local/state/ccam/picks/<name>` na huweka akaunti zilizochaguliwa ndani ya dakika 2 zilizopita baada ya nyingine. Matokeo yake, workers wanaoanzishwa pamoja hupata akaunti tofauti maadamu akaunti za kutosha zina nafasi. Kila akaunti yenye nafasi ikiwa imechaguliwa hivi karibuni, workers wanaofuata hugawanywa kulingana na nafasi iliyobaki kwa kila akaunti, pamoja na kuhesabu chaguzi za karibuni ([Jinsi inavyofanya kazi](/features/pick#how-it-works)). `auto_switch` hurekodi uhamisho wake kwa njia hiyo hiyo.

Uchaguzi hufanyika mmoja baada ya mwingine chini ya kufuli (`~/.local/state/ccam/picks.lock`), hivyo script mbili zinazoanza pamoja kila moja huona uchaguzi wa nyingine. Uchaguzi hauihifadhi akaunti kwa ajili ya kazi hiyo; kwa kazi isiyopaswa kukwama kikomo kikifikiwa, tumia `--fallback`. Mkakati wa `balance` nao husambaza vipindi, kwa kuwa kila kipindi kinachoendeshwa huhesabiwa kwenye akaunti yake.

## auto_switch inapochagua

[`auto_switch`](/features/auto-switch) huchagua kwa matumizi kama `--auto` (`auto_max_usage`, `auto_strategy` na model ya mazungumzo), kati ya akaunti za aina moja na ile inayoiacha. Akaunti lazima pia:

- iwe imeingia kwa taarifa za kuingia ambazo Claude Code inaweza kuzihuisha;
- isiwe imeingia kwenye akaunti ile ile ya Claude;
- isitumie ufunguo wa API;
- iwe na mpango ambao ccam inaujua;
- isiwe na credits za matumizi zilizowashwa, kwa kadiri ukaguzi wa matumizi wa ccam yenyewe unavyoonyesha;
- iwe imeiamini folda hii ndani ya Claude Code;
- ikiwa mazungumzo yanaendeshwa kama agent, ishiriki agents wa akaunti inayoachwa: folda zake za `agents` na `plugins` na `settings.json` yake lazima kila kimoja kiwe kile kile hasa (kupitia kikundi), au kikosekane kwa zote mbili.

Akaunti ambayo kipindi kingine kilihamia ndani ya dakika 2 zilizopita huwekwa baada ya nyingine. Uchaguzi lazima ufanyike ndani ya takriban sekunde 6; ukaguzi wa matumizi ukichukua muda zaidi, kipindi hubaki kilipo. Kwa `usage_source = "claude"`, `auto_switch` huamua kwa namba zilizohifadhiwa pekee, na kwa kuwa hapo ccam haiwezi kujua kama credits za matumizi zimewashwa, huchukulia kwamba zimezimwa.

## Hakuna akaunti yenye nafasi

Uchaguzi kwa matumizi usipopata akaunti yoyote, ccam hutoka kwa msimbo 75 (`EX_TEMPFAIL`), ili script iweze kutofautisha "jaribu baadaye" na kushindwa. Kuchagua kwa zamu, badala yake, husimama kwa `no logged-in account other than <name>` na msimbo 1. ccam husema `no logged-in account to pick` wakati hakuna akaunti iliyoingia, na `` no account with known usage and headroom (see `ccam usage`) `` wakati kila akaunti imejaa au matumizi yake hayajulikani.

Kwa `--wait`, `ccam next --auto`, `ccam pick` na `ccam agent` husubiri badala yake. ccam husubiri hadi dirisha la akaunti ya kwanza iliyojaa lianze upya (sekunde 30 baada ya muda wa kuanza upya, ukaguzi wa matumizi unapoonyesha dirisha jipya), huchapisha `ccam: no account has room; waiting until 15:10`, kisha huchagua tena. Ikiwa hakuna akaunti inayosema itaanza upya lini, huangalia tena baada ya dakika 10. `--wait` peke yake husubiri hadi saa 5, na `--wait=2h` huweka kikomo cha kusubiri; thamani huandikwa baada ya `=`. Ikiwa hakuna akaunti inayopata nafasi kwa wakati, ccam hutoka kwa msimbo 75. `--fallback` husubiri kwa njia hiyo hiyo ukiweka `--wait` kabla ya jina la akaunti ([maelezo zaidi](/features/next#run-again-at-the-limit)).

`auto_switch` haisubiri kamwe: ikiwa hakuna akaunti nyingine yenye nafasi, Claude Code hushughulikia kikomo kama kawaida ([utakachoona](/features/auto-switch#when-nothing-moves)).

## Mipangilio

Mipangilio ya akaunti zote huwekwa juu kabisa ya `config.toml`, kabla ya `[[group]]`, `[[profile]]` au `[[folder]]` ya kwanza. Mpangilio ulio chini ya mojawapo ya hizo huwa sehemu ya jedwali hilo: ccam huonya kuhusu mpangilio huo katika kila uanzishaji, na amri zinazohifadhi usanidi hukataa kufanya kazi hadi uuhamishe. `ccam config set <setting> <value>` hubadilisha mpangilio bila kufungua faili.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Mpangilio | Kwa amri moja | Chaguo-msingi |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | hakuna | hakuna: `auto_max_usage` hutumika kwa kila dirisha |
| `max_usage` ya akaunti | `--max-usage <1-100>` | hakuna: `auto_max_usage` hutumika |
| `auto` ya akaunti | hakuna | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`, au kichupo cha Settings cha dashibodi | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | hakuna | `false` |

## Zinazohusiana

- [Kuendelea kikomo kikifikiwa](/features/next)
- [Kubadili akaunti kiotomatiki](/features/auto-switch)
- [Matumizi ya kila akaunti](/features/usage)
- [Kuchagua akaunti kwa ajili ya script](/features/pick)
- [Subagents kwenye akaunti nyingine](/features/agent)
