---
title: "Sanggunian ng mga command"
metaTitle: "Sanggunian ng mga command ng ccam"
description: "Bawat command at option ng ccam, mula sa ccam add at ccam <name> hanggang sa ccam usage, ccam next at ccam doctor."
updated: 2026-12-27
order: 5
translation: machine
sourceHash: "f980f020b5f4"
---

Ilagay ang `--dry-run` bago ang command para makita ang gagawin nito nang hindi talaga ito ginagawa, halimbawa `ccam --dry-run work`. Gumagana ito sa pagsisimula ng Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) at sa `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` at `doctor --fix`. Tinatanggap ito ng mga command na nagbabasa lang, gaya ng `list`, `usage`, `share` at `ext`, at wala rin namang binabago ang mga ito. Tinatanggihan ito ng iba sa halip na tumakbo, kasama ang `group rename`.

<!-- commands -->

## Pagdaragdag at pag-alis ng mga account

- Binubuksan ng `ccam add` ang wizard: pangalan, sign-in, mga group at shortcut.
- Idinadagdag ng `ccam add work --group default --group team` ang `work` nang walang wizard, at inilalagay ito sa dalawang group.
- Ginagawa rin ng `ccam add side --shortcut ccside` ang command na `ccside`, na nagsisimula ng `side`.
- Ginagawa ng `ccam add ci --no-login` ang `ci` nang hindi nagsa-sign in; mag-sign in mamaya gamit ang `ccam login ci`.
- Nagdadagdag ang `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` ng account na gumagamit ng API key sa halip na Claude login. Binabasa ng ccam ang key sa bawat pagsisimula at hindi nito iniimbak ang key ([Mga API key account](/features/api)).
- Nagdadagdag ang `ccam add ci --token-from env:CLAUDE_TOKEN_CI` ng account na nagsa-sign in gamit ang token mula sa `claude setup-token`, na binabasa sa bawat pagsisimula sa parehong paraan ([Mga setup-token account](/features/api#setup-token-accounts)).
- Isa-isang ina-log in ng `ccam login --expired` ang bawat account na hindi na gumagana ang login, kasama ang mga login na binura ng Claude Code.
- Ina-log out ng `ccam logout side` ang `side`, at nagtatanong muna ito kapag kasamang mawawala ang mga MCP sign-in.
- Pinapalitan ng `ccam rename work job` ang pangalan ng `work` at ginagawa itong `job`. Sa macOS, hindi nagbabago ang pangalan ng folder, dahil iniimbak ng Keychain ang login sa ilalim ng path ng folder.
- Nagtatanong muna ang `ccam remove side`, ina-log out ang account na pinamamahalaan ng ccam (iyong ccam ang gumawa ng folder, hindi ang inirehistro gamit ang `ccam import`) maliban kung may ibang account na may hawak ng parehong login, at inililipat ang folder nito sa `~/.local/share/ccam/trash`. Kapag inalis ang in-import na account, inaalis ito sa mga group nito, at nag-iiwan ng kopya ng bawat shared na item sa folder nito.
- Inirerehistro ng `ccam import ~/.claude-old --name old` bilang `old` ang folder na mayroon ka na, kung nasaan ito; hindi kailanman inililipat o kinokopya ng ccam ang isang login.

Kapag walang folder, hinahanap ng `ccam import` ang `~/.claude` at `~/.claude-*` at nagtatanong tungkol sa bawat isa. Iniuulat bilang `Skipped <path>: <reason>` ang folder na pumalya, at inirerehistro ang iba. Kung may gumagamit na ng pangalan ng isang folder, i-import nang hiwalay ang folder na iyon gamit ang `ccam import <folder> --name <name>`.

Tumatanggi ang `ccam rename`, `ccam remove` at ang mga command na `ccam group` na baguhin ang isang account habang tumatakbo ang Claude Code bilang account na iyon, paano man ito sinimulan (kasama ang mga background session). Isara muna ang session. Tumatanggi rin ang mga ito habang hindi pa tapos ang isang pagbabago ng group: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

Ipi-print ng `ccam list --json` ang bawat account kasama ang slot, shortcut, email at folder nito. Inililista ng array na `groups` ang mga group ng account, at itinutugma ng object na `share` ang bawat item (`mcp`, `settings`, `memory`, `extensions`, `history`) sa group na pinagmumulan nito, o sa `local`.

## Pagsisimula ng Claude Code

Sinisimulan ng `ccam <name|number> [arguments]` ang Claude Code bilang account na iyon. Hindi binabasa ng ccam ang mga argument na kasunod ng pangalan; ipinapasa nito ang mga iyon sa `claude` sa parehong pagkakasunod, at eksaktong kapareho ng sa `claude` mismo ang kilos ng standard input, exit code at mga signal. Opsyonal ang `--` pagkatapos ng pangalan.

Kapag may mga argument ang `ccam` pero walang pangalan ng account, gaya ng `ccam -p "summarise"`, ginagamit nito ang account na itinakda para sa kasalukuyang folder, o kung wala, ang default na account:

- Ginagawa ng `ccam folder work ~/code/company` na `work` ang account sa loob ng `~/code/company` at sa bawat folder sa ilalim nito.
- Inililista ng `ccam folder` ang mga folder na iyon at ang account na ginagamit sa kasalukuyang folder.
- Inaalis ng `ccam folder --remove ~/code/company` ang entry ng folder na iyon.
- Ginagawang default na account ng `ccam use work` ang `work`.

Para sa mga `-p`/`--print` run ang `--fallback` bago ang pangalan ng account, gaya ng sa `ccam --fallback work -p "fix the tests"`. Kapag naabot ng account ang usage limit nito, pinapatakbo ulit ng ccam ang parehong command bilang naka-log in na account na may pinakamaraming natitira, at ang output lang ng run na natapos ang ipi-print nito. Tingnan ang [Mga account ayon sa folder](/features/folder) at [Patakbuhin ulit sa limit](/features/next#run-again-at-the-limit).

Ang `--no-auto-switch` bago ang pangalan ng account, gaya ng sa `ccam --no-auto-switch work`, ay nagpapanatili sa session na iyon sa account nito sa usage limit, habang inililipat ng `auto_switch = true` ang iba. Tingnan ang [Panatilihin ang isang session sa account nito](/features/auto-switch#keep-one-session-on-its-account).

Ganito rin sinisimulan ng shortcut gaya ng `ccwork` ang account nito: ginagawa ng `ccwork --resume` ang ginagawa ng `ccam work --resume`. Tingnan ang [Mga shortcut](/docs/commands#shortcuts) sa ibaba.

## Mga shortcut

- Ginagawa ng `ccam shortcut work ccwork` ang shortcut na `ccwork` para sa `work`, o pinapalitan ang pangalan ng shortcut na mayroon na ito.
- Ipinapakita ito ng `ccam shortcut work`.
- Binubura ito ng `ccam shortcut work --remove`.

Command na ikaw mismo ang nagpangalan ang shortcut, at sinisimulan nito ang Claude Code bilang isang account. Gaya ng `ccam work`, ipinapasa nito sa Claude Code nang walang pagbabago ang bawat argument, kaya gumagana ang `ccwork --resume` at `ccwork -p "hi"` gaya ng inaasahan mo. Link ito papunta sa ccam sa `~/.local/bin`.

Opsyonal ang mga shortcut. Nagtatanong ang wizard ng `ccam add` kung gagawa ng shortcut, gumagawa naman ang `ccam add <name> --shortcut <command>` nang hindi nagtatanong, at ipinapakita ng `ccam list` ang shortcut ng bawat account, o `-` kapag wala.

Puwede lang sa pangalan ang mga character na a-z, 0-9, `.`, `-` at `_`. Hindi puwedeng ccam command ang pangalan, shortcut ng ibang account, o pangalan ng ibang program sa `PATH` mo, at hindi rin puwedeng file sa `~/.local/bin` na hindi ginawa ng ccam, gaya ng sarili mong kopya o link ng ccam. Kapag may shortcut na mano-manong in-edit sa `config.toml` na lumalabag sa mga patakarang ito, `claude` o `ccam` ang pangalan, o ibinigay sa dalawang account, hindi mag-lo-load ang `config.toml`, at babanggitin ng error ang account.

Hindi binabago ng `ccam rename` ang pangalan ng shortcut, at binubura ng `ccam remove` ang shortcut kasama ng account. Ginagawa ulit ng `ccam shims install` ang mga link ng lahat ng account, halimbawa pagkatapos mong ilipat ang ccam; kapag may file na nakaharang sa isang shortcut, tuloy pa rin ang iba.

## Usage at pag-switch

- Ipinapakita ng `ccam usage` (o `ccam u`) ang 5-oras at lingguhang usage ng bawat account. Iginuguhit itong muli ng `--watch` tuwing 60 segundo, ipi-print ito ng `--json` para sa mga script, at sa `--source claude`, ang Claude Code ang kumukuha nito, kaya walang token na ipinapadala ang ccam. Inuuna ng `--usable-first` ang mga account na may natitira.
- Kinukuha ng `ccam usage import` ang usage na sinukat ng ibang computer ([Usage mula sa ibang computer](/features/usage#usage-from-another-computer)).
- Binibilang ng `ccam tokens` ang mga token na ipinadala at natanggap ng bawat account at bawat prompt sa nakaraang 24 oras ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- Itinutuloy ng `ccam next --continue` ang huling usapan sa folder na ito bilang susunod na account; sa `--brief`, bilang bagong usapan mula sa buod ng huli.
- Sinisimulan ng `ccam next --auto` ang account na may pinakamaraming natitira. Inuuna ng `--max-usage 80` ang mga account na mas mababa sa 80%, at naghihintay ang `--wait` ng reset kapag walang account na may natitira.
- Ginagawa ng `ccam next -c --auto --dsp` ang dalawa, at sinisimulan ang Claude Code na may `--dangerously-skip-permissions`.
- Ipi-print ng `ccam pick` ang account na may pinakamaraming natitira para sa isang script, at nagsisimula ng worker doon ang `ccam "$(ccam pick)" -p "…"`.
- Nagpapatakbo ang `ccam agent "…"` ng task bilang ibang account, gaya ng subagent, at nagpapadala ng follow-up sa agent na iyon ang `ccam agent --resume <id> "…"`.
- Inililista ng `ccam agents` ang mga background session ng bawat account, at binubuksan ng `ccam attach 49ec0028` ang isa, ayon sa ID o pangalan nito, bilang account na nagsimula nito.
- Iniuulat ng `ccam ccusage claude daily` ang mga token at gastos ng Claude Code sa lahat ng account gamit ang ccusage, at ipinapakita ng `ccam ccusage -a work blocks --active` ang kasalukuyang 5-oras na block ng isang account.

**Mga seat ng Team at Enterprise.** Lumilipat din ang awtomatikong pagpili ng account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ang `n` sa dashboard at, kapag in-on mo na, ang [`auto_switch`](/features/auto-switch)) sa pagitan ng mga seat ng iisang Claude Team o Enterprise na organisasyon, at maaaring labag ito sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.

- Pare-pareho ang paraan ng pagpili ng `next --auto`, `--fallback`, `ccam pick` at `ccam agent` ([Paano pumipili ng account ang ccam](/docs/account-selection)): inuuna ang mga account na mas mababa sa `auto_max_usage` (`config.toml`, default 100), ayon sa `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` o `balance`; ang tab na Settings ng dashboard ang nagtatakda nito), at kasama sa bilang ang lingguhang window ng `--model`. Hindi nila kailanman pinipili ang account na nasa 100% (100% ang turing sa window na iniulat ng Claude Code na puno, hanggang sa reset nito) o ang API key login, at nananatili sila sa organisasyon ng account na pinagmulan nila (`--cross-org` o `cross_org = true` para maghanap nang mas malawak). Kapag `use_priority = true`, mauuna ang mga account na may pinakamababang numero ng `priority` na may natitira pa ([Priority](/docs/account-selection#priority)).
- Inilalagay ang value ng `--wait` pagkatapos ng `=` (`--wait=2h`); kapag may espasyo, tinatanggihan ito kasama ang isang pahiwatig. Kapag walang mapipili, lumalabas ang mga ito na may code 75, o kapag may `--wait`, hinihintay nilang mag-reset ang unang account.
- Dinadala ng `ccam next --continue` ang usapan kahit sa pagitan ng mga account na hindi nagshe-share ng kasaysayan: sa ganoong kaso, kinokopya ito ng Claude Code sa bagong account. Sa `--brief`, bagong usapan ang sinisimulan ng bagong account, mula sa buod ng huling usapan na isinulat ng ccam nang walang model ([`--brief`](/features/next#brief)).
- Hindi gaya ng `ccam <name>`, binabasa ng `ccam next` ang sarili nitong mga option, kaya inilalagay pagkatapos ng `--` ang mga option ng Claude Code; kapag wala ito, humihinto ang ccam na may `unknown flag`.
- Nagpapatakbo ang `ccam agent` ng task gamit ang `claude -p` sa folder na ito bilang account na iba sa tumawag dito, sa permission mode at effort ng tumawag na session, at ipi-print nito ang huling sagot ni Claude. Kapag naabot ng account na iyon ang limit nito, nagpapatuloy ang usapan bilang ibang account ([Mga subagent sa ibang account](/features/agent)). Sa loob ng herdr o ng Herdr app, pinapatakbo naman ng `--pane` ang task bilang interactive na Claude Code sa bagong pane o terminal, at puwede ring gamitin ang tumawag na account ([Sa herdr](/features/agent#in-herdr)).
- Sa loob ng Claude Code, ipinapasa ng `/ccam:switch [account]` ng plugin ang usapan, at `ccam hook` ang pinapatakbo ng mga hook nito.
- Kapag may `auto_switch = true` sa `config.toml` (Linux at macOS; naka-off bilang default), tinatapos din ng limit hook ang interactive session na sinimulan ng ccam at itinutuloy ito sa ibang account na may natitira, pero sa kauri lang nito: ibang seat ng parehong organisasyon, o ibang personal na plan ([`auto_switch`](/features/auto-switch)).

Tingnan ang [Pagpapatuloy sa limit](/features/next), [Pagpili ng account para sa mga script](/features/pick), [Mga subagent sa ibang account](/features/agent) at [Mga background session ng bawat account](/features/agents).

## Settings

- Inililista ng `ccam config` ang bawat setting at ang value nito, at ipinapaliwanag ng `ccam config --help` ang bawat isa.
- Binabago ng `ccam config set auto_max_usage 80` ang isang setting, matapos suriin ang value.
- Inaalis ng `ccam config set work.auto false` ang `work` sa mga awtomatikong pagpili; sinisimulan pa rin ito ng `ccam work`.
- Binabago ng `ccam config set work.slot 1` ang numero ng `work`. Pinagpapalit ang numerong ginagamit na.
- Ibinabalik sa default ng `ccam config unset auto_max_usage` ang isang setting.

Isinusulat ang mga setting ng isang account bilang `<account>.<setting>`: `auto`, `max_usage`, `priority` at `slot`. Ipi-print ng `ccam config get <setting>` ang isang value para sa script, at ipinapakita ng `ccam config path` kung nasaan ang `config.toml`. Ang ginagawa ng mga setting para sa awtomatikong pagpili ay nasa [Paano pumipili ng account ang ccam](/docs/account-selection#settings).

## Menu bar at Claude Desktop

- Inilalagay ng `ccam menubar install` ang usage ng bawat account sa menu bar ng macOS, gamit ang [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). Binubuksan din ng menu ang Claude Code bilang isang account, itinatakda ang default na account, at ino-on o ino-off ang awtomatikong pagpili para sa isang account. Inaalis ito ng `ccam menubar uninstall`.
- Nagbubukas ang `ccam desktop work` ng window ng Claude Desktop para sa `work`, katabi ng karaniwan mong window at ng mga window ng iba mong account. Inililista ng `ccam desktop` ang mga window, at binubura ng `ccam desktop work --delete` ang folder ng isa.

Experimental ang `ccam desktop` at gumagana ito sa macOS at Windows. Bawat window ay ang naka-install na app, na sinimulan sa sarili nitong data folder gamit ang `--user-data-dir`. Hindi dinodokumento ng Anthropic ang option na iyon para sa Claude Desktop, kaya maaaring tumigil sa pagtanggap nito ang isang susunod na bersyon. Mag-sign in nang isang beses sa bawat window: hindi nagkokopya ng login ang ccam at hindi nito sinusuri kung aling account ang sina-sign in mo. Hindi binabasa o binabago ang karaniwan mong Claude Desktop at ang data nito. Sa Windows, kailangang naka-install ang app kada user, at patuloy na tumatakbo ang isinarang window hanggang piliin mo ang **File**, saka **Exit**.

## Pag-share

- Inililista ng `ccam group` ang mga group, ang shine-share ng bawat isa, at ang mga account nito.
- Ginagawa ng `ccam group add team --items history --members work,side` ang group na `team`, na nagshe-share ng kasaysayan ng usapan sa pagitan ng `work` at `side`.
- Sa `ccam group set default --add history`, nagsisimulang mag-share ng kasaysayan ang bawat account sa `default`.
- Inilalagay ng `ccam group join team personal` ang `personal` sa `team`.
- Inaalis ng `ccam group leave team side --fresh` ang `side` sa `team`; dahil sa `--fresh`, magsisimula ito nang wala ang mga item ng group sa halip na may kopya.
- Ipinapakita ng `ccam share work` kung ano ang shine-share ng `work`, at kung aling group ang pinagmumulan.

Nagshe-share ang isang group ng mga item sa pagitan ng mga account nito. Puwedeng nasa ilang group ang isang account, pero iisang group lang ang pinagmumulan ng bawat item. Tingnan ang [pag-share sa pagitan ng mga account](/features/share).

## Pagkopya ng dati nang setup

- Kinokopya ng `ccam migrate` ang `~/.claude` sa group na `default`.
- Ipinapakita ng `ccam --dry-run migrate` ang plano, at wala itong kinokopya.
- Ang `settings.json` at mga MCP server lang ng `~/.claude-work` ang kinokopya ng `ccam migrate ~/.claude-work --group work --settings --mcp`, papunta sa group na `work`.
- Ang kasaysayan ng usapan lang ang kinokopya ng `ccam migrate --history --yes`, nang hindi nagtatanong.

Kinokopya ng `ccam migrate` ang `settings.json`, `CLAUDE.md`, mga extension at user MCP server mula sa isang Claude Code folder papunta sa isang group, kaya makukuha ang mga ito ng bawat account na nagshe-share ng mga item na iyon. Binabasa lang ang folder.

- Kinokopya lang ng `--settings`, `--memory`, `--extensions`, `--mcp` at `--history` ang mga item na binanggit mo. Kapag wala ang mga ito, pipili ka sa isang checklist sa terminal, na naka-check na ang lahat maliban sa kasaysayan ng usapan; kapag hindi terminal, kinokopya ang lahat maliban sa kasaysayan ng usapan.
- Gumagana rin ang `--mcp` kapag walang laman o wala ang `~/.claude` pero may mga server ang `~/.claude.json`.
- Pinipili ng `-g` o `--group` ang group.
- Kumokopya ang `-y` o `--yes` nang hindi nagtatanong, at pinapanatili nito ang kopya ng group kapag magkaiba ang isang file.

Hindi kinokopya ang mga MCP sign-in, dahil ila-log out ng kinopyang sign-in ang iba pang may hawak nito; binabanggit ng plano ang mga account na magsa-sign in gamit ang `/mcp`. Tingnan ang [pagkopya ng dati nang setup](/features/migrate).

## Mga MCP server

- Nagdadagdag ang `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` ng server na nagpapatakbo ng command, para sa bawat account ng group.
- Nagdadagdag ang `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` ng remote server, na may header na ipinapadala sa bawat request.
- Nagdadagdag ang `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` ng server mula sa JSON na tinatanggap ng `claude mcp add-json`.
- Inililista ng `ccam mcp list` ang mga server ng bawat group, at ang mga server na iisang account lang ang mayroon.
- Inililipat ng `ccam mcp import work gh` sa group nito ang server na `gh` na `work` lang ang mayroon.
- Inaalis ng `ccam mcp remove fs` ang isang server sa group.

Inililipat ng `ccam mcp import <account>` sa group nito ang mga server na ang account lang na iyon ang mayroon, kasama ang mga para sa iisang folder lang (karaniwang `claude mcp add`), na nilo-load na sa bawat folder pagkatapos. Nilalaktawan ang server kapag ginagamit na ng group ang pangalan nito para sa ibang definition; idagdag ang `--force` para palitan ang kopya ng group, na bina-back up muna ng ccam.

## Maintenance

- Sinusuri ng `ccam doctor` ang setup ng ccam nang walang binabago; inaayos naman ng `ccam doctor --fix` ang ligtas ayusin, nang may backup ([Pagsusuri at pag-aayos](/features/doctor)).
- Inilalagay ng `ccam statusline install` ang pangalan ng account at ang usage nito sa status line ng Claude Code.
- Ipinapakita ng `ccam ext` ang mga skill, command, MCP server at hook ng bawat account, at ang mga problemang pumipigil sa pag-load ng mga ito.
- Ginagawa ulit ng `ccam shims install` ang mga shortcut link.
- Ini-install ng `ccam update` ang pinakabagong release ng ccam, at sinasabi lang ng `ccam update --check` kung may mas bago.
- Inaalis ng `ccam uninstall` ang bawat account, ang mga folder ng ccam at ang ccam mismo.
- Ipi-print ng `ccam version`, `ccam -v` at `ccam --version` ang bersyon.
- Ipi-print ng `ccam completion bash` ang completion script para sa bash; ganoon din gumagana ang `zsh`, `fish` at `powershell`.

Sinusuri ng `ccam update` ang SHA-256 checksum ng release bago nito palitan ang ccam, at ini-install ng `--version v0.2.0` ang isang partikular na release. Gamit ang apt naman ina-update ang ccam na in-install mula sa `.deb` package. Tingnan ang [pag-update](/docs/install#update).

Inililista muna ng `ccam uninstall` ang mga aalisin nito at nagtatanong: ang bawat account, gaya ng ginagawa ng `ccam remove`, ang mga shortcut command, ang mga folder ng ccam at ang command na `ccam`. Naiiwan sa kinaroroonan nito ang in-import na folder. Tingnan ang [pag-uninstall](/docs/install#uninstall).

## Mga file

| Path | Laman |
| --- | --- |
| `~/.config/ccam/config.toml` | Mga account, group at settings (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Nasa itaas ang settings, bago ang unang `[[group]]`, `[[profile]]` o `[[folder]]`: kabilang sa isang table ang setting na nasa ilalim nito, kaya nagbababala ang ccam tungkol dito sa bawat pagsisimula at sa `ccam doctor`, at tumatanggi ang mga command na nagse-save ng config hangga't hindi ito nalilipat. Kapag sine-save ng ccam ang file, pinapanatili nito ang mga comment sa itaas at pagkatapos ng settings, table at account; pati ang sa account o group na pinalitan mo ng pangalan; nawawala ang sa account na tinanggal mo, pati ang mga comment sa loob ng value na umaabot ng ilang linya |
| `~/.local/share/ccam/profiles/<name>/` | Ang `CLAUDE_CONFIG_DIR` ng bawat account |
| `~/.local/share/ccam/desktop/<name>/` | Ang data folder ng window ng Claude Desktop ng bawat account |
| `~/.local/share/ccam/groups/<group>/` | Mga shared na settings, MCP server, extension at kasaysayan |
| `~/.local/state/ccam/` | Usage cache, mga tala ng limit, mga lock, mga tala para sa paglipat ng usapan at iba pang state (tingnan ang listahan sa ilalim ng table) |
| `~/.local/bin/<shortcut>` | Mga shortcut command gaya ng `ccwork`, na mga link papunta sa ccam |

Laman ng state folder:

- ang usage cache at mga tala ng limit (`usage/<name>.json`, `usage/<name>.limit.json`);
- ang mga oras ng huling paggamit;
- mga session marker at lock (`locks/`);
- ang mga shortcut na ginawa ng ccam (`shortcuts.json`);
- ang pagbabago ng group na hindi pa tapos (`group-change.json`);
- ang laman ng `~/.claude` at `~/.claude.json` noong huling tingnan ng ccam, para ang iaalok lang ng dashboard ay ang nagbago mula noon (`claude-home.json`);
- ang mga talang iniiwan ng `/ccam:switch` at ng limit hook (`handoff/<account>/<session>.json`);
- kung kailan huling pinili ng `ccam pick`, `ccam agent` o `auto_switch` ang bawat account (`picks/<name>`; 2 minuto ang bisa ng isang pick);
- kung kailan lumipat ang isang usapan sa ibang account, at sa alin, na itinatabi nang 180 araw (`moves/<session id>`);
- ang mga buod ng `--brief`, na itinatabi nang 7 araw (`brief/<session>.md`);
- ang mga usapang pinatakbo ng `ccam agent`, na itinatabi nang 30 araw (`agent/<session id>.json`).

Binabago ng `XDG_CONFIG_HOME`, `XDG_DATA_HOME` o `XDG_STATE_HOME` kung nasaan ang mga folder na ito. Sa Windows, `%USERPROFILE%` ang `~`, at `<shortcut>.exe` ang mga shortcut.
