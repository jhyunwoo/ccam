---
title: "ccam na vibadilisha akaunti vingine vya Claude Code"
description: "ccam ikilinganishwa na claude-swap, CCS, clausona, clauth, CAAM, cux na zana nyingine za kubadili akaunti za Claude Code, na njia ipi inafaa matumizi gani."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Zana za kubadili akaunti za Claude Code hufuata mojawapo ya njia mbili. Nyingi hubadilisha taarifa za kuingia ndani ya folda moja ya `~/.claude`, hivyo akaunti moja tu huwa hai kwa wakati mmoja. Nyingine, ikiwemo ccam, huipa kila akaunti folda yake kwa `CLAUDE_CONFIG_DIR`, hivyo kila akaunti hubaki imeingia na kadhaa zinaweza kuendeshwa kwa wakati mmoja. ccam huongeza mipangilio na seva za MCP zinazoshirikiwa, na huendeleza mazungumzo katika folda ya akaunti nyingine.

## Kubadilisha taarifa za kuingia, au folda tofauti?

**Kubadilisha taarifa za kuingia** humaanisha kuwa na seti moja tu ya mipangilio, seva za MCP na historia, kwa sababu kuna folda moja tu. Kubadili ni haraka, na kipindi kinachoendelea kinaweza kupokea taarifa mpya za kuingia. Lakini akaunti moja tu huwa hai kwa wakati mmoja, kwa kila terminal na kihariri kwa pamoja.

Ili kubadilisha, zana huhifadhi nakala ya taarifa za kuingia za kila akaunti nyingine, kisha huiweka nakala hiyo mahali pake. Claude Code hubadilisha refresh token iliyo katika taarifa za kuingia kila inapozihuisha, hivyo kila nakala iliyohifadhiwa lazima ilingane na vipindi vinavyoendelea. Akaunti kujikuta zimetolewa (logged out), au kuhitaji `/login` tena baada ya kubadili, ni miongoni mwa matatizo ambayo miradi hii hurekebisha mara nyingi zaidi.

**Folda tofauti** ndiyo njia inayoelezwa katika [nyaraka za Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Kila akaunti hubaki imeingia, na unaweza kuendesha kipindi cha kazi na cha binafsi sambamba. Taarifa za kuingia za kila akaunti hubaki katika folda yake, ambako Claude Code huzihuisha kama kawaida. Gharama yake ni kwamba kila folda huanza na mipangilio, seva za MCP na historia yake yenyewe, isipokuwa zana fulani izishiriki.

## Jinsi zana zinavyolinganishwa

Taarifa hizi zimechukuliwa kutoka nyaraka na msimbo chanzo wa kila mradi tarehe 2026-10-20 (clausona: v0.12.0-beta). "Haijaelezwa" humaanisha kwamba mradi hausemi, si kwamba kipengele hakipo.

| Zana | Njia | Akaunti kadhaa kwa wakati mmoja | Matumizi ya saa 5 na ya wiki | Kikomo kinapofikiwa | Mifumo |
| --- | --- | --- | --- | --- | --- |
| ccam | Folda tofauti | Ndiyo | Ndiyo, `ccam usage` | Arifa ndani ya kipindi; `ccam next --auto --continue` au `/ccam:switch` huhamisha mazungumzo kwenda akaunti yenye nafasi kubwa zaidi, historia ikishirikiwa au la; `auto_switch` ya hiari (Linux, macOS) huyahamisha yenyewe; `ccam --fallback` huendesha tena kazi za `-p`; `ccam pick` hugawa workers kwenye akaunti tofauti | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Hubadilisha taarifa za kuingia; folda tofauti kwa `cswap run` | Ndiyo, kwa `cswap run` | Ndiyo | `cswap auto` hubadilisha taarifa za kuingia matumizi yanapofikia kiwango fulani; kipindi kilicho wazi huendelea bila kukatizwa | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Folda tofauti | Ndiyo | Kwa sehemu | Makundi ya akaunti (pools) hupeleka maombi kwa akaunti inayofuata kupitia proxy ya ndani | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Folda tofauti | Ndiyo | Ndiyo | Njia zake (routes) huchagua akaunti yenye kiasi kilichobaki kabla ya kila uendeshaji, zinaweza kusubiri dirisha lianze upya, na huwapa workers akaunti tofauti | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Hubadilisha taarifa za kuingia; folda tofauti kwa `clauth start` | Ndiyo, kwa `clauth start` | Ndiyo | Hubadili akaunti kwa kufuata mnyororo wa akaunti mbadala | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Hubadilisha taarifa za kuingia, au profile zilizotengwa | Ndiyo, kwa profile zilizotengwa | Ndiyo | `caam run` hujaribu tena amri zisizo shirikishi kwenye akaunti nyingine | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Hubadilisha taarifa za kuingia na huifunika `claude` | Hapana, akaunti moja hai | Ndiyo | Hubadilisha taarifa za kuingia na huendeleza mazungumzo yale yale | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Hubadilisha taarifa za kuingia | Hapana | Ndiyo | Kubadili kwa hiari matumizi yanapofikia kiwango fulani | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Hubadilisha taarifa za kuingia | Hapana | Ndiyo | Kubadili kwa hiari matumizi yanapofikia 100% | macOS |

ccswap ni fork ya claude-swap inayosimamia pia taarifa za kuingia za Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) na [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) nazo huipa kila akaunti folda yake. Baadhi ya zana hizi hushughulikia pia agents wengine wa kuandika msimbo, kama Codex au Gemini.

## Jinsi zilivyojengwa

| Zana | Imeandikwa kwa | Wakati Claude Code inaendeshwa | Hunakili taarifa za kuingia kati ya maeneo | Kile ambacho akaunti zinaweza kushiriki |
| --- | --- | --- | --- | --- |
| ccam | Go, faili moja ya programu (static binary) | Hakuna kitu kwa chaguo-msingi: ccam hujibadilisha kuwa `claude` (kwenye Windows, ambako hilo haliwezekani, husubiri Claude Code imalize); `relay` au `auto_switch` ikiwa imewashwa, ccam huendelea kuendeshwa kando ya vipindi shirikishi | Hapana | Vikundi: kila kimoja hutaja vipengele kinavyoshiriki na akaunti zake; akaunti inaweza kuwa katika vikundi kadhaa |
| claude-swap | Python 3.12+, husakinishwa kwa uv au pipx | Hakuna kitu kwa `cswap run`; `cswap auto` na programu ya menu bar huendelea kuendeshwa | Ndiyo, inapobadilisha taarifa za kuingia | Kwa `cswap run`: mipangilio, `CLAUDE.md` na viendelezi kwa pamoja, historia kwa hiari; seva za MCP hunakiliwa katika kila uanzishaji |
| CCS | Node.js 18+ au Bun | CCS hubaki kama mchakato mzazi; pools huongeza proxy ya ndani | Hapana kwa folda zake za akaunti; pools huhifadhi taarifa zao za kuingia | Kwa kila akaunti, kushirikiwa au kubaki kwa akaunti hiyo; historia katika context groups; seva za MCP hunakiliwa |
| clausona | TypeScript, Node.js 20+ | `claude` ya kawaida huendeshwa kupitia function ya shell; `clausona run` hubakiza Node kama mchakato mzazi; mchakato wa Node wa chinichini baada ya kila kutoka | Hapana, lakini yenyewe huhuisha tokeni za akaunti zisizotumika ili kusoma matumizi yao | Kila kitu isipokuwa faili za kila akaunti, kutoka akaunti moja kuu; historia kwa hiari; seva zilizoongezwa kwa `claude mcp add` hazishirikiwi |
| clauth | Rust | clauth hubaki kama mchakato mzazi | Ndiyo, inapobadilisha taarifa za kuingia | `~/.claude` yote, au hakuna kitu |
| CAAM | Go | Hutegemea hali (mode); daemon ya hiari | Ndiyo, katika hali yake ya vault | Huamuliwa na hali; seva za MCP hunakiliwa katika kila uanzishaji |
| cux | Go | Kifunikio (wrapper) hubaki kikiizunguka `claude` | Ndiyo | Kila kitu: folda moja |
| CCSwitcher, Claude Switcher | Programu za macOS (Swift, Python) | Programu ya menu bar | Ndiyo | Kila kitu: folda moja |

## Mambo ambayo ccam hufanya vizuri

### Taarifa za kuingia hubaki pale Claude Code ilipoziweka

ccam kamwe hainakili taarifa za kuingia za Claude kutoka mahali pamoja kwenda pengine. Taarifa za kuingia za kila akaunti hubaki katika folda yake, au kwenye macOS katika kipengele cha Keychain cha folda hiyo, na Claude Code ndiyo programu inayozihuisha. Hakuna nakala iliyohifadhiwa inayoweza kupitwa na wakati. `~/.claude` iliyopo, ikisajiliwa kwa `ccam import`, hubaki na kipengele cha Keychain ambacho `claude` ya kawaida hutumia, kwa hiyo hubaki imeingia kwa njia zote mbili.

ccam huhuisha tokeni iliyoisha muda kwenye dashibodi na kwa `ccam usage --refresh` tu. Kwa taarifa za kuingia zilizo katika Keychain ya macOS, huanzisha Claude Code kwa muda mfupi na kuiachia ihuishe tokeni. Taarifa nyingine zote za kuingia huzihuisha yenyewe: huchukua kufuli kwanza, na hukataa wakati akaunti hiyo inaendeshwa, bila kujali Claude Code ilianzishwa vipi (vikiwemo vipindi vya chinichini na daemon yake), na pia wakati Claude Code yenyewe inahuisha taarifa hizo za kuingia. Kwa hiyo haibadilishi kamwe tokeni ambayo kipindi kinachoendelea kinaitumia.

### Kwa chaguo-msingi, hakuna kinachoendeshwa kati yako na Claude Code

ccam husoma faili moja, hukagua viungo vyake na hujibadilisha kuwa `claude` (`exec`). Kwa chaguo-msingi, unapofanya kazi hakuna mchakato wa ccam, kifunikio (wrapper), proxy wala daemon: standard input, ishara (signals) na msimbo wa kutoka ni vya Claude Code, na maombi yake huenda moja kwa moja kwa Anthropic. Windows haiwezi kubadilisha mchakato kwa namna hiyo, hivyo huko ccam huanzisha Claude Code kwa console ile ile na husubiri msimbo wake wa kutoka, bila kufanya kitu kingine. Kwa `relay = true` au `auto_switch = true`, ccam huendelea kuendeshwa kwa namna hiyo hiyo kando ya vipindi shirikishi, ili iweze kuendeleza mazungumzo kwenye akaunti nyingine; maombi ya Claude Code bado huenda moja kwa moja kwa Anthropic.

Kuanzisha akaunti kwa njia hii huongeza takriban ms 4, na chini ya ms 6 katika asilimia 95 ya uendeshaji, huku kumbukumbu ikitumika isizidi MB 8 ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) kwa hyperfine, uendeshaji 300). Kwenye kompyuta ile ile, kuanzisha kitafsiri cha Python peke yake huchukua ms 13, na Node.js ms 31, kabla programu haijafanya chochote.

### Vikundi huamua kinachoshirikiwa

Seva za MCP, `settings.json`, `CLAUDE.md`, viendelezi (agents, commands, skills, plugins) na historia ya mazungumzo ni vipengele vitano tofauti. Kikundi hutaja vipengele kinavyoshiriki na akaunti zilizomo, hivyo akaunti mbili za kazi zinaweza kushiriki historia katika kikundi cha `work` huku akaunti ya binafsi ikibaki na historia yake, na zote tatu zikashiriki seva zile zile za MCP kupitia `default`. `ccam group set work --add memory` husasisha kila akaunti ya kikundi katika mpango mmoja; [dashibodi](/features/dashboard) hufanya vivyo hivyo kwa visanduku vya kuteua, na hufifisha kipengele ambacho akaunti tayari inakipata kutoka kikundi kingine.

- Seva za MCP hupitishwa kwa `--mcp-config` wakati wa uanzishaji, kwa hiyo kwa chaguo-msingi uanzishaji haugusi kamwe `.claude.json`, faili ambayo Claude Code huiandika upya wakati inaendeshwa. ccam huandika humo tu katika hatua zinazosema hivyo waziwazi, chini ya kufuli ya Claude Code na pamoja na nakala rudufu: kwa Remote Control baada ya kuuliza, akaunti inapoacha kushiriki MCP au inapojiunga tena, na kwa `ccam mcp import`. `ccam mcp add` huongeza seva mara moja tu kwa kikundi kizima.
- Vipengele vingine ni viungo vinavyoelekea folda ya kikundi, hivyo badiliko lililofanywa katika akaunti moja huonekana papo hapo katika nyingine. Hakuna kinachonakiliwa wakati wa uanzishaji.
- Taarifa za kuingia, `.claude.json` na hali ya uendeshaji hazishirikiwi kamwe.

### Kila badiliko huonyeshwa kwanza, na nakala rudufu huhifadhiwa

`ccam group` na `ccam migrate` huchapisha mpango na huuliza kabla ya kuhamisha chochote. Faili ikitofautiana kati ya akaunti na kikundi chake, wewe ndiye unayechagua: kubaki na ya kikundi, kutumia yako, au kuunganisha JSON; ndani ya folda, nakala ya kikundi hubaki na mpango hutaja faili zinazotofautiana. Faili asili huenda `.ccam-backup/<time>/`, ccam hutoka kwenye akaunti inayoondolewa na huhamisha folda yake kwenye folda ya taka, na faili hubadilishwa kwa hatua moja ya kubadilisha jina (rename), hivyo uandishi uliokatizwa huacha faili ya zamani ikiwa salama. `--dry-run` huonyesha kile ambacho kuanzisha, kushiriki, kuhamisha usanidi, njia fupi, masasisho na marekebisho yangefanya. `ccam doctor --fix` hurekebisha viungo na ruhusa zilizoharibika.

### Mazungumzo yale yale katika akaunti inayofuata

`ccam next --auto --continue` huuliza matumizi ya kila akaunti kwa wakati mmoja, hufungua ile yenye nafasi kubwa zaidi na huendeleza mazungumzo. Historia ikishirikiwa, ni mazungumzo yale yale; vinginevyo Claude Code huyanakili kwenye akaunti mpya (`--resume <file> --fork-session`), na ccam hueleza jibu la kwanza litasoma tena tokeni ngapi.

Kikomo kinaposimamisha kipindi, hook ya plugin ya ccam huonyesha arifa, na `/ccam:switch` hukabidhi mazungumzo kwa akaunti nyingine. Kwa chaguo-msingi wewe ndiye unayeamua wakati wa kubadili. `auto_switch` ikiwa imewashwa (Linux, macOS), ccam huhamisha kipindi yenyewe, lakini baada tu ya Claude Code kukisimamisha kwenye kikomo, na huhamia tu akaunti ya aina moja na ile inayoiacha: kiti kingine cha shirika lile lile, au mpango mwingine wa binafsi ([maelezo zaidi](/features/auto-switch)).

Hakuna kinachofuatilia matumizi yako chinichini, na kwa chaguo-msingi uchaguzi wa kiotomatiki kamwe hauhamishi kazi kutoka shirika la Team au Enterprise wala hauipeleki ndani ya shirika kama hilo, hivyo mazungumzo ya kampuni hayaishii kwenye akaunti binafsi kwa bahati mbaya. Mstari wa hali hupendekeza amri hiyo akaunti inapofikia 90%.

Script haziwezi kukusubiri, kwa hiyo `ccam --fallback work -p "…"` hubadili akaunti kwa niaba yao: akaunti ikifikia kikomo chake, amri ile ile huendeshwa tena kama akaunti yenye nafasi kubwa zaidi, na matokeo ya uendeshaji uliokamilika pekee ndiyo huchapishwa. Hitilafu isiyotokana na kikomo cha matumizi hupitishwa kama ilivyo. Kwa workers wanaoendeshwa sambamba, `ccam pick` humpa kila mmoja akaunti tofauti yenye nafasi, na zote mbili hutoka kwa msimbo 75 ikiwa hakuna akaunti yenye nafasi iliyobaki.

### Akaunti sahihi katika kila folda

`ccam folder work ~/code/company` hufanya kila uanzishaji usiotaja akaunti ndani ya folda hiyo utumie `work`, huku miradi yako mingine ikiendelea kutumia akaunti chaguo-msingi. Mpangilio huu uko katika `config.toml` ile ile ambayo kila uanzishaji husoma, kwa hiyo hauongezi muda wowote.

### Faili moja ya programu, vipakuliwa vilivyokaguliwa

ccam ni faili moja ya programu (static binary) ya takriban MB 10, isiyohitaji runtime yoyote kusakinishwa, kwa Linux, macOS na Windows. Script za usakinishaji (`install.sh`, `install.ps1`) na `ccam update` huthibitisha kila kipakuliwa kwa checksum za SHA-256 za toleo, na ccam kamwe haijisasishi bila kuuliza. Haina telemetry: maombi pekee inayotuma ni ukaguzi wa matumizi kwa Anthropic kwa ajili ya akaunti zako, sambamba, kwa muda wa kusubiri usiozidi sekunde 3 na cache ya sekunde 60; ukaguzi wa dashibodi kwenye GitHub kuona kama kuna toleo jipya, inapofunguliwa; na vipakuliwa unavyoomba. Kwa `usage_source = "claude"`, hata ukaguzi huo hupitia Claude Code, na ccam haitumi tokeni yoyote.

## Pale zana nyingine zinapofanya zaidi

- claude-swap, clauth, cux, CAAM na CCSwitcher zinaweza kubadili zenyewe kipindi shirikishi kinachoendelea akaunti inapovuka kiwango fulani cha matumizi. ccam hubadili uendeshaji wa `-p` kwa `--fallback`, na huhamisha kipindi shirikishi yenyewe pale tu `auto_switch` imewashwa (Linux, macOS), na baada tu ya Claude Code kukisimamisha kwenye kikomo; vinginevyo wewe ndiye unayekihamisha, ukisaidiwa na arifa kwenye kikomo na `/ccam:switch`.
- Kwenye Windows bila Developer Mode, ccam hushiriki folda lakini haiwezi kushiriki faili moja moja kama `settings.json` (katika hali hiyo `ccam add` ya kwanza hushiriki seva za MCP na viendelezi pekee); claude-swap na CCS badala yake huzinakili huko.
- CCSwitcher, Claude Switcher na claude-swap huonyesha matumizi kwenye menu bar ya macOS.
- CCS, clausona, CAAM, clauth, ccswap na Claude Switcher husimamia pia Codex na agents wengine wa kuandika msimbo.
- clausona pia huwasha na kuzima viendelezi kwa kila akaunti (`ccam ext` ya ccam huvionyesha tu), hufuatilia yenyewe gharama ya tokeni kwenye kompyuta (ccam huiachia kazi hiyo [ccusage](https://ccusage.com): `ccam ccusage`), na huja na plugins za Claude Code zinazoendesha makundi ya workers katika tmux na terminal nyingine.
- CAAM, CCSwitcher na Claude Switcher husakinishwa kwa Homebrew, na clauth na CAAM hutia sahihi checksum za matoleo yao. ccam husakinishwa kwa script yake, kifurushi cha `.deb` au `go install`, na hukagua checksum bila sahihi.

## Ipi inakufaa?

Chagua zana inayobadilisha taarifa za kuingia ikiwa unatumia akaunti moja kwa wakati mmoja, au ikiwa unataka kipindi kinachoendelea kibadili akaunti bila kuanzishwa upya, hata kabla ya kufikia kikomo. Chagua ccam ikiwa unataka akaunti sambamba, usanidi mmoja unaoshirikiwa, mazungumzo yale yale katika akaunti inayofuata na, kwa chaguo-msingi, hakuna kinachoendeshwa kando ya Claude Code, kwenye Linux, macOS au Windows. Ikiwa huhitaji kushiriki chochote, [alias za kawaida za shell](/compare/aliases) zinatosha.

Kama unaruhusiwa kutumia zaidi ya akaunti moja au la, hilo hutegemea masharti yanayohusu kila akaunti. Soma masharti hayo kabla ya kuanza.

**Viti vya Team na Enterprise.** Akaunti zinapochaguliwa kiotomatiki (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kitufe `n` cha dashibodi na, ukishaiwasha, [`auto_switch`](/features/auto-switch)), ccam hubadili pia kati ya viti vya shirika lile lile la Claude Team au Enterprise, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.
