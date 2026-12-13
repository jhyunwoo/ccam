---
title: "Paggamit ng herdr sa ccam"
description: "Alamin ang account ng bawat herdr pane, at buksan ulit ang usapan nito bilang parehong account pagkatapos mag-restart ng herdr, gamit ang ccam-herdr plugin."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "cc8eb04e59d7"
---

Ang [herdr](https://github.com/ogulcancelik/herdr) ay terminal multiplexer para sa mga coding agent. Kapag nagpapatakbo ka ng Claude Code sa ilang herdr pane, bawat isa ay iba-ibang account ng ccam, dalawang bagay ang nagiging problema kung walang tulong. Nakikita sa sidebar na `claude` ang bawat pane, kaya hindi mo masasabi kung anong account ang gamit ng isang pane. At kapag nag-restart ang herdr na naka-install ang Claude Code integration nito, binubuksan nito ang bawat pane gamit ang payak na `claude --resume <id>`, na gumagamit ng `~/.claude` sa halip na ng folder ng account, kaya hindi makita ang usapan o nabubuksan ito sa maling account.

Inaayos ng `ccam-herdr` plugin ang dalawa. Sinasabi nito sa herdr kung anong account ang gamit ng bawat pane (`claude · work` ang makikita sa sidebar) at ang command na bubuksan ulit ang usapan bilang account na iyon.

## I-set up ito

Kailangan mo ng herdr 0.9.2 o mas bago, na tumatanggap ng restore command mula sa isang program, at ng release ng ccam na may `ccam hook herdr` (mas bago sa 0.19.0). Patakbuhin ang `ccam update` para makuha ang pinakabagong ccam, saka i-install ang plugin sa loob ng Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Nagdaragdag ang plugin ng mga hook para sa `SessionStart` at `Stop` na nagpapatakbo ng `ccam hook herdr`, kaya dapat nasa `PATH` na nakikita ng Claude Code ang `ccam`. Isang beses lang itong i-install: lahat ng account na nagshe-share ng mga extension sa pamamagitan ng group, gaya ng group na `default`, ay naglo-load nito, at ipinapakita ng `ccam ext` kung aling mga account ([Claude Code plugin](/docs/install#claude-code-plugin)). Wala nang ibang nagbabago: walang setting para i-on ito, at hindi naaapektuhan ang session na wala sa herdr pane.

## Simulan ang mga session sa mga pane

Patakbuhin ang ccam sa herdr pane gaya ng dati:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

Sinisimulan ng `ccam work` ang account na `work`. Sinisimulan ng `ccam "$(ccam pick)"` ang account na may pinakamaraming natitira, kaya kumakalat sa mga account mo ang mga pane na binubuksan nang isa-isa ([Pagpili ng account para sa mga script](/features/pick)). Sa loob ng ilang segundo, nagiging `claude · work` mula sa `claude` ang pangalan ng pane sa sidebar ng herdr, ang parehong text na inilalagay ng ccam sa title ng terminal. Inaalis ng herdr ang pangalan kapag lumabas ang Claude Code.

## Ang naibabalik ng restore

Pagkatapos matapos ang isang turn, alam na ng herdr kung paano bubuksan ulit ang pane. Kapag nag-restart ka ng herdr, pinapatakbo nito ang command na ito sa folder ng pane, ang folder na pinagmumulan ng usapan:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Bubukas ang usapan bilang `work`, at babalik ang session gaya ng dati:

- **Permission mode at effort.** Ang mode ng session nang matapos ang turn, kasama ang binago mo gamit ang Shift+Tab, at ang effort level nito. Isinusulat din ang `default`, kaya hindi nagbibigay ng ibang mode sa naibalik na session ang setting na `permissions.defaultMode` ng account.
- **Mga start flag na hindi naibabalik ng `--resume`.** Ang mga flag na ibinigay mo nang simulan mo ang session, gaya ng `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` at ang mga flag ng tool at system prompt. Hindi isinasama ang prompt, ang `--worktree` at ang mga flag na pumipili ng usapan. Hindi kailangan ng flag sa command para sa mga shared na MCP server, dahil muli silang idinaragdag ng `ccam run`.
- **Bypass mode, kung makakapasok lang doon ang session.** Babalik ito kung nagsimula ang session sa `bypassPermissions` mode (`--dangerously-skip-permissions` o `--permission-mode bypassPermissions`) o may `--allow-dangerously-skip-permissions`. Ang session na nagsimula nang wala ang mga ito ay ibinabalik nang walang bypass, anuman ang sabi ng conversation file. Binabasa ito ng ccam mula sa mga start flag ng mismong process ng Claude Code, hindi mula sa input ng hook, sa mga environment variable nito o sa conversation file, na puwedeng pekein o i-edit ng command na tumatakbo sa session.
- **Mas kaunti ang naibabalik sa Windows.** Hindi mababasa ng ccam doon ang mga start flag ng ibang process, kaya dala ng command ang permission mode at effort pero walang start flag at hindi kailanman bypass.

Binubuo ng ccam ang command sa paraang ginagamit nito para sa paglipat sa ibang account (`relay`, `auto_switch`), kaya pareho ang pagtrato ng restore at ng paglipat sa mga flag. Kapag lumampas ang isang flag sa mga limitasyon ng herdr para sa restore command (isang `'` sa system prompt, o mahigit 64 na argument), mode at effort lang ang itinatabi ng command.

## Mga limitasyon

- **Bago matapos ang unang turn.** Isinusulat ng Claude Code ang conversation file pagkatapos ng unang prompt mo, at hindi maitutuloy ang usapang wala pa. Hindi ibinabalik ang pane kapag nag-restart ang herdr bago iyon. Nasa sidebar na ang pangalan.
- **Pagkatapos agad ng `/clear`.** Wala pang conversation file ang bagong session, kaya itinatago ng herdr ang command ng usapan bago ang `/clear` hanggang matapos ang susunod na turn. Ang restart sa pagitan ay nagbubukas ng lumang usapan.
- **Pane na dating nilabasan ng Claude Code.** Posibleng hindi tanggapin ng herdr ang pangalan sa sidebar na ipinapadala kapag nagsimula ang bagong session sa ganoong pane. Lalabas ang pangalan pagkatapos matapos ang unang turn.
- **Session na binuksan gamit ang `--resume` o `--continue`.** Ipinapadala ng ccam ang command sa simula, pero baka hindi pa napapansin ng herdr ang Claude Code at tanggihan ito. Ipinapadala ulit ito sa pagtatapos ng unang turn. Hindi ibinabalik ang pane kapag nag-restart bago iyon.
- **Mga session na `claude -w`.** Sa ilalim ng worktree iniimbak ng Claude Code ang usapan, at pinapatakbo ng herdr ang restore command sa folder ng pane, kaya baka hindi ito makita ng `--resume`. Hindi dinadala ang flag na `--worktree`.
- **Mas lumang herdr.** Bago ang 0.9.2, binabalewala ng herdr ang restore command.

Batay ang mga ito sa dokumentasyon at source ng herdr 0.9.5. Posibleng baguhin ng herdr kung paano ito tumatanggap ng mga report.

## Ang herdr integration para sa Claude Code

Hindi mo kailangan ang `herdr integration install claude` kasama ng ccam, at mas mabuting huwag na itong i-install. Parehong magbubukas ulit ng pane ang dalawa, at nauuna ang command ng ccam. Pero ang pane na hindi pa naiuulat ng ccam, gaya ng isang naghihintay pa sa pagtatapos ng unang turn, ay babalik sa sariling `claude --resume` ng herdr, na nagbubukas sa ilalim ng `~/.claude`, posibleng bilang maling account.

Tina-type ng `herdr agent start --kind claude` ang `claude` sa shell ng pane, kaya hindi ito dumadaan sa ccam: walang account, walang pangalan sa sidebar at walang restore command mula sa ccam ang pane na iyon. Magbukas na lang ng pane at patakbuhin ang `ccam <name>` sa shell nito. Para ipasa ang task sa ibang account sa isang pane, gamitin ang `ccam agent --pane` ([sa ibaba](#agents-on-other-accounts-in-a-pane)).

## Mga agent sa ibang account sa isang pane

Mula sa Claude Code session sa herdr pane, pinapatakbo ng `ccam agent --pane "<task>"` ang task bilang interactive na Claude Code sa bagong pane sa tabi ng pane mo, bilang isa sa mga account mo, kasama ang sariling account ng session. Pinapangalanan ng sidebar ang pane na `claude · <account> · agent`, sa pane mo sinasagot ang mga permission prompt ng agent, at nagpapakita ang herdr ng notification kapag naghihintay ito sa iyo. Ang kailangan lang ay herdr at ccam, hindi ang `ccam-herdr` plugin. Walang restore command na ibinibigay ang ccam sa herdr para sa mga pane na ito: pagkatapos mag-restart ng herdr, itinutuloy ng `ccam agent --pane --resume <id>` ang usapan. Inilalarawan ng [Sa herdr](/features/agent#in-herdr) kung paano ito gumagana.

## Ang ginagawa ng ccam

Tumatakbo ang `ccam hook herdr` sa simula ng session at sa pagtatapos ng bawat turn:

1. Sinusuri nito kung tumatakbo ito sa herdr pane (nakatakda ang `HERDR_ENV=1`, `HERDR_PANE_ID` at `HERDR_BIN_PATH`). Sa labas ng herdr, humihinto ito bago magbasa ng anuman.
2. Humihinto ito para sa session na walang nakaupo (`claude -p`, mga background session), para sa mga worker ng `ccam agent` (ang `ccam agent --pane` mismo ang nagtatakda ng pangalan ng pane nito sa sidebar), para sa turn ng isang subagent, at para sa session na hindi sinimulan ng ccam.
3. Iniuulat nito sa herdr ang pangalan ng pane: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Kung umiiral ang conversation file at kabilang ito sa account, binubuo nito ang restore command mula sa mode ng session, sa effort nito at sa mga start flag ng process ng Claude Code, at iniuulat ito: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Sa pamamagitan lang ng program na `herdr` ito nakikipag-usap sa herdr, 2 segundo ang ibinibigay nito sa bawat tawag, binabalewala nito ang anumang pagkabigo, at hindi ito nagpi-print ng anuman, kaya hindi lumalabas bilang hook error ang nawawala o mabagal na herdr. Ang pangalan at ang restore command lang ang itinatakda nito. Sa herdr pa rin galing, mula sa screen, ang ipinapakita nitong state ng agent (working, idle, blocked). Kapag nakita ng herdr na lumabas ang Claude Code, inaalis nito ang dalawa. Tinatanggap ng herdr ang parehong report nang walang binabago, kaya hindi nakakasama ang pag-ulit nito sa bawat turn, at ganito nabibigyan ng isa pang pagkakataon ang report na tinanggihan.

## Mga problema at solusyon

### May hook error sa bawat simula ng session at pagtatapos ng turn

Mas bago ang plugin kaysa sa ccam mo, na hindi pa nakakaalam ng `ccam hook herdr` (ipinapakita ng `ccam hook --help` ang mga hook na mayroon ang ccam mo). Patakbuhin ang `ccam update`.

### `claude` pa rin ang nasa sidebar

Tiyaking `1` ang ipi-print ng `echo $HERDR_ENV` sa pane, na sinimulan mo ang session gamit ang `ccam <name>` (hindi sa ccam ang payak na `claude`), at na naglo-load ng plugin ang account: nakalista ito sa `ccam ext`. Sa pane na dating nilabasan ng Claude Code, lumalabas ang pangalan kapag natapos ang unang turn ([Mga limitasyon](#limits)).

### Pagkatapos ng restart, maling account ang nagbukas sa pane, o hindi ito nabuksan

Wala pang natapos na turn ang usapan, o mas luma sa 0.9.2 ang herdr, o binuksan ng sariling Claude Code integration ng herdr ang pane na hindi pa naiuulat ng ccam ([sa itaas](#the-herdr-integration-for-claude-code)). Para ituloy nang mano-mano, patakbuhin ang `ccam work --resume` sa folder ng pane.

### May kulang na flag sa naibalik na session

Dala ng command ang mga flag na ginamit sa pagsisimula ng process ng Claude Code. Hindi kabilang doon ang flag na itinakda mo pagkatapos, halimbawa gamit ang `/add-dir`. Ang command na lumalabag sa mga patakaran ng herdr (tingnan ang [Ang naibabalik ng restore](#what-a-restore-brings-back)) ay mode at effort lang ang itinatabi.

## Kaugnay

- [Pag-switch ng account](/features/launch)
- [Mga subagent sa ibang account: sa herdr](/features/agent#in-herdr)
- [Pagpili ng account para sa mga script](/features/pick)
- [Pagpapatuloy sa limit](/features/next)
- [I-install ang ccam](/docs/install)
