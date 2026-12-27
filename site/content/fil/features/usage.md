---
title: "Usage ng bawat account"
description: "Sabay na ipinapakita ng ccam usage ang 5-oras, lingguhan at model na limit ng bawat account; inilalagay ng ccam statusline ang account at usage sa Claude Code."
updated: 2026-12-27
order: 3
translation: machine
sourceHash: "964d690e841c"
---

Ipinapakita ng `ccam usage`, para sa lahat ng account nang sabay-sabay, kung gaano na kalaki ang nagamit sa bawat limit: ang 5-oras na limit, ang lingguhang limit, at ang sariling lingguhang limit ng bawat model (gaya ng Fable). Gamitin ito bago ka magsimula ng mahabang task, o kapag sinabi ng Claude Code na malapit na ang isang limit, para makita kung aling account ang may natitira pa. Inilalagay naman ng `ccam statusline` ang pangalan ng account at ang usage nito sa status line ng Claude Code habang nagtatrabaho ka. Para sa mga token at tinatayang gastos sa likod ng usage, pinapatakbo ng `ccam ccusage` ang [ccusage](https://ccusage.com) sa mga usapan ng bawat account ([sa ibaba](#tokens-and-costs-ccam-ccusage)).

## Paggamit

### Lahat ng account nang sabay-sabay

```sh
ccam usage
ccam u
```

Hinahanap ng `ccam usage`, o ng mas maikling `ccam u`, ang usage ng bawat account at ipinapakita kung gaano na kalaki ang nagamit nito sa bawat limit. Hindi ito tumatanggap ng argument, pero tinatanggap nito ang `--dry-run`, dahil wala itong binabago maliban sa sarili nitong cache.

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

May sariling linya ang bawat account: ang numero at pangalan nito, at kung gaano na katagal ang mga numero nito. Ibig sabihin ng `(cached)`, galing ang mga iyon sa naka-save na file, hindi sa endpoint. Sa ilalim nito, may isang linya bawat limit na nagpapakita ng 20-cell na bar, ng porsiyento at ng natitirang oras bago mag-reset ang window: `5-hour`, `Weekly` (lahat ng model), at pagkatapos ang sariling lingguhang window ng bawat model, gaya ng `Fable`. `-` ang ipinapakita ng window na wala sa account. Nagiging dilaw ang porsiyento sa 80% at pula sa 100%. Sa terminal, sabay-sabay na lumalabas ang lahat ng account bilang `fetching…`, at iginuguhit ang mga linya ng bawat isa habang sumasagot ito.

Kung tinanggihan ng Claude Code ang isang request dahil puno ang isang window, 100% ang ipinapakita ng window na iyon hanggang mag-reset ito, maliban kung may lookup na nagpapakitang may natitira na ulit dito at ginawa ito nang hindi bababa sa 5 minuto pagkatapos ng limit ([ang tala ng limit](#the-limit-record)).

`not logged in → ccam login <name>` ang ipinapakita ng account na hindi naka-log in, at `no limits (API)` naman ang sa API key account. Nasa [ibaba](#expired-logins) ang tungkol sa mga expired na login.

Lumalabas lang ang huling linya kapag mahigit sa isa ang account mo. Binabanggit nito ang account na bubuksan ng [`ccam next --auto`](/features/next), ayon sa halos parehong mga patakaran: `auto_max_usage`, `auto_strategy`, ang [mga priority](/docs/account-selection#priority) kapag `use_priority = true`, ang mga tumatakbong session at ang organisasyon ng huli mong ginamit na account. Hindi rin nito kailanman binabanggit ang account na may window na nasa 100% ([Paano pumipili ng account ang ccam](/docs/account-selection#choosing-by-usage)). Hindi tulad ng `ccam next --auto`, hindi nito sinusuri ang login, kaya puwede nitong banggitin ang account na nag-expire na ang login. Sa default na `headroom` strategy, `→ Most headroom: <name>` ang nakasulat; sa `expiring`, `expiring-weekly` o `balance`, o kapag priority ang nagpasya sa pinili, ibinibigay nito ang dahilan, gaya ng `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Para magpatuloy bilang account na iyon kapag naabot ang limit, tingnan ang [Pagpapatuloy sa limit](/features/next) at ang [Awtomatikong pag-switch](/features/auto-switch).

### Pagbabantay sa mga numero

```sh
ccam usage --watch
ccam usage --watch=10
```

Iginuguhit ulit ng `--watch` ang ulat tuwing 60 segundo hanggang pindutin mo ang Ctrl+C, at tuwing 10 segundo naman ang `--watch=10`. 60 din ang ibig sabihin ng value na 0 o mas mababa. Inilalagay ang value pagkatapos ng `=`: tinatanggihan ang `--watch 10` kasama ang isang pahiwatig.

### Mga account na may natitira muna

```sh
ccam usage --usable-first
```

Inililista ng `--usable-first` ang mga account na may natitira muna, saka ang mga nasa limit, simula sa unang magagamit ulit, saka ang mga hindi alam ang usage. Kapag wala ito, nakaayos ang mga account ayon sa numero.

Nagtatapos sa `ahead of pace` ang linya ng lingguhang usage kapag nakagamit na ang account ng hindi bababa sa 15 puntos na higit sa bahagi ng linggo na lumipas na. Hindi ito lumalabas sa unang araw ng linggo.

### Mga detalye at JSON

```sh
ccam usage -v
ccam usage --json
```

Nagdadagdag ang `-v` (`--verbose`) ng linyang `source:` sa ilalim ng bawat account: kung saan galing ang mga numero nito (ang usage endpoint, ang Claude Code, ang status line, isang naka-save na file, o ang usage limit na iniulat ng Claude Code). Kapag nangingibabaw ang tala ng limit sa mga numero, susunod ang linyang gaya ng `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset`.

Ipi-print ng `--json` ang mga ulat bilang JSON para sa mga script: `name`, `slot`, `status`, `limits` (kasama ang `credits` kapag naka-on ang usage credits ng account), `source`, `at`, `error`, at `limited` at `limited_windows` kapag may tala ng limit na nagtatakda sa mga window sa 100%. Kapag walang account, `[]` ang ipi-print nito.

### Pagpili kung saan galing ang mga numero

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

Ang `--source` ang nagpapasya kung paano kinukuha ng ccam ang mga numero:

- Nagtatanong ang `live` sa usage endpoint gamit ang login ng bawat account. Ito ang default, maliban kung iba ang sinasabi ng `usage_source` sa `config.toml`.
- Ipinapahanap ng `claude` sa Claude Code ang usage, kaya walang token na ipinapadala ang ccam ([sa ibaba](#usage-from-claude-code-itself)).
- Ipinapakita lang ng `cache` ang mga naka-save na numero, at wala itong ginagawang network request.

Pumapalya ang anumang ibang value na may `--source must be live, claude or cache`. Ginagamit ulit ang lookup na wala pang 60 segundo ang tanda sa halip na magtanong ulit. Nagtatanong pa rin ulit ang `--no-cache`, maliban para sa account na pinaghintay ng endpoint dahil sa sobrang daming request ([Saan galing ang mga numero](#where-the-numbers-come-from)).

### Usage mula mismo sa Claude Code

Kapag may `usage_source = "claude"` sa itaas ng `config.toml` (bago ang unang `[[group]]`, `[[profile]]` o `[[folder]]`), o kapag ginamit ang `--source claude`, hindi talaga binabasa ng ccam ang login token. Para sa bawat account, sinisimulan nito ang `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` sa folder ng account at ipinapadala ang `get_usage` request ng Claude Code sa standard input (Claude Code 2.1.270 o mas bago). Hinahanap ng Claude Code ang usage gamit ang sarili nitong login, at sumasagot ito ng 5-oras, lingguhan at model na mga window.

Pinipigilan ng `--safe-mode` na magsimula ang mga hook, MCP server at plugin ng account, at walang session na sine-save. Isang pagsisimula ng Claude Code (mga isang segundo) ang kailangan ng bawat account, kaya mas mabagal ang source na ito kaysa sa `live`. Sabay-sabay na tinatanong ang mga account, may 20 segundong timeout ang bawat isa, at gumagana ang 60 segundong cache gaya ng dati.

50 segundo ang ibinibigay sa login na nag-expire na ang access token, o mag-e-expire sa loob ng 5 minuto, dahil nire-renew ito ng Claude Code habang nagsisimula, at puwedeng mawala ang login kapag naputol ang pag-renew. Kapag sinukuan ng ccam ang isang lookup, bibigyan muna nito ng 5 segundo pa ang ganoong pag-renew, at saka hihilingin sa Claude Code na lumabas gamit ang SIGTERM. Sa SIGTERM, naghihintay ang Claude Code ng 2 segundo pa para sa pag-renew na nasimulan na nito (walang SIGTERM ang Windows, kaya doon, tinatapos na lang ang process).

Para sa login na tuluyan nang nag-expire, ipinapakita ang `` login expired → `ccam login <name>` `` nang hindi sinisimulan ang Claude Code. Experimental ang turing ng Claude Code sa request, kaya kapag huminto itong sumagot, ipinapakita ng ccam ang mga naka-save na numero at iniuulat ito ng `ccam doctor`. Kapag sumagot ang Claude Code na pumalya ang sarili nitong lookup, ipinapakita ng ccam ang mga naka-save na numero kasama ang `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, sa halip na magpakita ng plan na walang limit.

Sa `--dry-run`, hindi sinisimulan ng ccam ang Claude Code, dahil nagsusulat ang Claude Code sa folder ng account; ang mga naka-save na numero na lang ang ipinapakita nito. `live` o `claude` ang tinatanggap ng `usage_source`; sa `--source` lang puwede ang `cache`.

### Usage mula sa ibang computer

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Kapag iisang mga account ang pinapatakbo ng ilang computer, puwedeng ang isa sa mga ito ang kumuha ng usage para sa lahat. Binabasa ng `ccam usage import` ang output ng `ccam usage --json` mula sa isang file, o mula sa standard input gamit ang `-`, at itinutugma ang mga account ayon sa email at organisasyon. Walang login na binabasa o ipinapadala. Sa `--hold 10m`, hindi kukunin ng tumatanggap na computer ang usage ng mga account na iyon nang mag-isa sa loob ng 10 minuto (hanggang isang oras); tinatapos iyon ng `--hold 0`. Tinatanggihan ang output na mahigit isang oras na, at nananatili ang limit na iniulat ng Claude Code sa tumatanggap na computer.

## Mga expired na login

Ilang oras lang tumatagal ang isang access token, at nire-renew ito ng Claude Code kapag nagsisimula ito. Hindi ito nire-renew ng `ccam usage` para sa iyo, dahil kapag ni-renew ang login habang ginagamit ito ng isang Claude Code session, puwedeng mala-log out ang session na iyon. Ipinapakita ng account na nag-expire na ang access token ang ``access token expired; `ccam <name>` renews it when it starts``, sa itaas ng mga naka-save na numero nito kung mayroon: simulan ito nang isang beses gamit ang `ccam <name>` at ire-renew ng Claude Code ang token, o ipasa ang `--refresh`. Nire-renew ng [dashboard](/features/dashboard) ang mga expired na token gaya ng `--refresh`. Kapag tuluyan nang nag-expire ang login, dahil nag-expire ang refresh token nito o binura ito ng Claude Code matapos itong tanggihan ng server, `` login expired → `ccam login <name>` `` ang ipinapakita ng account, at kailangan nito ng bagong login.

```sh
ccam usage --refresh
```

Nire-renew ng `--refresh` ang mga expired na access token. Ang login na naka-store sa macOS Keychain ay nire-renew ng Claude Code, na sandaling sinisimulan ng ccam sa folder ng account, kaya gumagana ito kahit sa mga tumatakbo at in-import na account, at karaniwang ilang segundo lang ang tagal (hanggang 50). Ang anumang ibang login, mismong ccam ang nagre-renew, pero para lang sa mga account na walang tumatakbong Claude Code session, paano man sinimulan ang session na iyon, at hindi kailanman sa isang in-import na `~/.claude`; puwedeng tumagal nang hanggang 30 segundo ang ganito ([Pag-renew ng mga token](#renewing-tokens)). Hindi ito puwedeng isabay sa `--dry-run`, dahil isinusulat nitong muli ang mga login token: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## Usage sa status line

```sh
ccam statusline install
```

Pagkatapos nito, ipinapakita na ng Claude Code ang pangalan ng account at ang usage nito sa status line, halimbawa:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Bawat window ay may bar na 8 cell, na pinupunan sa ikawalo ng isang cell, kasunod ang porsiyento nito at, pagkatapos ng `↻`, ang oras na natitira bago ito mag-reset (`42m`, `1h52m`, `4d3h`). Berde ang bar at porsiyento kapag mas mababa sa 70%, dilaw mula 70% at pula mula 90%; kapag naka-set ang `NO_COLOR`, walang kulay ang mga ito. Ang `Fable` ang lingguhang limit ng Fable ng account, na kinukuha sa mga numerong na-save ng ccam para sa account (hindi kailanman nagtatanong sa usage endpoint ang status line), at lumalabas lang ito kapag kasama ito sa mga numerong iyon at hindi pa lumilipas ang reset nito. Pinapadilim ito ng ccam kapag mahigit isang oras na ang mga numero, maliban kung hawak ito ng [tala ng limit](#the-limit-record) sa 100%; nananatili ang dim kahit may `NO_COLOR`, para hindi magmukhang bago ang lumang numero. Mula 90% pataas, iminumungkahi rin ng linya ang `→ ccam next --auto --continue`, maliban kung nagwa-wrap ito ng sarili mong status line command. Kung may status line command na ang isang account, pinapanatili ito ng ccam at inilalagay ang pangalan ng account sa unahan. Sine-save din ng status line ang mga numero nito, na ginagamit ng `ccam usage` kapag hindi sumasagot ang endpoint ([ang status line collector](#the-status-line-collector)).

Walang option ang `ccam statusline install`. Isinusulat nito ang command na `ccam statusline` sa `settings.json` ng bawat account. Binabasa ng command na iyon ang status line JSON ng Claude Code mula sa standard input, at iisa ang option nito, ang `--wrap <command>`: isang dati nang status line command, na lalagyan ng pangalan ng account ang unahan ng unang linya ng output. Parehong tinatanggihan ng dalawa ang `--dry-run` na may `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Mga token at gastos: `ccam ccusage`

Ipinapakita ng `ccam usage` kung gaano na kalaki ang nagamit ng isang account sa bawat limit. Mga token at tinatayang gastos naman sa mga log ng usapan ng Claude Code ang binibilang ng [ccusage](https://ccusage.com). Kapag mag-isa itong pinatakbo, sa `~/.claude` at `~/.config/claude` lang nito hinahanap ang mga log ng Claude Code (o sa mga folder na itinuturo ng `CLAUDE_CONFIG_DIR`), kaya isang ccam account lang ang nakikita nito: ang in-import kung nasaan ito, sa `~/.claude`. Pinapatakbo ito ng `ccam ccusage` na nakatakda ang `CLAUDE_CONFIG_DIR` sa mga folder ng bawat account na may usapan, kaya iisang ulat ang sumasaklaw sa kanilang lahat:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

Kapag `ccam ccusage` lang, ipi-print nito ang daily report ng ccusage para sa lahat ng account. Binabasa muna ng ccam ang sarili nitong mga option, at mula sa unang argument na hindi para sa ccam, ipinapasa ang lahat sa ccusage gaya ng pagkaka-type mo: idinadagdag ng `daily --breakdown` ang gastos bawat model, at Claude Code lang ang sinasaklaw ng `claude monthly --json`, bawat buwan, bilang JSON. Ipinapakita ng `ccam ccusage -- --help` ang sariling help ng ccusage. `--config` lang ang argument na puwedeng baguhin ng ccam, para sa `bun x` at `npx` (sa ibaba).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

Nililimitahan ng `-a` (`--account`) ang ulat sa mga account na tinukoy mo, ayon sa pangalan o numero, na pinaghihiwalay ng kuwit o inuulit. Ipinapakita ng `blocks --active` ang kasalukuyang 5-oras na block, at may sariling block ang bawat account, kaya iisang account lang ang tukuyin dito.

Pinapatakbo ng ccam ang `ccusage` kung naka-install ito; kung hindi, ang `bun x ccusage`, at kung wala pa rin, ang `npx ccusage@latest`. Kinukuha ito ng huling dalawa mula sa npm. Nagsisimula ang mga ito sa sariling folder ng ccam (`~/.local/state/ccam/ccusage`), hindi sa folder kung nasaan ka, kaya hindi mapipili ng isang project doon kung ano ang patatakbuhin nila gamit ang `node_modules/.bin` nito, ang `bin` sa `package.json` nito o ang registry sa `.npmrc` nito. Ipi-print ng `ccam --dry-run ccusage` ang command na patatakbuhin nito, kasama ang `cd` papunta sa folder na iyon, sa halip na patakbuhin ito. Kapag wala sa mga ito ang available, sasabihin nitong i-install ang Node.js, Bun o ccusage. Sa Linux at macOS, pumapalit ang ccusage sa ccam; sa Windows, hinihintay ito ng ccam at lumalabas gamit ang exit code nito. Sa WSL, nilalaktawan ng ccam ang `ccusage`, `bun` o `npx` na nasa Windows drive, dahil tatakbo iyon bilang Windows program nang wala ang mga folder ng account.

- Sakop ng ulat ang mga account na may usapan sa folder nila (isang `projects` folder). Isang beses lang binibilang ang usapang shine-share ng mga account sa pamamagitan ng isang group.
- Sa `-a`, dinadala ng account na nagshe-share ng kasaysayan nito sa isang group ang mga usapan ng buong group, at sinasabi ng ccam kung kanino ang mga iyon: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- Iniuulat din ng ccusage ang iba pang coding tool na nakikita nito, gaya ng Codex, maliban kung tukuyin mo ang isa: Claude Code lang ang sakop ng `ccam ccusage claude daily`.
- Habang pinapatakbo ito ng ccam, sa `./.ccusage` at sa mga folder ng account lang binabasa ng ccusage ang settings nito (`ccusage.json`). Para gumamit ng ibang file, tukuyin ito gamit ang `--config`: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Dahil nagsisimula ang `bun x` at `npx` sa sariling folder ng ccam, ipinapasa sa kanila ng ccam ang `./.ccusage/ccusage.json` gamit ang `--config` kapag umiiral ang file na iyon at wala kang tinukoy, at ginagawa nitong buong path ang relative na `--config`. Mula sa folder ng ccam binabasa ng ccusage ang iba pang relative na path, gaya ng `--pi-path`, kaya ibigay nang buo ang mga iyon.
- Babasahin ng ccusage bilang dalawang folder ang folder na may kuwit sa path, kaya tinatanggihan ito ng ccam at binabanggit ang account; gamitin ang `-a` para hindi isama ang account na iyon.
- Command ng ccam ang `ccusage`, kaya sa `ccam run ccusage` sinisimulan ang account na pinangalanang ccusage; sinasabi iyon ng `ccam doctor`.

## Mga token bawat prompt: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

Binibilang ng `ccam tokens` ang mga token na ipinadala at natanggap sa nakaraang 24 oras, una sa bawat account at saka sa bawat isa sa 25 pinakabagong prompt, mula sa mga usapan sa computer na ito. Mas malayo ang tinitingnan ng `--hours`, itinatakda ng `--limit` kung ilang prompt ang ililista (0 para sa mga kabuuan lang), at nililimitahan ng `-a` ang ulat sa isang account. Ipinapakita nito ang mga numero, oras, model at pangalan ng mga project folder, at hindi kailanman ang teksto ng prompt o ng sagot. Hindi ito nangangailangan ng ibang program; para sa gastos, gamitin ang `ccam ccusage`.

Kapag nagshe-share ng kasaysayan ang mga account, ang batayan ng ccam ay ang account na isinulat ng Claude Code sa usapan at ang sarili nitong tala sa bawat usapang inilipat nito. Nakalista bilang `?` ang mga request na hindi masabi ng alinman sa dalawa kung kaninong account. Ang usapang itinuloy mo nang mano-mano bilang ibang account ay binibilang pa rin sa account na pinagsimulan nito.

## Paano ito gumagana

### Saan galing ang mga numero

Galing sa tatlong lugar ang mga numero:

- Ang usage endpoint ng Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, na tinatawag gamit ang sariling login ng bawat account. Hindi ito pampublikong dokumentado at puwedeng magbago; sasabihin sa iyo ng `ccam doctor` kapag nagbago ang format nito.
- Ang mga value na ibinibigay ng Claude Code sa status line command nito, na sine-save ng `ccam statusline`.
- Ang sariling lookup ng Claude Code, kapag may `usage_source = "claude"` ([sa itaas](#usage-from-claude-code-itself)).

Sabay-sabay na hinahanap ng ccam ang usage ng lahat ng account, tig-iisang lookup ang bawat isa, at iginuguhit ulit nito ang mga linya ng isang account sa sandaling sumagot ito. Puwedeng umabot nang 2 segundo ang pagkonekta, at 3 segundo ang kabuuang ibinibigay sa bawat account. Ang mga naka-save na numero ang ipinapakita ng account na pumalya o hindi sumagot sa oras, kaya hindi kailanman napapabagal ng isang mabagal na account ang iba. Hindi sumusunod ang ccam sa mga redirect, dahil ipapadala ng redirect ang token sa ibang lugar, at hanggang 1 MB lang ng sagot ang binabasa nito.

<!-- motion:usage-fetch -->

Sumasagot sa oras ang `personal` at `work`, kaya live na numero ang ipinapakita nila. Lumalampas sa 3 segundo ang `side`, kaya ang mga naka-save na numero nito ang ipinapakita ng ccam. Pagkatapos, gumuguhit ang ccam ng isang block bawat account at pinipili ang account na binabanggit sa huling linya.

Para sa isang account, ito ang mga pagsusuri ng ccam, ayon sa pagkakasunod-sunod:

<!-- motion:usage-cache -->

1. Sa `--source cache`, dumidiretso ito sa mga naka-save na numero.
2. Maliban kung nakatakda ang `--no-cache`, ginagamit ang live na resulta sa `~/.local/state/ccam/usage/<name>.json` na sinukat wala pang 60 segundo ang nakalipas, at hinuhusgahan ito ayon sa kasalukuyang oras: 0% ang ipinapakita ng window na nag-reset na mula noon, at hindi itinuturing na bago ang file na may petsang lampas sa orasan. Kaya isang request lang bawat account ang nagagamit kapag dalawang beses mong pinatakbo nang magkasunod ang `ccam usage`.
3. Binabasa ng ccam ang login mula sa `.credentials.json` (o sa macOS Keychain) nang hindi ito binabago, at ang bahaging `claudeAiOauth` lang nito. Kapag walang subscription login, `not logged in` ang resulta, o `no limits (API)` kapag may API key ang `.claude.json`. Kapag nag-expire na ang refresh token ng login, o binura na ito ng Claude Code, `` login expired → `ccam login <name>` `` ang ipinapakita at hindi na ito hinahanapan ng usage.
4. Hindi ginagamit ang expired na access token. Kapag walang `--refresh`, ipinapakita ng account ang mga naka-save na numero nito kasama ang ``access token expired; `ccam <name>` renews it when it starts``.
5. Kung hindi, tinatawag ng ccam ang endpoint. Itinuturing na expired na login ang 401 o 403 (`login expired: authentication failed (401)`), at error naman ang anumang ibang status o sagot na hindi nito mabasa; sa parehong kaso, ang mga naka-save na numero ang ginagamit. `cancelled` ang sinasabi ng lookup na tinapos ng Ctrl+C. Ibig sabihin ng 429, sobrang dami na ng request na natanggap ng endpoint para sa account na ito: isinusulat ng ccam ang `<name>.pause` kasama ang oras kung kailan magtatanong ulit (`Retry-After`, o 5 minuto, hindi hihigit sa isang oras), ipinapakita ang mga naka-save na numero kasama ang `rate limited by the usage endpoint; asking again after 15:10`, at hindi tinatawag ang endpoint para sa account na iyon hanggang sa oras na iyon, kahit may `--no-cache`. Lalo lang hahaba ang rate limit kapag nagtanong agad ulit.
6. Isinusulat sa `<name>.json` ang maayos na sagot, kasama ang oras ng pagsukat.

Para sa mga naka-save na numero, kinukuha ng ccam ang pinakabagong naka-save na lookup (`<name>.json`, o `<name>.claude.json` mula sa mga lookup ng Claude Code). Kapag isinulat ang `<name>.statusline.json` pagkatapos nito, ipinapatong dito ang 5-oras at lingguhang window ng status line; nananatili naman ang mga model window, na wala sa status line, gaya ng pagkaka-save ng lookup. 0% ang ipinapakita ng window na nag-reset na mula nang i-save ang mga numero, dahil hindi na totoo ang lumang porsiyento. Kaya `0%` na walang oras ng reset ang ipinapakita ng `personal` sa halimbawa.

Dalawa ang format ng sagot ng endpoint. May array na `limits` ang mas bago, na may mga entry na `session` (5-oras), `weekly_all` at `weekly_scoped` (bawat model). May mga object na `five_hour`, `seven_day`, `seven_day_opus` at `seven_day_sonnet` naman ang mas luma. Binabasa ng ccam ang dalawa: nananaig ang array na `limits`, at pinupunan ng mga lumang object ang hindi nito sakop. Iniuulat bilang nagbagong format ang sagot na walang kahit anong limit, at sasabihin iyon sa iyo ng `ccam doctor`.

### Ang tala ng limit

Kapag pinahinto ng Claude Code ang isang turn sa usage limit, binabasa ng hook ng [ccam plugin](/docs/install#claude-code-plugin) ang tinanggihang request mula sa usapan: kung aling window ang puno (5-oras, lingguhan, Opus, Sonnet o Fable) at kung kailan ito magre-reset. Isinusulat nito iyon sa `~/.local/state/ccam/usage/<name>.limit.json`. Ipinapatong ng ccam ang tala sa anumang iba pang alam nito, mula sa bawat source: 100% ang turing sa bawat window na nasa tala hanggang sa reset nito, gaano man kaluma o kababa ang mga naka-save na numero, kaya hindi pinipili ulit ng `ccam next --auto`, `ccam pick`, `--fallback` at [`auto_switch`](/features/auto-switch) ang account bago iyon.

Puwedeng matapos ang isang limit bago ang oras ng reset nito, halimbawa kapag gumamit ka ng limit reset (`/limit-reset` sa Claude Code). Kaya para sa window na iyon, nananaig sa tala ang lookup sa usage endpoint, ng ccam man o ng Claude Code, na ginawa 5 minuto o higit pa pagkatapos ng limit at nagpapakitang mas mababa sa 100% ang window. Hindi kasama rito ang status line. Dahil sa 5 minutong iyon, hindi agad napipili ulit ang account na tinanggihan lang ngayon, batay sa mga numerong hindi pa nagpapakita ng limit.

Kapag wala nang ibang alam, ang tala lang ang ipinapakita ng account (`source: the usage limit Claude Code reported` kapag may `-v`). Walang isinusulat na tala ang hook para sa mga session na walang nagbabantay (mga `-p` run at background session), pero itinatala naman ng `ccam agent` ang mga limit na naaabot ng sarili nitong mga run. Wala rin itong isinusulat para sa pagpapahintong itinakda ng isang organisasyon (halimbawa, kapag naubos na ang usage nito o $0 ang limit ng isang group), na puwedeng alisin ng mga admin nito anumang oras. Inaalis ang tala kapag ginamit ang `ccam login` para mag-log in sa ibang Claude account; nabubura rin ito kapag binura mo ang file.

### Pag-renew ng mga token

Nagro-rotate ang mga refresh token: kapag ni-renew ang isa, may bago kang refresh token at hindi na valid ang luma. Kung ire-renew ng ccam ang login habang tumatakbo ang Claude Code bilang parehong account, mala-log out ang session na iyon. Kaya binabasa lang ng `ccam usage` ang mga token at hindi kailanman sinusulatan, maliban kung ipasa mo ang `--refresh`.

Hindi kailanman sumusulat ang ccam sa macOS Keychain. Para sa expired na login doon, sinisimulan nito ang Claude Code sa folder ng account gamit ang request na inilarawan [sa itaas](#usage-from-claude-code-itself): nire-renew ng Claude Code ang login habang nagsisimula ito, sa ilalim ng sarili nitong mga lock, kaya nananatiling naka-log in ang mga tumatakbong session ng account. Pagkatapos, itinatanong ng ccam sa usage endpoint ang usage gamit ang bagong token. Isang pag-renew lang ng isang login ang tumatakbo sa isang pagkakataon, at tumatanggi ang `ccam rename`, `remove` at `logout` habang may ganoon. Pagkatapos ng Ctrl+C, bibigyan ng 5 segundo pa ang pag-renew na nasimulan na bago hilingin ng ccam sa Claude Code na lumabas. Kung expired pa rin ang login pagkatapos, ipinapakita ng account ang `token not renewed: still expired after running Claude Code`.

Para sa login sa `.credentials.json`, ganito ang ginagawa ng ccam:

1. Tinatanggihan nito ang mga account na nirehistro kung nasaan ito gamit ang `ccam import`, dahil baka ginagamit ng karaniwang `claude` ang login na iyon nang hindi alam ng ccam.
2. Kumukuha ito ng lock file, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, para hindi kailanman sabay na mag-renew ng parehong token ang dalawang ccam process; habang hawak ito, ipinapakita ng account ang `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. Kinukuha rin ito ng `ccam rename`, `remove` at `logout`, at tumatanggi ang mga ito habang may isinasagawang pag-renew.
3. Habang hawak ang lock, tumatanggi ito kapag may tumatakbong session ng account, paano man ito sinimulan (sa ccam, sa karaniwang `claude`, sa isang IDE, o bilang background session kasama ang daemon sa likod nito, na mismong nagre-renew ng login), at nilalaktawan nito ang request kung ni-renew na ng ibang process ang token.
4. Wala itong ipinapadala habang hawak ng Claude Code ang sarili nitong mga lock para sa pag-renew sa account folder (`.oauth_refresh.lock`, `<folder>.lock`): ibig sabihin, nire-renew ng Claude Code ang login na iyon sa mismong sandaling iyon.
5. Ipinapadala nito ang refresh token sa token endpoint at naghihintay nang hanggang 30 segundo para sa sagot, ang parehong oras na ibinibigay ng Claude Code sa sarili nitong mga pag-renew. Kapag naipadala na, hindi na pinuputol ang request, kahit ng Ctrl+C: baka na-rotate na ng server ang refresh token, at ang sagot lang nito ang may dala ng bagong login. Tinatapos ng Ctrl+C o ng hangup ang ibang mga lookup, at lalabas ang ccam (130 pagkatapos ng Ctrl+C) kapag na-save na ang sagot.
6. Nagse-save ito sa ilalim ng write lock ng Claude Code (`.storage-write.lock`), at ang mga token field lang ng `.credentials.json`, ayon sa laman nito sa sandaling iyon, ang binabago nito: nananatili ang anumang isinulat ng Claude Code habang naghihintay ang ccam (gaya ng MCP sign-in), pinapanatili ang login na ni-renew nito sa panahong iyon, at hindi kailanman binabawi ang logout. Kapag sinabi ng sagot kung gaano katagal ang bisa ng bagong refresh token, iniimbak ito bilang `refreshTokenExpiresAt`, gaya ng ginagawa ng Claude Code.

Kapag hindi natuloy ang pag-renew, sinasabi kung bakit, sa linya ng account o sa itaas ng mga naka-save na numero nito: halimbawa, `token not renewed: a session is running`, o `login may be lost: …` kapag naipadala ang request pero hindi nagamit o hindi na-save ang sagot nito, kasama ang payong patakbuhin ang `ccam login <name>` kung hilingin ng Claude Code na mag-log in ka.

### Ang status line collector

Pinapatakbo ng Claude Code ang status line command at ipina-pipe dito ang isang JSON document. Mula rito, binabasa ng ccam ang pangalan ng model at ang `rate_limits`:

<!-- motion:usage-statusline -->

1. Nalalaman ng ccam ang account mula sa `CCAM_PROFILE`, na itinatakda ng ccam kapag sinisimulan nito ang Claude Code; kung wala ito, itinutugma nito ang `CLAUDE_CONFIG_DIR` sa mga account folder.
2. Binabasa ng ccam ang `rate_limits.five_hour` at `rate_limits.seven_day`. Walang rate limit sa JSON para sa mga API key account, o bago ang unang sagot ng session; sa ganoong kaso, walang sine-save.
3. Isinusulat ng ccam ang `~/.local/state/ccam/usage/<name>.statusline.json`. Ginagamit ito ng `ccam usage` kapag hindi sumasagot ang endpoint.
4. Ipi-print ng ccam ang `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. Inaalis ang model kapag hindi ito alam, at inaalis ang isang window kapag hindi alam ang usage nito; kasunod nila ang `Fable <bar> N% ↻<left>` kapag may window na iyon sa mga naka-save na numero (na may reset na hindi pa lumilipas), at inaalis ang bahaging `↻` kapag walang alam na reset na paparating ang isang window. Sa `--wrap`, pinapatakbo nito ang command mo gamit ang `sh -c` na may parehong input, at ipi-print ang output nito sa paraang ipinapakita ng Claude Code ang isang status line: bawat linyang hindi blangko, na may `[name]` sa unahan ng una. Pangalan lang ng account ang ipinapakita kapag pumalya ang command. Sa Windows, pinapatakbo nito ang command gaya ng ginagawa ng Claude Code: gamit ang Git Bash kapag naka-install ito, kung hindi ay gamit ang PowerShell.
5. Kapag nasa 90% o higit pa ang 5-oras o lingguhang usage at may iba pang account, ipinapakita ng ikalawang linya sa ilalim ng row ang `→ ccam next --auto --continue`, halimbawa `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. Walang ganitong pahiwatig sa output ng naka-wrap na command.

Walang sariling time limit ang naka-wrap na command: binibigyan ng Claude Code ng 10 minuto ang status line command at pinapahinto nito ang isang run kapag nagsimula ang mas bagong update, kaya ganoon pa rin ang paglabas ng mabagal na command gaya ng kapag walang ccam. Kapag tinapos ng Claude Code ang ccam, natatapos din ang command (sa Linux at macOS, kasama ang bawat process na sinimulan nito).

Isinusulat ng `ccam statusline install` ang `statusLine` sa `settings.json` ng bawat account, at pinapanatili ang ibang key ng object, gaya ng `padding`, `refreshInterval` at `hideVimModeIndicator`. Kapag may status line command na ang isang account, pinapanatili ito ng ccam bilang `--wrap '<old command>'`; sa Windows, bilang `--wrap-base64 <base64>`, na hindi kailangang i-quote sa alinmang shell. Kung ccam na ang pinapatakbo ng status line (mula sa ibang path, o naka-quote sa paraang isinulat ng mas lumang bersyon), pinapalitan ito ng ccam sa halip na i-wrap, at pinapanatili ang command na naka-wrap dito.

Sa Windows, isinusulat ang path papunta sa ccam gamit ang forward slash at `~` para sa home folder (`~/.local/bin/ccam.exe statusline`), na parehong naiintindihan ng Git Bash at PowerShell. Isinusulat nang buo ang path na kailangang i-quote, para sa shell na ginagamit ng Claude Code: `'…'` para sa Git Bash, `& '…'` para sa PowerShell. Isang beses lang isinusulat, sa pamamagitan ng link nito, ang `settings.json` na shine-share sa isang group, kaya nakukuha ito ng bawat account sa group. Kapag pinatakbo ulit, ipi-print nito ang `(already set)` para sa mga file na gumagamit na ng ccam.

## Kaligtasan at mga espesyal na kaso

- Hindi kailanman binabago ng `ccam usage` ang token file maliban kung ipasa mo ang `--refresh`. Kapag nag-expire ang isang access token, patakbuhin nang isang beses ang account gamit ang `ccam <name>` at ire-renew ito ng Claude Code. Kailangan ng `ccam login <name>` para sa login na tuluyan nang nag-expire.
- Hindi ginagalaw ng `--refresh` ang login file ng tumatakbong account (kahit sinimulan ang Claude Code nang walang ccam) o ng in-import na account, at iniiwan nito sa Claude Code ang mga Keychain login. Kapag tinanggihan ang pag-renew, ipinapakita ang mga naka-save na numero at ang dahilan (`token not renewed: …`).
- Hindi pampublikong dokumentado ang usage endpoint at puwede itong magbago. Kapag nangyari iyon, makikita mo pa rin ang mga naka-save na numero, at iuulat ng `ccam doctor` ang pagbabago sa format.
- Kapag walang naka-save na numero at walang sagot, `lookup failed:` at ang dahilan ang ipinapakita sa linya ng account, halimbawa `no saved usage` kapag may `--source cache`.
- Mga porsiyento at oras ng reset lang ang laman ng mga cache file, hindi kailanman mga token.

## Kaugnay

- [Paano pumipili ng account ang ccam](/docs/account-selection)
- [Pagpapatuloy sa limit](/features/next)
- [Awtomatikong pag-switch](/features/auto-switch)
- [Ano ang gagawin sa usage limit ng Claude Code](/guides/usage-limit-workflow)
- [Sanggunian ng mga command](/docs/commands)
