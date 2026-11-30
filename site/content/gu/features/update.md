---
title: "ccam અપડેટ કરવું"
description: "ccam update SHA-256 તપાસ પછી ccam ને GitHub ની નવીનતમ રિલીઝથી બદલે છે. --check ફક્ત જણાવે છે, અને --version તમે આપેલો રિલીઝ tag ઇન્સ્ટૉલ કરે છે."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` GitHub પરથી ccam નું રિલીઝ ડાઉનલોડ કરે છે, તેને રિલીઝની `checksums.txt` સાથે સરખાવીને તપાસે છે, અને ચાલતી બાઇનરીને એક જ rename માં બદલી નાખે છે. ccam તમે install સ્ક્રિપ્ટથી કે archive માંથી ઇન્સ્ટૉલ કર્યું હોય ત્યારે આ કમાન્ડ વાપરો. [ડેશબોર્ડ](/features/dashboard) પણ ખૂલે ત્યારે દર વખતે GitHub પાસેથી નવીનતમ રિલીઝ જાણી લે છે અને `U` કી પર અપડેટ આપે છે: તમને પૂછ્યા પછી એ આ જ પગલાં ચલાવે છે. બીજો કોઈ કમાન્ડ GitHub નો સંપર્ક કરતો નથી, તેથી ઑફલાઇન હો ત્યારે પણ એ બધા એ જ રીતે ચાલે છે.

## ઉપયોગ

### નવીનતમ રિલીઝ ઇન્સ્ટૉલ કરવું

```sh
ccam update
```

`ccam update` GitHub પાસેથી નવીનતમ રિલીઝ જાણી લે છે, તેને ડાઉનલોડ કરે છે, તપાસે છે અને ccam ને બદલી નાખે છે:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

નવું રિલીઝ ન હોય, તો ccam `ccam 0.4.0 is up to date.` છાપે છે અને કંઈ બદલતું નથી.

### નવું રિલીઝ છે કે નહીં તે જોવું

```sh
ccam update --check
```

`--check` ફક્ત એટલું જણાવે છે કે નવું રિલીઝ છે કે નહીં, અને કંઈ ડાઉનલોડ કરતું નથી:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### કોઈ ચોક્કસ રિલીઝ ઇન્સ્ટૉલ કરવું

```sh
ccam update --version v0.3.0
```

`--version` તમે નામ આપો તે રિલીઝ ઇન્સ્ટૉલ કરે છે, પછી ભલે એ તમારી પાસેના વર્ઝન કરતાં નવું હોય કે જૂનું. એટલે જૂના વર્ઝન પર પાછા જવાની રીત પણ આ જ છે. tag `vMAJOR.MINOR.PATCH` જેવો હોવો જોઈએ, અને તેની પાછળ pre-release કે build નો પ્રત્યય હોઈ શકે; શરૂઆતનો `v` છોડી શકાય. બીજું કંઈ પણ આપો તો કમાન્ડ `--version takes a release tag such as v0.3.0, not "1.2"` જેવી ભૂલ સાથે નિષ્ફળ જાય છે. તમારી પાસે પહેલેથી હોય એ જ વર્ઝન આપો, તો ccam `ccam 0.4.0 is already installed.` છાપે છે. `--check` અને `--version` સાથે વાપરી શકાતા નથી.

### અપડેટ પહેલેથી જોવું

```sh
ccam --dry-run update
```

`--dry-run` સાથે ccam નવીનતમ tag શોધે છે (`--version` માં tag આપ્યો હોય તો નહીં) અને બાઇનરી પર એ જ તપાસ ચલાવે છે. પછી કંઈ ડાઉનલોડ કર્યા વગર છાપે છે કે તે શું ડાઉનલોડ કરત, શું ચકાસત અને શું બદલત:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## કેવી રીતે કામ કરે છે

ccam ઇન્સ્ટૉલ થયેલી બાઇનરીને અડે તે પહેલાં ડાઉનલોડ તપાસી લે છે, અને બાઇનરીને એક જ rename માં બદલે છે. તમે Claude Code શરૂ કરો ત્યારે આમાંનો કોઈ કોડ ચાલતો નથી.

1. ccam ચાલતી બાઇનરી શોધે છે અને symbolic link ઉકેલીને તેનો સાચો પાથ મેળવે છે. બદલાય છે તે આ સાચા પાથ પરની ફાઇલ જ.
2. `--version` ન આપ્યો હોય, તો ccam redirect ને અનુસર્યા વગર `<releases>/latest` ને request મોકલે છે, અને `Location` header (`…/tag/v0.5.0`) માંથી tag વાંચે છે. આ માટે તે GitHub API ને બદલે releases પેજ વાપરે છે, તેથી API ની કલાકની 60 request ની મર્યાદા અહીં લાગુ પડતી નથી. 10 સેકન્ડમાં જવાબ ન મળે, તો આ પૂછપરછ timeout થાય છે.
3. ccam tag ને એક કડક pattern સાથે તપાસે છે. tag ડાઉનલોડ URL માં અને છપાતા શેલ કમાન્ડમાં વપરાય છે, તેથી `/`, `%`, space કે શેલના ખાસ અક્ષરોવાળું કંઈ પણ આગળ જતું નથી. પછી ccam તેને ચાલતા વર્ઝન સાથે સરખાવે છે; ક્રમમાં pre-release તેના રિલીઝ પહેલાં આવે છે.
4. ccam નક્કી કરે છે કે બાઇનરી બદલવાની તેને છૂટ છે કે નહીં (નીચે જુઓ).
5. ccam `ccam_<os>_<arch>.tar.gz` (Windows પર `ccam_windows_<arch>.zip`) અને `checksums.txt` એકસાથે ડાઉનલોડ કરે છે, અને બંને માટે મળીને 2 મિનિટ આપે છે. દરેક ડાઉનલોડ વધુમાં વધુ 256 MB નું હોઈ શકે.
6. બીજું કંઈ પણ થાય તે પહેલાં archive નો SHA-256 `checksums.txt` માંની તેની લાઇન સાથે મેળ ખાવો જોઈએ. લાઇન ન મળે કે checksum જુદો હોય, તો અપડેટ `nothing was changed` સાથે અટકી જાય છે.
7. ccam archive વાંચે છે અને `ccam` નામની પહેલી સામાન્ય ફાઇલ લે છે (Windows ની zip માંથી `ccam.exe`). ફોલ્ડર, લિંક અને બીજી એન્ટ્રીઓ અવગણાય છે, અને બાઇનરી પણ વધુમાં વધુ 256 MB ની હોઈ શકે.
8. ccam નવી બાઇનરીને જૂની બાઇનરીની બાજુમાં કામચલાઉ ફાઇલ `.ccam.tmp*` માં, જૂની ફાઇલના permission bits સાથે લખે છે. પછી એ ફાઇલ ડિસ્ક પર flush થાય છે અને જૂની ફાઇલની જગ્યાએ rename થાય છે.

environment variable `CCAM_RELEASES_URL` વડે mirror કે ટેસ્ટ માટે `https://github.com/jhyunwoo/ccam/releases` ની જગ્યાએ બીજું સરનામું આપી શકાય છે. તેની રચના પણ એવી જ હોવી જોઈએ: `<url>/latest` એ `<url>/tag/<tag>` પર redirect કરે, અને assets `<url>/download/<tag>/<asset>` પર હોય.

tag શોધવાથી લઈને rename સુધીનાં બધાં પગલાં:

<!-- motion:update-pipeline -->

archive અને `checksums.txt` સમાંતર ડાઉનલોડ થાય છે, અને checksum મેળ ન ખાય ત્યાં સુધી કંઈ લખાતું નથી. rename atomic છે, એટલે crash થાય કે ડિસ્ક ભરાઈ જાય તોપણ જૂની કે નવી, બેમાંથી એક આખી બાઇનરી જ રહે છે, અડધી ક્યારેય નહીં. `~/.local/bin/ccwork` જેવા શૉર્ટકટ કમાન્ડ ccam બાઇનરી તરફની symlink છે, તેથી કોઈ ફેરફાર વગર એ નવું વર્ઝન ચલાવે છે.

Windows પર ચાલતા પ્રોગ્રામની ફાઇલ બદલી કે કાઢી શકાતી નથી; ફક્ત તેનું નામ બદલી શકાય છે. તેથી ccam નવી બાઇનરી `ccam.exe.new` માં લખે છે, ચાલતી `ccam.exe` નું નામ `ccam.exe.old` કરે છે, અને નવી ફાઇલનું નામ `ccam.exe` કરે છે. છેલ્લું પગલું નિષ્ફળ જાય, તો ccam જૂની બાઇનરીને તેનું મૂળ નામ પાછું આપે છે. આગલું અપડેટ જેટલી `ccam.exe.old` ફાઇલો કાઢી શકે તેટલી કાઢી નાખે છે. અગાઉની કોઈ `ccam.exe.old` માંથી હજી કોઈ સેશન ચાલતું હોય, તો ચાલતી બાઇનરીનું નામ તેને બદલે `ccam.exe.old-<time>` થાય છે. symbolic link ને બદલે hard link હોય એવા શૉર્ટકટ ([શૉર્ટકટ કમાન્ડ](/features/shortcuts)) તરત પછી નવેસરથી બને છે, તેથી એ પણ નવું વર્ઝન ચલાવે છે. આમાં ફક્ત હમણાં બદલાયેલી બાઇનરીની જ નહીં, પણ ccam એ બનાવેલી, ccam ના કોઈ પણ જૂના વર્ઝનની બધી hard link આવી જાય છે.

### પેકેજથી ઇન્સ્ટૉલ થયેલું ccam

`.deb` માંથી ઇન્સ્ટૉલ થયેલી ccam ની નકલ apt સંભાળે છે. apt ની જાણ બહાર તેને બદલી નાખો, તો પેકેજ database અને ફાઇલ વચ્ચે મેળ ન રહે. તેથી ડાઉનલોડ કરતાં પહેલાં ccam તપાસે છે કે બાઇનરી કોની છે:

<!-- motion:update-managed -->

1. `/usr/bin`, `/bin`, `/usr/sbin` કે `/sbin` માંની બાઇનરી પેકેજથી ઇન્સ્ટૉલ થયેલી ગણાય છે.
2. બાઇનરી બીજે ક્યાંય હોય, તો `dpkg` ઇન્સ્ટૉલ હોય અને `dpkg -S <path>` સફળ થાય ત્યારે એ પણ પેકેજવાળી ગણાય છે.
3. નહીં તો ccam બાઇનરીની બાજુમાં કામચલાઉ `.ccam-update-*` ફાઇલ બનાવીને કાઢી નાખે છે, જેથી ખાતરી થાય કે ત્યાં લખી શકાય છે.

પેકેજવાળી બાઇનરી હોય, તો ccam ત્યાં જ અટકે છે અને apt નાં પગલાં છાપે છે:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Linux સિવાયની સિસ્ટમ પર ફક્ત install સ્ક્રિપ્ટવાળી લાઇન છપાય છે: Windows પર `irm https://ccam.dev/install.ps1 | iex`. ફોલ્ડરમાં લખી શકાય એમ ન હોય, તો ccam install સ્ક્રિપ્ટ ફરી ચલાવવાનું સૂચવે છે; એ સ્ક્રિપ્ટ ccam ને `~/.local/bin` માં ઇન્સ્ટૉલ કરે છે.

## સલામતી અને ખાસ કિસ્સા

- development build પોતાનું વર્ઝન `dev` બતાવે છે અને તેની પાસે સરખામણી માટે કોઈ રિલીઝ નથી, તેથી `ccam update` અને `ccam update --check` તેને નકારે છે. `ccam update --version vX.Y.Z` તેની ઉપર રિલીઝ ઇન્સ્ટૉલ કરી દે છે. `go install` વડે બનાવેલા build માટે [ccam ઇન્સ્ટૉલ કરો](/docs/install#other-ways-to-install) જુઓ.
- ડાઉનલોડ નિષ્ફળ જાય, તમારા platform માટેનું asset ન મળે, કે checksum મેળ ન ખાય, તો ઇન્સ્ટૉલ થયેલી બાઇનરી જેમ હતી તેમ જ રહે છે.
- ન હોય એવું રિલીઝ માગો, તો કમાન્ડ `there is no release <tag>` સાથે નિષ્ફળ જાય છે. GitHub HTTP 403 કે 429 સાથે ના પાડે, તો ccam જણાવે છે કે આ કદાચ rate limit છે, અને થોડી વાર પછી ફરી પ્રયાસ કરવાનું કહે છે.
- `--check` ફક્ત વાંચે છે. બાઇનરી પેકેજવાળી છે કે તેમાં લખી શકાય છે, એ તે તપાસતું નથી.
- જૂના tag સાથે `--version` આપવો, એ જ પાછા જવાની રીત છે.

## સંબંધિત

- [ccam ઇન્સ્ટૉલ કરો](/docs/install)
- [કમાન્ડ સંદર્ભ](/docs/commands)
- [વારંવાર પૂછાતા પ્રશ્નો](/docs/faq)
