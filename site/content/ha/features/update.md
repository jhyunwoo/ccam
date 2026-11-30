---
title: "Sabunta ccam"
description: "ccam update yana maye gurbin ccam da sabon saki daga GitHub bayan duba SHA-256; --check yana ba da rahoto kawai, --version kuma yana girka tag da ka ambata."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` yana sauke sakin ccam daga GitHub, ya duba shi da `checksums.txt` na sakin, sannan ya maye gurbin binary da ke gudana ta hanyar sauya suna (rename) sau ɗaya. Ka yi amfani da shi idan ka girka ccam da rubutun girkawa (install script) ko daga archive. [Dashboard](/features/dashboard) ma yana tambayar GitHub sakin baya-bayan nan duk lokacin da ka buɗe shi, kuma yana ba ka damar girka shi da `U`, wanda ke bin matakai iri ɗaya bayan ya tambaye ka. Sauran umarnai ba sa taɓa tuntuɓar GitHub, don haka suna aiki iri ɗaya ko babu intanet.

## Amfani

### Girka sakin baya-bayan nan

```sh
ccam update
```

`ccam update` yana tambayar GitHub sakin baya-bayan nan, ya sauke shi, ya duba shi, sannan ya maye gurbin ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Idan babu sabon saki, ccam yana buga `ccam 0.4.0 is up to date.` kuma ba ya canza komai.

### Duba ko akwai sabon saki

```sh
ccam update --check
```

`--check` yana faɗin ko akwai sabon saki ne kawai, ba ya sauke komai:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Girka takamaiman saki

```sh
ccam update --version v0.3.0
```

`--version` yana girka sakin da ka ambata, ko ya fi naka sabo ko ya fi shi tsufa, don haka da shi ne kuma kake komawa baya (roll back). Dole tag ɗin ya yi kama da `vMAJOR.MINOR.PATCH`, kuma za ka iya ƙara pre-release ko build a ƙarshensa idan kana so; za ka iya barin `v` na farko. Duk wani tsari dabam yana gazawa, misali `--version takes a release tag such as v0.3.0, not "1.2"`. Idan ya ambaci sigar da kake da ita tuni, ccam yana buga `ccam 0.4.0 is already installed.` Ba za ka iya amfani da `--check` da `--version` tare ba.

### Duba sabuntawa tukuna

```sh
ccam --dry-run update
```

Da `--dry-run`, ccam yana neman tag na baya-bayan nan (sai dai idan `--version` ya ambaci ɗaya), ya gudanar da dubawa iri ɗaya a kan binary, sannan ya buga abin da zai sauke, da yadda zai tabbatar da shi, da abin da zai maye gurbinsa, ba tare da ya sauke komai ba:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Yadda yake aiki

ccam yana duba abin da ya sauke kafin ya taɓa binary da aka girka, kuma yana maye gurbin binary ɗin ta sauya suna sau ɗaya. Babu ko ɗaya daga cikin wannan code da ke gudana idan ka fara Claude Code.

1. ccam yana nemo binary da ke gudana, sannan ya warware symbolic links zuwa ainihin hanyarsa. Wannan ainihin hanyar ce ccam ke maye gurbinta.
2. Idan babu `--version`, ccam yana neman `<releases>/latest` ba tare da bin turawar (redirect) ba, sannan ya karanta tag ɗin daga header ɗin `Location` (`…/tag/v0.5.0`). Wannan yana amfani da shafin saki maimakon GitHub API, don haka iyakar API ta buƙatu 60 a kowace awa ba ta shafe shi ba. Idan neman ya wuce daƙiƙa 10, ccam yana daina jira.
3. ccam yana duba tag ɗin da tsari mai tsauri. Tag yana shiga URLs na saukewa da umarnin shell da ccam ke bugawa, don haka babu abin da ke da `/`, `%`, sarari ko haruffan shell da zai wuce. Sannan ccam yana kwatanta shi da sigar da ke gudana; pre-release yana zuwa kafin sakinsa.
4. ccam yana yanke shawara ko zai iya maye gurbin binary ɗin kwata-kwata (duba a ƙasa).
5. ccam yana sauke `ccam_<os>_<arch>.tar.gz` (a Windows `ccam_windows_<arch>.zip`) da `checksums.txt` a lokaci ɗaya, da minti 2 ga duka biyun. Iyakar kowace saukewa 256 MB ce.
6. Dole SHA-256 na archive ɗin ya yi daidai da layinsa a `checksums.txt` kafin wani abu ya faru. Idan layin babu shi, ko checksum ɗin ya bambanta, sabuntawar tana tsayawa da `nothing was changed`.
7. ccam yana karanta archive ɗin, ya ɗauki fayil na yau da kullum na farko mai suna `ccam` (`ccam.exe` daga zip na Windows). Yana watsi da foldoji, mahaɗai da sauran abubuwan da ke ciki, kuma binary ɗin ma ba zai wuce 256 MB ba.
8. ccam yana rubuta sabon binary a fayil na wucin gadi, `.ccam.tmp*`, kusa da binary ɗin, da bits na izinin tsohon fayil, ya tabbatar ya kai faifai gaba ɗaya, sannan ya sauya masa suna a kan tsohon.

Environment variable ɗin `CCAM_RELEASES_URL` yana maye gurbin `https://github.com/jhyunwoo/ccam/releases`, don madubi (mirror) ko don gwaje-gwaje. Dole ya kasance da tsari iri ɗaya: `<url>/latest` yana turawa zuwa `<url>/tag/<tag>`, kuma fayilolin saki (assets) suna a `<url>/download/<tag>/<asset>`.

Dukan hanyar aikin, daga neman tag har zuwa sauya suna:

<!-- motion:update-pipeline -->

ccam yana sauke archive da `checksums.txt` a lokaci guda, kuma ba ya rubuta komai har sai checksum ya yi daidai. Sauya sunan yana faruwa a mataki ɗaya (atomic), don haka idan aikin ya katse ba zato ko faifai ya cika, ko dai tsohon binary ne zai rage ko sabon, ba za a taɓa samun rabin ɗaya ba. Gajerun umarni kamar `~/.local/bin/ccwork` symlinks ne zuwa binary na ccam, don haka suna gudanar da sabuwar sigar ba tare da wani canji ba.

A Windows, ba za a iya maye gurbin fayil na shirin da ke gudana ko a goge shi ba; sai dai a sauya masa suna. ccam yana rubuta sabon binary a `ccam.exe.new`, ya sauya sunan `ccam.exe` da ke gudana zuwa `ccam.exe.old`, sannan ya sauya sunan sabon fayil zuwa `ccam.exe`. Idan mataki na ƙarshe ya gaza, ccam yana mayar da tsohon binary zuwa sunansa. Sabuntawa ta gaba tana goge fayilolin `ccam.exe.old` da za ta iya gogewa; idan har yanzu wani zama yana gudana daga `ccam.exe.old` na baya, binary da ke gudana yana zama `ccam.exe.old-<time>` maimakon haka. Gajerun umarnin da ke hard links maimakon symbolic links ([Gajerun umarni](/features/shortcuts)), ccam yana sabunta su nan da nan bayan haka, don su ma su gudanar da sabuwar sigar; wannan ya haɗa da hard links na kowace tsohuwar sigar ccam da ccam ya ƙirƙira, ba na binary da aka maye gurbinsa yanzu kaɗai ba.

### Girkin da kunshi ke sarrafawa

Kwafin ccam da aka girka daga `.deb` na apt ne, kuma maye gurbinsa ba tare da sanin apt ba zai sa bayanan kunshin su daina dacewa da fayil ɗin. Kafin saukewa, ccam yana duba wanda ke da binary ɗin:

<!-- motion:update-managed -->

1. ccam yana ɗaukar binary da ke `/usr/bin`, `/bin`, `/usr/sbin` ko `/sbin` a matsayin wanda kunshi ke sarrafawa.
2. A wani wuri dabam, idan an girka `dpkg` kuma `dpkg -S <path>` ya yi nasara, ccam yana ɗaukar binary ɗin a matsayin wanda kunshi ke sarrafawa shi ma.
3. In ba haka ba, ccam yana ƙirƙirar fayil na wucin gadi `.ccam-update-*` kusa da binary ɗin, sannan ya goge shi, don tabbatar da cewa zai iya rubutu a wurin.

Ga binary da kunshi ke sarrafawa, ccam yana tsayawa ya buga matakan apt:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

A tsarin da ba Linux ba, layin rubutun girkawa kaɗai ccam ke bugawa: `irm https://ccam.dev/install.ps1 | iex` a Windows. Idan ccam ba zai iya rubutu a foldar ba, yana ba da shawarar sake gudanar da rubutun girkawa, wanda ke girka ccam a `~/.local/bin`.

## Tsaro da yanayi na musamman

- Ginin haɓakawa (development build) yana cewa sigarsa `dev` ce, kuma ba shi da sakin da za a kwatanta da shi, don haka `ccam update` da `ccam update --check` suna ƙin sa. `ccam update --version vX.Y.Z` yana girka saki a kansa. Don ginin da aka yi da `go install`, ka duba [Girka ccam](/docs/install#other-ways-to-install).
- Saukewar da ta gaza, rashin fayil ɗin saki na dandalinka, ko checksum da bai yi daidai ba, duk suna barin binary da aka girka yadda yake.
- Sakin da babu shi yana gazawa da `there is no release <tag>`. Idan GitHub ya ƙi da HTTP 403 ko 429, ccam yana cewa wataƙila iyakar buƙatu ce, ya roƙe ka ka sake gwadawa daga baya.
- `--check` karantawa kawai yake yi. Ba ya duba ko binary ɗin na kunshi ne, haka kuma ba ya duba ko za a iya rubutu a kansa.
- `--version` tare da tsohon tag ita ce hanyar komawa sigar baya.

## Masu alaƙa

- [Girka ccam](/docs/install)
- [Bayanin umarnai](/docs/commands)
- [Tambayoyin da ake yawan yi](/docs/faq)
