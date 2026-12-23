---
title: "Pag-switch ng account"
description: "Simulan ang Claude Code bilang alinmang account sa ccam <name>, numero nito, shortcut gaya ng ccwork o dashboard. Ipinapasa nang buo sa claude ang argument."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Para mag-switch ng account, simulan ang Claude Code bilang account na gusto mo: `ccam work`, `ccam 2`, isang shortcut gaya ng `ccwork`, o ang dashboard. Ipinapasa nang walang pagbabago sa `claude` ang lahat ng kasunod ng pangalan, kaya magagamit mo ito saanman mo karaniwang ita-type ang `claude`: sa terminal, sa script, o kapag may input na ipina-pipe. Nananatili sa account nito ang isang session hanggang matapos ito; para dalhin ang isang usapan sa ibang account, tingnan ang [Pagpapatuloy sa limit](/features/next).

## Paggamit

### Pagsisimula ng account

```sh
ccam work
ccam 2
ccam run work
```

Sinisimulan ng `ccam work` ang Claude Code bilang account na `work`, at sinisimulan naman ng `ccam 2` ang account na may numerong 2 sa `ccam list`. Mahabang anyo ng `ccam work` ang `ccam run work`; kapag walang pangalan, sinisimulan ng `ccam run` ang account ng folder o ang default na account ([sa ibaba](#without-an-account-name)). Hindi puwedeng gamiting pangalan ng account ang pangalan ng isang ccam command, gaya ng `add`, `list`, `run` o `usage`, kaya hindi kailanman malabo ang `ccam <word>`.

### Pagpapasa ng mga argument sa Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

Hindi binabasa ng ccam ang mga argument na kasunod ng pangalan ng account. Ipinapasa nito ang mga iyon sa `claude` sa parehong pagkakasunod-sunod, kaya pinapatakbo ng `ccam work --resume` ang `claude --resume` bilang `work`, at ipinapakita ng `ccam work --help` ang help ng Claude Code. Opsyonal ang `--` pagkatapos ng pangalan. Gaya ng sa `claude` ang kilos ng standard input, exit code at mga signal, kaya puwede kang mag-pipe ng input at patakbuhin ito mula sa mga script.

Binabasa lang ng ccam ang sarili nitong mga option kapag nasa unahan ng pangalan ng account ang mga ito: ang `--dry-run` at `--fallback` (sa ibaba), ang `--no-auto-switch`, na [nagpapanatili sa session sa account nito](/features/auto-switch#keep-one-session-on-its-account) kapag naka-on ang `auto_switch`, ang `-v` o `--version` bilang unang argument, na nagpi-print ng `ccam <version>`, at ang `-h` o `--help`, na nagpapakita ng help ng ccam bilang `ccam --help` o `ccam run --help`. Pagkatapos ng pangalan, sa Claude Code na ang bawat argument, kasama ang `--dry-run` at `--help`.

### Mga shortcut command

Sariling command para sa iisang account ang shortcut, gaya ng `ccwork` para sa `work`. Nag-aalok ang `ccam add` na gumawa nito, at puwede ka ring magdagdag nito mamaya gamit ang `ccam shortcut`:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Pagkatapos nito, ginagawa ng `ccwork --resume` ang ginagawa ng `ccam work --resume`. Nasa [Mga shortcut command](/features/shortcuts) kung paano palitan ang pangalan ng shortcut o alisin ito, at kung paano ito gumagana sa Windows.

### Ang dashboard

Kapag terminal ang standard input at output, binubuksan ng `ccam` na walang argument ang [dashboard](/features/dashboard); kung hindi, ipi-print nito ang `ccam list`. Pumunta sa isang account (gamit ang mga arrow, o sa pag-type ng numero nito) at pindutin ang `Enter` para simulan ito. Sinisimulan ng `n` ang account na may pinakamaraming natitira, at nag-aalok ang `o` ng `--continue`, `--resume` o iba pang argument. Nagsasara ang dashboard bago magsimula ang Claude Code, kaya naibabalik muna sa dati ang terminal.

### Nang walang pangalan ng account

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Kapag nagsisimula sa `-` ang unang argument at hindi ito isa sa sariling flag ng ccam, ang ccam na ang pipili ng account para sa iyo at ipapasa nito ang lahat ng argument sa Claude Code. Ginagamit nito ang account na itinakda para sa kasalukuyang folder gamit ang [`ccam folder`](/features/folder). Kung wala, ang default na account ang ginagamit: ang itinakda gamit ang `ccam use`, o ang account na may pinakamababang numero kung wala kang itinakda ([mga detalye](/docs/account-selection#starting-without-an-account-name)).

Ginagawang default na account ng `ccam use work` ang `work`. Ginagawa naman ng `ccam folder work ~/code/company` na `work` ang account ng folder na iyon at ng bawat folder sa ilalim nito, anuman ang default.

### Pag-preview ng pagsisimula

```sh
ccam --dry-run work -p "fix the tests"
```

Ipi-print ng `--dry-run` ang command na patatakbuhin sana ng ccam, saka ito lalabas nang hindi sinisimulan ang Claude Code. Gumagana ito bilang `ccam --dry-run work`, `ccam run --dry-run work` at `ccam --dry-run` (para sa account ng folder o sa default), at puwedeng mauna ang alinman sa `--dry-run` at `--fallback`.

Isang linya ang ipi-print ng dry run, na puwede mong i-paste sa shell, o sa PowerShell sa Windows. Nagsisimula ito sa mga binabago ng pagsisimula sa environment: laging `CLAUDE_CONFIG_DIR` at `CCAM_PROFILE`, `env -u <name>` para sa variable na inaalis nito (gaya ng namanang `CCAM_RELAY`), at para sa isang [API key account](/features/api), ang endpoint at model nito at kung saan galing ang key (`ANTHROPIC_API_KEY="$WORK_KEY"`), pero hindi kailanman ang key mismo:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Ibinabalik ng linya para sa PowerShell ang mga variable pagkatapos, gaya ng ginagawa ng `VAR=x cmd` sa shell, at ibinibigay nito sa Claude Code ang command line gamit ang `Start-Process`, kaya pareho itong pinapatakbo ng Windows PowerShell 5.1 at PowerShell 7. Kapag may variable na itinakda ng pagsisimula sa walang lamang value, may linyang `#` sa ilalim nito na nagsasabing inaalis na lang ng PowerShell na mas luma sa 7.5 ang ganoong variable. Para sa `claude.cmd` na in-install ng npm, pinapatakbo ng linya ang `cmd.exe` command na gagamitin ng pagsisimula ([sa ibaba](#safety-and-edge-cases)), at pumapalya rin ang dry run sa argument na tatanggihan doon ng pagsisimula.

### Pagpapatakbo ulit sa limit

```sh
ccam --fallback work -p "fix the tests"
```

Para sa mga `-p` at `--print` run ang `--fallback`. Kapag naabot ng account ang usage limit nito, pinapatakbo ulit ng ccam ang parehong command bilang naka-log in na account na may pinakamaraming natitira, at ang output lang ng run na natapos ang ipinapasa nito ([paano ito nagpapasya](/features/next#run-again-at-the-limit)). Kapag walang `-p`, humihinto ang ccam at itinuturo ang `ccam next --auto --continue`.

## Paano ito gumagana

Sa bawat pagsisimula, mga 4 ms ang naidadagdag bago tumakbo ang Claude Code. Binabasa ng ccam ang `~/.config/ccam/config.toml`, hinahanap ang account, sinusuri ang mga link sa pagitan ng account folder at ng mga group nito, idinadagdag ang mga MCP server ng group, itinatala ang session, at pinapalitan ang sarili nito ng `claude`, na nakatakda ang `CLAUDE_CONFIG_DIR` sa account folder at ang `CCAM_PROFILE` sa pangalan ng account. Walang bahagi ng ccam na patuloy na tumatakbo, maliban kung i-on mo ang `relay` o ang [`auto_switch`](/features/auto-switch). Isa-isang ipinapaliwanag ng [Paano gumagana ang ccam](/docs/how-it-works#starting-claude-code) ang bawat hakbang.

### Remote Control

Sinisimulan ng `ccam work rc` (o `ccam work remote-control`) ang Remote Control ng Claude Code bilang `work`. Sa `.claude.json` lang ng account kumukuha ng mga MCP server ang mga Remote Control session, kaya kapag nagshe-share ng mga MCP server ang account, nag-aalok muna ang ccam na kopyahin ang mga iyon doon ([Paggamit ng Remote Control sa ccam](/guides/remote-control)).

## Kaligtasan at mga espesyal na kaso

- Kapag nakatakda sa shell ang `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` o `ANTHROPIC_AUTH_TOKEN`, baka ang key o token na iyon ang gamitin ng Claude Code sa halip na ang sariling login ng account, kaya binabalaan ka ng ccam sa standard error bago ito magsimula (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). Binabasa lang nito ang mga variable; para sa isang [API key account](/features/api), inaalis na lang nito ang mga iyon.
- Kapag hindi kilala ang pangalan o numero, humihinto ang ccam na may `no account "<name>"` at itinuturo ang `ccam list`. Kapag wala pang kahit isang account, hihilingin ng ccam na magdagdag ka gamit ang `ccam add <name>`.
- Kung naging karaniwang file ang isang shared na path, o maling lugar ang itinuturo nito, humihinto ang ccam na may `stopped because of share link problems:`, inililista ang mga problema, at hinihiling na patakbuhin mo ang `ccam doctor --fix`. Hindi ito naglilipat ng data habang nagsisimula ng account.
- Kung may ibang Claude Code session na nagshe-share ng kasaysayan ng usapan sa account na ito (parehong group) at tumatakbo sa parehong folder, nagbababala ang ccam na puwedeng maghalo ang kasaysayan at nagtatanong ng `Run anyway? [y/N]`. Itinutugma ang folder matapos i-resolve ang mga symbolic link. Kapag walang terminal (walang terminal din ang turing kapag galing sa `/dev/null` ang standard input), o kapag job ito sa background, ipinapakita nito ang babala at nagpapatuloy. Sariling usapan ang sinisimulan ng bagong `-p` run, kaya wala itong babala; hindi talaga sinusuri ang `--version`, `--help` at ang mga subcommand na hindi nagbubukas ng usapan, gaya ng `mcp`, `auth` o `plugin`.
- Nilalaktawan ng `--dry-run` ang MCP sync, ang abiso tungkol sa bagong server, ang paalala sa `mcp list`, ang pagsusuri ng kasaysayan, ang session marker, ang pamagat at ang oras ng huling paggamit, at hindi ito nag-e-exec. Sinusuri pa rin nito ang mga share link, at ginagawa nito ang nawawalang link gaya ng sa karaniwang pagsisimula.
- Kapag pinatakbo ang `ccam work rc` habang tumatakbo na ang `work`, hindi nito ginagalaw ang `.claude.json`, sinasabi iyon, at sinisimulan ang Remote Control nang wala ang mga server ng group; patakbuhin ito ulit pagkatapos lumabas ng session para makopya ang mga iyon. Sa `--dry-run`, ipi-print nito ang mensahe pero hindi ito magtatanong o kokopya.
- Sa `mcp_strategy = "sync"`, kapag pumalya ang sync, ipi-print ang `ccam: MCP sync failed (launching anyway): …` at magsisimula ang Claude Code gamit ang mga server na mayroon na ito.
- Sa Windows, pinapatakbo sa `cmd.exe` ang `claude.cmd` na in-install ng npm, buo ang path nito at naka-quote ang bawat argument, para walang mabasa ang `cmd.exe` bilang sarili nitong syntax (`&`, `%PATH%`). Hindi maipapasa sa ganoong paraan ang argument na may line break, kaya tinatanggihan ito, kasama ang payong i-install ang native na Claude Code.

## Kaugnay

- [Mga shortcut command](/features/shortcuts)
- [Mga account ayon sa folder](/features/folder)
- [Ang dashboard](/features/dashboard)
- [Paano gumagana ang ccam](/docs/how-it-works)
- [Paggamit ng Remote Control sa ccam](/guides/remote-control)
- [Sanggunian ng mga command](/docs/commands)
