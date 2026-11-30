---
title: "CLAUDE_CONFIG_DIR સમજૂતી"
description: "Claude Code માં CLAUDE_CONFIG_DIR શું કરે છે, ફોલ્ડરમાં શું સચવાય છે, macOS લૉગિન ક્યાં રાખે છે, અને એકાઉન્ટ વચ્ચે કઈ ફાઇલો શેર થઈ શકે."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` Claude Code ને કહે છે કે `~/.claude` ને બદલે કયું ફોલ્ડર વાપરવું. એકાઉન્ટને લગતું બધું એ ફોલ્ડરમાં રહે છે: લૉગિન, સેટિંગ્સ, MCP સર્વર, plugins અને વાતચીતનો ઇતિહાસ. દરેક વખતે અલગ ફોલ્ડર આપો, એટલે દરેક ફોલ્ડર અલગ એકાઉન્ટ બની જાય છે.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## શું CLAUDE_CONFIG_DIR સત્તાવાર રીતે સમર્થિત છે?

હા. Claude Code ની [environment variables ની યાદીમાં](https://code.claude.com/docs/en/env-vars) તે કૉન્ફિગરેશન ફોલ્ડર બદલવાની રીત તરીકે આપેલું છે, આ નોંધ સાથે: "useful for running multiple accounts side by side" (ઘણાં એકાઉન્ટ સાથે સાથે ચલાવવા માટે ઉપયોગી). Claude Code ની [લૉગિન વિશેની માર્ગદર્શિકા](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) પણ ઘણાં એકાઉન્ટથી લૉગિન કરવા માટે આ જ વાપરે છે. તેને તમારા શેલમાં કે user સેટિંગ્સમાં સેટ કરી શકો છો, પણ કોઈ પ્રોજેક્ટનાં સેટિંગ્સમાં નહીં.

## ફોલ્ડરમાં શું હોય છે?

Claude Code 2.1.309 સાથે તપાસેલું:

| પાથ | અંદર શું છે | શેર થઈ શકે? |
| --- | --- | --- |
| `.credentials.json` | લૉગિન ટોકન (Linux, Windows), MCP OAuth ટોકન | ના |
| `.claude.json` | એકાઉન્ટની વિગતો, user MCP સર્વર, દરેક પ્રોજેક્ટની સ્થિતિ | ના (MCP સર્વર અલગથી) |
| `settings.json` | પરવાનગીઓ, hooks, મૉડલ, સ્ટેટસ લાઇન, plugins | હા |
| `CLAUDE.md` | બધા પ્રોજેક્ટને લાગુ પડતી સૂચનાઓ | હા |
| `agents/`, `commands/`, `skills/`, `plugins/` | એક્સટેન્શન્સ | હા |
| `projects/` | `.jsonl` ફાઇલો તરીકે સચવાયેલી વાતચીત, દરેક પ્રોજેક્ટની મેમરી | હા |
| `history.jsonl` | prompt નો ઇતિહાસ | હા |
| `sessions/`, `shell-snapshots/`, `cache/` વગેરે | ચાલતી વખતની સ્થિતિ | ના |

## લોકો ક્યાં ગૂંચવાય છે?

**`CLAUDE_CONFIG_DIR` વગર `.claude.json` એ `~/.claude` ની અંદર હોતી નથી.** ત્યારે Claude Code તેને ફોલ્ડરની બાજુમાં, `~/.claude.json` તરીકે રાખે છે. તમે `CLAUDE_CONFIG_DIR=~/.claude` વાપરવાનું શરૂ કરો, તો Claude Code તેના બદલે `~/.claude/.claude.json` શોધે છે, અને તમારું એકાઉન્ટ તેને મળતું નથી. `ccam import` આ બંનેને લિંક કરીને પ્રશ્ન ઉકેલે છે. પહેલાં ક્યારેક `CLAUDE_CONFIG_DIR=~/.claude` સાથે ચલાવ્યું હોવાથી `~/.claude` માં પોતાની અલગ `.claude.json` પણ હોય, તો ccam બંને ફાઇલોને અડતું નથી અને એ વિશે જણાવે છે, કારણ કે કઈ ફાઇલ સાચી છે એ ફક્ત તમે જ જાણો છો.

**macOS પર લૉગિન ફોલ્ડરમાં નહીં, Keychain માં હોય છે.** Claude Code તેને `Claude Code-credentials` નામે સાચવે છે. `CLAUDE_CONFIG_DIR` સેટ કરેલું હોય ત્યારે નામના અંતે `-` અને ફોલ્ડરના પાથના SHA-256 ના પહેલા 8 hex અંકો પણ લાગે છે. Keychain item નું account નામ `$USER` હોય છે. એટલે દરેક ફોલ્ડરને અલગ Keychain entry મળે છે, અને ફોલ્ડર ખસેડો કે તેનું નામ બદલો તો તેનું લૉગિન ખોવાઈ જાય છે; આ જ કારણે macOS પર `ccam rename` ફોલ્ડરનું નામ બદલતું નથી. Keychain માં લખવાનું શક્ય ન બને, તો Claude Code તેને બદલે ફોલ્ડરમાંની `.credentials.json` વાપરે છે, જેમ [તેના દસ્તાવેજોમાં](https://code.claude.com/docs/en/authentication#credential-management) લખ્યું છે.

**દરેક સાઇન-ઇન ફોલ્ડરમાં નથી રહેતું.** API key વગરનું Claude Console સાઇન-ઇન ફોલ્ડરની બહાર સચવાય છે, તેથી અલગ ફોલ્ડર રાખવા છતાં આવાં બે સાઇન-ઇન અલગ રહી શકતાં નથી. claude.ai લૉગિન અને API key દરેક ફોલ્ડરમાં અલગ રહે છે.

## Windows પર ફોલ્ડર ક્યાં હોય છે?

ડિફૉલ્ટ રીતે તે `%USERPROFILE%\.claude` હોય છે. લૉગિન તેની અંદરની `.credentials.json` માં રહે છે. Claude Code ને Windows Credential Manager વાપરવાનું સેટ કર્યું હોય, તો લૉગિન ત્યાં રહે છે, અને macOS ની જેમ જ તેનું નામ ફોલ્ડરના પાથ પરથી બને છે. Linux અને macOS ની જેમ જ, દરેક વધારાના એકાઉન્ટ માટે `CLAUDE_CONFIG_DIR` ને બીજા ફોલ્ડર પર સેટ કરો.

## શું ફોલ્ડર ફાઇલો શેર કરી શકે?

હા, symbolic link ચાલે છે: લિંક કરેલી `settings.json` કે લિંક કરેલા `projects/` ફોલ્ડર દ્વારા Claude Code વાંચે અને લખે છે, અને લિંકને જેમની તેમ રહેવા દે છે. MCP સર્વર અપવાદ છે, કારણ કે તે લૉગિન સાથે એક જ `.claude.json` માં રહે છે; તેમને `--mcp-config` વડે આપો.

ccam બરાબર આ જ નિયમો પર બનેલું છે. ccam ફોલ્ડરને કેવી રીતે લિંક કરે છે તે [શેરિંગ](/features/share) માં જુઓ, અને આખું ચિત્ર સમજવા [ઘણાં એકાઉન્ટ માટેની માર્ગદર્શિકા](/guides/multiple-claude-code-accounts) વાંચો.
