---
title: "I-install ang ccam"
metaTitle: "I-install ang ccam sa Linux, macOS at Windows"
description: "I-install ang ccam sa Linux, macOS o Windows sa isang command, Homebrew, .deb o go install, at i-update ito sa ccam update. Kailangan munang may Claude Code."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

Sinisimulan ng ccam ang Claude Code para sa iyo, kaya i-install muna ang [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) at tiyaking gumagana ang `claude --version`.

Sa Linux o macOS, patakbuhin ito sa terminal:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Dina-download ng script ang release para sa system mo, sinusuri ang SHA-256 checksum nito at inilalagay ang `ccam` sa `~/.local/bin`. Doon din gagawin ng ccam ang mga shortcut command na pipiliin mo mamaya, gaya ng `ccwork`. Kung wala sa `PATH` mo ang folder na iyon, ipi-print ng script ang linyang idadagdag mo sa `~/.bashrc` o `~/.zshrc`.

Sa Windows, patakbuhin ito sa PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Dina-download nito ang `ccam_windows_<arch>.zip`, sinusuri ang SHA-256 checksum nito at inilalagay ang `ccam.exe` sa `%USERPROFILE%\.local\bin`, ang folder kung saan din inilalagay ng installer ng Claude Code ang `claude.exe`. Kung wala pa sa user `PATH` mo ang folder na iyon, idinadagdag ito ng script nang hindi ginagalaw ang mga entry gaya ng `%USERPROFILE%\bin`. Magbukas ng bagong terminal pagkatapos.

## Mga suportadong system

- Linux sa x86-64 at ARM64: Ubuntu, Debian, Fedora, Arch, Alpine at iba pang distribution. Static ang binary at wala itong dependency.
- macOS sa Apple silicon at Intel.
- Windows 10 at 11 sa x86-64 at ARM64, sa PowerShell, Windows Terminal o Git Bash:
  - Gumagana ang mga shared na folder kahit walang Developer Mode.
  - Kailangan ng Developer Mode (Settings > System > For developers) ang mga shared na file (`settings.json`, `CLAUDE.md`, `history.jsonl`), dahil sa Windows, ang mode na iyon lang, o isang administrator, ang puwedeng gumawa ng link sa isang file. Tingnan ang [pag-share sa Windows](/features/share#on-windows).
  - Kapag walang Developer Mode, mga MCP server at extension lang ang laman ng group na `default` na ginagawa ng unang `ccam add`, at sinasabi nito kung paano idadagdag ang iba kapag naka-on na ang Developer Mode.
- Sa loob ng WSL, gumagana ang ccam gaya ng sa anumang ibang Linux system.

## Iba pang paraan ng pag-install

**Homebrew.** Sa macOS at Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Sa `~/.local/bin` pa rin ginagawa ang mga shortcut gaya ng `ccwork`, kaya kailangang nasa `PATH` mo ang folder na iyon. Gumagana pa rin ang mga ito pagkatapos ng `brew upgrade`.

**Package para sa Debian at Ubuntu.** I-download ang `ccam_<version>_linux_amd64.deb` mula sa [pahina ng mga release](https://github.com/jhyunwoo/ccam/releases) at i-install ito:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Ini-install ng package ang `/usr/bin/ccam`.

**Mula sa source.** Kailangan ang Go 1.26 o mas bago:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Kapag release tag ang in-install mo (`@latest` o `@vX.Y.Z`), ang bersyong iyon ang iniuulat ng ccam, at gumagana ang `ccam update` at ang alok ng dashboard na mag-update. `dev` naman ang iniuulat ng build ng `@main`, o ng local checkout na may mga commit pagkatapos ng isang tag, at tinatanggihan ito ng `ccam update` maliban kung ipapasa mo ang `--version`.

**Isang partikular na bersyon.** Itakda ang `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Shell completion

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Saklaw ng completion ang bawat command at option ng `ccam`, pati ang mga pangalan ng account.

## Claude Code plugin

I-install ang ccam plugin para masulit mo ang ccam. Dito nakasalalay ang notification at ang tala ng limit kapag may naabot na usage limit, ang `/ccam:switch`, ang [awtomatikong pag-switch](/features/auto-switch) at ang paggamit ni Claude ng [`ccam agent`](/features/agent). Tinuturuan din nito ang Claude Code mismo na gumamit ng ccam: alamin kung aling account ang may natitira pa, simulan ang mga parallel na `claude -p` worker sa iba't ibang account gamit ang `ccam pick`, at ipaliwanag ang nawawalang skill o MCP server gamit ang `ccam ext`. I-install ito sa loob ng Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Idinadagdag nito ang:

- isang skill na nagmumungkahi ng mga command na nagla-log in o naglilipat ng file, pero hindi nito pinapatakbo ang mga iyon;
- ang mga command na `/ccam:usage`, `/ccam:ext` at `/ccam:switch`;
- ang skill na `/ccam:agent-driven-development`, na nagpapatakbo ng mga task ng isang plan at ng mga review ng mga ito gamit ang [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), kaya sa iba mong account napupunta ang usage ng plan (kung mayroon ka na ng plugin, [i-update ito](/docs/skills#3-update-or-remove));
- dalawang hook ([mga detalye](/features/next#inside-claude-code)). Nagpapakita ang una ng notification sa terminal kapag huminto ang isang session sa usage limit; sa Linux at macOS, kapag naka-on ang [`auto_switch`](/features/auto-switch), saka inililipat ng ccam ang session sa ibang account na may natitira. Hinahayaan naman ng pangalawa ang `/ccam:switch [account]` na ipasa ang usapan sa ibang account.

Pinapatakbo ng mga hook ang `ccam`, kaya dapat nasa `PATH` na nakikita ng Claude Code ang ccam. Isang beses mo lang i-install ang plugin: nilo-load ito ng lahat ng account na nagshe-share ng mga extension at `settings.json` sa isang group, gaya ng group na `default`. Ipinapakita ng `ccam ext` kung aling mga account ang naglo-load nito.

Ipinapaliwanag ng [Mga skill at plugin](/docs/skills) ang bawat skill at command: ano ang ginagawa nito, kailan ito gagamitin at ano ang sasabihin kay Claude.

## Pane ng mga agent

Nagdadagdag ang `ccam-agents` plugin ng pane sa tabi ng usapan na nagpapakita kung sino ang nagtatrabaho para sa session na ito, bilang isang tree sa pagkakasunod-sunod ng pagsisimula ng mga run. Ang unang linya ay ang pangunahing session, kasama ang account nito kapag pinangalanan ito ng isang [`ccam agent`](/features/agent#watching-agents) run, ang `working` o `idle`, at ang bilang ng mga run ayon sa state. Sa ilalim nito ang mga `ccam agent` run na sinimulan ng session na ito at ang sariling mga subagent ng Claude Code (ang Agent tool), bawat isa ay may state nito (spinner habang tumatakbo, pagkatapos ay `✓` done, `✗` failed, `■` stopped), ang account kung ccam agent, kung gaano na ito katagal tumatakbo at ang task nito. Ang run na nagpapatuloy pagkatapos ng isa, bilang ibang account sa usage limit o sa pamamagitan ng `--resume`, ay nakasabit sa ilalim ng run na sinusundan nito. Ang run na nagpatuloy sa limit ay may `↪`, at ang continuation nito ay may title na `after limit` kasama ang bagong account; may markang `↻` ang resume. Sa malapad na pane, may time bar din ang bawat row sa shared na axis. Kapag mas marami na ang natapos na run kaysa sa mga row, pinagsasama-sama ang pinakaluma sa `… <n> earlier finished`. Ipinapakita ng status line ang `ccam: <n> agent(s) running` habang may tumatakbong run na alinman sa dalawang uri. I-install ito sa loob ng Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Kailangan nito ng bersyon ng Claude Code na nagpapatakbo ng mga mod (nasubukan sa 2.1.336) at ng `ccam` sa `PATH`; kapag mas lumang ccam ang gamit, sinasabi ng pane ang `This needs a newer ccam: run ccam update.`, at kapag walang `ccam` sa `PATH`, `ccam was not found on the PATH.` ang sinasabi nito. Kusang bumubukas ang pane nang isang beses, sa unang run ng alinmang uri sa session na ito, at kapag hindi bababa sa 144 column lang ang lapad ng terminal. Binubuksan ito ng `/ccam-agents` sa anumang lapad. Mga run lang ng session na ito ang ipinapakita nito: hindi lumalabas ang mga agent ng session na lumipat sa ibang process, gaya ng ginagawa ng [`auto_switch`](/features/auto-switch) at relay, at hindi rin lumalabas ang mga teammate o workflow agent. Tumatagal ang row ng subagent ng Claude Code hangga't tumatakbo ang process ng Claude Code, kaya pinapanatili ito ng `/clear`, at nawawala ito kapag nag-restart ang Claude Code.

## Suriin ang installation

```sh
ccam version
ccam doctor
```

Sinusuri ng `ccam doctor` kung nahahanap ang Claude Code at kung maayos ang bawat account folder, link at login. Pagkatapos, magpatuloy sa [unang setup](/docs/quick-start).

## Pag-update

```sh
ccam update --check
ccam update
```

Sinasabi lang ng `ccam update --check` kung may mas bagong release. Dina-download naman ng `ccam update` ang release para sa system mo, ikinukumpara ang SHA-256 checksum nito sa `checksums.txt` ng release, saka pinapalitan ang `ccam` file sa iisang hakbang. Kapag hindi tugma ang checksum, walang binabago. Mga link sa ccam ang mga shortcut gaya ng `ccwork`, kaya agad nilang pinapatakbo ang bagong bersyon.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Tumitingin din ng bagong release ang dashboard (`ccam` na walang argument, sa terminal) tuwing bubuksan ito, at kapag mayroon, iniaalok ito: pindutin ang `U` at kumpirmahin. Wala nang ibang command na tumitingin ng update, at hindi kailanman nag-a-update ang ccam nang hindi nagtatanong. Para mag-install ng partikular na release, kahit mas luma, ipasa ang `--version`. Ipinapakita ng `ccam --dry-run update` kung ano ang ida-download at papalitan, nang walang binabago.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Naa-update din ang kopya sa `~/.local/bin` kapag pinatakbo mo ulit ang install script. Kung binuo mo ang ccam gamit ang `go install` mula sa isang release tag, puwede mong patakbuhin ang `ccam update` o ulitin ang parehong `go install` command.

**Windows.** Dina-download ng `ccam update` ang `.zip` para sa Windows. Hindi mapapalitan sa Windows ang program na tumatakbo, kaya ginagawang `ccam.exe.old` ang pangalan ng lumang binary, at buburahin ito ng susunod na update; kung may session pang tumatakbo mula sa mas naunang `ccam.exe.old`, `ccam.exe.old-<time>` ang ipinapangalan. Nire-renew agad pagkatapos ang mga shortcut na hard link. Ganito rin gumagana ang muling pagpapatakbo ng `install.ps1`, kahit may Claude Code session pang tumatakbo mula sa lumang binary, at ipi-print nito ang `OK 2 shortcuts now run the new ccam` kapag nire-renew nito ang mga shortcut na hard link.

**Homebrew.** Ipinauubaya ng `ccam update` sa Homebrew ang ccam na in-install nito. I-update ito gamit ang:

```sh
brew upgrade ccam
```

**Package para sa Debian at Ubuntu.** Hindi pinapalitan ng `ccam update` ang `/usr/bin/ccam` na in-install ng apt; ipi-print na lang nito ang mga hakbang na ito. I-download ang bagong `ccam_<version>_linux_amd64.deb` mula sa [pahina ng mga release](https://github.com/jhyunwoo/ccam/releases) at i-install ito sa ibabaw ng luma:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Pag-uninstall

Inaalis ng `ccam uninstall` ang ccam at ang lahat ng ginawa nito. Inililista muna nito ang mga aalisin, saka nagtatanong:

```sh
ccam --dry-run uninstall
ccam uninstall
```

Ipinapakita lang ng `ccam --dry-run uninstall` ang listahang iyon at walang inaalis. Kapag pinatakbo nang walang dry run, ganito ang ginagawa ng `ccam uninstall`:

- Inaalis ang bawat account gaya ng ginagawa ng `ccam remove`. Ina-log out muna ang account na nasa mga folder ng ccam, saka binubura kasama ng folder nito, pati ang kasaysayan ng usapan at settings nito.
- Naiiwan kung nasaan ito ang `~/.claude` folder na [in-import](/docs/commands) mo, para sa karaniwang `claude`. Kung nasa isang group ito, ibinabalik dito ang kopya ng lahat ng shine-share nito. Kung nagwa-wrap ang ccam ng isang status line, iyon ang ibinabalik kapalit ng status line ng ccam sa `settings.json` nito. Kung may ccam plugin ito, ipi-print ng ccam ang command na `/plugin uninstall` na patatakbuhin mo sa Claude Code.
- Binubura ang mga shortcut command, ang `~/.config/ccam`, ang `~/.local/share/ccam` (kasama ang trash ng ccam) at ang `~/.local/state/ccam`, at panghuli ang command na `ccam` mismo.

Tumatanggi ang ccam habang may tumatakbong account, kaya isara muna ang mga Claude Code session nito. Naiiwan ang `/usr/bin/ccam` na in-install ng apt; alisin ito pagkatapos gamit ang `sudo apt remove ccam`. Naiiwan din ang in-install ng Homebrew: `brew uninstall ccam`. Sa Windows, hindi kayang burahin ng tumatakbong program ang sarili nito, kaya sa dulo, ipi-print ng `ccam uninstall` ang command na `Remove-Item` para sa `ccam.exe`.
