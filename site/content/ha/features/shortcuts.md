---
title: "Gajerun umarni"
description: "Ka ba asusu umarninsa na kansa, kamar ccwork, da ccam shortcut, sannan ka sake ƙirƙirar mahaɗan da ke ~/.local/bin da ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Gajeren umarni wani umarni ne da kai da kanka ka sa masa suna, wanda ke fara Claude Code da asusu ɗaya: `ccwork --resume` yana yin abin da `ccam work --resume` ke yi. Mahaɗi ne zuwa ccam a cikin `~/.local/bin`, don haka yana aiki a bash, zsh, rubutun umarni da duk wani abu da ke gudanar da shirye-shirye daga `PATH`. Gajerun umarni ba dole ba ne; ka ƙirƙiri ɗaya ga asusan da kake yawan farawa.

## Amfani

### Ƙirƙirar gajeren umarni

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` yana ƙirƙirar umarnin `ccwork`, wanda ke fara Claude Code da asusun `work`; `ccam shortcut 2 ccside` yana yin haka ga asusun da ke da lamba 2. Idan kana ƙara asusu, `--shortcut` yana ƙirƙirar gajeren umarninsa a lokaci guda:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Asusu na iya samun gajeren umarni ɗaya kacal, wanda ccam ke ajiyewa da sunan `shortcut` a `~/.config/ccam/config.toml`. Mataimakin saitawa na `ccam add` yana tambaya `Create a shortcut command for <name>? [y/N]`, sannan `Shortcut name [cc<name>]:`. A wajen mataimakin, `ccam add` yana ƙirƙirar gajeren umarni ne kawai da `--shortcut`. `ccam list` yana nuna gajeren umarnin kowane asusu, ko `-`.

Ƙa'idodin suna, waɗanda ccam ke dubawa bisa wannan tsari:

- harafi 1 zuwa 64 daga `a-z`, `0-9`, `.`, `-` da `_`, kuma sunan yana farawa da harafi ko lamba;
- kada ya zama `ccam`, `claude` ko umarnin ccam kamar `run` ko `usage`;
- kada ya zama gajeren umarnin wani asusu;
- kada ya zama fayil da ke akwai a `~/.local/bin`, sai dai idan mahaɗi ne da ccam ya ƙirƙira (kamar gajeren umarnin wannan asusun kansa);
- kada ya zama sunan wani shiri da ke cikin `PATH` naka.

ccam yana duba `config.toml` da waɗannan ƙa'idodi a duk lokacin da ya loda shi. Idan ka gyara gajeren umarni da hannu har ya saɓa wa tsarin, ko ya zama `claude` ko `ccam`, ko asusu biyu suna amfani da shi, kowane umarni zai gaza da saƙon da ke ambaton asusun har sai ka gyara shi.

Da `--dry-run`, `ccam shortcut` yana duba sunan, ya buga `Would set the shortcut of work to ccwork.` ba tare da ya ajiye komai ko ya ƙirƙiri mahaɗi ba.

### Nunawa, sauya suna da cire gajeren umarni

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

`ccam shortcut work` ba tare da umarni ba yana nuna gajeren umarnin asusun. Idan ka ba da sabon umarni, yana sauya sunan gajeren umarnin: ccam yana goge tsohon mahaɗin, ya ƙirƙiri sabo. `--remove` yana goge gajeren umarnin da mahaɗinsa. Da `--dry-run`, cirewar tana buga `Would remove ccwork, the shortcut of work.` ba tare da ta canza komai ba.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Idan ka ba da umarni tare da `--remove`, ccam yana tsayawa da `give a command or --remove, not both`. Idan ka saita sunan da asusun ke da shi tuni, ccam yana buga `work: ccwork (unchanged)`, ya kuma sake ƙirƙirar mahaɗinsa idan ya ɓace.

### Amfani da gajeren umarni

```sh
ccwork -p "summarise" --output-format json
```

Gajeren umarni yana miƙa kowane argument ga Claude Code, kamar yadda `ccam <name>` ke yi da abin da ke bayan sunan. Wannan ya haɗa da `--dry-run` da `--help`: idan kana so ka ga farawa kafin ta faru, ka yi amfani da `ccam --dry-run work`.

### Sake ƙirƙirar mahaɗai

```sh
ccam shims install
```

`ccam shims install` yana ƙirƙirar duk mahaɗin gajeren umarni da ya ɓace, ya kuma mayar da waɗanda suka tsufa kan binary na ccam da ke gudanar da umarnin, misali bayan ka matsar da ccam. Fayil da ya tare hanyar gajeren umarni ɗaya ba ya hana sauran. Ba ya karɓar arguments, kuma yana ƙin `--dry-run` da `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Yadda yake aiki

Kafin ccam ya ajiye sunan gajeren umarni, yana duba shi a foldar bin da kowace folda dabam a `PATH`:

<!-- motion:shortcuts-check -->

Sunan yana sauka ta dubawar ɗaya bayan ɗaya. Kusa da kowace dubawa akwai sunan da take ƙi: `Work` bai dace da tsarin ba, `run` umarnin ccam ne, `ccside` na wani asusu ne, `ccfile` fayil ne da ke akwai a `~/.local/bin`, kuma `git` zai ɓoye `/usr/bin/git`. Sunan da ya wuce kowace dubawa ne kaɗai ccam ke ajiyewa ya kuma ƙirƙiri mahaɗinsa.

1. ccam yana kwatanta sunan da `^[a-z0-9][a-z0-9._-]{0,63}$`, sannan da sunayen umarnan ccam kansa da gajerun umarnin sauran asusai. Yana duba `~/.local/bin/<name>`, kuma a kowace folda dabam a `PATH` yana ƙin fayil mai wannan suna da ake iya gudanarwa, wanda ba mahaɗi zuwa ccam ba ne.
2. ccam yana ajiye `config.toml` ta fayil na wucin gadi, `fsync` da `rename`.
3. ccam yana goge mahaɗin tsohon gajeren umarnin, amma sai idan mahaɗi ne zuwa ccam.
4. ccam yana bin kowane gajeren umarni da aka saita bisa tsarin sunayensu, ya ƙirƙiri kowane mahaɗi da ya ɓace: symbolic link zuwa ainihin hanyar binary na ccam. Fayil da ya tare hanyar gajeren umarni ɗaya ba ya hana sauran; kuskuren yana ambaton kowanne.

ccam yana rubuta kowane mahaɗi da ya ƙirƙira, da binary da kowane mahaɗi ke gudanarwa, a `~/.local/state/ccam/shortcuts.json`. ccam yana ɗaukar mahaɗi a matsayin nasa idan yana nuna hanyar ccam, ko idan mahaɗin da hanyar ccam duk suna kaiwa ga fayil ɗaya. Idan an matsar da binary na mahaɗin da aka rubuta, ko an maye gurbinsa tun daga lokacin (an matsar da binary na ccam zuwa wata folda, ko an sake girkawa), mahaɗin ya tsufa, kuma ccam yana mayar da shi kan wannan binary na ccam. Mahaɗin da aka rubuta zuwa wani kwafin ccam da ke a girke kuwa, ccam yana barinsa yadda yake. Kowace cirewa da kowace dubawa kafin maye gurbi suna bin waɗannan gwaje-gwaje, don haka ccam ba ya taɓa fayilolin da bai ƙirƙira ba, kamar kwafinka na ccam ko mahaɗin da ka yi da kanka.

Idan ka gudanar da gajeren umarni, sunan da ka rubuta shi kaɗai ne ccam ke buƙata:

<!-- motion:shortcuts-link -->

Shell yana samun `ccwork` a `PATH`, kernel yana bin mahaɗin ya fara binary na ccam, kuma sunan da aka fara shi da shi (`argv[0]`) har yanzu `ccwork` ne. Idan aka fara ccam da kowane suna ban da `ccam`, yana loda `config.toml` sau ɗaya, sannan ya nemo asusun da `shortcut` ɗinsa ya zama wannan sunan. Daga nan yana bin matakai iri ɗaya da [`ccam <name>`](/features/launch) da saitin da ya riga ya loda, kuma yana miƙa arguments naka ga `claude` ba tare da ya taɓa su ba.

Me ya sa symlink, ba alias na shell ko rubutun naɗi (wrapper script) ba? Symlink yana aiki a kowane shell da a rubutun umarni, ba ya buƙatar fara ƙarin shell, wanda zai ci kusan ms 1 zuwa 2, kuma farawa ba ta karanta fiye da fayil ɗaya. `scripts/perf-check.sh` yana auna gajeren umarni da `hyperfine` a kan iyakar ms 10 (p95) da ake amfani da ita ga `ccam <name>`.

### A Windows

Gajeren umarni shi ne `ccwork.exe` a `%USERPROFILE%\.local\bin`, kuma ccam yana cire `.exe` (ba tare da la'akari da manya ko ƙananan haruffa ba) kafin ya nema, don haka `ccwork`, `ccwork.exe` da `CCWORK.EXE` duk suna fara `work`. ccam yana fara ƙoƙarin ƙirƙirar symbolic link, wanda Windows ke bari a Developer Mode ko ga administrator. Ba tare da wannan izinin ba, yana ƙirƙirar hard link: suna na biyu ga fayil ɗin `ccam.exe` ɗaya, wanda ba ya buƙatar wani izini na musamman. ccam yana ɗaukar hard link a matsayin nasa idan fayil ɗaya ne da `ccam.exe`.

Hard link koyaushe yana gudanar da fayil ɗin da aka ƙirƙira shi daga gare shi, don haka idan `ccam update` ya saka sabon fayil a wurin `ccam.exe`, yana sabunta kowane gajeren umarni da ke hard link, ya buga `✓ shortcut ccwork renewed`. Sake gudanar da `install.ps1` yana yin haka ta `ccam shims install` (`OK 2 shortcuts now run the new ccam`), haka ma `ccam shims install` da `ccam doctor --fix` ga duk gajeren umarnin da ke kwafin tsohuwar sigar ccam. Binciken sunan yana neman `<name>` da kowane extension da ke cikin `PATHEXT` (`.exe`, `.cmd` da sauransu) a sauran foldojin `PATH`.

Ka rubuta gajeren umarni a shell (PowerShell, cmd.exe, Git Bash). Symbolic link da aka buɗe daga Explorer, akwatin Run ko `Start-Process` yana farawa kamar `ccam` kawai, wanda ke buɗe dashboard maimakon asusun.

## Tsaro da yanayi na musamman

- **Mahaɗin da babu asusun da ke da shi.** Idan mahaɗi zuwa ccam a `~/.local/bin` yana da sunan da babu asusun da ke amfani da shi, misali bayan ka gyara `shortcut` a `config.toml` da hannu, ccam ba ya komawa kan asusun tsoho. Yana tsayawa da `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Ka sake saita sunan da `ccam shortcut`, ko ka goge mahaɗin.
- **Fayilolin da ke akwai.** ccam ba ya taɓa maye gurbin fayil da bai ƙirƙira ba. `ccam shims install` yana ba da rahoton `<path> already exists and is not a ccam link, so it was left alone`, amma duk da haka yana ƙirƙirar sauran mahaɗan. A irin wannan yanayi `ccam add` da `ccam import` suna buga `shortcut: ccwork (not created; see above)`.
- **Binary na ccam da aka matsar.** Idan ka matsar da binary na ccam, mahaɗan da ccam ya ƙirƙira suna nuna hanyar da babu ita yanzu. `ccam shims install` (ko `ccam doctor --fix`) yana mayar da su kan binary na ccam da ke gudanar da umarnin.
- **Sauya suna da cirewa.** `ccam rename` yana riƙe sunan gajeren umarnin, kuma mahaɗin yana ci gaba da aiki, domin yana nuna ccam, ccam kuma yana neman sunan a `config.toml`. `ccam remove` yana goge mahaɗin asusun. `ccam shortcut <account> <new>` yana goge tsohon mahaɗin kafin ya ƙirƙiri sabo.
- **PATH.** Idan ccam ya ƙirƙiri mahaɗi alhali `~/.local/bin` ba ya cikin `PATH` naka, yana buga `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:`, sannan layin `export PATH=...` da za ka ƙara. A Windows kuwa yana buga layin PowerShell da ke ƙara foldar a `PATH` ɗinka na mai amfani (user).
- **Dubawa daga baya.** `ccam doctor` yana ba da rahoton `missing shortcuts in /home/me/.local/bin: ccwork` da gajerun umarnin da ke gudanar da tsohuwar sigar ccam, kuma yana gargaɗi idan foldar ba ta cikin `PATH`. `ccam doctor --fix` yana ƙirƙirar mahaɗan da suka ɓace, ya sabunta waɗanda suka tsufa, kuma yana cewa `→ fixed` ne kawai ga waɗanda ya ƙirƙira. Gajeren umarnin da ke gudanar da wani ccam da har yanzu yake a girke yana aiki, don haka `ccam doctor` yana lissafa shi a matsayin bayani kawai; `ccam doctor --fix` yana mayar da shi kan binary na ccam da ke gudanar da umarnin, kuma `ccam add` da `ccam import` suna nuna shi haka: ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Masu alaƙa

- [Sauya asusai](/features/launch)
- [Ƙara asusai](/features/accounts)
- [Bayanin umarnai](/docs/commands#shortcuts)
- [Girka ccam](/docs/install)
