---
title: "ccam da sauran masu sauya asusun Claude Code"
description: "ccam da Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux da sauran masu sauya asusun Claude Code: fasali, farashi, gudu da mafi dacewar amfani."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Kayan aikin sauya asusun Claude Code suna bin ɗaya daga cikin hanyoyi biyu. Yawancinsu suna musanya shiga a cikin foldar `~/.claude` guda ɗaya, don haka asusu ɗaya ne kawai ke aiki a lokaci guda. Wasu kuma, har da ccam, suna ba kowane asusu foldarsa ta `CLAUDE_CONFIG_DIR`, saboda haka kowane asusu yana kasancewa a shiga, kuma asusai da dama za su iya aiki tare. ccam yana ƙara raba saituna da sabobin MCP, yana kuma ci gaba da tattaunawa a foldar wani asusu. Paradev manhaja ce ta desktop don gudanar da coding agents da yawa, kuma sauya asusu yana cikin fasalolinta.

A taƙaice: ccam ya fi dacewa idan kana amfani da Claude Code a terminal da asusai da dama, kuma kana son shi kyauta, ba tare da yin rajista ba, kuma, ta tsohuwa, babu abin da ke gudana tare da shi. Paradev ya fi dacewa idan kana son manhaja ɗaya don Claude Code, Codex da sauran agents. Kayan aikin da ke musanya shiga ya dace idan kana son zaman da ke gudana ya sauya asusu kafin ya kai iyaka. [Wanne ya dace da kai?](#which-one-fits) yana da cikakken bayani.

## Musanya shiga ɗaya, ko foldoji daban-daban?

**Musanya shiga** yana nufin saituna, sabobin MCP da tarihi guda ɗaya ne, domin folda ɗaya ce kawai. Sauyawa yana da sauri, kuma zaman da ke gudana zai iya ɗaukar sabuwar shigar, ko da yake sabbin sigogin Claude Code na iya riƙe wannan zaman har sai ka tabbatar da canjin asusun. Amma asusu ɗaya ne kawai ke aiki a kowane lokaci, kuma shi ne dukan terminals da editors ɗinka ke amfani da shi.

Don musanyawa, kayan aikin yana ajiye kwafin shigar sauran asusai duka, sannan ya saka wanda ake so a wurinsa. Claude Code yana maye gurbin refresh token na shiga duk lokacin da yake sabunta ta, saboda haka dole ne kowane kwafin da aka ajiye ya ci gaba da dacewa da zaman da ke gudana. Asusan da suka fita daga shiga, ko suke buƙatar sake `/login` bayan sauyawa, suna cikin matsalolin da waɗannan projects suka fi yawan gyarawa.

**Foldoji daban-daban** ita ce hanyar da [takardun Claude Code suka bayyana](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Kowane asusu yana kasancewa a shiga, kuma za ka iya gudanar da zaman asusun aiki da na asusun kanka gefe da gefe. Kowace shiga tana zama a foldarta, inda Claude Code ke sabunta ta kamar yadda ya saba. Illar wannan hanya ita ce kowace folda tana farawa da nata saitunan, sabobin MCP da tarihi, sai dai idan wani kayan aiki ya raba su.

## Kwatanta kayan aikin

An ɗauko waɗannan bayanai daga takardu da source code na kowane project a ranar 2026-12-26. Babu ɗaya daga cikin sauran kayan aikin da aka girka ko aka gudanar don wannan shafi.

| Kayan aiki | Hanya | Asusai a lokaci ɗaya | Amfanin awa 5 da na mako | Idan an kai iyaka | Tsarukan aiki |
| --- | --- | --- | --- | --- | --- |
| ccam | Foldoji daban-daban | E | E, `ccam usage` | Sanarwar desktop, tare da plugin ɗin ccam; `ccam next --auto --continue` yana matsar da tattaunawar zuwa asusun da ya fi sarari, ko an raba tarihi ko ba a raba ba; `/ccam:switch` yana miƙa ta ga asusun da ka ambata ko na gaba; `auto_switch` (Linux, macOS), idan ka kunna shi, yana matsar da ita da kansa; `ccam --fallback` yana sake gudanar da ayyukan `-p`; `ccam pick` yana rarraba workers | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Manhajar desktop; folda ga kowane asusu, ko shigar da ake ajiyewa a router na Paradev | E | E, a cikin manhajar | Asusan Local: sababbin agents suna farawa a na farko a jerinka mai sarari, kuma a tattaunawar da ta tsaya kana zaɓar **Switch account**; asusan Managed: router ɗinsa yana gwada su bi da bi | macOS; Linux (na gwaji) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Yana musanya shiga; foldoji daban-daban da `cswap run` | E, da `cswap run` | E | `cswap auto` yana sauya shiga idan amfani ya kai wani mataki (90% ta tsohuwa); zaman da ke gudana yana ci gaba bayan ka tabbatar, ko ba tare da tambaya ba idan ka kashe wannan tabbatarwar | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Foldoji daban-daban; proxy a kwamfutarka don tarin asusai | E | Wani ɓangare: manhajarsa ta menu bar a macOS; ga asusan proxy kuma umarni da web dashboard | Asusan da aka ƙara a proxy suna karɓar aiki daga juna; asusan da ke da foldarsu ba sa yi | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Foldoji daban-daban | E | E | Routes suna zaɓar asusun da ke da sauran quota kafin `clausona run` ya fara, suna iya jiran sake saiti, kuma suna ba kowane worker asusu dabam; zaman da ke gudana yana nan yadda yake | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Yana musanya shiga; foldoji daban-daban da `clauth start` | E, da `clauth start` | E | Jerin asusan maye na zaɓi wanda ke sauyawa jim kaɗan kafin iyaka, muddin manhajar terminal ɗinsa ko daemon yana gudana | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Yana musanya shiga, ko profiles da aka ware | E, da profiles da aka ware | E | `caam run` yana sake gwada umarnan da ba na mu'amala ba a wani asusu | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Yana musanya shiga, kuma yana naɗe `claude` | A'a, asusu ɗaya mai aiki | E | Yana musanya shiga, ya sake fara Claude Code, sannan ya ci gaba da wannan tattaunawar | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Yana musanya shiga | A'a | E | Sauyawa idan amfani ya kai wani mataki, idan ka kunna | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Yana musanya shiga | A'a | E | Sauyawa a 100%, idan ka kunna | macOS |

ccswap fork ne na claude-swap, wanda ke sarrafa shigar Codex ma. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) da [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) su ma suna ba kowane asusu foldarsa. Da yawa daga cikin waɗannan kayan aikin suna kula da wasu coding agents ma, kamar Codex ko Gemini.

## Farashi da lasisi

| Kayan aiki | Farashi | Lasisi | Rajista a wurin mai ƙera |
| --- | --- | --- | --- |
| ccam | Kyauta, kowane fasali | MIT | A'a |
| Paradev | Tsarin Free: manhajar desktop, command line da local workspaces, tare da asusai da dama. [Tsare-tsaren biyan kuɗi](https://paradev.com/pricing): Pro $20 ga kowane mai amfani a wata ($16 idan ana biya na shekara) yana ƙara samun dama daga nesa, manhajojin waya, automations da cloud workspaces; Team $60 ($54 idan ana biya na shekara); Ultra $200; Enterprise idan an nema | MIT | E, da GitHub ko Google, a tsarin Free ma |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Kyauta | MIT | A'a |
| CAAM | Kyauta | MIT tare da ƙarin sharaɗi da ba ya ba OpenAI ko Anthropic wani haƙƙi | A'a |
| cux | Kyauta | GPL-3.0 | A'a |
| Claude Switcher | Kyauta | MIT bisa README ɗinsa; repository ɗin ba shi da fayil ɗin lasisi | A'a |

A kowane hali, ana biyan kuɗin tsarin Claude naka ga Anthropic. Babu kayan aikin da ke wannan shafi da ya haɗa da amfanin Claude.

## Fasali da fasali

"–" yana nufin cewa takardun ko source code ba su nuna fasalin ba. Sharuɗɗa suna cikin ƙwayar tebur.

| Fasali | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Asusai da dama a lokaci ɗaya | E | E | E | E | E | E | E | A'a | A'a | A'a |
| Yana matsar da zaman da ke gudana da kansa | Na zaɓi, a iyaka (Linux, macOS) | Asusan Managed, ta router ɗinsa | Na zaɓi | Asusan proxy | – | Na zaɓi | Na zaɓi, a tmux ko WezTerm | E | Na zaɓi | Na zaɓi |
| Yana sauya zaman da ke gudana kafin iyaka | A'a | – | E | – | – | E | – | Da ƙaramin mataki | E | – |
| Wannan tattaunawar a asusu na gaba | E, a matsayin kwafi idan ba a raba tarihi ba | E | E | Idan an raba tarihi | Idan an raba tarihi | E | Idan an raba tarihi | E | E | E |
| Yana sake gudanar da aikin `claude -p` a iyaka | E | – | – | – | – | – | E | – | – | – |
| Yana zaɓar asusu mai sarari don sabon agent ko rubutun umarni | E, bisa amfani | E, bisa jerinka | E, ta canza shiga | Asusan proxy | E, bisa amfani | E | E, bisa amfani | – | – | – |
| Zaɓar abubuwan da asusai ke rabawa | Kowane abu, ga kowane rukuni | Jerin da aka tsara | Saituna da tarihi | Saituna da tarihi | Tarihi | Duka ko babu | Extensions, abu bayan abu | Folda ɗaya | Folda ɗaya | Folda ɗaya |
| Asusu ga kowace foldar project | E | – | E | – | E | – | E | E | – | – |
| API keys | E | E | E, ba da `cswap run` ba | E | E | E | E | – | – | – |
| Ƙidayar tokens ko kuɗi | Tokens; kuɗi ta ccusage | Duka biyun | Tokens | Duka biyun | Duka biyun | Duka biyun | Duka biyun | Tokens | Duka biyun | – |
| Sauran coding agents | A'a | Codex da wasu da dama | A'a | Codex, Droid | Codex | Codex | Codex, Gemini da ƙari | – | A'a | Codex |
| Hanyar mu'amala banda umarni | Terminal dashboard, menu bar ta SwiftBar | Manhajar desktop | Terminal dashboard, menu bar | Web dashboard, menu bar | Terminal dashboard | Terminal dashboard | Terminal da web dashboards | – | Menu bar, widgets | Menu bar |
| Yana ƙirƙirar git worktree ga kowane agent | Zaman Remote Control kaɗai | E | Zaman Remote Control kaɗai | – | Da plugins ɗinsa | – | – | – | – | – |
| Output na JSON don rubutun umarni | E | E | E | E | E | E | E | Wasu umarni | – | – |

## Abin da kowane kayan aiki ke bayarwa, da ko ccam yana da shi

| Kayan aiki | Abin da ya yi fice a kai | A ccam |
| --- | --- | --- |
| Paradev | Taga ɗaya don agents da dama: worktree ga kowane aiki, diffs da pull requests, cloud workspaces, manhajojin waya, automations | Asusai da dama, amfaninsu, saiti da tarihi da aka raba: E. Daga waya: da [Remote Control na Claude Code](/guides/remote-control). Worktrees, diffs, cloud workspaces da automations: A'a |
| claude-swap | Yana sauyawa kafin iyaka; taga Claude Desktop ga kowane asusu; fitarwa da shigo da asusai | Taga ta Claude Desktop ga kowane asusu, da `ccam desktop` (macOS, Windows; na gwaji). Yana matsar da zama ne kawai bayan iyaka; babu fitarwa |
| CCS | Models na wasu kamfanoni da na gida, web dashboard, proxy da ke raba buƙatu | [Asusan API key](/features/api) don endpoints masu tsarin Anthropic, terminal dashboard; babu proxy |
| clausona | Routes da ke zaɓar asusu ga kowane gudu, kunnawa ko kashe sabobin MCP ga kowane asusu, plugins masu gudanar da tarin workers | `ccam pick` da `ccam next --auto` suna zaɓa bisa amfani, rukunoni ne ke yanke wanda ke samun sabobin MCP, [`ccam agent`](/features/agent) yana gudanar da subagents a wasu asusai |
| clauth | Jerin asusan maye, miƙa prompt ga wani asusu daga cikin Claude Code, tambayoyin izini a waya | `auto_switch` bayan iyaka, `ccam agent`; daga waya da Remote Control |
| CAAM | Agents da dama, sake gwada `claude -p`, cooldowns da health scores, sync ta SSH | Sake gwadawa da `--fallback`, da bayanin iyaka da ke tsallake asusan da suka cika; babu sauran agents, babu sync |
| cux | Yana ci gaba da zaman da ya tsaya da kansa, tarin asusai ga kowane project, sake gwadawa bayan kuskuren API | `auto_switch`, da [asusu ɗaya ga kowace folda](/features/folder); babu tarin asusai, babu sake gwadawa bayan kuskuren API |
| CCSwitcher, Claude Switcher | Amfani da sauyawa a menu bar na macOS | Amfani a terminal, [dashboard](/features/dashboard) da layin matsayi na Claude Code, da kuma a menu bar da `ccam menubar`, wanda ke buƙatar SwiftBar |

## Orca, T3 Code da cc-switch

Waɗannan manhajojin desktop guda uku suna yin abubuwa da yawa fiye da sauya asusu, don haka ba sa cikin teburan da ke sama. Dukansu kyauta ne, ƙarƙashin lasisin MIT, kuma suna aiki a macOS, Windows da Linux. An ɗauko bayanin daga takardunsu da source code ɗinsu a 2026-12-26; ba a shigar ko gudanar da ko ɗaya ba.

- **[Orca](https://github.com/stablyai/orca)** yana gudanar da nau'o'in agents da yawa a taga ɗaya, tare da manhajar waya. Kowane asusun Claude da ka ƙara yana samun foldarsa, kuma zaɓar wani asusu yana shafar sababbin zama. Yana nuna amfanin kowane asusu, kuma zai iya matsar da zama zuwa na gaba a iyaka; takardun sun bayyana hakan ga Codex, source code ɗin kuma ya haɗa da Claude ma. Yana aika bayanan amfani a ƙarƙashin lambobin shaida na bazuwar sai ka kashe hakan.
- **[T3 Code](https://github.com/pingdotgg/t3code)** yana sarrafa Claude Code, Codex da sauran agents daga desktop, browser ko waya. Don asusun Claude na biyu, kai ne kake ƙirƙirar folda, ka shiga a can da `CLAUDE_CONFIG_DIR`, sannan ka ƙara ta a saituna. Tattaunawa tana zama a foldar da ta fara, kuma da gangan babu sauyawa ta atomatik. Yana aika wasu bayanan amfani sai ka kashe hakan.
- **[cc-switch](https://github.com/farion1231/cc-switch)** yana sauya provider da model da Claude Code, Codex da sauran kayan aiki suke amfani da su. Idan akwai tsare-tsaren biyan kuɗi na Claude da yawa, ko dai ya musanya shiga ga kowane terminal da editor a lokaci ɗaya, ko ya buɗe terminal a foldar asusun. Yana nuna kason amfani da ya rage a tsarin biyan kuɗin, kuma da gangan aka tsara shi kada ya sauya asusu idan ɗaya yana kusa ƙarewa.

ccam asusai kawai yake kula da su, a terminal ɗin da kake amfani da shi: yana raba saitin abu bayan abu, yana ci gaba da tattaunawa a matsayin wani asusu, kuma yana zaɓar asusai don rubutun umarni. Idan kana son manhaja a kewaye da agents ɗinka, zaɓi Orca ko T3 Code; idan kana yawan sauya providers da models, cc-switch.

## Paradev ko ccam?

Paradev (wanda a da ake kira Superset) wurin aiki ne, ccam kuma mai fara aiki ne (launcher). Duka biyun za su iya ba kowane asusu foldarsa, su nuna amfanin awa 5 da na mako na kowane asusu, su raba saituna, extensions da sabobin MCP, kuma su ci gaba da tattaunawa a matsayin wani asusu. Sun bambanta a waɗannan:

- **Inda kake aiki.** Jerin asusan Paradev yana shafar agents da aka fara ta Paradev ne kawai: a manhajarsa, terminals ɗinsa ko da command line ɗinsa. ccam yana aiki a kowane terminal da cikin rubutun umarni, har a Windows.
- **A iyaka.** A asusan Local, Paradev yana fara sababbin agents a na farko a jerinka mai sarari, kai kuma ka matsar da tattaunawar da ta tsaya da kanka. A asusan Managed, router ɗinsa yana gwada su bi da bi. ccam yana zaɓa bisa sarari da kowane asusu ke da shi, yana sake gudanar da ayyukan `claude -p` da `--fallback`, kuma yana matsar da zaman da ya tsaya da kansa idan ka kunna `auto_switch` (Linux, macOS).
- **Inda shiga ke zuwa.** Fom ɗin Paradev na ƙara asusu yana farawa a **Managed**, wanda ke ajiye shigar a router na Paradev don ta yi aiki a cloud workspaces ma. Buƙatun Claude Code suna wucewa ta wannan router ɗin kenan, bisa [bayanan masu haɓaka Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), ko da yake FAQ ɗinsa ya ce Paradev ba ya taɓa sa kiran model ya bi ta proxy. **Local** yana riƙe shigar a kwamfutarka. A ccam, shiga tana zama a kwamfutarka koyaushe, kuma buƙatu suna zuwa kai tsaye ga endpoint na asusun.
- **Rabawa.** Paradev yana raba jerin da aka tsara. A ccam kana zaɓa abu bayan abu, asusu bayan asusu.
- **Rajista da telemetry.** Paradev yana buƙatar shiga, kuma yana aika bayanan amfani sai dai ka kashe hakan. ccam ba shi da ɗayan biyun.
- **Duk abin da ke kewaye da agent.** Worktrees, diffs, pull requests, burauza, cloud workspaces da manhajojin waya suna Paradev, ba a ccam ba.

## Yadda aka gina su

| Kayan aiki | An rubuta shi da | Yayin da Claude Code ke aiki | Yana kwafar shiga tsakanin wurare | Abin da asusai za su iya rabawa |
| --- | --- | --- | --- | --- |
| ccam | Go, static binary ɗaya | Babu komai ta tsohuwa: ccam yana maye gurbin kansa da `claude` (a Windows, inda hakan ba zai yiwu ba, yana jiran Claude Code ya fita); idan `relay` ko `auto_switch` yana kunne, ccam yana ci gaba da gudana tare da zaman mu'amala, kuma da `--fallback` da `ccam agent` yana zama parent process | A'a | Rukunoni: kowanne yana ambaton abubuwan da yake rabawa da asusansa; asusu zai iya kasancewa a rukunoni da dama |
| Paradev | TypeScript, manhajar desktop (Electron) | Manhajar da service ɗinta na bayan fage; asusan Managed suna ƙara router na Paradev | Asusan Local: a'a; ana ajiye asusan Managed a router | Jeri da aka tsara daga `~/.claude`: saituna, `CLAUDE.md`, extensions, sabobin MCP, tarihi |
| claude-swap | Python 3.12+, ana girka shi da uv ko pipx | Babu komai da `cswap run` (a Windows yana jiran Claude Code); `cswap auto` da manhajar menu bar suna ci gaba da gudana | E, idan yana musanya shiga, da kuma zuwa foldojin `cswap run` | Da `cswap run`: saituna, `CLAUDE.md`, skills, commands, agents da rules tare, ba plugins ba; za a iya kashe tarihi; yana kwafar sabobin MCP a kowace farawa |
| CCS | Node.js 18+ ko Bun | CCS yana zama parent process; tarin asusai suna ƙara proxy a kwamfutarka | A'a ga foldojin asusansa; tarin asusai suna da nasu bayanan shiga | Ana raba kowane abu ko a bar shi na gida, ga kowane asusu; tarihi a context groups; yana kwafar sabobin MCP |
| clausona | TypeScript, Node.js 20+ | `claude` kai tsaye yana gudana ta shell function; `clausona run` yana barin Node a matsayin parent; Node process a bayan fage bayan kowace fita | A'a, amma yana sabunta token na asusan da ba sa aiki da kansa don ya karanta amfaninsu | Komai ban da fayilolin kowane asusu, daga babban asusu ɗaya; tattaunawa idan ka so; ba ya raba sabobin da aka ƙara da `claude mcp add` |
| clauth | Rust | Da `clauth start`, clauth yana zama parent process; manhajar terminal ɗinsa ko daemon don sauyawa ta atomatik | E, idan yana musanya shiga | Dukan `~/.claude`, ko babu komai |
| CAAM | Go | Ya danganta da yanayin aiki; daemon idan ka so | E, a yanayin vault da shallow ɗinsa | Ya danganta da yanayin aiki: folda ɗaya, extensions da aka zaɓa, ko tarihi da aka raba tare da saituna daban |
| cux | Go | Wrapper yana zama a kewaye da `claude` | E | Komai: folda ɗaya |
| CCSwitcher, Claude Switcher | Manhajojin macOS (Swift, Python) | Manhajar menu bar | E | Komai: folda ɗaya |

## Gudu da girma

ccam kaɗai aka auna don wannan shafi. Sauran lambobin abin da kowane project ya wallafa ne, kuma suna auna abubuwa daban-daban, don haka ba sa jera kayan aikin bisa mafi kyau. Girman saukarwa na sakin baya-bayan nan ne a ranar 2026-12-26.

| Kayan aiki | Gudun da aka wallafa | Saukarwa |
| --- | --- | --- |
| ccam | Kusan 4 ms da ake ƙarawa a kowace farawa | 4 zuwa 5 MB |
| Paradev | – | 240 zuwa 275 MB |
| claude-swap | – | Kunshin Python; yana buƙatar Python |
| CCS | – | Kunshin npm; yana buƙatar Node.js ko Bun |
| clausona | Kashi ɗaya cikin goma na daƙiƙa ko fiye idan clausona kansa ya fara; `claude` kai tsaye yawanci yana farawa daga rubutun da aka adana (cached) ba tare da shi ba | 1.5 MB; yana buƙatar Node.js |
| clauth | – | 21 zuwa 30 MB |
| CAAM | Kusan 50 ms don sauya shiga | 11 zuwa 12 MB, a matse |
| cux | Kusan daƙiƙa 2 don sake fara Claude Code a asusu na gaba | 6.5 zuwa 7 MB |
| CCSwitcher | – | 7.5 MB |
| Claude Switcher | – | 16 MB |

## Abin da ccam ya ƙware a kai

### Bayanan shiga suna zama inda Claude Code ya ajiye su

ccam ba ya taɓa kwafar shigar Claude daga wani wuri zuwa wani. Shigar kowane asusu tana zama a foldarsa, ko a macOS a cikin abin Keychain na wannan foldar, kuma Claude Code ne ke sabunta ta. Babu wani kwafi da aka ajiye wanda zai iya daina dacewa da ainihin shigar. `~/.claude` da kake da shi, idan ka yi masa rajista da `ccam import`, yana riƙe abin Keychain da `claude` kai tsaye ke amfani da shi, don haka yana kasancewa a shiga ko ta wace hanya ka fara shi.

ccam yana sabunta token da ya ƙare ne kawai a dashboard da kuma da `ccam usage --refresh`. Ga shigar da ke cikin Keychain na macOS, yana fara Claude Code na ɗan lokaci ya sa shi ya sabunta token ɗin. Duk wata shiga daban kuwa yana sabunta ta da kansa, sai dai a `~/.claude` da aka shigo da shi: yana fara ɗaukar kulle, kuma yana ƙi idan wannan asusun yana aiki, ko ta yaya aka fara Claude Code (har da zaman bayan fage da daemon ɗinsu), ko kuma idan Claude Code kansa yana sabunta wannan shigar. Ta haka ba ya taɓa canza token a ƙarƙashin zaman da ke gudana.

### Ta tsohuwa, babu abin da ke gudana tsakaninka da Claude Code

ccam yana karanta fayil ɗaya, ya duba mahaɗansa, sannan ya maye gurbin kansa da `claude` (`exec`). Ta tsohuwa, yayin da kake aiki babu process na ccam, wrapper, proxy ko daemon: standard input, signals da lambar fita na Claude Code ne, kuma buƙatunsa suna zuwa kai tsaye ga Anthropic. Windows ba zai iya maye gurbin process ba, shi ya sa a can ccam yana fara Claude Code a console ɗaya, ya jira lambar fitarsa, ba tare da ya yi wani abu dabam ba. Da `relay = true` ko `auto_switch = true`, ccam yana ci gaba da gudana haka tare da zaman mu'amala, don ya iya ci gaba da tattaunawa a wani asusu; duk da haka, buƙatun Claude Code suna zuwa ga Anthropic ba tare da sun bi ta ccam ba.

Fara asusu ta wannan hanya yana ƙara kusan 4 ms, ƙasa da 6 ms a percentile na 95, da ƙwaƙwalwa mafi yawa ta 12 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) da hyperfine, gudu 300). A wannan kwamfutar tafi-da-gidanka, fara Python interpreter kaɗai yana ɗaukar 13 ms, Node.js kuma 31 ms, kafin shirin ya yi wani abu.

### Rukunoni ne ke tsara abin da ake rabawa

Sabobin MCP, `settings.json`, `CLAUDE.md`, extensions (agents, commands, skills, plugins) da tarihin tattaunawa abubuwa biyar ne daban-daban. Rukuni yana ambaton abubuwan da yake rabawa da asusan da ke cikinsa. Don haka asusun aiki biyu za su iya raba tarihi a rukunin `work`, asusun kanka kuma ya riƙe nasa, sannan dukansu uku su raba sabobin MCP iri ɗaya ta `default`. `ccam group set work --add memory` yana sabunta kowane asusu na rukunin a shiri ɗaya; [dashboard](/features/dashboard) yana yin haka da akwatunan zaɓi, kuma yana dusashe abin da asusu ke samu tuni daga wani rukuni.

- ccam yana miƙa sabobin MCP da `--mcp-config` lokacin farawa, shi ya sa ta tsohuwa farawa ba ta taɓa `.claude.json`, wato fayil ɗin da Claude Code ke sake rubutawa yayin da yake aiki. ccam yana rubutu a can ne kawai a matakan da suka faɗi haka, ƙarƙashin kullen Claude Code kuma tare da kwafin ajiya: don Remote Control bayan ya tambaya, idan asusu ya bar rabon MCP ko ya koma cikinsa, idan `ccam mcp` ya canza sabobin da aka kwafa a can, idan ka kwafi sabobin daga `~/.claude`, da kuma don `ccam mcp import`. `ccam mcp add` yana ƙara sabar sau ɗaya ga dukan rukunin.
- Sauran abubuwan mahaɗai ne zuwa foldar rukunin, don haka canjin da ka yi a wani asusu yana bayyana a sauran nan take. ccam ba ya kwafar komai lokacin farawa.
- Ba a taɓa raba bayanan shiga, `.claude.json` ko yanayin aiki ba.

### Kowane canji ana nuna shi tukuna, a kuma ajiye kwafi

`ccam group` da `ccam migrate` suna buga shiri, su tambaye ka kafin su matsar da wani abu. Idan fayil ya bambanta tsakanin asusu da rukuninsa, kai ne za ka zaɓa: a riƙe na rukunin, a yi amfani da naka, ko a haɗa JSON ɗin. A cikin foldoji kuwa, kwafin rukunin yana zama, kuma shirin yana ambaton fayilolin da suka bambanta. Fayilolin asali suna zuwa `.ccam-backup/<time>/`. Asusun da ka cire, ccam yana fitar da shi daga shiga, foldarsa kuma ta tafi foldar shara. ccam yana maye gurbin fayil da rename ɗaya, saboda haka idan rubutu ya katse, tsohon fayil ɗin yana nan. `--dry-run` yana nuna abin da farawa, rabawa, kwafar saiti, gajerun umarni, sabuntawa da gyare-gyare za su yi. `ccam doctor --fix` yana gyara mahaɗai da izinin da suka lalace.

### Wannan tattaunawar a asusu na gaba

`ccam next --auto --continue` yana tambayar amfanin kowane asusu a lokaci ɗaya, ya buɗe wanda ya fi sarari, sannan ya ci gaba da tattaunawar. Idan an raba tarihi, tattaunawa ɗaya ce; idan ba a raba ba, Claude Code yana kwafar ta zuwa sabon asusun (`--resume <file> --fork-session`), kuma ccam yana faɗin tokens nawa amsar farko za ta sake karantawa.

Idan iyaka ta dakatar da zama, hook na plugin ɗin ccam yana nuna sanarwa a terminals masu goyon bayanta, kuma `/ccam:switch` yana miƙa tattaunawar ga wani asusu. Ta tsohuwa, kai ne kake yanke shawarar lokacin sauyawa. Idan `auto_switch` yana kunne (Linux, macOS), ccam yana matsar da zaman da kansa, amma sai bayan Claude Code ya dakatar da shi a iyaka, kuma sai zuwa asusu irin wanda ya baro: wata kujera ta wannan ƙungiyar, ko wani tsarin kai ([cikakken bayani](/features/auto-switch)).

Babu abin da ke sa ido kan amfaninka a bayan fage. Ta tsohuwa kuma, zaɓi bisa amfani yana kasancewa a cikin ƙungiyar Team ko Enterprise ɗaya, ko tsakanin tsare-tsaren kai, muddin ccam ya san tsarin asusan biyu, don haka tattaunawar kamfani ba za ta faɗa asusun kanka bisa kuskure ba. Da `ccam statusline`, layin matsayi yana ba da shawarar umarnin da zarar wani asusu ya kai 90%.

Rubutun umarni ba za su iya jiranka ba, shi ya sa `ccam --fallback work -p "…"` yana sauyawa a madadinsu: idan asusun ya kai iyakarsa, umarnin yana sake gudana da asusun da ya fi sarari, kuma ccam yana buga output na gudun da ya kammala kaɗai. Idan gazawar ba ta iyakar amfani ba ce, ccam yana miƙa ta yadda take. Ga workers masu aiki a lokaci guda, `ccam pick` yana ba kowanne asusu dabam mai sarari, kuma dukansu biyu suna fita da lamba 75 idan babu asusun da ya rage da sarari.

### Asusun da ya dace a kowace folda

`ccam folder work ~/code/company` yana sa duk farawar da babu sunan asusu a cikin wannan foldar ta yi amfani da `work`, yayin da sauran projects ɗinka suke ci gaba da amfani da asusun tsoho. Saitin yana cikin `config.toml` ɗin da kowace farawa ke karantawa dama, don haka ba ya ƙara lokaci.

### Binary ɗaya, saukarwa da aka tantance

ccam static binary ne na kusan 12 MB, babu runtime da za ka girka, don Linux, macOS da Windows. Rubutun girkawa (`install.sh`, `install.ps1`) da `ccam update` suna tantance kowace saukarwa da SHA-256 checksums na sakin, kuma ccam ba ya taɓa sabunta kansa ba tare da ya tambaye ka ba. Ba shi da telemetry: buƙatun da yake yi kawai su ne neman amfanin asusanka daga Anthropic, a lokaci ɗaya, da iyakar lokaci ta daƙiƙa 3 da cache na daƙiƙa 60; sabunta shigar da ta ƙare a dashboard da kuma da `ccam usage --refresh`; dubawar da dashboard ke yi a GitHub game da sabon saki idan ya buɗe; da saukarwar da ka nema. Da `usage_source = "claude"`, har neman amfanin ma yana bi ta Claude Code, kuma ccam ba ya aika token.

## Inda sauran kayan aikin suka fi ccam

- Paradev cikakken wurin aiki ne: yana ƙirƙirar worktrees, yana nuna diffs da pull requests, yana gudanar da agents a cloud, kuma yana da manhajojin waya. ccam yana gudanar da Claude Code ne kawai.
- claude-swap, clauth da CCSwitcher suna iya sauya shiga a ƙarƙashin zaman da ke gudana kafin asusun ya kai iyaka, kuma cux yana sake fara zaman a asusu na gaba ta tsohuwa. ccam yana sauya gudun `-p` da `--fallback`, amma yana matsar da zaman mu'amala da kansa ne kawai idan `auto_switch` yana kunne (Linux, macOS), kuma sai bayan Claude Code ya dakatar da zaman a iyaka. In ba haka ba, kai ne kake matsar da shi, da taimakon sanarwa a iyakar da `/ccam:switch`.
- A Windows ba tare da Developer Mode ba, ccam yana raba foldoji, amma ba zai iya raba fayil guda kamar `settings.json` ba (a lokacin, `ccam add` na farko yana raba sabobin MCP da extensions kaɗai); claude-swap da CCS kuwa suna kwafar irin waɗannan fayiloli a can.
- CCSwitcher, Claude Switcher, claude-swap da CCS suna da manhajar menu bar ta macOS ta kansu; menu ɗin ccam yana buƙatar SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap da Claude Switcher suna sarrafa Codex da wasu coding agents ma.
- clausona yana kunnawa da kashe sabobin MCP ga kowane asusu (ccam yana yanke wannan ta rukuni), yana bin diddigin kuɗin tokens a kwamfutarka da kansa (ccam yana ƙirga tokens da `ccam tokens`, ya bar kuɗi ga [ccusage](https://ccusage.com): `ccam ccusage`), kuma yana samar da plugins na Claude Code masu gudanar da tarin workers a tmux da sauran terminals.
- Ana girka CAAM, CCSwitcher da Claude Switcher da Homebrew, kuma clauth da CAAM suna sa hannu a kan checksums na sakinsu. ccam ma ana girka shi da Homebrew, kuma yana duba checksums ba tare da sa hannu ba.

## Wanne ya dace da kai?

Babu kayan aikin da ya fi dacewa ga kowa. Don gudanar da asusun Claude Code da dama daga terminal, muna ba da shawarar ccam, kuma mu ne muke yin sa, don haka ka duba teburan bisa buƙatunka.

- **ccam**: asusai gefe da gefe, saiti ɗaya da suke rabawa, wannan tattaunawar a asusu na gaba, kuma, ta tsohuwa, babu abin da ke gudana tare da Claude Code. Kyauta, ba tare da yin rajista ba, a Linux, macOS da Windows.
- **Paradev**: nau'ikan agents da dama a manhajar desktop ɗaya, tare da worktrees da duba code, a macOS. Kyauta ga aikin a kwamfutarka; samun dama daga nesa, manhajojin waya da cloud na biyan kuɗi ne.
- **claude-swap, clauth ko CCSwitcher**: zaman da ke gudana wanda ke sauya asusu kafin iyaka. claude-swap da clauth za su iya gudanar da asusai gefe da gefe ma; CCSwitcher manhajar menu bar ce ta macOS mai asusu ɗaya mai aiki.
- **CCS**: models na wasu kamfanoni da na gida tare da asusun Claude naka, da Codex.
- **clausona, clauth ko CAAM**: asusan Codex ma, ana sarrafa su daga terminal.
- **[shell alias kawai](/compare/aliases)**: asusu biyu ba tare da raba komai ba.

Ko an yarda ka yi amfani da asusu fiye da ɗaya ya dogara ne da sharuɗɗan da suka shafi kowanne. Ka karanta waɗannan sharuɗɗan kafin ka fara.

**Kujerun Team da Enterprise.** Zaɓin asusu na atomatik (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` a dashboard, da kuma [`auto_switch`](/features/auto-switch) da zarar ka kunna shi) yana kuma sauyawa tsakanin kujerun ƙungiyar Claude Team ko Enterprise ɗaya, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi.
