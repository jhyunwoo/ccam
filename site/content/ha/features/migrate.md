---
title: "Kwafar saitin da ke akwai"
description: "Ka kwafa saituna, CLAUDE.md, extensions da sabobin MCP na ~/.claude da kake da ita tuni zuwa rukuni na ccam da umarnin ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Idan ka yi amfani da Claude Code kafin ccam, saitinka yana cikin `~/.claude` da `~/.claude.json`. `ccam migrate` yana kwafarsa zuwa rukunin rabawa, don kowane asusu da ke raba waɗannan abubuwa ta rukunin ya fara da saitin da kake da shi tuni. ccam yana karanta foldar tushe ne kawai, kuma `claude` kai tsaye yana ci gaba da aiki kamar da. Ka gudanar da shi sau ɗaya bayan `ccam add` ɗinka na farko; idan `~/.claude.json` yana da sabobin MCP, `ccam add` na farko yana ambaton su a shawarar da yake bayarwa.

Bayan haka, [dashboard](/features/dashboard#copying-what-claude-gained) yana sa ido a kan `~/.claude` da kansa: idan wani tool ya girka skill, plugin ko sabar MCP a can, yana ba da damar kwafar sababbin abubuwan zuwa kowane asusu. `ccam migrate` ya kasance hanyar kwafa da hannu, abu bayan abu ko zuwa rukunin da ka sa wa suna.

## Amfani

### Kwafa da jerin zaɓi

```sh
ccam migrate
```

`ccam migrate` yana kwafa daga `~/.claude` zuwa rukunin `default`. A terminal, idan ba ka ba da zaɓuɓɓukan abubuwa ba, kuma babu `--yes`, ccam yana fara nuna jerin zaɓi:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space (ko `x`) yana sa ko cire alama a kan abin da ke ƙarƙashin cursor, maɓallan kibiya ko `j`/`k` suna motsa cursor, Enter yana nuna shirin, Esc, `q` ko Ctrl+C kuma yana buga `Cancelled.`. Abubuwan da tushen ba shi da komai nasu, ccam yana yi musu alamar `not found`. Idan ka cire alamar dukan abubuwan, ccam yana buga `Nothing selected.` sannan ya tsaya.

Sannan ccam yana buga shirin, ya tambaye ka kafin ya kwafa:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Rukuni yana shafar asusansa kaɗai, kuma a kan abubuwan da yake rabawa kaɗai. Shi ya sa taƙaitawar take lissafa asusan rukunin. Idan rukunin ba ya raba ɗaya daga cikin abubuwan da aka kwafa, ko wasu asusai ba sa cikinsa, ccam yana buga umarnin `ccam group set <group> --add <items>` da `ccam group join <group> <accounts>` da ke gyara hakan.

### Duba shirin tukuna

```sh
ccam --dry-run migrate
```

`--dry-run` yana buga shirin, sannan ya tsaya kafin kowace tambaya ko kwafi. Jerin zaɓin yana bayyana duk da haka, don ka iya duba yadda zaɓinka zai kasance.

### Zaɓar abubuwa ba tare da jerin zaɓi ba

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Zaɓuɓɓukan abubuwa suna kwafar abubuwan da ka ambata kaɗai, kuma ccam ba ya nuna jerin zaɓi:

- `--settings`: `settings.json`;
- `--memory`: `CLAUDE.md` na gaba ɗaya;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` da `rules/`;
- `--mcp`: sabobin MCP na mai amfani (`mcpServers` a `.claude.json`);
- `--history`: tarihin tattaunawa (`projects/` da `history.jsonl`).

`-y` ko `--yes` yana kwafa ba tare da tambaya ba, kuma idan aka samu rikici yana riƙe kwafin rukunin. Idan ba ka ba da zaɓuɓɓukan abubuwa ba, kuma ccam bai nuna jerin zaɓi ba, saboda babu terminal ko ka ba da `--yes`, yana kwafar komai ban da tarihin tattaunawa. ccam yana barin tarihi a waje ta tsohuwa domin `projects/` zai iya yin girma.

### Kwafa daga wata folda ko zuwa wani rukuni

```sh
ccam migrate ~/.claude-work --group work
```

Argument na folda yana faɗin foldar Claude Code da za a kwafa daga cikinta; idan babu shi, ccam yana amfani da `~/.claude`. `-g` ko `--group` yana faɗin rukunin da za a kwafa zuwa cikinsa; idan babu shi, `default`. ccam yana ƙin sunayen `on`, `off`, `local` da `none`, misali da saƙon `"off" cannot be a group name`.

## Yadda yake aiki

ccam yana gina cikakken shiri kafin ya kwafa wani abu: yana zaɓar abubuwan, ya karanta tushen da rukunin, sannan ya tsara kowace hanya. Ba ya rubuta komai har sai ka tabbatar.

1. **Nemo tushen.** ccam yana ƙin hanyar da babu ita, wadda ba folda ba ce, ko wadda ba ta ɗauke da wani abu na Claude Code da ya sani. Idan sabobin MCP kaɗai za a kwafa, `~/.claude` maras komai, ko wadda babu ita kwata-kwata, ba matsala ba ce muddin `~/.claude.json` yana da sabobi. ccam yana nemo `.claude.json` na foldar: a cikinta, ko kuma, ga `~/.claude` da ba ta da shi a ciki, `~/.claude.json` da ke kusa da ita. A nan ne Claude Code ke ajiye shi idan ba a saita `CLAUDE_CONFIG_DIR` ba.
2. **Danganta abubuwa da hanyoyi.** Kowace hanya tana fitowa daga jerin izini ɗaya da rukunoni ke amfani da shi. ccam yana karanta sabobin MCP daga `.claude.json` ta hanyar neman wannan maɓalli ɗaya, maimakon ya karanta dukan fayil ɗin.
3. **Kwafa, ba matsarwa ba.** Fayiloli suna zuwa `~/.local/share/ccam/groups/<group>/` ta fayil na wucin gadi da ke kusa da inda za su, wanda ccam ke sauya masa suna daga baya, don haka kwafin da aka katse ba ya taɓa barin rabin fayil. Sabobin MCP suna shiga `mcp.json` na rukunin ƙarƙashin kullensa: sabar da wani process na ccam ya ƙara a wannan tsakanin tana nan, kuma ccam yana sabunta kwafin da aka yi don [Remote Control](/guides/remote-control) bayan haka.

Kowane abu yana haɗa hanyar tushe ɗaya da hanyar rukuni ɗaya:

<!-- motion:migrate-items -->

An zana layukan tarihi biyu da layi mai yanke-yanke domin ccam yana kwafar su ne kawai da `--history`. `.credentials.json` da `.claude.json` suna cikin jerin fayilolin da ccam ba ya taɓa rabawa, kuma ba sa taɓa isa rukunin: ccam yana tsayawa da kuskure na ciki idan ɗaya daga cikinsu ya bayyana a cikin hanyoyin, kuma idan yana zagaya foldar yana tsallake su ta sunansu.

ccam yana ba kowace hanya yanayi, kuma wannan yanayin ne kowane layin shiri ke bayyanawa:

<!-- motion:migrate-states -->

- **Missing** (babu): babu ita a tushen, ko fayil ne a inda ake tsammanin folda. Shirin yana ambaton ta sau ɗaya ga kowane abu da `not found, skipped`.
- **Linked** (an haɗa): hanyar tushen tana kaiwa ga kwafin rukunin tuni, misali idan tushen foldar asusu ce ta ccam.
- **Same** (iri ɗaya): rukunin yana da abu iri ɗaya tuni.
- **New** (sabo): rukunin ba shi da shi, don haka ccam yana kwafarsa gaba ɗaya.
- **Merge** (haɗawa): folda da ke ɓangarorin biyu. ccam yana ƙara fayilolin da rukunin ba shi da su kaɗai; fayilolin da suka bambanta suna zama yadda suke a rukunin, kuma shirin yana cewa `group copies kept`. Ga `plugins/`, ccam yana haɗa rajistocin `installed_plugins.json` da `known_marketplaces.json`, sannan ya sake rubuta cikakkun hanyoyin plugins don su nuna foldar rukunin.
- **Conflict** (rikici): fayil da ke ɓangarorin biyu, amma abin da ke cikinsa ya bambanta. Kai ne kake zaɓa ga kowane fayil: `keep group`, `use mine`, da kuma `merge JSON` ga fayilolin `.json` (haɗawa mai zurfi wadda ƙimar rukunin ke rinjaye idan ƙimomi sun yi karo) ko `merge by line` ga `history.jsonl`. Sabar MCP da ma'anarta ta bambanta ita ma rikici ce, mai zaɓin `keep group` ko `use mine`. Zaɓin farko a jerin shi ne tsoho idan ka danna Enter; `--yes` kuwa koyaushe yana riƙe kwafin rukunin.

Jerin zaɓin iri ɗaya ne da wanda `ccam add` ke amfani da shi; ccam yana yi wa abubuwan da babu su alama ta hanyar duba hanyoyin da jerin sabobin MCP.

### Shigar sabobin MCP

Sabobin MCP da ke shiga da OAuth suna ajiye token ɗinsu a fayil ɗin shiga, `.credentials.json` ƙarƙashin `mcpOAuth`, ba a jerin sabobin ba. ccam ba ya kwafar su. Shigar da aka kwafa tana riƙe da refresh token ɗaya da na asali, kuma sabar tana canza wannan token a sabuntawa ta farko: daga nan duk sauran masu riƙe da shi, har da `~/.claude` na tushe, suna fita daga shigar wannan sabar. Shi ya sa, ga kowace sabar da aka kwafa wadda tushen ya shiga, layin `sign-ins` na shirin yana lissafa asusan rukunin da dole ne kowannensu ya shiga da kansa da `/mcp`, kuma taƙaitawar tana maimaita hakan. Shirin ba ya lissafa shigarwar da ba ta da token, domin ba shiga ba ce; haka ma ba ya lissafa asusun da ke da shigarsa ta kansa tuni, ko sabar da rukunin ke riƙe ma'anarta. ccam ba ya rubuta wani fayil na shiga.

## Tsaro da yanayi na musamman

- ccam yana karanta tushen ne kawai. Ba ya matsar da wani fayil da ke cikinsa, ba ya haɗa shi da mahaɗi, ba ya kuma canza shi, kuma ba ya taɓa rubuta shigar tushen, har a macOS inda zai iya karanta ta daga Keychain.
- Kafin ccam ya maye gurbin fayil na rukuni, ta `use mine`, ta haɗawa, ko ta sababbin sabobin MCP a `mcp.json` da ke akwai, yana ajiye kwafin rukunin a `<group>/.ccam-backup/<time>/`. Sunan foldar ya keɓanta ga kowace gudanarwa, don haka gudanarwa biyu a daƙiƙa ɗaya ba sa rubuta kan kwafin ajiyar juna. Taƙaitawar tana buga hanyar.
- Da `--yes`, kowane rikici yana riƙe kwafin rukunin, kuma ccam yana faɗin yadda za ka zaɓa da kanka: ka sake gudanar da umarnin ba tare da `--yes` ba.
- Idan babu abin da zai canza, ccam yana buga `Nothing to copy.`; idan kowane rikici yana riƙe kwafin rukunin, yana buga `Nothing to copy: the group keeps its own copies.`
- Idan kwafi ya gaza a tsakiya, ccam yana tsayawa da `The source folder was not changed. Group files replaced so far are saved in`, tare da hanyar foldar ajiya a bayansa. Idan ka sake gudanar da shi, yana kwafar fayilolin da ba su kwafu gaba ɗaya ba.
- Idan rukunoni da dama suna raba MCP, umarnan da `ccam doctor`, `ccam ext` da `ccam mcp list` ke ba da shawara suna zuwa a siffar `ccam migrate --mcp --group <a|b>`.
- Idan babu tushen, ccam yana ƙarewa da `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Masu alaƙa

- [Rabawa tsakanin asusai](/features/share)
- [Dubawa da gyarawa](/features/doctor)
- [Amfani da asusun Claude Code da dama a kwamfuta ɗaya](/guides/multiple-claude-code-accounts)
- [Bayanin CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
