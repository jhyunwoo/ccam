---
title: "ccam na vibadilisha akaunti vingine vya Claude Code"
description: "ccam ikilinganishwa na Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux na vibadilisha akaunti vingine vya Claude Code: vipengele, bei, kasi na matumizi."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Zana za kubadili akaunti za Claude Code hufuata mojawapo ya njia mbili. Nyingi hubadilisha taarifa za kuingia ndani ya folda moja ya `~/.claude`, hivyo akaunti moja tu huwa hai kwa wakati mmoja. Nyingine, ikiwemo ccam, huipa kila akaunti folda yake kwa `CLAUDE_CONFIG_DIR`, hivyo kila akaunti hubaki imeingia na kadhaa zinaweza kuendeshwa kwa wakati mmoja. ccam huongeza mipangilio na seva za MCP zinazoshirikiwa, na huendeleza mazungumzo katika folda ya akaunti nyingine. Paradev ni programu ya desktop ya kuendesha agents wengi wa kuandika msimbo, na kubadili akaunti ni mojawapo ya vipengele vyake.

Kwa ufupi: ccam inafaa zaidi ikiwa unatumia Claude Code kwenye terminal na akaunti kadhaa, na unataka iwe bure, bila kujisajili na, kwa chaguo-msingi, bila kitu chochote kinachoendeshwa kando. Paradev inafaa zaidi ikiwa unataka programu moja ya Claude Code, Codex na agents wengine. Zana inayobadilisha taarifa za kuingia inafaa ikiwa kipindi kinachoendelea kinapaswa kubadili akaunti kabla ya kufikia kikomo. [Ipi inakufaa?](#which-one-fits) ina maelezo zaidi.

## Kubadilisha taarifa za kuingia, au folda tofauti?

**Kubadilisha taarifa za kuingia** humaanisha kuwa na seti moja tu ya mipangilio, seva za MCP na historia, kwa sababu kuna folda moja tu. Kubadili ni haraka, na kipindi kinachoendelea kinaweza kupokea taarifa mpya za kuingia, ingawa matoleo ya hivi karibuni ya Claude Code yanaweza kukishikilia kipindi hicho hadi uthibitishe mabadiliko ya akaunti. Lakini akaunti moja tu huwa hai kwa wakati mmoja, kwa kila terminal na kihariri kwa pamoja.

Ili kubadilisha, zana huhifadhi nakala ya taarifa za kuingia za kila akaunti nyingine, kisha huiweka nakala hiyo mahali pake. Claude Code hubadilisha refresh token iliyo katika taarifa za kuingia kila inapozihuisha, hivyo kila nakala iliyohifadhiwa lazima ilingane na vipindi vinavyoendelea. Akaunti kujikuta zimetolewa (logged out), au kuhitaji `/login` tena baada ya kubadili, ni miongoni mwa matatizo ambayo miradi hii hurekebisha mara nyingi zaidi.

**Folda tofauti** ndiyo njia inayoelezwa katika [nyaraka za Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Kila akaunti hubaki imeingia, na unaweza kuendesha kipindi cha kazi na cha binafsi sambamba. Taarifa za kuingia za kila akaunti hubaki katika folda yake, ambako Claude Code huzihuisha kama kawaida. Gharama yake ni kwamba kila folda huanza na mipangilio, seva za MCP na historia yake yenyewe, isipokuwa zana fulani izishiriki.

## Jinsi zana zinavyolinganishwa

Taarifa hizi zimechukuliwa kutoka nyaraka na msimbo chanzo wa kila mradi tarehe 2026-12-26. Hakuna zana nyingine iliyosakinishwa wala kuendeshwa kwa ajili ya ukurasa huu.

| Zana | Njia | Akaunti kadhaa kwa wakati mmoja | Matumizi ya saa 5 na ya wiki | Kikomo kinapofikiwa | Mifumo |
| --- | --- | --- | --- | --- | --- |
| ccam | Folda tofauti | Ndiyo | Ndiyo, `ccam usage` | Arifa ya desktop, ikiwa na plugin ya ccam; `ccam next --auto --continue` huhamisha mazungumzo kwenda akaunti yenye nafasi kubwa zaidi, historia ikishirikiwa au la; `/ccam:switch` huyakabidhi kwa akaunti unayoitaja au inayofuata; `auto_switch` ya hiari (Linux, macOS) huyahamisha yenyewe; `ccam --fallback` huendesha tena kazi za `-p`; `ccam pick` hugawa workers kwenye akaunti tofauti | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Programu ya desktop; folda kwa kila akaunti, au taarifa za kuingia zinazohifadhiwa kwenye router ya Paradev | Ndiyo | Ndiyo, ndani ya programu | Akaunti za Local: agents wapya huanza kwenye akaunti ya kwanza kwa mpangilio wako yenye nafasi, na kwenye mazungumzo yaliyosimama unachagua **Switch account**; akaunti za Managed: router yake huzijaribu kwa mpangilio | macOS; Linux (ya majaribio) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Hubadilisha taarifa za kuingia; folda tofauti kwa `cswap run` | Ndiyo, kwa `cswap run` | Ndiyo | `cswap auto` hubadilisha taarifa za kuingia matumizi yanapofikia kiwango fulani (90% kwa chaguo-msingi); kipindi kilicho wazi huendelea ukishathibitisha, au bila kuuliza ukizima ukaguzi huo | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Folda tofauti; proxy ya ndani kwa akaunti za pools | Ndiyo | Kwa sehemu: programu yake ya menu bar ya macOS; kwa akaunti za proxy pia amri na dashibodi ya wavuti | Akaunti zilizoongezwa kwenye proxy hupokezana; akaunti zenye folda yake yenyewe hazipokezani | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Folda tofauti | Ndiyo | Ndiyo | Njia zake (routes) huchagua akaunti yenye kiasi kilichobaki kabla `clausona run` haijaanza, zinaweza kusubiri dirisha lianze upya, na huwapa workers akaunti tofauti; kipindi kinachoendelea hubaki kilivyo | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Hubadilisha taarifa za kuingia; folda tofauti kwa `clauth start` | Ndiyo, kwa `clauth start` | Ndiyo | Mnyororo wa akaunti mbadala wa hiari unaobadili akaunti muda mfupi kabla ya kikomo, wakati programu yake ya terminal au daemon inaendeshwa | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Hubadilisha taarifa za kuingia, au profile zilizotengwa | Ndiyo, kwa profile zilizotengwa | Ndiyo | `caam run` hujaribu tena amri zisizo shirikishi kwenye akaunti nyingine | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Hubadilisha taarifa za kuingia na huifunika `claude` | Hapana, akaunti moja hai | Ndiyo | Hubadilisha taarifa za kuingia, huanzisha Claude Code upya na huendeleza mazungumzo yale yale | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Hubadilisha taarifa za kuingia | Hapana | Ndiyo | Kubadili kwa hiari matumizi yanapofikia kiwango fulani | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Hubadilisha taarifa za kuingia | Hapana | Ndiyo | Kubadili kwa hiari matumizi yanapofikia 100% | macOS |

ccswap ni fork ya claude-swap inayosimamia pia taarifa za kuingia za Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) na [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) nazo huipa kila akaunti folda yake. Baadhi ya zana hizi hushughulikia pia agents wengine wa kuandika msimbo, kama Codex au Gemini.

## Bei na leseni

| Zana | Bei | Leseni | Kujisajili kwa mtengenezaji |
| --- | --- | --- | --- |
| ccam | Bure, kila kipengele | MIT | Hapana |
| Paradev | Mpango wa Free: programu ya desktop, mstari wa amri (command line) na workspaces za ndani, pamoja na akaunti kadhaa. [Mipango ya kulipia](https://paradev.com/pricing): Pro $20 kwa kila mtumiaji kwa mwezi ($16 ukilipa kwa mwaka) huongeza ufikiaji wa mbali, programu za simu, automations na cloud workspaces; Team $60 ($54 ukilipa kwa mwaka); Ultra $200; Enterprise kwa ombi | MIT | Ndiyo, kwa GitHub au Google, hata kwenye mpango wa Free |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Bure | MIT | Hapana |
| CAAM | Bure | MIT yenye kifungu cha ziada (rider) ambacho hakitoi haki zozote kwa OpenAI wala Anthropic | Hapana |
| cux | Bure | GPL-3.0 | Hapana |
| Claude Switcher | Bure | MIT kulingana na README yake; repository haina faili ya leseni | Hapana |

Usajili (subscription) wako wa Claude hulipwa kwa Anthropic katika kila hali. Hakuna zana kwenye ukurasa huu inayojumuisha matumizi ya Claude.

## Kipengele kwa kipengele

"–" humaanisha kwamba hakuna nyaraka wala msimbo chanzo unaoonyesha kipengele hicho. Masharti yako ndani ya kisanduku.

| Kipengele | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Akaunti kadhaa kwa wakati mmoja | Ndiyo | Ndiyo | Ndiyo | Ndiyo | Ndiyo | Ndiyo | Ndiyo | Hapana | Hapana | Hapana |
| Huhamisha kipindi kinachoendelea chenyewe | Kwa hiari, kwenye kikomo (Linux, macOS) | Akaunti za Managed, kupitia router yake | Kwa hiari | Akaunti za proxy | – | Kwa hiari | Kwa hiari, katika tmux au WezTerm | Ndiyo | Kwa hiari | Kwa hiari |
| Hubadili kipindi kinachoendelea kabla ya kikomo | Hapana | – | Ndiyo | – | – | Ndiyo | – | Kwa kiwango cha chini zaidi | Ndiyo | – |
| Mazungumzo yale yale kwenye akaunti inayofuata | Ndiyo, kama nakala bila historia inayoshirikiwa | Ndiyo | Ndiyo | Historia ikishirikiwa | Historia ikishirikiwa | Ndiyo | Historia ikishirikiwa | Ndiyo | Ndiyo | Ndiyo |
| Huendesha tena kazi ya `claude -p` kwenye kikomo | Ndiyo | – | – | – | – | – | Ndiyo | – | – | – |
| Huchagua akaunti yenye nafasi kwa agent au script mpya | Ndiyo, kwa matumizi | Ndiyo, kwa mpangilio wako | Ndiyo, kwa kubadilisha taarifa za kuingia | Akaunti za proxy | Ndiyo, kwa matumizi | Ndiyo | Ndiyo, kwa matumizi | – | – | – |
| Kuchagua vipengele vinavyoshirikiwa na akaunti | Kila kipengele, kwa kila kikundi | Orodha isiyobadilika | Mipangilio na historia | Mipangilio na historia | Historia | Vyote au hakuna | Viendelezi, kimoja kimoja | Folda moja | Folda moja | Folda moja |
| Akaunti kwa kila folda ya mradi | Ndiyo | – | Ndiyo | – | Ndiyo | – | Ndiyo | Ndiyo | – | – |
| Ufunguo wa API | Ndiyo | Ndiyo | Ndiyo, si kwa `cswap run` | Ndiyo | Ndiyo | Ndiyo | Ndiyo | – | – | – |
| Hesabu za tokeni au gharama | Tokeni; gharama kupitia ccusage | Zote mbili | Tokeni | Zote mbili | Zote mbili | Zote mbili | Zote mbili | Tokeni | Zote mbili | – |
| Agents wengine wa kuandika msimbo | Hapana | Codex na wengine wengi | Hapana | Codex, Droid | Codex | Codex | Codex, Gemini na zaidi | – | Hapana | Codex |
| Kiolesura mbali na amri | Dashibodi ya terminal, menu bar kupitia SwiftBar | Programu ya desktop | Dashibodi ya terminal, menu bar | Dashibodi ya wavuti, menu bar | Dashibodi ya terminal | Dashibodi ya terminal | Dashibodi za terminal na wavuti | – | Menu bar, widgets | Menu bar |
| Huunda git worktree kwa kila agent | Vipindi vya Remote Control pekee | Ndiyo | Vipindi vya Remote Control pekee | – | Kwa plugins zake | – | – | – | – | – |
| Matokeo ya JSON kwa script | Ndiyo | Ndiyo | Ndiyo | Ndiyo | Ndiyo | Ndiyo | Ndiyo | Baadhi ya amri | – | – |

## Kile ambacho kila zana hutoa, na kama ccam inacho

| Zana | Inachojitofautisha nacho | Ndani ya ccam |
| --- | --- | --- |
| Paradev | Dirisha moja kwa agents wengi: worktree kwa kila kazi, diffs na pull requests, cloud workspaces, programu za simu, automations | Akaunti kadhaa, matumizi yake, usanidi na historia vinavyoshirikiwa: ndiyo. Kutoka simu: kwa [Remote Control ya Claude Code](/guides/remote-control). Worktrees, diffs, cloud workspaces na automations: hapana |
| claude-swap | Hubadili kabla ya kikomo; dirisha la Claude Desktop kwa kila akaunti; kusafirisha na kuingiza akaunti (export na import) | Dirisha la Claude Desktop kwa kila akaunti, kwa `ccam desktop` (macOS, Windows; la majaribio). Huhamisha kipindi baada ya kikomo tu; hakuna export |
| CCS | Models za wengine na za ndani, dashibodi ya wavuti, proxy inayosambaza maombi | [Akaunti za ufunguo wa API](/features/api) kwa endpoints zinazotumia muundo wa Anthropic, dashibodi ya terminal; hakuna proxy |
| clausona | Njia (routes) zinazochagua akaunti kwa kila uendeshaji, seva za MCP kuwashwa au kuzimwa kwa kila akaunti, plugins zinazoendesha makundi ya workers | `ccam pick` na `ccam next --auto` huchagua kwa matumizi, vikundi huamua nani anapata seva za MCP, [`ccam agent`](/features/agent) huendesha subagents kwenye akaunti nyingine |
| clauth | Mnyororo wa akaunti mbadala, kukabidhi prompt kwa akaunti nyingine kutoka ndani ya Claude Code, maswali ya ruhusa kwenye simu | `auto_switch` baada ya kikomo, `ccam agent`; kutoka simu kwa Remote Control |
| CAAM | Agents wengi, kujaribu tena `claude -p`, cooldowns na health scores, usawazishaji kupitia SSH | Hujaribu tena kwa `--fallback`, na rekodi ya kikomo inayoruka akaunti zilizojaa; hakuna agents wengine, hakuna usawazishaji |
| cux | Huendeleza kipindi kilichosimama chenyewe, pool ya akaunti kwa kila mradi, kujaribu tena baada ya hitilafu za API | `auto_switch`, na [akaunti moja kwa kila folda](/features/folder); hakuna pools, hakuna kujaribu tena baada ya hitilafu za API |
| CCSwitcher, Claude Switcher | Matumizi na kubadili akaunti kwenye menu bar ya macOS | Matumizi kwenye terminal, [dashibodi](/features/dashboard) na mstari wa hali (status line) wa Claude Code, na kwenye menu bar kwa `ccam menubar`, ambayo inahitaji SwiftBar |

## Orca, T3 Code na cc-switch

Programu hizi tatu za desktop hufanya mengi zaidi ya kubadili akaunti, kwa hivyo hazimo kwenye majedwali yaliyo juu. Zote ni za bure na ziko chini ya leseni ya MIT, na hufanya kazi kwenye macOS, Windows na Linux. Maelezo yametoka kwenye nyaraka zake zenyewe na msimbo wake wa chanzo tarehe 2026-12-26; hakuna iliyosakinishwa wala kuendeshwa.

- **[Orca](https://github.com/stablyai/orca)** huendesha aina nyingi za agents katika dirisha moja, na ina programu ya simu. Kila akaunti ya Claude unayoongeza hupata folda yake, na kuchagua akaunti nyingine hutumika kwa vipindi vipya. Huonyesha matumizi ya kila akaunti, na inaweza kuhamishia kipindi kwenye akaunti inayofuata kinapofikia kikomo; nyaraka zinaeleza hilo kwa Codex, na msimbo wa chanzo unahusisha Claude pia. Hutuma data ya matumizi chini ya vitambulisho vya nasibu usipoizima.
- **[T3 Code](https://github.com/pingdotgg/t3code)** hudhibiti Claude Code, Codex na agents wengine kutoka kwenye desktop, kivinjari au simu. Kwa akaunti ya pili ya Claude, unaunda folda, unaingia humo kwa `CLAUDE_CONFIG_DIR` na kuiongeza kwenye mipangilio. Mazungumzo hubaki na folda yalipoanzia, na kwa makusudi hakuna kubadili kiotomatiki. Hutuma baadhi ya data ya matumizi usipoizima.
- **[cc-switch](https://github.com/farion1231/cc-switch)** hubadili mtoa huduma na modeli ambazo Claude Code, Codex na zana nyingine hutumia. Ukiwa na usajili kadhaa wa Claude, ama hubadilisha taarifa za kuingia kwa kila terminal na editor kwa mara moja, au hufungua terminal katika folda ya akaunti yenyewe. Huonyesha kiasi cha mgao kilichobaki kwenye usajili, na kwa usanifu haibadili akaunti mmoja unapokaribia kuisha.

ccam hushughulikia akaunti tu, kwenye terminal unayoitumia tayari: hushiriki usanidi kipengele kwa kipengele, huendeleza mazungumzo kama akaunti nyingine, na huchagua akaunti kwa script. Kwa programu inayozunguka agents wako, chagua Orca au T3 Code; ikiwa unabadili watoa huduma na modeli mara kwa mara, cc-switch.

## Paradev au ccam?

Paradev (zamani Superset) ni workspace, na ccam ni kizinduzi (launcher). Zote mbili zinaweza kuipa kila akaunti folda yake, kuonyesha matumizi ya saa 5 na ya wiki ya kila akaunti, kushiriki mipangilio, viendelezi na seva za MCP, na kuendeleza mazungumzo kama akaunti nyingine. Tofauti zao ni hizi:

- **Mahali unapofanyia kazi.** Mpangilio wa akaunti wa Paradev hutumika kwa agents wanaoanzishwa kupitia Paradev: kwenye programu yake, terminals zake au kwa mstari wa amri wake. ccam hufanya kazi kwenye terminal yoyote na kwenye script, pia kwenye Windows.
- **Kwenye kikomo.** Kwa akaunti za Local, Paradev huanzisha agents wapya kwenye akaunti ya kwanza kwa mpangilio wako yenye nafasi, na wewe ndiye unayehamisha mazungumzo yaliyosimama. Kwa akaunti za Managed, router yake huzijaribu kwa mpangilio. ccam huchagua kwa kiasi cha nafasi ya kila akaunti, huendesha tena kazi za `claude -p` kwa `--fallback`, na huhamisha kipindi kilichosimama yenyewe ukiwasha `auto_switch` (Linux, macOS).
- **Taarifa za kuingia huenda wapi.** Fomu ya Paradev ya kuongeza akaunti huanza kwenye **Managed**, ambayo huhifadhi taarifa za kuingia kwenye router ya Paradev ili zifanye kazi pia kwenye cloud workspaces. Maombi ya Claude Code kisha hupitia router hiyo, kulingana na [maelezo ya wasanidi ya Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), ingawa FAQ yake inasema kwamba Paradev haipitishi kamwe maombi ya model kupitia proxy. **Local** huweka taarifa za kuingia kwenye kompyuta yako. Kwa ccam taarifa za kuingia hubaki kila mara kwenye kompyuta yako, na maombi huenda moja kwa moja kwa endpoint ya akaunti.
- **Kushiriki.** Paradev hushiriki orodha isiyobadilika. Kwenye ccam unachagua kipengele kimoja kimoja na akaunti moja moja.
- **Kujisajili na telemetry.** Paradev huhitaji kuingia kwa akaunti na hutuma data ya matumizi usipoizima. ccam haina kimojawapo kati ya hivyo viwili.
- **Kila kitu kinachomzunguka agent.** Worktrees, diffs, pull requests, kivinjari, cloud workspaces na programu za simu zipo kwenye Paradev, hazipo kwenye ccam.

## Jinsi zilivyojengwa

| Zana | Imeandikwa kwa | Wakati Claude Code inaendeshwa | Hunakili taarifa za kuingia kati ya maeneo | Kile ambacho akaunti zinaweza kushiriki |
| --- | --- | --- | --- | --- |
| ccam | Go, faili moja ya programu (static binary) | Hakuna kitu kwa chaguo-msingi: ccam hujibadilisha kuwa `claude` (kwenye Windows, ambako hilo haliwezekani, husubiri Claude Code imalize); `relay` au `auto_switch` ikiwa imewashwa, ccam huendelea kuendeshwa kando ya vipindi shirikishi, na kwa `--fallback` na `ccam agent` hubaki kama mchakato mzazi | Hapana | Vikundi: kila kimoja hutaja vipengele kinavyoshiriki na akaunti zake; akaunti inaweza kuwa katika vikundi kadhaa |
| Paradev | TypeScript, programu ya desktop (Electron) | Programu na huduma yake ya chinichini; akaunti za Managed huongeza router ya Paradev | Akaunti za Local: hapana; akaunti za Managed huhifadhiwa kwenye router | Orodha isiyobadilika kutoka `~/.claude`: mipangilio, `CLAUDE.md`, viendelezi, seva za MCP, historia |
| claude-swap | Python 3.12+, husakinishwa kwa uv au pipx | Hakuna kitu kwa `cswap run` (kwenye Windows husubiri Claude Code); `cswap auto` na programu ya menu bar huendelea kuendeshwa | Ndiyo, inapobadilisha taarifa za kuingia na kuziweka kwenye folda za `cswap run` | Kwa `cswap run`: mipangilio, `CLAUDE.md`, skills, commands, agents na rules kwa pamoja, si plugins; historia inaweza kuzimwa; seva za MCP hunakiliwa katika kila uanzishaji |
| CCS | Node.js 18+ au Bun | CCS hubaki kama mchakato mzazi; pools huongeza proxy ya ndani | Hapana kwa folda zake za akaunti; pools huhifadhi taarifa zao za kuingia | Kwa kila akaunti, kushirikiwa au kubaki kwa akaunti hiyo; historia katika context groups; seva za MCP hunakiliwa |
| clausona | TypeScript, Node.js 20+ | `claude` ya kawaida huendeshwa kupitia function ya shell; `clausona run` hubakiza Node kama mchakato mzazi; mchakato wa Node wa chinichini baada ya kila kutoka | Hapana, lakini yenyewe huhuisha tokeni za akaunti zisizotumika ili kusoma matumizi yao | Kila kitu isipokuwa faili za kila akaunti, kutoka akaunti moja kuu; mazungumzo kwa hiari; seva zilizoongezwa kwa `claude mcp add` hazishirikiwi |
| clauth | Rust | Kwa `clauth start`, clauth hubaki kama mchakato mzazi; programu yake ya terminal au daemon kwa kubadili kiotomatiki | Ndiyo, inapobadilisha taarifa za kuingia | `~/.claude` yote, au hakuna kitu |
| CAAM | Go | Hutegemea hali (mode); daemon ya hiari | Ndiyo, katika hali zake za vault na shallow | Hutegemea hali: folda moja, viendelezi vilivyochaguliwa, au historia inayoshirikiwa na mipangilio tofauti |
| cux | Go | Kifunikio (wrapper) hubaki kikiizunguka `claude` | Ndiyo | Kila kitu: folda moja |
| CCSwitcher, Claude Switcher | Programu za macOS (Swift, Python) | Programu ya menu bar | Ndiyo | Kila kitu: folda moja |

## Kasi na ukubwa

Ni ccam pekee iliyopimwa kwa ukurasa huu. Takwimu nyingine ni zile ambazo kila mradi huchapisha, na zinapima vitu tofauti, hivyo hazipangi zana kwa ubora. Ukubwa wa vipakuliwa ni wa toleo jipya zaidi tarehe 2026-12-26.

| Zana | Kasi iliyochapishwa | Kipakuliwa |
| --- | --- | --- |
| ccam | Takriban ms 4 huongezwa kwa kila uanzishaji | MB 4 hadi 5 |
| Paradev | – | MB 240 hadi 275 |
| claude-swap | – | Kifurushi cha Python; kinahitaji Python |
| CCS | – | Kifurushi cha npm; kinahitaji Node.js au Bun |
| clausona | Sehemu moja ya kumi ya sekunde au zaidi clausona yenyewe inapoanza; `claude` ya kawaida kwa kawaida huanza kutoka script iliyohifadhiwa bila hiyo | MB 1.5; inahitaji Node.js |
| clauth | – | MB 21 hadi 30 |
| CAAM | Takriban ms 50 kubadili taarifa za kuingia | MB 11 hadi 12, imebanwa |
| cux | Takriban sekunde 2 kuanzisha Claude Code upya kwenye akaunti inayofuata | MB 6.5 hadi 7 |
| CCSwitcher | – | MB 7.5 |
| Claude Switcher | – | MB 16 |

## Mambo ambayo ccam hufanya vizuri

### Taarifa za kuingia hubaki pale Claude Code ilipoziweka

ccam kamwe hainakili taarifa za kuingia za Claude kutoka mahali pamoja kwenda pengine. Taarifa za kuingia za kila akaunti hubaki katika folda yake, au kwenye macOS katika kipengele cha Keychain cha folda hiyo, na Claude Code ndiyo programu inayozihuisha. Hakuna nakala iliyohifadhiwa inayoweza kupitwa na wakati. `~/.claude` iliyopo, ikisajiliwa kwa `ccam import`, hubaki na kipengele cha Keychain ambacho `claude` ya kawaida hutumia, kwa hiyo hubaki imeingia kwa njia zote mbili.

ccam huhuisha tokeni iliyoisha muda kwenye dashibodi na kwa `ccam usage --refresh` tu. Kwa taarifa za kuingia zilizo katika Keychain ya macOS, huanzisha Claude Code kwa muda mfupi na kuiachia ihuishe tokeni. Taarifa nyingine zote za kuingia huzihuisha yenyewe, isipokuwa katika `~/.claude` iliyosajiliwa: huchukua kufuli kwanza, na hukataa wakati akaunti hiyo inaendeshwa, bila kujali Claude Code ilianzishwa vipi (vikiwemo vipindi vya chinichini na daemon yake), na pia wakati Claude Code yenyewe inahuisha taarifa hizo za kuingia. Kwa hiyo haibadilishi kamwe tokeni ambayo kipindi kinachoendelea kinaitumia.

### Kwa chaguo-msingi, hakuna kinachoendeshwa kati yako na Claude Code

ccam husoma faili moja, hukagua viungo vyake na hujibadilisha kuwa `claude` (`exec`). Kwa chaguo-msingi, unapofanya kazi hakuna mchakato wa ccam, kifunikio (wrapper), proxy wala daemon: standard input, ishara (signals) na msimbo wa kutoka ni vya Claude Code, na maombi yake huenda moja kwa moja kwa Anthropic. Windows haiwezi kubadilisha mchakato kwa namna hiyo, hivyo huko ccam huanzisha Claude Code kwa console ile ile na husubiri msimbo wake wa kutoka, bila kufanya kitu kingine. Kwa `relay = true` au `auto_switch = true`, ccam huendelea kuendeshwa kwa namna hiyo hiyo kando ya vipindi shirikishi, ili iweze kuendeleza mazungumzo kwenye akaunti nyingine; maombi ya Claude Code bado huenda moja kwa moja kwa Anthropic.

Kuanzisha akaunti kwa njia hii huongeza takriban ms 4, na chini ya ms 6 katika asilimia 95 ya uendeshaji, huku kumbukumbu ikitumika isizidi MB 12 ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) kwa hyperfine, uendeshaji 300). Kwenye kompyuta ile ile, kuanzisha kitafsiri cha Python peke yake huchukua ms 13, na Node.js ms 31, kabla programu haijafanya chochote.

### Vikundi huamua kinachoshirikiwa

Seva za MCP, `settings.json`, `CLAUDE.md`, viendelezi (agents, commands, skills, plugins) na historia ya mazungumzo ni vipengele vitano tofauti. Kikundi hutaja vipengele kinavyoshiriki na akaunti zilizomo, hivyo akaunti mbili za kazi zinaweza kushiriki historia katika kikundi cha `work` huku akaunti ya binafsi ikibaki na historia yake, na zote tatu zikashiriki seva zile zile za MCP kupitia `default`. `ccam group set work --add memory` husasisha kila akaunti ya kikundi katika mpango mmoja; [dashibodi](/features/dashboard) hufanya vivyo hivyo kwa visanduku vya kuteua, na hufifisha kipengele ambacho akaunti tayari inakipata kutoka kikundi kingine.

- Seva za MCP hupitishwa kwa `--mcp-config` wakati wa uanzishaji, kwa hiyo kwa chaguo-msingi uanzishaji haugusi kamwe `.claude.json`, faili ambayo Claude Code huiandika upya wakati inaendeshwa. ccam huandika humo tu katika hatua zinazosema hivyo waziwazi, chini ya kufuli ya Claude Code na pamoja na nakala rudufu: kwa Remote Control baada ya kuuliza, akaunti inapoacha kushiriki MCP au inapojiunga tena, `ccam mcp` inapobadilisha seva zilizonakiliwa humo, unaponakili seva kutoka `~/.claude`, na kwa `ccam mcp import`. `ccam mcp add` huongeza seva mara moja tu kwa kikundi kizima.
- Vipengele vingine ni viungo vinavyoelekea folda ya kikundi, hivyo badiliko lililofanywa katika akaunti moja huonekana papo hapo katika nyingine. Hakuna kinachonakiliwa wakati wa uanzishaji.
- Taarifa za kuingia, `.claude.json` na hali ya uendeshaji hazishirikiwi kamwe.

### Kila badiliko huonyeshwa kwanza, na nakala rudufu huhifadhiwa

`ccam group` na `ccam migrate` huchapisha mpango na huuliza kabla ya kuhamisha chochote. Faili ikitofautiana kati ya akaunti na kikundi chake, wewe ndiye unayechagua: kubaki na ya kikundi, kutumia yako, au kuunganisha JSON; ndani ya folda, nakala ya kikundi hubaki na mpango hutaja faili zinazotofautiana. Faili asili huenda `.ccam-backup/<time>/`, ccam hutoka kwenye akaunti inayoondolewa na huhamisha folda yake kwenye folda ya taka, na faili hubadilishwa kwa hatua moja ya kubadilisha jina (rename), hivyo uandishi uliokatizwa huacha faili ya zamani ikiwa salama. `--dry-run` huonyesha kile ambacho kuanzisha, kushiriki, kuhamisha usanidi, njia fupi, masasisho na marekebisho yangefanya. `ccam doctor --fix` hurekebisha viungo na ruhusa zilizoharibika.

### Mazungumzo yale yale katika akaunti inayofuata

`ccam next --auto --continue` huuliza matumizi ya kila akaunti kwa wakati mmoja, hufungua ile yenye nafasi kubwa zaidi na huendeleza mazungumzo. Historia ikishirikiwa, ni mazungumzo yale yale; vinginevyo Claude Code huyanakili kwenye akaunti mpya (`--resume <file> --fork-session`), na ccam hueleza jibu la kwanza litasoma tena tokeni ngapi.

Kikomo kinaposimamisha kipindi, hook ya plugin ya ccam huonyesha arifa kwenye terminal zinazoweza kuonyesha arifa, na `/ccam:switch` hukabidhi mazungumzo kwa akaunti nyingine. Kwa chaguo-msingi wewe ndiye unayeamua wakati wa kubadili. `auto_switch` ikiwa imewashwa (Linux, macOS), ccam huhamisha kipindi yenyewe, lakini baada tu ya Claude Code kukisimamisha kwenye kikomo, na huhamia tu akaunti ya aina moja na ile inayoiacha: kiti kingine cha shirika lile lile, au mpango mwingine wa binafsi ([maelezo zaidi](/features/auto-switch)).

Hakuna kinachofuatilia matumizi yako chinichini, na kwa chaguo-msingi uchaguzi unaofanywa kwa matumizi hubaki ndani ya shirika lile lile la Team au Enterprise, au miongoni mwa mipango ya binafsi, ccam ikijua mipango ya akaunti zote mbili, hivyo mazungumzo ya kampuni hayaishii kwenye akaunti binafsi kwa bahati mbaya. Kwa `ccam statusline`, mstari wa hali hupendekeza amri hiyo akaunti inapofikia 90%.

Script haziwezi kukusubiri, kwa hiyo `ccam --fallback work -p "…"` hubadili akaunti kwa niaba yao: akaunti ikifikia kikomo chake, amri ile ile huendeshwa tena kama akaunti yenye nafasi kubwa zaidi, na matokeo ya uendeshaji uliokamilika pekee ndiyo huchapishwa. Hitilafu isiyotokana na kikomo cha matumizi hupitishwa kama ilivyo. Kwa workers wanaoendeshwa sambamba, `ccam pick` humpa kila mmoja akaunti tofauti yenye nafasi, na zote mbili hutoka kwa msimbo 75 ikiwa hakuna akaunti yenye nafasi iliyobaki.

### Akaunti sahihi katika kila folda

`ccam folder work ~/code/company` hufanya kila uanzishaji usiotaja akaunti ndani ya folda hiyo utumie `work`, huku miradi yako mingine ikiendelea kutumia akaunti chaguo-msingi. Mpangilio huu uko katika `config.toml` ile ile ambayo kila uanzishaji husoma, kwa hiyo hauongezi muda wowote.

### Faili moja ya programu, vipakuliwa vilivyokaguliwa

ccam ni faili moja ya programu (static binary) ya takriban MB 12, isiyohitaji runtime yoyote kusakinishwa, kwa Linux, macOS na Windows. Script za usakinishaji (`install.sh`, `install.ps1`) na `ccam update` huthibitisha kila kipakuliwa kwa checksum za SHA-256 za toleo, na ccam kamwe haijisasishi bila kuuliza. Haina telemetry: maombi pekee inayotuma ni ukaguzi wa matumizi kwa Anthropic kwa ajili ya akaunti zako, sambamba, kwa muda wa kusubiri usiozidi sekunde 3 na cache ya sekunde 60; uhuishaji wa taarifa za kuingia zilizoisha muda kwenye dashibodi na kwa `ccam usage --refresh`; ukaguzi wa dashibodi kwenye GitHub kuona kama kuna toleo jipya, inapofunguliwa; na vipakuliwa unavyoomba. Kwa `usage_source = "claude"`, hata ukaguzi huo hupitia Claude Code, na ccam haitumi tokeni yoyote.

## Pale zana nyingine zinapofanya zaidi

- Paradev ni workspace kamili: huunda worktrees, huonyesha diffs na pull requests, huendesha agents kwenye cloud na ina programu za simu. ccam huendesha Claude Code pekee.
- claude-swap, clauth na CCSwitcher zinaweza kubadili taarifa za kuingia chini ya kipindi kinachoendelea kabla akaunti haijafikia kikomo, na cux huanzisha kipindi upya kwenye akaunti inayofuata kwa chaguo-msingi. ccam hubadili uendeshaji wa `-p` kwa `--fallback`, na huhamisha kipindi shirikishi yenyewe pale tu `auto_switch` imewashwa (Linux, macOS), na baada tu ya Claude Code kukisimamisha kwenye kikomo; vinginevyo wewe ndiye unayekihamisha, ukisaidiwa na arifa kwenye kikomo na `/ccam:switch`.
- Kwenye Windows bila Developer Mode, ccam hushiriki folda lakini haiwezi kushiriki faili moja moja kama `settings.json` (katika hali hiyo `ccam add` ya kwanza hushiriki seva za MCP na viendelezi pekee); claude-swap na CCS badala yake huzinakili huko.
- CCSwitcher, Claude Switcher, claude-swap na CCS zina programu yake ya menu bar ya macOS; menyu ya ccam inahitaji SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap na Claude Switcher husimamia pia Codex na agents wengine wa kuandika msimbo.
- clausona pia huwasha na kuzima seva za MCP kwa kila akaunti (ccam huamua hilo kwa kikundi), hufuatilia yenyewe gharama ya tokeni kwenye kompyuta (ccam hukokotoa tokeni kwa `ccam tokens` na huiachia [ccusage](https://ccusage.com) kazi ya gharama: `ccam ccusage`), na huja na plugins za Claude Code zinazoendesha makundi ya workers katika tmux na terminal nyingine.
- CAAM, CCSwitcher na Claude Switcher husakinishwa kwa Homebrew, na clauth na CAAM hutia sahihi checksum za matoleo yao. ccam husakinishwa pia kwa Homebrew, na hukagua checksum bila sahihi.

## Ipi inakufaa?

Hakuna zana iliyo bora kwa kila mtu. Kwa kuendesha akaunti kadhaa za Claude Code kutoka terminal, tunapendekeza ccam, na sisi ndio tunaoitengeneza, kwa hiyo linganisha majedwali na mahitaji yako mwenyewe.

- **ccam**: akaunti sambamba, usanidi mmoja unaoshirikiwa, mazungumzo yale yale katika akaunti inayofuata na, kwa chaguo-msingi, hakuna kinachoendeshwa kando ya Claude Code. Bure, bila kujisajili, kwenye Linux, macOS na Windows.
- **Paradev**: aina kadhaa za agents katika programu moja ya desktop, pamoja na worktrees na mapitio ya msimbo, kwenye macOS. Bure kwa kazi ya kwenye kompyuta yako; ufikiaji wa mbali, programu za simu na cloud ni za kulipia.
- **claude-swap, clauth au CCSwitcher**: kipindi kinachoendelea kinachobadili akaunti kabla ya kikomo. claude-swap na clauth zinaweza pia kuendesha akaunti sambamba; CCSwitcher ni programu ya menu bar ya macOS yenye akaunti moja hai.
- **CCS**: models za wengine na za ndani kando ya akaunti zako za Claude, na Codex.
- **clausona, clauth au CAAM**: akaunti za Codex pia, zinazosimamiwa kutoka terminal.
- **[alias za kawaida za shell](/compare/aliases)**: akaunti mbili bila kushiriki chochote.

Kama unaruhusiwa kutumia zaidi ya akaunti moja au la, hilo hutegemea masharti yanayohusu kila akaunti. Soma masharti hayo kabla ya kuanza.

**Viti vya Team na Enterprise.** Akaunti zinapochaguliwa kiotomatiki (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kitufe `n` cha dashibodi na, ukishaiwasha, [`auto_switch`](/features/auto-switch)), ccam hubadili pia kati ya viti vya shirika lile lile la Claude Team au Enterprise, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.
