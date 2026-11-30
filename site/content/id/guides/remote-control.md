---
title: "Memakai Remote Control dengan ccam"
description: "Jalankan Remote Control Claude Code sebagai akun mana pun lewat ccam <name> rc, kenali opsinya, alasan ccam menawarkan salinan server MCP, dan atasi masalahnya."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` menjalankan Remote Control Claude Code sebagai akun `work`, jadi Anda bisa mengendalikan sesi di komputer ini dari claude.ai/code atau aplikasi seluler Claude. Cara kerjanya sama seperti `claude rc`, dengan satu perbedaan: jika akun itu berbagi server MCP, ccam bertanya sekali apakah server tersebut perlu disalin ke `.claude.json` akun, karena hanya dari file itulah sesi Remote Control membaca server.

## Memulai

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` menjalankan Remote Control sebagai akun `work`, dan `ccam 2 rc` sebagai akun bernomor 2 di `ccam list`. `remote-control` adalah nama panjang `rc`. [Pintasan](/features/shortcuts) juga bisa dipakai dengan cara yang sama: `ccwork rc` sama dengan `ccam work rc`. Jalankan perintah ini di folder tempat Anda ingin bekerja, lalu buka claude.ai/code atau aplikasi Claude yang sudah login dengan akun Claude yang sama seperti `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Opsi setelah `rc` diteruskan ke Remote Control apa adanya: `--name laptop` memberi nama sesi yang tampil di claude.ai/code, dan `--spawn worktree` menjalankan setiap sesi baru di git worktree-nya sendiri ([opsi Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` yang ditulis sebelum nama akun mencetak perintahnya tanpa menjalankannya ([opsi ccam](#ccam-options-and-settings)).

## Opsi

Ada dua jenis opsi di sini. Opsi milik ccam ditulis sebelum nama akun atau diatur di pengaturan ccam, sedangkan opsi Remote Control ditulis setelah `rc` dan sampai ke Claude Code tanpa diubah.

### Opsi dan pengaturan ccam

| Opsi atau pengaturan | Fungsinya | Default |
| --- | --- | --- |
| `--dry-run` (sebelum nama akun) | Mencetak variabel lingkungan dan perintahnya, serta pemberitahuan MCP jika ada. Tidak bertanya dan tidak menyalin apa pun | nonaktif |
| `mcp_strategy = "sync"` di bagian atas `~/.config/ccam/config.toml` | Menyalin server grup ke `.claude.json` sebelum setiap peluncuran, baik Remote Control maupun bukan, jadi tidak pernah ada pertanyaan | `"flag"` |
| `ccam group leave <group> work` | Mengeluarkan akun dari grup yang berbagi MCP dengannya. Server grup disalin ke `.claude.json` akun itu sebagai server miliknya sendiri, jadi Remote Control mendapatkannya dan tidak ada pertanyaan. Dengan `--fresh`, akun mulai hanya dengan server miliknya sendiri | di `default` |

Jika akun berbagi server MCP, tetapi `.claude.json`-nya belum berisi daftar server grup yang terbaru, atau ada server salinan yang hilang dari file itu, ccam bertanya `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` menyalin server itu, sedangkan `N` atau Enter memulai tanpa server tersebut.

### Opsi Remote Control

Semua yang ditulis setelah `rc` menjadi urusan Claude Code. Berikut opsi `claude remote-control` di Claude Code 2.1.304; `ccam work rc --help` mencetak daftar untuk versi Anda.

| Opsi | Fungsinya |
| --- | --- |
| `--name <name>` | Nama sesi yang tampil di claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Awalan untuk nama sesi yang dibuat otomatis (default: nama host) |
| `-c`, `--continue` | Menyambung lagi ke sesi yang terakhir dicatat Remote Control untuk folder ini, dalam rentang sekitar 4 jam |
| `--session-id <id>` | Menyambung lagi ke sesi tertentu |
| `--permission-mode <mode>` | Mode izin untuk sesi baru: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk`, atau `plan` |
| `--spawn <mode>` | `same-dir` (default), `worktree` (satu git worktree per sesi), atau `session` (satu sesi saja, lalu keluar saat sesi itu berakhir) |
| `--capacity <N>` | Jumlah maksimum sesi yang berjalan bersamaan dalam mode `same-dir` dan `worktree` (default 32) |
| `--[no-]create-session-in-dir` | Membuat sesi pertama di folder saat ini ketika dimulai (default aktif) |
| `--[no-]chrome` | Claude in Chrome untuk sesi baru (default nonaktif) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Output debug dan output terperinci |

ccam membaca perintah Claude Code dengan cara yang sama seperti Claude Code, yaitu melewati opsi beserta nilainya, sehingga `ccam work rc --name laptop` dan `ccam work --model opus rc` sama-sama menjalankan Remote Control. Opsi yang tidak dikenal ccam dianggap tidak punya nilai. Supaya aman, tulis `rc` tepat setelah nama akun.

## Yang dilakukan ccam

Peluncuran ini melewati jalur yang biasa ([Berpindah akun](/features/launch)), dengan satu perbedaan di langkah MCP:

<!-- motion:launch-rc -->

1. ccam mencari akun, memeriksa tautan berbaginya, dan menemukan lokasi `claude`, sama seperti peluncuran lainnya.
2. ccam melihat bahwa perintahnya `rc` atau `remote-control`, lalu tidak menyertakan `--mcp-config`.
3. Jika akun berbagi server MCP, ccam membandingkan `mcp.json` grup dengan `sync-stamp` di `~/.local/state/ccam/mcp/work/`, dan memastikan setiap server grup masih ada di `.claude.json`. Jika `.claude.json` sudah berisi server yang terbaru, atau grup tidak punya server sama sekali, ccam langsung melompat ke langkah 6.
4. Jika tidak, ccam menyebutkan server yang tidak akan didapat sesi Remote Control:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Jika jawabannya `y`, ccam menyimpan cadangan `.claude.json`, memegang lock milik Claude Code sendiri, menambahkan server grup ke `mcpServers`, dan tetap mempertahankan server lain milik akun. Jika akun punya server sendiri dengan nama yang sama seperti server grup, ccam mempertahankan server milik akun dan memberitahukannya. Jika jawabannya `N`, tidak ada terminal, atau akun sedang berjalan, ccam tidak mengubah apa pun dan memberitahukannya:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. ccam mencatat sesi, mengisi `CLAUDE_CONFIG_DIR` dengan folder akun, lalu menggantikan dirinya dengan `claude rc` melalui `exec`.

Setelah itu, Remote Control terus berjalan sebagai server. Setiap sesi yang dimulainya untuk Anda adalah proses anak dari server itu, jadi sesi tersebut berjalan sebagai `work`: dengan login, pengaturan, dan riwayat percakapan `work`, dan penggunaannya dihitung ke batas penggunaan `work`. ccam menganggap akun itu sedang berjalan selama server Remote Control yang dijalankannya masih aktif. Server yang dijalankan dengan `claude remote-control` biasa hanya dihitung selama punya sesi; ccam tidak bisa melihat server yang belum punya sesi.

Dry run memperlihatkan perbedaannya. Peluncuran biasa membawa server grup sebagai argumen, sedangkan Remote Control tidak:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Mengapa begini cara kerjanya

**Remote Control tidak menerima `--mcp-config`.** Pada peluncuran biasa, ccam menyerahkan server grup ke Claude Code sebagai `--mcp-config=<path>` dan tidak pernah menulis ke file Claude Code. `claude remote-control` menolak opsi itu jika ditulis sebelum nama perintahnya, dan tidak menerima opsi apa pun setelahnya. Akibatnya, sebelum ccam 0.6.0, `ccam work rc` gagal untuk setiap akun yang berbagi server MCP. Sekarang ccam tidak lagi menyertakan opsi itu.

**Sesinya hanya membaca server dari `.claude.json`.** Sesi yang dimulai Remote Control tidak mewarisi opsi dari baris perintah. Satu-satunya tempat sesi itu menemukan server MCP pengguna adalah `.claude.json` akun. File itu juga menyimpan detail login akun dan status per folder, jadi ccam tidak bisa menautkannya ke salinan bersama seperti yang dilakukannya pada `settings.json`. Menyalin server ke file itu adalah satu-satunya cara agar sesi mendapat daftar server bersama.

**ccam bertanya sebelum menulis.** Dengan strategi flag yang menjadi default, ccam tidak menyentuh `.claude.json` saat peluncuran. Remote Control adalah satu-satunya peluncuran yang mengharuskan ccam menulis ke sana, jadi ccam bertanya dulu, menyimpan cadangan, dan tidak menyentuh apa pun selain `mcpServers`. (Di luar peluncuran, keluar dari atau bergabung ke berbagi MCP, serta `ccam mcp import`, juga menulis ke file itu, seperti yang tertulis di rencananya.)

**ccam tidak menulis selama akun sedang berjalan.** Claude Code menulis ulang `.claude.json` selama sesi berlangsung, sehingga perubahan dari luar bisa hilang atau tertimpa. Karena itu, ccam melewati penyalinan jika ada sesi akun itu yang sedang berjalan, termasuk server Remote Control lain dan Claude Code yang dijalankan tanpa ccam.

**ccam bertanya sekali untuk setiap perubahan.** Setelah penyalinan, `sync-stamp` menyimpan waktu modifikasi `mcp.json` grup. ccam baru bertanya lagi jika file itu berubah, misalnya setelah `ccam mcp add`, atau jika ada server salinan yang hilang dari `.claude.json`. Jika Anda menjawab `N`, belum ada salinan, jadi ccam bertanya di setiap peluncuran Remote Control.

**`ccam mcp` menjaga salinan tetap terbaru.** Jika namanya bentrok, entri di `.claude.json` mengalahkan `--mcp-config`, jadi salinan lama akan menutupi definisi yang lebih baru, bahkan pada peluncuran biasa. Karena itu, `ccam mcp add`, `add-json`, `remove`, dan `import`, serta `ccam migrate`, memperbarui salinan di setiap akun yang sedang tidak berjalan, dan memberi tahu jika ada salinan yang berubah:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Tanpa terminal, jawabannya otomatis tidak.** Remote Control sering dijalankan dari skrip, layanan, atau `nohup`, yang tidak memungkinkan siapa pun menjawab. Dalam situasi itu, ccam memulai tanpa server tersebut alih-alih menunggu.

## Masalah dan solusinya

### Server MCP bersama tidak ada di sesi Remote Control

Pertanyaannya dijawab `N`, tidak ada terminal, atau akun sedang berjalan. Hentikan Remote Control, tutup sesi lain akun itu, lalu jalankan lagi `ccam work rc` di terminal dan jawab `y`. Agar tidak ditanya lagi, atur `mcp_strategy = "sync"` di `~/.config/ccam/config.toml`. Server dalam sesi yang sedang berjalan tidak berubah, jadi mulailah sesi baru setelah penyalinan.

### "Account work is running, so its .claude.json is left alone"

Masih ada sesi `work` yang terbuka: `ccam work` biasa, pintasan, atau server Remote Control lain. Keluar dari sesi itu, lalu jalankan lagi `ccam work rc`. Sesi yang dijalankan akun lain tidak dihitung.

### ccam selalu bertanya

Anda belum menyalin server itu. Jawab `y` sekali, atau atur `mcp_strategy = "sync"`. Jika Anda memang tidak ingin server itu ada di Remote Control, hentikan berbagi MCP dengan akun itu tanpa menyimpan servernya: `ccam group leave default work --fresh`, atau taruh MCP di grup tersendiri yang tidak diikuti akun itu. `ccam group leave` tanpa opsi tambahan menyalin server grup ke `.claude.json` akun, jadi Remote Control tetap mendapatkannya.

### `ccam work rc` langsung gagal dengan galat tentang `--mcp-config`

ccam Anda lebih lama dari 0.6.0 dan masih meneruskan `--mcp-config` ke Remote Control. Jalankan `ccam update`. Pada ccam versi terbaru, galat yang sama berarti ada opsi tak dikenal yang punya nilai ditulis sebelum `rc`, dan ccam mengira nilai itu adalah perintahnya. Tulis `rc` tepat setelah nama akun.

### Perubahan lewat `ccam mcp` tidak sampai ke Remote Control

`ccam mcp add` dan `remove` hanya memperbarui salinan di akun yang sedang tidak berjalan, dan memberitahukannya: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Hentikan Remote Control, lalu jalankan lagi; ccam melihat `mcp.json` yang sudah berubah dan bertanya lagi.

### Server milik saya sendiri yang dipakai, bukan server grup

Jika akun punya server sendiri dengan nama yang sama seperti server grup, proses penyalinan membiarkannya dan memberitahukannya: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Untuk memakai server grup, hapus server milik akun (`claude mcp remove -s user <name>`). Untuk memberikan versi Anda ke semua akun, pindahkan server itu ke grup dengan `ccam mcp import work <server> --force`. Cadangan `.claude.json` ada di `~/.local/state/ccam/mcp/work/backups/`, yang menyimpan lima cadangan terbaru.

### Saya ingin menghapus server yang sudah disalin

`ccam mcp remove <server>` menghapus server dari grup dan dari semua salinannya. Untuk kembali ke keadaan sebelum penyalinan, pulihkan cadangan terbaru dari `~/.local/state/ccam/mcp/work/backups/` saat tidak ada sesi akun itu yang sedang berjalan.

### Remote Control menanyakan apakah folder ini dipercaya, atau keluar tanpa terminal

Kepercayaan folder disimpan per akun di `.claude.json`, jadi folder yang sudah Anda percayai sebagai `personal` masih baru bagi `work`. Jalankan `ccam work` sekali di folder itu dan setujui, lalu jalankan Remote Control di sana.

### "You must be logged in with a Claude account that has a subscription"

Remote Control memerlukan login dengan langganan Claude. Periksa email akun itu di `ccam list`, dan login ulang dengan `ccam login work` jika perlu.

### Sesi tidak muncul di ponsel

Aplikasi Claude atau claude.ai/code sedang login dengan akun Claude yang berbeda. Bandingkan dengan email yang ditampilkan `ccam list` untuk `work`.

### ccam memperingatkan bahwa ada sesi Claude Code lain yang berbagi riwayat percakapan di folder ini

Akun lain dari grup riwayat yang sama sedang berjalan di folder yang sama. Jika kedua akun melanjutkan percakapan yang sama, riwayatnya bisa tercampur. Jawab `y` hanya jika keduanya akan mengerjakan percakapan yang berbeda, atau jalankan Remote Control di folder lain.

## Terkait

- [Berpindah akun](/features/launch)
- [Server MCP bersama](/features/mcp)
- [Berbagi antarakun](/features/share)
- [Menambahkan akun](/features/accounts)
