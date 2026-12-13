---
title: "Kutumia herdr na ccam"
description: "Kwa plugin ya ccam-herdr, ona kila kidirisha cha herdr kinatumia akaunti ipi ya ccam, na ufungue mazungumzo yake tena kama akaunti ile ile herdr ikianza upya."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr) ni multiplexer ya terminal kwa ajili ya agents wanaoandika msimbo. Ukiendesha Claude Code katika vidirisha (pane) kadhaa vya herdr, kila kimoja kama akaunti tofauti ya ccam, matatizo mawili hutokea bila msaada. Upau wa kando (sidebar) huonyesha kila kidirisha kama `claude`, kwa hiyo huwezi kujua kidirisha kinatumia akaunti gani. Na herdr ikianza upya wakati muunganisho wake wa Claude Code umesakinishwa, hufungua kila kidirisha kwa `claude --resume <id>` ya kawaida, ambayo hutumia `~/.claude` badala ya folda ya akaunti, hivyo mazungumzo hayapatikani au hufunguka chini ya akaunti isiyo sahihi.

Plugin ya `ccam-herdr` hurekebisha yote mawili. Huiambia herdr akaunti ambayo kila kidirisha kinaendeshwa kama yake (upau wa kando huonyesha `claude · work`) na amri inayofungua tena mazungumzo kama akaunti hiyo.

## Kuisanidi

Unahitaji herdr 0.9.2 au toleo jipya zaidi, linalokubali amri ya kurejesha kutoka kwa programu, na toleo la ccam lenye `ccam hook herdr` (0.20.0 au toleo jipya zaidi). Endesha `ccam update` ili upate ccam ya hivi karibuni, kisha sakinisha plugin ndani ya Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Plugin huongeza hooks za `SessionStart` na `Stop` zinazoendesha `ccam hook herdr`, kwa hiyo `ccam` lazima iwe kwenye `PATH` ambayo Claude Code huiona. Isakinishe mara moja: akaunti zinazoshiriki viendelezi kupitia kikundi, kama kikundi cha `default` kinavyofanya, zote huipakia, na `ccam ext` huonyesha ni akaunti zipi hufanya hivyo ([Plugin ya Claude Code](/docs/install#claude-code-plugin)). Hakuna kingine kinachobadilika: hakuna mpangilio wa kuiwasha, na kipindi kisicho kwenye kidirisha cha herdr hakiathiriwi.

## Kuanzisha vipindi kwenye vidirisha

Endesha ccam kwenye kidirisha cha herdr kama kawaida:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` huanzisha akaunti ya `work`. `ccam "$(ccam pick)"` huanzisha akaunti yenye nafasi kubwa zaidi, hivyo vidirisha vinavyofunguliwa kimoja baada ya kingine husambaa kwenye akaunti zako ([Kuchagua akaunti kwa ajili ya script](/features/pick)). Ndani ya sekunde chache jina la kidirisha katika upau wa kando wa herdr hubadilika kutoka `claude` kuwa `claude · work`, maandishi yale yale ambayo ccam huweka kwenye kichwa cha terminal. herdr huondoa jina Claude Code inapotoka.

## Kinachorejeshwa wakati wa kurejesha

Baada ya zamu kuisha, herdr hujua jinsi ya kufungua tena kidirisha. herdr ikianza upya, huendesha amri hii katika folda ya kidirisha, yaani folda ambayo mazungumzo ni yake:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Mazungumzo hufunguka kama akaunti ya `work`, na kipindi kinarudi kama kilivyokuwa:

- **Hali ya ruhusa na kiwango cha juhudi (effort).** Hali ambayo kipindi kilikuwa nayo zamu ilipoisha, ikiwemo ile uliyobadilisha kwa Shift+Tab, na kiwango chake cha juhudi. ccam huandika `default` pia, ili mpangilio wa `permissions.defaultMode` wa akaunti usikipe kipindi kilichorejeshwa hali nyingine.
- **Chaguo za kuanza ambazo `--resume` haizirejeshi.** Chaguo ulizotoa ulipoanzisha kipindi, kama `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` na chaguo za zana na za system prompt. Prompt, `--worktree` na chaguo zinazochagua mazungumzo huachwa. Seva za MCP zinazoshirikiwa hazihitaji chaguo katika amri, kwa sababu `ccam run` huziongeza tena.
- **Hali ya bypass tu kama kipindi kingeweza kuingia katika hali hiyo.** Hurejea ikiwa kipindi kilianza katika hali ya `bypassPermissions` (`--dangerously-skip-permissions` au `--permission-mode bypassPermissions`) au kwa `--allow-dangerously-skip-permissions`. Kipindi kilichoanza bila chaguo hizo hurejeshwa bila bypass, faili ya mazungumzo ikisema chochote. ccam husoma hili kutoka kwenye chaguo za kuanza za mchakato wa Claude Code wenyewe, si kutoka kwenye pembejeo ya hook, vigezo vyake vya mazingira wala faili ya mazungumzo, ambavyo amri inayoendeshwa kwenye kipindi inaweza kughushi au kuhariri.
- **Windows hurejesha kidogo.** ccam haiwezi kusoma chaguo za kuanza za mchakato mwingine huko, kwa hiyo amri hubeba hali ya ruhusa na effort lakini hakuna chaguo za kuanza, na kamwe bypass.

ccam huunda amri kwa njia ile ile inayotumia kwa ajili ya kuhamia akaunti nyingine (`relay`, `auto_switch`), kwa hiyo urejeshaji na uhamisho hushughulikia chaguo zile zile kwa njia ile ile. Chaguo likivunja mipaka ya herdr kwa amri ya kurejesha (`'` katika system prompt, au zaidi ya hoja 64), amri hubakiza hali ya ruhusa na effort tu.

## Vikwazo

- **Kabla ya zamu ya kwanza kuisha.** Claude Code huandika faili ya mazungumzo baada ya prompt yako ya kwanza, na mazungumzo yasiyokuwepo hayawezi kuendelezwa. herdr ikianza upya kabla ya hapo, kidirisha hakirejeshwi. Jina la upau wa kando tayari lipo.
- **Mara tu baada ya `/clear`.** Kipindi kipya hakina faili ya mazungumzo bado, kwa hiyo herdr hubaki na amri ya mazungumzo ya kabla ya `/clear` hadi zamu inayofuata iishe. herdr ikianza upya katikati, hufungua mazungumzo ya zamani.
- **Kidirisha ambamo Claude Code ilitoka awali.** herdr inaweza kuacha jina lililotumwa kipindi kipya kinapoanza katika kidirisha kama hicho. Jina huonekana baada ya zamu ya kwanza kuisha.
- **Kipindi kilichofunguliwa kwa `--resume` au `--continue`.** ccam hutuma amri mwanzoni, lakini herdr inaweza kuwa haijaitambua Claude Code bado na ikaikataa. ccam huituma tena mwishoni mwa zamu ya kwanza. herdr ikianza upya kabla ya hapo, kidirisha hakirejeshwi.
- **Vipindi vya `claude -w`.** Claude Code huhifadhi mazungumzo chini ya worktree, na herdr huendesha amri ya kurejesha katika folda ya kidirisha, kwa hiyo `--resume` huenda isiyapate. Chaguo la `--worktree` halibebwi.
- **herdr ya zamani.** Kabla ya 0.9.2, herdr hupuuza amri ya kurejesha.

Haya yanafuata nyaraka na msimbo chanzo wa herdr 0.9.5. herdr inaweza kubadilisha jinsi inavyopokea ripoti.

## Muunganisho wa herdr wa Claude Code

Huhitaji `herdr integration install claude` ukiwa na ccam, na ni bora kuiacha. Vyote viwili vingefungua tena kidirisha, amri ya ccam ikiwa ya kwanza. Lakini kidirisha ambacho ccam haijakiripoti bado, kama kile kinachosubiri zamu yake ya kwanza iishe, kingerudi kwenye `claude --resume` ya herdr yenyewe, ambayo hufungua chini ya `~/.claude`, pengine kama akaunti isiyo sahihi.

`herdr agent start --kind claude` huandika `claude` kwenye shell ya kidirisha, kwa hiyo haipitii ccam: kidirisha hicho hakina akaunti, jina la upau wa kando wala amri ya kurejesha kutoka ccam. Badala yake fungua kidirisha na uendeshe `ccam <name>` kwenye shell yake. Ili kuipa akaunti nyingine kazi kwenye kidirisha, tumia `ccam agent --pane` ([hapa chini](#agents-on-other-accounts-in-a-pane)).

## Agents kwenye akaunti nyingine ndani ya kidirisha

Kutoka kwenye kipindi cha Claude Code kwenye kidirisha cha herdr, `ccam agent --pane "<task>"` huendesha kazi kama Claude Code shirikishi kwenye kidirisha kipya kando ya chako, kama mojawapo ya akaunti zako, ikiwemo akaunti ya kipindi chenyewe. Upau wa kando hukiita kidirisha hicho `claude · <account> · agent`, unajibu maombi ya ruhusa ya agent kwenye kidirisha, na herdr huonyesha arifa anapokusubiri. Hii inahitaji herdr na ccam tu, si plugin ya `ccam-herdr`. ccam haipi herdr amri ya kurejesha kwa vidirisha hivi: baada ya herdr kuanza upya, `ccam agent --pane --resume <id>` huendeleza mazungumzo. Sehemu ya [Katika herdr](/features/agent#in-herdr) inaeleza jinsi inavyofanya kazi.

## ccam hufanya nini

`ccam hook herdr` huendeshwa mwanzoni mwa kipindi na mwishoni mwa kila zamu:

1. Huangalia kama inaendeshwa kwenye kidirisha cha herdr (`HERDR_ENV=1`, `HERDR_PANE_ID` na `HERDR_BIN_PATH` zimewekwa). Nje ya herdr husimama kabla ya kusoma chochote.
2. Husimama kwa kipindi kisicho na mtu anayekifuatilia (`claude -p`, vipindi vya chinichini), kwa workers wa `ccam agent` (`ccam agent --pane` huweka yenyewe jina la upau wa kando la kidirisha chake), kwa zamu ya subagent, na kwa kipindi ambacho ccam haikukianzisha.
3. Huiripotia herdr jina la kidirisha: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Ikiwa faili ya mazungumzo ipo na ni ya akaunti, huunda amri ya kurejesha kutoka kwenye hali ya ruhusa ya kipindi, effort yake na chaguo za kuanza za mchakato wa Claude Code, kisha huiripoti: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Huzungumza na herdr kupitia programu ya `herdr` pekee, hupa kila mwito sekunde 2, hupuuza kila hitilafu, na kamwe haichapishi chochote, kwa hiyo herdr isipokuwepo au ikiwa polepole haionekani kama hitilafu ya hook. Huweka jina na amri ya kurejesha tu. Kinachoonyeshwa na herdr kama hali ya agent (working, idle, blocked) bado ni cha herdr yenyewe, kutoka kwenye skrini. herdr inapoona Claude Code imetoka, huondoa vyote viwili. herdr hupokea ripoti ile ile tena bila kubadilisha chochote, kwa hiyo kuirudia kila zamu hakuna madhara, na ndivyo ripoti iliyokataliwa inavyopata fursa nyingine.

## Matatizo na suluhisho

### Hitilafu ya hook inaonekana kila kipindi kinapoanza na kila zamu inapoisha

Plugin ni mpya kuliko ccam yako, ambayo bado haijui `ccam hook herdr` (`ccam hook --help` huonyesha hooks ambazo ccam yako inazo). Endesha `ccam update`.

### Upau wa kando bado unaonyesha `claude`

Hakikisha kwamba `echo $HERDR_ENV` inachapisha `1` kwenye kidirisha, kwamba ulianzisha kipindi kwa `ccam <name>` (`claude` ya kawaida si ya ccam), na kwamba akaunti inapakia plugin: `ccam ext` huiorodhesha. Kwenye kidirisha ambacho Claude Code ilitoka awali, jina huonekana zamu ya kwanza inapoisha ([Vikwazo](#limits)).

### Baada ya herdr kuanza upya, kidirisha kilifunguka kama akaunti isiyo sahihi, au hakikufunguka kabisa

Mazungumzo hayakuwa na zamu iliyoisha bado, au herdr ni ya zamani kuliko 0.9.2, au muunganisho wa Claude Code wa herdr wenyewe ulifungua kidirisha ambacho ccam haikuwa imekiripoti ([hapo juu](#the-herdr-integration-for-claude-code)). Ili kuendelea kwa mkono, endesha `ccam work --resume` katika folda ya kidirisha.

### Kipindi kilichorejeshwa hakina chaguo moja

Amri hubeba chaguo ambazo mchakato wa Claude Code ulianzishwa nazo. Chaguo ulilolitoa baadaye, kwa mfano kwa `/add-dir`, si miongoni mwao. Amri inayovunja kanuni za herdr (tazama [Kinachorejeshwa wakati wa kurejesha](#what-a-restore-brings-back)) hubakiza hali ya ruhusa na effort tu.

## Zinazohusiana

- [Kubadili akaunti](/features/launch)
- [Subagents kwenye akaunti nyingine: katika herdr](/features/agent#in-herdr)
- [Kuchagua akaunti kwa ajili ya script](/features/pick)
- [Kuendelea kikomo kikifikiwa](/features/next)
- [Sakinisha ccam](/docs/install)
