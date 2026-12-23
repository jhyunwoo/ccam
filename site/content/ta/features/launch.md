---
title: "கணக்குகளுக்கு இடையே மாறுதல்"
description: "ccam <name>, எண், ccwork போன்ற குறுக்குவழி அல்லது டாஷ்போர்டு மூலம் எந்தக் கணக்கிலும் Claude Code-ஐத் தொடங்கலாம். arguments அப்படியே claude-க்குச் செல்லும்."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

கணக்கு மாற, நீங்கள் விரும்பும் கணக்கில் Claude Code-ஐத் தொடங்கினால் போதும்: `ccam work`, `ccam 2`, `ccwork` போன்ற குறுக்குவழி, அல்லது டாஷ்போர்டு. பெயருக்குப் பின் வருவதெல்லாம் மாற்றமின்றி `claude`-க்குச் செல்லும். அதனால் `claude` என்று தட்டச்சு செய்யும் எல்லா இடங்களிலும் இதைப் பயன்படுத்தலாம்: டெர்மினலில், ஸ்கிரிப்டில், pipe வழியாக உள்ளீடு தரும்போது. ஓர் அமர்வு முடியும் வரை அதே கணக்கில்தான் இருக்கும்; ஓர் உரையாடலை வேறொரு கணக்குக்குக் கொண்டுசெல்ல [வரம்பை எட்டியதும் தொடர்தல்](/features/next) பாருங்கள்.

## பயன்படுத்தும் முறை

### ஒரு கணக்கைத் தொடங்குதல்

```sh
ccam work
ccam 2
ccam run work
```

`ccam work`, `work` கணக்கில் Claude Code-ஐத் தொடங்கும்; `ccam 2`, `ccam list`-இல் 2 என்ற எண் உள்ள கணக்கைத் தொடங்கும். `ccam run work` என்பது `ccam work`-இன் நீண்ட வடிவம். பெயர் இல்லாத `ccam run`, அந்தக் கோப்புறைக்குரிய கணக்கையோ இயல்புநிலைக் கணக்கையோ தொடங்கும் ([கீழே](#without-an-account-name)). `add`, `list`, `run`, `usage` போன்ற ccam கட்டளைப் பெயர்களைக் கணக்குக்கு வைக்க முடியாது; அதனால் `ccam <word>` எதைக் குறிக்கிறது என்பதில் குழப்பம் வராது.

### Claude Code-க்கு arguments அனுப்புதல்

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

கணக்குப் பெயருக்குப் பின் உள்ள arguments-ஐ ccam படிப்பதில்லை; அதே வரிசையில் `claude`-க்கு அனுப்பிவிடும். அதனால் `ccam work --resume`, `work` கணக்கில் `claude --resume`-ஐ இயக்கும்; `ccam work --help` Claude Code-இன் உதவியைக் காட்டும். பெயருக்குப் பின் `--` போடுவது கட்டாயமில்லை. standard input, வெளியேறும் குறியீடு, signals எல்லாம் `claude`-ஐ நேரடியாக இயக்கும்போது இருப்பது போலவே இருக்கும்; அதனால் pipe வழியாக உள்ளீடு தரலாம், ஸ்கிரிப்டுகளிலிருந்தும் இயக்கலாம்.

ccam தன் சொந்த options-ஐக் கணக்குப் பெயருக்கு முன் மட்டுமே படிக்கும்: `--dry-run`, `--fallback` (கீழே விளக்கம்), `auto_switch` இயக்கத்தில் இருக்கும்போது [அமர்வை அதன் கணக்கிலேயே வைத்திருக்கும்](/features/auto-switch#keep-one-session-on-its-account) `--no-auto-switch`, முதல் argument ஆக வரும் `-v` அல்லது `--version` (`ccam <version>`-ஐ அச்சிடும்), `-h` அல்லது `--help` (`ccam --help` அல்லது `ccam run --help` என்று கொடுத்தால் ccam-இன் உதவியைக் காட்டும்). பெயருக்குப் பின் வரும் ஒவ்வொரு argument-உம், `--dry-run`, `--help` உட்பட, Claude Code-க்கே உரியது.

### குறுக்குவழிக் கட்டளைகள்

குறுக்குவழி என்பது ஒரு கணக்குக்கென உள்ள தனிக் கட்டளை; எடுத்துக்காட்டாக `work`-க்கு `ccwork`. `ccam add` ஒன்றை உருவாக்கவா என்று கேட்கும்; பின்னர் `ccam shortcut` கொண்டும் சேர்க்கலாம்:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

அதன் பிறகு `ccam work --resume` செய்வதையே `ccwork --resume`-உம் செய்யும். பெயர் மாற்றுவது, நீக்குவது, Windows பற்றிய விவரங்கள் [குறுக்குவழிக் கட்டளைகள்](/features/shortcuts) பக்கத்தில் உள்ளன.

### டாஷ்போர்டு

standard input-உம் output-உம் டெர்மினலாக இருந்தால், arguments இல்லாத `ccam` [டாஷ்போர்டைத்](/features/dashboard) திறக்கும்; இல்லையென்றால் `ccam list`-ஐ அச்சிடும். ஒரு கணக்குக்குச் சென்று (அம்புக்குறி விசைகளால், அல்லது அதன் எண்ணைத் தட்டச்சு செய்து) `Enter` அழுத்தினால் அது தொடங்கும். `n` அதிக இடம் மீதமுள்ள கணக்கைத் தொடங்கும்; `o` அழுத்தினால் `--continue`, `--resume` அல்லது வேறு arguments-ஐத் தேர்ந்தெடுக்கலாம். Claude Code தொடங்கும் முன் டாஷ்போர்டு மூடிவிடும்; அதனால் டெர்மினல் முதலில் பழைய நிலைக்குத் திரும்பும்.

### கணக்குப் பெயர் இல்லாமல்

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

முதல் argument `-`-இல் தொடங்கி, ccam-இன் சொந்த flags-இல் ஒன்றாக இல்லாவிட்டால், ccam தானே ஒரு கணக்கைத் தேர்ந்தெடுத்து, எல்லா arguments-ஐயும் Claude Code-க்கு அனுப்பும். [`ccam folder`](/features/folder) கொண்டு இப்போதைய கோப்புறைக்கு அமைத்த கணக்கை எடுக்கும். அப்படி எதுவும் இல்லையென்றால் இயல்புநிலைக் கணக்கை எடுக்கும்: `ccam use` கொண்டு அமைத்த கணக்கு, அல்லது நீங்கள் எதையும் அமைக்காவிட்டால் மிகச் சிறிய எண் உள்ள கணக்கு ([விவரம்](/docs/account-selection#starting-without-an-account-name)).

`ccam use work`, `work`-ஐ இயல்புநிலைக் கணக்காக்கும். `ccam folder work ~/code/company`, இயல்புநிலைக் கணக்கு எதுவாக இருந்தாலும், அந்தக் கோப்புறைக்கும் அதன் கீழ் உள்ள எல்லாக் கோப்புறைகளுக்கும் `work`-ஐக் கணக்காக அமைக்கும்.

### தொடக்கத்தின் முன்னோட்டம்

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run`, ccam இயக்கப்போகும் கட்டளையை அச்சிட்டுவிட்டு, Claude Code-ஐத் தொடங்காமலே வெளியேறும். இதை `ccam --dry-run work`, `ccam run --dry-run work`, `ccam --dry-run` (கோப்புறைக்குரிய அல்லது இயல்புநிலைக் கணக்குக்கு) என்று பயன்படுத்தலாம்; `--dry-run`, `--fallback` இரண்டையும் எந்த வரிசையிலும் கொடுக்கலாம்.

dry run ஒரே ஒரு வரியை அச்சிடும்; அதை அப்படியே shell-இல் (Windows-இல் என்றால் PowerShell-இல்) ஒட்டி இயக்கலாம். தொடக்கம் சூழலில் (environment) மாற்றுபவை அந்த வரியின் முதலில் வரும்: `CLAUDE_CONFIG_DIR`, `CCAM_PROFILE` இரண்டும் எப்போதும்; நீக்கப்படும் மாறிக்கு (எடுத்துக்காட்டாக, ஏற்கெனவே சூழலில் இருக்கும் `CCAM_RELAY`) `env -u <name>`; [API key கணக்கு](/features/api) என்றால் அதன் endpoint, அதன் model, key எங்கிருந்து வருகிறது என்பது (`ANTHROPIC_API_KEY="$WORK_KEY"`). key-ஐ மட்டும் ஒருபோதும் அச்சிடாது:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

shell-இல் `VAR=x cmd` செய்வது போலவே, PowerShell வரியும் முடிந்ததும் மாறிகளைப் பழைய மதிப்புகளுக்குத் திருப்பிவைக்கும். Claude Code-க்கான கட்டளை வரியை `Start-Process` வழியாகக் கொடுப்பதால், Windows PowerShell 5.1-உம் PowerShell 7-உம் அதை ஒரே மாதிரி இயக்கும். ஒரு தொடக்கம் ஏதாவது ஒரு மாறியை வெற்று மதிப்புக்கு அமைத்தால், 7.5-க்கு முந்தைய PowerShell அப்படிப்பட்ட மாறியை நீக்கிவிடும் என்று அதன் கீழே ஒரு `#` வரி சொல்லும். npm நிறுவிய `claude.cmd` என்றால், தொடக்கம் பயன்படுத்தும் அதே `cmd.exe` கட்டளையை அந்த வரி இயக்கும் ([கீழே](#safety-and-edge-cases)); தொடக்கம் அங்கே மறுக்கும் argument இருந்தால், dry run-உம் தோல்வியடையும்.

### வரம்பை எட்டியதும் மீண்டும் இயக்குதல்

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` என்பது `-p` / `--print` இயக்கங்களுக்கானது. கணக்கு தன் பயன்பாட்டு வரம்பை எட்டினால், உள்நுழைந்துள்ள கணக்குகளில் அதிக இடம் மீதமுள்ள கணக்கில் ccam அதே கட்டளையை மீண்டும் இயக்கும்; முழுமையாக முடிந்த இயக்கத்தின் output-ஐ மட்டுமே வெளியே தரும் ([எப்படி முடிவுசெய்கிறது](/features/next#run-again-at-the-limit)). `-p` இல்லாவிட்டால், ccam நின்றுவிட்டு `ccam next --auto --continue`-ஐச் சுட்டிக்காட்டும்.

## இது எப்படி வேலை செய்கிறது

Claude Code தொடங்கும் முன் ccam சுமார் 4 ms மட்டுமே சேர்க்கும். ccam `~/.config/ccam/config.toml`-ஐப் படித்து, கணக்கைக் கண்டுபிடித்து, கணக்குக் கோப்புறைக்கும் அதன் குழுக்களுக்கும் இடையிலான இணைப்புகளைச் சரிபார்த்து, குழுவின் MCP சர்வர்களைச் சேர்த்து, அமர்வைப் பதிவுசெய்யும். பிறகு `CLAUDE_CONFIG_DIR`-ஐக் கணக்குக் கோப்புறையாகவும் `CCAM_PROFILE`-ஐக் கணக்கின் பெயராகவும் அமைத்து, தன்னை `claude`-ஆல் மாற்றிக்கொள்ளும். `relay`-ஐயோ [`auto_switch`](/features/auto-switch)-ஐயோ இயக்கத்தில் வைக்காவிட்டால், ccam-இன் எந்தப் பகுதியும் தொடர்ந்து இயங்காது. ஒவ்வொரு படியையும் [ccam எப்படி வேலை செய்கிறது](/docs/how-it-works#starting-claude-code) விளக்குகிறது.

### Remote Control

`ccam work rc` (அல்லது `ccam work remote-control`), `work` கணக்கில் Claude Code-இன் Remote Control-ஐத் தொடங்கும். Remote Control அமர்வுகள் MCP சர்வர்களைக் கணக்கின் `.claude.json`-இலிருந்து மட்டுமே படிக்கும். அதனால் கணக்கு MCP சர்வர்களைப் பகிர்ந்தால், முதலில் அவற்றை அங்கே நகலெடுக்கவா என்று ccam கேட்கும் ([ccam-உடன் Remote Control-ஐப் பயன்படுத்துதல்](/guides/remote-control)).

## பாதுகாப்பும் சிறப்புச் சூழல்களும்

- shell-இல் `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` அல்லது `ANTHROPIC_AUTH_TOKEN` அமைக்கப்பட்டிருந்தால், Claude Code கணக்கின் சொந்த உள்நுழைவுக்குப் பதிலாக அந்த key-ஐயோ token-ஐயோ பயன்படுத்தக்கூடும். அதனால் தொடங்கும் முன் ccam standard error-இல் எச்சரிக்கும் (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam இந்த மாறிகளைப் படிக்கும், மாற்றாது; [API key கணக்கு](/features/api) என்றால் அவற்றை அழித்துவிடும்.
- தெரியாத பெயரோ எண்ணோ கொடுத்தால் `no account "<name>"` என்று நின்று, `ccam list`-ஐச் சுட்டிக்காட்டும். ஒரு கணக்கும் இல்லையென்றால், `ccam add <name>` கொண்டு ஒன்றைச் சேர்க்கச் சொல்லும்.
- பகிரப்பட்ட பாதை ஒன்று சாதாரணக் கோப்பாக மாறியிருந்தாலோ தவறான இடத்தைச் சுட்டினாலோ, ccam `stopped because of share link problems:` என்று நின்று, சிக்கல்களைப் பட்டியலிட்டு, `ccam doctor --fix` இயக்கச் சொல்லும். தொடக்கத்தின்போது ccam எந்தத் தரவையும் நகர்த்தாது.
- இந்தக் கணக்குடன் உரையாடல் வரலாற்றைப் பகிரும் (அதே குழுவில் உள்ள) வேறொரு Claude Code அமர்வு அதே கோப்புறையில் இயங்கிக்கொண்டிருந்தால், வரலாறு கலந்துவிடக்கூடும் என்று ccam எச்சரித்து, `Run anyway? [y/N]` என்று கேட்கும். கோப்புறைகளை ஒப்பிடும் முன், ccam symbolic links-ஐப் பின்தொடர்ந்து உண்மையான பாதையைக் கண்டுபிடிக்கும். டெர்மினல் இல்லாவிட்டால் (standard input `/dev/null`-இலிருந்து வந்தாலும் டெர்மினல் இல்லை என்றே கருதப்படும்), அல்லது பின்னணி job-இலிருந்து இயக்கினால், எச்சரிக்கையை மட்டும் காட்டிவிட்டுத் தொடரும். புதிய `-p` இயக்கம் தனக்கென ஓர் உரையாடலைத் தொடங்குவதால் அதற்கு எச்சரிக்கை வராது. `--version`, `--help`, `mcp`, `auth`, `plugin` போல உரையாடலைத் திறக்காத subcommands-ஐ ccam சரிபார்ப்பதே இல்லை.
- `--dry-run` இவற்றைத் தவிர்க்கும்: MCP sync, புதிய சர்வர் அறிவிப்பு, `mcp list` குறிப்பு, வரலாற்றுச் சரிபார்ப்பு, அமர்வுக் குறிப்பான், டெர்மினல் தலைப்பு, கடைசிப் பயன்பாட்டு நேரம்; exec-உம் செய்யாது. இருந்தாலும் பகிர்வு இணைப்புகளைச் சரிபார்க்கும்; சாதாரணத் தொடக்கத்தைப் போலவே விடுபட்ட இணைப்பை உருவாக்கும்.
- `work` ஏற்கெனவே இயங்கிக்கொண்டிருக்கும்போது `ccam work rc` இயக்கினால், ccam `.claude.json`-ஐத் தொடாமல், அதைச் சொல்லிவிட்டு, குழுவின் சர்வர்கள் இல்லாமலே Remote Control-ஐத் தொடங்கும்; அவற்றை நகலெடுக்க, அமர்வு முடிந்த பிறகு மீண்டும் இயக்குங்கள். `--dry-run`-உடன் செய்தியை மட்டும் அச்சிடும்; எதையும் கேட்காது, நகலெடுக்காது.
- `mcp_strategy = "sync"` அமைத்திருக்கும்போது sync தோல்வியடைந்தால், `ccam: MCP sync failed (launching anyway): …` என்று அச்சிடும்; Claude Code ஏற்கெனவே இருந்த சர்வர்களுடன் தொடங்கும்.
- Windows-இல், npm நிறுவிய `claude.cmd` என்றால், அதன் முழுப் பாதையையும் ஒவ்வொரு argument-ஐயும் மேற்கோள் குறிகளுக்குள் வைத்து `cmd.exe`-இல் இயக்கும்; அதனால் அவற்றில் எதையும் (`&`, `%PATH%`) `cmd.exe` தன் சொந்த syntax ஆகப் படிக்காது. வரி முறிவு (line break) உள்ள argument-ஐ இப்படி அனுப்ப முடியாது; ccam அதை மறுத்து, native Claude Code-ஐ நிறுவும்படி அறிவுறுத்தும்.

## தொடர்புடைய பக்கங்கள்

- [குறுக்குவழிக் கட்டளைகள்](/features/shortcuts)
- [கோப்புறை வாரியான கணக்குகள்](/features/folder)
- [டாஷ்போர்டு](/features/dashboard)
- [ccam எப்படி வேலை செய்கிறது](/docs/how-it-works)
- [ccam-உடன் Remote Control-ஐப் பயன்படுத்துதல்](/guides/remote-control)
- [கட்டளைக் குறிப்பு](/docs/commands)
