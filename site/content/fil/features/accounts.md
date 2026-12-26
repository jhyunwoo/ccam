---
title: "Pagdaragdag ng mga account"
description: "Magdagdag ng Claude Code account sa ccam add o ng dating folder sa ccam import, mag-sign in sa remote na makina, at ilista, i-rename o alisin ang mga account."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Hiwalay na Claude Code config folder na may sariling login ang bawat ccam account. Gumagawa ang `ccam add` ng account at nagsa-sign in dito, at nirerehistro naman ng `ccam import` ang folder na mayroon ka na, gaya ng `~/.claude`. Saklaw rin ng pahinang ito ang paglista, pagpapalit ng pangalan at pag-alis ng mga account.

## Paggamit

Sa anumang command na tumatanggap ng `<name|number>`, puwede mong ibigay ang pangalan ng account o ang slot number nito (ang column na `#` sa `ccam list`). Walang binabago ang `ccam list` at `ccam completion`, kaya tinatanggap ng mga ito ang `--dry-run`. Tinatanggihan naman ito ng mga command na nagbabago ng account (`add`, `login`, `logout`, `use`, `rename`, `remove` at `import`), na may mensaheng `` --dry-run is not supported by `ccam add`; nothing was changed `` (kasama ang pangalan ng command).

### Pagdaragdag ng account

```sh
ccam add
```

Kapag pinatakbo sa terminal nang walang option, nagbubukas ang `ccam add` ng wizard. Ito ang mga hakbang nito:

1. ang pangalan ng account, maliban kung nagbigay ka na;
2. kung paano magsa-sign in ang account: Claude login ngayon, API key, o Claude login mamaya;
3. kung aling mga group ang sasalihan, na naka-check ang `default` (kapag wala pang group, ipinapakita nito kung ano ang ishe-share ng group na `default`);
4. `Create a shortcut command for work? [y/N]`;
5. isang buod na kukumpirmahin mo.

Bumabalik nang isang hakbang ang `Esc`. Pagkatapos ng buod, ginagawa ng ccam ang account, at kung Claude login ngayon ang pinili mo, sinisimulan nito ang `claude auth login`, na nagbubukas ng sign-in page sa browser mo.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Nilalaktawan ang wizard kapag may alinman sa `--group`, `--no-group`, `--shortcut` o `--no-login`, o kapag pinatakbo ito nang walang terminal (halimbawa, mula sa isang pipe), at kailangan na ang pangalan. Ganito hinaharap ng ccam ang bawat option:

- `--shortcut <command>`: bago may gawin, sinusuri ng ccam ang pangalan ng command ayon sa [mga patakaran sa shortcut](/features/shortcuts), at ginagawa nito ang command sa `~/.local/bin` bilang huling hakbang. Kapag wala ang option na ito, walang shortcut na ginagawa.
- `--group <group>`: sa group na ito sasali ang account sa halip na sa `default`. Ulitin ito para sumali sa ilang group. Ginagawa ng ccam ang `default` kapag wala pa ito, pero tinatanggihan nito ang anumang ibang group na wala pa, at itinuturo ang `ccam group add`.
- `--no-group`: walang sasalihang group ang account at wala itong ishe-share.
- `--no-login`: ginagawa ng ccam ang account nang hindi nagsa-sign in. Mag-sign in mamaya gamit ang `ccam login <name>`.
- `--api --key-from <source>`: API key ang gagamitin ng account sa halip na Claude login ([Mga API key account](/features/api)).

May 1 hanggang 32 character ang pangalan ng account, mula sa `a-z`, `0-9`, `-` at `_`, at nagsisimula ito sa titik o numero. Hindi puwedeng puro numero ang pangalan, dahil slot 2 ang ibig sabihin ng `ccam 2`. Hindi rin puwedeng ccam command ang pangalan (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), kaya hindi kailanman malabo ang `ccam <name>`.

Ang unang account na idaragdag mo ang magiging default na account. Kapag walang `--group`, sumasali ang bagong account sa group na `default`. Ang unang account ang gumagawa ng group na ito, na nagshe-share ng mga MCP server, settings, `CLAUDE.md` at mga extension; tingnan ang [pag-share sa pagitan ng mga account](/features/share). Sa Windows, nali-link lang ang mga file kapag naka-Developer Mode. Kapag wala ito, `mcp` at `extensions` lang ang laman ng `default` na ginagawa ng unang account, at sinasabi ito ng ccam (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`). Sa ganitong kaso, tinatanggihan din ng ccam ang `--group` na tumutukoy sa group na nagshe-share ng settings, memory o history.

### Pag-sign in sa remote na makina

Sa SSH, puwedeng masira ang bahagi ng `claude auth login` na nasa browser. Naghihintay ang Claude Code sa sign-in sa isang callback server sa remote na makina (`http://localhost:<port>/callback`), pero sa computer mo tumatakbo ang browser na tumatapos ng sign-in. Doon, walang pinupuntahan ang address na iyon, kaya error gaya ng `ERR_CONNECTION_REFUSED` ang ipinapakita ng browser. Dala pa rin ng address ang one-time code, kaya kayang ihatid ito ng ccam:

<!-- motion:accounts-relay -->

Hindi ibinibigay ng ccam ang terminal mo sa Claude Code. Ikinokonekta nito ang standard input ng Claude Code sa isang pipe at kinokopya roon ang bawat linyang tina-type mo, kaya dumarating pa rin ang code na i-paste mo sa prompt na `Paste code here` ng Claude Code. Kapag callback address ang isang linya, tinatanggap lang ito ng ccam kung `localhost`, `127.0.0.1` o `[::1]` ang host, may port, `/callback` ang path, at parehong naroon ang `code` at `state`; puwedeng wala ang `http://`. Saka nagpapadala ang ccam ng request sa address na iyon mula sa server, na may 10 segundong timeout at hindi sumusunod sa mga redirect, gaya ng gagawin sana ng browser. Umaabot ang request sa callback server ng naghihintay na `claude auth login` (ang putol-putol na linya sa diagram). Natatanggap ng Claude Code ang code at sine-save ang login; sa Linux, sa `.credentials.json` sa account folder. Kahit anong linya ang i-paste mo, hindi kailanman kokontakin ng ccam ang ibang host.

Ipi-print ito ng ccam bago magsimula ang login:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Kapag nagtagumpay, ipi-print nito ang `→ Passed the sign-in to Claude Code on this machine.`

Habang naghihintay ng input ang login sa isang terminal, pinapatay ng ccam ang echo at line mode ng terminal at nagpapakita ito ng `*` para sa bawat character na tina-type mo, kaya hindi lumalabas sa screen ang na-paste na code o callback address. Ang ccam mismo ang gumagawa ng line editing: ipinapadala ng `Enter` ang linya, binubura ng `Backspace` ang isang character, at tinatapos ng `Ctrl+D` sa walang lamang linya ang input. Ibinabalik sa dati ang terminal kapag natapos ang login, at gayundin sa `Ctrl+C`, `SIGTERM` o `SIGHUP`, na tumatapos pa rin sa ccam. Kapag walang terminal sa standard input at standard error, kinokopya ang mga linya habang dumarating.

### Pagrehistro ng dati mo nang folder

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

Nirerehistro ng `ccam import` ang isang folder kung nasaan ito, bilang `dir` sa `config.toml`, sa halip na gumawa ng bago. Hindi nito kailanman inililipat o kinokopya ang folder: kapag kinopya ang refresh token, magla-log out sa isa't isa ang mga kopya.

Kapag walang folder argument, hinahanap nito ang mga hindi pa nakarehistrong `~/.claude` at `~/.claude-*` folder at nagtatanong tungkol sa bawat isa; ini-import naman ng `-y` o `--yes` ang bawat nahanap na folder nang hindi nagtatanong. Mula sa folder kinukuha ang pangalan (`main` ang `~/.claude`, `work` ang `~/.claude-work`, `acct2` ang `~/.claude-2`). Kung hindi makabuo ang ccam ng pangalan, o may gumagamit na ng pangalan, inililista nito ang folder kasama ang `--name` command na patatakbuhin mo. Iniuulat bilang `Skipped <path>: <reason>` ang nahanap na folder na pumalya, at ini-import ang iba.

Nirerehistro ng `ccam import ~/.claude-ops --name ops` ang iisang folder na iyon bilang `ops`; kapag walang `--name`, mula sa folder kinukuha ang pangalan gaya ng nasa itaas. Gumagana lang ang `--name` kasama ang isang folder, kaya tinatanggihan ang `ccam import --name ops` na may `--name needs a folder: ccam import <folder> --name ops`.

Tinatapos muna ng ccam ang lahat ng tanong, saka nito binabasa ulit ang `config.toml` at nirerehistro ang mga folder, kaya hindi nawawala ang mga pagbabagong na-save ng ibang ccam command habang naghihintay ito. Lumalabas ang mga linyang `✓` pagkatapos ng pag-save.

Kapag walang `CLAUDE_CONFIG_DIR`, iniimbak ng Claude Code ang `.claude.json` sa home folder mo, katabi ng `~/.claude`. Kaya kapag in-import mo ang `~/.claude` at wala itong sariling `.claude.json`, gagawa ang ccam ng link na `~/.claude/.claude.json` papunta sa `~/.claude.json`. Sa ganoon, iisang account ang nakikita ng karaniwang `claude` at ng `ccam main`.

Kung may sariling `.claude.json` ang `~/.claude` bukod sa `~/.claude.json`, hinahayaan ng ccam ang dalawa at sinasabi ito. Gagamitin ng `ccam main` ang nasa loob at ng karaniwang `claude` ang nasa labas, kaya magkahiwalay ang detalye ng login at ang mga MCP server ng dalawa. Para iisa na lang, palitan ng link ang file na nasa loob (iniuulat din ito ng [doctor](/features/doctor)).

Kapag pareho ang login sa folder at sa isang nakarehistrong account (kinopyang folder), sinasabi ito ng ccam: ang unang mag-renew ng login ang magla-log out sa isa pa, kaya patakbuhin muna ang `ccam login <name>` bago ito gamitin.

Walang group ang in-import na account hangga't hindi mo ito idinadagdag sa isa (`ccam group join <group> <name>`), at walang shortcut na ginagawa para rito.

### Paglista ng mga account at pagpili ng default

```sh
ccam list
ccam list --json
ccam use 2
```

Ipinapakita ng `ccam list` (o `ccam ls`) ang slot, pangalan, shortcut, email, mga group at huling paggamit, na may `*` bago ang default na account. Nasa column ng email ang account na kasalukuyang naka-log in sa folder (mula sa `.claude.json` nito); kapag iba ito sa itinala ng ccam, sumusunod ang itinala bilang `(was …)`:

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

Nagdadagdag ang `ccam list` ng column na `Organization` kapag kabilang ang mga account sa higit sa isang organisasyon (`personal` ang ipinapakita para sa mga personal na plan).

Ipi-print ng `ccam list --json` ang mga account bilang JSON para sa mga script. Object ang bawat account na may `slot`, `shortcut`, `name`, `email` (ang sa kasalukuyang login, gaya ng sa table), `default`, `dir`, `last_used` (wala kapag hindi pa kailanman sinimulan ang account), `groups`, `share`, `plan` at `org`. Itinutugma ng `share` ang bawat item (`mcp`, `settings`, `memory`, `extensions`, `history`) sa group na pinanggagalingan nito, o sa `"local"`.

Ginagawang default ng `ccam use 2` ang account na nasa slot 2: ang account na sinisimulan kapag wala kang ibinigay na pangalan ng account at walang [folder](/features/folder) na may nakatakdang account. `default` lang sa `config.toml` ang binabago nito, at wala itong option.

### Muling pag-sign in at pag-log out

```sh
ccam login work
ccam login --expired
```

Ina-log in ulit ng `ccam login work` ang dati nang account na `work`, gaya ng ginagawa ng `ccam add` ([Paano ito gumagana](#how-it-works), hakbang 5 at 6). Sa Claude Code, pahiwatig lang sa login page ang email, kaya puwedeng ibang Claude account na ang naka-sign in kaysa dati. Ikinukumpara ng ccam ang bagong login sa `[profile.login]` at sinasabi kapag ganoon (`ccam: this login is other@company.com, but work was dev@company.com before.`). Pinapanatili nito ang bagong login at sinasabi kung paano ito babawiin: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Kapag nag-log in sa ibang Claude account, inaalis din ang [tala ng limit](/features/usage#the-limit-record) ng account, dahil sa ibang account ang mga limit na iyon. Kapag may isa pang ccam account na naka-log in sa parehong Claude account, nagbababala ang ccam na iisa ang usage limit ng dalawa.

Isa-isang ina-log in ng `ccam login --expired` ang bawat account na hindi pa kailanman naka-log in o nag-expire na ang login: nag-expire ang refresh token nito, o binura ng Claude Code ang login matapos itong tanggihan ng server. Bago bumukas ang unang browser, sinusuri nito kung masa-save ang `config.toml`. `--expired` lang ang option ng `ccam login`.

```sh
ccam logout side
```

Pinapatakbo ng `ccam logout side` ang `claude auth logout` sa account at binubura ang naka-save na email; naiiwan ang tala ng login, kaya ikinukumpara rito ang susunod na login. Binabawi ng Claude Code ang login at binubura ang lahat ng iniimbak nito para sa account, pati ang mga sign-in sa MCP server. Kaya binabalaan ka muna ng ccam at nagtatanong ito kapag:

- may hawak na mga MCP sign-in ang login;
- tumatakbo ang account (mala-log out din ang mga session nito);
- hawak din ng folder ng ibang account ang parehong login (kinopyang folder), na mababawi rin ng logout.

Halimbawa:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

Sa `-y` o `--yes`, nagla-log out ito nang hindi nagtatanong. Para mag-log in bilang ibang Claude account, sapat na ang `ccam login <name>`, at pinapanatili nito ang mga MCP sign-in.

### Pagpapalit ng pangalan at pag-alis ng mga account

```sh
ccam rename side personal
ccam remove personal
```

Ginagawang `personal` ng `ccam rename side personal` ang pangalan ng account na `side`. Lumilipat sa bagong pangalan ang folder ng account, ang state na iniimbak ng ccam sa ilalim ng pangalan nito at ang mga tala ng session. Nananatili itong default na account kung default ito dati, at hindi nagbabago ang pangalan ng shortcut command nito, na gumagana pa rin. Wala itong option.

Nagtatanong muna ang `ccam remove personal`. Saka nito ina-log out ang account kung ccam ang gumawa ng folder nito, inililipat ang folder sa trash sa `~/.local/share/ccam/trash/` at binubura ang shortcut ng account. Sa `-y` o `--yes`, nag-aalis ito nang hindi nagtatanong. Naiiwan ang folder at ang login ng account na nirehistro gamit ang `ccam import` ([Kaligtasan at mga espesyal na kaso](#safety-and-edge-cases)).

Parehong tumatanggi ang dalawang command habang tumatakbo ang Claude Code bilang account na iyon. Nasa [Pagpapalit ng pangalan at pag-alis](#rename-and-remove) kung ano ang lumilipat, sa anong pagkakasunod-sunod, at kung kailan naiiwan sa lumang pangalan ang folder.

### Shell completion

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

Nagpi-print ang `ccam completion zsh` ng zsh completion script na nagko-complete din ng mga pangalan ng account; sa halimbawa, sine-save ito sa unang folder ng `fpath` ng zsh. Ganoon din gumagana ang `bash`, `fish` at `powershell`, at pumapalya ang anumang ibang shell na may `only bash, zsh, fish and powershell are supported`.

## Paano ito gumagana

Ganito ang pagkakasunod-sunod kapag nagdagdag ng account: ginagawa ang folder nito, sumasali ito sa mga group nito, sine-save ang config, nagsa-sign in ito, at ginagawa ang shortcut. Kapag pinatakbo mo ang `ccam add work --shortcut ccwork`, ito ang mga hakbang ng ccam:

<!-- motion:accounts-add -->

1. Sinusuri ng ccam ang pangalan at ang shortcut bago ito may gawin.
2. Ginagawa ng ccam ang `~/.local/share/ccam/profiles/work/` na may mode na `0700`, at ibinibigay sa account ang pinakamababang bakanteng slot number, kaya nagagamit ulit ang numero ng inalis na account. Ang unang account ang nagiging default.
3. Sumasali ang account sa mga group nito (`default`, maliban kung iba ang sinasabi ng `--group` o `--no-group`; ang unang account ang gumagawa ng `default`), at nili-link ng ccam ang bago at walang lamang folder sa mga ito, halimbawa ang `settings.json` sa `groups/default/settings.json`. Kapag pumalya ito, inaalis ang bagong folder, dahil haharangin ng natirang folder ang bawat pagsubok ulit na may `folder already exists`.
4. Sine-save ang account sa `~/.config/ccam/config.toml` gamit ang pansamantalang file, `fsync` at `rename`, kaya hindi kailanman mag-iiwan ng kalahating naisulat na config ang isang crash.
5. Sinisimulan ng ccam ang `claude auth login` na nakatakda ang `CLAUDE_CONFIG_DIR` sa account folder, kasama ang `--email` na may huling email ng account para napunan na ang login page. Kapag pumalya ang login, naiiwan ang account, at ipi-print ng ccam ang error at sasabihan ka nitong patakbuhin ang `ccam login work` mamaya.
6. Binabasa ng ccam ang `oauthAccount` mula sa `profiles/work/.claude.json`: ang email, ang mga ID ng account at ng organisasyon, ang pangalan ng organisasyon at ang plan (`claude_max`, `claude_team` …). Puwedeng ilang megabyte ang file na iyon, kaya hinahanap lang ng ccam ang iisang key sa halip na i-parse ang buong file. Itinatabi ng ccam ang mga detalyeng ito sa `[profile.login]` sa `config.toml`.
7. Nili-link ng ccam ang `~/.local/bin/ccwork` sa ccam binary, na naghahanap ng `argv[0]` sa `config.toml` kapag nagsisimula ito, at itinatala ang link sa `~/.local/state/ccam/shortcuts.json`. Kapag hindi magawa ang link, idinadagdag pa rin ang account, sinasabi ng ccam kung bakit (`Could not create shortcuts: …`), at ipinapakita ng buod ang `shortcut: ccwork (not created; see above)`.

Puwedeng umabot nang ilang minuto ang login, at baka may ibang ccam process na mag-save ng config habang naghihintay. Kaya binabasa ulit ng mga command na naghihintay ang `config.toml`, inilalapat ang iisang pagbabago (dito, ang email) at saka nagse-save. Sa parehong dahilan, binabasa ulit ng `ccam remove` ang config pagkatapos ng tanong nito.

### Pagpapalit ng pangalan at pag-alis

Kumikilos ang `ccam rename` at `ccam remove` sa folder ng account at sa mga iniimbak ng ccam sa ibang lugar sa ilalim ng pangalan ng account. Ito ang mga iyon:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- ang mga usage cache na `~/.local/state/ccam/usage/<name>.json` at `<name>.statusline.json`;
- ang tala ng limit na `<name>.limit.json`;
- ang mga tala ng session sa `~/.local/state/ccam/handoff/<name>/`.

Ganito ang pagkakasunod-sunod ng `ccam remove work`:

<!-- motion:accounts-remove -->

1. Tumatanggi muna ang `ccam remove` kung tumatakbo ang account, saka nagtatanong, at sumusuri ulit pagkatapos mong sumagot (para mahuli ang session na sinimulan habang bukas ang tanong).
2. Bago may baguhin, sinusuri nito kung masa-save ang `config.toml`.
3. Kung nagshe-share ng mga extension ang account, isinusulat ulit ng ccam ang `installed_plugins.json` at `known_marketplaces.json` ng group, dahil nag-iimbak ang Claude Code ng mga absolute na plugin path na puwedeng dumaan sa folder ng account na ito.
4. Pagkatapos, ina-log out ang managed na account (ang account na ccam ang gumawa ng folder, hindi ang nirehistro gamit ang `ccam import`): pinapatakbo ang `claude auth logout` sa folder nito, kaya walang gumaganang login na naiiwan sa trash (o, sa macOS, sa isang Keychain item na ipinangalan sa folder, na mamanahin ng susunod na account na may ganoong pangalan). Nilalaktawan ito para sa API key account, at kapag hawak din ng folder ng ibang account ang parehong login, na mababawi rin ng logout. Iniuulat ang logout na pumalya, at itinutuloy ang pag-alis.
5. Inililipat ng ccam ang folder sa `~/.local/share/ccam/trash/<name>-<time>/`, inaalis ang account sa `config.toml`, binubura ang mga path na ito para hindi mamana ng susunod na account na may parehong pangalan, at inaalis ang link ng shortcut: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Kapag hindi pa rin ma-save ang `config.toml` sa huli, ibinabalik ang folder mula sa trash. Para maibalik ang inalis na account, ilipat pabalik ang folder mula sa trash at mag-log in ulit.

Pinapalitan ng `ccam rename` ang pangalan ng folder at isinusulat ulit ang mga plugin path sa `plugins/` nito mula sa lumang folder papunta sa bago. Inililipat nito ang mga path na ito sa bagong pangalan at pinapanatiling default ang account kung default ito dati. Ina-update din nito ang mga tala ng session, kaya nahahanap pa rin ang mga ito ng `ccam next --continue`. Hindi nagbabago ang pangalan ng shortcut command. Kapag pumalya ang pagsulat ulit ng mga plugin path, o hindi ma-save ang `config.toml`, ibinabalik ang dating pangalan ng folder.

Sa macOS, at sa Windows kapag iniimbak ng Claude Code ang mga login sa Credential Manager, naiiwan sa lumang pangalan ang folder mismo, dahil naka-store ang login at ang mga MCP sign-in sa ilalim ng path ng folder, at mala-log out ang inilipat na folder. Kaya itinatala ng config ang folder bilang `folder` katabi ng bagong pangalan, at sinasabi ng ccam ang `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Kaligtasan at mga espesyal na kaso

- Tumatanggi ang `ccam rename` at `ccam remove` habang tumatakbo ang account, na may ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, dahil patuloy na nagsusulat ang session sa folder. Saklaw ng pagsusuri ang Claude Code paano man ito sinimulan: sa ccam, sa karaniwang `claude`, sa isang IDE, sa mga background session at sa daemon nila.
- Tumatanggi ang `ccam rename`, `ccam remove` at `ccam logout` habang nire-renew o binabago ng ibang ccam process ang login na iyon: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Habang may pagbabago sa group na isinasagawa ng ibang ccam process, tumatanggi ang `ccam rename` at `ccam remove` na may `another ccam process is changing the groups right now; try again when it is done`; kapag may pagbabagong huminto sa kalagitnaan, na may ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- Sa in-import na account, pinapanatili ng `ccam remove` ang folder at ang login nito, para sa karaniwang `claude`. Kung nasa mga group ang account, aalis muna ito sa mga iyon gaya ng ginagawa ng `ccam group leave`: nagiging kopya ng nasa group ang bawat shared na item sa folder, at napupunta ang mga MCP server ng group sa `.claude.json` nito. Saka inaalis ang rehistro nito: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Inililipat sa `<folder>/.ccam-backup/mcp-<time>` ang mga backup ng `.claude.json` nito na ginawa ng ccam; kung hindi mailipat, naiiwan ang mga ito sa `~/.local/state/ccam/mcp/<name>/backups`, at sinasabi iyon ng mensahe. Hindi inililipat sa trash ang `~/.claude` mo.
- Hindi puwedeng iisa ang folder ng dalawang account: hindi maglo-load ang `config.toml` na dalawang beses nagbabanggit ng iisang folder.
- Tinatanggihan ng `ccam add` ang pangalang may folder na sa `profiles/`, at itinuturo nito ang `ccam import`. Sa macOS, humihinto rin ito kapag may hawak pa ang Keychain na login o mga MCP sign-in para sa path ng bagong folder, na iniwan ng mas lumang bersyon ng ccam, at binabanggit nito ang command na `security delete-generic-password` na nag-aalis sa mga iyon. Kapag hindi ma-save ang `config.toml`, inaalis ulit ang bagong folder.
- Tinatanggihan ng `ccam import` ang folder na nakarehistro na, ang path na hindi folder, at ang pangalang gamit na. Nagbababala rin ang ccam kapag kopya ng `~/.claude` ang folder (parehong login), kahit hindi nakarehistro ang `~/.claude` mismo.
- Nagtatanong muna ang `ccam logout` kapag tumatakbo ang account; hindi ito sinusuri ng `ccam login`.
- Kapag hindi maabot ng relay ang Claude Code, halimbawa kapag tapos na ang login, ipi-print nito ang `ccam: could not pass the sign-in to Claude Code:` kasama ang dahilan. Kadalasan, kapag HTTP error, nag-expire na ang code; simulan ulit ang login.

## Kaugnay

- [Unang setup](/docs/quick-start)
- [Pag-switch ng account](/features/launch)
- [Mga shortcut command](/features/shortcuts)
- [Pag-share sa pagitan ng mga account](/features/share)
- [Mga API key account](/features/api)
