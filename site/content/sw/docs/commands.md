---
title: "Marejeo ya amri"
metaTitle: "Marejeo ya amri za ccam"
description: "Kila amri na chaguo la ccam, kuanzia ccam add na ccam <name> hadi ccam usage, ccam next na ccam doctor."
updated: 2026-12-27
order: 5
translation: machine
sourceHash: "f980f020b5f4"
---

Weka `--dry-run` kabla ya amri ili kuona ingefanya nini bila kuifanya, kwa mfano `ccam --dry-run work`. Hutumika unapoanzisha Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) na pamoja na `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` na `doctor --fix`. Amri zinazosoma tu, kama `list`, `usage`, `share` na `ext`, huikubali, lakini hazibadilishi chochote kwa vyovyote vile. Amri nyingine zote huikataa badala ya kuendeshwa, ikiwemo `group rename`.

<!-- commands -->

## Kuongeza na kuondoa akaunti

- `ccam add` hufungua msaidizi wa usanidi (wizard): jina, kuingia, vikundi na njia fupi.
- `ccam add work --group default --group team` huongeza `work` bila msaidizi wa usanidi na huiweka katika vikundi vyote viwili.
- `ccam add side --shortcut ccside` huunda pia amri `ccside`, inayoanzisha `side`.
- `ccam add ci --no-login` huunda `ci` bila kuingia; ingia baadaye kwa `ccam login ci`.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` huongeza akaunti inayotumia ufunguo wa API badala ya taarifa za kuingia za Claude. ccam husoma ufunguo kila inapoanzisha akaunti na kamwe haiuhifadhi ([Akaunti za ufunguo wa API](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` huongeza akaunti inayoingia kwa tokeni kutoka `claude setup-token`, inayosomwa kila inapoanzishwa kwa njia ile ile ([Akaunti za setup-token](/features/api#setup-token-accounts)).
- `ccam login --expired` hukuongoza kuingia, moja baada ya nyingine, kwa kila akaunti ambayo taarifa zake za kuingia hazifanyi kazi tena, zikiwemo zile ambazo Claude Code ilizifuta.
- `ccam logout side` hutoka kwenye akaunti ya `side`, na huuliza kwanza ikiwa kuingia kwenye seva za MCP kutaondoka pamoja na taarifa za kuingia.
- `ccam rename work job` hubadilisha jina la `work` kuwa `job`. Kwenye macOS folda hubaki na jina lake, kwa sababu Keychain huhifadhi taarifa za kuingia chini ya njia ya folda.
- `ccam remove side` huuliza kwanza, kisha hutoka kwenye akaunti inayosimamiwa na ccam (ambayo ccam iliunda folda yake, tofauti na iliyosajiliwa kwa `ccam import`), isipokuwa ikiwa akaunti nyingine ina taarifa zile zile za kuingia, na huhamisha folda yake kwenda `~/.local/share/ccam/trash`. Kuondoa akaunti iliyosajiliwa pale ilipo huitoa katika vikundi vyake na huacha ndani ya folda yake nakala ya kila kipengele kilichoshirikiwa.
- `ccam import ~/.claude-old --name old` husajili folda uliyo nayo tayari kama `old`, pale ilipo; ccam kamwe haihamishi wala hainakili taarifa za kuingia.

`ccam import` bila folda hutafuta `~/.claude` na `~/.claude-*` na huuliza kuhusu kila moja; folda inayoshindikana huripotiwa kama `Skipped <path>: <reason>` na nyingine husajiliwa. Ikiwa jina la folda tayari limechukuliwa, isajili folda hiyo peke yake kwa `ccam import <folder> --name <name>`.

`ccam rename`, `ccam remove` na amri za `ccam group` hukataa kubadilisha akaunti wakati Claude Code inaendeshwa kama akaunti hiyo, bila kujali ilianzishwa vipi (vikiwemo vipindi vya chinichini). Funga kipindi kwanza. Pia hukataa wakati badiliko la vikundi bado halijakamilika: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` huchapisha kila akaunti pamoja na namba yake, njia fupi, barua pepe na folda. Safu (array) yake ya `groups` huorodhesha vikundi vya akaunti, na kitu (object) chake cha `share` huoanisha kila kipengele (`mcp`, `settings`, `memory`, `extensions`, `history`) na kikundi kinakotoka, au `local`.

## Kuanzisha Claude Code

`ccam <name|number> [arguments]` huanzisha Claude Code kama akaunti hiyo. ccam haisomi hoja zinazofuata jina; huzipitisha kwa `claude` kwa mpangilio ule ule, na standard input, msimbo wa kutoka na ishara (signals) hutenda sawasawa na ilivyo kwa `claude` yenyewe. `--` baada ya jina ni ya hiari.

`ccam` yenye hoja lakini bila jina la akaunti, kama `ccam -p "summarise"`, hutumia akaunti iliyowekwa kwa folda ya sasa, au vinginevyo akaunti chaguo-msingi:

- `ccam folder work ~/code/company` huifanya `work` kuwa akaunti ndani ya `~/code/company` na kila folda iliyo chini yake.
- `ccam folder` huorodhesha folda hizo na akaunti inayotumika katika folda ya sasa.
- `ccam folder --remove ~/code/company` huondoa ingizo la folda hiyo.
- `ccam use work` huifanya `work` kuwa akaunti chaguo-msingi.

`--fallback` kabla ya jina la akaunti, kama katika `ccam --fallback work -p "fix the tests"`, ni kwa ajili ya uendeshaji wa `-p`/`--print`. Akaunti ikifikia kikomo chake cha matumizi, ccam huendesha amri ile ile tena kama akaunti iliyoingia yenye nafasi kubwa zaidi, na huchapisha matokeo ya uendeshaji uliokamilika pekee. Tazama [Akaunti kwa folda](/features/folder) na [Endesha tena kikomo kikifikiwa](/features/next#run-again-at-the-limit).

`--no-auto-switch` kabla ya jina la akaunti, kama katika `ccam --no-auto-switch work`, hubakiza kipindi hicho kwenye akaunti yake kikomo cha matumizi kikifikiwa, huku `auto_switch = true` ikihamisha vingine. Tazama [Kubakiza kipindi kimoja kwenye akaunti yake](/features/auto-switch#keep-one-session-on-its-account).

Njia fupi kama `ccwork` huanzisha akaunti yake kwa namna ile ile: `ccwork --resume` hufanya kile ambacho `ccam work --resume` hufanya. Tazama [Njia fupi](/docs/commands#shortcuts) hapa chini.

## Njia fupi

- `ccam shortcut work ccwork` huunda njia fupi `ccwork` kwa `work`, au hubadilisha jina la njia fupi iliyopo.
- `ccam shortcut work` huionyesha.
- `ccam shortcut work --remove` huifuta.

Njia fupi ni amri unayoipa jina mwenyewe, inayoanzisha Claude Code kama akaunti moja. Sawa na `ccam work`, hupitisha kila hoja kwa Claude Code bila kuibadilisha, kwa hiyo `ccwork --resume` na `ccwork -p "hi"` hufanya kazi kama unavyotarajia. Ni kiungo kinachoelekea ccam katika `~/.local/bin`.

Njia fupi ni za hiari. Msaidizi wa usanidi wa `ccam add` huuliza kama uiunde, `ccam add <name> --shortcut <command>` huiunda bila kuuliza, na `ccam list` huonyesha njia fupi ya kila akaunti, au `-` ikiwa haina.

Majina hutumia herufi a-z, 0-9, `.`, `-` na `_`. Jina haliwezi kuwa amri ya ccam, njia fupi ya akaunti nyingine, jina la programu nyingine iliyo kwenye `PATH` yako, wala faili katika `~/.local/bin` ambayo ccam haikuiunda, kama nakala au kiungo chako mwenyewe cha ccam. Njia fupi iliyohaririwa kwa mkono katika `config.toml` ikivunja kanuni hizi, ikiwa ni `claude` au `ccam`, au ikiwa imepewa akaunti mbili, `config.toml` hushindwa kupakiwa, na hitilafu hutaja akaunti husika.

`ccam rename` hubakiza jina la njia fupi, na `ccam remove` hufuta njia fupi pamoja na akaunti. `ccam shims install` huunda upya viungo vya akaunti zote, kwa mfano baada ya kuhamisha ccam; faili inayozuia njia fupi moja haizuii nyingine.

## Matumizi na kubadili akaunti

- `ccam usage` (au `ccam u`) huonyesha matumizi ya saa 5 na ya wiki ya kila akaunti. `--watch` huyaonyesha upya kila sekunde 60, `--json` huyachapisha kwa ajili ya script, na `--source claude` huiachia Claude Code iyaangalie, hivyo ccam haitumi tokeni yoyote. `--usable-first` huweka akaunti zenye nafasi mwanzoni.
- `ccam usage import` huchukua matumizi yaliyopimwa na kompyuta nyingine ([Matumizi kutoka kompyuta nyingine](/features/usage#usage-from-another-computer)).
- `ccam tokens` hukokotoa tokeni ambazo kila akaunti na kila prompt ilituma na kupokea katika saa 24 zilizopita ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` huendeleza mazungumzo ya mwisho ya folda hii kwenye akaunti inayofuata; kwa `--brief`, huyaendeleza kama mazungumzo mapya yanayoanza na muhtasari wa yale ya mwisho.
- `ccam next --auto` huanzisha akaunti yenye nafasi kubwa zaidi. `--max-usage 80` hupendelea akaunti zilizo chini ya 80%, na `--wait` husubiri dirisha lianze upya ikiwa hakuna akaunti yenye nafasi.
- `ccam next -c --auto --dsp` hufanya yote mawili na huanzisha Claude Code kwa `--dangerously-skip-permissions`.
- `ccam pick` huchapisha akaunti yenye nafasi kubwa zaidi kwa ajili ya script, na `ccam "$(ccam pick)" -p "…"` huanzisha worker kwenye akaunti hiyo.
- `ccam agent "…"` huendesha kazi kama akaunti nyingine, kama subagent, na `ccam agent --resume <id> "…"` huendeleza kazi na agent huyo.
- `ccam agents` huorodhesha vipindi vya chinichini vya kila akaunti, na `ccam attach 49ec0028` hufungua kimoja, kwa ID au jina lake, kama akaunti iliyokianzisha.
- `ccam ccusage claude daily` huripoti tokeni na gharama za Claude Code katika akaunti zote kwa kutumia ccusage, na `ccam ccusage -a work blocks --active` huonyesha kipande (block) cha saa 5 kinachoendelea sasa kwa akaunti moja.

**Viti vya Team na Enterprise.** Akaunti zinapochaguliwa kiotomatiki (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kitufe `n` cha dashibodi na, ukishaiwasha, [`auto_switch`](/features/auto-switch)), ccam hubadili pia kati ya viti vya shirika lile lile la Claude Team au Enterprise, jambo linaloweza kukiuka masharti ya Anthropic. Soma [maswali yanayoulizwa mara kwa mara](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kisha wasiliana na shirika lako na Anthropic kabla ya kulitegemea.

- `next --auto`, `--fallback`, `ccam pick` na `ccam agent` huchagua kwa njia ile ile ([Jinsi ccam inavyochagua akaunti](/docs/account-selection)): kwanza akaunti zilizo chini ya `auto_max_usage` (`config.toml`, chaguo-msingi 100), kwa kufuata `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` au `balance`; kichupo cha Settings cha dashibodi huiweka), zikihesabu dirisha la wiki la `--model`. Kamwe hazichagui akaunti iliyofikia 100% (dirisha ambalo Claude Code iliripoti kuwa limejaa huhesabiwa kuwa 100% hadi lianze upya) wala akaunti ya ufunguo wa API, na hubaki ndani ya shirika la akaunti zinayoanzia (`--cross-org` au `cross_org = true` ili kutafuta nje yake). Kukiwa na `use_priority = true`, akaunti zenye namba ya chini zaidi ya `priority` ambazo bado zina nafasi huja kwanza ([Kipaumbele](/docs/account-selection#priority)).
- `--wait` hupokea thamani yake baada ya `=` (`--wait=2h`); thamani ikitenganishwa kwa nafasi tupu (space), chaguo hukataliwa pamoja na kidokezo. Ikiwa hakuna akaunti inayoweza kuchaguliwa, amri hizi hutoka kwa msimbo 75, au, kwa `--wait`, husubiri hadi dirisha la akaunti ya kwanza lianze upya.
- `ccam next --continue` huhamisha mazungumzo hata kati ya akaunti zisizoshiriki historia: katika hali hiyo Claude Code huyanakili kwenye akaunti mpya. Kwa `--brief`, badala yake akaunti mpya huanza mazungumzo mapya kutoka kwenye muhtasari wa mazungumzo ya mwisho, ambao ccam huuandika bila kutumia model ([`--brief`](/features/next#brief)).
- Tofauti na `ccam <name>`, `ccam next` husoma chaguo zake yenyewe, kwa hiyo chaguo za Claude Code huwekwa baada ya `--`; bila hiyo ccam husimama kwa `unknown flag`.
- `ccam agent` huendesha kazi kwa `claude -p` katika folda hii kama akaunti tofauti na ile inayoiita, kwa hali ya ruhusa na kiwango cha juhudi (effort) cha kipindi kinachoiita, na huchapisha jibu la mwisho la Claude. Akaunti hiyo ikifikia kikomo chake, mazungumzo huendelea kwenye akaunti nyingine ([Subagents kwenye akaunti nyingine](/features/agent)). Ndani ya herdr au Herdr app, `--pane` huendesha kazi badala yake kama Claude Code shirikishi kwenye kidirisha au terminal mpya, na inaweza kutumia pia akaunti inayoiita ([Katika herdr](/features/agent#in-herdr)).
- Ndani ya Claude Code, `/ccam:switch [account]` ya plugin hukabidhi mazungumzo kwa akaunti nyingine, na `ccam hook` ndiyo amri ambayo hooks zake huendesha.
- Ukiweka `auto_switch = true` katika `config.toml` (Linux na macOS; imezimwa kwa chaguo-msingi), hook ya kikomo pia humaliza kipindi shirikishi ambacho ccam ilikianzisha, na hukiendeleza kwenye akaunti nyingine yenye nafasi, lakini ya aina ile ile tu: kiti kingine cha shirika lile lile, au mpango mwingine wa binafsi ([`auto_switch`](/features/auto-switch)).

Tazama [Kuendelea kikomo kikifikiwa](/features/next), [Kuchagua akaunti kwa ajili ya script](/features/pick), [Subagents kwenye akaunti nyingine](/features/agent) na [Vipindi vya chinichini vya kila akaunti](/features/agents).

## Mipangilio

- `ccam config` huorodhesha kila mpangilio na thamani yake, na `ccam config --help` hueleza kila mmoja.
- `ccam config set auto_max_usage 80` hubadilisha mpangilio, baada ya kukagua thamani.
- `ccam config set work.auto false` huiacha `work` nje ya chaguzi za kiotomatiki; `ccam work` bado huianzisha.
- `ccam config set work.slot 1` hubadilisha namba ya `work`. Namba inayotumika tayari hubadilishwa na ya akaunti nyingine.
- `ccam config unset auto_max_usage` hurudisha mpangilio kwenye chaguo-msingi.

Mipangilio ya akaunti moja huandikwa `<account>.<setting>`: `auto`, `max_usage`, `priority` na `slot`. `ccam config get <setting>` huchapisha thamani moja kwa ajili ya script, na `ccam config path` huchapisha mahali `config.toml` ilipo. Kinachofanywa na mipangilio ya uchaguzi wa kiotomatiki kimeelezwa kwenye [Jinsi ccam inavyochagua akaunti](/docs/account-selection#settings).

## Menu bar na Claude Desktop

- `ccam menubar install` huweka matumizi ya kila akaunti kwenye menu bar ya macOS, kupitia [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). Menyu hiyo pia hufungua Claude Code kama akaunti fulani, huweka akaunti chaguo-msingi na huzima au kuwasha uchaguzi wa kiotomatiki kwa akaunti. `ccam menubar uninstall` huiondoa.
- `ccam desktop work` hufungua dirisha la Claude Desktop kwa ajili ya `work`, kando ya dirisha lako la kawaida na yale ya akaunti zako nyingine. `ccam desktop` huorodhesha madirisha hayo, na `ccam desktop work --delete` hufuta folda ya moja.

`ccam desktop` ni ya majaribio na hufanya kazi kwenye macOS na Windows. Kila dirisha ni programu iliyosakinishwa, iliyoanzishwa kwa folda ya data yake yenyewe kwa `--user-data-dir`. Anthropic haielezi chaguo hilo kwa Claude Desktop, kwa hiyo toleo la baadaye linaweza kuacha kulikubali. Ingia mara moja kwenye kila dirisha: ccam haunakili taarifa zozote za kuingia na haikagui ni akaunti ipi unayoingia nayo. Claude Desktop yako ya kawaida na data yake havisomwi wala kubadilishwa. Kwenye Windows programu lazima isakinishwe kwa kila mtumiaji, na dirisha lililofungwa huendelea kuendeshwa hadi uchague **File**, kisha **Exit**.

## Kushiriki

- `ccam group` huorodhesha vikundi, kile ambacho kila kimoja hushiriki na akaunti zake.
- `ccam group add team --items history --members work,side` huunda kikundi `team`, kinachoshiriki historia ya mazungumzo kati ya `work` na `side`.
- `ccam group set default --add history` huifanya kila akaunti iliyo katika `default` ianze kushiriki historia.
- `ccam group join team personal` huiweka `personal` katika `team`.
- `ccam group leave team side --fresh` huitoa `side` katika `team`; kwa `--fresh` huanza bila vipengele vya kikundi badala ya kuanza na nakala yake.
- `ccam share work` huonyesha kile ambacho `work` hushiriki, na kupitia kikundi kipi.

Kikundi hushiriki vipengele kati ya akaunti zake; akaunti inaweza kuwa katika vikundi kadhaa, lakini kila kipengele hutoka kwenye kikundi kimoja tu. Tazama [kushiriki kati ya akaunti](/features/share).

## Kunakili usanidi uliopo

- `ccam migrate` hunakili `~/.claude` kwenye kikundi cha `default`.
- `ccam --dry-run migrate` huonyesha mpango bila kunakili chochote.
- `ccam migrate ~/.claude-work --group work --settings --mcp` hunakili `settings.json` na seva za MCP za `~/.claude-work` pekee, kwenye kikundi `work`.
- `ccam migrate --history --yes` hunakili historia ya mazungumzo pekee, bila kuuliza.

`ccam migrate` hunakili `settings.json`, `CLAUDE.md`, viendelezi na seva za MCP za mtumiaji kutoka folda ya Claude Code kwenda kwenye kikundi, ili kila akaunti inayoshiriki vipengele hivyo ivipate. Folda yenyewe husomwa tu.

- `--settings`, `--memory`, `--extensions`, `--mcp` na `--history` hunakili vipengele unavyovitaja pekee. Bila chaguo hizo, kwenye terminal orodha ya kuteua hukuruhusu kuchagua, kila kitu kikiwa kimeteuliwa isipokuwa historia ya mazungumzo; mahali pengine kila kitu hunakiliwa isipokuwa historia ya mazungumzo.
- `--mcp` inaweza kutumika hata wakati `~/.claude` ni tupu au haipo, mradi `~/.claude.json` ina seva.
- `-g` au `--group` huchagua kikundi.
- `-y` au `--yes` hunakili bila kuuliza, na faili ikitofautiana hubakiza nakala ya kikundi.

Taarifa za kuingia kwenye seva za MCP hazinakiliwi, kwa sababu nakala yake ingewatoa wengine wanaozitumia; mpango hutaja akaunti zinazopaswa kuingia kwa `/mcp`. Tazama [kunakili usanidi uliopo](/features/migrate).

## Seva za MCP

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` huongeza seva inayoendesha amri, kwa kila akaunti ya kikundi.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` huongeza seva ya mbali, pamoja na header inayotumwa katika kila ombi.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` huongeza seva kutoka JSON ya aina ambayo `claude mcp add-json` hupokea.
- `ccam mcp list` huorodhesha seva za kila kikundi, pamoja na zile ambazo akaunti moja tu inazo.
- `ccam mcp import work gh` huhamisha seva `gh`, ambayo `work` pekee inayo, kwenda kwenye kikundi chake.
- `ccam mcp remove fs` huondoa seva kwenye kikundi.

`ccam mcp import <account>` huhamisha seva ambazo akaunti hiyo pekee inazo kwenda kwenye kikundi chake, zikiwemo zile ilizo nazo kwa folda moja tu (`claude mcp add` ya kawaida), ambazo baada ya hapo hupakiwa katika kila folda. Seva ambayo kikundi tayari kinatumia jina lake kwa ufafanuzi tofauti huachwa; ongeza `--force` ili kubadilisha nakala ya kikundi, ambayo ccam huihifadhi kwanza kama nakala rudufu.

## Matengenezo

- `ccam doctor` hukagua usanidi wa ccam bila kubadilisha chochote; `ccam doctor --fix` hurekebisha kilicho salama kurekebisha, pamoja na nakala rudufu ([Kukagua na kurekebisha](/features/doctor)).
- `ccam statusline install` huweka jina la akaunti na matumizi yake kwenye mstari wa hali (status line) wa Claude Code.
- `ccam ext` huonyesha skills, commands, seva za MCP na hooks za kila akaunti, pamoja na matatizo yanayozizuia kupakiwa.
- `ccam shims install` huunda upya viungo vya njia fupi.
- `ccam update` husakinisha toleo jipya zaidi la ccam, na `ccam update --check` husema tu kama kuna toleo jipya zaidi.
- `ccam uninstall` huondoa kila akaunti, folda za ccam na ccam yenyewe.
- `ccam version`, `ccam -v` na `ccam --version` huchapisha toleo.
- `ccam completion bash` huchapisha script ya ukamilishaji (completion) kwa bash; `zsh`, `fish` na `powershell` hufanya kazi vivyo hivyo.

`ccam update` hukagua checksum ya SHA-256 ya toleo kabla ya kuliweka mahali pa ccam, na `--version v0.2.0` husakinisha toleo mahususi. ccam iliyosakinishwa kutoka kifurushi cha `.deb` husasishwa kwa apt badala yake. Tazama [kusasisha](/docs/install#update).

`ccam uninstall` huorodhesha kile itakachoondoa na huuliza kwanza: kila akaunti kama `ccam remove` inavyofanya, amri za njia fupi, folda za ccam na amri ya `ccam`. Folda iliyosajiliwa pale ilipo (imported) haihamishwi. Tazama [kuondoa ccam](/docs/install#uninstall).

## Faili

| Njia | Yaliyomo |
| --- | --- |
| `~/.config/ccam/config.toml` | Akaunti, vikundi na mipangilio (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Mipangilio huwekwa juu kabisa, kabla ya `[[group]]`, `[[profile]]` au `[[folder]]` ya kwanza: mpangilio ulio chini ya jedwali huwa sehemu ya jedwali hilo, kwa hiyo ccam huonya kuhusu mpangilio huo katika kila uanzishaji na katika `ccam doctor`, na amri zinazohifadhi usanidi hukataa hadi uhamishwe. ccam inapohifadhi faili, huweka maoni (comments) yaliyo juu na baada ya mipangilio, majedwali na akaunti; pia yale ya akaunti au kikundi unachobadilisha jina; yale ya akaunti unayoiondoa hupotea, na pia maoni yaliyo ndani ya thamani inayochukua mistari kadhaa |
| `~/.local/share/ccam/profiles/<name>/` | `CLAUDE_CONFIG_DIR` ya kila akaunti |
| `~/.local/share/ccam/desktop/<name>/` | Folda ya data ya dirisha la Claude Desktop la kila akaunti |
| `~/.local/share/ccam/groups/<group>/` | Mipangilio, seva za MCP, viendelezi na historia vinavyoshirikiwa |
| `~/.local/state/ccam/` | Cache ya matumizi, rekodi za vikomo, kufuli, maelezo na hali nyingine (tazama orodha iliyo chini ya jedwali) |
| `~/.local/bin/<shortcut>` | Amri za njia fupi kama `ccwork`, ambazo ni viungo vinavyoelekea ccam |

Folda ya hali huhifadhi:

- cache ya matumizi na rekodi za vikomo (`usage/<name>.json`, `usage/<name>.limit.json`);
- nyakati ambazo kila akaunti ilitumika mwisho;
- alama za vipindi na kufuli (`locks/`);
- njia fupi ambazo ccam iliziunda (`shortcuts.json`);
- badiliko la vikundi ambalo halijakamilika (`group-change.json`);
- kile ambacho `~/.claude` na `~/.claude.json` vilikuwa navyo ccam ilipoangalia mara ya mwisho, ili dashibodi ionyeshe tu kilichobadilika tangu hapo (`claude-home.json`);
- maelezo ambayo `/ccam:switch` na hook ya kikomo huacha (`handoff/<account>/<session>.json`);
- lini `ccam pick`, `ccam agent` au `auto_switch` ilichagua kila akaunti mara ya mwisho (`picks/<name>`; kila uchaguzi huzingatiwa kwa dakika 2);
- lini mazungumzo yalihamia akaunti nyingine, na kwa ipi, yakihifadhiwa siku 180 (`moves/<session id>`);
- muhtasari wa `--brief`, unaohifadhiwa kwa siku 7 (`brief/<session>.md`);
- mazungumzo ambayo `ccam agent` iliendesha, yanayohifadhiwa kwa siku 30 (`agent/<session id>.json`).

Ukiweka `XDG_CONFIG_HOME`, `XDG_DATA_HOME` au `XDG_STATE_HOME`, folda hizi huhamia mahali pengine. Kwenye Windows, `~` ni `%USERPROFILE%` na njia fupi ni `<shortcut>.exe`.
