---
title: "Skill dan plugin"
metaTitle: "Skill dan plugin ccam untuk Claude Code"
description: "Pasang plugin Claude Code dari ccam, lalu lihat fungsi setiap skill dan perintah, kapan memakainya, dan apa yang perlu Anda katakan ke Claude untuk memulainya."
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` adalah perintah yang Anda ketik di terminal. Plugin ccam membawa perintah itu ke dalam Claude Code, jadi Anda bisa bertanya dengan kata-kata biasa: "akun mana yang masih punya sisa kuota?", "pakai akun saya yang lain untuk ini", "kenapa skill ini tidak ada di sini?" Lalu Claude menjalankan perintah `ccam` yang tepat untuk Anda.

Ada tiga plugin. Kebanyakan orang hanya perlu yang pertama.

| Plugin | Fungsinya | Yang ditambahkan |
| --- | --- | --- |
| `ccam` | Mengelola akun Anda dari dalam Claude Code | skill `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development`, dan notifikasi saat batas penggunaan tercapai |
| `ccam-agents` | Memantau agen yang bekerja untuk sesi Anda | panel di samping percakapan, `/ccam-agents` |
| `ccam-herdr` | Memakai ccam di herdr atau aplikasi Herdr | nama akun di sidebar herdr dan di terminal aplikasi Herdr, percakapan yang kembali setelah restart |

Skill adalah sekumpulan instruksi yang dibaca Claude saat permintaan Anda cocok, jadi Anda tidak perlu mengingat namanya. Yang diawali `/` Anda ketik sendiri. Claude juga bisa menjalankan `/ccam:usage`, `/ccam:ext`, dan `/ccam:agent-driven-development` sendiri jika permintaan Anda sesuai. `/ccam:switch` hanya berjalan jika Anda mengetiknya.

## Mana yang saya butuhkan?

| Anda ingin | Pakai |
| --- | --- |
| melihat akun mana yang punya sisa kuota | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), atau tanya Claude |
| melanjutkan percakapan ini di akun lain | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| meminta akun Anda yang lain mengerjakan sebagian tugas besar | [skill `ccam`](#the-ccam-skill-ask-in-plain-words): "pakai akun saya yang lain untuk ini" |
| menjalankan rencana tertulis, dengan review setelah setiap tugas | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| mencari tahu kenapa sebuah skill atau server MCP tidak ada di satu akun | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| melihat agen mana yang berjalan, dan sebagai akun apa | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| membedakan akun Anda di herdr atau aplikasi Herdr | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Memasang plugin

Anda perlu menginstal ccam lebih dulu ([Instal ccam](/docs/install)), dan `ccam` harus ada di `PATH` yang dilihat Claude Code. Perintah di bawah ini butuh Claude Code 2.1.292 atau yang lebih baru; `claude update` mengambil versi terbaru.

### 1. Pasang

Mulai Claude Code lewat ccam, misalnya `ccam work`, lalu ketik ini di prompt-nya:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Tambahkan dua plugin lainnya hanya jika Anda memerlukannya:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Anda juga bisa memasang dari shell. ccam meneruskan semua yang ada setelah nama akun ke Claude Code:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Sesi yang sudah terbuka mungkin belum memuat plugin sampai Anda memulainya lagi.

### 2. Cek akun mana yang punya plugin

Akun yang berbagi ekstensi dan `settings.json` lewat grup, seperti grup `default`, semuanya memuat plugin yang Anda pasang sekali. `ccam ext` menunjukkan siapa yang sudah punya:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` berarti akun itu mendapat plugin dari grup tersebut, dan `account` berarti akun itu punya plugin di folder miliknya sendiri. `-` berarti akun itu tidak punya plugin: jalankan akun itu (`ccam side`) dan pasang di sana juga. `(off)` berarti plugin terpasang tetapi dinonaktifkan; aktifkan dengan `/plugin` di sesi akun itu.

### 3. Perbarui atau hapus

Untuk mendapat versi baru, ketik `/plugin`, buka plugin di tab **Installed**, lalu pilih **Update now**, atau jalankan ini di shell:

```sh
ccam work plugin update ccam@ccam
```

Plugin berasal dari repositori yang sama dengan ccam, dan skill baru bisa memakai opsi ccam yang baru, jadi jalankan juga `ccam update`.

Untuk menghapus plugin, ketik ini di sebuah sesi. Untuk menonaktifkannya sementara, pakai tab **Installed**.

```text
/plugin uninstall ccam@ccam
```

Mulai sesi lagi setelah pembaruan. Akun yang berbagi plugin lewat grup ikut berbagi perubahan ini: apa yang Anda perbarui, nonaktifkan, atau hapus di salah satunya berubah untuk semuanya.

## Skill ccam: tanyakan dengan kata-kata biasa

Ini skill yang paling sering Anda pakai, dan Anda tidak memanggilnya. Claude membacanya saat Anda membicarakan akun, batas penggunaan, atau pekerjaan paralel. Skill ini mengajari Claude perintah `ccam` mana yang menjawab pertanyaan Anda dan mana yang harus diserahkan kepada Anda.

**Pakai saat**

- Anda akan memulai sesuatu yang besar dan ingin tahu akun mana yang punya sisa kuota untuk itu;
- satu tugas begitu besar sehingga akan menghabiskan batas 5 jam akun ini;
- Anda punya beberapa pekerjaan yang saling bebas, misalnya tes yang harus diperbaiki di tiga package;
- Anda ingin pendapat kedua atas sebuah perubahan dari agen yang belum melihat percakapan Anda;
- sebuah skill atau server MCP berfungsi di satu akun tetapi tidak di akun lain.

**Yang bisa Anda katakan**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

Untuk permintaan kedua dan ketiga, Claude memulai agen dengan [`ccam agent`](/features/agent). Setiap agen berjalan sebagai salah satu akun Anda yang lain, di folder yang sama dan dengan mode izin yang sama seperti sesi Anda, dan penggunaannya dihitung ke akun itu. Claude menunggu jawaban mereka dan menggabungkannya.

**Sebelum membagikan pekerjaan**

- **Izinkan agen mengubah file.** Agen tidak bisa meminta izin kepada Anda. Di mode izin default, agen bisa membaca, tetapi tidak boleh mengubah file atau menjalankan tes. Jika perlu, ubah dulu sesi Anda ke `acceptEdits` atau `auto` dengan menekan Shift+Tab. Di `acceptEdits`, agen hanya menjalankan perintah yang diizinkan oleh aturan `permissions.allow` Anda.
- **Ketahui akun mana yang bisa membantu.** ccam hanya memakai akun sejenis: dari kursi Team atau Enterprise, kursi lain di organisasi yang sama; dari paket pribadi, paket pribadi Anda yang lain. Akun kunci API tidak dipakai.
- **Cek ketentuannya.** Menjalankan pekerjaan di kursi lain mungkin melanggar ketentuan layanan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dulu.

Agar Claude melakukan ini tanpa diminta setiap kali, tulis di `CLAUDE.md` Anda:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Perlu diketahui**

- Agen tidak melihat percakapan Anda. Claude menulis tugas yang bisa berdiri sendiri untuknya, jadi semakin jelas Anda menyatakan keinginan, semakin baik hasilnya.
- Agen yang mengubah file yang sama pada waktu yang sama saling menimpa. Minta bagian yang tidak tumpang tindih.
- Di herdr dan aplikasi Herdr, setiap agen terbuka di panel atau terminal sendiri. Di sana Anda bisa menjawab pertanyaan izinnya, dan agen itu juga bisa berjalan sebagai akun yang sedang Anda pakai.
- Menyerahkan pekerjaan butuh waktu dan penggunaan tersendiri. Untuk tugas kecil, biarkan Claude mengerjakannya langsung.
- Skill ini membuat Claude menyarankan perintah yang melakukan login atau memindahkan file, seperti `ccam add`, `ccam login`, atau `ccam migrate`, bukan menjalankannya. Skill ini juga memberi tahu Claude agar tidak pernah mengaktifkan [perpindahan akun otomatis](/features/auto-switch) untuk Anda.

## /ccam:usage: lihat penggunaan semua akun

Claude mengecek penggunaan 5 jam dan mingguan semua akun Anda, lalu memberi tahu dalam satu atau dua kalimat akun mana yang punya sisa kuota terbanyak, mana yang dekat dengan batas, dan kapan batas itu di-reset.

**Pakai saat** Anda ingin mengecek dengan cepat tanpa meninggalkan percakapan: sebelum tugas panjang, sebelum membagikan pekerjaan ke akun lain, atau saat jawaban mulai menyebut batas.

```text
/ccam:usage
```

**Perlu diketahui**

- Untuk tabel lengkap, ketik `! ccam usage` di prompt Claude Code atau jalankan `ccam usage` di shell. Cara ini juga bisa dipakai saat batas tercapai, ketika Claude tidak bisa lagi menulis ringkasan.
- Agar angkanya selalu terlihat, taruh di [status line](/features/usage#usage-in-the-status-line).

## /ccam:switch: lanjutkan di akun lain

Menyerahkan percakapan ini ke akun lain. Anda melanjutkan dari tempat berhenti, dengan seluruh percakapan.

**Pakai saat**

- akun ini sudah mencapai batas, atau hampir, dan Anda tidak mau menunggu reset;
- Anda memulai percakapan sebagai akun yang salah dan ingin melanjutkannya sebagai akun yang benar. Percakapan aslinya tetap di akun pertama, kecuali kedua akun itu berbagi riwayatnya.

```text
/ccam:switch
/ccam:switch side
```

Lalu ketik `/exit` dan jalankan ini di folder yang sama:

```sh
ccam next --continue
```

Jika Anda tidak menyebut akun, ccam memakai akun berikutnya sesuai urutan, meskipun hampir penuh. Untuk pindah ke akun dengan sisa kuota terbanyak, jalankan ini:

```sh
ccam next --auto --continue
```

**Perlu diketahui**

- Perintah ini bisa dipakai saat batas tercapai, karena mengakhiri giliran sebelum apa pun dikirim ke Claude.
- Hanya Anda yang bisa menjalankannya. Claude tidak bisa berpindah akun sendiri dengan perintah ini.
- ccam bertanya dulu jika akun yang Anda sebut berada di luar organisasi percakapan ini, misalnya paket pribadi saat Anda bekerja di kursi Team.
- Dengan `relay = true` di `config.toml`, ccam menjalankan `/exit` dan perintah kedua untuk Anda di Linux dan macOS ([Relay](/features/next#relay)).
- Untuk percakapan yang sangat panjang, `ccam next --continue --brief` memulai percakapan baru dari sebuah ringkasan, yang jauh lebih hemat bagi akun lain.

Plugin ini juga memberi tahu Anda saat sesi berhenti di batas, dengan notifikasi desktop di terminal yang mendukungnya. Lihat [Melanjutkan saat batas tercapai](/features/next#inside-claude-code).

## /ccam:ext: cari tahu apa yang hilang

Claude mengecek skill, perintah, plugin, server MCP, dan hook yang dimuat setiap akun, beserta asal masing-masing. Lalu Claude memberi tahu apa yang rusak dan perintah mana yang memperbaikinya.

**Pakai saat**

- sebuah skill, perintah, atau server MCP berfungsi di satu akun tetapi tidak di akun lain;
- Anda baru memasang sesuatu dan ingin tahu akun mana yang mendapatkannya;
- sebuah server MCP meminta Anda masuk lagi di satu akun.

```text
/ccam:ext
```

**Perlu diketahui**

- Perintah ini hanya melihat. Untuk daftar lengkap, jalankan `ccam ext` di shell. Untuk memperbaiki tautan yang rusak, jalankan `ccam doctor --fix`; untuk membagikan server yang ditambahkan satu akun untuk dirinya sendiri, jalankan `ccam mcp import <account> <server>`.
- [Ekstensi per akun](/features/ext) menjelaskan setiap kolom dan setiap masalah yang bisa dilaporkannya.

## /ccam:agent-driven-development: jalankan sebuah rencana

Menjalankan rencana implementasi tertulis tugas demi tugas, memakai akun Anda yang lain. Untuk setiap tugas, satu agen menulis kode, mengetes, dan meng-commit-nya, lalu agen lain me-review-nya. Masalah penting diperbaiki dan di-review lagi sebelum tugas berikutnya dimulai, dalam paling banyak lima putaran. Masalah kecil, dan yang masih terbuka setelah itu, dicatat untuk akhir, saat satu agen lagi me-review seluruh branch.

**Pakai saat**

- Anda punya rencana dengan beberapa tugas yang tidak saling bergantung erat;
- pekerjaannya terlalu panjang untuk batas satu akun;
- Anda ingin setiap langkah di-review oleh agen yang tidak menulisnya.

**Pakai cara lain jika** belum ada rencana (minta Claude menulisnya dulu), perubahannya kecil, atau tugasnya begitu saling terkait sehingga harus dikerjakan sekaligus. Review setelah setiap tugas memakai lebih banyak penggunaan daripada mengerjakan semuanya dalam satu percakapan.

**Cara memakainya**

1. Siapkan rencana di sebuah file, di repositori git yang punya setidaknya satu commit. Setiap tugas butuh heading seperti `## Task 1: Add the parser`, dengan kata `Task` dalam bahasa Inggris. Anda bisa memintanya dari Claude: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Baca rencana itu dan koreksi. Setelah ini, Claude mengerjakannya tanpa bertanya di setiap langkah.
3. Atur mode izin ke `acceptEdits`, `auto`, atau `bypassPermissions` dengan menekan Shift+Tab. Agen mendapat mode yang sama dengan sesi Anda, dan di mode default mereka tidak boleh mengubah file. Di `acceptEdits`, akun juga butuh aturan `permissions.allow` untuk perintah tes dan commit Anda.
4. Mulai:

```text
/ccam:agent-driven-development docs/plan.md
```

**Perlu diketahui**

- Skill ini bekerja di git worktree terpisah atau di sebuah branch, bukan di `main`, kecuali Anda menyetujuinya.
- Skill ini berhenti dan bertanya sebelum sesuatu yang tidak bisa dibatalkan, menyangkut keamanan, atau menjangkau di luar branch-nya, seperti merge atau push ke branch bersama, dan saat rencananya terlalu tidak jelas untuk diikuti. Hal lain diputuskannya sendiri. Di akhir, skill ini mencantumkan keputusan itu dan bertanya apa yang harus dilakukan dengan branch-nya.
- Kemajuannya disimpan di `.ccam/add/` di repositori Anda, yang diabaikan git. Untuk melanjutkan setelah jeda, ketik perintah yang sama di folder yang sama.
- Akun yang bisa membantu sama seperti pada [skill `ccam`](#the-ccam-skill-ask-in-plain-words), dan ketentuan yang sama berlaku.
- Jika tidak ada akun lain yang punya sisa kuota, subagen sesi itu sendiri yang mengerjakan langkah tersebut.
- Skill ini diadaptasi dari skill plugin superpowers (subagent-driven development). Anda tidak memerlukan plugin itu.

## Plugin ccam-agents: pantau agen

Membuka panel di samping percakapan yang menampilkan agen yang bekerja untuk sesi ini sebagai pohon: agen di akun Anda yang lain, beserta akun yang dipakai masing-masing, dan subagen Claude Code sendiri. Setiap agen punya status, lama berjalan, dan tugasnya. Status line menampilkan berapa yang sedang berjalan.

**Pakai saat** Anda membagikan pekerjaan ke beberapa agen sekaligus, atau menjalankan sebuah rencana, dan ingin melihat apa yang terjadi tanpa bertanya ke Claude.

```text
/ccam-agents
```

**Perlu diketahui**

- Panel terbuka sendiri pada agen pertama saat terminal selebar paling sedikit 144 kolom. Perintah ini membukanya di lebar berapa pun.
- Plugin ini butuh versi Claude Code yang mendukung mod. Tanpa itu, `ccam agent --list` mencetak agen yang berjalan di akun Anda yang lain.
- [Panel agen](/docs/install#agents-pane) menjelaskan simbolnya.

## Plugin ccam-herdr: nama akun dan pemulihan

Untuk orang yang menjalankan beberapa sesi berdampingan di herdr atau aplikasi Herdr. Sidebar herdr menampilkan akun yang dipakai setiap sesi. Aplikasi Herdr menyimpan akun sebagai label pada terminal, yang dicetak oleh `hc get $HC_TERMINAL_ID`; sidebar-nya tidak menampilkannya. Setelah restart, sesi yang sudah menyelesaikan setidaknya satu giliran kembali sebagai akun yang sama, di percakapan yang sama (tidak di aplikasi Herdr di Windows).

**Pakai saat** Anda membuka beberapa akun sekaligus di herdr atau aplikasi Herdr. Di luar kedua program itu, plugin ini tidak melakukan apa-apa.

Tidak ada perintah yang perlu diketik: plugin ini bekerja mulai sesi berikutnya yang Anda mulai dengan `ccam <name>`. [Memakai herdr dan aplikasi Herdr dengan ccam](/guides/herdr) berisi versi yang dibutuhkan dan cara mengecek bahwa plugin berfungsi.

## Merangkai semuanya

**Sebelum tugas besar.** Ketik `/ccam:usage`. Jika akun ini hampir penuh, mulai pekerjaan di akun lain (`ccam side`), atau minta Claude membagi pekerjaan ke akun Anda yang lain.

**Batas tercapai di tengah pekerjaan.** Ketik `/ccam:switch`, lalu `/exit`, lalu jalankan `ccam next --auto --continue`. Agar ccam melakukan semua ini untuk Anda, baca dulu tentang [perpindahan akun otomatis](/features/auto-switch), termasuk apa kata ketentuan Anthropic.

**Fitur yang memakan waktu seharian.** Minta Claude membuat rencana, baca, lalu jalankan `/ccam:agent-driven-development`. Dengan `ccam-agents` terpasang, Anda bisa mengikuti kemajuannya di panel.

**Server MCP baru yang hanya ada di satu akun.** Ketik `/ccam:ext`, lalu jalankan perintah yang disarankan Claude.

## Jika skill tidak bereaksi

1. Ketik `/` dan cari `ccam:` di daftar. Jika tidak ada, plugin belum dimuat: jalankan `ccam ext` di shell dan lihat bagian `Plugins`.
2. Mulai sesi lagi. Plugin yang dipasang atau diperbarui saat sesi terbuka mungkin belum dimuat.
3. Ketik `! ccam version` di prompt Claude Code. Jika perintah tidak ditemukan, tambahkan folder ccam ke `PATH` Anda ([Instal ccam](/docs/install)) dan mulai Claude Code lagi.
4. Jika Claude mengerjakan sendiri padahal Anda ingin akun Anda yang lain yang mengerjakan, katakan dengan jelas: "pakai `ccam agent`". Anda juga bisa mengetik `/ccam:ccam` agar Claude membaca skill itu.
5. Jalankan `ccam doctor`. Perintah ini menemukan tautan, login, dan path plugin yang rusak.
