---
title: "Server MCP bersama"
description: "Simpan satu daftar server MCP per grup dengan ccam mcp add, add-json, list, remove, dan import, lalu teruskan lewat --mcp-config atau sinkronkan ke tiap akun."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Pakai `ccam mcp` untuk menambahkan server MCP sekali saja bagi semua akun, dan `ccam mcp import` untuk membagikan server yang Anda tambahkan dari dalam satu sesi ke akun lainnya. Claude Code menyimpan server MCP pengguna di `.claude.json`, file yang juga menyimpan login akun, jadi file itu tidak bisa dibagikan antarakun. Sebagai gantinya, ccam menyimpan server bersama di file grup, `mcp.json`, dan meneruskannya ke setiap akun di grup itu saat peluncuran.

## Penggunaan

`ccam mcp list` tidak mengubah apa pun dan menerima `--dry-run`; `add`, `add-json`, `remove`, dan `import` menolak opsi itu tanpa mengubah apa pun. `-h` atau `--help` setelah salah satu subperintah ini menampilkan bantuannya.

### Menambahkan server

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` menambahkan server lokal (stdio): Claude Code menjalankan perintah setelah `--` beserta argumennya. `-e` atau `--env KEY=VALUE` memberi perintah itu sebuah variabel lingkungan dan bisa diulang.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` menambahkan server jarak jauh yang diakses Claude Code lewat jaringan. `--transport` menentukan caranya: `http` (default) atau `sse`. `--header 'Name: value'` mengirim header HTTP di setiap permintaan, misalnya token, dan bisa diulang. `add` memerlukan perintah setelah `--` atau `--url`; tanpa salah satunya, perintah ini gagal dengan `a command to run (after --) or --url is required`. `--header` hanya berlaku untuk server `--url`, dan `--env` hanya untuk server perintah.

Perubahan berlaku mulai peluncuran berikutnya di setiap akun; sesi yang sedang berjalan tetap memakai server yang ada saat sesi itu dimulai:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Jika nama yang ditambahkan sudah ada di grup, definisinya diganti dan ccam menampilkan `updated`, bukan `added`. Server hanya sampai ke sebuah akun jika akun itu anggota grup tersebut dan grupnya membagikan MCP (`ccam group set <group> --add mcp`); jika grup tidak membagikan MCP, `add` memberitahukannya.

### Menambahkan server dari JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` menerima JSON yang sama dengan `claude mcp add-json`. Definisinya harus berupa objek yang berisi `command` atau `url`.

### Memilih grup

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` atau `--group` menaruh server di grup lain. Tanpa opsi ini, `add`, `add-json`, dan `remove` memakai satu-satunya grup tempat akun berbagi MCP, jika memang hanya ada satu; jika tidak, yang dipakai adalah `default`. `import` selalu memakai grup tempat akun tersebut berbagi MCP, dan `list` menampilkan semua grup, jadi `-g` tidak berpengaruh pada keduanya.

### Menampilkan dan menghapus server

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` menampilkan server di setiap grup:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Di bawah daftar grup, perintah ini menyebutkan setiap server yang tidak sampai ke akun lain:

- `only in account work: pg` untuk server yang ditambahkan sebuah akun untuk dirinya sendiri;
- `only in account side, for /home/me/code/app only: notes` untuk server yang ditambahkan khusus untuk satu folder (`claude mcp add` biasa, lihat di bawah);
- `account work has its own …, used in its sessions in place of the group's` jika server milik akun memakai nama yang sama dengan server grup;
- `.mcp.json` di folder ini, dengan daftar akun yang belum menyetujuinya (`waiting for approval in`);
- server yang ditandai `in no account, only in ~/.claude.json (plain claude's)`, beserta perintah [`ccam migrate --mcp`](/features/migrate) yang menyalinnya.

`ccam mcp remove ctx` menghapus server dari grup, juga dari salinan yang dibuat peluncuran Remote Control di `.claude.json` setiap akun.

### Membagikan server milik akun

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` memindahkan server yang hanya dimiliki `work`, termasuk yang khusus untuk satu folder, ke grup tempat akun itu berbagi MCP, lalu menghapusnya dari `.claude.json` milik akun setelah membuat cadangan. Server yang namanya sudah dipakai grup untuk definisi lain dilewati. `--force` justru mengganti definisi milik grup, setelah menyimpan `mcp.json` yang lama, dan `--keep-local` membiarkan entrinya tetap ada di `.claude.json` akun ([caranya](#leaving-and-joining)).

## Cara kerjanya

File yang terlibat:

- `~/.local/share/ccam/groups/<group>/mcp.json`: server bersama, dalam bentuk `{"mcpServers": {…}}`, yaitu format yang dibaca `--mcp-config`. File ini ditulis lewat file sementara dan rename, dengan mode `0600` karena entri server sering berisi kunci API, dan hanya sambil memegang lock `<group>/.mcp.json.lock`, sehingga dua perintah `ccam mcp add` yang berjalan bersamaan sama-sama tetap menyimpan servernya.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: file milik Claude Code yang berisi server akun. ccam hanya membaca nilai `mcpServers` dengan memindai satu kunci itu saja, dan tidak pernah mem-parse seluruh file di jalur peluncuran.
- `~/.local/state/ccam/mcp/<name>/`: file `seen`, `sync-stamp` (berisi hash setiap salinan yang ditulis ccam, agar ccam bisa membedakan salinan yang tidak diubah siapa pun dari salinan yang sudah Anda sunting), `sync-checked` (apa yang terakhir dilihat strategi sync), `kept` (server yang dipertahankan akun saat berhenti berbagi MCP), dan cadangan `.claude.json`.

Ada dua strategi, yang diatur dengan `mcp_strategy` di `~/.config/ccam/config.toml`. Default-nya adalah strategi flag:

<!-- motion:mcp-flag -->

1. ccam mencari grup MCP akun itu dan memastikan `mcp.json` grup ada dengan satu `stat`, tanpa mem-parse isinya.
2. ccam menaruh `--mcp-config=<path>` tepat setelah `claude`, sebelum argumen Anda sendiri, sehingga `--mcp-config` atau `--strict-mcp-config` milik Anda tetap berlaku di atasnya.
3. ccam memeriksa apakah `.claude.json` akun berubah sejak peluncuran terakhir, dan hanya jika berubah, ccam mem-parse server di dalamnya.
4. ccam menggantikan dirinya dengan Claude Code (`exec`).

Argumen itu ditaruh tepat setelah `claude`, sebelum argumen Anda:

<!-- motion:launch-mcp -->

Path diteruskan sebagai satu argumen, `--mcp-config=<path>`, bukan dua. `--mcp-config` milik Claude Code menerima beberapa nilai, jadi `claude --mcp-config a.json "prompt"` akan membaca prompt sebagai file konfigurasi kedua dan gagal dengan `MCP config file not found`. Bentuk satu argumen menghindari masalah ini, sehingga prompt atau subperintah sesudahnya tetap berfungsi. ccam membaca subperintah Claude Code dari argumen dengan cara yang sama seperti Claude Code, yaitu melewati opsi beserta nilainya, dan tidak menambahkan flag itu jika Claude Code menolaknya: untuk `remote-control` atau `rc` (lihat di bawah), untuk perintah sesi latar belakang yang ditulis paling depan (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), dan untuk `ccam work mcp list`, `get`, dan `remove`. Untuk ketiga perintah terakhir itu, ccam menyebutkan server grup di error standar:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Semua subperintah lain dan semua sesi tetap mendapat flag itu. Claude Code memuat server dari `--mcp-config` sebagai tambahan bagi server milik akun; jika namanya bentrok, entri di `.claude.json` yang menang. Strategi flag hanya menulis ke `.claude.json` untuk Remote Control, saat akun berhenti atau kembali berbagi MCP ([di bawah](#leaving-and-joining)), dan untuk `ccam mcp import`.

`claude remote-control` (`rc`) tidak menerima `--mcp-config`, dan sesinya hanya membaca server dari `.claude.json`. Untuk `ccam work rc`, ccam tidak menambahkan flag itu, dan jika berjalan di terminal, ccam bertanya apakah server grup perlu disalin ke `.claude.json`, dengan cadangan, seperti yang dilakukan strategi `sync`. Pertanyaan ini terus muncul sampai salinan itu ada, lalu muncul lagi hanya setelah `mcp.json` grup berubah atau ada server salinan yang hilang ([Remote Control](/guides/remote-control#what-ccam-does)). Karena salinan seperti itu mengalahkan `--mcp-config` jika namanya bentrok, `ccam mcp add`, `add-json`, `remove`, dan `import` ikut memperbarui salinan yang dipegang akun lain di grup itu:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

Baris `✓ Updated` hanya muncul jika ada salinan yang berubah. Salinan yang dibuat ccam versi lama diperbarui dengan cara yang sama, begitu pula salinan setelah `ccam migrate`.

Server yang ditambahkan dari dalam sesi dengan `claude mcp add` hanya masuk ke `.claude.json` milik akun itu. `claude mcp add` biasa memakai cakupan lokal: server hanya dimuat untuk akun itu di folder itu saja (`-s user` membuatnya tersedia bagi akun itu di semua folder). ccam tidak bisa melihat penambahan ini saat terjadi, karena Claude Code sudah menggantikan proses ccam, jadi ccam memeriksanya pada peluncuran berikutnya. File `seen` menyimpan waktu modifikasi `.claude.json` dan nama server yang sudah pernah dilaporkan. Jika waktunya berbeda, ccam membandingkan nama-nama itu dengan grup dan menampilkan petunjuk sekali untuk setiap server baru, tanpa menunggu input, di kedua strategi:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

Petunjuk ini juga menyebutkan server akun yang namanya sama dengan server grup, karena di sesi akun itu, server akunlah yang menang.

Dengan `mcp_strategy = "sync"`, server muncul di `claude mcp list` dan `/mcp` sebagai server pengguna biasa, dan ccam menuliskannya ke `.claude.json` setiap akun sebelum peluncuran:

<!-- motion:mcp-sync -->

1. ccam membandingkan waktu modifikasi `mcp.json` grup dengan `sync-stamp`, dan `.claude.json` akun dengan apa yang terakhir dilihatnya. Jika keduanya tidak berubah, tidak ada hal lain yang terjadi. Jika ada yang berubah, ccam juga memastikan setiap server grup masih ada di `.claude.json`, dan mengembalikan salinan yang hilang (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. ccam mengambil lock milik Claude Code sendiri, yaitu folder `.claude.json.lock` di samping file itu, yang dibuat dengan `mkdir`. ccam menunggu paling lama 2 detik dan menganggap lock yang berumur lebih dari 10 detik sudah basi, sama seperti pustaka lock milik Claude Code.
3. ccam mencadangkan `.claude.json` saat ini ke `backups/` di folder status dan hanya menyisakan 5 cadangan terbaru.
4. ccam menetapkan setiap server grup di `mcpServers`, menghapus server yang dulu ditulisnya tetapi sudah tidak ada di grup, lalu menulis file secara atomik dengan mode aslinya, hanya jika ada yang berubah. ccam hanya mengubah atau menghapus salinan yang ditulisnya sendiri dan tidak diubah siapa pun sejak itu. Jika akun punya server sendiri dengan nama yang sama dengan server grup, ccam mempertahankan server milik akun dan memberitahukannya sekali: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. ccam mencatat stamp baru beserta hash setiap salinan, lalu Claude Code dimulai tanpa `--mcp-config`.

Sinkronisasi dilewati, dengan pesan `ccam: account work is already running, skipping MCP sync`, jika ada sesi akun itu yang sedang berjalan, bagaimanapun Claude Code dimulai, karena Claude Code menulis ulang `.claude.json` selama berjalan. Sinkronisasi yang gagal menampilkan `ccam: MCP sync failed (launching anyway): …`, dan peluncuran tetap dilanjutkan.

### Keluar dan bergabung

Akun yang berhenti berbagi MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) tetap memakai server grup: rencana menyalinnya ke `.claude.json` akun itu, dengan cadangan, dan server milik akun sendiri yang namanya sama tetap dipertahankan. Dengan `--fresh`, akun tidak mendapat server apa pun, dan rencana mencantumkan server yang tidak lagi dimuat. Saat akun bergabung lagi ke grup yang punya server-server itu, salinan yang dipertahankan dan tidak diubah siapa pun dihapus, supaya perubahan grup selanjutnya sampai ke akun itu.

`ccam mcp import` memindahkan server milik akun ke grupnya:

<!-- motion:mcp-import -->

ccam membaca server milik akun, baik yang berlaku di semua folder maupun yang khusus untuk satu folder, lalu membandingkan masing-masing dengan server grup yang bernama sama, tanpa memedulikan urutan kunci dan spasi. Server folder menjadi server grup untuk semua folder (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); satu nama dengan dua definisi folder yang berbeda ditolak. Server dari plugin tidak ditawarkan, karena plugin itu sendiri yang membawanya. Server yang belum ada di grup, atau yang ada dengan definisi sama, disalin. Server yang definisinya berbeda dilewati, karena definisi grup itulah yang dipakai semua akun lain:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Dengan `--force`, server grup diganti, dan `mcp.json` sebelumnya lebih dulu disimpan ke `.ccam-backup/<time>/mcp.json` di dalam folder grup. Setelah itu, ccam menghapus entri yang sudah disalin dari `.claude.json` akun, baik entri umum maupun entri folder, dalam satu kali tulis, di bawah lock yang sama dan setelah membuat cadangan di folder status. ccam mengunci `mcp.json` grup sejak membaca file itu sampai entri-entri itu dihapus, supaya tidak ada yang menghapus server itu dari grup di sela waktu tersebut. Penguncian ini perlu karena entri milik akun akan mengalahkan entri grup jika namanya bentrok. Dengan `--keep-local`, entri itu tetap ada di `.claude.json` akun.

## Keamanan dan kasus khusus

- **Info masuk.** Server yang masuk dengan OAuth menyimpan tokennya di `.credentials.json` setiap akun (`mcpOAuth`), bukan di daftar server, jadi membagikan server tidak ikut membagikan info masuknya. Masuklah sekali per akun dengan `/mcp`. ccam tidak pernah menyalin info masuk, begitu juga [`ccam migrate`](/features/migrate): refresh token yang disalin akan me-logout semua pemegang lainnya. [`ccam ext`](/features/ext) dan `ccam doctor` menyebutkan server yang sudah punya info masuk di akun lain tetapi belum di akun tersebut, dan `ccam next --continue` memberi tahu server mana yang belum punya info masuk di akun baru. Grup tidak pernah menerima file login.
- **Akun yang sedang berjalan.** `import` tetap menyalin ke grup, tetapi membiarkan entri milik akun yang sedang berjalan dan memberitahukannya; jalankan lagi setelah sesinya selesai. Sinkronisasi melewati akun yang sedang berjalan. Keduanya juga mendeteksi sesi Claude Code yang dimulai tanpa ccam.
- **Salinan untuk Remote Control.** Salinan milik akun yang sedang berjalan tidak disentuh: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Dengan `mcp_strategy = "sync"`, tidak ada yang perlu diperbarui, karena setiap peluncuran sudah menyinkronkan.
- **File rusak.** Jika `.claude.json` bukan JSON yang valid, sinkronisasi membiarkannya dan melaporkan galatnya. Jika lock tidak bisa diambil dalam 2 detik, ccam melaporkan `could not lock … (Claude Code is writing the file)`.
- **Akun yang tidak berbagi MCP.** `import` menolak dan meminta Anda memasukkan akun itu dulu ke grup yang membagikan MCP (`ccam group join <group> side`).
- **Nama grup.** `-g` hanya menerima nama grup; nama itu menjadi folder di bawah `groups/`, jadi nama seperti `../x` ditolak.

## Terkait

- [Berbagi antarakun](/features/share)
- [Menyalin penyiapan yang sudah ada](/features/migrate)
- [Memakai Remote Control dengan ccam](/guides/remote-control)
- [Referensi perintah](/docs/commands)
