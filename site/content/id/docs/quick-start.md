---
title: "Penyiapan pertama"
metaTitle: "Penyiapan pertama: tambah dan ganti akun Claude Code"
description: "Siapkan ccam dari awal: tambahkan akun Claude Code, bawa pengaturan lama, beri setiap akun pintasan seperti ccwork, aktifkan plugin, dan cek penggunaan."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Halaman ini memandu Anda mulai dari ccam yang baru terinstal sampai punya beberapa akun yang bisa dipakai bergantian cukup dengan satu kata. [Instal ccam](/docs/install) lebih dulu; ccam memerlukan Claude Code. Jika Anda sudah memakai Claude Code, baca [Sudah memakai ~/.claude?](#already-using-claude) di akhir halaman ini sebelum mulai.

## 1. Tambahkan akun pertama

```sh
ccam add
```

Wizard menanyakan nama, seperti `personal` atau `work`, item apa saja yang dibagikan akun ini dengan akun Anda yang lain, dan apakah perlu dibuatkan perintah pintasan (lihat langkah 3). Setelah itu wizard menjalankan `claude auth login`, yang membuka browser agar Anda bisa login. Di mesin jarak jauh, browser Anda mungkin berakhir di halaman `http://localhost:…/callback` yang tidak bisa dimuat; tempelkan alamat itu ke terminal, lalu ccam menyelesaikan login. Setelah login selesai, Anda akan melihat:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Bawa pengaturan yang sudah ada

Jika Anda pernah memakai Claude Code, pengaturan, `CLAUDE.md`, dan ekstensi Anda tersimpan di `~/.claude`, sedangkan server MCP-nya ada di `~/.claude.json`. Setelah akun pertama, wizard menawarkan untuk menyalin semuanya ke grup bersama `default` agar setiap akun mendapatkannya. Jika Anda menolak, atau menambahkan akun tanpa wizard, jalankan sendiri:

```sh
ccam migrate
```

Dengan cara mana pun, ccam menampilkan apa yang akan disalin dan meminta persetujuan dulu. ccam hanya membaca `~/.claude`, tidak pernah menyalin login, dan tidak menyertakan riwayat percakapan kecuali Anda menambahkan `--history`. Detailnya ada di [menyalin penyiapan yang sudah ada](/features/share#copy-an-existing-setup).

## 3. Tambahkan akun kedua

```sh
ccam add work
```

Wizard melewati pertanyaan nama karena Anda sudah menyebutkannya di baris perintah, lalu menampilkan grup yang bisa diikuti, dengan `default` sudah dicentang. Kali ini, beri akun itu perintah pintasannya sendiri, seperti `ccwork`, agar Anda bisa menjalankannya dengan satu kata. Setelah Anda memilih grup, wizard bertanya:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Tekan `y`, lalu ketik nama, atau tekan Enter untuk memakai nama yang disarankan:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Lalu login dengan akun yang lain di browser. ccam mengonfirmasi akun itu beserta pintasannya:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Berpindah akun

`ccam work` menjalankan Claude Code sebagai akun work. Jika tadi Anda melewati pertanyaan pintasan, pintasan bisa ditambahkan kapan saja:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Sekarang setiap perintah berikut menjalankan Claude Code sebagai akun work (`2` adalah nomornya di `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

Menjalankan `ccam` saja membuka [dasbor](/features/dashboard): pilih akun dengan tombol panah atau ketik nomornya, lalu tekan Enter. [Berpindah akun](/features/launch) menjelaskan semua cara menjalankan akun.

Semua yang ada setelah pintasan atau nama akun diteruskan ke Claude Code tanpa diubah, jadi Anda tetap bisa memakai opsi yang sudah Anda kenal:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Aktifkan plugin dan status line

Dua langkah lagi agar batas penggunaan lebih mudah ditangani. Pertama, pasang plugin ccam dari dalam Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Plugin ini memberi tahu Anda saat sesi berhenti karena batas penggunaan, mencatat batas itu agar ccam tidak terlalu cepat memilih akun itu lagi, menambahkan `/ccam:switch`, dan memungkinkan Claude menyerahkan sebagian tugas ke akun Anda yang lain dengan `ccam agent`. Cukup pasang sekali: grup `default` membagikan ekstensi dan `settings.json`, jadi setiap akun di dalamnya ikut mendapat plugin ini. `ccam ext` menunjukkan akun mana saja yang memuatnya. [Skill dan plugin](/docs/skills) menjelaskan kegunaan setiap skill dan perintah.

Lalu tampilkan nama akun dan penggunaannya di status line Claude Code:

```sh
ccam statusline install
```

Status line kini menampilkan, misalnya, `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (bar dan waktu sampai di-reset untuk setiap batas), jadi Anda tidak akan kaget saat batas tercapai.

## 6. Pilih apa yang dibagikan

Secara default, server MCP, `settings.json`, `CLAUDE.md` global, dan ekstensi (agen, perintah, skill, dan plugin) dibagikan antarakun lewat grup `default`. Riwayat percakapan tidak ikut dibagikan. Tambahkan riwayat ke grup itu jika Anda ingin melanjutkan percakapan di akun lain:

```sh
ccam group set default --add history
```

Sebelum mengubah apa pun, ccam menampilkan apa saja yang akan dipindahkannya untuk setiap akun. Detailnya ada di [berbagi antarakun](/features/share).

## 7. Cek penggunaan dan lanjutkan saat batas tercapai

```sh
ccam usage
ccam next --continue
```

`ccam usage` menampilkan penggunaan 5 jam dan mingguan semua akun ([Penggunaan semua akun](/features/usage)). Saat sebuah akun mencapai batasnya, `ccam next --continue` membuka percakapan yang sama sebagai akun berikutnya, dan `/ccam:switch` melakukan hal yang sama dari dalam Claude Code ([Melanjutkan saat batas tercapai](/features/next)). Di Linux dan macOS, [perpindahan akun otomatis](/features/auto-switch) bisa memindahkan percakapan itu untuk Anda. Untuk tugas yang panjang, Claude juga bisa menyerahkan sebagian pekerjaan ke akun Anda yang lain dengan [`ccam agent`](/features/agent).

## Sudah memakai ~/.claude?

Daftarkan folder itu, jadi tidak perlu login lagi:

```sh
ccam import
```

Folder itu tetap di tempatnya, dan `claude` biasa tetap berjalan seperti sebelumnya.
