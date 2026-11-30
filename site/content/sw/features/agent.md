---
title: "Subagents kwenye akaunti nyingine"
description: "ccam agent huendesha sehemu ya kazi ya Claude Code kama akaunti yako nyingine na hurudisha jibu la Claude, ili kazi ndefu itumie matumizi ya akaunti kadhaa."
updated: 2026-11-30
order: 6
translation: machine
sourceHash: "889c7793c9ba"
---

Subagents wa Claude Code yenyewe huendeshwa kama akaunti ya kipindi kinachowaanzisha, hivyo hutumia matumizi ya akaunti hiyo. `ccam agent "<task>"` huendesha kazi kwa `claude -p` katika folda ile ile, lakini kama akaunti yako nyingine, kisha huchapisha jibu la mwisho la Claude. Ikiitwa kutoka kwenye kipindi cha Claude Code, huwa kama subagent anayetumia matumizi ya akaunti nyingine. Hivyo kazi moja ndefu inaweza kuendelea hata pale ambapo akaunti ya kipindi chenyewe ingekuwa imefikia kikomo chake.

## Jinsi ya kutumia

Claude Code huiendesha kupitia zana yake ya Bash. Ukiwa umesakinisha [plugin ya ccam](/docs/install#claude-code-plugin), iombe kwa maneno ya kawaida, kwa mfano "tumia akaunti zangu nyingine kwa sehemu za kazi hii", au andika ombi hilo katika CLAUDE.md yako. Skill ya plugin huielekeza Claude Code ianzishe kila agent chinichini, imwandikie kila mmoja kazi inayojitosheleza, na iwape agents wanaohariri faili sehemu yao wenyewe ya kazi au git worktree yao wenyewe.

### Kumpa agent kazi

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` huendesha kazi kwa `claude -p` katika folda hii kama akaunti nyingine, na husubiri hadi kazi iishe. Maneno yanayofuata chaguo huunganishwa kuwa kazi moja; yasipokuwepo, ccam husoma kazi kutoka standard input, kama katika mstari wa pili. Jibu la mwisho la Claude huenda kwenye standard output. Mistari inayoanza na `ccam:` huenda kwenye standard error, na hutaja akaunti na kipindi:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` huchapisha `{account, session_id, result, is_error, accounts}` badala yake, ambapo `accounts` huorodhesha akaunti zote zilizoendesha kazi hiyo.

Misimbo ya kutoka (exit codes): msimbo wa claude yenyewe (`0` agent akimaliza), `75` (`EX_TEMPFAIL`) wakati hakuna akaunti yenye nafasi isipokuwa ile inayoita, na `1` kwa hitilafu nyingine, kama agent anayejaribu kuanzisha agent mwingine.

**Viti vya Team na Enterprise.** `ccam agent` huchagua akaunti yenyewe. Ndani ya shirika moja la Claude Team au Enterprise, huendesha kazi kwenye kiti kingine, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.

### Kuchagua model

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` huweka model ambayo agent huendeshwa nayo, na dirisha la wiki la model hiyo huhesabiwa pia wakati wa kuchagua akaunti. Bila chaguo hili, agent hutumia model chaguo-msingi ya akaunti. Kazi ikianza na `-`, iweke baada ya `--`, ili ccam isiisome kama chaguo.

### Kazi ya nyongeza

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` huendeleza mazungumzo ya agent wa awali kwa kazi ya nyongeza. ID ni ile ya kipindi kinachotajwa kwenye mistari ya `ccam:` ya kwanza na ya mwisho ya agent huyo. ccam huendesha kazi ya nyongeza katika folda ambamo agent aliendeshwa, kwenye akaunti iliyomwendesha ikiwa bado ina nafasi; vinginevyo, kwenye akaunti nyingine ([Jinsi inavyofanya kazi](#how-it-works), hatua ya 5).

### Kubadilisha akaunti inayoiendesha

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` huchagua akaunti kwa njia ile ile ya [`ccam pick`](/features/pick), na hupokea chaguo zile zile:

- `--max-usage <1-100>`: akaunti zilizo chini ya kiwango hiki cha matumizi hutangulia. Bila chaguo hili, `auto_max_usage` hutumika, la sivyo 100.
- `--strategy headroom|expiring|balance`: [kanuni ya uchaguzi](/docs/account-selection#choosing-by-usage). Bila chaguo hili, `auto_strategy` hutumika, la sivyo `headroom`.
- `--cross-org`: huendesha pia kama akaunti za mashirika mengine. Bila chaguo hili, `cross_org` huamua, nayo imezimwa usipoiwasha.
- `--wait[=<duration>]`: ikiwa hakuna akaunti yenye nafasi, husubiri hadi ya kwanza ianze upya badala ya kutoka kwa msimbo 75. Husubiri kwa muda usiozidi saa 5, au kwa muda unaoutaja baada ya `=`, kama katika mstari wa pili.

### Kuona akaunti itakayochaguliwa

```sh
ccam --dry-run agent "…"
```

`--dry-run` huchapisha akaunti ambayo ccam ingechagua na amri ambayo ingeendesha, bila kuiendesha.

## Jinsi inavyofanya kazi

1. **Akaunti inayoita huachwa nje.** Akaunti inayoiita `ccam agent` (ile ya kipindi ambacho ccam ilianzisha, la sivyo ile ambayo `CLAUDE_CONFIG_DIR` hutaja folda yake, la sivyo ile ambayo folda hii huanzisha) haimwendeshi agent kamwe. Folda nyingine iliyoingia kwenye akaunti ile ile ya Claude nayo haimwendeshi, kwa sababu inashiriki vikomo vya akaunti hiyo. Agent hubaki ndani ya [shirika](/docs/account-selection#staying-in-one-organization) la akaunti inayoita, isipokuwa `--cross-org` iseme vinginevyo.
2. **Huchagua kama `ccam pick`.** ccam hukagua matumizi kwa njia ile ile ya [`ccam pick`](/features/pick), na agents wanaoanzishwa ndani ya dakika 2 mmoja baada ya mwingine hupata akaunti tofauti maadamu akaunti za kutosha zina nafasi.
3. **Huendeshwa kwa ruhusa za kipindi, kamwe si zaidi.** Katika `claude -p` hakuna mtu wa kuruhusu zana, hivyo agent hupata hali ya ruhusa na kiwango cha juhudi (effort) cha kipindi kilichomwita. Ukiiendesha kutoka terminal, hali chaguo-msingi ya Claude Code na kanuni za ruhusa katika mipangilio yako ndizo hutumika. `ccam agent` haina chaguo lolote linalotoa ruhusa zaidi.
4. **Kikomo cha matumizi kikifikiwa, mazungumzo huendelea kwenye akaunti nyingine.** Akaunti ya agent inapofikia kikomo chake, ccam hurekodi kikomo jinsi [hook ya plugin](/features/usage#the-limit-record) ingefanya, kisha huendeleza mazungumzo yale yale kwenye akaunti yenye nafasi kubwa zaidi. Claude Code huyanakili huko (`--resume <file> --fork-session`), na ujumbe wa kwanza huwa "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Kila akaunti hujaribiwa mara moja tu.
5. **Kila mazungumzo ya agent hurekodiwa** katika `~/.local/state/ccam/agent/<session id>.json` (kwa siku 30). `--resume <id>` huyaendeleza katika folda yake, kwenye akaunti iliyoyaendesha ikiwa bado ina nafasi; vinginevyo, kwenye akaunti nyingine. [`ccam next --continue`](/features/next) huyaruka mazungumzo ya agents, hivyo huendeleza mazungumzo yako, si yao.

## Usalama na hali maalum

- Agent hawezi kuanzisha agents wake mwenyewe: ccam humwekea alama `CCAM_AGENT=1`, na `ccam agent` hukataa kuendeshwa ndani yake.
- `ccam agent` ikisimamishwa (kwa Ctrl+C, kwa ishara, au Claude Code ikikatiza amri), agent naye husimama.
- Agent haoni mazungumzo yaliyomwita; huona kazi yake tu.
- Agents wanaohariri faili zile zile kwa wakati mmoja huandika juu ya kazi ya wenzao. Mpe kila mmoja sehemu yake ya kazi, au git worktree yake mwenyewe.
- Kipindi kilichowaita agents kinapohamia akaunti nyingine ([`auto_switch`](/features/auto-switch)), agents hao husimama pamoja nacho. Mazungumzo yao hubaki: `--resume <id>` huyaendeleza.
- `agent` ni jina la amri, hivyo hakuna akaunti mpya inayoweza kuitwa `agent`; akaunti iliyopo yenye jina hilo bado huanzishwa kwa `ccam run agent`.

## Zinazohusiana

- [Jinsi ccam inavyochagua akaunti](/docs/account-selection)
- [Kuchagua akaunti kwa ajili ya script](/features/pick)
- [Kuendelea kikomo kikifikiwa](/features/next)
- [Vipindi vya chinichini vya kila akaunti](/features/agents)
