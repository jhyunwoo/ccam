---
title: "Ƙara asusai"
description: "Ƙara asusun Claude Code da ccam add, shiga daga kwamfutar nesa, yi rajistar foldojin da kake da su da ccam import, ka kuma lissafa, sauya suna ko cire asusai."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Kowane asusun ccam foldar saitin Claude Code ce ta daban, wadda ke da shigarta. `ccam add` yana ƙirƙirar asusu ya shigar da shi, `ccam import` kuma yana yin rajistar foldar da kake da ita tuni, kamar `~/.claude`. Wannan shafin yana kuma bayani kan lissafa asusai, sauya musu suna da cire su.

## Amfani

Duk inda umarni ke karɓar `<name|number>`, za ka iya ba da sunan asusun ko lambar raminsa (slot), wato ginshiƙin `#` a `ccam list`. `ccam list` da `ccam completion` ba sa canza komai, don haka suna karɓar `--dry-run`. Umarnan da ke canza asusai (`add`, `login`, `logout`, `use`, `rename`, `remove` da `import`) suna ƙin sa da `` --dry-run is not supported by `ccam add`; nothing was changed `` (tare da sunan umarnin).

### Ƙara asusu

```sh
ccam add
```

Idan ka gudanar da `ccam add` a terminal ba tare da zaɓuɓɓuka ba, zai buɗe mataimakin saitawa (wizard). Ga matakan da yake bi:

1. sunan asusun, sai dai idan ka riga ka bayar;
2. yadda asusun zai shiga: shiga da Claude yanzu, API key, ko shiga da Claude daga baya;
3. rukunonin da zai shiga, tare da alama a kan `default` (idan babu rukuni tukuna, yana nuna abin da rukunin `default` zai raba);
4. `Create a shortcut command for work? [y/N]`;
5. taƙaitawa don ka tabbatar.

`Esc` yana komawa mataki ɗaya baya. Bayan taƙaitawar, ccam yana ƙirƙirar asusun, kuma idan ka zaɓi shiga da Claude yanzu, yana fara `claude auth login`, wanda ke buɗe shafin shiga a burauzarka.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Mataimakin ba ya buɗewa idan ka bayar da ɗaya daga cikin `--group`, `--no-group`, `--shortcut` ko `--no-login`, ko idan ka gudanar da umarnin ba tare da terminal ba (misali, daga bututu, wato pipe). A wannan yanayin dole ne ka ba da suna. Ga yadda ccam ke sarrafa kowane zaɓi:

- `--shortcut <command>`: ccam yana duba sunan umarnin da [ƙa'idodin gajerun umarni](/features/shortcuts) kafin ya ƙirƙiri wani abu, sannan ya ƙirƙiri umarnin a `~/.local/bin` a mataki na ƙarshe. Idan babu wannan zaɓi, ccam ba ya ƙirƙirar gajeren umarni.
- `--group <group>`: asusun yana shiga wannan rukunin maimakon `default`. Ka maimaita shi don ka shiga rukunoni da dama. ccam yana ƙirƙirar `default` idan babu shi, amma yana ƙin kowane rukuni da babu shi tukuna, sannan ya nuna maka `ccam group add`.
- `--no-group`: asusun ba ya shiga kowane rukuni, kuma ba ya raba komai.
- `--no-login`: ccam yana ƙirƙirar asusun ba tare da shiga ba. Ka shiga daga baya da `ccam login <name>`.
- `--api --key-from <source>`: asusun yana amfani da API key maimakon shiga da Claude ([Asusan API key](/features/api)).

Sunan asusu yana da harafi 1 zuwa 32 daga `a-z`, `0-9`, `-` da `_`, kuma yana farawa da harafi ko lamba. Suna ba zai iya zama lambobi kaɗai ba, domin `ccam 2` yana nufin rami na 2. Haka kuma suna ba zai iya zama umarnin ccam ba (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), don kada `ccam <name>` ya taɓa yin shubuha.

Asusun farko da ka ƙara shi ne yake zama asusun tsoho. Idan babu `--group`, sabon asusu yana shiga rukunin `default`. Asusun farko ne ke ƙirƙirar wannan rukunin, wanda ke raba sabobin MCP, saituna, `CLAUDE.md` da extensions; duba [rabawa tsakanin asusai](/features/share). A Windows, sai a Developer Mode ake iya haɗa fayiloli da mahaɗi. Idan babu shi, asusun farko yana ƙirƙirar `default` da `mcp` da `extensions` kaɗai, ya kuma faɗa maka (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`), kuma ccam yana ƙin `--group` da rukunin da ke raba saituna, memory ko tarihi.

### Shiga a kwamfutar nesa

Ta SSH, ɓangaren burauza na `claude auth login` zai iya lalacewa. Claude Code yana jiran shigar a sabar callback da ke kan kwamfutar nesa (`http://localhost:<port>/callback`), amma burauzar da ke kammala shigar tana kan kwamfutarka, inda wannan adireshin ba ya kai ko'ina, sai burauzar ta nuna kuskure kamar `ERR_CONNECTION_REFUSED`. Duk da haka adireshin yana ɗauke da lambar amfani sau ɗaya, don haka ccam zai iya isar da ita:

<!-- motion:accounts-relay -->

ccam ba ya miƙa terminal ɗinka ga Claude Code. Yana haɗa standard input na Claude Code da bututu, sannan ya kwafa kowane layi da ka rubuta zuwa cikinsa, don haka lambar da ka liƙa a tambayar `Paste code here` ta Claude Code tana isa kamar yadda aka saba. Idan layi adireshin callback ne, ccam yana karɓar sa ne kawai idan host ɗin `localhost`, `127.0.0.1` ko `[::1]` ne, akwai port, hanyar ita ce `/callback`, kuma akwai duka `code` da `state`; ana iya barin `http://`. Sannan ccam yana aika buƙata zuwa wannan adireshin a kan sabar, da iyakar lokaci ta daƙiƙa 10 kuma ba tare da bin redirects ba, kamar yadda burauza ke yi. Buƙatar tana isa sabar callback ta `claude auth login` da ke jira (layin da aka yanke-yanke a zanen). Claude Code yana karɓar lambar ya ajiye shigar; a Linux, a `.credentials.json` da ke cikin foldar asusun. Layin da aka liƙa ba zai taɓa sa ccam ya tuntuɓi wani host dabam ba.

ccam yana buga wannan kafin shigar ta fara:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Idan ya yi nasara, yana buga `→ Passed the sign-in to Claude Code on this machine.`

Yayin da shigar ke jiran abin da za ka rubuta a terminal, ccam yana kashe echo da line mode na terminal, ya nuna `*` a madadin kowane harafi da ka rubuta, don kada lambar da ka liƙa ko adireshin callback su bayyana a allo. ccam ne ke sarrafa gyaran layin da kansa: `Enter` yana aika layin, `Backspace` yana goge harafi ɗaya, `Ctrl+D` a layi mara komai kuma yana kawo ƙarshen shigarwa. ccam yana mayar da terminal yadda yake idan shigar ta ƙare, haka kuma a `Ctrl+C`, `SIGTERM` ko `SIGHUP`, waɗanda suke dakatar da ccam kamar yadda aka saba. Idan standard input da standard error ba terminal ba ne, ccam yana kwafar layuka yadda suke zuwa.

### Rajistar foldar da kake da ita

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` yana yin rajistar folda a inda take, a matsayin `dir` a `config.toml`, maimakon ya ƙirƙiri sabuwa. Ba ya taɓa matsar da ita ko kwafar ta: refresh token da aka kwafa zai sa kwafin su riƙa fitar da juna daga shiga.

Idan ba ka ambaci folda ba, yana neman foldojin `~/.claude` da `~/.claude-*` da ba a yi wa rajista ba, ya tambaye ka game da kowace; `-y` ko `--yes` yana shigo da duk foldar da ya samu ba tare da tambaya ba. Sunan asusun yana fitowa daga sunan foldar (`~/.claude` ya zama `main`, `~/.claude-work` ya zama `work`, `~/.claude-2` ya zama `acct2`). Idan ccam ba zai iya samun suna ba, ko an riga an ɗauki sunan, yana lissafa foldar tare da umarnin `--name` da za ka gudanar. Idan wata foldar da ya samo ta gaza, ccam yana nuna ta da `Skipped <path>: <reason>`, sannan ya shigo da sauran.

`ccam import ~/.claude-ops --name ops` yana yin rajistar wannan foldar kaɗai da sunan `ops`; idan babu `--name`, sunan yana fitowa daga foldar kamar yadda aka bayyana a sama. `--name` yana aiki ne kawai tare da folda, don haka ccam yana ƙin `ccam import --name ops` da `--name needs a folder: ccam import <folder> --name ops`.

ccam yana fara yin duk tambayoyinsa, sannan ya sake loda `config.toml` ya yi rajistar foldojin, saboda haka canje-canjen da wasu umarnin ccam suka ajiye a tsakanin ba sa ɓacewa. Layukan `✓` suna zuwa bayan an ajiye.

Idan babu `CLAUDE_CONFIG_DIR`, Claude Code yana ajiye `.claude.json` a foldar gidanka kusa da `~/.claude`. Saboda haka idan ka shigo da `~/.claude` kuma babu `.claude.json` a cikinta, ccam yana ƙirƙirar mahaɗin `~/.claude/.claude.json` zuwa `~/.claude.json`. Daga nan `claude` kai tsaye da `ccam main` suna ganin asusu ɗaya.

Idan `~/.claude` tana da `.claude.json` a cikinta, ban da `~/.claude.json`, ccam yana barin dukansu, ya kuma faɗa maka. `ccam main` zai yi amfani da na ciki, `claude` kai tsaye kuma da na waje, don haka bayanan shiga da sabobin MCP na kowannensu za su kasance daban. Don ka riƙe ɗaya kawai, ka maye gurbin fayil ɗin da ke ciki da mahaɗi ([doctor](/features/doctor) shi ma yana nuna wannan matsalar).

Idan foldar tana riƙe da shiga iri ɗaya da wani asusu da aka riga aka yi wa rajista (folda ce da aka kwafa), ccam zai faɗa maka: duk wanda ya fara sabunta shigar zai fitar da ɗayan daga shiga, saboda haka ka gudanar da `ccam login <name>` kafin ka yi amfani da ita.

Asusan da aka shigo da su ba sa cikin kowane rukuni har sai ka saka su a ɗaya (`ccam group join <group> <name>`), kuma ba a ƙirƙirar musu gajeren umarni.

### Lissafa asusai da zaɓar asusun tsoho

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (ko `ccam ls`) yana nuna rami, suna, gajeren umarni, imel, rukunoni da lokacin amfani na ƙarshe, tare da `*` a gaban asusun tsoho. Imel ɗin shi ne wanda foldar ke shiga da shi a yanzu (daga `.claude.json` ɗinta); idan ya bambanta da wanda ccam ya rubuta, ccam yana nuna wanda ya rubuta a bayansa da `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

`ccam list` yana ƙara ginshiƙin `Organization` idan asusan na ƙungiyoyi fiye da ɗaya ne (tsare-tsaren kai suna nuna `personal`).

`ccam list --json` yana buga asusan a JSON don rubutun umarni (scripts). Kowane asusu abu (object) ne mai `slot`, `shortcut`, `name`, `email` (na shigar yanzu, kamar a tebur), `default`, `dir`, `last_used` (ba ya nan idan ba a taɓa buɗe asusun ba), `groups`, `share`, `plan` da `org`. `share` yana haɗa kowane abu (`mcp`, `settings`, `memory`, `extensions`, `history`) da rukunin da yake fitowa daga gare shi, ko da `"local"`.

`ccam use 2` yana mai da asusun rami na 2 asusun tsoho, wato asusun da ke buɗewa idan ba ka ambaci sunan asusu ba, kuma [foldar](/features/folder) da kake ciki ba ta da asusun da aka saita mata. `default` kaɗai yake canzawa a `config.toml`, kuma ba ya karɓar zaɓuɓɓuka.

### Sake shiga da fita

```sh
ccam login work
ccam login --expired
```

`ccam login work` yana sake shigar da asusun `work` da ke akwai, kamar yadda `ccam add` ke yi ([Yadda yake aiki](#how-it-works), matakai na 5 da na 6). Claude Code yana ɗaukar imel ɗin ne kawai a matsayin alama ga shafin shiga, don haka mai yiwuwa ka shiga wani asusun Claude dabam da na da; ccam yana kwatanta sabuwar shigar da `[profile.login]`, ya kuma faɗa maka (`ccam: this login is other@company.com, but work was dev@company.com before.`). Yana riƙe sabuwar shigar, sannan ya gaya maka yadda za ka janye wannan canjin: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Shiga cikin wani asusun Claude dabam yana kuma share [rikodin iyaka](/features/usage#the-limit-record) na asusun, tunda waɗancan iyakokin na ɗayan asusun ne. Idan wani asusun ccam ma ya shiga wannan asusun Claude ɗin, ccam yana gargaɗin cewa su biyun suna raba iyakokin amfaninsu.

`ccam login --expired` yana shigar da asusai ɗaya bayan ɗaya: kowane asusu da ba a taɓa shiga da shi ba, ko wanda shigarsa ta ƙare, ko dai don refresh token ɗinsa ya ƙare, ko don Claude Code ya share shigar bayan sabar ta ƙi ta. Kafin burauza ta farko ta buɗe, yana tabbatar da cewa za a iya ajiye `config.toml`. `--expired` ne kaɗai zaɓin `ccam login`.

```sh
ccam logout side
```

`ccam logout side` yana gudanar da `claude auth logout` a cikin asusun, ya share imel ɗin da aka ajiye; bayanan shigar da ccam ya rubuta suna nan, don a kwatanta shiga ta gaba da su. Claude Code yana soke shigar, ya goge abin da yake ajiyewa na asusun, har da shigar sabobin MCP. Saboda haka ccam yana gargaɗe ka, ya fara tambayarka, idan:

- asusun ya shiga wasu sabobin MCP;
- asusun yana aiki (zamansa ma za su fita daga shiga);
- foldar wani asusu tana riƙe da shiga iri ɗaya (folda ce da aka kwafa), kuma fitar za ta soke wannan shigar ma.

Misali:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` ko `--yes` yana fitar da asusun daga shiga ba tare da tambaya ba. Don shiga da wani asusun Claude dabam, `ccam login <name>` kaɗai ya isa, kuma yana riƙe shigar sabobin MCP.

### Sauya suna da cire asusai

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` yana ba asusun `side` sabon suna, `personal`. Foldarsa, bayanan da ccam ke ajiyewa da sunansa, da bayanan zamansa duk suna komawa ƙarƙashin sabon sunan. Idan shi ne asusun tsoho, zai ci gaba da zama tsoho, kuma gajeren umarninsa yana riƙe sunansa, yana ci gaba da aiki. Ba ya karɓar zaɓuɓɓuka.

`ccam remove personal` yana fara tambaya. Sannan yana fitar da asusun daga shiga (idan ccam ne ya ƙirƙiri foldarsa), ya matsar da foldar zuwa shara a `~/.local/share/ccam/trash/`, ya kuma goge gajeren umarnin asusun. `-y` ko `--yes` yana cirewa ba tare da tambaya ba. Asusun da aka yi wa rajista da `ccam import` yana riƙe foldarsa da shigarsa ([Tsaro da yanayi na musamman](#safety-and-edge-cases)).

Duka umarnin biyu suna ƙin aiki yayin da Claude Code ke gudana da asusun. Sashen [Sauya suna da cirewa](#rename-and-remove) yana lissafa abin da ke matsawa, a wane tsari, da lokacin da foldar ke riƙe tsohon sunanta.

### Cike umarni a shell

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` yana buga rubutun completion na zsh wanda ke cike sunayen asusai ma; misalin yana ajiye shi a foldar farko ta `fpath` na zsh. `bash`, `fish` da `powershell` suna aiki haka, kowane shell dabam kuma yana gazawa da `only bash, zsh, fish and powershell are supported`.

## Yadda yake aiki

Ƙara asusu yana bin wannan tsari: ƙirƙirar foldarsa, saka shi a rukunoninsa, ajiye saitin, shigar da shi, sannan ƙirƙirar gajeren umarni. Idan ka gudanar da `ccam add work --shortcut ccwork`, ccam yana bin waɗannan matakai:

<!-- motion:accounts-add -->

1. ccam yana duba sunan da gajeren umarnin kafin ya ƙirƙiri wani abu.
2. ccam yana ƙirƙirar `~/.local/share/ccam/profiles/work/` da mode `0700`, ya ba asusun mafi ƙanƙantar lambar rami da babu mai riƙe da ita, don haka ana sake amfani da lambar asusun da aka cire. Asusun farko yana zama tsoho.
3. Asusun yana shiga rukunoninsa (`default`, sai dai idan `--group` ko `--no-group` ya ce wani abu dabam; asusun farko ne ke ƙirƙirar `default`), kuma ccam yana haɗa sabuwar foldar mara komai da su ta mahaɗai, misali `settings.json` zuwa `groups/default/settings.json`. Idan hakan ya gaza, ccam yana cire sabuwar foldar, domin foldar da ta rage za ta hana kowane sake gwadawa da `folder already exists`.
4. ccam yana ajiye asusun a `~/.config/ccam/config.toml` ta hanyar fayil na wucin gadi, `fsync` da `rename`, don kada katsewa ba zato ta bar saitin da aka rubuta rabi.
5. ccam yana fara `claude auth login` tare da `CLAUDE_CONFIG_DIR` da aka saita zuwa foldar asusun, da `--email` mai imel na ƙarshe na asusun, don shafin shiga ya cika da kansa. Idan shigar ta gaza, asusun yana nan; ccam yana buga kuskuren, ya gaya maka ka gudanar da `ccam login work` daga baya.
6. ccam yana karanta `oauthAccount` daga `profiles/work/.claude.json`: imel, ID na asusu da na ƙungiya, sunan ƙungiyar da tsarin biyan kuɗi (`claude_max`, `claude_team` …). Wannan fayil zai iya kai megabytes da dama, don haka ccam yana neman maɓalli ɗaya kawai maimakon ya karanta dukan fayil ɗin. ccam yana ajiye waɗannan bayanai a `[profile.login]` a cikin `config.toml`.
7. ccam yana haɗa `~/.local/bin/ccwork` da binary na ccam (wanda ke neman `argv[0]` a `config.toml` idan ya fara), sannan ya rubuta mahaɗin a `~/.local/state/ccam/shortcuts.json`. Idan ba a iya ƙirƙirar mahaɗin ba, ccam yana ƙara asusun duk da haka, ya faɗi dalilin (`Could not create shortcuts: …`), taƙaitawar kuma tana nuna `shortcut: ccwork (not created; see above)`.

Shiga na iya ɗaukar mintuna, kuma wani process na ccam zai iya ajiye saitin a wannan lokacin. Shi ya sa umarnan da ke jira suke sake loda `config.toml`, su saka canjinsu ɗaya (a nan, imel ɗin), sannan su ajiye. `ccam remove` ma yana sake lodawa bayan tambayarsa saboda wannan dalili.

### Sauya suna da cirewa

`ccam rename` da `ccam remove` suna aiki a kan foldar asusun da kuma abubuwan da ccam ke ajiyewa da sunan asusun a wasu wurare. Ga su:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- cache na amfani, `~/.local/state/ccam/usage/<name>.json` da `<name>.statusline.json`;
- rikodin iyaka, `<name>.limit.json`;
- bayanan zama a `~/.local/state/ccam/handoff/<name>/`.

`ccam remove work` yana sarrafa su a wannan tsari:

<!-- motion:accounts-remove -->

1. Da farko `ccam remove` yana ƙi idan asusun yana aiki, sannan ya tambaye ka, ya kuma sake dubawa bayan ka amsa (don kama zaman da aka fara yayin da tambayar ke buɗe).
2. Yana tabbatar da cewa za a iya ajiye `config.toml` kafin ya canza wani abu.
3. Idan asusun yana raba extensions, ccam yana sake rubuta `installed_plugins.json` da `known_marketplaces.json` na rukunin, domin Claude Code yana ajiye cikakkun hanyoyin plugin waɗanda za su iya ratsa foldar wannan asusun.
4. Na gaba, idan ccam ne ke sarrafa asusun (wato ccam ne ya ƙirƙiri foldarsa, ba wanda aka yi wa rajista da `ccam import` ba), ccam yana fitar da shi daga shiga: yana gudanar da `claude auth logout` a cikin foldarsa, don kada wata shiga mai aiki ta zauna a shara (ko, a macOS, a cikin abin Keychain mai sunan foldar, wanda wani asusu mai wannan suna nan gaba zai gada). ccam yana tsallake wannan mataki ga asusun API key, da kuma idan foldar wani asusu tana riƙe da shiga iri ɗaya, domin fitar za ta soke wannan shigar ma. Idan fitar ta gaza, ccam yana faɗa, kuma cirewar tana ci gaba.
5. ccam yana matsar da foldar zuwa `~/.local/share/ccam/trash/<name>-<time>/`, ya cire asusun daga `config.toml`, ya goge waɗannan hanyoyin don kada wani asusu mai suna iri ɗaya nan gaba ya gaje su, sannan ya cire mahaɗin gajeren umarnin: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Idan daga ƙarshe ba a iya ajiye `config.toml` ba, foldar tana dawowa daga shara. Don dawo da asusun da aka cire, ka mayar da foldar daga shara, sannan ka sake shiga.

`ccam rename` yana sauya sunan foldar, ya kuma sake rubuta hanyoyin plugin da ke cikin `plugins/` ɗinta daga tsohuwar foldar zuwa sabuwar. Yana matsar da waɗannan hanyoyin zuwa sabon sunan, kuma idan asusun shi ne tsoho, yana nan a matsayin tsoho. Yana kuma sabunta bayanan zama, don `ccam next --continue` ya ci gaba da samun su. Gajeren umarnin yana riƙe sunansa. Idan sake rubuta hanyoyin plugin ya gaza, ko ba a iya ajiye `config.toml` ba, ccam yana mayar wa foldar tsohon sunanta.

A macOS, da kuma a Windows idan Claude Code yana ajiye bayanan shiga a Credential Manager, foldar kanta tana riƙe tsohon sunanta. Dalili kuwa: Claude Code yana ajiye bayanan shiga da na sabobin MCP ƙarƙashin hanyar foldar, kuma foldar da aka matsar za ta fita daga shiga. A wannan yanayi saitin yana rubuta foldar a matsayin `folder` a gefen sabon sunan, kuma ccam yana cewa `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Tsaro da yanayi na musamman

- `ccam rename` da `ccam remove` suna ƙi yayin da asusun ke aiki, da saƙon ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, domin zaman yana ci gaba da rubutu a cikin foldar. Binciken yana gano Claude Code ko ta yaya aka fara shi: ta ccam, `claude` kai tsaye, IDE, zaman bayan fage da daemon ɗinsu.
- `ccam rename`, `ccam remove` da `ccam logout` suna ƙi yayin da wani process na ccam ke sabunta ko canza wannan shigar: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Yayin da wani process na ccam ke tsakiyar canza rukunoni, `ccam rename` da `ccam remove` suna ƙi da `another ccam process is changing the groups right now; try again when it is done`; idan canjin ya tsaya rabi, suna ƙi da ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- `ccam remove` a kan asusun da aka shigo da shi yana barin foldar da shigarta, don `claude` kai tsaye. Idan asusun yana cikin rukunoni, da farko yana fita daga cikinsu kamar yadda `ccam group leave` ke yi: kowane abu da aka raba yana zama kwafin na rukunin a cikin foldar, sabobin MCP na rukunin kuma suna shiga `.claude.json` ɗinsa. Sannan ccam yana soke rajistarsa: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Kwafin ajiyar `.claude.json` ɗinsa da ccam ya yi suna matsawa zuwa `<folder>/.ccam-backup/mcp-<time>`; idan ba a iya matsar da su ba, suna zama a `~/.local/state/ccam/mcp/<name>/backups`, kuma saƙon yana faɗin haka. ccam ba ya matsar da `~/.claude` ɗinka zuwa shara.
- Asusai biyu ba za su iya samun folda ɗaya ba: `config.toml` da ya ambaci folda ɗaya sau biyu ba zai loda ba.
- `ccam add` yana ƙin sunan da foldarsa ta riga ta kasance a `profiles/`, ya nuna maka `ccam import`. A macOS yana kuma tsayawa idan Keychain har yanzu yana riƙe da shiga ko shigar sabobin MCP na hanyar sabuwar foldar, waɗanda tsohuwar sigar ccam ta bari, sannan ya ambaci umarnin `security delete-generic-password` da ke cire su. Idan ba a iya ajiye `config.toml` ba, ccam yana sake cire sabuwar foldar.
- `ccam import` yana ƙin foldar da aka riga aka yi wa rajista, hanyar da ba folda ba ce, da sunan da aka riga aka ɗauka. ccam yana kuma gargaɗi idan foldar kwafin `~/.claude` ce (shiga iri ɗaya), ko da ba a yi wa `~/.claude` kanta rajista ba.
- `ccam logout` yana fara tambaya idan asusun yana aiki; `ccam login` kuwa ba ya duba wannan.
- Idan ccam bai iya isar da shigar ga Claude Code ba, misali bayan shigar ta riga ta ƙare, yana buga `ccam: could not pass the sign-in to Claude Code:` tare da dalilin. Kuskuren HTTP yawanci yana nufin lambar ta ƙare; ka sake fara shigar.

## Masu alaƙa

- [Saitin farko](/docs/quick-start)
- [Sauya asusai](/features/launch)
- [Gajerun umarni](/features/shortcuts)
- [Rabawa tsakanin asusai](/features/share)
- [Asusan API key](/features/api)
