---
title: "Yadda ccam ke zaɓar asusu"
description: "Idan ba ka ambaci asusu ba, ccam yana zaɓar ɗaya bisa folda, bi da bi ko bisa amfani. Ga ƙa'idodin ccam next, --fallback, ccam pick, ccam agent da auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Idan ka ambaci asusu, kamar a `ccam work` ko da gajeren umarni kamar `ccwork`, ccam yana fara wannan asusun. A duk sauran farawa, ccam ne ke zaɓa maka asusu bisa ɗaya daga cikin ƙa'idodi uku: foldar da kake ciki, bi da bi, ko yawan abin da kowane asusu ya yi amfani da shi daga iyakokinsa. Wannan shafin yana bayyana ƙa'idodin uku, wace ƙa'ida kowane umarni ke bi, fifikon da za ka iya ba asusai, da asusan da ba a taɓa zaɓa ba.

## Umarnan da ke zaɓa maka asusu

| Umarni | Yadda yake zaɓa | Wasu ƙungiyoyi |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | Asusun foldar, in ba haka ba asusun tsoho ([a ƙasa](#starting-without-an-account-name)) | Babu zaɓi a nan: asusun ƙayyadadde ne |
| `ccam next` | Asusun da ke bayan wanda ka yi amfani da shi na ƙarshe ([bi da bi](#taking-turns)) | E; da `--continue`, sai da `cross_org = true` |
| `ccam next --auto`, `n` a dashboard | Asusun da ya fi sarari ([bisa amfani](#choosing-by-usage)) | Sai da `--cross-org` ko `cross_org = true` |
| `ccam --fallback` | Asusun da ka ambata, ko na foldar; idan ya kai iyakarsa, na gaba bisa amfani ([cikakken bayani](/features/next#run-again-at-the-limit)) | Sai da `cross_org = true` |
| `ccam pick` | Bisa amfani, kuma workers da aka fara tare suna samun asusai daban-daban ([cikakken bayani](#spreading-parallel-work)) | Sai da `--cross-org` ko `cross_org = true` |
| `ccam agent` | Bisa amfani, amma ba ya zaɓar asusun da ya kira shi, ban da idan an yi amfani da `--pane` ([A cikin herdr](/features/agent#in-herdr)) | Sai da `--cross-org` ko `cross_org = true` |
| [`auto_switch`](/features/auto-switch) | Bisa amfani, tare da ƙarin sharuɗɗa ([cikakken bayani](#when-auto-switch-chooses)) | Ba ko kaɗan |
| `/ccam:switch` da `relay = true` | Asusun da ka ambata, in ba haka ba bisa amfani | Yana fara tambayarka |

**Kujerun Team da Enterprise.** Zaɓuɓɓukan atomatik (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` a dashboard, da kuma [`auto_switch`](/features/auto-switch) da zarar ka kunna shi) suna kuma sauyawa tsakanin kujerun ƙungiyar Claude Team ko Enterprise ɗaya, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da wannan.

## Farawa ba tare da sunan asusu ba

Farawar da ba ta ambaci asusu ba tana amfani da:

1. asusun da aka saita da [`ccam folder`](/features/folder) ga foldar da kake ciki, ko ga foldar da ta fi kusa a samanta;
2. in ba haka ba, asusun tsoho, wanda `ccam use` ke saitawa;
3. idan babu asusun tsoho, asusun da ke da mafi ƙanƙantar lamba a `ccam list`.

Waɗannan farawa ba sa ambaton asusu: `ccam -p "…"` da duk wata farawa da argument ɗinta na farko zaɓi ne na Claude Code, `ccam run` da `ccam --dry-run` su kaɗai, da yunƙurin farko na `ccam --fallback -p "…"`. Dashboard (`ccam` shi kaɗai) yana buɗewa da cursor ɗinsa a kan wannan asusun.

`ccam next` ba ya duba foldoji. `ccam pick` yana amfani da asusun foldar ne kawai don sanin ƙungiyar da zai tsaya a cikinta.

## Bi da bi

`ccam next` ba tare da zaɓi ba yana bin asusai bi da bi, bisa tsarin lambobinsu. Kowace farawa ta ccam tana rubuta lokacinta a `~/.local/state/ccam/last-used/<name>`, don haka ccam ya san asusun da ka yi amfani da shi na ƙarshe. Daga wannan asusun yana tafiya gaba bisa lambobi, idan ya kai na ƙarshe sai ya koma na farko, sannan ya ɗauki asusun farko da aka shiga da shi:

<!-- motion:next-rotate -->

`work` ne aka fara mafi kwanan nan, don haka tafiyar tana farawa bayansa. `side` ba shi da shiga, sai ccam ya tsallake shi, ya zaɓi `lab`. Da a ce `lab` ma ba shi da shiga, da tafiyar ta zagaya har zuwa `personal` (`% len` a cikin zanen).

- Bi da bi ba ya taɓa dawo da asusun da ka fara daga gare shi. Idan babu wani asusu dabam da aka shiga da shi, yana tsayawa da `no logged-in account other than <name>`.
- Ba ya duba amfani, don haka zai iya faɗawa kan asusun da ya kai iyakarsa. `--auto` yana kauce wa hakan.
- Da `--continue`, tafiyar tana farawa daga asusun da ke riƙe da tattaunawar, kuma tana tsallake asusan wata ƙungiya, sai dai idan `cross_org = true` ([a ƙasa](#staying-in-one-organization)).
- Dry run (`ccam --dry-run next`) ba ya rubuta farawa, don haka ba ya matsar da juyin zuwa asusu na gaba.
- Idan [fifiko](#priority) yana kunne, tafiyar tana bin fifiko da farko, sannan lamba a tsakanin asusan da fifikonsu ɗaya.

## Zaɓi bisa amfani

`ccam next --auto`, `n` a dashboard, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` da relay suna zaɓar asusun da ya fi sarari, wato wanda ya fi yawan abin da ya rage daga iyakokinsa. ccam yana neman amfanin dukan asusan da za a iya zaɓa a lokaci ɗaya, kamar yadda [`ccam usage`](/features/usage) ke yi, sannan ya auna kowane asusu da tagarsa ta awa 5 da tagarsa ta mako. Idan an ambaci model (`--model` ga Claude Code, `ccam pick` ko `ccam agent`), tagar mako ta wannan model ɗin ma tana shiga lissafi (`opus`, `sonnet`, `haiku` ko `fable` a cikin sunan). Relay da `auto_switch` suna saka model ɗin da tattaunawar ke amfani da shi cikin lissafi. Idan kai da kanka ka rubuta `ccam next --continue --auto`, ka ƙara model ɗin bayan `--` (`-- --model opus`) don ya shiga lissafi.

ccam yana rarraba asusai zuwa matakai uku:

<!-- motion:next-auto -->

1. **Akwai sarari**: kowace tagar asusun tana ƙasa da `auto_max_usage` (tsoho 100). Dabarar tana zaɓa daga cikin waɗannan asusai.
2. **Ya wuce ma'auni**: asusun yana ƙasa da 100% amma ya kai ko ya wuce `auto_max_usage`. ccam yana amfani da irin waɗannan asusai ne kawai idan babu asusun da ke da sarari, kuma a lokacin dabarar `headroom` ce ke zaɓa. Idan ana rarraba aiki a kan asusai, asusun da aka zaɓa jim kaɗan da ya wuce yana komawa ƙarshe, ko da hakan zai sa a ɗauki wanda ya wuce `auto_max_usage` ([a ƙasa](#spreading-parallel-work)).
3. **Ya cika**: wata tagarsa ta kai 100%, ko ccam bai san amfaninsa na awa 5 ba. ccam ba ya taɓa zaɓar irin wannan asusu, sai dai `--fallback`, da `ccam agent` idan yana ci gaba bayan iyaka, suna gwada asusan da ba a san amfaninsu ba a ƙarshe.

Ka zaɓi dabarar a shafin Settings na [dashboard](/features/dashboard), wanda yake adana ta a matsayin `auto_strategy` a `config.toml`; `--strategy` yana soke ta don umarni ɗaya:

| Dabara | Abin da take ɗauka | Ta dace da |
| --- | --- | --- |
| `headroom` (tsoho) | Daga cikin asusan da amfaninsu na awa 5 bai fi mafi ƙanƙanta da maki 3 ba, wanda ya fi ƙarancin amfani a makonsa. Asusu mai 12% yana gaba da mai 10% idan ya yi amfani da ƙasa daga makonsa, amma mai 14% ba ya gaba | Mafi yawan sarari a yanzu |
| `expiring` | Asusun da tagarsa ta awa 5 za ta fi kowa saurin sake saitawa | Amfani da kason awa 5 kafin ya sake saitawa a banza |
| `expiring-weekly` | Asusun da tagarsa ta mako za ta fi kowa saurin sake saitawa. Asusun da ba a san lokacin sake saitin makonsa ba yana zuwa na ƙarshe, kuma amfanin awa 5 yana raba tsakanin masu daidaito | Amfani da kason mako kafin ya sake saitawa a banza |
| `balance` | Asusun da ya fi yawan kason mako da ya rage ga kowace rana har zuwa sake saitin makonsa, kuma kowane zaman ccam da ke gudana a kansa yana rage darajarsa | Kashe kason mako daidai-wa-daida a kan zama da dama |

Lambobin suna bin ƙa'idodin `ccam usage`: ccam yana sake amfani da lambobin da aka samo ƙasa da daƙiƙa 60 da suka wuce, kuma asusun da bai amsa ba, ko wanda access token ɗinsa ya ƙare, ccam yana auna shi da lambobinsa da aka ajiye. Tagar da aka ajiye wadda lokacin sake saitinta ya wuce tana ƙirguwa a 0%. Da tushen tsoho, `live`, neman amfanin kowane asusu yana samun daƙiƙa 3, kuma zaɓi ba ya taɓa sabunta bayanan shiga. Da `usage_source = "claude"`, Claude Code ne ke neman lambobin da kansa (har zuwa daƙiƙa 20, ko 50 idan token ɗin yana gab da ƙarewa), kuma yana sabunta token ɗin yayin da yake farawa.

Tagar da Claude Code ya ƙi buƙata a cikinta tana ƙirguwa a 100% har zuwa sake saitinta, ko me lambobin suka ce: [plugin ɗin ccam](/docs/install#claude-code-plugin) yana rubuta iyakar ([rikodin iyaka](/features/usage#the-limit-record)). Saboda haka asusun da ya kai iyakarsa yanzu-yanzu ba za a sake zaɓarsa ba kafin sake saitinsa, ko da lambobinsa da aka ajiye sun tsufa. Abin da kaɗai ke kawo ƙarshen hakan da wuri shi ne neman amfani da aka yi minti 5 ko fiye bayan iyakar, wanda ya nuna sarari a wannan tagar, kamar bayan sake saitin iyaka (`/limit-reset` a Claude Code).

Ba kamar bi da bi ba, `--auto` zai iya zaɓar asusun da ka yi amfani da shi na ƙarshe idan har yanzu shi ne ya fi sarari.

## Fifiko

Za ka iya gaya wa ccam asusan da zai yi amfani da su da farko. Ka ba asusu fifiko, cikakkiyar lamba ta 1 ko fiye: ƙaramar lamba tana zuwa da farko. Ana ƙirga fifiko ne kawai muddin `use_priority = true`, don haka za ka iya kashe shi ba tare da ya ɓace ba. A cikin [dashboard](/features/dashboard), `p` a shafin Accounts yana saita fifikon asusun da aka zaɓa, kuma `Use priorities` a shafin Settings yana kunna ko kashe fifiko; ko kuma ka gyara `config.toml`:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Zaɓi bisa amfani**: a cikin asusan da ke da sarari (ƙasa da 100%, kuma an san amfaninsu na awa 5), ana la'akari da waɗanda ke da mafi ƙarancin lambar fifiko kawai. Ana amfani da asusu har sai ya cika, ko da ya wuce `auto_max_usage`; sannan `auto_max_usage` da dabarar zaɓi suna zaɓa a tsakanin asusan da fifikonsu ɗaya, kamar yadda aka bayyana a sama. Idan duk asusan da ke da mafi ƙarancin lamba sun cika, ana amfani da lamba ta gaba.
- **Bi da bi**: `ccam next` na yau da kullum yana bi ta asusai bisa fifiko, sannan bisa lamba.
- Asusan da ba su da fifiko suna zuwa bayan duk asusan da ke da shi.
- Idan fifiko ne ya yanke zaɓin, dalilin yana faɗin haka: `priority 1; 60% of its 5 hours used, the least`.
- `--fallback` yana gwada asusan da ba a san amfaninsu ba a ƙarshe, a tsari ɗaya.
- Rarraba aikin da ke gudana a lokaci guda yana nan daram: asusun da aka zaɓa cikin minti 2 da suka wuce yana zuwa na ƙarshe, ko menene fifikonsa.

## Asusan da ba a taɓa zaɓa ba

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` da `auto_switch` suna barin waɗannan a waje:

- asusan da ba su da shiga mai aiki: ba a taɓa shiga da su ba, an fitar da su daga shiga, ko shigarsu ta ƙare gaba ɗaya (`ccam login <name>` yana gyara hakan);
- asusan da ka cire da `ccam config set <name>.auto false`, ko da `t` a shafin Accounts na dashboard. `ccam <name>` har yanzu yana fara su, kuma `auto_switch` har yanzu yana matsar da zamansu zuwa wani asusu a iyaka;
- asusan da ke amfani da API key, har da shigar Console, domin ba su da iyakokin tsarin biyan kuɗi ([Asusan API key](/features/api));
- a zaɓi bisa amfani, asusan da suka kai 100% da asusan da ba a san amfaninsu na awa 5 ba (amma duba matakin "Ya cika" a sama);
- asusan da ke amfani da token daga `claude setup-token`, sai dai idan ka ba da izinin wasu ƙungiyoyi, domin ccam ba zai iya sanin tsarin biyan kuɗin wane ne token ɗin ba ([Asusan setup-token](/features/api#setup-token-accounts));
- ga `ccam agent`, asusun da ya kira shi, ban da idan an yi amfani da `--pane` ([A cikin herdr](/features/agent#in-herdr)).

`n` a dashboard da layin ƙarshe na `ccam usage` suna kallon lambobin amfani ne kawai, kuma ba sa duba bayanan shiga, don haka za su iya ambaton asusun da shigarsa ta ƙare. `ccam next --auto` kuwa yana tsallake shi.

## Zama a cikin ƙungiya ɗaya

Zaɓi bisa amfani, da `ccam next --continue`, suna zama a cikin asusai irin na wanda kake barinsa: kujerun ƙungiyar Claude Team ko Enterprise ɗaya, ko tsare-tsaren kai (Pro da Max). Ta haka aikin asusun kamfani ba ya komawa kan asusunka na kai, haka ma akasin haka. Asusun da kake barinsa ya danganta da umarnin: da `--continue`, asusun tattaunawar ne; ga `ccam next --auto`, asusun da ka yi amfani da shi na ƙarshe; ga `ccam pick`, asusun foldar; ga `ccam agent`, asusun da ya kira shi; a dashboard kuma, asusun da ke ƙarƙashin cursor.

- ccam yana sanin ƙungiyar kowane asusu daga `.claude.json` nasa, ko daga abin da `ccam login` ya rubuta idan wannan fayil bai faɗa ba. Asusun da ccam bai iya gane ƙungiyarsa ba, ccam yana ɗaukarsa a matsayin wanda ya dace da kowane asusu.
- Foldoji biyu da aka shiga da asusun Claude ɗaya suna raba iyakokinsa, don haka ɗaya ba ya taɓa karɓar aiki daga ɗayan, ko da da `cross_org`.
- `--cross-org`, ko `cross_org = true` a `config.toml`, yana ba ccam damar zaɓa a wasu ƙungiyoyi ma. `--fallback` da `n` a dashboard suna bin `cross_org = true` ne kawai.
- `auto_switch` ba ya taɓa barin ƙungiyar, ko me `cross_org` ya ce.
- Bayan `/ccam:switch`, sauyawa zuwa wata ƙungiya koyaushe tana jiran ka amince ([cikakken bayani](/features/next#inside-claude-code)).

Idan wannan ƙa'idar ba ta bar wani asusu don zaɓi bisa amfani ba, ccam yana faɗin haka: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Rarraba ayyukan da ke gudana tare

Amfanin sabon aiki yana ɗaukar ɗan lokaci kafin ya bayyana a lambobin, don haka workers da aka fara tare duk za su ga asusu ɗaya a matsayin wanda ya fi sarari. `ccam pick` da `ccam agent` suna rubuta kowane zaɓi a `~/.local/state/ccam/picks/<name>`, kuma suna saka asusan da aka zaɓa cikin minti 2 da suka wuce a bayan sauran. Saboda haka workers da aka fara tare suna samun asusai daban-daban muddin isassun asusai suna da sarari. Idan an zaɓi kowane asusu mai sarari kwanan nan, ana rarraba workers na gaba bisa sararin da ya rage wa kowane asusu, ana ƙirga zaɓe-zaɓen baya-bayan nan ([Yadda yake aiki](/features/pick#how-it-works)). `auto_switch` ma yana rubuta sauye-sauyensa haka.

Zaɓuɓɓuka suna faruwa ɗaya bayan ɗaya ƙarƙashin kulle (`~/.local/state/ccam/picks.lock`), don haka rubutun umarni biyu da suka fara tare suna ganin zaɓin juna. Zaɓi ba ya keɓe asusun: aikin da dole ne ya jure iyaka, ka ba shi `--fallback`. Dabarar `balance` ma tana rarraba zama, domin kowane zama da ke gudana yana rage darajar asusunsa.

## Lokacin da auto_switch ke zaɓa

[`auto_switch`](/features/auto-switch) yana zaɓa bisa amfani kamar `--auto` (`auto_max_usage`, `auto_strategy` da model ɗin tattaunawar), a cikin asusai irin na wanda yake barinsa. Dole ne kuma asusun:

- ya kasance an shiga da shi, da shigar da Claude Code zai iya sabuntawa;
- kada ya kasance yana amfani da asusun Claude ɗaya da wanda ake barinsa;
- kada ya yi amfani da API key;
- ya kasance yana da tsarin biyan kuɗi da ccam ya sani;
- kada credits na amfani su kasance a kunne gare shi, bisa abin da neman amfanin ccam kansa ya nuna;
- ya riga ya amince da wannan foldar a Claude Code;
- idan tattaunawar tana gudana a ƙarƙashin agent, ya raba agents na asusun da ake barinsa: foldojinsa `agents` da `plugins`, da `settings.json` nasa, dole kowanne ya zama abu ɗaya tak da na ɗayan asusun (ta rukuni), ko kuma babu shi a duka biyun.

Asusun da wani zama ya koma kansa cikin minti 2 da suka wuce yana zuwa bayan sauran. Dole ne a yi zaɓin cikin kusan daƙiƙa 6; idan neman amfani ya ɗauki lokaci fiye da haka, zaman yana nan inda yake. Da `usage_source = "claude"`, `auto_switch` yana yanke shawara da lambobin da aka ajiye kawai, kuma tunda a lokacin ccam ba zai iya sanin ko credits na amfani suna kunne ba, yana ɗauka cewa a kashe suke.

## Idan babu asusun da ke da sarari

Idan zaɓi bisa amfani bai sami komai ba, ccam yana fita da lamba 75 (`EX_TEMPFAIL`), don rubutun umarni ya iya bambanta "a sake gwadawa daga baya" da gazawa. Bi da bi kuwa yana tsayawa da `no logged-in account other than <name>` da lamba 1. ccam yana cewa `no logged-in account to pick` idan babu asusun da aka shiga da shi, da `` no account with known usage and headroom (see `ccam usage`) `` idan kowane asusu ya cika ko ba a san amfaninsa ba.

Da `--wait`, `ccam next --auto`, `ccam pick` da `ccam agent` suna jira maimakon haka. ccam yana jira har sai tagar farko daga cikin asusan da suka cika ta sake saitawa (daƙiƙa 30 bayan lokacin sake saitin, lokacin da neman amfani ke nuna sabuwar tagar), ya buga `ccam: no account has room; waiting until 15:10`, sannan ya sake zaɓa. Idan babu asusun da ya faɗi lokacin sake saitinsa, yana sake dubawa bayan minti 10. `--wait` shi kaɗai yana jira har zuwa awa 5, kuma `--wait=2h` yana saita iyakar; ƙimar tana zuwa bayan `=`. Idan babu asusun da ya samu sarari kafin lokacin ya ƙare, ccam yana fita da 75. `--fallback` ma yana jira haka idan ka saka `--wait` kafin sunan asusun ([cikakken bayani](/features/next#run-again-at-the-limit)).

`auto_switch` ba ya taɓa jira: idan babu wani asusu da ke da sarari, Claude Code yana tafiyar da iyakar kamar yadda ya saba ([abin da za ka gani](/features/auto-switch#when-nothing-moves)).

## Saituna

Saitunan da suka shafi dukan asusai suna zuwa a saman `config.toml`, sama da `[[group]]`, `[[profile]]` ko `[[folder]]` na farko. Saitin da ke ƙarƙashin ɗaya daga cikinsu na wannan teburin ne: ccam yana gargaɗi game da shi a kowace farawa, kuma umarnan da ke ajiye saitin suna ƙin aiki har sai an matsar da shi. `ccam config set <setting> <value>` yana canza saiti ba tare da buɗe fayil ɗin ba.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Saiti | Don umarni ɗaya | Tsoho |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | babu | babu: `auto_max_usage` yana aiki ga kowace taga |
| `max_usage` na asusu | `--max-usage <1-100>` | babu: `auto_max_usage` yana aiki |
| `auto` na asusu | babu | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`, ko shafin Settings na dashboard | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | babu | `false` |

## Masu alaƙa

- [Ci gaba idan an kai iyaka](/features/next)
- [Sauya asusu ta atomatik](/features/auto-switch)
- [Amfanin kowane asusu](/features/usage)
- [Zaɓar asusu don rubutun umarni](/features/pick)
- [Subagents a kan wasu asusai](/features/agent)
