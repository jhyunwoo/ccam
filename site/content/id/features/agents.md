---
title: "Sesi latar belakang semua akun"
description: "ccam agents menampilkan agen latar belakang dan sesi Claude Code yang terbuka di semua akun dalam satu tabel, dan ccam attach membuka salah satunya lewat ID."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code menyimpan sesi latar belakang (`claude --bg`, agent view) per akun: `claude agents` hanya menampilkan sesi milik akun tempat perintah itu dijalankan. `ccam agents` menanyai semua akun sekaligus dan menampilkan sesinya bersama-sama, sedangkan `ccam attach <id|name>` membuka sesi latar belakang sebagai akun yang memulainya, akun mana pun itu.

## Penggunaan

### Memulai sesi latar belakang

```sh
ccam work --bg "fix the flaky test"
```

`--bg` adalah opsi milik Claude Code sendiri. ccam meneruskannya seperti argumen lain setelah nama akun, jadi sesi itu berjalan di latar belakang sebagai `work`.

### Menampilkan sesi semua akun

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` menanyai semua akun sekaligus dan menampilkan sesinya dalam satu tabel, dari yang terbaru:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` berisi status sesi latar belakang (`working`, `blocked`, `done`, `failed`, `stopped`) dan apa yang sedang dikerjakan prosesnya (`busy`, `waiting`, `idle`); sesi interaktif yang terbuka menampilkan `open`.

`--all` juga menampilkan sesi latar belakang yang sudah selesai, gagal, atau dihentikan. `--json` mencetak sesi dalam format JSON untuk skrip, masing-masing dengan `account` pemiliknya.

### Membuka sesi

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` membuka sesi latar belakang sebagai akun yang memulainya. Awalan ID yang unik sudah cukup, seperti di baris kedua, dan kata yang bukan awalan ID dicocokkan dengan nama sesi tanpa membedakan huruf besar dan kecil, seperti di baris ketiga.

Semua yang ada setelah ID diteruskan ke `claude attach` tanpa diubah, termasuk flag: `ccam attach 49ec --dry-run` menyerahkan `--dry-run` ke Claude Code. Jika Anda hanya ingin mencetak perintahnya, taruh `--dry-run` sebelum ID (`ccam --dry-run attach 49ec` atau `ccam attach --dry-run 49ec`).

## Cara kerjanya

1. Untuk setiap akun, ccam menjalankan `claude agents --json` (dengan `--all` jika opsi itu dipakai) memakai `CLAUDE_CONFIG_DIR` akun itu, secara paralel, masing-masing dengan batas waktu 15 detik. Perintah ini membaca daftar sesi milik akun itu sendiri dan tidak menjalankan layanan latar belakang Claude Code.
2. Setiap entri diberi nama akunnya, lalu daftar diurutkan menurut waktu mulai, dari yang terbaru. Akun yang tidak menjawab disebutkan di error standar dan tidak disertakan, lalu ccam keluar dengan kode 1, supaya skrip tidak mengira kegagalan sebagai daftar kosong.
3. `ccam attach` mencari `jobs/<id>` di folder setiap akun, tempat Claude Code menyimpan sesi latar belakang, lalu menjalankan `claude attach <id>` sebagai akun itu, dengan cara yang sama seperti `ccam <name>` menjalankan Claude Code. Kata yang bukan awalan ID dicocokkan dengan nama sesi tanpa membedakan huruf besar dan kecil; kata yang terlihat seperti ID tidak pernah dianggap sebagai nama.

## Keamanan dan kasus khusus

- ID sesi latar belakang hanya berlaku di satu akun: `claude attach` yang dijalankan sebagai akun lain tidak bisa menemukannya, dan masalah inilah yang diselesaikan `ccam attach`.
- Jika sesi di dua akun punya awalan ID atau kata nama yang sama, `ccam attach` menampilkan keduanya dan meminta ID atau nama yang lebih panjang.
- ccam meneruskan server MCP bersama ke Claude Code dengan `--mcp-config=<file>` dalam satu argumen, yang diterima `claude agents` dan `claude attach`; sesi latar belakang tetap memakai file itu saat dimulai ulang.
- Layanan latar belakang milik akun kunci API mengambil kuncinya dari shell yang menjalankannya. Mulai sesi latar belakang pertama akun seperti ini lewat ccam (`ccam gw --bg …`), supaya layanan itu mendapat kuncinya.

## Terkait

- [Berpindah akun](/features/launch)
- [Memilih akun untuk skrip](/features/pick)
- [Dasbor](/features/dashboard)
