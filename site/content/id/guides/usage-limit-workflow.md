---
title: "Saat Claude Code mencapai batas penggunaan"
description: "Tunggu sampai reset atau langsung lanjutkan percakapan yang sama di akun Claude Code lain. Cara kerja batas 5 jam dan mingguan, langkah demi langkah."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Saat sebuah akun mencapai batas penggunaannya (sering juga disebut rate limit), ada dua pilihan: menunggu sampai batasnya di-reset, atau langsung melanjutkan percakapan yang sama di akun lain milik Anda. Dengan ccam, pilihan kedua cukup satu perintah: `ccam next --auto --continue`.

## Batas apa saja yang ada di Claude Code?

Pada paket Pro dan Max, Claude Code punya [batas sesi 5 jam dan batas mingguan](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Kedua batas ini dipakai bersama dengan Claude di web dan di aplikasi, dan setiap penggunaan dihitung ke keduanya sekaligus. Saat salah satunya habis, Claude Code [menampilkan pesan](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) seperti "You've hit your session limit · resets 3:45pm". Berganti model tidak membantu, karena batas ini mencakup semua model.

## Opsi 1: tunggu reset

Jika Anda hanya punya satu akun, tunggulah. Versi terbaru Claude Code [menunggu di sesi yang masih terbuka](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) dan melanjutkan tugas dengan sendirinya setelah batasnya di-reset. `/usage` di dalam Claude Code menampilkan seberapa banyak batas paket Anda yang sudah terpakai.

## Opsi 2: langsung lanjutkan di akun lain

Jika Anda punya akun kedua, percakapan yang sama bisa langsung dilanjutkan. Siapkan sekali saja:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Sekarang status line menampilkan akun dan penggunaan 5 jamnya selama Anda bekerja, jadi Anda tidak kaget saat batas tercapai.

Saat batas tercapai, keluar dari Claude Code (`/exit`), lalu jalankan:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

Buka percakapan itu di akun dengan sisa kuota terbanyak:

```sh
ccam next --auto --continue
```

Claude Code berjalan sebagai `work` dengan percakapan terbaru di folder saat ini, lengkap dengan semua yang sudah dibicarakan. Karena riwayat dibagikan (`ccam group set default --add history` di atas), kedua akun mengerjakan percakapan yang sama. Tanpa berbagi riwayat, Claude Code menyalin percakapan ke `work`, dan ccam memberi tahu berapa token yang harus dibaca ulang untuk balasan pertama.

Jika [plugin ccam](/docs/install#claude-code-plugin) terpasang di Claude Code, sesi yang berhenti karena batas menampilkan notifikasi dan mencatat jendela yang penuh, sehingga `ccam next --auto` tidak memilih akun itu lagi sebelum batasnya di-reset. `/ccam:switch` (atau `/ccam:switch work`) menandai percakapan itu untuk `ccam next --continue`, sehingga yang dilanjutkan tepat percakapan tersebut.

**Kursi Team dan Enterprise.** Pemilihan akun otomatis (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, tombol `n` di dasbor, dan [`auto_switch`](/features/auto-switch) jika Anda mengaktifkannya) juga berpindah antarkursi dalam organisasi Claude Team atau Enterprise yang sama, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.

## Apakah ccam berganti akun secara otomatis?

Hanya jika Anda mengaktifkannya.

- Secara default, ccam tidak berjalan selama Anda bekerja: ccam menjalankan Claude Code lalu menggantikan dirinya dengan Claude Code, jadi Andalah yang menentukan kapan berganti akun. `ccam next --auto` memilih akun dengan sisa kuota terbanyak, di dalam satu organisasi Team atau Enterprise, atau di antara paket pribadi ([cara ccam memilih](/docs/account-selection#choosing-by-usage)).
- Dengan `relay = true` di `config.toml`, ccam justru tetap berjalan di samping sesi, sehingga `/ccam:switch` bisa melanjutkan percakapan dengan sendirinya, lengkap dengan opsi, mode izin, tingkat effort, dan agen sesi itu. Sebelum memindahkan percakapan ke akun di organisasi lain, ccam bertanya dulu kepada Anda.
- Dengan `auto_switch = true` (Linux dan macOS; masih eksperimental), ccam juga melakukan perpindahan itu sendiri: saat Claude Code menghentikan sesi karena batas dan masih ada akun lain sejenis yang punya sisa kuota, ccam mengakhiri sesi itu dan melanjutkan percakapannya di akun tersebut ([syarat dan biayanya](/features/auto-switch)).

Beberapa alat lain justru menukar login sesi yang sedang berjalan. [ccam dan pengalih akun lainnya](/compare/account-switchers) menjelaskan perbedaannya.

## Hal yang perlu diperhatikan

- Jalankan `ccam next --continue` di folder yang sama tempat Anda bekerja, karena percakapan disimpan per folder proyek.
- Hindari menjalankan dua akun pada percakapan yang sama secara bersamaan. ccam memberi peringatan kalau Anda mencobanya.
- Tanpa riwayat bersama, percakapan disalin ke akun lain, lalu kedua salinan berjalan sendiri-sendiri. Checkpoint yang dipakai `/rewind` untuk memulihkan kode tetap berada di akun pertama.
- Pesan pertama di akun baru bisa menghabiskan lebih banyak kuota daripada biasanya, karena akun itu belum menyimpan percakapan tersebut di cache. Sebagai gantinya, `ccam next --continue --brief` memulai akun baru dengan ringkasan singkat.
- Boleh tidaknya Anda berpindah akun seperti ini bergantung pada ketentuan yang berlaku untuk masing-masing akun.

Semua opsinya ada di [Penggunaan semua akun](/features/usage) dan [Melanjutkan saat batas tercapai](/features/next).
