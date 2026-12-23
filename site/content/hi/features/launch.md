---
title: "अकाउंट स्विच करना"
description: "ccam <name>, अकाउंट के नंबर, ccwork जैसे शॉर्टकट या डैशबोर्ड से किसी भी अकाउंट से Claude Code शुरू करें। आर्ग्युमेंट बिना बदले claude तक पहुँचते हैं।"
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

अकाउंट बदलने के लिए Claude Code को उसी अकाउंट से शुरू करें जो आपको चाहिए: `ccam work` से, `ccam 2` से, `ccwork` जैसे शॉर्टकट से या डैशबोर्ड से। नाम के बाद आप जो भी लिखें, वह बिना बदले `claude` तक पहुँचता है। इसलिए जहाँ भी आप `claude` टाइप करते, वहाँ इसे इस्तेमाल करें: टर्मिनल में, स्क्रिप्ट में, या pipe से input देते समय। session जब तक चलता है, अपने अकाउंट पर ही रहता है। किसी बातचीत को दूसरे अकाउंट पर ले जाना हो, तो [सीमा पर काम जारी रखना](/features/next) देखें।

## इस्तेमाल कैसे करें

### अकाउंट शुरू करना

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` Claude Code को `work` अकाउंट से शुरू करता है, और `ccam 2` उस अकाउंट से जिसका नंबर `ccam list` में 2 है। `ccam run work`, `ccam work` का पूरा रूप है। नाम के बिना `ccam run` फ़ोल्डर का अकाउंट या डिफ़ॉल्ट अकाउंट शुरू करता है ([नीचे देखें](#without-an-account-name))। किसी अकाउंट का नाम `add`, `list`, `run` या `usage` जैसी ccam कमांड के नाम पर नहीं रखा जा सकता, इसलिए `ccam <word>` का मतलब कभी अस्पष्ट नहीं होता।

### Claude Code को आर्ग्युमेंट देना

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

अकाउंट के नाम के बाद वाले आर्ग्युमेंट ccam नहीं पढ़ता, बल्कि उन्हें उसी क्रम में `claude` को दे देता है। इसलिए `ccam work --resume`, `work` अकाउंट से `claude --resume` चलाता है, और `ccam work --help` Claude Code की help दिखाता है। नाम के बाद `--` लगाना ज़रूरी नहीं है। standard input, exit code और signals ठीक वैसे ही काम करते हैं जैसे `claude` के साथ, इसलिए आप pipe से input दे सकते हैं और इसे स्क्रिप्ट से भी चला सकते हैं।

ccam अपने विकल्प सिर्फ़ अकाउंट के नाम से पहले पढ़ता है: `--dry-run` और `--fallback` (नीचे देखें); `--no-auto-switch`, जो `auto_switch` चालू होने पर [session को उसके अकाउंट पर रखता है](/features/auto-switch#keep-one-session-on-its-account); पहले आर्ग्युमेंट के रूप में `-v` या `--version`, जो `ccam <version>` प्रिंट करता है; और `-h` या `--help`, जो `ccam --help` या `ccam run --help` लिखने पर ccam की अपनी help दिखाता है। नाम के बाद आने वाला हर आर्ग्युमेंट, `--dry-run` और `--help` भी, Claude Code के लिए होता है।

### शॉर्टकट कमांड

शॉर्टकट किसी एक अकाउंट की अपनी अलग कमांड होती है, जैसे `work` के लिए `ccwork`। `ccam add` अकाउंट जोड़ते समय पूछता है कि शॉर्टकट बनाना है या नहीं, और बाद में `ccam shortcut` से भी शॉर्टकट जोड़ा जा सकता है:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

इसके बाद `ccwork --resume` वही करता है जो `ccam work --resume` करता है। शॉर्टकट का नाम बदलने, उसे हटाने और Windows पर शॉर्टकट के बारे में [शॉर्टकट कमांड](/features/shortcuts) में पढ़ें।

### डैशबोर्ड

बिना आर्ग्युमेंट के `ccam` चलाने पर, अगर standard input और output टर्मिनल हैं, तो [डैशबोर्ड](/features/dashboard) खुलता है; नहीं तो `ccam list` प्रिंट होता है। किसी अकाउंट पर जाएँ (arrow keys से या उसका नंबर टाइप करके) और उसे शुरू करने के लिए `Enter` दबाएँ। `n` सबसे ज़्यादा गुंजाइश वाला अकाउंट शुरू करता है, और `o` दबाने पर `--continue`, `--resume` या दूसरे आर्ग्युमेंट चुनने का विकल्प मिलता है। Claude Code शुरू होने से पहले डैशबोर्ड बंद हो जाता है, इसलिए टर्मिनल पहले ही अपनी सामान्य हालत में लौट आता है।

### अकाउंट के नाम के बिना

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

अगर पहला आर्ग्युमेंट `-` से शुरू होता है और ccam का अपना कोई flag नहीं है, तो ccam आपके लिए अकाउंट चुनता है और सारे आर्ग्युमेंट Claude Code को दे देता है। यह वह अकाउंट होता है जो [`ccam folder`](/features/folder) से मौजूदा फ़ोल्डर के लिए तय किया गया है। ऐसा कोई अकाउंट न हो, तो डिफ़ॉल्ट अकाउंट चलता है: जिसे आपने `ccam use` से तय किया है, या अगर आपने कोई तय नहीं किया, तो सबसे छोटे नंबर वाला अकाउंट ([विवरण](/docs/account-selection#starting-without-an-account-name))।

`ccam use work`, `work` को डिफ़ॉल्ट अकाउंट बनाता है। `ccam folder work ~/code/company` उस फ़ोल्डर और उसके अंदर के हर फ़ोल्डर के लिए `work` तय कर देता है, डिफ़ॉल्ट अकाउंट चाहे जो हो।

### लॉन्च पहले से देखना

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` वह कमांड प्रिंट करता है जो ccam चलाता, और Claude Code शुरू किए बिना बाहर निकल जाता है। इसे `ccam --dry-run work`, `ccam run --dry-run work` या `ccam --dry-run` (फ़ोल्डर के अकाउंट या डिफ़ॉल्ट अकाउंट के लिए) लिखा जा सकता है। `--dry-run` और `--fallback` किसी भी क्रम में आ सकते हैं।

dry run एक लाइन प्रिंट करता है, जिसे आप shell में, या Windows पर PowerShell में, पेस्ट कर सकते हैं। लाइन की शुरुआत में वे बदलाव होते हैं जो लॉन्च environment में करता है: `CLAUDE_CONFIG_DIR` और `CCAM_PROFILE` हमेशा; जो variable हटाया जाता है, उसके लिए `env -u <name>` (जैसे विरासत में मिला `CCAM_RELAY`); और [API key वाले अकाउंट](/features/api) के लिए उसका endpoint, उसका मॉडल और यह कि key कहाँ से आती है (`ANTHROPIC_API_KEY="$WORK_KEY"`)। key ख़ुद कभी नहीं दिखती:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

PowerShell वाली लाइन चलने के बाद variables को पहले जैसा कर देती है, जैसे shell में `VAR=x cmd` करता है। वह Claude Code को उसकी कमांड लाइन `Start-Process` से देती है, इसलिए Windows PowerShell 5.1 और PowerShell 7 उसे एक ही तरह चलाते हैं। अगर लॉन्च किसी variable को ख़ाली मान देता है, तो उसके नीचे `#` वाली एक लाइन बताती है कि 7.5 से पहले का PowerShell ऐसे variable को ख़ाली रखने की जगह हटा देता है। npm से इंस्टॉल हुए `claude.cmd` के लिए यह लाइन वही `cmd.exe` कमांड चलाती है जो लॉन्च इस्तेमाल करता ([नीचे देखें](#safety-and-edge-cases))। जिस आर्ग्युमेंट को लॉन्च वहाँ मना कर देता, उस पर dry run भी विफल होता है।

### सीमा पर फिर से चलाना

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` उन runs के लिए है जिनमें `-p` या `--print` हो। जब अकाउंट अपनी उपयोग सीमा तक पहुँच जाता है, तो ccam वही कमांड सबसे ज़्यादा गुंजाइश वाले लॉग इन अकाउंट से फिर चलाता है, और सिर्फ़ उसी run का output आगे देता है जो पूरा हुआ ([ccam कैसे तय करता है](/features/next#run-again-at-the-limit))। `-p` के बिना ccam रुक जाता है और `ccam next --auto --continue` चलाने को कहता है।

## यह कैसे काम करता है

ccam से लॉन्च करने पर Claude Code शुरू होने में लगभग 4 मिलीसेकंड ज़्यादा लगते हैं। ccam `~/.config/ccam/config.toml` पढ़ता है, अकाउंट ढूँढता है, अकाउंट फ़ोल्डर और उसके ग्रुप के बीच के लिंक जाँचता है, ग्रुप के MCP सर्वर जोड़ता है, session दर्ज करता है और फिर ख़ुद को `claude` से बदल देता है। उस समय `CLAUDE_CONFIG_DIR` में अकाउंट फ़ोल्डर होता है और `CCAM_PROFILE` में अकाउंट का नाम। जब तक आप `relay` या [`auto_switch`](/features/auto-switch) चालू न करें, ccam का कोई हिस्सा चलता नहीं रहता। हर चरण का ब्योरा [ccam कैसे काम करता है](/docs/how-it-works#starting-claude-code) में है।

### Remote Control

`ccam work rc` (या `ccam work remote-control`) `work` अकाउंट से Claude Code का Remote Control शुरू करता है। Remote Control sessions MCP सर्वर सिर्फ़ अकाउंट की `.claude.json` से पढ़ते हैं। इसलिए अगर अकाउंट MCP सर्वर साझा करता है, तो ccam पहले पूछता है कि उन्हें वहाँ कॉपी करना है या नहीं ([ccam के साथ Remote Control इस्तेमाल करना](/guides/remote-control))।

## सुरक्षा और विशेष स्थितियाँ

- अगर shell में `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` या `ANTHROPIC_AUTH_TOKEN` सेट है, तो Claude Code अकाउंट के अपने लॉगिन की जगह वह key या token इस्तेमाल कर सकता है। इसलिए ccam शुरू करने से पहले standard error पर चेतावनी देता है (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`)। ccam इन variables को सिर्फ़ पढ़ता है; [API key वाले अकाउंट](/features/api) के लिए वह इन्हें ख़ाली कर देता है।
- अनजान नाम या नंबर देने पर ccam `no account "<name>"` कहकर रुक जाता है और `ccam list` देखने को कहता है। अगर एक भी अकाउंट नहीं है, तो ccam `ccam add <name>` से अकाउंट जोड़ने को कहता है।
- अगर कोई साझा पाथ साधारण फ़ाइल बन गया है या उसका लिंक ग़लत जगह जाता है, तो ccam `stopped because of share link problems:` कहकर रुक जाता है, गड़बड़ियों की सूची दिखाता है और `ccam doctor --fix` चलाने को कहता है। लॉन्च के दौरान ccam कोई डेटा इधर-उधर नहीं करता।
- अगर उसी फ़ोल्डर में कोई दूसरा Claude Code session चल रहा है जो इस अकाउंट के साथ बातचीत का इतिहास साझा करता है (यानी उसी ग्रुप में है), तो ccam चेतावनी देता है कि इतिहास आपस में मिल सकता है, और पूछता है `Run anyway? [y/N]`। फ़ोल्डर की तुलना symbolic links को resolve करके होती है। टर्मिनल न हो (`/dev/null` से आने वाला standard input भी टर्मिनल नहीं माना जाता), या कमांड background job से चली हो, तो ccam चेतावनी दिखाकर आगे बढ़ जाता है। नया `-p` run अपनी अलग बातचीत शुरू करता है, इसलिए उसे चेतावनी नहीं मिलती। `--version`, `--help` और कोई बातचीत न खोलने वाली subcommands (जैसे `mcp`, `auth` या `plugin`) पर यह जाँच होती ही नहीं।
- `--dry-run` MCP sync, नए सर्वर की सूचना, `mcp list` वाला नोट, इतिहास की जाँच, session का निशान, टर्मिनल का शीर्षक और आख़िरी इस्तेमाल का समय छोड़ देता है, और exec नहीं करता। फिर भी वह साझा लिंक जाँचता है, और कोई लिंक ग़ायब हो, तो उसे वैसे ही बना देता है जैसे सामान्य लॉन्च बनाता।
- अगर `work` पहले से चल रहा है, तो `ccam work rc` `.claude.json` को नहीं छूता, यह बात बता देता है और ग्रुप के सर्वरों के बिना Remote Control शुरू करता है। सर्वर कॉपी करने हों, तो session बंद होने के बाद इसे फिर से चलाएँ। `--dry-run` के साथ यह संदेश तो प्रिंट करता है, पर न कुछ पूछता है, न कॉपी करता है।
- `mcp_strategy = "sync"` होने पर अगर sync विफल हो जाए, तो ccam `ccam: MCP sync failed (launching anyway): …` प्रिंट करता है और Claude Code उन्हीं सर्वरों के साथ शुरू होता है जो उसके पास पहले से थे।
- Windows पर npm से इंस्टॉल हुआ `claude.cmd` `cmd.exe` में चलता है, और ccam उसका पूरा पाथ और हर आर्ग्युमेंट quotes में देता है, ताकि `cmd.exe` इनमें से किसी को अपना syntax (`&`, `%PATH%`) न समझे। जिस आर्ग्युमेंट में line break हो, वह इस तरह नहीं दिया जा सकता, इसलिए ccam उसे मना कर देता है और native Claude Code इंस्टॉल करने की सलाह देता है।

## संबंधित

- [शॉर्टकट कमांड](/features/shortcuts)
- [फ़ोल्डर के हिसाब से अकाउंट](/features/folder)
- [डैशबोर्ड](/features/dashboard)
- [ccam कैसे काम करता है](/docs/how-it-works)
- [ccam के साथ Remote Control इस्तेमाल करना](/guides/remote-control)
- [कमांड संदर्भ](/docs/commands)
