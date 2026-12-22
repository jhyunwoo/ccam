---
title: "ccam da sauran masu sauya asusun Claude Code"
description: "Kwatanta ccam da claude-swap, CCS, clausona, clauth, CAAM, cux da sauran kayan aikin sauya asusun Claude Code, da hanyar da ta dace da kowane irin amfani."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Kayan aikin sauya asusun Claude Code suna bin ɗaya daga cikin hanyoyi biyu. Yawancinsu suna musanya shiga a cikin foldar `~/.claude` guda ɗaya, don haka asusu ɗaya ne kawai ke aiki a lokaci guda. Wasu kuma, har da ccam, suna ba kowane asusu foldarsa ta `CLAUDE_CONFIG_DIR`, saboda haka kowane asusu yana kasancewa a shiga, kuma asusai da dama za su iya aiki tare. ccam yana ƙara raba saituna da sabobin MCP, yana kuma ci gaba da tattaunawa a foldar wani asusu.

## Musanya shiga ɗaya, ko foldoji daban-daban?

**Musanya shiga** yana nufin saituna, sabobin MCP da tarihi guda ɗaya ne, domin folda ɗaya ce kawai. Sauyawa yana da sauri, kuma zaman da ke gudana zai iya ɗaukar sabuwar shigar. Amma asusu ɗaya ne kawai ke aiki a kowane lokaci, kuma shi ne dukan terminals da editors ɗinka ke amfani da shi.

Don musanyawa, kayan aikin yana ajiye kwafin shigar sauran asusai duka, sannan ya saka wanda ake so a wurinsa. Claude Code yana maye gurbin refresh token na shiga duk lokacin da yake sabunta ta, saboda haka dole ne kowane kwafin da aka ajiye ya ci gaba da dacewa da zaman da ke gudana. Asusan da suka fita daga shiga, ko suke buƙatar sake `/login` bayan sauyawa, suna cikin matsalolin da waɗannan projects suka fi yawan gyarawa.

**Foldoji daban-daban** ita ce hanyar da [takardun Claude Code suka bayyana](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Kowane asusu yana kasancewa a shiga, kuma za ka iya gudanar da zaman asusun aiki da na asusun kanka gefe da gefe. Kowace shiga tana zama a foldarta, inda Claude Code ke sabunta ta kamar yadda ya saba. Illar wannan hanya ita ce kowace folda tana farawa da nata saitunan, sabobin MCP da tarihi, sai dai idan wani kayan aiki ya raba su.

## Kwatanta kayan aikin

An ɗauko waɗannan bayanai daga takardu da source code na kowane project a ranar 2026-10-20 (clausona: v0.12.0-beta). "Ba a rubuta ba" yana nufin project ɗin bai faɗa ba, ba wai babu fasalin ba.

| Kayan aiki | Hanya | Asusai a lokaci ɗaya | Amfanin awa 5 da na mako | Idan an kai iyaka | Tsarukan aiki |
| --- | --- | --- | --- | --- | --- |
| ccam | Foldoji daban-daban | E | E, `ccam usage` | Sanarwa a cikin zaman; `ccam next --auto --continue` ko `/ccam:switch` yana matsar da tattaunawar zuwa asusun da ya fi sarari, ko an raba tarihi ko ba a raba ba; `auto_switch` (Linux, macOS), idan ka kunna shi, yana matsar da ita da kansa; `ccam --fallback` yana sake gudanar da ayyukan `-p`; `ccam pick` yana rarraba workers | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Yana musanya shiga; foldoji daban-daban da `cswap run` | E, da `cswap run` | E | `cswap auto` yana sauya shiga idan amfani ya kai wani mataki; zaman da ke gudana yana ci gaba | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Foldoji daban-daban | E | Wani ɓangare | Tarin asusai (pools) suna tura buƙatu zuwa asusu na gaba ta proxy a kwamfutarka | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Foldoji daban-daban | E | E | Routes suna zaɓar asusun da ke da sauran quota kafin kowane gudu, suna iya jiran sake saiti, kuma suna ba kowane worker asusu dabam | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Yana musanya shiga; foldoji daban-daban da `clauth start` | E, da `clauth start` | E | Yana sauyawa bi da bi a jerin asusan maye | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Yana musanya shiga, ko profiles da aka ware | E, da profiles da aka ware | E | `caam run` yana sake gwada umarnan da ba na mu'amala ba a wani asusu | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Yana musanya shiga, kuma yana naɗe `claude` | A'a, asusu ɗaya mai aiki | E | Yana musanya shiga, sannan ya ci gaba da wannan tattaunawar | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Yana musanya shiga | A'a | E | Sauyawa idan amfani ya kai wani mataki, idan ka kunna | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Yana musanya shiga | A'a | E | Sauyawa a 100%, idan ka kunna | macOS |

ccswap fork ne na claude-swap, wanda ke sarrafa shigar Codex ma. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) da [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) su ma suna ba kowane asusu foldarsa. Da yawa daga cikin waɗannan kayan aikin suna kula da wasu coding agents ma, kamar Codex ko Gemini.

## Yadda aka gina su

| Kayan aiki | An rubuta shi da | Yayin da Claude Code ke aiki | Yana kwafar shiga tsakanin wurare | Abin da asusai za su iya rabawa |
| --- | --- | --- | --- | --- |
| ccam | Go, static binary ɗaya | Babu komai ta tsohuwa: ccam yana maye gurbin kansa da `claude` (a Windows, inda hakan ba zai yiwu ba, yana jiran Claude Code ya fita); idan `relay` ko `auto_switch` yana kunne, ccam yana ci gaba da gudana tare da zaman mu'amala | A'a | Rukunoni: kowanne yana ambaton abubuwan da yake rabawa da asusansa; asusu zai iya kasancewa a rukunoni da dama |
| claude-swap | Python 3.12+, ana girka shi da uv ko pipx | Babu komai da `cswap run`; `cswap auto` da manhajar menu bar suna ci gaba da gudana | E, idan yana musanya shiga | Da `cswap run`: saituna, `CLAUDE.md` da extensions tare, tarihi idan ka so; yana kwafar sabobin MCP a kowace farawa |
| CCS | Node.js 18+ ko Bun | CCS yana zama parent process; tarin asusai suna ƙara proxy a kwamfutarka | A'a ga foldojin asusansa; tarin asusai suna da nasu bayanan shiga | Ana raba kowane abu ko a bar shi na gida, ga kowane asusu; tarihi a context groups; yana kwafar sabobin MCP |
| clausona | TypeScript, Node.js 20+ | `claude` kai tsaye yana gudana ta shell function; `clausona run` yana barin Node a matsayin parent; Node process a bayan fage bayan kowace fita | A'a, amma yana sabunta token na asusan da ba sa aiki da kansa don ya karanta amfaninsu | Komai ban da fayilolin kowane asusu, daga babban asusu ɗaya; tarihi idan ka so; ba ya raba sabobin da aka ƙara da `claude mcp add` |
| clauth | Rust | clauth yana zama parent process | E, idan yana musanya shiga | Dukan `~/.claude`, ko babu komai |
| CAAM | Go | Ya danganta da yanayin aiki; daemon idan ka so | E, a yanayin vault ɗinsa | Yanayin aiki ne ke tsara shi; yana kwafar sabobin MCP a kowace farawa |
| cux | Go | Wrapper yana zama a kewaye da `claude` | E | Komai: folda ɗaya |
| CCSwitcher, Claude Switcher | Manhajojin macOS (Swift, Python) | Manhajar menu bar | E | Komai: folda ɗaya |

## Abin da ccam ya ƙware a kai

### Bayanan shiga suna zama inda Claude Code ya ajiye su

ccam ba ya taɓa kwafar shigar Claude daga wani wuri zuwa wani. Shigar kowane asusu tana zama a foldarsa, ko a macOS a cikin abin Keychain na wannan foldar, kuma Claude Code ne ke sabunta ta. Babu wani kwafi da aka ajiye wanda zai iya daina dacewa da ainihin shigar. `~/.claude` da kake da shi, idan ka yi masa rajista da `ccam import`, yana riƙe abin Keychain da `claude` kai tsaye ke amfani da shi, don haka yana kasancewa a shiga ko ta wace hanya ka fara shi.

ccam yana sabunta token da ya ƙare ne kawai a dashboard da kuma da `ccam usage --refresh`. Ga shigar da ke cikin Keychain na macOS, yana fara Claude Code na ɗan lokaci ya sa shi ya sabunta token ɗin. Duk wata shiga daban kuwa yana sabunta ta da kansa: yana fara ɗaukar kulle, kuma yana ƙi idan wannan asusun yana aiki, ko ta yaya aka fara Claude Code (har da zaman bayan fage da daemon ɗinsu), ko kuma idan Claude Code kansa yana sabunta wannan shigar. Ta haka ba ya taɓa canza token a ƙarƙashin zaman da ke gudana.

### Ta tsohuwa, babu abin da ke gudana tsakaninka da Claude Code

ccam yana karanta fayil ɗaya, ya duba mahaɗansa, sannan ya maye gurbin kansa da `claude` (`exec`). Ta tsohuwa, yayin da kake aiki babu process na ccam, wrapper, proxy ko daemon: standard input, signals da lambar fita na Claude Code ne, kuma buƙatunsa suna zuwa kai tsaye ga Anthropic. Windows ba zai iya maye gurbin process ba, shi ya sa a can ccam yana fara Claude Code a console ɗaya, ya jira lambar fitarsa, ba tare da ya yi wani abu dabam ba. Da `relay = true` ko `auto_switch = true`, ccam yana ci gaba da gudana haka tare da zaman mu'amala, don ya iya ci gaba da tattaunawa a wani asusu; duk da haka, buƙatun Claude Code suna zuwa ga Anthropic ba tare da sun bi ta ccam ba.

Fara asusu ta wannan hanya yana ƙara kusan 4 ms, ƙasa da 6 ms a percentile na 95, da ƙwaƙwalwa mafi yawa ta 8 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) da hyperfine, gudu 300). A wannan kwamfutar tafi-da-gidanka, fara Python interpreter kaɗai yana ɗaukar 13 ms, Node.js kuma 31 ms, kafin shirin ya yi wani abu.

### Rukunoni ne ke tsara abin da ake rabawa

Sabobin MCP, `settings.json`, `CLAUDE.md`, extensions (agents, commands, skills, plugins) da tarihin tattaunawa abubuwa biyar ne daban-daban. Rukuni yana ambaton abubuwan da yake rabawa da asusan da ke cikinsa. Don haka asusun aiki biyu za su iya raba tarihi a rukunin `work`, asusun kanka kuma ya riƙe nasa, sannan dukansu uku su raba sabobin MCP iri ɗaya ta `default`. `ccam group set work --add memory` yana sabunta kowane asusu na rukunin a shiri ɗaya; [dashboard](/features/dashboard) yana yin haka da akwatunan zaɓi, kuma yana dusashe abin da asusu ke samu tuni daga wani rukuni.

- ccam yana miƙa sabobin MCP da `--mcp-config` lokacin farawa, shi ya sa ta tsohuwa farawa ba ta taɓa `.claude.json`, wato fayil ɗin da Claude Code ke sake rubutawa yayin da yake aiki. ccam yana rubutu a can ne kawai a matakan da suka faɗi haka, ƙarƙashin kullen Claude Code kuma tare da kwafin ajiya: don Remote Control bayan ya tambaya, idan asusu ya bar rabon MCP ko ya koma cikinsa, da kuma don `ccam mcp import`. `ccam mcp add` yana ƙara sabar sau ɗaya ga dukan rukunin.
- Sauran abubuwan mahaɗai ne zuwa foldar rukunin, don haka canjin da ka yi a wani asusu yana bayyana a sauran nan take. ccam ba ya kwafar komai lokacin farawa.
- Ba a taɓa raba bayanan shiga, `.claude.json` ko yanayin aiki ba.

### Kowane canji ana nuna shi tukuna, a kuma ajiye kwafi

`ccam group` da `ccam migrate` suna buga shiri, su tambaye ka kafin su matsar da wani abu. Idan fayil ya bambanta tsakanin asusu da rukuninsa, kai ne za ka zaɓa: a riƙe na rukunin, a yi amfani da naka, ko a haɗa JSON ɗin. A cikin foldoji kuwa, kwafin rukunin yana zama, kuma shirin yana ambaton fayilolin da suka bambanta. Fayilolin asali suna zuwa `.ccam-backup/<time>/`. Asusun da ka cire, ccam yana fitar da shi daga shiga, foldarsa kuma ta tafi foldar shara. ccam yana maye gurbin fayil da rename ɗaya, saboda haka idan rubutu ya katse, tsohon fayil ɗin yana nan. `--dry-run` yana nuna abin da farawa, rabawa, kwafar saiti, gajerun umarni, sabuntawa da gyare-gyare za su yi. `ccam doctor --fix` yana gyara mahaɗai da izinin da suka lalace.

### Wannan tattaunawar a asusu na gaba

`ccam next --auto --continue` yana tambayar amfanin kowane asusu a lokaci ɗaya, ya buɗe wanda ya fi sarari, sannan ya ci gaba da tattaunawar. Idan an raba tarihi, tattaunawa ɗaya ce; idan ba a raba ba, Claude Code yana kwafar ta zuwa sabon asusun (`--resume <file> --fork-session`), kuma ccam yana faɗin tokens nawa amsar farko za ta sake karantawa.

Idan iyaka ta dakatar da zama, hook na plugin ɗin ccam yana nuna sanarwa, kuma `/ccam:switch` yana miƙa tattaunawar ga wani asusu. Ta tsohuwa, kai ne kake yanke shawarar lokacin sauyawa. Idan `auto_switch` yana kunne (Linux, macOS), ccam yana matsar da zaman da kansa, amma sai bayan Claude Code ya dakatar da shi a iyaka, kuma sai zuwa asusu irin wanda ya baro: wata kujera ta wannan ƙungiyar, ko wani tsarin kai ([cikakken bayani](/features/auto-switch)).

Babu abin da ke sa ido kan amfaninka a bayan fage. Ta tsohuwa kuma, zaɓi na atomatik ba ya taɓa fitar da aiki daga ƙungiyar Team ko Enterprise, ko shigar da shi cikinta, don haka tattaunawar kamfani ba za ta taɓa faɗawa asusun kanka bisa kuskure ba. Layin matsayi yana ba da shawarar umarnin da zarar wani asusu ya kai 90%.

Rubutun umarni ba za su iya jiranka ba, shi ya sa `ccam --fallback work -p "…"` yana sauyawa a madadinsu: idan asusun ya kai iyakarsa, umarnin yana sake gudana da asusun da ya fi sarari, kuma ccam yana buga output na gudun da ya kammala kaɗai. Idan gazawar ba ta iyakar amfani ba ce, ccam yana miƙa ta yadda take. Ga workers masu aiki a lokaci guda, `ccam pick` yana ba kowanne asusu dabam mai sarari, kuma dukansu biyu suna fita da lamba 75 idan babu asusun da ya rage da sarari.

### Asusun da ya dace a kowace folda

`ccam folder work ~/code/company` yana sa duk farawar da babu sunan asusu a cikin wannan foldar ta yi amfani da `work`, yayin da sauran projects ɗinka suke ci gaba da amfani da asusun tsoho. Saitin yana cikin `config.toml` ɗin da kowace farawa ke karantawa dama, don haka ba ya ƙara lokaci.

### Binary ɗaya, saukarwa da aka tantance

ccam static binary ne na kusan 10 MB, babu runtime da za ka girka, don Linux, macOS da Windows. Rubutun girkawa (`install.sh`, `install.ps1`) da `ccam update` suna tantance kowace saukarwa da SHA-256 checksums na sakin, kuma ccam ba ya taɓa sabunta kansa ba tare da ya tambaye ka ba. Ba shi da telemetry: buƙatun da yake yi kawai su ne neman amfanin asusanka daga Anthropic, a lokaci ɗaya, da iyakar lokaci ta daƙiƙa 3 da cache na daƙiƙa 60; dubawar da dashboard ke yi a GitHub game da sabon saki idan ya buɗe; da saukarwar da ka nema. Da `usage_source = "claude"`, har neman amfanin ma yana bi ta Claude Code, kuma ccam ba ya aika token.

## Inda sauran kayan aikin suka fi ccam

- claude-swap, clauth, cux, CAAM da CCSwitcher suna iya sauya zaman mu'amala da ke gudana da kansu idan amfanin wani asusu ya wuce wani mataki. ccam yana sauya gudun `-p` da `--fallback`, amma yana matsar da zaman mu'amala da kansa ne kawai idan `auto_switch` yana kunne (Linux, macOS), kuma sai bayan Claude Code ya dakatar da zaman a iyaka. In ba haka ba, kai ne kake matsar da shi, da taimakon sanarwa a iyakar da `/ccam:switch`.
- A Windows ba tare da Developer Mode ba, ccam yana raba foldoji, amma ba zai iya raba fayil guda kamar `settings.json` ba (a lokacin, `ccam add` na farko yana raba sabobin MCP da extensions kaɗai); claude-swap da CCS kuwa suna kwafar irin waɗannan fayiloli a can.
- CCSwitcher, Claude Switcher da claude-swap suna nuna amfani a menu bar na macOS.
- CCS, clausona, CAAM, clauth, ccswap da Claude Switcher suna sarrafa Codex da wasu coding agents ma.
- clausona yana kunnawa da kashe extensions ga kowane asusu (`ccam ext` na ccam nuna su kawai yake yi), yana bin diddigin kuɗin tokens a kwamfutarka da kansa (ccam yana barin wannan aikin ga [ccusage](https://ccusage.com): `ccam ccusage`), kuma yana samar da plugins na Claude Code masu gudanar da tarin workers a tmux da sauran terminals.
- Ana girka CAAM, CCSwitcher da Claude Switcher da Homebrew, kuma clauth da CAAM suna sa hannu a kan checksums na sakinsu. ccam kuwa ana girka shi da rubutunsa na girkawa, da `.deb` ko da `go install`, kuma yana duba checksums ba tare da sa hannu ba.

## Wanne ya dace da kai?

Ka zaɓi kayan aikin da ke musanya shiga idan kana amfani da asusu ɗaya a lokaci guda, ko kana son zaman da ke gudana ya sauya asusu ba tare da sake farawa ba, ko da kafin ya kai iyaka. Ka zaɓi ccam idan kana son asusai gefe da gefe, saiti ɗaya da suke rabawa, wannan tattaunawar a asusu na gaba, kuma, ta tsohuwa, babu abin da ke gudana tare da Claude Code, a Linux, macOS ko Windows. Idan ba ka buƙatar raba komai, [shell alias kawai](/compare/aliases) ya isa.

Ko an yarda ka yi amfani da asusu fiye da ɗaya ya dogara ne da sharuɗɗan da suka shafi kowanne. Ka karanta waɗannan sharuɗɗan kafin ka fara.

**Kujerun Team da Enterprise.** Zaɓin asusu na atomatik (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` a dashboard, da kuma [`auto_switch`](/features/auto-switch) da zarar ka kunna shi) yana kuma sauyawa tsakanin kujerun ƙungiyar Claude Team ko Enterprise ɗaya, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi.
