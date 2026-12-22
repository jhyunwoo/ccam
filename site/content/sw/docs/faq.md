---
title: "Maswali yanayoulizwa mara kwa mara"
metaTitle: "Maswali kuhusu ccam: akaunti kadhaa za Claude Code"
description: "Majibu kuhusu ccam, akaunti za Claude Code, vikomo vya matumizi, kushiriki, faragha na mifumo inayotumika."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## Je, ccam ni zana rasmi ya Anthropic?

Hapana. ccam ni mradi huria (open source) usio rasmi, na hauhusiani na Anthropic wala haujaidhinishwa nayo. Hutumia mpangilio wa `CLAUDE_CONFIG_DIR`, ambao [Claude Code inaueleza katika nyaraka zake](https://code.claude.com/docs/en/env-vars) kama njia ya kuendesha akaunti kadhaa sambamba.

## Je, ninaruhusiwa kutumia akaunti kadhaa za Claude Code?

Hilo linategemea masharti ya kila akaunti na, kwa akaunti za kazi, sera ya shirika lako: [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) za Anthropic kwa Pro na Max, [Commercial Terms](https://www.anthropic.com/legal/commercial-terms) zake kwa Team na Enterprise, na [Usage Policy](https://www.anthropic.com/legal/aup) yake kwa mipango yote. Yasome kabla ya kutumia akaunti kadhaa. ccam haiongezi, haiunganishi wala haifichi vikomo vya akaunti, na kila akaunti bado husimama kwenye vikomo vyake. Huhamishia kazi yako kwenye akaunti yako nyingine unapoomba, au yenyewe kikomo kikifikiwa ukiwasha [`auto_switch`](/features/auto-switch) (Linux na macOS). Angalia kama hilo linaruhusiwa kwa akaunti zako kabla ya kulitumia; uamuzi ni wako.

**Viti vya Team na Enterprise.** Akaunti zinapochaguliwa kiotomatiki (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), kitufe `n` cha dashibodi na [`auto_switch`](/features/auto-switch) ukiiwasha), ccam hubadili pia kati ya viti vya shirika lile lile la Claude Team au Enterprise. Kituo cha msaada cha Anthropic kinasema "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (kila kiti cha mpango wa Team hupewa mtu mmoja aliyetajwa kwa jina, na mtu huyo pekee ndiye anayeruhusiwa kukitumia) na "Users can't route their work through another user's account to use that user's remaining usage" (watumiaji hawawezi kupitisha kazi yao kwenye akaunti ya mtumiaji mwingine ili kutumia kiasi cha matumizi kilichobaki cha mtumiaji huyo) ([mipango ya Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); vivyo hivyo kwa [mipango ya Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Kwa hiyo kutumia uchaguzi wa kiotomatiki kati ya viti kunaweza kukiuka masharti ya Anthropic. Kuutumia huko au la ni uamuzi wako: wasiliana na shirika lako pamoja na Anthropic kabla ya kuutegemea. Mipango ya binafsi (Pro, Max) imeelezwa katika aya iliyotangulia.

## Je, ccam hukwepa vikomo vya matumizi?

Haivuki kikomo cha akaunti yoyote: kila akaunti hubaki na vikomo vyake na husimama inapovifikia, na ccam haiviongezi, haiviunganishi wala haivifichi. ccam huvionyesha, na akaunti moja ikiishiwa, hukuwezesha kuendelea kwenye akaunti yako nyingine; `auto_switch` ikiwa imewashwa, ccam hufanya hivyo yenyewe (tazama swali linalofuata). Kati ya viti vya shirika moja la Team au Enterprise, kuendelea kwenye kiti kingine hutumia matumizi yaliyobaki ya kiti hicho, jambo ambalo kituo cha msaada cha Anthropic kinalikataza kwa kiti cha mtumiaji mwingine (tazama Viti vya Team na Enterprise hapo juu).

## Je, ccam inaweza kubadili akaunti yenyewe kipindi kinapofikia kikomo chake?

Ndiyo, lakini ukiiwasha tu. Ukiweka `auto_switch = true` juu kabisa ya `~/.config/ccam/config.toml` (Linux na macOS; imezimwa kwa chaguo-msingi na bado ni ya majaribio), Claude Code ikisimamisha kipindi shirikishi (ambacho ccam ilikianzisha) kwenye kikomo cha saa 5, cha wiki, cha Opus, cha Sonnet au cha Fable, ccam humaliza kipindi hicho na kuendeleza mazungumzo kwenye akaunti yako nyingine yenye nafasi: kiti kingine cha shirika lile lile la Team au Enterprise, au mpango mwingine wa binafsi (Pro, Max). Haibadili akaunti kabla ya kikomo, haifuatilii matumizi yako chinichini, na kamwe haihamishi kazi kutoka shirika la Team au Enterprise wala haiipeleki ndani ya shirika kama hilo.

Kwenye viti, huhamisha kazi yako kutoka kiti kimoja kwenda kingine, jambo linaloweza kukiuka masharti ya Anthropic (tazama Viti vya Team na Enterprise hapo juu). Kwa mipango ya binafsi, masharti ya Anthropic hayalizungumzii jambo hili waziwazi: Consumer Terms hukataza kufikia Huduma "through automated or non-human means" (kwa njia za kiotomatiki au zisizo za binadamu) isipokuwa Anthropic iruhusu waziwazi, na kila uhamisho hutuma ujumbe mmoja kwa niaba yako. Kuiwasha ni uamuzi wako.

[`auto_switch`](/features/auto-switch) huorodhesha kila sharti na gharama ya kila uhamisho.

## Nitatumiaje akaunti mbili za Claude Code kwenye kompyuta moja?

Ipe kila akaunti folda yake ya usanidi kwa `CLAUDE_CONFIG_DIR`. ccam hukufanyia hivyo: endesha `ccam add` kwa kila akaunti, kisha uzianzishe kwa `ccam personal` na `ccam work`, au kwa njia fupi unazozipa majina mwenyewe, kama `ccwork`. [Usanidi wa kwanza](/docs/quick-start) hukuongoza hatua kwa hatua, na [mwongozo](/guides/multiple-claude-code-accounts) unaonyesha pia jinsi ya kufanya hivyo kwa mkono.

## Nitaendeleaje na mazungumzo kwenye akaunti nyingine?

Endesha `ccam next --continue` ndani ya folda: huhamisha mazungumzo ya mwisho ya folda hiyo kwenda akaunti inayofuata (`--auto` kwa ile yenye nafasi kubwa zaidi). Ndani ya Claude Code, `/ccam:switch` ya [plugin ya ccam](/docs/install#claude-code-plugin) hufanya vivyo hivyo kwa kipindi ulichomo. Akaunti hizo mbili zikishiriki historia ya mazungumzo (`ccam group set default --add history`, au kikundi chao peke yao: `ccam group add pair --items history --members work,side`), akaunti mpya hufungua mazungumzo hayo hayo; vinginevyo Claude Code huyanakili kwenye historia ya akaunti mpya. Ongeza `--brief` ili akaunti mpya ianze na muhtasari mfupi badala ya mazungumzo yote. [Kuendelea kikomo kikifikiwa](/features/next) huelezea kila chaguo.

## Je, ccam huona au hutuma taarifa zangu za kuingia?

ccam haishiriki wala hainakili kamwe taarifa zako za kuingia za Claude kati ya akaunti, na hainakili kuingia kwenye seva za MCP. Husoma tokeni ya ufikiaji ya akaunti kwa sababu moja tu: kuuliza endpoint ya matumizi ya Anthropic kuhusu matumizi ya akaunti hiyo. Hufanya hivyo kwa `ccam usage`, dashibodi, `ccam doctor` na uchaguzi wa kiotomatiki (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback`, na `auto_switch` kipindi kinapofikia kikomo chake). Huhuisha tokeni iliyoisha muda kwenye dashibodi na kwa `ccam usage --refresh` tu, na huiachia Claude Code ihuishe taarifa za kuingia zilizo katika Keychain ya macOS. Ukiweka `usage_source = "claude"`, haitumi tokeni popote, na husoma taarifa za kuingia zilizohifadhiwa (faili, au kipengele cha Keychain ya macOS) ili kujua tu kama bado zinafanya kazi. `ccam ext` na `ccam doctor` husoma majina ya seva za MCP ambazo akaunti imeingia, lakini hazisomi kamwe tokeni za kuingia huko. ccam haina telemetry. Mbali na ukaguzi huo, ombi pekee inalotuma yenyewe ni ukaguzi wa dashibodi kwenye GitHub kuona kama kuna toleo jipya la ccam, na ombi hilo halibebi chochote kukuhusu wewe wala akaunti zako.

## Nitaingiaje kwenye seva ya mbali?

Endesha `ccam add` au `ccam login <name>` ndani ya kipindi cha SSH kama kawaida. Claude Code husubiri kuingia kukamilike kwenye seva, hivyo kivinjari kwenye kompyuta yako huishia kwenye ukurasa wa `http://localhost:<port>/callback?code=…` usiofunguka. Nakili anwani hiyo kutoka kwenye kivinjari na uibandike kwenye terminal: ccam huipitisha kwa Claude Code iliyo kwenye seva, nayo hukamilisha kuingia. Anwani hiyo ina msimbo wa matumizi ya mara moja, kwa hiyo usimpe mtu mwingine.

## Akaunti zangu huhifadhiwa wapi?

Katika `~/.local/share/ccam/profiles/<name>/`, folda moja kwa kila akaunti. Kwenye macOS, Claude Code huhifadhi taarifa za kuingia zenyewe katika Keychain, chini ya jina linalotokana na folda hiyo, kwa hiyo huko `ccam rename` huiachia folda jina lake la zamani.

## Nini hutokea kwa ~/.claude yangu iliyopo?

Hakuna kitu, isipokuwa ukiendesha `ccam import` au `ccam migrate`. Import husajili folda pale ilipo, hivyo `claude` ya kawaida na `ccam <name>` huendelea kutumia akaunti na mipangilio ile ile. `ccam migrate` hunakili mipangilio yake, `CLAUDE.md`, viendelezi na seva za MCP kwenye kikundi cha `default` kinachoshirikiwa, na folda yenyewe huisoma tu.

## ccam inatumika kwenye mifumo gani?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine na mingineyo), macOS na Windows 10 na 11, moja kwa moja au ndani ya WSL. Kwenye Windows, kushiriki faili kama `settings.json` kunahitaji Developer Mode. Folda zinazoshirikiwa hufanya kazi bila hiyo, na bila Developer Mode `ccam add` ya kwanza huunda kikundi cha `default` chenye seva za MCP na viendelezi pekee ([kushiriki kwenye Windows](/features/share#on-windows)).

## Kwa nini seva ya MCP inaonekana katika akaunti moja tu?

Seva zilizoongezwa ndani ya kipindi kwa `claude mcp add` huhifadhiwa kwa akaunti hiyo pekee, na zisipokuwa na `-s user`, kwa folda ya sasa pekee. ccam hukujulisha mara inayofuata unapoanzisha akaunti hiyo, na `ccam mcp list` na `ccam ext` huzionyesha. Ihamishie seva kwenye kikundi kinachoshirikiwa kwa `ccam mcp import <account> <server>`.

## Je, ccam hupunguza kasi ya Claude Code?

Kuanzisha Claude Code kupitia ccam huongeza takriban milisekunde 4, kwa kipimo cha `scripts/perf-check.sh` kwenye kompyuta mpakato. ccam husoma faili moja ndogo, hukagua viungo vinavyoshirikiwa, kisha hujibadilisha kuwa `claude`, kwa hiyo kwa chaguo-msingi haiendeshwi unapofanya kazi. Windows haiwezi kubadilisha mchakato kwa namna hiyo, hivyo huko ccam huanzisha Claude Code na kuisubiri, bila kufanya kitu kingine. `relay` au `auto_switch` ikiwa imewashwa, ccam huendelea kuendeshwa kwa namna hiyo hiyo kando ya kila kipindi shirikishi, ili iweze kuendeleza mazungumzo kwenye akaunti nyingine.

## Nitasasishaje ccam?

Endesha `ccam update`. Hupakua toleo jipya zaidi, hukagua checksum yake na kubadilisha faili ya `ccam`; `ccam update --check` hukuambia tu kama kuna toleo jipya zaidi. Dashibodi nayo hukujulisha toleo jipya likiwepo, na `U` hulisakinisha baada ya kuuliza; ccam haijisasishi yenyewe kamwe. Ikiwa ulisakinisha kifurushi cha `.deb`, sakinisha `.deb` mpya kwa apt badala yake. Tazama [kusasisha](/docs/install#update).

## Nitaondoaje ccam?

Endesha `ccam uninstall`. Huorodhesha kitakachoondolewa na kuuliza kwanza, kisha huondoa kila akaunti (baada ya kutoka kwenye akaunti hiyo), amri za njia fupi, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` na amri ya `ccam`. `~/.claude` iliyosajiliwa pale ilipo hubaki, pamoja na nakala ya kile ilichoshiriki katika vikundi vyake. Tazama [usakinishaji](/docs/install#uninstall).
