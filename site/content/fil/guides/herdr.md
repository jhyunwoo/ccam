---
title: "Paggamit ng herdr at ng Herdr app sa ccam"
description: "Gamitin ang ccam sa herdr o sa Herdr app: tingnan ang account ng bawat pane, ibalik ang usapan pagkatapos mag-restart, at ipasa ang trabaho sa ibang account."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

Ang [herdr](https://github.com/ogulcancelik/herdr) at ang Herdr app ay parehong naglalagay ng ilang Claude Code session sa iisang screen. Gumagana ang ccam sa dalawa, kaya may sariling account ang bawat session. Tatlong bagay ang makukuha mo:

- Makikita mo kung anong account ang gamit ng bawat session.
- Pagkatapos mag-restart, bumabalik ang session bilang parehong account, sa parehong usapan.
- Puwedeng ipasa ng isang session ang isang task sa iba mong account, sa window na napapanood mo habang nagtatrabaho ito.

Kapag walang ccam, wala sa mga ito ang mangyayari:

- Puro `claude` lang ang bawat session, kaya hindi mo matutukoy kung aling account ang alin.
- Pagkatapos mag-restart, binubuksan ulit ng herdr ang session gamit ang payak na `claude --resume`. Ginagamit niyon ang `~/.claude` at hindi ang folder ng account, kaya hindi makita ang usapan o nabubuksan ito sa maling account.
- Pagkatapos mag-restart, ibinabalik ng Herdr app ang terminal bilang walang lamang shell.
- Ang task na ipinasa sa ibang account ay tumatakbo nang hindi mo nakikita.

## Alin ang gamit mo?

Dalawa itong magkaibang program.

| | herdr | Herdr app |
| --- | --- | --- |
| Ano ito | Terminal multiplexer para sa mga coding agent. Ang command nito ay `herdr`. | Desktop app. Ang engine nito ay herdr-core. Ang mga command nito ay `herdr-app` at `hc`. |
| Tumatakbo ang Claude Code sa | Isang pane | Isang terminal (isang tab) |
| Nasa loob ka nito kapag | `1` ang ipi-print ng `echo $HERDR_ENV` | nagpi-print ng address ang `echo $HC_TERMINAL_ID`, gaya ng `t1w` |

Kapag tumatakbo ang herdr sa loob ng terminal ng Herdr app, herdr ang turing dito ng ccam. Isang beses lang ibinibigay ng page na ito ang mga hakbang na pareho, at minamarkahan ang mga magkaiba.

Dalawang account ang gamit sa mga halimbawa, `c2` at `c3`. Gamitin ang sarili mong mga pangalan ng account. Ipinapakita ng `ccam list` ang mga ito.

## I-set up ito

Gawin ito nang isang beses sa bawat computer kung saan tumatakbo ang herdr o ang Herdr app, ayon sa pagkakasunod sa ibaba. Hindi naaapektuhan ang session na wala sa herdr o sa Herdr app, at walang setting na kailangang i-on.

### Suriin ang mga bersyon

Patakbuhin ang mga ito sa shell:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 o mas bago.** Sapat na ang 0.20.0 para sa herdr. Kailangan ng Herdr app ang 0.21.0. Patakbuhin ang `ccam update` para makuha ang pinakabagong ccam.
- **herdr 0.9.2 o mas bago.** Binabalewala ng mas lumang herdr ang restore command. Dalawang bersyon ang ipinapakita ng `herdr status`: ang sa client, at ang sa tumatakbong server sa ilalim ng `server:`. Ang sa server ang mahalaga. Pagkatapos ng `herdr update`, puwedeng magkaiba ang dalawa hanggang mag-restart ang server.
- **Ang Herdr app.** Nasuri ang gabay na ito gamit ang Herdr app 0.1.21 at ang engine nito, ang herdr-core 0.1.23. Ipinapakita ng `hc --version` ang bersyon ng herdr-core.

Ang linya lang ng ginagamit mo ang kailangan mo.

### Siguraduhing nahahanap ng mga pane ang ccam

Pinapatakbo ng mga hook ng plugin ang `ccam hook herdr`, at pinapatakbo ng restore ang `ccam run …` sa bagong shell sa pane. Kailangan ng dalawa na nasa `PATH` ang `ccam` ng shell na sinisimulan ng herdr o ng Herdr app. Magbukas ng bagong pane o terminal at patakbuhin ito:

```sh
command -v ccam
```

Dapat itong mag-print ng path, gaya ng `/home/you/.local/bin/ccam`. Kung walang ipini-print nito, idagdag sa `PATH` ang folder na kinaroroonan ng ccam, sa startup file ng shell mo, gaya ng `~/.zshrc` o `~/.bashrc`. Inilalagay ng install script ang ccam sa `~/.local/bin`, at ng `go install` sa `~/go/bin`. Pagkatapos, magbukas ng bagong pane: ang pane na bukas na ay nananatili sa dati nitong `PATH`.

Sa Herdr app, dapat ding nasa `PATH` na iyon ang `herdr-core` o `hc` (`command -v hc`). Wala nang ibang kailangan ang herdr, dahil sinasabi nito sa bawat pane kung nasaan ang sarili nitong `herdr`.

### I-install ang mga plugin

Magsimula ng session gamit ang ccam, halimbawa `ccam c2`, at i-install ang mga plugin sa loob ng Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- Ang `ccam-herdr` ang naglalagay ng pangalan ng account sa sidebar ng herdr o sa label ng terminal, at nagpapadala ng restore command. Pinapatakbo nito ang `ccam hook herdr` kapag nagsisimula ang session at kapag natatapos ang turn.
- Ang `ccam` ay para sa pagpasa ng trabaho sa iba mong account sa sarili nilang window ([sa ibaba](#hand-work-to-your-other-accounts)). Sinasabi ng skill nito sa Claude Code kung kailan at paano ito gagawin. Laktawan ito kung pangalan at restore lang ang gusto mo.

Isang beses lang i-install ang mga ito. Lahat ng account na nagshe-share ng mga extension sa pamamagitan ng group, gaya ng group na `default`, ay naglo-load ng mga ito ([Claude Code plugin](/docs/install#claude-code-plugin)). Para makita kung aling mga account ang naglo-load, patakbuhin ang `ccam ext` sa shell:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Ang pangalan ng group gaya ng `default` ay nangangahulugang nilo-load ng account ang plugin mula sa group na iyon, at ang `account` ay mula sa sarili nitong folder. Ang `-` ay nangangahulugang hindi ito nilo-load ng account: simulan ang account na iyon (`ccam c4`) at i-install din doon ang mga plugin. Ang `(off)` ay nangangahulugang naka-install ang plugin pero naka-off. I-on ito sa `/plugin` sa session ng account na iyon.

Ang session na tumatakbo na nang i-install mo ang mga plugin ay maaaring hindi ito i-load hangga't hindi ito nagsisimula ulit.

### Huwag gamitin ang Claude Code integration ng herdr

May sariling integration ang herdr para sa Claude Code (`herdr integration install claude`). Huwag itong gamitin kasama ng ccam. Nagbubukas din ito ulit ng mga pane, kaya parehong susubok ang dalawa. Nauuna ang command ng ccam. Pero ang pane na hindi pa naiuulat ng ccam, halimbawa ang isang naghihintay pa sa pagtatapos ng unang turn, ay babalik sa sariling `claude --resume` ng herdr. Nagbubukas iyon sa ilalim ng `~/.claude`, posibleng bilang maling account.

Ang integration ay isang `SessionStart` hook na nagpapatakbo ng `herdr-agent-state.sh`. Isinusulat ito ng herdr sa Claude Code folder ng shell na pinag-install-an mo. Sa payak na shell, `~/.claude` iyon, na payak na `claude` lang ang bumabasa, kaya walang masamang epekto roon sa mga session ng ccam. Sa shell sa loob ng ccam session, gaya ng sariling Bash tool ng Claude Code, folder iyon ng account na iyon. Kinokopya rin ng `ccam migrate` ang hook kasama ng `~/.claude/settings.json`. Para hanapin ito sa mga account mo:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Naglo-load ng integration ang bawat file na ipi-print nito. Buksan ito at burahin ang entry na `SessionStart` na nagpapatakbo ng `herdr-agent-state.sh`. Kapag shared sa pamamagitan ng group ang file, link ang path papunta sa `~/.local/share/ccam/groups/`, at nalalapat ang pagbabago sa bawat account sa group na iyon. Sakop ng pattern ang mga account na ginawa ng ccam. Ang account na inirehistro mo gamit ang `ccam import` ay nananatili sa folder na dati nitong gamit, na ipinapakita ng `ccam list --json`.

### Simulan ang bawat session gamit ang ccam

Magbukas ng pane o terminal at simulan ang Claude Code gamit ang ccam, gaya ng dati. Sa herdr, gamit ang mga default na key, hinahati ng `ctrl+b` at pagkatapos ay `v` o `-` ang pane, at nagbubukas ng tab ang `ctrl+b` at pagkatapos ay `c`.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

Sinisimulan ng `ccam c2` ang account na `c2`. Sinisimulan ng `ccam "$(ccam pick)"` ang account na may pinakamaraming natitira, kaya kumakalat sa mga account mo ang mga pane na binubuksan nang isa-isa ([Pagpili ng account para sa mga script](/features/pick)).

Ang session lang na sinimulan ng ccam ang may account. Hindi sa ccam ang payak na `claude`, at walang ginagawa ang ccam para dito. Kasama roon ang tab na Claude sa + menu ng Herdr app, na nagsisimula ng payak na `claude`. Sa Herdr app, patakbuhin ang `ccam c2` sa isang terminal, o magbukas ng tab na nagsisimula nito para sa iyo:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Nagbubukas ito ng tab na pinangalanang `c2`, sa kasalukuyang folder, na nagpapatakbo ng `ccam c2`. Kapag pinabuksan mo sa Claude Code ang isa pang Claude Code, ganito rin ang ginagawa ng skill ng ccam plugin, kaya may account ang bagong session.

Sa herdr, huwag simulan ang Claude Code gamit ang `herdr agent start --kind claude`. Tina-type nito ang payak na `claude` sa pane, kaya walang account ang session na iyon, at walang itinatakdang pangalan sa sidebar o restore command ang ccam para rito.

### Tiyaking gumagana ito

Simulan ang `ccam c2` sa isang pane o terminal, magpadala ng isang prompt, at hintayin ang sagot.

- **Sa herdr,** nagiging `claude · c2` mula sa `claude` ang pangalan ng pane sa sidebar.
- **Sa Herdr app,** patakbuhin ang `hc get $HC_TERMINAL_ID` sa terminal na iyon. I-type muna ang `!` para patakbuhin ito mula sa prompt ng Claude Code. Dapat may `"ccam.account":"c2"` sa ilalim ng `labels` ang output. Dapat ding may `"keep":true`, na kailangan ng terminal para bumalik pagkatapos mag-restart ([sa ibaba](#get-the-conversation-back-after-a-restart)).

Para subukan ang restore sa herdr, ihinto ang server nito gamit ang `herdr server stop` at patakbuhin ulit ang `herdr`. Tinatapos nito ang bawat program sa bawat pane ng herdr, kaya gawin ito kapag wala nang ibang tumatakbo roon. Dapat magbukas ang pane bilang `ccam run c2 --resume …` sa parehong usapan. Walang tinatapos ang pag-detach gamit ang `ctrl+b` at pagkatapos ay `q`, kaya hindi na kailangan ng restore. Binubuksan ulit ng herdr ang mga agent pane maliban kung i-off ito ng `~/.config/herdr/config.toml`:

```toml
[session]
resume_agents_on_restore = false
```

Alisin ang linyang iyon kung mayroon ka nito. Nagre-restore ang Herdr app sa susunod na pag-restart ng engine nito o ng computer.

Kung may kulang, tingnan ang [Mga problema at solusyon](#problems-and-fixes).

## Tingnan kung anong account ang gamit ng session

**Sa herdr,** nagiging `claude · c2` mula sa `claude` ang pangalan ng pane sa sidebar sa loob ng ilang segundo. Pareho itong text na inilalagay ng ccam sa title ng terminal. Inaalis ng herdr ang pangalan kapag lumabas ang Claude Code.

**Sa Herdr app,** may label ang terminal, `ccam.account=c2`. Patakbuhin ito sa terminal para makita iyon:

```sh
hc get $HC_TERMINAL_ID
```

Ipinapakita pa rin ng sidebar ng app ang pangalan ng tab o ang title ng Claude Code para sa sarili mong session, dahil walang lugar sa app para maglagay ang program ng pangalan ng account doon. Lumalabas ang account sa mga helper row ng mga agent ([sa ibaba](#hand-work-to-your-other-accounts)). Kung magpatuloy ang session bilang ibang account, halimbawa sa usage limit, nagbabago rin ang label.

## Ibalik ang usapan pagkatapos mag-restart

Pagkatapos matapos ang isang turn, sinasabi ng ccam sa herdr o sa Herdr app kung paano bubuksan ulit ang session. Kapag nag-restart ito, pinapatakbo nito ang command na ito sa folder ng session:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Bubukas ang usapan bilang `c2`, at babalik ka sa kung nasaan ka dati.

- **Sa herdr,** nangyayari ito kapag nag-restart ang herdr. Bubukas ulit ang bawat pane na iniulat ng ccam gamit ang command nito.
- **Sa Herdr app,** nangyayari ito kapag nag-restart ang engine ng app o nag-reboot ang computer, at para lang sa terminal na naka-keep. Ang naka-keep na terminal na hindi iniulat ng ccam ay bubukas ulit bilang walang lamang shell sa folder nito. Hindi ibinabalik ang terminal na hindi naka-keep.

Naka-keep ang mga terminal na binubuksan mo sa window ng app. Maaaring hindi naka-keep ang binuksan sa ibang paraan, halimbawa mula sa mobile app. Ipinapakita ng `hc get $HC_TERMINAL_ID` kung naka-keep ang isang terminal, at ito ang nag-o-on niyon:

```sh
hc keep $HC_TERMINAL_ID
```

### Ang naibabalik ng restore

Bumabalik ang session gaya ng dati:

- **Permission mode at effort.** Ang mode ng session nang matapos ang turn, kasama ang binago mo gamit ang Shift+Tab, at ang effort level nito. Isinusulat din ang `default`, kaya hindi nagbibigay ng ibang mode sa naibalik na session ang setting na `permissions.defaultMode` ng account.
- **Mga start flag na hindi naibabalik ng `--resume`.** Ang mga flag na ibinigay mo nang simulan mo ang session, gaya ng `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` at ang mga flag ng tool at system prompt. Hindi isinasama ang prompt, ang `--worktree` at ang mga flag na pumipili ng usapan. Hindi kailangan ng flag sa command para sa mga shared na MCP server, dahil muli silang idinaragdag ng `ccam run`.
- **`--no-auto-switch`.** Ang session na sinimulan mo nang may ganito ay nananatili [sa account nito](/features/auto-switch#keep-one-session-on-its-account) kahit pagkatapos ng restore.
- **Bypass mode, kung makakapasok lang doon ang session.** Babalik ito kung nagsimula ang session sa `bypassPermissions` mode (`--dangerously-skip-permissions` o `--permission-mode bypassPermissions`) o may `--allow-dangerously-skip-permissions`. Ang session na nagsimula nang wala ang mga ito ay ibinabalik nang walang bypass, anuman ang sabi ng conversation file. Binabasa ito ng ccam mula sa mga start flag ng mismong process ng Claude Code, hindi mula sa input ng hook, sa mga environment variable nito o sa conversation file, na puwedeng pekein o i-edit ng command na tumatakbo sa session.
- **Mas kaunti ang naibabalik sa Windows.** Hindi mababasa ng ccam doon ang mga start flag ng ibang process, kaya dala ng command ang permission mode at effort pero walang start flag at hindi kailanman bypass. Label lang ang nakukuha ng Herdr app sa Windows, at walang restore.

Binubuo ng ccam ang command sa paraang ginagamit nito para sa paglipat sa ibang account (`relay`, `auto_switch`), kaya pareho ang pagtrato ng restore at ng paglipat sa mga flag. Kapag lumampas ang isang flag sa mga limitasyon para sa restore command (isang `'` sa system prompt sa herdr, o mahigit 64 na argument sa alinman), mode, effort at `--no-auto-switch` lang ang itinatabi ng command.

## Ipasa ang trabaho sa iba mong account

Mula sa Claude Code session sa herdr o sa Herdr app, pinapatakbo ng `ccam agent --pane "<task>"` ang task bilang interactive na Claude Code sa sarili nitong window, bilang isa sa mga account mo. Puwedeng ang sariling account ng session ang mapili. Napapanood mo itong magtrabaho, ikaw ang sumasagot sa mga permission prompt nito, at bumabalik sa session mo ang sagot nito.

Bihira mong i-type mismo ang command na ito. Kapag naka-install ang `ccam` plugin, sabihin lang sa Claude Code sa simpleng salita, halimbawa "i-review ang pagbabagong ito sa isa sa iba kong account, at hayaan akong manood". Ginagawa ng skill ng plugin na simulan ng Claude Code ang agent gamit ang `--pane`, sa herdr at sa Herdr app. Ginagawa rin ito ng `/ccam:agent-driven-development` para sa bawat task ng isang plan. Hindi kailangan ang `ccam-herdr` plugin para dito.

**Sa herdr,** nagbubukas ang agent sa bagong pane sa tabi ng pane mo, nang hindi kinukuha ang focus. Pinapangalanan ito ng sidebar na `claude · c3 · agent`. Nagpapakita ang herdr ng notification kapag naghihintay ito sa iyo. Nananatiling bukas ang pane kapag tapos na ang agent, at puwede itong gamitin ulit ng follow-up.

**Sa Herdr app,** nagbubukas ang agent sa helper terminal sa ilalim ng session mo. Ipinapakita ito ng sidebar bilang row na ipinangalan sa account, `c3`. Kung may bukas nang terminal na may ganoong pangalan, `c3-2` ang row.

- I-click ang row para makita kung ano ang ginagawa ng agent at masagot ang mga permission prompt nito.
- Kapag naghihintay ito sa iyo, minamarkahan ng app ang tab at space nito bilang kailangan ka.
- Kapag nakasagot na ito, tinatapos ito ng ccam at inaalis ang terminal, kaya nawawala ang row. Nakukuha ng session mo ang sagot.
- Sa usage limit, nagpapatuloy ang agent bilang ibang account sa bagong terminal, at inaalis ng ccam ang luma.
- Kapag nabigo ang run o pinahinto mo ito, nananatili ang terminal para mabasa mo ito gamit ang `hc read <terminal>`.
- Ang follow-up na may `--resume` ay nagbubukas ng bagong terminal.

Nakikita ng session mo ang mga linyang ito sa Herdr app:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Lumalabas ang ikalawang linya kapag huminto ang agent para sa permission prompt. Sa herdr, pane ang pinapangalanan ng dalawang linyang ito sa halip na terminal: `ccam: agent runs as c3 in herdr pane w1:p4; session …` at `ccam: the agent in pane w1:p4 is waiting for you`.

Kapag pinasimulan mo sa Claude Code ang isa pang Claude Code, sinisimulan nito iyon sa pamamagitan ng ccam at hindi gamit ang `hc run … claude`, kaya may account ang agent at nasusunod ang mga limit ng ccam. Sa Herdr app, mga terminal lang na binuksan nito ang hinahawakan ng ccam. Hindi nito kailanman pinahihinto o nire-restart ang engine ng app. Inilalarawan ng [Sa herdr](/features/agent#in-herdr) nang buo kung paano gumagana ang `--pane`.

## Mga limitasyon

- **Bago matapos ang unang turn.** Isinusulat ng Claude Code ang conversation file pagkatapos ng unang prompt mo, at hindi maitutuloy ang usapang wala pa. Hindi ibinabalik ang session kapag nag-restart bago iyon. Nandoon na ang label ng account o ang pangalan sa sidebar.
- **Pagkatapos agad ng `/clear`.** Wala pang conversation file ang bagong session, kaya nananatili ang naunang restore command hanggang matapos ang susunod na turn. Ang restart sa pagitan ay nagbubukas ng usapan bago ang `/clear`.
- **Mga session na `claude -w`.** Iniimbak ng Claude Code ang usapan sa ilalim ng worktree, at pinapatakbo ang restore command sa folder ng session, kaya baka hindi ito makita ng `--resume`. Hindi dinadala ang flag na `--worktree`.
- **Pane na dating nilabasan ng Claude Code (herdr).** Posibleng hindi tanggapin ng herdr ang pangalan sa sidebar na ipinapadala kapag nagsimula ang bagong session sa ganoong pane. Lalabas ang pangalan pagkatapos matapos ang unang turn.
- **Session na binuksan gamit ang `--resume` o `--continue` (herdr).** Ipinapadala ng ccam ang command sa simula, pero baka hindi pa napapansin ng herdr ang Claude Code at tanggihan ito. Ipinapadala ulit ito sa pagtatapos ng unang turn. Hindi ibinabalik ang pane kapag nag-restart bago iyon.
- **Mas lumang herdr.** Bago ang 0.9.2, binabalewala ng herdr ang restore command.
- **Terminal na ginawa bago nagbigay ng token ang Herdr app sa mga terminal.** Nakakakuha ng label ang ganoong terminal, pero hindi makapirma ang ccam ng restore record para rito. Magbukas ng bagong terminal.
- **Ibang nagpapadala ng restore record (Herdr app).** Kapag nagsimulang magpadala ng sarili nitong restore record ang Claude Code o ibang program para sa parehong session, ang pinakabago ang mananaig. Nagpapadala ang ccam ng isa pagkatapos ng bawat turn, kaya karaniwan ang sa ccam ang nananatili.

Batay ang mga ito sa dokumentasyon at source ng herdr 0.9.5 at herdr-core 0.1.23. Posibleng baguhin ng alinman sa dalawa kung paano ito tumatanggap ng mga report.

## Mga problema at solusyon

### May hook error sa bawat simula ng session at pagtatapos ng turn

Mas bago ang plugin kaysa sa ccam mo, na hindi pa nakakaalam ng `ccam hook herdr` (ipinapakita ng `ccam hook --help` ang mga hook na mayroon ang ccam mo). Patakbuhin ang `ccam update`.

### `claude` pa rin ang nasa sidebar (herdr)

Tiyaking `1` ang ipi-print ng `echo $HERDR_ENV` sa pane, na sinimulan mo ang session gamit ang `ccam <name>` (hindi sa ccam ang payak na `claude`), at na naglo-load ng plugin ang account: nakalista ito sa `ccam ext`. Sa pane na dating nilabasan ng Claude Code, lumalabas ang pangalan kapag natapos ang unang turn ([Mga limitasyon](#limits)).

### Walang label na `ccam.account` ang terminal (Herdr app)

Tiyaking nagpi-print ng address ang `echo $HC_TERMINAL_ID`, na sinimulan mo ang session gamit ang `ccam <name>` at hindi mula sa tab na Claude sa + menu, at na naglo-load ng plugin ang account (`ccam ext`). Kailangan ng label na nasa `PATH` na nakikita ng Claude Code ang `herdr-core` o `hc`. Ang shell na pinasok mo gamit ang ssh mula sa terminal ng app ay may `HC_TERMINAL_ID` pero baka wala ang mga ito, at wala nang ginagawa ang ccam.

### Pagkatapos ng restart, maling account ang nagbukas sa pane, o hindi ito nabuksan (herdr)

Wala pang natapos na turn ang usapan, o mas luma sa 0.9.2 ang herdr, o nasa config ng herdr ang `resume_agents_on_restore = false` ([sa itaas](#check-that-it-works)), o binuksan ng sariling Claude Code integration ng herdr ang pane na hindi pa naiuulat ng ccam ([sa itaas](#leave-out-herdr-s-claude-code-integration)). Para ituloy nang mano-mano, patakbuhin ang `ccam c2 --resume` sa folder ng pane.

### Pagkatapos ng restart, walang lamang shell ang terminal, o wala na ito (Herdr app)

Ang walang lamang shell ay nangangahulugang wala pang natapos na turn ang usapan, o ginawa ang terminal bago nagbigay ng token ang app sa mga terminal, o hindi ccam ang nagsimula ng session. Ang terminal na wala na ay hindi naka-keep: patakbuhin ang `hc keep $HC_TERMINAL_ID` sa susunod ([sa itaas](#get-the-conversation-back-after-a-restart)). Para ituloy nang mano-mano, patakbuhin ang `ccam c2 --resume` sa folder.

### May kulang na flag sa naibalik na session

Dala ng command ang mga flag na ginamit sa pagsisimula ng process ng Claude Code. Hindi kabilang doon ang flag na itinakda mo pagkatapos, halimbawa gamit ang `/add-dir`. Ang command na lumalabag sa mga limitasyon para sa restore command (tingnan ang [Ang naibabalik ng restore](#what-a-restore-brings-back)) ay mode at effort lang ang itinatabi.

### `--pane needs herdr or the Herdr app`

Lumalabas na may code na 2 ang `ccam agent --pane` kasama ang mensaheng ito kapag hindi ito tumatakbo mula sa Claude Code session sa loob ng herdr o ng Herdr app. Simulan ang session sa isang pane o terminal. Sa Herdr app, dapat ding nasa `PATH` ang `herdr-core` o `hc`.

### May helper terminal na nanatiling bukas (Herdr app)

Pinananatili ng ccam ang terminal ng agent na nabigo o pinahinto mo, para makita mo kung bakit. Basahin ito gamit ang `hc read t5k`, at alisin gamit ang `hc rm t5k` kapag tapos ka na. Ang ccam mismo ang nag-aalis ng terminal pagkatapos ng sagot, o kapag nagpatuloy ang agent bilang ibang account sa usage limit.

### Hindi masimulan ng ccam ang agent sa isang terminal (Herdr app)

Isa sa tatlong bagay ang sinasabi ng ccam:

- `herdr-core could not start the agent in a Herdr terminal (…)` o `the Herdr terminal did not start ccam`. Walang tumakbo sa terminal. Inaalis ng ccam ang terminal na binuksan nito at pinapatakbo na lang ang task sa background, gaya ng ginagawa ng `ccam agent` kapag walang `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. Nagsimula ang ccam sa terminal pero nabigo bago tumakbo ang Claude Code, halimbawa dahil hindi nahanap ang `claude`. Lumalabas ang ccam na may `1` at iniiwan ang terminal, na nagpapakita ng error.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. Lumalabas ang ccam na may `1` at iniiwan ang terminal para mabasa mo.

## Ang ginagawa ng ccam

Tumatakbo ang `ccam hook herdr` sa simula ng session at sa pagtatapos ng bawat turn. Humihinto ito para sa session na walang nakaupo (`claude -p`, mga background session), para sa mga worker ng `ccam agent`, para sa turn ng isang subagent, at para sa session na hindi sinimulan ng ccam.

- **Sa herdr,** pinapatakbo nito ang `herdr pane report-metadata … --display-agent "claude · c2"` para sa pangalan, at, kapag umiiral ang conversation file at kabilang ito sa account, ang `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` para sa restore command.
- **Sa Herdr app,** pinapatakbo nito ang `hc label <terminal> ccam.account=c2`, at nagsusulat ng restore record para sa parehong command sa terminal ng Claude Code. Pinipirmahan ang record gamit ang sariling token ng terminal, kaya tinatanggap ito ng app mula lang sa program sa terminal na iyon.

Binibigyan ng 2 segundo ang bawat tawag sa `herdr` o `hc`, binabalewala ang anumang pagkabigo, at hindi nagpi-print ng anuman ang hook, kaya hindi lumalabas bilang hook error ang nawawala o mabagal na program. Ang pangalan, ang label at ang restore command lang ang itinatakda nito. Ang state na ipinapakita ng app para sa Claude Code (working, idle, blocked) ay sa app pa rin galing: hindi ito kailanman iniuulat ng ccam. Kapag lumabas ang Claude Code, kinakalimutan ng dalawa ang restore command. Hindi nakakasama ang pagpapadala nito ulit sa bawat turn, at ganito nabibigyan ng isa pang pagkakataon ang report na tinanggihan.

## Kaugnay

- [Pag-switch ng account](/features/launch)
- [Mga subagent sa ibang account: sa herdr](/features/agent#in-herdr)
- [Pagpili ng account para sa mga script](/features/pick)
- [Pagpapatuloy sa limit](/features/next)
- [I-install ang ccam](/docs/install)
