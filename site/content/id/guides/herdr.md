---
title: "Memakai herdr dan aplikasi Herdr dengan ccam"
description: "Pakai ccam di herdr atau aplikasi Herdr. Lihat akun tiap panel atau terminal, buka kembali percakapan setelah dimulai ulang, dan serahkan tugas ke akun lain."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) dan aplikasi Herdr sama-sama menampilkan beberapa sesi Claude Code dalam satu layar. ccam bekerja dengan keduanya, sehingga setiap sesi tetap memakai akunnya sendiri. Anda mendapat tiga hal:

- Anda bisa tahu akun mana yang dipakai setiap sesi.
- Setelah dimulai ulang, sesi kembali sebagai akun yang sama, di percakapan yang sama.
- Sebuah sesi bisa menyerahkan tugas ke akun Anda yang lain, di jendela tempat Anda memantaunya bekerja.

Tanpa ccam, semua ini tidak terjadi:

- Setiap sesi hanyalah `claude`, jadi Anda tidak bisa membedakan akunnya.
- Setelah dimulai ulang, herdr membuka kembali sesi dengan `claude --resume` biasa. Perintah itu memakai `~/.claude`, bukan folder akun, sehingga percakapan tidak ditemukan atau terbuka di akun yang salah.
- Setelah dimulai ulang, aplikasi Herdr mengembalikan terminal sebagai shell kosong.
- Tugas yang diserahkan ke akun lain berjalan di tempat yang tidak terlihat.

## Mana yang Anda pakai?

Keduanya adalah dua program yang berbeda.

| | herdr | Aplikasi Herdr |
| --- | --- | --- |
| Apa itu | Multiplexer terminal untuk agen coding. Perintahnya `herdr`. | Aplikasi desktop. Mesinnya herdr-core. Perintahnya `herdr-app` dan `hc`. |
| Claude Code berjalan di | Sebuah panel | Sebuah terminal (satu tab) |
| Anda berada di dalamnya jika | `echo $HERDR_ENV` mencetak `1` | `echo $HC_TERMINAL_ID` mencetak alamat seperti `t1w` |

Jika herdr berjalan di dalam terminal aplikasi Herdr, ccam menganggapnya herdr. Halaman ini menuliskan langkah yang sama satu kali, dan menandai langkah yang berbeda.

Contoh memakai dua akun, `c2` dan `c3`. Pakai nama akun Anda sendiri; `ccam list` menampilkannya.

## Menyiapkannya

Lakukan ini sekali di setiap komputer tempat herdr atau aplikasi Herdr berjalan, sesuai urutan di bawah. Sesi yang tidak berada di herdr atau aplikasi Herdr tidak terpengaruh, dan tidak ada pengaturan yang perlu diaktifkan.

### Memeriksa versi

Jalankan ini di shell:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 atau yang lebih baru.** 0.20.0 sudah cukup untuk herdr. Aplikasi Herdr butuh 0.21.0. Jalankan `ccam update` untuk mendapatkan ccam terbaru.
- **herdr 0.9.2 atau yang lebih baru.** herdr yang lebih lama mengabaikan perintah pemulihan. `herdr status` menampilkan dua versi: milik klien, dan milik server yang sedang berjalan di bawah `server:`. Yang dihitung adalah versi server. Setelah `herdr update`, keduanya bisa berbeda sampai server dimulai ulang.
- **Aplikasi Herdr.** Panduan ini diuji dengan aplikasi Herdr 0.1.21 dan mesinnya, herdr-core 0.1.23. `hc --version` mencetak versi herdr-core.

Anda hanya perlu baris untuk yang Anda pakai.

### Memastikan panel menemukan ccam

Hook plugin menjalankan `ccam hook herdr`, dan pemulihan menjalankan `ccam run …` di shell baru di panel. Keduanya butuh `ccam` ada di `PATH` shell yang dimulai herdr atau aplikasi Herdr. Buka panel atau terminal baru, lalu jalankan:

```sh
command -v ccam
```

Perintah ini seharusnya mencetak sebuah path, seperti `/home/you/.local/bin/ccam`. Jika tidak mencetak apa pun, tambahkan folder tempat ccam berada ke `PATH` di file startup shell Anda, seperti `~/.zshrc` atau `~/.bashrc`. Skrip instalasi menaruh ccam di `~/.local/bin`, dan `go install` menaruhnya di `~/go/bin`. Lalu buka panel baru: panel yang sudah terbuka masih memakai `PATH` lamanya.

Di aplikasi Herdr, `herdr-core` atau `hc` juga harus ada di `PATH` itu (`command -v hc`). herdr tidak butuh yang lain, karena herdr memberi tahu setiap panel letak `herdr`-nya sendiri.

### Menginstal plugin

Mulai sesi dengan ccam, misalnya `ccam c2`, lalu instal plugin di dalam Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` menampilkan nama akun di sidebar herdr atau di label terminal, dan mengirim perintah pemulihan. Plugin ini menjalankan `ccam hook herdr` saat sesi dimulai dan saat sebuah giliran selesai.
- `ccam` untuk menyerahkan tugas ke akun Anda yang lain di jendela tersendiri ([di bawah](#hand-work-to-your-other-accounts)). Skill-nya memberi tahu Claude Code kapan dan cara melakukannya. Lewati jika Anda hanya ingin nama dan pemulihan.

Instal sekali saja. Akun yang berbagi ekstensi lewat grup, seperti grup `default`, semuanya memuatnya ([plugin Claude Code](/docs/install#claude-code-plugin)). Untuk melihat akun mana saja yang memuatnya, jalankan `ccam ext` di shell:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Nama grup seperti `default` berarti akun memuat plugin dari grup itu, dan `account` berarti dari folder akun itu sendiri. `-` berarti akun tidak memuatnya: mulai akun itu (`ccam c4`) dan instal plugin di sana juga. `(off)` berarti plugin terinstal tetapi dinonaktifkan. Aktifkan di `/plugin` dalam sesi akun tersebut.

Sesi yang sudah berjalan saat Anda menginstal plugin mungkin baru memuatnya setelah dimulai lagi.

### Tidak memakai integrasi Claude Code bawaan herdr

herdr punya integrasi sendiri untuk Claude Code (`herdr integration install claude`). Jangan pakai bersama ccam. Integrasi ini juga membuka kembali panel, jadi keduanya akan mencoba. Perintah ccam didahulukan. Namun panel yang belum dilaporkan ccam, misalnya panel yang masih menunggu giliran pertamanya selesai, kembali ke `claude --resume` bawaan herdr. Perintah itu memakai `~/.claude`, mungkin sebagai akun yang salah.

Integrasi ini adalah hook `SessionStart` yang menjalankan `herdr-agent-state.sh`. herdr menuliskannya ke folder Claude Code milik shell tempat Anda menginstalnya. Dari shell biasa, itu `~/.claude`, yang hanya dibaca oleh `claude` biasa, jadi di sana integrasi ini tidak merugikan sesi ccam. Dari shell di dalam sesi ccam, seperti alat Bash milik Claude Code sendiri, itu folder akun tersebut. `ccam migrate` juga menyalin hook ini bersama `~/.claude/settings.json`. Untuk menemukannya di akun Anda:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Setiap file yang dicetak perintah ini memuat integrasi tersebut. Buka file itu dan hapus entri `SessionStart` yang perintahnya menjalankan `herdr-agent-state.sh`. Jika file itu dibagikan lewat grup, path-nya berupa tautan ke `~/.local/share/ccam/groups/`, dan perubahan berlaku untuk setiap akun di grup itu. Pola ini mencakup akun yang dibuat ccam. Akun yang Anda daftarkan dengan `ccam import` tetap memakai folder yang sudah dimilikinya, yang ditampilkan `ccam list --json`.

### Memulai setiap sesi dengan ccam

Buka panel atau terminal, lalu mulai Claude Code dengan ccam seperti biasa. Di herdr, dengan tombol default, `ctrl+b` lalu `v` atau `-` membagi panel, dan `ctrl+b` lalu `c` membuka tab.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` memulai akun `c2`. `ccam "$(ccam pick)"` memulai akun dengan sisa kuota terbanyak, jadi panel yang dibuka satu per satu tersebar ke semua akun Anda ([Memilih akun untuk skrip](/features/pick)).

Hanya sesi yang dimulai ccam yang punya akun. `claude` biasa bukan milik ccam, dan ccam tidak melakukan apa pun untuknya. Itu termasuk tab Claude di menu + aplikasi Herdr, yang memulai `claude` biasa. Di aplikasi Herdr, jalankan `ccam c2` di terminal, atau buka tab yang memulainya untuk Anda:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Perintah ini membuka tab bernama `c2`, di folder saat ini, yang menjalankan `ccam c2`. Jika Anda meminta Claude Code membukakan Claude Code lain, skill plugin ccam melakukan hal yang sama, jadi sesi barunya punya akun.

Di herdr, jangan memulai Claude Code dengan `herdr agent start --kind claude`. Perintah ini mengetik `claude` biasa di panel, jadi sesi itu tidak punya akun, dan ccam tidak mengatur nama sidebar maupun perintah pemulihan untuknya.

### Memeriksa bahwa semuanya berfungsi

Mulai `ccam c2` di panel atau terminal, kirim satu prompt, lalu tunggu jawabannya.

- **Di herdr,** nama panel di sidebar berubah dari `claude` menjadi `claude · c2`.
- **Di aplikasi Herdr,** jalankan `hc get $HC_TERMINAL_ID` di terminal itu. Ketik `!` lebih dulu untuk menjalankannya dari prompt Claude Code. Output-nya seharusnya memuat `"ccam.account":"c2"` di bawah `labels`. Output itu juga seharusnya memuat `"keep":true`, yang dibutuhkan terminal agar kembali setelah dimulai ulang ([di bawah](#get-the-conversation-back-after-a-restart)).

Untuk mencoba pemulihan di herdr, hentikan servernya dengan `herdr server stop`, lalu jalankan `herdr` lagi. Ini mengakhiri setiap program di setiap panel herdr, jadi lakukan saat tidak ada hal lain yang berjalan di sana. Panel seharusnya terbuka sebagai `ccam run c2 --resume …` di percakapan yang sama. Melepas dengan `ctrl+b` lalu `q` tidak menghentikan apa pun, jadi tidak perlu pemulihan. herdr membuka kembali panel agen kecuali `~/.config/herdr/config.toml` menonaktifkannya:

```toml
[session]
resume_agents_on_restore = false
```

Hapus baris itu jika Anda memilikinya. Aplikasi Herdr memulihkan saat mesinnya atau komputer dimulai ulang berikutnya.

Jika ada yang kurang, lihat [Masalah dan solusinya](#problems-and-fixes).

## Melihat akun yang dipakai sebuah sesi

**Di herdr,** nama panel di sidebar berubah dari `claude` menjadi `claude · c2` dalam beberapa detik. Teksnya sama dengan yang ccam taruh di judul terminal. herdr menghapus nama itu saat Claude Code keluar.

**Di aplikasi Herdr,** terminal mendapat label `ccam.account=c2`. Jalankan ini di terminal untuk melihatnya:

```sh
hc get $HC_TERMINAL_ID
```

Sidebar aplikasi tetap menampilkan nama tab atau judul Claude Code untuk sesi Anda sendiri, karena aplikasi tidak menyediakan tempat bagi program untuk menaruh nama akun di sana. Akunnya tampil di baris pembantu milik agen ([di bawah](#hand-work-to-your-other-accounts)). Jika sesi berlanjut sebagai akun lain, misalnya saat batas penggunaan tercapai, label ikut berubah.

## Mengembalikan percakapan setelah dimulai ulang

Setelah sebuah giliran selesai, ccam memberi tahu herdr atau aplikasi Herdr cara membuka kembali sesi. Saat dimulai ulang, herdr atau aplikasi itu menjalankan perintah ini di folder sesi:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Percakapan terbuka sebagai `c2`, dan Anda kembali ke tempat terakhir Anda berada.

- **Di herdr,** ini terjadi saat herdr dimulai ulang. Setiap panel yang dilaporkan ccam terbuka kembali dengan perintahnya.
- **Di aplikasi Herdr,** ini terjadi saat mesin aplikasi dimulai ulang atau komputer di-boot ulang, dan hanya untuk terminal yang dipertahankan. Terminal yang dipertahankan tetapi tidak dilaporkan ccam terbuka kembali sebagai shell kosong di foldernya. Terminal yang tidak dipertahankan tidak dipulihkan.

Terminal yang Anda buka di jendela aplikasi dipertahankan. Terminal yang dibuka dengan cara lain, misalnya dari aplikasi seluler, mungkin tidak. `hc get $HC_TERMINAL_ID` menunjukkan apakah sebuah terminal dipertahankan, dan perintah ini mengaktifkannya:

```sh
hc keep $HC_TERMINAL_ID
```

### Yang dikembalikan saat pemulihan

Sesi kembali seperti sebelumnya:

- **Mode izin dan effort.** Mode yang dipakai sesi saat giliran selesai, termasuk mode yang Anda ubah dengan Shift+Tab, dan tingkat effort sesi. `default` juga ditulis eksplisit, jadi pengaturan `permissions.defaultMode` akun tidak membuat sesi yang dipulihkan memakai mode lain.
- **Flag awal yang tidak dikembalikan oleh `--resume`.** Flag yang Anda berikan saat memulai sesi, seperti `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir`, serta flag untuk alat dan prompt sistem. Prompt, `--worktree`, dan flag yang memilih percakapan tidak disertakan. Server MCP bersama tidak butuh flag di perintah, karena `ccam run` menambahkannya lagi.
- **`--no-auto-switch`.** Sesi yang Anda mulai dengan opsi ini tetap [di akunnya](/features/auto-switch#keep-one-session-on-its-account) juga setelah dipulihkan.
- **Mode bypass hanya jika sesi memang bisa memasukinya.** Mode ini kembali jika sesi dimulai dalam mode `bypassPermissions` (`--dangerously-skip-permissions` atau `--permission-mode bypassPermissions`) atau dengan `--allow-dangerously-skip-permissions`. Sesi yang dimulai tanpa itu dipulihkan tanpa bypass, apa pun isi file percakapannya. ccam membaca ini dari flag awal proses Claude Code itu sendiri, bukan dari input hook, variabel lingkungan hook, atau file percakapan, karena perintah yang berjalan di dalam sesi bisa memalsukan atau mengubahnya.
- **Di Windows yang dikembalikan lebih sedikit.** ccam tidak bisa membaca flag awal proses lain di sana, jadi perintahnya memuat mode izin dan effort, tetapi tanpa flag awal dan tidak pernah memuat bypass. Aplikasi Herdr di Windows mendapat label tetapi tidak ada pemulihan.

ccam menyusun perintah dengan cara yang sama seperti untuk perpindahan ke akun lain (`relay`, `auto_switch`), jadi pemulihan dan perpindahan memperlakukan flag yang sama dengan cara yang sama. Jika sebuah flag melanggar batas untuk perintah pemulihan (karakter `'` di prompt sistem pada herdr, atau lebih dari 64 argumen di keduanya), perintah hanya menyimpan mode izin, effort, dan `--no-auto-switch`.

## Menyerahkan tugas ke akun Anda yang lain

Dari sesi Claude Code di herdr atau aplikasi Herdr, `ccam agent --pane "<task>"` menjalankan tugas sebagai Claude Code interaktif di jendela tersendiri, sebagai salah satu akun Anda. Akun sesi itu sendiri boleh menjadi akun tersebut. Anda memantaunya bekerja, menjawab prompt izinnya, dan jawabannya kembali ke sesi Anda.

Anda jarang perlu mengetik perintah ini sendiri. Dengan plugin `ccam` terpasang, minta saja ke Claude Code dengan kata-kata biasa, misalnya "review perubahan ini di salah satu akun saya yang lain, dan biarkan saya melihatnya bekerja". Skill plugin itu membuat Claude Code memulai agen dengan `--pane`, baik di herdr maupun di aplikasi Herdr. `/ccam:agent-driven-development` melakukannya untuk setiap tugas dalam sebuah rencana. Plugin `ccam-herdr` tidak diperlukan untuk ini.

**Di herdr,** agen terbuka di panel baru di samping panel Anda, tanpa merebut fokus. Sidebar menamainya `claude · c3 · agent`. herdr menampilkan notifikasi saat agen menunggu Anda. Panel tetap terbuka setelah agen selesai, dan tindak lanjut bisa memakainya lagi.

**Di aplikasi Herdr,** agen terbuka di terminal pembantu di bawah sesi Anda. Sidebar menampilkannya sebagai baris yang dinamai sesuai akunnya, `c3`. Jika terminal dengan nama itu sudah terbuka, barisnya bernama `c3-2`.

- Klik baris itu untuk melihat yang sedang dikerjakan agen dan menjawab prompt izinnya.
- Saat agen menunggu Anda, aplikasi menandai tab dan space-nya sebagai butuh perhatian Anda.
- Setelah agen menjawab, ccam mengakhirinya dan menghapus terminalnya, jadi barisnya hilang. Sesi Anda menerima jawabannya.
- Saat batas penggunaan tercapai, agen berlanjut sebagai akun lain di terminal baru, dan ccam menghapus terminal yang lama.
- Jika proses gagal atau Anda menghentikannya, terminal tetap ada agar Anda bisa membacanya dengan `hc read <terminal>`.
- Tindak lanjut dengan `--resume` membuka terminal baru.

Sesi Anda melihat baris-baris ini di aplikasi Herdr:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Baris kedua muncul saat agen berhenti untuk prompt izin. Di herdr, kedua baris ini menyebut panel, bukan terminal: `ccam: agent runs as c3 in herdr pane w1:p4; session …` dan `ccam: the agent in pane w1:p4 is waiting for you`.

Jika Anda meminta Claude Code memulai Claude Code lain, Claude Code memulainya lewat ccam, bukan dengan `hc run … claude`, jadi agen mendapat akun dan batas yang ditetapkan ccam. Di aplikasi Herdr, ccam hanya menyentuh terminal yang dibukanya sendiri. ccam tidak pernah menghentikan atau memulai ulang mesin aplikasi. [Di herdr](/features/agent#in-herdr) menjelaskan cara kerja `--pane` selengkapnya.

## Keterbatasan

- **Sebelum giliran pertama selesai.** Claude Code menulis file percakapan setelah prompt pertama Anda, dan percakapan yang belum ada tidak bisa dilanjutkan. Jika dimulai ulang sebelum itu, sesi tidak dipulihkan. Label akun atau nama sidebar sudah muncul sejak awal.
- **Tepat setelah `/clear`.** Sesi baru belum punya file percakapan, jadi perintah pemulihan sebelumnya tetap dipakai sampai giliran berikutnya selesai. Jika dimulai ulang di antaranya, yang terbuka adalah percakapan sebelum `/clear`.
- **Sesi `claude -w`.** Claude Code menyimpan percakapan di bawah worktree, dan perintah pemulihan berjalan di folder sesi, jadi `--resume` mungkin tidak menemukannya. Flag `--worktree` tidak ikut dibawa.
- **Panel tempat Claude Code sebelumnya sudah keluar (herdr).** herdr mungkin membuang nama sidebar yang dikirim saat sesi baru dimulai di panel seperti itu. Nama tampil setelah giliran pertama selesai.
- **Sesi yang dibuka dengan `--resume` atau `--continue` (herdr).** ccam mengirim perintah itu di awal, tetapi herdr mungkin belum mengenali Claude Code dan menolaknya. Akhir giliran pertama mengirimnya lagi. Jika dimulai ulang sebelum itu, panel tidak dipulihkan.
- **herdr yang lebih lama.** Sebelum 0.9.2, herdr mengabaikan perintah pemulihan.
- **Terminal yang dibuat sebelum aplikasi Herdr memberi token pada terminal.** Terminal seperti itu mendapat label, tetapi ccam tidak bisa menandatangani catatan pemulihan untuknya. Buka terminal baru.
- **Pengirim catatan pemulihan lain (aplikasi Herdr).** Jika Claude Code atau program lain mulai mengirim catatan pemulihannya sendiri untuk sesi yang sama, yang terbaru yang dipakai. ccam mengirimkannya setelah setiap giliran, jadi biasanya catatan dari ccam yang bertahan.

Poin-poin ini mengikuti dokumentasi dan kode sumber herdr 0.9.5 dan herdr-core 0.1.23. Keduanya bisa mengubah cara menerima laporan.

## Masalah dan solusinya

### Galat hook muncul di setiap awal sesi dan akhir giliran

Plugin lebih baru daripada ccam Anda, yang belum mengenal `ccam hook herdr` (`ccam hook --help` menampilkan hook yang dimiliki ccam Anda). Jalankan `ccam update`.

### Sidebar masih menampilkan `claude` (herdr)

Periksa bahwa `echo $HERDR_ENV` mencetak `1` di panel, bahwa Anda memulai sesi dengan `ccam <name>` (`claude` biasa bukan milik ccam), dan bahwa akun memuat plugin: `ccam ext` mencantumkannya. Di panel tempat Claude Code sebelumnya sudah keluar, nama muncul saat giliran pertama selesai ([Keterbatasan](#limits)).

### Terminal tidak punya label `ccam.account` (aplikasi Herdr)

Periksa bahwa `echo $HC_TERMINAL_ID` mencetak sebuah alamat, bahwa Anda memulai sesi dengan `ccam <name>` dan bukan dari tab Claude di menu +, dan bahwa akun memuat plugin (`ccam ext`). Label ini butuh `herdr-core` atau `hc` di `PATH` yang dilihat Claude Code. Shell yang Anda masuki lewat ssh dari terminal aplikasi punya `HC_TERMINAL_ID` tetapi mungkin tidak punya keduanya, dan dalam kasus itu ccam tidak melakukan apa pun.

### Setelah dimulai ulang, panel terbuka sebagai akun yang salah, atau tidak terbuka sama sekali (herdr)

Percakapan belum punya giliran yang selesai, atau herdr lebih lama dari 0.9.2, atau `resume_agents_on_restore = false` ada di konfigurasi herdr ([di atas](#check-that-it-works)), atau integrasi Claude Code bawaan herdr membuka kembali panel yang belum dilaporkan ccam ([di atas](#leave-out-herdr-s-claude-code-integration)). Untuk melanjutkan secara manual, jalankan `ccam c2 --resume` di folder panel.

### Setelah dimulai ulang, terminal menjadi shell kosong, atau hilang (aplikasi Herdr)

Shell kosong berarti percakapan belum punya giliran yang selesai, atau terminal dibuat sebelum aplikasi memberi token pada terminal, atau sesi tidak dimulai oleh ccam. Terminal yang hilang tidak dipertahankan: jalankan `hc keep $HC_TERMINAL_ID` lain kali ([di atas](#get-the-conversation-back-after-a-restart)). Untuk melanjutkan secara manual, jalankan `ccam c2 --resume` di folder itu.

### Sesi yang dipulihkan kehilangan sebuah flag

Perintah memuat flag yang dipakai saat proses Claude Code dimulai. Flag yang Anda atur kemudian, misalnya dengan `/add-dir`, tidak termasuk. Perintah yang melanggar batas untuk perintah pemulihan (lihat [Yang dikembalikan saat pemulihan](#what-a-restore-brings-back)) hanya menyimpan mode izin dan effort.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` keluar dengan kode 2 dan pesan ini jika tidak dijalankan dari sesi Claude Code di dalam herdr atau aplikasi Herdr. Mulai sesi di panel atau terminal. Di aplikasi Herdr, `herdr-core` atau `hc` juga harus ada di `PATH`.

### Terminal pembantu tetap terbuka (aplikasi Herdr)

ccam mempertahankan terminal milik agen yang gagal atau yang Anda hentikan, agar Anda bisa melihat penyebabnya. Baca dengan `hc read t5k`, dan hapus dengan `hc rm t5k` jika sudah selesai. ccam menghapus terminal itu sendiri setelah agen menjawab, atau saat agen berlanjut sebagai akun lain karena batas penggunaan.

### ccam tidak bisa memulai agen di terminal (aplikasi Herdr)

ccam menampilkan salah satu dari tiga pesan:

- `herdr-core could not start the agent in a Herdr terminal (…)` atau `the Herdr terminal did not start ccam`. Tidak ada yang berjalan di terminal. ccam menghapus terminal yang dibukanya dan menjalankan tugas di latar belakang sebagai gantinya, seperti `ccam agent` tanpa `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam sudah berjalan di terminal tetapi gagal sebelum Claude Code berjalan, misalnya karena `claude` tidak ditemukan. ccam keluar dengan kode `1` dan membiarkan terminal, yang menampilkan galatnya.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam keluar dengan kode `1` dan membiarkan terminal agar Anda bisa membacanya.

## Yang dilakukan ccam

`ccam hook herdr` berjalan saat sesi dimulai dan di akhir setiap giliran. Hook ini berhenti untuk sesi tanpa pengawasan (`claude -p`, sesi latar belakang), untuk worker `ccam agent`, untuk giliran subagen, dan untuk sesi yang tidak dimulai oleh ccam.

- **Di herdr,** hook menjalankan `herdr pane report-metadata … --display-agent "claude · c2"` untuk nama, dan, jika file percakapan ada dan milik akun itu, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` untuk perintah pemulihan.
- **Di aplikasi Herdr,** hook menjalankan `hc label <terminal> ccam.account=c2`, dan menulis catatan pemulihan untuk perintah yang sama ke terminal Claude Code. Catatan itu ditandatangani dengan token milik terminal itu sendiri, jadi aplikasi hanya menerimanya dari program di terminal tersebut.

Setiap panggilan ke `herdr` atau `hc` diberi waktu 2 detik, kegagalan apa pun diabaikan, dan hook tidak pernah mencetak apa pun, jadi program yang tidak ada atau lambat tidak pernah muncul sebagai galat hook. Hook hanya mengatur nama, label, dan perintah pemulihan. Status yang ditampilkan aplikasi untuk Claude Code (working, idle, blocked) tetap milik aplikasi sendiri: ccam tidak pernah melaporkannya. Saat Claude Code keluar, keduanya melupakan perintah pemulihan. Mengirimnya lagi di setiap giliran tidak berbahaya, dan begitulah laporan yang ditolak mendapat kesempatan lagi.

## Terkait

- [Berpindah akun](/features/launch)
- [Subagen di akun lain: di herdr](/features/agent#in-herdr)
- [Memilih akun untuk skrip](/features/pick)
- [Melanjutkan saat batas tercapai](/features/next)
- [Instal ccam](/docs/install)
