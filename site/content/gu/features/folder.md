---
title: "ફોલ્ડર પ્રમાણે એકાઉન્ટ"
description: "ccam folder થી કોઈ ફોલ્ડર અને તેની અંદરનાં બધાં ફોલ્ડર માટે એક એકાઉન્ટ નક્કી કરો (જેમ કે કંપનીના કોડ માટે work); નામ વગર શરૂ થતું Claude Code એ જ વાપરે છે."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` કોઈ ફોલ્ડર માટે એકાઉન્ટ નક્કી કરે છે, ઉદાહરણ તરીકે કંપનીના કોડવાળા ફોલ્ડર માટે `work`. `ccam folder work ~/code/company` પછી `~/code/company` કે તેનાં સબફોલ્ડરમાં એકાઉન્ટના નામ વગરનું દરેક લૉન્ચ Claude Code ને `work` તરીકે શરૂ કરે છે. એ ફોલ્ડરની બહાર પહેલાંની જેમ ડિફૉલ્ટ એકાઉન્ટ શરૂ થાય છે. `ccam personal` કે `ccpersonal` જેવા શૉર્ટકટથી એકાઉન્ટનું નામ આપો, તો હંમેશાં એ જ એકાઉન્ટ શરૂ થાય છે.

## ઉપયોગ

### ફોલ્ડરનું એકાઉન્ટ સેટ કરવું

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` ચલાવવાથી `~/code/company` અને તેની નીચેના દરેક ફોલ્ડર માટે `work` એકાઉન્ટ નક્કી થાય છે. એકાઉન્ટ નામથી કે નંબરથી આપો, અને ફોલ્ડર relative કે absolute પાથ તરીકે; બીજી લાઇનની જેમ ફોલ્ડર ન આપો, તો ccam હાલનું ફોલ્ડર વાપરે છે. ccam ફોલ્ડરના પાથમાંની symbolic link ઉકેલીને તેને સેવ કરે છે, અને એ જ ફોલ્ડર માટે ફરી સેટ કરવાથી તેનું એકાઉન્ટ બદલાઈ જાય છે. `--dry-run` સાથે ccam ફેરફાર સેવ કર્યા વગર ફક્ત છાપે છે.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### ફોલ્ડર જોવાં

```sh
ccam folder
```

આર્ગ્યુમેન્ટ વગર `ccam folder` એકાઉન્ટ સેટ કરેલાં ફોલ્ડરની યાદી બતાવે છે, અને પછી હાલના ફોલ્ડરમાં લૉન્ચ કયું એકાઉન્ટ વાપરશે અને શા માટે, તે બતાવે છે:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### ફોલ્ડરનું એકાઉન્ટ દૂર કરવું

```sh
ccam folder --remove ~/code/company
```

`--remove` બરાબર એ જ ફોલ્ડરની એન્ટ્રી કાઢી નાખે છે, અને ફોલ્ડર ન આપો તો હાલના ફોલ્ડરની. જે સબફોલ્ડરને એકાઉન્ટ ફક્ત ઉપરના ફોલ્ડરમાંથી મળતું હોય, ત્યાં ccam એ ઉપરના ફોલ્ડરનું નામ જણાવે છે અને કંઈ દૂર કરતું નથી.

### ફોલ્ડરમાં Claude Code શરૂ કરવું

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

`~/code/company` ની અંદર આ `work` તરીકે ચાલે છે. આ લૉન્ચ ફોલ્ડરનું એકાઉન્ટ વાપરે છે:

- `ccam -p "…"` અને જેનો પહેલો આર્ગ્યુમેન્ટ Claude Code માટેનો ઓપ્શન હોય તેવું બીજું કોઈ પણ લૉન્ચ
- નામ વગરનું `ccam run`, અને `ccam --dry-run`
- `ccam --fallback -p "…"` નો પહેલો પ્રયાસ
- ડેશબોર્ડ (એકલું `ccam`): તમે symbolic link દ્વારા ફોલ્ડરમાં પહોંચ્યા હો તો પણ તે cursor ફોલ્ડરના એકાઉન્ટ પર રાખીને ખૂલે છે

## કેવી રીતે કામ કરે છે

દરેક ફોલ્ડર `~/.config/ccam/config.toml` માં એક `[[folder]]` એન્ટ્રી છે. આ એ જ ફાઇલ છે જે દરેક લૉન્ચ આમ પણ વાંચે છે:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` ફોલ્ડરને symbolic link ઉકેલેલા absolute પાથમાં ફેરવીને સેવ કરે છે. એ જ ફોલ્ડર ફરી સેટ કરવાથી તેનું એકાઉન્ટ બદલાય છે.
2. નામ વગરનું લૉન્ચ ફોલ્ડરની એન્ટ્રીઓ જુએ છે. એક પણ એન્ટ્રી ન હોય તો તે તરત ડિફૉલ્ટ એકાઉન્ટ લે છે.
3. નહીં તો તે working directory ને દરેક `path` સાથે string તરીકે સરખાવે છે: ફોલ્ડર પોતે કે તેની નીચેનું ફોલ્ડર મેળ ખાય છે, પણ ફક્ત એ જ અક્ષરોથી શરૂ થતું ફોલ્ડર ક્યારેય નહીં (`/code/company` માં `/code/companyx` આવતું નથી). સૌથી ઊંડી એન્ટ્રીને અગ્રતા મળે છે, તેથી `~/code` માટે `personal` અને `~/code/company` માટે `work` રાખી શકાય.
4. working directory જેમ છે તેમ કોઈ એન્ટ્રી સાથે મેળ ન ખાય ત્યારે જ ccam તેની symbolic link ઉકેલીને ફરી સરખાવે છે.
5. Windows અને macOS પર સરખામણીમાં નાના-મોટા અક્ષરનો ભેદ ગણાતો નથી, કારણ કે ત્યાંની file system પણ સામાન્ય રીતે એવું જ કરે છે.

`config.toml` સિવાય બીજી કોઈ ફાઇલ વંચાતી નથી, તેથી ફોલ્ડરની અંદરના લૉન્ચમાં માપી શકાય એટલો સમય પણ ઉમેરાતો નથી (એન્ટ્રીઓ સાથે કે વગર 4.0 ms; `hyperfine` થી 300 વાર ચલાવીને માપ્યું).

## સલામતી અને ખાસ કિસ્સા

- `ccam rename` ફોલ્ડરની એન્ટ્રીઓ નવા નામ પર લઈ જાય છે, અને `ccam remove` દૂર કરેલા એકાઉન્ટની એન્ટ્રીઓ કાઢી નાખે છે.
- જે એન્ટ્રીનું એકાઉન્ટ હવે અસ્તિત્વમાં ન હોય, તે એ ફોલ્ડરમાં નામ વગરનું લૉન્ચ અટકાવે છે: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` આવી એન્ટ્રીઓની જાણ કરે છે, અને જેનું ફોલ્ડર હવે નથી તેવી એન્ટ્રીઓની પણ.
- `ccam next` વારાફરતી કે વપરાશ પ્રમાણે પસંદ કરે છે, અને ફોલ્ડર જોતું નથી.

## સંબંધિત

- [એકાઉન્ટ સ્વિચ કરવું](/features/launch)
- [શૉર્ટકટ કમાન્ડ](/features/shortcuts)
- [એકાઉન્ટ ઉમેરવાં](/features/accounts)
- [કમાન્ડ સંદર્ભ](/docs/commands)
