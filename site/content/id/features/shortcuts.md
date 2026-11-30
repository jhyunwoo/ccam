---
title: "Perintah pintasan"
description: "Beri akun perintahnya sendiri, seperti ccwork, dengan ccam shortcut, lalu buat ulang tautannya di ~/.local/bin dengan ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Pintasan adalah perintah yang namanya Anda tentukan sendiri untuk menjalankan Claude Code sebagai satu akun: `ccwork --resume` sama dengan `ccam work --resume`. Pintasan berupa tautan ke ccam di `~/.local/bin`, jadi bisa dipakai di bash, zsh, skrip, dan apa pun yang menjalankan program dari `PATH`. Pintasan bersifat opsional; buat saja untuk akun yang sering Anda jalankan.

## Penggunaan

### Membuat pintasan

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` membuat perintah `ccwork`, yang menjalankan Claude Code sebagai `work`; `ccam shortcut 2 ccside` melakukan hal yang sama untuk akun bernomor 2. Saat menambahkan akun, Anda bisa langsung membuat pintasannya dengan `--shortcut`:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Satu akun paling banyak punya satu pintasan, yang disimpan sebagai `shortcut` di `~/.config/ccam/config.toml`. Wizard `ccam add` bertanya `Create a shortcut command for <name>? [y/N]`, lalu `Shortcut name [cc<name>]:`. Di luar wizard, `ccam add` hanya membuat pintasan jika diberi `--shortcut`. `ccam list` menampilkan pintasan setiap akun, atau `-` jika tidak ada.

Aturan nama, yang diperiksa dengan urutan berikut:

- 1 sampai 64 karakter dari `a-z`, `0-9`, `.`, `-`, dan `_`, diawali huruf atau angka;
- bukan `ccam`, `claude`, atau perintah ccam seperti `run` atau `usage`;
- bukan pintasan milik akun lain;
- bukan file yang sudah ada di `~/.local/bin`, kecuali tautan yang dibuat ccam (seperti pintasan akun ini sendiri);
- bukan nama program executable lain di `PATH`.

`config.toml` juga diperiksa dengan aturan yang sama setiap kali dimuat. Jika Anda menyunting pintasan secara manual sehingga melanggar pola nama, bernama `claude` atau `ccam`, atau dipakai dua akun, setiap perintah gagal dengan pesan yang menyebutkan akun tersebut sampai Anda memperbaikinya.

Dengan `--dry-run`, `ccam shortcut` memeriksa nama dan menampilkan `Would set the shortcut of work to ccwork.` tanpa menyimpan atau menautkan apa pun.

### Menampilkan, mengganti nama, dan menghapus pintasan

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

`ccam shortcut work` tanpa nama perintah menampilkan pintasan akun itu. Jika Anda menyebutkan nama perintah baru, pintasannya berganti nama: ccam menghapus tautan lama dan membuat tautan baru. `--remove` menghapus pintasan beserta tautannya. Dengan `--dry-run`, penghapusan hanya menampilkan `Would remove ccwork, the shortcut of work.` dan tidak mengubah apa pun.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Jika Anda menyebutkan nama perintah dan memakai `--remove` sekaligus, ccam berhenti dengan `give a command or --remove, not both`. Menetapkan ulang nama yang sama menampilkan `work: ccwork (unchanged)` dan membuat ulang tautannya jika hilang.

### Memakai pintasan

```sh
ccwork -p "summarise" --output-format json
```

Pintasan meneruskan semua argumen ke Claude Code, sama seperti `ccam <name>` meneruskan semua yang ada setelah nama akun. Itu termasuk `--dry-run` dan `--help`, jadi untuk melihat pratinjau peluncuran, pakai `ccam --dry-run work`.

### Membuat ulang tautan

```sh
ccam shims install
```

`ccam shims install` membuat setiap tautan pintasan yang hilang dan mengarahkan tautan yang usang ke biner ccam yang Anda pakai untuk menjalankannya, misalnya setelah Anda memindahkan ccam. File yang menghalangi satu pintasan tidak menghentikan pintasan lainnya. Perintah ini tidak menerima argumen dan menolak `--dry-run` dengan `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Cara kerjanya

Sebelum menyimpan nama pintasan, ccam mencocokkannya dengan isi folder bin dan setiap folder lain di `PATH`:

<!-- motion:shortcuts-check -->

Nama itu melewati pemeriksaan satu per satu dari atas ke bawah. Di samping setiap pemeriksaan ada contoh nama yang ditolaknya: `Work` tidak cocok dengan pola, `run` adalah perintah ccam, `ccside` milik akun lain, `ccfile` sudah ada sebagai file di `~/.local/bin`, dan `git` akan menutupi `/usr/bin/git`. Hanya nama yang lolos semua pemeriksaan yang disimpan dan ditautkan.

1. ccam mencocokkan nama dengan `^[a-z0-9][a-z0-9._-]{0,63}$`, lalu dengan nama perintah ccam sendiri dan pintasan akun lain. ccam memeriksa `~/.local/bin/<name>`, dan di setiap folder lain di `PATH`, ccam menolak file executable bernama sama yang bukan tautan ke ccam.
2. ccam menyimpan `config.toml` lewat file sementara, `fsync`, dan `rename`.
3. ccam menghapus tautan pintasan lama, tetapi hanya jika tautan itu mengarah ke ccam.
4. ccam menelusuri semua pintasan yang dikonfigurasi menurut urutan nama dan membuat setiap tautan yang hilang, berupa tautan simbolik ke path asli biner ccam. File yang menghalangi satu pintasan tidak menghentikan pintasan lainnya; pesan galatnya menyebutkan setiap pintasan yang terhalang.

ccam mencatat setiap tautan yang dibuatnya, beserta biner yang dijalankan masing-masing tautan, di `~/.local/state/ccam/shortcuts.json`. Sebuah tautan dianggap milik ccam jika mengarah ke path ccam, atau jika tautan itu dan path ccam merujuk ke file yang sama. Tautan tercatat yang binernya sudah dipindahkan atau diganti sejak itu (biner ccam pindah ke folder lain, atau ccam diinstal ulang) dianggap usang, dan ccam mengarahkannya ke biner ccam yang sedang dijalankan. Tautan tercatat yang mengarah ke salinan ccam lain yang masih terinstal dibiarkan apa adanya. Setiap penghapusan dan setiap pemeriksaan sebelum menimpa file melewati pengujian ini, jadi ccam tidak menyentuh file yang bukan buatannya, seperti salinan ccam milik Anda atau tautan yang Anda buat sendiri.

Saat Anda menjalankan pintasan, ccam hanya perlu tahu nama yang Anda ketik:

<!-- motion:shortcuts-link -->

Shell menemukan `ccwork` di `PATH`, kernel mengikuti tautan dan menjalankan biner ccam, tetapi nama yang dipakai untuk menjalankannya (`argv[0]`) tetap `ccwork`. Jika dijalankan dengan nama apa pun selain `ccam`, ccam memuat `config.toml` sekali dan mencari akun dengan `shortcut` bernama itu. Setelah itu, ccam menempuh langkah yang sama dengan [`ccam <name>`](/features/launch) memakai konfigurasi yang sudah dimuat, dan meneruskan argumen Anda ke `claude` tanpa diubah.

Mengapa tautan simbolik, bukan alias shell atau skrip pembungkus? Tautan simbolik bisa dipakai di semua shell dan di skrip, tidak perlu menjalankan shell tambahan yang memakan sekitar 1 sampai 2 ms, dan peluncuran tetap hanya membaca satu file. `scripts/perf-check.sh` mengukur pintasan dengan `hyperfine` memakai batas 10 ms (p95) yang sama seperti `ccam <name>`.

### Di Windows

Di Windows, pintasan berupa `ccwork.exe` di `%USERPROFILE%\.local\bin`. ccam membuang `.exe` (tanpa membedakan huruf besar dan kecil) sebelum mencari akun, jadi `ccwork`, `ccwork.exe`, dan `CCWORK.EXE` semuanya menjalankan `work`. ccam mencoba membuat tautan simbolik lebih dulu, yang diizinkan Windows dalam Mode Pengembang atau untuk administrator. Tanpa hak itu, ccam membuat hard link: nama kedua untuk file `ccam.exe` yang sama, yang tidak memerlukan hak khusus. Hard link dianggap milik ccam jika filenya sama dengan `ccam.exe`.

Hard link selalu menjalankan file asal pembuatannya. Karena itu, saat `ccam update` menaruh file baru menggantikan `ccam.exe`, ccam memperbarui setiap pintasan yang berupa hard link dan menampilkan `✓ shortcut ccwork renewed`. Menjalankan `install.ps1` lagi melakukan hal yang sama lewat `ccam shims install` (`OK 2 shortcuts now run the new ccam`), begitu pula `ccam shims install` dan `ccam doctor --fix` untuk pintasan apa pun yang berupa salinan ccam versi lama. Pemeriksaan nama mencari `<name>` dengan setiap ekstensi di `PATHEXT` (`.exe`, `.cmd`, dan seterusnya) di folder `PATH` lainnya.

Ketik pintasan di shell (PowerShell, cmd.exe, Git Bash). Tautan simbolik yang dibuka dari Penjelajah File (Explorer), dialog Jalankan (Run), atau `Start-Process` berjalan sebagai `ccam` biasa, sehingga yang terbuka adalah dasbor, bukan akun itu.

## Keamanan dan kasus khusus

- **Tautan tanpa pemilik.** Jika tautan ke ccam di `~/.local/bin` punya nama yang tidak dipakai akun mana pun, misalnya setelah Anda menyunting `shortcut` di `config.toml` secara manual, ccam tidak beralih ke akun default. ccam berhenti dengan `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Tetapkan lagi namanya dengan `ccam shortcut`, atau hapus tautannya.
- **File yang sudah ada.** ccam tidak pernah mengganti file yang bukan buatannya. `ccam shims install` melaporkan `<path> already exists and is not a ccam link, so it was left alone` dan tetap membuat tautan lainnya. Dalam kasus ini, `ccam add` dan `ccam import` menampilkan `shortcut: ccwork (not created; see above)`.
- **Biner ccam yang dipindahkan.** Jika Anda memindahkan biner ccam, tautan buatan ccam mengarah ke path yang sudah tidak ada. `ccam shims install` (atau `ccam doctor --fix`) mengarahkannya ke biner ccam yang Anda pakai untuk menjalankan perintah itu.
- **Mengganti nama dan menghapus akun.** `ccam rename` mempertahankan nama pintasan, dan tautannya tetap berfungsi, karena tautan itu mengarah ke ccam dan ccam mencari namanya di `config.toml`. `ccam remove` menghapus tautan milik akun itu. `ccam shortcut <account> <new>` menghapus tautan lama sebelum membuat tautan baru.
- **PATH.** Jika ccam membuat tautan sementara `~/.local/bin` tidak ada di `PATH` Anda, ccam menampilkan `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:`, diikuti baris `export PATH=...` yang perlu ditambahkan. Di Windows, ccam menampilkan baris PowerShell yang menambahkan folder itu ke `PATH` pengguna Anda.
- **Memeriksa belakangan.** `ccam doctor` melaporkan `missing shortcuts in /home/me/.local/bin: ccwork`, pintasan yang menjalankan ccam versi lama, dan memperingatkan jika folder itu tidak ada di `PATH`. `ccam doctor --fix` membuat tautan yang hilang dan memperbarui yang usang, dan menampilkan `→ fixed` hanya untuk tautan yang dibuatnya. Pintasan yang menjalankan ccam lain yang masih terinstal tetap berfungsi, jadi `ccam doctor` hanya mencantumkannya sebagai informasi; `ccam doctor --fix` mengarahkannya ke biner ccam yang Anda pakai untuk menjalankan perintah itu, sedangkan `ccam add` dan `ccam import` menampilkannya sebagai ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Terkait

- [Berpindah akun](/features/launch)
- [Menambahkan akun](/features/accounts)
- [Referensi perintah](/docs/commands#shortcuts)
- [Instal ccam](/docs/install)
