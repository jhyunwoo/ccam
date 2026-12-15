---
title: "Pagkopya ng dati nang setup"
description: "Kopyahin sa isang ccam group ang settings, CLAUDE.md, mga extension at MCP server ng dati mo nang ~/.claude gamit ang ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Kung gumamit ka na ng Claude Code bago ang ccam, nasa `~/.claude` at `~/.claude.json` ang setup mo. Kinokopya ito ng `ccam migrate` sa isang share group, kaya mula pa sa simula, nasa bawat account na nagshe-share ng mga item na iyon sa group ang setup na mayroon ka na. Binabasa lang ang source folder, at gumagana pa rin ang karaniwang `claude` gaya ng dati. Patakbuhin ito nang isang beses pagkatapos ng una mong `ccam add`; kapag may mga MCP server ang `~/.claude.json`, binabanggit ang mga ito ng unang `ccam add` sa tip nito.

Pagkatapos nito, kusang binabantayan ng [dashboard](/features/dashboard#copying-what-claude-gained) ang `~/.claude`: kapag may tool na nag-install doon ng skill, plugin o MCP server, nag-aalok itong kopyahin ang mga bago sa bawat account. Nananatiling paraan ang `ccam migrate` para kumopya nang mano-mano, item por item o sa group na pipiliin mo.

## Paggamit

### Pagkopya gamit ang checklist

```sh
ccam migrate
```

Kinokopya ng `ccam migrate` ang laman ng `~/.claude` sa group na `default`. Sa terminal, kapag walang item option at walang `--yes`, checklist muna ang ipinapakita ng ccam:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Tino-toggle ng Space (o `x`) ang item na nasa cursor, gumagalaw ang cursor sa mga arrow key o `j`/`k`, ipinapakita ng Enter ang plano, at nagpi-print ng `Cancelled.` ang Esc, `q` o Ctrl+C. May markang `not found` ang mga item na walang katapat sa source. Kapag in-uncheck mo ang lahat, ipi-print ng ccam ang `Nothing selected.` at hihinto ito.

Pagkatapos, ipi-print ng ccam ang plano at magtatanong ito bago kumopya:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Ang sariling mga account lang ang naaapektuhan ng isang group, at ang mga item lang na shine-share nito, kaya inililista ng buod ang mga account ng group. Kapag hindi shine-share ng group ang isa sa mga kinopyang item, o may mga account na wala rito, ipi-print ng ccam ang mga command na `ccam group set <group> --add <items>` at `ccam group join <group> <accounts>` na magbabago niyon.

### Pag-preview ng plano

```sh
ccam --dry-run migrate
```

Ipi-print ng `--dry-run` ang plano at hihinto ito bago magtanong o kumopya. Lumalabas pa rin ang checklist, kaya mapi-preview mo ang isang pagpili.

### Pagpili ng mga item nang walang checklist

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Ang mga item lang na binanggit mo ang kinokopya ng mga item option, at walang checklist na ipinapakita ang ccam:

- `--settings`: `settings.json`;
- `--memory`: ang global na `CLAUDE.md`;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` at `rules/`;
- `--mcp`: ang mga user MCP server (`mcpServers` sa `.claude.json`);
- `--history`: ang kasaysayan ng usapan (`projects/` at `history.jsonl`).

Kumokopya ang `-y` o `--yes` nang hindi nagtatanong, at kapag may conflict, ang kopya ng group ang pinapanatili. Kapag wala kang ibinigay na item option at walang checklist na ipinapakita ang ccam, dahil walang terminal o nagbigay ka ng `--yes`, kinokopya nito ang lahat maliban sa kasaysayan ng usapan. Hindi ito isinasama bilang default dahil puwedeng malaki ang `projects/`.

### Pagkopya mula sa ibang folder o papunta sa ibang group

```sh
ccam migrate ~/.claude-work --group work
```

Itinuturo ng argument na folder ang Claude Code folder na kukunan ng kopya; kapag wala ito, `~/.claude` ang ginagamit ng ccam. Itinuturo naman ng `-g` o `--group` ang group na paglalagyan ng kopya; kapag wala ito, `default`. Tinatanggihan ang mga pangalang `on`, `off`, `local` at `none`, halimbawa na may mensaheng `"off" cannot be a group name`.

## Paano ito gumagana

Bumubuo ang ccam ng kumpletong plano bago ito kumopya ng kahit ano: pinipili nito ang mga item, binabasa ang source at ang group, at pinaplano ang bawat path. Walang isinusulat hangga't hindi mo kinukumpirma.

1. **Paghahanap ng source.** Tinatanggihan ng ccam ang path na wala, hindi folder, o walang kahit isang kilalang entry ng Claude Code. Kung mga MCP server lang ang kokopyahin, ayos lang na walang laman o wala ang `~/.claude`, basta may mga server ang `~/.claude.json`. Hinahanap ng ccam ang `.claude.json` na kasama ng folder: sa loob nito, o para sa `~/.claude` na walang ganoong file sa loob, ang `~/.claude.json` na katabi nito. Doon ito iniimbak ng Claude Code kapag hindi nakatakda ang `CLAUDE_CONFIG_DIR`.
2. **Pagtatapat ng mga item sa mga path.** Galing ang bawat path sa parehong allow list na ginagamit ng mga group. Binabasa ang mga MCP server mula sa `.claude.json` sa pag-scan sa iisang key na iyon, hindi sa pag-parse ng buong file.
3. **Kumokopya, hindi naglilipat.** Napupunta ang mga file sa `~/.local/share/ccam/groups/<group>/`: isinusulat muna ang bawat isa sa pansamantalang file sa tabi ng target, saka ito nire-rename, kaya walang naiiwang kalahating file kapag naputol ang pagkopya. Napupunta ang mga MCP server sa `mcp.json` ng group sa ilalim ng lock nito: pinapanatili ang server na idinagdag ng ibang ccam process habang kumokopya ito, at ina-update pagkatapos ang mga kopyang ginawa para sa [Remote Control](/guides/remote-control).

Iisang source path ang itinatapat ng bawat item sa iisang group path:

<!-- motion:migrate-items -->

Putol-putol ang guhit ng dalawang hilera ng kasaysayan dahil kinokopya lang ang mga ito kapag may `--history`. Nasa listahan ng ccam ng mga file na hindi kailanman shine-share ang `.credentials.json` at `.claude.json`, kaya hindi umaabot sa group ang mga ito: humihinto ang ccam na may internal error kapag lumabas ang alinman sa dalawa sa mga path, at nilalaktawan ang mga ito ayon sa pangalan habang dinadaanan ang mga folder.

Binibigyan ng ccam ng state ang bawat path, at iyon ang inilalarawan ng bawat linya ng plano:

<!-- motion:migrate-states -->

- **Missing**: wala sa source, o file ito sa lugar na inaasahang folder. Inililista nang isang beses bawat item bilang `not found, skipped`.
- **Linked**: humahantong na sa kopya ng group ang source path, halimbawa kapag ccam profile folder ang source.
- **Same**: may kaparehong laman na ang group.
- **New**: wala pa ito sa group, kaya buo itong kinokopya.
- **Merge**: folder na nasa magkabilang panig. Ang mga file lang na wala sa group ang idinadagdag ng ccam; nananatili sa bersyon ng group ang mga file na naiiba, at sinasabi ng plano ang `group copies kept`. Sa `plugins/`, pinagsasama ang mga registry na `installed_plugins.json` at `known_marketplaces.json`, at binabago ang mga absolute plugin path para tumuro sa folder ng group.
- **Conflict**: file na nasa magkabilang panig pero magkaiba ang laman. Ikaw ang pumipili sa bawat file: `keep group`, `use mine`, at dagdag pa ang `merge JSON` para sa mga `.json` file (deep merge na nananaig ang group kapag nagbabanggaan ang mga value) o ang `merge by line` para sa `history.jsonl`. Conflict din ang MCP server na naiiba ang definition, na may `keep group` o `use mine`. Ang unang nakalistang pagpipilian ang default kapag pinindot mo ang Enter; laging pinapanatili ng `--yes` ang kopya ng group.

Kapareho ng checklist ng `ccam add` ang checklist na ito; tinitingnan ng ccam ang mga path at ang listahan ng MCP server para malaman kung aling mga item ang wala.

### Mga MCP sign-in

Nasa login file ang mga token ng mga MCP server na nagsa-sign in gamit ang OAuth, sa `.credentials.json` sa ilalim ng `mcpOAuth`, hindi sa listahan ng server. Hindi kinokopya ng ccam ang mga ito. Hawak ng kinopyang sign-in ang parehong refresh token ng orihinal, at nire-rotate ng server ang token na iyon sa unang pag-renew: mala-log out sa server na iyon ang lahat ng iba pang may hawak nito, pati ang source na `~/.claude`. Kaya para sa bawat kinopyang server na naka-sign in ang source, inililista ng linyang `sign-ins` ng plano ang mga account ng group na kailangang mag-sign in nang kanya-kanya gamit ang `/mcp`, at inuulit ito ng buod. Hindi sign-in ang entry na walang token, kaya hindi ito inililista, gayundin ang account na may sarili nang sign-in, o ang server na ang definition ng group ang pinapanatili. Walang login file na isinusulat.

## Kaligtasan at mga espesyal na kaso

- Binabasa lang ang source. Walang file doon na inililipat, nili-link o binabago, at hindi kailanman sinusulatan ang login ng source, kahit sa macOS na posibleng sa Keychain ito binabasa.
- Bago palitan ang isang file ng group, dahil sa `use mine`, sa pag-merge, o sa mga bagong MCP server sa dati nang `mcp.json`, sine-save ang kopya ng group sa `<group>/.ccam-backup/<time>/`. Natatangi ang pangalan ng folder sa bawat run, kaya hindi nao-overwrite ng dalawang run sa parehong segundo ang backup ng isa't isa. Ipi-print ng buod ang path.
- Sa `--yes`, ang kopya ng group ang pinapanatili sa bawat conflict, at sinasabi ng ccam kung paano ka makakapili: patakbuhin ulit ang parehong command nang walang `--yes`.
- Kapag walang magbabago, ipi-print ng ccam ang `Nothing to copy.`; kapag kopya ng group ang pinapanatili sa lahat ng conflict, `Nothing to copy: the group keeps its own copies.`
- Kapag pumalya ang pagkopya sa kalagitnaan, humihinto ang ccam na may `The source folder was not changed. Group files replaced so far are saved in` kasunod ang backup folder. Kapag pinatakbo ulit, kinokopya nito ang mga file na hindi nakopya nang buo.
- Kapag ilang group ang nagshe-share ng MCP, `ccam migrate --mcp --group <a|b>` ang command na iminumungkahi ng `ccam doctor`, `ccam ext` at `ccam mcp list`.
- Kapag wala ang source, nagtatapos ito sa `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Kaugnay

- [Pag-share sa pagitan ng mga account](/features/share)
- [Pagsusuri at pag-aayos](/features/doctor)
- [Maraming Claude Code account sa iisang computer](/guides/multiple-claude-code-accounts)
- [Ipinaliwanag ang CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
