---
title: "Memeriksa ekstensi"
description: "ccam ext menampilkan skill, perintah, plugin, server MCP, dan hook yang dimuat setiap akun, asal masing-masing, dan apa saja yang rusak."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` menjawab pertanyaan "Mengapa skill (atau server MCP) ini berfungsi di satu akun, tetapi tidak di akun lain?" Untuk setiap akun, perintah ini menampilkan ekstensi yang dimuat Claude Code beserta asalnya: grup berbagi, folder milik akun itu sendiri, atau proyek tempat Anda berada. Di bawah tabel, ada daftar hal yang membuat sebuah ekstensi tidak dimuat seperti yang Anda harapkan. Perintah ini tidak mengubah apa pun.

## Penggunaan

```sh
ccam ext
ccam ext work
```

`ccam ext` menampilkan semua akun berdampingan, sedangkan `ccam ext work` hanya menampilkan `work` (akun bisa disebut dengan nama atau nomor):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

Setiap sel menyebutkan asal item itu di akun tersebut: grup berbagi (`default`), `account` jika item itu ada di folder milik akun sendiri, `local` untuk server MCP yang dimiliki akun khusus untuk folder ini, atau `-` jika akun tidak memilikinya. Plugin yang terinstal tetapi belum diaktifkan menampilkan `(off)` setelah asalnya. `!` menandai item yang bermasalah, dengan penjelasan di bawah tabel; masalah yang bukan milik akun mana pun, seperti server yang hanya dimiliki `claude` biasa, muncul paling akhir tanpa nama akun.

```sh
ccam ext --json
```

`--json` mencetak laporan yang sama untuk skrip (`accounts`, proyek, `problems`), dengan `remote` pada server MCP yang diakses Claude Code lewat jaringan. Jika belum ada akun, laporan tetap dicetak dengan `accounts: []`.

## Yang dibaca

| Jenis | Lokasi | Asal yang ditampilkan |
| --- | --- | --- |
| Skill | setiap folder di `skills/` yang berisi `SKILL.md` | grup yang ditautkan `skills/`, atau `account` |
| Perintah, agen | file `.md` di bawah `commands/` dan `agents/`, dengan subfolder ditulis sebagai `folder/name` | grup, atau `account` |
| Plugin | `plugins/installed_plugins.json`, yang diaktifkan atau dinonaktifkan oleh `enabledPlugins` di pengaturan akun dan proyek; plugin yang diinstal hanya untuk satu proyek hanya muncul di proyek itu | grup, atau `account`; `(off)` jika belum diaktifkan |
| Server MCP | `mcp.json` grup (jika MCP dibagikan), `.claude.json` akun (server miliknya sendiri, dan server yang dimilikinya khusus untuk folder ini), serta server dari plugin akun, sebagai `plugin:<plugin>:<server>` | grup, `account`, atau `local` |
| Hook | `hooks` di `settings.json`, dihitung per event | grup, atau `account` |
| Proyek ini | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json`, dan `.mcp.json` di folder saat ini | dicantumkan sekali; akun yang belum memercayai folder ini mendapat laporan masalah untuk server di `.mcp.json` |

## Masalah yang dilaporkan

- **Tautan rusak**: tautan di `skills/`, `commands/`, atau `agents/` yang targetnya sudah hilang, atau folder bersama (`skills`, `commands`, `agents`, `plugins`) yang tautannya mengarah ke tempat yang tidak ada (perbaiki dengan `ccam doctor --fix`, yang membuat ulang folder grup yang hilang).
- **Folder skill tanpa `SKILL.md`**: Claude Code melewatinya.
- **Server MCP yang didefinisikan berbeda di dua tempat**: `mcp.json` grup dan `.claude.json` akun, atau salah satunya dan `.mcp.json` proyek. Definisi yang identik di kedua tempat (yang ditulis oleh `mcp_strategy = "sync"`) tidak dianggap masalah. Pindahkan server milik akun ke grup dengan `ccam mcp import <account> <server>`.
- **`installed_plugins.json` yang bukan JSON valid**, plugin yang tidak disebut di `enabledPlugins`, dan plugin yang foldernya hilang.
- **Server yang hanya dimuat satu akun**: server yang hanya ada di `.claude.json` akun ini, sehingga tidak dimuat akun lain di grupnya, dan server di cakupan lokal akun untuk folder ini (hasil `claude mcp add` jika tanpa `-s user`). Masing-masing disertai perintah `ccam mcp import` untuk membagikannya. Server di `~/.claude.json` milik `claude` biasa yang tidak dimuat akun mana pun disertai perintah `ccam migrate --mcp`.
- **Server proyek yang menunggu persetujuan**: akun belum memercayai folder ini, jadi Claude Code akan bertanya sekali, dan sampai saat itu server di `.mcp.json` proyek menunggu. Laporan masalahnya menyebutkan tempat menyetujui server itu: `"enabledMcpjsonServers"` di `settings.json` milik akun-akun dalam grup pengaturan, atau milik akun ini. Kepercayaan yang diberikan ke worktree utama sebuah repositori git juga berlaku untuk worktree lainnya.
- **Info masuk dan konektor**: server MCP yang memerlukan info masuk di akun ini padahal akun lain sudah masuk ke server itu (info masuk hanya berlaku untuk satu akun; masuklah dengan `/mcp`), dan konektor claude.ai yang sudah dipakai akun lain tetapi belum dipakai akun ini.

## Keamanan dan kasus khusus

- `ccam ext` tidak mengubah apa pun dan tidak mengirim permintaan jaringan. Perintah ini membaca nama server dan jumlah hook, tidak pernah nilai `env` atau header di definisi MCP. Untuk pemeriksaan info masuk, perintah ini membaca nama info masuk MCP di login setiap akun (di macOS dari Rantai Kunci), tidak pernah tokennya, dan hanya untuk akun yang memuat server yang juga dimuat akun lain.
- Yang ditampilkan adalah apa yang ada di disk. Server yang diblokir oleh pengaturan terkelola (managed settings) tetap muncul; plugin yang dinonaktifkan di pengaturan menampilkan `(off)`.
- Jalankan di folder proyek agar folder `.claude` dan `.mcp.json` proyek itu ikut diperiksa.

## Terkait

- [Berbagi antarakun](/features/share)
- [Server MCP bersama](/features/mcp)
- [Memeriksa dan memperbaiki](/features/doctor)
