---
title: "Yadda ccam ke aiki"
description: "Yadda ccam ke ajiye kowane asusun Claude Code a foldarsa, yake fara Claude Code cikin kusan ms 4, yake raba fayiloli ta mahaɗai kuma yake sanin amfanin kowanne."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam kayan aikin farawa ne (launcher). Yana ba kowane asusu foldarsa ta saitin Claude Code, ya fara Claude Code da wannan foldar, sannan ya ja da baya: Claude Code ne ke yin sauran aikin kamar yadda ya saba. Idan ka san 'yan sassan da abin ya ƙunsa, za ka iya hango abin da ccam zai yi: wane asusu umarni zai yi amfani da shi, me asusai ke rabawa, daga ina lambobin amfani suke fitowa, da lokacin da ccam ke ci gaba da gudana.

## Asusu folda ce

Claude Code yana ajiye bayanan shigarsa, saitunansa da tarihin tattaunawa a folda ɗaya. Ta tsohuwa wannan foldar ita ce `~/.claude`, amma idan `CLAUDE_CONFIG_DIR` ya ambaci wata folda, sai ya koma amfani da ita. Asusun ccam irin wannan folda ce: `~/.local/share/ccam/profiles/<name>/` ga asusun da ccam ya ƙirƙira, ko foldar da ka yi wa rajista a inda take da `ccam import`, kamar `~/.claude`. [Bayanin CLAUDE_CONFIG_DIR](/guides/claude-config-dir) yana lissafa abin da ke cikin foldar.

Bayanan shiga suna zama a inda Claude Code ya saka su: a `.credentials.json` cikin foldar, ko a macOS, a Keychain ƙarƙashin hanyar foldar. ccam ba ya taɓa kwafa ko matsar da bayanan shiga. `~/.config/ccam/config.toml` yana lissafa asusai, rukunoni da ƙa'idodin foldoji, kuma shi kaɗai ne fayil ɗin saiti da farawa ke karantawa.

## Fara Claude Code

Kowace farawa tana bin matakai iri ɗaya, tun daga layin umarni har zuwa Claude Code:

<!-- motion:launch -->

1. ccam yana karanta `config.toml`, sannan ya nemo asusun ta suna ko lamba. Idan babu suna, sai ya ɗauki asusun foldar ko asusun tsoho ([Yadda ccam ke zaɓar asusu](/docs/account-selection#starting-without-an-account-name)).
2. Yana nemo shirin `claude`. Yana ajiye hanyarsa a `~/.local/state/ccam/claude-path` tare da lokacin da aka gyara fayil ɗin da hash na `PATH`, don haka ccam yana sake bincika `PATH` ne kawai idan ɗaya daga cikinsu ya canza. Da `claude_bin` a `config.toml` za ka iya ba da hanyarka ta kanka (ccam yana faɗaɗa `~/`). Idan hanyar ba fayil ɗin da za a iya gudanarwa ba ce, farawar tana tsayawa da `claude_bin X is not an executable file. Check claude_bin in config.toml` kafin a rubuta wani abu. Idan `claude` ɗin ccam ne kansa, ccam yana ƙin sa, domin zai ta kiran kansa babu ƙarewa.
3. Yana duba mahaɗan da ke tsakanin foldar asusun da rukunoninsa, da kiran tsarin (system call) ɗaya ko biyu ga kowane abu. Idan mahaɗi ya ɓace, sai ya ƙirƙira shi nan take. Duk abin da zai iya sa bayanai su ɓace yana dakatar da farawar, kuma ccam yana nuna maka `ccam doctor --fix`.
4. Yana saka sabobin MCP na rukunin a argument ɗaya, `--mcp-config=<path>`, a gaban arguments naka ([Sabobin MCP da aka raba](/features/mcp)).
5. Yana rubuta zaman a `~/.local/state/ccam/locks/profile-<name>/` don sauran umarnan ccam su san cewa asusun yana aiki, ya kuma yi gargaɗi idan wani zama da ke raba tarihin tattaunawar wannan asusun yana gudana a foldar ɗaya. Idan ba a iya rubuta wannan bayanin ba, farawar ba ta tsayawa: `ccam: could not mark the session as running (…); starting Claude Code anyway`. Idan ccam yana duba ko asusu yana aiki, yana kuma karanta bayanan da Claude Code kansa ke ajiyewa a foldar asusun. Saboda haka yana ganin har Claude Code da aka fara ba ta ccam ba: `claude` kai tsaye, IDE, ko zaman bayan fage.
6. Yana sa taken terminal ya zama `claude · <name>`, ya rubuta lokacin farawar a `~/.local/state/ccam/last-used/<name>`, sannan ya maye gurbin kansa da `claude` ta `exec`.

Claude Code yana farawa da `CLAUDE_CONFIG_DIR` mai ɗauke da foldar asusun, da `CCAM_PROFILE` mai ɗauke da sunan asusun. ccam yana share duk wata ƙima da aka gada ta waɗannan variables, har da `CCAM_RELAY` da aka gada. Ga `~/.claude` da aka yi wa rajista da `ccam import`, a macOS da Windows yana kuma saita `CLAUDE_SECURESTORAGE_CONFIG_DIR` zuwa ƙima marar komai, don asusun da `claude` kai tsaye su yi amfani da bayanan shiga ɗaya da aka ajiye (a Keychain, ko a Credential Manager).

Da yake ccam yana maye gurbin kansa da `claude`, ba ya zama a memory. Maɓallan da kake dannawa, siginoni da lambar fita duk na Claude Code ne kansa, kuma arguments suna isa ga Claude Code daidai yadda ka rubuta su, ba tare da an mayar da su layin umarnin shell ba. Windows ba shi da `exec`, don haka a can ccam yana fara `claude.exe` a matsayin child process mai environment, arguments da console iri ɗaya, ya jira shi, sannan ya fita da lambar fitarsa. Ctrl+C yana isa ga Claude Code kai tsaye daga console, shi ya sa ccam yake watsi da shi yayin da yake jira.

Aikin da ke biyo bayan zama, kamar lura da sabar MCP da ka ƙara da `claude mcp add`, yana faruwa ne a farawa ta gaba.

Gajeren umarni kamar `ccwork` yana bin hanya iri ɗaya. ccam yana gane shi ta sunan da aka fara shi da shi, `ccam <name>` kuma ta argument ɗinsa na farko. Umarnin ccam ne kawai, kamar `ccam usage`, ke bi ta cikakken tsarin nazarin umarnai na ccam:

<!-- motion:launch-route -->

ccam yana ƙara kusan millisecond 4 kafin Claude Code ya fara, alhali iyakar da `scripts/perf-check.sh` ke tilastawa millisecond 10 ce. Don ganin lokacin da kowane mataki ke ɗauka, ka saita `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Rabawa ta rukunoni

Rukuni yana raba abubuwan da aka zaɓa tsakanin asusansa ta folda ɗaya, `~/.local/share/ccam/groups/<group>/`. Kwafin kowane asusu na abin da ake rabawa mahaɗi ne zuwa na rukunin, don haka canjin da ka yi a asusu ɗaya yana bayyana a dukansu. Abubuwan su ne sabobin MCP, `settings.json`, `CLAUDE.md` na gaba ɗaya, extensions (agents, commands, skills, plugins, output styles da rules) da tarihin tattaunawa. Asusunka na farko yana ƙirƙirar rukunin `default`, wanda ke raba komai ban da tarihin tattaunawa.

ccam ba ya taɓa raba fayilolin shiga `.credentials.json` da `.claude.json`: yana yin mahaɗi ne kawai ga hanyoyin da ke cikin ƙayyadadden jeri, kuma waɗannan biyun ba sa cikinsa. Kafin ccam ya matsar da wani abu, yakan nuna maka shiri, ya kuma ajiye kwafin abin da zai maye gurbinsa. [Rabawa tsakanin asusai](/features/share) yana bayyana rukunoni dalla-dalla.

## Daga ina lambobin amfani suke fitowa

`ccam usage` yana tambayar endpoint na amfani na Anthropic game da dukan asusai a lokaci ɗaya, kowanne da bayanan shigarsa, kuma ba ya jiran kowane asusu fiye da daƙiƙa 3. Lambobin da aka samo ƙasa da daƙiƙa 60 da suka wuce, ccam yana sake amfani da su. Idan wani asusu bai amsa ba, ccam yana nuna lambobin ƙarshe da ya ajiye, har da waɗanda layin matsayi ya ajiye yayin da kake aiki. Da `usage_source = "claude"`, Claude Code ne ke neman lambobin da kansa, kuma ccam ba ya aika wani token.

Idan Claude Code ya dakatar da zama a iyakar amfani, plugin ɗin ccam yana rubuta wace taga ce ta cika da lokacin da za ta sake saitawa. Har zuwa lokacin, ccam yana ɗaukar wannan tagar a 100% ko me sauran lambobin suka ce, sai dai idan neman amfani da aka yi minti 5 ko fiye bayan iyakar ya sake nuna sarari a cikinta. Ta haka ccam ba ya sake zaɓar asusun kafin lokacinsa. [Amfanin kowane asusu](/features/usage) yana bayani kan inda lambobin suke fitowa, cache da rikodin iyaka.

## Plugin ɗin Claude Code

[Plugin ɗin ccam](/docs/install#claude-code-plugin) yana haɗa Claude Code da ccam:

- Hook yana gudana idan amsar Claude ta tsaya a iyakar amfani. Yana nuna sanarwa, ya rubuta iyakar, sannan ya bar bayani game da tattaunawar, don `ccam next --continue` ya ci gaba da wannan tattaunawar daidai. Idan [`auto_switch`](/features/auto-switch) yana kunne, yana kuma fara sauyawa zuwa wani asusu.
- `/ccam:switch` yana rubuta bayani game da tattaunawar, sannan ya kammala amsar, don a ci gaba da ita a wani asusu ([Ci gaba idan an kai iyaka](/features/next#inside-claude-code)).
- `/ccam:usage` da `/ccam:ext` suna nuna amfani da extensions na kowane asusu a cikin Claude Code.
- Wani skill yana koya wa Claude yadda zai yi amfani da ccam: wane asusu ne ke da sarari, yadda ake gudanar da aiki a wani asusu da [`ccam agent`](/features/agent), da lokacin da bai kamata ya canza saitunan ccam ba.

Ba tare da plugin ɗin ba, duk sauran abubuwa suna aiki, amma a zaman mu'amala ccam yana sanin iyaka ne daga lambobin amfani kawai. `--fallback` da `ccam agent` kuwa suna ci gaba da karanta iyakar daga abin da Claude Code kansa ke bugawa.

## Lokacin da ccam ke ci gaba da gudana

Ta tsohuwa babu wani ɓangaren ccam da ke gudana yayin da kake aiki, domin yana maye gurbin kansa da Claude Code. Yana ci gaba da gudana ne kawai a waɗannan yanayi:

- da `relay = true` ko `auto_switch = true` (Linux da macOS), tare da kowane zaman mu'amala, don ya iya ci gaba da tattaunawar a wani asusu bayan `/ccam:switch` ko a iyaka ([Relay](/features/next#relay));
- da `--fallback`, wanda ke gudanar da `claude -p` a matsayin child process don ya iya sake gudanar da umarnin a wani asusu ([Sake gudanarwa a iyaka](/features/next#run-again-at-the-limit));
- don `ccam agent`, wanda ke gudanar da `claude -p` a wani asusu sannan ya buga amsar Claude;
- a Windows, wanda ba shi da `exec`, yayin da yake jiran Claude Code ya rufe.

## Abin da ccam ba ya taɓa yi

- Ba ya gudana a bayan fage, kuma ba ya sa ido kan amfaninka. `auto_switch` yana aiki ne kawai bayan Claude Code ya dakatar da zama a iyakarsa.
- Ba ya kwafa, ko raba, ko miƙa bayanan shiga ga wani, kuma ba ya kwafar shigar sabobin MCP. Yana sabunta access token da ya ƙare ne kawai a dashboard da kuma da `ccam usage --refresh`, kuma ko a lokacin sai ga asusan da ba sa aiki. Claude Code ne ke sabunta shigar da ke cikin Keychain na macOS, wanda ccam ke fara wa na ɗan lokaci.
- Ba ya matsar da fayilolin asusu yayin da Claude Code ke aiki da wannan asusun: yana ƙin canjin rukuni, sauya suna da cirewa har sai ka rufe zaman.
- Ba shi da telemetry. Buƙatun da yake yi da kansa su ne kawai: neman amfani da bayanan shigar kowane asusu, da binciken da dashboard ke yi a GitHub don ganin ko akwai sabon sakin ccam.

## Fayilolin da ccam ke ajiyewa

- `~/.config/ccam/config.toml`: asusai, rukunoni, ƙa'idodin foldoji da saituna.
- `~/.local/share/ccam/profiles/<name>/`: foldar Claude Code ta kowane asusu.
- `~/.local/share/ccam/groups/<group>/`: abin da kowane rukuni ke rabawa.
- `~/.local/state/ccam/`: cache na amfani da rikodin iyaka, lokutan farawa, alamomin zama, bayanan `ccam next --continue` da sauran bayanan yanayi.
- `~/.local/state/ccam/claude-home.json`: abin da ccam ya gani a ƙarshe a `~/.claude` da `~/.claude.json`, don dashboard ya ba da abin da ya canza tun daga lokacin kawai.
- `~/.local/bin/<shortcut>`: gajerun umarni, waɗanda mahaɗai ne zuwa ccam.

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` da `XDG_STATE_HOME` suna canza wurin waɗannan foldoji. [Bayanin umarnai](/docs/commands#files) yana lissafa kowane fayil.

## Masu alaƙa

- [Yadda ccam ke zaɓar asusu](/docs/account-selection)
- [Sauya asusai](/features/launch)
- [Rabawa tsakanin asusai](/features/share)
- [Bayanin CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
