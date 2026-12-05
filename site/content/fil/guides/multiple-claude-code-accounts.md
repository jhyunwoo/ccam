---
title: "Maraming Claude Code account sa iisang computer"
description: "Patakbuhin nang sabay ang maraming Claude Code account gamit ang CLAUDE_CONFIG_DIR, mano-mano sa shell alias o awtomatiko sa ccam, at lumipat-lipat sa mga ito."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Bigyan ng sariling configuration folder ang bawat account. Kinukuha ng Claude Code ang folder mula sa environment variable na `CLAUDE_CONFIG_DIR`, at may sariling login, settings at kasaysayan ang bawat folder. Kaya nananatiling naka-sign in ang bawat account, at puwede mong patakbuhin nang sabay ang mga ito. Puwede mo itong i-set up nang mano-mano gamit ang shell alias, o ipaubaya na lang sa ccam.

## Paano ito i-set up nang mano-mano?

Ito ang paraang [inilalarawan sa dokumentasyon ng Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Sa `~/.bashrc` o `~/.zshrc`, magdagdag ng isang linya para sa bawat karagdagang account:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Magbukas ng bagong terminal at patakbuhin ang `claude-work`. Dahil bago ang folder, hihilingin ng Claude Code na mag-log in ka. Mula noon, `claude` ang una mong account at `claude-work` ang pangalawa.

Sa Windows na walang WSL, ganito rin ang nagagawa ng PowerShell function sa profile mo (`notepad $PROFILE`):

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Ano ang kulang sa paraang alias?

Maayos ito para sa dalawang account. Pero tandaan ang mga ito:

- Walang laman ang bawat folder sa simula: walang settings, walang `CLAUDE.md`, walang MCP server, walang agent o skill. Ikaw ang kokopya o magli-link ng kailangan mo, at ikaw rin ang magsi-sync sa mga kopya.
- Sa mga interactive shell lang umiiral ang mga alias. Hindi ito nakikita ng mga script, Makefile at iba pang program.
- Nasa `.claude.json` ang mga MCP server, kasama ng login, kaya hindi basta mali-link ang mga ito sa pagitan ng mga folder.
- Naiiwan ang bawat usapan sa account na pinagsimulan nito, kaya hindi mo ito maitutuloy sa ibang account.
- Walang paraan para makita nang sabay-sabay ang usage ng lahat ng account.

## Puwede bang /login na lang ang gamitin sa pag-switch ng account?

Oo, kung paminsan-minsan ka lang mag-switch. Kapag nag-type ka ng `/login` sa loob ng Claude Code, [napapalitan ang account](https://code.claude.com/docs/en/quickstart) ng folder na ginagamit mo. Isang account lang ang naka-sign in sa bawat pagkakataon, kaya kailangan mong mag-log in ulit tuwing magsi-switch ka, at hindi mo mapapatakbo nang sabay ang dalawang account. Pareho itong naiiwasan ng magkakahiwalay na folder.

## Paano ito i-set up gamit ang ccam?

Ganito rin ang ideya ng ccam, pero awtomatiko, at dinadagdagan nito ang mga kulang:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Ngayon, sinisimulan ng `ccam personal` at `ccam work` ang dalawang account, at ganoon din ang `ccwork`, ang shortcut na ibinigay mo sa work account. Totoong program ang mga ito, hindi alias, kaya gumagana rin sa mga script. Patakbuhin ang `ccam` nang walang argument para pumili ng account sa isang listahan, at ang `ccam use work` para gawing default ang isang account.

Shared na mula sa simula ang settings, `CLAUDE.md`, mga MCP server at extension. Itinutuloy ng `ccam next --continue` ang usapan sa kabilang account. Kapag in-on mo ang pag-share ng kasaysayan ng usapan, iisang usapan ang ginagamit ng dalawang account, hindi kopya. Ipinapakita naman ng `ccam usage` nang sabay-sabay ang 5-oras at lingguhang usage ng bawat account.

Kung gumagamit ka na ng `~/.claude`, patakbuhin ang `ccam import` sa halip na idagdag ulit ang account na iyon, o ang `ccam migrate` para kopyahin ang settings, mga MCP server at extension nito sa shared na group na `default`.

## Paano ko malalaman kung aling account ang tumatakbo?

Sa loob ng Claude Code, ipinapakita ng `/status` ang account na naka-sign in. Sa ccam, patakbuhin nang isang beses ang `ccam statusline install`, at laging makikita sa status line ang pangalan ng account at ang usage nito, halimbawa `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Gumagana ba ito sa Windows at WSL?

Tumatakbo ang Claude Code [nang native sa Windows at sa loob ng WSL](https://code.claude.com/docs/en/setup). Gumagana ang `CLAUDE_CONFIG_DIR` sa pareho, kaya sapat na sa native na Windows ang alias o ang PowerShell function sa itaas. Native ding tumatakbo ang ccam sa Windows: i-install ito sa PowerShell gamit ang `irm https://ccam.dev/install.ps1 | iex`, o sa loob ng WSL gamit ang command para sa Linux. Nagiging `ccwork.exe` ang mga shortcut, at kailangan ang Developer Mode para ma-share ang mga file gaya ng `settings.json` ([I-install ang ccam](/docs/install)).

## Pag-troubleshoot

**Hinihiling ng Claude Code na mag-log in ako tuwing magsisimula.** Laging humihingi ng login ang unang pagsisimula sa bagong folder. Kung paulit-ulit pa rin itong humihingi, nag-expire o naalis ang login: patakbuhin ang `ccam login work` (o patakbuhin nang isang beses ang alias at mag-log in).

**Sa iisang account lang lumalabas ang isang MCP server.** Sa account na iyon lang ang mga server na idinagdag sa loob ng session gamit ang `claude mcp add`, at kung walang `-s user`, sa folder na iyon lang. Para mailipat ang isa sa lahat ng account, gamitin ang `ccam mcp import work <server>`.

**Magkaiba ang settings ng mga account.** Ipi-print ng `ccam share work` kung ano ang shine-share ng account at kung aling group ang pinagmumulan nito. Sa `ccam group join default work`, ishe-share ng account ang shine-share ng `default`, matapos ipakita kung ano ang magbabago. Inaayos naman ng `ccam doctor --fix` ang mga sirang link, at nagtatabi ito ng backup ng bawat file na binabago nito.

**Iisang usapan ang binubuksan ng dalawang account.** Iwasang gamitin nang sabay ang iisang usapan sa dalawang account. Binabalaan ka ng ccam kapag sinubukan mo.

## Alin ang dapat kong piliin?

Kung dalawang account lang at walang ishe-share, sapat na ang alias. Kapag gusto mo ng shared na settings at MCP server, mas maraming account, usage na makikita sa isang tingin, o pagtutuloy ng usapan sa ibang account, ang ccam na ang bahala sa lahat ng pag-aasikaso. Magkakatabing inililista ng [paghahambing sa mga alias](/compare/aliases) ang mga pagkakaiba, at tinatalakay naman ng [ccam at iba pang account switcher](/compare/account-switchers) ang mga tool na nagpapalit ng iisang login.

Kung puwede kang gumamit ng higit sa isang account, nakadepende iyan sa terms na sumasaklaw sa bawat isa. Basahin muna ang mga iyon bago ka magsimula.

**Mga seat ng Team at Enterprise.** Lumilipat din ang awtomatikong pagpili ng account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ang `n` sa dashboard at, kapag in-on mo na, ang [`auto_switch`](/features/auto-switch)) sa pagitan ng mga seat ng iisang Claude Team o Enterprise na organisasyon, at maaaring labag ito sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.
