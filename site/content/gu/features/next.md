---
title: "મર્યાદાએ પહોંચ્યા પછી ચાલુ રાખવું"
description: "એકાઉન્ટ વપરાશ મર્યાદાએ પહોંચે ત્યારે ccam next --continue વાતચીત બીજા એકાઉન્ટ પર લઈ જાય છે, /ccam:switch તેને આગળ સોંપે છે અને --fallback -p jobs ફરી ચલાવે છે."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

વપરાશ મર્યાદાને કારણે Claude Code અટકી જાય ત્યારે તમે રીસેટની રાહ જોઈ શકો છો, અથવા તમારા બીજા કોઈ એકાઉન્ટ તરીકે તરત કામ આગળ ચલાવી શકો છો. એ માટે ccam ચાર રસ્તા આપે છે:

- `ccam next --continue` આ ફોલ્ડરની છેલ્લી વાતચીત બીજા એકાઉન્ટ તરીકે ખોલે છે, પછી ભલે બંને એકાઉન્ટ ઇતિહાસ શેર કરતાં હોય કે નહીં ([નીચે જુઓ](#continue)). સાદું `ccam next` આગલા એકાઉન્ટ તરીકે નવું સેશન ખોલે છે.
- Claude Code ની અંદર, મર્યાદા આવતાં સેશન અટકી જાય ત્યારે [ccam plugin](#inside-claude-code) તમને જણાવે છે, અને `/ccam:switch` વાતચીત બીજા એકાઉન્ટને સોંપે છે.
- [આપમેળે સ્વિચિંગ](/features/auto-switch) ચાલુ હોય (Linux અને macOS), તો Claude Code મર્યાદાએ જે interactive સેશન અટકાવે, તેને ccam જાતે બીજા એકાઉન્ટ પર ખસેડે છે.
- `claude -p` ચલાવતી સ્ક્રિપ્ટ માટે `ccam --fallback` એ જ કમાન્ડ બીજા એકાઉન્ટ તરીકે ફરી ચલાવે છે ([નીચે જુઓ](#run-again-at-the-limit)).

## ઉપયોગ

### આગલા એકાઉન્ટ પર સ્વિચ કરવું

```sh
ccam next
```

`ccam next` આગલા એકાઉન્ટ તરીકે Claude Code નું નવું સેશન શરૂ કરે છે. આગલું એટલે નંબરના ક્રમમાં, કે `use_priority = true` હોય તો [પ્રાથમિકતા](/docs/account-selection#priority) ના ક્રમમાં, તમે છેલ્લે વાપરેલા એકાઉન્ટ પછી આવતું લૉગિન થયેલું એકાઉન્ટ. ccam આ સ્વિચ standard error પર `→ <from> → <to>` રૂપે છાપે છે, અને પછી `ccam <name>` ની જેમ જ નવા એકાઉન્ટ તરીકે Claude Code શરૂ કરે છે. `<from>` એટલે તમે છેલ્લે વાપરેલું એકાઉન્ટ; `--continue` સાથે, વાતચીત જે એકાઉન્ટની હોય તે.

**Team અને Enterprise સીટ.** આપમેળે થતી એકાઉન્ટ પસંદગી (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ડેશબોર્ડની `n` કી અને ચાલુ કર્યા પછી [`auto_switch`](/features/auto-switch)) એક જ Claude Team કે Enterprise સંસ્થાની સીટો વચ્ચે પણ સ્વિચ કરે છે, અને એનાથી Anthropic ની શરતોનો ભંગ થઈ શકે છે. એના પર આધાર રાખતાં પહેલાં [વારંવાર પૂછાતા પ્રશ્નો](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) વાંચો અને તમારી સંસ્થા તથા Anthropic પાસેથી ખાતરી કરી લો.

### સૌથી વધુ જગ્યાવાળું એકાઉન્ટ પસંદ કરવું

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` બધાં એકાઉન્ટનો વપરાશ `ccam usage` ની જેમ એકસાથે મેળવે છે, અને લૉગિન થયેલાં એકાઉન્ટમાંથી સૌથી વધુ જગ્યાવાળું પસંદ કરે છે. 100% પર પહોંચેલાં એકાઉન્ટ તે છોડી દે છે ([કેવી રીતે](/docs/account-selection#choosing-by-usage)). પછી `→` વાળી લાઇનમાં પસંદગીનું કારણ પણ લખેલું હોય છે. એકાઉન્ટને કયા ક્રમમાં મૂકવાં, તે બે ઓપ્શનથી બદલાય છે:

- `--max-usage <1-100>`: આ વપરાશથી નીચેનાં એકાઉન્ટ પહેલાં આવે છે, અને એક પણ એકાઉન્ટ તેનાથી નીચે ન હોય તો જ બાકીનાં આવે છે. આ ઓપ્શન ન આપો, તો `config.toml` નું `auto_max_usage` લાગુ પડે છે, અને એ પણ ન હોય તો 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` સૌથી ઓછા 5 કલાકના વપરાશથી 3 પૉઇન્ટની અંદરનાં એકાઉન્ટમાંથી સૌથી ઓછા સાપ્તાહિક વપરાશવાળું લે છે. `expiring` જેની 5 કલાકની વિન્ડો સૌથી પહેલાં રીસેટ થાય તે એકાઉન્ટ લે છે, `expiring-weekly` જેનું સપ્તાહ સૌથી પહેલાં રીસેટ થાય તે એકાઉન્ટ લે છે, અને `balance` જેમાં રોજના હિસાબે સૌથી વધુ સાપ્તાહિક ક્વોટા બાકી હોય તે ([વ્યૂહરચનાઓ](/docs/account-selection#choosing-by-usage)). આ ઓપ્શન ન આપો, તો `auto_strategy` લાગુ પડે છે, અને એ પણ ન હોય તો `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: બીજી સંસ્થાનાં એકાઉન્ટ પણ પસંદ થઈ શકે છે. આ ઓપ્શન વગર, અને `cross_org = true` ન હોય તો, ccam તમે જે એકાઉન્ટ છોડો છો તેની સંસ્થામાં જ રહે છે ([સંસ્થાઓ](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: કોઈ એકાઉન્ટમાં જગ્યા ન હોય, તો code 75 સાથે બહાર નીકળવાને બદલે ccam પહેલું એકાઉન્ટ રીસેટ થાય તેની રાહ જુએ છે. તે વધુમાં વધુ 5 કલાક રાહ જુએ છે, અથવા તમે આપો તેટલો સમય (`--wait=2h`). મૂલ્ય `=` પછી જ લખાય છે: `--wait 2h` આપો, તો ccam `--wait takes its value after '=': --wait=2h` સૂચના સાથે તેની ના પાડે છે ([વિગત](/docs/account-selection#when-no-account-has-room)).

આ ચારે ઓપ્શન ફક્ત `--auto` સાથે જ કામ કરે છે.

### વાતચીત ચાલુ રાખવી

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) નવું સેશન ખોલવાને બદલે આ ફોલ્ડરની છેલ્લી વાતચીત નવા એકાઉન્ટ પર ખોલે છે, પછી ભલે બંને એકાઉન્ટ ઇતિહાસ શેર કરતાં હોય કે નહીં. `--auto` સાથે વાતચીત સૌથી વધુ જગ્યાવાળા એકાઉન્ટ પર જાય છે. ccam વાતચીત કેવી રીતે શોધે છે અને નવા એકાઉન્ટ પર લઈ જાય છે, તે નીચે [`--continue`](#continue) માં સમજાવ્યું છે.

`--brief` ફક્ત `--continue` સાથે કામ કરે છે. આખી વાતચીત ફરી ખોલવાને બદલે નવું એકાઉન્ટ નવી વાતચીત શરૂ કરે છે, જેની શરૂઆત ccam એ છેલ્લી વાતચીતમાંથી લખેલા સારાંશથી થાય છે. આમ નવા એકાઉન્ટે આખી વાતચીત ફરી વાંચવી પડતી નથી ([`--brief`](#brief)).

### Claude Code ને ઓપ્શન આપવા

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` Claude Code ને `--dangerously-skip-permissions` સાથે શરૂ કરે છે, જાણે તમે તે ઓપ્શન `--` પછી આપ્યો હોય. `ccam <name>` નામ પછીનું બધું જેમનું તેમ આગળ આપી દે છે, પણ `ccam next` પોતાના આર્ગ્યુમેન્ટ જાતે વાંચે છે. તેથી `--model` જેવા Claude Code ના બીજા ઓપ્શન `--` પછી લખો; ccam તેમને બદલ્યા વગર `claude` ને આપે છે. `--continue` સાથે `--resume` ના આર્ગ્યુમેન્ટ તેમની પહેલાં આવે છે. `--` વગર ccam `ccam: unknown flag: --model` સાથે અટકી જાય છે.

### પસંદગી પહેલેથી જોવી

```sh
ccam --dry-run next --auto
```

`--dry-run` સાથે ccam `→ <from> → <to>` અને પોતે જે કમાન્ડ લાઇન ચલાવત તે છાપે છે. તે Claude Code શરૂ કરતું નથી અને લૉન્ચ નોંધતું નથી, તેથી વારો આગળ ખસતો નથી. સાથે `--continue` પણ આપો, તો ccam કઈ વાતચીત ચાલુ રાખત, તે પણ જણાવે છે:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## કેવી રીતે કામ કરે છે

ccam થી કોઈ પણ એકાઉન્ટ શરૂ કરો ત્યારે ccam એનો સમય `~/.local/state/ccam/last-used/<name>` માં લખી રાખે છે. તમે છેલ્લે કયું એકાઉન્ટ વાપર્યું હતું, તે જાણવા `ccam next` આ ફાઇલો વાંચે છે.

1. ccam પહેલાં એવાં એકાઉન્ટની યાદી બનાવે છે જેમનું લૉગિન કામ કરતું હોય: `.credentials.json` માં (macOS પર Keychain માં) Claude લૉગિન હોય, તેની મુદત પૂરેપૂરી વીતી ન ગઈ હોય, અને Claude Code એ તેને સાફ ન કર્યું હોય. API key વાપરતાં એકાઉન્ટને પ્લાનની કોઈ મર્યાદા હોતી નથી, તેથી તે ક્યારેય પસંદ થતાં નથી.
2. `--auto` વગર ccam વારાફરતી એકાઉન્ટ લે છે: તમે છેલ્લે વાપરેલા એકાઉન્ટ પછીથી શોધ શરૂ કરે છે, અને નંબરના ક્રમમાં આવતું આગલું લૉગિન થયેલું એકાઉન્ટ લે છે; `use_priority = true` હોય તો પ્રાથમિકતાના ક્રમમાં, પછી નંબર પ્રમાણે. `--continue` સાથે શોધ વાતચીત જે એકાઉન્ટમાં છે ત્યાંથી શરૂ થાય છે, અને `cross_org = true` ન હોય તો એ એકાઉન્ટની સંસ્થામાં જ રહે છે.
3. `--auto` સાથે ccam `ccam usage` ની જેમ બધાં એકાઉન્ટનો વપરાશ એકસાથે મેળવે છે, અને સૌથી વધુ જગ્યાવાળું એકાઉન્ટ લે છે; `use_priority = true` હોય તો, જગ્યાવાળાં એકાઉન્ટમાંથી ફક્ત સૌથી નાના પ્રાથમિકતા નંબરવાળાં એકાઉન્ટ ગણાય છે. 100% પર પહોંચેલાં એકાઉન્ટ, બીજી સંસ્થાનાં એકાઉન્ટ (`--cross-org` ન આપ્યું હોય તો) અને એ જ Claude એકાઉન્ટમાં લૉગિન થયેલાં ફોલ્ડર ગણતરીમાં આવતાં નથી.
4. પછી ccam પસંદ થયેલું એકાઉન્ટ બરાબર `ccam <name>` ની જેમ શરૂ કરે છે: એકાઉન્ટની લિંક તપાસે છે, MCP શેરિંગ લાગુ કરે છે, સેશન નોંધે છે અને પોતાની જગ્યા Claude Code ને આપી દે છે ([એકાઉન્ટ સ્વિચ કરવું](/features/launch)).

આ બંને નિયમો [ccam એકાઉન્ટ કેવી રીતે પસંદ કરે છે](/docs/account-selection) માં પગલું દર પગલું સમજાવ્યા છે. તેમને બદલતાં સેટિંગ્સ (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) પણ ત્યાં છે, અને કોઈ એકાઉન્ટમાં જગ્યા ન હોય ત્યારે શું થાય તે પણ: ccam code 75 સાથે બહાર નીકળે છે, અથવા `--wait` આપ્યું હોય તો પહેલા રીસેટની રાહ જુએ છે.

### --continue

1. ccam દરેક એકાઉન્ટમાં આ ફોલ્ડરની છેલ્લી વાતચીત શોધે છે: `projects/<folder>/` માંની `<session>.jsonl` ફાઇલોમાંથી, જેમાં સૌથી નવો prompt કે જવાબ હોય તે. ફોલ્ડરનું નામ Claude Code ની રીતે જ બને છે: કામના ફોલ્ડરના પાથમાં લિંક ઉકેલીને અને અક્ષર કે અંક સિવાયનું દરેક ચિહ્ન `-` માં ફેરવીને. જેમાં prompt કે જવાબ જ ન હોય તેવાં સેશન છોડી દેવાય છે, જેમ કે ફક્ત `/mcp`, `/usage` કે `/status` ચલાવેલું સેશન, કે ખાલી ફાઇલ. કોઈ સેશને નોંધ છોડી હોય (વપરાશ મર્યાદાએ કે `/ccam:switch` થી; નીચે જુઓ), અને કોઈ પણ વાતચીતમાં એ નોંધના 2 મિનિટથી વધુ સમય પછીનો prompt કે જવાબ ન હોય, તો એને બદલે બરાબર એ જ સેશન વપરાય છે. `/exit` વખતે Claude Code જે હરોળો લખે છે, તે અહીં ગણાતી નથી.
2. વાતચીત જે એકાઉન્ટની હોય, તેમાંથી જ તમે સ્વિચ કરો છો. નવું એકાઉન્ટ ઉપર સમજાવ્યું તેમ પસંદ થાય છે; `cross_org = true` ન હોય (કે `--auto` સાથે `--cross-org` આપ્યું ન હોય) તો એ જ સંસ્થામાંથી. એ ઇતિહાસ ઘણાં એકાઉન્ટ શેર કરતાં હોય, તો જે એકાઉન્ટની `.claude.json` પ્રમાણે એ વાતચીત તેણે છેલ્લે ચલાવી હતી (`lastSessionId`), વાતચીત તે એકાઉન્ટની ગણાય છે; એવું કોઈ ન હોય તો છેલ્લે વાપરેલા એકાઉન્ટની.
3. નવું એકાઉન્ટ એ ઇતિહાસ શેર કરતું હોય (એ જ ગ્રુપ ફોલ્ડર), તો ccam `claude --resume <session id>` શરૂ કરે છે, એટલે કે બરાબર એ જ વાતચીત. (`--continue` તો ફોલ્ડરમાં જે સૌથી નવી હોય તે વાતચીત ખોલત.)
4. નહીં તો ccam `claude --resume <the conversation's file> --fork-session` શરૂ કરે છે: Claude Code આખી વાતચીત નવા session ID સાથે નવા એકાઉન્ટના પોતાના ઇતિહાસમાં કૉપિ કરે છે, અને મૂળ વાતચીત જેમની તેમ રહે છે. ત્યાર પછી નવા એકાઉન્ટનું `--continue` પણ તેને શોધી લે છે.
5. `--` પછી તમે `--agent` ન આપો, તો વાતચીત જે agent તરીકે ચાલે છે તે agent પણ ccam આગળ આપે છે. એ agent આ રીતે નક્કી થાય છે: ફોલ્ડરની `.claude/settings.local.json` કે `.claude/settings.json` માંનું, કે એકાઉન્ટની `settings.json` માંનું `agent` સેટિંગ; એ ન હોય તો વાતચીતની છેલ્લી `agent-setting` હરોળમાં જેનું નામ હોય તે agent. વાતચીત કૉપિ કરતી વખતે (પગલું 4) Claude Code agent પાછો લાવતું નથી, તેથી ccam એ agent ન આપે તો વાતચીત ડિફૉલ્ટ agent તરીકે બધાં tools સાથે આગળ ચાલત. નવું એકાઉન્ટ જૂના એકાઉન્ટના agents, plugins અને સેટિંગ્સ શેર ન કરતું હોય (ગ્રુપ દ્વારા એ જ `agents` અને `plugins` ફોલ્ડર અને એ જ `settings.json`), તો ccam સ્વિચ વિશેની લાઇન પછી એક લાઇન ઉમેરે છે: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam વાતચીત કેટલી મોટી છે તે પણ જણાવે છે, કારણ કે નવું એકાઉન્ટ પહેલો જવાબ આપતી વખતે આખી વાતચીત ફરી વાંચે છે. prompt cache સંસ્થાઓ વચ્ચે ક્યારેય શેર થતું નથી, અને દરેક અંગત પ્લાન પોતે અલગ સંસ્થા ગણાય છે. તેથી બંને એકાઉન્ટ જુદી જુદી સંસ્થાનાં હોય, તો ccam `prompt caches are not shared between organizations, so the first reply reads it all again` ઉમેરે છે. જૂનું એકાઉન્ટ જે MCP સર્વરમાં સાઇન ઇન હોય પણ નવું ન હોય, તેમનાં નામ ccam આપે છે: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. ગ્રુપમાં `history` શેર કરો, તો કૉપિની જરૂર જ પડતી નથી અને વાતચીત એક જ રહે છે. વળી `/rewind` જે checkpoints (`file-history/`) માંથી કોડ પાછો લાવે છે, તે પણ શેર થાય છે.

### --brief

`--continue` આખી વાતચીત ફરી ખોલે છે, અને નવું એકાઉન્ટ પહેલો જવાબ આપતી વખતે તે આખી ફરી વાંચે છે. `ccam next --continue --brief` એને બદલે નવી વાતચીત શરૂ કરે છે. તેની શરૂઆત જૂની વાતચીતના સારાંશથી થાય છે; આ સારાંશ ccam કોઈ મૉડલને પૂછ્યા વગર જાતે લખે છે:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

સારાંશમાં આ જ ક્રમમાં આટલું હોય છે, અને તે પણ ફક્ત જ્યાં કંઈ કહેવા જેવું હોય ત્યાં:

1. વાતચીતનું શીર્ષક;
2. તેના transcript નો પાથ, જેથી કોઈ વિગત જોઈએ ત્યારે Claude તેમાં શોધી શકે;
3. તમારી પહેલી વિનંતી (વિનંતીઓ ચારથી વધુ હોય તો);
4. Claude Code એ છેલ્લે વાતચીત compact કરી ત્યારે લખેલો સારાંશ;
5. તમારી છેલ્લી ચાર વિનંતીઓ, જેમાં `!` કમાન્ડ અને slash કમાન્ડ તમે ટાઇપ કર્યા હતા તેમ જ રહે છે;
6. Claude નો છેલ્લો જવાબ;
7. todo યાદી;
8. Claude એ છેલ્લે બદલેલી 10 ફાઇલો;
9. ફોલ્ડરનું `git status --short --branch`, 800 અક્ષરો સુધી.

todo યાદીમાં વધુમાં વધુ 10 આઇટમ રહે છે. વધારાની આઇટમમાંથી પહેલાં પૂરી થયેલી નીકળી જાય છે, પછી યાદીમાં સૌથી છેલ્લે આવતાં પગલાં, જેથી હાલનું પગલું અને તેના પછીનાં પગલાં બચી રહે. લાંબા ભાગ વચ્ચેથી કપાય છે, અને આખો સારાંશ 16,000 અક્ષરોથી ઓછો રહે છે.

ccam સારાંશને `~/.local/state/ccam/brief/<session>.md` તરીકે સેવ કરે છે, જે ફક્ત તમે વાંચી શકો છો. આગલું `--brief` 7 દિવસથી જૂના સારાંશ કાઢી નાખે છે. Claude Code એક prompt સાથે શરૂ થાય છે, અને prompt માં ઉલ્લેખેલી ફાઇલ જોડે છે: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` `--` પછી તમે prompt આપો, તો તે છેલ્લા વાક્યની જગ્યા લે છે (`Then: <your prompt>`), અને `--` પછીના તમારા બીજા ઓપ્શન તેની પાછળ આવે છે.

Claude Code `"` આવે ત્યાં ઉલ્લેખ પૂરો કરે છે અને `#` આવે ત્યાં તેને કાપી નાખે છે. તેથી સારાંશના પાથમાં આ બેમાંથી કોઈ ચિહ્ન હોય, તો ccam કામના ફોલ્ડરની સાપેક્ષે પાથ લખીને ઉલ્લેખ કરે છે. એ પાથમાં પણ આવું ચિહ્ન હોય, તો prompt માં ફક્ત ફાઇલનું નામ લખાય છે, અને Claude તેને પોતાના Read tool થી વાંચે છે. ફાઇલ કામના ફોલ્ડરની બહાર છે, તેથી Read tool પહેલાં પરવાનગી માગે છે (Manual mode માં ચાલતા `-p` run માં Claude Code વાંચવાની ના પાડે છે, અને Claude સારાંશ વગર આગળ વધે છે).

`ccam --dry-run next --continue --brief` સારાંશ છાપે છે અને કંઈ સેવ કરતું નથી. જૂની વાતચીત જેમની તેમ રહે છે, અને નવી વાતચીત ફક્ત એટલું જ જાણે છે જેટલું સારાંશમાં લખ્યું હોય. તેથી તમે અહીં સુધી કેવી રીતે પહોંચ્યા તેની દરેક વિગત કરતાં કામ વધુ મહત્ત્વનું હોય ત્યારે `--brief` વાપરો. `--continue` વગર ccam `--brief works with --continue` સાથે અટકે છે. વાતચીત વાંચી ન શકાય કે તેમાં સારાંશ લખવા જેવું કંઈ ન મળે, તો ccam અટકે છે અને જણાવે છે કે `--brief` વગરનું `ccam next --continue` વાતચીતને આખી ફરી ખોલે છે. [relay](#relay) અને [`auto_switch`](#auto-switch) હંમેશાં આખી વાતચીત ફરી ખોલે છે. Claude Code નો પોતાનો `--brief` ઓપ્શન પણ તેના બીજા ઓપ્શનની જેમ `--` પછી લખો.

## Claude Code ની અંદર

[ccam plugin](/docs/install#claude-code-plugin) બે hooks ઉમેરે છે (Claude Code 2.1.78 કે પછીનું વર્ઝન જોઈએ):

- કોઈ turn વપરાશ મર્યાદાએ અટકે ત્યારે પહેલો hook વાતચીતની નોંધ રાખે છે. જે ટર્મિનલ ડેસ્કટૉપ નોટિફિકેશન બતાવી શકે (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty), તેમાં તે આ નોટિફિકેશન પણ બતાવે છે: ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Claude Code જે સંદેશને વપરાશ મર્યાદા ગણે છે, તે દરેક સંદેશ hook ઓળખે છે: 5 કલાકની, સાપ્તાહિક, સાદી અને મૉડલની મર્યાદા (`You've hit your session limit`, `You've hit your limit`, અને મૉડલના ક્વોટા માટે `You've reached your …`), usage credits અને spend limits, અને સંસ્થાએ એકાઉન્ટ અટકાવ્યું હોય તે.

  Claude Code એ નકારેલી request વાતચીતમાં લખી હોય, તો hook ભરાયેલી વિન્ડોને તેના રીસેટ સુધી નોંધી પણ રાખે છે ([મર્યાદા રેકોર્ડ](/features/usage#the-limit-record)). સંસ્થાએ મૂકેલો અટકાવ આમાં આવતો નથી, કારણ કે સંસ્થાના admins તેને ગમે ત્યારે હટાવી શકે છે. સર્વરનું થોડી વારનું throttling કે API key ની rate limit વપરાશ મર્યાદા નથી, તેથી hook તેમને અડતો નથી; દેખરેખ વગર ચાલતાં સેશન (`-p` run અને બૅકગ્રાઉન્ડ સેશન) ને પણ નહીં. subagent કે workflow agent વપરાશ મર્યાદાએ અટકે, તો એ તેના સેશનનું જ અટકવું ગણાય છે, ભલે મુખ્ય વાતચીત ફક્ત તેની રાહ જોતી હોય. Claude Code એ નકારેલી request સેશનના `subagents` ફોલ્ડરમાં agent ની પોતાની ફાઇલમાં લખે છે, અને hook તેને ત્યાંથી વાંચે છે. ઘણા agents એકસાથે અટકે, તો પણ સેશનને એક જ નોંધ અને એક જ નોટિફિકેશન મળે છે.

  Claude Code 2.1.234 અને પછીનાં વર્ઝન સેશનમાં રાહ પણ જુએ છે, અને 5 કલાકના રીસેટ પછી જાતે આગળ વધે છે. નોટિફિકેશન તમને એને બદલે સ્વિચ કરવાનો વિકલ્પ આપે છે, અને [`auto_switch`](/features/auto-switch) ચાલુ હોય (Linux અને macOS), તો બીજા એકાઉન્ટમાં જગ્યા હોય ત્યારે ccam તમારા વતી સ્વિચ કરી દે છે. કામ સંભાળી શકે તેવું બીજું કોઈ એકાઉન્ટ ન હોય, એટલે કે એ જ Team કે Enterprise સંસ્થાનું બીજું એકાઉન્ટ ન હોય કે બીજો કોઈ અંગત પ્લાન ન હોય (`cross_org` ચાલુ હોય તો બીજું કોઈ પણ Claude એકાઉન્ટ સંભાળી શકે), તો નોટિફિકેશનના અંતે એને બદલે `You have no other personal plans, so ccam cannot move this conversation.` કે `You have no other accounts in Acme, so ccam cannot move this conversation.` આવે છે.
- `/ccam:switch [account]` વાતચીતની નોંધ રાખે છે, અને કોઈ request જાય તે પહેલાં જ turn પૂરો કરે છે. પછી `/exit` લખો અને `ccam next --continue` ચલાવો; વાતચીત તમે નામ આપેલા એકાઉન્ટ પર (નામ ન આપ્યું હોય તો આગલા એકાઉન્ટ પર) ચાલુ થશે. જે સેશનમાં હજી કોઈ વાતચીત ન હોય, તેમાં તે જણાવે છે કે ચાલુ રાખવા જેવું કંઈ નથી. આ કમાન્ડ ફક્ત તમે ટાઇપ કરો ત્યારે જ ચાલે છે: plugin 0.3.2 થી Claude `/ccam:switch` ચલાવી શકતું નથી, અને Claude એ શેડ્યૂલ કરેલો job (CronCreate, ScheduleWakeup કે `.claude/scheduled_tasks.json`) તેને Claude ને સાદા લખાણ તરીકે આપે છે.

  તમે નામ આપેલું એકાઉન્ટ વાતચીતની સંસ્થાની બહાર હોય (બીજી Team કે Enterprise સંસ્થાની સીટ, સીટની જગ્યાએ અંગત પ્લાન કે એનાથી ઊલટું, કે બેમાંથી કોઈ પણ બાજુ API key એકાઉન્ટ), તો `cross_org` ગમે તે હોય, `ccam next --continue` પહેલાં પૂછે છે: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. તમે કોઈ નામ ન આપો ત્યારે ccam જાતે એકાઉન્ટ પસંદ કરે છે, અને `cross_org = true` હોય તો એ બીજી સંસ્થાનું પણ હોઈ શકે; એવા એકાઉન્ટ પર જતાં પહેલાં પણ તે આ જ સવાલ પૂછે છે: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. વાતચીત ફક્ત `y` કે `yes` જવાબથી ખસે છે. Linux અને macOS પર, સવાલ પૂછતાં પહેલાં ccam અગાઉ દબાયેલી કી કાઢી નાખે છે. બીજો કોઈ પણ જવાબ આપો, કે પૂછવા માટે ટર્મિનલ જ ન હોય, તો વાતચીત અને નોંધ જ્યાં છે ત્યાં જ રહે છે: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (ccam એ જાતે પસંદ કર્યું હોય, તો `ccam next --continue` ફરી પસંદ કરે છે). આપમેળે થતી પસંદગીની જેમ જ, જે એકાઉન્ટની સંસ્થા ccam નક્કી ન કરી શકે, તે કોઈ પણ સંસ્થા સાથે ચાલે છે.

દરેક સેશનની નોંધ `~/.local/state/ccam/handoff/<account>/<session>.json` માં, અલગ ફાઇલમાં રહે છે. તેથી એક એકાઉન્ટનાં બે સેશન ક્યારેય એકબીજાની નોંધ પર લખી નાખતાં નથી. નોંધ 12 કલાક સચવાય છે અને આગલું સેશન શરૂ થવાનું હોય ત્યારે એક જ વાર વપરાય છે; લૉન્ચ નિષ્ફળ જાય તો નોંધ આગલા પ્રયાસ માટે રહે છે. Claude Code ના શેલમાં `cd` કર્યા પછી પણ નોંધ, સેશન શરૂ થયું હતું એ ફોલ્ડરની જ ગણાય છે. `ccam rename` નોંધમાંનાં નામ અપડેટ કરે છે. નોંધમાં લખેલું એકાઉન્ટ પછીથી દૂર થયું હોય, તો ccam એ જણાવે છે અને હંમેશની જેમ પસંદ કરે છે.

### Relay

`config.toml` માં સૌથી ઉપર `relay = true` લખ્યું હોય, તો ccam પોતાની જગ્યા Claude Code ને આપવાને બદલે interactive સેશનની સાથે ચાલતું રહે છે, અને `/ccam:switch` પછી એ સેશનની વાતચીત જાતે આગળ ચલાવે છે; બીજા સેશને છોડેલી નોંધ પર તે કંઈ કરતું નથી. hook Claude Code બંધ કરે છે, અને ccam એ સેશનની નોંધ સાથે `ccam next --continue` ચલાવે છે. એકાઉન્ટનું નામ ન આપ્યું હોય, તો તે વાતચીતનું મૉડલ ગણતરીમાં લઈને સૌથી વધુ જગ્યાવાળું એકાઉન્ટ લે છે. `cross_org = true` ને કારણે એ એકાઉન્ટ બીજી સંસ્થાનું હોય, તો વાતચીત ત્યાં ખસેડતાં પહેલાં ccam ઉપરનો સવાલ પૂછે છે. Windows પર hook Claude Code બંધ કરી શકતો નથી: ત્યાં `/exit` લખો, એટલે ccam વાતચીત આગળ ચલાવશે. વાતચીતની સંસ્થાની બહારના એકાઉન્ટ માટે પણ hook Claude Code બંધ કરતો નથી. એને બદલે તે `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).` કહે છે, અને તમે `/exit` લખો પછી ccam ઉપરનો સવાલ પૂછે છે. આ માટે દરેક સેશન દીઠ એક ccam process રાહ જોતી ચાલુ રહે છે, એટલે જ relay ડિફૉલ્ટ રીતે બંધ હોય છે.

વાતચીત ફરી ખોલવાથી જે પાછું આવતું નથી, તે relay થી આગળ ચાલતું સેશન સાચવી રાખે છે: `--add-dir`, `--mcp-config`, tool યાદીઓ, `--settings`, `--plugin-dir` અને system prompt ના ઓપ્શન જેવા ઓપ્શન, વાતચીતનો permission mode, સેશનનું effort level, અને વાતચીત જે agent તરીકે ચાલે છે તે agent ([`--continue`](#continue) જુઓ). `--model` અને `--name` તો Claude Code પોતે વાતચીતમાંથી પાછા લાવે છે. બાકીનું કંઈ પણ (`--worktree`, `--debug`, `--remote-control`, ccam ન ઓળખતું હોય તેવા ઓપ્શન) `ccam: not carried over: …` માં ગણાવાય છે. સ્વિચ વખતે ccam શેર કરેલા ઇતિહાસ વિશેનો સવાલ ક્યારેય પૂછતું નથી, અને સ્વિચ ચાલતું હોય ત્યારે તમે જે ટાઇપ કરો તે છોડી દેવાય છે. તે એક જ સવાલ પૂછે છે: બીજી સંસ્થાના એકાઉન્ટ પર જતાં પહેલાંનો.

Claude Code `/ccam:switch` ના કહ્યા પ્રમાણે બંધ થયું હોય તો જ relay વાતચીત આગળ ચલાવે છે. તમે પહેલાં જાતે `/exit` લખ્યું હોય, Claude Code બંધ થતું હોય ત્યારે Ctrl+C દબાવ્યું હોય, ccam ને hangup કે બીજો કોઈ signal મળ્યો હોય, કે ટર્મિનલ જ ન રહ્યું હોય, તો relay વાતચીત આગળ ચલાવતું નથી. ત્યારે નોંધ રહે છે, અને `ccam next --continue` પછીથી વાતચીત ચાલુ રાખે છે. hook ccam ના જૂના વર્ઝનના relay હેઠળ શરૂ થયેલું સેશન કે દેખરેખ વગર ચાલતું સેશન (`-p` run અને બૅકગ્રાઉન્ડ સેશન) બંધ કરતો નથી; એને બદલે એ સેશનને `/exit` વાળો સંદેશ મળે છે. `claude remote-control` relay વગર ચાલે છે.

### `auto_switch`

`config.toml` માં સૌથી ઉપર `auto_switch = true` હોય (Linux અને macOS) અને Claude Code કોઈ interactive સેશનને વપરાશ મર્યાદાએ અટકાવે, ત્યારે એ જ પ્રકારના બીજા એકાઉન્ટમાં જગ્યા હોય તો ccam જાતે સેશન ખસેડે છે: plugin નો hook Claude Code બંધ કરે છે, અને `/ccam:switch` પછી [relay](#relay) કરે છે તે જ રીતે ccam વાતચીત ત્યાં આગળ ચલાવે છે. આ સુવિધા ડિફૉલ્ટ રીતે બંધ છે અને પ્રાયોગિક છે, અને તેને ચાલુ કરવાથી [તમારા પ્લાનની શરતોનો](/features/auto-switch#anthropic-s-terms) ભંગ થઈ શકે છે. તેને કેવી રીતે ચાલુ કરવી, તે ક્યારે સેશન ખસેડે છે, સેશન ખસેડવાની શી કિંમત ચૂકવવી પડે છે, તે શું ક્યારેય કરતી નથી અને Anthropic ની શરતો શું કહે છે, તે બધું [આપમેળે સ્વિચિંગ](/features/auto-switch) માં સમજાવ્યું છે.

## મર્યાદાએ ફરી ચલાવવું

`ccam next` અટકી ગયેલા interactive સેશન માટે છે. સ્ક્રિપ્ટ કે શેડ્યૂલ કરેલા job માં ચાલતો `claude -p` જેવો non-interactive run તમારી રાહ જોઈ શકતો નથી. તેથી એકાઉન્ટના નામ પહેલાં `--fallback` લખો, એટલે ccam તેના વતી સ્વિચ કરશે:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

બીજી લાઇનની જેમ એકાઉન્ટનું નામ ન આપો, તો પહેલો પ્રયાસ ફોલ્ડરના એકાઉન્ટ તરીકે, કે ડિફૉલ્ટ એકાઉન્ટ તરીકે ચાલે છે. `ccam run --fallback work` એ `ccam --fallback work` નું લાંબું રૂપ છે.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` ફક્ત `-p` કે `--print` સાથે જ કામ કરે છે. નહીં તો ccam અટકી જાય છે અને `ccam next --auto --continue` વાપરવાનું કહે છે.
2. pipe થી આવતું standard input (10 MiB સુધી) એક જ વાર વંચાય છે અને દરેક પ્રયાસને અપાય છે. Claude Code ની જેમ ccam પણ input શરૂ થાય તેની વધુમાં વધુ 3 સેકન્ડ રાહ જુએ છે (`--input-format stream-json` હોય ત્યારે નહીં). pipe ખુલ્લી રહે પણ કંઈ ન મોકલે, તો run ને કોઈ input મળતું નથી, અને ccam standard error પર તેની નોંધ કરે છે.
3. ccam `exec` ને બદલે `claude` ને child process તરીકે શરૂ કરે છે. તેનું standard output તે રોકી રાખે છે, અને standard error જેમ આવે તેમ આગળ આપે છે.
4. `claude` 0 સાથે બહાર નીકળે, કે બીજા કોઈ કારણે નિષ્ફળ જાય, તો રોકેલું output અને exit code જેમનાં તેમ આગળ અપાય છે. signal થી પૂરા થયેલા run (128 થી મોટો exit code) નું પણ એવું જ છે: તેને બંધ થવાનું કહેવાયું હતું, તેથી તે ફરી ચલાવાતો નથી.
5. બે કિસ્સામાં નિષ્ફળતા વપરાશ મર્યાદા ગણાય છે: Claude Code નો સંદેશ એમ કહે, એટલે કે [hook](#inside-claude-code) ઓળખે છે તેવો કોઈ પણ વપરાશ મર્યાદાનો સંદેશ હોય (`--output-format json` કે `stream-json` output ની અંદર હોય તો પણ); અથવા એકાઉન્ટનો વપરાશ તેની 5 કલાકની, સાપ્તાહિક કે `--model` ની વિન્ડો 100% પર બતાવે (મર્યાદા રેકોર્ડ પણ ગણાય છે).
6. ત્યારે એ પ્રયાસનું output છોડી દેવાય છે, અને એ જ કમાન્ડ લૉગિન થયેલા બીજા એકાઉન્ટ તરીકે ચાલે છે: પહેલાં `--auto` જે પસંદ કરત તે ([કેવી રીતે](/docs/account-selection#choosing-by-usage)), પછી જેમનો વપરાશ જાણી ન શકાય તેવાં એકાઉન્ટ, નંબરના ક્રમમાં (`use_priority = true` હોય તો પહેલાં પ્રાથમિકતા પ્રમાણે). 100% પરનાં એકાઉન્ટ છોડી દેવાય છે, API key લૉગિનવાળાં એકાઉન્ટ ક્યારેય અજમાવાતાં નથી, અને દરેક એકાઉન્ટ વધુમાં વધુ એક વાર અજમાવાય છે.
7. આર્ગ્યુમેન્ટમાં `-c`, `--continue`, `-r` કે `--resume` હોય, તો ઇતિહાસ શેર કરતા એ જ ગ્રુપનાં એકાઉન્ટ જ અજમાવાય છે, જેથી વાતચીત મળી શકે.
8. `--auto` ની જેમ, ફક્ત એ જ સંસ્થાનાં એકાઉન્ટ અજમાવાય છે (`cross_org = true` આ બંધન હટાવે છે).

આગલું એકાઉન્ટ `--auto` ના જ નિયમોથી પસંદ થાય છે (`auto_max_usage`, `auto_strategy`, `--model` ની વિન્ડો). કોઈ એકાઉન્ટ બાકી ન રહે ત્યારે ccam છેલ્લા પ્રયાસનું output છાપે છે, જણાવે છે કે લૉગિન થયેલા કોઈ એકાઉન્ટમાં જગ્યા બાકી નથી, અને code 75 સાથે બહાર નીકળે છે. એકાઉન્ટના નામ પહેલાં `--wait` આપો (`ccam --fallback --wait=2h work -p …`), તો ccam એને બદલે પહેલું એકાઉન્ટ રીસેટ થાય તેની રાહ જુએ છે, અને પછી બધાં એકાઉન્ટ ફરી અજમાવી શકે છે. ફરી અજમાવતાં પહેલાં તે હંમેશાં ઓછામાં ઓછી એક વાર રાહ જુએ છે, જેથી હમણાં જ મર્યાદાએ પહોંચેલું એકાઉન્ટ તરત ફરી ન ચાલે. આપેલો સમય આખા run ના કુલ રાહ જોવાના સમયની મર્યાદા છે, દરેક રાહની નહીં. વચ્ચે space રાખીને લખો (`--wait 30m`), તો `ccam next` જેવી જ સૂચના સાથે તેની ના પડે છે. Claude Code ના આર્ગ્યુમેન્ટ પહેલાં `--` મૂકવાનું બીજા કોઈ પણ લૉન્ચની જેમ જ કામ કરે છે (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` પહેલા પ્રયાસનો કમાન્ડ છાપે છે.

તમે [`auto_switch`](/features/auto-switch) ચાલુ ન કરો ત્યાં સુધી interactive સેશન જાતે સ્વિચ થતાં નથી. `ccam statusline install` કર્યું હોય અને સ્ટેટસ લાઇન તમારા પોતાના સ્ટેટસ લાઇન કમાન્ડને લપેટતી ન હોય, તો 5 કલાકનો કે સાપ્તાહિક વપરાશ 90% સુધી પહોંચે એટલે સ્ટેટસ લાઇનમાં `→ ccam next --auto --continue` ઉમેરાય છે ([દરેક એકાઉન્ટનો વપરાશ](/features/usage)).

## સલામતી અને ખાસ કિસ્સા

- લૉગિન વગરનાં એકાઉન્ટ ક્યારેય પસંદ થતાં નથી. લૉગિન થયેલું બીજું કોઈ એકાઉન્ટ ન હોય, તો સાદું `ccam next` `no logged-in account other than <name>` સાથે અટકે છે.
- `--continue` આપ્યું હોય પણ ફોલ્ડરમાં કોઈ વાતચીત ન હોય: `no account has a conversation in <folder> to continue`.
- `--auto` સાથે, સંસ્થાના નિયમને કારણે કોઈ એકાઉન્ટ બાકી ન રહે: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- `--auto` સાથે, લૉગિન થયેલું એક પણ એકાઉન્ટ ન હોય: `no logged-in account to pick`. દરેક એકાઉન્ટ ભરાયેલું હોય કે તેનો વપરાશ અજાણ્યો હોય: `` no account with known usage and headroom (see `ccam usage`) ``. બંને કિસ્સામાં exit code 75 આવે છે.
- `--max-usage`, `--strategy`, `--wait` અને `--cross-org` ફક્ત `--auto` સાથે કામ કરે છે. 1-100 ની બહારનું મૂલ્ય કે અજાણી વ્યૂહરચના ccam સ્વીકારતું નથી.
- fork ફક્ત વાતચીતની નકલ કરે છે, એકાઉન્ટની બાકીની સ્થિતિની નહીં: ઇતિહાસ શેર ન થતો હોય, તો મૂળ એકાઉન્ટના `file-history/` માંના checkpoints સાથે આવતા નથી.
- `--auto` `--dry-run` સાથે પણ નેટવર્ક request કરે છે. તે ફક્ત વાંચે છે, ટોકન ફાઇલો ક્યારેય લખતું નથી.
- પસંદ થયેલું એકાઉન્ટ `ccam <name>` ના જ રસ્તે શરૂ થાય છે, તેથી એ જ તપાસો લાગુ પડે છે. આ ફોલ્ડરમાં એ જ ઇતિહાસ શેર કરતું બીજું Claude Code સેશન પહેલેથી ચાલતું હોય ત્યારે દેખાતી ચેતવણી પણ એમાં આવી જાય છે.
- Claude Code ખરેખર શરૂ થાય ત્યારે જ `last-used` લખાય છે. `--dry-run` તેને અડતું નથી, તેથી dry run થી વારો આગળ ખસતો નથી.
- પ્રયાસ પૂરો ન થાય ત્યાં સુધી `--fallback` standard output રોકી રાખે છે, તેથી `--output-format stream-json` જેવું streaming output છેલ્લે એકસાથે આવે છે. જે client `stream-json` input stream કરે છે અને વધુ મોકલતાં પહેલાં જવાબની રાહ જુએ છે, તે `--fallback` વાપરી શકતું નથી. મર્યાદા આવે તે પહેલાં પહેલા પ્રયાસે બદલેલી ફાઇલો બદલાયેલી જ રહે છે; આગલો પ્રયાસ prompt ફરી શરૂઆતથી ચલાવે છે.

## સંબંધિત

- [ccam એકાઉન્ટ કેવી રીતે પસંદ કરે છે](/docs/account-selection)
- [આપમેળે સ્વિચિંગ](/features/auto-switch)
- [દરેક એકાઉન્ટનો વપરાશ](/features/usage)
- [એકાઉન્ટ વચ્ચે શેરિંગ](/features/share)
- [Claude Code વપરાશ મર્યાદાએ પહોંચે ત્યારે શું કરવું](/guides/usage-limit-workflow)
