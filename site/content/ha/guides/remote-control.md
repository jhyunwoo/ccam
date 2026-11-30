---
title: "Amfani da Remote Control tare da ccam"
description: "Fara Remote Control na Claude Code da kowane asusu ta ccam <name> rc: zaɓuɓɓukan da ke aiki, dalilin da ccam ke tayin kwafar sabobin MCP, da gyaran matsaloli."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` yana fara Remote Control na Claude Code da asusun `work`, don ka iya sarrafa zaman da ke kan wannan kwamfuta daga claude.ai/code ko manhajar Claude ta waya. Yana aiki kamar `claude rc`, da bambanci ɗaya: idan asusun yana raba sabobin MCP, ccam yana tambaya sau ɗaya ko ya kwafe su zuwa `.claude.json` na asusun, domin daga wannan fayil ne kaɗai zaman Remote Control ke karanta sabobi.

## Farawa

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` yana fara Remote Control da asusun `work`, `ccam 2 rc` kuma da asusun da ke da lamba 2 a `ccam list`. `remote-control` cikakken sunan `rc` ne. [Gajeren umarni](/features/shortcuts) ma haka yake aiki: `ccwork rc` daidai yake da `ccam work rc`. Ka gudanar da umarnin a foldar da kake son yin aiki a cikinta, sannan ka buɗe claude.ai/code ko manhajar Claude, inda ka shiga da asusun Claude ɗaya da na `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Zaɓuɓɓukan da ke bayan `rc` suna zuwa Remote Control ba tare da canji ba: `--name laptop` yana ba zaman suna a claude.ai/code, `--spawn worktree` kuma yana fara kowane sabon zama a git worktree nasa ([Zaɓuɓɓukan Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` a gaban sunan asusun yana buga umarnin maimakon ya gudanar da shi ([zaɓuɓɓukan ccam](#ccam-options-and-settings)).

## Zaɓuɓɓuka

Zaɓuɓɓuka iri biyu ne ke haɗuwa a nan: na ccam, waɗanda ke zuwa kafin sunan asusun ko suke cikin saitunan ccam, da na Remote Control, waɗanda ke zuwa bayan `rc`, su isa Claude Code ba tare da canji ba.

### Zaɓuɓɓuka da saitunan ccam

| Zaɓi ko saiti | Abin da yake yi | Tsoho |
| --- | --- | --- |
| `--dry-run` (kafin asusun) | Yana buga environment variables da umarnin, da sanarwar MCP idan akwai. Ba ya tambaya, kuma ba ya kwafar komai | a kashe |
| `mcp_strategy = "sync"` a saman `~/.config/ccam/config.toml` | Yana kwafar sabobin rukunin zuwa `.claude.json` kafin kowace farawa, ta Remote Control ce ko wata dabam, don haka ccam ba ya taɓa tambaya | `"flag"` |
| `ccam group leave <group> work` | Yana fitar da asusun daga rukunin da ke raba MCP da shi. ccam yana kwafar sabobin rukunin zuwa `.claude.json` na asusun a matsayin nasa, don haka Remote Control yana samun su ba tare da wata tambaya ba; da `--fresh`, asusun yana farawa da sabobinsa kaɗai | a cikin `default` |

Idan asusun yana raba sabobin MCP, kuma `.claude.json` ɗinsa ba shi da jerin sabobin rukunin na yanzu, ko wata sabar da aka kwafa ta ɓace daga cikinsa, ccam yana tambaya `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` yana kwafar su; `N` ko Enter yana farawa ba tare da su ba.

### Zaɓuɓɓukan Remote Control

Duk abin da ke bayan `rc` na Claude Code ne. Ga zaɓuɓɓukan `claude remote-control` a Claude Code 2.1.304; `ccam work rc --help` yana buga jerin na sigarka.

| Zaɓi | Abin da yake yi |
| --- | --- |
| `--name <name>` | Sunan zaman da claude.ai/code ke nunawa |
| `--remote-control-session-name-prefix <prefix>` | Farkon sunayen da ake ƙirƙira wa zaman (tsoho: sunan kwamfutar) |
| `-c`, `--continue` | Sake haɗawa da zaman da Remote Control ya rubuta na ƙarshe a wannan foldar, idan bai wuce kusan awa 4 ba |
| `--session-id <id>` | Sake haɗawa da takamaiman zama |
| `--permission-mode <mode>` | Yanayin izini na sababbin zaman: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` ko `plan` |
| `--spawn <mode>` | `same-dir` (tsoho), `worktree` (git worktree ɗaya ga kowane zama) ko `session` (zama ɗaya; yana fita idan zaman ya ƙare) |
| `--capacity <N>` | Iyakar yawan zaman da ke gudana tare a yanayin `same-dir` da `worktree` (tsoho 32) |
| `--[no-]create-session-in-dir` | Ƙirƙirar zama na farko a foldar da kake ciki lokacin farawa (tsoho a kunne) |
| `--[no-]chrome` | Claude in Chrome ga sababbin zaman (tsoho a kashe) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Bayanan debug da ƙarin bayani |

ccam yana karanta umarnin Claude Code kamar yadda Claude Code ke yi, yana tsallake zaɓuɓɓuka tare da ƙimominsu, saboda haka `ccam work rc --name laptop` da `ccam work --model opus rc` duka suna fara Remote Control. Zaɓin da ccam bai sani ba, yana ɗaukarsa ba shi da ƙima. Don guje wa kuskure, ka saka `rc` kai tsaye bayan sunan asusun.

## Abin da ccam ke yi

Farawar tana bin matakan da aka saba ([Sauya asusai](/features/launch)), da canji ɗaya a matakin MCP:

<!-- motion:launch-rc -->

1. ccam yana nemo asusun, ya duba mahaɗan rabawarsa, sannan ya nemo `claude`, kamar a kowace farawa.
2. Yana ganin cewa umarnin `rc` ne ko `remote-control`, sai ya bar `--mcp-config` a waje.
3. Idan asusun yana raba sabobin MCP, yana kwatanta `mcp.json` na rukunin da `sync-stamp` da ke `~/.local/state/ccam/mcp/work/`, ya kuma duba ko kowace sabar rukunin tana nan a `.claude.json`. Idan `.claude.json` ya riga yana da sabobin na yanzu, ko rukunin ba shi da ko ɗaya, yana tsallakawa kai tsaye zuwa mataki na 6.
4. In ba haka ba, yana ambaton sabobin da zaman za su rasa:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Idan ka amsa `y`, yana ajiye kwafin `.claude.json`, ya ɗauki kullen Claude Code, ya ƙara sabobin rukunin a `mcpServers`, sannan ya bar sauran sabobin asusun yadda suke. Idan asusun yana da sabarsa mai suna ɗaya da wata sabar rukuni, ccam yana barin ta asusun, ya kuma faɗi haka. Idan ka amsa `N`, ko babu terminal, ko asusun yana aiki, ba ya canza komai, kuma yana faɗin haka:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Yana rubuta zaman, ya saita `CLAUDE_CONFIG_DIR` zuwa foldar asusun, sannan ya maye gurbin kansa da `claude rc` ta `exec`.

Daga nan Remote Control yana ci gaba da gudana a matsayin sabar. Kowane zama da ya fara maka child process ne na wannan process ɗin, shi ya sa yake aiki da asusun `work`: da shigar `work`, saitunansa da tarihin tattaunawarsa, kuma amfaninsa yana ƙirguwa a kan iyakar amfanin `work`. A wurin ccam, asusun yana aiki muddin sabar Remote Control da ya fara tana gudana. Sabar da aka fara da `claude remote-control` kai tsaye tana ƙirguwa ne kawai muddin tana da zaman; ccam ba zai iya ganin sabar da ba ta da zama tukuna ba.

Dry run yana nuna bambancin. Farawa ta yau da kullum tana miƙa sabobin rukunin ta argument, Remote Control kuwa ba ya yin haka:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Dalilin da ya sa yake aiki haka

**Remote Control ba ya karɓar `--mcp-config`.** A farawa ta yau da kullum, ccam yana miƙa sabobin rukunin ga Claude Code ta `--mcp-config=<path>`, kuma ba ya rubuta fayilolin Claude Code ko kaɗan. `claude remote-control` yana ƙin wannan zaɓin a gaban sunan umarninsa, kuma ba ya karɓar ko ɗaya a bayansa. Shi ya sa kafin ccam 0.6.0, `ccam work rc` yake gazawa ga kowane asusu da ke raba sabobin MCP. Yanzu ccam yana barin zaɓin a waje.

**Zamansa suna karanta sabobi daga `.claude.json` kaɗai.** Zaman da Remote Control ke farawa ba sa gadon zaɓuɓɓuka daga layin umarni. Wuri ɗaya tilo da suke samun sabobin MCP na mai amfani shi ne `.claude.json` na asusun. Wannan fayil ɗin kuma yana ɗauke da bayanan shigar asusun da yanayin kowace folda, saboda haka ccam ba zai iya haɗa shi da kwafin da ake rabawa ta mahaɗi ba, kamar yadda yake yi da `settings.json`. Kwafar sabobin zuwa cikinsa ita ce kaɗai hanyar ba zaman jerin da ake rabawa.

**ccam yana tambaya kafin ya rubuta.** Da dabarar flag ta tsoho, ccam ba ya taɓa `.claude.json` lokacin farawa. Farawar Remote Control ce kaɗai inda dole ya rubuta a can, shi ya sa yake fara tambaya, ya ajiye kwafi, kuma ba ya taɓa komai sai `mcpServers`. (A wajen farawa, barin rabon MCP ko komawa cikinsa, da kuma `ccam mcp import`, su ma suna rubutu a can, kamar yadda shirinsu ke faɗa.)

**Ba ya rubutu yayin da asusun ke aiki.** Claude Code yana sake rubuta `.claude.json` a cikin zama, don haka canjin da aka yi daga waje zai ɓace, ko kuma Claude Code ya rubuta wani abu a kansa. Shi ya sa ccam yake tsallake kwafin idan wani zaman asusun yana aiki, har da wata sabar Remote Control, da Claude Code da aka fara ba ta ccam ba.

**Yana tambaya sau ɗaya ga kowane canji.** Bayan kwafi, `sync-stamp` yana riƙe lokacin da aka canza `mcp.json` na rukunin na ƙarshe. ccam yana sake tambaya ne kawai idan wannan fayil ya canza, misali bayan `ccam mcp add`, ko idan wata sabar da aka kwafa ta ɓace daga `.claude.json`. Idan ka amsa `N`, babu kwafi tukuna, don haka yana tambaya a kowace farawar Remote Control.

**`ccam mcp` yana sabunta kwafin.** Idan sunaye sun yi karo, shigarwa a `.claude.json` tana rinjayar `--mcp-config`, don haka tsohon kwafi zai ɓoye sabuwar ma'anar sabar har a farawa ta yau da kullum. Saboda haka `ccam mcp add`, `add-json`, `remove` da `import`, da kuma `ccam migrate`, suna sabunta kwafin kowane asusu da ba ya aiki, kuma suna faɗin haka idan wani kwafi ya canza:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Idan babu terminal, amsar ita ce a'a.** Remote Control yakan gudana daga rubutun umarni, sabis ko `nohup`, inda babu wanda zai amsa. A irin wannan yanayi ccam yana farawa ba tare da sabobin ba, maimakon ya tsaya yana jira.

## Matsaloli da gyara

### Sabobin MCP da ake rabawa ba sa cikin zaman Remote Control

Ko dai an amsa tambayar da `N`, ko babu terminal, ko kuma asusun yana aiki. Ka dakatar da Remote Control, ka rufe sauran zaman asusun, sannan ka sake gudanar da `ccam work rc` a terminal, ka amsa `y`. Don ccam ya daina tambayarka, ka saita `mcp_strategy = "sync"` a `~/.config/ccam/config.toml`. Sabobin da ke cikin zama ba sa canzawa muddin zaman yana gudana, don haka ka fara sabon zama bayan kwafin.

### "Account work is running, so its .claude.json is left alone"

Akwai zaman `work` da ke buɗe har yanzu: `ccam work` na yau da kullum, gajeren umarni, ko wata sabar Remote Control. Ka fita daga cikinsa, sannan ka sake gudanar da `ccam work rc`. Zaman da wani asusu ke gudanarwa ba sa ƙirguwa.

### ccam yana tambaya kowane lokaci

Ba ka kwafi sabobin ba tukuna. Ka amsa `y` sau ɗaya, ko ka saita `mcp_strategy = "sync"`. Idan ba ka son sabobin a Remote Control ko kaɗan, ka daina raba MCP da asusun ba tare da riƙe su ba: `ccam group leave default work --fresh`, ko ka ajiye MCP a wani rukuni na musamman da asusun ba ya ciki. `ccam group leave` shi kaɗai yana kwafar sabobin rukunin zuwa `.claude.json` na asusun, don haka Remote Control yana samun su.

### `ccam work rc` yana gazawa nan take da kuskure game da `--mcp-config`

ccam ɗinka bai kai sigar 0.6.0 ba, kuma yana miƙa `--mcp-config` ga Remote Control. Ka gudanar da `ccam update`. Da sabon ccam, wannan kuskuren yana nufin wani zaɓi da ccam bai sani ba, mai ƙima, ya zo kafin `rc`, sai ccam ya ɗauka cewa ƙimar ita ce umarnin. Ka saka `rc` kai tsaye bayan sunan asusun.

### Canjin da aka yi da `ccam mcp` bai isa Remote Control ba

`ccam mcp add` da `remove` suna sabunta kwafin asusan da ba sa aiki ne kawai, kuma suna faɗin haka: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Ka dakatar da Remote Control, sannan ka sake fara shi; ccam zai ga cewa `mcp.json` ya canza, ya sake tambayarka.

### Ana amfani da sabata maimakon ta rukunin

Idan asusun yana da sabarsa mai suna ɗaya da wata sabar rukuni, kwafin yana barin ta a wurinta, kuma ccam yana faɗin haka: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Don amfani da ta rukunin, ka cire ta asusun (`claude mcp remove -s user <name>`). Don ba kowane asusu sigarka, ka matsar da ita zuwa rukunin da `ccam mcp import work <server> --force`. Kwafin ajiyar `.claude.json` suna cikin `~/.local/state/ccam/mcp/work/backups/`, inda ccam ke riƙe guda biyar mafi sabo.

### Ina son cire sabobin da aka kwafa

`ccam mcp remove <server>` yana cire sabar daga rukunin da kuma daga kowane kwafi. Don komawa yadda abubuwa suke kafin kwafin, ka mayar da kwafin ajiya mafi sabo daga `~/.local/state/ccam/mcp/work/backups/` a lokacin da babu zaman asusun da ke aiki.

### Remote Control yana tambaya ko ka amince da foldar, ko yana fita idan babu terminal

Claude Code yana ajiye amincewa da folda a `.claude.json` na kowane asusu, don haka foldar da ka amince da ita da asusun `personal` sabuwa ce ga `work`. Ka gudanar da `ccam work` sau ɗaya a wannan foldar ka amince, sannan ka fara Remote Control a can.

### "You must be logged in with a Claude account that has a subscription"

Remote Control yana buƙatar shiga da tsarin biyan kuɗi na Claude. Ka duba imel ɗin asusun a `ccam list`, kuma ka sake shiga da `ccam login work` idan da buƙata.

### Zaman ba ya bayyana a waya

Manhajar Claude ko claude.ai/code tana shiga da wani asusun Claude dabam. Ka kwatanta imel ɗinsa da wanda `ccam list` ke nunawa ga `work`.

### ccam yana gargaɗin cewa wani zaman Claude Code yana raba tarihin tattaunawa a wannan foldar

Wani asusu na rukunin tarihi ɗaya yana aiki a wannan foldar. Idan zaman asusun biyu suka ci gaba da tattaunawa ɗaya, za su iya cakuɗa tarihin. Ka amsa `y` sai idan za su yi aiki a kan tattaunawa daban-daban, ko ka fara Remote Control a wata folda.

## Masu alaƙa

- [Sauya asusai](/features/launch)
- [Sabobin MCP da aka raba](/features/mcp)
- [Rabawa tsakanin asusai](/features/share)
- [Ƙara asusai](/features/accounts)
