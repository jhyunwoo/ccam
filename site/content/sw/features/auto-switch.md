---
title: "Kubadili akaunti kiotomatiki"
description: "Ukiwasha auto_switch, ccam huhamisha kipindi cha Claude Code kilichofikia kikomo cha matumizi hadi akaunti yako nyingine yenye nafasi na kuendeleza mazungumzo."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Ukiweka `auto_switch = true` (Linux na macOS), ccam yenyewe huhamisha kipindi kwenda akaunti nyingine Claude Code inapokisimamisha kwenye kikomo cha matumizi, na mazungumzo huendelea huko bila kuandika amri yoyote. Mpangilio huu umezimwa kwa chaguo-msingi na bado ni wa majaribio, na kuuwasha kunaweza kuvunja masharti ya mpango wako ([tazama hapa chini](#anthropic-s-terms)). Bila mpangilio huu, unabadili akaunti mwenyewe kwa `ccam next --continue` au `/ccam:switch` ([Kuendelea kikomo kikifikiwa](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Viti vya Team na Enterprise.** Kwenye viti vya Team na Enterprise, `auto_switch` huhamishia kazi yako kwenye kiti kingine cha shirika lile lile, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.

## Jinsi ya kuiwasha

1. Washa [plugin ya ccam](/docs/install#claude-code-plugin) katika kila akaunti, na utumie Claude Code 2.1.214 au toleo jipya zaidi, ambalo hupitisha ID ya mchakato wake kwa hook ya plugin (`CLAUDE_PID`).
2. Kwenye [dashibodi](/features/dashboard), fungua kichupo cha Settings, chagua `auto_switch`, bonyeza `Enter` na uthibitishe; au ongeza mpangilio huu mwenyewe juu kabisa ya `config.toml`, kabla ya `[[group]]`, `[[profile]]` au `[[folder]]` ya kwanza:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Anzisha vipindi vipya kupitia ccam: `ccam <name>`, njia fupi au dashibodi. `auto_switch` huwasha [relay](/features/next#relay), hivyo ccam huendelea kuendeshwa kando ya kila kipindi shirikishi badala ya kujibadilisha kuwa Claude Code. Hilo hugharimu mchakato mmoja wa ccam unaosubiri kwa kila kipindi.
4. Endesha `ccam doctor`. Wakati `auto_switch` imewashwa, huonya kuhusu akaunti zisizo na plugin ya ccam na kuhusu matoleo ya Claude Code ya zamani kuliko 2.1.214, na kwa viti hukumbusha kanuni ya Anthropic kuhusu viti ([ukaguzi](/features/doctor)).

Kwenye Windows mpangilio huu hupuuzwa, na `ccam doctor` husema hivyo. Huko, ukiweka `relay = true`, `/ccam:switch` na `/exit` bado huhamisha mazungumzo kwenda akaunti nyingine.

## Kinachotokea kikomo kikifikiwa

1. Claude Code husimamisha zamu kwenye kikomo cha matumizi. Hook ya plugin huchagua akaunti nyingine yenye nafasi na humaliza Claude Code.
2. ccam, inayoendeshwa kando ya kipindi, huonyesha arifa ya desktop katika terminal zinazoweza kuionyesha, kama `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam huchapisha mstari wa kwanza wa mfano ulio hapo juu na huendesha `ccam next --continue` kwa kipindi hicho kama akaunti iliyochaguliwa. Amri hiyo huchapisha mistari mingine miwili na huanzisha Claude Code ikiwa na chaguo za kipindi, hali ya ruhusa, kiwango cha juhudi (effort) na agent, kama relay inavyofanya.
4. Kipindi kipya huanza na ujumbe usiobadilika, ujumbe pekee ambao uhamisho hutuma kwa niaba yako (uhamisho baada ya `/ccam:switch` hautumi chochote):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Subagent akifikia kikomo, ujumbe huwa huu badala yake, kwa sababu subagents, workflows na amri za chinichini husimama pamoja na kipindi cha zamani:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Akaunti mpya nayo ikifikia kikomo chake, jambo hilo hilo hutokea huko. Rekodi za vikomo huzuia mnyororo huu usirudi kwenye akaunti kabla dirisha lake halijaanza upya, hivyo akaunti zote zikijaa, kipindi hubaki kwenye akaunti ya mwisho.

Ili kusimamisha uhamisho ulioanza, bonyeza Ctrl+C wakati Claude Code inafungwa: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam inapohamisha kipindi

ccam huhamisha kipindi pale tu masharti haya yote yanapotimia:

1. ccam ilianzisha kipindi katika terminal, bila [`--no-auto-switch`](#keep-one-session-on-its-account), na inaendelea kuendeshwa kando yake. Sharti hili hutimia kwa vipindi shirikishi unavyovianzisha baada ya kuwasha `auto_switch`. Kipindi kilichoanzishwa kabla ya hapo, au chini ya ccam ya zamani, hupata arifa inayoishia na ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` Vipindi visivyo na mtu anayevifuatilia (uendeshaji wa `-p` na vipindi vya chinichini), `claude remote-control`, na Claude Code iliyoanzishwa bila ccam havihamishwi kamwe.
2. Akaunti imewasha plugin ya ccam na huendesha Claude Code 2.1.214 au toleo jipya zaidi.
3. Claude Code iliandika ombi lililokataliwa ndani ya mazungumzo, pamoja na muda wa kuanza upya, kwa kikomo cha saa 5, cha wiki, cha Opus, cha Sonnet au cha Fable cha akaunti hiyo.
   - Model ya Fable inapomaliza kiwango chake cha wiki, Claude Code husema `You've hit your Fable limit` au `You're out of usage credits`, na ombi lililokataliwa hutaja wiki ya Fable. Hicho ndicho kikomo cha Fable, na akaunti inayofuata lazima iwe na nafasi katika wiki yake ya Fable.
   - Kikomo cha matumizi ya fedha, credits za matumizi kuisha kwenye ombi lingine lolote, shirika kusimamisha akaunti, kizuizi cha seva (throttle) na kikomo cha kasi cha ufunguo wa API havihamishi kipindi kamwe.
   - Kikomo cha subagent au cha agent wa workflow huhesabiwa, hata kama mazungumzo makuu yanamsubiri tu. Kikiwa kikomo cha wiki cha Opus, Sonnet au Fable, kipindi huhamishwa tu ikiwa mazungumzo yenyewe yanaendeshwa kwenye model hiyo.
4. ccam inaujua mpango wa akaunti, kutoka `.claude.json` yake au kutoka kwenye kile ambacho `ccam login` ilirekodi. Isipoujua, arifa huishia na `ccam does not know personal's plan, so auto_switch leaves this session.`
5. Kipindi hakijaunganishwa na Remote Control. Kingehamia akaunti nyingine, kisingeunganishwa tena na programu unayokiendeshea, hivyo hubaki kilipo, na arifa husema hivyo.
6. Kikomo huanza upya baada ya zaidi ya dakika 15 kuanzia sasa. Kwa kusubiri kufupi zaidi, ccam huiachia Claude Code kipindi: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Hujaandika prompt yoyote tangu kikomo kifikiwe.
8. Akaunti nyingine ina nafasi ([tazama hapa chini](#which-account-it-moves-to)).

## Akaunti inayohamiwa

ccam huchagua kama [`ccam next --auto`](/docs/account-selection#choosing-by-usage) inavyofanya, kwa `auto_max_usage`, `auto_strategy` na model ya mazungumzo, kati ya akaunti za aina moja na ile unayoiacha: kiti kingine cha shirika lile lile la Team au Enterprise, au mpango mwingine wa binafsi (Pro au Max). `cross_org` na `--cross-org` hazitumiki hapa. Akaunti hiyo pia lazima iwe imeingia kwa taarifa za kuingia ambazo Claude Code inaweza kuzihuisha, iwe na mpango ambao ccam inaujua, iwe imezima credits za matumizi, iwe imeiamini folda hii ndani ya Claude Code, na, mazungumzo yakiendeshwa kama agent, ishiriki agent huyo. [Jinsi ccam inavyochagua akaunti](/docs/account-selection#when-auto-switch-chooses) huorodhesha kila sharti.

Dirisha lenye [rekodi ya kikomo](/features/usage#the-limit-record) huhesabiwa kuwa limejaa, na akaunti ambayo kipindi kingine kilihamia ndani ya dakika 2 zilizopita huwekwa baada ya nyingine.

## Uhamisho usipofanyika

Ikiwa hakuna akaunti nyingine yenye nafasi, hakuna kinachohamishwa: Claude Code hushughulikia kikomo kama kawaida, ikisubiri ndani ya kipindi au ikitoa chaguo zake. Arifa husema ni akaunti ipi itakayopata nafasi kwanza, kwa mfano `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Kwa viti, husema `None of your other accounts in Acme has room now`.

Masharti ya mwisho ambayo akaunti lazima itimize yanapoacha nje kila akaunti yenye nafasi, arifa hutaja akaunti na sababu:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Hook hujua kwamba mazungumzo yanaendeshwa kama agent kutokana na mpangilio wa `agent`, au kutokana na mstari unaomtaja agent, ambao Claude Code huuandika ndani ya mazungumzo mara kwa mara na kipindi kinapoisha. Ikiwa hadi sasa ni `--agent` ya kipindi pekee inayomtaja, na akaunti iliyochaguliwa haishiriki agents, `ccam next --continue` haianzishi chochote, maelezo hubaki, na arifa ya pili ya desktop husema ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Ujumbe wa hitilafu kwenye standard error huongeza: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Kubakiza kipindi kimoja kwenye akaunti yake

Uhamisho huanzisha Claude Code upya, na agents na workflows zinazoendeshwa wakati huo husimama. Kwa kazi inayopaswa kubaki katika kipindi kimoja kwenye akaunti moja, kama uchanganuzi mrefu wa usalama, anzisha kipindi kwa `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Chaguo hili huwekwa kabla ya jina la akaunti, hivyo njia fupi kama `ccwork` haiwezi kulipokea; badala yake tumia `ccam --no-auto-switch work`. Linahusu kipindi hicho tu: `auto_switch` hubaki imewashwa kwa vingine. Huwezi kuliongeza kwenye kipindi ambacho tayari kinaendeshwa: andika `/exit`, kisha endeleza mazungumzo kwa amri ya pili.

Kikomo cha matumizi kikifikiwa, kipindi hubaki kilipo, na arifa husema hivyo: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Kisha Claude Code hushughulikia kikomo yenyewe; kuanzia toleo 2.1.234 husubiri ndani ya kipindi na kuendelea baada ya kikomo cha saa 5 kuanza upya, isipokuwa kipindi kikiwa kimeunganishwa na Remote Control: hapo tuma prompt baada ya muda wa kuanza upya. ccam hurekodi kikomo kama kawaida, hivyo uchaguzi wa kiotomatiki huiruka akaunti hiyo hadi wakati huo.

Bado unaweza kuhamisha mazungumzo mwenyewe kwa `/ccam:switch` au `ccam next --continue`. Baada ya `/ccam:switch`, relay huanzisha kipindi kwenye akaunti mpya kwa `--no-auto-switch` pia; `ccam next --continue` hukianzisha bila chaguo hilo. `--no-auto-switch` na `--fallback` hazifanyi kazi pamoja.

## Gharama ya uhamisho

- Claude Code huanza upya, jambo linalochukua sekunde chache.
- Shell za chinichini, seva za maendeleo (dev servers) na agents ambavyo Claude alivianzisha husimama pamoja na kipindi cha zamani.
- Akaunti mpya husoma mazungumzo yote tena kwa jibu lake la kwanza, kama ilivyo kwa [`ccam next --continue`](/features/next#continue), na ccam husema ukubwa wake. Uhamisho hautumii kamwe [`--brief`](/features/next#brief).

## Mambo isiyoyafanya kamwe

`auto_switch` haibadili akaunti kamwe kabla Claude Code haijaripoti kikomo, haifuatilii kamwe matumizi yako chinichini, na hainakili, haihuishi wala haipitishi taarifa za kuingia.

## Masharti ya Anthropic

Kwenye viti vya Team na Enterprise, `auto_switch` huhamishia kazi yako kwenye kiti kingine cha shirika lile lile. Kituo cha msaada cha Anthropic kinasema "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (kila kiti cha mpango wa Team hupewa mtu mmoja aliyetajwa kwa jina, na mtu huyo pekee ndiye anayeruhusiwa kukitumia) na "Users can't route their work through another user's account to use that user's remaining usage" (watumiaji hawawezi kupitisha kazi yao kwenye akaunti ya mtumiaji mwingine ili kutumia kiasi cha matumizi kilichobaki cha mtumiaji huyo) ([mipango ya Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); vivyo hivyo kwa [mipango ya Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

Kwa mipango ya binafsi (Pro, Max), masharti ya Anthropic hayasemi kama akaunti zako mwenyewe zinaweza kupokezana kazi kiotomatiki kikomo kinapofikiwa. [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) hukataza kufikia Huduma "through automated or non-human means, whether through a bot, script, or otherwise" (kwa njia za kiotomatiki au zisizo za binadamu, iwe kupitia bot, script au vinginevyo) isipokuwa Anthropic iruhusu waziwazi, na uhamisho hutuma kwa niaba yako mojawapo ya jumbe zisizobadilika zilizo hapo juu. [Usage Policy](https://www.anthropic.com/legal/aup), inayotumika tangu tarehe 12 Novemba 2026, huorodhesha "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (kukwepa au kuingilia kwa makusudi uwezo, vizuizi au kinga zilizowekwa ndani ya bidhaa zetu) miongoni mwa mambo inayoyakataza.

ccam haidai kwamba `auto_switch` inatii masharti haya. Kuiwasha ni uamuzi wako, na hatari pia ni yako: Anthropic inaweza kusimamisha akaunti, au ufikiaji wa shirika la Team au Enterprise, inapoamini kwamba masharti yamevunjwa.

## Zinazohusiana

- [Kuendelea kikomo kikifikiwa](/features/next)
- [Jinsi ccam inavyochagua akaunti](/docs/account-selection)
- [Matumizi ya kila akaunti](/features/usage)
- [Kukagua na kurekebisha](/features/doctor)
