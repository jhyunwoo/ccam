---
title: "Paggamit ng herdr at ng Herdr app sa ccam"
description: "Gamitin ang ccam sa herdr o sa Herdr app: tingnan ang account ng bawat pane, ibalik ang usapan pagkatapos mag-restart, at ipasa ang trabaho sa ibang account."
updated: 2026-12-14
order: 0
translation: machine
sourceHash: "1cadc7d6865d"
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

Kailangan mo ng ccam na mas bago sa 0.20.0, at ng herdr 0.9.2 o mas bago o ng Herdr app (nasuri gamit ang Herdr app 0.1.21). Patakbuhin ang `ccam update` para makuha ang pinakabagong ccam. Pagkatapos, i-install ang plugin sa loob ng Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Pinapatakbo ng plugin ang `ccam hook herdr` kapag nagsisimula ang session at kapag natatapos ang turn. Para magawa iyon, dapat nasa `PATH` na nakikita ng Claude Code ang `ccam`.

Isang beses lang i-install ang plugin. Lahat ng account na nagshe-share ng mga extension sa pamamagitan ng group, gaya ng group na `default`, ay naglo-load nito. Ipinapakita ng `ccam ext` kung aling mga account ang gumagawa nito ([Claude Code plugin](/docs/install#claude-code-plugin)).

Walang setting na kailangang i-on. Hindi naaapektuhan ang session na wala sa herdr o sa Herdr app.

Para makapagpasa ng trabaho sa ibang account, i-install din ang `ccam` plugin. Sinasabi ng skill nito sa Claude Code kung kailan at paano ito gagawin:

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

### Simulan ang bawat session gamit ang ccam

Magbukas ng pane o terminal at simulan ang Claude Code gamit ang ccam, gaya ng dati:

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

Sa herdr, huwag gamitin ang dalawang ito:

- **Ang sariling Claude Code integration ng herdr** (`herdr integration install claude`). Nagbubukas din ito ulit ng mga pane, kaya parehong susubok ang dalawa. Nauuna ang command ng ccam. Pero ang pane na hindi pa naiuulat ng ccam, halimbawa ang isang naghihintay pa sa pagtatapos ng unang turn, ay babalik sa sariling `claude --resume` ng herdr. Nagbubukas iyon sa ilalim ng `~/.claude`, posibleng bilang maling account.
- **`herdr agent start --kind claude`.** Tina-type nito ang payak na `claude` sa pane, kaya walang account ang session na iyon, at walang itinatakdang pangalan sa sidebar o restore command ang ccam para rito.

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
- **Bypass mode, kung makakapasok lang doon ang session.** Babalik ito kung nagsimula ang session sa `bypassPermissions` mode (`--dangerously-skip-permissions` o `--permission-mode bypassPermissions`) o may `--allow-dangerously-skip-permissions`. Ang session na nagsimula nang wala ang mga ito ay ibinabalik nang walang bypass, anuman ang sabi ng conversation file. Binabasa ito ng ccam mula sa mga start flag ng mismong process ng Claude Code, hindi mula sa input ng hook, sa mga environment variable nito o sa conversation file, na puwedeng pekein o i-edit ng command na tumatakbo sa session.
- **Mas kaunti ang naibabalik sa Windows.** Hindi mababasa ng ccam doon ang mga start flag ng ibang process, kaya dala ng command ang permission mode at effort pero walang start flag at hindi kailanman bypass. Label lang ang nakukuha ng Herdr app sa Windows, at walang restore.

Binubuo ng ccam ang command sa paraang ginagamit nito para sa paglipat sa ibang account (`relay`, `auto_switch`), kaya pareho ang pagtrato ng restore at ng paglipat sa mga flag. Kapag lumampas ang isang flag sa mga limitasyon para sa restore command (isang `'` sa system prompt sa herdr, o mahigit 64 na argument sa alinman), mode at effort lang ang itinatabi ng command.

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

Wala pang natapos na turn ang usapan, o mas luma sa 0.9.2 ang herdr, o binuksan ng sariling Claude Code integration ng herdr ang pane na hindi pa naiuulat ng ccam ([sa itaas](#start-each-session-with-ccam)). Para ituloy nang mano-mano, patakbuhin ang `ccam c2 --resume` sa folder ng pane.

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
