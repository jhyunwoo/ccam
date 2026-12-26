---
title: "ccam-ஐ நிறுவுதல்"
metaTitle: "Linux, macOS, Windows-இல் ccam-ஐ நிறுவுதல்"
description: "Linux, macOS, Windows-இல் ccam-ஐ ஒரே கட்டளை, Homebrew, .deb அல்லது go install மூலம் நிறுவி, ccam update-ஆல் புதுப்பியுங்கள். முதலில் Claude Code தேவை."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam, Claude Code-ஐத் தொடங்கி வைக்கும் கருவி. அதனால் முதலில் [Claude Code](https://docs.claude.com/en/docs/claude-code/overview)-ஐ நிறுவி, `claude --version` வேலை செய்கிறதா என்று பாருங்கள்.

Linux அல்லது macOS-இல் டெர்மினலைத் திறந்து இதை இயக்குங்கள்:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

இந்த ஸ்கிரிப்ட் உங்கள் கணினிக்கு ஏற்ற வெளியீட்டைப் பதிவிறக்கி, அதன் SHA-256 checksum-ஐச் சரிபார்த்து, `ccam`-ஐ `~/.local/bin`-இல் வைக்கும். பின்னர் நீங்கள் தேர்ந்தெடுக்கும் `ccwork` போன்ற குறுக்குவழிக் கட்டளைகளையும் ccam இதே கோப்புறையில்தான் உருவாக்கும். இந்தக் கோப்புறை உங்கள் `PATH`-இல் இல்லையென்றால், `~/.bashrc` அல்லது `~/.zshrc`-இல் சேர்க்க வேண்டிய வரியை ஸ்கிரிப்ட் அச்சிடும்.

Windows-இல் PowerShell-ஐத் திறந்து இதை இயக்குங்கள்:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

இந்த ஸ்கிரிப்ட் `ccam_windows_<arch>.zip`-ஐப் பதிவிறக்கி, அதன் SHA-256 checksum-ஐச் சரிபார்த்து, `ccam.exe`-ஐ `%USERPROFILE%\.local\bin`-இல் வைக்கும். Claude Code-இன் நிறுவியும் `claude.exe`-ஐ இதே கோப்புறையில்தான் வைக்கிறது. இந்தக் கோப்புறை உங்கள் பயனர் `PATH`-இல் இன்னும் இல்லையென்றால் ஸ்கிரிப்ட் அதைச் சேர்க்கும்; `%USERPROFILE%\bin` போல ஏற்கெனவே உள்ள பதிவுகளைத் தொடாது. முடிந்ததும் புதிய டெர்மினலைத் திறங்கள்.

## ஆதரிக்கப்படும் இயங்குதளங்கள்

- x86-64, ARM64 கணினிகளில் Linux: Ubuntu, Debian, Fedora, Arch, Alpine, பிற distributions. இதன் binary static ஆனது; வேறு எதையும் சார்ந்திருக்காது.
- Apple silicon, Intel கணினிகளில் macOS.
- x86-64, ARM64 கணினிகளில் Windows 10, 11; PowerShell, Windows Terminal அல்லது Git Bash-இல்:
  - பகிரப்பட்ட கோப்புறைகள் Developer Mode இல்லாமலே வேலை செய்யும்.
  - பகிரப்பட்ட கோப்புகளுக்கு (`settings.json`, `CLAUDE.md`, `history.jsonl`) Developer Mode (Settings > System > For developers) தேவை: Windows-இல் கோப்புகளுக்கு இணைப்பு (link) உருவாக்க அந்த mode அல்லது administrator உரிமை வேண்டும். [Windows-இல் பகிர்தல்](/features/share#on-windows) பகுதியைப் பாருங்கள்.
  - Developer Mode இல்லையென்றால், முதல் `ccam add` MCP சர்வர்களையும் நீட்டிப்புகளையும் மட்டும் பகிரும் `default` குழுவை உருவாக்கும்; Developer Mode-ஐ இயக்கத்தில் வைத்த பிறகு மீதியை எப்படிச் சேர்ப்பது என்றும் சொல்லும்.
- WSL-க்குள், மற்ற Linux கணினிகளில் போலவே ccam வேலை செய்யும்.

## நிறுவ வேறு வழிகள்

**Homebrew.** macOS, Linux-இல்:

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork` போன்ற குறுக்குவழிகள் அப்போதும் `~/.local/bin`-இல்தான் உருவாகும்; அதனால் அந்தக் கோப்புறை உங்கள் `PATH`-இல் இருக்க வேண்டும். `brew upgrade`-க்குப் பிறகும் அவை தொடர்ந்து வேலை செய்யும்.

**Debian, Ubuntu தொகுப்பு.** [வெளியீடுகள் பக்கத்திலிருந்து](https://github.com/jhyunwoo/ccam/releases) `ccam_<version>_linux_amd64.deb`-ஐப் பதிவிறக்கி நிறுவுங்கள்:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

இந்தத் தொகுப்பு `/usr/bin/ccam`-ஐ நிறுவும்.

**மூலக் குறியீட்டிலிருந்து.** Go 1.26 அல்லது அதற்குப் புதிய பதிப்பு இருந்தால்:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

ஒரு release tag-ஐ (`@latest` அல்லது `@vX.Y.Z`) நிறுவினால், ccam அந்தப் பதிப்பைக் காட்டும்; `ccam update`-உம் டாஷ்போர்டு தரும் புதுப்பிப்பும் வேலை செய்யும். `@main`-இலிருந்தோ, tag-க்குப் பிறகு commits உள்ள local checkout-இலிருந்தோ build செய்தால் பதிப்பு `dev` என்று காட்டும்; `--version` கொடுக்காவிட்டால் `ccam update` அதைப் புதுப்பிக்க மறுக்கும்.

**குறிப்பிட்ட பதிப்பு.** `CCAM_VERSION`-ஐ அமையுங்கள்:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Shell-க்கான தானியங்கி நிரப்புதல்

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

கணக்குப் பெயர்கள் உட்பட, `ccam`-இன் எல்லாக் கட்டளைகளையும் options-ஐயும் இது தானாக நிரப்பும்.

## Claude Code-க்கான plugin

ccam-ஐ முழுமையாகப் பயன்படுத்த ccam plugin-ஐ நிறுவுங்கள். பயன்பாட்டு வரம்பில் வரும் அறிவிப்பு, வரம்புப் பதிவு, `/ccam:switch`, [தானியங்கிக் கணக்கு மாற்றம்](/features/auto-switch), Claude [`ccam agent`](/features/agent)-ஐப் பயன்படுத்துவது ஆகிய எல்லாவற்றுக்கும் இந்த plugin தேவை. ccam-ஐப் பயன்படுத்த Claude Code-க்கே இது கற்றுக்கொடுக்கும்: எந்தக் கணக்கில் இடம் மீதமுள்ளது என்று பார்க்க, `ccam pick` கொண்டு வெவ்வேறு கணக்குகளில் இணையாக `claude -p` workers-ஐத் தொடங்க, ஒரு skill அல்லது MCP சர்வர் ஏன் காணவில்லை என்று `ccam ext` கொண்டு விளக்க. Claude Code-க்குள் இதை நிறுவுங்கள்:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

இது சேர்ப்பவை:

- உள்நுழையும் அல்லது கோப்புகளை நகர்த்தும் கட்டளைகளைப் பரிந்துரைக்கும், ஆனால் அவற்றைத் தானே இயக்காத ஒரு skill;
- `/ccam:usage`, `/ccam:ext`, `/ccam:switch` கட்டளைகள்;
- `/ccam:agent-driven-development` skill: இது ஒரு திட்டத்தின் பணிகளையும் அவற்றின் மதிப்பாய்வுகளையும் [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) வழியாக இயக்கும்; அதனால் திட்டத்தின் பயன்பாடு உங்கள் மற்ற கணக்குகளில் விழும் (plugin ஏற்கெனவே இருந்தால், [புதுப்பியுங்கள்](/docs/skills#3-update-or-remove));
- இரண்டு hooks ([விவரம்](/features/next#inside-claude-code)). ஓர் அமர்வு பயன்பாட்டு வரம்பில் நின்றால், முதல் hook டெர்மினலில் அறிவிப்பைக் காட்டும்; Linux, macOS-இல் [`auto_switch`](/features/auto-switch) இயக்கத்தில் இருந்தால், அதன் பிறகு ccam அந்த அமர்வை இடம் உள்ள வேறொரு கணக்குக்கு நகர்த்தும். இரண்டாவது hook, `/ccam:switch [account]` மூலம் உரையாடலை வேறொரு கணக்கிடம் ஒப்படைக்க உதவும்.

இந்த hooks `ccam`-ஐ இயக்குவதால், Claude Code பார்க்கும் `PATH`-இல் ccam இருக்க வேண்டும். plugin-ஐ ஒருமுறை நிறுவினால் போதும்: `default` குழுவைப் போல, ஒரு குழு வழியாக நீட்டிப்புகளையும் `settings.json`-ஐயும் பகிரும் எல்லாக் கணக்குகளும் அதை ஏற்றும். எந்தெந்தக் கணக்குகள் அதை ஏற்றுகின்றன என்று `ccam ext` காட்டும்.

[Skills-உம் plugins-உம்](/docs/skills) பக்கம் ஒவ்வொரு skill-ஐயும் கட்டளையையும் விளக்குகிறது: அது என்ன செய்யும், எப்போது பயன்படுத்த வேண்டும், Claude-இடம் என்ன சொல்ல வேண்டும்.

## Agents pane

`ccam-agents` plugin, உரையாடலின் பக்கத்தில் ஒரு pane-ஐச் சேர்க்கும். இந்த அமர்வுக்காக யார் வேலை செய்கிறார்கள் என்பதை அது, தொடங்கிய வரிசையிலேயே ஒரே tree-ஆகக் காட்டும். முதல் வரி முதன்மை அமர்வு: ஒரு [`ccam agent`](/features/agent#watching-agents) இயக்கம் அதன் கணக்கைக் குறிப்பிட்டதும் அந்தக் கணக்கும், `working` அல்லது `idle` என்பதும், இயக்கங்களின் எண்ணிக்கை நிலை வாரியாகவும் அதில் இருக்கும். அதன் கீழே இந்த அமர்வு தொடங்கிய `ccam agent` இயக்கங்களும் Claude Code-இன் சொந்த subagents-உம் (Agent tool) வரும். ஒவ்வொன்றிலும் அதன் நிலை (இயங்கும்போது ஒரு spinner, பிறகு `✓` முடிந்தது, `✗` தோல்வி, `■` நிறுத்தப்பட்டது), ccam agent-க்கு அதன் கணக்கு, எவ்வளவு நேரமாக இயங்குகிறது, அதன் பணி ஆகியவை இருக்கும். ஒரு இயக்கத்துக்குப் பின் தொடரும் இயக்கம், அதாவது பயன்பாட்டு வரம்பில் வேறொரு கணக்காகவோ `--resume` வழியாகவோ தொடரும் இயக்கம், தான் தொடரும் இயக்கத்தின் கீழ் தொங்கும். வரம்பில் தொடர்ந்த இயக்கம் `↪` காட்டும்; அதன் தொடர்ச்சிக்கு `after limit` என்ற தலைப்பும் புதிய கணக்கும் இருக்கும்; resume `↻` என்று குறிக்கப்படும். அகலமான pane-இல், ஒவ்வொரு வரிசையிலும் பொதுவான அச்சில் ஒரு நேர bar-உம் இருக்கும். வரிசைகளைவிட முடிந்த இயக்கங்கள் அதிகமானால், பழையவை `… <n> earlier finished` என்று மடிக்கப்படும். இரு வகையில் எந்த இயக்கம் இயங்கினாலும் நிலை வரியில் `ccam: <n> agent(s) running` என்று தெரியும். Claude Code-க்குள் இதை நிறுவுங்கள்:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

இதற்கு mods-ஐ இயக்கும் Claude Code பதிப்பும் (2.1.336-இல் சோதிக்கப்பட்டது) `PATH`-இல் `ccam`-உம் தேவை. பழைய ccam இருந்தால் pane `This needs a newer ccam: run ccam update.` என்று சொல்லும்; `PATH`-இல் `ccam` இல்லையென்றால் `ccam was not found on the PATH.` என்று சொல்லும். இந்த அமர்வின் முதல் இயக்கத்தின்போது (இரு வகையில் எதுவானாலும்) மட்டும், டெர்மினல் குறைந்தது 144 columns அகலமாக இருந்தால், pane தானாகத் திறக்கும். எந்த அகலத்திலும் `/ccam-agents` அதைத் திறக்கும். இந்த அமர்வின் இயக்கங்களை மட்டுமே அது காட்டும்: [`auto_switch`](/features/auto-switch), relay போல வேறொரு process-க்கு நகர்ந்த அமர்வின் agents தெரியாது; teammates-உம் workflow agents-உம் தெரியாது. Claude Code subagent-இன் வரிசை Claude Code process இருக்கும்வரை இருக்கும்; அதனால் `/clear` அதை வைத்திருக்கும், Claude Code-ஐ மீண்டும் தொடங்கினால் அது மறையும்.

## நிறுவலைச் சரிபார்த்தல்

```sh
ccam version
ccam doctor
```

Claude Code கிடைக்கிறதா, ஒவ்வொரு கணக்குக் கோப்புறையும் இணைப்பும் உள்நுழைவும் சரியாக உள்ளனவா என்று `ccam doctor` சரிபார்க்கும். அடுத்து [முதல் முறை அமைத்தல்](/docs/quick-start) பக்கத்துக்குச் செல்லுங்கள்.

## புதுப்பித்தல்

```sh
ccam update --check
ccam update
```

புதிய வெளியீடு உள்ளதா என்பதை மட்டும் `ccam update --check` சொல்லும். `ccam update` உங்கள் கணினிக்கான வெளியீட்டைப் பதிவிறக்கி, அதன் SHA-256 checksum-ஐ அந்த வெளியீட்டின் `checksums.txt`-உடன் ஒப்பிட்டுச் சரிபார்த்து, பிறகு `ccam` கோப்பை ஒரே படியில் மாற்றும். checksum பொருந்தாவிட்டால் எதுவும் மாறாது. `ccwork` போன்ற குறுக்குவழிகள் ccam-க்கான இணைப்புகள் என்பதால், அவை உடனே புதிய பதிப்பை இயக்கும்.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

டாஷ்போர்டும் (டெர்மினலில் arguments இல்லாமல் `ccam`) ஒவ்வொரு முறை திறக்கும்போதும் புதிய வெளியீட்டைத் தேடும்; ஒன்று இருந்தால் அதை நிறுவ முன்வரும்: `U`-ஐ அழுத்தி உறுதிசெய்யுங்கள். வேறு எந்தக் கட்டளையும் புதுப்பிப்புகளைத் தேடாது; உங்களைக் கேட்காமல் ccam தன்னைப் புதுப்பித்துக்கொள்ளாது. பழைய வெளியீடு உட்பட, குறிப்பிட்ட ஒரு வெளியீட்டை நிறுவ `--version` கொடுங்கள். எதையும் மாற்றாமல், எது பதிவிறக்கப்படும், எது மாற்றப்படும் என்பதை `ccam --dry-run update` காட்டும்.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

நிறுவல் ஸ்கிரிப்டை மீண்டும் இயக்கினாலும் `~/.local/bin`-இல் உள்ள நகல் புதுப்பிக்கப்படும். ஒரு release tag-இலிருந்து `go install` மூலம் ccam-ஐ build செய்திருந்தால், `ccam update`-ஐ இயக்கலாம், அல்லது அதே `go install` கட்டளையை மீண்டும் இயக்கலாம்.

**Windows.** `ccam update` Windows-க்கான `.zip`-ஐப் பதிவிறக்கும். Windows-இல் இயங்கிக்கொண்டிருக்கும் நிரலை மாற்ற முடியாது. அதனால் ccam பழைய binary-இன் பெயரை `ccam.exe.old` என்று மாற்றும்; அடுத்த புதுப்பிப்பு அதை நீக்கும். முந்தைய `ccam.exe.old`-இலிருந்து ஓர் அமர்வு இன்னும் இயங்கிக்கொண்டிருந்தால், பெயர் `ccam.exe.old-<time>` ஆக இருக்கும். hard link ஆக உள்ள குறுக்குவழிகளையும் உடனே புதுப்பிக்கும். பழைய binary-இலிருந்து ஒரு Claude Code அமர்வு இன்னும் இயங்கிக்கொண்டிருந்தாலும், `install.ps1`-ஐ மீண்டும் இயக்கினால் இதே மாதிரி நடக்கும்; hard link குறுக்குவழிகளைப் புதுப்பிக்கும்போது `OK 2 shortcuts now run the new ccam` என்று அச்சிடும்.

**Homebrew.** Homebrew நிறுவிய ccam-ஐ `ccam update` மாற்றாது; அதை Homebrew-இடமே விட்டுவிடும். அதை இப்படிப் புதுப்பியுங்கள்:

```sh
brew upgrade ccam
```

**Debian, Ubuntu தொகுப்பு.** apt நிறுவிய `/usr/bin/ccam`-ஐ `ccam update` மாற்றாது; அதற்குப் பதிலாக இந்தப் படிகளை அச்சிடும். [வெளியீடுகள் பக்கத்திலிருந்து](https://github.com/jhyunwoo/ccam/releases) புதிய `ccam_<version>_linux_amd64.deb`-ஐப் பதிவிறக்கி, பழையதன் மேலேயே நிறுவுங்கள்:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## நிறுவலை நீக்குதல்

`ccam uninstall`, ccam-ஐயும் அது உருவாக்கிய எல்லாவற்றையும் நீக்கும். எவையெல்லாம் நீக்கப்படும் என்று முதலில் பட்டியலிட்டு, உங்களிடம் கேட்கும்:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` அந்தப் பட்டியலை மட்டும் காட்டும், எதையும் நீக்காது. dry run இல்லாமல் இயக்கினால், `ccam uninstall` இவற்றைச் செய்யும்:

- `ccam remove` செய்வது போலவே ஒவ்வொரு கணக்கும் நீக்கப்படும். ccam-இன் கோப்புறைகளில் உள்ள கணக்கு முதலில் வெளியேற்றப்பட்டு, அதன் கோப்புறையோடு நீக்கப்படும்; அதன் உரையாடல் வரலாறும் அமைப்புகளும்கூட அழியும்.
- நீங்கள் [இறக்குமதி செய்த](/docs/commands) `~/.claude` கோப்புறை, வெறும் `claude`-க்காக இருக்கும் இடத்திலேயே இருக்கும். அது ஒரு குழுவில் இருந்தால், தான் பகிர்ந்த எல்லாவற்றின் நகலும் அதற்குத் திரும்பக் கிடைக்கும். ccam முன்பு சுற்றிய (wrap செய்த) நிலை வரி ஒன்று இருந்தால், அதன் `settings.json`-இல் உள்ள ccam நிலை வரி விலகி, அந்தப் பழைய நிலை வரி திரும்ப வரும். அதில் ccam plugin இருந்தால், Claude Code-இல் இயக்க வேண்டிய `/plugin uninstall` கட்டளையை ccam அச்சிடும்.
- குறுக்குவழிக் கட்டளைகள், `~/.config/ccam`, `~/.local/share/ccam` (ccam-இன் குப்பைக் கோப்புறையுடன்), `~/.local/state/ccam` ஆகியவை நீக்கப்படும்; கடைசியாக `ccam` கட்டளையும் நீக்கப்படும்.

ஏதாவது ஒரு கணக்கு இயங்கிக்கொண்டிருந்தால் ccam மறுக்கும்; முதலில் அதன் Claude Code அமர்வுகளை மூடுங்கள். apt நிறுவிய `/usr/bin/ccam` அப்படியே இருக்கும்; பிறகு `sudo apt remove ccam` கொண்டு அதை நீக்குங்கள். Homebrew நிறுவிய ccam-உம் அப்படியே இருக்கும்: `brew uninstall ccam` இயக்குங்கள். Windows-இல் இயங்கும் நிரல் தன்னைத் தானே நீக்க முடியாது. அதனால் `ccam uninstall` இறுதியில் `ccam.exe`-க்கான `Remove-Item` கட்டளையை அச்சிடும்.
