---
title: "Pag-share sa pagitan ng mga account"
description: "Shine-share ng mga ccam group ang MCP server, settings.json, CLAUDE.md, extension at kasaysayan ng usapan ng mga Claude Code account; hiwalay ang bawat login."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

May sariling login ang bawat account. Puwedeng i-share ang lahat ng iba pa gamit ang mga **group**: nakasaad sa isang group kung aling mga item ang shine-share nito at kung aling mga account ang kasama rito. Nili-link ng ccam ang mga file ng mga account na iyon sa iisang folder, ang `~/.local/share/ccam/groups/<group>/`, kaya lumalabas sa lahat ng account ang pagbabagong ginawa sa isa.

## Ano ang puwedeng i-share

| Item | Ano ang shine-share |
| --- | --- |
| `mcp` | Mga MCP server: ang `mcp.json` ng group, na ipinapasa sa Claude Code sa pagsisimula ([Mga shared na MCP server](/features/mcp)) |
| `settings` | `settings.json`: mga permission, hook, model, status line |
| `memory` | ang global na `CLAUDE.md` |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | kasaysayan ng usapan: `projects/` at `history.jsonl`, para maituloy ng ibang account ang isang usapan |

Ang una mong account ang gumagawa ng group na `default`, na nagshe-share ng lahat maliban sa kasaysayan ng usapan, at sumasali rito ang mga susunod na account maliban kung iba ang sabihin mo. Kapag walang group ng isang account na nagshe-share ng isang item, nananatili ang item na iyon sa sariling folder ng account.

Hindi kailanman shine-share ang mga login file na `.credentials.json` at `.claude.json`. Mga path lang mula sa isang nakapirming listahan ang nili-link ng ccam, at wala sa listahang iyon ang dalawang ito.

## Mga group

Ang pinakakaraniwang pagbabago: ituloy sa ibang account ang usapang sinimulan sa isang account. Para magawa ito, idagdag sa group ang kasaysayan ng usapan:

```sh
ccam group set default --add history
```

Pagkatapos nito, iisang kasaysayan ng usapan na ang gamit ng lahat ng account sa `default`. Puwedeng sumali ang isang account sa ilang group, pero iisang group lang ang pinanggagalingan ng bawat item. Kung gusto mong mag-share ng kasaysayan ang `work` at `side` pero hindi ang iba mo pang account, huwag isama ang kasaysayan sa `default` at bigyan ang dalawa ng sarili nilang group. Ganito ang setup na iyon sa `config.toml`:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

Ipinapakita ng `ccam share work` kung ano ang shine-share ng isang account at kung aling group ang dinadaanan nito. Magagawa rin ang parehong mga pagbabago sa tab na **Groups** ng [dashboard](/features/dashboard); pindutin ang `s` sa isang account para piliin ang mga group nito.

## Paggamit

Ibinibigay ang mga account ayon sa pangalan o numero, at ang mga item bilang listahang pinaghihiwalay ng kuwit, mula sa `mcp`, `settings`, `memory`, `extensions` at `history`. Kapag nagdaragdag ka ng account, pinipili ang mga group nito gamit ang `ccam add --group <group>` (puwedeng ulitin) o `--no-group` ([Pagdaragdag ng mga account](/features/accounts)).

### Pagtingin sa mga group

```sh
ccam group
ccam group show default
ccam share work
```

Inililista ng `ccam group` (o `ccam group list`) ang mga group, kung ano ang shine-share ng bawat isa at ang mga account nito. Idinadagdag pa ng `ccam group show default` ang folder ng group at ang mga MCP server nito. Mula naman sa kabilang panig tumitingin ang `ccam share work`: kung ano ang shine-share ng iisang account, at sa aling group.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Paggawa ng group

```sh
ccam group add team --items history --members work,side
```

Gumagawa ang `ccam group add` ng group na nagshe-share ng mga item na ibinigay sa `--items` sa mga account na ibinigay sa `--members`. Puwedeng iwanan ang `--members` at magdagdag ng account mamaya gamit ang `ccam group join`. Inililipat sa folder ng group ang mga item na iyon mula sa mga account: pinupuno ito ng unang kopya, at isinasama ang iba, habang itinatabi sa backup ng account ang bawat file na naiiba ([Kapag nagsimulang mag-share ang isang account](#when-an-account-starts-sharing)). Pinipili ng `--from <account>` kung kaninong kopya ang unang ipapasok; kapag wala ito, nauuna ang default na account, saka ang iba ayon sa numero.

### Pagbabago sa shine-share ng isang group

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

Sa `--add`, nagsisimulang mag-share ng mga item ang bawat account sa group, at sa `--remove`, tumitigil ang mga ito; puwedeng ibigay nang sabay ang dalawa. Itinatakda naman ng `--items` ang buong listahan, at hindi ito puwedeng isabay sa dalawang iyon. May naiiwang kopya ng laman ng group sa account na tumitigil mag-share ng isang item, at sa `--fresh`, nagsisimula itong wala nito (may kopya pa ring naiiwan sa in-import na folder). Gumagana ang `--from` gaya sa `ccam group add`.

### Pagdaragdag at pag-aalis ng mga account

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

Inilalagay ng `ccam group join team personal` ang `personal` sa `team`, kaya nagsisimula itong mag-share ng mga item ng group. Tinatanggihan ang account na kumukuha na ng isa sa mga item na iyon mula sa ibang group; inaalis muna ito ng `--replace` sa group na iyon. Inaalis naman ng `ccam group leave team side` ang `side`: may naiiwan ditong kopya ng mga item ng group, pati ng mga MCP server, o sa `--fresh`, nagsisimula itong wala ng mga iyon ([Kapag tumigil mag-share ang isang account](#when-an-account-stops-sharing)). Tumatanggap ang dalawang command ng ilang account nang sabay.

### Pagpapalit ng pangalan at pag-alis ng group

```sh
ccam group rename team pair
ccam group remove pair --leave
```

Sa config lang pinapalitan ng `ccam group rename team pair` ang pangalan ng group, kaya walang inililipat. Inaalis muna ng `ccam group remove pair --leave` ang mga account ng group, na may kanya-kanyang kopya ng mga item nito, saka inaalis ang group; kapag walang `--leave`, tinatanggihan ang group na may mga account pa ([detalye](#renaming-removing-and-the-old-format)).

### Mga plano, tanong at dry run

```sh
ccam --dry-run group set default --add history
```

Nagpi-print ng plano ang bawat command na naglilipat ng data, nagtatanong tungkol sa bawat file na naiiba sa kopya ng group, at nagtatanong ng `Proceed? [y/N]` bago may baguhin:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

Ipi-print ng `--dry-run` ang plano at walang binabago; tinatanggihan ito ng `ccam group rename`, na wala namang inililipat. Sa `--prefer group|mine|merge`, pare-pareho ang pasya sa bawat conflict sa halip na magtanong. Sa `-y` o `--yes`, tumatakbo ang command nang hindi nagtatanong, at sinusunod ng mga conflict ang `--prefer`, o ang default ng bawat file ([mga conflict](#how-it-works)).

## Kapag nagsimulang mag-share ang isang account

Kapag nagsimulang mag-share ng item ang isang account (sumali ito sa isang group, o idinagdag ng group nito ang item), ito ang ginagawa ng ccam:

1. nagpi-print ng plano ng bawat file na ililipat, kokopyahin o ili-link nito para sa bawat account, at nagtatanong bago magsimula;
2. inililipat ang mga file ng account sa group folder kung wala pang laman ang group, o idinadagdag ang mga file na wala pa sa group;
3. kapag magkaiba ang parehong file, nagtatanong kung pananatilihin ang bersyon ng group, gagamitin ang sa iyo, o pagsasamahin ang JSON;
4. itinatabi ang orihinal mo sa `.ccam-backup/<time>/` sa loob ng account folder;
5. pinapalitan ang orihinal ng link papunta sa group.

Ipinapangalan ang mga file ng usapan ayon sa session ID nila, kaya nagsasama ang mga kasaysayan mula sa ilang account nang walang conflict.

Hindi binabago ng ccam ang isang account habang tumatakbo ang Claude Code bilang account na iyon, paano man ito sinimulan (kasama ang mga background session), dahil patuloy na sumusulat ang session sa mga file na inililipat. Isara muna ito. Sumusuri ulit ang ccam bago mismo mag-save, kaya nahuhuli rin nito ang session na nagsimula habang hinihintay nito ang sagot mo.

## Kapag tumigil mag-share ang isang account

```sh
ccam group leave team work
ccam group set default --remove history
```

Inaalis ng `ccam group leave team work` ang iisang account sa isang group, at pinapatigil naman ng `ccam group set default --remove history` ang buong group sa pag-share ng isang item. Alinman ang gamitin mo, inaalis ang link at nakakakuha ang account ng sarili nitong kopya ng kasalukuyang laman ng group; napupunta ang mga MCP server ng group sa `.claude.json` nito, katabi ng sarili nitong mga server. Idagdag ang `--fresh` kung gusto mong magsimula itong walang laman; sa ganoon, inililista ng plano ang mga MCP server na hindi na maglo-load. Laging may naiiwang kopya sa in-import na folder gaya ng `~/.claude`. Pinapanatili ng group ang laman nito para sa ibang account.

## Kopyahin ang dati nang setup

Kung gumamit ka na ng Claude Code bago ang ccam, nasa `~/.claude` ang settings mo at nasa `~/.claude.json` ang mga MCP server mo. Kinokopya ng `ccam migrate` ang mga ito sa isang group, kaya makukuha ito ng bawat account na nagshe-share ng mga item na iyon:

```sh
ccam migrate
```

Ipinapakita muna ng ccam kung ano ang kokopyahin nito, at nagtatanong ito. Binabasa lang nito ang `~/.claude`, hindi kailanman kumokopya ng login, at kinokopya lang nito ang kasaysayan ng usapan kapag may `--history`. Nasa [Pagkopya ng dati nang setup](/features/migrate) ang checklist, ang mga option at ang mga MCP sign-in.

## Mga MCP server

Iniimbak ng Claude Code ang mga MCP server sa `.claude.json`, kasama ng login, kaya hindi puwedeng i-share ang file na iyon. Sa halip, iniimbak ng ccam ang mga server ng isang group sa `mcp.json` nito, at sinisimulan ang Claude Code na may `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Nananatili sa account na iyon ang server na idinagdag mo sa loob ng session gamit ang `claude mcp add`; sa susunod na pagsisimula ng account, binabanggit ito ng ccam kasama ang command na naglilipat dito sa group (`ccam mcp import work gh`). Nasa login ng bawat account ang sign-in ng mga server na nagsa-sign in gamit ang OAuth, kaya mag-sign in nang isang beses sa bawat account gamit ang `/mcp`. Nasa [Mga shared na MCP server](/features/mcp) ang mga command, ang strategy na `sync` at ang Remote Control.

## Dalawang account sa iisang folder

Pare-parehong file ang sinusulatan ng mga account na nagshe-share ng kasaysayan ng usapan. Kapag nagsimula ka ng pangalawang Claude Code session sa folder na may tumatakbo nang ibang account ng parehong group, nagbababala ang ccam at nagtatanong kung itutuloy.

## Paano ito gumagana

Ang mga file na kasangkot:

- `~/.config/ccam/config.toml`: ang mga entry na `[[group]]`: `name`, `items`, `members` at, kapag iba ang pangalan ng folder, `dir`.
- `~/.local/share/ccam/profiles/<name>/`: ang `CLAUDE_CONFIG_DIR` ng account.
- `~/.local/share/ccam/groups/<folder>/`: ang mga shared na kopya.

Kapag binasa ang `config.toml`, nireresolba ang mga group ng bawat account para maging iisang folder bawat item. Mga 25 µs ito para sa limang account, kaya `config.toml` lang pa rin ang binabasa ng isang pagsisimula. Error ang config na magbibigay sa isang account ng iisang item mula sa dalawang group, at walang masisimulan hangga't hindi ito naaayos.

Sa isang kopya ng config ginagawa ang pagbabago:

1. Binabago ng command ang kopya, at doon sinusuri ang mga patakaran.
2. Ikinukumpara ng ccam ang luma at ang bago, at bumubuo ito ng plano para sa bawat account na nagbabago ang mga item. Isa-isang binubuo ang mga plano, at nakikita ng bawat isa kung ano ang ilalagay ng mga nauna sa mga group folder, kaya ang unang account lang ang naglilipat ng kopya nito. Ganito ang pagkakasunod-sunod ng pinagmumulan ng unang kopya ng group: ang group folder (kung may laman na ito), ang account na `--from`, ang default na account, saka ang iba pang account ayon sa numero.
3. Tumatanggi ang ccam kapag tumatakbo ang isa sa mga account na iyon, paano man sinimulan ang Claude Code (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), at sa Windows na walang Developer Mode, kapag mangangailangan ng link ang isang file.
4. Pinagpapasyahan ng ccam ang mga conflict (sa pagtatanong, o gamit ang `--prefer`), ipinapakita ang plano at humihingi ng kumpirmasyon.
5. Bago mismo mag-save, sumusuri ulit ang ccam. Humihinto ang pagbabago kapag may account na nagsimula habang hinihintay ng ccam ang mga sagot mo; humihinto rin ito kapag binago ng ibang ccam process ang parehong mga group sa pagitan (`the groups changed while this plan waited; nothing was moved, make the change again`). Sine-save ang bagong config bago may ilipat, at itinatala ang pagbabago sa `~/.local/state/ccam/group-change.json`. Kapag huminto ang isang hakbang sa kalagitnaan, naiiwan ang talang iyon: tinatapos ng `ccam doctor --fix` ang pagbabago ayon sa pagkakasunod-sunod nito, gamit ang mga sagot na ibinigay mo, kasama ang mga hakbang sa MCP, at hanggang doon, walang ibang pagbabago sa group na puwedeng magsimula (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Unang tumatakbo ang mga hakbang sa MCP. Kapag inalis ng mga account ang mga extension sa isang group, itinuturo sa group folder ang mga plugin list ng group na may path na dumadaan sa folder ng isang account (`group plugin lists:` sa plano). Saka tumatakbo nang sunod-sunod ang mga plano. Inililipat ng bawat hakbang ang data sa group o sa backup folder; ang mga file lang na kapareho ng kopya ng group ang binubura sa halip na i-back up.

May allow list ang ccam ng mga path na sakop ng bawat item, at walang paraan para makarating sa isang group ang anumang wala roon. Tahasan ding nakatala sa ccam na hindi kailanman shine-share ang `.credentials.json` at `.claude.json`, at humihinto ito na may internal error kapag lumabas ang alinman sa dalawa sa listahan. Walang path ang item na `mcp`: nasa loob ng `.claude.json` ang listahan ng server, kaya sa `mcp.json` ng group dumadaan ang [pag-share ng MCP](/features/mcp).

Ito ang nangyayari sa iisang folder, ang `projects/`, kapag nagsimulang mag-share ng kasaysayan ang `side` at may laman na ang group:

<!-- motion:share-on -->

Kapag wala pang laman ang group sa path na iyon, ang account ang unang nagshe-share nito, at inililipat doon ang folder nito nang walang binabago. Kung may laman na, inililipat sa group ang bawat file na wala pa roon, at nananatili sa folder ng account ang mga file na nasa magkabilang panig, kaya ang bersyon ng group ang napapanatili. Binubura ang mga file na kapareho ng nasa group, at binabanggit ng plano ang mga naiiba (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Pagkatapos, napupunta ang folder ng account sa `.ccam-backup/<time>/` sa loob ng account folder, at isang link ang pumapalit dito. Kapag link mismo papunta sa sariling entry ng sumasaling account ang entry ng group, ang laman ng account ang ipinapasok sa group kapalit nito. Ipinapangalan ang mga file ng usapan ayon sa session ID nila, kaya nagsasama ang mga kasaysayan mula sa ilang account nang hindi nagbabanggaan. Nag-iimbak ang mga registry sa `plugins/` ng mga absolute path na dumadaan sa account folder; itinuturo ng ccam ang mga ito sa folder ng group, at pinagsasama ang mga entry ng account sa registry na mayroon na ang group.

Binabaligtad naman ng pag-alis ang link:

<!-- motion:share-off -->

Kinokopya muna ng ccam ang kasalukuyang laman ng group sa `.ccam-backup/incomplete-<name>` sa account folder, at saka lang pinapalitan ang link kapag kumpleto na ang kopya. Kapag huminto ang pagkopya, naiiwan ang link at kumokopya ulit ang `ccam doctor --fix` (ipinapakita ng plano ng ganitong pagtatapos ang `restore <entry>: … (copied back from the group before a stop)`). Pinapanatili ng group ang laman nito para sa ibang account.

- Inaalis lang ng ccam ang link kung tumuturo pa rin ito sa groups folder gaya noong ginawa ang plano. Hindi ginagalaw ang path na nagbago mula noon, gaya ng totoong file sa dating puwesto ng link, at humihinto ang pagbabago.
- Sa `--fresh`, nilalaktawan ang pagkopya.
- Kapag naglilipat ang isang account ng item sa group na wala pang laman ang folder, may dala itong kopya ng nakita nito, kaya hindi nawawala ang mga file nito. Inihahanda ang kopyang iyon sa `<group>/.ccam-incomplete-<name>` hanggang makumpleto ito.
- Pinapanatili ng account na tumitigil mag-share ng MCP ang mga server ng group: napupunta ang mga ito sa sarili nitong `.claude.json` (may itinatabing backup), maliban kung may server na ang account na may parehong pangalan, na hindi ginagalaw. Sa `--fresh`, inililista na lang ng plano ang mga server na hindi na maglo-load. Kapag sumali ulit ang account, inaalis ang mga kopyang walang nagbago.
- Kapag umalis ang isang account sa `extensions`, itinuturo rin sa group folder ang mga plugin list ng group na may path na dumaraan sa folder ng umaalis na account; para sa ibang account, sa parehong mga plugin pa rin humahantong ang mga binagong path.

Conflict ang iisang file na nasa magkabilang panig pero magkaiba ang laman:

<!-- motion:share-conflict -->

Ikaw ang pumipili para sa mga iisang file gaya ng `settings.json`; sa loob ng mga folder, nananatili ang kopya ng group, at binabanggit ng plano ang mga file na naiiba. Nakadepende sa file ang mga pagpipilian; ang una ang default:

| File | Mga pagpipilian |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Ibang `.json` file | `keep group`, `use mine`, `merge JSON` |
| Anumang iba pa | `keep group`, `use mine` |

Pinagsasama ng `merge JSON` ang mga object nang recursive, pinagdudugtong ang mga array nang walang duplicate, at pinapanatili ang value ng group kapag magkaiba ang itinakda ng dalawang panig sa parehong key, kaya walang pagbabagong nakikita ang ibang account. Sa bawat pagpipilian maliban sa `keep group`, sine-save muna ang kopya ng group sa `.ccam-backup/<time>/group/` ng account. Laging napupunta sa backup ang sarili mong file.

Sa bawat pagsisimula, ikinukumpara ng ccam ang bawat path sa listahan sa mga group ng account, gamit lang ang `lstat` at `readlink`. Agad na ginagawa ang nawawalang link. Kapag may totoong file sa lugar na dapat may link, link na mali ang tinuturo, o lumang link, humihinto ang pagsisimula at itinuturo ang `ccam doctor --fix`.

### Pagpapalit ng pangalan, pag-alis at ang lumang format

- Config lang ang binabago ng `ccam group rename`. Hindi nagbabago ang pangalan ng folder, at itinatala ito ng group bilang `dir`, kaya walang inililipat at walang puwedeng mawala.
- Tinatanggihan ng `ccam group remove` ang group na may mga account, maliban kung idagdag mo ang `--leave`. Sa ganoon, may naiiwang kopya sa bawat account, at napupunta ang folder sa `~/.local/share/ccam/trash/` maliban kung ginagamit ito ng ibang group.
- Bago nagkaroon ng mga group, may table na `[profile.share]` sa `config.toml` para sa bawat account. Binabasa ng ccam ang format na iyon bilang mga group nang walang inililipat. Sa unang pag-save, isinusulat nito ang bagong format at itinatabi ang lumang file bilang `config.toml.bak`. Nagiging iisang group, na ipinangalan sa folder, ang mga item na shine-share ng parehong mga account; nakakakuha ang iba ng mga pangalang gaya ng `default-history` at patuloy na ginagamit ang parehong folder.

### Sa Windows

Gumagawa lang ang Windows ng mga symbolic link sa Developer Mode (Settings > System > For developers) o para sa administrator. Kapag wala ang karapatang iyon, nagiging directory junction ang shared na folder, na pareho lang ang gamit para sa Claude Code. Symbolic link lang ang puwede sa shared na file (`settings.json`, `CLAUDE.md`, `history.jsonl`), kaya tinatanggihan ang pagbabago sa group na nangangailangan nito bago pa may mailipat. Dahil din dito, `mcp` at `extensions` lang ang laman ng group na `default` na ginagawa roon ng unang `ccam add`, at sinasabi iyon ng ccam. Tinatanggihan din ang `ccam add --group` papunta sa group na nagshe-share ng settings, memory o kasaysayan.

## Kapag may nasira

```sh
ccam doctor
ccam doctor --fix
```

Kapag naging ordinaryong file ang isang shared na path, halimbawa pagkatapos mong mano-manong ibalik ang isang backup, humihinto ang ccam bago simulan ang Claude Code at itinuturo ang `ccam doctor --fix`. Ili-link ulit ng pag-aayos ang path sa group: magiging kopya ng group ang file kapag wala pang kopya ang group; kung mayroon na, pinapanatili ng group ang sarili nitong kopya, at napupunta ang sa iyo sa backup na binabanggit ng `--fix`. Tinatapos din ng `ccam doctor --fix` ang pagbabago sa group na huminto sa kalagitnaan ([Pagsusuri at pag-aayos](/features/doctor)).

## Kaligtasan at mga espesyal na kaso

- **Mga tumatakbong account.** Tinatanggihan ang pagbabago habang tumatakbo ang Claude Code bilang isa sa mga account na inililipat nito, dahil patuloy na sumusulat ang session sa mga file na iyon, sinimulan man ito ng ccam o hindi (karaniwang `claude`, isang IDE, mga background session). Inuulit ang pagsusuri bago mismo mag-save. Ang tinukoy na account lang ang naaapektuhan ng pag-alis at pagsali; binabago rin ng pag-alis sa `extensions` ang mga path sa mga plugin list ng group, pero hindi nagbabago ang kahulugan ng mga ito para sa iba. Ipi-print pa rin ng `--dry-run` ang plano.
- **Mga backup.** May sariling `.ccam-backup/<time>/` folder ang bawat plano sa account folder. Hindi kailanman binubura ng ccam ang mga ito.
- **Sarili mong mga link.** Kung link na ginawa mo ang isang path, halimbawa papunta sa isang dotfiles repository, at walang laman ang group, kinokopya ng ccam sa group ang target ng link, at inililipat sa backup ang link mismo. Hindi ginagalaw ang target.
- **Mga in-import na folder.** Sa mismong kinalalagyan nito binabago ang account na inirehistro gamit ang `ccam import` (gaya ng `~/.claude`), kaya nakikita rin ng karaniwang `claude` ang pagbabago; sinasabi iyon ng plano. Laging may naiiwang kopya rito kapag umalis ito sa isang group, kahit may `--fresh`, at ganito rin ito inaalis ng `ccam remove` sa mga group nito bago kalimutan ang account. Nasa group folder ang mga shared na file nito habang kasama ito sa isang group, kaya alisin muna ang account (o umalis sa mga group) bago mo burahin ang `~/.local/share/ccam`.
- **Dalawang account sa iisang folder.** Pare-parehong file ang sinusulatan ng mga account na nagshe-share ng kasaysayan. Kapag nagsimula ang pangalawa sa folder na may tumatakbo na, nagbababala ang ccam at nagtatanong.
- **Mano-manong pagbabago.** Kapag may pangalan sa `members` na hindi account, hindi ito pinapansin ng ccam at iniuulat ito ng `ccam doctor`. Hindi puwedeng gamiting pangalan ng group ang `local`, `on`, `off` at `none`.

## Kaugnay

- [Mga shared na MCP server](/features/mcp)
- [Pagkopya ng dati nang setup](/features/migrate)
- [Ang dashboard](/features/dashboard)
- [Paano gumagana ang ccam](/docs/how-it-works)
- [Sanggunian ng mga command](/docs/commands)
