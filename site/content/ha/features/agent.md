---
title: "Subagents a kan wasu asusai"
description: "ccam agent yana gudanar da ɓangaren aikin Claude Code da wani asusunka, ya dawo da amsar Claude, don dogon aiki ɗaya ya kashe amfanin asusai da dama."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Claude Code yana da nasa subagents, amma suna gudana ne da asusun zaman da ya fara su, shi ya sa amfanin wannan asusun suke kashewa. `ccam agent "<task>"` kuwa yana gudanar da aiki da `claude -p` a cikin wannan foldar, amma da wani daga cikin asusanka, sannan ya buga amsar Claude ta ƙarshe. Idan aka kira shi daga zaman Claude Code, yana aiki kamar subagent da ke kashe amfanin wani asusu dabam, don haka dogon aiki ɗaya zai iya ci gaba har bayan lokacin da amfanin asusun zaman zai ƙare. A cikin [herdr ko Herdr app](/guides/herdr), yana iya gudana a cikin pane ko terminal na kansa maimakon haka, inda kake kallon aikinsa kuma ka amsa tambayoyin izininsa ([A cikin herdr](#in-herdr)).

## Amfani

Claude Code ne ke gudanar da shi, ta kayan aikinsa na Bash. Idan ka girka [plugin ɗin ccam](/docs/install#claude-code-plugin), ka nemi hakan da kalmominka na yau da kullum, misali "yi amfani da sauran asusaina wajen sassan wannan aikin", ko ka rubuta haka a CLAUDE.md ɗinka. Skill na plugin ɗin yana gaya wa Claude Code ya fara kowane agent a bayan fage, ya rubuta aikin da za a iya fahimta shi kaɗai, sannan ya ba kowane agent mai gyara fayiloli nasa ɓangaren aikin ko nasa git worktree.

### Ba agent aiki

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` yana gudanar da aikin da `claude -p` a wannan foldar da wani asusu, sannan ya jira har aikin ya ƙare. ccam yana haɗa kalmomin da ke bayan zaɓuɓɓukan su zama aiki ɗaya; idan babu su, yana karanta aikin daga standard input, kamar a layi na biyu. Amsar Claude ta ƙarshe tana zuwa standard output. Layukan da ke farawa da `ccam:` kuwa suna zuwa standard error, suna ambaton asusun da zaman:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` yana buga `{account, session_id, result, is_error, accounts}` maimakon haka, inda `accounts` ke lissafa kowane asusun da aikin ya gudana da shi.

Lambobin fita: lambar da claude kansa ya fita da ita (`0` idan agent ɗin ya gama), `75` (`EX_TEMPFAIL`) idan babu wani asusu mai sarari ban da asusun da ya kira shi (da `--pane`, idan babu asusu ko ɗaya mai sarari), `1` don sauran kurakurai, kamar agent da ke ƙoƙarin fara wani agent.

**Kujerun Team da Enterprise.** `ccam agent` yana zaɓar asusun da kansa. A cikin ƙungiyar Claude Team ko Enterprise ɗaya, yana gudanar da aikin a wata kujera dabam, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi.

### Zaɓar model

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` yana saita model ɗin da agent ɗin zai yi aiki da shi, kuma daga nan tagar mako ta wannan model ɗin ma tana shiga lissafi wajen zaɓar asusu. Idan babu shi, agent ɗin yana amfani da model na tsoho na asusun. Idan aikin ya fara da `-`, ka saka shi bayan `--`, don kada ccam ya ɗauke shi a matsayin zaɓi.

### Ba agent ƙarin aiki

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` yana ci gaba da tattaunawar wani agent na baya da ƙarin aiki. Za ka sami ID ɗin a layukan `ccam:` na farko da na ƙarshe na agent ɗin, inda suke ambaton zaman. ccam yana gudanar da ƙarin aikin a foldar da agent ɗin ya yi aiki a cikinta, da asusun da ya gudanar da shi idan har yanzu yana da sarari; in ba haka ba, da wani asusu ([Yadda yake aiki](#how-it-works), mataki na 5).

### Canza asusun da ke gudanar da shi

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` yana zaɓar asusu kamar yadda [`ccam pick`](/features/pick) ke yi, kuma yana karɓar zaɓuɓɓuka iri ɗaya:

- `--max-usage <1-100>`: asusan da amfaninsu ke ƙasa da wannan ƙima suna zuwa farko. Idan babu shi, `auto_max_usage` ne ke aiki; idan kuma babu wannan, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: [ƙa'idar zaɓi](/docs/account-selection#choosing-by-usage). Idan babu shi, `auto_strategy` ne ke aiki; in ba haka ba, `headroom`.
- `--cross-org`: agent ɗin zai iya gudana da asusan wasu ƙungiyoyi ma. Idan babu shi, `cross_org` ne ke yanke hukunci, kuma a kashe yake sai idan ka saita shi.
- `--wait[=<duration>]`: idan babu asusun da ke da sarari, ccam yana jiran asusu na farko ya sake saitawa maimakon ya fita da lamba 75. Yana jira har zuwa awa 5, ko tsawon lokacin da ka bayar bayan `=`, kamar a layi na biyu.

### Duba zaɓin tukuna

```sh
ccam --dry-run agent "…"
```

`--dry-run` yana buga asusun da ccam zai zaɓa da umarnin da zai gudanar, ba tare da ya gudanar da shi ba.

### Gudanar da cikakken shiri a kan wasu asusai

Skill na plugin ɗin ccam `/ccam:agent-driven-development` yana gudanar da shirin aiwatarwa kamar yadda subagent-driven development na superpowers ke yi, wato da mai aiwatarwa ga kowane aiki, bita bayan kowane aiki da bita mai faɗi a ƙarshe, amma yana fara kowanne daga cikinsu da `ccam agent`, don amfanin shirin ya bazu a kan sauran asusanka maimakon na zaman da kansa. Don gyara abin da bita ya gano, yana ci gaba da wannan agent ɗin da `--resume`, don agent ɗin ya riƙe tattaunawarsa. Idan babu asusun da ke da sarari (lambar fita 75), yana yin wannan aikin ɗaya da subagent na zaman da kansa. Ka girka plugin ɗin kamar yadda aka bayyana a [plugin na Claude Code](/docs/install#claude-code-plugin), ko [ka sabunta shi](/docs/skills#3-update-or-remove) idan kana da shi tuni.

### Kallon agents

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` yana nuna agents na awa 24 da suka wuce, da duk wanda har yanzu yana gudana ko da yaushe ya fara, sabbi a farko: asusun, yanayin, lokacin farawa da aikinsa, wato layin farko na aikin da ka bayar, an yanke shi zuwa haruffa 80.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Yanayin su ne:

- `starting`: agent da aka fara da `--pane` yana buɗe Claude Code ɗinsa a cikin pane kuma bai ɗauki aikin ba tukuna.
- `running`: agent yana aiki. Agent a cikin pane na herdr ko terminal na Herdr app yana nuna `pane <id>` bayan yanayin, kamar layin farko a sama.
- `waiting`: asusunsa ya kai iyakar amfani kuma babu wani mai sarari, don haka yana jiran ɗaya ya sake saiti (`--wait`).
- `done`: ya gama.
- `failed`: ya ƙare da kuskure, ko kuma ba a bar asusun da zai ci gaba da shi ba.
- `moved`: asusunsa ya kai iyakar amfani kuma tattaunawar ta ci gaba da wani asusu. Ginshiƙin aikin yana ƙarewa da `→ <account>`, kuma gudun da ke ci gaba layi ne dabam, kamar layin `work` na biyu a sama.
- `stopped`: an katse gudun, ko an kashe `ccam agent` ɗinsa.

`--session <id>` yana iyakance jerin zuwa agents da wannan zaman Claude Code ya fara, ko da yaushe, kuma ana iya bayar da shi fiye da sau ɗaya; `$CLAUDE_CODE_SESSION_ID` shi ne id na zaman da ke gudanar da umarnin. Yana buga `No agents for this session.` idan babu su, kuma ba tare da `--session` ba, `No agents in the last 24 hours.` `--json` yana buga jerin objects (`[]` idan babu su) masu maɓallan `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` da `ended_at` (babu komai yayin da agent ke gudana ko yake jira, ko lokacin da aka kashe shi). `follows` shi ne session id na gudun da wannan ke ci gaba da shi: gudun da ya ci gaba daga gare shi a iyakar amfani, ko wanda `--resume` ya ambata; babu komai ga gudu na farko. `pane` shi ne pane na herdr, ko terminal na Herdr app, na agent da aka fara da `--pane`, kuma babu komai ga kowanne dabam:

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

A cikin Claude Code, plugin ɗin `ccam-agents` yana nuna wannan jerin na wannan zaman a taga a gefen tattaunawar, a matsayin itace tare da subagents na Claude Code da kowane gudu da ke ci gaba da wani a ƙarƙashinsa, da adadin agents da ke gudana a layin matsayi; duba [Agents pane](/docs/install#agents-pane).

## A cikin herdr

[herdr](https://github.com/ogulcancelik/herdr) terminal multiplexer ne don agents na coding, Herdr app kuma desktop app ne don gudanar da su ([Amfani da herdr da Herdr app tare da ccam](/guides/herdr)). Daga zaman Claude Code a cikin pane na herdr ko terminal na Herdr app, `--pane` yana gudanar da agent ɗin a matsayin Claude Code na mu'amala a sabon pane kusa da naka (a Herdr app, terminal na taimako a ƙarƙashin zamanka), don ka kalli yadda yake aiki, ka kuma amsa tambayoyin izininsa:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Pane ɗin yana buɗewa ba tare da ɗaukar focus ba, kuma sidebar na herdr yana ba shi suna `claude · <account> · agent`; ba sai da [plugin ɗin ccam-herdr](/guides/herdr) ba don haka. Ƙarin agents daga zama ɗaya suna jeruwa a ƙarƙashin sabon pane na agent da ke buɗe, don haka naka pane yana ƙunta sau ɗaya kawai. A Herdr app, sidebar yana nuna agent ɗin a matsayin layin taimako mai sunan asusunsa, kuma ka danna layin don kallonsa. Layukan standard error suna ambaton pane ɗin:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Layi na biyu yana bayyana idan agent ya tsaya don tambayar izini, na uku kuma shi ne amsar agent ta ƙarshe. A Herdr app, layuka biyu na farko suna ambaton terminal maimakon pane.

- **Asusun.** ccam yana zaɓar shi kamar yadda [`ccam pick`](/features/pick) ke yi, da zaɓuɓɓuka iri ɗaya kamar na sama, kuma asusun zaman da ya kira shi ma ɗan takara ne. Idan shi ne aka zaɓa, standard error yana cewa `(this session's account)`. Sauran foldoji da aka shiga da asusun Claude ɗaya har yanzu ba sa cikin zaɓi, haka ma sauran ƙungiyoyi sai dai idan ka bayar da `--cross-org`. Ba tare da `--pane` ba, `ccam agent` har yanzu ba ya gudana da asusun da ya kira shi. Agent ɗin yana samun yanayin izini da matakin ƙoƙari na zaman da ya kira shi, ba fiye da haka ba, kamar yadda yake [a ƙasa](#how-it-works).
- **Tambayoyin izini.** Kai ne ke amsa su a pane. Idan agent ya tsaya don ɗaya, herdr yana nuna sanarwar `ccam: agent on <account> needs you`, ccam kuma yana buga `ccam: the agent in pane <pane> is waiting for you`. Herdr app yana yi wa tab na terminal alama da cewa yana buƙatarka maimakon nuna sanarwa. Zaman Claude Code da ya kira agent ɗin ba ya amsawa a madadinka.
- **Tambayoyi game da aikin.** Agent yana gudana ba tare da kayan aikin AskUserQuestion ba, don haka yana rubuta irin wannan tambaya a cikin amsarsa, wadda take komawa ga zaman da ya kira shi a matsayin sakamako. Wannan zaman yana amsawa da `--resume`.
- **Idan ya ƙare.** ccam yana jira har amsar agent ta ƙare, sannan ya kawo ƙarshen Claude Code ɗin agent ɗin; danna Esc a pane don katse agent ɗin ba ƙarshe ba ne, don haka ccam yana ci gaba da jiran amsarsa ta gaba. Pane ɗin yana nan a buɗe kuma yana nuna layi daga ccam game da yadda agent ɗin ya ƙare, sannan amsar agent ta ƙarshe. Output iri ɗaya ne da na ba tare da `--pane` ba, kuma `--json` yana ƙara pane: `{account, session_id, result, is_error, accounts, pane}`. A Herdr app, ccam yana cire terminal ɗin da zarar agent ya amsa, ko ya ci gaba da wani asusu a iyakar amfani, kuma yana barin shi bayan gudun da ya gaza ko aka dakatar, don ka karanta dalili a cikinsa.
- **Ba da ƙarin aiki.** `ccam agent --pane --resume <id> "<follow-up>"` yana sake buɗe tattaunawar a pane ɗaya idan har yana buɗe kuma shell ɗinsa yana kan prompt. Idan ka rufe pane ɗin, ko ka fara wata manhaja dabam a ciki, ccam yana buɗe sabon pane maimakon haka. ccam ba ya rufe pane na herdr idan agent ya ƙare. Ka rufe ɗaya da `herdr pane close <pane>` idan ka gama da shi; ccam yana sarrafa panes da ya buɗe kawai. Herdr app kullum yana buɗe sabon terminal don ba da ƙarin aiki.
- **A iyakar amfani,** tattaunawar tana ci gaba da wani asusu, kamar yadda take yi ba tare da `--pane` ba: a pane ɗaya da zarar shell ɗinsa ya dawo kan prompt, in ba haka ba a sabon pane (kullum sabon terminal a Herdr app). Bayan `--wait` ya jira wani asusu ya sake saiti, tattaunawar kullum tana ci gaba a sabon pane, domin ƙila ka yi amfani da tsohon pane a lokacin.
- **Idan pane ya kasa fara ccam (herdr).** ccam yana fara agent ɗin ta hanyar rubuta wani umarnin `ccam` gajere a shell na pane, don haka dole ne `ccam` ya kasance a `PATH` na wannan shell ɗin. Idan pane bai fara shi ba, ccam yana rufe pane da ya buɗe don wannan gudun (pane da `--resume` ya sake amfani da shi yana nan a buɗe), yana faɗin dalili a standard error, sannan ya gudanar da aikin a bayan fage maimakon haka. Idan ccam ya fara a pane amma herdr bai gane Claude Code ɗin agent ɗin ba, ccam yana dakatar da shi, ya rufe pane, ya kuma fita da `1`. Idan ccam da ke pane ɗin ya gaza kafin Claude Code ya gudana, misali saboda ba a samu `claude` ba, pane ɗin yana nan a buɗe tare da wannan kuskure, ccam kuma yana fita da `1`. Herdr app yana fara ccam da cikakkiyar hanyarsa, ba tare da shell ba, don haka ba sai ccam ya kasance a wani PATH a can ba. Kasawarsa tana ƙarewa ta hanyoyi iri ɗaya: ana cire terminal da bai fara ccam ba ana kuma gudanar da aikin a bayan fage, kuma terminal da ccam ko Claude Code suka gaza a cikinsa yana nan don ka karanta.
- **A wajen herdr da kan Windows.** `--pane` a wajen pane na herdr da terminal na Herdr app yana fita da `2`. A kan Windows yana gudanar da agent a bayan fage yana faɗin hakan a standard error, domin Claude Code a can ba za a iya kawo ƙarshensa ba sai ta kashe shi.

Idan [plugin ɗin ccam](/docs/install#claude-code-plugin) yana nan, skill ɗinsa da `/ccam:agent-driven-development` suna ƙara `--pane` ga agents da suke fara duk lokacin da Claude Code ke gudana a cikin herdr ko Herdr app, kuma suna rufe panes na herdr da suka buɗe da zarar sun gama da su (ccam da kansa yana cire terminal na Herdr app). Idan kana da plugin ɗin tuni, [ka sabunta shi](/docs/skills#3-update-or-remove).

## Yadda yake aiki

1. **Asusun da ya kira shi ba ya cikin zaɓi.** Asusun da aka kira `ccam agent` daga cikinsa (asusun zaman da ccam ya fara, in ba haka ba asusun foldar da `CLAUDE_CONFIG_DIR` ke nunawa, in ba haka ba kuma wanda wannan foldar ke farawa) ba ya taɓa gudanar da agent ɗin, ban da idan an yi amfani da [`--pane`](#in-herdr). Haka ma wata foldar asusu da aka shiga da asusun Claude ɗaya da nasa ba ta gudanar da shi, domin tana raba iyakokinsa. Agent ɗin yana zama a cikin [ƙungiyar](/docs/account-selection#staying-in-one-organization) asusun da ya kira shi, sai dai idan `--cross-org` ya ce wani abu dabam.
2. **Yana zaɓa kamar `ccam pick`.** ccam yana neman amfani kamar yadda [`ccam pick`](/features/pick) ke yi, kuma agents da aka fara cikin minti 2 da juna suna samun asusai daban-daban muddin isassun asusai suna da sarari.
3. **Yana aiki da izinin zaman, ba fiye da haka ba.** A `claude -p` babu wanda ke wurin da zai ba da izinin amfani da kayan aiki (tool), don haka agent ɗin yana samun yanayin izini (permission mode) da matakin ƙoƙari (effort) na zaman da ya kira shi. Idan ka gudanar da shi kai tsaye daga terminal, yanayin tsoho na Claude Code da ƙa'idodin izini da ke cikin saitunanka ne ke aiki. `ccam agent` ba shi da wani zaɓi da ke ba da izini fiye da haka.
4. **A iyakar amfani, tattaunawar tana ci gaba.** Idan asusun agent ɗin ya kai iyakarsa, ccam yana rubuta iyakar kamar yadda [hook na plugin ɗin](/features/usage#the-limit-record) zai yi, sannan ya ci gaba da wannan tattaunawar da asusun da ya fi sarari: Claude Code yana kwafar ta zuwa can (`--resume <file> --fork-session`), da saƙon farko "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." ccam yana gwada kowane asusu sau ɗaya kawai.
5. **ccam yana rubuta kowace tattaunawar agent** a `~/.local/state/ccam/agent/<session id>.json` (tana nan har kwana 30): asusun, foldar, take na aikin, asusun da zaman Claude Code da suka kira shi, yanayinsa, zaman da yake ci gaba da shi (`follows`, idan ya ci gaba daga wani gudu), pane na herdr ko terminal na Herdr app da yake gudana a ciki (`--pane`), da lokacin da ya fara da lokacin da ya ƙare. Yayin da agent ke gudana, `ccam agent` ɗinsa yana riƙe da lock file, `<session id>.lock`, kusa da rikodin; da shi ne `--list` ke bambanta agent da ke gudana da wanda aka kashe, kuma ba ya karanta output na agent. `--resume <id>` yana ci gaba da tattaunawar a foldarta, da asusun da ya gudanar da ita idan har yanzu yana da sarari; in ba haka ba, da wani asusu. [`ccam next --continue`](/features/next) yana barin tattaunawar agents a waje, don haka yana ci gaba da tattaunawarka kamar yadda aka saba.

## Tsaro da yanayi na musamman

- Agent ba zai iya fara nasa agents ba: ccam yana yi masa alama da `CCAM_AGENT=1`, kuma `ccam agent` yana ƙin aiki a cikinsa.
- Duk abin da ya dakatar da `ccam agent` (Ctrl+C, signal, ko Claude Code da ya katse umarnin) yana dakatar da agent ɗin ma. Da `--pane`, hakan yana kawo ƙarshen Claude Code na agent ɗin kuma yana barin pane ko terminal ɗinsa a buɗe.
- Agent ɗin ba ya ganin tattaunawar da ta kira shi; aikinsa kaɗai yake gani.
- Agents da ke gyara fayiloli iri ɗaya a lokaci guda suna rubuta kan aikin juna. Ka ba kowannensu nasa ɓangaren aikin, ko nasa git worktree.
- Idan zaman da ya kira agents ya koma wani asusu ([`auto_switch`](/features/auto-switch)), agents ɗin da ya fara suna tsayawa tare da shi. Tattaunawarsu tana nan: `--resume <id>` yana ci gaba da su.
- `agent` sunan umarni ne, don haka ba za ka iya sa wa sabon asusu suna `agent` ba; asusun da ke da wannan suna tuni kuwa, za ka iya fara shi da `ccam run agent`.

## Masu alaƙa

- [Yadda ccam ke zaɓar asusu](/docs/account-selection)
- [Zaɓar asusu don rubutun umarni](/features/pick)
- [Ci gaba idan an kai iyaka](/features/next)
- [Zaman bayan fage na kowane asusu](/features/agents)
