---
title: "Mga shared na MCP server"
description: "Iisang listahan ng MCP server bawat group gamit ang ccam mcp add, add-json, list, remove at import, na ipinapasa sa --mcp-config o sini-sync sa bawat account."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Gamitin ang `ccam mcp` para magdagdag ng MCP server nang isang beses lang para sa lahat ng account mo, at ang `ccam mcp import` para i-share sa ibang account ang server na idinagdag mo sa loob ng isang session. Iniimbak ng Claude Code ang mga user MCP server sa `.claude.json`, ang file ding may hawak ng login ng account, kaya hindi puwedeng i-share ang file na iyon sa pagitan ng mga account. Sa halip, iniimbak ng ccam ang mga shared na server sa isang file ng group, ang `mcp.json`, at ibinibigay ito sa bawat account ng group tuwing magsisimula ang mga ito.

## Paggamit

Walang binabago ang `ccam mcp list` at tinatanggap nito ang `--dry-run`; tinatanggihan naman ito ng `add`, `add-json`, `remove` at `import`, at wala silang binabago. Ipinapakita ng `-h` o `--help` pagkatapos ng alinman sa mga ito ang help ng command na iyon.

### Pagdaragdag ng server

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

Nagdadagdag ang `ccam mcp add <name> -- <command>` ng local (stdio) server: pinapatakbo ng Claude Code ang command na kasunod ng `--`, kasama ang mga argument nito. Binibigyan ng `-e` o `--env KEY=VALUE` ang command na iyon ng environment variable, at puwede itong ulitin.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

Nagdadagdag ang `--url` ng remote server na inaabot ng Claude Code sa network. Itinatakda ng `--transport` kung paano: `http`, ang default, o `sse`. Nagpapadala ang `--header 'Name: value'` ng HTTP header kasama ng bawat request, gaya ng token, at puwede rin itong ulitin. Kailangan ng `add` ang command pagkatapos ng `--` o ang `--url`; kapag wala ang alinman, pumapalya ito na may `a command to run (after --) or --url is required`. Sa mga `--url` server lang nalalapat ang `--header`, at sa mga command server lang ang `--env`.

Nalalapat ang pagbabago simula sa susunod na pagsisimula ng bawat account; hawak pa rin ng mga tumatakbong session ang mga server na dala nila nang magsimula:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Kapag nagdagdag ka ng pangalang mayroon na ang group, napapalitan ang definition nito at `updated` ang ipi-print sa halip na `added`. Umaabot lang ang mga server sa isang account kung kasama ito sa group na iyon at nagshe-share ng MCP ang group (`ccam group set <group> --add mcp`); kapag hindi, sinasabi iyon ng `add`.

### Pagdaragdag ng server mula sa JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

Tumatanggap ang `ccam mcp add-json` ng parehong JSON na tinatanggap ng `claude mcp add-json`. Dapat object ang definition, na may `command` o `url`.

### Pagpili ng group

```sh
ccam mcp add tools -g team -- tools-mcp
```

Inilalagay ng `-g` o `--group` ang server sa ibang group. Kapag wala ito, ginagamit ng `add`, `add-json` at `remove` ang nag-iisang group na ginagamit ng mga account para mag-share ng MCP, at kung hindi iisa ang ganoong group, ang `default`. Laging ang group na ginagamit ng account para mag-share ng MCP ang kinukuha ng `import`, at ipinapakita ng `list` ang bawat group, kaya walang epekto sa kanila ang `-g`.

### Paglilista at pag-alis ng mga server

```sh
ccam mcp list
ccam mcp remove ctx
```

Ipinapakita ng `ccam mcp list` ang mga server ng bawat group:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Sa ilalim ng mga group, inililista nito ang bawat server na hindi umaabot sa ibang account:

- `only in account work: pg` para sa server na idinagdag ng isang account para sa sarili nito;
- `only in account side, for /home/me/code/app only: notes` para sa server na idinagdag para sa iisang folder (ang karaniwang `claude mcp add`, tingnan sa ibaba);
- `account work has its own …, used in its sessions in place of the group's` kapag kapangalan ng isang server ng group ang sariling server ng account;
- ang `.mcp.json` ng folder na ito, kasunod ng `waiting for approval in` at ng mga account na naghihintay pa ng pag-apruba;
- ang mga server na `in no account, only in ~/.claude.json (plain claude's)`, kasama ang command na [`ccam migrate --mcp`](/features/migrate) na kumokopya sa mga ito.

Inaalis ng `ccam mcp remove ctx` ang server sa group, pati sa mga kopyang ginawa ng mga pagsisimula ng Remote Control sa `.claude.json` ng mga account.

### Pag-share ng sariling mga server ng isang account

```sh
ccam mcp import work
ccam mcp import work gh --force
```

Inililipat ng `ccam mcp import work` ang mga server na ang `work` lang ang mayroon, kasama ang mga para sa iisang folder lang, sa group na ginagamit nito para mag-share ng MCP, at inaalis ang mga ito sa `.claude.json` nito pagkatapos gumawa ng backup. Nilalaktawan ang server kapag ginagamit na ng group ang pangalan nito para sa ibang definition. Sa `--force`, ang definition ng group ang pinapalitan, pagkatapos i-save ang lumang `mcp.json`, at sa `--keep-local`, naiiwan ang mga entry sa `.claude.json` ng account ([paano](#leaving-and-joining)).

## Paano ito gumagana

Ang mga file na kasangkot:

- `~/.local/share/ccam/groups/<group>/mcp.json`: ang mga shared na server, `{"mcpServers": {…}}`, ang format na binabasa ng `--mcp-config`. Isinusulat ito sa pansamantalang file na saka nire-rename, na may mode na `0600` dahil madalas may API key ang mga server entry, at sa ilalim lang ng lock na `<group>/.mcp.json.lock`. Kaya kapag sabay na pinatakbo ang dalawang `ccam mcp add`, parehong napapanatili ang mga server nila.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: ang sariling file ng Claude Code na may mga server ng account. Binabasa lang ng ccam ang value na `mcpServers` nito gamit ang pag-scan sa iisang key na iyon, at hindi nito kailanman pina-parse ang buong file habang nagsisimula ang Claude Code.
- `~/.local/state/ccam/mcp/<name>/`: ang file na `seen`, ang `sync-stamp` (may hash ng bawat kopyang isinulat ng ccam, para makilala nito ang kopyang walang gumalaw mula sa kopyang in-edit mo), ang `sync-checked` (ang huling nakita ng sync strategy), ang `kept` (ang mga server na naiwan sa account nang umalis ito sa pag-share ng MCP) at mga backup ng `.claude.json`.

Dalawa ang strategy, at itinatakda ito ng `mcp_strategy` sa `~/.config/ccam/config.toml`. Flag strategy ang default:

<!-- motion:mcp-flag -->

1. Hinahanap ng ccam ang MCP group ng account, at sa iisang `stat`, tinitiyak nitong may `mcp.json` ang group, nang hindi ito pina-parse.
2. Inilalagay ng ccam ang `--mcp-config=<path>` kasunod mismo ng `claude`, bago ang sarili mong mga argument, kaya nalalapat pa rin sa ibabaw nito ang sarili mong `--mcp-config` o `--strict-mcp-config`.
3. Tinitingnan ng ccam kung nagbago ang `.claude.json` ng account mula noong huling pagsisimula, at saka lang nito pina-parse ang mga server doon.
4. Pinapalitan ng ccam ang sarili nito ng Claude Code (`exec`).

Kasunod mismo ng `claude` napupunta ang argument, bago ang sa iyo:

<!-- motion:launch-mcp -->

Iisang argument ang path, `--mcp-config=<path>`, hindi dalawa. Tumatanggap ng ilang value ang `--mcp-config` ng Claude Code, kaya babasahin ng `claude --mcp-config a.json "prompt"` ang prompt bilang pangalawang config file at papalya ito na may `MCP config file not found`. Naiiwasan ito ng anyong iisang argument, kaya gumagana ang prompt o subcommand na kasunod nito. Binabasa ng ccam ang subcommand ng Claude Code mula sa mga argument gaya ng ginagawa ng Claude Code, na nilalaktawan ang mga option kasama ang mga value nito, at hindi nito isinasama ang flag sa mga kasong tinatanggihan ito ng Claude Code: sa `remote-control` o `rc` (sa ibaba), sa command ng background session na nauuna sa lahat (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), at sa `ccam work mcp list`, `get` at `remove`. Sa tatlong iyon, binabanggit na lang ng ccam ang mga server ng group sa standard error:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Nananatili ang flag sa bawat ibang subcommand at sa bawat session. Nilo-load ng Claude Code ang mga `--mcp-config` server bukod pa sa sariling mga server ng account; kapag magkapangalan, ang entry sa `.claude.json` ang nananaig. Nagsusulat lang ang flag strategy sa `.claude.json` para sa Remote Control, kapag umalis ang isang account sa pag-share ng MCP o sumali ulit dito ([sa ibaba](#leaving-and-joining)), at para sa `ccam mcp import`.

Hindi tumatanggap ng `--mcp-config` ang `claude remote-control` (`rc`), at sa `.claude.json` lang kumukuha ng mga server ang mga session nito. Sa `ccam work rc`, hindi isinasama ng ccam ang flag, at kapag nasa terminal, nagtatanong ito kung kokopyahin ang mga server ng group sa `.claude.json`, na may backup, gaya ng ginagawa ng `sync` strategy. Nagtatanong ito hangga't wala pang kopya, at pagkatapos noon, magtatanong lang ulit ito kapag nagbago ang `mcp.json` ng group o nawala ang isang kinopyang server ([Remote Control](/guides/remote-control#what-ccam-does)). Dahil nananaig ang ganitong kopya sa `--mcp-config` kapag magkapangalan, ina-update ng `ccam mcp add`, `add-json`, `remove` at `import` ang mga kopyang hawak ng ibang account ng group:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

Lumalabas lang ang linyang `✓ Updated` kapag may kopyang nagbago. Ganito rin ina-update ang kopyang ginawa ng mas lumang bersyon ng ccam, pati ang kopya pagkatapos ng `ccam migrate`.

Sa `.claude.json` lang ng account na iyon napupunta ang server na idinagdag sa loob ng session gamit ang `claude mcp add`. Local scope ang gamit ng karaniwang `claude mcp add`: naglo-load lang ang server para sa iisang account na iyon sa iisang folder na iyon (sa `-s user`, magagamit ito ng account sa bawat folder). Hindi ito nakikita ng ccam habang nangyayari, dahil napalitan na ng Claude Code ang process ng ccam, kaya sa susunod na pagsisimula ito sumusuri. Nasa file na `seen` ang modification time ng `.claude.json` at ang mga pangalan ng server na naiulat na. Kapag iba na ang oras, ikinukumpara ng ccam ang mga pangalan sa group, at nagpi-print ito ng pahiwatig nang isang beses para sa bawat bagong server, nang hindi naghihintay ng input, alinman ang strategy:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

Binabanggit din ng pahiwatig ang sariling server ng account na kapangalan ng isang server ng group, dahil ang sa account ang nananaig sa mga session nito.

Sa `mcp_strategy = "sync"`, lumalabas ang mga server sa `claude mcp list` at `/mcp` bilang karaniwang user server, at isinusulat ng ccam ang mga ito sa `.claude.json` ng bawat account bago magsimula ang Claude Code:

<!-- motion:mcp-sync -->

1. Ikinukumpara ng ccam ang modification time ng `mcp.json` ng group sa `sync-stamp`, at ang `.claude.json` ng account sa huli nitong nakita. Kapag walang nagbago sa dalawa, wala nang ibang nangyayari. Kapag may nagbago, tinitiyak din nitong nasa `.claude.json` pa ang bawat server ng group, at ibinabalik ang kopyang nawala (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Kinukuha nito ang sariling lock ng Claude Code: ang folder na `.claude.json.lock` katabi ng file, na ginagawa gamit ang `mkdir`. Naghihintay ito nang hanggang 2 segundo, at itinuturing na stale ang lock na mas matanda sa 10 segundo, gaya ng ginagawa ng lock library ng Claude Code.
3. Sine-save nito ang kasalukuyang `.claude.json` sa `backups/` sa state folder, at itinatabi ang 5 pinakabago.
4. Itinatakda nito ang bawat server ng group sa `mcpServers`, inaalis ang mga server na isinulat nito dati na wala na sa group, at isinusulat nang atomic ang file na may orihinal nitong mode, kapag may nagbago lang. Ang mga kopya lang na isinulat nito at hindi ginalaw ninuman mula noon ang binabago o inaalis nito. Kapag may sariling server ang account na kapangalan ng isang server ng group, pinapanatili ng ccam ang server ng account at sinasabi ito nang isang beses: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Itinatala nito ang bagong stamp kasama ang hash ng bawat kopya, at nagsisimula ang Claude Code nang walang `--mcp-config`.

Nilalaktawan ang sync, na may `ccam: account work is already running, skipping MCP sync`, kapag may tumatakbong session ang account, paano man sinimulan ang Claude Code, dahil isinusulat ulit ng Claude Code ang `.claude.json` habang tumatakbo ito. Kapag pumalya ang sync, ipi-print ang `ccam: MCP sync failed (launching anyway): …` at magsisimula pa rin ang Claude Code.

### Pag-alis at pagsali

Pinapanatili ng account na tumigil mag-share ng MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) ang mga server ng group: kinokopya ng plano ang mga ito sa `.claude.json` nito, na may backup, at hindi ginagalaw ang sarili nitong mga server na kapareho ang pangalan. Sa `--fresh`, wala itong nakukuha, at inililista ng plano ang mga server na hindi na maglo-load. Kapag sumali ulit ito sa group na may mga server na iyon, inaalis ang mga naiwang kopya na walang gumalaw, para maabot ito ng mga susunod na pagbabago ng group.

Inililipat ng `ccam mcp import` ang sariling mga server ng isang account sa group nito:

<!-- motion:mcp-import -->

Binabasa ng ccam ang mga server ng account, ang sarili nito at ang mga para sa iisang folder lang, at ikinukumpara ang bawat isa sa kapangalan nitong server sa group, nang hindi pinapansin ang pagkakasunod-sunod ng mga key at ang espasyo. Nagiging server ng group para sa bawat folder ang server ng isang folder (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); tinatanggihan ang iisang pangalan na may dalawang magkaibang definition sa magkaibang folder. Hindi iniaalok ang mga server ng plugin, dahil dala na ang mga ito ng plugin. Kinokopya ang server na wala pa sa group, o nasa group na may parehong definition. Nilalaktawan ang naiiba, dahil ang definition ng group ang ginagamit ng lahat ng ibang account:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Sa `--force`, pinapalitan ang server ng group, at sine-save muna ang dating `mcp.json` sa `.ccam-backup/<time>/mcp.json` sa loob ng group folder. Pagkatapos, inaalis ng ccam ang mga kinopyang entry sa `.claude.json` ng account, ang sarili nito at ang sa folder, sa iisang pagsulat, sa ilalim ng parehong lock at pagkatapos gumawa ng backup sa state folder. Naka-lock ang `mcp.json` ng group mula nang basahin ito ng ccam hanggang maalis ang mga entry na iyon, para walang makapag-alis ng server sa group sa pagitan. Kailangan ito dahil mananaig ang entry ng account sa entry ng group kapag magkapangalan. Sa `--keep-local`, naiiwan ang mga entry sa `.claude.json` ng account.

## Kaligtasan at mga espesyal na kaso

- **Mga sign-in.** Nasa `.credentials.json` ng bawat account (`mcpOAuth`) ang mga token ng mga server na nagsa-sign in gamit ang OAuth, hindi sa listahan ng server, kaya hindi kasamang naishe-share ang sign-in kapag shine-share ang server. Mag-sign in nang isang beses sa bawat account gamit ang `/mcp`. Hindi kailanman kumokopya ng sign-in ang ccam, at hindi rin ito ginagawa ng [`ccam migrate`](/features/migrate): kapag kinopya ang isang refresh token, nala-log out ang lahat ng iba pang may hawak nito. Binabanggit ng [`ccam ext`](/features/ext) at `ccam doctor` ang mga server na hindi pa naka-sign in ang isang account pero naka-sign in na ang iba, at sinasabi ng `ccam next --continue` kung alin ang kulang sa bagong account. Walang login file na napupunta sa group.
- **Mga tumatakbong account.** Kinokopya ng `import` ang mga server sa group pero hindi ginagalaw ang sariling mga entry ng tumatakbong account, at sinasabi nito iyon; patakbuhin ulit ito pagkatapos ng session. Nilalaktawan ng sync ang mga tumatakbong account. Natutukoy rin ng dalawa ang mga Claude Code session na sinimulan nang walang ccam.
- **Mga kopya para sa Remote Control.** Hindi ginagalaw ang kopya ng tumatakbong account: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Sa `mcp_strategy = "sync"`, walang kailangang i-update, dahil nagsi-sync ang bawat pagsisimula.
- **Mga sirang file.** Kapag hindi valid na JSON ang `.claude.json`, hindi ito ginagalaw ng sync at iniuulat nito ang error. Kapag hindi makuha ang lock sa loob ng 2 segundo, iniuulat ng ccam ang `could not lock … (Claude Code is writing the file)`.
- **Mga account na hindi nagshe-share ng MCP.** Tumatanggi ang `import` at sinasabihan kang ilagay muna ang account sa group na nagshe-share ng MCP (`ccam group join <group> side`).
- **Mga pangalan ng group.** Pangalan ng group lang ang tinatanggap ng `-g`; nagiging folder ito sa ilalim ng `groups/`, kaya tinatanggihan ang mga pangalang gaya ng `../x`.

## Kaugnay

- [Pag-share sa pagitan ng mga account](/features/share)
- [Pagkopya ng dati nang setup](/features/migrate)
- [Paggamit ng Remote Control sa ccam](/guides/remote-control)
- [Sanggunian ng mga command](/docs/commands)
