---
title: "Ipinaliwanag ang CLAUDE_CONFIG_DIR"
description: "Ang ginagawa ng CLAUDE_CONFIG_DIR sa Claude Code, ang laman ng folder, saan itinatago ng macOS ang login, at aling file ang puwedeng i-share ng mga account."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

Sinasabi ng `CLAUDE_CONFIG_DIR` sa Claude Code kung aling folder ang gagamitin sa halip na `~/.claude`. Naroon ang lahat ng pag-aari ng isang account: ang login, settings, mga MCP server, plugin at kasaysayan ng usapan. Kapag itinuro mo ito sa magkakaibang folder, magkakahiwalay na account ang makukuha mo.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## Opisyal bang suportado ang CLAUDE_CONFIG_DIR?

Oo. Kasama ito sa [mga environment variable](https://code.claude.com/docs/en/env-vars) ng Claude Code bilang paraan para palitan ang configuration folder: "useful for running multiple accounts side by side" (kapaki-pakinabang sa pagpapatakbo ng maraming account nang sabay). Ginagamit din ito ng [gabay sa authentication](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) nito para mag-log in sa maraming account. Puwede mo itong itakda sa shell mo o sa user settings, pero hindi sa settings ng isang project.

## Ano ang laman ng folder?

Sinuri gamit ang Claude Code 2.1.309:

| Path | Laman | Puwedeng i-share |
| --- | --- | --- |
| `.credentials.json` | Mga login token (Linux, Windows), mga MCP OAuth token | Hindi |
| `.claude.json` | Mga detalye ng account, mga user MCP server, state ng bawat project | Hindi (hiwalay ang mga MCP server) |
| `settings.json` | Mga permission, hook, model, status line, plugin | Oo |
| `CLAUDE.md` | Mga global na tagubilin | Oo |
| `agents/`, `commands/`, `skills/`, `plugins/` | Mga extension | Oo |
| `projects/` | Mga usapan bilang `.jsonl` file, memory ng bawat project | Oo |
| `history.jsonl` | Kasaysayan ng mga prompt | Oo |
| `sessions/`, `shell-snapshots/`, `cache/` at iba pa | Runtime state | Hindi |

## Ano ang madalas na nakakalito?

**Kapag walang `CLAUDE_CONFIG_DIR`, wala sa loob ng `~/.claude` ang `.claude.json`.** Sa ganoong kaso, itinatago ito ng Claude Code sa `~/.claude.json`, katabi ng folder. Kapag sinimulan mong gamitin ang `CLAUDE_CONFIG_DIR=~/.claude`, ang `~/.claude/.claude.json` na ang hahanapin ng Claude Code, at hindi nito makikita ang account mo. Nili-link ng `ccam import` ang dalawa para maayos ito. Kung may sarili nang `.claude.json` ang `~/.claude` mula sa naunang pagpapatakbo gamit ang `CLAUDE_CONFIG_DIR=~/.claude`, hindi ginagalaw ng ccam ang dalawang file at sinasabi nito iyon, dahil ikaw lang ang nakakaalam kung alin ang tama.

**Sa macOS, nasa Keychain ang login, wala sa folder.** Iniimbak ito ng Claude Code sa pangalang `Claude Code-credentials`. Kapag nakatakda ang `CLAUDE_CONFIG_DIR`, may dagdag pa sa dulo ng pangalan: `-` at ang unang 8 hex digit ng SHA-256 ng path ng folder. `$USER` ang account name ng Keychain item. Kaya magkakahiwalay na Keychain entry ang nakukuha ng magkakahiwalay na folder, at nawawalan ng login ang folder na inilipat o pinalitan ng pangalan. Ito ang dahilan kung bakit hindi binabago ng `ccam rename` ang pangalan ng folder sa macOS. Kapag tinanggihan ng Keychain ang pagsulat, ang `.credentials.json` sa folder na lang ang ginagamit ng Claude Code, gaya ng inilalarawan sa [dokumentasyon nito](https://code.claude.com/docs/en/authentication#credential-management).

**Hindi lahat ng sign-in ay nasa folder.** Sa labas nito iniimbak ang Claude Console sign-in na walang API key, kaya hindi kayang paghiwalayin ng magkakahiwalay na folder ang dalawang ganitong sign-in. Nakaimbak naman sa bawat folder ang mga claude.ai login at API key.

## Nasaan ang folder sa Windows?

Bilang default, `%USERPROFILE%\.claude` ito. Nasa `.credentials.json` sa loob nito ang login, o nasa Windows Credential Manager kung nakatakdang gamitin iyon ng Claude Code, sa pangalang hinango sa path ng folder, gaya sa macOS. Para sa bawat karagdagang account, itakda ang `CLAUDE_CONFIG_DIR` sa ibang folder, gaya ng sa Linux at macOS.

## Puwede bang mag-share ng mga file ang mga folder?

Gumagana ang mga symbolic link: nagbabasa at nagsusulat ang Claude Code sa naka-link na `settings.json` o folder na `projects/`, at pinapanatili nito ang link. Ang mga MCP server ang eksepsiyon, dahil kasama ng login ang mga ito sa `.claude.json`; ipasa na lang ang mga ito gamit ang `--mcp-config`.

Nakabatay ang ccam sa mismong mga patakarang ito. Nasa [pag-share](/features/share) kung paano nito nili-link ang mga folder, at nasa [gabay sa maraming account](/guides/multiple-claude-code-accounts) ang mas malawak na larawan.
