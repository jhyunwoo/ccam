---
title: "ccam સાથે Remote Control વાપરવું"
description: "ccam <name> rc થી કોઈ પણ એકાઉન્ટ તરીકે Claude Code Remote Control શરૂ કરો: લાગુ પડતા ઓપ્શન, ccam શેર કરેલા MCP સર્વર કૉપિ કરવાનું કેમ પૂછે અને મુશ્કેલીના ઉકેલ."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` Claude Code નું Remote Control `work` એકાઉન્ટ તરીકે શરૂ કરે છે, જેથી આ કમ્પ્યુટર પરનાં સેશન તમે claude.ai/code પરથી કે Claude મોબાઇલ ઍપમાંથી ચલાવી શકો. તે `claude rc` જેવું જ છે, ફક્ત એક ફરક સાથે: એકાઉન્ટ MCP સર્વર શેર કરતું હોય, તો ccam એક વાર પૂછે છે કે તેમને એકાઉન્ટની `.claude.json` માં કૉપિ કરવા કે નહીં, કારણ કે Remote Control નાં સેશન સર્વર ફક્ત એ જ ફાઇલમાંથી વાંચે છે.

## શરૂ કરો

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` Remote Control ને `work` એકાઉન્ટ તરીકે શરૂ કરે છે, અને `ccam 2 rc` તેને `ccam list` માં 2 નંબરવાળા એકાઉન્ટ તરીકે. `remote-control` એ `rc` નું લાંબું નામ છે. [શૉર્ટકટ](/features/shortcuts) પણ આ જ રીતે ચાલે છે: `ccwork rc` એટલે `ccam work rc`. જે ફોલ્ડરમાં કામ કરવું હોય ત્યાં કમાન્ડ ચલાવો, પછી claude.ai/code કે Claude ઍપ ખોલો. ત્યાં `work` વાળા જ Claude એકાઉન્ટથી સાઇન ઇન કરેલું હોવું જોઈએ.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` પછીના ઓપ્શન જેમના તેમ Remote Control ને જાય છે: `--name laptop` claude.ai/code માં દેખાતા સેશનને નામ આપે છે, અને `--spawn worktree` દરેક નવું સેશન તેના પોતાના git worktree માં શરૂ કરે છે ([Remote Control ના ઓપ્શન](#remote-control-options)).

```sh
ccam --dry-run work rc
```

એકાઉન્ટ પહેલાં મૂકેલું `--dry-run` કમાન્ડ ચલાવતું નથી, ફક્ત છાપે છે ([ccam ના ઓપ્શન](#ccam-options-and-settings)).

## ઓપ્શન

અહીં બે પ્રકારના ઓપ્શન ભેગા થાય છે. ccam ના પોતાના ઓપ્શન એકાઉન્ટના નામ પહેલાં આવે છે કે ccam નાં સેટિંગ્સમાં રહે છે. Remote Control ના ઓપ્શન `rc` પછી આવે છે અને જેમના તેમ Claude Code સુધી પહોંચે છે.

### ccam ના ઓપ્શન અને સેટિંગ્સ

| ઓપ્શન કે સેટિંગ | શું કરે છે | ડિફૉલ્ટ |
| --- | --- | --- |
| `--dry-run` (એકાઉન્ટ પહેલાં) | environment અને કમાન્ડ છાપે છે, અને MCP વિશેની સૂચના હોય તો તે પણ. ન કંઈ પૂછે છે, ન કૉપિ કરે છે | બંધ |
| `~/.config/ccam/config.toml` ની શરૂઆતમાં `mcp_strategy = "sync"` | Remote Control હોય કે ન હોય, દરેક લૉન્ચ પહેલાં ગ્રુપના સર્વર `.claude.json` માં કૉપિ કરે છે, તેથી ccam ક્યારેય કંઈ પૂછતું નથી | `"flag"` |
| `ccam group leave <group> work` | એકાઉન્ટ સાથે MCP શેર કરતા ગ્રુપમાંથી એકાઉન્ટને બહાર કાઢે છે. ગ્રુપના સર્વર તેની `.claude.json` માં તેના પોતાના સર્વર તરીકે કૉપિ થાય છે, તેથી Remote Control ને તે મળે છે અને ccam કંઈ પૂછતું નથી; `--fresh` સાથે એકાઉન્ટ ફક્ત પોતાના સર્વરથી શરૂ થાય છે | `default` માં |

એકાઉન્ટ MCP સર્વર શેર કરતું હોય અને તેની `.claude.json` માં ગ્રુપની હાલની યાદી ન હોય, કે કૉપિ કરેલો કોઈ સર્વર તેમાંથી ગાયબ હોય ત્યારે ccam પૂછે છે: `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` સર્વર કૉપિ કરે છે; `N` કે Enter તેમના વગર શરૂ કરે છે.

### Remote Control ના ઓપ્શન

`rc` પછીનું બધું Claude Code નું છે. નીચે Claude Code 2.1.304 ના `claude remote-control` ના ઓપ્શન છે; તમારા વર્ઝનની યાદી `ccam work rc --help` છાપે છે.

| ઓપ્શન | શું કરે છે |
| --- | --- |
| `--name <name>` | claude.ai/code માં દેખાતું સેશનનું નામ |
| `--remote-control-session-name-prefix <prefix>` | આપમેળે બનતાં સેશન-નામોનો prefix (ડિફૉલ્ટ: host નું નામ) |
| `-c`, `--continue` | લગભગ 4 કલાકની અંદર, આ ફોલ્ડર માટે Remote Control એ છેલ્લે નોંધેલા સેશન સાથે ફરી જોડાય છે |
| `--session-id <id>` | કોઈ ચોક્કસ સેશન સાથે ફરી જોડાય છે |
| `--permission-mode <mode>` | નવાં સેશનનો permission mode: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` કે `plan` |
| `--spawn <mode>` | `same-dir` (ડિફૉલ્ટ), `worktree` (દરેક સેશન માટે એક git worktree) કે `session` (એક જ સેશન; તે પૂરું થાય ત્યારે Remote Control પણ બંધ થાય છે) |
| `--capacity <N>` | `same-dir` અને `worktree` mode માં એકસાથે ચાલી શકે તેટલાં સેશનની મહત્તમ સંખ્યા (ડિફૉલ્ટ 32) |
| `--[no-]create-session-in-dir` | શરૂ થતાં જ હાલના ફોલ્ડરમાં પહેલું સેશન બનાવે છે (ડિફૉલ્ટ ચાલુ) |
| `--[no-]chrome` | નવાં સેશન માટે Claude in Chrome (ડિફૉલ્ટ બંધ) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | debug અને વિગતવાર output |

Claude Code ની જેમ જ ccam પણ ઓપ્શન અને તેમનાં મૂલ્યો છોડીને Claude Code નો કમાન્ડ શોધે છે, તેથી `ccam work rc --name laptop` અને `ccam work --model opus rc` બંને Remote Control શરૂ કરે છે. ccam જે ઓપ્શન ઓળખતું નથી, તેને મૂલ્ય વગરનો ગણે છે; સલામતી માટે `rc` ને એકાઉન્ટના નામ પછી તરત મૂકો.

## ccam શું કરે છે

લૉન્ચમાં હંમેશનાં પગલાં જ થાય છે ([એકાઉન્ટ સ્વિચ કરવું](/features/launch)), ફક્ત MCP વાળા પગલામાં એક ફેરફાર છે:

<!-- motion:launch-rc -->

1. કોઈ પણ લૉન્ચની જેમ ccam એકાઉન્ટ શોધે છે, તેની શેર લિંક તપાસે છે અને `claude` નો પાથ શોધી કાઢે છે.
2. કમાન્ડ `rc` કે `remote-control` છે એ જોઈને તે `--mcp-config` ઉમેરતું નથી.
3. એકાઉન્ટ MCP સર્વર શેર કરતું હોય, તો તે ગ્રુપની `mcp.json` ને `~/.local/state/ccam/mcp/work/` માંના `sync-stamp` સાથે સરખાવે છે, અને તપાસે છે કે ગ્રુપનો દરેક સર્વર હજી `.claude.json` માં છે કે નહીં. `.claude.json` માં હાલના સર્વર પહેલેથી હોય, કે ગ્રુપમાં એક પણ સર્વર ન હોય, તો તે સીધું પગલું 6 પર જાય છે.
4. નહીં તો સેશનને જે સર્વર નહીં મળે તેમનાં નામ તે બતાવે છે:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. જવાબ `y` હોય, તો તે `.claude.json` નો બૅકઅપ સેવ કરે છે, Claude Code નો પોતાનો lock લે છે, ગ્રુપના સર્વર `mcpServers` માં ઉમેરે છે અને એકાઉન્ટના બીજા સર્વર રહેવા દે છે. ગ્રુપના કોઈ સર્વર જેવા જ નામનો એકાઉન્ટનો પોતાનો સર્વર હોય, તો ccam એકાઉન્ટનો સર્વર રાખે છે અને એ વિશે જણાવે છે. જવાબ `N` હોય, ટર્મિનલ ન હોય, કે એકાઉન્ટ ચાલતું હોય, તો તે કંઈ બદલતું નથી અને એ વિશે જણાવે છે:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. તે સેશન નોંધે છે, `CLAUDE_CONFIG_DIR` ને એકાઉન્ટના ફોલ્ડર પર સેટ કરે છે, અને `exec` વડે પોતાની જગ્યાએ `claude rc` ચલાવે છે.

પછી Remote Control સર્વર તરીકે ચાલતું રહે છે. તમારા માટે તે જે પણ સેશન શરૂ કરે, તે એ process નું child હોય છે, તેથી `work` તરીકે ચાલે છે: `work` ના લૉગિન, સેટિંગ્સ અને વાતચીતના ઇતિહાસ સાથે, અને તેનો વપરાશ `work` ની વપરાશ મર્યાદામાં ગણાય છે. ccam એ શરૂ કરેલો Remote Control સર્વર ચાલતો હોય ત્યાં સુધી ccam એકાઉન્ટને ચાલતું ગણે છે. સાદા `claude remote-control` થી શરૂ થયેલો સર્વર તેમાં સેશન હોય ત્યારે જ ગણાય છે; હજી એક પણ સેશન વગરનો સર્વર ccam ને દેખાતો નથી.

dry run આ ફરક બતાવે છે. સામાન્ય લૉન્ચ ગ્રુપના સર્વરને આર્ગ્યુમેન્ટ તરીકે સાથે લઈ જાય છે, Remote Control નહીં:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## એ આ રીતે કેમ કામ કરે છે

**Remote Control `--mcp-config` લેતું નથી.** સામાન્ય લૉન્ચમાં ccam ગ્રુપના સર્વર Claude Code ને `--mcp-config=<path>` તરીકે આપે છે, અને Claude Code ની ફાઇલોમાં ક્યારેય લખતું નથી. `claude remote-control` આ ઓપ્શન પોતાના કમાન્ડ-નામ પહેલાં આવે તો નકારે છે, અને પછી આવે તો પણ સ્વીકારતું નથી. તેથી ccam 0.6.0 પહેલાં MCP સર્વર શેર કરતા દરેક એકાઉન્ટ માટે `ccam work rc` નિષ્ફળ જતું. હવે ccam એ ઓપ્શન ઉમેરતું જ નથી.

**તેનાં સેશન સર્વર ફક્ત `.claude.json` માંથી વાંચે છે.** Remote Control જે સેશન શરૂ કરે છે, તેમને કમાન્ડ લાઇનના ઓપ્શન વારસામાં મળતા નથી. user MCP સર્વર તેમને એક જ જગ્યાએથી મળે છે: એકાઉન્ટની `.claude.json`. એ ફાઇલમાં એકાઉન્ટના લૉગિનની વિગતો અને દરેક ફોલ્ડરની સ્થિતિ પણ હોય છે, તેથી `settings.json` ની જેમ ccam તેને શેર કરેલી નકલ સાથે લિંક કરી શકતું નથી. સેશનને શેર કરેલી યાદી આપવાનો એકમાત્ર રસ્તો સર્વરને આ ફાઇલમાં કૉપિ કરવાનો છે.

**લખતાં પહેલાં ccam પૂછે છે.** ડિફૉલ્ટ flag વ્યૂહરચનામાં ccam લૉન્ચ વખતે `.claude.json` ને અડતું નથી. Remote Control એકમાત્ર લૉન્ચ છે જેમાં ત્યાં લખવું પડે છે, તેથી ccam પહેલાં પૂછે છે, બૅકઅપ રાખે છે, અને `mcpServers` સિવાય કંઈ બદલતું નથી. (લૉન્ચ સિવાય, MCP શેરિંગ છોડવું કે તેમાં ફરી જોડાવું અને `ccam mcp import` પણ ત્યાં લખે છે, અને તેમની યોજનામાં એ લખેલું હોય છે.)

**એકાઉન્ટ ચાલતું હોય ત્યારે તે લખતું નથી.** સેશન દરમિયાન Claude Code `.claude.json` ફરી ફરી લખે છે, તેથી બહારથી કરેલો ફેરફાર ખોવાઈ જાય કે તેના પર બીજું લખાઈ જાય. એટલે જ એકાઉન્ટનું કોઈ પણ સેશન ચાલતું હોય ત્યારે ccam કૉપિ કરતું નથી, પછી ભલે તે બીજો Remote Control સર્વર હોય કે ccam વગર શરૂ કરેલું Claude Code.

**દરેક ફેરફાર પછી એક જ વાર પૂછે છે.** કૉપિ પછી `sync-stamp` માં ગ્રુપની `mcp.json` ના છેલ્લા ફેરફારનો સમય રહે છે. એ ફાઇલ બદલાય (જેમ કે `ccam mcp add` પછી) કે કૉપિ કરેલો કોઈ સર્વર `.claude.json` માંથી ગાયબ થાય, ત્યારે જ ccam ફરી પૂછે છે. તમે `N` કહ્યું હોય, તો હજી કોઈ નકલ બની જ નથી, તેથી દરેક Remote Control લૉન્ચ વખતે ccam પૂછે છે.

**`ccam mcp` નકલોને તાજી રાખે છે.** નામ ટકરાય ત્યારે `.claude.json` ની એન્ટ્રીને `--mcp-config` કરતાં અગ્રતા મળે છે, તેથી જૂની નકલ સામાન્ય લૉન્ચમાં પણ નવી વ્યાખ્યાને ઢાંકી દે. આ કારણે `ccam mcp add`, `add-json`, `remove` અને `import`, તથા `ccam migrate` ચાલતાં ન હોય તેવાં બધાં એકાઉન્ટની નકલો અપડેટ કરે છે, અને કોઈ નકલ બદલાય ત્યારે જણાવે છે:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**ટર્મિનલ ન હોય તો જવાબ "ના" ગણાય છે.** Remote Control ઘણી વાર સ્ક્રિપ્ટ, service કે `nohup` થી ચાલે છે, જ્યાં જવાબ આપનાર કોઈ હોતું નથી. ત્યારે ccam રાહ જોવાને બદલે સર્વર વગર શરૂ કરે છે.

## મુશ્કેલી અને ઉકેલ

### Remote Control સેશનમાં શેર કરેલા MCP સર્વર નથી

પ્રશ્નનો જવાબ `N` અપાયો હતો, ટર્મિનલ નહોતું, કે એકાઉન્ટ ચાલતું હતું. Remote Control બંધ કરો, એકાઉન્ટનાં બીજાં સેશન બંધ કરો, અને ટર્મિનલમાં `ccam work rc` ફરી ચલાવો; જવાબમાં `y` આપો. આ પ્રશ્ન ફરી ન જોઈતો હોય, તો `~/.config/ccam/config.toml` માં `mcp_strategy = "sync"` સેટ કરો. સેશનમાં પહેલેથી લોડ થયેલા સર્વર સેશન ચાલે ત્યાં સુધી બદલાતા નથી, તેથી કૉપિ પછી નવું સેશન શરૂ કરો.

### "Account work is running, so its .claude.json is left alone"

`work` નું કોઈ સેશન હજી ખુલ્લું છે: સામાન્ય `ccam work`, શૉર્ટકટ, કે બીજો Remote Control સર્વર. તેમાંથી બહાર નીકળો અને `ccam work rc` ફરી ચલાવો. બીજાં એકાઉન્ટનાં સેશન આમાં ગણાતાં નથી.

### ccam દર વખતે પૂછે છે

તમે હજી સર્વર કૉપિ કર્યા નથી. એક વાર `y` આપો, કે `mcp_strategy = "sync"` સેટ કરો. Remote Control માં સર્વર ક્યારેય ન જોઈતા હોય, તો સર્વર રાખ્યા વગર એકાઉન્ટ સાથે MCP શેર કરવાનું બંધ કરો: `ccam group leave default work --fresh`, કે MCP ને એવા અલગ ગ્રુપમાં રાખો જેમાં એ એકાઉન્ટ ન હોય. સાદું `ccam group leave` ગ્રુપના સર્વર એકાઉન્ટની `.claude.json` માં કૉપિ કરે છે, તેથી Remote Control ને તે મળે છે.

### `ccam work rc` `--mcp-config` વિશેની ભૂલ સાથે તરત નિષ્ફળ જાય છે

તમારું ccam 0.6.0 કરતાં જૂનું છે અને Remote Control ને `--mcp-config` આપે છે. `ccam update` ચલાવો. તાજા ccam સાથે પણ આ જ ભૂલ આવે, તો તેનો અર્થ એ કે `rc` પહેલાં મૂલ્યવાળો કોઈ અજાણ્યો ઓપ્શન આવ્યો હતો, અને ccam એ મૂલ્યને કમાન્ડ સમજી બેઠું; `rc` ને એકાઉન્ટના નામ પછી તરત મૂકો.

### `ccam mcp` થી કરેલો ફેરફાર Remote Control સુધી પહોંચતો નથી

`ccam mcp add` અને `remove` ફક્ત ચાલતાં ન હોય તેવાં એકાઉન્ટની નકલો અપડેટ કરે છે, અને એ વિશે જણાવે છે: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control બંધ કરીને ફરી શરૂ કરો; ccam બદલાયેલી `mcp.json` જોઈને ફરી પૂછે છે.

### ગ્રુપના સર્વરને બદલે મારો પોતાનો સર્વર વપરાય છે

ગ્રુપના કોઈ સર્વર જેવા જ નામનો એકાઉન્ટનો પોતાનો સર્વર હોય, તો કૉપિ તેને જેમનો તેમ રહેવા દે છે અને આમ જણાવે છે: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. ગ્રુપનો સર્વર વાપરવો હોય, તો એકાઉન્ટનો સર્વર દૂર કરો (`claude mcp remove -s user <name>`); તમારું વર્ઝન દરેક એકાઉન્ટને આપવું હોય, તો તેને `ccam mcp import work <server> --force` વડે ગ્રુપમાં ખસેડો. `.claude.json` ના બૅકઅપ `~/.local/state/ccam/mcp/work/backups/` માં છે, જ્યાં સૌથી નવા પાંચ સચવાય છે.

### કૉપિ કરેલા સર્વર દૂર કરવા છે

`ccam mcp remove <server>` સર્વરને ગ્રુપમાંથી અને દરેક નકલમાંથી દૂર કરે છે. કૉપિ પહેલાંની સ્થિતિમાં પાછા જવું હોય, તો એકાઉન્ટનું એક પણ સેશન ચાલતું ન હોય ત્યારે `~/.local/state/ccam/mcp/work/backups/` માંથી સૌથી નવો બૅકઅપ પાછો મૂકો.

### Remote Control ફોલ્ડર પર વિશ્વાસ કરવો કે નહીં તે પૂછે છે, કે ટર્મિનલ વગર બંધ થઈ જાય છે

ફોલ્ડર પરનો વિશ્વાસ દરેક એકાઉન્ટ માટે `.claude.json` માં અલગ સચવાય છે, તેથી `personal` તરીકે તમે જે ફોલ્ડર પર વિશ્વાસ મૂક્યો હોય તે `work` માટે નવું છે. એ ફોલ્ડરમાં એક વાર `ccam work` ચલાવીને સ્વીકારો, પછી ત્યાં Remote Control શરૂ કરો.

### "You must be logged in with a Claude account that has a subscription"

Remote Control માટે Claude subscription વાળું લૉગિન જોઈએ. `ccam list` માં એકાઉન્ટનો ઇમેઇલ તપાસો, અને જરૂર હોય તો `ccam login work` વડે ફરી સાઇન ઇન કરો.

### ફોન પર સેશન દેખાતું નથી

Claude ઍપ કે claude.ai/code બીજા Claude એકાઉન્ટથી સાઇન ઇન છે. `ccam list` માં `work` માટે દેખાતા ઇમેઇલ સાથે તેને સરખાવો.

### ccam ચેતવે છે કે આ ફોલ્ડરમાં બીજું Claude Code સેશન વાતચીતનો ઇતિહાસ શેર કરે છે

ઇતિહાસ શેર કરતા એ જ ગ્રુપનું બીજું એકાઉન્ટ એ જ ફોલ્ડરમાં ચાલે છે. બંને એકાઉન્ટમાંથી એક જ વાતચીત આગળ ચલાવતાં સેશન ઇતિહાસમાં ગૂંચવાડો કરી શકે છે. બંને અલગ અલગ વાતચીત પર કામ કરવાનાં હોય તો જ `y` આપો, નહીં તો Remote Control બીજા ફોલ્ડરમાં શરૂ કરો.

## સંબંધિત

- [એકાઉન્ટ સ્વિચ કરવું](/features/launch)
- [શેર કરેલા MCP સર્વર](/features/mcp)
- [એકાઉન્ટ વચ્ચે શેરિંગ](/features/share)
- [એકાઉન્ટ ઉમેરવાં](/features/accounts)
