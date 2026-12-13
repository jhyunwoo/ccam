---
title: "ccam સાથે herdr વાપરવું"
description: "ccam-herdr plugin વડે જુઓ કે herdr નો દરેક pane કયા ccam એકાઉન્ટ તરીકે ચાલે છે, અને herdr ફરી શરૂ થાય પછી pane ની વાતચીત એ જ એકાઉન્ટ તરીકે ફરી ખોલો."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr) કોડિંગ agent માટેનું ટર્મિનલ મલ્ટિપ્લેક્સર છે. જો તમે Claude Code ઘણા herdr pane માં ચલાવો, દરેક અલગ ccam એકાઉન્ટ તરીકે, તો મદદ વગર બે વસ્તુ ખોટી પડે છે. સાઇડબાર દરેક pane ને `claude` તરીકે બતાવે છે, એટલે pane કયું એકાઉન્ટ વાપરે છે તે ખબર પડતી નથી. અને herdr નું Claude Code ઇન્ટિગ્રેશન ઇન્સ્ટૉલ કરેલું હોય ત્યારે herdr ફરી શરૂ થાય તો તે દરેક pane ને સાદા `claude --resume <id>` થી ખોલે છે, જે એકાઉન્ટના ફોલ્ડરને બદલે `~/.claude` વાપરે છે, એટલે વાતચીત મળતી નથી, કે ખોટા એકાઉન્ટમાં ખૂલે છે.

`ccam-herdr` plugin બંને ઠીક કરે છે. તે herdr ને કહે છે કે દરેક pane કયા એકાઉન્ટ તરીકે ચાલે છે (સાઇડબારમાં `claude · work` દેખાય છે), અને એ એકાઉન્ટ તરીકે વાતચીત ફરી ખોલવાનો કમાન્ડ કયો છે.

## સેટઅપ કરો

તમારે herdr 0.9.2 કે તેનાથી નવું વર્ઝન જોઈએ, જે કોઈ પ્રોગ્રામ તરફથી પાછું લાવવાનો કમાન્ડ સ્વીકારે છે, અને એવી ccam રિલીઝ જેમાં `ccam hook herdr` છે (0.20.0 કે પછીનું વર્ઝન). સૌથી નવું ccam મેળવવા `ccam update` ચલાવો, પછી Claude Code ની અંદર plugin ઇન્સ્ટૉલ કરો:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

plugin `SessionStart` અને `Stop` માટે hook ઉમેરે છે, જે `ccam hook herdr` ચલાવે છે, એટલે Claude Code જે `PATH` જુએ છે તેમાં `ccam` હોવું જોઈએ. તેને એક વાર ઇન્સ્ટૉલ કરો: જે એકાઉન્ટ ગ્રુપ દ્વારા એક્સટેન્શન્સ શેર કરે છે, જેમ `default` ગ્રુપ કરે છે, તે બધાં તેને લોડ કરે છે, અને કયાં એકાઉન્ટ કરે છે તે `ccam ext` બતાવે છે ([Claude Code plugin](/docs/install#claude-code-plugin)). બીજું કંઈ બદલાતું નથી: તેને ચાલુ કરવાનું કોઈ સેટિંગ નથી, અને herdr ના pane માં ન હોય એવા સેશન પર તેની કોઈ અસર થતી નથી.

## pane માં સેશન શરૂ કરો

herdr ના pane માં ccam રોજની જેમ ચલાવો:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` કમાન્ડ `work` એકાઉન્ટ શરૂ કરે છે. `ccam "$(ccam pick)"` સૌથી વધુ જગ્યાવાળું એકાઉન્ટ શરૂ કરે છે, એટલે એક પછી એક ખોલેલાં pane તમારાં એકાઉન્ટ પર ફેલાય છે ([સ્ક્રિપ્ટ માટે એકાઉન્ટ પસંદ કરવું](/features/pick)). થોડી સેકન્ડમાં herdr ના સાઇડબારમાં pane નું નામ `claude` થી બદલાઈને `claude · work` થઈ જાય છે, એ જ લખાણ જે ccam ટર્મિનલના શીર્ષકમાં મૂકે છે. Claude Code બહાર નીકળે ત્યારે herdr નામ કાઢી નાખે છે.

## પાછું લાવવાથી શું પાછું આવે છે

એક turn પૂરો થયા પછી herdr જાણે છે કે pane ને ફરી કેવી રીતે ખોલવું. herdr ફરી શરૂ થાય ત્યારે તે pane ના ફોલ્ડરમાં, એટલે જે ફોલ્ડરની એ વાતચીત છે તેમાં, આ કમાન્ડ ચલાવે છે:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

વાતચીત `work` તરીકે ખૂલે છે, અને સેશન જેવું હતું તેવું પાછું આવે છે:

- **Permission mode અને effort.** turn પૂરો થયો ત્યારે સેશન જે mode માં હતું, તમે Shift+Tab થી બદલેલો mode પણ, અને effort નું સ્તર. `default` પણ લખવામાં આવે છે, એટલે એકાઉન્ટનું `permissions.defaultMode` સેટિંગ પાછા આવેલા સેશનને બીજો mode આપતું નથી.
- **`--resume` પાછા ન લાવે એવા શરૂઆતના flag.** સેશન શરૂ કરતી વખતે તમે આપેલા flag, જેમ કે `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` અને ટૂલ તથા system prompt ના flag. prompt, `--worktree` અને વાતચીત પસંદ કરતા flag બાકાત રહે છે. શેર કરેલા MCP સર્વર માટે કમાન્ડમાં કોઈ flag જોઈતો નથી, કારણ કે `ccam run` તેમને ફરી ઉમેરે છે.
- **Bypass mode ફક્ત ત્યારે જ, જ્યારે સેશન તેમાં જઈ શકે.** સેશન `bypassPermissions` mode માં (`--dangerously-skip-permissions` કે `--permission-mode bypassPermissions`) શરૂ થયું હોય, અથવા `--allow-dangerously-skip-permissions` સાથે, તો તે પાછો આવે છે. એ વગર શરૂ થયેલું સેશન bypass વગર પાછું આવે છે, વાતચીતની ફાઇલમાં ગમે તે લખેલું હોય. ccam આ Claude Code process ના પોતાના શરૂઆતના flag પરથી વાંચે છે, hook ના input, તેના environment variable કે વાતચીતની ફાઇલ પરથી નહીં, કારણ કે સેશનમાં ચાલતો કોઈ કમાન્ડ તેમને નકલી બનાવી કે બદલી શકે.
- **Windows પર ઓછું પાછું આવે છે.** ત્યાં ccam બીજા process ના શરૂઆતના flag વાંચી શકતું નથી, એટલે કમાન્ડમાં permission mode અને effort હોય છે, પણ કોઈ શરૂઆતનું flag નહીં, અને bypass ક્યારેય નહીં.

ccam કમાન્ડ એ જ રીતે બનાવે છે જે રીતે બીજા એકાઉન્ટ પર સેશન ખસે (`relay`, `auto_switch`) ત્યારે બનાવે છે, એટલે પાછું લાવવામાં અને ખસવામાં એક જ flag સાથે એકસરખું વર્તન થાય છે. જો કોઈ flag herdr ની પાછું લાવવાના કમાન્ડ માટેની મર્યાદા તોડે (system prompt માં `'`, કે 64 થી વધુ આર્ગ્યુમેન્ટ), તો કમાન્ડમાં ફક્ત mode અને effort રહે છે.

## મર્યાદાઓ

- **પહેલો turn પૂરો થાય તે પહેલાં.** Claude Code વાતચીતની ફાઇલ તમારા પહેલા prompt પછી લખે છે, અને જે વાતચીત અસ્તિત્વમાં નથી તેને ફરી ખોલી શકાતી નથી. એ પહેલાં herdr ફરી શરૂ થાય તો pane ને પાછું લાવી શકાતું નથી. સાઇડબારમાં નામ તો પહેલેથી હોય છે.
- **`/clear` પછી તરત.** નવા સેશનમાં હજી વાતચીતની ફાઇલ નથી, એટલે આગલો turn પૂરો ન થાય ત્યાં સુધી herdr `/clear` પહેલાંની વાતચીતનો કમાન્ડ રાખે છે. વચ્ચે ફરી શરૂ કરો તો જૂની વાતચીત ખૂલે છે.
- **જે pane માં Claude Code પહેલાં બહાર નીકળ્યું હોય.** આવા pane માં નવું સેશન શરૂ થાય ત્યારે મોકલેલું નામ herdr કદાચ છોડી દે. પહેલો turn પૂરો થયા પછી નામ દેખાય છે.
- **`--resume` કે `--continue` થી ખોલેલું સેશન.** ccam કમાન્ડ શરૂઆતમાં જ મોકલે છે, પણ herdr એ સમયે Claude Code ને હજી ઓળખ્યું ન હોય, તો તેને નકારે છે. પહેલા turn ના અંતે તે ફરી મોકલાય છે. એ પહેલાં ફરી શરૂ કરો તો pane ને પાછું લાવી શકાતું નથી.
- **`claude -w` સેશન.** Claude Code વાતચીત worktree ની નીચે સાચવે છે, અને herdr પાછું લાવવાનો કમાન્ડ pane ના ફોલ્ડરમાં ચલાવે છે, એટલે `--resume` તેને ન પણ શોધે. `--worktree` flag સાથે લઈ જવાતો નથી.
- **જૂનું herdr.** 0.9.2 પહેલાં herdr પાછું લાવવાના કમાન્ડને અવગણે છે.

આ herdr 0.9.5 ના ડૉક્યુમેન્ટેશન અને સોર્સને અનુસરે છે. herdr રિપોર્ટ કેવી રીતે લે છે તે બદલી શકે છે.

## Claude Code માટે herdr ઇન્ટિગ્રેશન

ccam સાથે તમારે `herdr integration install claude` ની જરૂર નથી, અને તેને ન ચલાવવું જ સારું. બંને હોય તો બંને pane ફરી ખોલશે, પહેલાં ccam નો કમાન્ડ. પણ જે pane વિશે ccam એ હજી જણાવ્યું નથી, જેમ કે જે તેનો પહેલો turn પૂરો થવાની રાહ જુએ છે, તે herdr ના પોતાના `claude --resume` પર પાછો જાય, જે `~/.claude` હેઠળ ખૂલે છે, કદાચ ખોટા એકાઉન્ટ તરીકે.

`herdr agent start --kind claude` pane ના શેલમાં `claude` ટાઇપ કરે છે, એટલે તે ccam માંથી પસાર થતો નથી: એ pane ને ccam તરફથી કોઈ એકાઉન્ટ, સાઇડબારનું નામ કે પાછું લાવવાનો કમાન્ડ મળતો નથી. તેને બદલે pane ખોલો અને તેના શેલમાં `ccam <name>` ચલાવો. બીજા એકાઉન્ટને pane માં task સોંપવા `ccam agent --pane` વાપરો ([નીચે](#agents-on-other-accounts-in-a-pane)).

## pane માં બીજાં એકાઉન્ટ પર agents

herdr ના pane માંના Claude Code સેશનમાંથી `ccam agent --pane "<task>"` task ને તમારા pane ની બાજુમાં નવા pane માં interactive Claude Code તરીકે ચલાવે છે, તમારા કોઈ એક એકાઉન્ટ તરીકે, જેમાં સેશનનું પોતાનું એકાઉન્ટ પણ આવે. સાઇડબાર pane ને `claude · <account> · agent` નામ આપે છે, agent ના permission prompt ના જવાબ તમે pane માં જ આપો છો, અને agent તમારી રાહ જોતો હોય ત્યારે herdr નોટિફિકેશન બતાવે છે. એ માટે ફક્ત herdr અને ccam જોઈએ, `ccam-herdr` plugin નહીં. આ pane માટે ccam herdr ને પાછું લાવવાનો કોઈ કમાન્ડ આપતું નથી: herdr ફરી શરૂ થયા પછી `ccam agent --pane --resume <id>` વાતચીતને આગળ ચલાવે છે. તે કેવી રીતે કામ કરે છે તે [herdr માં](/features/agent#in-herdr) સમજાવ્યું છે.

## ccam શું કરે છે

`ccam hook herdr` સેશનની શરૂઆતમાં અને દરેક turn ના અંતે ચાલે છે:

1. તે તપાસે છે કે તે herdr ના pane માં ચાલે છે (`HERDR_ENV=1`, `HERDR_PANE_ID` અને `HERDR_BIN_PATH` સેટ હોય). herdr ની બહાર હોય તો કંઈ વાંચતાં પહેલાં જ અટકી જાય છે.
2. જે સેશન પાસે કોઈ બેઠું નથી (`claude -p`, બૅકગ્રાઉન્ડ સેશન), `ccam agent` ના worker (`ccam agent --pane` પોતાના pane નું સાઇડબારનું નામ જાતે સેટ કરે છે), subagent ના turn, અને ccam એ શરૂ ન કર્યું હોય એવા સેશન માટે તે અટકી જાય છે.
3. તે herdr ને pane નું નામ જણાવે છે: `herdr pane report-metadata … --display-agent "claude · work"`.
4. વાતચીતની ફાઇલ હોય અને એકાઉન્ટની હોય, તો તે સેશનના mode, તેના effort અને Claude Code process ના શરૂઆતના flag પરથી પાછું લાવવાનો કમાન્ડ બનાવે છે, અને જણાવે છે: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

તે herdr સાથે ફક્ત `herdr` પ્રોગ્રામ દ્વારા વાત કરે છે, દરેક કૉલને 2 સેકન્ડ આપે છે, કોઈ પણ નિષ્ફળતા અવગણે છે, અને ક્યારેય કંઈ છાપતો નથી, એટલે herdr ન હોય કે ધીમું હોય તો hook ની ભૂલ તરીકે કંઈ દેખાતું નથી. તે ફક્ત નામ અને પાછું લાવવાનો કમાન્ડ સેટ કરે છે. agent ની સ્થિતિ તરીકે herdr જે બતાવે છે (working, idle, blocked), તે હજી herdr ની પોતાની છે, સ્ક્રીન પરથી નક્કી થયેલી. Claude Code બહાર નીકળતું herdr જુએ ત્યારે તે બંને કાઢી નાખે છે. herdr એ જ રિપોર્ટ ફરી લે તો કંઈ બદલાતું નથી, એટલે દર વખતે તેને ફરી મોકલવું નુકસાનકારક નથી, અને નકારાયેલા રિપોર્ટને બીજી તક એ રીતે જ મળે છે.

## મુશ્કેલી અને ઉકેલ

### દરેક સેશનની શરૂઆતે અને turn ના અંતે hook ની ભૂલ દેખાય છે

plugin તમારા ccam કરતાં નવું છે; તમારું ccam હજી `ccam hook herdr` ને ઓળખતું નથી (તમારા ccam માં કયા hook છે તે `ccam hook --help` બતાવે છે). `ccam update` ચલાવો.

### સાઇડબારમાં હજી `claude` દેખાય છે

pane માં `echo $HERDR_ENV` `1` છાપે છે કે નહીં, તમે સેશન `ccam <name>` થી શરૂ કર્યું છે કે નહીં (સાદું `claude` ccam નું નથી), અને એકાઉન્ટ plugin લોડ કરે છે કે નહીં તે તપાસો: `ccam ext` તેને બતાવે છે. જે pane માં Claude Code પહેલાં બહાર નીકળ્યું હોય, ત્યાં પહેલો turn પૂરો થાય ત્યારે નામ આવે છે ([મર્યાદાઓ](#limits)).

### herdr ફરી શરૂ થયા પછી pane ખોટા એકાઉન્ટ તરીકે ખૂલ્યો, કે બિલકુલ ખૂલ્યો નહીં

વાતચીતમાં હજી કોઈ turn પૂરો થયો ન હતો, અથવા herdr 0.9.2 કરતાં જૂનું છે, અથવા herdr ના પોતાના Claude Code ઇન્ટિગ્રેશને એવો pane ફરી ખોલ્યો જેના વિશે ccam એ હજી જણાવ્યું ન હતું ([ઉપર](#the-herdr-integration-for-claude-code)). હાથે આગળ વધવા pane ના ફોલ્ડરમાં `ccam work --resume` ચલાવો.

### પાછા લાવેલા સેશનમાં એક flag નથી

કમાન્ડમાં એ flag હોય છે જેનાથી Claude Code process શરૂ થયો હતો. તમે પછી સેટ કરેલો flag, જેમ કે `/add-dir` થી, તેમાં નથી. જે કમાન્ડ herdr ના નિયમો તોડે ([પાછું લાવવાથી શું પાછું આવે છે](#what-a-restore-brings-back) જુઓ), તેમાં ફક્ત mode અને effort રહે છે.

## સંબંધિત

- [એકાઉન્ટ સ્વિચ કરવું](/features/launch)
- [બીજાં એકાઉન્ટ પર subagents: herdr માં](/features/agent#in-herdr)
- [સ્ક્રિપ્ટ માટે એકાઉન્ટ પસંદ કરવું](/features/pick)
- [મર્યાદાએ પહોંચ્યા પછી ચાલુ રાખવું](/features/next)
- [ccam ઇન્સ્ટૉલ કરો](/docs/install)
