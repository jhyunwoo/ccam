---
title: "Sauya asusai"
description: "Fara Claude Code da kowane asusu ta ccam <name>, lambarsa, gajeren umarni kamar ccwork ko dashboard. Arguments suna zuwa claude ba tare da canji ba."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Don sauya asusu, ka fara Claude Code da asusun da kake so: `ccam work`, `ccam 2`, gajeren umarni kamar `ccwork`, ko dashboard. Duk abin da ke bayan sunan yana zuwa `claude` ba tare da canji ba, don haka ka yi amfani da shi a duk inda za ka rubuta `claude`: a terminal, a rubutun umarni, ko tare da shigarwa ta bututu (pipe). Zama yana ci gaba a kan asusunsa har ya ƙare. Don ka kai tattaunawa zuwa wani asusu, duba [Ci gaba idan an kai iyaka](/features/next).

## Amfani

### Fara asusu

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` yana fara Claude Code da asusun `work`, `ccam 2` kuma yana fara asusun da ke da lamba 2 a `ccam list`. `ccam run work` cikakken nau'in `ccam work` ne; `ccam run` ba tare da suna ba yana fara asusun foldar ko asusun tsoho ([a ƙasa](#without-an-account-name)). Sunan asusu ba zai iya zama sunan umarnin ccam kamar `add`, `list`, `run` ko `usage` ba, don haka `ccam <word>` ba ya taɓa yin shubuha.

### Miƙa arguments ga Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam ba ya karanta arguments da ke bayan sunan asusun. Yana miƙa su ga `claude` a tsarinsu, don haka `ccam work --resume` yana gudanar da `claude --resume` da asusun `work`, `ccam work --help` kuma yana nuna taimakon Claude Code. `--` bayan sunan ba dole ba ne. Standard input, lambar fita da signals suna aiki kamar yadda suke a `claude`, saboda haka za ka iya tura shigarwa ta bututu, ka kuma gudanar da shi daga rubutun umarni.

ccam yana karanta zaɓuɓɓukansa ne kawai kafin sunan asusun: `--dry-run` da `--fallback` (a ƙasa), `--no-auto-switch`, wanda yake [riƙe zaman a asusunsa](/features/auto-switch#keep-one-session-on-its-account) idan `auto_switch` yana kunne, `-v` ko `--version` a matsayin argument na farko, wanda ke buga `ccam <version>`, da `-h` ko `--help`, wanda ke nuna taimakon ccam kamar `ccam --help` ko `ccam run --help`. Bayan sunan, kowane argument na Claude Code ne, har da `--dry-run` da `--help`.

### Gajerun umarni

Gajeren umarni shi ne umarnin da aka keɓe wa asusu ɗaya, kamar `ccwork` na `work`. `ccam add` yana tambayar ko a ƙirƙiri ɗaya, `ccam shortcut` kuma yana ƙara shi daga baya:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Daga nan `ccwork --resume` yana yin abin da `ccam work --resume` ke yi. Shafin [Gajerun umarni](/features/shortcuts) yana bayani kan sauya suna, cirewa da Windows.

### Dashboard

`ccam` ba tare da arguments ba yana buɗe [dashboard](/features/dashboard) idan standard input da output terminal ne; in ba haka ba, yana buga `ccam list`. Ka matsa kan asusu (da kibiyoyi, ko ta hanyar rubuta lambarsa), sannan ka danna `Enter` don ka fara shi; `n` yana fara asusun da ya fi sarari, `o` kuma yana ba ka zaɓin `--continue`, `--resume` ko wasu arguments. Dashboard yana rufewa kafin Claude Code ya fara, don haka terminal yana komawa yadda yake tukuna.

### Ba tare da sunan asusu ba

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Idan argument na farko ya fara da `-` kuma ba ɗaya daga cikin flags na ccam ba ne, ccam zai zaɓa maka asusun, ya miƙa dukkan arguments ga Claude Code. Yana amfani da asusun da aka saita wa foldar da kake ciki da [`ccam folder`](/features/folder); in ba haka ba, asusun tsoho: wanda aka saita da `ccam use`, ko asusun da ke da mafi ƙanƙantar lamba idan ba ka saita ɗaya ba ([cikakken bayani](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` yana mai da `work` asusun tsoho. `ccam folder work ~/code/company` kuma yana mai da `work` asusun wannan foldar da duk foldojin da ke cikinta, ko wane ne asusun tsoho.

### Duba farawa tukuna

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` yana buga umarnin da ccam zai gudanar, sannan ya fita ba tare da fara Claude Code ba. Yana aiki ta kowace daga cikin waɗannan hanyoyi: `ccam --dry-run work`, `ccam run --dry-run work` da `ccam --dry-run` (na asusun foldar ko na tsoho), kuma `--dry-run` da `--fallback` za su iya zuwa a kowane tsari.

Dry run ɗin yana buga layi ɗaya da za ka iya liƙawa a shell, ko a PowerShell a Windows. Layin yana farawa da abin da farawar ke canzawa a muhalli (environment): koyaushe `CLAUDE_CONFIG_DIR` da `CCAM_PROFILE`, `env -u <name>` ga variable da take cirewa (kamar `CCAM_RELAY` da aka gada), kuma, ga [asusun API key](/features/api), endpoint ɗinsa, model ɗinsa da inda key ɗin ke fitowa (`ANTHROPIC_API_KEY="$WORK_KEY"`), amma ba key ɗin kansa ba:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Layin PowerShell yana mayar da variables yadda suke daga baya, kamar yadda `VAR=x cmd` ke yi a shell, kuma yana miƙa wa Claude Code layin umarninsa ta `Start-Process`, don haka Windows PowerShell 5.1 da PowerShell 7 suna gudanar da shi iri ɗaya. Idan farawa ta saita variable zuwa ƙima mara komai, layin `#` da ke ƙasansa yana faɗin cewa PowerShell da bai kai 7.5 ba yana cire irin wannan variable maimakon haka. Ga `claude.cmd` da npm ya girka, layin yana gudanar da umarnin `cmd.exe` da farawar za ta yi amfani da shi ([a ƙasa](#safety-and-edge-cases)), kuma argument da farawar za ta ƙi a can yana sa dry run ɗin ya gaza shi ma.

### Sake gudanarwa a iyaka

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` na gudun `-p` da `--print` ne. Idan asusun ya kai iyakar amfaninsa, ccam yana sake gudanar da wannan umarnin da asusun da ya fi sarari a cikin asusan da ke da shiga, kuma sakamakon gudun da ya kammala kaɗai yake miƙawa ([yadda yake yanke shawara](/features/next#run-again-at-the-limit)). Idan babu `-p`, ccam yana tsayawa ya nuna maka `ccam next --auto --continue`.

## Yadda yake aiki

Farawa tana ƙara kusan millisecond 4 kafin Claude Code ya fara. ccam yana karanta `~/.config/ccam/config.toml`, ya nemo asusun, ya duba mahaɗan da ke tsakanin foldar asusun da rukunoninsa, ya ƙara sabobin MCP na rukunin, ya rubuta zaman, sannan ya maye gurbin kansa da `claude`, tare da `CLAUDE_CONFIG_DIR` da aka saita zuwa foldar asusun da `CCAM_PROFILE` da aka saita zuwa sunansa. Babu wani ɓangare na ccam da ke ci gaba da gudana, sai dai idan ka kunna `relay` ko [`auto_switch`](/features/auto-switch). [Yadda ccam ke aiki](/docs/how-it-works#starting-claude-code) yana bayani kan kowane mataki.

### Remote Control

`ccam work rc` (ko `ccam work remote-control`) yana fara Remote Control na Claude Code da asusun `work`. Zaman Remote Control suna karanta sabobin MCP daga `.claude.json` na asusun kaɗai, don haka idan asusun yana raba sabobin MCP, ccam yana tambaya ko ya fara kwafar su zuwa can ([Amfani da Remote Control tare da ccam](/guides/remote-control)).

## Tsaro da yanayi na musamman

- Idan an saita `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` ko `ANTHROPIC_AUTH_TOKEN` a shell, Claude Code na iya amfani da wannan key ko token maimakon shigar asusun, don haka ccam yana gargaɗe ka a standard error kafin ya fara (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). Karanta variables ɗin kawai yake yi; [asusun API key](/features/api) kuwa yana share su.
- Idan ccam bai san sunan ko lambar ba, yana tsayawa da `no account "<name>"`, ya kuma nuna maka `ccam list`. Idan babu asusu ko ɗaya, ccam yana roƙon ka ka ƙara ɗaya da `ccam add <name>`.
- Idan hanyar da aka raba ta zama fayil na yau da kullum, ko tana nuna wurin da bai dace ba, ccam yana tsayawa da `stopped because of share link problems:`, ya lissafa matsalolin, sannan ya roƙe ka ka gudanar da `ccam doctor --fix`. Ba ya matsar da bayanai a lokacin farawa.
- Idan wani zaman Claude Code da ke raba tarihin tattaunawa da wannan asusun (rukuni ɗaya) yana gudana a folda ɗaya, ccam yana gargaɗin cewa tarihin zai iya cakuɗewa, ya tambaya `Run anyway? [y/N]`. ccam yana kwatanta foldojin bayan ya warware symbolic links. Idan babu terminal (standard input daga `/dev/null` ma ana ɗaukar sa kamar babu terminal), ko daga aiki a bayan fage, yana nuna gargaɗin ya ci gaba. Sabon gudun `-p` yana fara tattaunawarsa ta daban, shi ya sa ba ya samun gargaɗi. ccam kuma ba ya duba `--version`, `--help` da ƙananan umarnan da ba sa buɗe tattaunawa (kamar `mcp`, `auth` ko `plugin`) kwata-kwata.
- `--dry-run` yana tsallake MCP sync, sanarwar sabuwar sabar, bayanin `mcp list`, duba tarihi, alamar zama, take da lokacin amfani na ƙarshe, kuma ba ya yin exec. Duk da haka yana duba mahaɗan rabawa, kuma yana ƙirƙirar mahaɗin da ya ɓace kamar yadda farawa ta yau da kullum za ta yi.
- Idan ka gudanar da `ccam work rc` yayin da `work` ke aiki tuni, ccam yana barin `.claude.json` yadda yake, ya faɗa maka, sannan ya fara Remote Control ba tare da sabobin rukunin ba. Ka sake gudanar da shi bayan zaman ya ƙare don ya kwafa su. Da `--dry-run` yana buga saƙon, amma ba ya tambaya, ba ya kuma kwafa.
- Da `mcp_strategy = "sync"`, idan sync ya gaza, ccam yana buga `ccam: MCP sync failed (launching anyway): …`, kuma Claude Code yana farawa da sabobin da yake da su tuni.
- A Windows, `claude.cmd` da npm ya girka yana gudana a `cmd.exe` tare da cikakkiyar hanyarsa, kuma kowane argument yana cikin alamomin zance, don kada `cmd.exe` ya ɗauki ko ɗaya daga cikinsu a matsayin ƙa'idar rubutunsa (`&`, `%PATH%`). Argument mai karya layi ba za a iya miƙa shi ta wannan hanya ba, saboda haka ccam yana ƙin sa, ya kuma ba ka shawarar ka girka Claude Code na asali (native).

## Masu alaƙa

- [Gajerun umarni](/features/shortcuts)
- [Asusai bisa folda](/features/folder)
- [Dashboard](/features/dashboard)
- [Yadda ccam ke aiki](/docs/how-it-works)
- [Amfani da Remote Control tare da ccam](/guides/remote-control)
- [Bayanin umarnai](/docs/commands)
