---
title: "Kunakili usanidi uliopo"
description: "Nakili mipangilio, CLAUDE.md, viendelezi na seva za MCP za ~/.claude uliyonayo tayari kwenda kwenye kikundi cha ccam kwa ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Ikiwa ulitumia Claude Code kabla ya ccam, usanidi wako uko katika `~/.claude` na `~/.claude.json`. `ccam migrate` huunakili kwenye kikundi cha kushiriki, ili kila akaunti inayoshiriki vipengele hivyo kupitia kikundi ianze na usanidi ulio nao tayari. Folda chanzo husomwa tu, na `claude` ya kawaida huendelea kufanya kazi kama awali. Iendeshe mara moja tu, baada ya `ccam add` yako ya kwanza; `~/.claude.json` ikiwa na seva za MCP, `ccam add` ya kwanza huzitaja katika kidokezo chake.

Baada ya hapo, [dashibodi](/features/dashboard#copying-what-claude-gained) hufuatilia `~/.claude` yenyewe: zana inaposakinisha skill, plugin au seva ya MCP humo, hutoa kunakili vitu hivyo vipya kwenye kila akaunti. `ccam migrate` hubaki njia ya kunakili kwa mkono, kipengele kimoja kimoja au kwenye kikundi unachokitaja.

## Jinsi ya kutumia

### Kunakili kwa orodha ya kuteua

```sh
ccam migrate
```

`ccam migrate` hunakili kutoka `~/.claude` kwenda kwenye kikundi `default`. Kwenye terminal, bila chaguo za vipengele na bila `--yes`, ccam kwanza huonyesha orodha ya kuteua:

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

Space (au `x`) huteua au huondoa uteuzi wa kipengele kilicho chini ya kishale, vitufe vya mishale au `j`/`k` husogeza kishale, Enter huonyesha mpango, na Esc, `q` au Ctrl+C huchapisha `Cancelled.`. Vipengele ambavyo havina kitu chochote kwenye chanzo huwekewa alama `not found`. Ukiondoa uteuzi wa kila kitu, ccam huchapisha `Nothing selected.` na husimama.

Kisha ccam huchapisha mpango na huuliza kabla ya kunakili:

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

Kikundi huathiri akaunti zake tu, na vipengele kinavyoshiriki tu, kwa hiyo muhtasari huorodhesha akaunti za kikundi. Ikiwa kikundi hakishiriki mojawapo ya vipengele vilivyonakiliwa, au baadhi ya akaunti hazimo ndani yake, ccam huchapisha amri za `ccam group set <group> --add <items>` na `ccam group join <group> <accounts>` zinazobadilisha hali hiyo.

### Kuona mpango kabla

```sh
ccam --dry-run migrate
```

`--dry-run` huchapisha mpango na husimama kabla ya swali lolote au unakili wowote. Orodha ya kuteua bado huonekana, kwa hiyo unaweza kujaribu uteuzi na kuona mpango wake mapema.

### Kuchagua vipengele bila orodha ya kuteua

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Chaguo za vipengele hunakili vipengele unavyovitaja pekee, na ccam haionyeshi orodha ya kuteua:

- `--settings`: `settings.json`;
- `--memory`: `CLAUDE.md` ya jumla;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` na `rules/`;
- `--mcp`: seva za MCP za mtumiaji (`mcpServers` katika `.claude.json`);
- `--history`: historia ya mazungumzo (`projects/` na `history.jsonl`).

`-y` au `--yes` hunakili bila kuuliza, na kukiwa na mgongano hubakiza nakala ya kikundi. Usipotoa chaguo za vipengele na ccam isionyeshe orodha ya kuteua, kwa sababu hakuna terminal au umetoa `--yes`, ccam hunakili kila kitu isipokuwa historia ya mazungumzo. Historia huachwa nje kwa chaguo-msingi kwa sababu `projects/` inaweza kuwa kubwa.

### Kunakili kutoka folda nyingine au kwenda kikundi kingine

```sh
ccam migrate ~/.claude-work --group work
```

Hoja ya folda hutaja folda ya Claude Code ya kunakili kutoka kwayo; bila hoja hiyo, ccam hutumia `~/.claude`. `-g` au `--group` hutaja kikundi cha kunakili ndani yake; bila chaguo hilo, kikundi ni `default`. Majina `on`, `off`, `local` na `none` hukataliwa, kwa mfano kwa ujumbe `"off" cannot be a group name`.

## Jinsi inavyofanya kazi

ccam huunda mpango kamili kabla ya kunakili chochote: huchagua vipengele, husoma chanzo na kikundi, na hupanga kila njia. Hakuna kinachoandikwa hadi uthibitishe.

1. **Kupata chanzo.** ccam hukataa njia isiyokuwepo, isiyo folda, au isiyo na kipengele chochote kinachojulikana cha Claude Code. Kwa seva za MCP pekee, `~/.claude` tupu au isiyokuwepo inakubalika mradi `~/.claude.json` ina seva. ccam hupata `.claude.json` inayohusiana na folda: iliyo ndani yake, au, kwa `~/.claude` isiyo na faili hiyo ndani yake, `~/.claude.json` iliyo kando yake. Hapo ndipo Claude Code huiweka wakati `CLAUDE_CONFIG_DIR` haijawekwa.
2. **Kuhusisha vipengele na njia.** Kila njia hutoka kwenye orodha ile ile ya njia zinazoruhusiwa ambayo vikundi hutumia. Seva za MCP husomwa kutoka `.claude.json` kwa kutafuta ufunguo huo mmoja badala ya kuchanganua faili nzima.
3. **Kunakili, kamwe si kuhamisha.** Faili huenda `~/.local/share/ccam/groups/<group>/` kupitia faili ya muda iliyo kando ya lengo, ambayo kisha hubadilishwa jina, kwa hiyo unakili uliokatizwa hauachi kamwe faili iliyonakiliwa nusu. Seva za MCP huingia katika `mcp.json` ya kikundi chini ya kufuli yake: seva ambayo mchakato mwingine wa ccam huongeza katikati hubaki, na nakala zilizoundwa kwa ajili ya [Remote Control](/guides/remote-control) husasishwa baadaye.

Kila kipengele huhusisha njia moja ya chanzo na njia moja ya kikundi:

<!-- motion:migrate-items -->

Safu mbili za historia zimechorwa kwa vistari kwa sababu hunakiliwa kwa `--history` tu. `.credentials.json` na `.claude.json` ziko kwenye orodha ya ccam ya faili zisizoshirikiwa, na hazifiki kamwe kwenye kikundi: ccam husimama kwa hitilafu ya ndani ikiwa mojawapo itaonekana kati ya njia, na upitiaji wa folda huziruka kwa majina yake.

ccam huipa kila njia hali; kila mstari wa mpango hueleza hali hiyo:

<!-- motion:migrate-states -->

- **Missing**: haipo kwenye chanzo, au ni faili mahali ambapo folda inatarajiwa. Huorodheshwa mara moja kwa kila kipengele kama `not found, skipped`.
- **Linked**: njia ya chanzo tayari inaishia kwenye nakala ya kikundi, kwa mfano chanzo kinapokuwa folda ya akaunti ya ccam.
- **Same**: kikundi tayari kina maudhui yanayofanana kabisa.
- **New**: kikundi hakina njia hiyo, kwa hiyo hunakiliwa nzima.
- **Merge**: folda iliyopo pande zote mbili. ccam huongeza tu faili ambazo kikundi hakina; faili zinazotofautiana hubaki kama zilivyo kwenye kikundi, na mpango husema `group copies kept`. Kwa `plugins/`, rejista `installed_plugins.json` na `known_marketplaces.json` huunganishwa, na njia kamili za plugins huandikwa upya ili zielekee folda ya kikundi.
- **Conflict**: faili iliyopo pande zote mbili ikiwa na maudhui tofauti. Unachagua kwa kila faili: `keep group`, `use mine`, pamoja na `merge JSON` kwa faili za `.json` (uunganishaji wa kina ambapo kikundi hushinda thamani zinapogongana) au `merge by line` kwa `history.jsonl`. Seva ya MCP ambayo ufafanuzi wake unatofautiana pia ni mgongano, ikiwa na `keep group` au `use mine`. Chaguo la kwanza lililoorodheshwa ndilo chaguo-msingi unapobonyeza Enter; `--yes` daima hubakiza nakala ya kikundi.

Orodha ya kuteua ni ya aina ile ile ambayo `ccam add` hutumia; ccam huweka alama kwenye vipengele visivyokuwepo kwa kukagua njia na orodha ya seva za MCP.

### Kuingia kwenye seva za MCP

Kwa seva za MCP zinazoingia kwa OAuth, tokeni huhifadhiwa katika faili ya kuingia, `.credentials.json`, chini ya `mcpOAuth`, si katika orodha ya seva. ccam haizinakili. Nakala ya kuingia hubeba refresh token ile ile ya kuingia kwa asili, na seva huibadilisha tokeni hiyo inapohuishwa mara ya kwanza: hapo kila mwenye nakala nyingine, ikiwemo `~/.claude` chanzo, hutolewa kwenye seva hiyo. Kwa hiyo, kwa kila seva iliyonakiliwa ambayo chanzo kimeingia, mstari wa `sign-ins` wa mpango huorodhesha akaunti za kikundi zinazopaswa kuingia zenyewe kwa `/mcp`, na muhtasari hurudia orodha hiyo. Ingizo lisilo na tokeni si kuingia na haliorodheshwi, wala akaunti ambayo tayari imeingia yenyewe, wala seva ambayo kikundi hubakiza ufafanuzi wake. Hakuna faili ya kuingia inayoandikwa.

## Usalama na hali maalum

- Chanzo husomwa tu. Hakuna faili ndani yake inayohamishwa, kuunganishwa au kubadilishwa, na taarifa za kuingia za chanzo haziandikwi kamwe, hata kwenye macOS ambapo zinaweza kusomwa kutoka Keychain.
- Kabla ya faili ya kikundi kubadilishwa, kwa `use mine`, kwa uunganishaji, au kwa seva mpya za MCP katika `mcp.json` iliyopo, nakala ya kikundi huhifadhiwa katika `<group>/.ccam-backup/<time>/`. Jina la folda ni la kipekee kwa kila uendeshaji, kwa hiyo hata amri ikiendeshwa mara mbili katika sekunde ile ile, nakala rudufu za uendeshaji mmoja haziandikwi juu ya za mwingine. Muhtasari huchapisha njia hiyo.
- Kwa `--yes`, nakala ya kikundi hubaki katika kila mgongano, na ccam hukueleza jinsi ya kuchagua mwenyewe: endesha amri ile ile bila `--yes`.
- Ikiwa hakuna kitakachobadilika, ccam huchapisha `Nothing to copy.`; ikiwa nakala ya kikundi inabaki katika kila mgongano, huchapisha `Nothing to copy: the group keeps its own copies.`
- Unakili ukishindwa katikati, ccam husimama kwa `The source folder was not changed. Group files replaced so far are saved in` ikifuatiwa na folda ya nakala rudufu. Ukiiendesha tena, hunakili faili ambazo hazikunakiliwa kikamilifu.
- Vikundi kadhaa vinaposhiriki MCP, amri ambazo `ccam doctor`, `ccam ext` na `ccam mcp list` hupendekeza huwa `ccam migrate --mcp --group <a|b>`.
- Chanzo kisipokuwepo, ccam humaliza kwa `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Zinazohusiana

- [Kushiriki kati ya akaunti](/features/share)
- [Kukagua na kurekebisha](/features/doctor)
- [Akaunti kadhaa za Claude Code kwenye kompyuta moja](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR imefafanuliwa](/guides/claude-config-dir)
