---
title: "Subagents kwenye akaunti nyingine"
description: "ccam agent huendesha sehemu ya kazi ya Claude Code kama akaunti yako nyingine na hurudisha jibu la Claude, ili kazi ndefu itumie matumizi ya akaunti kadhaa."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Subagents wa Claude Code yenyewe huendeshwa kama akaunti ya kipindi kinachowaanzisha, hivyo hutumia matumizi ya akaunti hiyo. `ccam agent "<task>"` huendesha kazi kwa `claude -p` katika folda ile ile, lakini kama akaunti yako nyingine, kisha huchapisha jibu la mwisho la Claude. Ikiitwa kutoka kwenye kipindi cha Claude Code, huwa kama subagent anayetumia matumizi ya akaunti nyingine. Hivyo kazi moja ndefu inaweza kuendelea hata pale ambapo akaunti ya kipindi chenyewe ingekuwa imefikia kikomo chake. Ndani ya [herdr au Herdr app](/guides/herdr), agent anaweza badala yake kuendeshwa kwenye kidirisha (pane) au terminal yake mwenyewe, ambapo unamtazama akifanya kazi na kujibu maombi yake ya ruhusa ([Katika herdr](#in-herdr)).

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

Misimbo ya kutoka (exit codes): msimbo wa claude yenyewe (`0` agent akimaliza), `75` (`EX_TEMPFAIL`) wakati hakuna akaunti yenye nafasi isipokuwa ile inayoita (kwa `--pane`, wakati hakuna akaunti yoyote yenye nafasi), na `1` kwa hitilafu nyingine, kama agent anayejaribu kuanzisha agent mwingine.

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
- `--strategy headroom|expiring|expiring-weekly|balance`: [kanuni ya uchaguzi](/docs/account-selection#choosing-by-usage). Bila chaguo hili, `auto_strategy` hutumika, la sivyo `headroom`.
- `--cross-org`: huendesha pia kama akaunti za mashirika mengine. Bila chaguo hili, `cross_org` huamua, nayo imezimwa usipoiwasha.
- `--wait[=<duration>]`: ikiwa hakuna akaunti yenye nafasi, husubiri hadi ya kwanza ianze upya badala ya kutoka kwa msimbo 75. Husubiri kwa muda usiozidi saa 5, au kwa muda unaoutaja baada ya `=`, kama katika mstari wa pili.

### Kuona akaunti itakayochaguliwa

```sh
ccam --dry-run agent "…"
```

`--dry-run` huchapisha akaunti ambayo ccam ingechagua na amri ambayo ingeendesha, bila kuiendesha.

### Kuendesha mpango mzima kwenye akaunti nyingine

Skill `/ccam:agent-driven-development` ya plugin ya ccam huendesha mpango wa utekelezaji kama subagent-driven development ya superpowers: mtekelezaji kwa kila kazi, mapitio baada ya kila kazi na mapitio mapana mwishoni. Tofauti ni kwamba huanzisha kila mmoja wao kwa `ccam agent`, hivyo matumizi ya mpango huo hugawanywa kwenye akaunti zako nyingine badala ya akaunti ya kipindi chenyewe. Ili kurekebisha kile ambacho mapitio yanagundua, humfuatilia agent yule yule kwa `--resume`, ili agent adumishe mazungumzo yake. Ikiwa hakuna akaunti yenye nafasi (msimbo wa kutoka 75), hufanya kazi hiyo moja kwa subagent wa kipindi chenyewe. Sakinisha plugin kama ilivyoelezwa katika [Plugin ya Claude Code](/docs/install#claude-code-plugin), au [uisasishe](/docs/skills#3-update-or-remove) ikiwa tayari unayo.

### Kufuatilia agents

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` huonyesha agents wa saa 24 zilizopita, pamoja na yeyote ambaye bado anaendeshwa hata kama alianza zamani kiasi gani, wa karibuni zaidi kwanza: akaunti, hali, wakati alipoanza na kazi yake, ambayo ni mstari wa kwanza wa kazi uliyompa, ukikatwa hadi herufi 80.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Hali ni hizi:

- `starting`: agent aliyeanzishwa kwa `--pane` anafungua Claude Code yake kwenye kidirisha na bado hajachukua kazi.
- `running`: agent anafanya kazi. Agent aliye kwenye kidirisha cha herdr au terminal ya Herdr app huonyesha `pane <id>` baada ya hali, kama safu ya kwanza hapo juu.
- `waiting`: akaunti yake imefikia kikomo cha matumizi na hakuna nyingine yenye nafasi, kwa hiyo anasubiri moja ianze upya (`--wait`).
- `done`: amemaliza.
- `failed`: ameishia kwa hitilafu, au hakubaki akaunti ya kuendelea nayo.
- `moved`: akaunti yake imefikia kikomo cha matumizi na mazungumzo yakaendelea kama akaunti nyingine. Safu ya kazi huishia na `→ <account>`, na uendeshaji unaoendelea ni safu yake yenyewe, kama safu ya pili ya `work` hapo juu.
- `stopped`: uendeshaji ulikatizwa, au `ccam agent` yake iliuawa.

`--session <id>` hupunguza orodha kuwa agents walioanzishwa na kipindi hicho cha Claude Code, hata kama ni zamani kiasi gani, na inaweza kutolewa mara kadhaa; `$CLAUDE_CODE_SESSION_ID` ni id ya kipindi kinachoendesha amri. Ikiwa hakuna agents, huchapisha `No agents for this session.`, na bila `--session`, huchapisha `No agents in the last 24 hours.` `--json` huchapisha orodha ya vitu (`[]` ikiwa hakuna) vyenye funguo `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` na `ended_at` (tupu wakati agent anaendeshwa au anasubiri, au alipouawa). `follows` ni session id ya uendeshaji ambao huu unauendeleza: uendeshaji ambao huu uliendelea kutoka kwake kwenye kikomo cha matumizi, au ule ambao `--resume` ulitaja; ni tupu kwa uendeshaji wa kwanza. `pane` ni kidirisha cha herdr, au terminal ya Herdr app, ya agent aliyeanzishwa kwa `--pane`, na ni tupu kwa agent mwingine yeyote:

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

Ndani ya Claude Code, plugin ya `ccam-agents` huonyesha orodha hii ya kipindi hiki kwenye kidirisha kando ya mazungumzo, kama mti pamoja na subagents wa Claude Code wenyewe na kila uendeshaji unaoendeleza mwingine ukiwa chini yake, na idadi ya agents wanaoendeshwa kwenye mstari wa hali; tazama [Kidirisha cha agents](/docs/install#agents-pane).

## Katika herdr

[herdr](https://github.com/ogulcancelik/herdr) ni multiplexer ya terminal kwa ajili ya agents wanaoandika msimbo, na Herdr app ni programu ya desktop ya kuwaendesha ([Kutumia herdr na Herdr app na ccam](/guides/herdr)). Kutoka kwenye kipindi cha Claude Code kwenye kidirisha cha herdr au terminal ya Herdr app, `--pane` huendesha agent kama Claude Code shirikishi kwenye kidirisha kipya kando ya chako (kwenye Herdr app, terminal msaidizi chini ya kipindi chako), ili umtazame akifanya kazi na ujibu maombi yake ya ruhusa:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Kidirisha hufunguka bila kuchukua focus, na upau wa kando wa herdr hukiita `claude · <account> · agent`; [plugin ya ccam-herdr](/guides/herdr) haihitajiki kwa hilo. Agents wengine kutoka kipindi kile kile hupangwa chini ya kidirisha cha agent cha karibuni zaidi kilicho wazi, hivyo kidirisha chako mwenyewe hupungua upana mara moja tu. Kwenye Herdr app, upau wa kando humwonyesha agent kama safu ya usaidizi iliyopewa jina la akaunti yake, na unaibofya safu ili kumtazama. Mistari ya standard error hutaja kidirisha:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Mstari wa pili huonekana agent anaposimama kwa ombi la ruhusa, na wa tatu ni jibu la mwisho la agent. Kwenye Herdr app, mistari miwili ya kwanza hutaja terminal badala ya kidirisha.

- **Akaunti.** ccam huichagua jinsi [`ccam pick`](/features/pick) inavyofanya, kwa chaguo zile zile zilizo hapo juu, na akaunti ya kipindi kilichomwita agent nayo ni mgombea. Inapokuwa ndiyo iliyochaguliwa, standard error husema `(this session's account)`. Folda nyingine zilizoingia kwenye akaunti ile ile ya Claude bado hubaki nje, na mashirika mengine pia isipokuwa ukitoa `--cross-org`. Bila `--pane`, `ccam agent` bado haimwendeshi agent kamwe kama akaunti iliyoiita. Agent hupata hali ya ruhusa na effort ya kipindi kilichomwita na si zaidi, kama [ilivyoelezwa hapa chini](#how-it-works).
- **Maombi ya ruhusa.** Unayajibu kwenye kidirisha. Agent anaposimama kwa moja, herdr huonyesha arifa `ccam: agent on <account> needs you`, na ccam huchapisha `ccam: the agent in pane <pane> is waiting for you`. Herdr app huweka alama kwenye kichupo cha terminal kuwa kinakuhitaji badala ya kuonyesha arifa. Claude Code iliyomwita agent haijibu kwa niaba yako.
- **Maswali kuhusu kazi.** Agent huendeshwa bila zana ya AskUserQuestion, kwa hiyo huandika swali la aina hiyo katika jibu lake, ambalo hurudi kwenye kipindi kilichomwita kama matokeo. Kipindi hicho hujibu kwa `--resume`.
- **Inapoisha.** ccam husubiri zamu ya agent iishe, kisha huimaliza Claude Code ya agent; kubonyeza Esc kwenye kidirisha ili kumkatiza agent si mwisho, kwa hiyo ccam huendelea kusubiri jibu lake linalofuata. Kidirisha hubaki wazi na kuonyesha mstari kutoka ccam kuhusu jinsi agent alivyoisha, kisha jibu la mwisho la agent. Matokeo ni yale yale kama bila `--pane`, na `--json` huongeza kidirisha: `{account, session_id, result, is_error, accounts, pane}`. Kwenye Herdr app, ccam huondoa terminal agent anapojibu, au anapoendelea kama akaunti nyingine kikomo cha matumizi kikifikiwa, na huiacha baada ya uendeshaji ulioshindwa au kusimamishwa, ili usome sababu kwenye terminal.
- **Kazi ya nyongeza.** `ccam agent --pane --resume <id> "<follow-up>"` hufungua mazungumzo tena kwenye kidirisha kile kile kikiwa bado wazi na shell yake ikiwa kwenye prompt. Ukikifunga kidirisha hicho au kuanzisha programu nyingine ndani yake, ccam hufungua kidirisha kipya badala yake. ccam haifungi kidirisha cha herdr agent anapoisha. Funga kidirisha kwa `herdr pane close <pane>` ukimaliza nacho; ccam hushughulikia tu vidirisha vilivyofunguliwa na ccam yenyewe. Herdr app hufungua terminal mpya kila mara kwa kazi ya nyongeza.
- **Kikomo cha matumizi kikifikiwa,** mazungumzo huendelea kama akaunti nyingine, kama inavyofanyika bila `--pane`: kwenye kidirisha kile kile shell yake ikirudi kwenye prompt, vinginevyo kwenye kidirisha kipya (daima terminal mpya kwenye Herdr app). Baada ya `--wait` kusubiri akaunti ianze upya, mazungumzo huendelea daima kwenye kidirisha kipya, kwa kuwa huenda umekitumia kidirisha cha zamani wakati huo.
- **Kidirisha kisipoweza kuanzisha ccam (herdr).** ccam humwanzisha agent kwa kuandika amri fupi ya `ccam` kwenye shell ya kidirisha, kwa hiyo `ccam` lazima iwe kwenye `PATH` ya shell hiyo. Kidirisha kisipoianzisha, ccam hufunga kidirisha ilichofungua kwa uendeshaji huu (kidirisha ambacho `--resume` ilikitumia tena hubaki wazi), hueleza sababu kwenye standard error, na badala yake huendesha kazi chinichini. ccam ikianza kwenye kidirisha lakini herdr isipoitambua Claude Code ya agent, ccam huisimamisha, hufunga kidirisha na hutoka kwa msimbo `1`. ccam ikishindwa kwenye kidirisha kabla Claude Code haijaendeshwa, kwa mfano `claude` isipopatikana, kidirisha hubaki wazi na hitilafu hiyo, na ccam hutoka kwa msimbo `1`. Herdr app huanzisha ccam kwa njia yake kamili, bila shell, kwa hiyo ccam haihitaji kuwa kwenye PATH yoyote huko. Hitilafu zake huishia kwa njia zile zile: terminal ambayo haikuanzisha ccam huondolewa na kazi huendeshwa chinichini, na terminal ambamo ccam au Claude Code ilishindwa hubaki ili uisome.
- **Nje ya herdr na kwenye Windows.** `--pane` nje ya kidirisha cha herdr na terminal ya Herdr app hutoka kwa msimbo `2`. Kwenye Windows huendesha agent chinichini na kusema hivyo kwenye standard error, kwa kuwa Claude Code huko inaweza kumalizwa kwa kuiua tu.

Ukiwa umesakinisha [plugin ya ccam](/docs/install#claude-code-plugin), skill yake na `/ccam:agent-driven-development` huongeza `--pane` kwa agents wanaoanzishwa nazo kila Claude Code inapoendeshwa ndani ya herdr au Herdr app, na hufunga vidirisha vya herdr vilivyofunguliwa nazo mara zinapomaliza navyo (ccam yenyewe huondoa terminal ya Herdr app). Ikiwa tayari unayo plugin hiyo, [isasishe](/docs/skills#3-update-or-remove).

## Jinsi inavyofanya kazi

1. **Akaunti inayoita huachwa nje.** Akaunti inayoiita `ccam agent` (ile ya kipindi ambacho ccam ilianzisha, la sivyo ile ambayo `CLAUDE_CONFIG_DIR` hutaja folda yake, la sivyo ile ambayo folda hii huanzisha) haimwendeshi agent kamwe, isipokuwa kwa [`--pane`](#in-herdr). Folda nyingine iliyoingia kwenye akaunti ile ile ya Claude nayo haimwendeshi, kwa sababu inashiriki vikomo vya akaunti hiyo. Agent hubaki ndani ya [shirika](/docs/account-selection#staying-in-one-organization) la akaunti inayoita, isipokuwa `--cross-org` iseme vinginevyo.
2. **Huchagua kama `ccam pick`.** ccam hukagua matumizi kwa njia ile ile ya [`ccam pick`](/features/pick), na agents wanaoanzishwa ndani ya dakika 2 mmoja baada ya mwingine hupata akaunti tofauti maadamu akaunti za kutosha zina nafasi.
3. **Huendeshwa kwa ruhusa za kipindi, kamwe si zaidi.** Katika `claude -p` hakuna mtu wa kuruhusu zana, hivyo agent hupata hali ya ruhusa na kiwango cha juhudi (effort) cha kipindi kilichomwita. Ukiiendesha kutoka terminal, hali chaguo-msingi ya Claude Code na kanuni za ruhusa katika mipangilio yako ndizo hutumika. `ccam agent` haina chaguo lolote linalotoa ruhusa zaidi.
4. **Kikomo cha matumizi kikifikiwa, mazungumzo huendelea kwenye akaunti nyingine.** Akaunti ya agent inapofikia kikomo chake, ccam hurekodi kikomo jinsi [hook ya plugin](/features/usage#the-limit-record) ingefanya, kisha huendeleza mazungumzo yale yale kwenye akaunti yenye nafasi kubwa zaidi. Claude Code huyanakili huko (`--resume <file> --fork-session`), na ujumbe wa kwanza huwa "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Kila akaunti hujaribiwa mara moja tu.
5. **Kila mazungumzo ya agent hurekodiwa** katika `~/.local/state/ccam/agent/<session id>.json` (kwa siku 30): akaunti, folda, kichwa cha kazi, akaunti na kipindi cha Claude Code kilichomwita, hali yake, kipindi anachokiendeleza (`follows`, anapoendelea kutoka kwenye uendeshaji mwingine), kidirisha cha herdr au terminal ya Herdr app anamoendeshwa (`--pane`), na wakati alipoanza na kuisha. Agent anapoendeshwa, `ccam agent` yake hushikilia faili ya kufuli, `<session id>.lock`, kando ya rekodi; ndivyo `--list` inavyotofautisha agent anayeendeshwa na yule aliyeuawa, na haisomi matokeo ya agent. `--resume <id>` huendeleza mazungumzo katika folda yake, kwenye akaunti iliyoyaendesha ikiwa bado ina nafasi; vinginevyo, kwenye akaunti nyingine. [`ccam next --continue`](/features/next) huyaruka mazungumzo ya agents, hivyo huendeleza mazungumzo yako, si yao.

## Usalama na hali maalum

- Agent hawezi kuanzisha agents wake mwenyewe: ccam humwekea alama `CCAM_AGENT=1`, na `ccam agent` hukataa kuendeshwa ndani yake.
- `ccam agent` ikisimamishwa (kwa Ctrl+C, kwa ishara, au Claude Code ikikatiza amri), agent naye husimama. Kwa `--pane`, hilo humaliza Claude Code ya agent na kuacha kidirisha au terminal yake wazi.
- Agent haoni mazungumzo yaliyomwita; huona kazi yake tu.
- Agents wanaohariri faili zile zile kwa wakati mmoja huandika juu ya kazi ya wenzao. Mpe kila mmoja sehemu yake ya kazi, au git worktree yake mwenyewe.
- Kipindi kilichowaita agents kinapohamia akaunti nyingine ([`auto_switch`](/features/auto-switch)), agents hao husimama pamoja nacho. Mazungumzo yao hubaki: `--resume <id>` huyaendeleza.
- `agent` ni jina la amri, hivyo hakuna akaunti mpya inayoweza kuitwa `agent`; akaunti iliyopo yenye jina hilo bado huanzishwa kwa `ccam run agent`.

## Zinazohusiana

- [Jinsi ccam inavyochagua akaunti](/docs/account-selection)
- [Kuchagua akaunti kwa ajili ya script](/features/pick)
- [Kuendelea kikomo kikifikiwa](/features/next)
- [Vipindi vya chinichini vya kila akaunti](/features/agents)
