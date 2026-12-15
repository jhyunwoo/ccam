---
title: "Menyalin penyiapan yang sudah ada"
description: "Salin pengaturan, CLAUDE.md, ekstensi, dan server MCP dari ~/.claude yang sudah ada ke grup ccam dengan ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Jika Anda sudah memakai Claude Code sebelum ada ccam, penyiapan Anda tersimpan di `~/.claude` dan `~/.claude.json`. `ccam migrate` menyalinnya ke grup berbagi, sehingga setiap akun yang membagikan item itu lewat grup tersebut langsung memakai penyiapan yang sudah Anda punya. Folder sumber hanya dibaca, dan `claude` biasa tetap berjalan seperti sebelumnya. Jalankan perintah ini sekali setelah `ccam add` pertama; jika `~/.claude.json` berisi server MCP, `ccam add` pertama menyebutkan server itu dalam tip yang ditampilkannya.

Setelah itu, [dasbor](/features/dashboard#copying-what-claude-gained) memantau `~/.claude` dengan sendirinya: saat sebuah tool memasang skill, plugin, atau server MCP di sana, dasbor menawarkan untuk menyalin yang baru itu ke setiap akun. `ccam migrate` tetap menjadi cara untuk menyalin secara manual, item demi item atau ke grup yang Anda sebut.

## Penggunaan

### Menyalin dengan daftar periksa

```sh
ccam migrate
```

`ccam migrate` menyalin dari `~/.claude` ke grup `default`. Jika dijalankan di terminal tanpa opsi item dan tanpa `--yes`, ccam lebih dulu menampilkan daftar periksa:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Spasi (atau `x`) mencentang atau menghapus centang item di bawah kursor, tombol panah atau `j`/`k` memindahkan kursor, Enter menampilkan rencana, dan Esc, `q`, atau Ctrl+C menampilkan `Cancelled.`. Item yang tidak ada isinya di sumber ditandai `not found`. Jika Anda menghapus semua centang, ccam menampilkan `Nothing selected.` lalu berhenti.

Setelah itu, ccam menampilkan rencana dan bertanya sebelum menyalin:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Grup hanya memengaruhi akun anggotanya, dan hanya untuk item yang dibagikannya, jadi ringkasan mencantumkan akun-akun di grup itu. Jika grup tidak membagikan salah satu item yang disalin, atau ada akun yang belum menjadi anggotanya, ccam menampilkan perintah `ccam group set <group> --add <items>` dan `ccam group join <group> <accounts>` untuk mengubahnya.

### Melihat pratinjau rencana

```sh
ccam --dry-run migrate
```

`--dry-run` menampilkan rencana dan berhenti sebelum ada pertanyaan atau penyalinan. Daftar periksa tetap muncul, jadi Anda bisa melihat pratinjau pilihan tertentu.

### Memilih item tanpa daftar periksa

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Opsi item hanya menyalin item yang Anda sebutkan, dan ccam tidak menampilkan daftar periksa:

- `--settings`: `settings.json`;
- `--memory`: `CLAUDE.md` global;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, dan `rules/`;
- `--mcp`: server MCP pengguna (`mcpServers` di `.claude.json`);
- `--history`: riwayat percakapan (`projects/` dan `history.jsonl`).

`-y` atau `--yes` menyalin tanpa bertanya, dan jika ada konflik, salinan grup yang dipertahankan. Jika Anda tidak memakai opsi item dan ccam tidak menampilkan daftar periksa, karena tidak ada terminal atau karena Anda memakai `--yes`, ccam menyalin semuanya kecuali riwayat percakapan. Riwayat tidak disertakan secara default karena `projects/` bisa berukuran besar.

### Menyalin dari folder lain atau ke grup lain

```sh
ccam migrate ~/.claude-work --group work
```

Argumen folder menentukan folder Claude Code yang menjadi sumber salinan; tanpa argumen ini, ccam memakai `~/.claude`. `-g` atau `--group` menentukan grup tujuan; tanpa opsi ini, tujuannya `default`. Nama `on`, `off`, `local`, dan `none` ditolak, misalnya dengan `"off" cannot be a group name`.

## Cara kerjanya

ccam menyusun rencana lengkap sebelum menyalin apa pun: memilih item, membaca sumber dan grup, lalu merencanakan setiap path. Tidak ada yang ditulis sampai Anda mengonfirmasi.

1. **Mencari sumber.** ccam menolak path yang tidak ada, bukan folder, atau tidak berisi entri Claude Code yang dikenal. Jika hanya menyalin server MCP, `~/.claude` yang kosong atau tidak ada pun tidak masalah, asalkan `~/.claude.json` berisi server. ccam mencari `.claude.json` milik folder itu: di dalam folder tersebut, atau, untuk `~/.claude` yang tidak berisi file itu, `~/.claude.json` di sampingnya. Di situlah Claude Code menyimpannya jika `CLAUDE_CONFIG_DIR` tidak diatur.
2. **Memetakan item ke path.** Setiap path berasal dari daftar izin yang sama dengan yang dipakai grup. Server MCP dibaca dari `.claude.json` dengan memindai satu kunci itu saja, bukan dengan mem-parse seluruh file.
3. **Menyalin, tidak pernah memindahkan.** File masuk ke `~/.local/share/ccam/groups/<group>/` lewat file sementara di samping target yang kemudian diganti namanya, jadi penyalinan yang terputus tidak pernah meninggalkan file setengah jadi. Server MCP masuk ke `mcp.json` grup sambil memegang lock-nya: server yang ditambahkan proses ccam lain di sela waktu itu tetap dipertahankan, dan salinan yang dibuat untuk [Remote Control](/guides/remote-control) diperbarui sesudahnya.

Setiap item memetakan satu path sumber ke satu path grup:

<!-- motion:migrate-items -->

Dua baris riwayat digambar putus-putus karena hanya disalin dengan `--history`. `.credentials.json` dan `.claude.json` ada di daftar ccam untuk file yang tidak pernah dibagikan, jadi keduanya tidak pernah sampai ke grup: ccam berhenti dengan galat internal jika salah satunya sampai muncul di antara path, dan penelusuran folder melewati keduanya berdasarkan nama.

ccam memberi setiap path sebuah status, dan status itulah yang dijelaskan setiap baris rencana:

<!-- motion:migrate-states -->

- **Tidak ada**: tidak ada di sumber, atau berupa file padahal yang diharapkan folder. Dicantumkan sekali per item sebagai `not found, skipped`.
- **Tertaut**: path sumber sudah mengarah ke salinan grup, misalnya jika sumbernya folder profil ccam.
- **Sama**: grup sudah punya isi yang identik.
- **Baru**: grup belum punya, jadi disalin utuh.
- **Gabung**: folder ada di kedua sisi. ccam hanya menambahkan file yang belum dimiliki grup; file yang berbeda dibiarkan seperti yang ada di grup, dan rencana menyebutkan `group copies kept`. Untuk `plugins/`, registri `installed_plugins.json` dan `known_marketplaces.json` digabungkan, dan path plugin absolut ditulis ulang agar mengarah ke folder grup.
- **Konflik**: file ada di kedua sisi dengan isi berbeda. Anda memilih per file: `keep group`, `use mine`, ditambah `merge JSON` untuk file `.json` (penggabungan mendalam yang memenangkan nilai grup jika ada nilai yang bentrok) atau `merge by line` untuk `history.jsonl`. Server MCP yang definisinya berbeda juga dianggap konflik, dengan pilihan `keep group` atau `use mine`. Pilihan pertama dalam daftar menjadi default saat Anda menekan Enter; `--yes` selalu mempertahankan salinan grup.

Daftar periksa ini sejenis dengan yang dipakai `ccam add`; ccam menandai item yang tidak ada dengan memeriksa path dan daftar server MCP.

### Info masuk MCP

Server MCP yang masuk dengan OAuth menyimpan tokennya di file login, yaitu `.credentials.json` di bawah `mcpOAuth`, bukan di daftar server. ccam tidak menyalinnya. Info masuk yang disalin memegang refresh token yang sama dengan aslinya, dan server merotasi token itu saat pembaruan pertama: semua pemegang lainnya, termasuk `~/.claude` sumber, lalu ter-logout dari server tersebut. Karena itu, untuk setiap server yang disalin dan punya info masuk di sumber, baris `sign-ins` di rencana mencantumkan akun grup yang harus masuk sendiri dengan `/mcp`, dan ringkasan mengulanginya. Entri tanpa token bukan info masuk dan tidak dicantumkan, begitu pula akun yang sudah punya info masuk sendiri, atau server yang definisinya dipertahankan grup. Tidak ada file login yang ditulis.

## Keamanan dan kasus khusus

- Sumber hanya dibaca. Tidak ada file di dalamnya yang dipindahkan, ditautkan, atau diubah, dan login sumber tidak pernah ditulis, termasuk di macOS, tempat login itu mungkin dibaca dari Rantai Kunci (Keychain).
- Sebelum file grup diganti, baik karena `use mine`, penggabungan, maupun server MCP baru di `mcp.json` yang sudah ada, salinan grup disimpan di `<group>/.ccam-backup/<time>/`. Nama folder ini unik untuk setiap proses, jadi dua proses dalam detik yang sama tidak saling menimpa cadangan. Ringkasan menampilkan path-nya.
- Dengan `--yes`, setiap konflik mempertahankan salinan grup, dan ccam memberi tahu cara memilih sendiri: jalankan perintah yang sama tanpa `--yes`.
- Jika tidak ada yang akan berubah, ccam menampilkan `Nothing to copy.`; jika setiap konflik mempertahankan salinan grup, `Nothing to copy: the group keeps its own copies.`
- Jika penyalinan gagal di tengah jalan, ccam berhenti dengan `The source folder was not changed. Group files replaced so far are saved in`, diikuti folder cadangan. Jika dijalankan lagi, ccam menyalin file yang belum tersalin sepenuhnya.
- Jika beberapa grup membagikan MCP, perintah yang disarankan `ccam doctor`, `ccam ext`, dan `ccam mcp list` berbunyi `ccam migrate --mcp --group <a|b>`.
- Jika sumbernya tidak ada, perintah berakhir dengan `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Terkait

- [Berbagi antarakun](/features/share)
- [Memeriksa dan memperbaiki](/features/doctor)
- [Memakai beberapa akun Claude Code di satu komputer](/guides/multiple-claude-code-accounts)
- [Memahami CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
