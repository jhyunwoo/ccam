---
title: "Dashboard"
description: "A terminal, ccam yana buɗe dashboard mai cike allo: asusai, rukunoni, ƙa'idodin foldoji, extensions da dubawa. Kowane canji yana fara nuna shirinsa."
updated: 2026-12-22
order: 10
translation: machine
sourceHash: "0d72b4ad7953"
---

Idan ka gudanar da `ccam` ba tare da arguments ba, kuma standard input da output terminal ne, yana buɗe dashboard mai cike allo. In ba haka ba, sai ya buga jerin `ccam list`. Dashboard yana nuna kowane asusu tare da amfaninsa da rukunoninsa, kuma yana yin abin da umarnan ke yi: fara asusu, ƙara asusu, shiga, canza rukunoni, saita ƙa'idodin foldoji, lissafa zaman bayan fage, dubawa da gyarawa. Idan ka fara asusu, ko ka haɗa da zaman bayan fage, dashboard yana rufewa. Idan kuwa ka ƙara asusu ko ka shiga, dashboard yana miƙa terminal ɗin na ɗan lokaci, sannan ya dawo.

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

Layin da ke ƙarƙashin sunayen shafuka yana bayyana a jimla ɗaya abin da shafin da kake ciki yake yi. A terminal mai faɗi, shafin Accounts yana kuma nuna imel ɗin kowane asusu. Idan terminal ɗin ya kai faɗin kusan ginshiƙi 100 ko fiye, ƙarshen layin shafuka yana nuna a kowane shafi ko [`auto_switch`](/features/auto-switch) yana kunne (Linux da macOS; Windows yana watsi da shi); [shafin Settings](#the-settings-tab) yana kunna ko kashe shi. Idan yana kunne, shafin Health yana lissafa abin da ya rage masa kafin ya yi aiki: Claude Code 2.1.214 ko sabo, da plugin ɗin ccam a kunne a kowane asusu da ke shiga da tsarin biyan kuɗi na Claude. Muddin [fifiko](/docs/account-selection#priority) yana kunne, layin shafuka yana kuma nuna `priority on` idan akwai sarari, kuma shafin Accounts yana ƙara ginshiƙin `Prio` (`-` idan babu). Idan ana zaɓar asusai da [dabara](/docs/account-selection#choosing-by-usage) wadda ba tsoho ba, layin shafuka yana ambaton ta idan akwai sarari: `by weekly reset`, `by 5-hour reset` ko `by balance`. Terminal mai kunkuntar faɗi yana fara cire `priority on`, sannan dabarar.

Duk lokacin da dashboard ya buɗe, yana tambayar GitHub a bayan fage ko akwai sabon sakin ccam. Firam na farko ba ya jiran amsar, kuma idan ba ka da intanet, ba ya nuna komai. Idan akwai sabon saki, layin da ke ƙarƙashin taken yana ba ka shawarar girka shi:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` yana fara tambaya, sannan ya sabunta ccam kamar yadda [`ccam update`](/features/update) ke yi: yana duba sakin da SHA-256 checksums nasa, sannan ya maye gurbin ccam a mataki ɗaya. Dashboard ɗin da kake ciki har yanzu tsohuwar siga ce, don haka ka fita ka sake fara `ccam`. Idan ba za a iya sabuntawa daga nan ba, misali ga ccam da aka girka daga kunshin `.deb`, dashboard yana nuna shawara iri ɗaya da ta `ccam update`, kuma tayin yana nan.

Firam na farko yana zana daga `config.toml` kaɗai, cikin ƙasa da 100 ms nesa ba kusa ba, sannan lambobin amfani suna cika yayin da kowane asusu ke amsawa. Kowace iyaka tana da ginshiƙinta: tagar awa 5, tagar mako ta dukan model, da tagar mako ta Fable kanta. `-` yana nufin asusun ba shi da irin wannan taga. Ginshiƙi yana nuna kashi nawa aka yi amfani da shi da tsawon lokacin da ya rage kafin tagar ta sake saitawa (`1h 40m`, `3d 6h`), kuma lokacin yana ta raguwa muddin dashboard yana buɗe. Idan terminal ɗin ya kai faɗin kusan ginshiƙi 94 ko fiye, dashboard yana kuma zana sanda a gaban kashin. Kashi yana zama rawaya a 80%, ja kuma a 100%. `↻` yana nuna asusun da ke riƙe da sake saitin iyaka da ba a yi amfani da shi ba tukuna; `/limit-reset` na Claude Code zai iya amfani da shi. ccam yana sanin hakan ne kawai daga abin da Claude Code ya ajiye a foldar asusun a karo na ƙarshe da ya yi aiki a can, idan hakan bai wuce kwana uku ba. Saboda haka asusun da babu alamar a kansa mai yiwuwa yana da ɗaya, kuma dashboard ba zai iya sanin guda nawa ne ba. Idan neman amfani ya gaza, dashboard yana nuna lambobin da aka ajiye a dusashe. Tagar da Claude Code ya ce ta cika tana nuna 100% har zuwa sake saitinta.

Asusun da access token ɗinsa ya ƙare, kamar yadda yake faruwa bayan 'yan awanni ba a yi amfani da shi ba, yana fara nuna lambobinsa da aka ajiye a dusashe. A halin yanzu ccam yana sabunta token ɗin, kamar yadda [`ccam usage --refresh`](/features/usage#expired-logins) ke yi, sannan ya nuna lambobi na yanzu. Idan ba a iya sabunta token ɗin ba, lambobin suna nan a dusashe, ko kuma `⚠ token expired` a dusashe idan babu lambobi. A wajen Keychain na macOS, alal misali, ccam ba ya sabunta shigar asusun da ke gudana. Idan foldar wani asusu tana riƙe da shiga iri ɗaya, ccam yana sabunta ta ne kawai idan ka danna `r`, domin sabuntawar tana fitar da ɗayan asusun daga shiga. `⚠ login expired` yana nufin asusun yana buƙatar `ccam login`.

Idan akwai asusai biyu ko fiye, layin da ke sama da teburin yana nuna yawan iyakokin dukan asusai da aka yi amfani da shi: ga kowace taga, matsakaicin kashi na asusan da ke bayar da ita, kuma asusun da ya kai iyakarsa ana ƙidaya shi a 100%. `All accounts (2 of 3)` yana nufin asusu ɗaya ba shi da bayanai (har yanzu yana lodawa, an fitar da shi daga shiga, ko asusun API key ne); Fable yana ƙidaya asusan da ke da tagar Fable kaɗai. A terminal da ya yi ƙasa da faɗin kusan ginshiƙi 75, wannan layin yana nuna kashi ba tare da sanduna ba, kuma ƙasa da kusan ginshiƙi 62 yana farawa da `All (2 of 3)`. Idan asusai ba su dace da allo gaba ɗaya ba, wannan layin da kan ginshiƙai suna zama a sama da su, kuma `↑ 2 more` da `↓ 1 more` suna ƙirga asusan da ba a gani.

## Shafuka

| Shafi | Abin da yake nunawa | Maɓallai |
| --- | --- | --- |
| Accounts | lamba, suna, imel, amfanin awa 5, na mako da na Fable tare da lokacin da ya rage kafin kowane sake saiti, lokacin amfani na ƙarshe, rukunoni; `✔` asusun tsoho, `▸` asusun wannan foldar, `•` yana aiki (har da Claude Code da aka fara ba ta ccam ba: `claude` kai tsaye, IDE, zaman bayan fage da daemon ɗinsu), `↻` yana da sake saitin iyaka da ba a yi amfani da shi ba | a ƙasa |
| Agents | abin da [`ccam agents`](/features/agents) ke lissafawa: zaman bayan fage da zaman da ke buɗe na kowane asusu, tare da yanayinsu, foldarsu da lokacin farawarsu (a ƙasa) | `enter` haɗawa (kamar `ccam attach`), `x` dakatarwa, `r` sake lodawa |
| Groups | kowane rukuni, abin da yake rabawa da asusansa, da asusan da ba sa cikin kowane rukuni | `enter` gyara, `n` sabo, `e` sauya suna, `x` cire |
| Folders | ƙa'idodin [`ccam folder`](/features/folder) da wadda ke aiki a nan, ko da ka iso foldar ta symbolic link (sababbin ƙa'idodi suna ajiye ainihin hanyar foldar, bayan an warware mahaɗai) | `n` yi amfani da asusu a nan, `enter` canza, `x` cire |
| Extensions | abin da [`ccam ext`](/features/ext) ke nunawa: kowane extension sau ɗaya tare da rukunonin da yake fitowa daga cikinsu, `off:` asusan da ba a kunna wani plugin a cikinsu ba, sabobin asusun na kansa da ke aiki a wannan foldar kaɗai, `This folder's project`, da matsalolin da ba na wani asusu ba | `r` sake lodawa |
| Sign-ins | sabobin MCP da kowane asusu bai shiga ba tukuna, tare da mahaɗin shiga da matsayinsa (a ƙasa) | `enter` buɗe mahaɗin, `o` buɗe duk mahaɗan da ke jira, `p` liƙa redirect URL, `x` tsallake, `r` sake dubawa |
| Health | sakamakon [`ccam doctor`](/features/doctor), a akwati ɗaya ga kowane asusu (a ƙasa) | `f` gyara akwatin da aka zaɓa, `F` gyara duka (`doctor --fix`), `↑`/`↓` matsawa tsakanin akwatuna |
| Settings | ko [fifiko](/docs/account-selection#priority) yana kunne, yadda ake [zaɓar asusai bisa amfani](/docs/account-selection#choosing-by-usage), da ko [`auto_switch`](/features/auto-switch) yana kunne (a ƙasa) | `↑`/`↓` matsawa, `enter` kunnawa ko kashewa, ko zaɓa |

`←`/`→` ko `Tab` suna sauya shafi, kuma `?` yana lissafa maɓallan shafin da kake ciki. `r` yana sabunta amfani: sai ya tsallake gajeren cache, ya sabunta access token ɗin da suka ƙare, sannan ya sake loda shafukan Agents, Extensions, Sign-ins da Health. `q` ko `Esc` yana fita. Idan an riga an aika buƙatar sabunta token, fita, ko fara asusu, suna jiran amsar: wataƙila sabar ta riga ta maye gurbin refresh token, kuma amsar ce kaɗai ke ɗauke da bayanan shigar.

## Maɓallai a shafin Accounts

| Maɓalli | Abin da yake yi |
| --- | --- |
| `Enter` | Fara Claude Code da asusun da aka zaɓa |
| `1`–`9` | Matsa kan asusun da ke da wannan lambar; danna `1` `2` da sauri don 12. `Enter` ne kaɗai ke fara asusu |
| `↑`/`↓`, `k`/`j` | Matsawa sama ko ƙasa |
| `n` | Fara asusun da [`ccam next --auto`](/features/next) zai zaɓa ([yadda yake zaɓa](/docs/account-selection#choosing-by-usage)) |
| `o` | Fara da zaɓuɓɓuka: `--continue`, `--resume`, wasu arguments, ko dry run |
| `u` | Cikakken bayanin amfani: tagogin awa 5, na mako da na model tare da lokutan sake saitinsu, ko asusun yana da sake saitin iyaka da ba a yi amfani da shi ba, da kuma inda lambobin suka fito |
| `a` | Ƙara asusu (mataimakin da ke ƙasa) |
| `l` | Sake shiga |
| `s` | Zaɓi rukunonin asusun |
| `d` | Mai da shi asusun tsoho |
| `f` | Yi amfani da shi a foldar da kake ciki |
| `e` | Sauya masa suna |
| `c` | Saita ko cire gajeren umarninsa |
| `p` | Saita [fifikonsa](/docs/account-selection#priority): 1 ko fiye, ƙaramar lamba tana zuwa da farko; ka bar shi babu komai idan babu. Ana ƙirga fifiko ne kawai muddin an kunna shi a [shafin Settings](#the-settings-tab) |
| `x` | Cire shi (yana fara tambaya, kuma No ne aka zaɓa) |

## Shafin Health

Shafin Health yana gudanar da dubawar [`ccam doctor`](/features/doctor) idan ka buɗe shi, kuma yana zana kallo iri ɗaya: layin farko mai alama ɗaya ga kowane asusu, sannan akwati ɗaya ga kowane asusu. Kowane layi a cikin akwati fanni ɗaya ne da aka duba, da `Folder`, `Login` da `Share links` a farko. Kowanne yana da alama: `✔` lafiya, `ℹ` bayani, `⚠` gargaɗi ko `✘` kuskure. Ta haka nan take kake ganin wane asusu ne ke da matsala, da kuma inda take. Sakamakon dubawa da ba na wani asusu ba yana shiga akwatin `General`.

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

`↑`/`↓` suna matsawa daga akwati zuwa akwati, kuma akwatin da aka zaɓa yana da layin gefe mai launi na musamman (accent). `f` yana gyara akwatin da aka zaɓa kaɗai, kamar yadda `ccam doctor --fix` zai yi: a akwatin asusu, yana gyara wannan asusun kaɗai; a akwatin `General` kuma, sakamakon da ba na wani asusu ba (hanyoyin plugins da gajerun umarni). Sauran asusai kuwa sake duba su kawai yake yi. Yana fara tambaya (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), kuma akwatin da babu abin gyarawa a cikinsa yana cewa `nothing to repair in <name>` kawai. `F` yana gyara komai lokaci ɗaya, kamar `ccam doctor --fix`, `r` kuma yana sake dubawa.

## Shafin Agents

Shafin Agents yana nuna abin da [`ccam agents`](/features/agents) ke bugawa: zaman bayan fage da zaman da ke buɗe na kowane asusu, tare da asusun da kowanne ke ƙarƙashinsa. Yana tambayar Claude Code na dukan asusai lokaci ɗaya (`claude agents --json`, kowanne da iyakar lokaci ta daƙiƙa 15) a farkon buɗe shafin, idan ka danna `r`, bayan an dakatar da zama, da kuma bayan an canza config. Har sai duka sun amsa, yana cewa `Asking every account's Claude Code for its sessions…`.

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

`State` yana nuna yanayin zaman bayan fage da abin da process ɗinsa ke yi, ko `open` ga zaman mu'amala, kamar a `ccam agents`. Idan ba a iya tambayar wani asusu ba, layin `✘` a ƙarƙashin jerin yana nuna abin da Claude Code ya ce, kamar `lab` a sama, wanda aka kashe agent view ɗinsa. Zaman bayan fage da suka ƙare ba sa cikin jerin (`ccam agents --all` yana lissafa su). Idan kowane asusu ya amsa kuma babu wanda ke da zama, shafin yana cewa ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` A terminal mai ƙunci, shafin yana fara cire `Started`, sannan `Name`, sannan `Folder`, kuma yana yanke dogayen hanyoyin foldoji daga hagu.

`Enter` a kan zaman bayan fage yana rufe dashboard, sannan ya buɗe zaman a wannan terminal da asusunsa, kamar yadda `ccam attach <id>` ke yi. Dashboard ba ya dawowa (a cikin Claude Code, `←` yana kai ka agent view ɗinsa, `Ctrl+Z` kuma zuwa shell). Zaman da ke buɗe ba shi da ID, don haka `Enter` da `x` suna faɗa ne kawai cewa ana buƙatar zaman bayan fage. `x` yana fara tambaya, kuma `No, keep it` ne aka zaɓa: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Idan ka amince, ccam yana gudanar da `claude stop <id>` da wannan asusun, ya ce ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` ko dalilin da ya sa bai yi nasara ba, sannan ya sake karanta jerin.

## Shafin Sign-ins

Kowane asusu yana shiga sabobin MCP daban da sauran asusai, don haka sabar da asusai biyar ke lodawa tana buƙatar shiga sau biyar. Shafin Sign-ins yana lissafa su duka a allo ɗaya, kuma yana fara maka shigar. Idan ka buɗe shafin, da kuma idan ka danna `r`, ccam yana gudanar da `claude mcp list` da kowane asusu lokaci ɗaya a foldar da kake ciki, kowanne da iyakar lokaci ta daƙiƙa 60, sannan ya riƙe sabobin da aka ba da rahotonsu a matsayin `Needs authentication`: sabobin asusun na kansa, sabobin project na foldar da aka amince da su, sabobin plugin da connectors na claude.ai. Sabobin da asusu ke samu daga rukuni kaɗai, idan rukunin yana da `mcp_strategy = "flag"` na tsoho, ba sa cikin jerin, domin ccam yana miƙa su ga Claude Code ne kawai lokacin da yake fara zama, kuma `claude mcp list` da `claude mcp login` ba sa ganinsu. Sabobin rukuni da aka kwafa cikin `.claude.json` na asusun, ta `mcp_strategy = "sync"` ko don Remote Control, suna cikin jerin ([rabon MCP](/features/mcp#how-it-works)).

Layuka suna bayyana yayin da kowane asusu ke amsawa, a ƙarƙashin `Checking 3 accounts…`. Da zarar duk asusai sun amsa, ccam yana gudanar da `claude mcp login <server> --no-browser` da asusun kowane layi, guda shida a lokaci ɗaya; sauran suna nuna `queued` har sai wuri ya samu.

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

Kowane mahaɗi hyperlink ne na terminal, wanda yawancin terminals ke buɗewa da Ctrl+click ko Cmd+click. `Enter` yana buɗe mahaɗin da aka zaɓa a burauza, `o` kuma yana tambaya tukuna, sannan ya buɗe duk mahaɗan da ke jira; ccam ba ya buɗe shafin burauza da kansa. Claude Code yana jiran burauzar na minti biyar, kuma matsayin layin yana ƙirga wannan lokacin baya. Idan lokacin ya ƙare, ccam yana sake fara shigar, layin kuma ya sami sabon mahaɗi, muddin dashboard yana buɗe.

Bayan ka amince a burauza, layin yana zama `✓ signed in`. ccam yana gane hakan ne daga token ɗin da asusun ya ajiye, ba daga yadda shigar ta ƙare ba. Shiga tana fara soke token ɗin da sabar take da shi, don haka ccam yana fara shiga ne kawai ga sabar da asusun ba shi da token ɗinta, kuma yana sake duba hakan daidai kafin kowane farawa; idan ba zai iya karanta shigar asusun ba, layin yana gazawa maimakon haka. Sabar da asusun yake da token ɗinta tun kafin ccam ya fara wata shiga gare ta, kamar idan adireshin sabar ya canja tun bayan da aka ajiye token ɗin, ba ta samun mahaɗi: layinta yana cewa `has a token already; sign in again with /mcp in Claude Code`.

Layin da ya gaza yana nuna `✗` da jimla ɗaya da ke bayyana dalili. Ƙarewar lokaci sau uku a jere, kowacce ƙasa da minti biyu da rabi bayan farawarta, ita ma tana kawo ƙarshen layin haka. `x` yana tsallake shiga har zuwa dubawa ta gaba, `r` kuma yana sake duba kowane asusu, ya sake fara layukan da suka gaza da waɗanda aka tsallake.

Connector na claude.ai yana zuwa tare da asusun Claude, don haka asusai da suke asusun Claude ɗaya suna raba layin connector guda ɗaya. Mahaɗinsa yana shigar da duk asusun claude.ai da burauzar ta shiga a wannan lokacin, don haka layin yana faɗin wanne za a yi amfani da shi (`sign in to claude.ai as me@work.example first`), kuma `o` ba ya haɗa mahaɗan connectors: ka buɗe kowanne da `Enter`. ccam ba zai iya ganin lokacin da shigar connector ta kammala ba. Matsayin yana canzawa daga `open link` zuwa `opened` da zarar `Enter` ya buɗe shi, dubawa ta gaba ba ta ƙara lissafa connector da ya riga ya shiga, kuma connector ɗin yana aiki daga farawar Claude Code ta gaba.

A na'urar da kake haɗawa da ita ta SSH, burauzar tana aiki a wata kwamfuta. Bayan ka amince, tana zuwa adireshin `http://localhost:…/callback?code=…&state=…` wanda ba ya buɗewa, kuma shafin yana cewa `On a remote machine, press p and paste the address from the browser after approving.` `p` yana karɓar wannan adireshin ya miƙa shi ga shigar da ke jira. ccam yana fara dubawa ko adireshin na mahaɗin yanzu ne na layin da aka zaɓa, kuma yana ƙin adireshin wani layi ko na mahaɗin da ya ƙare da `this redirect URL belongs to another sign-in or an expired link`. Connector ba shi da adireshin da za a liƙa.

Shigar tana ci gaba da gudana yayin da kake duba wasu shafuka. Tana tsayawa idan dashboard ya rufe, har ma lokacin da ya miƙa terminal don ƙara asusu ko shiga. Asusun da ba a iya dubawa ba yana samun layi a ƙarƙashin jerin, kamar `could not check: claude mcp list did not finish within 1m0s`. Idan babu abin da ke buƙatar shiga, shafin yana cewa `Every account is signed in to every MCP server it loads.`

## Shafin Settings

Shafin Settings yana ɗauke da zaɓuɓɓukan da suke aiki ga dukan asusai, ba ga asusu ɗaya ba. `↑`/`↓` suna matsawa tsakanin layukansa shida, kuma `Enter` yana canza layin da cursor yake kansa. Ana adana kowane canji a `config.toml` nan take, kuma layin matsayi yana faɗar abin da ya canza.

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

- `Use priorities` yana kunna ko kashe `use_priority`. Kana saita lambar asusu da `p` a shafin Accounts, kuma ana ƙirga lambobin ne kawai muddin wannan yana kunne ([Fifiko](/docs/account-selection#priority)). Layin matsayi yana cewa `priority is on: the lowest number with room goes first` ko `priority is off: accounts are chosen by usage alone`.
- Layuka huɗu da ke ƙarƙashin `Choose accounts by` su ne [dabaru](/docs/account-selection#choosing-by-usage), kuma wadda aka yi wa alama ita ce ake amfani da ita. `Enter` a kan wani layi yana zaɓar dabarar da ke kansa, ya adana ta a matsayin `auto_strategy`: `Most room now` shi ne `headroom`, `Weekly reset soonest` shi ne `expiring-weekly`, `5-hour reset soonest` shi ne `expiring`, `Even weekly use` kuma shi ne `balance`. Saboda `headroom` shi ne tsoho, zaɓar `Most room now` yana cire `auto_strategy` daga fayil ɗin. Layin matsayi yana cewa, misali, `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` a kan layin da aka yi wa alama ba ya rubuta komai. Idan `config.toml` yana ɗauke da `auto_strategy` da ccam bai sani ba, babu layin da aka yi wa alama, kuma zaɓar kowane layi yana maye gurbinsa.
- `auto_switch` yana kunna ko kashe saitin mai suna iri ɗaya (Linux da macOS). `Enter` yana kashe shi nan take. Kunna shi yana fara tambaya, saboda yana matsar da zamanka tsakanin asusai, kuma kai ne ke yanke shawara ko hakan ya dace da sharuɗɗan Anthropic ([cikakken bayani](/features/auto-switch#anthropic-s-terms)). Yana aiki ne a zaman da aka fara daga lokacin. Windows yana watsi da saitin: layin yana dusashe kuma yana cewa `ignored on Windows`, kuma `Enter` yana faɗin haka ba tare da adana komai ba.

## Canza rukunoni

A shafin Groups, `Enter` yana buɗe allon gyara rukuni: abubuwa a hagu, asusai a dama. `Tab` yana sauyawa tsakaninsu, `Space` kuma yana kunnawa ko kashewa. Abin da ɗaya daga cikin asusan ke samu tuni daga wani rukuni yana dusashewa tare da dalilin, haka ma asusun da zai samu abu ɗaya sau biyu, domin kowane abu yana fitowa daga rukuni ɗaya kaɗai. `Enter` yana nuna shirin:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Idan wani fayil ya bambanta da kwafin rukunin, ccam yana fara tambayar abin da za a yi (a riƙe na rukunin, a yi amfani da nawa, ko a haɗa su). Sannan canjin yana gudana a bayan fage da code ɗin da [`ccam group`](/features/share) ke amfani da shi: ccam yana fara ajiye config, sannan ya matsar da bayanan kowane asusu bi da bi, fayilolin asali kuma su tafi `.ccam-backup/`. Asusun da ya daina raba MCP yana riƙe sabobin rukunin a `.claude.json` nasa.

ccam yana ƙin canjin da zai matsar da bayanan asusun da ke aiki, kuma yana ambaton sunan asusun, ko da asusun ya fara ne yayin da shirin ke buɗe. Haka kuma yana ƙin shirin da ya tsufa saboda wani process na ccam ya canza rukunonin, da saƙon `the groups changed while this plan waited; nothing was moved, make the change again`. Yayin da wani process na ccam ke canza rukunoni, sabon canji, sauya suna ko cirewa yana cewa `another ccam process is changing the groups right now`. Bayan canjin da ya tsaya rabi, waɗannan ayyuka suna jira har sai `F` a shafin Health (ko `ccam doctor --fix`) ya kammala shi.

## Ƙara asusu

`a` yana buɗe mataimakin da `ccam add` ma ke amfani da shi a terminal:

1. Sunan asusun.
2. Yadda zai shiga: da tsarin biyan kuɗi na Claude yanzu (a burauza), da [API key](/features/api), ko da tsarin biyan kuɗi na Claude daga baya.
3. Ga API key: inda ccam zai karanta key ɗin a kowace farawa (`env:NAME` ko `command:COMMAND`), endpoint, yadda ake aika key ɗin, da model.
4. Rukunonin da zai shiga, tare da `default` a zaɓe (idan babu rukuni tukuna, abin da rukunin `default` zai raba).
5. Gajeren umarni, idan kana so.
6. Taƙaitawa don ka tabbatar.

`Esc` yana komawa mataki ɗaya baya; a mataki na farko kuma yana rufe mataimakin.

## Cire asusu

`x` yana tambaya kafin wani abu ya faru, kuma No ne aka zaɓa. Yana kuma faɗin abin da cirewar za ta yi: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Asusun API key ba shi da shigar da za a soke, kuma idan wani asusu yana riƙe da shiga iri ɗaya, ccam ba ya fitar da shi daga shiga. Asusun da aka shigo da shi yana riƙe foldarsa: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Launuka

Launukan suna bin aikin kowane launi a UI na terminal na Claude Code, don haka ccam yana dacewa da shi idan suna gefe da gefe. Sunayen rukunoni suna samun launi bisa sunansu. ccam yana tambayar terminal launin bangonsa, sannan ya zaɓi jigo mai haske ko mai duhu. Za ka iya saita jigo da kanka a saman `config.toml`, sama da `[[group]]`, `[[profile]]` ko `[[folder]]` na farko:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Jigogin `-daltonized` na masu wahalar bambance ja da kore ne, jigogin `-ansi` kuma suna amfani da launi 16 na terminal ɗin kansa. `NO_COLOR` yana kashe launuka.

## Kwafar abin da ~/.claude ya ƙara

Wasu tools suna girka skills, plugins, hooks ko sabobin MCP ɗinsu a `~/.claude` da `~/.claude.json`, inda `claude` kai tsaye yake karanta su amma asusan ccam ba sa karantawa. Duk lokacin da dashboard ya buɗe, ccam yana kwatanta waɗannan fayiloli da abin da ya gani a karon da ya gabata, a bayan fage. Idan akwai wani sabon abu da zai isa asusan, yana tambaya sau ɗaya, da zarar babu wani dialog a buɗe:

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

- `1` yana kwafar su. Kowane abu yana tafiya zuwa rukunin da ke raba shi, don duk mambobinsa su samu sau ɗaya, da kuma zuwa foldar kowane asusu da ba ya samun abun daga wani rukuni. Layin matsayi yana faɗar asusan da suka samu.
- `2` yana rubuta abin da `~/.claude` ke ɗauke da shi yanzu, kuma ba ya kwafar komai: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` yana rufe dialog ɗin kuma ba ya rubuta komai, don haka dashboard na gaba zai sake tambaya.

A karon farko ccam ba shi da wani rikodi tukuna, don haka taken dialog ɗin shi ne `Copy from ~/.claude`, kuma yana lissafa abin da `~/.claude` yake da shi wanda asusan ba su da shi. Idan babu abin da zai canza, dashboard ba ya tambaya komai.

Abin da yake kwafa: `settings.json`, `keybindings.json`, `CLAUDE.md`, foldojin `agents`, `commands`, `skills`, `plugins`, `output-styles` da `rules`, da sabobin MCP na mai amfani na `~/.claude.json`: abubuwan da [rukuni](/features/share) zai iya rabawa, ba tare da tarihin tattaunawa ba. Ba ya share abin da aka cire daga `~/.claude`, kuma ba ya ɗaukar `hooks/`, `skills/synced/` da tokens na shiga.

- Fayil da asusu ya canza yana nan yadda yake. ccam yana maye gurbin fayil ne kawai idan kwafin asusun har yanzu shi ne wanda ccam ya gani a ƙarshe a `~/.claude`; idan ba haka ba, layin matsayi yana ƙarewa da `1 file differs in the accounts and stays as it is`. `settings.json` da `keybindings.json` ana haɗa su ne maimakon haka: ana ƙara sababbin keys, kuma ƙimar asusun ce take rinjaye. Ana karkatar da hanyoyin da ke cikin rajistar plugins zuwa foldar rukuni ko ta asusu.
- Plugin marketplace (`plugins/marketplaces/<name>`) checkout ɗaya ne, don haka ccam yana sabunta shi gaba ɗaya ko kuma ba ya sabunta shi: sai idan asusun yana riƙe da dukansa yadda ccam ya gan shi a ƙarshe a `~/.claude`. Idan asusun ya canza kowane fayil nasa, marketplace ɗin gaba ɗaya yana nan yadda asusun yake da shi; idan asusun ba shi da marketplace da ccam ya gani a baya, ba a kwafi komai daga cikinsa ba. Marketplace sabo a `~/.claude` yana kaiwa kowane asusu.
- Fayil da aka maye gurbinsa ko aka haɗa shi, ana fara kwafarsa zuwa `.ccam-backup/<time>/` a foldar rukunin ko ta asusun.
- Ba a rubuta `.claude.json` na asusu mai aiki ba, domin Claude Code ma yana iya rubuta shi a lokacin: sabobin MCP ɗinsa suna jira, layin matsayi yana cewa `MCP servers wait until no session runs in side`, kuma dashboard na gaba bayan zaman ya ƙare zai sake tambaya.
- Ana karanta `~/.claude` da `~/.claude.json` ne kawai. ccam yana ajiye rikodinsa a `~/.local/state/ccam/claude-home.json`.

## Tsaro da yanayi na musamman

- Dashboard yana kiran functions iri ɗaya da umarnan, don haka kowace ƙa'ida tana aiki: shiri kafin bayanai su motsa, ƙin taɓa asusan da ke aiki, kwafin ajiya, da token na shiga da ba sa taɓa barin asusunsu.
- Dashboard ba shi da dry run: `ccam --dry-run` ba tare da suna ba yana buga yadda asusun wannan foldar zai fara, `o` a kan asusu kuma yana ba da dry run na wannan farawa ɗaya.
- ccam yana mayar da terminal yadda yake kafin Claude Code ya fara ko shafin shiga ya buɗe.
- Idan allo ya yi ƙanƙanta ga akwatin tambaya (dialog), dashboard yana fara cire layukan shafin, kuma yana yanke dogayen layuka da `…` maimakon ya naɗa su. A gajeren allo, abin da yake cirewa na gaba shi ne layukan da babu komai a ciki da bayanin shafin, don layin alamun maɓallai ya ci gaba da bayyana. Ƙasa da ginshiƙi 40 ko layi 8, dashboard yana nuna `Too small: ccam needs 40x8 (now 36x7)` kawai.
- `Ctrl+C` yayin da ake aiwatar da canji, cirewa, sabuntawa ko gyara yana jiran aikin ya kammala: layin matsayi yana cewa `ccam quits when it is done.`
- Bayan `U` ya sabunta ccam, tayin ba ya sake bayyana idan dashboard ya dawo daga ƙara asusu ko shiga.

## Masu alaƙa

- [Rabawa tsakanin asusai](/features/share)
- [Sauya asusai](/features/launch)
- [Ƙara asusai](/features/accounts)
- [Amfanin kowane asusu](/features/usage)
