---
title: "Mga background session ng bawat account"
description: "Nasa isang table ng ccam agents ang mga Claude Code background agent at bukas na session ng mga account mo, at binubuksan ng ccam attach ang isa ayon sa ID."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Hiwalay sa bawat account ang mga background session ng Claude Code (`claude --bg`, agent view): ipinapakita lang ng `claude agents` ang mga session ng account na gamit nito. Sabay-sabay na tinatanong ng `ccam agents` ang bawat account at pinagsasama ang mga session nila sa iisang listahan, at binubuksan ng `ccam attach <id|name>` ang isang background session bilang account na nagsimula nito, alinman iyon.

## Paggamit

### Pagsisimula ng background session

```sh
ccam work --bg "fix the flaky test"
```

Sariling option ng Claude Code ang `--bg`. Ipinapasa ito ng ccam gaya ng anumang argument na kasunod ng pangalan ng account, kaya tumatakbo ang session sa background bilang `work`.

### Paglilista ng mga session ng bawat account

```sh
ccam agents
ccam agents --all
ccam agents --json
```

Sabay-sabay na tinatanong ng `ccam agents` ang bawat account at inililista ang mga session nila sa iisang table, mula sa pinakabago:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

Ipinapakita ng `State` ang state ng background session (`working`, `blocked`, `done`, `failed`, `stopped`) at kung ano ang ginagawa ng process nito (`busy`, `waiting`, `idle`); `open` naman ang ipinapakita ng bukas na interactive session.

Inililista rin ng `--all` ang mga background session na tapos na, pumalya o itinigil. Ipi-print ng `--json` ang mga session bilang JSON para sa mga script, at may `account` ang bawat isa na nagsasabi kung kaninong account ito.

### Pagbubukas ng session

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

Binubuksan ng `ccam attach <id|name>` ang isang background session bilang account na nagsimula nito. Sapat na ang prefix ng ID basta walang kapareho, gaya sa pangalawang linya, at itinatapat naman sa mga pangalan ng session ang salitang hindi prefix ng ID, malaki man o maliit ang titik, gaya sa pangatlo.

Napupunta nang walang pagbabago sa `claude attach` ang lahat ng kasunod ng ID, pati ang mga flag: ibinibigay ng `ccam attach 49ec --dry-run` ang `--dry-run` sa Claude Code. Para i-print na lang ang command, ilagay ang `--dry-run` bago ang ID (`ccam --dry-run attach 49ec` o `ccam attach --dry-run 49ec`).

## Paano ito gumagana

1. Para sa bawat account, pinapatakbo ng ccam ang `claude agents --json` (kasama ang `--all` kapag ibinigay) gamit ang `CLAUDE_CONFIG_DIR` ng account, nang sabay-sabay, na may 15 segundong timeout ang bawat isa. Binabasa nito ang sariling listahan ng session ng account, at hindi nito sinisimulan ang background service ng Claude Code.
2. Nilalagyan ng pangalan ng account ang bawat entry, at inaayos ang listahan ayon sa oras ng pagsisimula, mula sa pinakabago. Binabanggit sa standard error ang account na hindi sumasagot at hindi ito isinasama, saka lalabas ang ccam na may code 1, para hindi mapagkamalan ng script na walang lamang listahan ang isang pagpalya.
3. Hinahanap ng `ccam attach` ang `jobs/<id>` sa folder ng bawat account, kung saan iniimbak ng Claude Code ang isang background session, at pinapatakbo ang `claude attach <id>` bilang account na iyon, sa parehong paraan ng pagsisimula ng `ccam <name>` sa Claude Code. Itinatapat sa mga pangalan ng session ang salitang hindi prefix ng ID, malaki man o maliit ang titik; hindi kailanman itinuturing na pangalan ang salitang mukhang ID.

## Kaligtasan at mga espesyal na kaso

- Pag-aari ng iisang account ang mga background session ID: hindi mahahanap ng `claude attach` na pinatakbo bilang ibang account ang mga ito, at iyon ang inaayos ng `ccam attach`.
- Kapag may mga session sa dalawang account na pareho ang prefix ng ID o ang salita sa pangalan, inililista ng `ccam attach` ang mga ito at humihingi ng mas mahabang ID o pangalan.
- Ipinapasa ng ccam sa Claude Code ang mga shared na MCP server nito gamit ang `--mcp-config=<file>` bilang iisang argument, na tinatanggap ng `claude agents` at `claude attach`; patuloy na ginagamit ng mga background session ang file na iyon kapag nag-restart sila.
- Kinukuha ng background service ng isang API key account ang key nito mula sa shell na nagsimula rito. Kaya simulan sa ccam ang unang background session ng ganoong account (`ccam gw --bg …`), para hawak ng service ang key.

## Kaugnay

- [Pag-switch ng account](/features/launch)
- [Pagpili ng account para sa mga script](/features/pick)
- [Ang dashboard](/features/dashboard)
