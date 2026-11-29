---
title: "Perbandingan ccam dengan alias shell"
description: "Alias shell dengan CLAUDE_CONFIG_DIR dibandingkan dengan ccam untuk menjalankan beberapa akun Claude Code, fitur demi fitur."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Alias shell untuk setiap akun adalah cara paling sederhana untuk menjalankan beberapa akun Claude Code. Di balik layar, ccam melakukan hal yang sama, lalu menambahkan fitur berbagi, perpindahan akun, dan pemantauan penggunaan.

## Penyiapan dengan alias

Tambahkan satu baris untuk setiap akun tambahan ke `~/.bashrc` atau `~/.zshrc`, buka terminal baru, lalu jalankan alias itu sekali untuk login:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` tetap menjadi akun pertama Anda, dan `claude-work` menjalankan akun kedua. Inilah cara yang [dijelaskan dalam dokumentasi Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## Penyiapan dengan ccam

Instal ccam, lalu tambahkan akunnya. Dalam contoh ini, akun itu sekaligus mendapat perintah pintasannya sendiri:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` dan `ccwork` sama-sama menjalankan akun itu, dan keduanya juga bisa dipakai di skrip.

## Perbandingan fitur

| | Alias shell | ccam |
| --- | --- | --- |
| Login terpisah | Ya | Ya |
| Penyiapan per akun | Sunting `~/.bashrc`, lalu login | `ccam add` |
| Bisa dipakai di skrip dan program lain | Tidak, alias hanya ada di shell | Ya, `ccam work` dan pintasan seperti `ccwork` adalah perintah sungguhan |
| Pengaturan, `CLAUDE.md`, dan ekstensi bersama | Disalin atau ditautkan secara manual | Ya, dipilih per item, dengan cadangan |
| Server MCP bersama | Manual, per akun | Cukup sekali `ccam mcp add` |
| Melanjutkan percakapan di akun lain | Tidak | `ccam next --continue` |
| Penggunaan semua akun | Tidak | `ccam usage` |
| Memilih akun dengan sisa kuota terbanyak | Tidak | `ccam next --auto` |
| Menjalankan ulang tugas `-p` sebagai akun lain saat batas tercapai | Tidak | `ccam --fallback` |
| Akun khusus untuk setiap folder proyek | Tidak | `ccam folder` |
| Nama akun di status line | Tidak | `ccam statusline install` |
| Memperbaiki tautan yang rusak | Manual | `ccam doctor --fix` |
| Perangkat lunak tambahan | Tidak ada | Satu biner statis |

Pilih alias jika Anda punya dua akun dan tidak ingin ada yang dibagikan di antara keduanya. Pilih ccam jika Anda ingin semua akun terasa seperti satu penyiapan. Anda juga bisa mulai dengan alias lalu pindah ke ccam nanti: `ccam import` mendaftarkan folder `~/.claude-*` yang sudah ada tanpa memindahkannya.

[Cara memakai beberapa akun di satu komputer](/guides/multiple-claude-code-accounts) menjelaskan kedua pendekatan langkah demi langkah, dan [ccam dan pengalih akun lainnya](/compare/account-switchers) membandingkan ccam dengan alat yang menukar login di satu folder.
