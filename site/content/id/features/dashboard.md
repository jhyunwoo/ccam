---
title: "Dasbor"
description: "Di terminal, ccam membuka dasbor layar penuh berisi akun, grup, aturan folder, ekstensi, dan pemeriksaan. Setiap perubahan menampilkan rencananya dulu."
updated: 2026-11-29
order: 10
translation: machine
sourceHash: "6892c905c43c"
---

Jika input dan output standar berupa terminal, `ccam` tanpa argumen membuka dasbor layar penuh. Jika tidak, ccam mencetak `ccam list`. Dasbor menampilkan semua akun beserta penggunaan dan grupnya, dan bisa mengerjakan apa yang dikerjakan perintah ccam: menjalankan akun, menambahkan akun, login, mengubah grup, mengatur aturan folder, menampilkan sesi latar belakang, memeriksa, dan memperbaiki. Dasbor tertutup saat Anda menjalankan akun atau menyambung (attach) ke sesi latar belakang. Saat Anda menambahkan akun atau login, dasbor menyerahkan terminal sebentar, lalu muncul lagi.

```console
 ccam v0.14.0 · 3 accounts · 2 groups      ✔ default · ▸ this folder · • running

  Accounts   Agents   Groups   Folders   Extensions   Health    auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Baris di bawah nama tab menjelaskan dalam satu kalimat kegunaan tab yang sedang terbuka. Di terminal yang lebih lebar, tab Accounts juga menampilkan email setiap akun. Di tab mana pun, ujung baris tab menunjukkan apakah [`auto_switch`](/features/auto-switch) aktif (Linux dan macOS; Windows mengabaikannya). Selama fitur itu aktif, tab Health mencantumkan apa yang masih dibutuhkannya: Claude Code 2.1.214 atau yang lebih baru, dan plugin ccam yang aktif di setiap akun yang login dengan langganan Claude.

Setiap kali dibuka, dasbor bertanya ke GitHub di latar belakang apakah ada rilis ccam yang lebih baru. Tampilan pertama tidak pernah menunggu jawabannya, dan saat Anda offline, tidak ada yang ditampilkan. Jika memang ada rilis baru, baris di bawah judul menyarankannya:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` bertanya dulu, lalu memperbarui ccam dengan cara yang sama seperti [`ccam update`](/features/update): rilis dicocokkan dengan checksum SHA-256-nya, lalu menggantikan ccam dalam satu langkah. Dasbor yang sedang Anda pakai masih versi lama, jadi keluarlah dan jalankan `ccam` lagi. Jika pembaruan tidak bisa dilakukan dari sini, misalnya karena ccam diinstal dari paket `.deb`, dasbor menampilkan saran yang sama dengan `ccam update` dan tawaran pembaruannya tetap ada.

Tampilan pertama hanya digambar dari `config.toml`, dalam waktu jauh di bawah 100 ms. Angka penggunaan menyusul begitu setiap akun menjawab. Setiap batas punya kolom sendiri: jendela 5 jam, jendela mingguan untuk semua model, dan jendela mingguan khusus Fable. Tanda `-` berarti akun itu tidak punya jendela tersebut. Setiap kolom menampilkan persentase yang sudah terpakai dan sisa waktu sampai jendelanya di-reset (`1h 40m`, `3d 6h`), yang terus menghitung mundur selama dasbor terbuka. Di terminal selebar sekitar 94 kolom atau lebih, ada juga bilah di depan persentase. Persentase berubah kuning pada 80% dan merah pada 100%. `↻` menandai akun yang masih menyimpan reset batas yang belum terpakai, yang bisa dipakai lewat `/limit-reset` di Claude Code. ccam hanya tahu hal ini dari data yang disimpan Claude Code di folder akun itu saat terakhir berjalan di sana, dalam tiga hari terakhir. Jadi, akun tanpa tanda ini mungkin tetap menyimpan reset, dan dasbor tidak bisa tahu jumlahnya. Jika pengecekan penggunaan gagal, nilai dari cache ditampilkan redup. Jendela yang menurut Claude Code sudah penuh tetap menunjukkan 100% sampai di-reset. Token akses yang kedaluwarsa ditandai `⚠ token expired` yang samar (Claude Code memperbaruinya saat akun dijalankan berikutnya, dan `r` langsung memperbaruinya untuk akun yang sedang tidak berjalan, seperti `ccam usage --refresh`), sedangkan `⚠ login expired` berarti akun itu perlu `ccam login`.

## Tab

| Tab | Yang ditampilkan | Tombol |
| --- | --- | --- |
| Accounts | nomor, nama, email, penggunaan 5 jam, mingguan, dan Fable beserta sisa waktu sampai masing-masing di-reset, pemakaian terakhir, grup; `✔` akun default, `▸` akun folder ini, `•` sedang berjalan (termasuk Claude Code yang dijalankan tanpa ccam: `claude` biasa, IDE, sesi latar belakang dan daemon-nya), `↻` menyimpan reset batas yang belum terpakai | lihat di bawah |
| Agents | yang dicantumkan [`ccam agents`](/features/agents): sesi latar belakang dan sesi terbuka semua akun, beserta status, folder, dan waktu mulainya (lihat di bawah) | `enter` menyambung (seperti `ccam attach`), `x` menghentikan, `r` memuat ulang |
| Groups | setiap grup, apa yang dibagikannya, dan akun anggotanya, serta akun yang tidak masuk grup mana pun | `enter` menyunting, `n` grup baru, `e` mengganti nama, `x` menghapus |
| Folders | aturan [`ccam folder`](/features/folder) dan aturan yang berlaku di sini, juga saat Anda masuk ke folder ini lewat tautan simbolik (aturan baru disimpan dengan path asli, bukan path tautan) | `n` memakai akun di sini, `enter` mengubah, `x` menghapus |
| Extensions | yang ditampilkan [`ccam ext`](/features/ext): setiap ekstensi sekali saja beserta grup asalnya, `off:` untuk akun yang tidak mengaktifkan suatu plugin, server milik akun sendiri yang hanya berlaku untuk folder ini, `This folder's project`, dan masalah yang tidak terkait akun mana pun | `r` memuat ulang |
| Health | yang dilaporkan [`ccam doctor`](/features/doctor), dalam satu kotak per akun (lihat di bawah) | `f` memperbaiki kotak yang dipilih, `F` memperbaiki semuanya (`doctor --fix`), `↑`/`↓` berpindah antarkotak |

`←`/`→` atau `Tab` berpindah tab, dan `?` menampilkan tombol untuk tab yang sedang terbuka. `r` menyegarkan penggunaan tanpa memakai cache singkat, sekaligus memperbarui token akses yang kedaluwarsa, lalu memuat ulang tab Agents, Extensions, dan Health. `q` atau `Esc` menutup dasbor. Sebelum keluar, dasbor menunggu pembaruan token yang telanjur dikirim: server mungkin sudah mengganti refresh token, dan login yang berlaku hanya ada di jawaban server itu.

## Tombol di tab Accounts

| Tombol | Fungsinya |
| --- | --- |
| `Enter` | Menjalankan Claude Code sebagai akun yang dipilih |
| `1`–`9` | Pindah ke akun bernomor itu; ketik `1` `2` dengan cepat untuk akun 12. Hanya `Enter` yang menjalankan akun |
| `↑`/`↓`, `k`/`j` | Berpindah |
| `n` | Menjalankan akun yang akan dipilih [`ccam next --auto`](/features/next) ([cara memilihnya](/docs/account-selection#choosing-by-usage)) |
| `o` | Menjalankan dengan opsi: `--continue`, `--resume`, argumen lain, atau dry run |
| `u` | Rincian penggunaan: jendela 5 jam, mingguan, dan per model beserta waktu reset-nya, apakah akun menyimpan reset batas yang belum terpakai, dan dari mana angkanya berasal |
| `a` | Menambahkan akun (lihat wizard di bawah) |
| `l` | Login ulang |
| `s` | Memilih grup akun itu |
| `d` | Menjadikannya akun default |
| `f` | Memakainya di folder saat ini |
| `e` | Mengganti namanya |
| `c` | Mengatur atau menghapus perintah pintasannya |
| `x` | Menghapusnya (bertanya dulu, dengan No terpilih) |

## Tab Health

Saat dibuka, tab Health menjalankan pemeriksaan [`ccam doctor`](/features/doctor) dan menampilkan hasilnya dengan cara yang sama: baris pertama berisi satu tanda untuk setiap akun, lalu satu kotak untuk setiap akun. Setiap baris di dalam kotak mewakili satu area yang diperiksa, diawali `Folder`, `Login`, dan `Share links`, dengan tanda `✔` OK, `ℹ` informasi, `⚠` peringatan, atau `✘` galat. Jadi, Anda langsung tahu akun mana yang bermasalah dan di bagian mana. Temuan yang tidak terkait akun mana pun masuk ke kotak `General`.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` berpindah dari kotak ke kotak, dan kotak yang dipilih diberi bingkai berwarna aksen. `f` hanya memperbaiki kotak yang dipilih, dengan cara yang sama seperti `ccam doctor --fix`: di kotak sebuah akun, hanya akun itu yang diperbaiki, sedangkan di kotak `General`, yang diperbaiki adalah temuan yang tidak terkait akun mana pun (path plugin dan pintasan). Akun lainnya hanya diperiksa ulang. Sebelum memperbaiki, dasbor bertanya dulu (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), dan kotak yang tidak punya apa pun untuk diperbaiki hanya menampilkan `nothing to repair in <name>`. `F` memperbaiki semuanya sekaligus, seperti `ccam doctor --fix`, dan `r` memeriksa ulang.

## Tab Agents

Tab Agents menampilkan apa yang dicetak [`ccam agents`](/features/agents): sesi latar belakang dan sesi terbuka semua akun, beserta akun pemilik masing-masing sesi. Tab ini bertanya ke Claude Code di semua akun sekaligus (`claude agents --json`, masing-masing dengan batas waktu 15 detik) saat pertama kali dibuka, saat Anda menekan `r`, setelah sebuah sesi dihentikan, dan setelah konfigurasi berubah. Sampai semua akun menjawab, tab ini menampilkan `Asking every account's Claude Code for its sessions…`.

```console
  Accounts   Agents   Groups   Folders   Extensions   Health    auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` berisi status sesi latar belakang dan apa yang sedang dikerjakan prosesnya, atau `open` untuk sesi interaktif, sama seperti di `ccam agents`. Jika sebuah akun tidak bisa ditanyai, baris `✘` di bawah daftar menampilkan jawaban Claude Code, seperti `lab` di atas, yang tampilan agennya dimatikan. Sesi latar belakang yang sudah selesai tidak ditampilkan (`ccam agents --all` mencantumkannya). Jika semua akun sudah menjawab dan tidak satu pun punya sesi, tab ini menampilkan ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` Di terminal yang sempit, tab ini menyembunyikan `Started`, lalu `Name`, lalu `Folder`, dan memotong path folder yang panjang dari kiri.

`Enter` pada sesi latar belakang menutup dasbor dan membuka sesi itu di terminal ini sebagai akun pemiliknya, sama seperti `ccam attach <id>`. Dasbor tidak muncul lagi (di Claude Code, `←` membuka tampilan agen dan `Ctrl+Z` kembali ke shell). Sesi terbuka tidak punya ID, jadi `Enter` dan `x` hanya memberi tahu bahwa yang dibutuhkan adalah sesi latar belakang. `x` bertanya dulu, dengan `No, keep it` terpilih: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Jika Anda menjawab ya, ccam menjalankan `claude stop <id>` sebagai akun itu, menampilkan ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` atau alasan kegagalannya, lalu membaca ulang daftarnya.

## Mengubah grup

Di tab Groups, `Enter` membuka editor: item di kiri, akun di kanan, `Tab` untuk berpindah sisi, dan `Space` untuk mencentang atau melepas centang. Item yang sudah didapat salah satu akun dari grup lain tampil abu-abu beserta alasannya, begitu pula akun yang akan mendapat item yang sama dua kali, karena satu item hanya boleh berasal dari satu grup. `Enter` menampilkan rencananya:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Jika ada file yang berbeda dari salinan grup, ccam bertanya dulu apa yang harus dilakukan (pertahankan milik grup, pakai milik saya, atau gabungkan). Setelah itu, perubahan berjalan di latar belakang dengan kode yang sama seperti [`ccam group`](/features/share): konfigurasi disimpan lebih dulu, data setiap akun dipindahkan satu per satu, dan file aslinya masuk ke `.ccam-backup/`. Akun yang berhenti berbagi server MCP tetap menyimpan server grup di `.claude.json`-nya.

Perubahan yang akan memindahkan data akun yang sedang berjalan ditolak dengan menyebut nama akunnya, bahkan jika akun itu baru dijalankan saat rencana sedang terbuka. Rencana yang sudah usang karena proses ccam lain mengubah grup juga ditolak, dengan pesan `the groups changed while this plan waited; nothing was moved, make the change again`. Selama proses ccam lain sedang mengubah grup, perubahan baru, penggantian nama, atau penghapusan akun menampilkan `another ccam process is changing the groups right now`. Jika sebuah perubahan terhenti di tengah jalan, semua tindakan itu menunggu sampai `F` di tab Health (atau `ccam doctor --fix`) menuntaskannya.

## Menambahkan akun

`a` membuka wizard yang juga dipakai `ccam add` di terminal:

1. Nama akun.
2. Cara akun itu login: dengan langganan Claude sekarang (di browser), dengan [kunci API](/features/api), atau dengan langganan Claude nanti.
3. Untuk kunci API: dari mana ccam membaca kunci itu setiap kali akun dijalankan (`env:NAME` atau `command:COMMAND`), endpoint, cara kunci dikirim, dan modelnya.
4. Grup yang akan diikuti, dengan `default` sudah dicentang (jika belum ada grup sama sekali, apa yang akan dibagikan grup `default`).
5. Perintah pintasan, jika Anda mau.
6. Ringkasan untuk dikonfirmasi.

`Esc` mundur satu langkah, dan di langkah pertama menutup wizard.

## Menghapus akun

`x` bertanya sebelum melakukan apa pun, dengan No terpilih, dan menjelaskan akibat penghapusan: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Akun kunci API tidak punya login yang perlu dicabut, dan jika akun lain memegang login yang sama, akun itu tidak di-logout. Akun yang diimpor mempertahankan foldernya: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Warna

Warna dasbor mengikuti peran warna di UI terminal Claude Code, jadi ccam terlihat serasi di sampingnya. Setiap nama grup mendapat warna yang ditentukan dari namanya. ccam menanyakan warna latar terminal, lalu memilih tema terang atau gelap. Untuk memilih tema sendiri, tulis di bagian atas `config.toml`, di atas `[[group]]`, `[[profile]]`, atau `[[folder]]` yang pertama:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Tema `-daltonized` dibuat untuk buta warna merah-hijau, sedangkan tema `-ansi` memakai 16 warna bawaan terminal. `NO_COLOR` mematikan warna.

## Keamanan dan kasus khusus

- Dasbor memanggil fungsi yang sama dengan perintah ccam, jadi semua aturannya tetap berlaku: rencana sebelum data dipindahkan, penolakan untuk akun yang sedang berjalan, cadangan, dan token login yang tidak pernah keluar dari akunnya.
- Dasbor tidak punya dry run. `ccam --dry-run` tanpa nama akun mencetak bagaimana akun folder ini akan dijalankan, dan `o` pada sebuah akun menawarkan dry run untuk satu kali peluncuran akun itu.
- Terminal dikembalikan ke keadaan semula sebelum Claude Code dimulai atau login dibuka.
- Jika layar terlalu kecil untuk sebuah dialog, baris isi tab yang lebih dulu disembunyikan. Baris yang terlalu panjang dipotong dengan `…`, bukan dilipat ke baris berikutnya. Di layar yang pendek, baris kosong dan deskripsi tab disembunyikan berikutnya, supaya baris petunjuk tombol tetap terlihat. Di bawah 40 kolom atau 8 baris, dasbor hanya menampilkan `Too small: ccam needs 40x8 (now 36x7)`.
- `Ctrl+C` saat perubahan, penghapusan, pembaruan, atau perbaikan sedang diterapkan tidak langsung menutup dasbor, tetapi menunggu prosesnya selesai; baris status menampilkan `ccam quits when it is done.`
- Setelah `U` memperbarui ccam, tawaran pembaruan tidak muncul lagi saat dasbor kembali dari penambahan akun atau login.

## Terkait

- [Berbagi antarakun](/features/share)
- [Berpindah akun](/features/launch)
- [Menambahkan akun](/features/accounts)
- [Penggunaan semua akun](/features/usage)
