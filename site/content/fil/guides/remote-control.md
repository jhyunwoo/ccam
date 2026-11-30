---
title: "Paggamit ng Remote Control sa ccam"
description: "Simulan ang Remote Control ng Claude Code bilang alinmang account sa ccam <name> rc: mga option, bakit inaalok ang pagkopya ng MCP server, at mga solusyon."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

Sinisimulan ng `ccam work rc` ang Remote Control ng Claude Code bilang account na `work`, para makontrol mo ang mga session sa computer na ito mula sa claude.ai/code o sa Claude mobile app. Gumagana ito gaya ng `claude rc`, maliban sa isang bagay: kapag nagshe-share ng mga MCP server ang account, isang beses na nagtatanong ang ccam kung kokopyahin ang mga ito sa `.claude.json` ng account, dahil iyon lang ang file na pinagkukunan ng mga server ng mga Remote Control session.

## Simulan ito

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

Sinisimulan ng `ccam work rc` ang Remote Control bilang account na `work`, at ng `ccam 2 rc` bilang account na may numerong 2 sa `ccam list`. Mahabang pangalan ng `rc` ang `remote-control`. Ganito rin gumagana ang [shortcut](/features/shortcuts): katumbas ng `ccam work rc` ang `ccwork rc`. Patakbuhin ang command sa folder na gusto mong pagtrabahuhan, saka buksan ang claude.ai/code o ang Claude app na naka-sign in sa parehong Claude account ng `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Ipinapasa nang walang pagbabago sa Remote Control ang mga option na kasunod ng `rc`: pinapangalanan ng `--name laptop` ang session na ipinapakita sa claude.ai/code, at sinisimulan ng `--spawn worktree` ang bawat bagong session sa sarili nitong git worktree ([Mga option ng Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

Kapag nasa unahan ng account ang `--dry-run`, ipi-print ang command sa halip na patakbuhin ito ([Mga option ng ccam](#ccam-options-and-settings)).

## Mga option

Dalawang uri ng option ang nagtatagpo rito: ang sa ccam, na inilalagay bago ang pangalan ng account o nasa settings ng ccam, at ang sa Remote Control, na inilalagay pagkatapos ng `rc` at umaabot sa Claude Code nang walang pagbabago.

### Mga option at setting ng ccam

| Option o setting | Ano ang ginagawa | Default |
| --- | --- | --- |
| `--dry-run` (bago ang account) | Ipi-print ang environment at ang command, pati ang abiso tungkol sa MCP kung mayroon. Hindi ito nagtatanong at hindi kumokopya | naka-off |
| `mcp_strategy = "sync"` sa itaas ng `~/.config/ccam/config.toml` | Kinokopya ang mga server ng group sa `.claude.json` bago ang bawat pagsisimula, Remote Control man o hindi, kaya wala nang itinatanong kahit kailan | `"flag"` |
| `ccam group leave <group> work` | Inaalis ang account sa group na nagshe-share dito ng MCP. Kinokopya sa `.claude.json` nito ang mga server ng group bilang sarili nitong mga server, kaya magagamit ng Remote Control ang mga ito at walang itinatanong; sa `--fresh`, ang sariling mga server lang ng account ang dala nito | nasa `default` |

Kapag nagshe-share ng mga MCP server ang account at wala sa `.claude.json` nito ang kasalukuyang listahan ng group, o may nawalang kinopyang server doon, nagtatanong ang ccam ng `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. Kinokopya ng `y` ang mga ito; kapag `N` o Enter, nagsisimula ito nang wala ang mga server.

### Mga option ng Remote Control

Sa Claude Code na ang lahat ng kasunod ng `rc`. Ito ang mga option ng `claude remote-control` sa Claude Code 2.1.304; ipi-print ng `ccam work rc --help` ang listahan para sa bersyon mo.

| Option | Ano ang ginagawa |
| --- | --- |
| `--name <name>` | Pangalan ng session na ipinapakita sa claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Prefix ng mga awtomatikong pangalan ng session (default: ang host name) |
| `-c`, `--continue` | Muling kumonekta sa session na huling itinala ng Remote Control para sa folder na ito, sa loob ng mga 4 na oras |
| `--session-id <id>` | Muling kumonekta sa isang partikular na session |
| `--permission-mode <mode>` | Permission mode ng mga bagong session: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` o `plan` |
| `--spawn <mode>` | `same-dir` (default), `worktree` (isang git worktree bawat session) o `session` (iisang session, lalabas kapag natapos ito) |
| `--capacity <N>` | Pinakamaraming sabay-sabay na session sa mode na `same-dir` at `worktree` (default 32) |
| `--[no-]create-session-in-dir` | Gumawa ng unang session sa kasalukuyang folder pagkasimula (naka-on bilang default) |
| `--[no-]chrome` | Claude in Chrome para sa mga bagong session (naka-off bilang default) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Debug at verbose na output |

Binabasa ng ccam ang command ng Claude Code gaya ng ginagawa ng Claude Code mismo: nilalaktawan nito ang mga option pati ang mga value nila. Kaya parehong nagsisimula ng Remote Control ang `ccam work rc --name laptop` at `ccam work --model opus rc`. Itinuturing na walang value ang option na hindi kilala ng ccam; para makasiguro, ilagay ang `rc` agad pagkatapos ng pangalan ng account.

## Ang ginagawa ng ccam

Dumadaan ang pagsisimula sa karaniwang mga hakbang ([Pag-switch ng account](/features/launch)), maliban sa isang pagbabago sa hakbang ng MCP:

<!-- motion:launch-rc -->

1. Hinahanap ng ccam ang account, sinusuri ang mga share link nito, at tinutukoy kung aling `claude` ang gagamitin, gaya ng sa anumang pagsisimula.
2. Nakikita nitong `rc` o `remote-control` ang command, kaya hindi nito isinasama ang `--mcp-config`.
3. Kapag nagshe-share ng mga MCP server ang account, ikinukumpara nito ang `mcp.json` ng group sa `sync-stamp` sa `~/.local/state/ccam/mcp/work/`, at tinitiyak na nasa `.claude.json` pa ang bawat server ng group. Kapag nasa `.claude.json` na ang kasalukuyang mga server, o walang server ang group, diretso na ito sa hakbang 6.
4. Kung hindi, binabanggit nito ang mga server na mawawala sa mga session:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Kapag `y`, nagse-save ito ng backup ng `.claude.json`, kinukuha ang sariling lock ng Claude Code, idinadagdag ang mga server ng group sa `mcpServers`, at pinapanatili ang iba pang server ng account. Kapag may sariling server ang account na kapangalan ng isang server ng group, ang server ng account ang pinapanatili ng ccam, at sinasabi nito iyon. Kapag `N`, kapag walang terminal, o habang tumatakbo ang account, wala itong binabago at sinasabi nito iyon:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Itinatala nito ang session, itinatakda ang `CLAUDE_CONFIG_DIR` sa account folder, at pinapalitan ang sarili nito ng `claude rc` gamit ang `exec`.

Pagkatapos, patuloy na tumatakbo ang Remote Control bilang server. Child ng process na iyon ang bawat session na sinisimulan nito para sa iyo, kaya tumatakbo ang mga ito bilang `work`: gamit ang login, settings at kasaysayan ng usapan ng `work`, at ibinibilang sa usage limit ng `work`. Itinuturing ng ccam na tumatakbo ang account habang tumatakbo ang Remote Control server na sinimulan nito. Binibilang lang ang server na sinimulan gamit ang karaniwang `claude remote-control` habang may session ito; hindi nakikita ng ccam ang server na wala pang session.

Makikita ang pagkakaiba sa dry run. Dala ng karaniwang pagsisimula ang mga server ng group bilang argument, pero hindi ang Remote Control:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Bakit ganito ito gumagana

**Hindi tumatanggap ng `--mcp-config` ang Remote Control.** Sa karaniwang pagsisimula, ibinibigay ng ccam sa Claude Code ang mga server ng group bilang `--mcp-config=<path>`, at hindi nito sinusulatan ang mga file ng Claude Code. Tinatanggihan ng `claude remote-control` ang option na iyon kapag nasa unahan ng pangalan ng command, at hindi rin ito tumatanggap nito pagkatapos ng pangalan. Kaya bago ang ccam 0.6.0, pumapalya ang `ccam work rc` sa bawat account na nagshe-share ng mga MCP server. Ngayon, hindi na isinasama ng ccam ang option.

**Sa `.claude.json` lang kumukuha ng mga server ang mga session nito.** Hindi minamana ng mga session na sinisimulan ng Remote Control ang mga option mula sa command line. Ang `.claude.json` ng account lang ang pinagkukunan nila ng mga user MCP server. Nasa file ding iyon ang mga detalye ng login ng account at ang state ng bawat folder, kaya hindi ito mali-link ng ccam sa isang shared na kopya gaya ng ginagawa nito sa `settings.json`. Ang pagkopya ng mga server sa file na iyon ang tanging paraan para maibigay sa mga session ang shared na listahan.

**Nagtatanong muna ang ccam bago magsulat.** Sa default na flag strategy, hindi ginagalaw ng ccam ang `.claude.json` sa pagsisimula. Remote Control lang ang pagsisimulang kailangan nitong sulatan ang file na iyon, kaya nagtatanong muna ito, nagtatabi ng backup, at `mcpServers` lang ang ginagalaw. (Sa labas ng pagsisimula, nagsusulat din doon ang pag-alis sa pag-share ng MCP o ang pagsali rito, at ang `ccam mcp import`, gaya ng sinasabi ng mga plano nila.)

**Hindi ito nagsusulat habang tumatakbo ang account.** Isinusulat ulit ng Claude Code ang `.claude.json` habang may session, kaya mawawala o mapapatungan ang pagbabagong ginawa mula sa labas. Dahil dito, nilalaktawan ng ccam ang pagkopya kapag may tumatakbong session ang account, kasama ang isa pang Remote Control server at ang Claude Code na sinimulan nang walang ccam.

**Isang beses lang itong nagtatanong sa bawat pagbabago.** Pagkatapos ng pagkopya, nasa `sync-stamp` ang modification time ng `mcp.json` ng group. Magtatanong lang ulit ang ccam kapag nagbago ang file na iyon, halimbawa pagkatapos ng `ccam mcp add`, o kapag nawala sa `.claude.json` ang isang kinopyang server. Kapag `N` ang sagot mo, wala pang kopya, kaya magtatanong ito sa bawat pagsisimula ng Remote Control.

**Pinapanatiling bago ng `ccam mcp` ang mga kopya.** Kapag magkapangalan, nananaig ang entry sa `.claude.json` sa `--mcp-config`, kaya matatakpan ng lumang kopya ang mas bagong definition kahit sa karaniwang pagsisimula. Kaya ina-update ng `ccam mcp add`, `add-json`, `remove` at `import`, pati ng `ccam migrate`, ang mga kopya ng bawat account na hindi tumatakbo, at sinasabi nila kapag may kopyang nagbago:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Kapag walang terminal, ang sagot ay hindi.** Madalas patakbuhin ang Remote Control mula sa script, service o `nohup`, na walang makakasagot sa tanong. Kaya sa halip na maghintay, nagsisimula ang ccam nang wala ang mga server.

## Mga problema at solusyon

### Wala ang mga shared na MCP server sa mga Remote Control session

Posibleng `N` ang isinagot sa tanong, walang terminal, o tumatakbo ang account. Ihinto ang Remote Control, isara ang iba pang session ng account, at patakbuhin ulit ang `ccam work rc` sa terminal; sumagot ng `y`. Para hindi ka na tanungin, itakda ang `mcp_strategy = "sync"` sa `~/.config/ccam/config.toml`. Hindi nagbabago ang mga server ng session habang tumatakbo ito, kaya magsimula ng bagong session pagkatapos ng pagkopya.

### "Account work is running, so its .claude.json is left alone"

Bukas pa ang isang session ng `work`: karaniwang `ccam work`, shortcut, o isa pang Remote Control server. Lumabas doon at patakbuhin ulit ang `ccam work rc`. Hindi kasama ang mga session na pinapatakbo ng ibang account.

### Nagtatanong ang ccam sa bawat pagkakataon

Hindi mo pa nakokopya ang mga server. Sumagot ng `y` nang isang beses, o itakda ang `mcp_strategy = "sync"`. Kung ayaw mo talagang magkaroon ng mga server sa Remote Control, itigil ang pag-share ng MCP sa account nang hindi pinapanatili ang mga ito: `ccam group leave default work --fresh`, o ilagay ang MCP sa sarili nitong group na hindi kasali ang account. Kinokopya ng simpleng `ccam group leave` ang mga server ng group sa `.claude.json` ng account, kaya magkakaroon pa rin ng mga ito ang Remote Control.

### Agad na pumapalya ang `ccam work rc` na may error tungkol sa `--mcp-config`

Mas luma sa 0.6.0 ang ccam mo, at ipinapasa nito ang `--mcp-config` sa Remote Control. Patakbuhin ang `ccam update`. Sa kasalukuyang ccam, ibig sabihin ng parehong error na may hindi kilalang option, kasama ang value nito, bago ang `rc`, at napagkamalan ng ccam na command ang value; ilagay ang `rc` agad pagkatapos ng pangalan ng account.

### Hindi umaabot sa Remote Control ang pagbabagong ginawa gamit ang `ccam mcp`

Sa mga account lang na hindi tumatakbo ina-update ng `ccam mcp add` at `remove` ang mga kopya, at sinasabi nila iyon: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Ihinto ang Remote Control at simulan ulit ito; makikita ng ccam na nagbago ang `mcp.json`, at magtatanong ulit ito.

### Ang sarili kong server ang ginagamit sa halip na ang sa group

Kapag may sariling server ang account na kapangalan ng isang server ng group, hindi ito ginagalaw ng pagkopya, at sinasabi iyon: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Para gamitin ang sa group, alisin ang sa account (`claude mcp remove -s user <name>`). Para maibigay ang bersyon mo sa bawat account, ilipat ito sa group gamit ang `ccam mcp import work <server> --force`. Nasa `~/.local/state/ccam/mcp/work/backups/` ang mga backup ng `.claude.json`, at ang limang pinakabago ang itinatabi roon.

### Gusto kong alisin ang mga kinopyang server

Inaalis ng `ccam mcp remove <server>` ang server sa group at sa bawat kopya. Para bumalik sa estado bago ang pagkopya, ibalik ang pinakabagong backup mula sa `~/.local/state/ccam/mcp/work/backups/` habang walang tumatakbong session ang account.

### Nagtatanong ang Remote Control kung pagkakatiwalaan ang folder, o lumalabas ito kapag walang terminal

Nakatala bawat account sa `.claude.json` ang pagtitiwala sa folder, kaya bago pa rin para sa `work` ang folder na pinagkatiwalaan mo bilang `personal`. Patakbuhin nang isang beses ang `ccam work` sa folder na iyon at pumayag, saka simulan doon ang Remote Control.

### "You must be logged in with a Claude account that has a subscription"

Kailangan ng Remote Control ng login na may Claude subscription. Tingnan ang email ng account sa `ccam list`, at mag-sign in ulit gamit ang `ccam login work` kung kailangan.

### Hindi lumalabas sa phone ang session

Ibang Claude account ang naka-sign in sa Claude app o sa claude.ai/code. Ikumpara ito sa email na ipinapakita ng `ccam list` para sa `work`.

### Nagbababala ang ccam na may ibang Claude Code session na nagshe-share ng kasaysayan ng usapan sa folder na ito

May ibang account sa parehong history group na tumatakbo sa parehong folder. Puwedeng maghalo ang kasaysayan kapag parehong itinutuloy ng mga session ng dalawang account ang iisang usapan. Sumagot lang ng `y` kung magkaibang usapan ang gagamitin nila, o simulan ang Remote Control sa ibang folder.

## Kaugnay

- [Pag-switch ng account](/features/launch)
- [Mga shared na MCP server](/features/mcp)
- [Pag-share sa pagitan ng mga account](/features/share)
- [Pagdaragdag ng mga account](/features/accounts)
