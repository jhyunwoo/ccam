---
title: "શેર કરેલા MCP સર્વર"
description: "ccam mcp add, add-json, list, remove અને import વડે દરેક ગ્રુપ માટે MCP સર્વરની એક યાદી રાખો, જે --mcp-config થી અપાય છે કે દરેક એકાઉન્ટમાં sync થાય છે."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

`ccam mcp` વડે MCP સર્વર એક જ વાર ઉમેરો અને તે તમારાં બધાં એકાઉન્ટને મળે; કોઈ એક સેશનની અંદર ઉમેરેલો સર્વર બીજાં એકાઉન્ટ સાથે શેર કરવા `ccam mcp import` વાપરો. Claude Code user MCP સર્વર `.claude.json` માં રાખે છે, અને એકાઉન્ટનું લૉગિન પણ એ જ ફાઇલમાં હોય છે, તેથી એ ફાઇલ એકાઉન્ટ વચ્ચે શેર કરી શકાતી નથી. એને બદલે ccam શેર કરેલા સર્વર ગ્રુપની `mcp.json` ફાઇલમાં રાખે છે અને લૉન્ચ વખતે ગ્રુપના દરેક એકાઉન્ટને એ ફાઇલ આપે છે.

## ઉપયોગ

`ccam mcp list` કંઈ બદલતું નથી અને `--dry-run` સ્વીકારે છે; `add`, `add-json`, `remove` અને `import` આ ઓપ્શન નકારે છે અને કંઈ બદલતા નથી. એમાંથી કોઈ પણ પછી `-h` કે `--help` લખો તો તેની મદદ દેખાય છે.

### સર્વર ઉમેરવો

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` local (stdio) સર્વર ઉમેરે છે: Claude Code `--` પછીનો કમાન્ડ તેના આર્ગ્યુમેન્ટ સાથે ચલાવે છે. `-e` કે `--env KEY=VALUE` એ કમાન્ડને environment variable આપે છે, અને એક કરતાં વધુ વાર આપી શકાય છે.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` એવો remote સર્વર ઉમેરે છે જેના સુધી Claude Code નેટવર્ક પર પહોંચે છે. કઈ રીતે પહોંચવું તે `--transport` નક્કી કરે છે: `http` (ડિફૉલ્ટ) કે `sse`. `--header 'Name: value'` દરેક request સાથે ટોકન જેવો HTTP header મોકલે છે, અને એક કરતાં વધુ વાર આપી શકાય છે. `add` ને `--` પછી કમાન્ડ કે `--url` બેમાંથી એક જોઈએ; નહીં તો તે `a command to run (after --) or --url is required` સાથે નિષ્ફળ જાય છે. `--header` ફક્ત `--url` વાળા સર્વરને લાગુ પડે છે, અને `--env` ફક્ત કમાન્ડવાળા સર્વરને.

ફેરફાર દરેક એકાઉન્ટના આગલા લૉન્ચથી લાગુ પડે છે; ચાલતાં સેશન જે સર્વર સાથે શરૂ થયાં હતાં તે જ વાપરતાં રહે છે:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

ગ્રુપમાં પહેલેથી હોય તેવું નામ ફરી ઉમેરો, તો તેની વ્યાખ્યા બદલાય છે અને `added` ને બદલે `updated` છપાય છે. એકાઉન્ટ એ ગ્રુપમાં હોય અને ગ્રુપ MCP શેર કરતું હોય (`ccam group set <group> --add mcp`) તો જ સર્વર એ એકાઉન્ટ સુધી પહોંચે છે; ગ્રુપ MCP શેર ન કરતું હોય, તો `add` એ જણાવે છે.

### JSON થી સર્વર ઉમેરવો

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` એ જ JSON લે છે જે `claude mcp add-json` લે છે. વ્યાખ્યા `command` કે `url` વાળો object હોવી જોઈએ.

### ગ્રુપ પસંદ કરવું

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` કે `--group` સર્વરને બીજા ગ્રુપમાં મૂકે છે. એ ન આપો તો `add`, `add-json` અને `remove` માટે, કોઈ એકાઉન્ટ જેના દ્વારા MCP શેર કરતું હોય એવું એક જ ગ્રુપ હોય તો એ ગ્રુપ વપરાય છે; નહીં તો `default`. `import` હંમેશાં એ ગ્રુપ વાપરે છે જેના દ્વારા એકાઉન્ટ MCP શેર કરે છે, અને `list` દરેક ગ્રુપ બતાવે છે, તેથી આ બંને પર `-g` ની કોઈ અસર થતી નથી.

### સર્વરની યાદી જોવી અને સર્વર દૂર કરવો

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` દરેક ગ્રુપના સર્વર બતાવે છે:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

ગ્રુપની નીચે બીજાં એકાઉન્ટ સુધી ન પહોંચતા દરેક સર્વરનું નામ આવે છે:

- કોઈ એકાઉન્ટે ફક્ત પોતાના માટે ઉમેરેલો સર્વર: `only in account work: pg`;
- ફક્ત એક ફોલ્ડર માટે ઉમેરેલો સર્વર (સાદું `claude mcp add`, નીચે જુઓ): `only in account side, for /home/me/code/app only: notes`;
- એકાઉન્ટના પોતાના સર્વરનું નામ ગ્રુપના કોઈ સર્વર જેવું જ હોય ત્યારે: `account work has its own …, used in its sessions in place of the group's`;
- આ ફોલ્ડરની `.mcp.json`, અને જે એકાઉન્ટની મંજૂરીની તે રાહ જુએ છે તેમનાં નામ (`waiting for approval in`);
- કોઈ એકાઉન્ટમાં ન હોય અને ફક્ત સાદા claude ની ફાઇલમાં હોય તેવા સર્વર (`in no account, only in ~/.claude.json (plain claude's)`), અને તેમને કૉપિ કરતો [`ccam migrate --mcp`](/features/migrate) કમાન્ડ.

`ccam mcp remove ctx` સર્વરને ગ્રુપમાંથી, અને Remote Control લૉન્ચ વખતે એકાઉન્ટની `.claude.json` માં બનેલી નકલોમાંથી પણ દૂર કરે છે.

### એકાઉન્ટના પોતાના સર્વર શેર કરવા

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` ફક્ત `work` પાસે હોય તેવા સર્વરને (ફક્ત એક ફોલ્ડર માટેના સર્વર સહિત) એ એકાઉન્ટ જેના દ્વારા MCP શેર કરે છે તે ગ્રુપમાં ખસેડે છે, અને બૅકઅપ લીધા પછી તેમને તેની `.claude.json` માંથી દૂર કરે છે. જે સર્વરનું નામ ગ્રુપમાં જુદી વ્યાખ્યા માટે પહેલેથી વપરાતું હોય, તે છોડી દેવાય છે. એને બદલે `--force` જૂની `mcp.json` સાચવીને ગ્રુપની વ્યાખ્યા બદલી નાખે છે, અને `--keep-local` એકાઉન્ટની `.claude.json` માંની એન્ટ્રીઓ જેમ છે તેમ રહેવા દે છે ([કેવી રીતે](#leaving-and-joining)).

## કેવી રીતે કામ કરે છે

સંકળાયેલી ફાઇલો:

- `~/.local/share/ccam/groups/<group>/mcp.json`: શેર કરેલા સર્વર, `{"mcpServers": {…}}` રૂપે, એટલે કે `--mcp-config` વાંચે છે એ ફૉર્મેટમાં. આ ફાઇલ પહેલાં કામચલાઉ ફાઇલમાં લખાય છે અને પછી rename થાય છે; તેનો mode `0600` હોય છે, કારણ કે સર્વરની એન્ટ્રીઓમાં ઘણી વાર API key હોય છે. વળી તે ફક્ત `<group>/.mcp.json.lock` lock હેઠળ જ લખાય છે, તેથી એક જ સમયે ચાલતા બે `ccam mcp add` કમાન્ડ બંને પોતપોતાના સર્વર સાચવી રાખે છે.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: Claude Code ની પોતાની ફાઇલ, જેમાં એકાઉન્ટના સર્વર હોય છે. ccam તેમાંથી ફક્ત `mcpServers` નું મૂલ્ય વાંચે છે, અને એ માટે ફક્ત એ એક key શોધે છે; લૉન્ચ વખતે તે આખી ફાઇલ ક્યારેય parse કરતું નથી.
- `~/.local/state/ccam/mcp/<name>/`: `seen` ફાઇલ, `sync-stamp` (ccam એ લખેલી દરેક નકલના hash સાથે, જેથી કોઈએ ન બદલેલી નકલ અને તમે ફેરફાર કરેલી નકલ વચ્ચેનો ફરક ખબર પડે), `sync-checked` (sync વ્યૂહરચનાએ છેલ્લે શું જોયું હતું), `kept` (MCP શેરિંગ છોડતી વખતે એકાઉન્ટે રાખેલા સર્વર) અને `.claude.json` ના બૅકઅપ.

વ્યૂહરચના બે છે, અને `~/.config/ccam/config.toml` માંનું `mcp_strategy` તેમાંથી એક પસંદ કરે છે. ડિફૉલ્ટ flag વ્યૂહરચના છે:

<!-- motion:mcp-flag -->

1. ccam એકાઉન્ટનું MCP ગ્રુપ શોધે છે, અને એક `stat` વડે તપાસે છે કે ગ્રુપની `mcp.json` છે કે નહીં; ફાઇલ parse કરતું નથી.
2. ccam `--mcp-config=<path>` ને `claude` પછી તરત, તમારા પોતાના આર્ગ્યુમેન્ટની આગળ મૂકે છે, તેથી તમારા પોતાના `--mcp-config` કે `--strict-mcp-config` તેની ઉપર લાગુ પડતા રહે છે.
3. ccam તપાસે છે કે છેલ્લા લૉન્ચ પછી એકાઉન્ટની `.claude.json` બદલાઈ છે કે નહીં, અને બદલાઈ હોય તો જ તેના સર્વર parse કરે છે.
4. ccam પોતાની જગ્યાએ Claude Code ચલાવે છે (`exec`).

આ આર્ગ્યુમેન્ટ `claude` પછી તરત, તમારા આર્ગ્યુમેન્ટની આગળ આવે છે:

<!-- motion:launch-mcp -->

પાથ બે નહીં, એક જ આર્ગ્યુમેન્ટ તરીકે જાય છે: `--mcp-config=<path>`. Claude Code નો `--mcp-config` એકથી વધુ મૂલ્ય લે છે, તેથી `claude --mcp-config a.json "prompt"` prompt ને બીજી કૉન્ફિગ ફાઇલ સમજીને વાંચે અને `MCP config file not found` સાથે નિષ્ફળ જાય. એક આર્ગ્યુમેન્ટવાળા રૂપમાં આ સમસ્યા આવતી નથી, તેથી તેના પછી prompt કે subcommand આપી શકાય છે. Claude Code જે રીતે આર્ગ્યુમેન્ટમાંથી પોતાનો subcommand વાંચે છે, એ જ રીતે ccam પણ ઓપ્શન અને તેમનાં મૂલ્યો છોડીને તેને વાંચે છે. જ્યાં Claude Code આ flag નકારે છે, ત્યાં ccam તે ઉમેરતું નથી: `remote-control` કે `rc` માટે (નીચે જુઓ), પહેલા આર્ગ્યુમેન્ટ તરીકે આપેલા બૅકગ્રાઉન્ડ સેશનના કમાન્ડ (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`) માટે, અને `ccam work mcp list`, `get` તથા `remove` માટે. આ ત્રણ માટે ccam એને બદલે standard error પર ગ્રુપના સર્વરનાં નામ છાપે છે:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

બાકીના દરેક subcommand અને દરેક સેશનમાં flag રહે છે. Claude Code એકાઉન્ટના પોતાના સર્વર ઉપરાંત `--mcp-config` ના સર્વર પણ લોડ કરે છે; બંનેમાં એક જ નામ હોય તો `.claude.json` ની એન્ટ્રીને અગ્રતા મળે છે. flag વ્યૂહરચના `.claude.json` માં ફક્ત આ કિસ્સામાં જ લખે છે: Remote Control માટે, એકાઉન્ટ MCP શેરિંગ છોડે કે ફરી જોડાય ત્યારે ([નીચે જુઓ](#leaving-and-joining)), અને `ccam mcp import` માટે.

`claude remote-control` (`rc`) `--mcp-config` લેતું નથી, અને તેનાં સેશન સર્વર ફક્ત `.claude.json` માંથી વાંચે છે. `ccam work rc` માટે ccam flag ઉમેરતું નથી, અને ટર્મિનલ પર પૂછે છે કે ગ્રુપના સર્વર `.claude.json` માં કૉપિ કરવા કે નહીં; કૉપિ `sync` વ્યૂહરચનાની જેમ બૅકઅપ સાથે થાય છે. નકલ બને ત્યાં સુધી ccam દર વખતે પૂછે છે; પછી ગ્રુપની `mcp.json` બદલાય કે કૉપિ કરેલો કોઈ સર્વર ગાયબ થાય ત્યારે જ ફરી પૂછે છે ([Remote Control](/guides/remote-control#what-ccam-does)). એક જ નામ હોય ત્યારે આવી નકલને `--mcp-config` કરતાં અગ્રતા મળે છે, તેથી `ccam mcp add`, `add-json`, `remove` અને `import` ગ્રુપનાં બીજાં એકાઉન્ટ પાસેની નકલો પણ અપડેટ કરે છે:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

કોઈ નકલ બદલાઈ હોય ત્યારે જ `✓ Updated` વાળી લાઇન દેખાય છે. ccam ના જૂના વર્ઝને બનાવેલી નકલ અને `ccam migrate` પછીની નકલ પણ આ જ રીતે અપડેટ થાય છે.

સેશનની અંદર `claude mcp add` વડે ઉમેરેલો સર્વર ફક્ત એ એકાઉન્ટની `.claude.json` માં જાય છે. સાદું `claude mcp add` local scope વાપરે છે: સર્વર ફક્ત એ એક એકાઉન્ટ માટે, એ એક ફોલ્ડરમાં લોડ થાય છે (`-s user` આપો તો એકાઉન્ટને દરેક ફોલ્ડરમાં મળે છે). આ થાય ત્યારે ccam તેને જોઈ શકતું નથી, કારણ કે ત્યાં સુધીમાં Claude Code એ ccam ની process ની જગ્યા લઈ લીધી હોય છે; તેથી ccam આગલા લૉન્ચ વખતે તપાસે છે. `seen` ફાઇલમાં `.claude.json` ના છેલ્લા ફેરફારનો સમય અને પહેલેથી જણાવેલાં સર્વરનાં નામ હોય છે. સમય જુદો હોય, તો ccam નામોને ગ્રુપ સાથે સરખાવે છે અને કોઈ input ની રાહ જોયા વગર દરેક નવા સર્વર માટે એક વાર સૂચના છાપે છે. બંને વ્યૂહરચનામાં આવું થાય છે:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

ગ્રુપના કોઈ સર્વરના નામવાળો એકાઉન્ટનો પોતાનો સર્વર હોય, તો સૂચના તેનું નામ પણ આપે છે, કારણ કે એ એકાઉન્ટનાં સેશનમાં એકાઉન્ટના સર્વરને જ અગ્રતા મળે છે.

`mcp_strategy = "sync"` હોય ત્યારે સર્વર `claude mcp list` અને `/mcp` માં સામાન્ય user સર્વર તરીકે દેખાય છે, અને ccam લૉન્ચ પહેલાં તેમને દરેક એકાઉન્ટની `.claude.json` માં લખે છે:

<!-- motion:mcp-sync -->

1. ccam ગ્રુપની `mcp.json` ના છેલ્લા ફેરફારના સમયને `sync-stamp` સાથે, અને એકાઉન્ટની `.claude.json` ને છેલ્લે જોયેલી સ્થિતિ સાથે સરખાવે છે. બેમાંથી કંઈ બદલાયું ન હોય, તો બીજું કંઈ થતું નથી. નહીં તો તે એ પણ તપાસે છે કે ગ્રુપનો દરેક સર્વર હજી `.claude.json` માં છે કે નહીં, અને ગાયબ થયેલી નકલ પાછી મૂકે છે (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. તે Claude Code નો પોતાનો lock લે છે: ફાઇલની બાજુમાં `mkdir` વડે બનતું `.claude.json.lock` ફોલ્ડર. તે 2 સેકન્ડ સુધી રાહ જુએ છે, અને Claude Code ની lock library ની જેમ 10 સેકન્ડથી જૂના lock ને નકામો (stale) ગણે છે.
3. તે હાલની `.claude.json` ને સ્ટેટ ફોલ્ડરના `backups/` માં સાચવે છે, અને સૌથી નવા 5 બૅકઅપ રાખે છે.
4. તે ગ્રુપનો દરેક સર્વર `mcpServers` માં સેટ કરે છે, પોતે અગાઉ લખેલા પણ હવે ગ્રુપમાં ન હોય તેવા સર્વર દૂર કરે છે, અને કંઈ બદલાયું હોય તો જ ફાઇલને તેના મૂળ mode સાથે atomic રીતે લખે છે. તે ફક્ત પોતે લખેલી અને ત્યાર પછી કોઈએ ન બદલેલી નકલો જ બદલે છે કે દૂર કરે છે. એકાઉન્ટ પાસે ગ્રુપના કોઈ સર્વર જેવા જ નામનો પોતાનો સર્વર હોય, તો ccam એકાઉન્ટનો સર્વર રાખે છે અને એક વાર જણાવે છે: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. તે દરેક નકલના hash સાથે નવો stamp નોંધે છે, અને Claude Code `--mcp-config` વગર શરૂ થાય છે.

Claude Code ભલે ગમે તે રીતે શરૂ થયું હોય, એકાઉન્ટનું કોઈ સેશન ચાલતું હોય તો sync છોડી દેવાય છે અને `ccam: account work is already running, skipping MCP sync` છપાય છે, કારણ કે Claude Code ચાલતું હોય ત્યારે `.claude.json` ફરી ફરી લખતું રહે છે. sync નિષ્ફળ જાય તો `ccam: MCP sync failed (launching anyway): …` છપાય છે, અને લૉન્ચ તો પણ થાય છે.

### છોડવું અને ફરી જોડાવું

MCP શેર કરવાનું બંધ કરતું એકાઉન્ટ (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) ગ્રુપના સર્વર રાખે છે: યોજના તેમને બૅકઅપ સાથે એકાઉન્ટની `.claude.json` માં કૉપિ કરે છે, અને એ જ નામના એકાઉન્ટના પોતાના સર્વર જેમ છે તેમ રહે છે. `--fresh` સાથે એકાઉન્ટને એક પણ સર્વર મળતો નથી, અને યોજનામાં હવે લોડ ન થનારા સર્વરની યાદી આવે છે. એકાઉન્ટ એ સર્વરવાળા ગ્રુપમાં ફરી જોડાય ત્યારે રાખેલી નકલોમાંથી કોઈએ ન બદલેલી નકલો દૂર થાય છે, જેથી ગ્રુપમાં પછીથી થયેલા ફેરફાર તેના સુધી પહોંચે.

`ccam mcp import` એકાઉન્ટના પોતાના સર્વર તેના ગ્રુપમાં ખસેડે છે:

<!-- motion:mcp-import -->

ccam એકાઉન્ટના સર્વર (તેના પોતાના અને ફક્ત એક ફોલ્ડર માટેના) વાંચે છે, અને keys નો ક્રમ તથા spacing અવગણીને દરેકને ગ્રુપના એ જ નામના સર્વર સાથે સરખાવે છે. ફોલ્ડરનો સર્વર ગ્રુપમાં જઈને દરેક ફોલ્ડર માટેનો સર્વર બને છે (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); એક જ નામની બે જુદી ફોલ્ડર વ્યાખ્યાઓ હોય તો ccam ના પાડે છે. plugin ના સર્વર યાદીમાં આવતા નથી, કારણ કે plugin પોતે તેમને લાવે છે. ગ્રુપમાં ન હોય તેવો, કે એ જ વ્યાખ્યા સાથે હોય તેવો સર્વર કૉપિ થાય છે. જુદી વ્યાખ્યાવાળો સર્વર છોડી દેવાય છે, કારણ કે બાકીનાં બધાં એકાઉન્ટ ગ્રુપની વ્યાખ્યા વાપરે છે:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

`--force` સાથે ગ્રુપનો સર્વર બદલાય છે, અને એ પહેલાં જૂની `mcp.json` ગ્રુપ ફોલ્ડરની અંદર `.ccam-backup/<time>/mcp.json` માં સચવાય છે. પછી ccam કૉપિ કરેલી એન્ટ્રીઓ એકાઉન્ટની `.claude.json` માંથી દૂર કરે છે: પોતાની અને ફોલ્ડરની એન્ટ્રીઓ એક જ write માં, એ જ lock હેઠળ, અને સ્ટેટ ફોલ્ડરમાં બૅકઅપ લીધા પછી. ગ્રુપની `mcp.json` વાંચે ત્યારથી એ એન્ટ્રીઓ દૂર થાય ત્યાં સુધી ccam તેને lock રાખે છે, જેથી વચ્ચે કોઈ ગ્રુપમાંથી સર્વર દૂર ન કરી દે. આ જરૂરી છે, કારણ કે નામ સરખાં હોય ત્યારે એકાઉન્ટની એન્ટ્રીને ગ્રુપની એન્ટ્રી કરતાં અગ્રતા મળે. `--keep-local` સાથે એન્ટ્રીઓ એકાઉન્ટની `.claude.json` માં જ રહે છે.

## સલામતી અને ખાસ કિસ્સા

- **સાઇન-ઇન.** OAuth થી સાઇન ઇન કરતા સર્વર પોતાના ટોકન સર્વરની યાદીમાં નહીં, પણ દરેક એકાઉન્ટની `.credentials.json` (`mcpOAuth`) માં રાખે છે, તેથી સર્વર શેર કરવાથી તેનું સાઇન-ઇન શેર થતું નથી. દરેક એકાઉન્ટમાં `/mcp` વડે એક વાર સાઇન ઇન કરો. ccam ક્યારેય સાઇન-ઇન કૉપિ કરતું નથી, અને [`ccam migrate`](/features/migrate) પણ નહીં: કૉપિ કરેલો refresh token બાકીના દરેક ધારકને લૉગઆઉટ કરી દે છે. જે સર્વરમાં બીજું એકાઉન્ટ સાઇન ઇન હોય પણ આ એકાઉન્ટ ન હોય, તેમનાં નામ [`ccam ext`](/features/ext) અને `ccam doctor` જણાવે છે, અને નવા એકાઉન્ટમાં કયાં સાઇન-ઇન ખૂટે છે તે `ccam next --continue` કહે છે. ગ્રુપ સુધી ક્યારેય કોઈ લૉગિન ફાઇલ પહોંચતી નથી.
- **ચાલતાં એકાઉન્ટ.** `import` ગ્રુપમાં કૉપિ તો કરે છે, પણ ચાલતા એકાઉન્ટની પોતાની એન્ટ્રીઓ રહેવા દે છે અને એ જણાવે છે; સેશન પૂરું થયા પછી કમાન્ડ ફરી ચલાવો. sync ચાલતાં એકાઉન્ટ છોડી દે છે. ccam વગર શરૂ થયેલાં Claude Code સેશન પણ બંનેને દેખાય છે.
- **Remote Control માટેની નકલો.** ચાલતા એકાઉન્ટની નકલને ccam અડતું નથી: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` `mcp_strategy = "sync"` હોય ત્યારે કંઈ અપડેટ કરવાની જરૂર પડતી નથી, કારણ કે દરેક લૉન્ચ sync કરે છે.
- **ખરાબ ફાઇલો.** `.claude.json` માન્ય JSON ન હોય, તો sync તેને અડતું નથી અને ભૂલ જણાવે છે. 2 સેકન્ડમાં lock ન મળે, તો ccam `could not lock … (Claude Code is writing the file)` જણાવે છે.
- **MCP શેર ન કરતાં એકાઉન્ટ.** `import` ના પાડે છે, અને પહેલાં એકાઉન્ટને MCP શેર કરતા ગ્રુપમાં મૂકવાનું કહે છે (`ccam group join <group> side`).
- **ગ્રુપનાં નામ.** `-g` ફક્ત ગ્રુપનું નામ લે છે; એ નામ `groups/` ની નીચે ફોલ્ડર બને છે, તેથી `../x` જેવાં નામ નકારાય છે.

## સંબંધિત

- [એકાઉન્ટ વચ્ચે શેરિંગ](/features/share)
- [હાલનું સેટઅપ કૉપિ કરવું](/features/migrate)
- [ccam સાથે Remote Control વાપરવું](/guides/remote-control)
- [કમાન્ડ સંદર્ભ](/docs/commands)
