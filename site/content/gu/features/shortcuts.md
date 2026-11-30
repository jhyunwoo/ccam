---
title: "શૉર્ટકટ કમાન્ડ"
description: "ccam shortcut વડે કોઈ એકાઉન્ટને ccwork જેવો પોતાનો કમાન્ડ આપો, અને ccam shims install વડે ~/.local/bin માંની લિંક ફરી બનાવો."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

શૉર્ટકટ એટલે Claude Code ને કોઈ એક એકાઉન્ટ તરીકે શરૂ કરતો, તમે જાતે નામ આપેલો કમાન્ડ: `ccwork --resume` એ જ કરે છે જે `ccam work --resume` કરે છે. શૉર્ટકટ `~/.local/bin` માં ccam ની લિંક હોય છે, તેથી તે bash, zsh, સ્ક્રિપ્ટ અને `PATH` પરથી પ્રોગ્રામ ચલાવતી બીજી દરેક જગ્યાએ કામ કરે છે. શૉર્ટકટ ફરજિયાત નથી; જે એકાઉન્ટ તમે વારંવાર શરૂ કરો છો તેમના માટે બનાવો.

## ઉપયોગ

### શૉર્ટકટ બનાવવો

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` ચલાવવાથી Claude Code ને `work` તરીકે શરૂ કરતો `ccwork` કમાન્ડ બને છે; `ccam shortcut 2 ccside` નંબર 2 વાળા એકાઉન્ટ માટે એ જ કરે છે. એકાઉન્ટ ઉમેરતી વખતે `--shortcut` એ જ પગલામાં તેનો શૉર્ટકટ પણ બનાવે છે:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

એક એકાઉન્ટનો વધુમાં વધુ એક શૉર્ટકટ હોય છે, જે `~/.config/ccam/config.toml` માં `shortcut` તરીકે સેવ થાય છે. `ccam add` નું વિઝાર્ડ પહેલાં `Create a shortcut command for <name>? [y/N]` અને પછી `Shortcut name [cc<name>]:` પૂછે છે. વિઝાર્ડ વગર `ccam add` ફક્ત `--shortcut` આપ્યું હોય ત્યારે જ શૉર્ટકટ બનાવે છે. `ccam list` દરેક એકાઉન્ટનો શૉર્ટકટ બતાવે છે, અને ન હોય તો `-`.

નામના નિયમો, જે આ ક્રમમાં તપાસાય છે:

- `a-z`, `0-9`, `.`, `-` અને `_` માંથી 1 થી 64 અક્ષર, અને શરૂઆત અક્ષર કે અંકથી;
- `ccam`, `claude` કે `run` અને `usage` જેવો ccam નો કમાન્ડ નહીં;
- બીજા એકાઉન્ટનો શૉર્ટકટ નહીં;
- `~/.local/bin` માં પહેલેથી હોય તેવી ફાઇલ નહીં; ccam એ બનાવેલી લિંક (જેમ કે આ એકાઉન્ટનો પોતાનો શૉર્ટકટ) ચાલે;
- તમારા `PATH` પરના બીજા કોઈ executable નું નામ નહીં.

`config.toml` લોડ થાય ત્યારે પણ આ જ નિયમોથી તપાસાય છે. તમે હાથથી શૉર્ટકટ બદલો અને તે નામના નિયમોમાં બંધ ન બેસે, `claude` કે `ccam` હોય, કે બે એકાઉન્ટ એક જ શૉર્ટકટ વાપરે, તો તમે સુધારો નહીં ત્યાં સુધી દરેક કમાન્ડ એ એકાઉન્ટનું નામ જણાવતા સંદેશ સાથે નિષ્ફળ જાય છે.

`--dry-run` સાથે `ccam shortcut` નામ તપાસે છે અને કંઈ સેવ કે લિંક કર્યા વગર `Would set the shortcut of work to ccwork.` છાપે છે.

### શૉર્ટકટ જોવો, તેનું નામ બદલવું અને તેને દૂર કરવો

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

કમાન્ડનું નામ આપ્યા વગર `ccam shortcut work` એકાઉન્ટનો શૉર્ટકટ બતાવે છે. નવું નામ આપવાથી શૉર્ટકટનું નામ બદલાય છે: ccam જૂની લિંક કાઢી નાખે છે અને નવી બનાવે છે. `--remove` શૉર્ટકટ અને તેની લિંક કાઢી નાખે છે. `--dry-run` સાથે દૂર કરવાનો કમાન્ડ `Would remove ccwork, the shortcut of work.` છાપે છે અને કંઈ બદલતો નથી.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

નવું નામ અને `--remove` બંને એકસાથે આપો તો કમાન્ડ `give a command or --remove, not both` સાથે અટકે છે. એકાઉન્ટ પાસે પહેલેથી જે નામ છે તે જ ફરી આપો, તો `work: ccwork (unchanged)` છપાય છે, અને લિંક ખૂટતી હોય તો ફરી બને છે.

### શૉર્ટકટ વાપરવો

```sh
ccwork -p "summarise" --output-format json
```

`ccam <name>` નામ પછીના આર્ગ્યુમેન્ટ આપે છે એ જ રીતે શૉર્ટકટ દરેક આર્ગ્યુમેન્ટ Claude Code ને આપી દે છે. એમાં `--dry-run` અને `--help` પણ આવી જાય છે: લૉન્ચ પહેલેથી જોવું હોય તો `ccam --dry-run work` વાપરો.

### લિંક ફરી બનાવવી

```sh
ccam shims install
```

`ccam shims install` ખૂટતી દરેક શૉર્ટકટ લિંક બનાવે છે, અને જૂની પડી ગયેલી લિંકને તમે જે ccam બાઇનરીથી આ કમાન્ડ ચલાવો છો તેના તરફ વાળે છે (જેમ કે ccam ખસેડ્યા પછી). કોઈ એક શૉર્ટકટની જગ્યાએ ફાઇલ નડતી હોય, તો પણ બીજા શૉર્ટકટ અટકતા નથી. આ કમાન્ડ કોઈ આર્ગ્યુમેન્ટ લેતો નથી, અને `--dry-run` ને `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed `` સાથે નકારે છે.

## કેવી રીતે કામ કરે છે

શૉર્ટકટનું નામ સેવ કરતાં પહેલાં ccam તેને bin ફોલ્ડર અને `PATH` પરના બીજા દરેક ફોલ્ડર સામે તપાસે છે:

<!-- motion:shortcuts-check -->

નામ ક્રમવાર એક પછી એક તપાસમાંથી પસાર થાય છે. દરેક તપાસની બાજુમાં એવું નામ છે જેને એ તપાસ નકારે છે: `Work` નામના નિયમમાં બંધ બેસતું નથી, `run` ccam નો કમાન્ડ છે, `ccside` બીજા એકાઉન્ટનું છે, `ccfile` નામની ફાઇલ `~/.local/bin` માં પહેલેથી છે, અને `git` નામ રાખવાથી `/usr/bin/git` ઢંકાઈ જાય. દરેક તપાસ પાર કરે તે નામ જ સેવ થાય છે અને તેની લિંક બને છે.

1. ccam નામને પહેલાં `^[a-z0-9][a-z0-9._-]{0,63}$` સાથે સરખાવે છે, પછી ccam ના પોતાના કમાન્ડનાં નામ અને બીજાં એકાઉન્ટના શૉર્ટકટ સાથે. તે `~/.local/bin/<name>` જુએ છે, અને `PATH` પરના બીજા દરેક ફોલ્ડરમાં એ નામની executable ફાઇલ મળે અને તે ccam ની લિંક ન હોય, તો નામ નકારે છે.
2. ccam `config.toml` ને કામચલાઉ ફાઇલ, `fsync` અને `rename` વડે સેવ કરે છે.
3. જૂના શૉર્ટકટની લિંક ccam ની લિંક હોય તો જ ccam તેને કાઢી નાખે છે.
4. ccam સેટ કરેલા દરેક શૉર્ટકટને નામના ક્રમમાં તપાસે છે અને ખૂટતી દરેક લિંક બનાવે છે: ccam બાઇનરીના સાચા પાથ તરફની symbolic link. કોઈ એક શૉર્ટકટની જગ્યાએ ફાઇલ નડતી હોય તો પણ બીજા અટકતા નથી; ભૂલના સંદેશમાં એવા દરેકનું નામ હોય છે.

ccam પોતે બનાવેલી દરેક લિંક અને એ લિંક કઈ બાઇનરી ચલાવે છે તે `~/.local/state/ccam/shortcuts.json` માં નોંધે છે. કોઈ લિંક ccam ના પાથ તરફ જતી હોય, કે લિંક અને ccam નો પાથ બંને આખરે એક જ ફાઇલ પર પહોંચતાં હોય, તો એ લિંક ccam ની પોતાની ગણાય છે. નોંધાયેલી જે લિંકની બાઇનરી ત્યાર પછી ખસેડાઈ કે બદલાઈ ગઈ હોય (ccam બાઇનરી બીજા ફોલ્ડરમાં ગઈ, કે ccam ફરી ઇન્સ્ટૉલ થયું), તે લિંક જૂની ગણાય છે, અને ccam તેને આ ccam બાઇનરી તરફ વાળે છે. ccam ની બીજી ઇન્સ્ટૉલ થયેલી નકલ તરફ જતી નોંધાયેલી લિંક જેમ છે તેમ રહે છે. કંઈ દૂર કરતાં પહેલાં અને કોઈ ફાઇલ પર લખતાં પહેલાં ccam આ જ તપાસ કરે છે, તેથી તમારી પોતાની ccam ની નકલ કે તમે જાતે બનાવેલી લિંક જેવી, પોતે ન બનાવી હોય તેવી ફાઇલોને તે અડતું નથી.

તમે શૉર્ટકટ ચલાવો ત્યારે ccam ને ફક્ત તમે ટાઇપ કરેલું નામ જોઈએ છે:

<!-- motion:shortcuts-link -->

શેલ `PATH` પર `ccwork` શોધે છે, kernel લિંકને અનુસરીને ccam બાઇનરી શરૂ કરે છે, અને જે નામથી તે શરૂ થઈ (`argv[0]`) તે હજી પણ `ccwork` જ હોય છે. `ccam` સિવાયના કોઈ પણ નામથી શરૂ થાય ત્યારે ccam એક વાર `config.toml` લોડ કરે છે અને જેનો `shortcut` એ નામ હોય તે એકાઉન્ટ શોધે છે. પછી કૉન્ફિગ પહેલેથી લોડ કરેલું રાખીને તે [`ccam <name>`](/features/launch) જેવાં જ પગલાં લે છે, અને તમારા આર્ગ્યુમેન્ટ કોઈ ફેરફાર વગર `claude` ને આપે છે.

શેલ alias કે wrapper સ્ક્રિપ્ટને બદલે symlink કેમ? symlink દરેક શેલમાં અને સ્ક્રિપ્ટમાં કામ કરે છે, વધારાનું શેલ શરૂ કરવું પડતું નથી (જેમાં લગભગ 1 થી 2 ms લાગે), અને લૉન્ચ હજી પણ એક જ ફાઇલ વાંચે છે. `scripts/perf-check.sh` શૉર્ટકટને `hyperfine` વડે માપે છે, અને તેના પર `ccam <name>` જેટલી જ 10 ms (p95) ની મર્યાદા લાગુ પાડે છે.

### Windows પર

Windows પર શૉર્ટકટ એટલે `%USERPROFILE%\.local\bin` માં `ccwork.exe`. એકાઉન્ટ શોધતાં પહેલાં ccam છેડેથી `.exe` કાઢી નાખે છે (નાના-મોટા અક્ષરનો ભેદ રાખ્યા વગર), તેથી `ccwork`, `ccwork.exe` અને `CCWORK.EXE` ત્રણે `work` શરૂ કરે છે. ccam પહેલાં symbolic link બનાવવાનો પ્રયત્ન કરે છે, જે Windows ફક્ત Developer Mode માં કે administrator ને જ બનાવવા દે છે. એ અધિકાર ન હોય તો ccam hard link બનાવે છે: એ જ `ccam.exe` ફાઇલનું બીજું નામ, જેના માટે કોઈ ખાસ અધિકાર જોઈતો નથી. hard link અને `ccam.exe` એક જ ફાઇલ હોય, તો એ hard link ccam ની પોતાની ગણાય છે.

hard link હંમેશાં એ જ ફાઇલ ચલાવે છે જેમાંથી તે બની હતી. તેથી `ccam update` `ccam.exe` ની જગ્યાએ નવી ફાઇલ મૂકે ત્યારે hard link વાળા દરેક શૉર્ટકટને નવો કરે છે અને `✓ shortcut ccwork renewed` છાપે છે. `install.ps1` ફરી ચલાવવાથી પણ `ccam shims install` દ્વારા આ જ થાય છે (`OK 2 shortcuts now run the new ccam`), અને ccam ના જૂના વર્ઝનની નકલ હોય તેવા કોઈ પણ શૉર્ટકટ માટે `ccam shims install` અને `ccam doctor --fix` પણ આ જ કરે છે. નામની તપાસ બીજાં `PATH` ફોલ્ડરમાં `PATHEXT` ના દરેક extension (`.exe`, `.cmd` વગેરે) સાથે `<name>` શોધે છે.

શૉર્ટકટ શેલમાં ટાઇપ કરો (PowerShell, cmd.exe, Git Bash). Explorer, Run dialog કે `Start-Process` માંથી ખોલેલી symbolic link સાદા `ccam` તરીકે શરૂ થાય છે, અને એકાઉન્ટને બદલે ડેશબોર્ડ ખૂલે છે.

## સલામતી અને ખાસ કિસ્સા

- **કોઈ એકાઉન્ટની ન હોય તેવી લિંક.** `~/.local/bin` માં ccam ની કોઈ લિંકનું નામ કોઈ એકાઉન્ટ ન વાપરતું હોય (જેમ કે તમે `config.toml` માં `shortcut` હાથથી બદલ્યા પછી), તો ccam ડિફૉલ્ટ એકાઉન્ટ શરૂ કરી દેતું નથી. તે `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) `` સાથે અટકે છે. `ccam shortcut` વડે નામ ફરી સેટ કરો, કે લિંક કાઢી નાખો.
- **પહેલેથી રહેલી ફાઇલો.** ccam પોતે ન બનાવી હોય તેવી ફાઇલ ક્યારેય બદલતું નથી. `ccam shims install` આવી ફાઇલ માટે `<path> already exists and is not a ccam link, so it was left alone` જણાવે છે અને તો પણ બાકીની લિંક બનાવે છે. એવા કિસ્સામાં `ccam add` અને `ccam import` `shortcut: ccwork (not created; see above)` છાપે છે.
- **ખસેડેલી ccam બાઇનરી.** તમે ccam બાઇનરી ખસેડો, તો ccam એ બનાવેલી લિંક એવા પાથ તરફ જાય છે જે હવે અસ્તિત્વમાં નથી. `ccam shims install` (કે `ccam doctor --fix`) તેમને તમે જે ccam બાઇનરીથી કમાન્ડ ચલાવો છો તેના તરફ વાળે છે.
- **નામ બદલવું અને દૂર કરવું.** `ccam rename` પછી પણ શૉર્ટકટનું નામ એ જ રહે છે, અને લિંક કામ કરતી રહે છે, કારણ કે લિંક ccam તરફ જાય છે અને ccam નામ `config.toml` માં શોધે છે. `ccam remove` એકાઉન્ટની લિંક કાઢી નાખે છે. `ccam shortcut <account> <new>` નવી લિંક બનાવતાં પહેલાં જૂની કાઢી નાખે છે.
- **PATH.** ccam લિંક બનાવે અને `~/.local/bin` તમારા `PATH` પર ન હોય, તો તે `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` છાપે છે, અને તેની પછી ઉમેરવાની `export PATH=...` લાઇન છાપે છે. Windows પર એને બદલે તે PowerShell ની એવી લાઇન છાપે છે જે ફોલ્ડરને તમારા user `PATH` માં ઉમેરે.
- **પછીથી તપાસવું.** `ccam doctor` ખૂટતા શૉર્ટકટ આ રીતે જણાવે છે: `missing shortcuts in /home/me/.local/bin: ccwork`. તે ccam નું જૂનું વર્ઝન ચલાવતા શૉર્ટકટની જાણ પણ કરે છે, અને ફોલ્ડર `PATH` પર ન હોય ત્યારે ચેતવણી આપે છે. `ccam doctor --fix` ખૂટતી લિંક બનાવે છે અને જૂની લિંક નવી કરે છે, અને `→ fixed` ફક્ત પોતે બનાવેલી લિંક માટે જ કહે છે. હજી ઇન્સ્ટૉલ હોય તેવું બીજું ccam ચલાવતો શૉર્ટકટ કામ તો કરે જ છે, તેથી `ccam doctor` તેને ફક્ત માહિતી તરીકે બતાવે છે; `ccam doctor --fix` તેને તમે જે ccam બાઇનરીથી કમાન્ડ ચલાવો છો તેના તરફ વાળે છે, અને `ccam add` તથા `ccam import` તેને ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)`` તરીકે બતાવે છે.

## સંબંધિત

- [એકાઉન્ટ સ્વિચ કરવું](/features/launch)
- [એકાઉન્ટ ઉમેરવાં](/features/accounts)
- [કમાન્ડ સંદર્ભ](/docs/commands#shortcuts)
- [ccam ઇન્સ્ટૉલ કરો](/docs/install)
