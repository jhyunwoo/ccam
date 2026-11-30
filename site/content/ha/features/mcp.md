---
title: "Sabobin MCP da aka raba"
description: "Ka riƙe jerin sabobin MCP ɗaya ga kowane rukuni da ccam mcp add, add-json, list, remove da import; ccam yana miƙa su da --mcp-config ko ya kwafa su a asusai."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Da `ccam mcp` za ka ƙara sabar MCP sau ɗaya ga dukan asusanka, da `ccam mcp import` kuma za ka raba wa sauran asusai sabar da ka ƙara a cikin zama ɗaya. Claude Code yana ajiye sabobin MCP na mai amfani a `.claude.json`, fayil ɗin da ke riƙe da bayanan shigar asusun, shi ya sa ba za a iya raba wannan fayil tsakanin asusai ba. Maimakon haka, ccam yana ajiye sabobin da ake rabawa a fayil na rukuni, `mcp.json`, sannan ya miƙa shi ga kowane asusu na rukunin a lokacin farawa.

## Amfani

`ccam mcp list` ba ya canza komai, kuma yana karɓar `--dry-run`. `add`, `add-json`, `remove` da `import` kuwa suna ƙin sa, ba tare da sun canza komai ba. `-h` ko `--help` bayan kowane ɗayansu yana nuna taimakonsa.

### Ƙara sabar

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` yana ƙara sabar da ke gudana a kwamfutarka (stdio): Claude Code yana gudanar da umarnin da ke bayan `--` tare da arguments ɗinsa. `-e` ko `--env KEY=VALUE` yana ba wannan umarni environment variable, kuma za ka iya maimaita shi.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` yana ƙara sabar da ke nesa, wadda Claude Code ke haɗuwa da ita ta network. `--transport` yana zaɓar yadda zai haɗu da ita: `http`, wanda shi ne tsoho, ko `sse`. `--header 'Name: value'` yana aika HTTP header tare da kowace buƙata, misali token, kuma za ka iya maimaita shi. `add` yana buƙatar ko dai umarni bayan `--` ko `--url`; in ba haka ba yana gazawa da `a command to run (after --) or --url is required`. `--header` yana aiki ne ga sabobin `--url` kaɗai, `--env` kuma ga sabobin umarni kaɗai.

Canji yana fara aiki ne idan kowane asusu ya sake farawa; zaman da ke gudana suna ci gaba da sabobin da suka fara da su:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Idan ka ƙara sunan da rukunin ke da shi tuni, sabuwar ma'anar tana maye gurbin tsohuwar, kuma ccam yana buga `updated` maimakon `added`. Sabobin suna isa ga asusu ne kawai idan yana cikin wannan rukunin, kuma rukunin yana raba MCP (`ccam group set <group> --add mcp`). Idan rukunin ba ya raba MCP, `add` yana faɗa maka.

### Ƙara sabar daga JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` yana karɓar JSON iri ɗaya da `claude mcp add-json`. Dole ma'anar sabar ta zama object mai `command` ko `url`.

### Zaɓar rukunin

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` ko `--group` yana saka sabar a wani rukuni dabam. Idan babu shi, `add`, `add-json` da `remove` suna amfani da rukuni ɗaya tilo da wani asusu ke raba MCP ta cikinsa; idan ba haka ba, `default`. `import` kuwa koyaushe yana amfani da rukunin da asusun ke raba MCP ta cikinsa, `list` kuma yana nuna kowane rukuni, don haka `-g` ba ya canza waɗannan biyun.

### Lissafa da cire sabobi

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` yana nuna sabobin kowane rukuni:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

A ƙarƙashin rukunonin, yana ambaton kowace sabar da ba ta isa ga sauran asusai:

- `only in account work: pg` ga sabar da asusu ya ƙara wa kansa;
- `only in account side, for /home/me/code/app only: notes` ga wadda aka ƙara don folda ɗaya (`claude mcp add` ba tare da zaɓi ba, duba a ƙasa);
- `account work has its own …, used in its sessions in place of the group's` idan asusu yana da sabarsa ta kansa mai sunan wata sabar rukuni;
- `.mcp.json` na wannan foldar, da layin `waiting for approval in` mai lissafa asusan da har yanzu ba su amince da shi ba;
- sabobin da babu asusu ko ɗaya da ke loda su, da layin `in no account, only in ~/.claude.json (plain claude's)`, tare da umarnin [`ccam migrate --mcp`](/features/migrate) da ke kwafar su.

`ccam mcp remove ctx` yana cire sabar daga rukunin, da kuma daga kwafin da farawar Remote Control ta yi a `.claude.json` na asusan.

### Raba sabobin da asusu ke da su shi kaɗai

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` yana matsar da sabobin da `work` kaɗai ke da su, har da waɗanda yake da su don folda ɗaya kawai, zuwa rukunin da yake raba MCP ta cikinsa, sannan ya cire su daga `.claude.json` nasa bayan ya yi kwafin ajiya. Idan rukunin yana amfani da sunan sabar tuni don wata ma'ana dabam, ccam yana tsallake ta. `--force` kuwa yana maye gurbin ma'anar rukunin bayan ya ajiye tsohon `mcp.json`, `--keep-local` kuma yana barin shigarwar a `.claude.json` na asusun ([yadda yake aiki](#leaving-and-joining)).

## Yadda yake aiki

Fayilolin da abin ya shafa:

- `~/.local/share/ccam/groups/<group>/mcp.json`: sabobin da ake rabawa, a tsarin `{"mcpServers": {…}}` da `--mcp-config` ke karantawa. ccam yana rubuta shi ta fayil na wucin gadi sannan ya sauya masa suna (rename), da mode `0600`, domin shigarwar sabobi sau da yawa suna ɗauke da API keys. Yana kuma rubuta shi ne kawai ƙarƙashin kullen `<group>/.mcp.json.lock`, don haka idan umarnin `ccam mcp add` biyu suka gudana a lokaci ɗaya, kowanne yana riƙe sabobinsa.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: fayil ɗin Claude Code kansa mai ɗauke da sabobin asusun. ccam yana karanta ƙimar `mcpServers` ɗinsa kaɗai, ta hanyar neman wannan maɓalli ɗaya, kuma ba ya taɓa karanta dukan fayil ɗin a hanyar farawa.
- `~/.local/state/ccam/mcp/<name>/`: fayil ɗin `seen`, `sync-stamp` (tare da hash na kowane kwafi da ccam ya rubuta, don ya bambanta kwafin da ba wanda ya taɓa da wanda ka gyara), `sync-checked` (abin da dabarar sync ta gani a ƙarshe), `kept` (sabobin da asusun ya riƙe lokacin da ya daina raba MCP) da kwafin ajiyar `.claude.json`.

Akwai dabaru biyu, kuma `mcp_strategy` a `~/.config/ccam/config.toml` ne ke zaɓar ɗaya daga cikinsu. Ta tsohuwa ccam yana amfani da dabarar flag:

<!-- motion:mcp-flag -->

1. ccam yana nemo rukunin MCP na asusun, sannan ya tabbatar da `stat` ɗaya cewa `mcp.json` na rukunin yana nan, ba tare da ya karanta abin da ke ciki ba.
2. ccam yana saka `--mcp-config=<path>` nan da nan bayan `claude`, kafin arguments naka, don haka `--mcp-config` ko `--strict-mcp-config` naka suna ci gaba da aiki a samansa.
3. ccam yana duba ko `.claude.json` na asusun ya canza tun farawa ta ƙarshe; sai idan ya canza ne yake karanta sabobinsa.
4. ccam yana maye gurbin kansa da Claude Code (`exec`).

Argument ɗin yana zuwa nan da nan bayan `claude`, kafin naka:

<!-- motion:launch-mcp -->

ccam yana miƙa hanyar a matsayin argument ɗaya, `--mcp-config=<path>`, ba biyu ba. `--mcp-config` na Claude Code yana karɓar ƙimomi da dama, don haka `claude --mcp-config a.json "prompt"` zai ɗauki prompt ɗin a matsayin fayil ɗin saiti na biyu, ya gaza da `MCP config file not found`. Siffar argument ɗaya tana kauce wa wannan matsala, don haka prompt ko ƙaramin umarni da ke bayanta yana aiki. ccam yana gane ƙaramin umarnin Claude Code daga arguments kamar yadda Claude Code kansa ke yi, wato yana tsallake zaɓuɓɓuka tare da ƙimominsu. Ba ya saka flag ɗin a inda Claude Code ke ƙin sa: ga `remote-control` ko `rc` (a ƙasa), ga umarnin zaman bayan fage da ya zo a farko (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), da kuma ga `ccam work mcp list`, `get` da `remove`. Ga waɗannan ukun, ccam yana ambaton sabobin rukunin a standard error a maimakon haka:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Sauran ƙananan umarni da kowane zama suna samun flag ɗin. Claude Code yana loda sabobin `--mcp-config` ƙari a kan na asusun kansa; idan sunaye sun yi karo, shigarwar da ke `.claude.json` ce ke rinjaye. Dabarar flag tana rubuta `.claude.json` ne kawai don Remote Control, idan asusu ya daina raba MCP ko ya sake fara rabawa ([a ƙasa](#leaving-and-joining)), da kuma don `ccam mcp import`.

`claude remote-control` (`rc`) ba ya karɓar `--mcp-config`, kuma zamansa suna karanta sabobi daga `.claude.json` kaɗai. Don `ccam work rc`, ccam ba ya saka flag ɗin, kuma a terminal yana tambaya ko ya kwafa sabobin rukunin cikin `.claude.json`, tare da kwafin ajiya, kamar yadda dabarar `sync` ke yi. Yana ci gaba da tambaya har sai kwafin ya kasance; daga nan sai bayan `mcp.json` na rukunin ya canza, ko wata sabar da aka kwafa ta ɓace, yake sake tambaya ([Remote Control](/guides/remote-control#what-ccam-does)). Da yake irin wannan kwafi yana rinjayar `--mcp-config` idan sunaye sun yi karo, `ccam mcp add`, `add-json`, `remove` da `import` suna sabunta kwafin da sauran asusan rukunin ke riƙe da su:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

Layin `✓ Updated` yana bayyana ne kawai idan wani kwafi ya canza. ccam yana sabunta kwafin da tsohuwar sigar ccam ta ƙirƙira ta irin wannan hanya, haka ma kwafin da ke akwai bayan `ccam migrate`.

Sabar da ka ƙara a cikin zama da `claude mcp add` tana sauka a `.claude.json` na wannan asusun kaɗai. `claude mcp add` ba tare da zaɓi ba yana amfani da local scope: sabar tana lodawa ga wannan asusu ɗaya a wannan folda ɗaya kawai (`-s user` yana sa asusun ya same ta a kowace folda). ccam ba zai iya ganin hakan a lokacin da yake faruwa ba, domin Claude Code ya riga ya maye gurbin process na ccam, don haka yana dubawa a farawa ta gaba. Fayil ɗin `seen` yana riƙe lokacin da aka gyara `.claude.json` a ƙarshe, da sunayen sabobin da ccam ya riga ya sanar. Idan lokacin ya bambanta, ccam yana kwatanta sunayen da na rukunin, sannan ya buga shawara sau ɗaya ga kowace sabuwar sabar ba tare da ya jira amsa ba, a duka dabarun biyu:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

Shawarar tana kuma ambaton sabar asusu ta kansa da ke da sunan wata sabar rukuni, domin ta asusun ce ke rinjaye a zamansa.

Da `mcp_strategy = "sync"`, sabobin suna bayyana a `claude mcp list` da `/mcp` kamar sabobin mai amfani na yau da kullum, kuma ccam yana rubuta su a `.claude.json` na kowane asusu kafin farawa:

<!-- motion:mcp-sync -->

1. ccam yana kwatanta lokacin da aka gyara `mcp.json` na rukunin da `sync-stamp`, da kuma `.claude.json` na asusun da abin da ya gani a ƙarshe. Idan babu wanda ya canza, babu abin da ke ƙara faruwa. In ba haka ba, yana kuma duba ko kowace sabar rukuni tana nan a `.claude.json`, sannan ya mayar da kwafin da ya ɓace (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Yana ɗaukar kullen Claude Code kansa, wato foldar `.claude.json.lock` da ke kusa da fayil ɗin, wadda aka ƙirƙira da `mkdir`. Yana jira har zuwa daƙiƙa 2, kuma yana ɗaukar kullen da ya wuce daƙiƙa 10 a matsayin wanda ya tsufa, kamar yadda laburaren kulle na Claude Code ke yi.
3. Yana ajiye `.claude.json` na yanzu a `backups/` cikin foldar state, kuma yana riƙe kwafi 5 mafi sabo.
4. Yana saita kowace sabar rukuni a `mcpServers`, ya cire sabobin da ya rubuta a baya waɗanda rukunin ba shi da su yanzu, sannan ya rubuta fayil ɗin a mataki ɗaya (atomic) da mode ɗinsa na asali, amma sai idan wani abu ya canza. Kwafin da shi kansa ya rubuta, waɗanda ba wanda ya taɓa tun daga lokacin, su kaɗai yake canzawa ko cirewa. Idan asusun yana da sabarsa mai suna ɗaya da sabar rukuni, ccam yana barin sabar asusun, ya kuma faɗi haka sau ɗaya: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Yana rubuta sabon stamp tare da hash na kowane kwafi, sannan Claude Code ya fara ba tare da `--mcp-config` ba.

Idan wani zama na asusun yana gudana, ko ta yaya aka fara Claude Code, ccam yana tsallake sync ya buga `ccam: account work is already running, skipping MCP sync`, domin Claude Code yana sake rubuta `.claude.json` yayin da yake aiki. Idan sync ya gaza, ccam yana buga `ccam: MCP sync failed (launching anyway): …`, sannan ya fara duk da haka.

### Barin rabon MCP da komawa

Asusun da ya daina raba MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) yana riƙe sabobin rukunin: shirin yana kwafar su cikin `.claude.json` nasa, tare da kwafin ajiya, kuma sabobinsa masu suna iri ɗaya suna nan yadda suke. Da `--fresh` ba ya samun ko ɗaya, kuma shirin yana lissafa sabobin da za su daina lodawa. Idan ya sake shiga rukunin da ke da waɗannan sabobin, ccam yana cire kwafin da ya riƙe waɗanda ba wanda ya canza, don gyare-gyaren da rukunin zai yi daga baya su isa gare shi.

`ccam mcp import` yana matsar da sabobin da asusu ke da su na kansa zuwa rukuninsa:

<!-- motion:mcp-import -->

ccam yana karanta sabobin asusun, na kansa da waɗanda yake da su don folda ɗaya kawai, sannan ya kwatanta kowacce da sabar rukunin mai suna ɗaya, ba tare da la'akari da tsarin maɓallai ko sarari ba. Sabar folda tana zama sabar rukuni a kowace folda (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); idan suna ɗaya yana da ma'anoni biyu daban-daban a foldoji, ccam yana ƙin sa. ccam ba ya ba da zaɓin shigo da sabobin plugin, domin plugin ɗin ne ke kawo su. Sabar da rukunin ba shi da ita, ko yake da ita da ma'ana ɗaya, ccam yana kwafar ta. Wadda ta bambanta kuwa yana tsallake ta, domin ma'anar rukunin ce duk sauran asusai ke amfani da ita:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Da `--force`, ccam yana maye gurbin sabar rukunin, amma kafin nan yana ajiye `mcp.json` na baya a `.ccam-backup/<time>/mcp.json` cikin foldar rukunin. Sannan ccam yana cire shigarwar da ya kwafa daga `.claude.json` na asusun, na kansa da na foldar, a rubutu ɗaya, ƙarƙashin wannan kullen kuma bayan kwafin ajiya a foldar state. ccam yana riƙe `mcp.json` na rukunin a kulle tun daga lokacin da ya karanta fayil ɗin har sai an cire waɗannan shigarwar, don kada wani ya cire sabar daga rukunin a tsakani. Wannan ya zama dole domin shigarwar asusun za ta rinjayi ta rukunin idan sunaye sun yi karo. Da `--keep-local`, shigarwar suna nan a `.claude.json` na asusun.

## Tsaro da yanayi na musamman

- **Shiga.** Sabobin da ke shiga da OAuth suna ajiye token ɗinsu a `.credentials.json` na kowane asusu (`mcpOAuth`), ba a jerin sabobin ba, don haka raba sabar ba ya raba shigarta. Ka shiga sau ɗaya a kowane asusu da `/mcp`. ccam ba ya taɓa kwafar shiga, haka ma [`ccam migrate`](/features/migrate): refresh token da aka kwafa yana fitar da duk sauran masu riƙe da shi daga shiga. [`ccam ext`](/features/ext) da `ccam doctor` suna ambaton sabobin da wani asusu bai shiga ba alhali wani asusu dabam ya shiga, kuma `ccam next --continue` yana faɗin sabobin da sabon asusun bai shiga ba. Rukuni ba ya taɓa samun fayil ɗin shiga.
- **Asusan da ke aiki.** `import` yana kwafa zuwa rukunin, amma yana barin shigarwar asusun da ke aiki yadda suke, kuma yana faɗin haka; ka sake gudanar da shi bayan zaman ya ƙare. Sync yana tsallake asusan da ke aiki. Dukansu biyu suna gano har zaman Claude Code da aka fara ba ta ccam ba.
- **Kwafin Remote Control.** ccam ba ya taɓa kwafin asusun da ke aiki: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Da `mcp_strategy = "sync"` babu abin da ke buƙatar sabuntawa, domin kowace farawa tana yin sync.
- **Fayilolin da suka lalace.** Idan `.claude.json` ba ingantaccen JSON ba ne, sync yana barinsa ba tare da ya taɓa shi ba, kuma yana ba da rahoton kuskuren. Idan ccam bai samu kullen cikin daƙiƙa 2 ba, yana ba da rahoton `could not lock … (Claude Code is writing the file)`.
- **Asusan da ba sa raba MCP.** `import` yana ƙi, ya kuma gaya maka ka fara saka asusun a rukunin da ke raba MCP (`ccam group join <group> side`).
- **Sunayen rukuni.** `-g` yana karɓar sunan rukuni ne kawai; sunan yana zama folda a ƙarƙashin `groups/`, don haka ccam yana ƙin sunaye kamar `../x`.

## Masu alaƙa

- [Rabawa tsakanin asusai](/features/share)
- [Kwafar saitin da ke akwai](/features/migrate)
- [Amfani da Remote Control tare da ccam](/guides/remote-control)
- [Bayanin umarnai](/docs/commands)
