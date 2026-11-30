---
title: "Pagsusuri at pag-aayos"
description: "Sinusuri ng ccam doctor ang mga share link, permission ng file, login at bersyon ng Claude Code, at inaayos ng ccam doctor --fix ang ligtas ayusin."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

Sinusuri ng `ccam doctor` ang ccam installation mo: ang Claude Code binary, ang folder, login at mga share link ng bawat account, ang mga shared na MCP server, ang usage endpoint at ang mga shortcut command mo. Inaayos naman ng `ccam doctor --fix` ang puwedeng ayusin nang walang nawawalang data, at inililipat muna sa backup folder ang bawat file na papalitan nito. Patakbuhin ito kapag huminto ang `ccam <name>` dahil sa problema sa share link, kapag may mga file kang ibinalik nang mano-mano, o pagkatapos mag-update ang Claude Code.

## Paggamit

### Pagsusuri ng lahat

```sh
ccam doctor
```

Pinapatakbo ng `ccam doctor` ang lahat ng pagsusuri nang walang binabago, at wala itong tinatanggap na argument. Nasa unang linya ang marka ng bawat account, kaya bago ka pa magbasa ng iba, alam mo na kung saan may problema. Sa ilalim nito, may sariling kahon ang bawat account, at napupunta sa kahong `General` ang mga natuklasang hindi kabilang sa anumang account (Claude Code, mga environment variable, plugin, MCP server, shortcut, patakaran sa folder, group at settings, `auto_switch`). Nasa pamagat ng kahon ang pinakamalalang marka ng account at kung ilan ang problema nito. Isang bahaging sinuri ang bawat hilera sa loob: laging nauuna ang `Folder`, `Login` at `Share links`, sa ganoong pagkakasunod, saka ang iba pa. May marka ang bawat hilera: `✔` OK, `ℹ` impormasyon, `⚠` babala, `✘` error. `✔ Folder  OK` ang makikita sa folder na walang problema.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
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

`ccam doctor --fix` repairs what it can.
```

Sa terminal, sumusunod sa lapad ng terminal ang mga kahon, nagwa-wrap sa susunod na linya ang mahahabang mensahe, at sariling mga kulay ng terminal ang ginagamit (pinapatay ng `NO_COLOR` ang mga ito). Hindi bababa sa 29 column ang lapad ng bawat kahon, kaya walang salitang napuputol kahit makitid ang terminal. Kapag ipinadala sa pipe o file, walang kulay ang output at walang mensaheng nagwa-wrap o napuputol, kaya buong linya ang nahahanap ng `ccam doctor | grep settings.json`; kasinlapad naman ng pinakamahabang linya ang bawat kahon. Ganito rin ang mga kahon sa tab na Health ng dashboard.

`1` ang exit code kapag may kahit isang natuklasang `✘` na hindi naayos, at `0` kung wala. Hindi pumapalya ang run dahil lang sa mga babala at impormasyon. Kapag pumalya ang run nang walang `--fix`, nagtatapos ang ccam sa isang blangkong linya at sa `` `ccam doctor --fix` repairs what it can. ``. Kapag hindi ma-load ang config, nagtatapos din ito sa `1`, kasama ang error na `ccam:`.

### Pag-aayos ng kayang ayusin nang ligtas

```sh
ccam doctor --fix
```

Pinapatakbo ng `--fix` ang parehong mga pagsusuri, saka inaayos ang kaya nitong ayusin nang walang nawawalang data: napupunta muna sa backup folder ang mga file na papalitan nito, at nakalista ang bawat pag-aayos sa [Paano ito gumagana](#how-it-works). Nagtatapos sa `→ fixed` ang bawat natuklasang naayos, at hindi na ito binibilang na problema:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Pag-preview ng pag-aayos

```sh
ccam --dry-run doctor --fix
```

Sa `--dry-run`, pinapatakbo ng ccam ang lahat ng pagsusuri pero wala itong inaayos, kahit may `--fix`. Ipi-print nito ang mga natuklasan ng `ccam doctor` at idadagdag kung ano ang itatabi sana ng `--fix`:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Paano ito gumagana

Laging pare-pareho ang pagkakasunod ng mga pagsusuri, at lumalabas ang mga natuklasan sa iisang kahon bawat account. Nilo-load ng ccam ang `~/.config/ccam/config.toml` at pinapatakbo ang mga pagsusuri. Nakasaad sa bawat natuklasan kung aling account ang may-ari nito at kung aling bahagi ang sinuri, at pinagsasama-sama ng ccam ang mga natuklasan sa mga kahon. Walang kahit anong inaayos ang dry run, kahit may `--fix`.

<!-- motion:doctor-checks -->

Isang beses bawat account tumatakbo ang gitnang bahagi. Narito ang mga pagsusuri at ang ginagawa ng `--fix` sa bawat isa:

1. **Bersyon ng Claude Code**. Hinahanap ang `claude` binary sa paraang ginagamit ng launcher, saka pinapatakbo ang `claude --version`. Error kapag walang binary, kapag hindi executable file ang `claude_bin`, o kapag pumalya ang `--version`. Walang awtomatikong ayos.
2. **Mga credential sa environment**. Nagbababala kapag nakatakda ang `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` o `ANTHROPIC_AUTH_TOKEN`: minamana ito ng bawat account na sinimulan mula sa shell na iyon, at mas inuuna ito ng Claude Code kaysa sa sariling login ng account. Walang awtomatikong ayos; ikaw ang mag-unset nito.
3. **Folder**. Error ang nawawalang folder ng account, at doon na natatapos ang mga pagsusuri sa account na iyon. Babala ang permission na may nakatakdang group o other bit; pinapatakbo ng `--fix` ang `chmod 0700`. Impormasyon ang in-import na `~/.claude` na may sariling `.claude.json`, bukod pa sa `~/.claude.json` na katabi nito: sa ganitong kaso, magkahiwalay ang mga detalye ng login at ang mga MCP server ng `ccam main` at ng karaniwang `claude`. Walang permission bit ang Windows, kaya nilalaktawan doon ang pagsusuring ito at ang pagsusuri ng `0600` sa ibaba; pinoprotektahan ng access list nito ang folder sa user profile mo.
4. **Login file**. Sinusuri ang `.credentials.json` gamit ang `lstat`. Error ang symlink, dahil dapat may sariling token ang bawat account, at hindi ito inaayos. Babala ang mode na hindi `0600`; pinapatakbo ng `--fix` ang `chmod 0600`.

   Pagkatapos, binabasa ang login (sa macOS, sa Keychain muna). Babala ang nawawalang login, o ang login file na walang lamang login, at itinuturo ng babala ang `ccam login <name>`. Kapag nag-expire ang refresh token, o binura ng Claude Code ang login matapos itong tanggihan ng server, lumalabas ang error na `` login expired → `ccam login <name>` ``. Impormasyon lang ang expired na access token, dahil nire-renew ito ng Claude Code sa susunod na pagsisimula. Impormasyon din ang login na nasa Windows Credential Manager, dahil hindi ito mabasa ng ccam. Kapag valid ang login, ipinapakita ang email na kasalukuyang naka-log in sa folder at ang plan (`login valid (dev@company.com, Claude Team · Acme)`). Wala sa mga ito ang inaayos; ina-log in ng `ccam login --expired` ang bawat account na kailangang mag-log in ulit.
5. **Mga share link**. Ikinukumpara sa mga group ng account ang bawat path na puwedeng i-share ng isang item, gamit lang ang `lstat` at `readlink`. Limang uri ng problema ang iniuulat nito: nawawalang link, link na iba ang itinuturo, totoong file sa puwestong dapat ay link, link na naiwan para sa item na local na ngayon, at tamang link na nawawala ang group folder (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; hindi ito sinusuri ng pagsisimula). Babala ang nawawalang link at ang nawawalang group folder; error ang iba.

   Iniuulat din ang pagkopya pabalik mula sa group na huminto sa kalagitnaan. Inilalagay ng `--fix` sa puwesto ang kumpletong kopyang inihanda na, pero kung muling nagawa ng isang pagsisimula ang path mula noon, sinasabi nito kung aling folder ang may hawak ng kumpletong kopya para ikaw na ang mag-ayos. Babala lang ang mga path na idinagdag sa isang item sa mas bagong bersyon ng ccam (`file-history/`, `tasks/` at `paste-cache/` sa history, `keybindings.json` sa settings) habang may sariling kopya pa ang account: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Hindi humihinto ang pagsisimula dahil sa mga ito.
6. **Mga hindi kilalang entry**. Inililista ang mga pangalan sa pinakataas na antas ng folder ng account na hindi kilala ng ccam, bilang pahiwatig na nagbago ang layout ng Claude Code. Impormasyon lang ito.
7. **Mga plugin path**. Absolute path ang iniimbak ng mga plugin registry (`installed_plugins.json`, `known_marketplaces.json`). Sa `plugins/` ng bawat group, nasisira ang mga path na dumadaan sa folder ng isang account kapag inalis o pinalitan ang pangalan ng account na iyon. Itinuturo ulit ng `--fix` ang mga ito sa group folder, sa iisang atomic na pagsulat ng registry file.
8. **Mga MCP server**. Isang beses nilo-load ang `mcp.json` ng bawat group. Error ang file na hindi mabasa, at babala ang server na mali ang definition. Babala ang mga server sa `~/.claude.json` ng karaniwang `claude` na walang account na naglo-load, at binabanggit ng babala ang command na `ccam migrate --mcp` na kumokopya sa mga ito (kasama ang `--group <a|b>` kapag ilang group ang nagshe-share ng MCP). Impormasyon ang mga server na iisang account lang sa group ang mayroon, kasama ang command na `ccam mcp import` na nagshe-share sa mga ito. May babala rin para sa account na hindi pa naka-sign in sa mga MCP server na naka-sign in na ang ibang account: mag-sign in gamit ang `/mcp` (hindi kinokopya ng ccam ang mga sign-in). Walang awtomatikong ayos.
9. **Format ng usage response**. Isa-isang tinatanong ang usage endpoint para sa bawat account, nang hindi dumadaan sa cache, hanggang may sumagot, sa loob ng iisang 4 na segundong timeout. Kapag `usage_source = "claude"`, ang Claude Code na lang ang tinatanong para sa isang account. Kapag hindi na ma-parse ang response, nagbababala ito na ang status line cache na lang ang gagamitin ng `ccam usage`. Kapag walang account na sumagot, sinasabi nito iyon bilang impormasyon (`could not check the usage response format: …`). Ito lang ang pagsusuring gumagamit ng network.
10. **Mga shortcut**. Tumatakbo lang ito kapag may shortcut ang isang account. Babala ang mga nawawalang link sa `~/.local/bin`, pati ang mga shortcut na ginawa ng ccam na nagpapatakbo pa rin ng mas lumang bersyon ng ccam, iyong napalitan na o nailipat (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). Ang mga link lang na ginawa ng ccam at nakatala sa `~/.local/state/ccam/shortcuts.json` ang ginagawa at nire-renew ng `--fix`, at hindi nito kailanman ginagalaw ang ibang file. Nagtatapos lang sa `→ fixed` ang babala kapag nagawa ang bawat isa sa mga link na iyon; kapag may hindi nagawa, idinadagdag ang dahilan. Gumagana ang shortcut na nagpapatakbo ng ibang ccam na naka-install pa, kaya impormasyon lang ito sa `ccam doctor`; itinuturo ito ng `--fix` sa ccam binary na ito. Babala ang bin folder na wala sa `PATH`, at hindi ito inaayos.
11. **Mga folder**. Tumatakbo lang ito kapag may mga entry ng [`ccam folder`](/features/folder). Error ang entry na tumutukoy sa account na hindi umiiral, at babala ang entry na wala na ang folder. Hindi inaayos ang alinman, dahil mababago ng pag-alis ng entry kung aling account ang magsisimula roon.
12. **Mga group at settings**. Babala ang miyembro ng group na hindi account, ang account na kapangalan na ngayon ng isang ccam command (simulan ito gamit ang `ccam run <name>` o palitan ang pangalan nito), ang hindi kilalang `theme` o `usage_source`, at ang mga linya ng `config.toml` na hindi binabasa ng ccam. Kadalasan, setting ito na nailagay sa ilalim ng table na `[[group]]`, `[[profile]]` o `[[folder]]`, kaya naging bahagi ito ng table na iyon (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`). Tumatanggi ang mga command na nagbabago ng config hangga't hindi ito naaayos. Walang awtomatikong ayos.
13. **Mga login**. Binabasa mula sa `.claude.json` ng bawat folder kung sino ang naka-log in dito. Babala ang folder na naka-log in na ngayon sa ibang account kaysa sa itinala ng `ccam login` (halimbawa, pagkatapos ng `/login` sa loob ng session). Kapag walang tala ng login ang account, gaya ng in-import o ginawa ng mas lumang bersyon ng ccam, ang nakatalang email nito ang ikinukumpara. Babala rin ang folder na naka-log in sa parehong Claude account ng isa pang folder: iisa ang usage limit ng dalawa. Error ang folder na may hawak ng parehong login token ng iba, gaya ng kinopyang folder (kasama ang `~/.claude` ng karaniwang `claude`), dahil ang unang magre-renew ng token ang magla-log out sa isa pa. Patakbuhin ang `ccam login <name>` para magkaroon ito ng sariling login. Walang awtomatikong ayos.
14. **`auto_switch`**. Tumatakbo lang ito kapag may `auto_switch = true`. May impormasyon sa kahong `General` na nagsasabi kung ano ang ginagawa ng `auto_switch`, na may link sa [paglalarawan nito](/features/auto-switch). Para sa bawat plan na may seat sa mga account (Claude Team, Claude Enterprise), may linyang nagbabanggit sa mga ito, nagsasabing inililipat ng `auto_switch` ang session sa pagitan ng mga seat ng iisang organisasyon, sumisipi sa patakaran ng Anthropic tungkol sa seat kasama ang link sa help center, at ipinapaubaya sa iyo ang pasya. Babala roon ang mga bersyon ng Claude Code na mas luma sa 2.1.214, na hindi nagsasabi sa mga hook kung ano ang process nila (`CLAUDE_PID`), dahil walang session na maililipat.

    May babala sa sariling kahon ng account na walang ccam plugin, o naka-off ang plugin, kasama ang command na mag-aayos nito sa Claude Code: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (o `/plugin enable ccam@ccam`). Hindi kasama ang mga API key account. Sa Windows, iisa lang ang linya: `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Walang awtomatikong ayos.

Bago ang mga account, error sa kahong `General` ang **pagbabago ng group** na huminto sa kalagitnaan: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. Tinatapos ito ng `--fix` ayon sa pagkakasunod na pinlano, gamit ang mga sagot na ibinigay sa mga conflict nito; hangga't hindi pa iyon tapos, walang ibang pagbabago ng group, pagpapalit ng pangalan o pag-alis na magsisimula. Habang hindi pa ito natatapos, mga nawawalang link lang ang ginagawa ng ccam para sa mga account na sangkot. Kapag hindi ito matapos, sinasabi ng error na kapag inalis ang file na iyon, isusuko na ang natitirang bahagi ng pagbabago.

Ipinapakita ng `ccam --dry-run doctor --fix` ang pagkakasunod (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) at kung ano ang itatabi ng bahagi ng bawat account. Impormasyon ang pagbabago ng group na kasalukuyang ginagawa ng ibang ccam process, at habang ginagawa ito, walang share link na inaayos ang `--fix` (`its share links are not repaired while another ccam changes the groups; …`). Hawak ng `--fix` ang `~/.local/state/ccam/group-change.lock` habang nag-aayos ito, at binabasa nitong muli ang `config.toml` pagkatapos tapusin ang isang pagbabago.

### Pag-aayos ng mga share link

Agad na ginagawa ng pagsisimula ang nawawalang link, pero humihinto ito sa anumang puwedeng magpawala ng data at itinuturo ka rito:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Sa anumang problema sa share link, muling pinaplano ng `--fix` ang pag-share ng account, na ang kasalukuyang settings nito ang parehong luma at bagong estado, saka isinasagawa ang plano. Hinahango ng ccam ang bawat hakbang mula sa kung ano ang nasa disk, kaya kapareho ito ng planong gagawin ng isang pagbabago sa `ccam group`, at sumusunod ang pag-aayos sa parehong mga patakaran ng pagsali sa group.

<!-- motion:doctor-repair -->

Dito, totoong file ang `settings.json`. Dahil may ibang `settings.json` na ang group, ginagamit ng conflict ang default nitong pagpipilian, `keep group`, kaya nananatili ang kopya ng group. Lumilipat ang file ng account sa `.ccam-backup/<time>/settings.json` sa loob ng folder ng account, at nili-link ng ccam ang path sa group. Sinasabi ito ng `--fix`: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Iba pang kaso:

- Kung wala pang kopya ang group, lumilipat sa group ang file ng account at ito ang nagiging unang laman ng group.
- Sa folder, lumilipat sa group ang mga file na wala pa roon. Binubura ang mga file na kapareho ng kopya ng group, at napupunta sa backup ang mga naiiba, na binabanggit sa isang paalala (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Ginagawa muna ang nawawalang group folder.
- Sa `history.jsonl`, `merge by line` ang default: nauuna ang mga linya ng group, saka ang mga bago mong linya. Sine-save sa `.ccam-backup/<time>/group/` ang dating kopya ng group.
- Pinapalitan ang link papunta sa ibang group. Napupunta sa backup ang link papunta sa folder na nasa labas ng ccam, at kung walang laman ang group, ang laman ng folder na iyon ang nagiging panimulang laman ng group.
- Inaalis ang link na naiwan para sa item na local na ngayon, at nagkakaroon ang account ng kopya ng laman ng group.

Maliban sa pag-alis ng mga link at pagbura ng mga file na kapareho ng kopya ng group, inililipat ng bawat hakbang ang data sa group o sa backup folder. Walang nawawala.

## Kaligtasan at mga espesyal na kaso

- Walang kahit anong binabago ang simpleng `ccam doctor`. Sa mga script, gamitin ang `--dry-run` kasama ng `--fix` para makasiguro.
- Sa account na tumatakbo, paano man sinimulan ang Claude Code, mga nawawalang link at nawawalang group folder lang ang ginagawa ng `doctor --fix`, at walang nawawala sa mga iyon. Kapag may natitira pang iba, idinadagdag nito ang `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, dahil patuloy na nagsusulat ang session sa mga file na ililipat sana ng pag-aayos.
- Kapag pumalya ang pag-aayos ng share, iniuulat ng ccam ang `could not repair share links: <error>` para sa account na iyon at nilalaktawan ang pagsusuri nito sa mga hindi kilalang entry. Sinusuri pa rin ang ibang account.
- Kapag pumalya sa kalagitnaan ang isang pagbabago gamit ang `ccam group`, naka-save na ang mga bagong group at nakatala ang pagbabago sa `~/.local/state/ccam/group-change.json`. Sasabihin ng ccam na tapusin ito gamit ang `ccam doctor --fix`, na gagawa sa natitirang bahagi, kasama ang mga hakbang sa MCP.
- Iniuulat pero hindi kailanman binabago ang naka-symlink na `.credentials.json`, ang expired na login at ang mga credential sa environment.
- Atomic ang pagsulat kapag binabago ang mga plugin registry, pero hindi ito kinokopya sa `.ccam-backup/`.

## Kaugnay

- [Pag-share sa pagitan ng mga account](/features/share)
- [Pagkopya ng dati nang setup](/features/migrate)
- [Sanggunian ng mga command](/docs/commands)
