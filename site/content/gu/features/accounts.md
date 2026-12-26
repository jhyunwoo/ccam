---
title: "એકાઉન્ટ ઉમેરવાં"
description: "ccam add વડે Claude Code એકાઉન્ટ ઉમેરો, રિમોટ મશીન પર સાઇન ઇન કરો, ccam import વડે હાલનાં ફોલ્ડર રજિસ્ટર કરો, અને એકાઉન્ટ જુઓ, નામ બદલો કે દૂર કરો."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

ccam નું દરેક એકાઉન્ટ પોતાના લૉગિન સાથેનું અલગ Claude Code કૉન્ફિગ ફોલ્ડર છે. `ccam add` નવું એકાઉન્ટ બનાવીને તેમાં સાઇન ઇન કરે છે, અને `ccam import` તમારી પાસે પહેલેથી હોય તેવું `~/.claude` જેવું ફોલ્ડર રજિસ્ટર કરે છે. એકાઉન્ટની યાદી જોવાની, નામ બદલવાની અને એકાઉન્ટ દૂર કરવાની રીત પણ આ પેજ પર છે.

## ઉપયોગ

જ્યાં પણ કમાન્ડ `<name|number>` લે, ત્યાં એકાઉન્ટનું નામ કે તેનો સ્લૉટ નંબર (`ccam list` માં `#` કૉલમ) આપી શકો છો. `ccam list` અને `ccam completion` કશું બદલતા નથી, તેથી તે `--dry-run` સ્વીકારે છે. એકાઉન્ટ બદલતા કમાન્ડ (`add`, `login`, `logout`, `use`, `rename`, `remove` અને `import`) તેની ના પાડે છે, અને સંદેશમાં પોતાનું નામ આપે છે: `` --dry-run is not supported by `ccam add`; nothing was changed ``.

### એકાઉન્ટ ઉમેરવું

```sh
ccam add
```

ટર્મિનલ પર કોઈ ઓપ્શન વગર `ccam add` ચલાવો, તો વિઝાર્ડ ખૂલે છે. તેમાં આ પગલાં આવે છે:

1. એકાઉન્ટનું નામ (તમે ન આપ્યું હોય તો);
2. એકાઉન્ટ કેવી રીતે સાઇન ઇન કરશે: હમણાં Claude લૉગિન, API key, કે પછીથી Claude લૉગિન;
3. કયાં ગ્રુપમાં જોડાવું, જેમાં `default` ચેક કરેલું હોય છે (હજી એક પણ ગ્રુપ ન હોય, તો `default` ગ્રુપ શું શેર કરશે તે બતાવે છે);
4. `Create a shortcut command for work? [y/N]`;
5. પુષ્ટિ માટે સારાંશ.

`Esc` એક પગલું પાછળ લઈ જાય છે. સારાંશ પછી ccam એકાઉન્ટ બનાવે છે. તમે હમણાં Claude લૉગિન પસંદ કર્યું હોય, તો તે `claude auth login` શરૂ કરે છે, અને બ્રાઉઝરમાં સાઇન-ઇન પેજ ખૂલે છે.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

`--group`, `--no-group`, `--shortcut` કે `--no-login` માંથી કોઈ પણ ઓપ્શન આપો, કે ટર્મિનલ વગર ચલાવો (ઉદાહરણ તરીકે pipe માંથી), તો વિઝાર્ડ ખૂલતું નથી, અને ત્યારે નામ આપવું ફરજિયાત છે. ccam દરેક ઓપ્શનને આ રીતે સંભાળે છે:

- `--shortcut <command>`: કંઈ પણ બનાવતાં પહેલાં ccam કમાન્ડનું નામ [શૉર્ટકટના નિયમો](/features/shortcuts) પ્રમાણે તપાસે છે, અને છેલ્લા પગલામાં `~/.local/bin` માં કમાન્ડ બનાવે છે. આ ઓપ્શન વગર કોઈ શૉર્ટકટ બનતો નથી.
- `--group <group>`: એકાઉન્ટ `default` ને બદલે આ ગ્રુપમાં જોડાય છે. એકથી વધુ ગ્રુપમાં જોડાવા માટે ઓપ્શન ફરી ફરી આપો. `default` ન હોય તો ccam તેને બનાવી લે છે, પણ હજી ન બનેલા બીજા કોઈ ગ્રુપની ના પાડે છે અને `ccam group add` વાપરવાનું કહે છે.
- `--no-group`: એકાઉન્ટ કોઈ ગ્રુપમાં જોડાતું નથી અને કશું શેર કરતું નથી.
- `--no-login`: ccam સાઇન ઇન કર્યા વગર એકાઉન્ટ બનાવે છે. પછીથી `ccam login <name>` વડે સાઇન ઇન કરો.
- `--api --key-from <source>`: એકાઉન્ટ Claude લૉગિનને બદલે API key વાપરે છે ([API key એકાઉન્ટ](/features/api)).

એકાઉન્ટના નામમાં `a-z`, `0-9`, `-` અને `_` માંથી 1 થી 32 અક્ષર હોય છે, અને નામ અક્ષર કે અંકથી શરૂ થાય છે. નામ ફક્ત અંકોનું ન હોઈ શકે, કારણ કે `ccam 2` નો અર્થ સ્લૉટ 2 થાય છે. નામ કોઈ ccam કમાન્ડનું પણ ન હોઈ શકે (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), એટલે `ccam <name>` નો અર્થ ક્યારેય ગૂંચવાતો નથી.

તમે ઉમેરો તે પહેલું એકાઉન્ટ ડિફૉલ્ટ એકાઉન્ટ બને છે. `--group` વગર નવું એકાઉન્ટ `default` ગ્રુપમાં જોડાય છે. પહેલું એકાઉન્ટ આ ગ્રુપ બનાવે છે. આ ગ્રુપ MCP સર્વર, સેટિંગ્સ, `CLAUDE.md` અને એક્સટેન્શન્સ શેર કરે છે ([એકાઉન્ટ વચ્ચે શેરિંગ](/features/share) જુઓ). Windows પર ફાઇલની લિંક ફક્ત Developer Mode માં જ બની શકે છે. Developer Mode વગર પહેલું એકાઉન્ટ ફક્ત `mcp` અને `extensions` સાથે `default` બનાવે છે અને એ વાત જણાવે છે (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`). `--group` માં સેટિંગ્સ, મેમરી કે ઇતિહાસ શેર કરતું ગ્રુપ આપો, તો ccam તેની ના પાડે છે.

### રિમોટ મશીન પર સાઇન ઇન કરવું

SSH પર `claude auth login` નો બ્રાઉઝરવાળો ભાગ કામ ન કરે એવું બની શકે છે. Claude Code રિમોટ મશીન પરના callback સર્વર (`http://localhost:<port>/callback`) પર સાઇન-ઇનની રાહ જુએ છે, પણ સાઇન-ઇન પૂરું કરતું બ્રાઉઝર તમારા કમ્પ્યુટર પર ચાલે છે. ત્યાં એ સરનામે કશું હોતું નથી, એટલે બ્રાઉઝર `ERR_CONNECTION_REFUSED` જેવી ભૂલ બતાવે છે. છતાં સરનામામાં એક વાર જ વપરાતો કોડ હોય છે, તેથી ccam એ કોડ Claude Code સુધી પહોંચાડી શકે છે:

<!-- motion:accounts-relay -->

ccam તમારું ટર્મિનલ Claude Code ને સોંપતું નથી. તે Claude Code ના standard input ને એક pipe સાથે જોડે છે અને તમે લખો તે દરેક લાઇન તેમાં કૉપિ કરે છે, તેથી Claude Code ના `Paste code here` પ્રશ્ન પર પેસ્ટ કરેલો કોડ પણ પહોંચી જાય છે. કોઈ લાઇન callback સરનામું હોય, તો ccam તેને ફક્ત આ શરતે સ્વીકારે છે: host `localhost`, `127.0.0.1` કે `[::1]` હોય, port આપેલો હોય, path `/callback` હોય અને `code` તથા `state` બંને હોય. `http://` લખવું જરૂરી નથી. પછી ccam બ્રાઉઝરે મોકલી હોત તે રીતે સર્વર પર એ સરનામે request મોકલે છે: 10 સેકન્ડના timeout સાથે અને redirect અનુસર્યા વગર. આ request રાહ જોતા `claude auth login` ના callback સર્વર સુધી પહોંચે છે (ડાયાગ્રામમાં તૂટક લાઇન). Claude Code કોડ મેળવીને લૉગિન સેવ કરે છે; Linux પર એકાઉન્ટ ફોલ્ડરની `.credentials.json` માં. પેસ્ટ કરેલી કોઈ પણ લાઇન ccam ને બીજા host નો સંપર્ક ક્યારેય કરાવી શકતી નથી.

લૉગિન શરૂ થાય તે પહેલાં ccam આ છાપે છે:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

સફળ થાય ત્યારે તે `→ Passed the sign-in to Claude Code on this machine.` છાપે છે.

લૉગિન ટર્મિનલ પર input ની રાહ જુએ ત્યારે ccam ટર્મિનલનો echo અને line mode બંધ કરે છે, અને તમે લખો તે દરેક અક્ષરની જગ્યાએ `*` બતાવે છે, જેથી પેસ્ટ કરેલો કોડ કે callback સરનામું સ્ક્રીન પર ન દેખાય. લાઇન એડિટિંગ ccam જાતે કરે છે: `Enter` લાઇન મોકલે છે, `Backspace` એક અક્ષર ભૂંસે છે, અને ખાલી લાઇન પર `Ctrl+D` input પૂરું કરે છે. લૉગિન પૂરું થાય ત્યારે ટર્મિનલ પહેલાં જેવું થઈ જાય છે. `Ctrl+C`, `SIGTERM` કે `SIGHUP` થી ccam બંધ તો થાય જ છે, અને ત્યારે પણ ટર્મિનલ પહેલાં જેવું થઈ જાય છે. standard input અને standard error પર ટર્મિનલ ન હોય, તો લાઇનો જેમ આવે તેમ કૉપિ થાય છે.

### પહેલેથી હોય તેવું ફોલ્ડર રજિસ્ટર કરવું

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` નવું ફોલ્ડર બનાવતું નથી. તે હાલનું ફોલ્ડર જ્યાં છે ત્યાં જ રાખીને તેને `config.toml` માં `dir` તરીકે રજિસ્ટર કરે છે. તે ફોલ્ડરને ક્યારેય ખસેડતું કે કૉપિ કરતું નથી, કારણ કે refresh token ની નકલ થાય તો બંને નકલ એકબીજાને લૉગઆઉટ કરી દે.

ફોલ્ડર ન આપો, તો તે રજિસ્ટર ન થયેલાં `~/.claude` અને `~/.claude-*` ફોલ્ડર શોધે છે અને દરેક વિશે પૂછે છે; `-y` કે `--yes` આપો, તો મળેલાં બધાં ફોલ્ડર પૂછ્યા વગર ઇમ્પોર્ટ થાય છે. નામ ફોલ્ડર પરથી બને છે (`~/.claude` નું `main`, `~/.claude-work` નું `work`, `~/.claude-2` નું `acct2`). ccam નામ ન બનાવી શકે, કે નામ પહેલેથી વપરાયેલું હોય, તો તે ફોલ્ડર બતાવે છે અને સાથે ચલાવવાનો `--name` વાળો કમાન્ડ પણ આપે છે. મળેલું કોઈ ફોલ્ડર ઇમ્પોર્ટ ન થઈ શકે, તો તે `Skipped <path>: <reason>` તરીકે જણાવાય છે, અને બાકીનાં ઇમ્પોર્ટ થાય છે.

`ccam import ~/.claude-ops --name ops` ફક્ત એ એક ફોલ્ડરને `ops` તરીકે રજિસ્ટર કરે છે; `--name` વગર નામ ઉપર કહ્યું તેમ ફોલ્ડર પરથી બને છે. `--name` ફોલ્ડરની સાથે જ ચાલે છે, તેથી `ccam import --name ops` ની ના પડે છે: `--name needs a folder: ccam import <folder> --name ops`.

ccam પહેલાં બધા પ્રશ્નો પૂછી લે છે, પછી `config.toml` ફરી લોડ કરીને ફોલ્ડર રજિસ્ટર કરે છે, જેથી એ દરમિયાન બીજા ccam કમાન્ડે સેવ કરેલા ફેરફારો સચવાઈ રહે. `✓` વાળી લાઇનો સેવ થયા પછી આવે છે.

`CLAUDE_CONFIG_DIR` ન હોય ત્યારે Claude Code `.claude.json` ને તમારા હોમ ફોલ્ડરમાં, `~/.claude` ની બાજુમાં રાખે છે. તેથી તમે `~/.claude` ઇમ્પોર્ટ કરો અને તેની અંદર પોતાની `.claude.json` ન હોય, તો ccam `~/.claude.json` તરફ જતી `~/.claude/.claude.json` લિંક બનાવે છે. પછી સાદું `claude` અને `ccam main` એક જ એકાઉન્ટ જુએ છે.

`~/.claude` ની અંદર પોતાની `.claude.json` પણ હોય અને બહાર `~/.claude.json` પણ, તો ccam બંનેને જેમ છે તેમ રહેવા દે છે અને એ વાત જણાવે છે. ત્યારે `ccam main` અંદરની ફાઇલ વાપરશે અને સાદું `claude` બહારની, એટલે બંનેની લૉગિન વિગતો અને MCP સર્વર અલગ અલગ રહેશે. એક જ ફાઇલ રાખવી હોય, તો અંદરની ફાઇલની જગ્યાએ લિંક મૂકો ([doctor](/features/doctor) પણ આ જણાવે છે).

ફોલ્ડરમાં કોઈ રજિસ્ટર થયેલા એકાઉન્ટ જેવું જ લૉગિન હોય (એટલે કે ફોલ્ડર કૉપિ કરેલું હોય), તો ccam એ જણાવે છે: બેમાંથી જે પહેલું લૉગિન રિન્યૂ કરે, તે બીજાને લૉગઆઉટ કરી દે છે. તેથી આ ફોલ્ડર વાપરતાં પહેલાં `ccam login <name>` ચલાવો.

તમે ઉમેરો નહીં ત્યાં સુધી ઇમ્પોર્ટ કરેલાં એકાઉન્ટ કોઈ ગ્રુપમાં હોતાં નથી (`ccam group join <group> <name>`), અને તેમનો શૉર્ટકટ પણ બનતો નથી.

### એકાઉન્ટની યાદી જોવી અને ડિફૉલ્ટ પસંદ કરવું

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (કે `ccam ls`) સ્લૉટ, નામ, શૉર્ટકટ, ઇમેઇલ, ગ્રુપ અને છેલ્લો ઉપયોગ બતાવે છે, અને ડિફૉલ્ટ એકાઉન્ટની આગળ `*` મૂકે છે. ઇમેઇલ કૉલમમાં ફોલ્ડર અત્યારે જે એકાઉન્ટથી લૉગિન છે તેનો ઇમેઇલ દેખાય છે (ફોલ્ડરની `.claude.json` માંથી). ccam એ નોંધેલો ઇમેઇલ એનાથી જુદો હોય, તો નોંધેલો ઇમેઇલ પાછળ `(was …)` તરીકે આવે છે:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

એકાઉન્ટ એકથી વધુ સંસ્થાનાં હોય ત્યારે `ccam list` માં `Organization` કૉલમ ઉમેરાય છે (અંગત પ્લાનમાં `personal` દેખાય છે).

`ccam list --json` સ્ક્રિપ્ટ માટે એકાઉન્ટને JSON તરીકે છાપે છે. દરેક એકાઉન્ટ એક ઑબ્જેક્ટ છે, જેમાં `slot`, `shortcut`, `name`, `email` (કોષ્ટકની જેમ, હાલના લૉગિનનો), `default`, `dir`, `last_used` (એકાઉન્ટ ક્યારેય શરૂ ન થયું હોય તો આ ફીલ્ડ હોતું નથી), `groups`, `share`, `plan` અને `org` હોય છે. `share` દરેક આઇટમ (`mcp`, `settings`, `memory`, `extensions`, `history`) માટે જણાવે છે કે તે કયા ગ્રુપમાંથી આવે છે, કે પછી `"local"`.

`ccam use 2` સ્લૉટ 2 વાળા એકાઉન્ટને ડિફૉલ્ટ બનાવે છે. તમે એકાઉન્ટનું નામ ન આપો અને [ફોલ્ડર](/features/folder) માટે પણ કોઈ એકાઉન્ટ સેટ ન હોય ત્યારે આ એકાઉન્ટ શરૂ થાય છે. તે `config.toml` માં ફક્ત `default` બદલે છે, અને કોઈ ઓપ્શન લેતું નથી.

### ફરી સાઇન ઇન કરવું અને લૉગઆઉટ કરવું

```sh
ccam login work
ccam login --expired
```

`ccam login work` હાલના `work` એકાઉન્ટમાં `ccam add` ની જેમ જ ફરી સાઇન ઇન કરે છે ([કેવી રીતે કામ કરે છે](#how-it-works), પગલાં 5 અને 6). Claude Code ઇમેઇલને લૉગિન પેજ માટે ફક્ત સૂચન તરીકે લે છે, એટલે બની શકે કે તમે પહેલાં કરતાં કોઈ બીજા Claude એકાઉન્ટમાં સાઇન ઇન થઈ જાઓ. ccam નવા લૉગિનને `[profile.login]` સાથે સરખાવે છે અને ફરક હોય તો જણાવે છે (`ccam: this login is other@company.com, but work was dev@company.com before.`). તે નવું લૉગિન રાખે છે, અને તેને કેવી રીતે પાછું ફેરવવું તે કહે છે: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

બીજા Claude એકાઉન્ટમાં લૉગિન થાય, તો એકાઉન્ટનો [મર્યાદા રેકોર્ડ](/features/usage#the-limit-record) પણ કાઢી નખાય છે, કારણ કે એ મર્યાદાઓ બીજા Claude એકાઉન્ટની હતી. બીજું કોઈ ccam એકાઉન્ટ એ જ Claude એકાઉન્ટમાં લૉગિન હોય, તો ccam ચેતવે છે કે બંનેની વપરાશ મર્યાદા એક જ છે.

`ccam login --expired` એક પછી એક એવાં બધાં એકાઉન્ટમાં લૉગિન કરે છે, જે ક્યારેય લૉગિન ન થયાં હોય કે જેમના લૉગિનની મુદત પૂરી થઈ ગઈ હોય: refresh token ની મુદત પૂરી થઈ હોય, કે સર્વરે ના પાડ્યા પછી Claude Code એ લૉગિન સાફ કરી નાખ્યું હોય. પહેલું બ્રાઉઝર ખૂલે તે પહેલાં તે તપાસી લે છે કે `config.toml` સેવ થઈ શકે છે કે નહીં. `ccam login` નો એકમાત્ર ઓપ્શન `--expired` છે.

```sh
ccam logout side
```

`ccam logout side` એકાઉન્ટમાં `claude auth logout` ચલાવે છે અને સેવ કરેલો ઇમેઇલ સાફ કરે છે. ccam એ નોંધેલી લૉગિનની વિગતો રહે છે, એટલે આગલું લૉગિન તેની સાથે સરખાવાય છે. Claude Code લૉગિન રદ કરે છે અને એકાઉન્ટ માટે સાચવેલું બધું કાઢી નાખે છે, MCP સર્વરનાં સાઇન-ઇન પણ. તેથી આ સંજોગોમાં ccam પહેલાં ચેતવે છે અને પૂછે છે:

- લૉગિનમાં MCP સાઇન-ઇન હોય;
- એકાઉન્ટ ચાલતું હોય (તેનાં સેશન પણ સાઇન આઉટ થઈ જાય છે);
- બીજા એકાઉન્ટના ફોલ્ડરમાં એ જ લૉગિન હોય (કૉપિ કરેલું ફોલ્ડર); લૉગઆઉટ એને પણ રદ કરી દે છે.

ઉદાહરણ તરીકે:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` કે `--yes` આપો, તો પૂછ્યા વગર લૉગઆઉટ થાય છે. બીજા Claude એકાઉન્ટ તરીકે લૉગિન કરવા માટે એકલું `ccam login <name>` પૂરતું છે, અને તે MCP સાઇન-ઇન સાચવી રાખે છે.

### એકાઉન્ટનું નામ બદલવું અને દૂર કરવું

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` ચલાવો, તો `side` એકાઉન્ટનું નામ `personal` થઈ જાય છે. ફોલ્ડર, સેશન નોંધો અને એકાઉન્ટના નામે ccam રાખે છે તે સ્થિતિ, બધું નવા નામ હેઠળ ખસે છે. એકાઉન્ટ ડિફૉલ્ટ હોય તો ડિફૉલ્ટ જ રહે છે, અને તેનો શૉર્ટકટ કમાન્ડ પોતાનું નામ રાખીને ચાલતો રહે છે. આ કમાન્ડ કોઈ ઓપ્શન લેતો નથી.

`ccam remove personal` પહેલાં પૂછે છે. પછી ફોલ્ડર ccam એ બનાવ્યું હોય તો એકાઉન્ટને લૉગઆઉટ કરે છે, ફોલ્ડરને `~/.local/share/ccam/trash/` વાળા trash ફોલ્ડરમાં ખસેડે છે અને એકાઉન્ટનો શૉર્ટકટ કાઢી નાખે છે. `-y` કે `--yes` આપો, તો પૂછ્યા વગર દૂર કરે છે. `ccam import` વડે રજિસ્ટર કરેલું એકાઉન્ટ પોતાનું ફોલ્ડર અને લૉગિન જાળવી રાખે છે ([સલામતી અને ખાસ કિસ્સા](#safety-and-edge-cases)).

Claude Code એ એકાઉન્ટ તરીકે ચાલતું હોય ત્યારે બંને કમાન્ડ ના પાડે છે. શું ખસે છે, કયા ક્રમમાં ખસે છે અને ફોલ્ડર ક્યારે જૂનું નામ રાખે છે, તે [નામ બદલવું અને દૂર કરવું](#rename-and-remove) માં વિગતે છે.

### શેલ completion

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` zsh માટેની completion સ્ક્રિપ્ટ છાપે છે, જે એકાઉન્ટનાં નામ પણ પૂરાં કરે છે. ઉપરના ઉદાહરણમાં સ્ક્રિપ્ટ zsh ના `fpath` ના પહેલા ફોલ્ડરમાં સેવ થાય છે. `bash`, `fish` અને `powershell` પણ આ જ રીતે ચાલે છે; બીજા કોઈ શેલ માટે કમાન્ડ `only bash, zsh, fish and powershell are supported` સાથે નિષ્ફળ જાય છે.

## કેવી રીતે કામ કરે છે

એકાઉન્ટ ઉમેરતી વખતે ccam આ ક્રમમાં કામ કરે છે: ફોલ્ડર બનાવે છે, ગ્રુપમાં જોડે છે, કૉન્ફિગ સેવ કરે છે, સાઇન ઇન કરાવે છે અને શૉર્ટકટ બનાવે છે. `ccam add work --shortcut ccwork` ચલાવો ત્યારે ccam આ પગલાં લે છે:

<!-- motion:accounts-add -->

1. કંઈ પણ બનાવતાં પહેલાં ccam નામ અને શૉર્ટકટ તપાસે છે.
2. ccam `~/.local/share/ccam/profiles/work/` ને mode `0700` સાથે બનાવે છે અને એકાઉન્ટને સૌથી નાનો ખાલી સ્લૉટ નંબર આપે છે, એટલે દૂર કરેલા એકાઉન્ટનો નંબર ફરી વપરાય છે. પહેલું એકાઉન્ટ ડિફૉલ્ટ બને છે.
3. એકાઉન્ટ તેનાં ગ્રુપમાં જોડાય છે (`--group` કે `--no-group` બીજું કંઈ ન કહે તો `default`; પહેલું એકાઉન્ટ `default` બનાવે છે), અને ccam નવા, ખાલી ફોલ્ડરને એ ગ્રુપ સાથે લિંક કરે છે (ઉદાહરણ તરીકે `settings.json` ને `groups/default/settings.json` સાથે). આ પગલું નિષ્ફળ જાય, તો નવું ફોલ્ડર કાઢી નખાય છે, કારણ કે બાકી રહી ગયેલું ફોલ્ડર દરેક નવા પ્રયાસને `folder already exists` સાથે અટકાવી દે.
4. એકાઉન્ટ `~/.config/ccam/config.toml` માં સેવ થાય છે: પહેલાં કામચલાઉ ફાઇલ, પછી `fsync` અને `rename`. તેથી crash થાય તો પણ કૉન્ફિગ અડધું લખાયેલું રહેતું નથી.
5. ccam `CLAUDE_CONFIG_DIR` ને એકાઉન્ટ ફોલ્ડર પર સેટ કરીને `claude auth login` શરૂ કરે છે, અને એકાઉન્ટના છેલ્લા ઇમેઇલ સાથે `--email` આપે છે, જેથી લૉગિન પેજમાં ઇમેઇલ ભરાયેલો મળે. લૉગિન નિષ્ફળ જાય તો પણ એકાઉન્ટ રહે છે; ccam ભૂલ છાપે છે અને પછીથી `ccam login work` ચલાવવાનું કહે છે.
6. ccam `profiles/work/.claude.json` માંથી `oauthAccount` વાંચે છે: ઇમેઇલ, એકાઉન્ટ અને સંસ્થાનાં ID, સંસ્થાનું નામ અને પ્લાન (`claude_max`, `claude_team` …). એ ફાઇલ કેટલાક મેગાબાઇટની હોઈ શકે, એટલે ccam આખી ફાઇલ parse કરવાને બદલે ફક્ત એ એક key શોધે છે. આ વિગતો ccam `config.toml` માં `[profile.login]` હેઠળ રાખે છે.
7. ccam `~/.local/bin/ccwork` ને ccam બાઇનરી સાથે લિંક કરે છે; બાઇનરી શરૂ થાય ત્યારે `argv[0]` ને `config.toml` માં શોધે છે. ccam આ લિંક `~/.local/state/ccam/shortcuts.json` માં નોંધે છે. લિંક ન બની શકે તો પણ એકાઉન્ટ ઉમેરાય છે; ccam કારણ જણાવે છે (`Could not create shortcuts: …`) અને સારાંશમાં `shortcut: ccwork (not created; see above)` દેખાય છે.

લૉગિનમાં મિનિટો લાગી શકે છે, અને એ દરમિયાન બીજી ccam process કૉન્ફિગ સેવ કરી શકે છે. તેથી રાહ જોતો કમાન્ડ `config.toml` ફરી લોડ કરે છે, પોતાનો એક ફેરફાર (અહીં ઇમેઇલ) લાગુ કરે છે અને પછી સેવ કરે છે. આ જ કારણે `ccam remove` પ્રશ્ન પૂછ્યા પછી કૉન્ફિગ ફરી લોડ કરે છે.

### નામ બદલવું અને દૂર કરવું

`ccam rename` અને `ccam remove` એકાઉન્ટના ફોલ્ડર ઉપરાંત, ccam બીજી જગ્યાએ એકાઉન્ટના નામે જે રાખે છે તેના પર પણ કામ કરે છે:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- વપરાશની કૅશ ફાઇલો `~/.local/state/ccam/usage/<name>.json` અને `<name>.statusline.json`;
- મર્યાદા રેકોર્ડ `<name>.limit.json`;
- `~/.local/state/ccam/handoff/<name>/` માંની સેશન નોંધો.

`ccam remove work` તેમને આ ક્રમમાં સંભાળે છે:

<!-- motion:accounts-remove -->

1. એકાઉન્ટ ચાલતું હોય તો `ccam remove` શરૂઆતમાં જ ના પાડે છે. પછી પૂછે છે, અને તમે જવાબ આપો પછી ફરી તપાસે છે (પ્રશ્ન ખુલ્લો હતો ત્યારે શરૂ થયેલું સેશન આનાથી પકડાય છે).
2. કંઈ પણ બદલતાં પહેલાં તે તપાસે છે કે `config.toml` સેવ થઈ શકે છે.
3. એકાઉન્ટ એક્સટેન્શન્સ શેર કરતું હોય, તો ccam ગ્રુપની `installed_plugins.json` અને `known_marketplaces.json` ફરી લખે છે, કારણ કે Claude Code plugin ના absolute પાથ સાચવે છે, અને એ પાથ આ એકાઉન્ટના ફોલ્ડરમાંથી પસાર થતા હોઈ શકે.
4. પછી ccam સંભાળે છે તે એકાઉન્ટ (જેનું ફોલ્ડર ccam એ બનાવ્યું હોય; `ccam import` વડે રજિસ્ટર કરેલું નહીં) લૉગઆઉટ થાય છે: તેના ફોલ્ડરમાં `claude auth logout` ચાલે છે, જેથી trash માં કોઈ ચાલુ લૉગિન પડી ન રહે. macOS પર લૉગિન ફોલ્ડરના નામવાળી Keychain આઇટમમાં રહે છે; લૉગઆઉટ ન થાય, તો પછીથી એ જ નામે બનતા એકાઉન્ટને તે વારસામાં મળી જાય. API key એકાઉન્ટ માટે આ પગલું છોડી દેવાય છે; બીજા એકાઉન્ટના ફોલ્ડરમાં એ જ લૉગિન હોય ત્યારે પણ, કારણ કે લૉગઆઉટ તેને પણ રદ કરી દે. લૉગઆઉટ નિષ્ફળ જાય તો ccam એ જણાવે છે, અને દૂર કરવાનું કામ આગળ ચાલે છે.
5. ccam ફોલ્ડરને `~/.local/share/ccam/trash/<name>-<time>/` માં ખસેડે છે, એકાઉન્ટ `config.toml` માંથી નીકળી જાય છે, ઉપરના પાથ કાઢી નખાય છે જેથી પછીથી એ જ નામનું એકાઉન્ટ તેમને વારસામાં ન મેળવે, અને શૉર્ટકટની લિંક દૂર થાય છે: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

છેવટે `config.toml` સેવ ન થઈ શકે, તો ફોલ્ડર trash માંથી પાછું આવે છે. દૂર કરેલું એકાઉન્ટ પાછું લાવવું હોય, તો ફોલ્ડરને trash માંથી પાછું ખસેડો અને ફરી લૉગિન કરો.

`ccam rename` ફોલ્ડરનું નામ બદલે છે, અને તેના `plugins/` માંના plugin પાથ જૂના ફોલ્ડરથી નવા ફોલ્ડર પર ફરી લખે છે. ઉપરના પાથ પણ નવા નામ હેઠળ ખસે છે, અને એકાઉન્ટ ડિફૉલ્ટ હોય તો ડિફૉલ્ટ જ રહે છે. સેશન નોંધો પણ અપડેટ થાય છે, જેથી `ccam next --continue` તેમને હજી શોધી શકે. શૉર્ટકટ કમાન્ડનું નામ એ જ રહે છે. plugin પાથ ફરી લખી ન શકાય, કે `config.toml` સેવ ન થઈ શકે, તો ફોલ્ડરનું નામ પાછું જૂનું થઈ જાય છે.

macOS પર, અને Claude Code લૉગિન Credential Manager માં રાખતું હોય ત્યારે Windows પર, ફોલ્ડર પોતે જૂનું નામ જ રાખે છે. કારણ એ છે કે લૉગિન અને MCP સાઇન-ઇન ફોલ્ડરના પાથ હેઠળ સચવાય છે, અને ખસેડેલું ફોલ્ડર લૉગઆઉટ થઈ જાય. આવા કિસ્સામાં કૉન્ફિગ નવા નામની બાજુમાં ફોલ્ડરને `folder` તરીકે નોંધે છે, અને ccam જણાવે છે: `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## સલામતી અને ખાસ કિસ્સા

- એકાઉન્ટ ચાલતું હોય ત્યારે `ccam rename` અને `ccam remove` ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)`` કહીને ના પાડે છે, કારણ કે સેશન ફોલ્ડરમાં લખતું રહે છે. Claude Code ccam થી શરૂ થયું હોય, સાદા `claude` થી, IDE માંથી, કે બૅકગ્રાઉન્ડ સેશન અને તેમના daemon રૂપે, આ તપાસ તેને પકડી પાડે છે.
- બીજી ccam process એ લૉગિન રિન્યૂ કરતી કે બદલતી હોય ત્યારે `ccam rename`, `ccam remove` અને `ccam logout` ના પાડે છે: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- બીજી ccam process માં ગ્રુપનો ફેરફાર ચાલતો હોય ત્યારે `ccam rename` અને `ccam remove` `another ccam process is changing the groups right now; try again when it is done` કહીને ના પાડે છે. કોઈ ફેરફાર અધવચ્ચે અટકી ગયો હોય, તો સંદેશ ``the last group change stopped halfway; finish it with `ccam doctor --fix` first`` હોય છે.
- ઇમ્પોર્ટ કરેલા એકાઉન્ટ પર `ccam remove` ચલાવો, તો સાદા `claude` માટે ફોલ્ડર અને તેનું લૉગિન રહે છે. એકાઉન્ટ ગ્રુપમાં હોય, તો તે પહેલાં `ccam group leave` ની જેમ ગ્રુપ છોડે છે: દરેક શેર કરેલી આઇટમ ફોલ્ડરમાં ગ્રુપની આઇટમની નકલ બને છે, અને ગ્રુપના MCP સર્વર તેની `.claude.json` માં જાય છે. પછી તેનું રજિસ્ટ્રેશન રદ થાય છે: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. ccam એ બનાવેલા `.claude.json` ના બૅકઅપ `<folder>/.ccam-backup/mcp-<time>` માં ખસે છે; ખસેડી ન શકાય, તો તે `~/.local/state/ccam/mcp/<name>/backups` માં જ રહે છે અને સંદેશમાં એ લખેલું હોય છે. તમારું `~/.claude` trash માં જતું નથી.
- બે એકાઉન્ટનું ફોલ્ડર એક ન હોઈ શકે: `config.toml` માં એક જ ફોલ્ડર બે વાર હોય, તો તે લોડ થતી નથી.
- `profiles/` માં જે નામનું ફોલ્ડર પહેલેથી હોય, એ નામની `ccam add` ના પાડે છે અને `ccam import` વાપરવાનું કહે છે. macOS પર, ccam ના જૂના વર્ઝને નવા ફોલ્ડરના પાથ માટે છોડેલું લૉગિન કે MCP સાઇન-ઇન Keychain માં હજી હોય, તો પણ તે અટકે છે, અને તેમને દૂર કરતો `security delete-generic-password` કમાન્ડ બતાવે છે. `config.toml` સેવ ન થઈ શકે, તો નવું ફોલ્ડર ફરી કાઢી નખાય છે.
- `ccam import` પહેલેથી રજિસ્ટર થયેલા ફોલ્ડરની, ફોલ્ડર ન હોય તેવા પાથની અને વપરાયેલા નામની ના પાડે છે. ફોલ્ડર `~/.claude` ની નકલ હોય (એ જ લૉગિન), તો પણ ccam ચેતવે છે, ભલે `~/.claude` પોતે રજિસ્ટર ન હોય.
- એકાઉન્ટ ચાલતું હોય ત્યારે `ccam logout` પહેલાં પૂછે છે; `ccam login` આ તપાસતું નથી.
- સાઇન-ઇન પહોંચાડતું relay Claude Code સુધી ન પહોંચી શકે (જેમ કે લૉગિન પૂરું થઈ ગયા પછી), તો તે કારણ સાથે `ccam: could not pass the sign-in to Claude Code:` છાપે છે. HTTP ભૂલનો અર્થ સામાન્ય રીતે એ થાય કે કોડની મુદત પૂરી થઈ ગઈ છે; લૉગિન ફરીથી શરૂ કરો.

## સંબંધિત

- [શરૂઆતનું સેટઅપ](/docs/quick-start)
- [એકાઉન્ટ સ્વિચ કરવું](/features/launch)
- [શૉર્ટકટ કમાન્ડ](/features/shortcuts)
- [એકાઉન્ટ વચ્ચે શેરિંગ](/features/share)
- [API key એકાઉન્ટ](/features/api)
