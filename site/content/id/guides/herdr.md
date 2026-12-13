---
title: "Memakai herdr dengan ccam"
description: "Lihat akun ccam yang dipakai setiap panel herdr, dan buka kembali percakapan panel dengan akun yang sama setelah herdr dimulai ulang, lewat plugin ccam-herdr."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr) adalah multiplexer terminal untuk agen coding. Jika Anda menjalankan Claude Code di beberapa panel herdr, masing-masing sebagai akun ccam yang berbeda, ada dua hal yang bermasalah tanpa bantuan. Sidebar menampilkan setiap panel sebagai `claude`, jadi Anda tidak bisa tahu akun mana yang dipakai sebuah panel. Lalu, saat herdr dimulai ulang dan integrasi Claude Code-nya terpasang, herdr membuka kembali setiap panel dengan perintah `claude --resume <id>` biasa. Perintah itu memakai `~/.claude`, bukan folder akun, sehingga percakapan tidak ditemukan atau terbuka di akun yang salah.

Plugin `ccam-herdr` memperbaiki keduanya. Plugin ini memberi tahu herdr akun yang dipakai setiap panel (sidebar menampilkan `claude · work`) dan perintah yang membuka kembali percakapan sebagai akun itu.

## Menyiapkannya

Anda butuh herdr 0.9.2 atau yang lebih baru, yang menerima perintah pemulihan dari program, dan rilis ccam yang menyertakan `ccam hook herdr` (0.20.0 atau yang lebih baru). Jalankan `ccam update` untuk mendapatkan ccam terbaru, lalu instal plugin di dalam Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Plugin menambahkan hook untuk `SessionStart` dan `Stop` yang menjalankan `ccam hook herdr`, jadi `ccam` harus ada di `PATH` yang dilihat Claude Code. Instal sekali saja: akun yang berbagi ekstensi lewat grup, seperti grup `default`, semuanya memuat plugin ini, dan `ccam ext` menampilkan akun mana saja yang memuatnya ([plugin Claude Code](/docs/install#claude-code-plugin)). Tidak ada hal lain yang berubah: tidak ada pengaturan untuk mengaktifkannya, dan sesi yang tidak berada di panel herdr tidak terpengaruh.

## Memulai sesi di panel

Jalankan ccam di panel herdr seperti biasa:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` memulai Claude Code dengan akun `work`. `ccam "$(ccam pick)"` memulainya dengan akun yang sisa kuotanya terbanyak, jadi panel yang dibuka satu per satu tersebar ke semua akun Anda ([Memilih akun untuk skrip](/features/pick)). Dalam beberapa detik, nama panel di sidebar herdr berubah dari `claude` menjadi `claude · work`, teks yang sama dengan yang ccam tampilkan di judul terminal. herdr menghapus nama itu saat Claude Code keluar.

## Yang dikembalikan saat pemulihan

Setelah sebuah giliran selesai, herdr tahu cara membuka kembali panel. Saat Anda memulai ulang herdr, herdr menjalankan perintah ini di folder panel, yaitu folder tempat percakapan itu berada:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Percakapan terbuka sebagai `work`, dan sesi kembali seperti sebelumnya:

- **Mode izin dan effort.** Mode yang dipakai sesi saat giliran selesai, termasuk mode yang Anda ubah dengan Shift+Tab, dan tingkat effort sesi. `default` juga ditulis eksplisit, jadi pengaturan `permissions.defaultMode` akun tidak membuat sesi yang dipulihkan memakai mode lain.
- **Flag awal yang tidak dikembalikan oleh `--resume`.** Flag yang Anda berikan saat memulai sesi, seperti `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir`, serta flag untuk alat dan prompt sistem. Prompt, `--worktree`, dan flag yang memilih percakapan tidak disertakan. Server MCP bersama tidak butuh flag di perintah, karena `ccam run` menambahkannya lagi.
- **Mode bypass hanya jika sesi memang bisa memasukinya.** Mode ini kembali jika sesi dimulai dalam mode `bypassPermissions` (`--dangerously-skip-permissions` atau `--permission-mode bypassPermissions`) atau dengan `--allow-dangerously-skip-permissions`. Sesi yang dimulai tanpa itu dipulihkan tanpa bypass, apa pun isi file percakapannya. ccam membaca ini dari flag awal proses Claude Code itu sendiri, bukan dari input hook, variabel lingkungan hook, atau file percakapan, karena perintah yang berjalan di dalam sesi bisa memalsukan atau mengubahnya.
- **Di Windows yang dikembalikan lebih sedikit.** ccam tidak bisa membaca flag awal proses lain di sana, jadi perintahnya memuat mode izin dan effort, tetapi tanpa flag awal dan tidak pernah memuat bypass.

ccam menyusun perintah dengan cara yang sama seperti untuk perpindahan ke akun lain (`relay`, `auto_switch`), jadi pemulihan dan perpindahan memperlakukan flag yang sama dengan cara yang sama. Jika sebuah flag melanggar batas herdr untuk perintah pemulihan (karakter `'` di prompt sistem, atau lebih dari 64 argumen), perintah hanya menyimpan mode izin dan effort.

## Keterbatasan

- **Sebelum giliran pertama selesai.** Claude Code menulis file percakapan setelah prompt pertama Anda, dan percakapan yang belum ada tidak bisa dilanjutkan. Jika herdr dimulai ulang sebelum itu, panel tidak dipulihkan. Nama di sidebar sudah muncul sejak awal.
- **Tepat setelah `/clear`.** Sesi baru belum punya file percakapan, jadi herdr menyimpan perintah percakapan sebelum `/clear` sampai giliran berikutnya selesai. Jika herdr dimulai ulang di antaranya, yang terbuka adalah percakapan lama.
- **Panel tempat Claude Code sebelumnya sudah keluar.** herdr mungkin membuang nama sidebar yang dikirim saat sesi baru dimulai di panel seperti itu. Nama baru tampil setelah giliran pertama selesai.
- **Sesi yang dibuka dengan `--resume` atau `--continue`.** ccam mengirim perintah itu di awal, tetapi herdr mungkin belum mengenali Claude Code dan menolaknya. Akhir giliran pertama mengirimnya lagi. Jika herdr dimulai ulang sebelum itu, panel tidak dipulihkan.
- **Sesi `claude -w`.** Claude Code menyimpan percakapan di bawah worktree, dan herdr menjalankan perintah pemulihan di folder panel, jadi `--resume` mungkin tidak menemukannya. Flag `--worktree` tidak ikut dibawa.
- **herdr yang lebih lama.** Sebelum 0.9.2, herdr mengabaikan perintah pemulihan.

Poin-poin ini mengikuti dokumentasi dan kode sumber herdr 0.9.5. herdr bisa mengubah cara menerima laporan.

## Integrasi herdr untuk Claude Code

Dengan ccam Anda tidak butuh `herdr integration install claude`, dan sebaiknya tidak dijalankan. Keduanya akan membuka kembali panel, dengan perintah ccam lebih dulu. Tetapi panel yang belum dilaporkan ccam, misalnya panel yang masih menunggu giliran pertamanya selesai, akan kembali ke `claude --resume` bawaan herdr, yang memakai `~/.claude`, mungkin sebagai akun yang salah.

`herdr agent start --kind claude` mengetik `claude` di shell panel, jadi tidak lewat ccam: panel itu tidak punya akun, nama sidebar, maupun perintah pemulihan dari ccam. Sebagai gantinya, buka panel lalu jalankan `ccam <name>` di shell panel itu. Untuk menyerahkan tugas ke akun lain di sebuah panel, pakai `ccam agent --pane` ([di bawah](#agents-on-other-accounts-in-a-pane)).

## Agen di akun lain dalam sebuah panel

Dari sesi Claude Code di panel herdr, `ccam agent --pane "<task>"` menjalankan tugas sebagai Claude Code interaktif di panel baru di samping panel Anda, sebagai salah satu akun Anda, termasuk akun sesi itu sendiri. Sidebar menamai panel itu `claude · <account> · agent`, Anda menjawab prompt izin agen di panel itu, dan herdr menampilkan notifikasi saat agen menunggu Anda. Untuk ini cukup herdr dan ccam, tanpa plugin `ccam-herdr`. ccam tidak memberi herdr perintah pemulihan untuk panel ini: setelah herdr dimulai ulang, `ccam agent --pane --resume <id>` melanjutkan percakapan. [Di herdr](/features/agent#in-herdr) menjelaskan cara kerjanya.

## Yang dilakukan ccam

`ccam hook herdr` berjalan saat sesi dimulai dan di akhir setiap giliran:

1. Memeriksa apakah hook berjalan di panel herdr (`HERDR_ENV=1`, `HERDR_PANE_ID`, dan `HERDR_BIN_PATH` terisi). Di luar herdr, hook berhenti sebelum membaca apa pun.
2. Berhenti untuk sesi tanpa pengawasan (`claude -p`, sesi latar belakang), untuk worker `ccam agent` (`ccam agent --pane` mengatur sendiri nama sidebar panelnya), untuk giliran subagen, dan untuk sesi yang tidak dimulai oleh ccam.
3. Melaporkan nama panel ke herdr: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Jika file percakapan ada dan milik akun itu, menyusun perintah pemulihan dari mode izin sesi, tingkat effort-nya, dan flag awal proses Claude Code, lalu melaporkannya: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Hook ini hanya berbicara dengan herdr lewat program `herdr`, memberi setiap panggilan 2 detik, mengabaikan kegagalan apa pun, dan tidak pernah mencetak apa pun, jadi herdr yang tidak ada atau lambat tidak pernah muncul sebagai galat hook. Hook hanya mengatur nama dan perintah pemulihan. Status agen yang ditampilkan herdr (working, idle, blocked) tetap milik herdr sendiri, berdasarkan layar. Saat herdr melihat Claude Code keluar, keduanya dihapus. herdr menerima laporan yang sama lagi tanpa mengubah apa pun, jadi mengulangnya di setiap giliran tidak berbahaya, dan begitulah laporan yang ditolak mendapat kesempatan lagi.

## Masalah dan solusinya

### Galat hook muncul di setiap awal sesi dan akhir giliran

Plugin lebih baru daripada ccam Anda, yang belum mengenal `ccam hook herdr` (`ccam hook --help` menampilkan hook yang dimiliki ccam Anda). Jalankan `ccam update`.

### Sidebar masih menampilkan `claude`

Periksa bahwa `echo $HERDR_ENV` mencetak `1` di panel, bahwa Anda memulai sesi dengan `ccam <name>` (`claude` biasa bukan milik ccam), dan bahwa akun memuat plugin: `ccam ext` mencantumkannya. Di panel tempat Claude Code sebelumnya sudah keluar, nama muncul saat giliran pertama selesai ([Keterbatasan](#limits)).

### Setelah dimulai ulang, panel terbuka sebagai akun yang salah, atau tidak terbuka sama sekali

Percakapan belum punya giliran yang selesai, atau herdr lebih lama dari 0.9.2, atau integrasi Claude Code bawaan herdr membuka kembali panel yang belum dilaporkan ccam ([di atas](#the-herdr-integration-for-claude-code)). Untuk melanjutkan secara manual, jalankan `ccam work --resume` di folder panel.

### Sesi yang dipulihkan kehilangan sebuah flag

Perintah memuat flag yang dipakai saat proses Claude Code dimulai. Flag yang Anda atur kemudian, misalnya dengan `/add-dir`, tidak termasuk. Perintah yang melanggar aturan herdr (lihat [Yang dikembalikan saat pemulihan](#what-a-restore-brings-back)) hanya menyimpan mode izin dan effort.

## Terkait

- [Berpindah akun](/features/launch)
- [Subagen di akun lain: di herdr](/features/agent#in-herdr)
- [Memilih akun untuk skrip](/features/pick)
- [Melanjutkan saat batas tercapai](/features/next)
- [Instal ccam](/docs/install)
