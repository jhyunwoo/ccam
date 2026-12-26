---
title: "Girka ccam"
metaTitle: "Girka ccam a Linux, macOS da Windows"
description: "Girka ccam a Linux, macOS ko Windows da umarni ɗaya, Homebrew, .deb ko go install, sannan ka sabunta shi da ccam update. Ka fara girka Claude Code tukuna."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam ne ke fara maka Claude Code, don haka ka fara girka [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) kafin komai, ka kuma tabbatar `claude --version` yana aiki.

A Linux ko macOS, ka gudanar da wannan a terminal:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Rubutun yana sauke sakin da ya dace da tsarinka, ya duba checksum ɗinsa na SHA-256, sannan ya saka `ccam` a `~/.local/bin`. A wannan foldar ne kuma ccam yake ƙirƙirar gajerun umarnin da za ka zaɓa daga baya, kamar `ccwork`. Idan foldar ba ta cikin `PATH` ɗinka, rubutun zai buga layin da za ka ƙara a `~/.bashrc` ko `~/.zshrc`.

A Windows kuwa, ka gudanar da wannan a PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Umarnin yana sauke `ccam_windows_<arch>.zip`, ya duba checksum ɗinsa na SHA-256, sannan ya saka `ccam.exe` a `%USERPROFILE%\.local\bin`, wato foldar da mai girka Claude Code ke saka `claude.exe` a cikinta. Idan wannan foldar ba ta cikin `PATH` na mai amfani tukuna, rubutun zai ƙara ta, ba tare da ya taɓa sauran abubuwan da ke ciki ba, kamar `%USERPROFILE%\bin`. Bayan haka, ka buɗe sabon terminal.

## Tsarukan da ake tallafawa

- Linux a kan x86-64 da ARM64: Ubuntu, Debian, Fedora, Arch, Alpine da sauran distributions. Binary ɗin static ne, ba ya buƙatar wani ƙarin kunshi.
- macOS a kan Apple silicon da Intel.
- Windows 10 da 11 a kan x86-64 da ARM64, a PowerShell, Windows Terminal ko Git Bash:
  - Foldojin da aka raba suna aiki ko babu Developer Mode.
  - Fayilolin da aka raba (`settings.json`, `CLAUDE.md`, `history.jsonl`) suna buƙatar Developer Mode (Settings > System > For developers), domin a Windows sai a wannan yanayin, ko kuma mai iko (administrator), ake iya ƙirƙirar mahaɗi zuwa fayil; duba [rabawa a Windows](/features/share#on-windows).
  - Idan babu Developer Mode, `ccam add` na farko yana ƙirƙirar rukunin `default` da sabobin MCP da extensions kaɗai, sannan ya faɗa maka yadda za ka ƙara sauran da zarar ka kunna Developer Mode.
- A cikin WSL, ccam yana aiki kamar yadda yake aiki a kowane tsarin Linux.

## Wasu hanyoyin girkawa

**Homebrew.** A macOS da Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Har yanzu ana ƙirƙirar gajerun umarni kamar `ccwork` a `~/.local/bin`, don haka dole wannan foldar ta kasance cikin `PATH` ɗinka. Suna ci gaba da aiki bayan `brew upgrade`.

**Kunshin Debian da Ubuntu.** Sauke `ccam_<version>_linux_amd64.deb` daga [shafin saki](https://github.com/jhyunwoo/ccam/releases), sannan ka girka shi:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Kunshin yana girka `/usr/bin/ccam`.

**Daga lambar tushe.** Idan kana da Go 1.26 ko sabo:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Idan ka girka tag na saki (`@latest` ko `@vX.Y.Z`), ccam zai nuna wannan sigar, kuma `ccam update` da tayin sabuntawa na dashboard za su yi aiki. Ginin `@main`, ko na checkout na gida da ke da commits bayan tag, yana nuna sigar `dev`, kuma `ccam update` ba zai sabunta shi ba sai ka ba da `--version`.

**Takamaiman siga.** Saita `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Cike umarni a shell

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Completion yana cike kowane umarni da zaɓi na `ccam`, har da sunayen asusai.

## Plugin na Claude Code

Girka plugin ɗin ccam don ka ci cikakkiyar moriyar ccam: sanarwa da rikodin iyaka idan an kai iyakar amfani, `/ccam:switch`, [sauya asusu ta atomatik](/features/auto-switch) da yadda Claude ke amfani da [`ccam agent`](/features/agent), duk sun dogara da shi. Plugin ɗin yana kuma koya wa Claude Code kansa yadda ake amfani da ccam: ya duba wane asusu ne ke da sarari, ya fara workers na `claude -p` a lokaci guda a asusai daban-daban da `ccam pick`, ya kuma bayyana dalilin ɓacewar skill ko sabar MCP da `ccam ext`. Girka shi a cikin Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Yana ƙara waɗannan:

- skill da ke ba da shawarar umarnan da ke shigar da asusu ko matsar da fayiloli, amma ba ya taɓa gudanar da su da kansa;
- umarnan `/ccam:usage`, `/ccam:ext` da `/ccam:switch`;
- skill `/ccam:agent-driven-development`, wanda yake gudanar da ayyukan wani shiri da bita-bitansu ta [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), don amfanin shirin ya faɗa kan sauran asusanka (idan kana da plugin ɗin tuni, [ka sabunta shi](/docs/skills#3-update-or-remove));
- hooks guda biyu ([cikakken bayani](/features/next#inside-claude-code)). Ɗaya yana nuna sanarwa a terminal idan zama ya tsaya a iyakar amfani; a Linux da macOS, idan [`auto_switch`](/features/auto-switch) yana kunne, sai ccam ya matsar da zaman zuwa wani asusu mai sarari. Ɗayan kuma yana ba `/ccam:switch [account]` damar miƙa tattaunawar ga wani asusu.

Hooks ɗin suna gudanar da `ccam`, saboda haka dole ne ya kasance a cikin `PATH` da Claude Code ke gani. Sau ɗaya kawai za ka girka plugin ɗin: duk asusan da ke raba extensions da `settings.json` ta rukuni, kamar yadda rukunin `default` ke yi, za su loda shi. `ccam ext` yana nuna asusan da ke loda shi.

[Skills da plugins](/docs/skills) yana bayyana kowane skill da umarni: abin da yake yi, lokacin amfani da shi da abin da za ka faɗa wa Claude.

## Agents pane

Plugin ɗin `ccam-agents` yana ƙara taga a gefen tattaunawar da ke nuna wanda ke yi wa wannan zaman aiki, a matsayin itace ɗaya bisa tsarin farawar gudun. Layin farko shi ne babban zaman, tare da asusunsa da zarar gudun [`ccam agent`](/features/agent#watching-agents) ya ambace shi, da `working` ko `idle`, da adadin gudun bisa yanayi. A ƙasansa akwai gudun `ccam agent` da wannan zaman ya fara da subagents na Claude Code (Agent tool), kowanne da yanayinsa (spinner yayin da yake gudana, sannan `✓` an gama, `✗` ya gaza, `■` an tsayar), asusun idan ccam agent ne, tsawon lokacin da ya yi yana gudana da aikinsa. Gudun da ke ci gaba bayan wani, a matsayin wani asusu a iyakar amfani ko ta `--resume`, yana rataye a ƙarƙashin gudun da yake biyo. Gudun da ya ci gaba a iyaka yana nuna `↪`, kuma ci gabansa an sa masa take `after limit` tare da sabon asusun; ana alamar ci gaba ta resume da `↻`. A taga mai faɗi, kowane layi yana kuma da sandar lokaci a kan layin lokaci da aka raba. Idan gudun da suka ƙare sun fi layukan da ake da su, ana naɗe mafi tsofaffi zuwa `… <n> earlier finished`. Layin matsayi yana nuna `ccam: <n> agent(s) running` muddin kowane gudu na ɗaya daga cikin nau'ikan biyu yana gudana. Girka shi a cikin Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Yana buƙatar siga ta Claude Code da ke gudanar da mods (an gwada da 2.1.336) da `ccam` a cikin `PATH`; da tsohon ccam, taga tana cewa `This needs a newer ccam: run ccam update.`, kuma idan babu `ccam` a cikin `PATH`, tana cewa `ccam was not found on the PATH.` Taga tana buɗewa da kanta sau ɗaya kawai, a gudu na farko na wannan zaman, na kowane nau'i, kuma idan faɗin terminal ya kai aƙalla ginshiƙai 144. `/ccam-agents` yana buɗe ta a kowane faɗi. Tana nuna gudun wannan zaman kaɗai: agents na zaman da ya koma wani process, kamar yadda [`auto_switch`](/features/auto-switch) da relay ke yi, ba sa fitowa, haka ma teammates ko workflow agents. Layin subagent na Claude Code yana nan muddin process ɗin Claude Code yana nan, don haka `/clear` yana barin shi, kuma yana ɓacewa idan aka sake fara Claude Code.

## Duba girkawar

```sh
ccam version
ccam doctor
```

`ccam doctor` yana tabbatar da cewa an sami Claude Code, kuma kowace foldar asusu, kowane mahaɗi da kowace shiga suna cikin tsari. Daga nan, ci gaba da [saitin farko](/docs/quick-start).

## Sabuntawa

```sh
ccam update --check
ccam update
```

`ccam update --check` yana gaya maka ne kawai ko akwai sabon saki. `ccam update` kuwa yana sauke sakin da ya dace da tsarinka, ya kwatanta checksum ɗinsa na SHA-256 da `checksums.txt` na sakin, sannan ya maye gurbin fayil ɗin `ccam` a mataki ɗaya. Idan checksum bai yi daidai ba, ccam ba ya canza komai. Gajerun umarni kamar `ccwork` mahaɗai ne zuwa ccam, don haka nan take suke gudanar da sabuwar sigar.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Dashboard (`ccam` ba tare da arguments ba, a terminal) shi ma yana neman sabon saki duk lokacin da ka buɗe shi, kuma idan akwai, yana ba ka damar girka shi: ka danna `U`, sannan ka tabbatar. Babu wani umarni dabam da ke neman sabuntawa, kuma ccam ba ya taɓa sabunta kansa ba tare da ya tambaye ka ba. Don girka wani takamaiman saki, ko da tsohon saki ne, ka ba da `--version`. `ccam --dry-run update` yana nuna abin da za a sauke da abin da za a maye gurbinsa, ba tare da ya canza komai ba.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Sake gudanar da rubutun girkawa shi ma yana sabunta kwafin da ke `~/.local/bin`. Idan ka gina ccam da `go install` daga tag na saki, za ka iya gudanar da `ccam update`, ko ka sake gudanar da wannan umarnin `go install` ɗin.

**Windows.** `ccam update` yana sauke `.zip` na Windows. A Windows ba a iya maye gurbin shirin da ke gudana, don haka ccam yana sauya sunan tsohon binary zuwa `ccam.exe.old`, wanda sabuntawa ta gaba za ta goge; idan wani zama yana gudana daga `ccam.exe.old` na baya, sunan zai zama `ccam.exe.old-<time>`. Nan take bayan haka, ccam yana sabunta gajerun umarnin da suke hard links. Sake gudanar da `install.ps1` yana aiki haka ma, ko da zaman Claude Code yana gudana daga tsohon binary, kuma yana buga `OK 2 shortcuts now run the new ccam` idan ya sabunta gajerun umarnin da suke hard links.

**Homebrew.** `ccam update` yana bar wa Homebrew sabunta ccam da Homebrew ya girka. Ka sabunta shi da:

```sh
brew upgrade ccam
```

**Kunshin Debian da Ubuntu.** `ccam update` ba ya maye gurbin `/usr/bin/ccam` da apt ya girka; maimakon haka yana buga waɗannan matakan. Sauke sabon `ccam_<version>_linux_amd64.deb` daga [shafin saki](https://github.com/jhyunwoo/ccam/releases), sannan ka girka shi a kan tsohon:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Cire ccam

`ccam uninstall` yana cire ccam da duk abin da ya ƙirƙira. Da farko yana lissafa abin da za a cire, sannan ya tambaye ka:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` yana nuna wannan jerin ne kawai, ba ya cire komai. Idan ka gudanar da `ccam uninstall` ba tare da shi ba, ga abin da zai yi:

- Yana cire kowane asusu kamar yadda `ccam remove` ke yi. Idan asusun yana cikin foldojin ccam, ccam yana fara fitar da shi daga shiga, sannan ya goge shi tare da foldarsa, har da tarihin tattaunawarsa da saitunansa.
- Foldar `~/.claude` da ka [shigo da ita](/docs/commands) tana nan a inda take, don `claude` kai tsaye ya ci gaba da amfani da ita. Idan tana cikin rukuni, za ta sake samun kwafin duk abin da take rabawa. Layin matsayi na ccam da ke cikin `settings.json` ɗinta zai koma layin matsayin da ccam ya naɗe, idan akwai shi. Idan tana da plugin ɗin ccam, ccam zai buga umarnin `/plugin uninstall` da za ka gudanar a Claude Code.
- Yana goge gajerun umarni, `~/.config/ccam`, `~/.local/share/ccam` (tare da sharar ccam) da `~/.local/state/ccam`, sannan daga ƙarshe umarnin `ccam` kansa.

ccam ba zai yi wannan ba yayin da wani asusu ke aiki; ka fara rufe zaman Claude Code nasa. `/usr/bin/ccam` da apt ya girka yana nan; ka cire shi daga baya da `sudo apt remove ccam`. Wanda Homebrew ya girka shi ma yana nan: `brew uninstall ccam`. A Windows shirin da ke gudana ba zai iya goge kansa ba, don haka `ccam uninstall` yana ƙarewa da buga umarnin `Remove-Item` na `ccam.exe`.
