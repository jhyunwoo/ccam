---
title: "Kukagua viendelezi"
description: "ccam ext huonyesha skills, commands, plugins, seva za MCP na hooks ambazo kila akaunti hupakia, kila kimoja kinatoka wapi, na kipi kimeharibika."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` hujibu swali hili: "Kwa nini skill hii (au seva hii ya MCP) inafanya kazi katika akaunti moja lakini si katika nyingine?" Kwa kila akaunti, huorodhesha viendelezi ambavyo Claude Code hupakia na mahali kila kimoja kinapotoka: kikundi cha kushiriki, folda ya akaunti yenyewe, au mradi uliomo. Chini ya jedwali huorodhesha kile kinachozuia kiendelezi kisipakiwe kama unavyotarajia. Haibadilishi chochote.

## Jinsi ya kutumia

```sh
ccam ext
ccam ext work
```

`ccam ext` huonyesha akaunti zote kando kwa kando, na `ccam ext work` huonyesha `work` pekee (kwa jina au kwa namba):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

Kila kisanduku hutaja chanzo cha kipengele hicho katika akaunti hiyo: kikundi cha kushiriki (`default`), `account` kipengele kikiwa katika folda ya akaunti yenyewe, `local` kwa seva ya MCP ambayo akaunti inayo kwa folda hii pekee, au `-` kama akaunti haina kipengele hicho. Plugin iliyosakinishwa lakini haijawashwa huonyesha `(off)` baada ya chanzo chake. `!` huashiria kipengele chenye tatizo, na tatizo hilo hufafanuliwa chini ya jedwali. Matatizo yasiyohusu akaunti yoyote, kama seva ambazo `claude` ya kawaida pekee inazo, huja mwisho bila jina la akaunti.

```sh
ccam ext --json
```

`--json` huchapisha ripoti ile ile kwa ajili ya script (`accounts`, mradi, `problems`), pamoja na `remote` kwenye seva za MCP ambazo Claude Code huzifikia kupitia mtandao. Kukiwa hakuna akaunti yoyote, huchapisha ripoti yenye `accounts: []`.

## Kile inachosoma

| Aina | Mahali | Chanzo kinachoonyeshwa |
| --- | --- | --- |
| Skills | kila folda iliyo ndani ya `skills/` yenye `SKILL.md` | kikundi ambacho `skills/` huelekeza kwake, au `account` |
| Commands, agents | faili za `.md` zilizo chini ya `commands/` na `agents/`; folda ndogo huonyeshwa kama `folder/name` | kikundi, au `account` |
| Plugins | `plugins/installed_plugins.json`, zikiwashwa au kuzimwa na `enabledPlugins` katika mipangilio ya akaunti na ya mradi; plugin iliyosakinishwa kwa mradi mmoja tu huonekana katika mradi huo pekee | kikundi, au `account`; `(off)` isipowashwa |
| Seva za MCP | `mcp.json` ya kikundi (MCP inaposhirikiwa), `.claude.json` ya akaunti (seva zake yenyewe, na zile ilizo nazo kwa folda hii pekee), na seva za plugins zake, kama `plugin:<plugin>:<server>` | kikundi, `account` au `local` |
| Hooks | `hooks` katika `settings.json`, zikihesabiwa kwa kila tukio (event) | kikundi, au `account` |
| Mradi huu | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` na `.mcp.json` katika folda ya sasa | huorodheshwa mara moja tu; akaunti ambayo haijaiamini folda hupata tatizo kuhusu seva za `.mcp.json` |

## Matatizo inayoripoti

- **Viungo vilivyovunjika**: kiungo katika `skills/`, `commands/` au `agents/` ambacho lengo lake halipo tena, au folda inayoshirikiwa (`skills`, `commands`, `agents`, `plugins`) inayoelekea mahali pasipokuwepo. Irekebishe kwa `ccam doctor --fix`, ambayo huunda upya folda ya kikundi inayokosekana.
- **Folda ya skill isiyo na `SKILL.md`**: Claude Code huiruka.
- **Seva ya MCP iliyofafanuliwa tofauti katika sehemu mbili**: `mcp.json` ya kikundi na `.claude.json` ya akaunti, au mojawapo ya hizo na `.mcp.json` ya mradi. Fafanuzi zinazofanana kabisa katika sehemu zote mbili (kama zile ambazo `mcp_strategy = "sync"` huandika) si tatizo. Hamishia seva ya akaunti yenyewe kwenye kikundi kwa `ccam mcp import <account> <server>`.
- **`installed_plugins.json` isiyo JSON halali**, plugin ambayo `enabledPlugins` haiitaji, na plugin ambayo folda yake haipo.
- **Seva ambazo akaunti moja tu hupakia**: seva iliyo katika `.claude.json` ya akaunti hii pekee, ambayo akaunti nyingine za kikundi chake hazipakii, na seva iliyo katika local scope ya akaunti kwa folda hii (hivyo ndivyo `claude mcp add` hufanya isipopewa `-s user`). Kila moja huonyeshwa pamoja na amri ya `ccam mcp import` inayoishiriki. Seva zilizo katika `~/.claude.json` ya `claude` ya kawaida ambazo hakuna akaunti inayozipakia huonyeshwa pamoja na amri ya `ccam migrate --mcp`.
- **Seva ya mradi inayosubiri idhini**: akaunti bado haijaiamini folda, kwa hiyo Claude Code itauliza mara moja tu, na hadi wakati huo seva za `.mcp.json` ya mradi husubiri. Tatizo hilo husema mahali pa kuziidhinisha: `"enabledMcpjsonServers"` katika `settings.json` ya akaunti za kikundi kinachoshiriki mipangilio, au ya akaunti hii. Uamuzi wa kuiamini worktree kuu ya hazina ya git hutumika pia kwa worktrees zake nyingine.
- **Kuingia na connectors**: seva ya MCP inayohitaji kuingia katika akaunti hii ilhali akaunti nyingine imeshaingia kwenye seva hiyo (kuingia kunahusu akaunti moja tu; ingia kwa `/mcp`), na connectors za claude.ai ambazo akaunti nyingine imezitumia lakini hii bado haijazitumia.

## Usalama na hali maalum

- `ccam ext` haibadilishi chochote na haitumi ombi lolote kwenye mtandao. Husoma majina ya seva na idadi ya hooks, kamwe si thamani za `env` wala headers zilizo katika fafanuzi za MCP. Kwa ukaguzi wa kuingia, husoma majina ya seva za MCP ambazo akaunti imeingia, kutoka kwenye taarifa za kuingia za kila akaunti (kwenye macOS, kutoka Keychain), kamwe si tokeni. Hufanya hivyo tu kwa akaunti zinazopakia seva ambayo akaunti nyingine pia huipakia.
- Huonyesha kilichopo kwenye diski. Seva iliyozuiwa na mipangilio inayosimamiwa (managed settings) bado huonekana; plugin iliyozimwa katika mipangilio huonyesha `(off)`.
- Iendeshe ndani ya folda ya mradi ili folda ya `.claude` na `.mcp.json` ya mradi huo zijumuishwe.

## Zinazohusiana

- [Kushiriki kati ya akaunti](/features/share)
- [Seva za MCP zinazoshirikiwa](/features/mcp)
- [Kukagua na kurekebisha](/features/doctor)
