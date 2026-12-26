---
title: "ccam ઇન્સ્ટૉલ કરો"
metaTitle: "Linux, macOS અને Windows પર ccam ઇન્સ્ટૉલ કરો"
description: "Linux, macOS કે Windows પર ccam એક કમાન્ડ, Homebrew, .deb કે go install વડે ઇન્સ્ટૉલ કરો, અને ccam update વડે અપડેટ કરો. પહેલાં Claude Code ઇન્સ્ટૉલ હોવું જોઈએ."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam તમારા માટે Claude Code શરૂ કરે છે, એટલે પહેલાં [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) ઇન્સ્ટૉલ કરો અને `claude --version` ચાલે છે કે નહીં તે તપાસી લો.

Linux કે macOS પર ટર્મિનલમાં આ ચલાવો:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

સ્ક્રિપ્ટ તમારી સિસ્ટમ માટેનું રિલીઝ ડાઉનલોડ કરે છે, તેનો SHA-256 checksum તપાસે છે અને `ccam` ને `~/.local/bin` માં મૂકે છે. તમે પછીથી પસંદ કરો તે `ccwork` જેવા શૉર્ટકટ કમાન્ડ પણ ccam આ જ ફોલ્ડરમાં બનાવે છે. આ ફોલ્ડર તમારા `PATH` માં ન હોય, તો `~/.bashrc` કે `~/.zshrc` માં કઈ લાઇન ઉમેરવી તે સ્ક્રિપ્ટ છાપી આપે છે.

Windows પર PowerShell માં આ ચલાવો:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

તે `ccam_windows_<arch>.zip` ડાઉનલોડ કરે છે, તેનો SHA-256 checksum તપાસે છે અને `ccam.exe` ને `%USERPROFILE%\.local\bin` માં મૂકે છે. Claude Code નું ઇન્સ્ટૉલર પણ `claude.exe` ને આ જ ફોલ્ડરમાં મૂકે છે. આ ફોલ્ડર હજી તમારા યુઝર `PATH` માં ન હોય, તો સ્ક્રિપ્ટ તેને ઉમેરે છે, અને `%USERPROFILE%\bin` જેવી બીજી એન્ટ્રીઓને જેમ છે તેમ રહેવા દે છે. પછી નવું ટર્મિનલ ખોલો.

## સમર્થિત સિસ્ટમ

- x86-64 અને ARM64 પર Linux: Ubuntu, Debian, Fedora, Arch, Alpine અને બીજાં ડિસ્ટ્રિબ્યુશન. બાઇનરી સ્ટેટિક છે, એટલે તેને કોઈ ડિપેન્ડન્સીની જરૂર પડતી નથી.
- Apple silicon અને Intel પર macOS.
- x86-64 અને ARM64 પર Windows 10 અને 11, PowerShell, Windows Terminal કે Git Bash માં:
  - શેર કરેલાં ફોલ્ડર Developer Mode વગર પણ ચાલે છે.
  - શેર કરેલી ફાઇલો (`settings.json`, `CLAUDE.md`, `history.jsonl`) માટે Developer Mode (Settings > System > For developers) ચાલુ હોવો જોઈએ, કારણ કે Windows પર ફાઇલની લિંક બનાવવાની છૂટ ફક્ત આ મોડમાં કે administrator ને જ મળે છે; [Windows પર શેરિંગ](/features/share#on-windows) જુઓ.
  - Developer Mode વગર પહેલું `ccam add` ફક્ત MCP સર્વર અને એક્સટેન્શન્સ સાથે `default` ગ્રુપ બનાવે છે, અને Developer Mode ચાલુ કર્યા પછી બાકીનું કેવી રીતે ઉમેરવું તે જણાવે છે.
- WSL ની અંદર ccam બીજી કોઈ પણ Linux સિસ્ટમની જેમ જ ચાલે છે.

## ઇન્સ્ટૉલ કરવાની બીજી રીતો

**Homebrew.** macOS અને Linux પર:

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork` જેવા શૉર્ટકટ ત્યારે પણ `~/.local/bin` માં જ બને છે, તેથી એ ફોલ્ડર તમારા `PATH` માં હોવું જોઈએ. `brew upgrade` પછી પણ તે ચાલતા રહે છે.

**Debian અને Ubuntu પેકેજ.** [રિલીઝ પેજ](https://github.com/jhyunwoo/ccam/releases) પરથી `ccam_<version>_linux_amd64.deb` ડાઉનલોડ કરીને ઇન્સ્ટૉલ કરો:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

આ પેકેજ `/usr/bin/ccam` ઇન્સ્ટૉલ કરે છે.

**સોર્સમાંથી.** Go 1.26 કે તેથી નવું વર્ઝન હોય તો:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

રિલીઝ tag (`@latest` કે `@vX.Y.Z`) ઇન્સ્ટૉલ કરો, તો ccam એ જ વર્ઝન બતાવે છે, અને `ccam update` તથા ડેશબોર્ડમાં આવતી અપડેટની ઑફર બંને કામ કરે છે. `@main` માંથી કે tag પછીના commits વાળા local checkout માંથી બનાવેલું ccam વર્ઝન તરીકે `dev` બતાવે છે, અને `--version` ન આપો તો `ccam update` તેને અપડેટ કરવાની ના પાડે છે.

**કોઈ ચોક્કસ વર્ઝન.** `CCAM_VERSION` સેટ કરો:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## શેલ completion

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Completion એકાઉન્ટનાં નામ સહિત `ccam` ના દરેક કમાન્ડ અને ઓપ્શનને આવરી લે છે.

## Claude Code plugin

ccam નો પૂરો લાભ લેવા ccam plugin ઇન્સ્ટૉલ કરો. વપરાશ મર્યાદાએ મળતું નોટિફિકેશન અને મર્યાદા રેકોર્ડ, `/ccam:switch`, [આપમેળે સ્વિચિંગ](/features/auto-switch) અને Claude નું [`ccam agent`](/features/agent) વાપરવું, આ બધું plugin પર આધાર રાખે છે. plugin Claude Code ને પોતાને પણ ccam વાપરતાં શીખવે છે: કયા એકાઉન્ટમાં જગ્યા છે તે તપાસવું, `ccam pick` વડે જુદાં જુદાં એકાઉન્ટ પર સમાંતર `claude -p` workers શરૂ કરવા, અને કોઈ skill કે MCP સર્વર કેમ ખૂટે છે તે `ccam ext` વડે સમજાવવું. તેને Claude Code ની અંદર ઇન્સ્ટૉલ કરો:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

plugin આટલું ઉમેરે છે:

- લૉગિન કરતા કે ફાઇલો ખસેડતા કમાન્ડ સૂચવતી, પણ તેમને જાતે ક્યારેય ન ચલાવતી એક skill;
- `/ccam:usage`, `/ccam:ext` અને `/ccam:switch` કમાન્ડ;
- `/ccam:agent-driven-development` skill, જે plan ના tasks અને તેમના reviews [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) વડે ચલાવે છે, જેથી plan નો વપરાશ તમારાં બીજાં એકાઉન્ટ પર પડે (plugin પહેલેથી હોય, તો તેને [અપડેટ કરો](/docs/skills#3-update-or-remove));
- બે hooks ([વિગત](/features/next#inside-claude-code)). પહેલો hook કોઈ સેશન વપરાશ મર્યાદાએ અટકે ત્યારે ટર્મિનલમાં નોટિફિકેશન બતાવે છે; Linux અને macOS પર [`auto_switch`](/features/auto-switch) ચાલુ હોય, તો પછી ccam એ સેશનને જગ્યાવાળા બીજા એકાઉન્ટમાં ખસેડે છે. બીજો hook `/ccam:switch [account]` વડે વાતચીતને બીજા એકાઉન્ટને સોંપવા દે છે.

hooks `ccam` ચલાવે છે, તેથી Claude Code જે `PATH` જુએ છે તેમાં તે હોવું જોઈએ. plugin એક જ વાર ઇન્સ્ટૉલ કરો: ગ્રુપ દ્વારા એક્સટેન્શન્સ અને `settings.json` શેર કરતાં બધાં એકાઉન્ટ તેને લોડ કરે છે, અને `default` ગ્રુપ આ બંને શેર કરે છે. કયાં એકાઉન્ટ તેને લોડ કરે છે તે `ccam ext` બતાવે છે.

[Skills અને plugins](/docs/skills) દરેક skill અને કમાન્ડ સમજાવે છે: તે શું કરે છે, ક્યારે વાપરવો અને Claude ને શું કહેવું.

## Agents pane

`ccam-agents` plugin વાતચીતની બાજુમાં એક pane ઉમેરે છે, જે બતાવે છે કે આ સેશન માટે કોણ કામ કરે છે: રન શરૂ થયા તે ક્રમમાં એક tree તરીકે. પહેલી લાઇન મુખ્ય સેશન છે: કોઈ [`ccam agent`](/features/agent#watching-agents) રન તેનું એકાઉન્ટ જણાવે ત્યારે એકાઉન્ટ સાથે, `working` કે `idle`, અને સ્થિતિ પ્રમાણે રનની સંખ્યા. તેની નીચે આ સેશને શરૂ કરેલા `ccam agent` રન અને Claude Code ના પોતાના subagents (Agent tool) છે, દરેક સાથે તેની સ્થિતિ (ચાલતો હોય ત્યારે spinner, પછી `✓` પૂરો થયો, `✗` નિષ્ફળ ગયો, `■` અટકાવ્યો), ccam agent માટે એકાઉન્ટ, કેટલા સમયથી ચાલે છે અને તેનું task. જે રન બીજા પછી આગળ ચાલે છે, એટલે વપરાશ મર્યાદાએ બીજા એકાઉન્ટ તરીકે કે `--resume` વડે, તે જેને અનુસરે છે તે રનની નીચે લટકે છે. મર્યાદાએ જે રન આગળ ચાલ્યો તેના પર `↪` દેખાય છે, અને તેનું continuation નવા એકાઉન્ટ સાથે `after limit` title વાળું હોય છે; resume પર `↻` નિશાન હોય છે. પહોળા pane માં દરેક પંક્તિ પર એક જ સમય-અક્ષ પર સમયનો બાર પણ હોય છે. પૂરા થયેલા રન પંક્તિઓ કરતાં વધુ થઈ જાય, ત્યારે સૌથી જૂના `… <n> earlier finished` માં સંકેલાઈ જાય છે. બેમાંથી કોઈ પણ પ્રકારનો રન ચાલતો હોય ત્યાં સુધી સ્ટેટસ લાઇનમાં `ccam: <n> agent(s) running` દેખાય છે. તેને Claude Code ની અંદર ઇન્સ્ટૉલ કરો:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

તેને mods ચલાવતું Claude Code વર્ઝન (2.1.336 સાથે ચકાસેલું) અને `PATH` માં `ccam` જોઈએ; જૂના ccam સાથે pane `This needs a newer ccam: run ccam update.` કહે છે, અને `PATH` માં `ccam` ન હોય તો `ccam was not found on the PATH.` કહે છે. pane આ સેશનના પહેલા રન વખતે (બેમાંથી કોઈ પણ પ્રકારના) ફક્ત એક જ વાર જાતે ખૂલે છે, અને ફક્ત ત્યારે જ જ્યારે ટર્મિનલ ઓછામાં ઓછું 144 કૉલમ પહોળું હોય. `/ccam-agents` તેને કોઈ પણ પહોળાઈએ ખોલે છે. તે ફક્ત આ સેશનના રન બતાવે છે: [`auto_switch`](/features/auto-switch) અને relay ની જેમ જે સેશન બીજા process માં ખસી ગયું હોય, તેના agents દેખાતા નથી, અને teammates કે workflow agents પણ દેખાતા નથી. Claude Code subagent ની પંક્તિ Claude Code process જેટલો સમય રહે છે, એટલે `/clear` તેને રાખે છે, અને Claude Code ફરી શરૂ કરો ત્યારે તે જતી રહે છે.

## ઇન્સ્ટૉલેશન તપાસો

```sh
ccam version
ccam doctor
```

`ccam doctor` તપાસે છે કે Claude Code મળે છે કે નહીં, અને દરેક એકાઉન્ટ ફોલ્ડર, લિંક અને લૉગિન બરાબર છે કે નહીં. પછી [શરૂઆતનું સેટઅપ](/docs/quick-start) કરો.

## અપડેટ

```sh
ccam update --check
ccam update
```

`ccam update --check` ફક્ત એટલું જણાવે છે કે નવું રિલીઝ આવ્યું છે કે નહીં. `ccam update` તમારી સિસ્ટમ માટેનું રિલીઝ ડાઉનલોડ કરે છે, રિલીઝની `checksums.txt` સાથે તેનો SHA-256 checksum સરખાવે છે, અને પછી `ccam` ફાઇલને એક જ પગલામાં બદલી નાખે છે. checksum મેળ ન ખાય, તો કશું બદલાતું નથી. `ccwork` જેવા શૉર્ટકટ ccam ની લિંક છે, તેથી તે તરત જ નવું વર્ઝન ચલાવે છે.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

ડેશબોર્ડ (ટર્મિનલમાં આર્ગ્યુમેન્ટ વગરનું `ccam`) પણ ખૂલે ત્યારે દર વખતે નવું રિલીઝ તપાસે છે, અને હોય તો અપડેટ કરવાનું પૂછે છે: `U` દબાવો અને પુષ્ટિ કરો. બીજો કોઈ કમાન્ડ અપડેટ તપાસતો નથી, અને ccam પૂછ્યા વગર ક્યારેય અપડેટ થતું નથી. જૂના રિલીઝ સહિત કોઈ ચોક્કસ રિલીઝ ઇન્સ્ટૉલ કરવા `--version` આપો. `ccam --dry-run update` કશું બદલ્યા વગર બતાવે છે કે શું ડાઉનલોડ થશે અને શું બદલાશે.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

ઇન્સ્ટૉલ સ્ક્રિપ્ટ ફરી ચલાવવાથી પણ `~/.local/bin` માંનું ccam અપડેટ થાય છે. ccam ને રિલીઝ tag માંથી `go install` વડે બનાવ્યું હોય, તો `ccam update` ચલાવો, કે પછી એ જ `go install` કમાન્ડ ફરી ચલાવો.

**Windows.** `ccam update` Windows માટેની `.zip` ડાઉનલોડ કરે છે. Windows પર ચાલતો પ્રોગ્રામ બદલી શકાતો નથી, તેથી જૂની બાઇનરીનું નામ બદલીને `ccam.exe.old` કરાય છે, અને આગલું અપડેટ તેને કાઢી નાખે છે. અગાઉની `ccam.exe.old` માંથી કોઈ સેશન હજી ચાલતું હોય, તો નામ `ccam.exe.old-<time>` રખાય છે. hard link હોય તેવા શૉર્ટકટ તરત પછી નવેસરથી બને છે. જૂની બાઇનરીમાંથી Claude Code નું સેશન હજી ચાલતું હોય ત્યારે પણ `install.ps1` ફરી ચલાવવાથી આમ જ થાય છે. hard link વાળા શૉર્ટકટ નવેસરથી બનાવે ત્યારે સ્ક્રિપ્ટ `OK 2 shortcuts now run the new ccam` છાપે છે.

**Homebrew.** Homebrew એ ઇન્સ્ટૉલ કરેલા ccam ને `ccam update` જાતે બદલતું નથી, તે કામ Homebrew પર છોડે છે. તેને આ રીતે અપડેટ કરો:

```sh
brew upgrade ccam
```

**Debian અને Ubuntu પેકેજ.** apt એ ઇન્સ્ટૉલ કરેલા `/usr/bin/ccam` ને `ccam update` બદલતું નથી; તેને બદલે તે આ પગલાં છાપે છે. [રિલીઝ પેજ](https://github.com/jhyunwoo/ccam/releases) પરથી નવું `ccam_<version>_linux_amd64.deb` ડાઉનલોડ કરો અને જૂના પેકેજ પર જ ઇન્સ્ટૉલ કરો:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## અનઇન્સ્ટૉલ કરો

`ccam uninstall` ccam ને અને તેણે બનાવેલું બધું દૂર કરે છે. તે પહેલાં શું શું દૂર થશે તેની યાદી બતાવે છે, અને પૂછે છે:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` ફક્ત એ યાદી બતાવે છે અને કશું દૂર કરતું નથી. એના વગર ચલાવો તો `ccam uninstall` આટલું કરે છે:

- દરેક એકાઉન્ટ `ccam remove` ની જેમ દૂર થાય છે. ccam નાં ફોલ્ડરમાં આવેલું એકાઉન્ટ પહેલાં લૉગઆઉટ થાય છે, અને પછી તેના ફોલ્ડર, વાતચીતના ઇતિહાસ અને સેટિંગ્સ સાથે કાઢી નખાય છે.
- તમે [ઇમ્પોર્ટ કરેલું](/docs/commands) `~/.claude` ફોલ્ડર સાદા `claude` માટે જ્યાં છે ત્યાં જ રહે છે. તે કોઈ ગ્રુપમાં હોય, તો તેણે શેર કરેલી દરેક વસ્તુની નકલ તેને પાછી મળે છે. ccam એ કોઈ સ્ટેટસ લાઇનને લપેટી હોય, તો તેની `settings.json` માં ccam ની સ્ટેટસ લાઇનની જગ્યાએ એ જૂની સ્ટેટસ લાઇન પાછી મુકાય છે. તેમાં ccam plugin હોય, તો Claude Code માં ચલાવવાનો `/plugin uninstall` કમાન્ડ ccam છાપે છે.
- શૉર્ટકટ કમાન્ડ, `~/.config/ccam`, `~/.local/share/ccam` (ccam ના trash સાથે) અને `~/.local/state/ccam` કાઢી નખાય છે, અને છેલ્લે `ccam` કમાન્ડ પોતે.

કોઈ એકાઉન્ટ ચાલતું હોય ત્યારે ccam અનઇન્સ્ટૉલ કરવાની ના પાડે છે; પહેલાં તેનાં Claude Code સેશન બંધ કરો. apt એ ઇન્સ્ટૉલ કરેલું `/usr/bin/ccam` રહી જાય છે; તેને પછીથી `sudo apt remove ccam` વડે દૂર કરો. Homebrew એ ઇન્સ્ટૉલ કરેલું ccam પણ રહી જાય છે: `brew uninstall ccam` ચલાવો. Windows પર ચાલતો પ્રોગ્રામ પોતાને કાઢી શકતો નથી, તેથી `ccam uninstall` છેલ્લે `ccam.exe` માટેનો `Remove-Item` કમાન્ડ છાપે છે.
