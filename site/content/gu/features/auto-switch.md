---
title: "આપમેળે સ્વિચિંગ"
description: "auto_switch ચાલુ હોય, તો વપરાશ મર્યાદાએ અટકેલું Claude Code સેશન ccam જગ્યાવાળા તમારા બીજા એકાઉન્ટ પર ખસેડે છે અને વાતચીત ત્યાં ચાલુ રાખે છે."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

`auto_switch = true` હોય (Linux અને macOS), તો Claude Code કોઈ સેશનને વપરાશ મર્યાદાએ અટકાવે ત્યારે ccam એ સેશન જાતે બીજા એકાઉન્ટ પર ખસેડે છે અને વાતચીત ત્યાં આગળ ચાલે છે; તમારે કોઈ કમાન્ડ આપવો પડતો નથી. આ સુવિધા ડિફૉલ્ટ રીતે બંધ છે અને પ્રાયોગિક છે, અને તેને ચાલુ કરવાથી તમારા પ્લાનની શરતોનો ભંગ થઈ શકે છે ([નીચે જુઓ](#anthropic-s-terms)). એ ચાલુ ન હોય, તો તમે `ccam next --continue` કે `/ccam:switch` વડે જાતે સ્વિચ કરો છો ([મર્યાદાએ પહોંચ્યા પછી ચાલુ રાખવું](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Team અને Enterprise સીટ.** Team અને Enterprise સીટ પર `auto_switch` તમારું કામ એ જ સંસ્થાની બીજી સીટ પર ખસેડે છે, અને એનાથી Anthropic ની શરતોનો ભંગ થઈ શકે છે. એના પર આધાર રાખતાં પહેલાં [વારંવાર પૂછાતા પ્રશ્નો](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) વાંચો અને તમારી સંસ્થા તથા Anthropic પાસેથી ખાતરી કરી લો.

## ચાલુ કરવું

1. દરેક એકાઉન્ટમાં [ccam plugin](/docs/install#claude-code-plugin) ચાલુ કરો, અને Claude Code 2.1.214 કે પછીનું વર્ઝન વાપરો. આ વર્ઝનથી Claude Code પોતાની process ID plugin ના hook ને આપે છે (`CLAUDE_PID`).
2. [ડેશબોર્ડ](/features/dashboard) માં Settings ટૅબ ખોલો, `auto_switch` પસંદ કરો, `Enter` દબાવો અને પુષ્ટિ કરો; અથવા જાતે `config.toml` માં સૌથી ઉપર (પહેલા `[[group]]`, `[[profile]]` કે `[[folder]]` ની ઉપર) આ સેટિંગ ઉમેરો:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. નવાં સેશન ccam થી શરૂ કરો: `ccam <name>` થી, શૉર્ટકટથી કે ડેશબોર્ડથી. `auto_switch` [relay](/features/next#relay) પણ ચાલુ કરે છે, તેથી ccam પોતાની જગ્યા Claude Code ને આપવાને બદલે દરેક interactive સેશનની સાથે ચાલતું રહે છે. આ માટે દરેક સેશન દીઠ એક ccam process રાહ જોતી ચાલુ રહે છે.
4. `ccam doctor` ચલાવો. `auto_switch` ચાલુ હોય ત્યારે તે ccam plugin વગરનાં એકાઉન્ટ વિશે અને 2.1.214 થી જૂનાં Claude Code વર્ઝન વિશે ચેતવણી આપે છે, અને સીટ હોય તો Anthropic નો સીટ અંગેનો નિયમ ફરી યાદ કરાવે છે ([કઈ તપાસ થાય છે](/features/doctor)).

Windows પર આ સેટિંગની કોઈ અસર થતી નથી, અને `ccam doctor` એ વાત જણાવે છે. ત્યાં `relay = true` હોય, તો `/ccam:switch` અને `/exit` થી વાતચીત હજી પણ બીજા એકાઉન્ટ પર ખસે છે.

## મર્યાદા આવે ત્યારે શું થાય છે

1. Claude Code વપરાશ મર્યાદાએ turn અટકાવે છે. plugin નો hook જગ્યાવાળું બીજું એકાઉન્ટ પસંદ કરે છે અને Claude Code બંધ કરે છે.
2. ટર્મિનલ ડેસ્કટૉપ નોટિફિકેશન બતાવી શકતું હોય, તો સેશનની સાથે ચાલતું ccam આવું નોટિફિકેશન બતાવે છે: `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam ઉપરના ઉદાહરણની પહેલી લાઇન છાપે છે, અને એ સેશન માટે પસંદ થયેલા એકાઉન્ટ તરીકે `ccam next --continue` ચલાવે છે. આ કમાન્ડ બાકીની બે લાઇન છાપે છે, અને relay ની જેમ સેશનના ઓપ્શન, permission mode, effort level અને agent સાથે Claude Code શરૂ કરે છે.
4. નવું સેશન એક નક્કી કરેલા સંદેશથી શરૂ થાય છે. સેશન ખસેડતી વખતે તમારા વતી જતો આ એકમાત્ર સંદેશ છે (`/ccam:switch` પછી થતા સ્વિચમાં કંઈ મોકલાતું નથી):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

મર્યાદા subagent ને નડી હોય, તો એને બદલે આ સંદેશ જાય છે, કારણ કે subagents, workflows અને બૅકગ્રાઉન્ડ કમાન્ડ જૂના સેશન સાથે જ અટકી ગયાં હોય છે:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

નવું એકાઉન્ટ પણ મર્યાદાએ પહોંચે, તો ત્યાં પણ આ જ થાય છે. મર્યાદા રેકોર્ડને કારણે આ સાંકળ કોઈ એકાઉન્ટ પર તેના રીસેટ પહેલાં પાછી જતી નથી, તેથી બધાં એકાઉન્ટ ભરાઈ જાય ત્યારે સેશન છેલ્લા એકાઉન્ટ પર જ રહે છે.

શરૂ થઈ ગયેલું સ્વિચ રોકવું હોય, તો Claude Code બંધ થતું હોય ત્યારે Ctrl+C દબાવો: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam સેશન ક્યારે ખસેડે છે

આ બધી શરતો પૂરી થાય તો જ ccam સેશન ખસેડે છે:

1. ccam એ સેશન ટર્મિનલમાં [`--no-auto-switch`](#keep-one-session-on-its-account) વગર શરૂ કર્યું હોય અને તેની સાથે ચાલતું રહેતું હોય. `auto_switch` ચાલુ કર્યા પછી તમે શરૂ કરો તે interactive સેશન માટે આ શરત પૂરી થાય છે. એ પહેલાં શરૂ થયેલા, કે જૂના ccam હેઠળ શરૂ થયેલા સેશનને એવું નોટિફિકેશન મળે છે જેના અંતે ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` હોય છે. દેખરેખ વગર ચાલતાં સેશન (`-p` run અને બૅકગ્રાઉન્ડ સેશન), `claude remote-control` અને ccam વગર શરૂ થયેલું Claude Code ક્યારેય ખસતાં નથી.
2. એકાઉન્ટમાં ccam plugin ચાલુ હોય, અને તે Claude Code 2.1.214 કે પછીનું વર્ઝન ચલાવતું હોય.
3. એ એકાઉન્ટની 5 કલાકની, સાપ્તાહિક, Opus, Sonnet કે Fable મર્યાદા માટે Claude Code એ નકારેલી request રીસેટના સમય સાથે વાતચીતમાં લખી હોય.
   - કોઈ Fable મૉડલ તેનો સાપ્તાહિક ક્વોટા વાપરી નાખે ત્યારે Claude Code `You've hit your Fable limit` કે `You're out of usage credits` કહે છે, અને નકારેલી request માં Fable નું સપ્તાહ લખેલું હોય છે. એ Fable મર્યાદા છે, અને આગલા એકાઉન્ટના પોતાના Fable સપ્તાહમાં જગ્યા હોવી જોઈએ.
   - spend limit, બીજી કોઈ પણ request પર usage credits ખૂટી જાય તે, સંસ્થાએ મૂકેલો અટકાવ, સર્વરનું throttling અને API key ની rate limit: આમાંથી કશાથી સેશન ક્યારેય ખસતું નથી.
   - subagent કે workflow agent ને નડેલી મર્યાદા પણ ગણાય છે, ભલે મુખ્ય વાતચીત ફક્ત તેની રાહ જોતી હોય. એ Opus, Sonnet કે Fable ની સાપ્તાહિક મર્યાદા હોય, તો વાતચીત પોતે એ જ મૉડલ પર ચાલતી હોય ત્યારે જ સેશન ખસે છે.
4. ccam ને એકાઉન્ટનો પ્લાન ખબર હોય (તેની `.claude.json` પરથી કે `ccam login` એ નોંધેલી માહિતી પરથી). ખબર ન હોય, તો નોટિફિકેશનના અંતે `ccam does not know personal's plan, so auto_switch leaves this session.` આવે છે.
5. સેશન Remote Control સાથે જોડાયેલું ન હોય. તમે જે app માંથી સેશન ચલાવો છો, તેની સાથે બીજા એકાઉન્ટ પર ગયેલું સેશન ફરી જોડાય નહીં. તેથી સેશન જ્યાં છે ત્યાં જ રહે છે, અને નોટિફિકેશન એ જણાવે છે.
6. મર્યાદા હમણાંથી 15 મિનિટથી વધુ સમય પછી રીસેટ થતી હોય. એનાથી ઓછી રાહ હોય, તો ccam સેશન Claude Code પર છોડી દે છે: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. મર્યાદા આવ્યા પછી તમે કોઈ prompt ટાઇપ ન કર્યો હોય.
8. બીજા એકાઉન્ટમાં જગ્યા હોય ([નીચે જુઓ](#which-account-it-moves-to)).

## સેશન કયા એકાઉન્ટ પર જાય છે

ccam [`ccam next --auto`](/docs/account-selection#choosing-by-usage) ની જેમ જ પસંદ કરે છે, એટલે કે `auto_max_usage`, `auto_strategy` અને વાતચીતના મૉડલ પ્રમાણે. પણ ઉમેદવાર ફક્ત તમે છોડો છો તે એકાઉન્ટ જેવા જ પ્રકારનાં એકાઉન્ટ હોય છે: એ જ Team કે Enterprise સંસ્થાની બીજી સીટ, કે બીજો અંગત પ્લાન (Pro કે Max). `cross_org` અને `--cross-org` અહીં લાગુ પડતાં નથી. વળી એકાઉન્ટનું લૉગિન એવું હોવું જોઈએ જે Claude Code રિન્યૂ કરી શકે. તેનો પ્લાન ccam જાણતું હોય, તેમાં usage credits બંધ હોય, તેણે Claude Code માં આ ફોલ્ડર પર વિશ્વાસ મૂક્યો હોય, અને વાતચીત agent તરીકે ચાલતી હોય તો એ agent તેની સાથે શેર થતો હોય, એ પણ જરૂરી છે. બધી શરતોની યાદી [ccam એકાઉન્ટ કેવી રીતે પસંદ કરે છે](/docs/account-selection#when-auto-switch-chooses) માં છે.

[મર્યાદા રેકોર્ડ](/features/usage#the-limit-record) વાળી વિન્ડો ભરેલી ગણાય છે, અને છેલ્લી 2 મિનિટમાં બીજું કોઈ સેશન જે એકાઉન્ટ પર ગયું હોય, તે બીજાં એકાઉન્ટ પછી આવે છે.

## કંઈ ન ખસે ત્યારે

બીજા કોઈ એકાઉન્ટમાં જગ્યા ન હોય, તો કંઈ ખસતું નથી: Claude Code હંમેશની જેમ મર્યાદા સંભાળે છે, એટલે કે સેશનમાં રાહ જુએ છે કે પોતાના વિકલ્પો આપે છે. કયા એકાઉન્ટમાં સૌથી પહેલાં ફરી જગ્યા થશે, તે નોટિફિકેશન જણાવે છે, જેમ કે `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` સીટ માટે તે `None of your other accounts in Acme has room now` કહે છે.

ઉપર છેલ્લે ગણાવેલી શરતો જગ્યાવાળાં બધાં એકાઉન્ટને બાકાત કરી દે, તો નોટિફિકેશન એકાઉન્ટનું નામ અને કારણ આપે છે:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

વાતચીત agent તરીકે ચાલે છે, એ hook ને `agent` સેટિંગ પરથી ખબર પડે છે, અથવા જેમાં agent નું નામ હોય તે હરોળ પરથી; Claude Code આ હરોળ વાતચીતમાં વખતોવખત અને સેશન પૂરું થાય ત્યારે લખે છે. અત્યાર સુધી ફક્ત સેશનના `--agent` માં જ agent નું નામ હોય, અને પસંદ થયેલું એકાઉન્ટ agents શેર ન કરતું હોય, તો `ccam next --continue` કંઈ શરૂ કરતું નથી અને નોંધ રાખી મૂકે છે. ત્યારે બીજું ડેસ્કટૉપ નોટિફિકેશન કહે છે: ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` standard error પરની ભૂલમાં આટલું વધારે હોય છે: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## એક સેશનને તેના એકાઉન્ટ પર જ રાખવું

સેશન ખસેડવામાં Claude Code ફરી શરૂ થાય છે, અને તે ક્ષણે ચાલતા agent અને workflow બંધ થઈ જાય છે. જે કામને એક જ એકાઉન્ટ પરના એક જ સેશનમાં રાખવું પડે, જેમ કે લાંબું security scan, તેના માટે સેશન `--no-auto-switch` સાથે શરૂ કરો:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

આ ઓપ્શન એકાઉન્ટના નામ પહેલાં આવે છે, એટલે `ccwork` જેવો શૉર્ટકટ તેને લઈ શકતો નથી; તેના બદલે `ccam --no-auto-switch work` વાપરો. તે ફક્ત એ જ સેશનને લાગુ પડે છે: બીજાં સેશન માટે `auto_switch` ચાલુ જ રહે છે. પહેલેથી ચાલતા સેશનમાં તમે તેને ઉમેરી શકતા નથી: `/exit` લખો, પછી બીજા કમાન્ડથી વાતચીત ફરી શરૂ કરો.

વપરાશ મર્યાદા આવે ત્યારે સેશન જ્યાં છે ત્યાં જ રહે છે, અને નોટિફિકેશન એ જણાવે છે: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` પછી Claude Code મર્યાદા પોતે સંભાળે છે; વર્ઝન 2.1.234 થી તે સેશનમાં રાહ જુએ છે અને 5 કલાકના રીસેટ પછી આગળ વધે છે, સિવાય કે સેશન Remote Control સાથે જોડાયેલું હોય: ત્યારે રીસેટ પછી કોઈ prompt મોકલો. ccam હંમેશની જેમ મર્યાદા નોંધે છે, તેથી ત્યાં સુધી આપમેળે થતી પસંદગીઓ આ એકાઉન્ટને છોડી દે છે.

તમે હજી પણ `/ccam:switch` કે `ccam next --continue` વડે વાતચીત જાતે ખસેડી શકો છો. `/ccam:switch` પછી relay નવા એકાઉન્ટ પર સેશન પણ `--no-auto-switch` સાથે શરૂ કરે છે; `ccam next --continue` તેને તે વગર શરૂ કરે છે. `--no-auto-switch` અને `--fallback` સાથે કામ કરતા નથી.

## સેશન ખસેડવાની કિંમત

- Claude Code ફરી શરૂ થાય છે, જેમાં થોડી સેકન્ડ લાગે છે.
- Claude એ શરૂ કરેલા બૅકગ્રાઉન્ડ શેલ, dev સર્વર અને agents જૂના સેશન સાથે જ બંધ થઈ જાય છે.
- [`ccam next --continue`](/features/next#continue) ની જેમ, નવું એકાઉન્ટ પહેલો જવાબ આપતી વખતે આખી વાતચીત ફરી વાંચે છે, અને ccam વાતચીત કેટલી મોટી છે તે જણાવે છે. આ સ્વિચ ક્યારેય [`--brief`](/features/next#brief) વાપરતું નથી.

## આ સુવિધા શું ક્યારેય કરતી નથી

Claude Code મર્યાદા જણાવે તે પહેલાં `auto_switch` ક્યારેય સ્વિચ કરતું નથી. તે બૅકગ્રાઉન્ડમાં તમારા વપરાશ પર નજર રાખતું નથી, અને લૉગિનની કૉપિ કરતું નથી, તેને રિન્યૂ કરતું નથી કે બીજાને સોંપતું નથી.

## Anthropic ની શરતો

Team અને Enterprise સીટ પર `auto_switch` તમારું કામ એ જ સંસ્થાની બીજી સીટ પર ખસેડે છે. Anthropic ના સહાય કેન્દ્રમાં લખ્યું છે: "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (Team પ્લાનની દરેક સીટ નામ સાથે એક વ્યક્તિને સોંપાય છે, અને ફક્ત એ વ્યક્તિ જ તે વાપરી શકે છે) અને "Users can't route their work through another user's account to use that user's remaining usage" (કોઈ વપરાશકર્તા બીજા વપરાશકર્તાનો બાકી વપરાશ વાપરવા માટે પોતાનું કામ તેના એકાઉન્ટ મારફતે ચલાવી શકતો નથી) ([Team પ્લાન](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); [Enterprise પ્લાન](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0) માટે પણ એવું જ).

અંગત પ્લાન (Pro, Max) માટે, મર્યાદા આવે ત્યારે તમારાં પોતાનાં એકાઉન્ટ આપમેળે એકબીજાનું કામ સંભાળી શકે કે નહીં, એ Anthropic ની શરતોમાં લખ્યું નથી. Anthropic સ્પષ્ટ મંજૂરી ન આપે ત્યાં સુધી [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) સેવાઓને "through automated or non-human means, whether through a bot, script, or otherwise" (bot, સ્ક્રિપ્ટ કે બીજી કોઈ રીતે, સ્વચાલિત કે માનવ સિવાયનાં માધ્યમથી) વાપરવાની મનાઈ કરે છે, અને સેશન ખસેડતી વખતે ccam તમારા વતી ઉપરના નક્કી કરેલા સંદેશામાંથી એક મોકલે છે. 12 નવેમ્બર 2026 થી અમલમાં આવેલી [Usage Policy](https://www.anthropic.com/legal/aup) જે બાબતોની મનાઈ કરે છે, તેમાં "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (અમારાં ઉત્પાદનોમાં રાખેલી ક્ષમતાઓ, પ્રતિબંધો કે સુરક્ષા-મર્યાદાઓને ઇરાદાપૂર્વક ટાળવી કે તેમાં દખલ કરવી) પણ છે.

ccam એવો દાવો કરતું નથી કે `auto_switch` આ શરતોનું પાલન કરે છે. તેને ચાલુ કરવું કે નહીં, તે નિર્ણય તમારો છે, અને જોખમ પણ તમારું છે: Anthropic ને લાગે કે શરતોનો ભંગ થયો છે, તો તે એકાઉન્ટ કે Team અથવા Enterprise સંસ્થાની ઍક્સેસ સ્થગિત કરી શકે છે.

## સંબંધિત

- [મર્યાદાએ પહોંચ્યા પછી ચાલુ રાખવું](/features/next)
- [ccam એકાઉન્ટ કેવી રીતે પસંદ કરે છે](/docs/account-selection)
- [દરેક એકાઉન્ટનો વપરાશ](/features/usage)
- [તપાસ અને સમારકામ](/features/doctor)
