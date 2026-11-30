---
title: "Memperbarui ccam"
description: "ccam update mengganti ccam dengan rilis GitHub terbaru setelah memeriksa SHA-256; --check hanya melaporkan, dan --version menginstal tag rilis tertentu."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` mengunduh rilis ccam dari GitHub, memeriksanya dengan `checksums.txt` milik rilis itu, lalu mengganti biner yang sedang berjalan dengan satu kali penggantian nama (rename). Pakai perintah ini jika Anda menginstal ccam dengan skrip instalasi atau dari arsip. [Dasbor](/features/dashboard) juga menanyakan rilis terbaru ke GitHub setiap kali dibuka dan menawarkannya lewat `U`, yang menjalankan langkah yang sama setelah bertanya dulu. Perintah lain tidak pernah menghubungi GitHub, jadi semuanya tetap berfungsi sama saat offline.

## Penggunaan

### Menginstal rilis terbaru

```sh
ccam update
```

`ccam update` menanyakan rilis terbaru ke GitHub, mengunduhnya, memeriksanya, lalu mengganti ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Jika tidak ada rilis yang lebih baru, ccam menampilkan `ccam 0.4.0 is up to date.` dan tidak mengubah apa pun.

### Memeriksa rilis yang lebih baru

```sh
ccam update --check
```

`--check` hanya memberi tahu apakah ada rilis yang lebih baru, tanpa mengunduh apa pun:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Menginstal rilis tertentu

```sh
ccam update --version v0.3.0
```

`--version` menginstal rilis yang Anda sebutkan, entah lebih baru atau lebih lama dari yang terpasang, jadi opsi ini juga menjadi cara untuk kembali ke versi sebelumnya. Tag harus berbentuk `vMAJOR.MINOR.PATCH`, dengan akhiran pra-rilis atau build yang opsional; awalan `v` boleh dihilangkan. Bentuk lain akan gagal, misalnya `--version takes a release tag such as v0.3.0, not "1.2"`. Jika yang disebutkan adalah versi yang sudah terpasang, ccam menampilkan `ccam 0.4.0 is already installed.` `--check` dan `--version` tidak bisa dipakai bersamaan.

### Melihat pratinjau pembaruan

```sh
ccam --dry-run update
```

Dengan `--dry-run`, ccam mencari tag terbaru (kecuali `--version` sudah menyebutkannya) dan menjalankan pemeriksaan yang sama pada biner, lalu menampilkan apa yang akan diunduh, diverifikasi, dan diganti, tanpa mengunduh apa pun:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Cara kerjanya

ccam memeriksa unduhan sebelum menyentuh biner yang terpasang, dan mengganti biner itu dengan satu kali penggantian nama. Tidak ada bagian kode ini yang berjalan saat Anda menjalankan Claude Code.

1. ccam mencari biner yang sedang berjalan dan mengikuti tautan simbolik sampai ke path aslinya. Path asli itulah yang diganti.
2. Tanpa `--version`, ccam mengirim permintaan ke `<releases>/latest` tanpa mengikuti pengalihannya, lalu membaca tag dari header `Location` (`…/tag/v0.5.0`). Cara ini memakai halaman rilis, bukan API GitHub, jadi batas API sebanyak 60 permintaan per jam tidak berlaku. Batas waktu pengecekan ini 10 detik.
3. ccam mencocokkan tag dengan pola yang ketat. Tag akan masuk ke URL unduhan dan ke perintah shell yang dicetak, jadi apa pun yang mengandung `/`, `%`, spasi, atau karakter shell tidak bisa lolos. Setelah itu, ccam membandingkannya dengan versi yang sedang berjalan; pra-rilis diurutkan sebelum rilis finalnya.
4. ccam menentukan apakah biner itu boleh diganti sama sekali (lihat di bawah).
5. ccam mengunduh `ccam_<os>_<arch>.tar.gz` (di Windows `ccam_windows_<arch>.zip`) dan `checksums.txt` bersamaan, dengan waktu 2 menit untuk keduanya. Setiap unduhan dibatasi paling besar 256 MB.
6. SHA-256 arsip harus cocok dengan barisnya di `checksums.txt` sebelum langkah lain dijalankan. Baris yang tidak ada atau checksum yang berbeda menghentikan pembaruan dengan `nothing was changed`.
7. ccam membaca arsip dan mengambil file biasa pertama yang bernama `ccam` (`ccam.exe` dari zip Windows). Direktori, tautan, dan entri lain diabaikan, dan ukuran binernya juga dibatasi paling besar 256 MB.
8. ccam menulis biner baru ke file sementara `.ccam.tmp*` di samping biner lama, dengan bit izin file lama, memastikan isinya sudah tertulis ke disk, lalu mengganti namanya sehingga menimpa file lama.

Variabel lingkungan `CCAM_RELEASES_URL` menggantikan `https://github.com/jhyunwoo/ccam/releases`, untuk mirror atau untuk pengujian. Strukturnya harus sama: `<url>/latest` dialihkan ke `<url>/tag/<tag>`, dan aset ada di `<url>/download/<tag>/<asset>`.

Seluruh alurnya, dari pengecekan tag sampai penggantian nama:

<!-- motion:update-pipeline -->

Arsip dan `checksums.txt` diunduh secara paralel, dan tidak ada yang ditulis sampai checksum-nya cocok. Penggantian nama bersifat atomik, jadi crash atau disk penuh hanya menyisakan biner lama atau biner baru, tidak pernah setengahnya. Perintah pintasan seperti `~/.local/bin/ccwork` adalah tautan simbolik ke biner ccam, jadi pintasan itu langsung menjalankan versi baru tanpa perlu diubah.

Di Windows, file program yang sedang berjalan tidak bisa diganti atau dihapus, hanya bisa diganti namanya. ccam menulis biner baru ke `ccam.exe.new`, mengganti nama `ccam.exe` yang sedang berjalan menjadi `ccam.exe.old`, lalu mengganti nama file baru menjadi `ccam.exe`. Jika langkah terakhir gagal, biner lama dikembalikan ke namanya semula. Pembaruan berikutnya menghapus file `ccam.exe.old` yang bisa dihapus; selama masih ada sesi yang berjalan dari `ccam.exe.old` sebelumnya, biner yang sedang berjalan justru diberi nama `ccam.exe.old-<time>`. Pintasan yang berupa hard link, bukan tautan simbolik ([Perintah pintasan](/features/shortcuts)), langsung diperbarui sesudahnya, jadi pintasan itu juga menjalankan versi baru. Ini mencakup hard link ke ccam versi lama mana pun yang dibuat ccam, bukan hanya hard link ke biner yang baru saja diganti.

### Instalasi yang dikelola paket

Salinan ccam yang diinstal dari `.deb` dikelola apt, dan menggantinya tanpa sepengetahuan apt akan membuat database paket tidak lagi sesuai dengan filenya. Sebelum mengunduh, ccam memeriksa siapa pemilik biner itu:

<!-- motion:update-managed -->

1. Biner di `/usr/bin`, `/bin`, `/usr/sbin`, atau `/sbin` dianggap dikelola paket.
2. Di lokasi lain, jika `dpkg` terinstal dan `dpkg -S <path>` berhasil, biner itu juga dianggap dikelola paket.
3. Jika tidak, ccam membuat lalu menghapus file sementara `.ccam-update-*` di samping biner untuk memastikan folder itu bisa ditulisi.

Untuk biner yang dikelola paket, ccam berhenti dan menampilkan langkah-langkah apt:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Di sistem selain Linux, hanya baris skrip instalasi yang ditampilkan: `irm https://ccam.dev/install.ps1 | iex` di Windows. Jika folder itu tidak bisa ditulisi, ccam menyarankan untuk menjalankan ulang skrip instalasi, yang menginstal ccam di `~/.local/bin`.

## Keamanan dan kasus khusus

- Build pengembangan melaporkan versinya sebagai `dev` dan tidak punya rilis untuk dibandingkan, jadi `ccam update` dan `ccam update --check` menolaknya. `ccam update --version vX.Y.Z` menginstal rilis di atas build itu. Untuk build yang dibuat dengan `go install`, lihat [Instal ccam](/docs/install#other-ways-to-install).
- Unduhan yang gagal, aset yang tidak tersedia untuk platform Anda, atau checksum yang tidak cocok membuat biner yang terpasang tetap seperti semula.
- Rilis yang tidak ada gagal dengan `there is no release <tag>`. Jika GitHub menolak dengan HTTP 403 atau 429, ccam memberi tahu bahwa penyebabnya kemungkinan besar batas laju permintaan (rate limit) dan meminta Anda mencoba lagi nanti.
- `--check` hanya membaca. Opsi ini tidak memeriksa apakah biner dikelola paket atau bisa ditulisi.
- `--version` dengan tag yang lebih lama adalah cara untuk kembali ke versi sebelumnya.

## Terkait

- [Instal ccam](/docs/install)
- [Referensi perintah](/docs/commands)
- [Pertanyaan yang sering diajukan](/docs/faq)
