---
title: "Amfanin kowane asusu"
description: "ccam usage yana nuna iyakokin awa 5, na mako da na model na kowane asusun Claude Code a lokaci ɗaya; ccam statusline yana saka asusu da amfaninsa a Claude Code."
updated: 2026-12-27
order: 3
translation: machine
sourceHash: "964d690e841c"
---

`ccam usage` yana nuna yawan abin da kowane asusu ya yi amfani da shi daga kowace iyaka, ga dukan asusai a lokaci ɗaya: iyakar awa 5, iyakar mako, da iyakar mako ta kowane model (kamar Fable). Ka duba shi kafin ka fara dogon aiki, ko idan Claude Code ya ce wata iyaka ta kusa, don ka ga asusun da ke da sauran sarari. `ccam statusline` kuma yana saka sunan asusun da amfaninsa a layin matsayi na Claude Code yayin da kake aiki. Idan kana son ganin tokens da ƙiyasin kuɗin da ke bayan wannan amfanin, `ccam ccusage` yana gudanar da [ccusage](https://ccusage.com) a kan tattaunawar kowane asusu ([a ƙasa](#tokens-and-costs-ccam-ccusage)).

## Amfani

### Dukan asusai a lokaci ɗaya

```sh
ccam usage
ccam u
```

`ccam usage`, ko `ccam u` a taƙaice, yana neman amfanin kowane asusu, sannan ya nuna yawan abin da asusun ya yi amfani da shi daga kowace iyaka. Ba ya karɓar arguments, amma yana karɓar `--dry-run`, domin ba ya canza komai sai cache ɗinsa.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Kowane asusu yana da layi mai lambarsa, sunansa da tsawon lokacin da lambobinsa suka yi; `(cached)` yana nufin lambobin sun fito ne daga fayil da aka ajiye, ba daga endpoint ba. A ƙarƙashinsa, kowace iyaka tana da layinta, wanda ke nuna sanda mai sashe 20, kashi, da lokacin da ya rage kafin tagar ta sake saitawa: `5-hour`, `Weekly` (dukan models), sannan tagar mako ta kowane model, kamar `Fable`. Tagar da asusun ba shi da ita tana nuna `-`. Kashi yana zama rawaya a 80%, ja kuma a 100%. A terminal, dukan asusai suna bayyana a lokaci ɗaya da `fetching…`, kuma ccam yana zana layukan kowanne da zarar ya amsa.

Idan Claude Code ya ƙi wata buƙata saboda wata taga ta cika, wannan tagar tana nuna 100% har sai ta sake saitawa, sai dai idan neman amfani da aka yi aƙalla minti 5 bayan iyakar ya sake nuna sarari a cikinta ([rikodin iyaka](#the-limit-record)).

Asusun da ba a shiga da shi ba yana nuna `not logged in → ccam login <name>`, asusun API key kuma yana nuna `no limits (API)`. Bayani kan shigar da ta ƙare yana [ƙasa](#expired-logins).

Layin ƙarshe yana bayyana ne kawai idan kana da asusu fiye da ɗaya. Yana ambaton asusun da [`ccam next --auto`](/features/next) zai buɗe, bisa kusan ƙa'idodi iri ɗaya: `auto_max_usage`, `auto_strategy`, [fifiko](/docs/account-selection#priority) idan `use_priority = true`, zaman da ke gudana, da ƙungiyar asusun da ka yi amfani da shi na ƙarshe. Ba ya taɓa ambaton asusun da wata tagarsa ta kai 100% ([Yadda ccam ke zaɓar asusu](/docs/account-selection#choosing-by-usage)). Ba kamar `ccam next --auto` ba, ba ya duba shiga, don haka zai iya ambaton asusun da shigarsa ta ƙare. Da dabarar tsoho, `headroom`, layin yana cewa `→ Most headroom: <name>`; da `expiring`, `expiring-weekly` ko `balance`, ko kuma idan fifiko ne ya yanke zaɓin, yana ba da dalili, kamar `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Don ci gaba da wannan asusun idan an kai iyaka, duba [Ci gaba idan an kai iyaka](/features/next) da [Sauya asusu ta atomatik](/features/auto-switch).

### Bibiyar lambobin

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` yana sake zana rahoton duk bayan daƙiƙa 60 har sai ka danna Ctrl+C, `--watch=10` kuma duk bayan daƙiƙa 10. Ƙima ta 0 ko ƙasa da haka ita ma tana nufin 60. Ƙimar tana zuwa bayan `=`: ccam yana ƙin `--watch 10`, ya kuma ba ka shawara.

### Asusan da ke da sarari da farko

```sh
ccam usage --usable-first
```

`--usable-first` yana lissafa asusan da ke da sarari da farko, sannan waɗanda suka kai iyaka, farawa da wanda zai sake zama mai amfani da wuri, sannan waɗanda ba a san amfaninsu ba. Idan babu shi, asusan suna bin tsarin lambobinsu.

Layin mako yana ƙarewa da `ahead of pace` idan asusun ya yi amfani da aƙalla maki 15 fiye da kason makon da ya wuce. Ba ya bayyana a ranar farko ta mako.

### Ƙarin bayani da JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) yana ƙara layin `source:` a ƙarƙashin kowane asusu, wanda ke faɗin inda lambobinsa suka fito: endpoint na amfani, Claude Code, layin matsayi, fayil da aka ajiye, ko iyakar amfani da Claude Code ya ba da rahotonta. Idan rikodin iyaka ya rinjayi lambobin, layi kamar `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset` yana biye.

`--json` yana buga rahotannin a JSON don rubutun umarni: `name`, `slot`, `status`, `limits` (tare da `credits` idan credits na amfani suna kunne a asusun), `source`, `at`, `error`, da `limited` da `limited_windows` idan rikodin iyaka ya mai da wasu tagogi 100%. Idan babu asusu, yana buga `[]`.

### Zaɓar inda lambobin za su fito

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` yana tsayar da yadda ccam ke samo lambobin:

- `live` yana tambayar endpoint na amfani da bayanan shigar kowane asusu. Shi ne tsoho, sai dai idan `usage_source` a `config.toml` ya ce wani abu dabam.
- `claude` yana sa Claude Code ya nemo amfanin da kansa, don haka ccam ba ya aika ko da token ɗaya ([a ƙasa](#usage-from-claude-code-itself)).
- `cache` yana nuna lambobin da aka ajiye kawai, ba tare da wata buƙatar network ba.

Duk wata ƙima dabam tana gazawa da `--source must be live, claude or cache`. Neman amfanin da bai cika daƙiƙa 60 ba, ccam yana sake amfani da sakamakonsa maimakon ya sake tambaya. `--no-cache` yana sake tambaya duk da haka, sai dai ga asusun da endpoint ɗin ya ce ya jira saboda buƙatu sun yi yawa ([Daga ina lambobin suke fitowa](#where-the-numbers-come-from)).

### Amfani daga Claude Code kansa

Da `usage_source = "claude"` a saman `config.toml` (sama da `[[group]]`, `[[profile]]` ko `[[folder]]` na farko), ko da `--source claude`, ccam ba ya karanta token na shiga ko kaɗan. Ga kowane asusu, yana fara `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` a foldar asusun, sannan ya aika buƙatar `get_usage` ta Claude Code ta standard input (Claude Code 2.1.270 ko sabo). Claude Code yana neman amfanin da shigarsa, sannan ya amsa da tagogin awa 5, na mako da na model.

`--safe-mode` yana hana hooks, sabobin MCP da plugins na asusun farawa, kuma Claude Code ba ya ajiye zaman. Kowane asusu yana buƙatar farawar Claude Code ɗaya (kusan daƙiƙa ɗaya), don haka wannan hanya ta fi `live` jinkiri. ccam yana tambayar dukan asusai a lokaci ɗaya, kowanne da iyakar lokaci ta daƙiƙa 20, kuma cache na daƙiƙa 60 yana aiki kamar yadda aka saba.

Shigar da access token ɗinta ya ƙare, ko zai ƙare cikin minti 5, tana samun daƙiƙa 50. Dalili kuwa, Claude Code yana sabunta token ɗin yayin da yake farawa, kuma idan aka katse sabuntawa a tsakiya, shigar za ta iya ɓacewa. Idan ccam ya haƙura da wani neman amfani, yana ba wannan sabuntawa ƙarin daƙiƙa 5, sannan ya roƙi Claude Code ya fita da SIGTERM, kuma Claude Code yana jira ƙarin daƙiƙa 2 don sabuntawar da ya fara (Windows ba shi da SIGTERM, shi ya sa a can ccam yake dakatar da process ɗin da ƙarfi).

Shigar da ta ƙare gaba ɗaya tana nuna `` login expired → `ccam login <name>` `` ba tare da ccam ya fara Claude Code ba. Claude Code ya ayyana wannan buƙatar a matsayin ta gwaji, saboda haka idan ya daina amsa ta, ccam yana nuna lambobin da aka ajiye, `ccam doctor` kuma yana sanar da kai. Idan Claude Code ya amsa cewa nasa neman amfanin ya gaza, ccam yana nuna lambobin da aka ajiye tare da `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, maimakon ya nuna kamar tsarin ba shi da iyaka.

Da `--dry-run`, ccam ba ya fara Claude Code, domin Claude Code yana rubutu a foldar asusun; maimakon haka yana nuna lambobin da aka ajiye. `usage_source` yana karɓar `live` ko `claude`; `cache` zaɓi ne na `--source` kawai.

### Amfani daga wata kwamfuta

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Idan kwamfutoci da dama suna gudanar da asusai iri ɗaya, ɗaya daga cikinsu zai iya neman amfani ga duka. `ccam usage import` yana karanta output na `ccam usage --json` daga fayil, ko daga standard input da `-`, ya kuma daidaita asusan da imel da ƙungiya. Ba a karanta ko aika wata shiga. `--hold 10m` yana hana kwamfutar da ke karɓa neman amfanin waɗannan asusan da kanta na minti 10 (har awa ɗaya a mafi yawa); `--hold 0` yana kawo ƙarshen haka. Ana ƙin output da ya haura awa ɗaya, kuma iyakar da Claude Code ya ruwaito a kwamfutar da ke karɓa tana nan yadda take.

## Shigar da ta ƙare

Access token yana ɗaukar 'yan awanni, kuma Claude Code yana sabunta shi idan ya fara. `ccam usage` ba ya sabunta maka shi, domin sabunta shiga yayin da zaman Claude Code ke amfani da ita zai iya fitar da wannan zaman daga shiga. Asusun da access token ɗinsa ya ƙare yana nuna ``access token expired; `ccam <name>` renews it when it starts``, a saman lambobinsa da aka ajiye idan akwai su: ka fara shi sau ɗaya da `ccam <name>`, Claude Code kuma zai sabunta token ɗin, ko ka ba da `--refresh`. [Dashboard](/features/dashboard) yana sabunta tokens da suka ƙare kamar yadda `--refresh` ke yi. Shigar da ta ƙare gaba ɗaya, wato refresh token ɗinta ya ƙare ko Claude Code ya share ta bayan sabar ta ƙi ta, tana nuna `` login expired → `ccam login <name>` ``, kuma tana buƙatar sabuwar shiga.

```sh
ccam usage --refresh
```

`--refresh` yana sabunta access tokens da suka ƙare. Claude Code ne ke sabunta shigar da aka ajiye a Keychain na macOS, wanda ccam ke farawa na ɗan lokaci a foldar asusun, don haka yana aiki ga asusan da ke gudana da waɗanda aka shigo da su ma, kuma yawanci yana ɗaukar daƙiƙa kaɗan (har daƙiƙa 50 a mafi yawa). Duk wata shiga daban kuwa ccam yana sabunta ta da kansa, amma sai ga asusan da babu zaman Claude Code da ke gudana a cikinsu, ko ta yaya aka fara wannan zaman, kuma ba ya taɓa sabunta ta a `~/.claude` da aka shigo da shi; hakan na iya ɗaukar har daƙiƙa 30 ([Sabunta tokens](#renewing-tokens)). Ba za ka iya haɗa shi da `--dry-run` ba, domin yana sake rubuta tokens na shiga: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## Amfani a layin matsayi

```sh
ccam statusline install
```

Daga nan Claude Code yana nuna sunan asusun da amfaninsa a layin matsayi, misali:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Kowace taga tana da sanda mai ɗakuna 8, da ake cika da kashi takwas na ɗaki, sannan kashin amfaninta da, bayan `↻`, lokacin da ya rage kafin sake saitinta (`42m`, `1h52m`, `4d3h`). Sandar da kashin kore ne ƙasa da 70%, rawaya daga 70%, ja kuma daga 90%; idan an saita `NO_COLOR`, ba su da launi. `Fable` shi ne iyakar mako ta Fable ta asusun, ana ɗauka daga lambobin da ccam ya ajiye wa asusun (layin matsayi ba ya tambayar endpoint na amfani), kuma yana fitowa ne kawai idan lambobin sun ƙunshe shi kuma lokacin sake saitinsa bai wuce ba. ccam yana dusashe shi idan lambobin sun fi awa ɗaya, sai dai idan [rikodin iyaka](#the-limit-record) yana riƙe shi a 100%; dusashewar tana nan ko da an saita `NO_COLOR`, don tsohuwar lamba kada ta yi kama da sabuwa. Daga 90% zuwa sama, layin yana kuma ba da shawarar `→ ccam next --auto --continue`, sai dai idan yana naɗe umarnin layin matsayi naka. Idan asusu yana da umarnin layin matsayi tuni, ccam yana riƙe shi, ya saka sunan asusun a gabansa. Layin matsayi yana kuma ajiye lambobinsa, waɗanda `ccam usage` ke amfani da su idan endpoint ɗin bai amsa ba ([mai tattara layin matsayi](#the-status-line-collector)).

`ccam statusline install` ba ya karɓar zaɓuɓɓuka. Yana rubuta umarnin `ccam statusline` a cikin `settings.json` na kowane asusu. Wannan umarnin yana karanta JSON na layin matsayi na Claude Code daga standard input, kuma zaɓinsa ɗaya tilo shi ne `--wrap <command>`: umarnin layin matsayi da ke akwai, wanda layin farko da ya buga ke samun sunan asusun a gabansa. Dukansu biyu suna ƙin `--dry-run` da `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Tokens da kuɗi: `ccam ccusage`

`ccam usage` yana nuna yawan abin da asusu ya yi amfani da shi daga kowace iyaka. [ccusage](https://ccusage.com) kuwa yana ƙirga tokens da ƙiyasin kuɗi a cikin bayanan tattaunawar da Claude Code ke ajiyewa (logs). Shi kaɗai, yana neman waɗannan logs a `~/.claude` da `~/.config/claude` ne kawai (ko a foldojin da `CLAUDE_CONFIG_DIR` ya ambata), don haka asusun ccam ɗaya tilo da zai iya gani shi ne wanda aka shigo da shi a wurinsa a `~/.claude`. `ccam ccusage` yana gudanar da shi da `CLAUDE_CONFIG_DIR` da aka saita zuwa foldojin kowane asusu da ke da tattaunawa, don rahoto ɗaya ya haɗa su duka:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

`ccam ccusage` shi kaɗai yana buga rahoton kowace rana na ccusage ga dukan asusai. ccam yana fara karanta zaɓuɓɓukansa, kuma daga argument na farko da ba nasa ba, komai yana zuwa ga ccusage yadda ka rubuta shi: `daily --breakdown` yana ƙara kuɗin kowane model, `claude monthly --json` kuma yana nuna Claude Code kaɗai, wata-wata, a JSON. `ccam ccusage -- --help` yana nuna taimakon ccusage kansa. Argument ɗaya tilo da ccam zai iya canzawa shi ne `--config`, saboda `bun x` da `npx` (a ƙasa).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) yana taƙaita rahoton ga asusan da ka ambata, ta suna ko lamba, a raba su da waƙafi ko a maimaita zaɓin. `blocks --active` yana nuna toshen awa 5 na yanzu, kuma kowane asusu yana da nasa, don haka ka ambaci asusu ɗaya kawai a gare shi.

ccam yana gudanar da `ccusage` idan an girka shi, in ba haka ba `bun x ccusage`, idan wannan ma bai samu ba kuma `npx ccusage@latest`. Waɗannan biyun na ƙarshe suna sauke shi daga npm. Suna farawa a foldar ccam (`~/.local/state/ccam/ccusage`), ba a foldar da kake ciki ba, don haka project da ke can ba zai iya zaɓar abin da za su gudanar ta `node_modules/.bin` ɗinsa, ko `bin` a cikin `package.json` ɗinsa, ko registry a cikin `.npmrc` ɗinsa ba. `ccam --dry-run ccusage` yana buga umarnin da zai gudanar, tare da `cd` zuwa wannan foldar, maimakon ya gudanar da shi. Idan babu ko ɗaya daga cikinsu, yana gaya maka ka girka Node.js, Bun ko ccusage. A Linux da macOS, ccusage yana maye gurbin ccam; a Windows kuwa, ccam yana jiran sa, sannan ya fita da lambar fitarsa. A cikin WSL, ccam yana tsallake `ccusage`, `bun` ko `npx` da ke kan faifan Windows, domin zai gudana a matsayin shirin Windows ba tare da foldojin asusai ba.

- Rahoton yana ƙunshe da asusan da foldojinsu ke da tattaunawa (foldar `projects`). Tattaunawar da asusai ke raba ta rukuni ana ƙirga ta sau ɗaya kawai.
- Da `-a`, asusun da ke raba tarihinsa ta rukuni yana kawo tattaunawar dukan rukunin, kuma ccam yana faɗin na waɗanne asusai ne: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- ccusage yana kuma ba da rahoton sauran kayan aikin coding da ya samu, kamar Codex, sai dai idan ka ambaci ɗaya: `ccam ccusage claude daily` na Claude Code ne kaɗai.
- Yayin da ccam ke gudanar da shi, ccusage yana karanta saitunansa (`ccusage.json`) daga `./.ccusage` da foldojin asusai kawai. `--config` yana ambaton wani fayil dabam: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Tunda `bun x` da `npx` suna farawa a foldar ccam, idan `./.ccusage/ccusage.json` yana nan kuma ba ka ambaci wani fayil ba, ccam yana miƙa musu shi da `--config`; idan kuma ka ba da `--config` da hanyar dangi (relative), ccam yana mayar da hanyar cikakkiya. Sauran hanyoyin dangi kuwa, kamar `--pi-path`, ccusage yana karanta su daga foldar ccam, don haka ka rubuta su cikakku.
- ccusage zai karanta foldar da hanyarta ke da waƙafi kamar foldoji biyu, don haka ccam yana ƙin ta, ya kuma ambaci asusun; ka bar wannan asusun a waje da `-a`.
- `ccusage` umarnin ccam ne, don haka asusun da sunansa ccusage yana farawa da `ccam run ccusage`; `ccam doctor` yana faɗin haka.

## Tokens ga kowane prompt: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` yana ƙirga tokens da aka aika aka karɓa cikin awa 24 da suka wuce, da farko ga kowane asusu, sannan ga kowanne daga cikin prompts 25 na ƙarshe, daga tattaunawar da ke kan wannan kwamfutar. `--hours` yana duba baya fiye da haka, `--limit` yana saita yawan prompts da zai lissafa (0 don jimloli kawai), `-a` kuma yana taƙaita ga asusu ɗaya. Yana nuna lambobi, lokuta, models da sunayen foldojin project, ba ya taɓa nuna rubutun prompt ko amsa. Ba ya buƙatar wani shiri; don kuɗi, yi amfani da `ccam ccusage`.

Idan asusai suna raba tarihinsu, ccam yana bin asusun da Claude Code ya rubuta a cikin tattaunawar, da bayanin da ccam kansa ya ajiye na kowace tattaunawar da ya matsar. Buƙatun da babu ɗayansu da ya faɗi asusunsu ana lissafa su da `?`. Tattaunawar da ka ci gaba da ita da hannu a matsayin wani asusu tana ci gaba da ƙirguwa ga asusun da ta fara da shi.

## Yadda yake aiki

### Daga ina lambobin suke fitowa

Lambobin suna fitowa daga wurare uku:

- Endpoint na amfani na Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, wanda ccam ke kira da bayanan shigar kowane asusu. Ba a rubuta bayaninsa a bainar jama'a ba, kuma yana iya canzawa; `ccam doctor` yana sanar da kai idan tsarin amsarsa ya canza.
- Ƙimomin da Claude Code ke miƙa wa umarnin layin matsayinsa, waɗanda `ccam statusline` ke ajiyewa.
- Neman amfanin da Claude Code kansa ke yi, da `usage_source = "claude"` ([a sama](#usage-from-claude-code-itself)).

ccam yana neman amfanin dukan asusai a lokaci ɗaya, kowane asusu da nemansa daban, kuma yana sake zana layukan asusu da zarar ya amsa. Haɗawa na iya ɗaukar daƙiƙa 2, kuma kowane asusu yana samun daƙiƙa 3 gaba ɗaya. Asusun da ya gaza, ko bai amsa a kan lokaci ba, yana nuna lambobinsa da aka ajiye, don haka asusu ɗaya mai jinkiri ba ya taɓa riƙe sauran. ccam ba ya bin redirects, domin redirect zai aika token ɗin wani wuri dabam, kuma ba ya karanta fiye da 1 MB na amsa.

<!-- motion:usage-fetch -->

`personal` da `work` suna amsawa a kan lokaci, don haka suna nuna sababbin lambobi kai tsaye. `side` yana ɗaukar fiye da daƙiƙa 3, saboda haka ccam yana nuna lambobinsa da aka ajiye. Sannan ccam yana zana toshe ɗaya ga kowane asusu, ya zaɓi asusun da ake ambata a layin ƙarshe.

Ga kowane asusu, ccam yana duba waɗannan abubuwa ɗaya bayan ɗaya:

<!-- motion:usage-cache -->

1. Da `--source cache`, yana zuwa kai tsaye ga lambobin da aka ajiye.
2. Sai dai idan an saita `--no-cache`, ccam yana amfani da sakamakon kai tsaye da ke `~/.local/state/ccam/usage/<name>.json` idan an auna shi ƙasa da daƙiƙa 60 da suka wuce, amma yana duba shi bisa lokacin yanzu: tagar da ta sake saitawa tun daga lokacin tana nuna 0%, kuma fayil mai kwanan wata da ya riga agogo ba a ɗaukar sa sabo. Gudanar da `ccam usage` sau biyu a jere yana kashe buƙata ɗaya ga kowane asusu.
3. ccam yana karanta bayanan shiga daga `.credentials.json` (ko Keychain na macOS) ba tare da ya canza su ba, kuma ɓangaren `claudeAiOauth` kaɗai yake karantawa. Idan babu shigar biyan kuɗi (subscription), asusun yana nuna `not logged in`, ko `no limits (API)` idan `.claude.json` yana riƙe da API key. Shigar da refresh token ɗinta ya ƙare, ko wadda Claude Code ya share, tana nuna `` login expired → `ccam login <name>` ``, kuma ccam ba ya neman amfaninta.
4. ccam ba ya amfani da access token da ya ƙare. Ba tare da `--refresh` ba, asusun yana nuna lambobinsa da aka ajiye tare da ``access token expired; `ccam <name>` renews it when it starts``.
5. In ba haka ba, ccam yana kiran endpoint ɗin. 401 ko 403 yana nufin shigar ta ƙare (`login expired: authentication failed (401)`), kuma duk wani matsayi (status) dabam, ko amsar da ccam ba zai iya karantawa ba, kuskure ne; a duka biyun ccam yana komawa ga lambobin da aka ajiye. Neman amfanin da Ctrl+C ya katse yana cewa `cancelled`. 429 yana nufin endpoint ɗin ya karɓi buƙatu da yawa ga wannan asusun: ccam yana rubuta `<name>.pause` da lokacin da zai sake tambaya (`Retry-After`, ko minti 5, amma bai wuce awa ɗaya ba), ya nuna lambobin da aka ajiye tare da `rate limited by the usage endpoint; asking again after 15:10`, kuma ba ya kiran endpoint ɗin ga wannan asusun har zuwa lokacin, ko da da `--no-cache`. Sake tambaya nan take zai ƙara tsawon wannan iyakar buƙatun ne kawai.
6. ccam yana rubuta amsa mai kyau a `<name>.json` tare da lokacin da aka auna ta.

Don lambobin da aka ajiye, ccam yana ɗaukar neman amfani mafi sabo da aka ajiye (`<name>.json`, ko `<name>.claude.json` daga neman da Claude Code ya yi). Idan an rubuta `<name>.statusline.json` bayansa, ccam yana ɗora tagogin awa 5 da na mako na layin matsayi a kansa; tagogin model kuwa, waɗanda layin matsayi ba shi da su, suna nan yadda neman ya ajiye su. Tagar da ta sake saitawa tun lokacin da aka ajiye lambobin tana nuna 0%, domin tsohon kashin ya daina aiki. Shi ya sa `personal` a misalin yana nuna `0%` ba tare da lokacin sake saiti ba.

Endpoint ɗin yana da tsarin amsa iri biyu. Sabon yana da array na `limits` mai abubuwan `session` (awa 5), `weekly_all` da `weekly_scoped` (na kowane model). Tsohon yana da abubuwan (objects) `five_hour`, `seven_day`, `seven_day_opus` da `seven_day_sonnet`. ccam yana karanta duka biyun: array na `limits` ne ke rinjaye, tsofaffin abubuwan kuma suna cike abin da bai ƙunsa ba. Amsar da ba ta da iyaka ko ɗaya, ccam yana ɗaukar ta a matsayin tsarin da ya canza, kuma `ccam doctor` yana sanar da kai.

### Rikodin iyaka

Idan Claude Code ya dakatar da amsa a iyakar amfani, hook na [plugin ɗin ccam](/docs/install#claude-code-plugin) yana karanta buƙatar da aka ƙi daga cikin tattaunawar: wace taga ce ta cika (awa 5, mako, Opus, Sonnet ko Fable) da lokacin da za ta sake saitawa. Yana rubuta wannan a `~/.local/state/ccam/usage/<name>.limit.json`. ccam yana ɗora rikodin a kan duk abin da ya sani daga kowane tushe: kowace taga da ke cikinsa tana ƙirguwa a 100% har zuwa sake saitinta, ko da lambobin da aka ajiye sun tsufa ko sun yi ƙasa. Saboda haka `ccam next --auto`, `ccam pick`, `--fallback` da [`auto_switch`](/features/auto-switch) ba sa sake zaɓar asusun kafin lokacin.

Iyaka na iya ƙarewa kafin lokacin sake saitinta, misali idan ka yi amfani da sake saitin iyaka (`/limit-reset` a Claude Code). Saboda haka, idan aka nemi amfani daga endpoint na amfani (ccam ne ya nema ko Claude Code) minti 5 ko fiye bayan iyakar, kuma neman ya nuna wannan tagar ƙasa da 100%, sakamakonsa yana rinjayar rikodin ga wannan tagar. Layin matsayi ba ya ƙirguwa a nan. Waɗannan minti 5 suna hana a sake zaɓar asusun da aka ƙi buƙatarsa yanzu-yanzu bisa lambobin da ba su nuna iyakar ba tukuna.

Idan babu wani abin da aka sani, rikodin kaɗai ne asusun ke nunawa (`source: the usage limit Claude Code reported` da `-v`). Hook ɗin ba ya rubuta rikodi ga zaman da babu mai kula da su (gudun `-p` da zaman bayan fage), ko da yake `ccam agent` yana rubuta iyakokin da gudunsa suka kai. Haka kuma ba ya rubuta rikodi ga dakatarwar da ƙungiya ta saita (misali, idan amfaninta ya ƙare ko iyakar wani rukuni $0 ce), domin admins ɗinta za su iya ɗage ta a kowane lokaci. `ccam login` cikin wani asusun Claude dabam yana cire rikodin; goge fayil ɗin ma yana share shi.

### Sabunta tokens

Refresh tokens suna juyawa: sabunta ɗaya yana ba ka sabon refresh token, ya kuma soke tsohon. Da ccam zai sabunta shigar yayin da Claude Code ke gudana da asusun, da wannan zaman ya fita daga shiga. Saboda haka `ccam usage` yana karanta tokens ne kawai, ba ya taɓa rubuta su, sai dai idan ka ba da `--refresh`.

ccam ba ya taɓa rubutawa a Keychain na macOS. Ga shigar da ta ƙare a can, yana fara Claude Code a foldar asusun da buƙatar da aka bayyana [a sama](#usage-from-claude-code-itself): Claude Code yana sabunta shigar yayin da yake farawa, a ƙarƙashin kullensa, don haka zaman asusun da ke gudana suna nan a shiga. Sannan ccam yana tambayar endpoint na amfani da token ɗin da aka sabunta. Sabuntawar shiga ɗaya kawai ke gudana a lokaci guda, kuma `ccam rename`, `remove` da `logout` suna ƙin aiki a halin yanzu. Bayan Ctrl+C, sabuntawar da ta riga ta fara tana samun ƙarin daƙiƙa 5 kafin ccam ya roƙi Claude Code ya fita. Idan shigar har yanzu ta ƙare bayan haka, asusun yana nuna `token not renewed: still expired after running Claude Code`.

Ga shigar da ke cikin `.credentials.json`, ccam:

1. yana ƙin asusan da aka yi wa rajista a inda suke da `ccam import`, domin `claude` kai tsaye zai iya amfani da wannan shigar ba tare da ccam ya sani ba;
2. yana ɗaukar fayil ɗin kulle, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, don kada processes biyu na ccam su sabunta token ɗaya a lokaci guda; yayin da wani ke riƙe da kullen, asusun yana nuna `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. `ccam rename`, `remove` da `logout` su ma suna ɗaukar wannan kullen, kuma suna ƙin aiki yayin da ake tsakiyar sabuntawa;
3. a ƙarƙashin kullen, yana ƙi idan wani zaman asusun yana gudana, ko ta yaya aka fara shi (ta ccam, `claude` kai tsaye, IDE, ko zaman bayan fage da daemon da ke bayansa, wanda ke sabunta shigar da kansa), kuma yana tsallake buƙatar idan wani process ya riga ya sabunta token ɗin;
4. ba ya aika komai yayin da Claude Code ke riƙe da nasa kullen sabuntawa a foldar asusun (`.oauth_refresh.lock`, `<folder>.lock`), domin hakan na nufin Claude Code yana sabunta wannan shigar a daidai lokacin;
5. yana aika refresh token zuwa endpoint na token, sannan ya jira amsa har zuwa daƙiƙa 30, wato lokacin da Claude Code ke ba nasa sabuntawar. Da zarar ccam ya aika buƙata, ba ya katse ta, ko da Ctrl+C: mai yiwuwa sabar ta riga ta juya refresh token ɗin, kuma amsarta kaɗai ce ke ɗauke da sabuwar shigar. Ctrl+C ko hangup yana dakatar da sauran neman amfani, kuma ccam yana fita (da 130 bayan Ctrl+C) da zarar ya ajiye amsar;
6. yana ajiyewa a ƙarƙashin kullen rubutu na Claude Code (`.storage-write.lock`), sannan ya canza filayen token kaɗai na `.credentials.json` kamar yadda fayil ɗin yake a lokacin: abin da Claude Code ya rubuta a tsakani (kamar shigar MCP) yana nan, shigar da Claude Code ya sabunta a tsakani ma tana nan, kuma idan an fita (logout) a tsakani, ccam ba ya dawo da shigar. Idan amsar ta faɗi tsawon rayuwar sabon refresh token, ccam yana ajiye shi da sunan `refreshTokenExpiresAt`, kamar yadda Claude Code ke yi.

Idan sabuntawa ba ta yi nasara ba, ccam yana faɗin dalili a layin asusun ko a saman lambobinsa da aka ajiye: misali `token not renewed: a session is running`, ko `login may be lost: …` idan an aika buƙata amma ba a iya amfani da amsarta ko ajiye ta ba. A wannan yanayi kuma yana ba ka shawarar gudanar da `ccam login <name>` idan Claude Code ya nemi ka shiga daga baya.

### Mai tattara layin matsayi

Claude Code yana gudanar da umarnin layin matsayi, sannan ya tura masa takardar JSON ta bututu (pipe). ccam yana karanta sunan model da `rate_limits` daga cikinta:

<!-- motion:usage-statusline -->

1. ccam yana gane asusun ta `CCAM_PROFILE`, wanda ccam ke saitawa idan ya fara Claude Code; in ba haka ba, ta kwatanta `CLAUDE_CONFIG_DIR` da foldojin asusai.
2. ccam yana karanta `rate_limits.five_hour` da `rate_limits.seven_day`. JSON ɗin ba shi da iyakokin amfani ga asusan API key, ko kafin amsar farko ta zaman; a irin wannan yanayi, ccam ba ya ajiye komai.
3. ccam yana rubuta `~/.local/state/ccam/usage/<name>.statusline.json`. `ccam usage` yana amfani da shi idan endpoint ɗin bai amsa ba.
4. ccam yana buga `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. Ana barin model idan ba a san shi ba, kuma ana barin taga idan ba a san amfaninta ba; `Fable <bar> N% ↻<left>` yana biye da su idan lambobin da aka ajiye suna da wannan tagar (da sake saiti da bai wuce ba), kuma ana barin ɓangaren `↻` idan taga ba ta da sake saiti da aka sani a gaba. Da `--wrap`, yana gudanar da umarninka ta `sh -c` da shigarwa iri ɗaya, sannan ya buga abin da umarnin ya fitar kamar yadda Claude Code ke nuna layin matsayi: kowane layi da ba fanko ba, tare da `[name]` a gaban na farko. Idan umarnin ya gaza, ccam yana nuna sunan asusun kaɗai. A Windows, yana gudanar da umarnin kamar yadda Claude Code ke yi: da Git Bash idan an girka shi, in ba haka ba da PowerShell.
5. Idan amfanin awa 5 ko na mako ya kai 90% ko fiye, kuma akwai wani asusu, layi na biyu a ƙarƙashin layin farko yana nuna `→ ccam next --auto --continue`, misali `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. Abin da umarnin da aka naɗe ya fitar ba ya samun irin wannan shawara.

Umarnin da aka naɗe ba shi da wata iyakar lokaci ta daban: Claude Code yana ba umarnin layin matsayi minti 10, kuma yana dakatar da gudu idan sabon sabuntawa ya fara, don haka umarni mai jinkiri yana bayyana kamar yadda zai bayyana ba tare da ccam ba. Idan Claude Code ya dakatar da ccam, umarnin ma yana tsayawa (a Linux da macOS, tare da kowane process da ya fara).

`ccam statusline install` yana rubuta `statusLine` a cikin `settings.json` na kowane asusu, kuma yana barin sauran maɓallan abin (object) yadda suke, kamar `padding`, `refreshInterval` da `hideVimModeIndicator`. Idan asusu yana da umarnin layin matsayi tuni, ccam yana riƙe shi a cikin `--wrap '<old command>'` (a Windows kuma a cikin `--wrap-base64 <base64>`, wanda ba ya buƙatar alamomin zance a kowane shell). Idan layin matsayi ya riga yana gudanar da ccam (daga wata hanya, ko cikin alamomin zance kamar yadda tsohuwar siga ta rubuta shi), ccam yana maye gurbinsa maimakon ya naɗe shi, kuma yana riƙe umarnin da yake naɗewa.

A Windows, ccam yana rubuta hanyarsa da forward slashes, da `~` a madadin foldar gida (`~/.local/bin/ccam.exe statusline`), wanda Git Bash da PowerShell duka suke fahimta. Hanyar da ke buƙatar alamomin zance, ccam yana rubuta ta cikakkiya ga shell ɗin da Claude Code ke amfani da shi: `'…'` ga Git Bash, `& '…'` ga PowerShell. `settings.json` da aka raba ta rukuni, ccam yana rubuta shi sau ɗaya ta mahaɗinsa, don haka kowane asusu a rukunin yana samun canjin. Idan ka sake gudanar da umarnin, yana buga `(already set)` ga fayilolin da suka riga suna amfani da ccam.

## Tsaro da yanayi na musamman

- `ccam usage` ba ya taɓa canza fayil ɗin token sai dai idan ka ba da `--refresh`. Idan access token ya ƙare, ka fara asusun sau ɗaya da `ccam <name>`, Claude Code kuma zai sabunta shi. Shigar da ta ƙare gaba ɗaya tana buƙatar `ccam login <name>`.
- `--refresh` ba ya taɓa fayil ɗin shigar asusun da ke aiki (ko da an fara Claude Code ba ta ccam ba) ko na wanda aka shigo da shi, kuma yana bar wa Claude Code shigar da ke Keychain. Idan ccam ya ƙi sabuntawa, yana nuna lambobin da aka ajiye da dalilin (`token not renewed: …`).
- Ba a rubuta bayanin endpoint na amfani a bainar jama'a ba, kuma yana iya canzawa. Idan ya canza, za ka ci gaba da ganin lambobin da aka ajiye, kuma `ccam doctor` zai sanar da kai canjin tsarin.
- Idan babu lambobin da aka ajiye kuma babu amsa, layin asusun yana nuna `lookup failed:` da dalilin, misali `no saved usage` da `--source cache`.
- Fayilolin cache suna riƙe kashi da lokutan sake saiti ne kawai, ba sa taɓa riƙe tokens.

## Masu alaƙa

- [Yadda ccam ke zaɓar asusu](/docs/account-selection)
- [Ci gaba idan an kai iyaka](/features/next)
- [Sauya asusu ta atomatik](/features/auto-switch)
- [Abin da za ka yi idan Claude Code ya kai iyakar amfaninsa](/guides/usage-limit-workflow)
- [Bayanin umarnai](/docs/commands)
