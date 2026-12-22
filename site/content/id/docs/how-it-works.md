---
title: "Cara kerja ccam"
description: "Cara ccam menaruh setiap akun Claude Code di folder sendiri, memulai Claude Code dalam sekitar 4 ms, berbagi file lewat tautan, dan tahu penggunaan semua akun."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam adalah peluncur (launcher). Setiap akun mendapat folder konfigurasi Claude Code sendiri; ccam menjalankan Claude Code dengan folder itu, lalu tidak ikut campur lagi, dan semua hal lain dikerjakan Claude Code seperti biasa. Bagian yang terlibat hanya sedikit, dan dengan mengenalnya Anda bisa memperkirakan apa yang dilakukan ccam: akun mana yang dipakai sebuah perintah, apa saja yang dibagikan antarakun, dari mana angka penggunaan berasal, dan kapan ccam masih berjalan.

## Akun adalah folder

Claude Code menyimpan login, pengaturan, dan riwayat percakapannya di satu folder: `~/.claude` secara default, atau folder lain jika `CLAUDE_CONFIG_DIR` menyebutkannya. Akun ccam adalah folder semacam itu: `~/.local/share/ccam/profiles/<name>/` untuk akun yang dibuat ccam, atau folder yang Anda daftarkan di tempatnya dengan `ccam import`, seperti `~/.claude`. Isi folder ini dirinci di [Memahami CLAUDE_CONFIG_DIR](/guides/claude-config-dir).

Login tetap tersimpan di tempat yang dipilih Claude Code: file `.credentials.json` di dalam folder itu, atau, di macOS, Rantai Kunci (Keychain), dalam entri yang dinamai menurut path folder tersebut. ccam tidak pernah menyalin atau memindahkan login. `~/.config/ccam/config.toml` berisi daftar akun, grup, dan aturan folder, dan hanya file konfigurasi inilah yang dibaca saat peluncuran.

## Menjalankan Claude Code

Setiap peluncuran menempuh langkah yang sama, dari baris perintah sampai ke Claude Code:

<!-- motion:launch -->

1. ccam membaca `config.toml` dan mencari akun menurut nama atau nomornya. Tanpa nama, ccam memakai akun yang ditetapkan untuk folder ini atau akun default ([Cara ccam memilih akun](/docs/account-selection#starting-without-an-account-name)).
2. Lalu ccam mencari file executable `claude`. Path-nya di-cache di `~/.local/state/ccam/claude-path` bersama waktu modifikasi file itu dan hash nilai `PATH`, jadi `PATH` baru ditelusuri lagi jika salah satunya berubah. `claude_bin` di `config.toml` menunjuk path pilihan Anda sendiri (`~/` diganti dengan folder home); jika path itu bukan file executable, peluncuran berhenti dengan `claude_bin X is not an executable file. Check claude_bin in config.toml` sebelum ada yang ditulis. Jika `claude` yang ditemukan ternyata ccam sendiri, peluncuran ditolak karena akan berputar tanpa henti.
3. Berikutnya, tautan antara folder akun dan grup-grupnya diperiksa, dengan satu atau dua system call per item. Tautan yang hilang langsung dibuat. Apa pun yang berisiko menghilangkan data menghentikan peluncuran dan mengarahkan Anda ke `ccam doctor --fix`.
4. Server MCP grup ditambahkan sebagai satu argumen `--mcp-config=<path>`, di depan argumen Anda sendiri ([Server MCP bersama](/features/mcp)).
5. Sesi dicatat di `~/.local/state/ccam/locks/profile-<name>/` agar perintah ccam lain tahu akun itu sedang berjalan. ccam juga memperingatkan Anda jika di folder yang sama sedang berjalan sesi lain yang berbagi riwayat percakapan dengan akun ini. Jika catatan itu tidak bisa ditulis, peluncuran tetap berlanjut: `ccam: could not mark the session as running (…); starting Claude Code anyway`. Pemeriksaan apakah sebuah akun sedang berjalan juga membaca catatan milik Claude Code sendiri di folder akun, jadi Claude Code yang dijalankan tanpa ccam pun ikut terlihat: `claude` biasa, IDE, atau sesi latar belakang.
6. Terakhir, ccam mengubah judul terminal menjadi `claude · <name>`, menulis waktu peluncuran ke `~/.local/state/ccam/last-used/<name>`, lalu menggantikan dirinya dengan `claude` melalui `exec`.

Claude Code dimulai dengan `CLAUDE_CONFIG_DIR` berisi folder akun dan `CCAM_PROFILE` berisi nama akun. Jika kedua variabel ini, atau `CCAM_RELAY`, sudah ada di lingkungan yang diwarisi, ccam membuang nilainya. Untuk `~/.claude` yang didaftarkan dengan `ccam import`, di macOS dan Windows ccam juga mengosongkan `CLAUDE_SECURESTORAGE_CONFIG_DIR`, agar akun itu dan `claude` biasa memakai login tersimpan yang sama (di Rantai Kunci atau di Manajer Kredensial).

Karena ccam menggantikan dirinya dengan `claude`, ccam tidak tertinggal di memori. Ketikan, sinyal, dan kode keluar sepenuhnya milik Claude Code, dan argumen sampai ke Claude Code persis seperti yang Anda ketik, tidak pernah lewat string shell. Windows tidak punya `exec`, jadi di sana ccam menjalankan `claude.exe` sebagai proses anak dengan lingkungan, argumen, dan konsol yang sama, menunggunya selesai, lalu keluar dengan kode keluar proses itu. Ctrl+C sampai ke Claude Code langsung dari konsol, jadi ccam mengabaikannya selama menunggu.

Pekerjaan sesudah sesi, misalnya mendeteksi server MCP yang Anda tambahkan dengan `claude mcp add`, dikerjakan pada peluncuran berikutnya.

Pintasan seperti `ccwork` melewati jalur yang sama. ccam mengenali pintasan dari nama yang dipakai untuk menjalankannya, dan `ccam <name>` dari argumen pertamanya; hanya perintah ccam seperti `ccam usage` yang melewati parser perintah ccam secara lengkap:

<!-- motion:launch-route -->

ccam menambah sekitar 4 ms sebelum Claude Code dimulai, dari anggaran 10 ms yang dijaga oleh `scripts/perf-check.sh`. Untuk melihat waktu yang dihabiskan setiap langkah, atur `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Berbagi lewat grup

Grup membagikan item pilihan di antara akun-akunnya lewat satu folder, `~/.local/share/ccam/groups/<group>/`. Di setiap akun, item bersama berupa tautan ke salinan milik grup, jadi perubahan di satu akun langsung terlihat di semua akun lain. Item yang bisa dibagikan adalah server MCP, `settings.json`, `CLAUDE.md` global, ekstensi (agen, perintah, skill, plugin, gaya output, dan aturan), serta riwayat percakapan. Akun pertama Anda membuat grup `default`, yang membagikan semuanya kecuali riwayat percakapan.

File login `.credentials.json` dan `.claude.json` tidak pernah dibagikan: ccam hanya menautkan path dari daftar tetap, dan kedua file ini tidak ada di dalamnya. Sebelum memindahkan apa pun, ccam menampilkan rencana dan menyimpan cadangan file yang digantinya. Penjelasan lengkap tentang grup ada di [Berbagi antarakun](/features/share).

## Asal angka penggunaan

`ccam usage` menanyakan penggunaan semua akun sekaligus ke endpoint penggunaan Anthropic, masing-masing dengan login akun itu sendiri, dan menunggu paling lama 3 detik per akun. Angka yang umurnya kurang dari 60 detik dipakai ulang. Jika sebuah akun tidak menjawab, ccam menampilkan angka terakhir yang disimpannya, termasuk angka yang disimpan status line selama Anda bekerja. Dengan `usage_source = "claude"`, Claude Code sendiri yang mengecek angkanya, dan ccam tidak mengirim token apa pun.

Saat Claude Code menghentikan sesi karena batas penggunaan, plugin ccam mencatat jendela mana yang penuh dan kapan jendela itu di-reset. Sampai saat itu, jendela tersebut dihitung 100% apa pun yang ditunjukkan angka lainnya, supaya ccam tidak terlalu cepat memilih akun itu lagi. Pengecualiannya hanya satu: pengecekan penggunaan yang dilakukan 5 menit atau lebih setelah batas tercapai dan menunjukkan bahwa jendela itu kembali punya sisa kuota. Sumber angka, cache, dan catatan batas dibahas di [Penggunaan semua akun](/features/usage).

## Plugin untuk Claude Code

[Plugin ccam](/docs/install#claude-code-plugin) menghubungkan Claude Code dengan ccam:

- Sebuah hook berjalan saat giliran Claude terhenti karena batas penggunaan. Hook ini menampilkan notifikasi, mencatat batasnya, dan menandai percakapan itu, sehingga `ccam next --continue` melanjutkan tepat percakapan tersebut. Jika [`auto_switch`](/features/auto-switch) aktif, hook ini juga memulai perpindahan ke akun lain.
- `/ccam:switch` menandai percakapan dan mengakhiri giliran, supaya percakapan itu bisa dilanjutkan sebagai akun lain ([Melanjutkan saat batas tercapai](/features/next#inside-claude-code)).
- `/ccam:usage` dan `/ccam:ext` menampilkan penggunaan dan ekstensi semua akun langsung di dalam Claude Code.
- Sebuah skill memberi tahu Claude cara memakai ccam: akun mana yang masih punya sisa kuota, cara menjalankan pekerjaan sebagai akun lain dengan [`ccam agent`](/features/agent), dan kapan pengaturan ccam sebaiknya tidak diubah.

Tanpa plugin, semua fitur lain tetap berfungsi, tetapi dalam sesi interaktif ccam hanya tahu ada batas dari angka penggunaan; `--fallback` dan `ccam agent` tetap membaca batas dari output Claude Code sendiri.

## Kapan ccam tetap berjalan

Secara default, tidak ada bagian ccam yang berjalan selama Anda bekerja, karena ccam sudah menggantikan dirinya dengan Claude Code. ccam tetap berjalan hanya dalam kasus berikut:

- dengan `relay = true` atau `auto_switch = true` (Linux dan macOS), di samping setiap sesi interaktif, agar ccam bisa melanjutkan percakapan sebagai akun lain setelah `/ccam:switch` atau saat batas tercapai ([Relay](/features/next#relay));
- dengan `--fallback`, yang menjalankan `claude -p` sebagai proses anak agar perintah yang sama bisa dijalankan lagi sebagai akun lain ([Jalankan ulang saat batas tercapai](/features/next#run-again-at-the-limit));
- untuk `ccam agent`, yang menjalankan `claude -p` sebagai akun lain dan mencetak balasan Claude;
- di Windows, yang tidak punya `exec`, selama ccam menunggu Claude Code selesai.

## Yang tidak pernah dilakukan ccam

- Tidak pernah berjalan di latar belakang atau memantau penggunaan Anda. `auto_switch` baru bertindak setelah Claude Code menghentikan sesi karena batasnya tercapai.
- Tidak pernah menyalin, membagikan, atau meneruskan login, dan tidak pernah menyalin info masuk server MCP. Token akses yang kedaluwarsa hanya diperbarui di dasbor dan dengan `ccam usage --refresh`, dan itu pun hanya untuk akun yang sedang tidak berjalan. Login di Rantai Kunci macOS diperbarui oleh Claude Code, yang dijalankan ccam sebentar.
- Tidak memindahkan file sebuah akun selama Claude Code sedang berjalan sebagai akun itu: perubahan grup, penggantian nama, dan penghapusan akun ditolak sampai Anda keluar dari sesi tersebut.
- Tidak punya telemetri. Permintaan yang dikirim ccam atas inisiatif sendiri hanyalah pengecekan penggunaan dengan login masing-masing akun dan pengecekan rilis ccam yang lebih baru di GitHub oleh dasbor.

## File yang disimpan ccam

- `~/.config/ccam/config.toml`: akun, grup, aturan folder, dan pengaturan.
- `~/.local/share/ccam/profiles/<name>/`: folder Claude Code setiap akun.
- `~/.local/share/ccam/groups/<group>/`: apa yang dibagikan setiap grup.
- `~/.local/state/ccam/`: cache penggunaan dan catatan batas, waktu peluncuran, penanda sesi, catatan untuk `ccam next --continue`, dan file status lainnya.
- `~/.local/state/ccam/claude-home.json`: apa yang terakhir dilihat ccam di `~/.claude` dan `~/.claude.json`, sehingga dasbor hanya menawarkan apa yang berubah sejak itu.
- `~/.local/bin/<shortcut>`: perintah pintasan, berupa tautan ke ccam.

`XDG_CONFIG_HOME`, `XDG_DATA_HOME`, dan `XDG_STATE_HOME` memindahkan folder-folder ini. Semua file tercantum di [referensi perintah](/docs/commands#files).

## Terkait

- [Cara ccam memilih akun](/docs/account-selection)
- [Berpindah akun](/features/launch)
- [Berbagi antarakun](/features/share)
- [Memahami CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
