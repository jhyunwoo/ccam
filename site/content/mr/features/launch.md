---
title: "खाते बदलणे"
description: "ccam <name>, खात्याचा क्रमांक, ccwork सारखा शॉर्टकट किंवा डॅशबोर्ड वापरून कोणत्याही खात्याने Claude Code सुरू करा. आर्ग्युमेंट्स जसेच्या तसे claude कडे जातात."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

खाते बदलायचे म्हणजे हव्या त्या खात्याने Claude Code सुरू करायचे: `ccam work`, `ccam 2`, `ccwork` सारखा शॉर्टकट, किंवा डॅशबोर्ड. नावानंतरचे सगळे जसेच्या तसे `claude` कडे जाते, त्यामुळे जिथे तुम्ही `claude` टाइप केले असते तिथे हे वापरा: टर्मिनलमध्ये, स्क्रिप्टमध्ये किंवा pipe ने इनपुट देताना. सत्र संपेपर्यंत ते त्याच खात्यावर राहते; संभाषण दुसऱ्या खात्यावर न्यायचे असेल तर [मर्यादेवर पुढे चालू ठेवणे](/features/next) पाहा.

## वापर

### खाते सुरू करणे

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` हे `work` खात्याने Claude Code सुरू करते, आणि `ccam 2` हे `ccam list` मध्ये क्रमांक 2 असलेले खाते सुरू करते. `ccam run work` हे `ccam work` चे लांब रूप आहे; नावाशिवाय `ccam run` चालवले तर फोल्डरचे खाते किंवा डीफॉल्ट खाते सुरू होते ([खाली](#without-an-account-name)). खात्याचे नाव `add`, `list`, `run` किंवा `usage` सारखे ccam कमांडचे नाव असू शकत नाही, त्यामुळे `ccam <word>` चा अर्थ कधीच संदिग्ध होत नाही.

### Claude Code ला आर्ग्युमेंट्स देणे

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam खात्याच्या नावानंतरचे आर्ग्युमेंट्स वाचत नाही. ते त्याच क्रमाने `claude` ला देते. त्यामुळे `ccam work --resume` हे `work` खात्याने `claude --resume` चालवते, आणि `ccam work --help` Claude Code ची मदत दाखवते. नावानंतर `--` लिहिणे ऐच्छिक आहे. standard input, exit code आणि signals `claude` सारखेच वागतात, म्हणून pipe ने इनपुट देता येते आणि स्क्रिप्टमधूनही चालवता येते.

ccam स्वतःचे पर्याय फक्त खात्याच्या नावाआधीच वाचते: `--dry-run` आणि `--fallback` (खाली पाहा), `auto_switch` चालू असताना [सत्र त्याच्याच खात्यावर ठेवणारा](/features/auto-switch#keep-one-session-on-its-account) `--no-auto-switch`, `ccam <version>` छापणारा `-v` किंवा `--version` (पहिला आर्ग्युमेंट म्हणून), आणि `ccam --help` किंवा `ccam run --help` प्रमाणे ccam ची मदत दाखवणारा `-h` किंवा `--help`. नावानंतरचा प्रत्येक आर्ग्युमेंट Claude Code चा असतो, `--dry-run` आणि `--help` सुद्धा.

### शॉर्टकट कमांड

शॉर्टकट म्हणजे एका खात्यासाठीची स्वतंत्र कमांड, उदाहरणार्थ `work` साठी `ccwork`. `ccam add` शॉर्टकट तयार करायचा का ते विचारते, आणि नंतर `ccam shortcut` ने तो जोडता येतो:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

मग `ccwork --resume` हे `ccam work --resume` सारखेच काम करते. शॉर्टकटचे नाव बदलणे, तो काढणे आणि Windows वरचे शॉर्टकट याबद्दल [शॉर्टकट कमांड](/features/shortcuts) पाहा.

### डॅशबोर्ड

standard input आणि output टर्मिनल असतील तर आर्ग्युमेंटशिवाय `ccam` चालवल्यावर [डॅशबोर्ड](/features/dashboard) उघडतो; नाहीतर ccam `ccam list` चा आउटपुट छापते. खात्यावर जा (बाणांच्या कळांनी, किंवा त्याचा क्रमांक टाइप करून) आणि ते सुरू करण्यासाठी `Enter` दाबा. `n` सर्वात जास्त जागा असलेले खाते सुरू करते, आणि `o` दाबल्यावर `--continue`, `--resume` किंवा इतर आर्ग्युमेंट्स देण्याचा पर्याय येतो. Claude Code सुरू होण्यापूर्वी डॅशबोर्ड बंद होतो, त्यामुळे टर्मिनल आधी पूर्वस्थितीत येतो.

### खात्याचे नाव न देता

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

पहिला आर्ग्युमेंट `-` ने सुरू होत असेल आणि तो ccam च्या स्वतःच्या पर्यायांपैकी नसेल, तर ccam स्वतः खाते निवडते आणि सगळे आर्ग्युमेंट्स Claude Code ला देते. [`ccam folder`](/features/folder) ने सध्याच्या फोल्डरसाठी खाते ठरवले असेल तर ccam ते खाते वापरते. नाहीतर ते डीफॉल्ट खाते वापरते: `ccam use` ने ठरवलेले खाते, किंवा तुम्ही ते ठरवले नसेल तर सर्वात लहान क्रमांकाचे खाते ([तपशील](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` हे `work` ला डीफॉल्ट खाते करते. `ccam folder work ~/code/company` हे त्या फोल्डरसाठी आणि त्याखालील प्रत्येक फोल्डरसाठी `work` खाते ठरवते, डीफॉल्ट खाते कोणतेही असो.

### सुरू करण्याआधी कमांड पाहणे

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` ccam चालवणार असलेली कमांड छापते, आणि Claude Code सुरू न करता बाहेर पडते. हे `ccam --dry-run work`, `ccam run --dry-run work` आणि `ccam --dry-run` (फोल्डरच्या खात्यासाठी किंवा डीफॉल्ट खात्यासाठी) या तिन्ही रूपांत चालते, आणि `--dry-run` व `--fallback` कोणत्याही क्रमाने देता येतात.

dry run शेलमध्ये (Windows वर PowerShell मध्ये) जशीच्या तशी पेस्ट करता येईल अशी एक ओळ छापतो. ओळीच्या सुरुवातीला Claude Code सुरू करताना environment मध्ये होणारे बदल असतात: `CLAUDE_CONFIG_DIR` आणि `CCAM_PROFILE` नेहमी; काढून टाकल्या जाणाऱ्या variable साठी `env -u <name>` (उदाहरणार्थ वारशाने आलेले `CCAM_RELAY`); आणि [API key खात्यासाठी](/features/api) त्याचा endpoint, त्याचे मॉडेल आणि key कुठून येते ते (`ANTHROPIC_API_KEY="$WORK_KEY"`). key स्वतः मात्र ccam कधीच छापत नाही:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

शेलमध्ये `VAR=x cmd` करते तसेच PowerShell ची ओळही काम झाल्यावर variables पूर्वीसारखे करते. ती Claude Code ला त्याची कमांड लाइन `Start-Process` मधून देते, त्यामुळे Windows PowerShell 5.1 आणि PowerShell 7 ती एकाच प्रकारे चालवतात. एखादा variable रिकाम्या मूल्यावर सेट होत असेल, तर ओळीखाली `#` ने सुरू होणारी आणखी एक ओळ येते: 7.5 पूर्वीचे PowerShell असा variable सेट न करता काढून टाकते, असे ती सांगते. npm ने इन्स्टॉल केलेल्या `claude.cmd` साठी ही ओळ प्रत्यक्ष सुरू करताना वापरली जाणारी `cmd.exe` कमांडच चालवते ([खाली](#safety-and-edge-cases)), आणि प्रत्यक्ष सुरू करताना नाकारला जाणारा आर्ग्युमेंट असेल, तर dry run सुद्धा अयशस्वी होतो.

### मर्यादेवर पुन्हा चालवणे

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` हे `-p` आणि `--print` ने चालणाऱ्या कमांडसाठी आहे. खाते वापर मर्यादेला पोहोचले की ccam तीच कमांड लॉग इन असलेल्या, सर्वात जास्त जागा असलेल्या खात्याने पुन्हा चालवते, आणि फक्त पूर्ण झालेल्या प्रयत्नाचा आउटपुट पुढे देते ([ccam कसे ठरवते](/features/next#run-again-at-the-limit)). `-p` नसेल तर ccam थांबते आणि `ccam next --auto --continue` वापरायला सांगते.

## हे कसे काम करते

ccam मधून सुरू केल्याने Claude Code सुरू व्हायला सुमारे 4 ms जास्त लागतात. ccam `~/.config/ccam/config.toml` वाचते, खाते शोधते, खात्याचा फोल्डर आणि त्याचे गट यांच्यातील लिंक तपासते, गटाचे MCP सर्व्हर जोडते आणि सत्राची नोंद करते. मग `CLAUDE_CONFIG_DIR` खात्याच्या फोल्डरवर आणि `CCAM_PROFILE` खात्याच्या नावावर सेट करून ते स्वतःच्या जागी `claude` चालवते. तुम्ही `relay` किंवा [`auto_switch`](/features/auto-switch) चालू केले नसेल, तर त्यानंतर ccam चा कोणताही भाग चालू राहत नाही. प्रत्येक पायरी [ccam कसे काम करते](/docs/how-it-works#starting-claude-code) मध्ये सविस्तर दिली आहे.

### Remote Control

`ccam work rc` (किंवा `ccam work remote-control`) हे `work` खात्याने Claude Code चे Remote Control सुरू करते. Remote Control सत्रे MCP सर्व्हर फक्त खात्याच्या `.claude.json` मधून वाचतात. म्हणून खाते MCP सर्व्हर शेअर करत असेल, तर ccam आधी ते सर्व्हर तिथे कॉपी करायचे का ते विचारते ([ccam सोबत Remote Control वापरणे](/guides/remote-control)).

## सुरक्षितता आणि अपवादात्मक स्थिती

- शेलमध्ये `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` किंवा `ANTHROPIC_AUTH_TOKEN` सेट असेल, तर Claude Code खात्याच्या स्वतःच्या लॉगिनऐवजी ती key किंवा token वापरू शकते. म्हणून सुरू करण्यापूर्वी ccam standard error वर इशारा देते (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam हे variables फक्त वाचते; [API key खाते](/features/api) मात्र ते काढून टाकते.
- अज्ञात नाव किंवा क्रमांक दिला तर ccam `no account "<name>"` असे सांगून थांबते आणि `ccam list` पाहायला सांगते. एकही खाते नसेल, तर ccam `ccam add <name>` ने खाते जोडायला सांगते.
- एखादा शेअर केलेला पाथ साधी फाइल बनला असेल किंवा चुकीच्या ठिकाणी जात असेल, तर ccam `stopped because of share link problems:` असे सांगून थांबते, अडचणींची यादी देते, आणि `ccam doctor --fix` चालवायला सांगते. Claude Code सुरू करताना ccam कोणताही डेटा हलवत नाही.
- या खात्याशी संभाषण इतिहास शेअर करणारे (त्याच गटातील) दुसरे Claude Code सत्र त्याच फोल्डरमध्ये चालू असेल, तर इतिहास मिसळू शकतो असा इशारा ccam देते आणि `Run anyway? [y/N]` विचारते. फोल्डर जुळवताना ccam symbolic links सोडवून खरा पाथ पाहते. टर्मिनल नसेल (`/dev/null` मधून येणारे standard input म्हणजे टर्मिनल नाही), किंवा पार्श्वभूमीतील job मधून चालवले असेल, तर ccam फक्त इशारा दाखवून पुढे जाते. नवीन `-p` रन स्वतःचे वेगळे संभाषण सुरू करतो, त्यामुळे त्याला इशारा मिळत नाही. `--version`, `--help`, आणि कोणतेही संभाषण न उघडणाऱ्या `mcp`, `auth` किंवा `plugin` सारख्या subcommands ची तपासणीच होत नाही.
- `--dry-run` MCP sync, नवीन सर्व्हरची सूचना, `mcp list` ची टीप, इतिहासाची तपासणी, सत्राचा marker, टर्मिनलचे शीर्षक आणि शेवटच्या वापराची वेळ, हे सगळे वगळते, आणि exec करत नाही. तरीही ते शेअर लिंक तपासते, आणि नेहमीच्या सुरुवातीत होईल तशीच नसलेली लिंक तयार करते.
- `work` आधीच चालू असताना `ccam work rc` चालवले तर ccam `.claude.json` ला हात लावत नाही, तसे सांगते, आणि गटाच्या सर्व्हरशिवाय Remote Control सुरू करते. सर्व्हर कॉपी करायचे असतील तर सत्र संपल्यावर ही कमांड पुन्हा चालवा. `--dry-run` सह ccam संदेश छापते, पण विचारत नाही आणि कॉपीही करत नाही.
- `mcp_strategy = "sync"` असताना sync अयशस्वी झाले, तर ccam `ccam: MCP sync failed (launching anyway): …` असे छापते, आणि Claude Code आधीपासून असलेल्या सर्व्हरसह सुरू होते.
- Windows वर npm ने इन्स्टॉल केलेले `claude.cmd` हे `cmd.exe` मध्ये चालते. ccam त्याचा पूर्ण पाथ आणि प्रत्येक आर्ग्युमेंट quotes मध्ये देते, म्हणजे `cmd.exe` त्यातले काहीही (`&`, `%PATH%`) स्वतःची syntax म्हणून वाचत नाही. line break असलेला आर्ग्युमेंट अशा प्रकारे देता येत नाही, म्हणून ccam तो नाकारते आणि native Claude Code इन्स्टॉल करण्याचा सल्ला देते.

## संबंधित

- [शॉर्टकट कमांड](/features/shortcuts)
- [फोल्डरनुसार खाती](/features/folder)
- [डॅशबोर्ड](/features/dashboard)
- [ccam कसे काम करते](/docs/how-it-works)
- [ccam सोबत Remote Control वापरणे](/guides/remote-control)
- [कमांड संदर्भ](/docs/commands)
