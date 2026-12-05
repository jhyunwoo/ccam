---
title: "Akaunti kadhaa za Claude Code kwenye kompyuta moja"
description: "Endesha akaunti kadhaa za Claude Code sambamba kwa CLAUDE_CONFIG_DIR, kwa mkono kupitia alias za shell au kiotomatiki kwa ccam, na ubadili kati yao."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Ipe kila akaunti folda yake ya usanidi. Claude Code husoma folda hiyo kutoka kwenye kigezo cha mazingira `CLAUDE_CONFIG_DIR`, na kila folda huhifadhi taarifa zake za kuingia, mipangilio na historia. Kwa hiyo kila akaunti hubaki imeingia, na unaweza kuziendesha zote kwa wakati mmoja. Unaweza kusanidi hili kwa mkono kwa alias ya shell, au kuiachia ccam ikufanyie.

## Nitasanidi vipi kwa mkono?

Hii ndiyo njia inayoelezwa katika [nyaraka za Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Ongeza mstari mmoja kwa kila akaunti ya ziada katika `~/.bashrc` au `~/.zshrc`:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Fungua terminal mpya na uendeshe `claude-work`. Claude Code itakuomba uingie, kwa sababu folda ni mpya. Kuanzia hapo, `claude` ni akaunti yako ya kwanza na `claude-work` ni ya pili.

Kwenye Windows bila WSL, function ya PowerShell katika faili yako ya profile (`notepad $PROFILE`) hufanya vivyo hivyo:

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Njia ya alias inakosa nini?

Inafaa vizuri kwa akaunti mbili. Mambo ya kujua:

- Kila folda huanza ikiwa tupu: hakuna mipangilio, hakuna `CLAUDE.md`, hakuna seva za MCP, agents wala skills. Unanakili au kuunganisha kwa viungo kile unachohitaji, na ni kazi yako kuhakikisha nakala hizo zinabaki sawa.
- Alias zipo katika shell shirikishi pekee. Script, Makefile na programu nyingine hazizioni.
- Seva za MCP huhifadhiwa katika `.claude.json`, pamoja na taarifa za kuingia, kwa hiyo haziwezi kushirikiwa kati ya folda kwa kiungo tu.
- Mazungumzo hubaki katika akaunti yalipoanzia, hivyo huwezi kuyaendeleza katika akaunti nyingine.
- Hakuna kitu kinachoonyesha matumizi ya akaunti zote kwa pamoja.

## Je, naweza kubadili akaunti kwa /login badala yake?

Ndiyo, ikiwa unabadili mara chache tu. Ukiandika `/login` ndani ya Claude Code, [unabadili akaunti](https://code.claude.com/docs/en/quickstart) ya folda uliyomo. Akaunti moja tu huwa imeingia kwa wakati mmoja, kwa hiyo unaingia upya kila unapobadili, na huwezi kuendesha akaunti mbili sambamba. Folda tofauti huepuka matatizo yote mawili.

## Nitasanidi vipi kwa ccam?

ccam hutekeleza wazo hilo hilo kiotomatiki, na huongeza sehemu zinazokosekana:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Sasa `ccam personal` na `ccam work` huanzisha akaunti hizo mbili, na vivyo hivyo `ccwork`, njia fupi uliyoipa akaunti ya work. Kwa kuwa hizi ni programu halisi, si alias, hufanya kazi pia ndani ya script. Endesha `ccam` peke yake ili kuchagua akaunti kutoka kwenye orodha, na `ccam use work` ili kuifanya akaunti hiyo kuwa chaguo-msingi.

Mipangilio, `CLAUDE.md`, seva za MCP na viendelezi hushirikiwa tangu mwanzo. `ccam next --continue` huendeleza mazungumzo kwenye akaunti nyingine. Ukiwasha historia ya mazungumzo inayoshirikiwa, akaunti zote mbili hufanya kazi kwenye mazungumzo yale yale badala ya nakala. `ccam usage` huonyesha matumizi ya saa 5 na ya wiki ya kila akaunti kwa pamoja.

Ikiwa tayari unatumia `~/.claude`, endesha `ccam import` badala ya kuiongeza akaunti hiyo tena, au `ccam migrate` ili kunakili mipangilio yake, seva za MCP na viendelezi kwenye kikundi cha `default` kinachoshirikiwa.

## Nitajuaje akaunti ipi inaendeshwa?

Ndani ya Claude Code, `/status` huonyesha akaunti uliyoingia nayo. Ukiwa na ccam, endesha `ccam statusline install` mara moja tu, na mstari wa hali (status line) utaonyesha jina la akaunti na matumizi yake muda wote, kwa mfano `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Je, hii inafanya kazi kwenye Windows na WSL?

Claude Code huendeshwa [moja kwa moja kwenye Windows na ndani ya WSL](https://code.claude.com/docs/en/setup). `CLAUDE_CONFIG_DIR` hufanya kazi katika mazingira yote mawili, kwa hiyo kwenye Windows yenyewe alias au function ya PowerShell iliyo hapo juu inatosha. ccam pia huendeshwa moja kwa moja kwenye Windows: isakinishe katika PowerShell kwa `irm https://ccam.dev/install.ps1 | iex`, au ndani ya WSL kwa amri ya Linux. Njia fupi huwa `ccwork.exe`, na kushiriki faili kama `settings.json` kunahitaji Developer Mode ([Sakinisha ccam](/docs/install)).

## Utatuzi wa matatizo

**Claude Code huniomba niingie kila mara.** Uanzishaji wa kwanza katika folda mpya huomba kuingia kila wakati. Ikiendelea kuomba, taarifa za kuingia zimeisha muda au zimeondolewa: endesha `ccam login work` (au anzisha alias mara moja tu na uingie).

**Seva ya MCP inaonekana katika akaunti moja tu.** Seva zilizoongezwa ndani ya kipindi kwa `claude mcp add` ni za akaunti hiyo, na bila `-s user` ni za folda hiyo pekee. Ihamishie kwenye akaunti zote kwa `ccam mcp import work <server>`.

**Mipangilio inatofautiana kati ya akaunti.** `ccam share work` huchapisha kile ambacho akaunti inashiriki na kupitia kikundi kipi; `ccam group join default work` huifanya ishiriki kile ambacho `default` inashiriki, baada ya kuonyesha kitakachobadilika. `ccam doctor --fix` hurekebisha viungo vilivyovunjika na huhifadhi nakala rudufu ya kila faili inayoibadilisha.

**Akaunti mbili zinafungua mazungumzo yale yale.** Epuka kufanya kazi kwenye mazungumzo yale yale katika akaunti mbili kwa wakati mmoja. ccam hukuonya ukijaribu.

## Nichague ipi?

Kwa akaunti mbili zisizoshiriki chochote, alias inatosha. Unapotaka mipangilio na seva za MCP zinazoshirikiwa, akaunti zaidi, kuona matumizi kwa haraka au kuendeleza mazungumzo, ccam hukuondolea kazi ya kufuatilia mambo hayo yote. [Ulinganisho na alias](/compare/aliases) huorodhesha tofauti kando kwa kando, na [ccam na vibadilisha akaunti vingine](/compare/account-switchers) huzungumzia zana ambazo badala yake hubadilisha taarifa za kuingia ndani ya folda moja.

Kama unaruhusiwa kutumia zaidi ya akaunti moja au la, hilo hutegemea masharti yanayohusu kila akaunti. Soma masharti hayo kabla ya kuanza.

**Viti vya Team na Enterprise.** Akaunti zinapochaguliwa kiotomatiki (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kitufe `n` cha dashibodi na, ukishaiwasha, [`auto_switch`](/features/auto-switch)), ccam hubadili pia kati ya viti vya shirika lile lile la Claude Team au Enterprise, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.
