---
title: "Duba extensions"
description: "ccam ext yana nuna skills, commands, plugins, sabobin MCP da hooks da kowane asusu ke lodawa, inda kowanne ya fito, da abin da ya lalace."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` yana amsa tambayar nan: "Me ya sa wannan skill (ko sabar MCP) ke aiki a wani asusu, amma ba ya aiki a ɗayan?" Ga kowane asusu, yana lissafa extensions da Claude Code ke lodawa da inda kowanne ya fito: rukunin rabawa, foldar asusun kanta, ko project ɗin da kake ciki. A ƙarƙashin teburin, yana lissafa abubuwan da ke hana extension lodawa yadda kake tsammani. Ba ya canza komai.

## Amfani

```sh
ccam ext
ccam ext work
```

`ccam ext` yana nuna dukan asusai gefe da gefe, `ccam ext work` kuma yana nuna `work` kaɗai (ta suna ko lamba):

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

Kowane akwati a teburin yana faɗin tushen wannan abu a wannan asusun: rukunin rabawa (`default`), `account` idan abin yana cikin foldar asusun kanta, `local` ga sabar MCP da asusun ke da ita don wannan foldar kaɗai, ko `-` idan asusun ba shi da shi. Plugin da aka girka amma ba a kunna ba yana nuna `(off)` bayan tushensa. `!` yana yi wa abu mai matsala alama, kuma bayanin matsalar yana ƙarƙashin teburin; matsalolin da ba na wani asusu ba, kamar sabobin da `claude` kai tsaye kaɗai ke da su, suna zuwa a ƙarshe ba tare da suna ba.

```sh
ccam ext --json
```

`--json` yana buga rahoto iri ɗaya don rubutun umarni (`accounts`, project ɗin, `problems`), tare da `remote` a kan sabobin MCP da Claude Code ke haɗuwa da su ta network. Idan babu asusai, yana buga rahoton da `accounts: []`.

## Abin da yake karantawa

| Iri | Inda | Tushen da yake nunawa |
| --- | --- | --- |
| Skills | kowace folda a `skills/` mai `SKILL.md` | rukunin da `skills/` ke nuni zuwa gare shi, ko `account` |
| Commands, agents | fayilolin `.md` a ƙarƙashin `commands/` da `agents/`; waɗanda ke cikin ƙananan foldoji suna bayyana kamar `folder/name` | rukunin, ko `account` |
| Plugins | `plugins/installed_plugins.json`, wanda `enabledPlugins` a saitunan asusun da na project ɗin ke kunnawa ko kashewa; plugin da aka girka don project ɗaya kawai yana bayyana a wannan project ɗin kaɗai | rukunin, ko `account`; `(off)` idan ba a kunna shi ba |
| Sabobin MCP | `mcp.json` na rukunin (idan ana raba MCP), `.claude.json` na asusun (sabobinsa na kansa, da waɗanda yake da su don wannan foldar kaɗai), da sabobin plugins ɗinsa, da sunan `plugin:<plugin>:<server>` | rukunin, `account` ko `local` |
| Hooks | `hooks` a `settings.json`, adadinsu ga kowane event | rukunin, ko `account` |
| Wannan project | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` da `.mcp.json` a foldar da kake ciki | ana lissafa su sau ɗaya; asusun da bai amince da foldar ba yana samun matsala game da sabobin `.mcp.json` na project ɗin |

## Matsalolin da yake ba da rahotonsu

- **Mahaɗai da suka lalace**: mahaɗi a `skills/`, `commands/` ko `agents/` wanda abin da yake nunawa ya ɓace, ko foldar da ake rabawa (`skills`, `commands`, `agents`, `plugins`) da ke nuna wurin da babu shi (ka gyara ta da `ccam doctor --fix`, wanda ke sake ƙirƙirar foldar rukuni da ta ɓace).
- **Foldar skill da ba ta da `SKILL.md`**: Claude Code yana tsallake ta.
- **Sabar MCP da aka ayyana ta daban a wurare biyu**: `mcp.json` na rukunin da `.claude.json` na asusun, ko ɗaya daga cikinsu da `.mcp.json` na project ɗin. Ma'anoni iri ɗaya a wuraren biyu (waɗanda `mcp_strategy = "sync"` ke rubutawa) ba matsala ba ne. Ka matsar da sabar asusu ta kansa zuwa rukunin da `ccam mcp import <account> <server>`.
- **`installed_plugins.json` da ba ingantaccen JSON ba ne**, plugin da `enabledPlugins` bai ambata ba, da plugin da foldarsa ta ɓace.
- **Sabobin da asusu ɗaya kaɗai ke lodawa**: sabar da ke cikin `.claude.json` na wannan asusun kaɗai, wadda sauran asusan rukuninsa ba sa lodawa, da wadda ke cikin local scope na asusun don wannan foldar (abin da `claude mcp add` ke yi sai dai idan ka ba shi `-s user`). Kowacce tana zuwa da umarnin `ccam mcp import` da ke raba ta. Sabobin da ke `~/.claude.json` na `claude` kai tsaye, waɗanda babu asusun da ke loda su, suna zuwa da umarnin `ccam migrate --mcp`.
- **Sabar project da ke jiran amincewa**: asusun bai amince da foldar ba tukuna, don haka Claude Code yana tambaya sau ɗaya, kuma kafin nan sabobin `.mcp.json` na project ɗin suna jira. Matsalar tana faɗin inda za ka amince da su: `"enabledMcpjsonServers"` a `settings.json` na asusan rukunin da ke raba saituna, ko na wannan asusun. Amincewar da aka ba babban worktree na git repository tana aiki ga sauran worktrees ɗinsa ma.
- **Shiga da connectors**: sabar MCP da ke buƙatar shiga a wannan asusun alhali wani asusu ya shiga cikinta (shiga tana aiki ga asusu ɗaya kaɗai; ka shiga da `/mcp`), da connectors na claude.ai da wani asusu ya yi amfani da su, amma wannan bai yi ba.

## Tsaro da yanayi na musamman

- `ccam ext` ba ya canza komai, kuma ba ya yin buƙatun network. Yana karanta sunayen sabobi da adadin hooks, amma ba ya taɓa karanta ƙimomin `env` ko headers a ma'anonin MCP. Don duba shiga, yana karanta sunayen shigar MCP a bayanan shigar kowane asusu (a macOS daga Keychain), ba token ɗin ba, kuma sai ga asusan da ke loda sabar da wani asusu dabam ma ke lodawa.
- Yana nuna abin da ke kan disk. Sabar da managed settings suka toshe tana bayyana duk da haka; plugin da aka kashe a saituna yana nuna `(off)`.
- Ka gudanar da shi a foldar project ɗin don rahoton ya haɗa da foldar `.claude` da `.mcp.json` na wannan project ɗin.

## Masu alaƙa

- [Rabawa tsakanin asusai](/features/share)
- [Sabobin MCP da aka raba](/features/mcp)
- [Dubawa da gyarawa](/features/doctor)
