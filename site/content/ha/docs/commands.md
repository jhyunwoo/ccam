---
title: "Bayanin umarnai"
metaTitle: "Bayanin umarnan ccam"
description: "Kowane umarni da zaɓi na ccam, tun daga ccam add da ccam <name> har zuwa ccam usage, ccam next da ccam doctor."
updated: 2026-12-27
order: 5
translation: machine
sourceHash: "f980f020b5f4"
---

Ka saka `--dry-run` a gaban umarni don ganin abin da zai yi ba tare da ya yi shi ba, misali `ccam --dry-run work`. Yana aiki wajen fara Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`), da kuma tare da `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` da `doctor --fix`. Umarnan da karatu kawai suke yi, kamar `list`, `usage`, `share` da `ext`, suna karɓar sa, amma dama ba sa canza komai. Sauran suna ƙin sa maimakon su gudana, har da `group rename`.

<!-- commands -->

## Ƙarawa da cire asusai

- `ccam add` yana buɗe mataimakin saitawa: suna, shiga, rukunoni da gajeren umarni.
- `ccam add work --group default --group team` yana ƙara `work` ba tare da mataimakin ba, ya saka shi a rukunonin biyu.
- `ccam add side --shortcut ccside` yana kuma ƙirƙirar umarnin `ccside`, wanda ke fara `side`.
- `ccam add ci --no-login` yana ƙirƙirar `ci` ba tare da shiga ba; za ka shiga daga baya da `ccam login ci`.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` yana ƙara asusun da ke amfani da API key maimakon shigar Claude. ccam yana karanta key ɗin a kowace farawa, kuma ba ya ajiye shi ko kaɗan ([Asusan API key](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` yana ƙara asusun da ke shiga da token daga `claude setup-token`, wanda ake karantawa a kowace farawa haka nan ([Asusan setup-token](/features/api#setup-token-accounts)).
- `ccam login --expired` yana shigar da kowane asusu da shigarsa ta daina aiki, ɗaya bayan ɗaya, har da shigar da Claude Code ya share.
- `ccam logout side` yana fitar da `side` daga shiga, kuma yana fara tambaya idan shigar sabobin MCP za ta tafi tare da ita.
- `ccam rename work job` yana sauya sunan `work` zuwa `job`. A macOS foldar tana riƙe sunanta, domin Keychain yana ajiye shigar a ƙarƙashin hanyar foldar.
- `ccam remove side` yana fara tambaya. Sannan yana fitar da asusun da ccam ke sarrafawa daga shiga (wanda ccam ya ƙirƙiri foldarsa, ba wanda aka yi wa rajista da `ccam import` ba), sai dai idan wani asusu yana riƙe da shiga iri ɗaya, ya kuma matsar da foldarsa zuwa `~/.local/share/ccam/trash`. Idan ka cire asusun da aka shigo da shi, ccam yana fitar da shi daga rukunoninsa, ya bar kwafin kowane abin da ake rabawa a foldarsa.
- `ccam import ~/.claude-old --name old` yana yi wa foldar da kake da ita rajista da sunan `old`, a inda take; ccam ba ya taɓa matsarwa ko kwafar shiga.

`ccam import` ba tare da folda ba yana neman `~/.claude` da `~/.claude-*`, ya tambaye ka game da kowace ɗaya. Idan wata folda ta gaza, ccam yana cewa `Skipped <path>: <reason>`, sannan ya yi wa sauran rajista. Idan an riga an ɗauki sunan wata folda, ka shigo da wannan foldar ita kaɗai da `ccam import <folder> --name <name>`.

`ccam rename`, `ccam remove` da umarnan `ccam group` suna ƙin canza asusu muddin Claude Code yana aiki da wannan asusun, ko ta yaya aka fara shi (har da zaman bayan fage). Ka rufe zaman tukuna. Suna kuma ƙi idan wani canjin rukuni bai kammala ba: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` yana buga kowane asusu tare da lambarsa (slot), gajeren umarninsa, imel ɗinsa da foldarsa. Array ɗin `groups` yana lissafa rukunonin asusun, object ɗin `share` kuma yana nuna, ga kowane abu (`mcp`, `settings`, `memory`, `extensions`, `history`), rukunin da yake fitowa daga cikinsa, ko `local`.

## Fara Claude Code

`ccam <name|number> [arguments]` yana fara Claude Code da wannan asusun. ccam ba ya karanta arguments da ke bayan sunan; yana miƙa su ga `claude` a tsarinsu, kuma standard input, lambar fita da signals suna aiki daidai kamar yadda suke a `claude` kansa. `--` bayan sunan ba dole ba ne.

`ccam` tare da arguments amma ba tare da sunan asusu ba, kamar `ccam -p "summarise"`, yana amfani da asusun da aka saita wa foldar da kake ciki, in ba haka ba asusun tsoho:

- `ccam folder work ~/code/company` yana mai da `work` asusun da ake amfani da shi a cikin `~/code/company` da kowace folda da ke ƙarƙashinta.
- `ccam folder` yana lissafa waɗannan foldoji, da asusun da ake amfani da shi a foldar da kake ciki.
- `ccam folder --remove ~/code/company` yana cire shigarwar wannan foldar.
- `ccam use work` yana mai da `work` asusun tsoho.

`--fallback` a gaban sunan asusun, kamar a `ccam --fallback work -p "fix the tests"`, na gudun `-p`/`--print` ne. Idan asusun ya kai iyakar amfaninsa, ccam yana sake gudanar da umarnin da asusun da ya fi sarari a cikin asusan da ke da shiga, sannan ya buga output na gudun da ya kammala kaɗai. Duba [Asusai bisa folda](/features/folder) da [Sake gudanarwa a iyaka](/features/next#run-again-at-the-limit).

`--no-auto-switch` a gaban sunan asusun, kamar a `ccam --no-auto-switch work`, yana riƙe wannan zaman a asusunsa a iyakar amfani, yayin da `auto_switch = true` yake matsar da sauran. Duba [Riƙe zama ɗaya a asusunsa](/features/auto-switch#keep-one-session-on-its-account).

Gajeren umarni kamar `ccwork` yana fara asusunsa haka nan: `ccwork --resume` yana yin abin da `ccam work --resume` ke yi. Duba [Gajerun umarni](/docs/commands#shortcuts) a ƙasa.

## Gajerun umarni

- `ccam shortcut work ccwork` yana ƙirƙirar gajeren umarnin `ccwork` ga `work`, ko ya sauya sunan wanda yake da shi.
- `ccam shortcut work` yana nuna shi.
- `ccam shortcut work --remove` yana goge shi.

Gajeren umarni wani umarni ne da kai da kanka ka sa masa suna, wanda ke fara Claude Code da asusu ɗaya. Kamar `ccam work`, yana miƙa kowane argument ga Claude Code ba tare da canji ba, don haka `ccwork --resume` da `ccwork -p "hi"` suna aiki kamar yadda kake tsammani. A zahiri, mahaɗi ne zuwa ccam a cikin `~/.local/bin`.

Gajerun umarni ba dole ba ne. Mataimakin `ccam add` yana tambaya ko ya ƙirƙiri ɗaya, `ccam add <name> --shortcut <command>` yana ƙirƙirar ɗaya ba tare da tambaya ba, kuma `ccam list` yana nuna gajeren umarnin kowane asusu, ko `-` idan ba shi da shi.

Sunaye suna amfani da haruffan a-z, 0-9, `.`, `-` da `_`. Suna ba zai iya zama umarnin ccam ba, ko gajeren umarnin wani asusu, ko sunan wani shiri a `PATH` ɗinka, ko kuma fayil a `~/.local/bin` da ba ccam ne ya ƙirƙira shi ba, kamar kwafin ccam naka ko mahaɗinka zuwa gare shi. Idan ka gyara gajeren umarni da hannu a `config.toml` har ya karya waɗannan ƙa'idodi, ko ya zama `claude` ko `ccam`, ko ka ba asusu biyu shi, `config.toml` zai kasa lodawa, kuma ccam zai ambaci asusun.

`ccam rename` yana barin sunan gajeren umarnin yadda yake, `ccam remove` kuma yana goge gajeren umarnin tare da asusun. `ccam shims install` yana sake ƙirƙirar mahaɗan dukan asusai, misali bayan ka matsar da ccam; fayil da ke tare hanyar gajeren umarni ɗaya ba ya hana sauran.

## Amfani da sauyawa

- `ccam usage` (ko `ccam u`) yana nuna amfanin awa 5 da na mako na kowane asusu. `--watch` yana sake zana shi duk bayan daƙiƙa 60, `--json` yana buga shi don rubutun umarni, `--source claude` kuma yana barin Claude Code ya nemo shi, don haka ccam ba ya aika ko da token ɗaya. `--usable-first` yana sa asusan da ke da sarari su fara fitowa.
- `ccam usage import` yana ɗaukar amfanin da wata kwamfuta ta auna ([Amfani daga wata kwamfuta](/features/usage#usage-from-another-computer)).
- `ccam tokens` yana ƙirga tokens da kowane asusu da kowane prompt ya aika ya karɓa cikin awa 24 da suka wuce ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` yana ci gaba da tattaunawar ƙarshe ta wannan foldar da asusu na gaba; da `--brief`, a matsayin sabuwar tattaunawa daga taƙaitawar ta ƙarshe.
- `ccam next --auto` yana fara asusun da ya fi sarari. `--max-usage 80` yana fifita asusan da ke ƙasa da 80%, `--wait` kuma yana jiran sake saiti idan babu asusun da ke da sarari.
- `ccam next -c --auto --dsp` yana yin duka biyun, kuma yana fara Claude Code da `--dangerously-skip-permissions`.
- `ccam pick` yana buga asusun da ya fi sarari don rubutun umarni, `ccam "$(ccam pick)" -p "…"` kuma yana fara worker a kansa.
- `ccam agent "…"` yana gudanar da aiki da wani asusu, kamar subagent, `ccam agent --resume <id> "…"` kuma yana ba wannan agent ɗin ƙarin aiki.
- `ccam agents` yana lissafa zaman bayan fage na kowane asusu, `ccam attach 49ec0028` kuma yana buɗe ɗaya, ta ID ko sunansa, da asusun da ya fara shi.
- `ccam ccusage claude daily` yana ba da rahoton tokens da kuɗin Claude Code na dukan asusai ta ccusage, `ccam ccusage -a work blocks --active` kuma yana nuna toshen awa 5 na yanzu na asusu ɗaya.

**Kujerun Team da Enterprise.** Zaɓin asusu na atomatik (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` a dashboard, da kuma [`auto_switch`](/features/auto-switch) da zarar ka kunna shi) yana kuma sauyawa tsakanin kujerun ƙungiyar Claude Team ko Enterprise ɗaya, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi.

- `next --auto`, `--fallback`, `ccam pick` da `ccam agent` suna bin ƙa'idar zaɓi iri ɗaya ([Yadda ccam ke zaɓar asusu](/docs/account-selection)): asusan da ke ƙasa da `auto_max_usage` (`config.toml`, tsoho 100) suna zuwa farko, bisa `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` ko `balance`; shafin Settings na dashboard yana saita shi), kuma suna la'akari da tagar mako ta `--model`. Ba sa taɓa zaɓar asusun da ya kai 100% (tagar da Claude Code ya ce ta cika tana ƙirguwa a 100% har zuwa sake saitinta) ko shigar API key, kuma suna zama a cikin ƙungiyar asusun da suka taso daga gare shi (`--cross-org` ko `cross_org = true` don duba sauran ƙungiyoyi). Idan `use_priority = true`, asusan da ke da mafi ƙarancin lambar `priority` kuma har yanzu suna da sarari suna zuwa farko ([Fifiko](/docs/account-selection#priority)).
- `--wait` yana karɓar ƙimarsa bayan `=` (`--wait=2h`); idan ka raba su da tazara, ccam yana ƙin sa tare da shawara. Idan babu asusun da za a iya zaɓa, suna fita da lamba 75, ko kuma, da `--wait`, suna jiran asusu na farko ya sake saitawa.
- `ccam next --continue` yana kai tattaunawa wani asusu har ma tsakanin asusan da ba sa raba tarihi: a lokacin, Claude Code yana kwafar ta zuwa sabon asusun. Da `--brief`, sabon asusun yana fara sabuwar tattaunawa maimakon haka, daga taƙaitawar da ccam ke rubutawa game da ta ƙarshe ba tare da model ba ([`--brief`](/features/next#brief)).
- Ba kamar `ccam <name>` ba, `ccam next` yana karanta zaɓuɓɓukansa da kansa, don haka zaɓuɓɓukan Claude Code suna zuwa bayan `--`; idan babu shi, ccam yana tsayawa da `unknown flag`.
- `ccam agent` yana gudanar da aiki da `claude -p` a wannan foldar, da wani asusu ba wanda aka kira shi daga cikinsa ba, a yanayin izini da matakin ƙoƙari na zaman da ya kira shi, sannan ya buga amsar Claude ta ƙarshe. Idan wannan asusun ya kai iyakarsa, tattaunawar tana ci gaba da wani asusu ([Subagents a kan wasu asusai](/features/agent)). A cikin herdr ko Herdr app, `--pane` yana gudanar da aikin a matsayin Claude Code na mu'amala a sabon pane ko terminal maimakon haka, kuma yana iya amfani da asusun da ya kira shi ma ([A cikin herdr](/features/agent#in-herdr)).
- A cikin Claude Code, `/ccam:switch [account]` na plugin ɗin yana miƙa tattaunawa ga wani asusu, `ccam hook` kuma shi ne abin da hooks ɗinsa ke gudanarwa.
- Da `auto_switch = true` a `config.toml` (Linux da macOS; a kashe yake ta tsohuwa), hook na iyaka yana kuma rufe zaman mu'amala da ccam ya fara, ya ci gaba da shi a wani asusu mai sarari, amma sai asusu irin nasa: wata kujera ta wannan ƙungiyar, ko wani tsarin kai ([`auto_switch`](/features/auto-switch)).

Duba [Ci gaba idan an kai iyaka](/features/next), [Zaɓar asusu don rubutun umarni](/features/pick), [Subagents a kan wasu asusai](/features/agent) da [Zaman bayan fage na kowane asusu](/features/agents).

## Saituna

- `ccam config` yana lissafa kowane saiti da ƙimarsa, `ccam config --help` kuma yana bayyana kowanne.
- `ccam config set auto_max_usage 80` yana canza saiti, bayan ya duba ƙimar.
- `ccam config set work.auto false` yana cire `work` daga zaɓin atomatik; `ccam work` har yanzu yana fara shi.
- `ccam config set work.slot 1` yana canza lambar `work`. Idan an riga an yi amfani da lambar, ana musanya.
- `ccam config unset auto_max_usage` yana mayar da saiti kan tsohonsa.

Ana rubuta saitunan asusu ɗaya a matsayin `<account>.<setting>`: `auto`, `max_usage`, `priority` da `slot`. `ccam config get <setting>` yana buga ƙima ɗaya don rubutun umarni, `ccam config path` kuma yana buga inda `config.toml` yake. Abin da saitunan zaɓin atomatik ke yi yana a [Yadda ccam ke zaɓar asusu](/docs/account-selection#settings).

## Menu bar da Claude Desktop

- `ccam menubar install` yana sa amfanin kowane asusu a menu bar na macOS, ta [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). Menu ɗin yana kuma buɗe Claude Code a matsayin asusu, yana saita asusun tsoho, yana kashewa da kunna zaɓin atomatik ga asusu. `ccam menubar uninstall` yana cire shi.
- `ccam desktop work` yana buɗe taga ta Claude Desktop ga `work`, kusa da ta yau da kullum da na sauran asusanka. `ccam desktop` yana lissafa tagogin, `ccam desktop work --delete` kuma yana goge foldar ɗaya.

`ccam desktop` na gwaji ne, kuma yana aiki a macOS da Windows. Kowace taga ita ce manhajar da aka girka, aka fara ta a foldar bayanai ta kanta da `--user-data-dir`. Anthropic ba ta rubuta wannan zaɓin ga Claude Desktop ba, don haka siga ta gaba za ta iya daina karɓarsa. Ka shiga sau ɗaya a kowace taga: ccam ba ya kwafar shiga, kuma ba ya duba asusun da ka shiga da shi. Ba a karanta ko canza Claude Desktop ɗinka na yau da kullum da bayanansa. A Windows dole a girka manhajar ga mai amfani ɗaya, kuma taga da aka rufe tana ci gaba da gudana har sai ka zaɓi **File**, sannan **Exit**.

## Rabawa

- `ccam group` yana lissafa rukunoni, abin da kowanne ke rabawa, da asusansa.
- `ccam group add team --items history --members work,side` yana ƙirƙirar rukunin `team`, wanda ke raba tarihin tattaunawa tsakanin `work` da `side`.
- `ccam group set default --add history` yana sa kowane asusu a `default` ya fara raba tarihi.
- `ccam group join team personal` yana saka `personal` a `team`.
- `ccam group leave team side --fresh` yana fitar da `side` daga `team`; da `--fresh`, asusun yana farawa ba tare da abubuwan rukunin ba, maimakon da kwafinsu.
- `ccam share work` yana nuna abin da `work` ke rabawa, da ta wane rukuni.

Rukuni yana raba abubuwa tsakanin asusansa. Asusu zai iya kasancewa a rukunoni da dama, amma kowane abu yana fitowa daga rukuni ɗaya kawai. Duba [rabawa tsakanin asusai](/features/share).

## Kwafar saitin da ke akwai

- `ccam migrate` yana kwafar `~/.claude` zuwa rukunin `default`.
- `ccam --dry-run migrate` yana nuna shirin, ba ya kwafar komai.
- `ccam migrate ~/.claude-work --group work --settings --mcp` yana kwafar `settings.json` da sabobin MCP na `~/.claude-work` kaɗai, zuwa rukunin `work`.
- `ccam migrate --history --yes` yana kwafar tarihin tattaunawa kaɗai, ba tare da tambaya ba.

`ccam migrate` yana kwafar `settings.json`, `CLAUDE.md`, extensions da sabobin MCP na mai amfani daga foldar Claude Code zuwa rukuni, don kowane asusu da ke raba waɗannan abubuwa ya same su. Karanta foldar kawai yake yi.

- `--settings`, `--memory`, `--extensions`, `--mcp` da `--history` suna kwafar abubuwan da ka ambata kaɗai. Idan babu su, a terminal ccam yana nuna jerin zaɓi don ka zaɓa, inda komai yake a zaɓe sai tarihin tattaunawa; a wasu wurare kuma yana kwafar komai sai tarihin tattaunawa.
- `--mcp` yana aiki ko da `~/.claude` babu komai a ciki, ko babu shi kwata-kwata, muddin `~/.claude.json` yana da sabobi.
- `-g` ko `--group` yana zaɓar rukunin.
- `-y` ko `--yes` yana kwafa ba tare da tambaya ba, kuma yana riƙe kwafin rukunin idan wani fayil ya bambanta.

ccam ba ya kwafar shigar sabobin MCP, domin shigar da aka kwafa tana fitar da sauran masu riƙe da ita daga shiga; shirin yana ambaton asusan da za su shiga da `/mcp`. Duba [kwafar saitin da ke akwai](/features/migrate).

## Sabobin MCP

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` yana ƙara sabar da ke gudanar da umarni, ga kowane asusu na rukunin.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` yana ƙara sabar nesa, tare da header da ake aikawa a kowace buƙata.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` yana ƙara sabar daga irin JSON ɗin da `claude mcp add-json` ke karɓa.
- `ccam mcp list` yana lissafa sabobin kowane rukuni, da waɗanda asusu ɗaya kaɗai ke da su.
- `ccam mcp import work gh` yana matsar da sabar `gh`, wadda `work` kaɗai ke da ita, zuwa rukuninsa.
- `ccam mcp remove fs` yana cire sabar daga rukunin.

`ccam mcp import <account>` yana matsar da sabobin da wannan asusun kaɗai ke da su zuwa rukuninsa, har da waɗanda yake da su a folda ɗaya kawai (`claude mcp add` ba tare da zaɓi ba), waɗanda daga nan za su riƙa lodawa a kowace folda. Idan rukunin ya riga ya yi amfani da sunan sabar ga wata ma'ana dabam, ccam yana tsallake ta; ka ƙara `--force` don maye gurbin kwafin rukunin, wanda ccam ke fara ajiye kwafinsa.

## Kulawa

- `ccam doctor` yana duba saitin ccam ba tare da canza komai ba; `ccam doctor --fix` yana gyara abin da babu haɗari a gyarawa, tare da kwafin ajiya ([Dubawa da gyarawa](/features/doctor)).
- `ccam statusline install` yana saka sunan asusun da amfaninsa a layin matsayi na Claude Code.
- `ccam ext` yana nuna skills, commands, sabobin MCP da hooks na kowane asusu, da matsalolin da ke hana su lodawa.
- `ccam shims install` yana sake ƙirƙirar mahaɗan gajerun umarni.
- `ccam update` yana girka saki mafi sabo na ccam, `ccam update --check` kuma faɗin ko akwai sabon saki kawai yake yi.
- `ccam uninstall` yana cire kowane asusu, foldojin ccam da ccam kansa.
- `ccam version`, `ccam -v` da `ccam --version` suna buga sigar ccam.
- `ccam completion bash` yana buga rubutun completion na bash; `zsh`, `fish` da `powershell` suna aiki haka nan.

`ccam update` yana duba SHA-256 checksum na sakin kafin ya maye gurbin ccam, `--version v0.2.0` kuma yana girka takamaiman saki. ccam da aka girka daga kunshin `.deb` kuwa, da apt ake sabunta shi. Duba [sabuntawa](/docs/install#update).

`ccam uninstall` yana lissafa abin da zai cire, ya fara tambaya: kowane asusu kamar yadda `ccam remove` ke yi, gajerun umarni, foldojin ccam da umarnin `ccam`. Foldar da aka shigo da ita tana zama a inda take. Duba [cirewa](/docs/install#uninstall).

## Fayiloli

| Hanya | Abin da ke ciki |
| --- | --- |
| `~/.config/ccam/config.toml` | Asusai, rukunoni da saituna (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Saituna suna zuwa a sama, kafin `[[group]]`, `[[profile]]` ko `[[folder]]` na farko: saitin da ke ƙarƙashin tebur na wannan teburin ne, don haka ccam yana gargaɗi game da shi a kowace farawa da a `ccam doctor`, kuma umarnan da ke ajiye config suna ƙi har sai ka matsar da shi. Idan ccam ya ajiye fayil ɗin, yana riƙe sharhi (comments) da ke sama da saituna, tebura da asusai da kuma bayansu; har da na asusu ko rukunin da ka sauya wa suna; na asusun da ka cire ana watsar da su, haka ma sharhin da ke cikin ƙima mai layuka da yawa |
| `~/.local/share/ccam/profiles/<name>/` | `CLAUDE_CONFIG_DIR` na kowane asusu |
| `~/.local/share/ccam/desktop/<name>/` | Foldar bayanai ta taga ta Claude Desktop ta kowane asusu |
| `~/.local/share/ccam/groups/<group>/` | Saituna, sabobin MCP, extensions da tarihi da ake rabawa |
| `~/.local/state/ccam/` | Cache na amfani, rikodin iyaka, kulle-kulle, bayanai da sauran yanayi (duba jerin da ke ƙarƙashin teburin) |
| `~/.local/bin/<shortcut>` | Gajerun umarni kamar `ccwork`, mahaɗai zuwa ccam |

Foldar state tana ɗauke da:

- cache na amfani da rikodin iyaka (`usage/<name>.json`, `usage/<name>.limit.json`);
- lokutan amfani na ƙarshe;
- alamomin zama da kulle-kulle (`locks/`);
- gajerun umarnin da ccam ya ƙirƙira (`shortcuts.json`);
- canjin rukuni da bai kammala ba (`group-change.json`);
- abin da `~/.claude` da `~/.claude.json` suke ɗauke da shi a karo na ƙarshe da ccam ya duba, don dashboard ya ba da abin da ya canza tun daga lokacin kaɗai (`claude-home.json`);
- bayanan da `/ccam:switch` da hook na iyaka ke barwa (`handoff/<account>/<session>.json`);
- lokacin da `ccam pick`, `ccam agent` ko `auto_switch` suka zaɓi kowane asusu na ƙarshe (`picks/<name>`; zaɓi yana aiki na minti 2);
- lokacin da tattaunawa ta koma wani asusu, da wane asusu, ana ajiyewa na kwana 180 (`moves/<session id>`);
- taƙaitawar `--brief`, da ake ajiyewa na kwana 7 (`brief/<session>.md`);
- tattaunawar da `ccam agent` ya gudanar, da ake ajiyewa na kwana 30 (`agent/<session id>.json`).

Idan ka saita `XDG_CONFIG_HOME`, `XDG_DATA_HOME` ko `XDG_STATE_HOME`, wurin waɗannan foldoji yana canzawa. A Windows, `~` shi ne `%USERPROFILE%`, gajerun umarni kuma su ne `<shortcut>.exe`.
