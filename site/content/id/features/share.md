---
title: "Berbagi antarakun"
description: "Grup ccam membagikan server MCP, settings.json, CLAUDE.md, ekstensi, dan riwayat percakapan antarakun Claude Code, sementara login setiap akun tetap terpisah."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Setiap akun menyimpan login-nya sendiri. Selebihnya bisa dibagikan lewat **grup**: grup menentukan item apa saja yang dibagikan dan akun mana saja anggotanya, lalu ccam menautkan file setiap akun anggota ke satu folder, `~/.local/share/ccam/groups/<group>/`. Dengan begitu, perubahan di satu akun langsung muncul di semua akun anggota.

## Yang bisa dibagikan

| Item | Yang dibagikan |
| --- | --- |
| `mcp` | Server MCP: `mcp.json` milik grup, yang diteruskan ke Claude Code saat dimulai ([Server MCP bersama](/features/mcp)) |
| `settings` | `settings.json`: izin, hook, model, status line |
| `memory` | `CLAUDE.md` global |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | riwayat percakapan: `projects/` dan `history.jsonl`, sehingga akun lain bisa melanjutkan percakapan |

Akun pertama Anda membuat grup `default`, yang membagikan semuanya kecuali riwayat percakapan, dan akun yang ditambahkan sesudahnya ikut bergabung ke grup itu kecuali Anda memilih lain. Item yang tidak dibagikan oleh grup mana pun yang diikuti akun tetap tinggal di folder akun itu sendiri.

File login `.credentials.json` dan `.claude.json` tidak pernah dibagikan. ccam hanya menautkan path yang ada di daftar tetap, dan kedua file ini tidak termasuk di dalamnya.

## Grup

Perubahan yang paling sering dibuat adalah menambahkan riwayat ke grup, supaya percakapan dari satu akun bisa dilanjutkan di akun lain:

```sh
ccam group set default --add history
```

Setelah itu, semua akun di `default` memakai satu riwayat percakapan yang sama. Satu akun bisa masuk ke beberapa grup, tetapi setiap item hanya boleh berasal dari satu grup. Untuk berbagi riwayat hanya antara `work` dan `side`, tanpa akun lainnya, jangan masukkan riwayat ke `default` dan buatkan grup tersendiri untuk keduanya. Di `config.toml`, penyiapan itu terlihat seperti ini:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` menampilkan apa saja yang dibagikan akun itu dan lewat grup mana. Perubahan yang sama juga bisa dibuat di tab **Groups** pada [dasbor](/features/dashboard); tekan `s` pada akun untuk memilih grupnya.

## Penggunaan

Akun ditulis dengan nama atau nomornya, sedangkan item ditulis sebagai daftar yang dipisahkan koma, berisi `mcp`, `settings`, `memory`, `extensions`, dan `history`. Saat menambahkan akun, Anda memilih grupnya dengan `ccam add --group <group>` (bisa diulang) atau `--no-group` ([Menambahkan akun](/features/accounts)).

### Melihat grup

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (atau `ccam group list`) menampilkan daftar grup, apa yang dibagikan masing-masing, dan akun anggotanya. `ccam group show default` juga menampilkan folder grup dan server MCP-nya. `ccam share work` melihat dari arah sebaliknya: apa saja yang dibagikan satu akun, dan lewat grup mana.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Membuat grup

```sh
ccam group add team --items history --members work,side
```

`ccam group add` membuat grup yang membagikan item dari `--items` di antara akun dari `--members`. `--members` boleh dilewati, lalu akun ditambahkan belakangan dengan `ccam group join`. Salinan item itu di setiap akun dipindahkan ke folder grup: salinan pertama mengisi folder itu, salinan lainnya digabungkan ke dalamnya, dan setiap file yang berbeda disimpan di cadangan akun masing-masing ([Saat akun mulai berbagi](#when-an-account-starts-sharing)). `--from <account>` menentukan salinan akun mana yang masuk lebih dulu; tanpa opsi ini, akun default didahulukan, lalu akun lainnya menurut nomor.

### Mengubah apa yang dibagikan grup

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add` membuat setiap akun di grup mulai membagikan item tersebut, dan `--remove` membuatnya berhenti; keduanya boleh dipakai bersamaan. `--items` menetapkan seluruh daftar sekaligus dan tidak bisa digabung dengan keduanya. Akun yang berhenti membagikan sebuah item mendapat salinan isi grup, atau dengan `--fresh` mulai tanpa salinan itu (folder yang diimpor tetap mendapat salinan). `--from` bekerja seperti pada `ccam group add`.

### Menambahkan dan mengeluarkan akun

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` memasukkan `personal` ke `team`, sehingga akun itu mulai membagikan item grup itu. Akun yang sudah mendapat salah satu item itu dari grup lain ditolak; `--replace` mengeluarkannya dulu dari grup itu. `ccam group leave team side` mengeluarkan `side`: akun itu mendapat salinan item grup, termasuk server MCP, atau dengan `--fresh` mulai tanpa salinan ([Saat akun berhenti berbagi](#when-an-account-stops-sharing)). Kedua perintah ini bisa menerima beberapa akun sekaligus.

### Mengganti nama dan menghapus grup

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` hanya mengganti nama grup di konfigurasi, jadi tidak ada yang dipindahkan. `ccam group remove pair --leave` mengeluarkan semua akun anggota, masing-masing dengan salinan itemnya, lalu menghapus grup itu; tanpa `--leave`, grup yang masih punya anggota ditolak ([detail](#renaming-removing-and-the-old-format)).

### Rencana, pertanyaan, dan dry run

```sh
ccam --dry-run group set default --add history
```

Setiap perintah yang memindahkan data menampilkan rencana, menanyakan setiap file yang berbeda dari salinan grup, dan bertanya `Proceed? [y/N]` sebelum mengubah apa pun:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` menampilkan rencana tanpa mengubah apa pun; `ccam group rename` menolak opsi ini karena memang tidak memindahkan apa-apa. `--prefer group|mine|merge` memutuskan semua konflik dengan cara yang sama tanpa bertanya. `-y` atau `--yes` berjalan tanpa bertanya, dan konflik lalu mengikuti `--prefer` atau pilihan default setiap file ([konflik](#how-it-works)).

## Saat akun mulai berbagi

Saat akun mulai membagikan item (karena bergabung ke grup, atau karena grupnya menambahkan item itu), ccam:

1. menampilkan rencana berisi setiap file yang akan dipindahkan, disalin, atau ditautkan untuk setiap akun, lalu bertanya sebelum mulai;
2. memindahkan file akun ke folder grup jika grup masih kosong, atau menambahkan file yang belum dimiliki grup;
3. jika file yang sama ternyata berbeda isinya, menanyakan apakah versi grup dipertahankan, versi Anda yang dipakai, atau JSON-nya digabungkan;
4. menyimpan file asli Anda di `.ccam-backup/<time>/` di dalam folder akun;
5. mengganti file asli itu dengan tautan ke grup.

File percakapan dinamai menurut ID sesinya, jadi riwayat dari beberapa akun bisa digabung tanpa konflik.

ccam tidak mengubah akun selama Claude Code berjalan sebagai akun itu, bagaimanapun cara memulainya (termasuk sesi latar belakang), karena sesi itu terus menulis ke file yang sedang dipindahkan. Keluar dulu dari sesi tersebut. ccam memeriksa lagi tepat sebelum menyimpan, jadi sesi yang baru dimulai selama ccam menunggu jawaban Anda pun tetap ketahuan.

## Saat akun berhenti berbagi

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` mengeluarkan satu akun dari grup, sedangkan `ccam group set default --remove history` membuat seluruh grup berhenti membagikan sebuah item. Pada kedua cara ini, tautan dihapus dan akun mendapat salinan sendiri dari isi grup saat itu; server MCP grup dimasukkan ke `.claude.json` akun itu sendiri, di samping server yang sudah ada di sana. Tambahkan `--fresh` jika ingin mulai dari kosong; rencana lalu mencantumkan server MCP yang tidak lagi dimuat. Folder yang diimpor, seperti `~/.claude`, selalu mendapat salinan. Grup tetap menyimpan isinya untuk akun lainnya.

## Menyalin penyiapan yang sudah ada

Jika Anda sudah memakai Claude Code sebelum ada ccam, pengaturannya tersimpan di `~/.claude` dan server MCP-nya di `~/.claude.json`. `ccam migrate` menyalin semuanya ke grup, sehingga setiap akun yang membagikan item itu ikut mendapatkannya:

```sh
ccam migrate
```

ccam menampilkan apa saja yang akan disalin dan bertanya dulu. ccam hanya membaca `~/.claude`, tidak pernah menyalin login, dan hanya menyalin riwayat percakapan jika diberi `--history`. Daftar periksa, opsi, dan info masuk MCP dibahas di [Menyalin penyiapan yang sudah ada](/features/migrate).

## Server MCP

Claude Code menyimpan server MCP di `.claude.json`, bersama login, jadi file itu tidak bisa dibagikan. Sebagai gantinya, ccam menyimpan server milik grup di `mcp.json` grup itu dan menjalankan Claude Code dengan `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Server yang Anda tambahkan dari dalam sesi dengan `claude mcp add` tetap tinggal di akun itu. Pada peluncuran berikutnya, ccam menyebutkan server itu beserta perintah untuk memindahkannya ke grup (`ccam mcp import work gh`). Server yang memakai OAuth menyimpan info masuknya di login setiap akun, jadi Anda perlu masuk sekali di setiap akun lewat `/mcp`. Perintah, strategi `sync`, dan Remote Control dibahas di [Server MCP bersama](/features/mcp).

## Dua akun di folder yang sama

Akun yang berbagi riwayat percakapan menulis ke file yang sama. Jika Anda memulai sesi Claude Code kedua di folder tempat akun lain dari grup yang sama sedang berjalan, ccam memperingatkan Anda dan menanyakan apakah mau dilanjutkan.

## Cara kerjanya

File yang terlibat:

- `~/.config/ccam/config.toml`: entri `[[group]]`, yaitu `name`, `items`, `members`, dan `dir` jika nama foldernya berbeda.
- `~/.local/share/ccam/profiles/<name>/`: `CLAUDE_CONFIG_DIR` milik akun.
- `~/.local/share/ccam/groups/<folder>/`: salinan bersama.

Saat `config.toml` dibaca, grup setiap akun dipetakan ke satu folder untuk setiap item. Untuk lima akun, pemetaan ini butuh sekitar 25 µs, jadi peluncuran tetap hanya membaca `config.toml`. Konfigurasi yang membuat sebuah akun mendapat satu item dari dua grup dianggap galat, dan tidak ada yang bisa dijalankan sampai konfigurasi itu diperbaiki.

Setiap perubahan dikerjakan pada salinan konfigurasi:

1. Perintah mengubah salinan itu, dan saat itu juga aturan grup diperiksa.
2. ccam membandingkan konfigurasi lama dan baru, lalu membuat rencana untuk setiap akun yang itemnya berubah. Rencana dibuat satu per satu, dan setiap rencana melihat apa yang akan dimasukkan rencana sebelumnya ke folder grup, sehingga hanya akun pertama yang memindahkan salinannya ke sana. Urutan sumber salinan pertama grup: folder grup (jika sudah berisi), akun `--from`, akun default, lalu akun lainnya menurut nomor.
3. ccam menolak jika salah satu akun itu sedang berjalan, bagaimanapun Claude Code dimulai (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), dan juga menolak di Windows tanpa Mode Pengembang jika ada file yang memerlukan tautan.
4. ccam menyelesaikan konflik (dengan bertanya, atau lewat `--prefer`), menampilkan rencana, lalu meminta konfirmasi.
5. Tepat sebelum menyimpan, ccam memeriksa lagi. Jika ada akun yang dimulai selama ccam menunggu jawaban Anda, perubahan dihentikan; perubahan juga dihentikan jika proses ccam lain sempat mengubah grup yang sama di sela waktu itu (`the groups changed while this plan waited; nothing was moved, make the change again`). Konfigurasi baru disimpan sebelum ada yang dipindahkan, dan perubahan itu dicatat di `~/.local/state/ccam/group-change.json`. Jika ada langkah yang berhenti di tengah jalan, catatan itu tetap ada: `ccam doctor --fix` menuntaskan perubahan sesuai urutannya, dengan jawaban yang sudah Anda berikan, termasuk langkah MCP. Sampai saat itu, perubahan grup lain tidak bisa dimulai (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Langkah MCP dijalankan lebih dulu. Jika ada akun yang mengeluarkan ekstensi dari grup, setiap path di daftar plugin grup yang melewati folder sebuah akun diarahkan ke folder grup (`group plugin lists:` di rencana). Setelah itu, rencana dijalankan berurutan. Setiap langkah memindahkan data ke grup atau ke folder cadangan; hanya file yang identik dengan salinan grup yang dihapus alih-alih dicadangkan.

ccam punya daftar izin (allow list) berisi path yang dicakup setiap item. Apa pun yang tidak ada di daftar itu tidak akan pernah sampai ke grup. ccam juga menyebut `.credentials.json` dan `.claude.json` secara tegas sebagai file yang tidak pernah dibagikan, dan berhenti dengan galat internal jika salah satunya sampai muncul di daftar itu. Item `mcp` tidak punya path: daftar server tersimpan di dalam `.claude.json`, jadi [berbagi MCP](/features/mcp) berjalan lewat `mcp.json` milik grup.

Berikut yang terjadi pada satu folder, `projects/`, saat `side` mulai membagikan riwayat dan grup sudah berisi:

<!-- motion:share-on -->

Jika grup belum punya apa pun di path itu, akun tersebut menjadi yang pertama membagikannya, dan foldernya dipindahkan ke sana apa adanya. Jika sudah ada, setiap file yang belum dimiliki grup dipindahkan ke grup, sedangkan file yang ada di kedua sisi tetap di folder akun, sehingga versi grup yang dipertahankan. File yang identik dengan milik grup dihapus, dan rencana menyebutkan file yang berbeda (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Folder akun itu lalu dipindahkan ke `.ccam-backup/<time>/` di dalam folder akun, dan tautan menggantikan tempatnya. Jika entri di grup ternyata berupa tautan ke entri milik akun yang bergabung, isi akun itulah yang masuk ke grup menggantikan tautan tersebut. File percakapan dinamai menurut ID sesinya, jadi riwayat dari beberapa akun bisa digabung tanpa bentrok. Registri di `plugins/` menyimpan path absolut yang melewati folder akun; ccam mengarahkannya ke folder grup dan menggabungkan entri akun ke registri yang sudah dimiliki grup.

Keluar dari grup membalik arah tautan itu:

<!-- motion:share-off -->

ccam lebih dulu menyalin isi grup saat itu ke `.ccam-backup/incomplete-<name>` di folder akun, dan baru mengganti tautan setelah salinannya lengkap. Jika penyalinan terhenti, tautan tetap di tempatnya dan `ccam doctor --fix` menyalin ulang (rencana penyelesaian seperti itu menampilkan `restore <entry>: … (copied back from the group before a stop)`). Grup tetap menyimpan isinya untuk akun lainnya.

- ccam hanya menghapus tautan jika tautan itu masih mengarah ke folder grup seperti saat rencana dibuat. Path yang sudah berubah sejak itu, misalnya kini berupa file sungguhan di tempat tautan tadi, dibiarkan apa adanya dan perubahan dihentikan.
- Dengan `--fresh`, penyalinan dilewati.
- Akun yang memindahkan sebuah item ke grup yang foldernya masih kosong membawa salinan dari isi yang dilihatnya, jadi file akun itu tidak hilang. Salinan itu disiapkan dulu di `<group>/.ccam-incomplete-<name>` sampai lengkap.
- Akun yang berhenti membagikan MCP tetap memakai server milik grup: server itu dimasukkan ke `.claude.json` akun itu sendiri (cadangannya disimpan), kecuali jika akun sudah punya server dengan nama yang sama, yang lalu dibiarkan apa adanya. Dengan `--fresh`, rencana justru mencantumkan server yang tidak lagi dimuat. Saat akun bergabung lagi, salinan yang tidak diubah siapa pun dihapus.
- Berhenti membagikan `extensions` juga mengarahkan path di daftar plugin grup yang tadinya melewati folder akun yang keluar ke folder grup; bagi akun lain, path yang ditulis ulang itu tetap mengarah ke plugin yang sama.

Satu file yang ada di kedua sisi dengan isi berbeda dianggap konflik:

<!-- motion:share-conflict -->

Untuk file tunggal seperti `settings.json`, Anda yang memilih; di dalam folder, salinan grup yang dipertahankan, dan rencana menyebutkan file yang berbeda. Pilihannya bergantung pada jenis file, dan pilihan pertama adalah default-nya:

| File | Pilihan |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| File `.json` lainnya | `keep group`, `use mine`, `merge JSON` |
| Semua file lain | `keep group`, `use mine` |

`merge JSON` menggabungkan objek secara rekursif, menyatukan array tanpa duplikat, dan mempertahankan nilai grup jika kedua sisi memberi nilai berbeda untuk kunci yang sama, sehingga akun lain tidak melihat perubahan apa pun. Setiap pilihan selain `keep group` lebih dulu menyimpan salinan grup di `.ccam-backup/<time>/group/` milik akun. File Anda sendiri selalu masuk ke cadangan.

Di setiap peluncuran, ccam mencocokkan setiap path di daftar itu dengan grup akun, hanya dengan `lstat` dan `readlink`. Tautan yang hilang langsung dibuat. File sungguhan di tempat yang seharusnya berisi tautan, tautan yang mengarah ke tempat yang salah, atau tautan basi menghentikan peluncuran dan mengarahkan Anda ke `ccam doctor --fix`.

### Mengganti nama, menghapus, dan format lama

- `ccam group rename` hanya mengubah konfigurasi. Folder tetap memakai nama lamanya dan grup mencatatnya sebagai `dir`, jadi tidak ada yang dipindahkan dan tidak ada yang bisa hilang.
- `ccam group remove` menolak menghapus grup yang masih punya anggota, kecuali Anda menambahkan `--leave`. Dengan opsi itu, setiap akun mendapat salinan, dan folder grup dipindahkan ke `~/.local/share/ccam/trash/` kecuali masih dipakai grup lain.
- Sebelum ada grup, `config.toml` menyimpan tabel `[profile.share]` untuk setiap akun. ccam membaca format itu sebagai grup tanpa memindahkan apa pun. Saat pertama kali menyimpan, ccam menulis format baru dan menyimpan file lama sebagai `config.toml.bak`. Item yang dibagikan oleh akun yang sama menjadi satu grup yang dinamai menurut foldernya; sisanya mendapat nama seperti `default-history` dan tetap memakai folder yang sama.

### Di Windows

Windows hanya membuat tautan simbolik dalam Mode Pengembang (Pengaturan > Sistem > Untuk pengembang) atau untuk administrator. Tanpa hak itu, folder bersama dibuat sebagai directory junction, yang bagi Claude Code bekerja sama saja. File bersama (`settings.json`, `CLAUDE.md`, `history.jsonl`) hanya bisa berupa tautan simbolik, jadi perubahan grup yang memerlukannya ditolak sebelum ada yang dipindahkan. Karena alasan yang sama, `ccam add` pertama di Windows membuat grup `default` hanya dengan `mcp` dan `extensions` dan memberitahukannya, sedangkan `ccam add --group` ke grup yang membagikan pengaturan, memori, atau riwayat ditolak.

## Jika ada yang rusak

```sh
ccam doctor
ccam doctor --fix
```

Jika path bersama berubah menjadi file biasa, misalnya setelah Anda memulihkan cadangan secara manual, ccam berhenti sebelum menjalankan Claude Code dan mengarahkan Anda ke `ccam doctor --fix`. Perbaikan ini menautkan path itu lagi ke grup: file itu menjadi salinan grup jika grup belum punya; jika sudah punya, grup mempertahankan salinannya sendiri, dan file Anda dipindahkan ke cadangan yang disebutkan `--fix`. Perubahan grup yang berhenti di tengah jalan juga dituntaskan oleh `ccam doctor --fix` ([Memeriksa dan memperbaiki](/features/doctor)).

## Keamanan dan kasus khusus

- **Akun yang sedang berjalan.** Perubahan ditolak selama Claude Code berjalan sebagai salah satu akun yang filenya dipindahkan, karena sesi itu terus menulis ke file tersebut, entah dimulai lewat ccam atau tidak (`claude` biasa, IDE, sesi latar belakang). Pemeriksaan ini diulang tepat sebelum menyimpan. Keluar dan bergabung hanya memengaruhi akun yang disebutkan; berhenti membagikan `extensions` juga menulis ulang path di daftar plugin grup, tanpa mengubah artinya bagi akun lain. `--dry-run` tetap menampilkan rencana.
- **Cadangan.** Setiap rencana mendapat folder `.ccam-backup/<time>/` sendiri di folder akun. ccam tidak pernah menghapusnya.
- **Tautan buatan Anda sendiri.** Jika path sudah berupa tautan yang Anda buat, misalnya ke repositori dotfiles, dan grup masih kosong, ccam menyalin target tautan itu ke grup dan memindahkan tautannya ke cadangan. Targetnya tidak disentuh.
- **Folder yang diimpor.** Akun yang didaftarkan di tempatnya dengan `ccam import` (seperti `~/.claude`) diubah langsung di tempat itu, sehingga `claude` biasa juga melihat perubahannya; rencana menyebutkan hal ini. Saat keluar dari grup, akun seperti ini selalu mendapat salinan, bahkan dengan `--fresh`, dan `ccam remove` juga mengeluarkannya dari grup dengan cara itu sebelum melupakan akun tersebut. Selama akun itu menjadi anggota grup, file bersamanya tinggal di folder grup, jadi hapus dulu akunnya (atau keluarkan dari grup) sebelum Anda menghapus `~/.local/share/ccam`.
- **Dua akun di satu folder.** Akun yang berbagi riwayat menulis ke file yang sama. Jika akun kedua dimulai di folder tempat satu akun sudah berjalan, ccam memperingatkan dan bertanya dulu.
- **Suntingan manual.** Jika `members` mencantumkan nama yang bukan akun, ccam mengabaikannya dan `ccam doctor` melaporkannya. Nama `local`, `on`, `off`, dan `none` tidak bisa dipakai sebagai nama grup.

## Terkait

- [Server MCP bersama](/features/mcp)
- [Menyalin penyiapan yang sudah ada](/features/migrate)
- [Dasbor](/features/dashboard)
- [Cara kerja ccam](/docs/how-it-works)
- [Referensi perintah](/docs/commands)
