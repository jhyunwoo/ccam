---
title: "VS Code માં એક કરતાં વધુ Claude Code એકાઉન્ટ"
description: "VS Code ના Claude Code એક્સટેન્શનમાં દરેક ફોલ્ડરને તેનું પોતાનું Claude એકાઉન્ટ આપો: દરેક ccam એકાઉન્ટ માટે એક VS Code profile. ત્યાં શું ચાલે છે અને શું નહીં."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

ccam માં ગમે તે એકાઉન્ટ હોય, VS Code નું Claude Code એક્સટેન્શન `~/.claude` વાપરે છે. દરેક એકાઉન્ટ માટે એક VS Code profile રાખો, તો દરેક ફોલ્ડર તેના પોતાના એકાઉન્ટ સાથે ખૂલે છે:

- બે વિન્ડોમાં એક જ સમયે બે એકાઉન્ટ ચાલી શકે છે.
- VS Code ફોલ્ડરનો profile યાદ રાખે છે, ફરી શરૂ કર્યા પછી પણ.
- ccam પાસે જે લૉગિન પહેલેથી છે તે જ એક્સટેન્શન વાપરે છે. તમારે ફરી સાઇન ઇન કરવું પડતું નથી.

VS Code ના પોતાના ટર્મિનલમાં આમાંનું કશું જરૂરી નથી: બીજા કોઈ પણ ટર્મિનલની જેમ ત્યાં પણ `ccam work` ચાલે છે.

## સેટ કરો

દરેક એકાઉન્ટ માટે આ એક વાર કરો. ઉદાહરણમાં `work` એકાઉન્ટ અને `~/code/company` ફોલ્ડર વાપર્યાં છે.

**1. એકાઉન્ટનું ફોલ્ડર શોધો.** `ccam list --json` તેને `dir` તરીકે છાપે છે:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. VS Code profile બનાવો.** Command Palette ખોલો, **Profiles: New Profile…** ચલાવો, તેને `work` નામ આપો અને Default profile માંથી કૉપિ કરો, જેથી તમારાં એક્સટેન્શન અને સેટિંગ્સ પણ સાથે આવે.

**3. profile ને એકાઉન્ટ સાથે જોડો.** નવો profile વાપરતી વિન્ડોમાં **Preferences: Open User Settings (JSON)** ચલાવો અને પગલું 1 ના પાથ સાથે આ ઉમેરો:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

આખો પાથ લખો: એક્સટેન્શન `~` અને relative પાથને અવગણે છે. Windows પર દરેક backslash બે વાર લખો: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. ફોલ્ડરને એ profile થી ખોલો.**

```sh
code --profile work ~/code/company
```

`--profile` ની જરૂર ફક્ત પહેલી વાર પડે છે. ત્યાર પછી તમે એ ફોલ્ડર ગમે તે રીતે ખોલો, VS Code તેને `work` profile થી જ ખોલે છે.

**5. એકાઉન્ટ તપાસો.** Claude Code પૅનલમાં `/` ટાઇપ કરો અને **Status** પસંદ કરો. તમે જે એકાઉન્ટથી સાઇન ઇન છો તે ત્યાં દેખાય છે.

## ત્યાં શું ચાલે છે

| | VS Code માં |
| --- | --- |
| લૉગિન | એકાઉન્ટનું પોતાનું, `ccam work` જેવું જ |
| શેર કરેલાં સેટિંગ્સ, `CLAUDE.md`, skills, plugins અને વાતચીતનો ઇતિહાસ | હા, તે એકાઉન્ટના ફોલ્ડરમાં લિંક થયેલાં હોય છે ([શેરિંગ](/features/share)) |
| શેર કરેલા MCP સર્વર | ccam તેમને એકાઉન્ટની `.claude.json` માં કૉપિ કરે પછી જ, નીચે જુઓ |
| વાતચીતને બીજા એકાઉન્ટમાં ખસેડવી | ના. વર્ઝન 2.1.347 થી એક્સટેન્શન બીજા સાઇન-ઇનથી વાતચીત ચાલુ રાખવાની [ના પાડે છે](https://github.com/anthropics/claude-code/issues/117760); તેને બદલે તે નકલ બનાવવાનો ઓપ્શન આપે છે |
| `auto_switch`, `relay`, `ccam folder` | ના, ccam Claude Code શરૂ કરે ત્યારે જ તે કામ કરે છે |
| [API એકાઉન્ટ](/features/api) | ના, તેમનાં સેટિંગ્સ ccam પોતે Claude Code શરૂ કરતી વખતે આપે છે |

**MCP સર્વર.** સામાન્ય રીતે ccam શેર કરેલા સર્વર Claude Code શરૂ કરતી વખતે આપે છે, અને અહીં Claude Code ને VS Code શરૂ કરે છે. `~/.config/ccam/config.toml` ની શરૂઆતમાં `mcp_strategy = "sync"` મૂકો અને એ એકાઉન્ટની VS Code વિન્ડો અને સેશન બંધ કરો, કારણ કે વપરાઈ રહેલા એકાઉન્ટમાં ccam લખતું નથી. પછી એક વાર `ccam work` ચલાવો: ccam શેર કરેલા સર્વર એકાઉન્ટની `.claude.json` માં કૉપિ કરે છે. શેર કરેલા સર્વર બદલ્યા પછી પણ આમ જ કરો.

## શું ટાળવું

- **એક્સટેન્શનમાં Switch account.** તે ફોલ્ડરને જ બીજા એકાઉન્ટમાં સાઇન ઇન કરી દે છે, તેથી `ccam work` પણ એ જ એકાઉન્ટ વાપરે છે. તેને બદલે ફોલ્ડરને બીજા profile થી ખોલો.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** તે કામ કરતું હોય એવું લાગે છે. પણ એ જ VS Code માં તમે પછી જે પણ ફોલ્ડર ખોલો તેને પણ એ જ એકાઉન્ટ મળે છે, અને ફરી શરૂ કર્યા પછી એ એકાઉન્ટ રહેતું નથી.
- **`claudeCode.claudeProcessWrapper`.** wrapper હોય તો સેશન ડિફૉલ્ટ permission mode માં શરૂ થાય છે, અને એક્સટેન્શન સેશન કાઢી શકતું નથી કે ટર્મિનલ વાંચી શકતું નથી.
- **પ્રોજેક્ટની `.vscode/settings.json`.** ત્યાં લખેલા `claudeCode.environmentVariables` ને VS Code અવગણે છે.

macOS પર VS Code 1.151 અને Claude Code એક્સટેન્શન 2.1.358 સાથે તપાસેલું.
