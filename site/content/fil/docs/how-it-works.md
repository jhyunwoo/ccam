---
title: "Paano gumagana ang ccam"
description: "Paano inilalagay ng ccam sa sariling folder ang bawat Claude Code account, sinisimulan ito sa mga 4 ms, nagshe-share gamit ang link at alam ang usage ng lahat."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

Launcher ang ccam. Binibigyan nito ang bawat account ng sariling config folder ng Claude Code, sinisimulan ang Claude Code gamit ang folder na iyon, at pagkatapos ay hindi na nakikialam: ang Claude Code na ang bahala sa lahat ng iba pa, gaya ng dati. Kaunti lang ang mga bahaging kasangkot, at kapag kilala mo ang mga ito, mahuhulaan mo ang gagawin ng ccam: kung aling account ang gagamitin ng isang command, ano ang shine-share ng mga account, saan galing ang mga numero ng usage at kailan tumatakbo pa ang ccam.

## Folder ang isang account

Iniimbak ng Claude Code ang login, settings at kasaysayan ng usapan nito sa iisang folder: ang `~/.claude` bilang default, o ibang folder kapag may itinakda ang `CLAUDE_CONFIG_DIR`. Ganoong folder ang isang ccam account: `~/.local/share/ccam/profiles/<name>/` para sa account na ginawa ng ccam, o isang folder na inirehistro mo kung nasaan ito gamit ang `ccam import`, gaya ng `~/.claude`. Nakalista sa [Ipinaliwanag ang CLAUDE_CONFIG_DIR](/guides/claude-config-dir) ang laman ng folder.

Nananatili ang login kung saan ito inilagay ng Claude Code: sa `.credentials.json` sa loob ng folder, o sa macOS, sa Keychain sa ilalim ng path ng folder. Hindi kailanman kinokopya o inililipat ng ccam ang isang login. Nakalista sa `~/.config/ccam/config.toml` ang mga account, ang mga group at ang mga patakaran sa folder, at ito lang ang configuration file na binabasa sa pagsisimula.

## Pagsisimula ng Claude Code

Pare-pareho ang mga hakbang ng bawat pagsisimula, mula sa command line hanggang sa Claude Code:

<!-- motion:launch -->

1. Binabasa ng ccam ang `config.toml` at hinahanap ang account ayon sa pangalan o numero. Kapag walang pangalan, kinukuha nito ang account ng folder o ang default na account ([Paano pumipili ng account ang ccam](/docs/account-selection#starting-without-an-account-name)).
2. Hinahanap nito ang executable na `claude`. Naka-cache ang path sa `~/.local/state/ccam/claude-path` kasama ang modification time ng file at isang hash ng `PATH`, kaya maghahanap lang ulit ang ccam sa `PATH` kapag nagbago ang isa sa mga iyon. Puwede kang magtakda ng sarili mong path sa `claude_bin` sa `config.toml` (ine-expand ang `~/`). Kapag hindi executable file ang path na iyon, humihinto ang pagsisimula bago pa may maisulat, na may `claude_bin X is not an executable file. Check claude_bin in config.toml`. Tinatanggihan ang `claude` na ang ccam mismo, dahil tatawagin lang nito ang sarili nang paulit-ulit.
3. Sinusuri nito ang mga link sa pagitan ng account folder at ng mga group nito, sa isa o dalawang system call bawat item. Kapag may nawawalang link, ginagawa ito agad. Kapag may panganib na mawalan ng data, humihinto ang pagsisimula at itinuturo nito ang `ccam doctor --fix`.
4. Idinadagdag nito ang mga MCP server ng group bilang iisang argument na `--mcp-config=<path>`, bago ang sarili mong mga argument ([Mga shared na MCP server](/features/mcp)).
5. Itinatala nito ang session sa `~/.local/state/ccam/locks/profile-<name>/`, para malaman ng ibang ccam command na tumatakbo ang account. Nagbababala rin ito kapag may ibang session na tumatakbo sa parehong folder at gumagamit din ng kasaysayan ng usapan ng account na ito. Hindi napapahinto ang pagsisimula kapag hindi maisulat ang tala: `ccam: could not mark the session as running (…); starting Claude Code anyway`. Kapag sinusuri kung tumatakbo ang isang account, binabasa rin ang sariling mga tala ng Claude Code sa account folder, kaya nakikita rin ang Claude Code na sinimulan nang walang ccam: ang karaniwang `claude`, isang IDE, mga background session.
6. Itinatakda nito ang title ng terminal sa `claude · <name>`, isinusulat ang oras ng pagsisimula sa `~/.local/state/ccam/last-used/<name>`, at pinapalitan ang sarili ng `claude` gamit ang `exec`.

Nagsisimula ang Claude Code na nakatakda ang `CLAUDE_CONFIG_DIR` sa account folder at ang `CCAM_PROFILE` sa pangalan ng account. Binubura ng ccam ang anumang minanang value ng dalawang variable na ito, pati ang minanang `CCAM_RELAY`. Para sa `~/.claude` na inirehistro gamit ang `ccam import`, ginagawa rin nitong walang laman ang `CLAUDE_SECURESTORAGE_CONFIG_DIR` sa macOS at Windows, para iisang naka-store na login ang gamitin ng account at ng karaniwang `claude` (ang Keychain, o ang Credential Manager).

Dahil pinapalitan ng ccam ang sarili nito ng `claude`, hindi ito naiiwan sa memory. Diretso sa Claude Code ang mga keystroke at signal mo, sa Claude Code mismo galing ang exit code, at dumarating sa Claude Code ang mga argument nang eksakto gaya ng pagkaka-type mo, nang hindi dumadaan sa shell string. Walang `exec` ang Windows, kaya roon, sinisimulan ng ccam ang `claude.exe` bilang child process na may parehong environment, mga argument at console, hinihintay itong matapos, at lumalabas na may exit code nito. Direktang umaabot sa Claude Code mula sa console ang Ctrl+C, kaya hindi ito pinapansin ng ccam habang naghihintay.

Sa susunod na pagsisimula na ginagawa ang anumang kailangang gawin pagkatapos ng session, gaya ng pagpansin sa MCP server na idinagdag mo gamit ang `claude mcp add`.

Ganito rin ang dinadaanan ng shortcut gaya ng `ccwork`. Nakikilala ito ng ccam sa pangalang ginamit sa pagsisimula nito, at ang `ccam <name>` sa unang argument nito. Ang mga ccam command lang, gaya ng `ccam usage`, ang dumadaan sa buong command parser ng ccam:

<!-- motion:launch-route -->

Mga 4 ms ang idinadagdag ng ccam bago magsimula ang Claude Code, at 10 ms ang budget na ipinapatupad ng `scripts/perf-check.sh`. Para makita kung gaano katagal ang bawat hakbang, itakda ang `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Pag-share gamit ang mga group

Shine-share ng isang group sa mga account nito ang mga item na pinili mo, gamit ang iisang folder, ang `~/.local/share/ccam/groups/<group>/`. Sa bawat account, link papunta sa kopya ng group ang kopya ng shared na item, kaya lumalabas sa lahat ng account ang pagbabagong ginawa sa isa. Ito ang mga item: mga MCP server, `settings.json`, ang global na `CLAUDE.md`, mga extension (agent, command, skill, plugin, output style at rule) at kasaysayan ng usapan. Ang una mong account ang gumagawa ng group na `default`, na nagshe-share ng lahat maliban sa kasaysayan ng usapan.

Hindi kailanman shine-share ang mga login file na `.credentials.json` at `.claude.json`: nagli-link lang ang ccam ng mga path mula sa isang nakapirming listahan, at wala roon ang dalawang ito. Bago maglipat ng anuman, nagpapakita ang ccam ng plano at nagtatabi ng backup ng anumang papalitan nito. Buong ipinapaliwanag ang mga group sa [Pag-share sa pagitan ng mga account](/features/share).

## Saan galing ang mga numero ng usage

Sabay-sabay na tinatanong ng `ccam usage` ang usage endpoint ng Anthropic tungkol sa bawat account, gamit ang sariling login ng bawat isa, at naghihintay nang hindi hihigit sa 3 segundo bawat account. Muling ginagamit ang mga numerong wala pang 60 segundo ang tanda. Kapag hindi sumagot ang isang account, ipinapakita ng ccam ang huling mga numerong na-save nito, kasama ang mga na-save ng status line habang nagtatrabaho ka. Sa `usage_source = "claude"`, ang Claude Code mismo ang kumukuha ng mga numero at walang token na ipinapadala ang ccam.

Kapag pinahinto ng Claude Code ang isang session dahil sa usage limit, itinatala ng ccam plugin kung aling window ang napuno at kung kailan ito magre-reset. Hanggang doon, itinuturing na 100% ang window na iyon anuman ang sabihin ng ibang mga numero, maliban kung magpakita ulit ng natitira rito ang isang usage lookup na ginawa 5 minuto o higit pa pagkatapos ng limit. Dahil dito, hindi pinipili ulit ng ccam ang account nang masyadong maaga. Saklaw ng [Usage ng bawat account](/features/usage) ang mga pinagmumulan ng numero, ang cache at ang tala ng limit.

## Ang Claude Code plugin

Ikinokonekta ng [ccam plugin](/docs/install#claude-code-plugin) ang Claude Code sa ccam:

- May hook na tumatakbo kapag huminto ang isang turn dahil sa usage limit. Nagpapakita ito ng notification, itinatala ang limit at nag-iiwan ng tala tungkol sa usapan, kaya eksaktong ang usapang iyon ang itutuloy ng `ccam next --continue`. Kapag naka-on ang [`auto_switch`](/features/auto-switch), sinisimulan din nito ang paglipat sa ibang account.
- Nag-iiwan ng tala tungkol sa usapan ang `/ccam:switch` at tinatapos ang turn, para maituloy ito bilang ibang account ([Pagpapatuloy sa limit](/features/next#inside-claude-code)).
- Ipinapakita ng `/ccam:usage` at `/ccam:ext` ang usage at ang mga extension ng bawat account sa loob ng Claude Code.
- May skill na nagtuturo kay Claude kung paano gamitin ang ccam: kung aling account ang may natitira, kung paano magpatakbo ng trabaho bilang ibang account gamit ang [`ccam agent`](/features/agent), at kung kailan hindi dapat galawin ang settings ng ccam.

Kung wala ang plugin, gumagana pa rin ang lahat ng iba pa, pero sa mga numero ng usage na lang malalaman ng ccam na naabot ang limit sa isang interactive session. Binabasa pa rin ng `--fallback` at `ccam agent` ang limit mula sa sariling output ng Claude Code.

## Kailan patuloy na tumatakbo ang ccam

Bilang default, walang bahagi ng ccam na tumatakbo habang nagtatrabaho ka: pinapalitan nito ang sarili ng Claude Code. Sa mga kasong ito lang ito patuloy na tumatakbo:

- kapag may `relay = true` o `auto_switch = true` (Linux at macOS), kasabay ng bawat interactive session, para maituloy nito ang usapan bilang ibang account pagkatapos ng `/ccam:switch` o pagdating sa limit ([Relay](/features/next#relay));
- sa `--fallback`, na nagpapatakbo ng `claude -p` bilang child process para mapatakbo ulit ang command bilang ibang account ([Patakbuhin ulit sa limit](/features/next#run-again-at-the-limit));
- sa `ccam agent`, na nagpapatakbo ng `claude -p` bilang ibang account at nagpi-print ng sagot ni Claude;
- sa Windows, na walang `exec`, habang hinihintay nitong lumabas ang Claude Code.

## Ang hindi kailanman ginagawa ng ccam

- Hindi ito tumatakbo sa background at hindi nito binabantayan ang usage mo. Kumikilos lang ang `auto_switch` pagkatapos pahintuin ng Claude Code ang isang session sa limit nito.
- Hindi nito kinokopya, shine-share o ipinapasa kaninuman ang isang login, at hindi rin nito kinokopya ang mga sign-in ng mga MCP server. Nire-renew lang nito ang expired na access token sa dashboard at gamit ang `ccam usage --refresh`, at para lang sa mga account na hindi tumatakbo. Ang login sa macOS Keychain ay nire-renew ng Claude Code, na sandaling sinisimulan ng ccam.
- Hindi nito inililipat ang mga file ng isang account habang tumatakbo ang Claude Code bilang account na iyon: tumatanggi ang mga pagbabago sa group, pagpapalit ng pangalan at pag-alis hangga't hindi mo isinasara ang session.
- Wala itong telemetry. Kusa lang itong nagpapadala ng request para sa mga usage lookup, gamit ang sariling login ng bawat account, at para sa pagtingin ng dashboard sa GitHub kung may mas bagong release ng ccam.

## Mga file na iniingatan ng ccam

- `~/.config/ccam/config.toml`: mga account, group, patakaran sa folder at settings.
- `~/.local/share/ccam/profiles/<name>/`: ang Claude Code folder ng bawat account.
- `~/.local/share/ccam/groups/<group>/`: ang mga item na shine-share ng bawat group.
- `~/.local/state/ccam/`: mga cache ng usage at tala ng limit, oras ng pagsisimula, marker ng session, mga tala para sa `ccam next --continue` at iba pang state.
- `~/.local/state/ccam/claude-home.json`: ang huling nakita ng ccam sa `~/.claude` at `~/.claude.json`, kaya ang inaalok lang ng dashboard ay ang nagbago mula noon.
- `~/.local/bin/<shortcut>`: mga shortcut command, na mga link papunta sa ccam.

Para ilipat ang mga folder na ito, gamitin ang `XDG_CONFIG_HOME`, `XDG_DATA_HOME` at `XDG_STATE_HOME`. Nakalista sa [sanggunian ng mga command](/docs/commands#files) ang bawat file.

## Kaugnay

- [Paano pumipili ng account ang ccam](/docs/account-selection)
- [Pag-switch ng account](/features/launch)
- [Pag-share sa pagitan ng mga account](/features/share)
- [Ipinaliwanag ang CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
