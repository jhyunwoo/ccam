---
title: "ccam dan pengalih akun Claude Code lainnya"
description: "Perbandingan ccam dengan claude-swap, CCS, clausona, clauth, CAAM, cux, dan alat lain untuk ganti akun Claude Code, serta kapan tiap pendekatan cocok dipakai."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Alat untuk berganti akun Claude Code memakai salah satu dari dua pendekatan. Sebagian besar menukar login di dalam satu folder `~/.claude`, sehingga hanya satu akun yang aktif pada satu waktu. Sebagian lagi, termasuk ccam, memberi setiap akun folder sendiri dengan `CLAUDE_CONFIG_DIR`, sehingga semua akun tetap login dan beberapa akun bisa berjalan bersamaan. ccam menambahkan pengaturan dan server MCP bersama, dan bisa melanjutkan percakapan di folder akun lain.

## Menukar satu login atau folder terpisah?

**Menukar login** berarti hanya ada satu set pengaturan, server MCP, dan riwayat, karena foldernya cuma satu. Perpindahannya cepat, dan sesi yang sedang berjalan bisa langsung memakai login yang baru. Namun, hanya satu akun yang aktif pada satu waktu, untuk semua terminal dan editor sekaligus.

Untuk menukar login, alat semacam ini menyimpan salinan login setiap akun lain, lalu menuliskannya ke tempat login aktif saat dibutuhkan. Claude Code mengganti refresh token di dalam login setiap kali memperbaruinya, jadi setiap salinan yang tersimpan harus terus diselaraskan dengan sesi yang sedang berjalan. Akun yang ter-logout atau harus `/login` lagi setelah berpindah termasuk masalah yang paling sering diperbaiki proyek semacam ini.

**Folder terpisah** adalah cara yang [dijelaskan dalam dokumentasi Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Semua akun tetap login, dan Anda bisa menjalankan sesi kerja dan sesi pribadi berdampingan. Setiap login tetap berada di foldernya sendiri, dan Claude Code memperbaruinya seperti biasa. Konsekuensinya, setiap folder dimulai dengan pengaturan, server MCP, dan riwayatnya sendiri, kecuali ada alat yang membagikannya.

## Perbandingan alat

Diambil dari dokumentasi dan kode sumber setiap proyek pada 2026-10-20 (clausona: v0.12.0-beta). "Tidak didokumentasikan" berarti proyeknya tidak menyebutkan apa-apa, bukan berarti fiturnya tidak ada.

| Alat | Pendekatan | Beberapa akun sekaligus | Penggunaan 5 jam dan mingguan | Saat batas tercapai | Platform |
| --- | --- | --- | --- | --- | --- |
| ccam | Folder terpisah | Ya | Ya, `ccam usage` | Notifikasi di sesi; `ccam next --auto --continue` atau `/ccam:switch` memindahkan percakapan ke akun dengan sisa kuota terbanyak, dengan atau tanpa riwayat bersama; `auto_switch` opsional (Linux, macOS) memindahkannya sendiri; `ccam --fallback` menjalankan ulang tugas `-p`; `ccam pick` menyebar worker ke beberapa akun | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Menukar login; folder terpisah dengan `cswap run` | Ya, dengan `cswap run` | Ya | `cswap auto` menukar login saat ambang tercapai; sesi yang berjalan terus berlanjut | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Folder terpisah | Ya | Sebagian | Kumpulan akun (pool) meneruskan permintaan ke akun berikutnya lewat proxy lokal | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Folder terpisah | Ya | Ya | Rute memilih akun yang masih punya kuota sebelum setiap proses, bisa menunggu reset, dan memberi setiap worker akun yang berbeda | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Menukar login; folder terpisah dengan `clauth start` | Ya, dengan `clauth start` | Ya | Berpindah mengikuti rantai akun cadangan | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Menukar login, atau profil terisolasi | Ya, dengan profil terisolasi | Ya | `caam run` mencoba ulang perintah non-interaktif di akun lain | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Menukar login dan membungkus `claude` | Tidak, satu akun aktif | Ya | Menukar login dan melanjutkan percakapan yang sama | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Menukar login | Tidak | Ya | Perpindahan opsional saat ambang tercapai | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Menukar login | Tidak | Ya | Perpindahan opsional pada 100% | macOS |

ccswap adalah fork claude-swap yang juga mengelola login Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile), dan [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) juga memberi setiap akun folder sendiri. Beberapa alat ini juga menangani agen coding lain, seperti Codex atau Gemini.

## Cara alat-alat ini dibuat

| Alat | Bahasa | Selama Claude Code berjalan | Menyalin login antartempat | Yang bisa dibagikan antarakun |
| --- | --- | --- | --- | --- |
| ccam | Go, satu biner statis | Secara default tidak ada: ccam menggantikan dirinya dengan `claude` (di Windows, yang tidak memungkinkan hal itu, ccam menunggu Claude Code keluar); jika `relay` atau `auto_switch` aktif, ccam tetap berjalan di samping sesi interaktif | Tidak | Grup: setiap grup menyebutkan item yang dibagikannya dan akun anggotanya; satu akun bisa masuk ke beberapa grup |
| claude-swap | Python 3.12+, diinstal dengan uv atau pipx | Tidak ada dengan `cswap run`; `cswap auto` dan aplikasi menu bar tetap berjalan | Ya, saat menukar login | Dengan `cswap run`: pengaturan, `CLAUDE.md`, dan ekstensi sekaligus, riwayat opsional; server MCP disalin di setiap peluncuran |
| CCS | Node.js 18+ atau Bun | CCS tetap menjadi proses induk; pool menambahkan proxy lokal | Tidak untuk folder akunnya; pool menyimpan login sendiri | Bersama atau lokal per akun, riwayat dalam grup konteks; server MCP disalin |
| clausona | TypeScript, Node.js 20+ | `claude` biasa berjalan lewat fungsi shell; `clausona run` mempertahankan Node sebagai proses induk; ada proses Node di latar belakang setiap kali Claude Code keluar | Tidak, tetapi clausona memperbarui sendiri token akun yang sedang menganggur untuk membaca penggunaannya | Semuanya kecuali file per akun, dari satu akun utama; riwayat opsional; server yang ditambahkan dengan `claude mcp add` tidak dibagikan |
| clauth | Rust | clauth tetap menjadi proses induk | Ya, saat menukar login | Seluruh `~/.claude`, atau tidak sama sekali |
| CAAM | Go | Tergantung mode; daemon opsional | Ya, dalam mode vault | Ditentukan oleh mode; server MCP disalin di setiap peluncuran |
| cux | Go | Wrapper tetap membungkus `claude` | Ya | Semuanya: satu folder |
| CCSwitcher, Claude Switcher | Aplikasi macOS (Swift, Python) | Aplikasi menu bar | Ya | Semuanya: satu folder |

## Keunggulan ccam

### Login tetap di tempat Claude Code menyimpannya

ccam tidak pernah menyalin login Claude dari satu tempat ke tempat lain. Login setiap akun tetap berada di foldernya sendiri, atau di macOS, di item Rantai Kunci (Keychain) milik folder itu, dan yang memperbaruinya adalah Claude Code. Tidak ada salinan tersimpan yang bisa tidak sinkron. `~/.claude` yang sudah ada dan didaftarkan dengan `ccam import` tetap memakai item Rantai Kunci yang dipakai `claude` biasa, jadi akun itu tetap login, dijalankan dengan cara mana pun.

ccam memperbarui token yang kedaluwarsa hanya di dasbor dan dengan `ccam usage --refresh`. Untuk login di Rantai Kunci macOS, ccam menjalankan Claude Code sebentar dan meminta Claude Code memperbarui token. Login lain diperbarui ccam sendiri: ccam memegang lock lebih dulu, lalu menolak selama akun itu sedang berjalan, bagaimanapun Claude Code dijalankan (termasuk sesi latar belakang dan daemon-nya), dan selama Claude Code sendiri sedang memperbarui login tersebut. Dengan begitu, ccam tidak pernah mengganti token yang sedang dipakai sesi aktif.

### Secara default, tidak ada yang berjalan di antara Anda dan Claude Code

ccam membaca satu file, memeriksa tautannya, lalu menggantikan dirinya dengan `claude` (`exec`). Secara default, selama Anda bekerja tidak ada proses ccam, wrapper, proxy, atau daemon: input standar, sinyal, dan kode keluar sepenuhnya milik Claude Code, dan permintaannya langsung dikirim ke Anthropic. Windows tidak bisa mengganti sebuah proses, jadi di sana ccam menjalankan Claude Code dengan konsol yang sama dan menunggu kode keluarnya, tanpa melakukan hal lain. Jika `relay = true` atau `auto_switch = true`, ccam tetap berjalan dengan cara yang sama di samping sesi interaktif, agar bisa melanjutkan percakapan di akun lain; permintaan Claude Code tetap langsung dikirim ke Anthropic.

Menjalankan akun dengan cara ini menambah sekitar 4 ms, di bawah 6 ms pada persentil ke-95, dengan memori puncak 8 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) dengan hyperfine, 300 kali percobaan). Di laptop yang sama, memulai interpreter Python saja butuh 13 ms dan Node.js 31 ms, sebelum program apa pun mulai bekerja.

### Grup menentukan apa yang dibagikan

Server MCP, `settings.json`, `CLAUDE.md`, ekstensi (agen, perintah, skill, plugin), dan riwayat percakapan adalah lima item yang terpisah. Grup menyebutkan item yang dibagikannya dan akun anggotanya. Jadi, dua akun kerja bisa berbagi riwayat di grup `work`, sementara akun pribadi tetap menyimpan riwayatnya sendiri, dan ketiganya berbagi server MCP yang sama lewat `default`. `ccam group set work --add memory` memperbarui semua akun di grup itu dalam satu rencana. [Dasbor](/features/dashboard) melakukan hal yang sama dengan kotak centang, dan menampilkan item yang sudah didapat sebuah akun dari grup lain dalam warna abu-abu.

- Server MCP diteruskan dengan `--mcp-config` saat peluncuran, jadi secara default peluncuran tidak pernah menyentuh `.claude.json`, file yang ditulis ulang Claude Code selama berjalan. ccam hanya menulis ke sana pada langkah yang menyebutkannya dengan jelas, dengan memegang lock Claude Code dan menyimpan cadangan: untuk Remote Control setelah bertanya, saat akun keluar dari atau kembali ke berbagi MCP, dan untuk `ccam mcp import`. `ccam mcp add` cukup menambahkan server sekali untuk seluruh grup.
- Item lainnya berupa tautan ke folder grup, jadi perubahan di satu akun langsung terlihat di akun lainnya. Tidak ada yang disalin saat peluncuran.
- Login, `.claude.json`, dan data runtime tidak pernah dibagikan.

### Setiap perubahan ditampilkan dulu dan dicadangkan

`ccam group` dan `ccam migrate` menampilkan rencana dan bertanya dulu sebelum memindahkan apa pun. Jika sebuah file berbeda antara akun dan grupnya, Anda yang memilih: pertahankan milik grup, pakai milik Anda, atau gabungkan JSON-nya. Di dalam folder, salinan grup yang dipertahankan, dan rencananya menyebutkan file yang berbeda. File asli dipindahkan ke `.ccam-backup/<time>/`, akun yang dihapus di-logout dan foldernya masuk ke folder sampah, dan file diganti dengan satu operasi rename, sehingga penulisan yang terputus tetap menyisakan file lama. `--dry-run` menunjukkan apa yang akan dilakukan peluncuran, berbagi, migrasi, pintasan, pembaruan, dan perbaikan. `ccam doctor --fix` memperbaiki tautan dan izin yang rusak.

### Percakapan yang sama di akun berikutnya

`ccam next --auto --continue` menanyakan penggunaan semua akun sekaligus, membuka akun dengan sisa kuota terbanyak, lalu melanjutkan percakapannya. Jika riwayat dibagikan, percakapannya tetap sama; jika tidak, Claude Code menyalinnya ke akun baru (`--resume <file> --fork-session`), dan ccam memberi tahu berapa token yang harus dibaca ulang untuk balasan pertama.

Saat sesi terhenti karena batas, hook plugin ccam menampilkan notifikasi, dan `/ccam:switch` meneruskan percakapan ke akun lain. Secara default, Andalah yang menentukan kapan berpindah. Jika `auto_switch` aktif (Linux, macOS), ccam memindahkan sesi itu sendiri, tetapi hanya setelah Claude Code menghentikannya karena batas, dan hanya ke akun yang sejenis dengan akun yang ditinggalkan: kursi lain dari organisasi yang sama, atau paket pribadi lain ([detail](/features/auto-switch)).

Tidak ada yang memantau penggunaan Anda di latar belakang, dan secara default pilihan otomatis tidak pernah memindahkan pekerjaan keluar dari atau masuk ke organisasi Team atau Enterprise, jadi percakapan kantor tidak akan masuk ke akun pribadi secara tidak sengaja. Status line menyarankan perintah itu begitu sebuah akun mencapai 90%.

Skrip tidak bisa menunggu Anda, jadi `ccam --fallback work -p "…"` yang berpindah akun untuknya: saat akun mencapai batasnya, perintah yang sama dijalankan lagi sebagai akun dengan sisa kuota terbanyak, dan hanya output dari proses yang selesai yang dicetak. Kegagalan yang bukan karena batas penggunaan diteruskan apa adanya. Untuk worker paralel, `ccam pick` memberi setiap worker akun berbeda yang masih punya sisa kuota, dan keduanya keluar dengan kode 75 jika semua akun sudah kehabisan kuota.

### Akun yang tepat di setiap folder

`ccam folder work ~/code/company` membuat setiap peluncuran tanpa nama akun di dalam folder itu memakai `work`, sementara proyek Anda yang lain tetap memakai akun default. Pengaturan ini disimpan di `config.toml` yang sama yang dibaca setiap peluncuran, jadi tidak menambah waktu sedikit pun.

### Satu biner, unduhan yang terverifikasi

ccam adalah biner statis berukuran sekitar 10 MB tanpa runtime yang perlu diinstal, untuk Linux, macOS, dan Windows. Skrip instalasi (`install.sh`, `install.ps1`) dan `ccam update` mencocokkan setiap unduhan dengan checksum SHA-256 rilisnya, dan ccam tidak pernah memperbarui diri tanpa bertanya. ccam tidak punya telemetri: satu-satunya permintaan yang dikirimnya adalah pengecekan penggunaan akun Anda ke Anthropic, secara paralel dengan batas waktu 3 detik dan cache 60 detik, pengecekan rilis baru di GitHub oleh dasbor saat dibuka, dan unduhan yang Anda minta. Dengan `usage_source = "claude"`, pengecekan penggunaan pun dilakukan lewat Claude Code, dan ccam tidak mengirim token apa pun.

## Kelebihan alat lain

- claude-swap, clauth, cux, CAAM, dan CCSwitcher bisa memindahkan sendiri sesi interaktif yang sedang berjalan saat sebuah akun melewati ambang penggunaan. ccam memindahkan proses `-p` dengan `--fallback`, dan hanya memindahkan sendiri sesi interaktif jika `auto_switch` aktif (Linux, macOS), itu pun hanya setelah Claude Code menghentikannya karena batas. Jika tidak, Anda sendiri yang memindahkannya, dibantu notifikasi saat batas tercapai dan `/ccam:switch`.
- Di Windows tanpa Mode Pengembang, ccam bisa membagikan folder tetapi tidak bisa membagikan file tunggal seperti `settings.json` (dalam keadaan ini, `ccam add` yang pertama hanya membagikan server MCP dan ekstensi); claude-swap dan CCS menyalin file seperti itu di sana.
- CCSwitcher, Claude Switcher, dan claude-swap menampilkan penggunaan di menu bar macOS.
- CCS, clausona, CAAM, clauth, ccswap, dan Claude Switcher juga mengelola Codex dan agen coding lainnya.
- clausona juga bisa menyalakan dan mematikan ekstensi per akun (`ccam ext` di ccam hanya menampilkannya), menghitung sendiri biaya token lokal (ccam menyerahkan hal itu ke [ccusage](https://ccusage.com): `ccam ccusage`), dan menyertakan plugin Claude Code yang menjalankan sekumpulan worker di tmux dan terminal lain.
- CAAM, CCSwitcher, dan Claude Switcher bisa diinstal dengan Homebrew, dan clauth serta CAAM menandatangani checksum rilisnya. ccam diinstal dengan skripnya sendiri, paket `.deb`, atau `go install`, dan memeriksa checksum tanpa tanda tangan.

## Mana yang cocok?

Pilih alat penukar login jika Anda hanya memakai satu akun pada satu waktu, atau jika Anda ingin sesi yang sedang berjalan berpindah akun tanpa dimulai ulang, bahkan sebelum mencapai batas. Pilih ccam jika Anda ingin beberapa akun berjalan berdampingan, satu penyiapan bersama, percakapan yang sama di akun berikutnya, dan, secara default, tidak ada apa pun yang ikut berjalan di samping Claude Code, di Linux, macOS, atau Windows. Jika tidak ada yang perlu dibagikan, [alias shell biasa](/compare/aliases) sudah cukup.

Boleh tidaknya Anda memakai lebih dari satu akun bergantung pada ketentuan yang berlaku untuk masing-masing akun. Baca ketentuan itu sebelum mulai.

**Kursi Team dan Enterprise.** Pemilihan akun otomatis (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, tombol `n` di dasbor, dan [`auto_switch`](/features/auto-switch) jika Anda mengaktifkannya) juga berpindah antarkursi dalam organisasi Claude Team atau Enterprise yang sama, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.
