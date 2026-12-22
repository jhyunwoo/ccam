---
title: "Jinsi ccam inavyofanya kazi"
description: "ccam huipa kila akaunti ya Claude Code folda yake, huanzisha Claude Code kwa takriban ms 4, hushiriki faili kwa viungo na hujua matumizi ya kila akaunti."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam ni kizinduzi (launcher). Huipa kila akaunti folda yake ya usanidi wa Claude Code, huanzisha Claude Code kwa folda hiyo, kisha hukaa kando: Claude Code hufanya kila kitu kingine kama kawaida. Ukizijua sehemu chache zinazohusika, utaweza kutabiri ccam itafanya nini: amri itatumia akaunti ipi, akaunti zinashiriki nini, namba za matumizi zinatoka wapi, na ni lini ccam bado inaendeshwa.

## Akaunti ni folda

Claude Code huhifadhi taarifa zake za kuingia, mipangilio na historia ya mazungumzo katika folda moja. Kwa chaguo-msingi folda hiyo ni `~/.claude`, lakini `CLAUDE_CONFIG_DIR` ikitaja folda nyingine, Claude Code huitumia hiyo. Akaunti ya ccam ni folda ya aina hiyo: `~/.local/share/ccam/profiles/<name>/` kwa akaunti ambayo ccam iliiunda, au folda uliyoisajili pale ilipo kwa `ccam import`, kama `~/.claude`. Ukurasa wa [CLAUDE_CONFIG_DIR imefafanuliwa](/guides/claude-config-dir) unaorodhesha kilichomo ndani ya folda hiyo.

Taarifa za kuingia hubaki pale Claude Code ilipoziweka: katika `.credentials.json` ndani ya folda, au kwenye macOS katika Keychain, chini ya njia ya folda hiyo. ccam kamwe hainakili wala haihamishi taarifa za kuingia. `~/.config/ccam/config.toml` huorodhesha akaunti, vikundi na kanuni za folda, na ndiyo faili pekee ya usanidi ambayo uanzishaji husoma.

## Kuanzisha Claude Code

Kila uanzishaji hupitia hatua zile zile, kuanzia mstari wa amri hadi Claude Code:

<!-- motion:launch -->

1. ccam husoma `config.toml` na hupata akaunti kwa jina au kwa namba. Bila jina, huchukua akaunti ya folda au akaunti chaguo-msingi ([Jinsi ccam inavyochagua akaunti](/docs/account-selection#starting-without-an-account-name)).
2. Hutafuta programu ya `claude` na kuhifadhi njia yake katika `~/.local/state/ccam/claude-path`, pamoja na muda ambao faili ilibadilishwa mara ya mwisho na hash ya `PATH`. Hivyo hutafuta tena kwenye `PATH` pale tu kimoja kati ya hivyo viwili kinapobadilika. `claude_bin` katika `config.toml` hutaja njia unayoichagua mwenyewe (`~/` hupanuliwa). Njia isiyo faili inayoweza kuendeshwa husimamisha uanzishaji kwa `claude_bin X is not an executable file. Check claude_bin in config.toml` kabla kitu chochote hakijaandikwa. `claude` ambayo kwa kweli ni ccam yenyewe hukataliwa, kwa sababu ingejiita yenyewe bila mwisho.
3. Hukagua viungo kati ya folda ya akaunti na vikundi vyake, kwa mwito mmoja au miwili ya mfumo (system calls) kwa kila kipengele. Kiungo kinachokosekana huundwa papo hapo. Chochote kinachoweza kupoteza data husimamisha uanzishaji na hukuelekeza kwa `ccam doctor --fix`.
4. Huongeza seva za MCP za kikundi kama hoja moja, `--mcp-config=<path>`, kabla ya hoja zako ([Seva za MCP zinazoshirikiwa](/features/mcp)).
5. Hurekodi kipindi katika `~/.local/state/ccam/locks/profile-<name>/` ili amri nyingine za ccam zijue kwamba akaunti inaendeshwa, na huonya ikiwa kipindi kingine kinachoshiriki historia ya mazungumzo ya akaunti hii kinaendeshwa katika folda ile ile. Rekodi isipoweza kuandikwa, uanzishaji huendelea hata hivyo: `ccam: could not mark the session as running (…); starting Claude Code anyway`. ccam inapokagua kama akaunti inaendeshwa, husoma pia rekodi za Claude Code yenyewe zilizo katika folda ya akaunti, hivyo huiona hata Claude Code iliyoanzishwa bila ccam: `claude` ya kawaida, IDE au vipindi vya chinichini.
6. Huweka kichwa cha terminal kuwa `claude · <name>`, huandika muda wa uanzishaji katika `~/.local/state/ccam/last-used/<name>`, kisha hujibadilisha kuwa `claude` kupitia `exec`.

Claude Code inapoanza, `CLAUDE_CONFIG_DIR` huwa folda ya akaunti na `CCAM_PROFILE` huwa jina la akaunti. ccam hufuta thamani zozote za vigezo hivi zilizorithiwa, pamoja na `CCAM_RELAY` iliyorithiwa. Kwa `~/.claude` iliyosajiliwa kwa `ccam import`, kwenye macOS na Windows ccam huweka pia `CLAUDE_SECURESTORAGE_CONFIG_DIR` kuwa tupu, ili akaunti hiyo na `claude` ya kawaida zitumie taarifa zile zile za kuingia zilizohifadhiwa (katika Keychain, au katika Credential Manager).

Kwa kujibadilisha kuwa `claude`, ccam haibaki kwenye kumbukumbu ya kompyuta. Vitufe unavyobonyeza, ishara (signals) na msimbo wa kutoka ni vya Claude Code yenyewe, na hoja huifikia Claude Code kama ulivyozicharaza, kamwe si kupitia mfuatano wa maandishi wa shell. Windows haina `exec`, hivyo huko ccam huanzisha `claude.exe` kama mchakato mtoto wenye mazingira, hoja na console zile zile, huusubiri umalize, kisha hutoka kwa msimbo wake wa kutoka. Ctrl+C huifikia Claude Code moja kwa moja kutoka kwenye console, hivyo ccam huipuuza inaposubiri.

Kazi za baada ya kipindi, kama kugundua seva ya MCP uliyoiongeza kwa `claude mcp add`, hufanyika katika uanzishaji unaofuata.

Njia fupi kama `ccwork` hufuata mkondo ule ule. ccam huitambua kwa jina lililotumika kuianzisha, na `ccam <name>` kwa hoja yake ya kwanza. Amri za ccam pekee, kama `ccam usage`, ndizo hupita kwenye kichanganuzi kamili cha amri za ccam:

<!-- motion:launch-route -->

ccam huongeza takriban ms 4 kabla Claude Code haijaanza, ndani ya bajeti ya ms 10 ambayo `scripts/perf-check.sh` huilinda. Ili kuona muda wa kila hatua, weka `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Kushiriki kupitia vikundi

Kikundi hushiriki vipengele ulivyochagua kati ya akaunti zake kupitia folda moja, `~/.local/share/ccam/groups/<group>/`. Katika kila akaunti, kipengele kinachoshirikiwa ni kiungo kinachoelekea kwenye nakala ya kikundi, hivyo badiliko unalofanya katika akaunti moja huonekana katika zote. Vipengele hivyo ni seva za MCP, `settings.json`, `CLAUDE.md` ya jumla, viendelezi (agents, commands, skills, plugins, output styles na rules) na historia ya mazungumzo. Akaunti yako ya kwanza huunda kikundi cha `default`, ambacho hushiriki kila kitu isipokuwa historia ya mazungumzo.

Faili za kuingia, `.credentials.json` na `.claude.json`, hazishirikiwi kamwe: ccam huunganisha njia kutoka kwenye orodha maalum tu, na faili hizi mbili hazimo. Kabla ya kuhamisha chochote, ccam huonyesha mpango na huhifadhi nakala rudufu ya kila kitu inachokibadilisha. [Kushiriki kati ya akaunti](/features/share) hueleza vikundi kwa kina.

## Namba za matumizi zinatoka wapi

`ccam usage` huuliza endpoint ya matumizi ya Anthropic kuhusu akaunti zote kwa wakati mmoja, kila moja kwa taarifa zake za kuingia, na husubiri kila akaunti kwa muda usiozidi sekunde 3. Namba zilizopatikana chini ya sekunde 60 zilizopita hutumiwa tena. Akaunti isipojibu, ccam huonyesha namba za mwisho ilizohifadhi, zikiwemo zile ambazo mstari wa hali (status line) ulihifadhi wakati wa kazi yako. Kwa `usage_source = "claude"`, Claude Code yenyewe huziangalia namba hizo na ccam haitumi tokeni yoyote.

Claude Code inaposimamisha kipindi kwenye kikomo cha matumizi, plugin ya ccam hurekodi ni dirisha lipi lililojaa na litaanza upya lini. Hadi wakati huo dirisha hilo huhesabiwa kuwa 100%, bila kujali namba nyingine zinasema nini, isipokuwa ukaguzi wa matumizi uliofanywa dakika 5 au zaidi baada ya kikomo uonyeshe tena nafasi ndani yake. Hivyo ccam haiichagui akaunti hiyo tena mapema mno. [Matumizi ya kila akaunti](/features/usage) huelezea vyanzo vya namba, cache na rekodi ya kikomo.

## Plugin ya Claude Code

[Plugin ya ccam](/docs/install#claude-code-plugin) huiunganisha Claude Code na ccam:

- Hook huendeshwa zamu inaposimama kwenye kikomo cha matumizi. Huonyesha arifa, hurekodi kikomo na huandika maelezo ya mazungumzo, ili `ccam next --continue` iendeleze mazungumzo hayo hasa. [`auto_switch`](/features/auto-switch) ikiwa imewashwa, hook hiyo pia huanzisha uhamisho kwenda akaunti nyingine.
- `/ccam:switch` huandika maelezo ya mazungumzo na humaliza zamu, ili mazungumzo yaendelee kwenye akaunti nyingine ([Kuendelea kikomo kikifikiwa](/features/next#inside-claude-code)).
- `/ccam:usage` na `/ccam:ext` huonyesha matumizi na viendelezi vya kila akaunti ndani ya Claude Code.
- Skill humweleza Claude jinsi ya kutumia ccam: akaunti ipi ina nafasi, jinsi ya kuendesha kazi kama akaunti nyingine kwa [`ccam agent`](/features/agent), na lini asibadilishe mipangilio ya ccam.

Bila plugin, kila kitu kingine hufanya kazi, lakini katika kipindi shirikishi ccam hujua kuhusu kikomo kutokana na namba za matumizi pekee. `--fallback` na `ccam agent` bado husoma kikomo kutoka kwenye matokeo ya Claude Code yenyewe.

## ccam inapobaki ikiendeshwa

Kwa kawaida hakuna sehemu yoyote ya ccam inayoendeshwa unapofanya kazi, kwa sababu ccam hujibadilisha kuwa Claude Code. Hubaki ikiendeshwa katika hali hizi tu:

- ukiweka `relay = true` au `auto_switch = true` (Linux na macOS), kando ya kila kipindi shirikishi, ili iweze kuendeleza mazungumzo kwenye akaunti nyingine baada ya `/ccam:switch` au kwenye kikomo ([Relay](/features/next#relay));
- kwa `--fallback`, ambayo huendesha `claude -p` kama mchakato mtoto ili iweze kuendesha amri tena kama akaunti nyingine ([Endesha tena kikomo kikifikiwa](/features/next#run-again-at-the-limit));
- kwa `ccam agent`, ambayo huendesha `claude -p` kama akaunti nyingine na kuchapisha jibu la Claude;
- kwenye Windows, isiyo na `exec`, wakati inasubiri Claude Code imalize.

## Mambo ambayo ccam haifanyi kamwe

- Haiendeshwi kamwe chinichini wala haifuatilii matumizi yako. `auto_switch` hutenda tu baada ya Claude Code kusimamisha kipindi kwenye kikomo chake.
- Hainakili, haishiriki wala haipitishi taarifa za kuingia, na hainakili kuingia kwenye seva za MCP. Huhuisha tokeni ya ufikiaji iliyoisha muda kwenye dashibodi na kwa `ccam usage --refresh` tu, na hata hapo kwa akaunti zisizoendeshwa tu. Taarifa za kuingia zilizo katika Keychain ya macOS huhuishwa na Claude Code, ambayo ccam huianzisha kwa muda mfupi.
- Haihamishi faili za akaunti wakati Claude Code inaendeshwa kama akaunti hiyo: mabadiliko ya vikundi, kubadilisha majina na kuondoa akaunti hukataliwa hadi ufunge kipindi.
- Haina telemetry. Maombi pekee inayotuma kwa hiari yake ni ukaguzi wa matumizi kwa taarifa za kuingia za kila akaunti, na ukaguzi wa dashibodi kwenye GitHub kuona kama kuna toleo jipya la ccam.

## Faili ambazo ccam huhifadhi

- `~/.config/ccam/config.toml`: akaunti, vikundi, kanuni za folda na mipangilio.
- `~/.local/share/ccam/profiles/<name>/`: folda ya Claude Code ya kila akaunti.
- `~/.local/share/ccam/groups/<group>/`: kile ambacho kila kikundi hushiriki.
- `~/.local/state/ccam/`: cache za matumizi na rekodi za vikomo, nyakati za uanzishaji, alama za vipindi, maelezo ya `ccam next --continue` na hali nyingine.
- `~/.local/state/ccam/claude-home.json`: kile ccam ilichoona mara ya mwisho katika `~/.claude` na `~/.claude.json`, ili dashibodi itoe tu kilichobadilika tangu hapo.
- `~/.local/bin/<shortcut>`: amri za njia fupi, ambazo ni viungo vinavyoelekea ccam.

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` na `XDG_STATE_HOME` huhamisha folda hizi. [Marejeo ya amri](/docs/commands#files) huorodhesha kila faili.

## Zinazohusiana

- [Jinsi ccam inavyochagua akaunti](/docs/account-selection)
- [Kubadili akaunti](/features/launch)
- [Kushiriki kati ya akaunti](/features/share)
- [CLAUDE_CONFIG_DIR imefafanuliwa](/guides/claude-config-dir)
