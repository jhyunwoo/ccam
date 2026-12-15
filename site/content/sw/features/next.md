---
title: "Kuendelea kikomo kikifikiwa"
description: "Akaunti ikifikia kikomo cha matumizi, ccam next --continue huhamisha mazungumzo kwa akaunti nyingine, /ccam:switch huyakabidhi na --fallback hurudia kazi za -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Kikomo cha matumizi kinaposimamisha Claude Code, unaweza kusubiri hadi kianze upya, au kuendelea papo hapo kama akaunti yako nyingine. ccam inakupa njia nne za kuendelea:

- `ccam next --continue` hufungua mazungumzo ya mwisho ya folda hii kwenye akaunti nyingine, iwe akaunti hizo mbili zinashiriki historia au la ([tazama hapa chini](#continue)). `ccam next` peke yake hufungua kipindi kipya kwa akaunti inayofuata.
- Ndani ya Claude Code, [plugin ya ccam](#inside-claude-code) hukujulisha kikomo kinaposimamisha kipindi, na `/ccam:switch` hukabidhi mazungumzo kwa akaunti nyingine.
- [Kubadili akaunti kiotomatiki](/features/auto-switch) kukiwa kumewashwa (Linux na macOS), ccam yenyewe huhamisha kipindi shirikishi ambacho Claude Code imekisimamisha kwenye kikomo chake.
- Kwa script zinazoendesha `claude -p`, `ccam --fallback` huendesha amri tena kama akaunti nyingine ([tazama hapa chini](#run-again-at-the-limit)).

## Jinsi ya kutumia

### Kubadili kwenda akaunti inayofuata

```sh
ccam next
```

`ccam next` huanzisha kipindi kipya cha Claude Code kwenye akaunti inayofuata, yaani akaunti iliyoingia inayofuata ile uliyotumia mwisho, kwa mpangilio wa namba, au kwa mpangilio wa [kipaumbele](/docs/account-selection#priority) wakati `use_priority = true`. ccam huchapisha ubadilishaji huo kama `→ <from> → <to>` kwenye standard error, kisha huanzisha Claude Code kama akaunti mpya kwa njia ile ile ya `ccam <name>`. `<from>` ni akaunti uliyotumia mwisho, au, kwa `--continue`, akaunti yenye mazungumzo hayo.

**Viti vya Team na Enterprise.** Akaunti zinapochaguliwa kiotomatiki (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kitufe `n` cha dashibodi na, ukishaiwasha, [`auto_switch`](/features/auto-switch)), ccam hubadili pia kati ya viti vya shirika lile lile la Claude Team au Enterprise, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.

### Kuchagua akaunti yenye nafasi kubwa zaidi

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` hukagua matumizi ya akaunti zote kwa wakati mmoja, kama `ccam usage` inavyofanya, na huchagua akaunti iliyoingia yenye nafasi kubwa zaidi, ikiruka akaunti zilizofikia 100% ([jinsi inavyochagua](/docs/account-selection#choosing-by-usage)). Hapo mstari wa `→` hutaja pia sababu ya uchaguzi. Chaguo mbili hubadilisha jinsi akaunti zinavyopangwa:

- `--max-usage <1-100>`: akaunti zilizo chini ya kiwango hiki cha matumizi hutangulia, na nyingine huchukuliwa tu ikiwa hakuna iliyo chini yake. Bila chaguo hili, `auto_max_usage` katika `config.toml` hutumika, la sivyo 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` huchukua akaunti yenye matumizi madogo zaidi ya wiki kati ya zile zilizo ndani ya pointi 3 kutoka matumizi ya chini kabisa ya saa 5; `expiring` huchukua akaunti ambayo dirisha lake la saa 5 litaanza upya mapema zaidi; `expiring-weekly` huchukua akaunti ambayo wiki yake itaanza upya mapema zaidi; na `balance` huchukua ile iliyobakiwa na kiwango kikubwa zaidi cha wiki kwa kila siku ([mikakati](/docs/account-selection#choosing-by-usage)). Bila chaguo hili, `auto_strategy` hutumika, la sivyo `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: chagua pia akaunti za shirika jingine. Bila chaguo hili, ccam hubaki ndani ya shirika la akaunti unayoiacha, isipokuwa `cross_org = true` ([mashirika](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: ikiwa hakuna akaunti yenye nafasi, subiri hadi ya kwanza ianze upya badala ya kutoka kwa msimbo 75. ccam husubiri hadi saa 5, au kwa muda unaoutoa (`--wait=2h`). Thamani huandikwa baada ya `=`: `--wait 2h` hukataliwa pamoja na kidokezo `--wait takes its value after '=': --wait=2h` ([maelezo zaidi](/docs/account-selection#when-no-account-has-room)).

Chaguo hizi nne hutumika pamoja na `--auto` pekee.

### Kuendeleza mazungumzo

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) hufungua mazungumzo ya mwisho ya folda hii kwenye akaunti mpya badala ya kipindi kipya, iwe akaunti hizo mbili zinashiriki historia au la. Pamoja na `--auto`, mazungumzo huenda kwenye akaunti yenye nafasi kubwa zaidi. Sehemu ya [`--continue`](#continue) hapa chini inaeleza jinsi ccam inavyoyapata mazungumzo na kuyahamisha.

`--brief` hutumika pamoja na `--continue` pekee. Badala ya kuendeleza mazungumzo yote, akaunti mpya huanza mazungumzo mapya kwa kutumia muhtasari ambao ccam huandika kuhusu yale ya mwisho, na kwa njia hiyo haihitaji kusoma tena mazungumzo yote ([`--brief`](#brief)).

### Kupitisha chaguo kwa Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` huanzisha Claude Code kwa `--dangerously-skip-permissions`, kana kwamba umetoa chaguo hilo baada ya `--`. Tofauti na `ccam <name>`, ambayo hupitisha kila kitu kinachofuata jina, `ccam next` husoma hoja zake yenyewe. Hivyo chaguo nyingine za Claude Code, kama `--model`, huwekwa baada ya `--`, na ccam huzipitisha kwa `claude` bila kuzibadilisha; kwa `--continue`, hoja za `--resume` hutangulia. Bila `--`, ccam husimama kwa `ccam: unknown flag: --model`.

### Kuona akaunti itakayochaguliwa

```sh
ccam --dry-run next --auto
```

`--dry-run` huchapisha `→ <from> → <to>` na mstari wa amri ambao ccam ingeendesha, bila kuanzisha Claude Code wala kurekodi uanzishaji, hivyo zamu haisogei. Ukiongeza `--continue`, pia husema ingeendeleza mazungumzo yapi:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Jinsi inavyofanya kazi

Kila uanzishaji kupitia ccam huandika muda wake katika `~/.local/state/ccam/last-used/<name>`, na `ccam next` husoma faili hizi ili kujua akaunti uliyotumia mwisho.

1. ccam huorodhesha akaunti zenye taarifa halali za kuingia: taarifa za kuingia za Claude katika `.credentials.json`, au kwenye macOS katika Keychain, ambazo hazijaisha muda kabisa wala hazijafutwa na Claude Code. Akaunti zinazotumia ufunguo wa API hazina vikomo vya mpango na hazichaguliwi kamwe.
2. Bila `--auto`, ccam huchagua kwa zamu: huanzia baada ya akaunti uliyotumia mwisho na huchukua akaunti iliyoingia inayofuata kwa mpangilio wa namba; kukiwa na `use_priority = true`, kwa mpangilio wa kipaumbele, kisha kwa namba. Kwa `--continue`, huanzia kwenye akaunti yenye mazungumzo na hubaki ndani ya shirika lake, isipokuwa `cross_org = true`.
3. Kwa `--auto`, ccam hukagua matumizi ya akaunti zote kwa wakati mmoja, kama `ccam usage` inavyofanya, na huchukua ile yenye nafasi kubwa zaidi; kukiwa na `use_priority = true`, ni akaunti zenye namba ya chini zaidi ya kipaumbele ambazo bado zina nafasi tu ndizo huzingatiwa. Akaunti zilizofikia 100%, akaunti za shirika jingine (isipokuwa kwa `--cross-org`) na folda zilizoingia kwenye akaunti ile ile ya Claude huachwa nje.
4. Kisha ccam huanzisha akaunti iliyochaguliwa sawasawa na `ccam <name>`: hukagua viungo vya akaunti, hutumia mipangilio ya kushiriki seva za MCP, husajili kipindi na hujibadilisha kuwa Claude Code ([Kubadili akaunti](/features/launch)).

[Jinsi ccam inavyochagua akaunti](/docs/account-selection) hueleza kanuni zote mbili hatua kwa hatua, pamoja na mipangilio inayozibadilisha (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) na kinachotokea pale hakuna akaunti yenye nafasi: ccam hutoka kwa msimbo 75, au, kwa `--wait`, husubiri dirisha la kwanza lianze upya.

### --continue

1. ccam hutafuta mazungumzo ya mwisho ya folda hii katika kila akaunti. Kati ya faili za `<session>.jsonl` zilizo katika `projects/<folder>/` (jina la folda ni folda ya kazi baada ya viungo kufuatwa, kila alama isiyo herufi wala tarakimu ikigeuzwa kuwa `-`, jinsi Claude Code inavyoipa jina), huchagua ile yenye prompt au jibu la karibuni zaidi. Vipindi visivyo na prompt wala jibu, kama kipindi kilichoendesha `/mcp`, `/usage` au `/status` tu, au faili tupu, hurukwa. Ikiwa kipindi kiliacha maelezo (kwa sababu ya kikomo cha matumizi au `/ccam:switch`, tazama hapa chini), na hakuna mazungumzo yenye prompt au jibu zaidi ya dakika 2 baada ya maelezo hayo, kipindi hicho hasa ndicho hutumika badala yake; mistari ambayo Claude Code huiandika wakati wa `/exit` haihesabiwi.
2. Akaunti yenye mazungumzo hayo ndiyo unayoiacha, na akaunti mpya huchaguliwa kama ilivyoelezwa hapo juu, ndani ya shirika lile lile isipokuwa `cross_org = true` (au `--cross-org` pamoja na `--auto`). Akaunti kadhaa zikishiriki historia hiyo, mazungumzo huhesabiwa kuwa ya akaunti ambayo `.claude.json` yake inasema iliyaendesha mwisho (`lastSessionId`); vinginevyo ni ya akaunti iliyotumika mwisho.
3. Akaunti mpya ikishiriki historia hiyo (folda ile ile ya kikundi), ccam huanzisha `claude --resume <session id>`, yaani mazungumzo hayo hasa (`--continue` ingefungua yoyote yaliyo mapya zaidi katika folda).
4. Vinginevyo huanzisha `claude --resume <the conversation's file> --fork-session`: Claude Code hunakili mazungumzo yote, kwa ID mpya ya kipindi, kwenye historia ya akaunti mpya, na mazungumzo ya asili hubaki kama yalivyokuwa. Kuanzia hapo, `--continue` ya akaunti mpya huyapata.
5. Usipotoa `--agent` baada ya `--`, ccam pia hupitisha agent ambaye mazungumzo yanaendeshwa chini yake: mpangilio wa `agent` katika `.claude/settings.local.json` au `.claude/settings.json` ya folda, au katika `settings.json` ya akaunti; la sivyo, agent anayetajwa na mstari wa mwisho wa `agent-setting` katika mazungumzo. Claude Code haimrudishi agent inaponakili mazungumzo (hatua ya 4), hivyo ingeendelea kama agent wake chaguo-msingi, mwenye kila zana. Akaunti mpya isiposhiriki agents, plugins na mipangilio ya ile ya zamani (folda zile zile za `agents` na `plugins` na `settings.json` ile ile, kupitia kikundi), ccam huongeza mstari baada ya ule unaohusu uhamisho: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam husema ukubwa wa mazungumzo, kwa sababu akaunti mpya huyasoma yote tena kwa jibu lake la kwanza. Prompt caches hazishirikiwi kamwe kati ya mashirika, na kila mpango wa binafsi ni shirika lake lenyewe; kwa hiyo akaunti hizo mbili zikiwa za mashirika tofauti, ccam huongeza `prompt caches are not shared between organizations, so the first reply reads it all again`. Akaunti ya zamani ikiwa imeingia kwenye seva za MCP ambazo mpya haijaingia, ccam huzitaja: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Kushiriki `history` katika kikundi huepusha unakili huo na huacha mazungumzo yakiwa nakala moja; pia hushiriki checkpoints ambazo `/rewind` hutumia kurejesha msimbo (`file-history/`).

### --brief

`--continue` huendeleza mazungumzo yote, na akaunti mpya huyasoma yote tena kwa jibu lake la kwanza. `ccam next --continue --brief`, badala yake, huanzisha mazungumzo mapya kwa kutumia muhtasari ambao ccam huandika kuhusu yale ya zamani, bila kuuliza model yoyote:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Muhtasari huwa na mambo haya, kwa mpangilio huu, na pale tu panapokuwa na la kusema:

1. kichwa cha mazungumzo;
2. njia ya nakala kamili ya mazungumzo (transcript), ili Claude atafute ndani yake anapohitaji undani fulani;
3. ombi lako la kwanza, ikiwa maombi yalikuwa zaidi ya manne;
4. muhtasari ambao Claude Code iliandika ilipobana (compact) mazungumzo mara ya mwisho;
5. maombi yako manne ya mwisho, pamoja na amri za `!` na amri za slash jinsi ulivyoziandika;
6. jibu la mwisho la Claude;
7. orodha ya kazi (todo);
8. faili 10 ambazo Claude alibadilisha mwisho;
9. `git status --short --branch` ya folda, hadi herufi 800.

Orodha ya kazi huwa na vipengele visivyozidi 10: vilivyokamilika huondolewa kwanza, kisha hatua zilizo mbali zaidi mbele, ili hatua ya sasa na zinazofuata zibaki. Sehemu ndefu hukatwa katikati, na muhtasari mzima hubaki chini ya herufi 16,000.

ccam huuhifadhi kama `~/.local/state/ccam/brief/<session>.md`, faili inayosomeka na wewe pekee, na `--brief` inayofuata huondoa muhtasari ulioandikwa zaidi ya siku 7 zilizopita. Claude Code huanza na prompt moja, na huambatisha faili inayotajwa ndani yake: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Prompt unayoitoa baada ya `--` huchukua mahali pa sentensi ya mwisho (`Then: <your prompt>`), na chaguo zako nyingine zilizo baada ya `--` huifuata.

Claude Code humaliza utajo (mention) kwenye `"` na huukata kwenye `#`. Hivyo njia ya muhtasari ikiwa na mojawapo ya alama hizo, ccam huutaja muhtasari kwa njia yake kuanzia folda ya kazi (relative path); njia hiyo nayo ikiwa na mojawapo, prompt hutaja faili kwa jina, na Claude huisoma kwa zana yake ya Read, ambayo huuliza kwanza kwa sababu faili iko nje ya folda za kazi (katika uendeshaji wa `-p` kwenye hali ya Manual, Claude Code hukataa usomaji huo na Claude huendelea bila muhtasari).

`ccam --dry-run next --continue --brief` huchapisha muhtasari bila kuhifadhi chochote. Mazungumzo ya zamani hubaki kama yalivyokuwa, na mapya hujua tu kile ambacho muhtasari unasema, hivyo tumia `--brief` pale kazi yenyewe inapokuwa muhimu kuliko kila undani wa jinsi ulivyofika hapo. Bila `--continue`, ccam husimama kwa `--brief works with --continue`; isipoweza kusoma mazungumzo, au isipopata ndani yake chochote cha kufupisha, husimama na kusema kwamba `ccam next --continue` bila `--brief` huyaendeleza yote. [Relay](#relay) na [`auto_switch`](#auto-switch) huendeleza mazungumzo yote kila mara. Chaguo la `--brief` la Claude Code yenyewe huwekwa baada ya `--`, kama chaguo zake nyingine.

## Ndani ya Claude Code

[Plugin ya ccam](/docs/install#claude-code-plugin) huongeza hooks mbili (Claude Code 2.1.78 au toleo jipya zaidi):

- Zamu ikisimama kwenye kikomo cha matumizi, hook huandika maelezo ya mazungumzo na huonyesha arifa ya desktop katika terminal zinazoweza kuionyesha (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Hook inaujua kila ujumbe ambao Claude Code huuhesabu kuwa kikomo cha matumizi: vikomo vya saa 5, vya wiki, vya kawaida na vya model (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` kwa kiwango cha model), credits za matumizi na vikomo vya matumizi ya fedha, pamoja na shirika lililosimamisha akaunti.

  Claude Code ikiwa imeandika ombi lililokataliwa ndani ya mazungumzo, hook pia hurekodi kwamba dirisha limejaa hadi lianze upya ([rekodi ya kikomo](/features/usage#the-limit-record)), isipokuwa pale shirika lilipoisimamisha akaunti, kwa kuwa wasimamizi wake wanaweza kuondoa zuio hilo wakati wowote. Kizuizi kifupi cha seva (throttle) au kikomo cha kasi cha ufunguo wa API si kikomo cha matumizi, hivyo hook haivigusi; vivyo hivyo kwa vipindi visivyo na mtu anayevifuatilia (uendeshaji wa `-p` na vipindi vya chinichini). Subagent au agent wa workflow anaposimama kwenye kikomo cha matumizi, hilo huhesabiwa kuwa usimamishaji wa kipindi chake, hata kama mazungumzo makuu yanamsubiri tu: Claude Code huandika ombi hilo lililokataliwa ndani ya faili ya agent huyo katika folda ya `subagents` ya kipindi, na hook hulisoma hapo. Agents kadhaa wakisimama kwa wakati mmoja, kipindi huandikiwa maelezo mara moja tu na hupata arifa moja tu.

  Claude Code 2.1.234 na matoleo mapya zaidi pia husubiri ndani ya kipindi na huendelea yenyewe baada ya dirisha la saa 5 kuanza upya; arifa hukupa chaguo la kubadili akaunti badala yake, na [`auto_switch`](/features/auto-switch) ikiwa imewashwa (Linux na macOS), ccam hukubadilishia akaunti pale akaunti nyingine inapokuwa na nafasi. Ikiwa hakuna akaunti nyingine inayoruhusiwa kupokea kazi, kwa sababu hakuna akaunti nyingine ya shirika lile lile la Team au Enterprise, au hakuna mpango mwingine wa binafsi (`cross_org` ikiwa imewashwa, akaunti yoyote nyingine ya Claude inaruhusiwa), arifa badala yake huishia na `You have no other personal plans, so ccam cannot move this conversation.` au `You have no other accounts in Acme, so ccam cannot move this conversation.`
- `/ccam:switch [account]` huandika maelezo ya mazungumzo na humaliza zamu kabla ombi lolote halijatumwa: andika `/exit`, kisha endesha `ccam next --continue` ili kuyaendeleza kwenye akaunti uliyoitaja (au kwenye inayofuata). Katika kipindi ambacho bado hakina mazungumzo, husema hakuna cha kuendeleza. Huendeshwa tu unapoiandika wewe mwenyewe: kuanzia plugin 0.3.2, Claude hawezi kuendesha `/ccam:switch`, na kazi ambayo Claude huipangia ratiba (CronCreate, ScheduleWakeup au `.claude/scheduled_tasks.json`) huipitisha kwa Claude kama maandishi ya kawaida.

  Akaunti unayoitaja ikiwa nje ya shirika la mazungumzo (kiti cha shirika jingine la Team au Enterprise, mpango wa binafsi kwa mazungumzo yaliyo kwenye kiti au kinyume chake, au akaunti ya ufunguo wa API upande wowote), `ccam next --continue` huuliza kwanza, bila kujali `cross_org` inasema nini: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Usipotaja akaunti, huuliza vivyo hivyo kabla ya kutumia ile inayoichagua yenyewe kutoka shirika jingine, jambo ambalo `cross_org = true` huruhusu: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Ni `y` au `yes` pekee zinazoyahamisha mazungumzo; kwenye Linux na macOS, vitufe vilivyobonyezwa kabla ya swali hutupwa kwanza. Jibu jingine lolote, au kukosekana kwa terminal ya kuulizia, huacha mazungumzo na maelezo pale yalipo: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (ikiwa akaunti ilichaguliwa na ccam, `ccam next --continue` huchagua tena). Kama ilivyo kwa uchaguzi wa kiotomatiki, akaunti ambayo ccam haiwezi kujua shirika lake hufaa popote.

Maelezo huhifadhiwa katika `~/.local/state/ccam/handoff/<account>/<session>.json`, faili moja kwa kila kipindi; kwa njia hii kipindi kimoja hakifuti kamwe maelezo ya kipindi kingine cha akaunti hiyo hiyo. Huhifadhiwa kwa saa 12 na hutumika mara moja tu, kipindi kijacho kinapokaribia kuanza; uanzishaji ukishindwa, maelezo hubaki kwa jaribio linalofuata. Maelezo hayo ni ya folda ambamo kipindi kilianzia, hata baada ya `cd` katika shell ya Claude Code. `ccam rename` husasisha majina yaliyomo; ikiwa akaunti inayotajwa humo imeondolewa tangu hapo, ccam husema hivyo na huchagua kama kawaida.

### Relay

Ukiweka `relay = true` juu kabisa ya `config.toml`, ccam huendelea kuendeshwa kando ya vipindi shirikishi badala ya kujibadilisha kuwa Claude Code, na baada ya `/ccam:switch` huendeleza mazungumzo ya kipindi hicho yenyewe (maelezo yaliyoachwa na kipindi kingine hayashughulikiwi): hook humaliza Claude Code, na ccam huendesha `ccam next --continue` kwa maelezo ya kipindi hicho. Usipotaja akaunti, huchukua ile yenye nafasi kubwa zaidi, ikizingatia model ya mazungumzo. Ikiwa `cross_org = true` inairuhusu akaunti hiyo kuwa ya shirika jingine, ccam huuliza swali lililoelezwa hapo juu kabla ya kuyahamishia mazungumzo huko. Kwenye Windows hook haiwezi kumaliza Claude Code: andika `/exit`, na ccam itayaendeleza. Wala hook haimalizi Claude Code kwa akaunti iliyo nje ya shirika la mazungumzo: husema `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, na ccam huuliza swali lililo hapo juu mara tu ukishaandika `/exit`. Hilo hugharimu mchakato mmoja wa ccam unaosubiri kwa kila kipindi, ndiyo sababu relay imezimwa kwa chaguo-msingi.

Kipindi kinachopitishwa na relay hubakiza kile ambacho kuendeleza mazungumzo (resume) hakurejeshi: chaguo kama `--add-dir`, `--mcp-config`, orodha za zana, `--settings`, `--plugin-dir` na chaguo za system prompt, hali ya ruhusa ya mazungumzo, kiwango cha juhudi (effort) cha kipindi, na agent ambaye mazungumzo yanaendeshwa chini yake (tazama [`--continue`](#continue)). Claude Code yenyewe hurejesha `--model` na `--name` kutoka kwenye mazungumzo. Kitu kingine chochote (`--worktree`, `--debug`, `--remote-control`, chaguo ambazo ccam haizijui) hutajwa katika `ccam: not carried over: …`. Ubadilishaji huu hauulizi kamwe swali la historia inayoshirikiwa, na chochote ulichoandika wakati ubadilishaji ukiendelea hutupwa; swali lake pekee ni lile linaloulizwa kabla ya kuhamia akaunti ya shirika jingine.

Relay huendeleza mazungumzo tu ikiwa Claude Code ilimalizika jinsi `/ccam:switch` ilivyoiomba: si pale ulipoandika `/exit` kwanza, ulipobonyeza Ctrl+C ilipokuwa ikimalizika, au ccam ilipopokea hangup au ishara nyingine, wala si pale terminal imetoweka. Katika hali hizo maelezo hubaki, na `ccam next --continue` huyaendeleza baadaye. Hook haimalizi kipindi kilichoanzishwa chini ya relay ya toleo la zamani la ccam, wala kipindi kisicho na mtu anayekifuatilia (uendeshaji wa `-p` na vipindi vya chinichini); kipindi cha aina hiyo hupata ujumbe wa `/exit` badala yake. `claude remote-control` huendeshwa bila relay.

### `auto_switch`

Ukiweka `auto_switch = true` juu kabisa ya `config.toml` (Linux na macOS), ccam yenyewe hufanya uhamisho Claude Code inaposimamisha kipindi shirikishi kwenye kikomo cha matumizi huku akaunti nyingine ya aina ile ile ikiwa na nafasi: hook ya plugin humaliza Claude Code, na ccam huendeleza mazungumzo huko jinsi [relay](#relay) inavyofanya baada ya `/ccam:switch`. Imezimwa kwa chaguo-msingi na bado ni ya majaribio, na kuiwasha kunaweza kuvunja [masharti ya mpango wako](/features/auto-switch#anthropic-s-terms). [Kubadili akaunti kiotomatiki](/features/auto-switch) hueleza jinsi ya kuiwasha, ni lini huhamisha kipindi, uhamisho hugharimu nini, mambo isiyoyafanya kamwe, na masharti ya Anthropic yanasema nini.

## Endesha tena kikomo kikifikiwa

`ccam next` hutumika kwa kipindi shirikishi kilichosimama. Uendeshaji usio shirikishi, kama `claude -p` katika script au kazi iliyopangwa kwa ratiba, hauwezi kukusubiri, hivyo ukiweka `--fallback` kabla ya jina la akaunti, ccam hubadili akaunti kwa niaba yake:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Bila jina la akaunti (tazama mstari wa pili), jaribio la kwanza huendeshwa kama akaunti ya folda au ile chaguo-msingi. `ccam run --fallback work` ni muundo mrefu wa `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` hutumika pamoja na `-p` au `--print` pekee; vinginevyo ccam husimama na hukuelekeza kwa `ccam next --auto --continue`.
2. Standard input inayokuja kupitia pipe husomwa mara moja tu, hadi MiB 10, na hupewa kila jaribio. Kama Claude Code, ccam husubiri si zaidi ya sekunde 3 ianze kufika (isipokuwa kwa `--input-format stream-json`); pipe ikibaki wazi bila kutuma chochote, uendeshaji hukosa ingizo, na ccam huandika hilo kwenye standard error.
3. ccam huanzisha `claude` kama mchakato mtoto badala ya `exec`, hushikilia standard output yake, na hupitisha standard error jinsi inavyokuja.
4. `claude` ikitoka kwa 0, au ikishindwa kwa sababu nyingine, matokeo yaliyoshikiliwa, pamoja na msimbo wa kutoka, hupitishwa bila kubadilishwa. Ndivyo ilivyo pia kwa uendeshaji uliokomeshwa na ishara (msimbo wa kutoka ulio juu ya 128): uliombwa kusimama, hivyo hauendeshwi tena.
5. Kushindwa huhesabiwa kuwa kikomo cha matumizi ujumbe wa Claude Code unaposema hivyo, yaani ujumbe wowote wa kikomo cha matumizi ambao [hook](#inside-claude-code) inaujua, hata ndani ya matokeo ya `--output-format json` au `stream-json`, au matumizi ya akaunti yanapoonyesha dirisha lake la saa 5, la wiki au la `--model` likiwa 100% (rekodi ya kikomo ikihesabiwa pia).
6. Hapo matokeo ya jaribio hilo hutupwa, na amri ile ile huendeshwa kama akaunti nyingine iliyoingia: ile ambayo `--auto` ingechagua ([jinsi inavyochagua](/docs/account-selection#choosing-by-usage)), kisha akaunti ambazo matumizi yake hayawezi kukaguliwa, kwa mpangilio wa namba (kukiwa na `use_priority = true`, kwa kipaumbele kwanza). Akaunti zilizofikia 100% hurukwa, akaunti zinazoingia kwa ufunguo wa API hazijaribiwi kamwe, na kila akaunti hujaribiwa si zaidi ya mara moja.
7. Kukiwa na `-c`, `--continue`, `-r` au `--resume` miongoni mwa hoja, ni akaunti za kikundi kile kile cha historia pekee zinazojaribiwa, ili mazungumzo yaweze kupatikana.
8. Ni akaunti za shirika lile lile pekee zinazojaribiwa, kama ilivyo kwa `--auto` (`cross_org = true` huondoa sharti hili).

Akaunti inayofuata huchaguliwa kwa kanuni zile zile za `--auto` (`auto_max_usage`, `auto_strategy`, dirisha la `--model`). Akaunti zote zikiisha, ccam huchapisha matokeo ya jaribio la mwisho, husema kwamba hakuna akaunti iliyoingia yenye nafasi iliyobaki, na hutoka kwa msimbo 75. Ukiweka `--wait` kabla ya jina la akaunti (`ccam --fallback --wait=2h work -p …`), badala yake husubiri akaunti ya kwanza ianze upya, kisha ccam inaweza kujaribu kila akaunti tena; kila mara husubiri angalau mara moja kwanza, ili akaunti iliyofikia kikomo chake punde tu isiendeshwe tena papo hapo. Muda huo ni kikomo cha muda wote wa kusubiri katika uendeshaji huo, si wa kila mara ya kusubiri. Thamani ikitenganishwa kwa nafasi (`--wait 30m`), hukataliwa pamoja na kidokezo kile kile cha `ccam next`. `--` ya mwanzo kabla ya hoja za Claude Code hukubaliwa kama ilivyo kwa uanzishaji mwingine wowote (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` huchapisha amri ya jaribio la kwanza.

Vipindi shirikishi havibadilishwi akaunti vyenyewe isipokuwa uwashe [`auto_switch`](/features/auto-switch). Ukiendesha `ccam statusline install`, mstari wa hali huongeza `→ ccam next --auto --continue` matumizi ya saa 5 au ya wiki yanapofikia 90%, isipokuwa ccam inafunika amri yako mwenyewe ya mstari wa hali ([Matumizi ya kila akaunti](/features/usage)).

## Usalama na hali maalum

- Akaunti zisizo na taarifa za kuingia hazichaguliwi kamwe. Ikiwa hakuna akaunti nyingine iliyoingia, `ccam next` peke yake husimama kwa `no logged-in account other than <name>`.
- Kwa `--continue` wakati folda haina mazungumzo: `no account has a conversation in <folder> to continue`.
- Kwa `--auto`, kanuni ya shirika isipoacha akaunti yoyote: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Kwa `--auto` bila akaunti yoyote iliyoingia: `no logged-in account to pick`. Kila akaunti ikiwa imejaa, au matumizi yake hayajulikani: `` no account with known usage and headroom (see `ccam usage`) ``. Zote mbili huishia na msimbo wa kutoka 75.
- `--max-usage`, `--strategy`, `--wait` na `--cross-org` hutumika pamoja na `--auto` pekee, na thamani iliyo nje ya 1-100 au mkakati usiojulikana hukataliwa.
- Fork hunakili mazungumzo, si hali nyingine ya akaunti: checkpoints za `file-history/` ya akaunti ya asili haziji pamoja nayo isipokuwa historia inashirikiwa.
- `--auto` hutuma maombi ya mtandao hata kwa `--dry-run`. Husoma tu, na haiandiki kamwe faili za tokeni.
- Akaunti iliyochaguliwa huanza kupitia njia ile ile ya `ccam <name>`, na ukaguzi ule ule hufanyika, likiwemo onyo pale kipindi kingine cha Claude Code kinachoshiriki historia ile ile kinapokuwa tayari kinaendeshwa katika folda hii.
- `last-used` huandikwa tu Claude Code inapoanza kweli. `--dry-run` haiigusi, hivyo uendeshaji wa majaribio (dry run) hausogezi zamu.
- `--fallback` hushikilia standard output hadi jaribio liishe, hivyo matokeo ya mtiririko kama `--output-format stream-json` hufika yote kwa pamoja mwishoni. Programu inayotuma ingizo la `stream-json` kwa mtiririko na kusubiri majibu kabla ya kutuma zaidi haiwezi kutumia `--fallback`. Faili ambazo jaribio la kwanza lilibadilisha kabla ya kufikia kikomo hubaki zimebadilika; jaribio linalofuata huanza prompt upya.

## Zinazohusiana

- [Jinsi ccam inavyochagua akaunti](/docs/account-selection)
- [Kubadili akaunti kiotomatiki](/features/auto-switch)
- [Matumizi ya kila akaunti](/features/usage)
- [Kushiriki kati ya akaunti](/features/share)
- [Cha kufanya Claude Code ikifikia kikomo cha matumizi](/guides/usage-limit-workflow)
