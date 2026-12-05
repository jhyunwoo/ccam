---
title: "Memakai beberapa akun Claude Code di satu komputer"
description: "Jalankan beberapa akun Claude Code berdampingan dengan CLAUDE_CONFIG_DIR, secara manual lewat alias shell atau otomatis dengan ccam, lalu beralih antarakun."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Beri setiap akun folder konfigurasinya sendiri. Claude Code membaca lokasi folder itu dari variabel lingkungan `CLAUDE_CONFIG_DIR`, dan setiap folder menyimpan login, pengaturan, dan riwayatnya sendiri. Dengan begitu, semua akun tetap dalam keadaan login dan bisa dijalankan bersamaan. Anda bisa menyiapkannya secara manual dengan alias shell, atau menyerahkannya kepada ccam.

## Bagaimana cara menyiapkannya secara manual?

Inilah pendekatan yang [dijelaskan dalam dokumentasi Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Tambahkan satu baris untuk setiap akun tambahan ke `~/.bashrc` atau `~/.zshrc`:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Buka terminal baru dan jalankan `claude-work`. Claude Code meminta Anda login karena foldernya masih baru. Setelah itu, `claude` menjadi akun pertama Anda dan `claude-work` akun kedua.

Di Windows tanpa WSL, fungsi PowerShell di profil Anda (`notepad $PROFILE`) melakukan hal yang sama:

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Apa kekurangan cara alias?

Untuk dua akun, cara ini sudah berjalan baik. Yang perlu Anda ketahui:

- Setiap folder awalnya kosong: tidak ada pengaturan, `CLAUDE.md`, server MCP, agen, ataupun skill. Anda harus menyalin atau menautkan sendiri apa yang diperlukan, lalu menjaga agar semua salinannya tetap sama.
- Alias hanya ada di shell interaktif. Skrip, Makefile, dan program lain tidak bisa melihatnya.
- Server MCP tersimpan di `.claude.json` bersama login, sehingga tidak bisa begitu saja ditautkan antarfolder.
- Percakapan tetap berada di akun tempat percakapan itu dimulai, jadi Anda tidak bisa melanjutkannya di akun lain.
- Tidak ada cara untuk melihat penggunaan semua akun sekaligus.

## Bisakah saya berganti akun dengan /login saja?

Bisa, jika Anda hanya sesekali berganti akun. Mengetik `/login` di dalam Claude Code [mengganti akun](https://code.claude.com/docs/en/quickstart) di folder yang sedang Anda pakai. Hanya satu akun yang bisa login pada satu waktu, jadi Anda harus login ulang setiap kali berganti, dan dua akun tidak bisa dijalankan berdampingan. Folder terpisah menghindari kedua masalah itu.

## Bagaimana cara menyiapkannya dengan ccam?

ccam mengotomatiskan ide yang sama dan melengkapi bagian yang kurang:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Sekarang `ccam personal` dan `ccam work` menjalankan kedua akun itu, begitu juga `ccwork`, pintasan yang Anda berikan untuk akun kerja. Karena ketiganya program sungguhan, bukan alias, semuanya juga bisa dipakai di skrip. Jalankan `ccam` saja untuk memilih akun dari daftar, dan `ccam use work` untuk menjadikan satu akun sebagai default.

Pengaturan, `CLAUDE.md`, server MCP, dan ekstensi sudah dibagikan sejak awal. `ccam next --continue` melanjutkan percakapan di akun yang lain. Jika riwayat percakapan bersama diaktifkan, kedua akun mengerjakan percakapan yang sama, bukan salinannya. `ccam usage` menampilkan penggunaan 5 jam dan mingguan semua akun sekaligus.

Jika Anda sudah memakai `~/.claude`, jalankan `ccam import` alih-alih menambahkan akun itu lagi, atau `ccam migrate` untuk menyalin pengaturan, server MCP, dan ekstensinya ke grup bersama `default`.

## Bagaimana saya tahu akun mana yang sedang berjalan?

Di dalam Claude Code, `/status` menampilkan akun yang sedang login. Dengan ccam, cukup jalankan `ccam statusline install` sekali, dan status line selalu menampilkan nama akun beserta penggunaannya, misalnya `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Apakah cara ini berfungsi di Windows dan WSL?

Claude Code berjalan [secara native di Windows dan di dalam WSL](https://code.claude.com/docs/en/setup). `CLAUDE_CONFIG_DIR` berfungsi di keduanya, jadi alias atau fungsi PowerShell di atas sudah cukup di Windows native. ccam juga berjalan native di Windows: instal di PowerShell dengan `irm https://ccam.dev/install.ps1 | iex`, atau di dalam WSL dengan perintah untuk Linux. Pintasan menjadi `ccwork.exe`, dan berbagi file seperti `settings.json` memerlukan Mode Pengembang ([Instal ccam](/docs/install)).

## Pemecahan masalah

**Claude Code selalu meminta saya login.** Saat pertama kali dijalankan di folder baru, Claude Code memang selalu meminta login. Jika permintaan itu terus muncul, login Anda sudah kedaluwarsa atau terhapus: jalankan `ccam login work` (atau jalankan alias sekali lalu login).

**Server MCP hanya muncul di satu akun.** Server yang ditambahkan dari dalam sesi dengan `claude mcp add` hanya menjadi milik akun itu, dan jika tanpa `-s user`, hanya untuk folder itu. Pindahkan server ke semua akun dengan `ccam mcp import work <server>`.

**Pengaturan berbeda antarakun.** `ccam share work` menampilkan apa saja yang dibagikan akun itu dan lewat grup mana. `ccam group join default work` membuat akun itu ikut membagikan apa yang dibagikan `default`, setelah menunjukkan apa saja yang akan berubah. `ccam doctor --fix` memperbaiki tautan yang rusak dan menyimpan cadangan setiap file yang diubahnya.

**Dua akun membuka percakapan yang sama.** Hindari mengerjakan satu percakapan di dua akun secara bersamaan. ccam memberi peringatan kalau Anda mencobanya.

## Mana yang sebaiknya saya pilih?

Untuk dua akun tanpa ada yang dibagikan, alias sudah cukup. Jika Anda ingin pengaturan dan server MCP bersama, lebih banyak akun, penggunaan yang bisa dilihat sekilas, atau bisa melanjutkan percakapan, ccam mengurus semua itu sehingga Anda tidak perlu repot. [Perbandingan dengan alias](/compare/aliases) menjajarkan perbedaannya satu per satu, dan [ccam dan pengalih akun lainnya](/compare/account-switchers) membahas alat yang justru menukar satu login.

Boleh tidaknya Anda memakai lebih dari satu akun bergantung pada ketentuan yang berlaku untuk masing-masing akun. Baca ketentuan itu sebelum mulai.

**Kursi Team dan Enterprise.** Pemilihan akun otomatis (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, tombol `n` di dasbor, dan [`auto_switch`](/features/auto-switch) jika Anda mengaktifkannya) juga berpindah antarkursi dalam organisasi Claude Team atau Enterprise yang sama, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.
