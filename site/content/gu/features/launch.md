---
title: "એકાઉન્ટ સ્વિચ કરવું"
description: "ccam <name>, તેના નંબર, ccwork જેવા શૉર્ટકટ કે ડેશબોર્ડ વડે કોઈ પણ એકાઉન્ટ તરીકે Claude Code શરૂ કરો. આર્ગ્યુમેન્ટ જેમના તેમ claude ને જાય છે."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

એકાઉન્ટ સ્વિચ કરવા માટે જોઈતા એકાઉન્ટ તરીકે Claude Code શરૂ કરો: `ccam work`, `ccam 2`, `ccwork` જેવો શૉર્ટકટ, કે ડેશબોર્ડ. નામ પછીનું બધું જેમનું તેમ `claude` ને જાય છે, તેથી જ્યાં તમે `claude` લખતા હો ત્યાં ccam વાપરી શકો: ટર્મિનલમાં, સ્ક્રિપ્ટમાં, કે pipe થી input આપીને. સેશન પૂરું થાય ત્યાં સુધી એ જ એકાઉન્ટ પર રહે છે; વાતચીતને બીજા એકાઉન્ટ પર લઈ જવા માટે [મર્યાદાએ પહોંચ્યા પછી ચાલુ રાખવું](/features/next) જુઓ.

## ઉપયોગ

### એકાઉન્ટ શરૂ કરવું

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` Claude Code ને `work` એકાઉન્ટ તરીકે શરૂ કરે છે, અને `ccam list` માં જેનો નંબર 2 છે તે એકાઉન્ટ `ccam 2` શરૂ કરે છે. `ccam run work` એ `ccam work` નું લાંબું સ્વરૂપ છે; નામ વગરનું `ccam run` ફોલ્ડરનું એકાઉન્ટ કે ડિફૉલ્ટ એકાઉન્ટ શરૂ કરે છે ([નીચે જુઓ](#without-an-account-name)). એકાઉન્ટનાં નામ `add`, `list`, `run` કે `usage` જેવાં ccam કમાન્ડનાં નામ ન હોઈ શકે, એટલે `ccam <word>` નો અર્થ ક્યારેય ગૂંચવાતો નથી.

### Claude Code ને આર્ગ્યુમેન્ટ આપવા

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

એકાઉન્ટના નામ પછીના આર્ગ્યુમેન્ટ ccam વાંચતું નથી. તે એ જ ક્રમમાં `claude` ને આપી દે છે, એટલે `ccam work --resume` એ `work` તરીકે `claude --resume` ચલાવે છે, અને `ccam work --help` Claude Code ની મદદ બતાવે છે. નામ પછી `--` મૂકવું વૈકલ્પિક છે. standard input, exit code અને signals `claude` ની જેમ જ વર્તે છે, તેથી pipe થી input આપી શકો છો અને સ્ક્રિપ્ટમાંથી પણ ચલાવી શકો છો.

ccam પોતાના ઓપ્શન ફક્ત એકાઉન્ટના નામ પહેલાં જ વાંચે છે: `--dry-run` અને `--fallback` (નીચે જુઓ); `--no-auto-switch`, જે `auto_switch` ચાલુ હોય ત્યારે [સેશનને તેના એકાઉન્ટ પર જ રાખે છે](/features/auto-switch#keep-one-session-on-its-account); પહેલા આર્ગ્યુમેન્ટ તરીકે `ccam <version>` છાપતા `-v` કે `--version`; અને `ccam --help` કે `ccam run --help` તરીકે ccam ની મદદ બતાવતા `-h` કે `--help`. નામ પછીનો દરેક આર્ગ્યુમેન્ટ Claude Code નો ગણાય છે, `--dry-run` અને `--help` પણ.

### શૉર્ટકટ કમાન્ડ

શૉર્ટકટ એટલે એક એકાઉન્ટ માટેનો અલગ કમાન્ડ, જેમ કે `work` માટે `ccwork`. `ccam add` શૉર્ટકટ બનાવવાનું પૂછે છે, અને પછીથી `ccam shortcut` વડે ઉમેરી શકાય છે:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

પછી `ccwork --resume` અને `ccam work --resume` બંને એક જ કામ કરે છે. નામ બદલવાની અને દૂર કરવાની રીત, તથા Windows ની વિગતો [શૉર્ટકટ કમાન્ડ](/features/shortcuts) માં છે.

### ડેશબોર્ડ

standard input અને output ટર્મિનલ હોય ત્યારે આર્ગ્યુમેન્ટ વગરનું `ccam` [ડેશબોર્ડ](/features/dashboard) ખોલે છે; નહીં તો `ccam list` છાપે છે. કોઈ એકાઉન્ટ પર જાઓ (એરો કી વડે, કે તેનો નંબર લખીને) અને તેને શરૂ કરવા `Enter` દબાવો. `n` સૌથી વધુ જગ્યાવાળું એકાઉન્ટ શરૂ કરે છે, અને `o` વડે `--continue`, `--resume` કે બીજા આર્ગ્યુમેન્ટ આપી શકાય છે. Claude Code શરૂ થાય તે પહેલાં ડેશબોર્ડ બંધ થાય છે, તેથી ટર્મિનલ પહેલાં પોતાની સામાન્ય સ્થિતિમાં આવી જાય છે.

### એકાઉન્ટના નામ વગર

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

પહેલો આર્ગ્યુમેન્ટ `-` થી શરૂ થાય અને ccam ના પોતાના flags માંનો ન હોય, તો ccam જાતે એકાઉન્ટ પસંદ કરે છે અને બધા આર્ગ્યુમેન્ટ Claude Code ને આપે છે. હાલના ફોલ્ડર માટે [`ccam folder`](/features/folder) વડે એકાઉન્ટ સેટ કરેલું હોય તો તે વપરાય છે, નહીં તો ડિફૉલ્ટ એકાઉન્ટ: `ccam use` વડે સેટ કરેલું, અથવા તમે કંઈ સેટ ન કર્યું હોય તો સૌથી નાના નંબરવાળું એકાઉન્ટ ([વિગત](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` ચલાવો, તો `work` ડિફૉલ્ટ એકાઉન્ટ બને છે. `ccam folder work ~/code/company` પછી એ ફોલ્ડર અને તેની નીચેનાં બધાં ફોલ્ડરમાં, ડિફૉલ્ટ ગમે તે હોય, `work` એકાઉન્ટ વપરાય છે.

### લૉન્ચનું પૂર્વાવલોકન

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` ccam જે કમાન્ડ ચલાવત તે છાપે છે, અને Claude Code શરૂ કર્યા વગર બહાર નીકળી જાય છે. તે `ccam --dry-run work`, `ccam run --dry-run work` અને `ccam --dry-run` (ફોલ્ડરના કે ડિફૉલ્ટ એકાઉન્ટ માટે) તરીકે ચાલે છે, અને `--dry-run` તથા `--fallback` કોઈ પણ ક્રમમાં આવી શકે છે.

dry run એક જ લાઇન છાપે છે. એ લાઇન તમે શેલમાં (Windows પર PowerShell માં) પેસ્ટ કરી શકો. લાઇનની શરૂઆતમાં લૉન્ચ environment માં જે બદલે છે તે હોય છે: `CLAUDE_CONFIG_DIR` અને `CCAM_PROFILE` હંમેશાં; લૉન્ચ જે variable હટાવે તેના માટે `env -u <name>` (જેમ કે વારસામાં મળેલો `CCAM_RELAY`); અને [API key એકાઉન્ટ](/features/api) હોય તો તેનું endpoint, તેનું મૉડલ અને key ક્યાંથી આવે છે તે (`ANTHROPIC_API_KEY="$WORK_KEY"`). key પોતે ક્યારેય છપાતી નથી:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

શેલમાં `VAR=x cmd` કરે છે તેમ PowerShell લાઇન પણ પછીથી variables પાછા મૂકી દે છે, અને Claude Code ને તેની કમાન્ડ લાઇન `Start-Process` દ્વારા આપે છે, તેથી Windows PowerShell 5.1 અને PowerShell 7 તેને એક જ રીતે ચલાવે છે. લૉન્ચ કોઈ variable ને ખાલી મૂલ્ય આપે ત્યારે તેની નીચેની `#` લાઇન જણાવે છે કે 7.5 પહેલાંનું PowerShell આવા variable ને ખાલી રાખવાને બદલે કાઢી નાખે છે. npm એ ઇન્સ્ટૉલ કરેલા `claude.cmd` માટે લાઇન, લૉન્ચ વાપરે છે એ જ `cmd.exe` કમાન્ડ ચલાવે છે ([નીચે જુઓ](#safety-and-edge-cases)), અને લૉન્ચ ત્યાં જે આર્ગ્યુમેન્ટની ના પાડે, તેનાથી dry run પણ નિષ્ફળ જાય છે.

### મર્યાદાએ ફરી ચલાવવું

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` `-p` અને `--print` વાળા run માટે છે. એકાઉન્ટ વપરાશ મર્યાદાએ પહોંચે, તો ccam એ જ કમાન્ડ સૌથી વધુ જગ્યાવાળા લૉગિન થયેલા એકાઉન્ટ તરીકે ફરી ચલાવે છે, અને ફક્ત પૂરા થયેલા run નું output આગળ આપે છે ([ccam કેવી રીતે નક્કી કરે છે](/features/next#run-again-at-the-limit)). `-p` વગર ccam અટકી જાય છે અને `ccam next --auto --continue` વાપરવાનું કહે છે.

## કેવી રીતે કામ કરે છે

લૉન્ચમાં Claude Code શરૂ થાય તે પહેલાં લગભગ 4 ms વધારે લાગે છે. ccam `~/.config/ccam/config.toml` વાંચે છે, એકાઉન્ટ શોધે છે, એકાઉન્ટ ફોલ્ડર અને તેનાં ગ્રુપ વચ્ચેની લિંક તપાસે છે, ગ્રુપના MCP સર્વર ઉમેરે છે, સેશન નોંધે છે, અને પછી `CLAUDE_CONFIG_DIR` ને એકાઉન્ટ ફોલ્ડર પર અને `CCAM_PROFILE` ને એકાઉન્ટના નામ પર સેટ કરીને પોતાની જગ્યા `claude` ને આપી દે છે. `relay` કે [`auto_switch`](/features/auto-switch) ચાલુ ન કરો ત્યાં સુધી ccam નું કશું ચાલતું રહેતું નથી. દરેક પગલું [ccam કેવી રીતે કામ કરે છે](/docs/how-it-works#starting-claude-code) માં વિગતે સમજાવ્યું છે.

### Remote Control

`ccam work rc` (કે `ccam work remote-control`) `work` તરીકે Claude Code નું Remote Control શરૂ કરે છે. Remote Control સેશન MCP સર્વર ફક્ત એકાઉન્ટની `.claude.json` માંથી વાંચે છે, તેથી એકાઉન્ટ MCP સર્વર શેર કરતું હોય, તો ccam પહેલાં તેમને ત્યાં કૉપિ કરવાનું પૂછે છે ([ccam સાથે Remote Control વાપરવું](/guides/remote-control)).

## સલામતી અને ખાસ કિસ્સા

- શેલમાં `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` કે `ANTHROPIC_AUTH_TOKEN` સેટ હોય, તો Claude Code એકાઉન્ટના પોતાના લૉગિનને બદલે એ key કે ટોકન વાપરી શકે છે. તેથી શરૂ કરતાં પહેલાં ccam standard error પર ચેતવણી આપે છે (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam આ variables ફક્ત વાંચે છે; [API key એકાઉન્ટ](/features/api) તેના બદલે તેમને સાફ કરે છે.
- અજાણ્યું નામ કે નંબર આપો, તો ccam `no account "<name>"` કહીને અટકે છે અને `ccam list` જોવાનું કહે છે. એક પણ એકાઉન્ટ ન હોય, તો ccam `ccam add <name>` વડે એકાઉન્ટ ઉમેરવાનું કહે છે.
- શેર કરેલો કોઈ પાથ સામાન્ય ફાઇલ બની ગયો હોય કે ખોટી જગ્યાએ લઈ જતો હોય, તો ccam `stopped because of share link problems:` કહીને અટકે છે, એ સમસ્યાઓની યાદી આપે છે, અને `ccam doctor --fix` ચલાવવાનું કહે છે. લૉન્ચ વખતે ccam ડેટા ખસેડતું નથી.
- આ એકાઉન્ટ સાથે વાતચીતનો ઇતિહાસ શેર કરતું (એ જ ગ્રુપનું) બીજું Claude Code સેશન એ જ ફોલ્ડરમાં ચાલતું હોય, તો ccam ચેતવે છે કે ઇતિહાસ ભેળસેળ થઈ શકે છે, અને પૂછે છે: `Run anyway? [y/N]`. ફોલ્ડર સરખાવતી વખતે symbolic links ઉકેલી લેવાય છે. ટર્મિનલ ન હોય (`/dev/null` માંથી આવતું standard input પણ ટર્મિનલ ગણાતું નથી), કે બૅકગ્રાઉન્ડ job માંથી ચલાવ્યું હોય, તો ccam ચેતવણી બતાવીને આગળ વધે છે. નવો `-p` run પોતાની અલગ વાતચીત શરૂ કરે છે, એટલે તેને ચેતવણી મળતી નથી. `--version`, `--help` અને કોઈ વાતચીત ન ખોલતા `mcp`, `auth` કે `plugin` જેવા subcommand તો તપાસાતા જ નથી.
- `--dry-run` MCP sync, નવા સર્વરની સૂચના, `mcp list` વાળી નોંધ, ઇતિહાસની તપાસ, સેશન marker, ટર્મિનલનું શીર્ષક અને છેલ્લા ઉપયોગનો સમય છોડી દે છે, અને exec કરતું નથી. છતાં તે શેર લિંક તપાસે છે, અને સામાન્ય લૉન્ચની જેમ ખૂટતી લિંક બનાવે છે.
- `work` પહેલેથી ચાલતું હોય ત્યારે `ccam work rc` ચલાવો, તો ccam `.claude.json` ને અડતું નથી, એ વાત જણાવે છે, અને ગ્રુપના સર્વર વગર Remote Control શરૂ કરે છે; સર્વર કૉપિ કરવા માટે સેશન બંધ થયા પછી ફરી ચલાવો. `--dry-run` સાથે તે સંદેશ છાપે છે, પણ નથી પૂછતું કે નથી કૉપિ કરતું.
- `mcp_strategy = "sync"` હોય અને sync નિષ્ફળ જાય, તો ccam `ccam: MCP sync failed (launching anyway): …` છાપે છે, અને Claude Code પાસે પહેલેથી જે સર્વર હતા તેમની સાથે જ શરૂ થાય છે.
- Windows પર npm એ ઇન્સ્ટૉલ કરેલું `claude.cmd`, `cmd.exe` માં ચાલે છે; તેનો પૂરો પાથ અને દરેક આર્ગ્યુમેન્ટ quote માં હોય છે, જેથી `cmd.exe` તેમાંના કશાને પોતાની syntax (`&`, `%PATH%`) તરીકે ન વાંચે. લાઇન બ્રેક વાળો આર્ગ્યુમેન્ટ આ રીતે આપી શકાતો નથી, તેથી ccam તેની ના પાડે છે અને native Claude Code ઇન્સ્ટૉલ કરવાની સલાહ આપે છે.

## સંબંધિત

- [શૉર્ટકટ કમાન્ડ](/features/shortcuts)
- [ફોલ્ડર પ્રમાણે એકાઉન્ટ](/features/folder)
- [ડેશબોર્ડ](/features/dashboard)
- [ccam કેવી રીતે કામ કરે છે](/docs/how-it-works)
- [ccam સાથે Remote Control વાપરવું](/guides/remote-control)
- [કમાન્ડ સંદર્ભ](/docs/commands)
