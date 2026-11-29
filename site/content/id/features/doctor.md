---
title: "Memeriksa dan memperbaiki"
description: "Periksa tautan berbagi, izin file, login, dan versi Claude Code dengan ccam doctor, lalu perbaiki yang aman diperbaiki dengan ccam doctor --fix."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` memeriksa instalasi ccam Anda: biner Claude Code, folder, login, dan tautan berbagi setiap akun, server MCP bersama, endpoint penggunaan, serta perintah pintasan Anda. `ccam doctor --fix` memperbaiki apa yang bisa diperbaiki tanpa kehilangan data, dan setiap file yang akan digantinya lebih dulu dipindahkan ke folder cadangan. Jalankan perintah ini saat `ccam <name>` berhenti karena masalah tautan berbagi, setelah Anda memulihkan file secara manual, atau setelah Claude Code diperbarui.

## Penggunaan

### Memeriksa semuanya

```sh
ccam doctor
```

`ccam doctor` menjalankan semua pemeriksaan tanpa mengubah apa pun, dan tidak menerima argumen. Baris pertama memberi tanda untuk semua akun sekaligus, jadi Anda sudah tahu letak masalahnya sebelum membaca yang lain. Di bawahnya, setiap akun mendapat satu kotak. Temuan yang tidak terkait akun mana pun (Claude Code, variabel lingkungan, plugin, server MCP, pintasan, aturan folder, grup dan pengaturan, `auto_switch`) masuk ke kotak `General`. Judul kotak menampilkan tanda terburuk akun itu dan jumlah masalahnya. Setiap baris di dalam kotak mewakili satu area yang diperiksa, selalu `Folder`, `Login`, dan `Share links` dengan urutan itu, lalu area lainnya, masing-masing dengan tanda: `✔` OK, `ℹ` informasi, `⚠` peringatan, `✘` galat. Folder yang tidak bermasalah menampilkan `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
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

`ccam doctor --fix` repairs what it can.
```

Di terminal, lebar kotak menyesuaikan lebar terminal, pesan yang panjang dilipat ke baris berikutnya, dan warnanya memakai warna terminal itu sendiri (`NO_COLOR` mematikannya). Lebar kotak tidak pernah kurang dari 29 kolom, jadi tidak ada kata yang terpotong di terminal yang sempit. Jika output dikirim ke pipe atau file, tidak ada warna dan tidak ada pesan yang dilipat atau dipotong, sehingga `ccam doctor | grep settings.json` menemukan barisnya secara utuh, dan setiap kotak dibuat selebar baris terpanjang. Tab Health di dasbor menampilkan kotak yang sama.

Kode keluarnya `1` jika masih ada setidaknya satu temuan `✘` yang belum diperbaiki, dan `0` jika tidak ada. Peringatan dan informasi tidak pernah membuat proses gagal. Jika proses gagal tanpa `--fix`, ccam menutup output-nya dengan baris kosong dan `` `ccam doctor --fix` repairs what it can. ``. Konfigurasi yang tidak bisa dimuat juga berakhir dengan kode `1` dan galat `ccam:`.

### Memperbaiki yang aman diperbaiki

```sh
ccam doctor --fix
```

`--fix` menjalankan pemeriksaan yang sama, lalu memperbaiki apa yang bisa diperbaiki tanpa kehilangan data: file yang akan digantinya dipindahkan dulu ke folder cadangan, dan setiap jenis perbaikan dirinci di [Cara kerjanya](#how-it-works). Setiap temuan yang sudah diperbaiki diakhiri `→ fixed` dan tidak lagi dihitung sebagai masalah:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Melihat pratinjau perbaikan

```sh
ccam --dry-run doctor --fix
```

Dengan `--dry-run`, ccam menjalankan semua pemeriksaan tetapi tidak memperbaiki apa pun, bahkan jika ada `--fix`. ccam mencetak temuan `ccam doctor`, ditambah apa saja yang akan disisihkan `--fix`:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Cara kerjanya

Pemeriksaan berjalan dengan urutan yang tetap, dan temuannya muncul dalam satu kotak per akun. ccam memuat `~/.config/ccam/config.toml` lalu menjalankan pemeriksaan. Setiap temuan menyebutkan akun terkait dan area yang diperiksa, lalu ccam mengelompokkan temuan itu ke dalam kotak. Dry run tidak pernah memperbaiki apa pun, bahkan dengan `--fix`.

<!-- motion:doctor-checks -->

Blok di tengah dijalankan sekali untuk setiap akun. Berikut pemeriksaannya, dan apa yang dilakukan `--fix` untuk masing-masing:

1. **Versi Claude Code**. Mencari biner `claude` dengan cara yang sama seperti peluncur, lalu menjalankan `claude --version`. Biner yang tidak ditemukan, `claude_bin` yang bukan file executable, atau `--version` yang gagal dianggap galat. Tidak ada perbaikan.
2. **Kredensial di variabel lingkungan**. Memberi peringatan jika `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY`, atau `ANTHROPIC_AUTH_TOKEN` diatur: setiap akun yang dijalankan dari shell itu ikut mewarisinya, dan Claude Code lebih memilih variabel itu daripada login akun itu sendiri. Tidak ada perbaikan; hapus sendiri variabel tersebut.
3. **Folder**. Folder akun yang tidak ada dianggap galat dan menghentikan pemeriksaan akun itu. Izin yang menyalakan bit group atau other dianggap peringatan; `--fix` menjalankan `chmod 0700`. `~/.claude` hasil impor yang punya `.claude.json` sendiri di samping `~/.claude.json` dilaporkan sebagai informasi: dalam keadaan ini, `ccam main` dan `claude` biasa menyimpan detail login dan server MCP masing-masing. Windows tidak punya bit izin, jadi pemeriksaan ini dan pemeriksaan `0600` di bawah dilewati di sana; folder di profil pengguna Anda dilindungi daftar aksesnya.
4. **File login**. `.credentials.json` diperiksa dengan `lstat`. Tautan simbolik dianggap galat, karena setiap akun harus punya tokennya sendiri, dan tidak diperbaiki. Mode selain `0600` dianggap peringatan; `--fix` menjalankan `chmod 0600`.

   Setelah itu, login dibaca (di macOS, dari Rantai Kunci (Keychain) lebih dulu). Login yang tidak ada, atau file login yang tidak berisi login, dianggap peringatan yang mengarahkan ke `ccam login <name>`. Refresh token yang kedaluwarsa, atau login yang dihapus Claude Code setelah ditolak server, menjadi galat `` login expired → `ccam login <name>` ``. Token akses yang kedaluwarsa hanya dilaporkan sebagai informasi, karena Claude Code memperbaruinya saat akun dijalankan berikutnya. Login yang tersimpan di Manajer Kredensial Windows juga dilaporkan sebagai informasi, karena ccam tidak bisa membacanya. Login yang valid menampilkan email yang sedang dipakai folder itu untuk login beserta paketnya (`login valid (dev@company.com, Claude Team · Acme)`). Tidak satu pun dari temuan ini diperbaiki; `ccam login --expired` menjalankan login untuk setiap akun yang memerlukannya.
5. **Tautan berbagi**. Membandingkan setiap path yang bisa dibagikan sebuah item dengan grup akun itu, hanya dengan `lstat` dan `readlink`. Ada lima jenis masalah yang dilaporkan: tautan yang hilang, tautan yang mengarah ke tempat lain, file asli di tempat yang seharusnya berupa tautan, tautan sisa untuk item yang kini lokal, dan tautan yang benar tetapi folder grupnya hilang (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; peluncuran tidak memeriksa yang satu ini). Tautan yang hilang dan folder grup yang hilang dianggap peringatan, sisanya galat.

   Penyalinan kembali dari grup yang terhenti di tengah jalan juga dilaporkan. `--fix` memasang salinan lengkap yang sudah disiapkan, tetapi jika sejak itu sebuah peluncuran sudah membuat ulang path tersebut, yang disebutkan adalah folder yang menyimpan salinan lengkapnya agar Anda bisa membereskannya sendiri. Path yang ditambahkan ke sebuah item di versi ccam yang lebih baru (`file-history/`, `tasks/`, dan `paste-cache/` untuk riwayat, `keybindings.json` untuk pengaturan) hanya dianggap peringatan selama akun masih punya salinannya sendiri: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Peluncuran tidak pernah berhenti karena path ini.
6. **Entri tak dikenal**. Mencantumkan nama di tingkat teratas folder akun yang tidak dikenali ccam, sebagai petunjuk bahwa struktur folder Claude Code berubah. Hanya informasi.
7. **Path plugin**. Registri plugin (`installed_plugins.json`, `known_marketplaces.json`) menyimpan path absolut. Di `plugins/` milik setiap grup, path yang melewati folder salah satu akun akan rusak jika akun itu dihapus atau diganti namanya. `--fix` menulis ulang path tersebut agar mengarah ke folder grup, dalam satu penulisan atomik file registri.
8. **Server MCP**. Memuat `mcp.json` setiap grup sekali. File yang tidak bisa dibaca dianggap galat, sedangkan server dengan definisi yang tidak valid dianggap peringatan. Server di `~/.claude.json` milik `claude` biasa yang tidak dimuat akun mana pun memunculkan peringatan yang menyebutkan perintah `ccam migrate --mcp` untuk menyalinnya (dengan `--group <a|b>` jika ada beberapa grup yang berbagi MCP). Server yang hanya dimiliki satu akun dalam sebuah grup dilaporkan sebagai informasi, beserta perintah `ccam mcp import` untuk membagikannya. Akun yang belum masuk ke server MCP yang sudah dimasuki akun lain mendapat peringatan untuk masuk dengan `/mcp` (ccam tidak pernah menyalin info masuk). Tidak ada perbaikan.
9. **Format respons penggunaan**. Bertanya ke endpoint penggunaan tanpa cache, bergiliran dari satu akun ke akun berikutnya sampai ada yang menjawab, dengan satu batas waktu total 4 detik. Jika `usage_source = "claude"`, pemeriksaan ini bertanya ke Claude Code untuk satu akun saja. Jika respons tidak lagi bisa di-parse, muncul peringatan bahwa `ccam usage` beralih ke cache status line. Jika tidak ada akun yang menjawab, hal itu dilaporkan sebagai informasi (`could not check the usage response format: …`). Hanya pemeriksaan inilah yang memakai jaringan.
10. **Pintasan**. Hanya jika ada akun yang punya pintasan. Tautan yang hilang di `~/.local/bin` dianggap peringatan, begitu juga pintasan buatan ccam yang masih menjalankan versi ccam lama, yang sudah diganti atau dipindahkan (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). `--fix` hanya membuat dan memperbarui tautan yang dibuat ccam dan tercatat di `~/.local/state/ccam/shortcuts.json`, dan tidak pernah menyentuh file lain. Peringatan itu baru diakhiri `→ fixed` jika setiap tautan tersebut berhasil dibuat; jika ada yang gagal, alasannya ditambahkan. Pintasan yang menjalankan ccam lain yang masih terinstal tetap berfungsi, jadi `ccam doctor` hanya mencantumkannya sebagai informasi; `--fix` mengarahkannya ke biner ccam yang ini. Folder bin yang tidak ada di `PATH` dianggap peringatan dan tidak diperbaiki.
11. **Aturan folder**. Hanya jika ada entri [`ccam folder`](/features/folder). Entri yang akunnya tidak ada dianggap galat, dan entri yang foldernya sudah hilang dianggap peringatan. Keduanya tidak diperbaiki, karena menghapus entri akan mengubah akun yang dijalankan di folder itu.
12. **Grup dan pengaturan**. Yang dianggap peringatan: anggota grup yang bukan akun, akun yang namanya kini menjadi nama perintah ccam (jalankan dengan `ccam run <name>` atau ganti namanya), `theme` atau `usage_source` yang tidak dikenal, dan baris `config.toml` yang tidak dibaca ccam. Jenis terakhir biasanya berupa pengaturan yang ditaruh di bawah tabel `[[group]]`, `[[profile]]`, atau `[[folder]]`, sehingga pengaturan itu menjadi bagian dari tabel tersebut (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`). Perintah yang mengubah konfigurasi menolak berjalan sampai masalah ini diperbaiki. Tidak ada perbaikan.
13. **Login**. Membaca `.claude.json` setiap folder untuk mengetahui akun mana yang sedang login di sana. Folder yang kini login ke akun yang berbeda dari yang dicatat `ccam login` (misalnya setelah `/login` di dalam sesi) dianggap peringatan. Akun tanpa catatan login, seperti akun hasil impor atau akun yang dibuat versi ccam yang lebih lama, dibandingkan menurut email yang tercatat. Folder yang login ke akun Claude yang sama dengan folder lain juga dianggap peringatan, karena keduanya berbagi batas penggunaan. Folder yang memegang token login yang sama dengan folder lain, yaitu folder hasil salinan (termasuk `~/.claude` milik `claude` biasa), dianggap galat, karena folder mana pun yang lebih dulu memperbarui token itu akan membuat folder lainnya ter-logout. Jalankan `ccam login <name>` agar folder itu punya login sendiri. Tidak ada perbaikan.
14. **`auto_switch`**. Hanya jika `auto_switch = true`. Informasi di kotak `General` menjelaskan apa yang dilakukan `auto_switch` dan menautkan ke [penjelasannya](/features/auto-switch). Untuk setiap paket yang memakai kursi di antara akun Anda (Claude Team, Claude Enterprise), satu baris menyebutkan nama akunnya, menyatakan bahwa `auto_switch` memindahkan sesi antarkursi dalam satu organisasi, mengutip aturan kursi dari Anthropic beserta tautan ke pusat bantuannya, lalu menyerahkan keputusannya kepada Anda. Versi Claude Code yang lebih lama dari 2.1.214, yang tidak memberi tahu hook tentang prosesnya (`CLAUDE_PID`), dianggap peringatan di kotak itu, karena tidak ada sesi yang bisa dipindahkan.

    Akun yang tidak punya plugin ccam, atau yang plugin-nya dimatikan, mendapat peringatan di kotaknya sendiri beserta perintah untuk memperbaikinya di Claude Code: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (atau `/plugin enable ccam@ccam`). Akun kunci API tidak diperiksa. Di Windows, hanya ada satu baris: `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Tidak ada perbaikan.

Sebelum memeriksa akun, ccam melaporkan **perubahan grup** yang terhenti di tengah jalan sebagai galat di kotak `General`: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` menuntaskannya sesuai urutan yang direncanakan, dengan jawaban yang sudah diberikan untuk konfliknya. Sampai saat itu, perubahan grup lain, penggantian nama, dan penghapusan akun tidak bisa dimulai. Selama perubahan itu belum tuntas, ccam hanya membuat tautan yang hilang untuk akun yang terlibat. Jika perubahan itu tidak bisa dituntaskan, pesan galatnya menyebutkan bahwa menghapus file tersebut berarti membatalkan sisa perubahan.

`ccam --dry-run doctor --fix` menampilkan urutannya (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) dan apa yang akan disisihkan di bagian setiap akun. Perubahan grup yang sedang dijalankan proses ccam lain saat ini dilaporkan sebagai informasi, dan selama perubahan itu berlangsung, `--fix` tidak memperbaiki tautan berbagi apa pun (`its share links are not repaired while another ccam changes the groups; …`). Selama memperbaiki, `--fix` memegang `~/.local/state/ccam/group-change.lock`, dan membaca ulang `config.toml` setelah menuntaskan sebuah perubahan.

### Memperbaiki tautan berbagi

Saat peluncuran, tautan yang hilang langsung dibuat. Namun, untuk apa pun yang bisa menghilangkan data, peluncuran berhenti dan mengarahkan Anda ke sini:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Untuk masalah tautan berbagi apa pun, `--fix` menyusun ulang rencana berbagi akun itu, dengan pengaturannya saat ini sebagai keadaan lama sekaligus keadaan baru, lalu menjalankan rencana tersebut. ccam menyusun setiap langkah berdasarkan apa yang ada di disk, sehingga hasilnya sama dengan rencana yang dibuat perubahan `ccam group`. Karena itu, perbaikan mengikuti aturan yang sama seperti saat akun bergabung ke grup.

<!-- motion:doctor-repair -->

Dalam contoh ini, `settings.json` berupa file asli. Karena grup sudah punya `settings.json` yang berbeda, konflik diselesaikan dengan pilihan default-nya, `keep group`, jadi salinan grup yang dipertahankan. File milik akun dipindahkan ke `.ccam-backup/<time>/settings.json` di dalam folder akun, lalu ccam menautkan path itu ke grup. `--fix` memberitahukannya: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Kasus lainnya:

- Jika grup belum punya salinan, file akun dipindahkan ke grup dan menjadi isi pertamanya.
- Untuk folder, file yang belum ada di grup dipindahkan ke grup. File yang identik dengan salinan grup dihapus, sedangkan file yang berbeda masuk ke cadangan dan disebutkan dalam catatan (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Folder grup yang hilang dibuat lebih dulu.
- Untuk `history.jsonl`, default-nya `merge by line`: baris milik grup, lalu baris baru Anda. Salinan grup sebelumnya disimpan di `.ccam-backup/<time>/group/`.
- Tautan ke grup lain diganti. Tautan ke folder di luar ccam dipindahkan ke cadangan, dan isinya menjadi isi awal grup jika grup itu masih kosong.
- Tautan sisa untuk item yang kini lokal dihapus, dan akun mendapat salinan isi grup.

Selain menghapus tautan dan menghapus file yang identik dengan salinan grup, setiap langkah hanya memindahkan data ke grup atau ke folder cadangan. Tidak ada yang hilang.

## Keamanan dan kasus khusus

- `ccam doctor` tanpa opsi tidak pernah mengubah apa pun. Di skrip, pakai `--dry-run` bersama `--fix` supaya benar-benar yakin.
- Untuk akun yang sedang berjalan, bagaimanapun Claude Code dijalankan, `doctor --fix` hanya membuat tautan dan folder grup yang belum ada, jadi tidak ada data yang hilang. Jika masih ada masalah lain, ccam menambahkan `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, karena sesi itu terus menulis ke file yang perlu dipindahkan untuk perbaikan.
- Jika perbaikan tautan berbagi gagal, ccam melaporkan `could not repair share links: <error>` untuk akun itu dan melewati pemeriksaan entri tak dikenalnya. Akun lain tetap diperiksa.
- Jika perubahan `ccam group` gagal di tengah jalan, susunan grup yang baru sudah tersimpan dan perubahan itu dicatat di `~/.local/state/ccam/group-change.json`. ccam meminta Anda menuntaskannya dengan `ccam doctor --fix`, yang menjalankan sisa perubahannya, termasuk langkah MCP.
- `.credentials.json` yang berupa tautan simbolik, login yang kedaluwarsa, dan kredensial di variabel lingkungan dilaporkan, tetapi tidak pernah diubah.
- Penulisan ulang registri plugin dilakukan secara atomik, tetapi tidak disalin ke `.ccam-backup/`.

## Terkait

- [Berbagi antarakun](/features/share)
- [Menyalin penyiapan yang sudah ada](/features/migrate)
- [Referensi perintah](/docs/commands)
