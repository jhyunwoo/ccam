---
title: "Referensi perintah"
metaTitle: "Referensi perintah ccam"
description: "Semua perintah dan opsi ccam, dari ccam add dan ccam <name> sampai ccam usage, ccam next, dan ccam doctor."
updated: 2026-12-27
order: 5
translation: machine
sourceHash: "f980f020b5f4"
---

Tulis `--dry-run` sebelum perintah untuk melihat apa yang akan dilakukannya tanpa benar-benar menjalankannya, misalnya `ccam --dry-run work`. Opsi ini berlaku saat menjalankan Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) dan untuk `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall`, serta `doctor --fix`. Perintah yang hanya membaca, seperti `list`, `usage`, `share`, dan `ext`, menerimanya dan memang tidak mengubah apa pun. Perintah lainnya menolak berjalan jika diberi opsi ini, termasuk `group rename`.

<!-- commands -->

## Menambahkan dan menghapus akun

- `ccam add` membuka wizard: nama, cara login, grup, dan pintasan.
- `ccam add work --group default --group team` menambahkan `work` tanpa wizard dan memasukkannya ke kedua grup.
- `ccam add side --shortcut ccside` juga membuat perintah `ccside`, yang menjalankan `side`.
- `ccam add ci --no-login` membuat `ci` tanpa login; login nanti dengan `ccam login ci`.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` menambahkan akun yang memakai kunci API, bukan login Claude. ccam membaca kunci itu setiap kali akun dijalankan dan tidak pernah menyimpannya ([Akun kunci API](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` menambahkan akun yang login dengan token dari `claude setup-token`, yang dibaca setiap kali akun dijalankan dengan cara yang sama ([Akun setup-token](/features/api#setup-token-accounts)).
- `ccam login --expired` menjalankan login satu per satu untuk setiap akun yang login-nya tidak berfungsi lagi, termasuk login yang sudah dihapus Claude Code.
- `ccam logout side` me-logout `side`, dan bertanya dulu jika info masuk MCP ikut terhapus bersama login itu.
- `ccam rename work job` mengganti nama `work` menjadi `job`. Di macOS, nama foldernya tetap, karena Rantai Kunci (Keychain) menyimpan login menurut path folder.
- `ccam remove side` bertanya dulu, me-logout akun terkelola (akun yang foldernya dibuat ccam, bukan yang didaftarkan dengan `ccam import`) kecuali ada akun lain yang memegang login yang sama, lalu memindahkan foldernya ke `~/.local/share/ccam/trash`. Menghapus akun hasil impor mengeluarkannya dari grupnya dan meninggalkan salinan setiap item bersama di foldernya.
- `ccam import ~/.claude-old --name old` mendaftarkan folder yang sudah ada sebagai `old` tanpa memindahkannya; ccam tidak pernah memindahkan atau menyalin login.

Tanpa folder, `ccam import` mencari `~/.claude` dan `~/.claude-*`, lalu menanyakan masing-masing. Folder yang gagal dilaporkan sebagai `Skipped <path>: <reason>`, dan folder lainnya tetap didaftarkan. Jika nama sebuah folder sudah dipakai, impor folder itu secara terpisah dengan `ccam import <folder> --name <name>`.

`ccam rename`, `ccam remove`, dan perintah `ccam group` menolak mengubah akun selama Claude Code sedang berjalan sebagai akun itu, bagaimanapun cara menjalankannya (termasuk sesi latar belakang). Keluar dulu dari sesinya. Perintah-perintah itu juga menolak selama ada perubahan grup yang belum selesai: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` mencetak setiap akun beserta slot, pintasan, email, dan foldernya. Array `groups` berisi grup akun itu, dan objek `share` memetakan setiap item (`mcp`, `settings`, `memory`, `extensions`, `history`) ke grup asalnya, atau ke `local`.

## Menjalankan Claude Code

`ccam <name|number> [arguments]` menjalankan Claude Code sebagai akun itu. ccam tidak membaca argumen setelah nama akun, tetapi meneruskannya ke `claude` dengan urutan yang sama. Input standar, kode keluar, dan sinyal pun berperilaku persis seperti saat memakai `claude` langsung. `--` setelah nama akun boleh ditulis, boleh juga tidak.

`ccam` dengan argumen tetapi tanpa nama akun, seperti `ccam -p "summarise"`, memakai akun yang ditetapkan untuk folder saat ini, atau akun default jika tidak ada:

- `ccam folder work ~/code/company` menjadikan `work` akun yang dipakai di dalam `~/code/company` dan semua subfoldernya.
- `ccam folder` menampilkan daftar folder itu dan akun yang dipakai di folder saat ini.
- `ccam folder --remove ~/code/company` menghapus entri folder itu.
- `ccam use work` menjadikan `work` akun default.

`--fallback` sebelum nama akun, seperti pada `ccam --fallback work -p "fix the tests"`, ditujukan untuk proses `-p`/`--print`. Saat akun mencapai batas penggunaannya, ccam menjalankan lagi perintah yang sama sebagai akun dengan sisa kuota terbanyak di antara akun yang sudah login, dan hanya mencetak output dari proses yang selesai. Lihat [Akun per folder](/features/folder) dan [Jalankan ulang saat batas tercapai](/features/next#run-again-at-the-limit).

`--no-auto-switch` sebelum nama akun, seperti pada `ccam --no-auto-switch work`, menahan sesi itu di akunnya saat batas penggunaan tercapai, sementara `auto_switch = true` memindahkan sesi lainnya. Lihat [Menahan satu sesi di akunnya](/features/auto-switch#keep-one-session-on-its-account).

Pintasan seperti `ccwork` menjalankan akunnya dengan cara yang sama: `ccwork --resume` sama dengan `ccam work --resume`. Lihat [Pintasan](/docs/commands#shortcuts) di bawah.

## Pintasan

- `ccam shortcut work ccwork` membuat pintasan `ccwork` untuk `work`, atau mengganti nama pintasan yang sudah ada.
- `ccam shortcut work` menampilkan pintasannya.
- `ccam shortcut work --remove` menghapusnya.

Pintasan adalah perintah dengan nama pilihan Anda sendiri yang menjalankan Claude Code sebagai satu akun. Seperti `ccam work`, pintasan meneruskan semua argumen ke Claude Code tanpa diubah, jadi `ccwork --resume` dan `ccwork -p "hi"` berjalan sesuai harapan. Pintasan berupa tautan ke ccam di `~/.local/bin`.

Pintasan bersifat opsional. Wizard `ccam add` menanyakan apakah Anda ingin membuatnya, `ccam add <name> --shortcut <command>` membuatnya tanpa bertanya, dan `ccam list` menampilkan pintasan setiap akun, atau `-` jika akun itu tidak punya pintasan.

Nama pintasan memakai karakter a-z, 0-9, `.`, `-`, dan `_`. Nama itu tidak boleh sama dengan perintah ccam, pintasan akun lain, nama program lain di `PATH` Anda, atau file di `~/.local/bin` yang tidak dibuat ccam, seperti salinan atau tautan ccam buatan Anda sendiri. Jika pintasan yang disunting manual di `config.toml` melanggar aturan ini, bernama `claude` atau `ccam`, atau dipakai dua akun, `config.toml` gagal dimuat dengan pesan yang menyebutkan nama akunnya.

`ccam rename` tidak mengubah nama pintasan, dan `ccam remove` menghapus pintasan bersama akunnya. `ccam shims install` membuat ulang tautan semua akun, misalnya setelah Anda memindahkan ccam; file yang menghalangi satu pintasan tidak menghentikan pembuatan pintasan lainnya.

## Penggunaan dan perpindahan akun

- `ccam usage` (atau `ccam u`) menampilkan penggunaan 5 jam dan mingguan semua akun. `--watch` menggambar ulang tampilannya setiap 60 detik, `--json` mencetaknya untuk skrip, dan `--source claude` menyerahkan pengecekan ke Claude Code, sehingga ccam tidak mengirim token apa pun. `--usable-first` menampilkan akun yang punya sisa kuota lebih dulu.
- `ccam usage import` mengambil alih penggunaan yang diukur komputer lain ([Penggunaan dari komputer lain](/features/usage#usage-from-another-computer)).
- `ccam tokens` menghitung token yang dikirim dan diterima setiap akun dan setiap prompt dalam 24 jam terakhir ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` melanjutkan percakapan terakhir di folder ini sebagai akun berikutnya; dengan `--brief`, sebagai percakapan baru yang dimulai dari ringkasan percakapan terakhir.
- `ccam next --auto` menjalankan akun dengan sisa kuota terbanyak. `--max-usage 80` mendahulukan akun yang penggunaannya di bawah 80%, dan `--wait` menunggu reset jika tidak ada akun yang punya sisa kuota.
- `ccam next -c --auto --dsp` melakukan keduanya dan menjalankan Claude Code dengan `--dangerously-skip-permissions`.
- `ccam pick` mencetak akun dengan sisa kuota terbanyak untuk skrip, dan `ccam "$(ccam pick)" -p "…"` menjalankan worker di akun itu.
- `ccam agent "…"` menjalankan tugas sebagai akun lain, seperti subagen, dan `ccam agent --resume <id> "…"` memberi tugas lanjutan kepada agen itu.
- `ccam agents` menampilkan daftar sesi latar belakang semua akun, dan `ccam attach 49ec0028` membuka salah satunya, menurut ID atau namanya, sebagai akun yang memulainya.
- `ccam ccusage claude daily` melaporkan token dan biaya Claude Code di semua akun dengan ccusage, dan `ccam ccusage -a work blocks --active` menampilkan blok 5 jam yang sedang berjalan untuk satu akun.

**Kursi Team dan Enterprise.** Pemilihan akun otomatis (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, tombol `n` di dasbor, dan [`auto_switch`](/features/auto-switch) jika Anda mengaktifkannya) juga berpindah antarkursi dalam organisasi Claude Team atau Enterprise yang sama, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.

- `next --auto`, `--fallback`, `ccam pick`, dan `ccam agent` memilih dengan cara yang sama ([Cara ccam memilih akun](/docs/account-selection)): akun di bawah `auto_max_usage` (`config.toml`, default 100) didahulukan, lalu dipilih menurut `auto_strategy` (`headroom`, `expiring`, `expiring-weekly`, atau `balance`; tab Settings di dasbor mengaturnya), dengan memperhitungkan jendela mingguan model dari `--model`. Keempatnya tidak pernah memilih akun yang sudah 100% (jendela yang menurut Claude Code sudah penuh dihitung 100% sampai di-reset) atau login kunci API, dan tetap berada di organisasi akun asal (`--cross-org` atau `cross_org = true` untuk mencari lebih luas). Dengan `use_priority = true`, akun dengan nomor `priority` terendah yang masih punya sisa kuota didahulukan ([Prioritas](/docs/account-selection#priority)).
- Nilai `--wait` ditulis setelah `=` (`--wait=2h`); jika ditulis dengan spasi, opsi ini ditolak disertai petunjuk. Jika tidak ada akun yang bisa dipilih, keempat perintah ini keluar dengan kode 75, atau, dengan `--wait`, menunggu sampai ada akun yang di-reset.
- `ccam next --continue` tetap bisa membawa percakapan ke akun lain meskipun kedua akun tidak berbagi riwayat: Claude Code lalu menyalin percakapan itu ke akun baru. Dengan `--brief`, akun baru justru memulai percakapan baru dari ringkasan percakapan terakhir yang ditulis ccam tanpa memakai model ([`--brief`](/features/next#brief)).
- Tidak seperti `ccam <name>`, `ccam next` membaca opsinya sendiri, jadi opsi Claude Code ditulis setelah `--`. Tanpa pemisah itu, ccam berhenti dengan `unknown flag`.
- `ccam agent` menjalankan tugas dengan `claude -p` di folder ini sebagai akun lain selain akun pemanggilnya, dengan mode izin dan tingkat effort sesi pemanggil, lalu mencetak balasan terakhir Claude. Jika akun itu mencapai batasnya, percakapan dilanjutkan sebagai akun lain ([Subagen di akun lain](/features/agent)). Di dalam herdr atau aplikasi Herdr, `--pane` menjalankan tugas sebagai Claude Code interaktif di panel atau terminal baru sebagai gantinya, dan bisa memakai akun pemanggil juga ([Di herdr](/features/agent#in-herdr)).
- Di dalam Claude Code, `/ccam:switch [account]` dari plugin ccam meneruskan percakapan ke akun lain, dan `ccam hook` adalah perintah yang dijalankan hook plugin itu.
- Jika `auto_switch = true` di `config.toml` (Linux dan macOS; nonaktif secara default), hook batas juga mengakhiri sesi interaktif yang dimulai ccam dan melanjutkannya di akun lain yang masih punya sisa kuota, tetapi hanya akun yang sejenis: kursi lain dari organisasi yang sama, atau paket pribadi lain ([`auto_switch`](/features/auto-switch)).

Lihat [Melanjutkan saat batas tercapai](/features/next), [Memilih akun untuk skrip](/features/pick), [Subagen di akun lain](/features/agent), dan [Sesi latar belakang semua akun](/features/agents).

## Pengaturan

- `ccam config` menampilkan semua pengaturan beserta nilainya, dan `ccam config --help` menjelaskan masing-masing.
- `ccam config set auto_max_usage 80` mengubah pengaturan, setelah nilainya diperiksa.
- `ccam config set work.auto false` mengeluarkan `work` dari pilihan otomatis; `ccam work` tetap menjalankannya.
- `ccam config set work.slot 1` mengubah nomor `work`. Nomor yang sedang dipakai ditukar.
- `ccam config unset auto_max_usage` mengembalikan pengaturan ke default-nya.

Pengaturan satu akun ditulis `<account>.<setting>`: `auto`, `max_usage`, `priority`, dan `slot`. `ccam config get <setting>` mencetak satu nilai untuk skrip, dan `ccam config path` mencetak lokasi `config.toml`. Fungsi pengaturan untuk pilihan otomatis dijelaskan di [Cara ccam memilih akun](/docs/account-selection#settings).

## Menu bar dan Claude Desktop

- `ccam menubar install` menampilkan penggunaan semua akun di menu bar macOS, lewat [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). Dari menu itu Anda juga bisa membuka Claude Code sebagai salah satu akun, menetapkan akun default, dan menonaktifkan atau mengaktifkan pilihan otomatis untuk satu akun. `ccam menubar uninstall` menghapusnya.
- `ccam desktop work` membuka jendela Claude Desktop untuk `work`, di samping jendela biasa Anda dan jendela akun lain. `ccam desktop` menampilkan daftar jendela, dan `ccam desktop work --delete` menghapus folder salah satunya.

`ccam desktop` bersifat eksperimental dan berjalan di macOS dan Windows. Setiap jendela adalah aplikasi yang terinstal, dijalankan dengan folder data sendiri lewat `--user-data-dir`. Anthropic tidak mendokumentasikan opsi itu untuk Claude Desktop, jadi versi yang lebih baru bisa berhenti menerimanya. Login sekali di setiap jendela: ccam tidak menyalin login dan tidak memeriksa akun mana yang Anda pakai untuk login. Claude Desktop biasa Anda beserta datanya tidak dibaca atau diubah. Di Windows, aplikasi harus diinstal per pengguna, dan jendela yang sudah ditutup tetap berjalan sampai Anda memilih **File**, lalu **Exit**.

## Berbagi

- `ccam group` menampilkan daftar grup, apa yang dibagikan masing-masing, dan akun anggotanya.
- `ccam group add team --items history --members work,side` membuat grup `team`, yang membagikan riwayat percakapan antara `work` dan `side`.
- `ccam group set default --add history` membuat semua akun di `default` mulai berbagi riwayat.
- `ccam group join team personal` memasukkan `personal` ke `team`.
- `ccam group leave team side --fresh` mengeluarkan `side` dari `team`; dengan `--fresh`, akun itu mulai tanpa item grup, bukan dengan salinannya.
- `ccam share work` menampilkan apa saja yang dibagikan `work`, dan lewat grup mana.

Grup membagikan item di antara akun anggotanya. Satu akun bisa masuk ke beberapa grup, tetapi setiap item hanya berasal dari satu grup. Lihat [berbagi antarakun](/features/share).

## Menyalin penyiapan yang sudah ada

- `ccam migrate` menyalin `~/.claude` ke grup `default`.
- `ccam --dry-run migrate` menampilkan rencananya tanpa menyalin apa pun.
- `ccam migrate ~/.claude-work --group work --settings --mcp` hanya menyalin `settings.json` dan server MCP dari `~/.claude-work` ke grup `work`.
- `ccam migrate --history --yes` hanya menyalin riwayat percakapan, tanpa bertanya.

`ccam migrate` menyalin `settings.json`, `CLAUDE.md`, ekstensi, dan server MCP pengguna dari folder Claude Code ke sebuah grup, sehingga setiap akun yang berbagi item itu ikut mendapatkannya. Folder sumbernya hanya dibaca.

- `--settings`, `--memory`, `--extensions`, `--mcp`, dan `--history` hanya menyalin item yang Anda sebutkan. Tanpa opsi ini, di terminal muncul daftar centang untuk memilih, dengan semua item kecuali riwayat percakapan sudah dicentang; di luar terminal, semua item kecuali riwayat percakapan disalin.
- `--mcp` juga berfungsi saat `~/.claude` kosong atau tidak ada, asalkan `~/.claude.json` berisi server.
- `-g` atau `--group` memilih grupnya.
- `-y` atau `--yes` menyalin tanpa bertanya dan mempertahankan salinan grup jika ada file yang berbeda.

Info masuk MCP tidak disalin, karena info masuk hasil salinan akan membuat pemegang lainnya ter-logout; rencananya menyebutkan akun yang perlu masuk dengan `/mcp`. Lihat [menyalin penyiapan yang sudah ada](/features/migrate).

## Server MCP

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` menambahkan server yang menjalankan perintah, untuk semua akun di grup.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` menambahkan server jarak jauh, dengan header yang dikirim di setiap permintaan.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` menambahkan server dari JSON dengan format yang diterima `claude mcp add-json`.
- `ccam mcp list` menampilkan daftar server setiap grup, serta server yang hanya dimiliki satu akun.
- `ccam mcp import work gh` memindahkan server `gh`, yang hanya dimiliki `work`, ke grup akun itu.
- `ccam mcp remove fs` menghapus server dari grup.

`ccam mcp import <account>` memindahkan server yang hanya dimiliki akun itu ke grupnya, termasuk server yang hanya berlaku untuk satu folder (`claude mcp add` biasa), yang setelah itu dimuat di semua folder. Server yang namanya sudah dipakai grup untuk definisi lain dilewati; tambahkan `--force` untuk mengganti salinan grup, yang lebih dulu dicadangkan ccam.

## Pemeliharaan

- `ccam doctor` memeriksa penyiapan ccam tanpa mengubah apa pun; `ccam doctor --fix` memperbaiki yang aman diperbaiki, dengan cadangan ([Memeriksa dan memperbaiki](/features/doctor)).
- `ccam statusline install` menampilkan nama akun dan penggunaannya di status line Claude Code.
- `ccam ext` menampilkan skill, perintah, server MCP, dan hook semua akun, serta masalah yang membuatnya gagal dimuat.
- `ccam shims install` membuat ulang tautan pintasan.
- `ccam update` menginstal rilis ccam terbaru, dan `ccam update --check` hanya memberi tahu apakah ada rilis yang lebih baru.
- `ccam uninstall` menghapus semua akun, folder ccam, dan ccam itu sendiri.
- `ccam version`, `ccam -v`, dan `ccam --version` mencetak versinya.
- `ccam completion bash` mencetak skrip pelengkapan otomatis untuk bash; `zsh`, `fish` dan `powershell` bekerja dengan cara yang sama.

`ccam update` memeriksa checksum SHA-256 rilis sebelum menggantikan ccam, dan `--version v0.2.0` menginstal rilis tertentu. ccam yang diinstal dari paket `.deb` diperbarui lewat apt. Lihat [memperbarui](/docs/install#update).

`ccam uninstall` menampilkan daftar apa saja yang akan dihapus dan bertanya dulu: semua akun (seperti `ccam remove`), perintah pintasan, folder ccam, dan perintah `ccam`. Folder hasil impor tetap di tempatnya. Lihat [menghapus instalasi](/docs/install#uninstall).

## File

| Path | Isi |
| --- | --- |
| `~/.config/ccam/config.toml` | Akun, grup, dan pengaturan (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Pengaturan ditulis di bagian atas, di atas `[[group]]`, `[[profile]]`, atau `[[folder]]` yang pertama. Pengaturan yang ditulis di bawah sebuah tabel dianggap milik tabel itu, sehingga ccam memperingatkannya di setiap peluncuran dan di `ccam doctor`, dan perintah yang menyimpan konfigurasi menolak berjalan sampai pengaturan itu dipindahkan. Saat ccam menyimpan file ini, komentar di atas dan sesudah pengaturan, tabel, dan akun tetap dipertahankan. Itu berlaku juga untuk komentar milik akun atau grup yang Anda ganti namanya; komentar milik akun yang Anda hapus ikut dihapus, begitu juga komentar di dalam nilai yang membentang beberapa baris |
| `~/.local/share/ccam/profiles/<name>/` | `CLAUDE_CONFIG_DIR` setiap akun |
| `~/.local/share/ccam/desktop/<name>/` | Folder data jendela Claude Desktop setiap akun |
| `~/.local/share/ccam/groups/<group>/` | Pengaturan, server MCP, ekstensi, dan riwayat bersama |
| `~/.local/state/ccam/` | Cache penggunaan, catatan batas, lock, catatan percakapan, dan file status lainnya (lihat daftar di bawah tabel) |
| `~/.local/bin/<shortcut>` | Perintah pintasan seperti `ccwork`, berupa tautan ke ccam |

Folder status itu berisi:

- cache penggunaan dan catatan batas (`usage/<name>.json`, `usage/<name>.limit.json`);
- waktu terakhir setiap akun dipakai;
- penanda sesi dan lock (`locks/`);
- daftar pintasan yang dibuat ccam (`shortcuts.json`);
- perubahan grup yang belum selesai (`group-change.json`);
- isi `~/.claude` dan `~/.claude.json` saat ccam terakhir melihatnya, supaya dasbor hanya menawarkan yang berubah sejak saat itu (`claude-home.json`);
- catatan yang ditinggalkan `/ccam:switch` dan hook batas (`handoff/<account>/<session>.json`);
- kapan terakhir kali `ccam pick`, `ccam agent`, atau `auto_switch` memilih setiap akun (`picks/<name>`; setiap pilihan berlaku selama 2 menit);
- kapan sebuah percakapan pindah ke akun lain dan ke akun mana, disimpan selama 180 hari (`moves/<session id>`);
- ringkasan dari `--brief`, disimpan selama 7 hari (`brief/<session>.md`);
- percakapan yang dijalankan `ccam agent`, disimpan selama 30 hari (`agent/<session id>.json`).

Jika Anda mengatur `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, atau `XDG_STATE_HOME`, lokasi folder ini ikut berubah. Di Windows, `~` berarti `%USERPROFILE%`, dan pintasan berupa `<shortcut>.exe`.
