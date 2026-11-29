---
title: "Memperkenalkan ccam"
description: "Alasan ccam dibuat, apa gunanya bagi Anda yang memakai beberapa akun Claude Code, dan bagaimana ccam bekerja tanpa mengganggu."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam adalah alat baris perintah kecil untuk Anda yang memakai lebih dari satu akun Claude Code di komputer yang sama, misalnya akun pribadi dan akun kantor, atau beberapa akun untuk satu proyek yang panjang.

## Masalahnya

Claude Code mendukung beberapa akun lewat [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir): satu folder untuk setiap akun. Dalam praktiknya, setiap folder berdiri sendiri-sendiri. Pengaturan, `CLAUDE.md`, server MCP, agen, dan skill harus disiapkan ulang di setiap folder, lalu diselaraskan secara manual. Percakapan tertinggal di akun tempat percakapan itu dimulai. Dan saat satu akun mencapai batas penggunaannya, Anda baru tahu setelah mencoba memakainya.

## Yang dilakukan ccam

- `ccam add` membuat folder akun, menjalankan login, dan kalau Anda mau, memberi akun itu pintasan dengan nama pilihan Anda sendiri, seperti `ccwork`.
- `ccam work` dan `ccwork` menjalankan Claude Code sebagai akun itu dan meneruskan semua argumen apa adanya.
- Server MCP, pengaturan, `CLAUDE.md`, dan ekstensi dibagikan lewat tautan, per item dan per akun. Login tidak pernah dibagikan.
- `ccam usage` menampilkan penggunaan 5 jam dan mingguan semua akun, dan `ccam next --continue` melanjutkan percakapan di akun berikutnya.

## Tidak mengganggu

Alat yang dijalankan sebelum setiap sesi seharusnya tidak terasa sama sekali. ccam membaca satu file konfigurasi, memeriksa setiap tautan bersama lewat satu atau dua system call, lalu menggantikan dirinya dengan `claude`. Tambahan waktunya sekitar 4 milidetik, dan secara default ccam tidak ikut berjalan selama Anda bekerja.

ccam juga berhati-hati dengan file Anda. Setiap perubahan pada pengaturan berbagi menampilkan rencananya sebelum dimulai, dan file aslinya disimpan di folder cadangan. `ccam doctor` memeriksa tautan, izin, dan login, lalu memperbaiki apa yang bisa diperbaiki dengan aman.

## Coba sekarang

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

Halaman [penyiapan pertama](/docs/quick-start) memandu Anda menambahkan dua akun, dan [cara memakai beberapa akun Claude Code](/guides/multiple-claude-code-accounts) menjelaskan pendekatannya, baik dengan maupun tanpa ccam.

ccam adalah proyek open source yang tidak resmi: ccam tidak berafiliasi dengan Anthropic dan tidak didukung Anthropic. Boleh tidaknya Anda memakai lebih dari satu akun bergantung pada ketentuan yang berlaku untuk masing-masing akun. Masukan dan terjemahan bisa Anda kirim lewat [GitHub](https://github.com/jhyunwoo/ccam).
