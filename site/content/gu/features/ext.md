---
title: "એક્સટેન્શન્સ તપાસવાં"
description: "ccam ext બતાવે છે કે દરેક એકાઉન્ટ કયાં skills, commands, plugins, MCP સર્વર અને hooks લોડ કરે છે, દરેક ક્યાંથી આવે છે અને શું તૂટેલું છે."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` આ પ્રશ્નનો જવાબ આપે છે: "આ skill (કે MCP સર્વર) એક એકાઉન્ટમાં ચાલે છે, તો બીજામાં કેમ નહીં?" દરેક એકાઉન્ટ માટે તે બતાવે છે કે Claude Code કયાં એક્સટેન્શન્સ લોડ કરે છે અને દરેક ક્યાંથી આવે છે: શેર કરતા ગ્રુપમાંથી, એકાઉન્ટના પોતાના ફોલ્ડરમાંથી, કે તમે જે પ્રોજેક્ટમાં છો તેમાંથી. કોઈ એક્સટેન્શનને તમારી ધારણા પ્રમાણે લોડ થતાં જે રોકે છે, તે બધું ટેબલની નીચે આવે છે. આ કમાન્ડ પોતે કંઈ બદલતો નથી.

## ઉપયોગ

```sh
ccam ext
ccam ext work
```

`ccam ext` બધાં એકાઉન્ટ બાજુબાજુમાં બતાવે છે, અને `ccam ext work` ફક્ત `work` (નામ કે નંબરથી):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

દરેક ખાનામાં લખેલું હોય છે કે એ આઇટમ એ એકાઉન્ટમાં ક્યાંથી આવે છે. શેર કરતું ગ્રુપ હોય તો તેનું નામ (`default`) આવે છે. આઇટમ એકાઉન્ટના પોતાના ફોલ્ડરમાં હોય તો `account`, એકાઉન્ટ પાસે ફક્ત આ ફોલ્ડર માટે હોય એવો MCP સર્વર હોય તો `local`, અને એકાઉન્ટ પાસે આઇટમ ન હોય તો `-` આવે છે. ઇન્સ્ટૉલ થયેલું પણ ચાલુ ન કરેલું plugin તેના સ્રોત પછી `(off)` બતાવે છે. `!` એવી આઇટમ પર લાગે છે જેમાં કોઈ સમસ્યા હોય, અને એ સમસ્યા ટેબલની નીચે સમજાવેલી હોય છે. કોઈ એકાઉન્ટની ન હોય એવી સમસ્યાઓ, જેમ કે ફક્ત સાદા `claude` પાસે હોય એવા સર્વર, નામ વગર સૌથી છેલ્લે આવે છે.

```sh
ccam ext --json
```

`--json` એ જ રિપોર્ટ સ્ક્રિપ્ટ માટે છાપે છે (`accounts`, પ્રોજેક્ટ, `problems`). Claude Code જે MCP સર્વર સુધી નેટવર્ક દ્વારા પહોંચે છે, તેમના પર `remote` લખેલું હોય છે. એક પણ એકાઉન્ટ ન હોય, તો તે `accounts: []` વાળો રિપોર્ટ છાપે છે.

## તે શું વાંચે છે

| પ્રકાર | ક્યાં | બતાવેલો સ્રોત |
| --- | --- | --- |
| Skills | `skills/` માંનું `SKILL.md` વાળું દરેક ફોલ્ડર | `skills/` જે ગ્રુપ સાથે લિંક થયેલું હોય તે ગ્રુપ, અથવા `account` |
| Commands, agents | `commands/` અને `agents/` હેઠળની `.md` ફાઇલો; સબફોલ્ડરમાંની ફાઇલો `folder/name` તરીકે | ગ્રુપ, અથવા `account` |
| Plugins | `plugins/installed_plugins.json`. એકાઉન્ટનાં અને પ્રોજેક્ટનાં સેટિંગ્સમાંનું `enabledPlugins` દરેક plugin ને ચાલુ કે બંધ કરે છે. ફક્ત એક પ્રોજેક્ટ માટે ઇન્સ્ટૉલ કરેલું plugin ફક્ત એ પ્રોજેક્ટમાં દેખાય છે | ગ્રુપ, અથવા `account`; ચાલુ ન હોય તો `(off)` |
| MCP સર્વર | ગ્રુપની `mcp.json` (MCP શેર થતું હોય તો), એકાઉન્ટની `.claude.json` (તેના પોતાના સર્વર, અને ફક્ત આ ફોલ્ડર માટેના સર્વર), અને તેનાં plugins ના સર્વર, `plugin:<plugin>:<server>` તરીકે | ગ્રુપ, `account` કે `local` |
| Hooks | `settings.json` માંના `hooks`, દરેક event માટે અલગ ગણેલા | ગ્રુપ, અથવા `account` |
| આ પ્રોજેક્ટ | હાલના ફોલ્ડરમાંનાં `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` અને `.mcp.json` | એક જ વાર યાદીમાં આવે છે. જે એકાઉન્ટે ફોલ્ડર પર હજી ભરોસો મૂક્યો નથી, તેના માટે `.mcp.json` ના સર્વર સમસ્યા તરીકે દેખાય છે |

## તે કઈ સમસ્યાઓ જણાવે છે

- **તૂટેલી લિંક**: `skills/`, `commands/` કે `agents/` માંની એવી લિંક જેનું લક્ષ્ય હવે નથી, અથવા શેર કરેલું એવું ફોલ્ડર (`skills`, `commands`, `agents`, `plugins`) જે ખૂટતી જગ્યા સાથે લિંક થયેલું હોય. `ccam doctor --fix` વડે સુધારો; તે ખૂટતું ગ્રુપ ફોલ્ડર ફરી બનાવે છે.
- **`SKILL.md` વગરનું skill ફોલ્ડર**: Claude Code તેને છોડી દે છે.
- **બે જગ્યાએ જુદી વ્યાખ્યાવાળો MCP સર્વર**: ગ્રુપની `mcp.json` અને એકાઉન્ટની `.claude.json` માં, અથવા એમાંથી કોઈ એકમાં અને પ્રોજેક્ટની `.mcp.json` માં. બંને જગ્યાએ વ્યાખ્યા એકસરખી હોય (`mcp_strategy = "sync"` આવું જ લખે છે), તો એ સમસ્યા નથી. એકાઉન્ટના પોતાના સર્વરને `ccam mcp import <account> <server>` વડે ગ્રુપમાં ખસેડો.
- **માન્ય JSON ન હોય એવી `installed_plugins.json`**, `enabledPlugins` માં જેનું નામ ન હોય એવું plugin, અને જેનું ફોલ્ડર ખૂટતું હોય એવું plugin.
- **ફક્ત એક એકાઉન્ટ લોડ કરે એવા સર્વર**: પહેલો, ફક્ત આ એકાઉન્ટની `.claude.json` માં હોય એવો સર્વર, જેને તેના ગ્રુપનાં બીજાં એકાઉન્ટ લોડ કરતાં નથી. બીજો, આ ફોલ્ડર માટે એકાઉન્ટના local scope માં હોય એવો સર્વર (`-s user` ન આપો તો `claude mcp add` આ જ કરે છે). દરેક સાથે તેને શેર કરવાનો `ccam mcp import` કમાન્ડ પણ આવે છે. સાદા `claude` ની `~/.claude.json` માં હોય પણ કોઈ એકાઉન્ટ લોડ ન કરતું હોય તેવા સર્વર સાથે `ccam migrate --mcp` કમાન્ડ આવે છે.
- **મંજૂરીની રાહ જોતો પ્રોજેક્ટ સર્વર**: એકાઉન્ટે હજી ફોલ્ડર પર ભરોસો મૂક્યો નથી, તેથી Claude Code એક વાર પૂછે છે, અને ત્યાં સુધી પ્રોજેક્ટની `.mcp.json` ના સર્વર રાહ જુએ છે. સમસ્યામાં લખેલું હોય છે કે તેમને ક્યાં મંજૂર કરવા: settings શેર કરતા ગ્રુપનાં એકાઉન્ટની, કે પછી આ એકાઉન્ટની `settings.json` માં `"enabledMcpjsonServers"`. git repository ના મુખ્ય worktree પર મૂકેલો ભરોસો તેનાં બીજાં worktrees ને પણ લાગુ પડે છે.
- **સાઇન-ઇન અને connectors**: બીજું એકાઉન્ટ જેમાં સાઇન ઇન હોય પણ આ એકાઉન્ટમાં સાઇન-ઇન માગતો હોય એવો MCP સર્વર (સાઇન-ઇન ફક્ત એક એકાઉન્ટ માટે ચાલે છે; `/mcp` વડે સાઇન ઇન કરો). એ ઉપરાંત, બીજા એકાઉન્ટે વાપરેલા પણ આ એકાઉન્ટે હજી ન વાપરેલા claude.ai connectors.

## સલામતી અને ખાસ કિસ્સા

- `ccam ext` કંઈ બદલતું નથી અને નેટવર્ક પર કોઈ request મોકલતું નથી. તે સર્વરનાં નામ અને hooks ની સંખ્યા વાંચે છે; MCP વ્યાખ્યાઓમાંનાં `env` કે headers નાં મૂલ્યો ક્યારેય વાંચતું નથી. સાઇન-ઇનની તપાસ માટે તે દરેક એકાઉન્ટના લૉગિનમાંથી (macOS પર Keychain માંથી) MCP સાઇન-ઇનનાં ફક્ત નામ વાંચે છે, ટોકન ક્યારેય નહીં. આ તપાસ પણ ફક્ત એવાં એકાઉન્ટ માટે થાય છે, જેમનો કોઈ સર્વર બીજું એકાઉન્ટ પણ લોડ કરતું હોય.
- તે ડિસ્ક પર જે છે તે બતાવે છે. managed settings વડે અટકાવેલો સર્વર પણ યાદીમાં દેખાય છે, અને સેટિંગ્સમાં બંધ કરેલું plugin `(off)` બતાવે છે.
- પ્રોજેક્ટનું `.claude` ફોલ્ડર અને `.mcp.json` પણ રિપોર્ટમાં આવે, તે માટે આ કમાન્ડ એ પ્રોજેક્ટના ફોલ્ડરમાં ચલાવો.

## સંબંધિત

- [એકાઉન્ટ વચ્ચે શેરિંગ](/features/share)
- [શેર કરેલા MCP સર્વર](/features/mcp)
- [તપાસ અને સમારકામ](/features/doctor)
