---
title: "Pag-update ng ccam"
description: "Nag-a-update ang ccam update sa pinakabagong GitHub release matapos ang SHA-256 check; nag-uulat lang ang --check, at ini-install ng --version ang tiyak na tag."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

Nagda-download ang `ccam update` ng ccam release mula sa GitHub, sinusuri ito laban sa `checksums.txt` ng release, at pinapalitan ang tumatakbong binary sa iisang rename. Gamitin ito kapag in-install mo ang ccam gamit ang install script o mula sa isang archive. Tinitingnan din ng [dashboard](/features/dashboard) sa GitHub ang pinakabagong release tuwing bubuksan ito, at iniaalok ito gamit ang `U`, na nagpapatakbo ng parehong mga hakbang pagkatapos magtanong. Hindi kailanman kumokontak sa GitHub ang ibang mga command, kaya pareho pa rin ang gawi nila kahit offline.

## Paggamit

### Pag-install ng pinakabagong release

```sh
ccam update
```

Tinitingnan ng `ccam update` sa GitHub ang pinakabagong release, dina-download ito, sinusuri, at pinapalitan ang ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Kapag walang mas bagong release, ipi-print ng ccam ang `ccam 0.4.0 is up to date.` at wala itong binabago.

### Pagtingin kung may mas bagong release

```sh
ccam update --check
```

Sinasabi lang ng `--check` kung may mas bagong release, at wala itong dina-download:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Pag-install ng tiyak na release

```sh
ccam update --version v0.3.0
```

Ini-install ng `--version` ang release na binanggit mo, mas bago man o mas luma kaysa sa mayroon ka, kaya ito rin ang paraan para mag-roll back. Dapat kamukha ng `vMAJOR.MINOR.PATCH` ang tag, na puwedeng may pre-release o build suffix; puwedeng tanggalin ang `v` sa unahan. Pumapalya ang anumang iba, halimbawa `--version takes a release tag such as v0.3.0, not "1.2"`. Kapag ang bersyong mayroon ka na ang binanggit nito, ipi-print ng ccam ang `ccam 0.4.0 is already installed.` Hindi puwedeng pagsabayin ang `--check` at `--version`.

### Pag-preview ng update

```sh
ccam --dry-run update
```

Sa `--dry-run`, hinahanap ng ccam ang pinakabagong tag (maliban kung may binanggit ang `--version`) at pinapatakbo ang parehong mga pagsusuri sa binary, saka ipi-print kung ano ang ida-download, ive-verify at papalitan nito, nang walang dina-download:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Paano ito gumagana

Sinusuri ng ccam ang download bago nito galawin ang naka-install na binary, at pinapalitan ang binary sa iisang rename. Wala sa code na ito ang tumatakbo kapag sinisimulan mo ang Claude Code.

1. Hinahanap ng ccam ang tumatakbong binary at nireresolba ang mga symbolic link hanggang sa totoong path nito. Ang totoong path na iyon ang pinapalitan.
2. Kapag walang `--version`, hinihingi ng ccam ang `<releases>/latest` nang hindi sinusundan ang redirect, at binabasa ang tag mula sa header na `Location` (`…/tag/v0.5.0`). Releases page ang ginagamit nito at hindi ang GitHub API, kaya hindi nalalapat ang limit ng API na 60 request kada oras. Nagta-time out ang paghahanap pagkalipas ng 10 segundo.
3. Sinusuri ng ccam ang tag laban sa mahigpit na pattern. Napupunta ang tag sa mga download URL at sa isang ipi-print na shell command, kaya walang nakakalusot na may `/`, `%`, espasyo o shell character. Pagkatapos, ikinukumpara ito ng ccam sa tumatakbong bersyon; sa pagkakasunod-sunod, nauuna ang pre-release sa release nito.
4. Pinagpapasyahan ng ccam kung puwede ba talaga nitong palitan ang binary (tingnan sa ibaba).
5. Sabay na dina-download ng ccam ang `ccam_<os>_<arch>.tar.gz` (sa Windows, `ccam_windows_<arch>.zip`) at ang `checksums.txt`, na may 2 minuto para sa dalawa. Hanggang 256 MB lang ang bawat download.
6. Dapat tumugma ang SHA-256 ng archive sa linya nito sa `checksums.txt` bago may iba pang mangyari. Kapag wala ang linya o iba ang checksum, humihinto ang update na may `nothing was changed`.
7. Binabasa ng ccam ang archive at kinukuha ang unang regular file na may pangalang `ccam` (`ccam.exe` mula sa Windows zip). Hindi pinapansin ang mga directory, link at iba pang entry, at hanggang 256 MB lang din ang binary.
8. Isinusulat ng ccam ang bagong binary sa pansamantalang file na `.ccam.tmp*` katabi ng binary, na may permission bits ng lumang file, saka ito fina-flush sa disk at nire-rename para pumalit sa luma.

Pinapalitan ng environment variable na `CCAM_RELEASES_URL` ang `https://github.com/jhyunwoo/ccam/releases`, para sa isang mirror o para sa mga test. Dapat pareho ang ayos nito: nagre-redirect ang `<url>/latest` sa `<url>/tag/<tag>`, at nasa `<url>/download/<tag>/<asset>` ang mga asset.

Ang buong pipeline, mula sa paghahanap ng tag hanggang sa rename:

<!-- motion:update-pipeline -->

Sabay na dina-download ang archive at ang `checksums.txt`, at walang isinusulat hangga't hindi tumutugma ang checksum. Atomic ang rename, kaya kapag nag-crash o napuno ang disk, ang lumang binary o ang bago ang maiiwan, hindi kailanman ang kalahati nito. Mga symlink papunta sa ccam binary ang mga shortcut command gaya ng `~/.local/bin/ccwork`, kaya ang bagong bersyon na ang pinapatakbo nila nang walang kailangang baguhin.

Sa Windows, hindi puwedeng palitan o burahin ang file ng tumatakbong program; puwede lang itong i-rename. Isinusulat ng ccam ang bagong binary sa `ccam.exe.new`, nire-rename ang tumatakbong `ccam.exe` bilang `ccam.exe.old`, at nire-rename ang bagong file bilang `ccam.exe`. Kapag pumalya ang huling hakbang, ibinabalik sa dating pangalan ang lumang binary. Binubura ng susunod na update ang mga `ccam.exe.old` file na kaya nitong burahin; habang may session pang tumatakbo mula sa naunang `ccam.exe.old`, nire-rename na lang bilang `ccam.exe.old-<time>` ang tumatakbong binary. Nire-renew agad pagkatapos ang mga shortcut na hard link sa halip na symbolic link ([Mga shortcut command](/features/shortcuts)), kaya ang bagong bersyon din ang pinapatakbo nila; saklaw nito ang mga hard link ng anumang mas lumang bersyon ng ccam na ginawa ng ccam, hindi lang ng binary na kapapalit pa lang.

### Mga install na pinamamahalaan ng package

Pag-aari ng apt ang kopya ng ccam na in-install mula sa `.deb`, at kapag pinalitan ito nang hindi alam ng apt, hindi na tutugma ang package database sa file. Bago mag-download, tinitingnan ng ccam kung sino ang may-ari ng binary:

<!-- motion:update-managed -->

1. Itinuturing na pinamamahalaan ng package ang binary na nasa `/usr/bin`, `/bin`, `/usr/sbin` o `/sbin`.
2. Kapag nasa ibang lugar ito, itinuturing din itong pinamamahalaan ng package kung naka-install ang `dpkg` at nagtagumpay ang `dpkg -S <path>`.
3. Kung hindi, gumagawa at nagbubura ang ccam ng pansamantalang `.ccam-update-*` file katabi ng binary, para matiyak na kaya nitong magsulat doon.

Kapag pinamamahalaan ng package ang binary, humihinto ang ccam at ipi-print ang mga hakbang para sa apt:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Sa mga system na hindi Linux, ang linya lang ng install script ang ipi-print: `irm https://ccam.dev/install.ps1 | iex` sa Windows. Kapag hindi masulatan ang folder, iminumungkahi ng ccam na patakbuhin ulit ang install script, na nag-i-install ng ccam sa `~/.local/bin`.

## Kaligtasan at mga espesyal na kaso

- `dev` ang iniuulat na bersyon ng development build, at wala itong release na maikukumpara, kaya tinatanggihan ito ng `ccam update` at `ccam update --check`. Ini-install ng `ccam update --version vX.Y.Z` ang isang release sa ibabaw nito. Para sa mga build na ginawa gamit ang `go install`, tingnan ang [I-install ang ccam](/docs/install#other-ways-to-install).
- Kapag pumalya ang download, walang asset para sa platform mo, o hindi tumugma ang checksum, hindi nagagalaw ang naka-install na binary.
- Pumapalya na may `there is no release <tag>` ang release na hindi umiiral. Kapag tumanggi ang GitHub na may HTTP 403 o 429, sinasabi ng ccam na malamang rate limit ito at pinasusubukan kang muli mamaya.
- Nagbabasa lang ang `--check`. Hindi nito tinitingnan kung pinamamahalaan ng package ang binary o kung nasusulatan ito.
- Para mag-roll back, gamitin ang `--version` na may mas lumang tag.

## Kaugnay

- [I-install ang ccam](/docs/install)
- [Sanggunian ng mga command](/docs/commands)
- [Mga madalas itanong](/docs/faq)
