---
title: "Pertanyaan yang sering diajukan"
metaTitle: "FAQ ccam: beberapa akun Claude Code"
description: "Jawaban seputar ccam, akun Claude Code, batas penggunaan, berbagi antarakun, privasi, dan sistem yang didukung."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## Apakah ccam alat resmi dari Anthropic?

Bukan. ccam adalah proyek open source tidak resmi, tidak berafiliasi dengan Anthropic, dan tidak didukung Anthropic. ccam memakai pengaturan `CLAUDE_CONFIG_DIR` yang [didokumentasikan Claude Code](https://code.claude.com/docs/en/env-vars) untuk menjalankan beberapa akun berdampingan.

## Apakah saya boleh memakai beberapa akun Claude Code?

Itu bergantung pada ketentuan setiap akun dan, untuk akun kerja, kebijakan organisasi Anda: [Ketentuan Konsumen](https://www.anthropic.com/legal/consumer-terms) Anthropic untuk Pro dan Max, [Ketentuan Komersial](https://www.anthropic.com/legal/commercial-terms) untuk Team dan Enterprise, serta [Kebijakan Penggunaan](https://www.anthropic.com/legal/aup) untuk semuanya. Periksa ketentuan itu sebelum memakai beberapa akun. ccam tidak menaikkan, menggabungkan, atau menyembunyikan batas sebuah akun, dan setiap akun tetap berhenti di batasnya sendiri. ccam memindahkan pekerjaan ke akun Anda yang lain saat Anda memintanya, atau dengan sendirinya saat batas tercapai jika Anda mengaktifkan [`auto_switch`](/features/auto-switch) (Linux dan macOS). Pastikan dulu hal itu diizinkan untuk akun Anda sebelum memakainya; keputusannya ada di tangan Anda.

**Kursi Team dan Enterprise.** Pemilihan akun otomatis (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), tombol `n` di dasbor, dan [`auto_switch`](/features/auto-switch) jika Anda mengaktifkannya) juga berpindah antarkursi dalam organisasi Claude Team atau Enterprise yang sama. Pusat bantuan Anthropic menyebutkan "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (setiap kursi pada paket Team diberikan kepada satu orang tertentu, dan hanya orang itu yang boleh memakainya) dan "Users can't route their work through another user's account to use that user's remaining usage" (pengguna tidak boleh menyalurkan pekerjaannya lewat akun pengguna lain untuk memakai sisa penggunaan pengguna itu) ([paket Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); hal yang sama berlaku untuk [paket Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Karena itu, memakai pemilihan otomatis antarkursi bisa melanggar ketentuan Anthropic. Mau memakainya di sana atau tidak, itu keputusan Anda: tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya. Untuk paket pribadi (Pro, Max), lihat paragraf di atas.

## Apakah ccam mengakali batas penggunaan?

Tidak sampai melewati batas akun mana pun: setiap akun tetap punya batasnya sendiri dan berhenti di sana, dan ccam tidak menaikkan, menggabungkan, atau menyembunyikannya. ccam menampilkan batas itu dan memungkinkan Anda melanjutkan di akun Anda yang lain saat satu akun kehabisan kuota; jika `auto_switch` aktif, ccam melakukannya sendiri (lihat pertanyaan berikutnya). Di antara kursi dalam satu organisasi Team atau Enterprise, melanjutkan di kursi lain berarti memakai sisa penggunaan kursi itu, padahal pusat bantuan Anthropic melarangnya untuk kursi milik pengguna lain (lihat Kursi Team dan Enterprise di atas).

## Bisakah ccam berganti akun sendiri saat sesi mencapai batasnya?

Hanya jika Anda mengaktifkannya. Dengan `auto_switch = true` di bagian atas `~/.config/ccam/config.toml` (Linux dan macOS; nonaktif secara default dan masih eksperimental), saat Claude Code menghentikan sesi interaktif (yang dimulai ccam) karena batas 5 jam, mingguan, Opus, Sonnet, atau Fable, ccam mengakhiri sesi itu dan melanjutkan percakapannya di akun lain milik Anda yang masih punya sisa kuota: kursi lain dari organisasi Team atau Enterprise yang sama, atau paket pribadi lain (Pro, Max). ccam tidak pernah berpindah sebelum batas tercapai, tidak pernah memantau penggunaan Anda di latar belakang, dan tidak pernah memindahkan pekerjaan keluar dari atau masuk ke organisasi Team atau Enterprise.

Pada kursi, fitur ini memindahkan pekerjaan Anda dari satu kursi ke kursi lain, dan hal ini bisa melanggar ketentuan Anthropic (lihat Kursi Team dan Enterprise di atas). Untuk paket pribadi, ketentuan Anthropic tidak mengaturnya dengan jelas: Ketentuan Konsumen melarang mengakses Layanan "through automated or non-human means" (melalui cara otomatis atau non-manusia) kecuali Anthropic secara tegas mengizinkannya, sementara setiap perpindahan mengirim satu pesan atas nama Anda. Mengaktifkannya atau tidak, itu keputusan Anda.

[`auto_switch`](/features/auto-switch) merinci semua syaratnya dan biaya setiap perpindahan.

## Bagaimana cara memakai dua akun Claude Code di satu komputer?

Beri setiap akun folder konfigurasinya sendiri dengan `CLAUDE_CONFIG_DIR`. ccam mengerjakannya untuk Anda: jalankan `ccam add` untuk setiap akun, lalu mulai keduanya dengan `ccam personal` dan `ccam work`, atau dengan pintasan yang Anda namai sendiri, seperti `ccwork`. [Penyiapan pertama](/docs/quick-start) memandu Anda langkah demi langkah, dan [panduannya](/guides/multiple-claude-code-accounts) juga menunjukkan cara melakukannya secara manual.

## Bagaimana cara melanjutkan percakapan di akun lain?

Jalankan `ccam next --continue` di folder itu: perintah ini membawa percakapan terakhir di folder tersebut ke akun berikutnya (`--auto` untuk akun dengan sisa kuota terbanyak). Di dalam Claude Code, `/ccam:switch` dari [plugin ccam](/docs/install#claude-code-plugin) melakukan hal yang sama untuk sesi yang sedang Anda pakai. Jika kedua akun berbagi riwayat percakapan (`ccam group set default --add history`, atau grup tersendiri: `ccam group add pair --items history --members work,side`), akun baru membuka percakapan yang persis sama; jika tidak, Claude Code menyalinnya ke riwayat akun baru. Tambahkan `--brief` agar akun baru dimulai dari ringkasan singkat, bukan dari seluruh percakapan. Semua opsinya ada di [Melanjutkan saat batas tercapai](/features/next).

## Apakah ccam melihat atau mengirim login saya?

ccam tidak pernah membagikan atau menyalin login Claude Anda antarakun, dan tidak pernah menyalin info masuk server MCP. ccam membaca token akses sebuah akun hanya untuk menanyakan penggunaan akun itu ke endpoint penggunaan Anthropic: untuk `ccam usage`, dasbor, `ccam doctor`, dan pemilihan otomatis (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback`, serta `auto_switch` saat sesi mencapai batasnya). ccam memperbarui token yang kedaluwarsa hanya di dasbor dan dengan `ccam usage --refresh`, dan meminta Claude Code memperbarui login yang ada di Rantai Kunci macOS. Dengan `usage_source = "claude"`, ccam tidak mengirim token ke mana pun, dan membaca login yang tersimpan (file, atau entri Rantai Kunci macOS) hanya untuk mengetahui apakah login itu masih berfungsi. `ccam ext` dan `ccam doctor` membaca nama info masuk MCP sebuah akun, tidak pernah tokennya. ccam tidak punya telemetri. Selain pengecekan penggunaan itu, satu-satunya permintaan yang dikirim ccam atas inisiatif sendiri adalah pengecekan rilis ccam yang lebih baru di GitHub oleh dasbor, dan permintaan itu tidak membawa informasi apa pun tentang Anda atau akun Anda.

## Bagaimana cara login di server jarak jauh?

Jalankan `ccam add` atau `ccam login <name>` di sesi SSH seperti biasa. Claude Code menunggu proses login di server, jadi browser di komputer Anda akan berakhir di halaman `http://localhost:<port>/callback?code=…` yang tidak bisa dimuat. Salin alamat itu dari browser dan tempelkan ke terminal: ccam meneruskannya ke Claude Code di server, yang lalu menyelesaikan login. Alamat itu berisi kode sekali pakai, jadi jangan bagikan kepada siapa pun.

## Di mana akun saya disimpan?

Di `~/.local/share/ccam/profiles/<name>/`, satu folder untuk setiap akun. Di macOS, Claude Code menyimpan login itu sendiri di Rantai Kunci (Keychain), dengan nama yang diturunkan dari folder tersebut. Itulah sebabnya, di macOS, `ccam rename` tetap memakai nama folder yang lama.

## Apa yang terjadi pada ~/.claude yang sudah ada?

Tidak ada, kecuali Anda menjalankan `ccam import` atau `ccam migrate`. Impor mendaftarkan folder itu di tempatnya, jadi `claude` biasa dan `ccam <name>` tetap memakai akun dan pengaturan yang sama. `ccam migrate` menyalin pengaturan, `CLAUDE.md`, ekstensi, dan server MCP-nya ke grup bersama `default`, dan hanya membaca folder itu.

## Sistem apa saja yang didukung ccam?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine, dan lainnya), macOS, serta Windows 10 dan 11, baik secara native maupun di dalam WSL. Di Windows, berbagi file seperti `settings.json` memerlukan Mode Pengembang. Folder bersama tetap berfungsi tanpa mode itu, tetapi `ccam add` yang pertama hanya membuat grup `default` dengan server MCP dan ekstensi ([berbagi di Windows](/features/share#on-windows)).

## Mengapa server MCP hanya muncul di satu akun?

Server yang ditambahkan di dalam sesi dengan `claude mcp add` hanya disimpan untuk akun itu, dan jika tanpa `-s user`, hanya untuk folder saat ini. ccam memberi tahu Anda saat akun itu dijalankan lagi, dan `ccam mcp list` serta `ccam ext` menampilkan server tersebut. Pindahkan server itu ke grup bersama dengan `ccam mcp import <account> <server>`.

## Apakah ccam memperlambat Claude Code?

Menjalankan Claude Code lewat ccam menambah sekitar 4 milidetik, diukur dengan `scripts/perf-check.sh` di laptop. ccam membaca satu file kecil, memeriksa tautan bersama, lalu menggantikan dirinya dengan `claude`, jadi secara default ccam tidak berjalan selama Anda bekerja. Windows tidak bisa mengganti sebuah proses, jadi di sana ccam menjalankan Claude Code dan menunggunya selesai, tanpa melakukan hal lain. Jika `relay` atau `auto_switch` aktif, ccam tetap berjalan dengan cara yang sama di samping setiap sesi interaktif, agar bisa melanjutkan percakapan di akun lain.

## Bagaimana cara memperbarui ccam?

Jalankan `ccam update`. Perintah ini mengunduh rilis terbaru, memeriksa checksum-nya, lalu mengganti file `ccam`; `ccam update --check` hanya memberi tahu apakah ada rilis yang lebih baru. Dasbor juga memberi tahu Anda jika ada rilis baru, dan `U` menginstalnya setelah bertanya; ccam tidak pernah memperbarui dirinya sendiri tanpa diminta. Jika Anda menginstal paket `.deb`, instal `.deb` yang baru dengan apt. Lihat [memperbarui](/docs/install#update).

## Bagaimana cara menghapus instalasi ccam?

Jalankan `ccam uninstall`. Perintah ini menampilkan daftar apa saja yang akan dihapus dan bertanya dulu, lalu menghapus semua akun (setelah di-logout lebih dulu), perintah pintasan, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam`, dan perintah `ccam`. `~/.claude` hasil impor tetap ada, berikut salinan apa yang dibagikannya lewat grup. Lihat [instalasi](/docs/install#uninstall).
