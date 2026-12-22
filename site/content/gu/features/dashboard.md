---
title: "ડેશબોર્ડ"
description: "ટર્મિનલમાં ccam ચલાવતાં એકાઉન્ટ, ગ્રુપ, ફોલ્ડરના નિયમો, એક્સટેન્શન્સ અને તપાસનું ફુલ-સ્ક્રીન ડેશબોર્ડ ખૂલે છે; દરેક ફેરફાર પહેલાં તેની યોજના દેખાય છે."
updated: 2026-12-22
order: 10
translation: machine
sourceHash: "0d72b4ad7953"
---

આર્ગ્યુમેન્ટ વગર `ccam` ચલાવો અને standard input તથા output ટર્મિનલ હોય, તો ફુલ-સ્ક્રીન ડેશબોર્ડ ખૂલે છે; નહીં તો ccam `ccam list` નું output છાપે છે. ડેશબોર્ડમાં દરેક એકાઉન્ટ તેના વપરાશ અને ગ્રુપ સાથે દેખાય છે, અને કમાન્ડથી થતાં કામ અહીંથી પણ થાય છે: Claude Code શરૂ કરવું, એકાઉન્ટ ઉમેરવું, લૉગિન કરવું, ગ્રુપ બદલવાં, ફોલ્ડરના નિયમો સેટ કરવા, બૅકગ્રાઉન્ડ સેશનની યાદી જોવી, તપાસ અને સમારકામ. Claude Code શરૂ કરો કે બૅકગ્રાઉન્ડ સેશન સાથે જોડાઓ, એટલે ડેશબોર્ડ બંધ થાય છે. એકાઉન્ટ ઉમેરતી કે લૉગિન કરતી વખતે ડેશબોર્ડ થોડી વાર માટે ટર્મિનલ ખાલી કરી આપે છે અને પછી પાછું આવે છે.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

ટૅબનાં નામની નીચેની લાઇન એક વાક્યમાં કહે છે કે હાલનું ટૅબ શેના માટે છે. પહોળા ટર્મિનલ પર Accounts ટૅબમાં દરેક એકાઉન્ટનો ઇમેઇલ પણ દેખાય છે. ટર્મિનલ લગભગ 100 કૉલમ કે તેથી વધુ પહોળું હોય તો દરેક ટૅબ પર ટૅબવાળી લાઇનના છેડે લખેલું હોય છે કે [`auto_switch`](/features/auto-switch) ચાલુ છે કે નહીં (Linux અને macOS; Windows તેને અવગણે છે); [Settings ટૅબ](#the-settings-tab) તેને ચાલુ કે બંધ કરે છે. એ ચાલુ હોય ત્યારે Health ટૅબમાં એની હજી બાકી રહેલી શરતો દેખાય છે: Claude Code 2.1.214 કે પછીનું વર્ઝન, અને Claude subscription થી સાઇન ઇન કરતા દરેક એકાઉન્ટમાં ચાલુ કરેલું ccam plugin. [પ્રાથમિકતાઓ](/docs/account-selection#priority) ચાલુ હોય ત્યારે જ્યાં જગ્યા હોય ત્યાં ટૅબવાળી લાઇન `priority on` પણ કહે છે, અને Accounts ટૅબમાં `Prio` કૉલમ ઉમેરાય છે (પ્રાથમિકતા ન હોય તો `-`). એકાઉન્ટ ડિફૉલ્ટ સિવાયની [વ્યૂહરચના](/docs/account-selection#choosing-by-usage) થી પસંદ થતાં હોય ત્યારે જ્યાં જગ્યા હોય ત્યાં ટૅબવાળી લાઇન તેનું નામ આપે છે: `by weekly reset`, `by 5-hour reset` કે `by balance`. સાંકડું ટર્મિનલ પહેલાં `priority on` કાઢી નાખે છે, પછી વ્યૂહરચના.

ડેશબોર્ડ ખૂલે ત્યારે દર વખતે બૅકગ્રાઉન્ડમાં GitHub ને પૂછે છે કે ccam નું નવું રિલીઝ આવ્યું છે કે નહીં. પહેલી ફ્રેમ આ જવાબની રાહ જોતી નથી, અને તમે ઑફલાઇન હો તો કંઈ દેખાતું નથી. નવું રિલીઝ હોય તો શીર્ષકની નીચે એક લાઇન તેની ભલામણ કરે છે:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` પહેલાં પૂછે છે અને પછી [`ccam update`](/features/update) ની જેમ જ અપડેટ કરે છે: રિલીઝ તેના SHA-256 checksum સામે તપાસાય છે અને એક જ પગલામાં જૂના ccam ની જગ્યા લે છે. તમે જે ડેશબોર્ડમાં છો તે હજી જૂનું વર્ઝન છે, એટલે તેમાંથી બહાર નીકળીને `ccam` ફરી શરૂ કરો. અપડેટ અહીંથી ન થઈ શકે (જેમ કે `.deb` પેકેજથી ઇન્સ્ટૉલ કરેલા ccam માં), ત્યારે ડેશબોર્ડ `ccam update` જેવી જ સલાહ બતાવે છે અને અપડેટની ઑફર ચાલુ રાખે છે.

પહેલી ફ્રેમ 100 ms કરતાં ઘણા ઓછા સમયમાં, ફક્ત `config.toml` પરથી દોરાય છે. પછી દરેક એકાઉન્ટનો જવાબ આવે તેમ વપરાશના આંકડા ભરાતા જાય છે. દરેક મર્યાદાનો અલગ કૉલમ છે: 5 કલાકની વિન્ડો, બધાં મૉડલની સાપ્તાહિક વિન્ડો અને Fable ની પોતાની સાપ્તાહિક વિન્ડો. `-` એટલે એ એકાઉન્ટમાં એવી વિન્ડો નથી. દરેક કૉલમમાં વપરાયેલા ટકા અને વિન્ડો રીસેટ થવામાં બાકી સમય (`1h 40m`, `3d 6h`) દેખાય છે, અને ડેશબોર્ડ ખુલ્લું રહે ત્યાં સુધી એ સમય ઘટતો જાય છે. ટર્મિનલ લગભગ 94 કૉલમ કે તેથી વધુ પહોળું હોય તો ટકાની આગળ એક bar પણ દોરાય છે. ટકા 80% એ પીળા અને 100% એ લાલ થાય છે. `↻` એવું એકાઉન્ટ બતાવે છે જેની પાસે વણવપરાયેલો મર્યાદા રીસેટ છે; Claude Code નો `/limit-reset` એ રીસેટ વાપરી શકે છે. ccam ને આની ખબર ફક્ત એટલા પરથી પડે છે કે છેલ્લા ત્રણ દિવસમાં Claude Code એ એકાઉન્ટના ફોલ્ડરમાં છેલ્લે ચાલ્યું ત્યારે ત્યાં શું સેવ કરતું ગયું. તેથી નિશાની વગરના એકાઉન્ટ પાસે પણ રીસેટ હોઈ શકે, અને કેટલા છે તે ડેશબોર્ડ કહી શકતું નથી. વપરાશની પૂછપરછ નિષ્ફળ જાય તો કૅશમાંના આંકડા ઝાંખા દેખાય છે. Claude Code એ જે વિન્ડો ભરાઈ ગઈ હોવાનું નોંધ્યું હોય, તે રીસેટ સુધી 100% જ બતાવે છે.

જે એકાઉન્ટના access token ની મુદત પૂરી થઈ ગઈ હોય, જે થોડા કલાક વાપર્યા વગર રહેવાથી થાય છે, તેના કૅશમાંના આંકડા શરૂઆતમાં ઝાંખા દેખાય છે. એ દરમિયાન ccam ટોકન રિન્યૂ કરે છે, [`ccam usage --refresh`](/features/usage#expired-logins) ની જેમ, અને પછી હાલના આંકડા બતાવે છે. ટોકન રિન્યૂ ન થઈ શકે, તો આંકડા ઝાંખા જ રહે છે, અને આંકડા ન હોય તો ઝાંખું `⚠ token expired` દેખાય છે. ઉદાહરણ તરીકે, macOS Keychain ની બહાર ccam ચાલતા એકાઉન્ટનું લૉગિન રિન્યૂ કરતું નથી. બીજા એકાઉન્ટના ફોલ્ડરમાં પણ એ જ લૉગિન હોય, તો ccam તેને ફક્ત તમે `r` દબાવો ત્યારે જ રિન્યૂ કરે છે, કારણ કે રિન્યૂ કરવાથી બીજું એકાઉન્ટ લૉગઆઉટ થઈ જાય છે. `⚠ login expired` દેખાય તો એ એકાઉન્ટમાં `ccam login` વડે ફરી લૉગિન કરવું પડશે.

બે કે વધુ એકાઉન્ટ હોય ત્યારે ટેબલની ઉપરની લાઇન બતાવે છે કે બધાં એકાઉન્ટની મર્યાદાનો કેટલો ભાગ વપરાયો છે: દરેક વિન્ડો માટે, તે વિન્ડો બતાવતાં એકાઉન્ટના ટકાની સરેરાશ, અને મર્યાદાએ પહોંચેલું એકાઉન્ટ 100% ગણાય છે. `All accounts (2 of 3)` નો અર્થ એ કે એક એકાઉન્ટનો ડેટા નથી (હજી લોડ થાય છે, લૉગઆઉટ છે કે API key છે). Fable માં ફક્ત Fable વિન્ડોવાળાં એકાઉન્ટ ગણાય છે. લગભગ 75 કૉલમથી સાંકડા ટર્મિનલ પર આ લાઇન ટકા bar વગર બતાવાય છે, અને લગભગ 62 કૉલમથી નીચે તે `All (2 of 3)` થી શરૂ થાય છે. બધાં એકાઉન્ટ સ્ક્રીન પર સમાય નહીં ત્યારે આ લાઇન અને કૉલમના હેડ તેમની ઉપર જ રહે છે, અને `↑ 2 more` તથા `↓ 1 more` દેખાતાં ન હોય તેવાં એકાઉન્ટ ગણે છે.

## ટૅબ

| ટૅબ | શું બતાવે છે | કી |
| --- | --- | --- |
| Accounts | નંબર, નામ, ઇમેઇલ, 5 કલાકનો, સાપ્તાહિક અને Fable વપરાશ અને દરેકના રીસેટ સુધીનો સમય, છેલ્લો ઉપયોગ, ગ્રુપ; `✔` ડિફૉલ્ટ, `▸` આ ફોલ્ડરનું એકાઉન્ટ, `•` ચાલુ (ccam વગર શરૂ થયેલું Claude Code પણ: સાદું `claude`, IDE, બૅકગ્રાઉન્ડ સેશન અને તેમનો daemon), `↻` એકાઉન્ટ પાસે વણવપરાયેલો મર્યાદા રીસેટ છે | નીચે જુઓ |
| Agents | [`ccam agents`](/features/agents) ની યાદી: દરેક એકાઉન્ટનાં બૅકગ્રાઉન્ડ સેશન અને ખુલ્લાં સેશન, તેમની સ્થિતિ, ફોલ્ડર અને શરૂ થયાના સમય સાથે (નીચે જુઓ) | `enter` જોડાવું (`ccam attach` ની જેમ), `x` બંધ કરવું, `r` ફરી લોડ કરવું |
| Groups | દરેક ગ્રુપ, તે શું શેર કરે છે અને તેનાં એકાઉન્ટ, તથા કોઈ ગ્રુપમાં ન હોય તેવાં એકાઉન્ટ | `enter` ફેરફાર, `n` નવું ગ્રુપ, `e` નામ બદલવું, `x` દૂર કરવું |
| Folders | [`ccam folder`](/features/folder) ના નિયમો, અને તમે symbolic link દ્વારા ફોલ્ડરમાં આવ્યા હો તો પણ અહીં લાગુ પડતો નિયમ (નવા નિયમો લિંક ઉકેલીને સેવ થાય છે) | `n` અહીં એકાઉન્ટ વાપરવું, `enter` બદલવું, `x` દૂર કરવું |
| Extensions | [`ccam ext`](/features/ext) જે બતાવે છે તે: દરેક એક્સટેન્શન એક જ વાર, તે જે ગ્રુપમાંથી આવે છે તેની સાથે; `off:` પછી એ એકાઉન્ટ જેમાં plugin ચાલુ નથી; એકાઉન્ટના પોતાના સર્વર જે ફક્ત આ ફોલ્ડરમાં લાગુ પડે છે; `This folder's project`; અને કોઈ એકાઉન્ટની ન હોય તેવી સમસ્યાઓ | `r` ફરી લોડ કરવું |
| Sign-ins | દરેક એકાઉન્ટે હજી જે MCP સર્વરમાં સાઇન ઇન કરવાનું બાકી છે તે, સાઇન-ઇનની લિંક અને તેની સ્થિતિ સાથે (નીચે જુઓ) | `enter` લિંક ખોલવી, `o` રાહ જોતી બધી લિંક ખોલવી, `p` redirect URL પેસ્ટ કરવું, `x` છોડી દેવું, `r` ફરી તપાસવું |
| Health | [`ccam doctor`](/features/doctor) નાં તારણ, દરેક એકાઉન્ટનું એક બૉક્સ (નીચે જુઓ) | `f` પસંદ કરેલું બૉક્સ સુધારવું, `F` બધું સુધારવું (`doctor --fix`), `↑`/`↓` બૉક્સ વચ્ચે ખસવું |
| Settings | [પ્રાથમિકતાઓ](/docs/account-selection#priority) ચાલુ છે કે નહીં, એકાઉન્ટ [વપરાશ પ્રમાણે કેવી રીતે પસંદ થાય છે](/docs/account-selection#choosing-by-usage) અને [`auto_switch`](/features/auto-switch) ચાલુ છે કે નહીં (નીચે જુઓ) | `↑`/`↓` ખસવું, `enter` ચાલુ કે બંધ કરવું, કે પસંદ કરવું |

`←`/`→` કે `Tab` થી ટૅબ બદલાય છે, અને `?` હાલના ટૅબની બધી કી બતાવે છે. `r` ટૂંકી કૅશને બાજુએ મૂકીને વપરાશ ફરી મેળવે છે, મુદત પૂરી થયેલા access token રિન્યૂ કરે છે અને Agents, Extensions, Sign-ins તથા Health ટૅબ ફરી લોડ કરે છે. `q` કે `Esc` થી બહાર નીકળાય છે. રિન્યૂ કરવાની request પહેલેથી મોકલાઈ ગઈ હોય, તો બહાર નીકળતાં કે કોઈ એકાઉન્ટ શરૂ કરતાં પહેલાં ccam તેના જવાબની રાહ જુએ છે: સર્વરે refresh token બદલી નાખ્યો હોઈ શકે, અને નવું લૉગિન ફક્ત એ જવાબમાં જ હોય છે.

## Accounts ટૅબની કી

| કી | શું કરે છે |
| --- | --- |
| `Enter` | પસંદ કરેલા એકાઉન્ટ તરીકે Claude Code શરૂ કરે છે |
| `1`–`9` | એ નંબરના એકાઉન્ટ પર જાય છે; 12 માટે `1` `2` ઝડપથી ટાઇપ કરો. Claude Code ફક્ત `Enter` થી શરૂ થાય છે |
| `↑`/`↓`, `k`/`j` | ઉપર-નીચે ખસે છે |
| `n` | [`ccam next --auto`](/features/next) જે એકાઉન્ટ પસંદ કરે તે શરૂ કરે છે ([કેવી રીતે](/docs/account-selection#choosing-by-usage)) |
| `o` | ઓપ્શન સાથે શરૂ કરે છે: `--continue`, `--resume`, બીજા આર્ગ્યુમેન્ટ કે dry run |
| `u` | વપરાશની વિગતો: 5 કલાકની, સાપ્તાહિક અને મૉડલની વિન્ડો તેમના રીસેટ સાથે, એકાઉન્ટ પાસે વણવપરાયેલો મર્યાદા રીસેટ છે કે નહીં, અને આંકડા ક્યાંથી આવે છે |
| `a` | એકાઉન્ટ ઉમેરે છે (નીચે વર્ણવેલો વિઝાર્ડ) |
| `l` | ફરી લૉગિન કરે છે |
| `s` | એકાઉન્ટનાં ગ્રુપ પસંદ કરે છે |
| `d` | તેને ડિફૉલ્ટ એકાઉન્ટ બનાવે છે |
| `f` | તેને હાલના ફોલ્ડરમાં વાપરે છે |
| `e` | તેનું નામ બદલે છે |
| `c` | તેનો શૉર્ટકટ કમાન્ડ સેટ કરે છે કે દૂર કરે છે |
| `p` | તેની [પ્રાથમિકતા](/docs/account-selection#priority) સેટ કરે છે: 1 કે વધુ, નાનો નંબર પહેલાં વપરાય છે; ખાલી એટલે પ્રાથમિકતા નહીં. પ્રાથમિકતાઓ ફક્ત ત્યારે જ ગણાય છે જ્યારે તે [Settings ટૅબ](#the-settings-tab) માં ચાલુ કરેલી હોય |
| `x` | તેને દૂર કરે છે (પહેલાં પૂછે છે, અને No પસંદ કરેલું હોય છે) |

## Health ટૅબ

Health ટૅબ ખોલો ત્યારે તે [`ccam doctor`](/features/doctor) ની તપાસ ચલાવે છે અને એના જેવું જ દૃશ્ય બતાવે છે: પહેલી લાઇનમાં દરેક એકાઉન્ટની એક નિશાની, અને પછી દરેક એકાઉન્ટનું એક બૉક્સ. બૉક્સની દરેક હરોળમાં તપાસેલો એક વિષય હોય છે, સૌથી પહેલાં `Folder`, `Login` અને `Share links`. દરેક હરોળ પર નિશાની હોય છે: `✔` બરાબર, `ℹ` માહિતી, `⚠` ચેતવણી અને `✘` ભૂલ. એટલે કયા એકાઉન્ટમાં અને ક્યાં સમસ્યા છે તે તરત દેખાઈ જાય છે. કોઈ એકાઉન્ટનાં ન હોય તેવાં તારણ `General` બૉક્સમાં જાય છે.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` થી એક બૉક્સથી બીજા બૉક્સ પર જવાય છે, અને પસંદ કરેલા બૉક્સની કિનારી accent રંગની હોય છે. `f` ફક્ત પસંદ કરેલું બૉક્સ સુધારે છે, બરાબર `ccam doctor --fix` ની રીતે: એકાઉન્ટના બૉક્સ પર ફક્ત એ એકાઉન્ટ, અને `General` બૉક્સ પર કોઈ એકાઉન્ટનાં ન હોય તેવાં તારણ (plugin પાથ અને શૉર્ટકટ). બાકીનાં એકાઉન્ટ ફક્ત ફરી તપાસાય છે. સુધારતાં પહેલાં તે પૂછે છે (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``). જે બૉક્સમાં સુધારવા જેવું કંઈ ન હોય, ત્યાં ફક્ત `nothing to repair in <name>` દેખાય છે. `ccam doctor --fix` ની જેમ `F` બધું એકસાથે સુધારે છે, અને `r` ફરી તપાસે છે.

## Agents ટૅબ

Agents ટૅબમાં [`ccam agents`](/features/agents) જે છાપે છે તે દેખાય છે: દરેક એકાઉન્ટનાં બૅકગ્રાઉન્ડ સેશન અને ખુલ્લાં સેશન, અને દરેક સેશન કયા એકાઉન્ટનું છે. ટૅબ પહેલી વાર ખોલો ત્યારે, `r` દબાવો ત્યારે, કોઈ સેશન બંધ કર્યા પછી અને કૉન્ફિગ બદલાયા પછી, ડેશબોર્ડ બધાં એકાઉન્ટના Claude Code ને એકસાથે પૂછે છે (`claude agents --json`, દરેક માટે 15 સેકન્ડનો timeout). બધાંનો જવાબ ન આવે ત્યાં સુધી `Asking every account's Claude Code for its sessions…` દેખાય છે.

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`ccam agents` ની જેમ જ `State` માં બૅકગ્રાઉન્ડ સેશનની સ્થિતિ અને તેની process શું કરી રહી છે તે હોય છે, અને interactive સેશન માટે `open`. કોઈ એકાઉન્ટને પૂછી ન શકાય, તો યાદીની નીચે `✘` વાળી લાઇનમાં Claude Code નો જવાબ દેખાય છે, જેમ કે ઉપર agent view બંધ હોય તેવા `lab` માટે. પૂરાં થયેલાં બૅકગ્રાઉન્ડ સેશન યાદીમાં આવતાં નથી (`ccam agents --all` તેમને પણ બતાવે છે). બધાં એકાઉન્ટ જવાબ આપે અને કોઈની પાસે સેશન ન હોય, તો ટૅબ પર ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` લખેલું આવે છે. સાંકડા ટર્મિનલ પર ટૅબ પહેલાં `Started`, પછી `Name` અને પછી `Folder` કૉલમ છોડી દે છે, અને લાંબા ફોલ્ડર પાથ ડાબી બાજુથી ટૂંકા કરે છે.

બૅકગ્રાઉન્ડ સેશન પર `Enter` દબાવો તો ડેશબોર્ડ બંધ થાય છે અને એ સેશન આ જ ટર્મિનલમાં તેના એકાઉન્ટ તરીકે ખૂલે છે, જેમ `ccam attach <id>` કરે છે. ડેશબોર્ડ પાછું આવતું નથી (Claude Code માં `←` તેના agent view પર અને `Ctrl+Z` શેલ પર લઈ જાય છે). ખુલ્લા સેશનનું કોઈ ID હોતું નથી, તેથી તેના પર `Enter` અને `x` ફક્ત એટલું કહે છે કે આ માટે બૅકગ્રાઉન્ડ સેશન જોઈએ. `x` પહેલાં પૂછે છે, અને `No, keep it` પસંદ કરેલું હોય છે: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` હા કહો તો ccam એ એકાઉન્ટ તરીકે `claude stop <id>` ચલાવે છે, પછી ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` બતાવે છે કે બંધ ન થઈ શક્યું તેનું કારણ કહે છે, અને યાદી ફરી વાંચે છે.

## Sign-ins ટૅબ

દરેક એકાઉન્ટ MCP સર્વરમાં પોતાનું અલગ સાઇન-ઇન રાખે છે, એટલે જે સર્વર પાંચ એકાઉન્ટ લોડ કરે છે તેને પાંચ સાઇન-ઇન જોઈએ. Sign-ins ટૅબ એ બધાં એક જ સ્ક્રીન પર બતાવે છે અને તમારા માટે શરૂ પણ કરી આપે છે. ટૅબ ખોલો ત્યારે અને `r` દબાવો ત્યારે ccam હાલના ફોલ્ડરમાં બધાં એકાઉન્ટથી એકસાથે `claude mcp list` ચલાવે છે, દરેક માટે 60 સેકન્ડનો timeout, અને તે જે સર્વરને `Needs authentication` બતાવે તે રાખે છે: એકાઉન્ટના પોતાના સર્વર, ફોલ્ડરના મંજૂર કરેલા પ્રોજેક્ટ સર્વર, plugin ના સર્વર અને claude.ai connectors. જે સર્વર એકાઉન્ટને ફક્ત ડિફૉલ્ટ `mcp_strategy = "flag"` વાળા કોઈ ગ્રુપમાંથી મળે છે તે યાદીમાં આવતા નથી, કારણ કે ccam એ સર્વર Claude Code ને ફક્ત સેશન લૉન્ચ કરતી વખતે આપે છે, અને `claude mcp list` તથા `claude mcp login` તેમને જોતા નથી. ગ્રુપના જે સર્વર એકાઉન્ટની `.claude.json` માં કૉપિ થાય છે, `mcp_strategy = "sync"` સાથે કે Remote Control માટે, તે યાદીમાં આવે છે ([MCP શેર કરવું](/features/mcp#how-it-works)).

જેમ જેમ એકાઉન્ટ જવાબ આપે તેમ તેમ `Checking 3 accounts…` ની નીચે હરોળો આવતી જાય છે. બધાં એકાઉન્ટનો જવાબ આવી જાય પછી ccam દરેક હરોળ માટે એ જ એકાઉન્ટથી `claude mcp login <server> --no-browser` ચલાવે છે, એક સાથે છ; બાકીની હરોળોમાં જગ્યા ખાલી થાય ત્યાં સુધી `queued` દેખાય છે.

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

દરેક લિંક ટર્મિનલની hyperlink છે, જે મોટા ભાગનાં ટર્મિનલ Ctrl+click કે Cmd+click થી ખોલે છે. `Enter` પસંદ કરેલી લિંક બ્રાઉઝરમાં ખોલે છે, અને `o` પહેલાં પૂછે છે, પછી રાહ જોતી બધી લિંક ખોલે છે; ccam જાતે બ્રાઉઝરમાં કોઈ ટૅબ ખોલતું નથી. Claude Code બ્રાઉઝર માટે પાંચ મિનિટ રાહ જુએ છે, અને સ્થિતિવાળી જગ્યામાં એ સમય ઊલટો ગણાય છે. સમય પૂરો થાય ત્યારે ccam સાઇન-ઇન ફરી શરૂ કરે છે અને હરોળને નવી લિંક મળે છે; ડેશબોર્ડ ખુલ્લું રહે ત્યાં સુધી આમ ચાલતું રહે છે.

બ્રાઉઝરમાં મંજૂરી આપ્યા પછી હરોળ `✓ signed in` થઈ જાય છે. ccam આ વાત એકાઉન્ટે સેવ કરેલા ટોકન પરથી જાણે છે, લૉગિન કેવી રીતે પૂરું થયું તેના પરથી નહીં. લૉગિન શરૂઆતમાં જ સર્વરનું હાલનું ટોકન રદ કરે છે, એટલે ccam ફક્ત એવા સર્વર માટે લૉગિન શરૂ કરે છે જેનું ટોકન એકાઉન્ટ પાસે નથી, અને દરેક વખતે શરૂ કરતાં બરાબર પહેલાં આ ફરી તપાસે છે; એકાઉન્ટનાં સાઇન-ઇન વાંચી ન શકાય તો તેને બદલે હરોળ નિષ્ફળ જાય છે. ccam કોઈ લૉગિન શરૂ કરે તે પહેલાં જ જે સર્વરનું ટોકન એકાઉન્ટ પાસે હોય, જેમ કે ટોકન સેવ થયા પછી સર્વરનું સરનામું બદલાયું હોય ત્યારે, તેને કોઈ લિંક મળતી નથી: તેની હરોળમાં `has a token already; sign in again with /mcp in Claude Code` લખેલું આવે છે.

નિષ્ફળ હરોળમાં `✗` અને કારણ જણાવતી એક લાઇન દેખાય છે. દરેક પોતાની શરૂઆતથી અઢી મિનિટની અંદર આવ્યો હોય એવા સળંગ ત્રણ timeout થાય, તો પણ હરોળ આ જ રીતે પૂરી થાય છે. `x` કોઈ સાઇન-ઇનને આગલી તપાસ સુધી છોડી દે છે, અને `r` બધાં એકાઉન્ટ ફરી તપાસે છે અને નિષ્ફળ થયેલી તથા છોડેલી હરોળો ફરી શરૂ કરે છે.

claude.ai connector Claude એકાઉન્ટ સાથે આવે છે, એટલે જે એકાઉન્ટ ખરેખર એક જ Claude એકાઉન્ટ છે તેમની connector ની હરોળ એક જ હોય છે. તેની લિંક એ જ claude.ai એકાઉન્ટમાં સાઇન ઇન કરાવે છે જેમાં એ ઘડીએ બ્રાઉઝર સાઇન ઇન થયેલું હોય, એટલે હરોળ કહે છે કે કયું એકાઉન્ટ વાપરવું (`sign in to claude.ai as me@work.example first`), અને `o` connectors ની લિંક ખોલતું નથી: દરેક લિંક `Enter` થી ખોલો. connector નું સાઇન-ઇન પૂરું થયું કે નહીં તે ccam જોઈ શકતું નથી. `Enter` થી લિંક ખૂલે પછી સ્થિતિ `open link` થી `opened` થાય છે, સાઇન ઇન થઈ ગયેલું connector આગલી તપાસમાં યાદીમાં આવતું નથી, અને Claude Code ની આગલી શરૂઆતથી એ connector કામ કરે છે.

જે મશીન પર તમે SSH થી પહોંચો છો, ત્યાં બ્રાઉઝર બીજા કમ્પ્યુટર પર ચાલે છે. મંજૂરી આપ્યા પછી બ્રાઉઝર `http://localhost:…/callback?code=…&state=…` જેવા સરનામે જાય છે જે ખૂલતું નથી, અને ટૅબમાં `On a remote machine, press p and paste the address from the browser after approving.` દેખાય છે. `p` એ સરનામું લઈને રાહ જોતા લૉગિનને આપે છે. ccam પહેલાં તપાસે છે કે સરનામું પસંદ કરેલી હરોળની હાલની લિંકનું જ છે, અને બીજી હરોળનું કે મુદત પૂરી થયેલી લિંકનું સરનામું `this redirect URL belongs to another sign-in or an expired link` કહીને નકારે છે. connector માટે પેસ્ટ કરવા જેવું કોઈ સરનામું હોતું નથી.

તમે બીજાં ટૅબ જોતા હો ત્યારે પણ સાઇન-ઇન ચાલુ રહે છે. ડેશબોર્ડ બંધ થાય ત્યારે તે અટકી જાય છે, એકાઉન્ટ ઉમેરવા કે લૉગિન કરવા માટે ડેશબોર્ડ ટર્મિનલ સોંપે ત્યારે પણ. જે એકાઉન્ટ તપાસી ન શકાયું તેના માટે યાદીની નીચે એક લાઇન આવે છે, જેમ કે `could not check: claude mcp list did not finish within 1m0s`. ક્યાંય સાઇન-ઇનની જરૂર ન હોય ત્યારે ટૅબમાં `Every account is signed in to every MCP server it loads.` દેખાય છે.

## Settings ટૅબ

Settings ટૅબમાં એવી પસંદગીઓ છે જે કોઈ એક એકાઉન્ટને નહીં, બધાં એકાઉન્ટને લાગુ પડે છે. `↑`/`↓` તેની છ હરોળ વચ્ચે ખસે છે અને `Enter` cursor નીચેની હરોળ બદલે છે. દરેક ફેરફાર તરત `config.toml` માં સેવ થાય છે, અને સ્ટેટસ લાઇન કહે છે કે શું બદલાયું.

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` `use_priority` ને ચાલુ કે બંધ કરે છે. એકાઉન્ટનો નંબર તમે Accounts ટૅબમાં `p` થી સેટ કરો છો, અને એ નંબર ફક્ત ત્યારે જ ગણાય છે જ્યારે આ ચાલુ હોય ([પ્રાથમિકતા](/docs/account-selection#priority)). સ્ટેટસ લાઇન `priority is on: the lowest number with room goes first` કે `priority is off: accounts are chosen by usage alone` કહે છે.
- `Choose accounts by` હેઠળની ચાર હરોળ [વ્યૂહરચનાઓ](/docs/account-selection#choosing-by-usage) છે, અને જેના પર નિશાની હોય તે હાલમાં વપરાય છે. બીજી હરોળ પર `Enter` દબાવો તો તે પસંદ થાય છે અને `auto_strategy` તરીકે સેવ થાય છે: `Most room now` એટલે `headroom`, `Weekly reset soonest` એટલે `expiring-weekly`, `5-hour reset soonest` એટલે `expiring` અને `Even weekly use` એટલે `balance`. `headroom` ડિફૉલ્ટ હોવાથી `Most room now` પસંદ કરો તો ફાઇલમાંથી `auto_strategy` દૂર થાય છે. સ્ટેટસ લાઇન, ઉદાહરણ તરીકે, `accounts are now chosen by weekly reset soonest (expiring-weekly)` કહે છે. નિશાનીવાળી હરોળ પર `Enter` કંઈ લખતું નથી. `config.toml` માં ccam ને ન ઓળખાતું `auto_strategy` હોય, તો કોઈ હરોળ પર નિશાની હોતી નથી, અને કોઈ પણ હરોળ પસંદ કરો તો તે તેને બદલી નાખે છે.
- `auto_switch` એ જ નામનું સેટિંગ ચાલુ કે બંધ કરે છે (Linux અને macOS). `Enter` તેને તરત બંધ કરે છે. ચાલુ કરતાં પહેલાં પૂછે છે, કારણ કે તે તમારાં સેશન એક એકાઉન્ટથી બીજામાં ખસેડે છે, અને એ Anthropic ની શરતો સાથે બંધબેસે છે કે નહીં તે તમારે નક્કી કરવાનું છે ([વિગતો](/features/auto-switch#anthropic-s-terms)). ત્યાર પછી શરૂ થતાં સેશનમાં તે લાગુ પડે છે. Windows આ સેટિંગને અવગણે છે: હરોળ ઝાંખી દેખાય છે અને `ignored on Windows` કહે છે, અને `Enter` એ જ કહે છે અને કંઈ સેવ કરતું નથી.

## ગ્રુપ બદલવાં

Groups ટૅબ પર `Enter` દબાવવાથી editor ખૂલે છે: ડાબી બાજુ આઇટમ, જમણી બાજુ એકાઉન્ટ. `Tab` થી બાજુ બદલાય છે અને `Space` થી પસંદગી ચાલુ-બંધ થાય છે. કોઈ એકાઉન્ટને જે આઇટમ પહેલેથી બીજા ગ્રુપમાંથી મળતી હોય, તે કારણ સાથે ઝાંખી દેખાય છે. જે એકાઉન્ટને કોઈ આઇટમ બે વાર મળે, તે એકાઉન્ટ પણ એ જ રીતે ઝાંખું દેખાય છે, કારણ કે દરેક આઇટમ ફક્ત એક જ ગ્રુપમાંથી આવી શકે. `Enter` યોજના બતાવે છે:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

કોઈ ફાઇલ ગ્રુપની નકલથી જુદી હોય, તો ccam પહેલાં પૂછે છે કે શું કરવું (ગ્રુપની રાખવી, મારી વાપરવી કે બંને ભેગી કરવી). પછી ફેરફાર બૅકગ્રાઉન્ડમાં [`ccam group`](/features/share) ના જ કોડથી ચાલે છે: પહેલાં કૉન્ફિગ સેવ થાય છે, પછી દરેક એકાઉન્ટનો ડેટા ક્રમસર ખસે છે અને મૂળ ફાઇલો `.ccam-backup/` માં જાય છે. MCP શેરિંગ છોડતું એકાઉન્ટ ગ્રુપના સર્વર પોતાની `.claude.json` માં રાખે છે.

જે ફેરફારથી ચાલતા એકાઉન્ટનો ડેટા ખસે, તેને ccam એકાઉન્ટના નામ સાથે નકારે છે, ભલે એ એકાઉન્ટ યોજના ખુલ્લી હતી ત્યારે જ શરૂ થયું હોય. ccam ની બીજી process એ વચ્ચે ગ્રુપ બદલી નાખ્યાં હોય અને યોજના જૂની પડી ગઈ હોય, તો તે પણ `the groups changed while this plan waited; nothing was moved, make the change again` સાથે નકારાય છે. ccam ની બીજી process ગ્રુપ બદલતી હોય ત્યારે નવો ફેરફાર, નામ બદલવાનું કે દૂર કરવાનું શરૂ કરો તો `another ccam process is changing the groups right now` દેખાય છે. કોઈ ફેરફાર અધવચ્ચે અટક્યો હોય, તો Health ટૅબ પર `F` (કે `ccam doctor --fix`) તેને પૂરો ન કરે ત્યાં સુધી આ કામ રાહ જુએ છે.

## એકાઉન્ટ ઉમેરવું

`a` એ જ વિઝાર્ડ ખોલે છે જે ટર્મિનલમાં `ccam add` પણ વાપરે છે:

1. એકાઉન્ટનું નામ.
2. સાઇન ઇન કેવી રીતે કરવું: હમણાં Claude subscription થી (બ્રાઉઝરમાં), [API key](/features/api) થી, કે પછીથી Claude subscription થી.
3. API key માટે: દરેક લૉન્ચ વખતે ccam key ક્યાંથી વાંચે (`env:NAME` કે `command:COMMAND`), endpoint, key કેવી રીતે મોકલાય અને કયું મૉડલ.
4. કયાં ગ્રુપમાં જોડાવું; `default` પહેલેથી પસંદ કરેલું હોય છે (હજી કોઈ ગ્રુપ ન હોય તો અહીં નક્કી થાય છે કે `default` ગ્રુપ શું શેર કરશે).
5. જોઈતો હોય તો શૉર્ટકટ કમાન્ડ.
6. પુષ્ટિ માટે સારાંશ.

`Esc` એક પગલું પાછળ લઈ જાય છે, અને પહેલા પગલે વિઝાર્ડ બંધ કરે છે.

## એકાઉન્ટ દૂર કરવું

`x` કંઈ પણ થાય તે પહેલાં No પસંદ કરેલું રાખીને પૂછે છે, અને દૂર કરવાથી શું થશે તે કહે છે: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` API key એકાઉન્ટમાં રદ કરવા જેવું કોઈ લૉગિન હોતું નથી, અને બીજા એકાઉન્ટમાં એ જ લૉગિન હોય તો એકાઉન્ટ લૉગઆઉટ થતું નથી. ઇમ્પોર્ટ કરેલું એકાઉન્ટ પોતાનું ફોલ્ડર જાળવે છે: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## રંગો

રંગો Claude Code ના ટર્મિનલ UI માં દરેક રંગની ભૂમિકા પ્રમાણે છે, એટલે ccam તેની બાજુમાં અજાણ્યું લાગતું નથી. ગ્રુપના નામનો રંગ એ નામ પરથી નક્કી થાય છે. ccam ટર્મિનલને તેનો બૅકગ્રાઉન્ડ રંગ પૂછે છે અને લાઇટ કે ડાર્ક થીમ પસંદ કરે છે. થીમ જાતે નક્કી કરવી હોય તો `config.toml` ની શરૂઆતમાં, પહેલા `[[group]]`, `[[profile]]` કે `[[folder]]` ની ઉપર લખો:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

`-daltonized` થીમ લાલ-લીલી રંગઅંધતા માટે છે, અને `-ansi` થીમ ટર્મિનલના પોતાના 16 રંગ વાપરે છે. `NO_COLOR` રંગ બંધ કરે છે.

## ~/.claude માં ઉમેરાયેલું કૉપિ કરવું

કેટલાંક ટૂલ પોતાનાં skill, plugin, hook કે MCP સર્વર `~/.claude` અને `~/.claude.json` માં ઇન્સ્ટૉલ કરે છે; સાદું `claude` તે વાંચે છે, પણ ccam ના એકાઉન્ટ વાંચતાં નથી. ડેશબોર્ડ ખૂલે ત્યારે દર વખતે ccam બૅકગ્રાઉન્ડમાં એ ફાઇલોને છેલ્લી વખતે જે જોયું હતું તેની સાથે સરખાવે છે. એકાઉન્ટ સુધી પહોંચે એવું કંઈ નવું હોય, તો બીજો કોઈ ડાયલૉગ ખુલ્લો ન હોય ત્યારે તે એક વાર પૂછે છે:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` તેમને કૉપિ કરે છે. દરેક આઇટમ તેને શેર કરતા ગ્રુપમાં જાય છે, જેથી તેના બધા સભ્યોને તે એક વાર મળે, અને જે એકાઉન્ટને એ આઇટમ કોઈ ગ્રુપમાંથી મળતી નથી તેના ફોલ્ડરમાં પણ જાય છે. સ્ટેટસ લાઇન કહે છે કે કયાં એકાઉન્ટને તે મળ્યું.
- `2` `~/.claude` માં અત્યારે જે છે તેની નોંધ રાખે છે અને કંઈ કૉપિ કરતું નથી: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` ડાયલૉગ બંધ કરે છે અને કંઈ નોંધતું નથી, તેથી આગલું ડેશબોર્ડ ફરી પૂછે છે.

પહેલી વાર ccam પાસે હજી કોઈ રેકોર્ડ હોતો નથી, તેથી ડાયલૉગનું શીર્ષક `Copy from ~/.claude` હોય છે અને તેમાં `~/.claude` માં જે છે પણ એકાઉન્ટમાં નથી તે બધું દેખાય છે. કંઈ બદલાવાનું ન હોય, તો ડેશબોર્ડ કંઈ પૂછતું નથી.

તે શું કૉપિ કરે છે: `settings.json`, `keybindings.json`, `CLAUDE.md`, ફોલ્ડર `agents`, `commands`, `skills`, `plugins`, `output-styles` અને `rules`, અને `~/.claude.json` ના user MCP સર્વર: એટલે જે આઇટમ [ગ્રુપ](/features/share) શેર કરી શકે છે, વાતચીતના ઇતિહાસ વગર. `~/.claude` માંથી જે કાઢી નાખ્યું હોય તે તે કાઢી નાખતું નથી, અને `hooks/`, `skills/synced/` તથા લૉગિન ટોકન તે છોડી દે છે.

- એકાઉન્ટે બદલેલી ફાઇલ જેમ છે તેમ રહે છે. ccam ફાઇલ ફક્ત ત્યારે જ બદલે છે જ્યારે એકાઉન્ટમાંની તેની કૉપિ હજી એ જ હોય જે ccam એ છેલ્લે `~/.claude` માં જોઈ હતી; નહીં તો સ્ટેટસ લાઇન `1 file differs in the accounts and stays as it is` સાથે પૂરી થાય છે. `settings.json` અને `keybindings.json` તેને બદલે મર્જ થાય છે: નવી key ઉમેરાય છે અને એકાઉન્ટનાં પોતાનાં મૂલ્ય જ રહે છે. plugin રજિસ્ટ્રીમાંના પાથ ગ્રુપ કે એકાઉન્ટના ફોલ્ડર તરફ વાળવામાં આવે છે.
- plugin marketplace (`plugins/marketplaces/<name>`) એક જ checkout છે, તેથી ccam તેને આખું અપડેટ કરે છે કે બિલકુલ નહીં: ફક્ત ત્યારે જ જ્યારે એકાઉન્ટ પાસે તે આખું હજી એવું જ હોય જેવું ccam એ છેલ્લે `~/.claude` માં જોયું હતું. એકાઉન્ટે તેની કોઈ પણ ફાઇલ બદલી હોય, તો આખું marketplace એકાઉન્ટ પાસે છે તેમ જ રહે છે; ccam એ પહેલાં જોયેલું કોઈ marketplace એકાઉન્ટ પાસે ન હોય, તો તેનું કંઈ કૉપિ થતું નથી. `~/.claude` માં નવું marketplace દરેક એકાઉન્ટને મળે છે.
- જે ફાઇલ બદલાય કે મર્જ થાય, તેને પહેલાં તે ગ્રુપ કે એકાઉન્ટના ફોલ્ડરમાં `.ccam-backup/<time>/` માં કૉપિ કરી લેવાય છે.
- ચાલતા એકાઉન્ટની `.claude.json` ત્યારે લખાતી નથી જ્યારે Claude Code પણ તેમાં લખતું હોઈ શકે: તેના MCP સર્વર રાહ જુએ છે, સ્ટેટસ લાઇન `MCP servers wait until no session runs in side` કહે છે, અને સેશન પૂરું થયા પછીનું આગલું ડેશબોર્ડ ફરી પૂછે છે.
- `~/.claude` અને `~/.claude.json` ફક્ત વંચાય છે. ccam પોતાનો રેકોર્ડ `~/.local/state/ccam/claude-home.json` માં રાખે છે.

## સલામતી અને ખાસ કિસ્સા

- ડેશબોર્ડ કમાન્ડ જેવાં જ functions વાપરે છે, એટલે બધા નિયમો અહીં પણ લાગુ પડે છે: ડેટા ખસે તે પહેલાં યોજના, ચાલતાં એકાઉન્ટ માટે ઇનકાર, બૅકઅપ, અને કદી એકાઉન્ટની બહાર ન જતા લૉગિન ટોકન.
- ડેશબોર્ડમાં dry run નથી: નામ વગરનું `ccam --dry-run` આ ફોલ્ડરનું એકાઉન્ટ કેવી રીતે શરૂ થશે તે છાપે છે, અને એકાઉન્ટ પર `o` દબાવવાથી ફક્ત એ એક લૉન્ચનો dry run કરી શકાય છે.
- Claude Code શરૂ થાય કે લૉગિન ખૂલે તે પહેલાં ટર્મિનલ તેની મૂળ સ્થિતિમાં આવી જાય છે.
- dialog માટે સ્ક્રીન નાની પડે તો પહેલાં ટૅબની હરોળો છુપાય છે, અને લાંબી લાઇન બીજી લાઇનમાં જવાને બદલે `…` સાથે કપાય છે. સ્ક્રીનની ઊંચાઈ ઓછી હોય તો પછી ખાલી લાઇનો અને ટૅબનું વર્ણન છુપાય છે, જેથી કીની સૂચનાવાળી લાઇન દેખાતી રહે. 40 કૉલમ કે 8 હરોળથી નાની સ્ક્રીન પર ડેશબોર્ડ ફક્ત `Too small: ccam needs 40x8 (now 36x7)` બતાવે છે.
- ફેરફાર, દૂર કરવાનું, અપડેટ કે સમારકામ ચાલતું હોય ત્યારે `Ctrl+C` દબાવો તો ccam એ કામ પૂરું થવાની રાહ જુએ છે, અને સ્ટેટસ લાઇનમાં `ccam quits when it is done.` દેખાય છે.
- `U` વડે ccam અપડેટ થઈ જાય પછી, એકાઉન્ટ ઉમેરીને કે લૉગિન કરીને ડેશબોર્ડ પાછું આવે ત્યારે અપડેટની ઑફર ફરી દેખાતી નથી.

## સંબંધિત

- [એકાઉન્ટ વચ્ચે શેરિંગ](/features/share)
- [એકાઉન્ટ સ્વિચ કરવું](/features/launch)
- [એકાઉન્ટ ઉમેરવાં](/features/accounts)
- [દરેક એકાઉન્ટનો વપરાશ](/features/usage)
