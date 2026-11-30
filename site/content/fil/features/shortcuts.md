---
title: "Mga shortcut command"
description: "Bigyan ang isang account ng sariling command gaya ng ccwork gamit ang ccam shortcut, at gawin ulit ang mga link sa ~/.local/bin gamit ang ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Ang shortcut ay command na ikaw mismo ang pumili ng pangalan, at sinisimulan nito ang Claude Code bilang isang account: ginagawa ng `ccwork --resume` ang ginagawa ng `ccam work --resume`. Link ito sa ccam na nasa `~/.local/bin`, kaya gumagana ito sa bash, zsh, mga script at anumang nagpapatakbo ng program mula sa `PATH`. Opsyonal ang mga shortcut; gumawa ng shortcut para sa mga account na madalas mong sinisimulan.

## Paggamit

### Paggawa ng shortcut

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

Ginagawa ng `ccam shortcut work ccwork` ang command na `ccwork`, na nagsisimula ng Claude Code bilang `work`; ganoon din ang ginagawa ng `ccam shortcut 2 ccside` para sa account na may numerong 2. Kapag nagdaragdag ka ng account, ginagawa ng `--shortcut` ang shortcut nito sa parehong hakbang:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Hanggang isang shortcut lang ang puwede sa bawat account, at naka-store ito bilang `shortcut` sa `~/.config/ccam/config.toml`. Tinatanong ng wizard ng `ccam add` ang `Create a shortcut command for <name>? [y/N]` at saka ang `Shortcut name [cc<name>]:`. Sa labas ng wizard, gumagawa lang ng shortcut ang `ccam add` kapag may `--shortcut`. Ipinapakita ng `ccam list` ang shortcut ng bawat account, o `-` kung wala.

Mga patakaran sa pangalan, na sinusuri sa ganitong pagkakasunod-sunod:

- 1 hanggang 64 na character mula sa `a-z`, `0-9`, `.`, `-` at `_`, na nagsisimula sa titik o digit;
- hindi `ccam`, `claude` o isang ccam command gaya ng `run` o `usage`;
- hindi shortcut ng ibang account;
- hindi file na naroon na sa `~/.local/bin`, maliban kung link ito na ginawa ng ccam (gaya ng sariling shortcut ng account na ito);
- hindi pangalan ng ibang executable sa `PATH` mo.

Sinusuri rin ang `config.toml` ayon sa parehong mga patakaran kapag nilo-load ito. Kung mano-mano mong binago ang isang shortcut at lumabag ito sa pattern, naging `claude` o `ccam`, o ginagamit na ng dalawang account, papalya ang bawat command na may mensaheng nagsasabi kung aling account, hanggang ayusin mo ito.

Sa `--dry-run`, sinusuri ng `ccam shortcut` ang pangalan at ipi-print ang `Would set the shortcut of work to ccwork.`, nang walang sine-save o nili-link.

### Pagpapakita, pagpapalit ng pangalan at pag-alis ng shortcut

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

Kapag walang command, ipinapakita ng `ccam shortcut work` ang shortcut ng account. Kapag nagbigay ka ng bagong command, napapalitan ang pangalan ng shortcut: binubura ng ccam ang lumang link at ginagawa ang bago. Binubura ng `--remove` ang shortcut at ang link nito. Sa `--dry-run`, ipi-print ng pag-alis ang `Would remove ccwork, the shortcut of work.` at walang binabago.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Kapag sabay mong ibinigay ang command at ang `--remove`, humihinto ito na may `give a command or --remove, not both`. Kapag itinakda mo ang pangalang mayroon na ang account, ipi-print ang `work: ccwork (unchanged)` at gagawin ulit ang link nito kung nawawala.

### Paggamit ng shortcut

```sh
ccwork -p "summarise" --output-format json
```

Ipinapasa ng shortcut ang bawat argument sa Claude Code, gaya ng ginagawa ng `ccam <name>` sa mga argument na kasunod ng pangalan. Kasama rito ang `--dry-run` at `--help`: para ma-preview ang isang pagsisimula, gamitin ang `ccam --dry-run work`.

### Paggawa ulit ng mga link

```sh
ccam shims install
```

Ginagawa ng `ccam shims install` ang bawat nawawalang shortcut link, at itinuturo ang mga luma na sa ccam binary na ginamit mo sa pagpapatakbo nito, halimbawa pagkatapos mong ilipat ang ccam. Hindi napapahinto ang iba kapag may file na nakaharang sa isang shortcut. Wala itong tinatanggap na argument, at tinatanggihan nito ang `--dry-run` na may `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Paano ito gumagana

Bago i-save ng ccam ang pangalan ng shortcut, sinusuri muna nito ang pangalan laban sa bin folder at sa bawat ibang folder sa `PATH`:

<!-- motion:shortcuts-check -->

Isa-isang dinadaanan ng pangalan ang mga pagsusuri, mula itaas pababa. Katabi ng bawat pagsusuri ang isang pangalang tinatanggihan nito: hindi pumapasa sa pattern ang `Work`, ccam command ang `run`, pag-aari ng ibang account ang `ccside`, file na naroon na sa `~/.local/bin` ang `ccfile`, at matatabunan ng `git` ang `/usr/bin/git`. Ang pangalan lang na pumasa sa lahat ng pagsusuri ang sine-save at nili-link.

1. Itinutugma ng ccam ang pangalan sa `^[a-z0-9][a-z0-9._-]{0,63}$`, saka sa mga pangalan ng sariling command ng ccam at sa mga shortcut ng ibang account. Tinitingnan nito ang `~/.local/bin/<name>`, at sa bawat ibang folder sa `PATH`, tinatanggihan nito ang executable file na may ganoong pangalan na hindi link sa ccam.
2. Sine-save ng ccam ang `config.toml` gamit ang pansamantalang file, `fsync` at `rename`.
3. Binubura ng ccam ang link ng lumang shortcut, basta link ito papunta sa ccam.
4. Dinadaanan ng ccam ang bawat naka-configure na shortcut ayon sa pagkakasunod-sunod ng pangalan, at ginagawa ang bawat nawawalang link: symbolic link papunta sa totoong path ng ccam binary. Hindi napapahinto ang iba kapag may file na nakaharang sa isang shortcut; binabanggit ng error ang bawat isa.

Itinatala ng ccam sa `~/.local/state/ccam/shortcuts.json` ang bawat link na ginagawa nito, at kung aling binary ang pinapatakbo ng bawat link. Itinuturing na sariling link ng ccam ang isang link kapag tumuturo ito sa path ng ccam, o kapag iisang file ang kinahahantungan ng link at ng path ng ccam. Luma na ang naitalang link kapag inilipat o pinalitan na ang binary nito (inilipat ang ccam binary sa ibang folder, o nag-reinstall), at itinuturo ito ng ccam sa ccam binary na ito. Hindi ginagalaw ang naitalang link papunta sa ibang naka-install na kopya ng ccam. Dumadaan sa mga pagsusuring ito ang bawat pag-alis at bawat pagsusuri bago mag-overwrite, kaya hindi ginagalaw ng ccam ang mga file na hindi nito ginawa, gaya ng sarili mong kopya ng ccam o link na ikaw mismo ang gumawa.

Kapag nagpatakbo ka ng shortcut, ang pangalang tina-type mo lang ang kailangan ng ccam:

<!-- motion:shortcuts-link -->

Hinahanap ng shell ang `ccwork` sa `PATH`, sinusundan ng kernel ang link at sinisimulan ang ccam binary, at `ccwork` pa rin ang pangalang ginamit sa pagsisimula nito (`argv[0]`). Kapag sinimulan ito sa anumang pangalan maliban sa `ccam`, isang beses na nilo-load ng ccam ang `config.toml` at hinahanap ang account na may `shortcut` na ganoon ang pangalan. Pagkatapos, ginagawa nito ang parehong mga hakbang ng [`ccam <name>`](/features/launch) gamit ang config na naka-load na, at ipinapasa sa `claude` ang mga argument mo nang walang binabago.

Bakit symlink at hindi shell alias o wrapper script: gumagana ang symlink sa bawat shell at sa mga script, hindi na kailangang magsimula ng dagdag na shell, na aabot nang mga 1 hanggang 2 ms, at iisang file pa rin ang binabasa ng pagsisimula. Sinusukat ng `scripts/perf-check.sh` ang isang shortcut gamit ang `hyperfine`, ayon sa parehong 10 ms (p95) na limit ng `ccam <name>`.

### Sa Windows

Dito, `ccwork.exe` sa `%USERPROFILE%\.local\bin` ang shortcut, at inaalis ng ccam ang `.exe` (malaki man o maliit ang titik) bago maghanap, kaya `work` ang sinisimulan ng `ccwork`, `ccwork.exe` at `CCWORK.EXE`. Symbolic link muna ang ginagawa ng ccam, na pinapayagan ng Windows sa Developer Mode o para sa administrator. Kapag wala ang karapatang iyon, hard link ang ginagawa nito: pangalawang pangalan para sa parehong `ccam.exe` file, na hindi nangangailangan ng pribilehiyo. Itinuturing na sariling link ng ccam ang hard link kapag iisang file ito at ang `ccam.exe`.

Laging pinapatakbo ng hard link ang file na pinagmulan nito, kaya kapag naglagay ang `ccam update` ng bagong file kapalit ng `ccam.exe`, nire-renew nito ang bawat shortcut na hard link at ipi-print ang `✓ shortcut ccwork renewed`. Ganito rin ang nangyayari kapag pinatakbo ulit ang `install.ps1`, na dumadaan sa `ccam shims install` (`OK 2 shortcuts now run the new ccam`), at ganoon din ang ginagawa ng `ccam shims install` at `ccam doctor --fix` sa anumang shortcut na kopya ng mas lumang bersyon ng ccam. Sa ibang mga folder ng `PATH`, hinahanap ng pagsusuri ng pangalan ang `<name>` kasama ang bawat extension sa `PATHEXT` (`.exe`, `.cmd` at iba pa).

I-type ang shortcut sa isang shell (PowerShell, cmd.exe, Git Bash). Kapag binuksan ang symbolic link mula sa Explorer, sa Run dialog o sa `Start-Process`, nagsisimula ito bilang karaniwang `ccam`, kaya dashboard ang bumubukas at hindi ang account.

## Kaligtasan at mga espesyal na kaso

- **Link na walang account na may-ari.** Kapag may link sa ccam sa `~/.local/bin` na may pangalang hindi ginagamit ng anumang account, halimbawa pagkatapos mong mano-manong baguhin ang `shortcut` sa `config.toml`, hindi basta gagamitin ng ccam ang default na account. Humihinto ito na may `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Itakda ulit ang pangalan gamit ang `ccam shortcut`, o burahin ang link.
- **Mga file na naroon na.** Hindi kailanman pinapalitan ng ccam ang file na hindi nito ginawa. Iniuulat ng `ccam shims install` ang `<path> already exists and is not a ccam link, so it was left alone` at ginagawa pa rin ang ibang mga link. Sa ganitong kaso, ipi-print naman ng `ccam add` at `ccam import` ang `shortcut: ccwork (not created; see above)`.
- **Inilipat na ccam binary.** Kapag inilipat mo ang ccam binary, tumuturo sa path na wala na ang mga link na ginawa ng ccam. Itinuturo ng `ccam shims install` (o ng `ccam doctor --fix`) ang mga ito sa ccam binary na ginamit mo sa pagpapatakbo nito.
- **Rename at remove.** Hindi binabago ng `ccam rename` ang pangalan ng shortcut, at gumagana pa rin ang link, dahil tumuturo ito sa ccam at sa `config.toml` hinahanap ng ccam ang pangalan. Binubura ng `ccam remove` ang link ng account. Binubura ng `ccam shortcut <account> <new>` ang lumang link bago gawin ang bago.
- **PATH.** Kapag gumawa ang ccam ng link at wala sa `PATH` mo ang `~/.local/bin`, ipi-print nito ang `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` kasunod ang linyang `export PATH=...` na idadagdag. Sa Windows naman, linyang PowerShell ang ipi-print nito, na nagdadagdag ng folder sa user `PATH` mo.
- **Pagsusuri sa ibang pagkakataon.** Iniuulat ng `ccam doctor` ang `missing shortcuts in /home/me/.local/bin: ccwork` at ang mga shortcut na nagpapatakbo ng mas lumang bersyon ng ccam, at nagbababala ito kapag wala sa `PATH` ang folder. Ginagawa ng `ccam doctor --fix` ang mga nawawalang link at nire-renew ang mga luma na, at sinasabi lang nito ang `→ fixed` para sa mga ginawa nito. Gumagana ang shortcut na nagpapatakbo ng ibang ccam na naka-install pa, kaya impormasyon lang ang turing dito ng `ccam doctor`; itinuturo ito ng `ccam doctor --fix` sa ccam binary na ginamit mo sa pagpapatakbo nito, at ipinapakita ito ng `ccam add` at `ccam import` bilang ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Kaugnay

- [Pag-switch ng account](/features/launch)
- [Pagdaragdag ng mga account](/features/accounts)
- [Sanggunian ng mga command](/docs/commands#shortcuts)
- [I-install ang ccam](/docs/install)
