---
title: "Ipinapakilala ang ccam"
description: "Bakit ginawa ang ccam, ano ang naitutulong nito sa mga may maraming Claude Code account, at paano ito hindi nakakasagabal sa trabaho mo."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

Maliit na command-line tool ang ccam para sa mga gumagamit ng higit sa isang Claude Code account sa iisang computer: isang personal at isang work account, o ilang account para sa iisang mahabang proyekto.

## Ang problema

Sinusuportahan ng Claude Code ang maraming account gamit ang [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir): isang folder bawat account. Sa praktika, parang isla ang bawat folder. Kailangang i-set up ulit sa bawat folder ang settings, `CLAUDE.md`, mga MCP server, agent at skill, at mano-manong i-sync ang mga ito. Naiiwan ang mga usapan sa account na pinagsimulan nila. At kapag naabot ng isang account ang usage limit nito, malalaman mo lang iyon kapag sinubukan mo.

## Ang ginagawa ng ccam

- Ginagawa ng `ccam add` ang folder, pinapatakbo ang login, at kung gusto mo, binibigyan ang account ng shortcut na ikaw mismo ang nagpangalan, gaya ng `ccwork`.
- Sinisimulan ng `ccam work` at `ccwork` ang Claude Code bilang account na iyon, at ipinapasa nang walang pagbabago ang bawat argument.
- Shine-share gamit ang mga link ang mga MCP server, settings, `CLAUDE.md` at extension, bawat item at bawat account. Hindi kailanman shine-share ang mga login.
- Ipinapakita ng `ccam usage` ang 5-oras at lingguhang usage ng bawat account; itinutuloy naman ng `ccam next --continue` ang usapan sa susunod na account.

## Hindi nakakasagabal

Dapat walang mapansing bigat ang tool na pinapatakbo mo bago ang bawat session. Isang configuration file lang ang binabasa ng ccam, sinusuri nito ang bawat shared na link sa isa o dalawang system call, saka nito pinapalitan ang sarili ng `claude`. Mga 4 millisecond lang ang naidadagdag nito, at bilang default, hindi ito tumatakbo habang nagtatrabaho ka.

Maingat din ito sa mga file mo. Bago magsimula ang anumang pagbabago sa pag-share, nagpi-print muna ito ng plano, at itinatabi nito sa backup folder ang mga orihinal. Sinusuri ng `ccam doctor` ang mga link, permission at login, at inaayos ang kaya nitong ayusin nang ligtas.

## Subukan ito

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

Ginagabayan ka ng [unang setup](/docs/quick-start) sa pagdaragdag ng dalawang account, at ipinapaliwanag ng [paano gumamit ng maraming Claude Code account](/guides/multiple-claude-code-accounts) ang paraan, may ccam man o wala.

Open source at hindi opisyal ang ccam: wala itong kaugnayan sa Anthropic, at hindi ito inendorso ng Anthropic. Kung puwede kang gumamit ng higit sa isang account, nakadepende iyan sa terms na sumasaklaw sa bawat isa. Malugod naming tinatanggap sa [GitHub](https://github.com/jhyunwoo/ccam) ang feedback at mga pagsasalin.
