---
title: "Mga subagent sa ibang account"
description: "Pinapatakbo ng ccam agent sa ibang account mo ang bahagi ng Claude Code task at ibinabalik ang sagot ni Claude, kaya ilang account ang gamit ng mahabang task."
updated: 2026-12-05
order: 6
translation: machine
sourceHash: "94f5f6eb73bb"
---

Tumatakbo ang sariling mga subagent ng Claude Code bilang account ng session na nagsimula sa kanila, kaya usage ng account na iyon ang nauubos nila. Pinapatakbo naman ng `ccam agent "<task>"` ang isang task gamit ang `claude -p` sa parehong folder, bilang ibang account mo, at ipi-print nito ang huling sagot ni Claude. Kapag tinawag mula sa isang Claude Code session, para itong subagent na gumagamit ng usage ng ibang account, kaya puwedeng magtuloy-tuloy ang isang mahabang task kahit naubusan na sana ng usage ang sariling account ng session.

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

Mga exit code: ang sariling exit code ng claude (`0` kapag natapos ang agent), `75` (`EX_TEMPFAIL`) kapag walang account na may natitira maliban sa tumawag, at `1` para sa ibang error, gaya ng agent na sumusubok magsimula ng isa pang agent.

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
- `--strategy headroom|expiring|balance`: ang [patakaran ng pagpili](/docs/account-selection#choosing-by-usage). Kapag wala ito, ang `auto_strategy` ang nalalapat, at kung wala rin iyon, ang `headroom`.
- `--cross-org`: patakbuhin din bilang mga account ng ibang organisasyon. Kapag wala ito, ang `cross_org` ang nagpapasya, at naka-off iyon maliban kung itakda mo.
- `--wait[=<duration>]`: kapag walang account na may natitira, hintayin ang unang mag-reset sa halip na lumabas na may code 75, nang hanggang 5 oras o kung gaano katagal ang ibigay mo pagkatapos ng `=`, gaya sa ikalawang linya.

### Pag-preview ng pipiliin

```sh
ccam --dry-run agent "…"
```

Ipi-print ng `--dry-run` ang account na pipiliin sana ng ccam at ang command na patatakbuhin sana nito, nang hindi ito pinapatakbo.

### Pagpapatakbo ng buong plan sa ibang account

Pinapatakbo ng skill ng ccam plugin na `/ccam:agent-driven-development` ang isang implementation plan gaya ng subagent-driven development ng superpowers, na may implementer para sa bawat task, review pagkatapos ng bawat task at malawak na review sa dulo, pero sinisimulan nito ang bawat isa gamit ang `ccam agent`, kaya sa iba mong account napupunta ang usage ng plan sa halip na sa sariling account ng session. Para ayusin ang mga natuklasan ng review, itinutuloy nito ang parehong agent gamit ang `--resume`, kaya napananatili ng agent ang usapan nito. Kapag walang account na may natitira (exit code 75), ang sariling subagent ng session ang gagamitin nito para sa trabahong iyon. I-install ang plugin ayon sa [Claude Code plugin](/docs/install#claude-code-plugin), o patakbuhin ang `/plugin update` kung mayroon ka na nito.

### Pagbabantay sa mga agent

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

Ipinapakita ng `ccam agent --list` ang mga agent sa nakaraang 24 oras, pati ang anumang tumatakbo pa kahit gaano na katagal mula nang simulan, pinakabago muna: ang account, ang state, kung kailan nagsimula at ang task nito, na siyang unang linya ng task na ibinigay mo, pinutol sa 80 character.

```console
$ ccam agent --list
Account  State    Started  Task
work     running  3m ago   Task 4: add the --list flag to ccam agent
work     running  8m ago   Review task 3: spec compliance and code quality
side     moved    12m ago  Review task 3: spec compliance and code quality → work
side     done     42m ago  Task 3: record the title and the caller session
work     failed   1h ago   Task 2: print the agent state in a table
```

Ito ang mga state:

- `running`: nagtatrabaho ang agent.
- `waiting`: naabot ng account nito ang usage limit at walang ibang account na may natitira, kaya naghihintay ito na may mag-reset (`--wait`).
- `done`: natapos ito.
- `failed`: nagtapos ito na may error, o walang natirang account na mapagpapatuluyan.
- `moved`: naabot ng account nito ang usage limit at nagpatuloy ang usapan bilang ibang account. Nagtatapos sa `→ <account>` ang column ng task, at sariling row ang run na nagpapatuloy, gaya ng ikalawang row ng `work` sa itaas.
- `stopped`: naantala ang run, o napatay ang `ccam agent` nito.

Nililimitahan ng `--session <id>` ang listahan sa mga agent na sinimulan ng Claude Code session na iyon, gaano man katagal na, at puwede itong ibigay nang higit sa isang beses; ang `$CLAUDE_CODE_SESSION_ID` ang id ng session na nagpapatakbo ng command. Ipi-print nito ang `No agents for this session.` kapag wala, at kapag walang `--session`, ang `No agents in the last 24 hours.` Ipi-print ng `--json` ang listahan ng mga object (`[]` kapag wala) na may mga key na `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `started_at` at `ended_at` (walang laman habang tumatakbo o naghihintay ang agent, o kapag napatay ito). Ang `follows` ang session id ng run na ipinagpapatuloy nito: ang run na pinanggalingan nito sa usage limit, o ang pinangalanan ng `--resume`; walang laman ito sa unang run:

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
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Sa loob ng Claude Code, ipinapakita ng `ccam-agents` plugin ang listahang ito para sa session na ito sa isang pane sa tabi ng usapan, bilang tree na kasama ang sariling mga subagent ng Claude Code, at nasa ilalim ng sinusundan nito ang bawat run na nagpapatuloy sa iba, at ang bilang ng mga tumatakbong agent sa status line; tingnan ang [Pane ng mga agent](/docs/install#agents-pane).

## Paano ito gumagana

1. **Hindi kasama ang tumawag.** Hindi kailanman ang account na tumawag sa `ccam agent` (ang account ng session na sinimulan ng ccam, o kung wala, ang account ng folder na itinuturo ng `CLAUDE_CONFIG_DIR`, o kung wala rin, ang account na sinisimulan ng folder na ito) ang nagpapatakbo ng agent, at hindi rin ang ibang folder na naka-log in sa parehong Claude account, na kahati nito sa mga limit. Nananatili ang agent sa [organisasyon](/docs/account-selection#staying-in-one-organization) ng tumawag maliban kung iba ang sabihin ng `--cross-org`.
2. **Pumipili ito gaya ng `ccam pick`.** Tinitingnan ang usage sa paraan ng [`ccam pick`](/features/pick), at magkakaibang account ang napupunta sa mga agent na sinimulan nang wala pang 2 minuto ang pagitan, hangga't may sapat na account na may natitira.
3. **Tumatakbo ito gamit ang mga permission ng session, hindi hihigit doon.** Walang taong nandoon para mag-allow ng tool sa `claude -p`, kaya nakukuha ng agent ang permission mode at effort ng session na tumawag dito. Kapag pinatakbo ito mula sa terminal, ang default mode ng Claude Code at ang mga permission rule sa settings mo ang nalalapat. Walang option ang `ccam agent` na nagbibigay ng higit pa.
4. **Sa usage limit, nagpapatuloy ang usapan.** Kapag naabot ng account ng agent ang limit nito, itinatala ng ccam ang limit gaya ng gagawin ng [plugin hook](/features/usage#the-limit-record), at itinutuloy nito ang parehong usapan bilang account na may pinakamaraming natitira: kinokopya ito roon ng Claude Code (`--resume <file> --fork-session`), at ito ang unang mensahe: "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Isang beses lang sinusubukan ang bawat account.
5. **Itinatala ang bawat usapan ng agent** sa `~/.local/state/ccam/agent/<session id>.json` (30 araw): ang account, ang folder, ang title ng task, ang account at Claude Code session na tumawag dito, ang state nito, ang session na ipinagpapatuloy nito (`follows`, kapag nagpapatuloy ito mula sa ibang run), at kung kailan ito nagsimula at natapos. Habang tumatakbo ang agent, may hawak na lock file ang `ccam agent` nito, ang `<session id>.lock`, sa tabi ng tala; ganito nasasabi ng `--list` ang tumatakbong agent mula sa napatay, at hindi nito binabasa ang output ng agent. Itinutuloy ng `--resume <id>` ang usapan sa folder nito, bilang account na nagpatakbo nito kung may natitira pa iyon, kung wala ay bilang ibang account. Hindi isinasama ng [`ccam next --continue`](/features/next) ang mga usapan ng agent, kaya ang mga usapan mo pa rin ang itinutuloy nito.

## Kaligtasan at mga espesyal na kaso

- Hindi makakapagsimula ang agent ng sarili nitong mga agent: minamarkahan ito ng ccam ng `CCAM_AGENT=1`, at tumatangging tumakbo roon ang `ccam agent`.
- Kapag pinahinto ang `ccam agent` (gamit ang Ctrl+C, isang signal, o pag-interrupt ng Claude Code sa command), humihinto rin ang agent.
- Task lang nito ang nakikita ng agent, hindi ang usapang tumawag dito.
- Pinapatungan ng mga agent na sabay na nag-e-edit ng parehong mga file ang trabaho ng isa't isa. Bigyan ang bawat isa ng sariling bahagi ng task, o ng sariling git worktree.
- Kapag lumipat sa ibang account ang session na tumawag ([`auto_switch`](/features/auto-switch)), humihinto rin ang mga agent na sinimulan nito. Nananatili ang mga usapan nila: itinutuloy ang mga ito ng `--resume <id>`.
- Pangalan ng command ang `agent`, kaya walang bagong account na puwedeng pangalanang `agent`; nagsisimula pa rin sa `ccam run agent` ang dati nang account na may ganitong pangalan.

## Kaugnay

- [Paano pumipili ng account ang ccam](/docs/account-selection)
- [Pagpili ng account para sa mga script](/features/pick)
- [Pagpapatuloy sa limit](/features/next)
- [Mga background session ng bawat account](/features/agents)
