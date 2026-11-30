---
title: "Bayanin CLAUDE_CONFIG_DIR"
description: "Abin da CLAUDE_CONFIG_DIR ke yi a Claude Code, abin da foldar ke ɗauke da shi, inda macOS ke ajiye bayanan shiga, da fayilolin da asusai za su iya rabawa."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` yana gaya wa Claude Code foldar da zai yi amfani da ita maimakon `~/.claude`. Duk abin da ya keɓanta ga asusu yana cikinta: bayanan shiga, saituna, sabobin MCP, plugins da tarihin tattaunawa. Idan ka saita shi zuwa foldoji daban-daban, za ka samu asusai daban-daban.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## Shin Claude Code yana goyon bayan CLAUDE_CONFIG_DIR a hukumance?

E. Claude Code yana lissafa shi cikin [environment variables ɗinsa](https://code.claude.com/docs/en/env-vars) a matsayin hanyar sauya foldar saituna, "useful for running multiple accounts side by side" (yana da amfani wajen gudanar da asusai da dama gefe da gefe), kuma [jagorarsa ta shiga](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) tana amfani da shi wajen shiga da asusai da dama. Za ka iya saita shi a shell ɗinka ko a saitunan mai amfani (user settings), amma ba a saitunan project ba.

## Me ke cikin foldar?

An duba da Claude Code 2.1.309:

| Hanya | Abin da ke ciki | Ana iya rabawa |
| --- | --- | --- |
| `.credentials.json` | Token na shiga (Linux, Windows), token na OAuth na MCP | A'a |
| `.claude.json` | Bayanan asusu, sabobin MCP na mai amfani, yanayin kowane project | A'a (sabobin MCP ta wata hanya dabam) |
| `settings.json` | Izini, hooks, model, layin matsayi, plugins | E |
| `CLAUDE.md` | Umarnai na gaba ɗaya | E |
| `agents/`, `commands/`, `skills/`, `plugins/` | Extensions | E |
| `projects/` | Tattaunawa a fayilolin `.jsonl`, ƙwaƙwalwar kowane project | E |
| `history.jsonl` | Tarihin prompts | E |
| `sessions/`, `shell-snapshots/`, `cache/` da sauransu | Yanayin da Claude Code ke amfani da shi yayin aiki | A'a |

## Me ke yawan ruɗar mutane?

**Idan babu `CLAUDE_CONFIG_DIR`, `.claude.json` ba ya cikin `~/.claude`.** A wannan yanayin Claude Code yana ajiye shi a `~/.claude.json`, a gefen foldar. Idan ka fara amfani da `CLAUDE_CONFIG_DIR=~/.claude`, Claude Code zai nemi `~/.claude/.claude.json` maimakon haka, kuma ba zai sami asusunka ba. `ccam import` yana magance wannan ta hanyar haɗa fayilolin biyu da mahaɗi. Idan `~/.claude` yana da nasa `.claude.json` tuni, daga wani gudu na baya da `CLAUDE_CONFIG_DIR=~/.claude`, ccam yana barin fayilolin biyu yadda suke, ya kuma faɗa maka, domin kai kaɗai ka san wanne ne daidai.

**A macOS, bayanan shiga suna cikin Keychain, ba a cikin foldar ba.** Claude Code yana ajiye su da sunan `Claude Code-credentials`. Idan an saita `CLAUDE_CONFIG_DIR`, Claude Code yana ƙara `-` a ƙarshen sunan, tare da lambobin hex 8 na farko daga SHA-256 na hanyar foldar. Sunan asusun da ke kan wannan abu a Keychain shi ne `$USER`. Saboda haka kowace folda tana samun nata abin a Keychain, kuma idan ka matsar da folda ko ka sauya mata suna, za ta rasa shigarta. Shi ya sa `ccam rename` ba ya sauya sunan foldar a macOS. Idan Keychain ya ƙi rubutun, Claude Code yana komawa ga `.credentials.json` da ke cikin foldar, kamar yadda [takardunsa](https://code.claude.com/docs/en/authentication#credential-management) suka bayyana.

**Ba kowace shiga ce ke zama a cikin foldar ba.** Shiga ta Claude Console da ba ta da API key, Claude Code yana ajiye ta a wajen foldar, don haka foldoji daban-daban ba za su iya ware irin waɗannan shiga biyu ba. Shigar claude.ai da API keys kuwa, kowace folda tana riƙe nata.

## Ina foldar take a Windows?

Ta tsohuwa ita ce `%USERPROFILE%\.claude`. Bayanan shiga suna cikin `.credentials.json` da ke cikinta, ko kuma a Windows Credential Manager idan an saita Claude Code ya yi amfani da shi; a can sunansu yana fitowa daga hanyar foldar, kamar a macOS. Ga kowane ƙarin asusu, ka saita `CLAUDE_CONFIG_DIR` zuwa wata folda, kamar yadda ake yi a Linux da macOS.

## Shin foldoji za su iya raba fayiloli?

Symbolic links suna aiki: Claude Code yana karantawa da rubutu ta `settings.json` ko foldar `projects/` da ke mahaɗi, kuma yana barin mahaɗin yadda yake. Sabobin MCP ne kaɗai suka bambanta, domin suna cikin `.claude.json` tare da bayanan shiga; ka miƙa su da `--mcp-config` maimakon haka.

ccam yana gina aikinsa daidai a kan waɗannan ƙa'idodi. Duba [rabawa](/features/share) don ganin yadda yake haɗa foldoji, da [jagorar asusai da dama](/guides/multiple-claude-code-accounts) don bayanin gaba ɗaya.
