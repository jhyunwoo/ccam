---
title: "Ci gaba idan an kai iyaka"
description: "Idan asusu ya kai iyakar amfani, ccam next --continue yana kai tattaunawar wani asusu, /ccam:switch yana miƙa ta, --fallback kuma yana maimaita ayyukan -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Idan iyakar amfani ta dakatar da Claude Code, za ka iya jira har ta sake saitawa, ko ka ci gaba nan take da wani daga cikin asusanka. ccam yana ba ka hanyoyi huɗu na ci gaba:

- `ccam next --continue` yana buɗe tattaunawar ƙarshe ta wannan foldar da wani asusu, ko asusan biyu suna raba tarihi ko ba sa raba ([a ƙasa](#continue)). `ccam next` shi kaɗai kuma yana buɗe sabon zama da asusu na gaba.
- A cikin Claude Code, [plugin ɗin ccam](#inside-claude-code) yana sanar da kai idan iyaka ta dakatar da zama, kuma `/ccam:switch` yana miƙa tattaunawar ga wani asusu.
- Idan ka kunna [sauya asusu ta atomatik](/features/auto-switch) (Linux da macOS), ccam ne da kansa ke matsar da zaman mu'amala da Claude Code ya dakatar a iyakarsa.
- Ga rubutun umarni da ke gudanar da `claude -p`, `ccam --fallback` yana sake gudanar da umarnin da wani asusu ([a ƙasa](#run-again-at-the-limit)).

## Amfani

### Sauyawa zuwa asusu na gaba

```sh
ccam next
```

`ccam next` yana fara sabon zaman Claude Code da asusu na gaba: bisa tsarin lambobi, ko kuma bisa tsarin [fifiko](/docs/account-selection#priority) idan `use_priority = true`, shi ne asusu na farko mai shiga bayan wanda ka yi amfani da shi na ƙarshe. ccam yana buga sauyawar kamar haka, `→ <from> → <to>`, a standard error, sannan ya fara Claude Code da sabon asusun kamar yadda `ccam <name>` ke yi. `<from>` shi ne asusun da ka yi amfani da shi na ƙarshe, ko kuma, da `--continue`, asusun da tattaunawar ke cikinsa.

**Kujerun Team da Enterprise.** Zaɓin asusu na atomatik (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` a dashboard, da kuma [`auto_switch`](/features/auto-switch) da zarar ka kunna shi) yana kuma sauyawa tsakanin kujerun ƙungiyar Claude Team ko Enterprise ɗaya, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi.

### Zaɓar asusun da ya fi sarari

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` yana neman amfanin dukan asusai a lokaci ɗaya, kamar yadda `ccam usage` ke yi, sannan ya zaɓi asusun da ya fi sarari a cikin asusan da ke da shiga, ya tsallake asusan da suka kai 100% ([yadda yake zaɓa](/docs/account-selection#choosing-by-usage)). Daga nan layin `→` yana faɗin dalilin zaɓin. Zaɓuɓɓuka biyu suna canza yadda yake jera asusan:

- `--max-usage <1-100>`: asusan da amfaninsu ke ƙasa da wannan ƙima suna zuwa farko; sauran kuma sai idan babu ko ɗaya da ke ƙasa da ita. Idan ba ka ba da zaɓin ba, `auto_max_usage` a `config.toml` ne ke aiki, in ba haka ba 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` yana ɗaukar asusun da ya fi ƙarancin amfanin mako a cikin asusan da amfaninsu na awa 5 bai wuce mafi ƙanƙanta da maki 3 ba; `expiring` yana ɗaukar asusun da tagarsa ta awa 5 za ta fi kowa saurin sake saitawa; `expiring-weekly` yana ɗaukar asusun da makonsa zai fi kowa saurin sake saitawa; `balance` kuma yana ɗaukar wanda ya fi yawan kason mako da ya rage ga kowace rana ([dabaru](/docs/account-selection#choosing-by-usage)). Idan ba ka ba da zaɓin ba, `auto_strategy` ne ke aiki, in ba haka ba `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: yana ba ccam damar zaɓar asusan wata ƙungiya ma. Ba tare da shi ba, ccam yana zama a cikin ƙungiyar asusun da kake barinsa, sai dai idan `cross_org = true` ([ƙungiyoyi](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: idan babu asusun da ke da sarari, ccam yana jiran asusu na farko ya sake saitawa, maimakon ya fita da lamba 75. Yana jira har zuwa awa 5, ko tsawon lokacin da ka bayar (`--wait=2h`). Ƙimar tana zuwa bayan `=`: ccam yana ƙin `--wait 2h` tare da shawarar `--wait takes its value after '=': --wait=2h` ([cikakken bayani](/docs/account-selection#when-no-account-has-room)).

Waɗannan zaɓuɓɓuka huɗu suna aiki ne kawai tare da `--auto`.

### Ci gaba da tattaunawar

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) yana buɗe tattaunawar ƙarshe ta wannan foldar a sabon asusun maimakon sabon zama, ko asusan biyu suna raba tarihi ko ba sa raba. Tare da `--auto`, tattaunawar tana zuwa asusun da ya fi sarari. Sashen [`--continue`](#continue) da ke ƙasa yana bayyana yadda ccam ke nemo tattaunawar da yadda yake kai ta sabon asusun.

`--brief` yana aiki ne kawai tare da `--continue`. Maimakon ci gaba da dukan tattaunawar, sabon asusun yana fara sabuwa daga taƙaitawar da ccam ya rubuta game da ta ƙarshe, don kada ya sake karanta dukan tattaunawar ([`--brief`](#brief)).

### Miƙa zaɓuɓɓuka ga Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` yana fara Claude Code da `--dangerously-skip-permissions`, kamar da ka ba da wannan zaɓin bayan `--`. Ba kamar `ccam <name>` ba, wanda ke miƙa duk abin da ke bayan sunan, `ccam next` yana karanta arguments ɗinsa da kansa. Shi ya sa sauran zaɓuɓɓukan Claude Code, kamar `--model`, suke zuwa bayan `--`, kuma ccam yana miƙa su ga `claude` ba tare da canji ba; da `--continue`, arguments na `--resume` suna zuwa kafin su. Idan babu `--`, ccam yana tsayawa da `ccam: unknown flag: --model`.

### Duba zaɓin tukuna

```sh
ccam --dry-run next --auto
```

`--dry-run` yana buga `→ <from> → <to>` da layin umarnin da ccam zai gudanar, ba tare da ya fara Claude Code ko ya rubuta farawa ba, don haka juyin bi da bi ba ya matsawa gaba. Idan ka haɗa da `--continue`, yana kuma faɗin tattaunawar da zai ci gaba da ita:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Yadda yake aiki

Kowace farawa ta ccam tana rubuta lokacinta a `~/.local/state/ccam/last-used/<name>`, kuma `ccam next` yana karanta waɗannan fayiloli don sanin asusun da ka yi amfani da shi na ƙarshe.

1. ccam yana lissafa asusan da ke da shiga mai aiki: shigar Claude a `.credentials.json`, ko a Keychain a macOS, wadda ba ta ƙare gaba ɗaya ba, kuma Claude Code bai share ta ba. Asusan da ke amfani da API key ba su da iyakokin tsarin biyan kuɗi, don haka ccam ba ya taɓa zaɓar su.
2. Ba tare da `--auto` ba, ccam yana bin asusai bi da bi: yana farawa bayan asusun da ka yi amfani da shi na ƙarshe, ya ɗauki asusu na gaba mai shiga bisa tsarin lambobi; idan `use_priority = true`, bisa tsarin fifiko, sannan bisa lambobi. Da `--continue`, yana farawa daga asusun da ke riƙe da tattaunawar, kuma yana zama a cikin ƙungiyarsa, sai dai idan `cross_org = true`.
3. Da `--auto`, ccam yana neman amfanin dukan asusai a lokaci ɗaya, kamar yadda `ccam usage` ke yi, sannan ya ɗauki wanda ya fi sarari; idan `use_priority = true`, asusan da suka fi ƙarancin lambar fifiko kuma suke da sarari ne kawai ake la'akari da su. Yana barin asusan da suka kai 100%, asusan wata ƙungiya (sai da `--cross-org`), da foldojin da aka shiga da asusun Claude ɗin da kake barinsa.
4. Sannan ccam yana fara asusun da ya zaɓa daidai kamar yadda `ccam <name>` zai yi: yana duba mahaɗan asusun, ya aiwatar da rabawar MCP, ya rubuta zaman, sannan ya maye gurbin kansa da Claude Code ([Sauya asusai](/features/launch)).

[Yadda ccam ke zaɓar asusu](/docs/account-selection) yana bayyana ƙa'idodin biyu mataki-mataki, tare da saitunan da ke canza su (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`), da abin da ke faruwa idan babu asusun da ke da sarari: ccam yana fita da lamba 75, ko kuma, da `--wait`, yana jiran sake saiti na farko.

### --continue

1. ccam yana neman tattaunawar ƙarshe ta wannan foldar a kowane asusu: daga cikin fayilolin `<session>.jsonl` da ke `projects/<folder>/`, yana ɗaukar wanda ke da prompt ko amsa mafi sabo (sunan foldar shi ne foldar aiki bayan an warware mahaɗai, inda kowace alama da ba harafi ko lamba ba ta koma `-`, kamar yadda Claude Code ke sanya suna). Yana tsallake zaman da ba su da ko ɗaya, kamar zaman da ya gudanar da `/mcp`, `/usage` ko `/status` kawai, ko fayil mara komai. Idan wani zama ya bar bayani (saboda iyakar amfani ko `/ccam:switch`, duba ƙasa), kuma babu tattaunawar da ke da prompt ko amsa fiye da minti 2 bayan bayanin, ccam yana amfani da ainihin wannan zaman; layukan da Claude Code ke rubutawa a `/exit` ba sa ƙirguwa.
2. Asusun da tattaunawar ke cikinsa shi ne asusun da kake barinsa, kuma ccam yana zaɓar sabon asusun kamar yadda aka bayyana a sama, a cikin ƙungiya ɗaya, sai dai idan `cross_org = true` (ko `--cross-org` tare da `--auto`). Idan asusai da dama suna raba wannan tarihin, ccam yana ɗaukar tattaunawar a matsayin ta asusun da `.claude.json` ɗinsa ya nuna cewa shi ne ya gudanar da ita na ƙarshe (`lastSessionId`); in ba haka ba, ta asusun da aka yi amfani da shi na ƙarshe.
3. Idan sabon asusun yana raba wannan tarihin (foldar rukuni ɗaya), ccam yana fara `claude --resume <session id>`, wato ainihin wannan tattaunawar (`--continue` zai buɗe duk wadda ta fi sabo a foldar).
4. In ba haka ba, yana fara `claude --resume <the conversation's file> --fork-session`: Claude Code yana kwafar dukan tattaunawar zuwa tarihin sabon asusun, da sabon session ID, kuma ta asali tana nan yadda take. Daga nan, `--continue` na sabon asusun yana samun ta.
5. Sai dai idan ka ba da `--agent` bayan `--`, ccam yana kuma miƙa agent ɗin da tattaunawar ke gudana a ƙarƙashinsa: saitin `agent` na `.claude/settings.local.json` ko `.claude/settings.json` na foldar, ko na `settings.json` na asusun; in ba haka ba, agent ɗin da layin `agent-setting` na ƙarshe a tattaunawar ya ambata. Claude Code ba ya dawo da agent ɗin idan ya kwafi tattaunawa (mataki na 4), kuma da zai ci gaba da agent ɗinsa na tsoho, mai dukan kayan aiki. Idan sabon asusun ba ya raba agents, plugins da saitunan tsohon (foldojin `agents` da `plugins` iri ɗaya, da `settings.json` iri ɗaya, ta rukuni), ccam yana ƙara layi bayan wanda ke magana kan sauyawar: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam yana faɗin girman tattaunawar, domin sabon asusun yana sake karanta dukanta da amsarsa ta farko. Ba a taɓa raba prompt caches tsakanin ƙungiyoyi ba, kuma kowane tsarin kai ƙungiya ce a kanta, don haka idan asusan biyu na ƙungiyoyi daban-daban ne, ccam yana ƙara `prompt caches are not shared between organizations, so the first reply reads it all again`. Idan tsohon asusun ya shiga sabobin MCP da sabon bai shiga ba, ccam yana ambaton su: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Idan rukuni yana raba `history`, ba a buƙatar kwafi: tattaunawa ɗaya ce kawai, kuma asusan suna raba checkpoints ɗin da `/rewind` ke dawo da lambar tushe daga cikinsu (`file-history/`).

### --brief

`--continue` yana ci gaba da dukan tattaunawar, kuma sabon asusun yana sake karanta dukanta da amsarsa ta farko. `ccam next --continue --brief` kuwa yana fara sabuwar tattaunawa, daga taƙaitawar da ccam ke rubutawa game da tsohuwar ba tare da ya tambayi wani model ba:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Taƙaitawar tana ɗauke da waɗannan, a wannan tsari, kuma sai inda akwai abin faɗi:

1. taken tattaunawar;
2. hanyar transcript ɗinta, don Claude ya bincika idan yana buƙatar wani ƙarin bayani;
3. buƙatarka ta farko, idan buƙatunka sun fi huɗu;
4. taƙaitawar da Claude Code ya rubuta a karo na ƙarshe da ya matse (compact) tattaunawar;
5. buƙatunka huɗu na ƙarshe, tare da umarnin `!` da slash commands kamar yadda ka rubuta su;
6. amsar Claude ta ƙarshe;
7. jerin ayyuka (todo list);
8. fayil 10 na ƙarshe da Claude ya canza;
9. `git status --short --branch` na foldar, har zuwa harafi 800.

Jerin ayyukan yana riƙe abu 10 a mafi yawa: ccam yana fara cire abubuwan da aka kammala, sannan matakan da suka fi nisa a gaba, don matakin yanzu da waɗanda ke biye da shi su rage. ccam yana yanke dogayen sassa a tsakiya, kuma dukan taƙaitawar ba ta kai harafi 16,000 ba.

ccam yana ajiye ta a `~/.local/state/ccam/brief/<session>.md`, fayil ɗin da kai kaɗai za ka iya karantawa, kuma `--brief` na gaba yana goge duk taƙaitawar da ta wuce kwana 7. Claude Code yana farawa da prompt ɗaya, kuma yana haɗa fayil ɗin da prompt ɗin ya ambata: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Prompt da ka bayar bayan `--` yana maye gurbin jimla ta ƙarshe (`Then: <your prompt>`), sauran zaɓuɓɓukanka da ke bayan `--` kuma suna biye da shi.

Claude Code yana kawo ƙarshen ambato (mention) a `"`, kuma yana yanke shi a `#`. Don haka idan hanyar taƙaitawar tana da ɗaya daga cikinsu, ccam yana ambaton fayil ɗin da hanyarsa ta dangi daga foldar aiki. Idan wannan hanyar ma tana da ɗaya, prompt ɗin yana faɗin sunan fayil ɗin ne kawai, sai Claude ya karanta shi da kayan aikinsa na Read, wanda ke fara neman izini domin fayil ɗin yana wajen foldojin aiki (a gudun `-p` a yanayin Manual, Claude Code yana ƙin karantawar, Claude kuma yana ci gaba ba tare da taƙaitawar ba).

`ccam --dry-run next --continue --brief` yana buga taƙaitawar, ba ya ajiye komai. Tsohuwar tattaunawar tana nan yadda take, sabuwar kuma ba ta san komai ba sai abin da taƙaitawar ta faɗa, don haka ka yi amfani da `--brief` idan aikin ya fi muhimmanci fiye da kowane ƙaramin bayani na yadda ka kai inda kake. Ba tare da `--continue` ba, ccam yana tsayawa da `--brief works with --continue`; idan bai iya karanta tattaunawar ba, ko bai sami abin da zai taƙaita a cikinta ba, yana tsayawa ya faɗa maka cewa `ccam next --continue` ba tare da `--brief` ba yana ci gaba da ita gaba ɗaya. [Relay](#relay) da [`auto_switch`](#auto-switch) kullum suna ci gaba da dukan tattaunawar. Zaɓin `--brief` na Claude Code kansa yana zuwa bayan `--`, kamar sauran zaɓuɓɓukansa.

## A cikin Claude Code

[Plugin ɗin ccam](/docs/install#claude-code-plugin) yana ƙara hooks biyu (Claude Code 2.1.78 ko sabo):

- Idan amsar Claude ta tsaya a iyakar amfani, yana rubuta bayani game da tattaunawar, sannan ya nuna sanarwar desktop a terminals da ke tallafa mata (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Yana gane kowane saƙo da Claude Code ke ɗauka a matsayin iyakar amfani: iyakokin awa 5, na mako, na gama-gari da na model (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` don kason wani model), credits na amfani da iyakokin kashe kuɗi, da ƙungiyar da ta dakatar da asusun.

  Idan Claude Code ya rubuta buƙatar da aka ƙi a cikin tattaunawar, hook ɗin yana kuma rubuta cewa tagar ta cika har zuwa sake saitinta ([rikodin iyaka](/features/usage#the-limit-record)), sai dai idan ƙungiya ce ta saita dakatarwar, domin admins ɗinta za su iya ɗage ta a kowane lokaci. Takaita gudu na ɗan lokaci daga sabar (throttle) ko iyakar buƙatun API key ba iyakar amfani ba ne, don haka hook ɗin ba ya taɓa su; haka ma zaman da babu mai kula da su (gudun `-p` da zaman bayan fage). Idan subagent ko agent na workflow ya tsaya a iyakar amfani, ana ɗaukar hakan a matsayin dakatarwar zamansa, ko da babbar tattaunawar tana jiran sa ne kawai: Claude Code yana rubuta buƙatar da aka ƙi a fayil ɗin agent ɗin a foldar `subagents` ta zaman, kuma hook ɗin yana karanta ta daga can. Idan agents da dama suka tsaya a lokaci ɗaya, zaman yana samun bayani ɗaya da sanarwa ɗaya kawai.

  Claude Code 2.1.234 ko sabo kuma yana jira a cikin zaman, ya ci gaba da kansa bayan iyakar awa 5 ta sake saitawa; sanarwar tana ba ka zaɓin sauyawa maimakon haka, kuma idan [`auto_switch`](/features/auto-switch) yana kunne (Linux da macOS), ccam yana sauyawa a madadinka idan wani asusu yana da sarari. Idan babu wani asusun da zai iya karɓar aikin, saboda babu wani asusu a wannan ƙungiyar Team ko Enterprise ɗin, ko babu wani tsarin kai (idan `cross_org` yana kunne, kowane asusun Claude dabam zai iya), sanarwar tana ƙarewa da `You have no other personal plans, so ccam cannot move this conversation.` ko `You have no other accounts in Acme, so ccam cannot move this conversation.` maimakon haka.
- `/ccam:switch [account]` yana rubuta bayani game da tattaunawar, sannan ya kammala amsar kafin a aika kowace buƙata: ka rubuta `/exit`, sannan ka gudanar da `ccam next --continue` don ci gaba da ita a asusun da ka ambata (ko a na gaba). A zaman da babu tattaunawa a cikinsa tukuna, yana cewa babu abin da za a ci gaba da shi. Sai abin da kai ka rubuta ne ke gudanar da shi: daga plugin 0.3.2, Claude ba zai iya gudanar da `/ccam:switch` ba, kuma aikin da Claude ya tsara lokacinsa (CronCreate, ScheduleWakeup ko `.claude/scheduled_tasks.json`) yana miƙa shi ga Claude a matsayin rubutu kawai.

  Idan asusun da ka ambata yana wajen ƙungiyar tattaunawar (kujerar wata ƙungiyar Team ko Enterprise dabam, tsarin kai a madadin kujera ko akasin haka, ko asusun API key a kowane ɓangare), `ccam next --continue` yana fara tambayarka, ko me `cross_org` ya ce: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Yana yin irin wannan tambayar kafin ya ɗauki asusun da shi kansa ya zaɓa idan ba ka ambaci ko ɗaya ba, wanda `cross_org = true` ke ba shi damar ɗauka daga wata ƙungiya: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. `y` ko `yes` ne kawai ke matsar da ita; a Linux da macOS, ccam yana fara watsar da maɓallan da aka danna kafin tambayar. Duk wata amsa dabam, ko rashin terminal da za a yi tambayar a kai, yana barin tattaunawar da bayanin a inda suke: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (idan ccam ne ya zaɓi asusun, `ccam next --continue` yana sake zaɓa). Kamar a zaɓuɓɓukan atomatik, asusun da ccam bai iya gane ƙungiyarsa ba yana dacewa da kowace ƙungiya.

Bayanin yana zama a `~/.local/state/ccam/handoff/<account>/<session>.json`, fayil ɗaya ga kowane zama, don haka zama biyu na asusu ɗaya ba sa taɓa rubuta kan bayanin juna. ccam yana riƙe shi na awa 12, kuma yana amfani da shi sau ɗaya, lokacin da zama na gaba ke shirin farawa; farawar da ta gaza tana barin sa don ƙoƙari na gaba. Bayanin na foldar da zaman ya fara a cikinta ne, ko bayan `cd` a cikin shell na Claude Code. `ccam rename` yana sabunta sunayen da ke cikinsa; idan an cire asusun da ya ambata tun daga lokacin, ccam yana faɗin haka, sannan ya zaɓa kamar yadda ya saba.

### Relay

Da `relay = true` a saman `config.toml`, ccam yana ci gaba da gudana tare da zaman mu'amala maimakon ya maye gurbin kansa da Claude Code, kuma bayan `/ccam:switch` yana ci gaba da tattaunawar wannan zaman da kansa (ba ya aiki da bayanin da wani zama dabam ya bari): hook ɗin yana rufe Claude Code, sannan ccam ya gudanar da `ccam next --continue` da bayanin wannan zaman. Idan ba ka ambaci asusu ba, yana ɗaukar wanda ya fi sarari bisa la'akari da model ɗin tattaunawar; idan kuma asusun da ya zaɓa na wata ƙungiya ne (abin da `cross_org = true` ke ba da dama), yana yin tambayar da ke sama kafin ya matsar da tattaunawar zuwa can. A Windows, hook ɗin ba zai iya rufe Claude Code ba: ka rubuta `/exit`, sai ccam ya ci gaba da tattaunawar. Haka kuma hook ɗin ba ya rufe shi idan asusun yana wajen ƙungiyar tattaunawar: yana cewa `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, kuma ccam yana yin tambayar da ke sama da zarar ka rubuta `/exit`. Wannan yana buƙatar process ɗaya na ccam mai jira ga kowane zama, shi ya sa yake a kashe ta tsohuwa.

Zaman da relay ya miƙa yana riƙe abubuwan da ci gaba da tattaunawa (resume) ba ya dawo da su: zaɓuɓɓuka kamar `--add-dir`, `--mcp-config`, jerin kayan aiki (tool lists), `--settings`, `--plugin-dir` da zaɓuɓɓukan system prompt, yanayin izini na tattaunawar, matakin ƙoƙari na zaman, da agent ɗin da tattaunawar ke gudana a ƙarƙashinsa (duba [`--continue`](#continue)). Claude Code kansa yana dawo da `--model` da `--name` daga tattaunawar. Duk wani abu dabam (`--worktree`, `--debug`, `--remote-control`, zaɓuɓɓukan da ccam bai sani ba), ccam yana ambaton sa a `ccam: not carried over: …`. Sauyawar ba ta taɓa yin tambayar tarihin da aka raba ba, kuma ccam yana watsar da abin da ka rubuta yayin da take gudana; tambaya ɗaya tilo da take yi ita ce wadda ke zuwa kafin asusun wata ƙungiya.

Relay yana ci gaba da tattaunawar ne kawai idan Claude Code ya rufe kamar yadda `/ccam:switch` ya nema. Ba ya yin haka idan kai ka fara rubuta `/exit`, ko ka danna Ctrl+C yayin da Claude Code ke rufewa, ko ccam ya sami hangup ko wani signal, ko kuma terminal ɗin ya rufe. A irin wannan yanayi bayanin yana nan, kuma `ccam next --continue` zai ci gaba da tattaunawar daga baya. Zaman da aka fara ƙarƙashin relay na tsohuwar sigar ccam, ko zaman da babu mai kula da shi (gudun `-p` da zaman bayan fage), hook ɗin ba ya rufe shi; maimakon haka yana samun saƙon `/exit`. `claude remote-control` yana gudana ba tare da relay ba.

### `auto_switch`

Da `auto_switch = true` a saman `config.toml` (Linux da macOS), ccam yana yin sauyawar da kansa idan Claude Code ya dakatar da zaman mu'amala a iyakar amfani, kuma wani asusu irin nasa yana da sarari: hook na plugin ɗin yana rufe Claude Code, sannan ccam ya ci gaba da tattaunawar a can kamar yadda [relay](#relay) ke yi bayan `/ccam:switch`. A kashe yake ta tsohuwa, kuma na gwaji ne; kunna shi zai iya saɓa wa [sharuɗɗan tsarinka](/features/auto-switch#anthropic-s-terms). [Sauya asusu ta atomatik](/features/auto-switch) yana bayyana yadda ake kunna shi, lokacin da yake matsar da zama, abin da sauyawa ke jawowa, abin da ba ya taɓa yi, da abin da sharuɗɗan Anthropic ke cewa.

## Sake gudanarwa a iyaka

`ccam next` na zaman mu'amala ne da ya tsaya. Gudun da ba na mu'amala ba, kamar `claude -p` a rubutun umarni ko a aikin da aka tsara lokacinsa, ba zai iya jiranka ba, don haka `--fallback` kafin sunan asusun yana ba ccam damar sauyawa a madadinsa:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Idan babu sunan asusu, kamar a layi na biyu, yunƙuri na farko yana gudana da asusun foldar ko asusun tsoho. `ccam run --fallback work` cikakken nau'in `ccam --fallback work` ne.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` yana aiki ne kawai tare da `-p` ko `--print`; in ba haka ba, ccam yana tsayawa ya nuna maka `ccam next --auto --continue`.
2. ccam yana karanta standard input da aka tura ta bututu (pipe) sau ɗaya, har zuwa 10 MiB, sannan ya ba kowane yunƙuri shi. Kamar Claude Code, ccam yana jira daƙiƙa 3 a mafi yawa kafin input ɗin ya fara zuwa (sai dai da `--input-format stream-json`); idan bututun ya kasance a buɗe amma bai aika komai ba, gudun ba ya samun input, kuma ccam yana faɗin haka a standard error.
3. ccam yana fara `claude` a matsayin child process maimakon `exec`. Yana riƙe standard output ɗinsa, amma yana miƙa standard error kamar yadda yake zuwa.
4. Idan `claude` ya fita da 0, ko ya gaza saboda wani dalili dabam, ccam yana miƙa output ɗin da ya riƙe da lambar fitar ba tare da canji ba. Haka ma gudun da signal ya dakatar (lambar fita sama da 128): an nemi ya tsaya ne, don haka ccam ba ya sake gudanar da shi.
5. Gazawa tana ƙirguwa a matsayin iyakar amfani idan saƙon Claude Code ya faɗi haka (kowane daga cikin saƙonnin iyakar amfani da [hook ɗin](#inside-claude-code) ya sani, har cikin output na `--output-format json` ko `stream-json`), ko idan amfanin asusun ya nuna tagarsa ta awa 5, ta mako ko ta `--model` a 100% (har da rikodin iyaka).
6. Sannan ccam yana watsar da output na wannan yunƙurin, ya gudanar da wannan umarnin da wani asusu mai shiga: wanda `--auto` zai zaɓa ([yadda yake zaɓa](/docs/account-selection#choosing-by-usage)), sannan asusan da ba a iya neman amfaninsu ba, bisa tsarin lambobi (da fifiko tukuna idan `use_priority = true`). Yana tsallake asusan da suka kai 100%, ba ya taɓa gwada asusan da ke da shigar API key, kuma yana gwada kowane asusu sau ɗaya a mafi yawa.
7. Idan akwai `-c`, `--continue`, `-r` ko `--resume` a cikin arguments, asusan da ke rukunin tarihi ɗaya kaɗai ccam yake gwadawa, don a iya samun tattaunawar.
8. Asusan ƙungiya ɗaya kaɗai ccam yake gwadawa, kamar da `--auto` (`cross_org = true` yana ɗage wannan ƙa'idar).

ccam yana zaɓar asusu na gaba bisa ƙa'idodi iri ɗaya da na `--auto` (`auto_max_usage`, `auto_strategy`, tagar `--model`). Idan babu sauran asusu, ccam yana buga output na yunƙurin ƙarshe, ya faɗi cewa babu asusu mai shiga da ke da sauran sarari, sannan ya fita da lamba 75. Da `--wait` kafin sunan asusun (`ccam --fallback --wait=2h work -p …`), maimakon haka yana jiran asusu na farko ya sake saitawa, sannan zai iya sake gwada kowane asusu; kullum yana fara jira aƙalla sau ɗaya, don kada ya sake gudanar da asusun da ya kai iyakarsa yanzu-yanzu nan take. Tsawon lokacin yana iyakance jimillar lokacin jira na gudun, ba kowane jira ɗaya ba. Idan aka raba ƙimar da tazara (`--wait 30m`), ccam yana ƙin sa da shawara iri ɗaya da ta `ccam next`. `--` a gaban arguments na Claude Code yana aiki kamar a kowace farawa (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` yana buga umarnin yunƙuri na farko.

ccam ba ya sauya zaman mu'amala da kansa sai idan ka kunna [`auto_switch`](/features/auto-switch). Da `ccam statusline install`, layin matsayi yana ƙara `→ ccam next --auto --continue` da zarar amfanin awa 5 ko na mako ya kai 90%, sai dai idan yana naɗe umarnin layin matsayi naka ([Amfanin kowane asusu](/features/usage)).

## Tsaro da yanayi na musamman

- ccam ba ya taɓa zaɓar asusan da ba su da shiga. Idan babu wani asusu mai shiga, `ccam next` shi kaɗai yana tsayawa da `no logged-in account other than <name>`.
- Da `--continue`, idan babu tattaunawa a foldar: `no account has a conversation in <folder> to continue`.
- Da `--auto`, idan ƙa'idar ƙungiya ba ta bar ko asusu ɗaya ba: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Da `--auto`, idan babu asusu mai shiga: `no logged-in account to pick`. Idan kowane asusu ya cika, ko ba a san amfaninsa ba: `` no account with known usage and headroom (see `ccam usage`) ``. Dukansu suna ƙarewa da lambar fita 75.
- `--max-usage`, `--strategy`, `--wait` da `--cross-org` suna aiki ne kawai da `--auto`, kuma ccam yana ƙin ƙimar da ke wajen 1-100 ko dabarar da bai sani ba.
- Kwafi (fork) yana kwafar tattaunawar ne kawai, ba sauran yanayin asusun ba: checkpoints na `file-history/` na asusun asali ba sa zuwa tare, sai idan ana raba tarihi.
- `--auto` yana yin buƙatun network ko da da `--dry-run`. Karantawa kawai yake yi, ba ya taɓa rubuta fayilolin token.
- Asusun da aka zaɓa yana farawa kamar yadda `ccam <name>` ke yi, don haka dubawa iri ɗaya suna aiki, har da gargaɗin da ke bayyana idan wani zaman Claude Code mai raba tarihi ɗaya yana gudana tuni a wannan foldar.
- ccam yana rubuta `last-used` ne kawai idan Claude Code ya fara da gaske. `--dry-run` ba ya taɓa shi, saboda haka dry run ba ya matsar da juyin bi da bi gaba.
- `--fallback` yana riƙe standard output har sai yunƙuri ya ƙare, don haka output mai gudana kamar `--output-format stream-json` yana isowa gaba ɗaya a ƙarshe. Client da ke tura input na `stream-json` kaɗan-kaɗan, yana jiran amsoshi kafin ya aika ƙari, ba zai iya amfani da `--fallback` ba. Fayilolin da yunƙurin farko ya canza kafin ya kai iyaka suna nan a canje; yunƙuri na gaba yana sake fara prompt ɗin daga farko.

## Masu alaƙa

- [Yadda ccam ke zaɓar asusu](/docs/account-selection)
- [Sauya asusu ta atomatik](/features/auto-switch)
- [Amfanin kowane asusu](/features/usage)
- [Rabawa tsakanin asusai](/features/share)
- [Abin da za ka yi idan Claude Code ya kai iyakar amfaninsa](/guides/usage-limit-workflow)
