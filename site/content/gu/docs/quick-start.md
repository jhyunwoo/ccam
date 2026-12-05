---
title: "શરૂઆતનું સેટઅપ"
metaTitle: "શરૂઆતનું સેટઅપ: Claude Code એકાઉન્ટ ઉમેરો, સ્વિચ કરો"
description: "ccam શરૂઆતથી સેટ કરો: Claude Code એકાઉન્ટ ઉમેરો, હાલનાં સેટિંગ્સ લાવો, દરેકને ccwork જેવો શૉર્ટકટ આપો, plugin ચાલુ કરો અને વપરાશ તપાસો."
updated: 2026-12-05
order: 2
translation: machine
sourceHash: "7ecd4619bbf0"
---

નવા ઇન્સ્ટૉલથી લઈને એક શબ્દથી એકાઉન્ટ સ્વિચ કરી શકો ત્યાં સુધીનાં બધાં પગલાં આ પેજ પર છે. પહેલાં [ccam ઇન્સ્ટૉલ કરો](/docs/install); ccam માટે Claude Code જરૂરી છે. તમે પહેલેથી Claude Code વાપરતા હો, તો શરૂ કરતાં પહેલાં આ પેજના અંતે [પહેલેથી ~/.claude વાપરો છો?](#already-using-claude) વાંચી લો.

## 1. તમારું પહેલું એકાઉન્ટ ઉમેરો

```sh
ccam add
```

વિઝાર્ડ `personal` કે `work` જેવું નામ પૂછે છે. પછી એ પૂછે છે કે આ એકાઉન્ટ તમારાં બીજાં એકાઉન્ટ સાથે કઈ આઇટમ શેર કરે, અને શૉર્ટકટ કમાન્ડ બનાવવો કે નહીં (પગલું 3 જુઓ). પછી તે `claude auth login` ચલાવે છે, અને સાઇન ઇન કરવા માટે બ્રાઉઝર ખૂલે છે. રિમોટ મશીન પર બ્રાઉઝર કદાચ `http://localhost:…/callback` પેજ પર પહોંચે અને તે ખૂલે જ નહીં; ત્યારે એ સરનામું ટર્મિનલમાં પેસ્ટ કરો, એટલે ccam સાઇન-ઇન પૂરું કરી દેશે. સાઇન-ઇન પૂરું થાય ત્યારે આવું દેખાય છે:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. તમારાં હાલનાં સેટિંગ્સ લઈ આવો

તમે પહેલાં Claude Code વાપર્યું હોય, તો તમારાં સેટિંગ્સ, `CLAUDE.md` અને એક્સટેન્શન્સ `~/.claude` માં છે, અને MCP સર્વર `~/.claude.json` માં. દરેક એકાઉન્ટને આ બધું મળે એ માટે એને શેર કરેલા `default` ગ્રુપમાં કૉપિ કરો:

```sh
ccam migrate
```

કૉપિ કરતાં પહેલાં ccam બતાવે છે કે શું કૉપિ થશે, અને તમને પૂછે છે. તે `~/.claude` ને ફક્ત વાંચે છે, લૉગિન ક્યારેય કૉપિ કરતું નથી, અને તમે `--history` ન ઉમેરો ત્યાં સુધી વાતચીતનો ઇતિહાસ છોડી દે છે. વિગતો માટે [હાલનું સેટઅપ કૉપિ કરવું](/features/share#copy-an-existing-setup) જુઓ.

## 3. બીજું એકાઉન્ટ ઉમેરો

```sh
ccam add work
```

નામ તમે કમાન્ડ લાઇન પર આપી દીધું છે, એટલે વિઝાર્ડ તે પૂછતું નથી; તે જોડાવા માટેનાં ગ્રુપ બતાવે છે, જેમાં `default` પહેલેથી ચેક કરેલું હોય છે. આ વખતે એકાઉન્ટને `ccwork` જેવો પોતાનો શૉર્ટકટ કમાન્ડ આપો, જેથી તેને એક શબ્દથી શરૂ કરી શકો. ગ્રુપ પછી વિઝાર્ડ પૂછે છે:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

`y` દબાવીને નામ લખો, અથવા સૂચવેલું નામ વાપરવા માટે સીધું Enter દબાવો:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

પછી બ્રાઉઝરમાં બીજા એકાઉન્ટથી સાઇન ઇન કરો. ccam એકાઉન્ટ અને તેનો શૉર્ટકટ બતાવીને પુષ્ટિ કરે છે:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. એકાઉન્ટ સ્વિચ કરો

`ccam work` Claude Code ને work એકાઉન્ટ તરીકે શરૂ કરે છે. શૉર્ટકટનો પ્રશ્ન છોડી દીધો હોય, તો શૉર્ટકટ ગમે ત્યારે ઉમેરી શકો છો:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

હવે આમાંનો કોઈ પણ કમાન્ડ Claude Code ને work એકાઉન્ટ તરીકે શરૂ કરે છે (`ccam list` માં તેનો નંબર `2` છે):

```sh
ccwork
ccam work
ccam 2
```

એકલું `ccam` ચલાવવાથી [ડેશબોર્ડ](/features/dashboard) ખૂલે છે: એરો કી વડે કે નંબર લખીને એકાઉન્ટ પર જાઓ, પછી Enter દબાવો. એકાઉન્ટ શરૂ કરવાની બધી રીતો [એકાઉન્ટ સ્વિચ કરવું](/features/launch) પેજ પર છે.

શૉર્ટકટ કે એકાઉન્ટના નામ પછી લખેલું બધું જેમનું તેમ Claude Code ને જાય છે, એટલે તમે જાણો છો એ જ ઓપ્શન વાપરતા રહો:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. plugin અને સ્ટેટસ લાઇન ચાલુ કરો

બે વધુ પગલાંથી વપરાશ મર્યાદા સંભાળવી સહેલી બને છે. પહેલાં Claude Code ની અંદર ccam plugin ઇન્સ્ટૉલ કરો:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

કોઈ સેશન વપરાશ મર્યાદાએ અટકે ત્યારે plugin તમને જણાવે છે, અને એ મર્યાદા નોંધી રાખે છે, જેથી ccam એ એકાઉન્ટ બહુ વહેલું ફરી પસંદ ન કરે. તે `/ccam:switch` પણ ઉમેરે છે, અને Claude ને `ccam agent` વડે task ના ભાગ તમારાં બીજાં એકાઉન્ટને સોંપવા દે છે. plugin એક જ વાર ઇન્સ્ટૉલ કરો: `default` ગ્રુપ એક્સટેન્શન્સ અને `settings.json` શેર કરે છે, તેથી તેનાં બધાં એકાઉન્ટને plugin મળી જાય છે. કયાં એકાઉન્ટ તેને લોડ કરે છે તે `ccam ext` બતાવે છે ([Claude Code plugin](/docs/install#claude-code-plugin)).

પછી એકાઉન્ટનું નામ અને તેનો વપરાશ Claude Code ની સ્ટેટસ લાઇનમાં મૂકો:

```sh
ccam statusline install
```

હવે સ્ટેટસ લાઇનમાં `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` જેવું દેખાય છે (દરેક મર્યાદા માટે એક બાર અને રીસેટ થવાનો બાકી સમય), એટલે મર્યાદા અચાનક આવી પડતી નથી.

## 6. શું શેર કરવું તે પસંદ કરો

ડિફૉલ્ટ રીતે MCP સર્વર, `settings.json`, ગ્લોબલ `CLAUDE.md` અને એક્સટેન્શન્સ (agents, commands, skills અને plugins) `default` ગ્રુપ દ્વારા બધાં એકાઉન્ટ વચ્ચે શેર થાય છે. વાતચીતનો ઇતિહાસ શેર થતો નથી. એક એકાઉન્ટની વાતચીત બીજા એકાઉન્ટમાં ચાલુ રાખવી હોય, તો ઇતિહાસને ગ્રુપમાં ઉમેરો:

```sh
ccam group set default --add history
```

કંઈ પણ બદલતાં પહેલાં ccam બતાવે છે કે તે દરેક એકાઉન્ટ માટે શું ખસેડશે. વિગતો માટે [એકાઉન્ટ વચ્ચે શેરિંગ](/features/share) જુઓ.

## 7. વપરાશ તપાસો અને મર્યાદાએ પણ કામ ચાલુ રાખો

```sh
ccam usage
ccam next --continue
```

`ccam usage` દરેક એકાઉન્ટનો 5 કલાકનો અને સાપ્તાહિક વપરાશ બતાવે છે ([દરેક એકાઉન્ટનો વપરાશ](/features/usage)). કોઈ એકાઉન્ટ મર્યાદાએ પહોંચે ત્યારે `ccam next --continue` એ જ વાતચીત આગલા એકાઉન્ટ તરીકે ખોલે છે, અને `/ccam:switch` આ જ કામ Claude Code ની અંદરથી કરે છે ([મર્યાદાએ પહોંચ્યા પછી ચાલુ રાખવું](/features/next)). Linux અને macOS પર [આપમેળે સ્વિચિંગ](/features/auto-switch) આ સ્વિચ તમારા વતી કરી શકે છે. લાંબા task માં Claude તેના ભાગ [`ccam agent`](/features/agent) વડે તમારાં બીજાં એકાઉન્ટને પણ સોંપી શકે છે.

## પહેલેથી ~/.claude વાપરો છો?

ફરીથી સાઇન ઇન કરવાને બદલે તેને રજિસ્ટર કરો:

```sh
ccam import
```

ફોલ્ડર જ્યાં છે ત્યાં જ રહે છે, અને સાદું `claude` પહેલાંની જેમ ચાલતું રહે છે.
