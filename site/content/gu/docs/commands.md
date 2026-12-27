---
title: "કમાન્ડ સંદર્ભ"
metaTitle: "ccam કમાન્ડ સંદર્ભ"
description: "ccam નો દરેક કમાન્ડ અને ઓપ્શન, ccam add અને ccam <name> થી લઈને ccam usage, ccam next અને ccam doctor સુધી."
updated: 2026-12-27
order: 5
translation: machine
sourceHash: "f980f020b5f4"
---

કોઈ કમાન્ડ ખરેખર ચલાવ્યા વગર તે શું કરશે તે જોવું હોય, તો `ccam --dry-run work` ની જેમ તેની આગળ `--dry-run` મૂકો. Claude Code શરૂ કરતા કમાન્ડ (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) સાથે તે ચાલે છે, અને `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` તથા `doctor --fix` સાથે પણ. `list`, `usage`, `share` અને `ext` જેવા ફક્ત વાંચતા કમાન્ડ તેને સ્વીકારે છે, અને આમેય કંઈ બદલતા નથી. `group rename` સહિત બાકીના કમાન્ડ ચાલવાને બદલે તેને નકારે છે.

<!-- commands -->

## એકાઉન્ટ ઉમેરવાં અને દૂર કરવાં

- `ccam add` વિઝાર્ડ ખોલે છે: નામ, સાઇન-ઇન, ગ્રુપ અને શૉર્ટકટ.
- `ccam add work --group default --group team` વિઝાર્ડ વગર `work` ઉમેરે છે અને તેને બંને ગ્રુપમાં મૂકે છે.
- `ccam add side --shortcut ccside` સાથે `side` શરૂ કરતો `ccside` કમાન્ડ પણ બને છે.
- `ccam add ci --no-login` સાઇન ઇન કર્યા વગર `ci` બનાવે છે; પછીથી `ccam login ci` વડે સાઇન ઇન કરો.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` Claude લૉગિનને બદલે API key વાપરતું એકાઉન્ટ ઉમેરે છે. ccam દરેક લૉન્ચ વખતે key વાંચે છે અને તેને ક્યારેય સેવ કરતું નથી ([API key એકાઉન્ટ](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` `claude setup-token` ના ટોકનથી સાઇન ઇન થતું એકાઉન્ટ ઉમેરે છે; ટોકન એ જ રીતે દરેક લૉન્ચ વખતે વંચાય છે ([Setup-token એકાઉન્ટ](/features/api#setup-token-accounts)).
- `ccam login --expired` જેનું લૉગિન હવે ચાલતું ન હોય તેવાં બધાં એકાઉન્ટમાં એક પછી એક સાઇન ઇન કરાવે છે; Claude Code એ સાફ કરી નાખેલાં લૉગિન પણ આમાં આવી જાય છે.
- `ccam logout side` `side` ને લૉગઆઉટ કરે છે. લૉગિનની સાથે MCP સાઇન-ઇન પણ જતાં હોય, તો પહેલાં પૂછે છે.
- `ccam rename work job` `work` નું નામ બદલીને `job` કરે છે. macOS પર ફોલ્ડરનું નામ એ જ રહે છે, કારણ કે Keychain લૉગિનને ફોલ્ડરના પાથ હેઠળ રાખે છે.
- `ccam remove side` પહેલાં પૂછે છે. એકાઉન્ટ ccam સંચાલિત હોય (એટલે કે તેનું ફોલ્ડર ccam એ બનાવ્યું હોય, `ccam import` વડે રજિસ્ટર કરેલું ન હોય), તો બીજું કોઈ એકાઉન્ટ એ જ લૉગિન ન વાપરતું હોય ત્યારે તેને લૉગઆઉટ કરે છે, અને તેનું ફોલ્ડર `~/.local/share/ccam/trash` માં ખસેડે છે. ઇમ્પોર્ટ કરેલું એકાઉન્ટ દૂર કરવાથી તે પોતાનાં ગ્રુપમાંથી નીકળી જાય છે, અને દરેક શેર કરેલી આઇટમની એક નકલ તેના ફોલ્ડરમાં રહે છે.
- `ccam import ~/.claude-old --name old` તમારી પાસેના ફોલ્ડરને જ્યાં છે ત્યાં જ `old` તરીકે રજિસ્ટર કરે છે; ccam ક્યારેય લૉગિન ખસેડતું કે કૉપિ કરતું નથી.

ફોલ્ડર આપ્યા વગર `ccam import` ચલાવો, તો તે `~/.claude` અને `~/.claude-*` શોધે છે અને દરેક વિશે પૂછે છે. કોઈ ફોલ્ડર ઇમ્પોર્ટ ન થઈ શકે તો તે `Skipped <path>: <reason>` તરીકે દેખાય છે, અને બાકીનાં ફોલ્ડર રજિસ્ટર થાય છે. કોઈ ફોલ્ડરનું નામ પહેલેથી વપરાયેલું હોય, તો એ ફોલ્ડરને `ccam import <folder> --name <name>` વડે અલગથી ઇમ્પોર્ટ કરો.

Claude Code કોઈ એકાઉન્ટ તરીકે ચાલતું હોય ત્યારે `ccam rename`, `ccam remove` અને `ccam group` ના કમાન્ડ એ એકાઉન્ટમાં ફેરફાર કરવાની ના પાડે છે. Claude Code કઈ રીતે શરૂ થયું તેનાથી ફરક પડતો નથી; બૅકગ્રાઉન્ડ સેશન પણ ગણાય છે. પહેલાં સેશન બંધ કરો. ગ્રુપનો કોઈ ફેરફાર અધૂરો રહ્યો હોય ત્યારે પણ આ કમાન્ડ ના પાડે છે: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` દરેક એકાઉન્ટ તેના સ્લૉટ, શૉર્ટકટ, ઇમેઇલ અને ફોલ્ડર સાથે છાપે છે. તેના `groups` array માં એકાઉન્ટનાં ગ્રુપ હોય છે, અને `share` object દરેક આઇટમ (`mcp`, `settings`, `memory`, `extensions`, `history`) સામે તે જે ગ્રુપમાંથી આવે છે તે (કે `local`) બતાવે છે.

## Claude Code શરૂ કરવું

`ccam <name|number> [arguments]` Claude Code ને એ એકાઉન્ટ તરીકે શરૂ કરે છે. નામ પછીના આર્ગ્યુમેન્ટ ccam વાંચતું નથી; તે તેમને એ જ ક્રમમાં `claude` ને આપે છે, અને standard input, exit code અને signals બરાબર `claude` ની જેમ જ વર્તે છે. નામ પછી `--` મૂકવું વૈકલ્પિક છે.

`ccam -p "summarise"` જેવું, એકાઉન્ટના નામ વગર ફક્ત આર્ગ્યુમેન્ટ સાથેનું `ccam` હાલના ફોલ્ડર માટે સેટ કરેલું એકાઉન્ટ વાપરે છે, અને એવું ન હોય તો ડિફૉલ્ટ એકાઉન્ટ:

- `ccam folder work ~/code/company` `~/code/company` અને તેની નીચેનાં બધાં ફોલ્ડરમાં `work` ને એકાઉન્ટ બનાવે છે.
- `ccam folder` આવાં ફોલ્ડર અને હાલના ફોલ્ડરમાં વપરાતું એકાઉન્ટ બતાવે છે.
- `ccam folder --remove ~/code/company` એ ફોલ્ડરની એન્ટ્રી દૂર કરે છે.
- `ccam use work` `work` ને ડિફૉલ્ટ એકાઉન્ટ બનાવે છે.

`ccam --fallback work -p "fix the tests"` ની જેમ એકાઉન્ટના નામ પહેલાં મૂકેલું `--fallback` `-p`/`--print` વાળા run માટે છે. એકાઉન્ટ વપરાશ મર્યાદાએ પહોંચે ત્યારે ccam એ જ કમાન્ડ લૉગિન થયેલાં એકાઉન્ટમાંથી સૌથી વધુ જગ્યાવાળા એકાઉન્ટ તરીકે ફરી ચલાવે છે, અને ફક્ત પૂરા થયેલા run નું output છાપે છે. [ફોલ્ડર પ્રમાણે એકાઉન્ટ](/features/folder) અને [મર્યાદાએ ફરી ચલાવવું](/features/next#run-again-at-the-limit) જુઓ.

`ccam --no-auto-switch work` ની જેમ એકાઉન્ટના નામ પહેલાં મૂકેલું `--no-auto-switch`, `auto_switch = true` બીજાં સેશનને ખસેડતું હોય ત્યારે પણ, વપરાશ મર્યાદા આવે ત્યારે તે સેશનને તેના એકાઉન્ટ પર જ રાખે છે. [એક સેશનને તેના એકાઉન્ટ પર જ રાખવું](/features/auto-switch#keep-one-session-on-its-account) જુઓ.

`ccwork` જેવો શૉર્ટકટ પોતાનું એકાઉન્ટ આ જ રીતે શરૂ કરે છે: `ccwork --resume` એ જ કરે છે જે `ccam work --resume` કરે છે. નીચે [શૉર્ટકટ](/docs/commands#shortcuts) જુઓ.

## શૉર્ટકટ

- `ccam shortcut work ccwork` `work` માટે `ccwork` શૉર્ટકટ બનાવે છે, કે તેનો શૉર્ટકટ પહેલેથી હોય તો તેનું નામ બદલે છે.
- `ccam shortcut work` શૉર્ટકટ બતાવે છે.
- `ccam shortcut work --remove` તેને કાઢી નાખે છે.

શૉર્ટકટ એટલે Claude Code ને કોઈ એક એકાઉન્ટ તરીકે શરૂ કરતો, તમે જાતે નામ આપેલો કમાન્ડ. `ccam work` ની જેમ તે દરેક આર્ગ્યુમેન્ટ જેમનો તેમ Claude Code ને આપે છે, તેથી `ccwork --resume` અને `ccwork -p "hi"` ધાર્યા પ્રમાણે જ ચાલે છે. તે `~/.local/bin` માં ccam તરફની એક લિંક છે.

શૉર્ટકટ વૈકલ્પિક છે. `ccam add` નું વિઝાર્ડ શૉર્ટકટ બનાવવો કે નહીં તે પૂછે છે, `ccam add <name> --shortcut <command>` પૂછ્યા વગર બનાવે છે, અને `ccam list` દરેક એકાઉન્ટનો શૉર્ટકટ બતાવે છે, કે શૉર્ટકટ ન હોય તો `-`.

નામમાં a-z, 0-9, `.`, `-` અને `_` અક્ષરો ચાલે છે. નામ કોઈ ccam કમાન્ડ, બીજા એકાઉન્ટનો શૉર્ટકટ, કે તમારા `PATH` પરના બીજા પ્રોગ્રામનું નામ ન હોઈ શકે. ccam ની તમારી પોતાની નકલ કે લિંક જેવી, `~/.local/bin` માં ccam એ ન બનાવેલી ફાઇલનું નામ પણ ન ચાલે. `config.toml` માં હાથે બદલેલો શૉર્ટકટ આ નિયમો તોડે, `claude` કે `ccam` હોય, કે બે એકાઉન્ટને અપાયેલો હોય, તો `config.toml` લોડ થતું નથી, અને ભૂલમાં એ એકાઉન્ટનું નામ આવે છે.

`ccam rename` શૉર્ટકટનું નામ એ જ રાખે છે, અને `ccam remove` એકાઉન્ટની સાથે શૉર્ટકટ પણ કાઢી નાખે છે. `ccam shims install` બધાં એકાઉન્ટની લિંક ફરીથી બનાવે છે (જેમ કે ccam ખસેડ્યા પછી); કોઈ એક શૉર્ટકટની જગ્યાએ બીજી ફાઇલ નડતી હોય, તો પણ બાકીના શૉર્ટકટ બને છે.

## વપરાશ અને સ્વિચિંગ

- `ccam usage` (કે `ccam u`) દરેક એકાઉન્ટનો 5 કલાકનો અને સાપ્તાહિક વપરાશ બતાવે છે. `--watch` તેને દર 60 સેકન્ડે ફરી દોરે છે, `--json` તેને સ્ક્રિપ્ટ માટે છાપે છે, અને `--source claude` વપરાશ Claude Code પાસે જ જોવડાવે છે, તેથી ccam કોઈ ટોકન મોકલતું નથી. `--usable-first` જગ્યાવાળાં એકાઉન્ટને પહેલાં મૂકે છે.
- `ccam usage import` બીજા કમ્પ્યુટરે માપેલો વપરાશ લઈ લે છે ([બીજા કમ્પ્યુટરનો વપરાશ](/features/usage#usage-from-another-computer)).
- `ccam tokens` છેલ્લા 24 કલાકમાં દરેક એકાઉન્ટ અને દરેક prompt એ કેટલા ટોકન મોકલ્યા અને મેળવ્યા તે ગણે છે ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` આ ફોલ્ડરની છેલ્લી વાતચીત આગલા એકાઉન્ટ તરીકે ચાલુ રાખે છે; `--brief` સાથે, છેલ્લી વાતચીતના સારાંશથી નવી વાતચીત તરીકે.
- `ccam next --auto` સૌથી વધુ જગ્યાવાળું એકાઉન્ટ શરૂ કરે છે. `--max-usage 80` 80% થી ઓછા વપરાશવાળાં એકાઉન્ટને પહેલી પસંદગી આપે છે, અને કોઈ એકાઉન્ટમાં જગ્યા ન હોય ત્યારે `--wait` રીસેટની રાહ જુએ છે.
- `ccam next -c --auto --dsp` બંને કામ કરે છે, અને Claude Code ને `--dangerously-skip-permissions` સાથે શરૂ કરે છે.
- `ccam pick` સ્ક્રિપ્ટ માટે સૌથી વધુ જગ્યાવાળું એકાઉન્ટ છાપે છે, અને `ccam "$(ccam pick)" -p "…"` તેના પર worker શરૂ કરે છે.
- `ccam agent "…"` subagent ની જેમ બીજા એકાઉન્ટ તરીકે task ચલાવે છે, અને `ccam agent --resume <id> "…"` એ agent ને આગળનું કામ સોંપે છે.
- `ccam agents` દરેક એકાઉન્ટનાં બૅકગ્રાઉન્ડ સેશનની યાદી બતાવે છે, અને `ccam attach 49ec0028` ID કે નામ પરથી એમાંનું એક સેશન તેને શરૂ કરનાર એકાઉન્ટ તરીકે ખોલે છે.
- `ccam ccusage claude daily` ccusage વડે બધાં એકાઉન્ટ પર Claude Code ના ટોકન અને ખર્ચનો રિપોર્ટ આપે છે, અને `ccam ccusage -a work blocks --active` એક એકાઉન્ટનો હાલનો 5 કલાકનો block બતાવે છે.

**Team અને Enterprise સીટ.** આપમેળે થતી એકાઉન્ટ પસંદગી (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ડેશબોર્ડની `n` કી, અને તમે ચાલુ કરો તો [`auto_switch`](/features/auto-switch)) એક જ Claude Team કે Enterprise સંસ્થાની સીટો વચ્ચે પણ સ્વિચ કરે છે, અને એનાથી Anthropic ની શરતોનો ભંગ થઈ શકે છે. એના પર આધાર રાખતાં પહેલાં [વારંવાર પૂછાતા પ્રશ્નો](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) વાંચો અને તમારી સંસ્થા તથા Anthropic પાસેથી ખાતરી કરી લો.

- `next --auto`, `--fallback`, `ccam pick` અને `ccam agent` એક જ રીતે પસંદ કરે છે ([ccam એકાઉન્ટ કેવી રીતે પસંદ કરે છે](/docs/account-selection)). પહેલાં `auto_max_usage` (`config.toml`, ડિફૉલ્ટ 100) થી નીચેનાં એકાઉન્ટમાંથી `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` કે `balance`; ડેશબોર્ડનું Settings ટૅબ તે સેટ કરે છે) પ્રમાણે પસંદગી થાય છે, અને `--model` ની સાપ્તાહિક વિન્ડો પણ ગણાય છે. 100% પરનું એકાઉન્ટ (Claude Code એ ભરાઈ ગઈ હોવાનું જણાવેલી વિન્ડો તેના રીસેટ સુધી 100% ગણાય છે) કે API key લૉગિન ક્યારેય પસંદ થતું નથી, અને પસંદગી જે એકાઉન્ટથી શરૂ થાય છે તેની સંસ્થાની અંદર જ રહે છે (આગળ જોવું હોય તો `--cross-org` કે `cross_org = true`). `use_priority = true` હોય ત્યારે, જગ્યા ધરાવતાં એકાઉન્ટમાંથી સૌથી નાના `priority` નંબરવાળાં પહેલાં આવે છે ([પ્રાથમિકતા](/docs/account-selection#priority)).
- `--wait` નું મૂલ્ય `=` પછી જ લખાય છે (`--wait=2h`); space સાથે લખો તો સૂચના સાથે નકારાય છે. કોઈ એકાઉન્ટ પસંદ ન થઈ શકે ત્યારે આ કમાન્ડ code 75 સાથે બહાર નીકળે છે, કે `--wait` હોય તો પહેલું એકાઉન્ટ રીસેટ થાય તેની રાહ જુએ છે.
- `ccam next --continue` ઇતિહાસ શેર ન કરતાં એકાઉન્ટ વચ્ચે પણ વાતચીત લઈ જાય છે: ત્યારે Claude Code તેને નવા એકાઉન્ટમાં કૉપિ કરે છે. `--brief` સાથે નવું એકાઉન્ટ એને બદલે નવી વાતચીત શરૂ કરે છે, જેની શરૂઆત ccam એ મૉડલ વગર લખેલા છેલ્લી વાતચીતના સારાંશથી થાય છે ([`--brief`](/features/next#brief)).
- `ccam <name>` થી ઊલટું, `ccam next` પોતાના ઓપ્શન વાંચે છે, તેથી Claude Code ના ઓપ્શન `--` પછી આવે છે; તેના વગર ccam `unknown flag` સાથે અટકી જાય છે.
- `ccam agent` આ ફોલ્ડરમાં `claude -p` વડે task ચલાવે છે: જે એકાઉન્ટમાંથી તેને બોલાવ્યું હોય તે સિવાયના એકાઉન્ટ તરીકે, અને બોલાવનાર સેશનના permission mode અને effort સાથે. પછી તે Claude નો છેલ્લો જવાબ છાપે છે. એ એકાઉન્ટની મર્યાદા આવે, તો વાતચીત બીજા એકાઉન્ટ તરીકે આગળ ચાલે છે ([બીજાં એકાઉન્ટ પર subagents](/features/agent)). herdr કે Herdr app ની અંદર `--pane` task ને એને બદલે નવા pane કે ટર્મિનલમાં interactive Claude Code તરીકે ચલાવે છે, અને બોલાવનાર એકાઉન્ટ પણ વાપરી શકે છે ([herdr માં](/features/agent#in-herdr)).
- Claude Code ની અંદર plugin નું `/ccam:switch [account]` વાતચીત બીજા એકાઉન્ટને સોંપે છે, અને plugin ના hooks `ccam hook` ચલાવે છે.
- `config.toml` માં `auto_switch = true` હોય (Linux અને macOS; ડિફૉલ્ટ રીતે બંધ), તો મર્યાદાનો hook ccam એ શરૂ કરેલું interactive સેશન પણ પૂરું કરે છે અને તેને જગ્યાવાળા બીજા એકાઉન્ટ પર ચાલુ કરે છે, પણ ફક્ત એ જ પ્રકારના એકાઉન્ટ પર: એ જ સંસ્થાની બીજી સીટ, કે બીજો અંગત પ્લાન ([`auto_switch`](/features/auto-switch)).

[મર્યાદાએ પહોંચ્યા પછી ચાલુ રાખવું](/features/next), [સ્ક્રિપ્ટ માટે એકાઉન્ટ પસંદ કરવું](/features/pick), [બીજાં એકાઉન્ટ પર subagents](/features/agent) અને [દરેક એકાઉન્ટનાં બૅકગ્રાઉન્ડ સેશન](/features/agents) જુઓ.

## સેટિંગ્સ

- `ccam config` બધાં સેટિંગ્સ અને તેમની વૅલ્યુ બતાવે છે, અને `ccam config --help` દરેકને સમજાવે છે.
- `ccam config set auto_max_usage 80` વૅલ્યુ તપાસ્યા પછી સેટિંગ બદલે છે.
- `ccam config set work.auto false` `work` ને આપમેળે થતી પસંદગીમાંથી બહાર રાખે છે; `ccam work` તેને હજી પણ શરૂ કરે છે.
- `ccam config set work.slot 1` `work` નો નંબર બદલે છે. વપરાતો નંબર હોય, તો બે એકાઉન્ટના નંબર અદલાબદલી થાય છે.
- `ccam config unset auto_max_usage` સેટિંગને ડિફૉલ્ટ પર પાછું મૂકે છે.

એક એકાઉન્ટનાં સેટિંગ્સ `<account>.<setting>` તરીકે લખાય છે: `auto`, `max_usage`, `priority` અને `slot`. `ccam config get <setting>` સ્ક્રિપ્ટ માટે એક વૅલ્યુ છાપે છે, અને `ccam config path` `config.toml` ક્યાં છે તે છાપે છે. આપમેળે થતી પસંદગીનાં સેટિંગ્સ શું કરે છે તે [ccam એકાઉન્ટ કેવી રીતે પસંદ કરે છે](/docs/account-selection#settings) માં છે.

## મેનૂ બાર અને Claude Desktop

- `ccam menubar install` [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`) વડે દરેક એકાઉન્ટનો વપરાશ macOS ના menu bar માં મૂકે છે. એ મેનૂમાંથી Claude Code ને કોઈ એકાઉન્ટ તરીકે ખોલી શકાય છે, ડિફૉલ્ટ એકાઉન્ટ સેટ કરી શકાય છે, અને કોઈ એકાઉન્ટ માટે આપમેળે થતી પસંદગી બંધ કે ચાલુ કરી શકાય છે. `ccam menubar uninstall` તેને દૂર કરે છે.
- `ccam desktop work` `work` માટે Claude Desktop ની એક વિન્ડો ખોલે છે, જે તમારી સામાન્ય વિન્ડો અને બીજાં એકાઉન્ટની વિન્ડોની બાજુમાં ચાલે છે. `ccam desktop` વિન્ડોની યાદી બતાવે છે, અને `ccam desktop work --delete` એકનું ફોલ્ડર ડિલીટ કરે છે.

`ccam desktop` પ્રાયોગિક છે અને macOS તથા Windows પર ચાલે છે. દરેક વિન્ડો ઇન્સ્ટૉલ કરેલી ઍપ જ છે, જે `--user-data-dir` વડે પોતાના ડેટા ફોલ્ડર પર શરૂ થાય છે. Anthropic Claude Desktop માટે એ ઓપ્શનનું દસ્તાવેજીકરણ કરતું નથી, તેથી પછીનું વર્ઝન તેને સ્વીકારવાનું બંધ કરી શકે છે. દરેક વિન્ડોમાં એક વાર સાઇન ઇન કરો: ccam કોઈ લૉગિન કૉપિ કરતું નથી અને તમે કયા એકાઉન્ટમાં સાઇન ઇન કરો છો તે તપાસતું નથી. તમારું સામાન્ય Claude Desktop અને તેનો ડેટા વંચાતાં કે બદલાતાં નથી. Windows પર ઍપ દરેક user માટે ઇન્સ્ટૉલ કરેલી હોવી જોઈએ, અને બંધ કરેલી વિન્ડો ત્યાં સુધી ચાલતી રહે છે જ્યાં સુધી તમે **File** અને પછી **Exit** પસંદ ન કરો.

## શેરિંગ

- `ccam group` ગ્રુપની યાદી બતાવે છે: દરેક ગ્રુપ શું શેર કરે છે અને તેમાં કયાં એકાઉન્ટ છે.
- `ccam group add team --items history --members work,side` `work` અને `side` વચ્ચે વાતચીતનો ઇતિહાસ શેર કરતું `team` ગ્રુપ બનાવે છે.
- `ccam group set default --add history` પછી `default` નાં બધાં એકાઉન્ટ ઇતિહાસ શેર કરવા લાગે છે.
- `ccam group join team personal` `personal` ને `team` માં મૂકે છે.
- `ccam group leave team side --fresh` `side` ને `team` માંથી કાઢે છે; `--fresh` સાથે એકાઉન્ટ ગ્રુપની આઇટમની નકલ વગર શરૂ થાય છે.
- `ccam share work` બતાવે છે કે `work` શું શેર કરે છે, અને કયા ગ્રુપ દ્વારા.

ગ્રુપ પોતાનાં એકાઉન્ટ વચ્ચે આઇટમ શેર કરે છે; એક એકાઉન્ટ ઘણાં ગ્રુપમાં હોઈ શકે, પણ દરેક આઇટમ ફક્ત એક જ ગ્રુપમાંથી આવે છે. [એકાઉન્ટ વચ્ચે શેરિંગ](/features/share) જુઓ.

## હાલનું સેટઅપ કૉપિ કરવું

- `ccam migrate` `~/.claude` ને `default` ગ્રુપમાં કૉપિ કરે છે.
- `ccam --dry-run migrate` યોજના બતાવે છે અને કંઈ કૉપિ કરતું નથી.
- `ccam migrate ~/.claude-work --group work --settings --mcp` `~/.claude-work` માંથી ફક્ત `settings.json` અને MCP સર્વર `work` ગ્રુપમાં કૉપિ કરે છે.
- `ccam migrate --history --yes` પૂછ્યા વગર ફક્ત વાતચીતનો ઇતિહાસ કૉપિ કરે છે.

`ccam migrate` કોઈ Claude Code ફોલ્ડરમાંથી `settings.json`, `CLAUDE.md`, એક્સટેન્શન્સ અને user MCP સર્વર ગ્રુપમાં કૉપિ કરે છે, જેથી એ આઇટમ શેર કરતાં બધાં એકાઉન્ટને તે મળે. ccam એ ફોલ્ડરને ફક્ત વાંચે છે, તેમાં કંઈ બદલતું નથી.

- `--settings`, `--memory`, `--extensions`, `--mcp` અને `--history` ફક્ત તમે નામ આપેલી આઇટમ કૉપિ કરે છે. એ ન આપો, તો ટર્મિનલ પર એક checklist ખૂલે છે જેમાં વાતચીતના ઇતિહાસ સિવાય બધું પહેલેથી પસંદ કરેલું હોય છે; ટર્મિનલ ન હોય તો વાતચીતના ઇતિહાસ સિવાય બધું કૉપિ થાય છે.
- `~/.claude` ખાલી હોય કે હોય જ નહીં, પણ `~/.claude.json` માં સર્વર હોય, ત્યારે પણ `--mcp` ચાલે છે.
- `-g` કે `--group` ગ્રુપ પસંદ કરે છે.
- `-y` કે `--yes` પૂછ્યા વગર કૉપિ કરે છે, અને કોઈ ફાઇલ જુદી હોય ત્યારે ગ્રુપની નકલ રાખે છે.

MCP સાઇન-ઇન કૉપિ થતાં નથી, કારણ કે કૉપિ કરેલું સાઇન-ઇન તેને વાપરતાં બીજાં એકાઉન્ટને લૉગઆઉટ કરી દે છે; કયાં એકાઉન્ટે `/mcp` વડે સાઇન ઇન કરવું પડશે, તે યોજનામાં લખેલું હોય છે. [હાલનું સેટઅપ કૉપિ કરવું](/features/migrate) જુઓ.

## MCP સર્વર

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` ગ્રુપનાં બધાં એકાઉન્ટ માટે કમાન્ડ ચલાવતો સર્વર ઉમેરે છે.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` દરેક request સાથે મોકલાતા header વાળો રિમોટ સર્વર ઉમેરે છે.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` `claude mcp add-json` જે JSON લે છે તેમાંથી સર્વર ઉમેરે છે.
- `ccam mcp list` દરેક ગ્રુપના સર્વર, અને ફક્ત એક એકાઉન્ટ પાસે હોય તેવા સર્વર પણ બતાવે છે.
- `ccam mcp import work gh` ફક્ત `work` પાસે હોય તે `gh` સર્વરને તેના ગ્રુપમાં ખસેડે છે.
- `ccam mcp remove fs` સર્વરને ગ્રુપમાંથી દૂર કરે છે.

`ccam mcp import <account>` એક જ ફોલ્ડર માટે ઉમેરેલા સર્વર (સાદા `claude mcp add` થી) સહિત, ફક્ત એ એકાઉન્ટ પાસે હોય તેવા બધા સર્વર તેના ગ્રુપમાં ખસેડે છે; ખસેડ્યા પછી તે દરેક ફોલ્ડરમાં લોડ થાય છે. ગ્રુપમાં એ જ નામ બીજી વ્યાખ્યા માટે પહેલેથી વપરાયું હોય, તો ccam એ સર્વર છોડી દે છે; ગ્રુપની નકલ બદલવી હોય તો `--force` ઉમેરો, અને ccam પહેલાં તેનો બૅકઅપ લે છે.

## જાળવણી

- `ccam doctor` ccam નું સેટઅપ તપાસે છે અને કંઈ બદલતું નથી; `ccam doctor --fix` જે સુધારવું સલામત હોય તે બૅકઅપ સાથે સુધારે છે ([તપાસ અને સમારકામ](/features/doctor)).
- `ccam statusline install` Claude Code ની સ્ટેટસ લાઇનમાં એકાઉન્ટનું નામ અને તેનો વપરાશ મૂકે છે.
- `ccam ext` દરેક એકાઉન્ટના skills, commands, MCP સર્વર અને hooks બતાવે છે, અને તેમને લોડ થતાં રોકતી સમસ્યાઓ પણ.
- `ccam shims install` શૉર્ટકટ લિંક ફરીથી બનાવે છે.
- `ccam update` ccam નું નવીનતમ રિલીઝ ઇન્સ્ટૉલ કરે છે, અને `ccam update --check` ફક્ત એટલું કહે છે કે નવું રિલીઝ છે કે નહીં.
- `ccam uninstall` દરેક એકાઉન્ટ, ccam નાં ફોલ્ડર અને ccam પોતે દૂર કરે છે.
- `ccam version`, `ccam -v` અને `ccam --version` વર્ઝન છાપે છે.
- `ccam completion bash` bash માટે completion સ્ક્રિપ્ટ છાપે છે; `zsh`, `fish` અને `powershell` પણ એ જ રીતે ચાલે છે.

ccam ને બદલતાં પહેલાં `ccam update` રિલીઝનો SHA-256 checksum તપાસે છે, અને `--version v0.2.0` કોઈ ચોક્કસ રિલીઝ ઇન્સ્ટૉલ કરે છે. `.deb` પેકેજથી ઇન્સ્ટૉલ કરેલું ccam તેના બદલે apt વડે અપડેટ થાય છે. [અપડેટ કરવું](/docs/install#update) જુઓ.

`ccam uninstall` પહેલાં દૂર થનારી વસ્તુઓની યાદી બતાવીને પૂછે છે, અને પછી `ccam remove` ની જેમ દરેક એકાઉન્ટ, શૉર્ટકટ કમાન્ડ, ccam નાં ફોલ્ડર અને `ccam` કમાન્ડ દૂર કરે છે. ઇમ્પોર્ટ કરેલું ફોલ્ડર જ્યાં છે ત્યાં જ રહે છે. [અનઇન્સ્ટૉલ કરવું](/docs/install#uninstall) જુઓ.

## ફાઇલો

| પાથ | અંદર શું છે |
| --- | --- |
| `~/.config/ccam/config.toml` | એકાઉન્ટ, ગ્રુપ અને સેટિંગ્સ (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). સેટિંગ્સ ફાઇલની શરૂઆતમાં, પહેલા `[[group]]`, `[[profile]]` કે `[[folder]]` ની ઉપર આવે છે. કોઈ table ની નીચે મૂકેલું સેટિંગ એ table નું ગણાય છે, તેથી ccam દરેક લૉન્ચ વખતે અને `ccam doctor` માં તેના વિશે ચેતવે છે, અને કૉન્ફિગ સેવ કરતા કમાન્ડ એ સેટિંગ ઉપર ન ખસેડાય ત્યાં સુધી ના પાડે છે. ccam ફાઇલ સેવ કરે ત્યારે સેટિંગ્સ, table અને એકાઉન્ટની ઉપર અને પછીની comment સચવાય છે; તમે જે એકાઉન્ટ કે ગ્રુપનું નામ બદલો તેની comment પણ સચવાય છે; જે એકાઉન્ટ તમે કાઢી નાખો તેની comment કાઢી નંખાય છે, અને એકથી વધુ લાઇનમાં ફેલાયેલી વૅલ્યુની અંદરની comment પણ કાઢી નંખાય છે |
| `~/.local/share/ccam/profiles/<name>/` | દરેક એકાઉન્ટનું `CLAUDE_CONFIG_DIR` |
| `~/.local/share/ccam/desktop/<name>/` | દરેક એકાઉન્ટની Claude Desktop વિન્ડોનું ડેટા ફોલ્ડર |
| `~/.local/share/ccam/groups/<group>/` | શેર કરેલાં સેટિંગ્સ, MCP સર્વર, એક્સટેન્શન્સ અને ઇતિહાસ |
| `~/.local/state/ccam/` | વપરાશની કૅશ, મર્યાદા રેકોર્ડ, lock ફાઇલો, નોંધો અને બીજી સ્થિતિ (ટેબલની નીચેની યાદી જુઓ) |
| `~/.local/bin/<shortcut>` | `ccwork` જેવા શૉર્ટકટ કમાન્ડ, જે ccam તરફની લિંક છે |

સ્ટેટ ફોલ્ડરમાં આટલું હોય છે:

- વપરાશની કૅશ અને મર્યાદા રેકોર્ડ (`usage/<name>.json`, `usage/<name>.limit.json`);
- છેલ્લા ઉપયોગના સમય;
- સેશનના marker અને lock (`locks/`);
- ccam એ બનાવેલા શૉર્ટકટ (`shortcuts.json`);
- પૂરો ન થયેલો ગ્રુપ ફેરફાર (`group-change.json`);
- ccam એ છેલ્લે જોયું ત્યારે `~/.claude` અને `~/.claude.json` માં શું હતું, જેથી ડેશબોર્ડ ફક્ત ત્યારપછી બદલાયેલું જ બતાવે (`claude-home.json`);
- `/ccam:switch` અને મર્યાદાનો hook જે નોંધો મૂકે છે તે (`handoff/<account>/<session>.json`);
- `ccam pick`, `ccam agent` કે `auto_switch` એ દરેક એકાઉન્ટ છેલ્લે ક્યારે પસંદ કર્યું (`picks/<name>`; એક પસંદગી 2 મિનિટ સુધી ગણાય છે);
- કોઈ વાતચીત બીજા એકાઉન્ટ પર ક્યારે અને કયા પર ગઈ, જે 180 દિવસ રખાય છે (`moves/<session id>`);
- 7 દિવસ સુધી રખાતા `--brief` ના સારાંશ (`brief/<session>.md`);
- 30 દિવસ સુધી રખાતી, `ccam agent` એ ચલાવેલી વાતચીત (`agent/<session id>.json`).

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` કે `XDG_STATE_HOME` સેટ કરવાથી આ ફોલ્ડરનું સ્થાન બદલાય છે. Windows પર `~` એટલે `%USERPROFILE%`, અને શૉર્ટકટ `<shortcut>.exe` હોય છે.
