---
title: "હાલનું સેટઅપ કૉપિ કરવું"
description: "ccam migrate વડે હાલના ~/.claude નાં સેટિંગ્સ, CLAUDE.md, એક્સટેન્શન્સ અને MCP સર્વર ccam ના કોઈ ગ્રુપમાં કૉપિ કરો."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

ccam પહેલાં તમે Claude Code વાપરતા હો, તો તમારું સેટઅપ `~/.claude` અને `~/.claude.json` માં છે. `ccam migrate` એ સેટઅપ એક શેર ગ્રુપમાં કૉપિ કરે છે, જેથી ગ્રુપ દ્વારા એ આઇટમ શેર કરતું દરેક એકાઉન્ટ તમારા હાલના સેટઅપથી જ શરૂ થાય. સ્રોત ફોલ્ડર ફક્ત વંચાય છે, અને સાદું `claude` પહેલાંની જેમ જ કામ કરતું રહે છે. પહેલા `ccam add` પછી તેને એક વાર ચલાવો; `~/.claude.json` માં MCP સર્વર હોય, તો પહેલું `ccam add` તેની ટિપમાં એ સર્વરનાં નામ જણાવે છે.

પછી [ડેશબોર્ડ](/features/dashboard#copying-what-claude-gained) `~/.claude` પર જાતે નજર રાખે છે: કોઈ ટૂલ ત્યાં skill, plugin કે MCP સર્વર ઇન્સ્ટૉલ કરે, તો તે નવી વસ્તુઓ દરેક એકાઉન્ટમાં કૉપિ કરવાનું સૂચવે છે. હાથે કૉપિ કરવાનો રસ્તો `ccam migrate` જ રહે છે, આઇટમ પ્રમાણે કે તમે નામ આપેલા ગ્રુપમાં.

## ઉપયોગ

### ચેકલિસ્ટ વડે કૉપિ કરવું

```sh
ccam migrate
```

`ccam migrate` ચલાવો એટલે `~/.claude` માંથી `default` ગ્રુપમાં કૉપિ થાય છે. ટર્મિનલ પર આઇટમના ઓપ્શન અને `--yes` વગર ચલાવો, તો ccam પહેલાં ચેકલિસ્ટ બતાવે છે:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space (કે `x`) cursor નીચેની આઇટમ ચાલુ-બંધ કરે છે, તીરની કી કે `j`/`k` થી ઉપર-નીચે જવાય છે, Enter યોજના બતાવે છે, અને Esc, `q` કે Ctrl+C `Cancelled.` છાપે છે. જે આઇટમ માટે સ્રોતમાં કંઈ ન હોય, તેના પર `not found` લખેલું આવે છે. તમે બધું અનચેક કરી દો, તો ccam `Nothing selected.` છાપીને અટકી જાય છે.

પછી ccam યોજના છાપે છે અને કૉપિ કરતાં પહેલાં પૂછે છે:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

ગ્રુપની અસર ફક્ત તેનાં પોતાનાં એકાઉન્ટ પર અને ફક્ત તે શેર કરે છે એ આઇટમ પર થાય છે, તેથી સારાંશમાં ગ્રુપનાં એકાઉન્ટની યાદી આવે છે. કૉપિ કરેલી કોઈ આઇટમ ગ્રુપ શેર ન કરતું હોય, કે કેટલાંક એકાઉન્ટ ગ્રુપમાં ન હોય, તો ccam એ બદલવા માટેના `ccam group set <group> --add <items>` અને `ccam group join <group> <accounts>` કમાન્ડ છાપે છે.

### યોજના પહેલેથી જોવી

```sh
ccam --dry-run migrate
```

`--dry-run` યોજના છાપે છે અને કોઈ સવાલ પૂછતાં કે કૉપિ કરતાં પહેલાં અટકી જાય છે. ચેકલિસ્ટ તો પણ દેખાય છે, તેથી કોઈ ચોક્કસ પસંદગીની યોજના પણ પહેલેથી જોઈ શકાય છે.

### ચેકલિસ્ટ વગર આઇટમ પસંદ કરવી

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

આઇટમના ઓપ્શન ફક્ત તમે આપેલી આઇટમ જ કૉપિ કરે છે, અને ccam ચેકલિસ્ટ બતાવતું નથી:

- `--settings`: `settings.json`;
- `--memory`: ગ્લોબલ `CLAUDE.md`;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` અને `rules/`;
- `--mcp`: user MCP સર્વર (`.claude.json` માંનું `mcpServers`);
- `--history`: વાતચીતનો ઇતિહાસ (`projects/` અને `history.jsonl`).

`-y` કે `--yes` પૂછ્યા વગર કૉપિ કરે છે, અને ટકરાવ થાય ત્યારે ગ્રુપની નકલ રાખે છે. તમે આઇટમનો કોઈ ઓપ્શન ન આપો અને ccam ચેકલિસ્ટ પણ ન બતાવે (ટર્મિનલ ન હોય, કે તમે `--yes` આપ્યું હોય), તો તે વાતચીતના ઇતિહાસ સિવાય બધું કૉપિ કરે છે. ઇતિહાસ ડિફૉલ્ટ રીતે બાકાત રહે છે, કારણ કે `projects/` બહુ મોટું હોઈ શકે છે.

### બીજા ફોલ્ડરમાંથી કે બીજા ગ્રુપમાં કૉપિ કરવું

```sh
ccam migrate ~/.claude-work --group work
```

ફોલ્ડરનો આર્ગ્યુમેન્ટ જણાવે છે કે કયા Claude Code ફોલ્ડરમાંથી કૉપિ કરવું; એ ન આપો તો ccam `~/.claude` વાપરે છે. `-g` કે `--group` જણાવે છે કે કયા ગ્રુપમાં કૉપિ કરવું; એ ન આપો તો `default`. `on`, `off`, `local` અને `none` નામ નકારાય છે, જેમ કે `"off" cannot be a group name` સંદેશ સાથે.

## કેવી રીતે કામ કરે છે

કંઈ પણ કૉપિ કરતાં પહેલાં ccam પૂરી યોજના બનાવે છે: તે આઇટમ પસંદ કરે છે, સ્રોત અને ગ્રુપ વાંચે છે, અને દરેક પાથનું આયોજન કરે છે. તમે પુષ્ટિ ન કરો ત્યાં સુધી કંઈ લખાતું નથી.

1. **સ્રોત શોધવો.** જે પાથ ન હોય, ફોલ્ડર ન હોય, કે જેમાં Claude Code ની કોઈ જાણીતી એન્ટ્રી ન હોય, તેને ccam નકારે છે. ફક્ત MCP સર્વર કૉપિ કરવા હોય, તો `~/.claude.json` માં સર્વર હોય ત્યાં સુધી ખાલી કે ગેરહાજર `~/.claude` પણ ચાલે. ccam ફોલ્ડરની પોતાની `.claude.json` શોધે છે: ફોલ્ડરની અંદર, અથવા જેની અંદર એ ફાઇલ ન હોય તેવા `~/.claude` માટે તેની બાજુમાંની `~/.claude.json`. `CLAUDE_CONFIG_DIR` સેટ ન હોય ત્યારે Claude Code એ ફાઇલ ત્યાં જ રાખે છે.
2. **આઇટમને પાથ સાથે જોડવી.** દરેક પાથ એ જ મંજૂર યાદીમાંથી આવે છે જે ગ્રુપ વાપરે છે. MCP સર્વર `.claude.json` માંથી વાંચવા ccam આખી ફાઇલ parse કરતું નથી, ફક્ત એ એક key શોધે છે.
3. **કૉપિ, ક્યારેય ખસેડવું નહીં.** ફાઇલો `~/.local/share/ccam/groups/<group>/` માં જાય છે: પહેલાં લક્ષ્યની બાજુમાં કામચલાઉ ફાઇલ લખાય છે અને પછી તેનું નામ બદલાય છે, તેથી અધવચ્ચે અટકેલી કૉપિ ક્યારેય અધૂરી ફાઇલ છોડતી નથી. MCP સર્વર ગ્રુપની `mcp.json` માં તેના lock હેઠળ જાય છે: એ દરમિયાન ccam ની બીજી process કોઈ સર્વર ઉમેરે તો તે પણ રહે છે, અને [Remote Control](/guides/remote-control) માટે બનેલી નકલો પછીથી અપડેટ થાય છે.

દરેક આઇટમ સ્રોતના એક પાથને ગ્રુપના એક પાથ સાથે જોડે છે:

<!-- motion:migrate-items -->

ઇતિહાસની બે હરોળ તૂટક લીટીમાં છે, કારણ કે તે ફક્ત `--history` સાથે જ કૉપિ થાય છે. `.credentials.json` અને `.claude.json` ક્યારેય શેર ન થતી ફાઇલોની ccam ની યાદીમાં છે, અને ક્યારેય ગ્રુપ સુધી પહોંચતી નથી: એમાંથી કોઈ ક્યારેય પાથની યાદીમાં દેખાય તો ccam આંતરિક ભૂલ સાથે અટકી જાય છે, અને ફોલ્ડર તપાસતી વખતે નામ પરથી જ તેમને છોડી દે છે.

ccam દરેક પાથને એક સ્થિતિ આપે છે, અને યોજનાની દરેક લાઇન એ સ્થિતિ જ વર્ણવે છે:

<!-- motion:migrate-states -->

- **ગેરહાજર (Missing)**: સ્રોતમાં નથી, કે જ્યાં ફોલ્ડર હોવું જોઈએ ત્યાં ફાઇલ છે. દરેક આઇટમ માટે એક વાર `not found, skipped` તરીકે આવે છે.
- **લિંક થયેલું (Linked)**: સ્રોતનો પાથ પહેલેથી ગ્રુપની નકલ પર જ પહોંચે છે (જેમ કે સ્રોત ccam નું એકાઉન્ટ ફોલ્ડર હોય ત્યારે).
- **સરખું (Same)**: ગ્રુપમાં પહેલેથી બરાબર એ જ સામગ્રી છે.
- **નવું (New)**: ગ્રુપમાં નથી, તેથી આખું કૉપિ થાય છે.
- **મર્જ (Merge)**: બંને બાજુ ફોલ્ડર છે. ccam ફક્ત ગ્રુપમાં ન હોય તેવી ફાઇલો ઉમેરે છે; જુદી પડતી ફાઇલો ગ્રુપમાં જેવી છે તેવી જ રહે છે, અને યોજનામાં `group copies kept` આવે છે. `plugins/` માટે `installed_plugins.json` અને `known_marketplaces.json` registry ફાઇલો મર્જ થાય છે, અને plugin ના absolute પાથ ગ્રુપના ફોલ્ડર તરફ જાય એ રીતે ફરી લખાય છે.
- **ટકરાવ (Conflict)**: બંને બાજુ ફાઇલ છે, પણ સામગ્રી જુદી છે. દરેક ફાઇલ માટે તમે પસંદ કરો છો: `keep group`, `use mine`, અને `.json` ફાઇલો માટે `merge JSON` (deep merge, જેમાં ટકરાતાં મૂલ્યોમાં ગ્રુપનું મૂલ્ય રહે છે) કે `history.jsonl` માટે `merge by line`. જેની વ્યાખ્યા જુદી હોય તેવો MCP સર્વર પણ ટકરાવ ગણાય છે, અને તેમાં `keep group` કે `use mine` પસંદ કરી શકાય. Enter દબાવો ત્યારે યાદીની પહેલી પસંદગી ડિફૉલ્ટ ગણાય છે; `--yes` હંમેશાં ગ્રુપની નકલ રાખે છે.

ચેકલિસ્ટ એ જ પ્રકારનું છે જે `ccam add` વાપરે છે; ccam પાથ અને MCP સર્વરની યાદી તપાસીને ગેરહાજર આઇટમ પર નિશાની કરે છે.

### MCP સાઇન-ઇન

OAuth થી સાઇન ઇન કરતા MCP સર્વર પોતાના ટોકન સર્વરની યાદીમાં નહીં, પણ લૉગિન ફાઇલમાં, `.credentials.json` ના `mcpOAuth` હેઠળ રાખે છે. ccam તેમને કૉપિ કરતું નથી. કૉપિ કરેલા સાઇન-ઇનમાં મૂળ જેવો જ refresh token હોય છે, અને પહેલી વાર રિન્યૂ થાય ત્યારે સર્વર એ ટોકન બદલી નાખે છે: પછી સ્રોત `~/.claude` સહિત બાકીનો દરેક ધારક એ સર્વરમાંથી લૉગઆઉટ થઈ જાય છે. તેથી સ્રોત જે સર્વરમાં સાઇન ઇન છે તેવા દરેક કૉપિ થયેલા સર્વર માટે, યોજનાની `sign-ins` લાઇનમાં ગ્રુપનાં એવાં એકાઉન્ટની યાદી આવે છે જેમણે `/mcp` વડે જાતે સાઇન ઇન કરવું પડશે, અને સારાંશમાં એ યાદી ફરી આવે છે. ટોકન વગરની એન્ટ્રી સાઇન-ઇન ગણાતી નથી અને યાદીમાં આવતી નથી; જેનું પોતાનું સાઇન-ઇન પહેલેથી હોય તેવું એકાઉન્ટ, કે ગ્રુપ જેની પોતાની વ્યાખ્યા રાખે છે તેવો સર્વર પણ યાદીમાં આવતો નથી. કોઈ લૉગિન ફાઇલ લખાતી નથી.

## સલામતી અને ખાસ કિસ્સા

- સ્રોત ફક્ત વંચાય છે. તેની કોઈ ફાઇલ ખસેડાતી, લિંક થતી કે બદલાતી નથી, અને સ્રોતનું લૉગિન ક્યારેય લખાતું નથી. macOS પર લૉગિન Keychain માંથી વંચાઈ શકે છે, ત્યાં પણ આ નિયમ લાગુ પડે છે.
- ગ્રુપની કોઈ ફાઇલ બદલાય તે પહેલાં (`use mine` થી, મર્જથી, કે હાલની `mcp.json` માં નવા MCP સર્વરથી), ગ્રુપની નકલ `<group>/.ccam-backup/<time>/` માં સચવાય છે. દરેક વખતે ચલાવો ત્યારે ફોલ્ડરનું નામ અલગ હોય છે, તેથી એક જ સેકન્ડમાં બે વાર ચલાવો તો પણ એકનો બૅકઅપ બીજાના બૅકઅપ પર લખાતો નથી. સારાંશ એ પાથ છાપે છે.
- `--yes` સાથે દરેક ટકરાવમાં ગ્રુપની નકલ રહે છે, અને જાતે પસંદ કરવાની રીત ccam જણાવે છે: એ જ કમાન્ડ `--yes` વગર ચલાવો.
- કંઈ બદલાવાનું ન હોય, તો ccam `Nothing to copy.` છાપે છે; દરેક ટકરાવમાં ગ્રુપની નકલ રહેતી હોય, તો `Nothing to copy: the group keeps its own copies.`
- કૉપિ અધવચ્ચે નિષ્ફળ જાય, તો ccam `The source folder was not changed. Group files replaced so far are saved in` અને પછી બૅકઅપ ફોલ્ડર છાપીને અટકે છે. કમાન્ડ ફરી ચલાવવાથી પૂરેપૂરી કૉપિ ન થયેલી ફાઇલો કૉપિ થાય છે.
- ઘણાં ગ્રુપ MCP શેર કરતાં હોય ત્યારે `ccam doctor`, `ccam ext` અને `ccam mcp list` જે કમાન્ડ સૂચવે છે તે `ccam migrate --mcp --group <a|b>` રૂપે હોય છે.
- સ્રોત ન મળે, તો ccam `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>` સાથે અટકે છે.

## સંબંધિત

- [એકાઉન્ટ વચ્ચે શેરિંગ](/features/share)
- [તપાસ અને સમારકામ](/features/doctor)
- [એક કમ્પ્યુટર પર ઘણાં Claude Code એકાઉન્ટ વાપરો](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR સમજૂતી](/guides/claude-config-dir)
