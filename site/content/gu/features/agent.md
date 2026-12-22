---
title: "બીજાં એકાઉન્ટ પર subagents"
description: "ccam agent Claude Code ના task નો એક ભાગ તમારા બીજા એકાઉન્ટ તરીકે ચલાવીને Claude નો જવાબ આપે છે, જેથી લાંબું task ઘણાં એકાઉન્ટનો વપરાશ વાપરી શકે."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Claude Code ના પોતાના subagents તેમને શરૂ કરનાર સેશનના એકાઉન્ટ તરીકે ચાલે છે, તેથી તેઓ એ જ એકાઉન્ટનો વપરાશ ખર્ચે છે. `ccam agent "<task>"` એ જ ફોલ્ડરમાં `claude -p` વડે task ને તમારા બીજા કોઈ એકાઉન્ટ તરીકે ચલાવે છે, અને Claude નો છેલ્લો જવાબ છાપે છે. Claude Code ના સેશનમાંથી બોલાવો, તો તે બીજા એકાઉન્ટનો વપરાશ ખર્ચતા subagent ની જેમ કામ કરે છે. આમ સેશનના પોતાના એકાઉન્ટનો વપરાશ જ્યાં ખૂટી ગયો હોત, ત્યાંથી આગળ પણ લાંબું task ચાલી શકે છે. [herdr કે Herdr app](/guides/herdr) ની અંદર તે એને બદલે પોતાના pane કે ટર્મિનલમાં ચાલી શકે છે, જ્યાં તમે તેને કામ કરતો જુઓ છો અને તેના permission prompt ના જવાબ આપો છો ([herdr માં](#in-herdr)).

## ઉપયોગ

Claude Code તેને પોતાના Bash tool થી ચલાવે છે. [ccam plugin](/docs/install#claude-code-plugin) ઇન્સ્ટૉલ હોય, તો સાદા શબ્દોમાં કહો, જેમ કે "આ task ના ભાગો માટે મારાં બીજાં એકાઉન્ટ વાપરો", અથવા એ વાત તમારી CLAUDE.md માં લખી દો. plugin નું skill Claude Code ને કહે છે કે દરેક agent બૅકગ્રાઉન્ડમાં શરૂ કરવો, દરેક task એવી રીતે લખવું કે બીજા સંદર્ભ વગર સમજાય, અને ફાઇલો બદલતા agents ને પોતાનો અલગ ભાગ કે પોતાનું git worktree આપવું.

### agent ને task આપવું

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` આ ફોલ્ડરમાં `claude -p` વડે task બીજા એકાઉન્ટ તરીકે ચલાવે છે, અને તે પૂરું થાય ત્યાં સુધી રાહ જુએ છે. ઓપ્શન પછીના શબ્દો જોડાઈને એક task બને છે; એક પણ શબ્દ ન હોય, તો ccam બીજી લાઇનની જેમ task standard input માંથી વાંચે છે. Claude નો છેલ્લો જવાબ standard output પર જાય છે, અને `ccam:` થી શરૂ થતી લાઇનો standard error પર જાય છે. આ લાઇનોમાં એકાઉન્ટ અને સેશનનું નામ હોય છે:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` એને બદલે `{account, session_id, result, is_error, accounts}` છાપે છે. તેમાંની `accounts` યાદીમાં, task જે જે એકાઉન્ટ તરીકે ચાલ્યું તે બધાં એકાઉન્ટ હોય છે.

Exit code: claude નો પોતાનો code (agent પૂરો થાય ત્યારે `0`); બોલાવનાર સિવાય કોઈ એકાઉન્ટમાં જગ્યા ન હોય ત્યારે `75` (`EX_TEMPFAIL`; `--pane` સાથે, કોઈ પણ એકાઉન્ટમાં જગ્યા ન હોય ત્યારે); અને કોઈ agent બીજો agent શરૂ કરવાનો પ્રયત્ન કરે એવી બીજી ભૂલો માટે `1`.

**Team અને Enterprise સીટ.** `ccam agent` એકાઉન્ટ જાતે પસંદ કરે છે. એક જ Claude Team કે Enterprise સંસ્થાની અંદર તે task બીજી સીટ પર ચલાવે છે, અને એનાથી Anthropic ની શરતોનો ભંગ થઈ શકે છે. એના પર આધાર રાખતાં પહેલાં [વારંવાર પૂછાતા પ્રશ્નો](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) વાંચો અને તમારી સંસ્થા તથા Anthropic પાસેથી ખાતરી કરી લો.

### મૉડલ પસંદ કરવું

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` agent કયા મૉડલ પર ચાલશે તે નક્કી કરે છે, અને પછી એકાઉન્ટની પસંદગીમાં એ મૉડલની સાપ્તાહિક વિન્ડો પણ ગણાય છે. એ ન આપો, તો agent એકાઉન્ટનું ડિફૉલ્ટ મૉડલ વાપરે છે. task `-` થી શરૂ થતું હોય, તો તેને `--` પછી લખો, જેથી ccam તેને ઓપ્શન ન સમજી લે.

### આગળનું કામ સોંપવું

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` અગાઉના agent ની વાતચીત નવા task સાથે આગળ ચલાવે છે. id એટલે agent ની પહેલી અને છેલ્લી `ccam:` લાઇનમાં લખેલું સેશન. agent જે ફોલ્ડરમાં ચાલ્યો હતો એ જ ફોલ્ડરમાં ccam આ નવું task ચલાવે છે: જે એકાઉન્ટે તે ચલાવ્યો હતો તેમાં હજી જગ્યા હોય તો એ એકાઉન્ટ તરીકે, નહીં તો બીજા એકાઉન્ટ તરીકે ([કેવી રીતે કામ કરે છે](#how-it-works), પગલું 5).

### કયું એકાઉન્ટ ચલાવે તે બદલવું

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` [`ccam pick`](/features/pick) ની જેમ જ એકાઉન્ટ પસંદ કરે છે, અને એ જ ઓપ્શન સ્વીકારે છે:

- `--max-usage <1-100>`: આ વપરાશથી નીચેનાં એકાઉન્ટ પહેલાં આવે છે. એ ન આપો, તો `auto_max_usage` લાગુ પડે છે, અને એ પણ ન હોય તો 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: [પસંદગીનો નિયમ](/docs/account-selection#choosing-by-usage). એ ન આપો, તો `auto_strategy` લાગુ પડે છે, અને એ પણ ન હોય તો `headroom`.
- `--cross-org`: બીજી સંસ્થાનાં એકાઉન્ટ તરીકે પણ ચલાવે છે. એ ન આપો, તો `cross_org` નક્કી કરે છે, જે તમે સેટ ન કરો ત્યાં સુધી બંધ રહે છે.
- `--wait[=<duration>]`: કોઈ એકાઉન્ટમાં જગ્યા ન હોય, તો code 75 સાથે બહાર નીકળવાને બદલે પહેલું એકાઉન્ટ રીસેટ થાય તેની રાહ જુએ છે: વધુમાં વધુ 5 કલાક, કે બીજી લાઇનની જેમ `=` પછી તમે આપો તેટલો સમય.

### પસંદગી પહેલેથી જોવી

```sh
ccam --dry-run agent "…"
```

`--dry-run` સાથે ccam પોતે જે એકાઉન્ટ પસંદ કરત તે અને જે કમાન્ડ ચલાવત તે છાપે છે, પણ કમાન્ડ ચલાવતું નથી.

### આખો plan બીજાં એકાઉન્ટ પર ચલાવવો

ccam plugin નું skill `/ccam:agent-driven-development` implementation plan એવી રીતે ચલાવે છે જેમ superpowers નું subagent-driven development: દરેક task માટે એક implementer, દરેક task પછી એક review અને અંતે એક વ્યાપક review. પણ તે દરેકને `ccam agent` વડે શરૂ કરે છે, જેથી plan નો વપરાશ સેશનના પોતાના એકાઉન્ટને બદલે તમારાં બીજાં એકાઉન્ટ પર ફેલાય છે. review માં જે મળે તે સુધારવા તે એ જ agent ને `--resume` વડે આગળ ચલાવે છે, જેથી agent ની વાતચીત જળવાઈ રહે. કોઈ એકાઉન્ટમાં જગ્યા ન હોય (exit code 75), તો તે એ એક કામ સેશનના પોતાના subagent થી કરે છે. plugin [Claude Code plugin](/docs/install#claude-code-plugin) માં જણાવ્યા પ્રમાણે ઇન્સ્ટૉલ કરો, અથવા પહેલેથી હોય તો તેને [અપડેટ કરો](/docs/skills#3-update-or-remove).

### agents પર નજર રાખવી

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` છેલ્લા 24 કલાકના agents બતાવે છે, અને જે હજી ચાલતો હોય તે ગમે તેટલા સમય પહેલાં શરૂ થયો હોય તો પણ, નવામાં નવો પહેલાં: એકાઉન્ટ, સ્થિતિ, ક્યારે શરૂ થયો અને તેનું task, એટલે કે તમે આપેલા task ની પહેલી લાઇન, 80 અક્ષર સુધી કાપેલી.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

સ્થિતિઓ આ છે:

- `starting`: `--pane` થી શરૂ કરેલો agent pane માં પોતાનું Claude Code ખોલી રહ્યો છે અને હજી task હાથમાં લીધું નથી.
- `running`: agent કામ કરી રહ્યો છે. herdr ના pane કે Herdr app ના ટર્મિનલમાં ચાલતો agent સ્થિતિ પછી `pane <id>` બતાવે છે, જેમ ઉપરની પહેલી હરોળ.
- `waiting`: તેનું એકાઉન્ટ વપરાશ મર્યાદાએ પહોંચ્યું છે અને બીજા કોઈમાં જગ્યા નથી, તેથી તે કોઈ એકાઉન્ટ રીસેટ થાય તેની રાહ જુએ છે (`--wait`).
- `done`: તે પૂરો થયો.
- `failed`: તે ભૂલ સાથે પૂરો થયો, કે આગળ ચલાવવા માટે કોઈ એકાઉન્ટ બચ્યું નહીં.
- `moved`: તેનું એકાઉન્ટ વપરાશ મર્યાદાએ પહોંચ્યું અને વાતચીત બીજા એકાઉન્ટ તરીકે આગળ ચાલી. task કૉલમ `→ <account>` થી પૂરો થાય છે, અને આગળ ચાલતો રન પોતાની જુદી હરોળ છે, જેમ ઉપરની બીજી `work` હરોળ.
- `stopped`: રન અટકાવી દેવાયો, કે તેનું `ccam agent` kill થઈ ગયું.

`--session <id>` યાદીને એ Claude Code સેશને શરૂ કરેલા agents સુધી મર્યાદિત કરે છે, ગમે તેટલા સમય પહેલાં શરૂ થયા હોય તો પણ, અને તેને એક કરતાં વધુ વાર આપી શકાય છે; `$CLAUDE_CODE_SESSION_ID` એ કમાન્ડ ચલાવતા સેશનનો id છે. કોઈ ન હોય, તો તે `No agents for this session.` છાપે છે, અને `--session` વગર `No agents in the last 24 hours.` છાપે છે. `--json` objects ની યાદી છાપે છે (કોઈ ન હોય તો `[]`), જેમાં આ keys હોય છે: `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` અને `ended_at` (agent ચાલતો કે રાહ જોતો હોય, કે kill થયો હોય ત્યારે ખાલી). `follows` એ રનનો સેશન id છે જેને આ રન આગળ ચલાવે છે: વપરાશ મર્યાદાએ જે રનમાંથી તે આગળ ચાલ્યો, કે જેનું નામ `--resume` એ આપ્યું; પહેલા રન માટે તે ખાલી હોય છે. `pane` એ `--pane` થી શરૂ કરેલા agent નો herdr pane કે Herdr app નું ટર્મિનલ છે, અને બીજા બધા માટે ખાલી હોય છે:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Claude Code ની અંદર, `ccam-agents` plugin આ સેશન માટે આ યાદી વાતચીતની બાજુના pane માં, Claude Code ના પોતાના subagents સાથે એક tree તરીકે અને જે રન બીજાને આગળ ચલાવે છે તેને તેની નીચે મૂકીને, અને ચાલતા agents ની સંખ્યા સ્ટેટસ લાઇનમાં બતાવે છે; [Agents pane](/docs/install#agents-pane) જુઓ.

## herdr માં

[herdr](https://github.com/ogulcancelik/herdr) કોડિંગ agents માટેનું ટર્મિનલ મલ્ટિપ્લેક્સર છે, અને Herdr app તેમને ચલાવવા માટેની ડેસ્કટૉપ app છે ([ccam સાથે herdr અને Herdr app વાપરવું](/guides/herdr)). herdr ના pane કે Herdr app ના ટર્મિનલમાંના Claude Code સેશનમાંથી `--pane` agent ને તમારા pane ની બાજુમાં નવા pane માં (Herdr app માં તમારા સેશનની નીચે સહાયક ટર્મિનલમાં) interactive Claude Code તરીકે ચલાવે છે, જેથી તમે તેને કામ કરતો જોઈ શકો અને તેના permission prompt ના જવાબ આપી શકો:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

pane ફોકસ લીધા વગર ખૂલે છે, અને herdr ના સાઇડબારમાં તેનું નામ `claude · <account> · agent` હોય છે; એ માટે [ccam-herdr plugin](/guides/herdr) ની જરૂર નથી. એ જ સેશનના વધુ agents સૌથી નવા ખુલ્લા agent pane ની નીચે ગોઠવાય છે, એટલે તમારો પોતાનો pane એક જ વાર સાંકડો થાય છે. Herdr app માં સાઇડબાર agent ને તેના એકાઉન્ટના નામની સહાયક હરોળ તરીકે બતાવે છે, અને તેને જોવા તમે એ હરોળ પર ક્લિક કરો છો. standard error ની લાઇનો pane નું નામ જણાવે છે:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

બીજી લાઇન agent permission prompt પર અટકે ત્યારે આવે છે, અને ત્રીજી agent નો છેલ્લો જવાબ છે. Herdr app માં પહેલી બે લાઇનો pane ને બદલે ટર્મિનલનું નામ જણાવે છે.

- **એકાઉન્ટ.** ccam તેને [`ccam pick`](/features/pick) ની જેમ પસંદ કરે છે, ઉપરના જ ઓપ્શન સાથે, અને તેને બોલાવનાર સેશનનું એકાઉન્ટ પણ ઉમેદવાર છે. એ જ પસંદ થાય, ત્યારે standard error માં `(this session's account)` લખેલું હોય છે. એ જ Claude એકાઉન્ટમાં લૉગિન થયેલાં બીજાં ફોલ્ડર હજી પણ બાકાત રહે છે, અને `--cross-org` ન આપો ત્યાં સુધી બીજી સંસ્થાઓ પણ. `--pane` વગર `ccam agent` હજી પણ બોલાવનાર એકાઉન્ટ તરીકે ક્યારેય ચાલતું નથી. agent ને બોલાવનાર સેશનનો permission mode અને effort મળે છે, તેનાથી વધુ કંઈ નહીં, [નીચે](#how-it-works) જણાવ્યા પ્રમાણે.
- **Permission prompt.** તમે તેમના જવાબ pane માં જ આપો છો. agent તેના માટે અટકે, ત્યારે herdr નોટિફિકેશન `ccam: agent on <account> needs you` બતાવે છે, અને ccam `ccam: the agent in pane <pane> is waiting for you` છાપે છે. Herdr app નોટિફિકેશન બતાવવાને બદલે ટર્મિનલના ટૅબને તમારી જરૂર છે એમ ચિહ્નિત કરે છે. agent ને બોલાવનાર Claude Code તમારા વતી જવાબ આપતું નથી.
- **task વિશેના પ્રશ્નો.** agent AskUserQuestion tool વગર ચાલે છે, એટલે એવો પ્રશ્ન તે પોતાના જવાબમાં લખે છે, અને એ જવાબ પરિણામ તરીકે બોલાવનાર સેશન પાસે પાછો જાય છે. એ સેશન `--resume` વડે જવાબ આપે છે.
- **પૂરું થાય ત્યારે.** ccam agent નો turn પૂરો થાય તેની રાહ જુએ છે, પછી agent નું Claude Code બંધ કરે છે; agent ને અટકાવવા pane માં Esc દબાવવું એ અંત નથી, એટલે ccam તેના આગલા જવાબની રાહ જોતું રહે છે. pane ખુલ્લો રહે છે અને તેમાં ccam ની એક લાઇન દેખાય છે કે agent કેવી રીતે પૂરો થયો, પછી agent નો છેલ્લો જવાબ. output `--pane` વગર જેવો જ હોય છે, અને `--json` pane ઉમેરે છે: `{account, session_id, result, is_error, accounts, pane}`. Herdr app માં agent એ જવાબ આપી દીધો હોય, કે વપરાશ મર્યાદાએ આગળ ચાલ્યો હોય, ત્યારે ccam ટર્મિનલ કાઢી નાખે છે, અને નિષ્ફળ કે અટકાવેલા રન પછી તેને રહેવા દે છે, જેથી તમે કારણ ટર્મિનલમાં વાંચી શકો.
- **આગળનું કામ.** `ccam agent --pane --resume <id> "<follow-up>"` વાતચીતને એ જ pane માં ફરી ખોલે છે જો તે હજી ખુલ્લો હોય અને તેનો શેલ prompt પર હોય. તમે pane બંધ કર્યો હોય કે તેમાં બીજો પ્રોગ્રામ શરૂ કર્યો હોય, તો ccam તેને બદલે નવો pane ખોલે છે. agent પૂરો થાય ત્યારે ccam herdr નો કોઈ pane બંધ કરતું નથી. કામ પૂરું થયે `herdr pane close <pane>` થી pane બંધ કરો; ccam ફક્ત પોતે ખોલેલા pane જ સંભાળે છે. Herdr app આગળના કામ માટે હંમેશાં નવું ટર્મિનલ ખોલે છે.
- **વપરાશ મર્યાદાએ,** `--pane` વગરની જેમ જ વાતચીત બીજા એકાઉન્ટ તરીકે આગળ ચાલે છે: pane નો શેલ ફરી prompt પર આવી જાય તો એ જ pane માં, નહીં તો નવા pane માં (Herdr app માં હંમેશાં નવા ટર્મિનલમાં). `--wait` વડે કોઈ એકાઉન્ટ રીસેટ થાય તેની રાહ જોયા પછી વાતચીત હંમેશાં નવા pane માં આગળ ચાલે છે, કારણ કે એ દરમિયાન તમે જૂનો pane વાપર્યો હોય એવું બની શકે.
- **જ્યારે pane ccam શરૂ ન કરી શકે (herdr).** ccam pane ના શેલમાં ટૂંકો `ccam` કમાન્ડ ટાઇપ કરીને agent શરૂ કરે છે, એટલે એ શેલના `PATH` માં `ccam` હોવું જોઈએ. pane તેને શરૂ ન કરે, તો ccam આ રન માટે પોતે ખોલેલો pane બંધ કરે છે (`--resume` એ ફરી વાપરેલો pane ખુલ્લો રહે છે), કારણ standard error પર જણાવે છે અને તેને બદલે task બૅકગ્રાઉન્ડમાં ચલાવે છે. pane માં ccam શરૂ થયું હોય પણ herdr agent ના Claude Code ને ઓળખે નહીં, તો ccam તેને અટકાવે છે, pane બંધ કરે છે અને code `1` સાથે બહાર નીકળે છે. pane માં ચાલતું ccam Claude Code ચાલે તે પહેલાં જ નિષ્ફળ ગયું હોય, જેમ કે `claude` ન મળ્યું હોય, તો pane એ ભૂલ સાથે ખુલ્લો રહે છે અને ccam `1` સાથે બહાર નીકળે છે. Herdr app ccam ને તેના પૂરા પાથ થી શરૂ કરે છે, શેલ વગર, એટલે ત્યાં ccam કોઈ PATH માં હોવું જરૂરી નથી. તેની નિષ્ફળતાઓ એ જ રીતે પૂરી થાય છે: જે ટર્મિનલે ccam શરૂ ન કર્યું તે કાઢી નાખવામાં આવે છે અને task બૅકગ્રાઉન્ડમાં ચાલે છે, અને જ્યાં ccam કે Claude Code નિષ્ફળ ગયું હોય તે ટર્મિનલ તમને વાંચવા માટે રહે છે.
- **herdr ની બહાર અને Windows પર.** herdr ના pane અને Herdr app ના ટર્મિનલની બહાર `--pane` code `2` સાથે બહાર નીકળે છે. Windows પર તે agent ને બૅકગ્રાઉન્ડમાં ચલાવે છે અને standard error પર એમ જણાવે છે, કારણ કે ત્યાં Claude Code ને kill કરીને જ પૂરું કરી શકાય છે.

[ccam plugin](/docs/install#claude-code-plugin) ઇન્સ્ટૉલ હોય, તો તેનું skill અને `/ccam:agent-driven-development` Claude Code herdr કે Herdr app ની અંદર ચાલતું હોય ત્યારે જે agents શરૂ કરે તેમાં `--pane` ઉમેરે છે, અને પોતે ખોલેલા herdr pane કામ પૂરું થયે બંધ કરે છે (Herdr app નું ટર્મિનલ ccam પોતે કાઢી નાખે છે). plugin પહેલેથી હોય, તો તેને [અપડેટ કરો](/docs/skills#3-update-or-remove).

## કેવી રીતે કામ કરે છે

1. **બોલાવનાર એકાઉન્ટ બાકાત રહે છે.** `ccam agent` જે એકાઉન્ટમાંથી બોલાવાય છે (ccam એ શરૂ કરેલા સેશનનું એકાઉન્ટ, નહીં તો `CLAUDE_CONFIG_DIR` જે ફોલ્ડર જણાવે તેનું એકાઉન્ટ, એ પણ ન હોય તો આ ફોલ્ડરમાં ccam જે એકાઉન્ટ શરૂ કરે તે), તે ક્યારેય agent ચલાવતું નથી, [`--pane`](#in-herdr) સાથે સિવાય. એ જ Claude એકાઉન્ટમાં લૉગિન થયેલું બીજું ફોલ્ડર પણ નહીં, કારણ કે બંનેની મર્યાદા એક જ છે. `--cross-org` ન આપો, તો agent બોલાવનારની [સંસ્થા](/docs/account-selection#staying-in-one-organization) માં જ રહે છે.
2. **તે `ccam pick` ની જેમ પસંદ કરે છે.** ccam વપરાશ [`ccam pick`](/features/pick) ની જેમ જ મેળવે છે, અને પૂરતાં એકાઉન્ટમાં જગ્યા હોય ત્યાં સુધી, એકબીજાથી 2 મિનિટની અંદર શરૂ થયેલા agents ને જુદાં જુદાં એકાઉન્ટ મળે છે.
3. **તે સેશનની પરવાનગીઓથી જ ચાલે છે, ક્યારેય વધુથી નહીં.** `claude -p` માં કોઈ tool ને મંજૂરી આપવા કોઈ હાજર હોતું નથી, તેથી agent ને તેને બોલાવનાર સેશનનો permission mode અને effort મળે છે. ટર્મિનલમાંથી ચલાવો, તો Claude Code નો ડિફૉલ્ટ mode અને તમારાં સેટિંગ્સના પરવાનગીના નિયમો લાગુ પડે છે. વધુ પરવાનગી આપે એવો કોઈ ઓપ્શન `ccam agent` માં નથી.
4. **વપરાશ મર્યાદા આવે, તો વાતચીત આગળ ખસે છે.** agent નું એકાઉન્ટ મર્યાદાએ પહોંચે ત્યારે ccam [plugin hook](/features/usage#the-limit-record) ની જેમ જ મર્યાદા નોંધે છે, અને એ જ વાતચીત સૌથી વધુ જગ્યાવાળા એકાઉન્ટ તરીકે આગળ ચલાવે છે: Claude Code વાતચીત ત્યાં કૉપિ કરે છે (`--resume <file> --fork-session`), અને પહેલો સંદેશ આ હોય છે: "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." દરેક એકાઉન્ટ એક જ વાર અજમાવાય છે.
5. **દરેક agent ની વાતચીત નોંધાય છે.** ccam તેને `~/.local/state/ccam/agent/<session id>.json` માં 30 દિવસ સુધી રાખે છે: એકાઉન્ટ, ફોલ્ડર, task નું title, તેને બોલાવનાર એકાઉન્ટ અને Claude Code સેશન, તેની સ્થિતિ, તે જે સેશનને આગળ ચલાવે છે (`follows`, જ્યારે તે બીજા રનમાંથી આગળ ચાલે), તે જે herdr pane કે Herdr app ના ટર્મિનલમાં ચાલે છે (`--pane`), અને તે ક્યારે શરૂ થયો અને પૂરો થયો. agent ચાલે ત્યાં સુધી તેનું `ccam agent` નોંધની બાજુમાં `<session id>.lock` નામની lock ફાઇલ પકડી રાખે છે; `--list` એના પરથી ઓળખે છે કે agent ચાલે છે કે kill થઈ ગયો છે, અને તે agent નો output વાંચતું નથી. `--resume <id>` વાતચીત તેના જ ફોલ્ડરમાં આગળ ચલાવે છે: જે એકાઉન્ટે તે ચલાવી હતી તેમાં હજી જગ્યા હોય તો એ એકાઉન્ટ તરીકે, નહીં તો બીજા તરીકે. [`ccam next --continue`](/features/next) agent ની વાતચીતો ગણતરીમાં લેતું નથી, તેથી તે તમારી પોતાની વાતચીત જ આગળ ચલાવતું રહે છે.

## સલામતી અને ખાસ કિસ્સા

- agent પોતાના agents શરૂ કરી શકતો નથી: ccam તેના પર `CCAM_AGENT=1` નું નિશાન મૂકે છે, અને ત્યાં `ccam agent` ચાલવાની ના પાડે છે.
- `ccam agent` ને અટકાવો (Ctrl+C થી, signal થી, કે Claude Code કમાન્ડ અટકાવે), તો agent પણ અટકી જાય છે. `--pane` સાથે એનાથી agent નું Claude Code પૂરું થાય છે અને તેનો pane કે ટર્મિનલ ખુલ્લો રહે છે.
- agent ને બોલાવનાર વાતચીત દેખાતી નથી; તેને ફક્ત પોતાનું task દેખાય છે.
- એકસાથે એ જ ફાઇલો બદલતા agents એકબીજાનું કામ ભૂંસી નાખે છે. દરેકને task નો પોતાનો અલગ ભાગ, કે પોતાનું git worktree આપો.
- બોલાવનાર સેશન બીજા એકાઉન્ટ પર ખસે ([`auto_switch`](/features/auto-switch)), તો તેણે શરૂ કરેલા agents પણ તેની સાથે અટકી જાય છે. તેમની વાતચીતો રહે છે: `--resume <id>` તેમને આગળ ચલાવે છે.
- `agent` એક કમાન્ડનું નામ છે, તેથી કોઈ નવા એકાઉન્ટનું નામ `agent` રાખી શકાતું નથી; એ નામનું જૂનું એકાઉન્ટ હોય, તો તે હજી પણ `ccam run agent` થી શરૂ થાય છે.

## સંબંધિત

- [ccam એકાઉન્ટ કેવી રીતે પસંદ કરે છે](/docs/account-selection)
- [સ્ક્રિપ્ટ માટે એકાઉન્ટ પસંદ કરવું](/features/pick)
- [મર્યાદાએ પહોંચ્યા પછી ચાલુ રાખવું](/features/next)
- [દરેક એકાઉન્ટનાં બૅકગ્રાઉન્ડ સેશન](/features/agents)
