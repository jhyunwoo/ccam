---
title: "Pagsusuri ng mga extension"
description: "Ipinapakita ng ccam ext ang mga skill, command, plugin, MCP server at hook na nilo-load ng bawat account, kung saan galing ang bawat isa, at kung ano ang sira."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

Sinasagot ng `ccam ext` ang tanong na "Bakit gumagana ang skill (o MCP server) na ito sa isang account pero hindi sa isa pa?" Inililista nito, para sa bawat account, ang mga extension na nilo-load ng Claude Code at kung saan galing ang bawat isa: isang share group, ang sariling folder ng account, o ang project na kinaroroonan mo. Sa ilalim ng table, inililista nito ang mga pumipigil sa isang extension na mag-load gaya ng inaasahan mo. Wala itong binabago.

## Paggamit

```sh
ccam ext
ccam ext work
```

Magkakatabing ipinapakita ng `ccam ext` ang lahat ng account, at `work` lang ang ipinapakita ng `ccam ext work` (ayon sa pangalan o numero):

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

Sinasabi ng bawat cell kung saan galing ang item na iyon sa account na iyon: ang share group (`default`), `account` kapag nasa sariling folder ng account ito, `local` para sa MCP server na mayroon ang account sa folder na ito lang, o `-` kapag wala ito sa account. May `(off)` pagkatapos ng source ang plugin na naka-install pero hindi naka-on. Minamarkahan ng `!` ang item na may problema, na ipinapaliwanag sa ilalim ng table; nasa hulihan, nang walang pangalan, ang mga problemang hindi kabilang sa anumang account, gaya ng mga server na ang karaniwang `claude` lang ang mayroon.

```sh
ccam ext --json
```

Ipi-print ng `--json` ang parehong ulat para sa mga script (`accounts`, ang project, `problems`), na may `remote` sa mga MCP server na inaabot ng Claude Code sa network. Kapag walang account, ipi-print nito ang ulat na may `accounts: []`.

## Ano ang binabasa nito

| Uri | Saan | Ipinapakitang source |
| --- | --- | --- |
| Mga skill | bawat folder sa `skills/` na may `SKILL.md` | ang group na tinuturo ng link na `skills/`, o `account` |
| Mga command, agent | mga `.md` file sa ilalim ng `commands/` at `agents/`, at ang mga subfolder bilang `folder/name` | ang group, o `account` |
| Mga plugin | `plugins/installed_plugins.json`, na ino-on o ino-off ng `enabledPlugins` sa settings ng account at ng project; lumalabas lang sa project na iyon ang plugin na naka-install para sa iisang project | ang group, o `account`; `(off)` kapag hindi naka-on |
| Mga MCP server | ang `mcp.json` ng group (kapag shine-share ang MCP), ang `.claude.json` ng account (ang sarili nitong mga server, at ang mga para sa folder na ito lang), at ang mga server ng mga plugin nito, bilang `plugin:<plugin>:<server>` | ang group, `account` o `local` |
| Mga hook | `hooks` sa `settings.json`, binibilang bawat event | ang group, o `account` |
| Ang project na ito | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` at `.mcp.json` sa kasalukuyang folder | inililista nang isang beses; may problemang iniuulat para sa mga `.mcp.json` server ng account na hindi pa nagtitiwala sa folder |

## Mga problemang iniuulat nito

- **Mga sirang link**: link sa `skills/`, `commands/` o `agents/` na wala na ang target, o shared na folder (`skills`, `commands`, `agents`, `plugins`) na naka-link sa lugar na wala (ayusin ito gamit ang `ccam doctor --fix`, na gumagawa ulit ng nawawalang group folder).
- **Skill folder na walang `SKILL.md`**: nilalaktawan ito ng Claude Code.
- **MCP server na magkaiba ang definition sa dalawang lugar**: sa `mcp.json` ng group at sa `.claude.json` ng account, o sa isa sa mga iyon at sa `.mcp.json` ng project. Hindi problema ang magkaparehong definition sa dalawang lugar (na isinusulat ng `mcp_strategy = "sync"`). Ilipat sa group ang sariling server ng isang account gamit ang `ccam mcp import <account> <server>`.
- **`installed_plugins.json` na hindi valid na JSON**, plugin na hindi binabanggit ng `enabledPlugins`, at plugin na nawawala ang folder.
- **Mga server na iisang account lang ang naglo-load**: server na nasa `.claude.json` lang ng account na ito, na hindi nilo-load ng ibang account sa group nito, at server na nasa local scope ng account para sa folder na ito (ang ginagawa ng `claude mcp add` maliban kung may `-s user`). May kasamang `ccam mcp import` command ang bawat isa, na magshe-share dito. May kasamang `ccam migrate --mcp` command naman ang mga server sa `~/.claude.json` ng karaniwang `claude` na hindi nilo-load ng anumang account.
- **Project server na naghihintay ng pag-apruba**: hindi pa nagtitiwala ang account sa folder, kaya magtatanong nang isang beses ang Claude Code, at hanggang doon, naghihintay ang mga server sa `.mcp.json` ng project. Sinasabi ng problema kung saan aaprubahan ang mga ito: sa `"enabledMcpjsonServers"` sa `settings.json` ng mga account ng settings group, o ng account na ito. Nalalapat din sa ibang worktree ng isang git repository ang tiwalang ibinigay sa main worktree nito.
- **Mga sign-in at connector**: MCP server na kailangan pang mag-sign in sa account na ito habang naka-sign in na rito ang ibang account (sa iisang account lang may bisa ang isang sign-in; mag-sign in gamit ang `/mcp`), at mga claude.ai connector na nagamit na ng ibang account pero hindi pa ng account na ito.

## Kaligtasan at mga espesyal na kaso

- Walang binabago ang `ccam ext` at wala itong network request. Mga pangalan ng server at bilang ng hook ang binabasa nito, hindi kailanman ang mga value ng `env` o ng mga header sa mga MCP definition. Para sa pagsusuri ng sign-in, binabasa nito ang mga pangalan ng MCP sign-in sa login ng bawat account (sa macOS, mula sa Keychain), pero hindi ang mismong mga token, at para lang sa mga account na naglo-load ng server na nilo-load din ng ibang account.
- Ang nasa disk ang ipinapakita nito. Lumalabas pa rin ang server na hinarang ng managed settings; may `(off)` ang plugin na naka-off sa settings.
- Patakbuhin ito sa project folder para maisama ang `.claude` folder at `.mcp.json` ng project na iyon.

## Kaugnay

- [Pag-share sa pagitan ng mga account](/features/share)
- [Mga shared na MCP server](/features/mcp)
- [Pagsusuri at pag-aayos](/features/doctor)
