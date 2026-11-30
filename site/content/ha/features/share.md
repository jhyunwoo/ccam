---
title: "Rabawa tsakanin asusai"
description: "Rukunonin ccam suna raba sabobin MCP, settings.json, CLAUDE.md, extensions da tarihin tattaunawa tsakanin asusun Claude Code; shigar kowanne tana zama daban."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Kowane asusu yana riƙe bayanan shigarsa. Duk sauran abubuwa za ka iya raba su ta **rukunoni**: rukuni yana faɗin abubuwan da yake rabawa da asusan da ke cikinsa, sannan ccam ya haɗa fayilolin waɗannan asusai da folda ɗaya, `~/.local/share/ccam/groups/<group>/`, ta mahaɗai. Ta haka canjin da ka yi a asusu ɗaya yana bayyana a dukansu.

## Abin da za a iya rabawa

| Abu | Abin da ake rabawa |
| --- | --- |
| `mcp` | Sabobin MCP: `mcp.json` na rukunin, wanda ccam ke miƙa wa Claude Code a lokacin farawa ([Sabobin MCP da aka raba](/features/mcp)) |
| `settings` | `settings.json`: izini, hooks, model, layin matsayi |
| `memory` | `CLAUDE.md` na gaba ɗaya |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | tarihin tattaunawa: `projects/` da `history.jsonl`, don wani asusu ya iya ci gaba da tattaunawa |

Asusunka na farko yana ƙirƙirar rukunin `default`, wanda ke raba komai ban da tarihin tattaunawa, kuma asusan da ka ƙara daga baya suna shiga cikinsa sai dai idan ka faɗi wani abu dabam. Idan babu ɗaya daga cikin rukunonin asusu da ke raba wani abu, wannan abin yana zama a foldar asusun kanta.

ccam ba ya taɓa raba fayilolin shiga `.credentials.json` da `.claude.json`. Yana yin mahaɗi ne kawai ga hanyoyin da ke cikin ƙayyadadden jeri, kuma waɗannan biyun ba sa cikinsa.

## Rukunoni

Canjin da aka fi yawan yi shi ne ba wani asusu damar ci gaba da tattaunawar wani. Don yin haka, ka ƙara tarihi a rukunin:

```sh
ccam group set default --add history
```

Daga nan kowane asusu a `default` yana raba tarihin tattaunawa ɗaya. Asusu zai iya kasancewa a rukunoni da dama, amma kowane abu yana fitowa daga rukuni ɗaya kawai. Don raba tarihi tsakanin `work` da `side` kaɗai, ba tare da sauran asusanka ba, ka bar tarihi a wajen `default`, ka ba su biyun rukuni nasu na daban. A `config.toml` wannan saitin yana kama da haka:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` yana nuna abin da asusu ke rabawa da kuma ta wane rukuni. Shafin **Groups** na [dashboard](/features/dashboard) yana yin canje-canje iri ɗaya; ka danna `s` a kan asusu don zaɓar rukunoninsa.

## Amfani

Kana ba da asusai ta suna ko lamba, abubuwa kuma a jeri da waƙafi ke raba su, daga cikin `mcp`, `settings`, `memory`, `extensions` da `history`. Idan kana ƙara asusu, `ccam add --group <group>` (za ka iya maimaita shi) ko `--no-group` ne ke zaɓar rukunoninsa ([Ƙara asusai](/features/accounts)).

### Ganin rukunoni

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (ko `ccam group list`) yana lissafa rukunoni, abin da kowanne ke rabawa da asusansa. `ccam group show default` yana ƙara foldar rukunin da sabobin MCP nasa. `ccam share work` yana duba daga ɗaya ɓangaren: abin da asusu ɗaya ke rabawa, da kuma ta wane rukuni.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Ƙirƙirar rukuni

```sh
ccam group add team --items history --members work,side
```

`ccam group add` yana ƙirƙirar rukuni da ke raba abubuwan da ka bayar da `--items` tsakanin asusan da ka bayar da `--members`. Za ka iya barin `--members` ka ƙara asusai daga baya da `ccam group join`. Kwafin waɗannan abubuwa da ke hannun asusan suna matsawa zuwa foldar rukunin: kwafin farko ne ke cika ta, sauran kuma ccam yana haɗa su a ciki, yana ajiye kowane fayil da ya bambanta a kwafin ajiyar asusun ([Idan asusu ya fara rabawa](#when-an-account-starts-sharing)). `--from <account>` yana zaɓar asusun da kwafinsa zai fara shiga; idan babu shi, asusun tsoho ne ke farawa, sannan sauran bisa lamba.

### Canza abin da rukuni ke rabawa

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add` yana sa kowane asusu a rukunin ya fara raba abubuwan, `--remove` kuma yana sa su daina; za ka iya ba da su biyun tare. `--items` kuwa yana saita dukan jerin a maimakon haka, kuma ba ya haɗuwa da su. Asusun da ya daina raba wani abu yana riƙe kwafin abin da ke cikin rukunin, amma da `--fresh` yana farawa ba tare da shi ba (duk da haka foldar da aka shigo da ita tana riƙe kwafi). `--from` yana aiki kamar yadda yake a `ccam group add`.

### Ƙara da fitar da asusai

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` yana saka `personal` a `team`, don ya fara raba abubuwan rukunin. Idan asusun yana samun ɗaya daga cikin waɗannan abubuwa daga wani rukuni tuni, ccam yana ƙin sa; `--replace` yana fara fitar da shi daga wannan rukunin. `ccam group leave team side` yana fitar da `side`: asusun yana riƙe kwafin abubuwan rukunin, har da sabobin MCP, ko kuma da `--fresh` ya fara ba tare da su ba ([Idan asusu ya daina rabawa](#when-an-account-stops-sharing)). Duk umarnan biyu suna karɓar asusai da dama a lokaci ɗaya.

### Sauya sunan rukuni da cire shi

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` yana sauya sunan rukunin a cikin saitin kawai, don haka babu abin da ke motsawa. `ccam group remove pair --leave` yana fitar da asusan rukunin, kowanne da kwafin abubuwansa, sannan ya cire rukunin; ba tare da `--leave` ba, ccam yana ƙin cire rukunin da har yanzu yake da asusai ([cikakken bayani](#renaming-removing-and-the-old-format)).

### Shirye-shirye, tambayoyi da dry run

```sh
ccam --dry-run group set default --add history
```

Kowane umarni da ke matsar da bayanai yana buga shiri, ya nemi ra'ayinka game da kowane fayil da ya bambanta da kwafin rukunin, sannan ya yi tambayar `Proceed? [y/N]` kafin ya canza wani abu:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` yana buga shirin ba tare da ya canza komai ba; `ccam group rename`, wanda ba ya matsar da komai, yana ƙin sa. `--prefer group|mine|merge` yana yanke hukuncin kowane rikici iri ɗaya, maimakon ya tambaya. `-y` ko `--yes` yana gudana ba tare da tambaya ba, kuma a lokacin rikice-rikice suna bin `--prefer`, ko zaɓin tsoho na kowane fayil ([rikice-rikice](#how-it-works)).

## Idan asusu ya fara rabawa

Idan asusu ya fara raba wani abu (ya shiga rukuni, ko rukuninsa ya ƙara abin), ccam:

1. yana buga shirin kowane fayil da zai matsar, ya kwafa ko ya haɗa da mahaɗi ga kowane asusu, kuma yana tambaya kafin ya fara;
2. yana matsar da fayilolin asusun zuwa foldar rukunin idan rukunin har yanzu babu komai a ciki, ko yana ƙara fayilolin da rukunin ba shi da su tukuna;
3. idan fayil mai suna ɗaya a ɓangarorin biyu ya bambanta, yana tambaya ko a riƙe sigar rukunin, a yi amfani da taka, ko a haɗa JSON ɗin;
4. yana ajiye asalin naka a `.ccam-backup/<time>/` a cikin foldar asusun;
5. yana maye gurbin asalin da mahaɗi zuwa rukunin.

Sunan kowane fayil na tattaunawa shi ne session ID ɗinsa, don haka tarihin asusai da dama yana haɗuwa ba tare da rikici ba.

ccam ba ya canza asusu yayin da Claude Code ke aiki da wannan asusun, ko ta yaya aka fara shi (har da zaman bayan fage), domin zaman yana ci gaba da rubutu a cikin fayilolin da ake matsarwa. Ka rufe shi tukuna. ccam yana sake dubawa daidai kafin ya ajiye, don haka yana gano har zaman da aka fara yayin da yake jiran amsarka.

## Idan asusu ya daina rabawa

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` yana fitar da asusu ɗaya daga rukuni, `ccam group set default --remove history` kuma yana sa rukuni gaba ɗaya ya daina raba wani abu. A kowane hali, ccam yana cire mahaɗin, kuma asusun yana samun kwafinsa na abin da ke cikin rukunin a yanzu; sabobin MCP na rukunin suna shiga `.claude.json` nasa, kusa da sabobinsa. Ka ƙara `--fresh` idan kana so ya fara babu komai; a lokacin, shirin zai lissafa sabobin MCP da za su daina lodawa. Foldar da aka shigo da ita, kamar `~/.claude`, koyaushe tana riƙe kwafi. Rukunin yana riƙe abin da ke cikinsa don sauran asusai.

## Kwafi saitin da ke akwai

Idan ka yi amfani da Claude Code kafin ccam, saitunanka suna cikin `~/.claude`, sabobin MCP naka kuma a `~/.claude.json`. `ccam migrate` yana kwafar su zuwa rukuni, don kowane asusu da ke raba waɗannan abubuwa ya same su:

```sh
ccam migrate
```

ccam yana nuna abin da zai kwafa, ya kuma tambaye ka kafin ya fara. Karanta `~/.claude` kawai yake yi, ba ya taɓa kwafar bayanan shiga, kuma yana kwafar tarihin tattaunawa ne kawai da `--history`. [Kwafar saitin da ke akwai](/features/migrate) yana bayani kan jerin zaɓi, zaɓuɓɓuka da shigar sabobin MCP.

## Sabobin MCP

Claude Code yana ajiye sabobin MCP a `.claude.json`, tare da bayanan shiga, don haka ba za a iya raba wannan fayil ba. Maimakon haka, ccam yana ajiye sabobin rukuni a `mcp.json` nasa, sannan ya fara Claude Code da `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Sabar da ka ƙara a cikin zama da `claude mcp add` tana zama a wannan asusun; idan asusun ya sake farawa, ccam yana ambaton ta tare da umarnin da zai matsar da ita zuwa rukunin (`ccam mcp import work gh`). Sabobin da ke shiga da OAuth suna ajiye shigarsu a cikin bayanan shigar kowane asusu, don haka ka shiga sau ɗaya a kowane asusu da `/mcp`. [Sabobin MCP da aka raba](/features/mcp) yana bayani kan umarnan, dabarar `sync` da Remote Control.

## Asusai biyu a folda ɗaya

Asusan da ke raba tarihin tattaunawa suna rubutu a fayiloli iri ɗaya. Idan ka fara zaman Claude Code na biyu a foldar da wani asusu na rukuni ɗaya ke aiki a cikinta tuni, ccam yana gargaɗe ka, sannan ya tambaye ka ko a ci gaba.

## Yadda yake aiki

Fayilolin da abin ya shafa:

- `~/.config/ccam/config.toml`: shigarwar `[[group]]`, wato `name`, `items`, `members` da kuma `dir` idan sunan foldar ya bambanta.
- `~/.local/share/ccam/profiles/<name>/`: `CLAUDE_CONFIG_DIR` na asusun.
- `~/.local/share/ccam/groups/<folder>/`: kwafin da ake rabawa.

Idan ccam ya karanta `config.toml`, yana warware rukunonin kowane asusu zuwa folda ɗaya ga kowane abu. Wannan yana ɗaukar kusan µs 25 ga asusu biyar, don haka farawa ba ta karanta komai sai `config.toml`. Saitin da zai sa asusu ya sami abu ɗaya daga rukunoni biyu kuskure ne, kuma babu abin da zai fara har sai an gyara shi.

Canji yana aiki a kan kwafin saitin:

1. Umarnin yana gyara kwafin, wanda ke duba ƙa'idodi.
2. ccam yana kwatanta tsohon saiti da sabo, sannan ga kowane asusu da abubuwansa suka canza, ya gina shiri. Yana gina shirye-shiryen ɗaya bayan ɗaya, kuma kowanne yana ganin abin da na gabansa za su saka a foldojin rukuni, don haka asusun farko ne kaɗai ke matsar da kwafinsa ciki. Kwafin farko na rukunin yana fitowa daga waɗannan, bisa wannan tsari: foldar rukunin (idan tana da shi tuni), asusun `--from`, asusun tsoho, sannan sauran asusai bisa lamba.
3. ccam yana ƙi idan ɗaya daga cikin waɗannan asusai yana aiki, ko ta yaya aka fara Claude Code (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), haka ma a Windows ba tare da Developer Mode ba idan wani fayil zai buƙaci mahaɗi.
4. ccam yana warware rikice-rikice (ta tambaya, ko da `--prefer`), ya buga shirin, sannan ya nemi tabbaci.
5. Daidai kafin ajiyewa, ccam yana sake dubawa. Idan wani asusu ya fara yayin da ccam ke jiran amsoshinka, canjin yana tsayawa; yana kuma tsayawa idan wani process na ccam ya canza rukunonin a wannan lokacin (`the groups changed while this plan waited; nothing was moved, make the change again`). ccam yana ajiye sabon saitin kafin wani abu ya motsa, ya kuma rubuta canjin a `~/.local/state/ccam/group-change.json`. Idan wani mataki ya tsaya a tsakiya, wannan bayanin yana nan: `ccam doctor --fix` yana kammala canjin bisa tsarinsa, da amsoshin da ka bayar, har da matakan MCP, kuma kafin nan babu wani canjin rukuni da zai fara (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Matakan MCP ne ke fara gudana. Idan asusai suna fitar da extensions daga rukuni, ccam yana mayar da jerin plugins na rukunin zuwa foldar rukunin a duk inda hanyoyinsu ke bi ta foldar wani asusu (`group plugin lists:` a cikin shirin). Sannan shirye-shiryen suna gudana bisa tsari. Kowane mataki yana matsar da bayanai zuwa rukunin ko zuwa foldar ajiya; fayilolin da suka yi daidai da kwafin rukunin ne kawai ccam ke gogewa maimakon ya ajiye su.

ccam yana riƙe jerin izini na hanyoyin da kowane abu ya ƙunsa. Duk abin da ba ya cikinsa ba zai taɓa kaiwa rukuni ba. Haka kuma ccam yana ayyana `.credentials.json` da `.claude.json` a matsayin waɗanda ba a taɓa rabawa ba, kuma idan ɗaya daga cikinsu ya taɓa bayyana a jerin, yana tsayawa da kuskure na ciki. Abin `mcp` ba shi da hanyoyi: jerin sabobin yana cikin `.claude.json`, don haka [rabon MCP](/features/mcp) yana aiki ta `mcp.json` na rukunin.

Ga abin da ke faruwa da folda ɗaya, `projects/`, idan `side` ya fara raba tarihi alhali rukunin yana da abubuwa a ciki tuni:

<!-- motion:share-on -->

Idan rukunin ba shi da komai a wannan hanyar tukuna, asusun shi ne na farko da ya raba ta, kuma ccam yana matsar da foldarsa can kamar yadda take. In ba haka ba, kowane fayil da rukunin ba shi da shi yana shiga rukunin, fayilolin da ke ɓangarorin biyu kuma suna zama a foldar asusun, don haka sigar rukunin ce ke zama. ccam yana goge fayilolin da suka yi daidai da na rukunin, kuma shirin yana ambaton waɗanda suka bambanta (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Sannan foldar asusun tana komawa `.ccam-backup/<time>/` a cikin foldar asusun, kuma mahaɗi yana ɗaukar wurinta. Idan shigarwar rukunin ita kanta mahaɗi ce zuwa shigarwar asusun da ke shiga, abin da ke cikin asusun yana shiga rukunin a madadinta. Sunan kowane fayil na tattaunawa shi ne session ID ɗinsa, don haka tarihin asusai da dama yana haɗuwa ba tare da karo ba. Rajistocin `plugins/` suna ajiye cikakkun hanyoyi da ke bi ta foldar asusun; ccam yana mayar da su zuwa foldar rukunin, sannan ya haɗa shigarwar asusun cikin rajistar da rukunin ke da ita tuni.

Fita daga rukuni tana juya mahaɗin:

<!-- motion:share-off -->

ccam yana fara kwafar abin da ke cikin rukunin a yanzu zuwa `.ccam-backup/incomplete-<name>` a cikin foldar asusun, kuma yana maye gurbin mahaɗin ne kawai bayan kwafin ya kammala. Idan kwafin ya tsaya, mahaɗin yana nan a wurinsa, kuma `ccam doctor --fix` yana sake kwafa (shirin irin wannan kammalawa yana nuna `restore <entry>: … (copied back from the group before a stop)`). Rukunin yana riƙe abin da ke cikinsa don sauran asusai.

- ccam yana cire mahaɗin ne kawai idan har yanzu yana nuna cikin foldar groups kamar yadda yake lokacin da aka ƙirƙiri shirin. Hanyar da ta canza tun daga lokacin, kamar fayil na gaske a inda mahaɗin yake, ccam yana barin ta yadda take, kuma canjin yana tsayawa.
- Da `--fresh`, ccam yana tsallake kwafin.
- Asusun da ke matsar da wani abu zuwa rukunin da foldarsa babu komai a ciki tukuna yana kawo kwafin abin da ya gani, don haka fayilolinsa ba sa ɓacewa. ccam yana shirya wannan kwafin a `<group>/.ccam-incomplete-<name>` har sai ya kammala.
- Asusun da ya daina raba MCP yana riƙe sabobin rukunin: suna shiga `.claude.json` nasa (tare da kwafin ajiya), sai dai inda asusun ke da sabar mai suna iri ɗaya tuni, wadda ke zama yadda take. Da `--fresh`, shirin yana lissafa sabobin da za su daina lodawa a maimakon haka. Idan asusun ya sake shiga, ccam yana cire kwafin da ba wanda ya canza.
- Barin `extensions` yana kuma mayar da jerin plugins na rukunin zuwa foldar rukunin inda hanyoyinsu ke bi ta foldar asusun da ke fita; ga sauran asusai, hanyoyin da aka sake rubutawa suna kaiwa ga plugins iri ɗaya.

Fayil guda da ke ɓangarorin biyu, amma abin da ke cikinsa ya bambanta, shi ne rikici:

<!-- motion:share-conflict -->

Kai ne kake zaɓa ga fayiloli guda ɗaya kamar `settings.json`; a cikin foldoji kuwa kwafin rukunin yana zama, kuma shirin yana ambaton fayilolin da suka bambanta. Zaɓuɓɓukan sun dogara da fayil ɗin; na farko shi ne tsoho:

| Fayil | Zaɓuɓɓuka |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Sauran fayilolin `.json` | `keep group`, `use mine`, `merge JSON` |
| Kowane fayil dabam | `keep group`, `use mine` |

`merge JSON` yana haɗa objects har cikin zurfinsu, yana haɗa arrays ba tare da maimaitawa ba, kuma yana riƙe ƙimar rukunin idan ɓangarorin biyu sun ba maɓalli ɗaya ƙima daban-daban, don haka sauran asusai ba sa ganin wani canji. Kowane zaɓi ban da `keep group` yana fara ajiye kwafin rukunin a `.ccam-backup/<time>/group/` na asusun. Fayil ɗinka kuma koyaushe yana zuwa ajiya.

A kowace farawa, ccam yana kwatanta kowace hanya da ke cikin jerin da rukunonin asusun, ta amfani da `lstat` da `readlink` kawai. Idan mahaɗi ya ɓace, ccam yana ƙirƙira shi nan take. Fayil na gaske a inda ya kamata mahaɗi ya kasance, mahaɗi zuwa wurin da bai dace ba, ko mahaɗin da ya daina aiki yana dakatar da farawar, kuma ccam yana nuna maka `ccam doctor --fix`.

### Sauya suna, cirewa da tsohon tsari

- `ccam group rename` yana canza saitin ne kawai. Foldar tana riƙe sunanta, kuma rukunin yana rubuta shi a `dir`, don haka babu abin da ke motsawa, babu kuma abin da zai iya ɓacewa.
- `ccam group remove` yana ƙin cire rukunin da ke da asusai sai dai idan ka ƙara `--leave`. A lokacin kowane asusu yana riƙe kwafi, kuma foldar tana zuwa `~/.local/share/ccam/trash/` sai dai idan wani rukuni yana amfani da ita.
- Kafin zuwan rukunoni, `config.toml` yakan ajiye teburin `[profile.share]` ga kowane asusu. ccam yana karanta wannan tsarin a matsayin rukunoni ba tare da matsar da komai ba. A ajiyewa ta farko yana rubuta sabon tsarin, ya kuma ajiye tsohon fayil da sunan `config.toml.bak`. Abubuwan da asusai iri ɗaya ke rabawa suna zama rukuni ɗaya mai sunan foldar; sauran suna samun sunaye kamar `default-history` kuma suna ci gaba da amfani da wannan foldar.

### A Windows

Windows yana ƙirƙirar symbolic links ne kawai a Developer Mode (Settings > System > For developers) ko ga administrator. Ba tare da wannan izinin ba, foldar da ake rabawa tana zama directory junction, wanda ke aiki iri ɗaya ga Claude Code. Fayil da ake rabawa (`settings.json`, `CLAUDE.md`, `history.jsonl`) zai iya zama symbolic link ne kawai, don haka ccam yana ƙin canjin rukuni da ke buƙatar irin wannan mahaɗi kafin wani abu ya motsa. Saboda wannan dalili, `ccam add` na farko a can yana ƙirƙirar rukunin `default` da `mcp` da `extensions` kawai, ya kuma faɗi haka. ccam yana kuma ƙin `ccam add --group` zuwa rukunin da ke raba saituna, memory ko tarihi.

## Idan wani abu ya lalace

```sh
ccam doctor
ccam doctor --fix
```

Idan hanyar da ake rabawa ta zama fayil na yau da kullum, misali bayan ka maido da kwafin ajiya da hannu, ccam yana tsayawa kafin ya fara Claude Code, ya nuna maka `ccam doctor --fix`. Gyaran yana sake haɗa hanyar da rukunin: fayil ɗin yana zama kwafin rukunin idan rukunin ba shi da shi; in ba haka ba, rukunin yana riƙe kwafinsa, naka kuma yana zuwa kwafin ajiya da `--fix` ke ambata. `ccam doctor --fix` ne kuma ke kammala canjin rukuni da ya tsaya a tsakiya ([Dubawa da gyarawa](/features/doctor)).

## Tsaro da yanayi na musamman

- **Asusan da ke aiki.** ccam yana ƙin canji yayin da Claude Code ke aiki da ɗaya daga cikin asusan da canjin zai matsar, domin zaman yana ci gaba da rubutu a cikin waɗannan fayiloli, ko ccam ne ya fara shi ko ba shi ba (`claude` kai tsaye, IDE, zaman bayan fage). ccam yana maimaita binciken daidai kafin ajiyewa. Fita da shiga suna shafar asusun da aka ambata ne kawai; barin `extensions` yana kuma sake rubuta hanyoyi a jerin plugins na rukunin, ba tare da canza ma'anarsu ga sauran asusai ba. `--dry-run` kuwa yana ci gaba da buga shirin.
- **Kwafin ajiya.** Kowane shiri yana samun foldarsa ta `.ccam-backup/<time>/` a cikin foldar asusun. ccam ba ya taɓa goge su.
- **Mahaɗan da kai ka yi.** Idan wata hanya ta riga ta zama mahaɗin da ka yi da kanka, misali zuwa ma'ajiyar dotfiles, kuma rukunin babu komai a ciki, ccam yana kwafar abin da mahaɗin ke nunawa zuwa rukunin, sannan ya matsar da mahaɗin kansa zuwa ajiya. Ba ya taɓa abin da mahaɗin ke nunawa.
- **Foldojin da aka shigo da su.** Asusun da aka yi wa rajista a inda yake da `ccam import` (kamar `~/.claude`) yana canzawa a inda yake, don haka `claude` kai tsaye ma yana ganin canjin; shirin yana faɗin haka. Idan ya fita daga rukuni koyaushe yana riƙe kwafi, ko da da `--fresh`, kuma `ccam remove` yana fitar da shi daga rukunoninsa ta wannan hanya kafin ya manta da asusun. Fayilolinsa da ake rabawa suna zaune a foldar rukunin yayin da yake cikin rukuni, don haka ka cire asusun (ko ka fitar da shi daga rukunonin) kafin ka goge `~/.local/share/ccam`.
- **Asusai biyu a folda ɗaya.** Asusan da ke raba tarihi suna rubutu a fayiloli iri ɗaya. Idan na biyu ya fara a foldar da ɗaya ke aiki a cikinta tuni, ccam yana gargaɗi, sannan ya tambaye ka.
- **Gyara da hannu.** Idan `members` ya lissafa sunan da ba na asusu ba, ccam yana watsi da shi, kuma `ccam doctor` yana ba da rahotonsa. Sunayen `local`, `on`, `off` da `none` ba za su iya zama sunayen rukuni ba.

## Masu alaƙa

- [Sabobin MCP da aka raba](/features/mcp)
- [Kwafar saitin da ke akwai](/features/migrate)
- [Dashboard](/features/dashboard)
- [Yadda ccam ke aiki](/docs/how-it-works)
- [Bayanin umarnai](/docs/commands)
