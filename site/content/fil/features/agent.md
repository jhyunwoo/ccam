---
title: "Mga subagent sa ibang account"
description: "Pinapatakbo ng ccam agent sa ibang account mo ang bahagi ng Claude Code task at ibinabalik ang sagot ni Claude, kaya ilang account ang gamit ng mahabang task."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Tumatakbo ang sariling mga subagent ng Claude Code bilang account ng session na nagsimula sa kanila, kaya usage ng account na iyon ang nauubos nila. Pinapatakbo naman ng `ccam agent "<task>"` ang isang task gamit ang `claude -p` sa parehong folder, bilang ibang account mo, at ipi-print nito ang huling sagot ni Claude. Kapag tinawag mula sa isang Claude Code session, para itong subagent na gumagamit ng usage ng ibang account, kaya puwedeng magtuloy-tuloy ang isang mahabang task kahit naubusan na sana ng usage ang sariling account ng session. Sa loob ng [herdr o ng Herdr app](/guides/herdr), puwede itong patakbuhin sa halip sa sarili nitong pane o terminal, kung saan mo ito mapapanood at masasagot ang mga permission prompt nito ([Sa herdr](#in-herdr)).

## Paggamit

Pinapatakbo ito ng Claude Code gamit ang Bash tool nito. Kapag naka-install ang [ccam plugin](/docs/install#claude-code-plugin), hilingin mo lang ito sa simpleng salita, halimbawa "gamitin ang iba kong account para sa mga bahagi ng task na ito", o isulat iyon sa CLAUDE.md mo. Sinasabi ng skill ng plugin sa Claude Code na simulan sa background ang bawat agent, gawing kumpleto sa sarili ang bawat task, at bigyan ng sariling bahagi o git worktree ang mga agent na nag-e-edit ng file.

### Pagbibigay ng task sa agent

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

Pinapatakbo ng `ccam agent "<task>"` ang task gamit ang `claude -p` sa folder na ito bilang ibang account, at naghihintay ito hanggang matapos ang task. Pinagsasama sa iisang task ang mga salitang kasunod ng mga option; kapag wala, binabasa ng ccam ang task mula sa standard input, gaya sa ikalawang linya. Napupunta sa standard output ang huling sagot ni Claude, at sa standard error naman ang mga linyang nagsisimula sa `ccam:`, na nagsasabi kung aling account at session ang ginamit:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Kapag may `--json`, `{account, session_id, result, is_error, accounts}` na lang ang ipi-print nito; inililista ng `accounts` ang bawat account na pinagpatakbuhan ng task.

Mga exit code: ang sariling exit code ng claude (`0` kapag natapos ang agent), `75` (`EX_TEMPFAIL`) kapag walang account na may natitira maliban sa tumawag (sa `--pane`, kapag walang kahit isang account na may natitira), at `1` para sa ibang error, gaya ng agent na sumusubok magsimula ng isa pang agent.

**Mga seat ng Team at Enterprise.** Kusang pumipili ng account ang `ccam agent`. Sa loob ng iisang Claude Team o Enterprise na organisasyon, pinapatakbo nito ang task sa ibang seat, na maaaring lumabag sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.

### Pagpili ng model

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

Itinatakda ng `--model` ang model na gagamitin ng agent, at isinasaalang-alang din sa pagpili ng account ang lingguhang window ng model na iyon. Kapag wala ito, ang default na model ng account ang ginagamit ng agent. Ilagay ang task pagkatapos ng `--` kapag nagsisimula ito sa `-`, para hindi ito basahin ng ccam bilang option.

### Pag-follow up

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

Itinutuloy ng `--resume <id>` ang usapan ng naunang agent gamit ang isang follow-up na task. Ang id ang session na binabanggit sa una at huling linyang `ccam:` ng agent. Pinapatakbo ng ccam ang follow-up sa folder na pinagtakbuhan ng agent, bilang account na nagpatakbo nito kung may natitira pa iyon, kung wala ay bilang ibang account ([Paano ito gumagana](#how-it-works), hakbang 5).

### Pagpili kung aling account ang magpapatakbo

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

Pumipili ng account ang `ccam agent` gaya ng [`ccam pick`](/features/pick), at pareho rin ang mga option na tinatanggap nito:

- `--max-usage <1-100>`: nauuna ang mga account na mas mababa sa usage na ito. Kapag wala ito, ang `auto_max_usage` ang nalalapat, at kung wala rin iyon, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: ang [patakaran ng pagpili](/docs/account-selection#choosing-by-usage). Kapag wala ito, ang `auto_strategy` ang nalalapat, at kung wala rin iyon, ang `headroom`.
- `--cross-org`: patakbuhin din bilang mga account ng ibang organisasyon. Kapag wala ito, ang `cross_org` ang nagpapasya, at naka-off iyon maliban kung itakda mo.
- `--wait[=<duration>]`: kapag walang account na may natitira, hintayin ang unang mag-reset sa halip na lumabas na may code 75, nang hanggang 5 oras o kung gaano katagal ang ibigay mo pagkatapos ng `=`, gaya sa ikalawang linya.

### Pag-preview ng pipiliin

```sh
ccam --dry-run agent "…"
```

Ipi-print ng `--dry-run` ang account na pipiliin sana ng ccam at ang command na patatakbuhin sana nito, nang hindi ito pinapatakbo.

### Pagpapatakbo ng buong plan sa ibang account

Pinapatakbo ng skill ng ccam plugin na `/ccam:agent-driven-development` ang isang implementation plan gaya ng subagent-driven development ng superpowers, na may implementer para sa bawat task, review pagkatapos ng bawat task at malawak na review sa dulo, pero sinisimulan nito ang bawat isa gamit ang `ccam agent`, kaya sa iba mong account napupunta ang usage ng plan sa halip na sa sariling account ng session. Para ayusin ang mga natuklasan ng review, itinutuloy nito ang parehong agent gamit ang `--resume`, kaya napananatili ng agent ang usapan nito. Kapag walang account na may natitira (exit code 75), ang sariling subagent ng session ang gagamitin nito para sa trabahong iyon. I-install ang plugin ayon sa [Claude Code plugin](/docs/install#claude-code-plugin), o [i-update ito](/docs/skills#3-update-or-remove) kung mayroon ka na nito.

### Pagbabantay sa mga agent

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

Ipinapakita ng `ccam agent --list` ang mga agent sa nakaraang 24 oras, pati ang anumang tumatakbo pa kahit gaano na katagal mula nang simulan, pinakabago muna: ang account, ang state, kung kailan nagsimula at ang task nito, na siyang unang linya ng task na ibinigay mo, pinutol sa 80 character.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Ito ang mga state:

- `starting`: binubuksan pa ng agent na sinimulan gamit ang `--pane` ang Claude Code nito sa pane at hindi pa nagsisimula sa task.
- `running`: nagtatrabaho ang agent. Ang agent sa herdr pane o sa terminal ng Herdr app ay nagpapakita ng `pane <id>` pagkatapos ng state, gaya ng unang row sa itaas.
- `waiting`: naabot ng account nito ang usage limit at walang ibang account na may natitira, kaya naghihintay ito na may mag-reset (`--wait`).
- `done`: natapos ito.
- `failed`: nagtapos ito na may error, o walang natirang account na mapagpapatuluyan.
- `moved`: naabot ng account nito ang usage limit at nagpatuloy ang usapan bilang ibang account. Nagtatapos sa `→ <account>` ang column ng task, at sariling row ang run na nagpapatuloy, gaya ng ikalawang row ng `work` sa itaas.
- `stopped`: naantala ang run, o napatay ang `ccam agent` nito.

Nililimitahan ng `--session <id>` ang listahan sa mga agent na sinimulan ng Claude Code session na iyon, gaano man katagal na, at puwede itong ibigay nang higit sa isang beses; ang `$CLAUDE_CODE_SESSION_ID` ang id ng session na nagpapatakbo ng command. Ipi-print nito ang `No agents for this session.` kapag wala, at kapag walang `--session`, ang `No agents in the last 24 hours.` Ipi-print ng `--json` ang listahan ng mga object (`[]` kapag wala) na may mga key na `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` at `ended_at` (walang laman habang tumatakbo o naghihintay ang agent, o kapag napatay ito). Ang `follows` ang session id ng run na ipinagpapatuloy nito: ang run na pinanggalingan nito sa usage limit, o ang pinangalanan ng `--resume`; walang laman ito sa unang run. Ang `pane` ang herdr pane, o ang terminal ng Herdr app, ng agent na sinimulan gamit ang `--pane`, at walang laman sa alinmang iba pa:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Sa loob ng Claude Code, ipinapakita ng `ccam-agents` plugin ang listahang ito para sa session na ito sa isang pane sa tabi ng usapan, bilang tree na kasama ang sariling mga subagent ng Claude Code, at nasa ilalim ng sinusundan nito ang bawat run na nagpapatuloy sa iba, at ang bilang ng mga tumatakbong agent sa status line; tingnan ang [Pane ng mga agent](/docs/install#agents-pane).

## Sa herdr

Ang [herdr](https://github.com/ogulcancelik/herdr) ay terminal multiplexer para sa mga coding agent, at ang Herdr app ay desktop app para sa pagpapatakbo ng mga ito ([Paggamit ng herdr at ng Herdr app sa ccam](/guides/herdr)). Mula sa Claude Code session sa herdr pane o sa terminal ng Herdr app, pinapatakbo ng `--pane` ang agent bilang interactive na Claude Code sa bagong pane sa tabi ng pane mo (sa Herdr app, isang helper terminal sa ilalim ng session mo), para mapanood mo itong magtrabaho at masagot ang mga permission prompt nito:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Nagbubukas ang pane nang hindi kinukuha ang focus, at pinapangalanan itong `claude · <account> · agent` ng sidebar ng herdr; hindi kailangan ang [ccam-herdr plugin](/guides/herdr) para roon. Ang iba pang agent mula sa parehong session ay inilalagay sa ilalim ng pinakabagong bukas na agent pane, kaya isang beses lang lumiliit ang lapad ng sarili mong pane. Sa Herdr app, ipinapakita ng sidebar ang agent bilang helper row na ipinangalan sa account nito, at ini-click mo ang row para mapanood ito. Pinapangalanan ng mga linya sa stderr ang pane:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Lumalabas ang ikalawang linya kapag huminto ang agent para sa permission prompt, at ang ikatlo ang huling sagot ng agent. Sa Herdr app, terminal ang pinapangalanan ng unang dalawang linya sa halip na pane.

- **Ang account.** Pinipili ito ng ccam gaya ng [`ccam pick`](/features/pick), gamit ang mga option na nasa itaas, at kandidato rin ang account ng session na tumawag dito. Kapag iyon ang napili, sinasabi ng stderr ang `(this session's account)`. Hindi pa rin kasama ang ibang folder na naka-log in sa parehong Claude account, pati ang ibang organisasyon maliban kung ibigay mo ang `--cross-org`. Kapag walang `--pane`, hindi pa rin kailanman tumatakbo ang `ccam agent` bilang account na tumawag dito. Nakukuha ng agent ang permission mode at effort ng tumawag na session at wala nang iba pa, gaya ng [sa ibaba](#how-it-works).
- **Mga permission prompt.** Sa pane sinasagot ang mga ito. Kapag huminto ang agent para sa isa, ipinapakita ng herdr ang notification na `ccam: agent on <account> needs you`, at ipi-print ng ccam ang `ccam: the agent in pane <pane> is waiting for you`. Minamarkahan ng Herdr app ang tab ng terminal bilang kailangan ka sa halip na magpakita ng notification. Hindi sumasagot para sa iyo ang Claude Code na tumawag sa agent.
- **Mga tanong tungkol sa task.** Tumatakbo ang agent nang walang AskUserQuestion tool, kaya isinusulat nito ang ganoong tanong sa sagot nito, na bumabalik sa tumawag na session bilang result. Sumasagot ang session na iyon gamit ang `--resume`.
- **Kapag natapos ito.** Hinihintay ng ccam na matapos ang turn ng agent, saka nito tinatapos ang Claude Code ng agent; hindi pagtatapos ang pagpindot ng Esc sa pane para i-interrupt ang agent, kaya patuloy na naghihintay ang ccam sa susunod nitong sagot. Nananatiling bukas ang pane at nagpapakita ng isang linya mula sa ccam tungkol sa kung paano natapos ang agent, saka ang huling sagot ng agent. Pareho ang output sa kapag walang `--pane`, at idinaragdag ng `--json` ang pane: `{account, session_id, result, is_error, accounts, pane}`. Sa Herdr app, inaalis ng ccam ang terminal kapag nakasagot na ang agent, o nagpatuloy na ito bilang ibang account sa usage limit, at iniiwan ito pagkatapos ng nabigo o pinahintong run, para mabasa mo roon kung bakit.
- **Pag-follow up.** Binubuksan ulit ng `ccam agent --pane --resume <id> "<follow-up>"` ang usapan sa parehong pane kapag bukas pa ito at nasa prompt ang shell nito. Kapag isinara mo ang pane, o nagsimula ka ng ibang program dito, bagong pane ang bubuksan ng ccam. Hindi nagsasara ng herdr pane ang ccam kapag natapos ang agent. Isara ang isa gamit ang `herdr pane close <pane>` kapag tapos ka na rito; mga pane lang na binuksan nito ang hinahawakan ng ccam. Palaging nagbubukas ng bagong terminal ang Herdr app para sa follow-up.
- **Sa usage limit,** nagpapatuloy ang usapan bilang ibang account, gaya kapag walang `--pane`: sa parehong pane kapag nakabalik na sa prompt ang shell nito, at kung hindi, sa bagong pane (palaging bagong terminal sa Herdr app). Pagkatapos maghintay ng `--wait` na mag-reset ang isang account, palagi nang sa bagong pane nagpapatuloy ang usapan, dahil baka nagamit mo na ang luma samantala.
- **Kapag hindi masimulan ng pane ang ccam (herdr).** Sinisimulan ng ccam ang agent sa pamamagitan ng pagta-type ng maikling `ccam` command sa shell ng pane, kaya dapat nasa `PATH` ng shell na iyon ang `ccam`. Kapag hindi ito nasimulan ng pane, isinasara ng ccam ang pane na binuksan nito para sa run na ito (nananatiling bukas ang pane na ginamit ulit ng `--resume`), sinasabi sa stderr kung bakit, at pinapatakbo na lang ang task sa background. Kapag nagsimula ang ccam sa pane pero hindi nakikilala ng herdr ang Claude Code ng agent, pinahihinto ito ng ccam, isinasara ang pane at lumalabas na may `1`. Kapag nag-fail ang ccam sa pane bago tumakbo ang Claude Code, halimbawa dahil hindi nahanap ang `claude`, nananatiling bukas ang pane kasama ang error na iyon, at lumalabas ang ccam na may `1`. Sinisimulan ng Herdr app ang ccam gamit ang buong path nito, nang walang shell, kaya hindi kailangang nasa anumang PATH ang ccam doon. Pareho ang mga paraan ng pagkabigo nito: inaalis ang terminal na hindi nakasimula ng ccam at pinapatakbo ang task sa background, at nananatili ang terminal kung saan nabigo ang ccam o ang Claude Code, para mabasa mo.
- **Sa labas ng herdr at sa Windows.** Lumalabas na may `2` ang `--pane` sa labas ng herdr pane at ng terminal ng Herdr app. Sa Windows, pinapatakbo nito ang agent sa background at sinasabi iyon sa stderr, dahil sa pamamagitan lang ng pagpatay rito matatapos ang Claude Code doon.

Kapag naka-install ang [ccam plugin](/docs/install#claude-code-plugin), idinaragdag ng skill nito at ng `/ccam:agent-driven-development` ang `--pane` sa mga agent na sinisimulan nila kapag tumatakbo ang Claude Code sa loob ng herdr o ng Herdr app, at isinasara nila ang mga herdr pane na binuksan nila kapag tapos na sila rito (inaalis mismo ng ccam ang terminal ng Herdr app). Kung mayroon ka na ng plugin, [i-update ito](/docs/skills#3-update-or-remove).

## Paano ito gumagana

1. **Hindi kasama ang tumawag.** Hindi kailanman ang account na tumawag sa `ccam agent` (ang account ng session na sinimulan ng ccam, o kung wala, ang account ng folder na itinuturo ng `CLAUDE_CONFIG_DIR`, o kung wala rin, ang account na sinisimulan ng folder na ito) ang nagpapatakbo ng agent, maliban sa [`--pane`](#in-herdr), at hindi rin ang ibang folder na naka-log in sa parehong Claude account, na kahati nito sa mga limit. Nananatili ang agent sa [organisasyon](/docs/account-selection#staying-in-one-organization) ng tumawag maliban kung iba ang sabihin ng `--cross-org`.
2. **Pumipili ito gaya ng `ccam pick`.** Tinitingnan ang usage sa paraan ng [`ccam pick`](/features/pick), at magkakaibang account ang napupunta sa mga agent na sinimulan nang wala pang 2 minuto ang pagitan, hangga't may sapat na account na may natitira.
3. **Tumatakbo ito gamit ang mga permission ng session, hindi hihigit doon.** Walang taong nandoon para mag-allow ng tool sa `claude -p`, kaya nakukuha ng agent ang permission mode at effort ng session na tumawag dito. Kapag pinatakbo ito mula sa terminal, ang default mode ng Claude Code at ang mga permission rule sa settings mo ang nalalapat. Walang option ang `ccam agent` na nagbibigay ng higit pa.
4. **Sa usage limit, nagpapatuloy ang usapan.** Kapag naabot ng account ng agent ang limit nito, itinatala ng ccam ang limit gaya ng gagawin ng [plugin hook](/features/usage#the-limit-record), at itinutuloy nito ang parehong usapan bilang account na may pinakamaraming natitira: kinokopya ito roon ng Claude Code (`--resume <file> --fork-session`), at ito ang unang mensahe: "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Isang beses lang sinusubukan ang bawat account.
5. **Itinatala ang bawat usapan ng agent** sa `~/.local/state/ccam/agent/<session id>.json` (30 araw): ang account, ang folder, ang title ng task, ang account at Claude Code session na tumawag dito, ang state nito, ang session na ipinagpapatuloy nito (`follows`, kapag nagpapatuloy ito mula sa ibang run), ang herdr pane o terminal ng Herdr app na pinagtatakbuhan nito (`--pane`), at kung kailan ito nagsimula at natapos. Habang tumatakbo ang agent, may hawak na lock file ang `ccam agent` nito, ang `<session id>.lock`, sa tabi ng tala; ganito nasasabi ng `--list` ang tumatakbong agent mula sa napatay, at hindi nito binabasa ang output ng agent. Itinutuloy ng `--resume <id>` ang usapan sa folder nito, bilang account na nagpatakbo nito kung may natitira pa iyon, kung wala ay bilang ibang account. Hindi isinasama ng [`ccam next --continue`](/features/next) ang mga usapan ng agent, kaya ang mga usapan mo pa rin ang itinutuloy nito.

## Kaligtasan at mga espesyal na kaso

- Hindi makakapagsimula ang agent ng sarili nitong mga agent: minamarkahan ito ng ccam ng `CCAM_AGENT=1`, at tumatangging tumakbo roon ang `ccam agent`.
- Kapag pinahinto ang `ccam agent` (gamit ang Ctrl+C, isang signal, o pag-interrupt ng Claude Code sa command), humihinto rin ang agent. Sa `--pane`, tinatapos niyon ang Claude Code ng agent at iniiwang bukas ang pane o terminal nito.
- Task lang nito ang nakikita ng agent, hindi ang usapang tumawag dito.
- Pinapatungan ng mga agent na sabay na nag-e-edit ng parehong mga file ang trabaho ng isa't isa. Bigyan ang bawat isa ng sariling bahagi ng task, o ng sariling git worktree.
- Kapag lumipat sa ibang account ang session na tumawag ([`auto_switch`](/features/auto-switch)), humihinto rin ang mga agent na sinimulan nito. Nananatili ang mga usapan nila: itinutuloy ang mga ito ng `--resume <id>`.
- Pangalan ng command ang `agent`, kaya walang bagong account na puwedeng pangalanang `agent`; nagsisimula pa rin sa `ccam run agent` ang dati nang account na may ganitong pangalan.

## Kaugnay

- [Paano pumipili ng account ang ccam](/docs/account-selection)
- [Pagpili ng account para sa mga script](/features/pick)
- [Pagpapatuloy sa limit](/features/next)
- [Mga background session ng bawat account](/features/agents)
