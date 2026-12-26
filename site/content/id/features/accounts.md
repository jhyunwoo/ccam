---
title: "Menambahkan akun"
description: "Tambahkan akun Claude Code dengan ccam add, login di mesin jarak jauh, daftarkan folder yang ada lewat ccam import, lalu tampilkan, ganti nama, atau hapus akun."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Setiap akun ccam adalah folder konfigurasi Claude Code terpisah dengan login-nya sendiri. `ccam add` membuat akun dan menjalankan login untuknya, sedangkan `ccam import` mendaftarkan folder yang sudah Anda punya, seperti `~/.claude`. Halaman ini juga membahas cara menampilkan daftar akun, mengganti nama akun, dan menghapusnya.

## Penggunaan

Setiap perintah yang menerima `<name|number>` bisa diberi nama akun atau nomor slotnya (kolom `#` di `ccam list`). `ccam list` dan `ccam completion` tidak mengubah apa pun, jadi keduanya menerima `--dry-run`. Perintah yang mengubah akun (`add`, `login`, `logout`, `use`, `rename`, `remove`, dan `import`) menolaknya dengan `` --dry-run is not supported by `ccam add`; nothing was changed `` (dengan nama perintah yang bersangkutan).

### Menambahkan akun

```sh
ccam add
```

Jika dijalankan di terminal tanpa opsi, `ccam add` membuka wizard dengan langkah-langkah berikut:

1. nama akun, kecuali Anda sudah menyebutkannya;
2. cara akun itu login: login Claude sekarang, kunci API, atau login Claude nanti;
3. grup yang akan diikuti, dengan `default` sudah dicentang (jika belum ada grup sama sekali, wizard menampilkan apa yang akan dibagikan grup `default`);
4. `Create a shortcut command for work? [y/N]`;
5. ringkasan untuk dikonfirmasi.

`Esc` kembali satu langkah. Setelah ringkasan, ccam membuat akun dan, jika Anda memilih login Claude sekarang, menjalankan `claude auth login`, yang membuka halaman login di browser Anda.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Wizard dilewati jika Anda memakai `--group`, `--no-group`, `--shortcut`, atau `--no-login`, atau jika perintah ini berjalan tanpa terminal (misalnya dari pipe). Nama akun lalu wajib disebutkan. ccam menangani setiap opsi seperti ini:

- `--shortcut <command>`: sebelum membuat apa pun, ccam memeriksa nama perintah itu berdasarkan [aturan pintasan](/features/shortcuts), lalu membuat perintahnya di `~/.local/bin` sebagai langkah terakhir. Tanpa opsi ini, tidak ada pintasan yang dibuat.
- `--group <group>`: akun bergabung ke grup ini, bukan ke `default`. Ulangi opsi ini untuk bergabung ke beberapa grup. ccam membuat `default` jika grup itu belum ada, tetapi menolak grup lain yang belum ada dan mengarahkan Anda ke `ccam group add`.
- `--no-group`: akun tidak bergabung ke grup mana pun dan tidak membagikan apa pun.
- `--no-login`: ccam membuat akun tanpa login. Login nanti dengan `ccam login <name>`.
- `--api --key-from <source>`: akun memakai kunci API, bukan login Claude ([Akun kunci API](/features/api)).

Nama akun terdiri dari 1 sampai 32 karakter `a-z`, `0-9`, `-`, dan `_`, dan harus diawali huruf atau angka. Nama tidak boleh seluruhnya angka, karena `ccam 2` berarti slot 2. Nama juga tidak boleh sama dengan perintah ccam (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), sehingga `ccam <name>` tidak pernah ambigu.

Akun pertama yang Anda tambahkan menjadi akun default. Tanpa `--group`, akun baru bergabung ke grup `default`. Akun pertama membuat grup itu, yang membagikan server MCP, pengaturan, `CLAUDE.md`, dan ekstensi; lihat [berbagi antarakun](/features/share). Di Windows, file hanya bisa ditautkan dalam Mode Pengembang (Developer Mode). Tanpa mode itu, akun pertama membuat `default` yang hanya berisi `mcp` dan `extensions`, lalu memberitahukannya (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`), dan ccam menolak `--group` dengan grup yang membagikan pengaturan, memori, atau riwayat.

### Login di mesin jarak jauh

Lewat SSH, bagian browser dari `claude auth login` bisa gagal. Claude Code menunggu login di server callback pada mesin jarak jauh (`http://localhost:<port>/callback`), tetapi browser yang menyelesaikan login berjalan di komputer Anda. Di sana alamat itu tidak mengarah ke mana pun, sehingga browser menampilkan galat seperti `ERR_CONNECTION_REFUSED`. Alamat itu tetap membawa kode sekali pakai, jadi ccam bisa meneruskannya:

<!-- motion:accounts-relay -->

ccam tidak menyerahkan terminal Anda ke Claude Code. ccam menghubungkan input standar Claude Code ke sebuah pipe dan menyalin setiap baris yang Anda ketik ke pipe itu, sehingga kode yang ditempel di prompt `Paste code here` dari Claude Code tetap sampai. Jika sebuah baris berupa alamat callback, ccam hanya menerimanya jika host-nya `localhost`, `127.0.0.1`, atau `[::1]`, port-nya disebutkan, path-nya `/callback`, serta `code` dan `state` keduanya ada; `http://` boleh dihilangkan. ccam lalu mengakses alamat itu dari server, dengan batas waktu 10 detik dan tanpa mengikuti pengalihan, seperti yang tadinya akan dilakukan browser. Permintaan itu sampai ke server callback milik `claude auth login` yang sedang menunggu (garis putus-putus di diagram). Claude Code menerima kode itu dan menyimpan login-nya, di Linux dalam `.credentials.json` di folder akun. Baris yang ditempel tidak akan pernah membuat ccam menghubungi host lain.

Sebelum login dimulai, ccam menampilkan ini:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Jika berhasil, ccam menampilkan `→ Passed the sign-in to Claude Code on this machine.`

Selama login menunggu input di terminal, ccam mematikan echo dan mode baris terminal, lalu menampilkan `*` untuk setiap karakter yang Anda ketik, sehingga kode atau alamat callback yang ditempel tidak muncul di layar. ccam menangani penyuntingan baris sendiri: `Enter` mengirim baris, `Backspace` menghapus satu karakter, dan `Ctrl+D` di baris kosong mengakhiri input. Terminal dipulihkan saat login berakhir, juga saat `Ctrl+C`, `SIGTERM`, atau `SIGHUP`, yang tetap mengakhiri ccam. Jika input standar dan error standar tidak terhubung ke terminal, baris disalin apa adanya begitu masuk.

### Mendaftarkan folder yang sudah ada

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` mendaftarkan folder di tempatnya, sebagai `dir` di `config.toml`, alih-alih membuat folder baru. Folder itu tidak pernah dipindahkan atau disalin: refresh token yang tersalin akan membuat setiap salinan saling me-logout.

Tanpa argumen folder, perintah ini mencari folder `~/.claude` dan `~/.claude-*` yang belum terdaftar dan menanyakan masing-masing; `-y` atau `--yes` mengimpor setiap folder yang ditemukan tanpa bertanya. Nama akun diambil dari nama folder (`~/.claude` menjadi `main`, `~/.claude-work` menjadi `work`, `~/.claude-2` menjadi `acct2`). Jika ccam tidak bisa mengambil nama dari folder itu, atau namanya sudah dipakai, ccam mencantumkan folder itu beserta perintah `--name` yang perlu dijalankan. Folder yang ditemukan tetapi gagal diimpor dilaporkan sebagai `Skipped <path>: <reason>`, dan folder lain tetap diimpor.

`ccam import ~/.claude-ops --name ops` mendaftarkan satu folder itu sebagai `ops`; tanpa `--name`, nama diambil dari folder seperti di atas. `--name` hanya berlaku bersama folder, jadi `ccam import --name ops` ditolak dengan `--name needs a folder: ccam import <folder> --name ops`.

ccam mengajukan semua pertanyaannya lebih dulu, lalu memuat ulang `config.toml` dan mendaftarkan folder-folder itu, sehingga perubahan yang disimpan perintah ccam lain sementara itu tetap ada. Baris `✓` baru muncul setelah konfigurasi disimpan.

Tanpa `CLAUDE_CONFIG_DIR`, Claude Code menyimpan `.claude.json` di folder home Anda, di samping `~/.claude`. Jadi, saat Anda mengimpor `~/.claude` dan folder itu tidak punya `.claude.json` sendiri, ccam membuat tautan `~/.claude/.claude.json` ke `~/.claude.json`. Dengan begitu, `claude` biasa dan `ccam main` melihat akun yang sama.

Jika `~/.claude` punya `.claude.json` sendiri di samping `~/.claude.json`, ccam membiarkan keduanya dan memberitahukannya. `ccam main` akan memakai file yang di dalam, sedangkan `claude` biasa memakai yang di luar, sehingga detail login dan server MCP keduanya terpisah. Untuk mempertahankan satu saja, ganti file yang di dalam dengan tautan ([doctor](/features/doctor) juga melaporkan hal ini).

Jika folder itu memegang login yang sama dengan akun yang sudah terdaftar (folder hasil salinan), ccam memberitahukannya: mana pun yang lebih dulu memperbarui login itu akan membuat yang lain ter-logout, jadi jalankan `ccam login <name>` sebelum memakainya.

Akun yang diimpor tidak masuk grup mana pun sampai Anda menambahkannya ke sebuah grup (`ccam group join <group> <name>`), dan tidak ada pintasan yang dibuat.

### Menampilkan daftar akun dan memilih akun default

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (atau `ccam ls`) menampilkan slot, nama, pintasan, email, grup, dan waktu terakhir dipakai, dengan `*` di depan akun default. Email yang ditampilkan adalah email yang sedang dipakai folder itu untuk login (dari `.claude.json`-nya); jika berbeda dari email yang dicatat ccam, email yang dicatat menyusul sebagai `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

`ccam list` menambahkan kolom `Organization` jika akun Anda berasal dari lebih dari satu organisasi (paket pribadi ditampilkan sebagai `personal`).

`ccam list --json` mencetak daftar akun sebagai JSON untuk skrip. Setiap akun berupa objek dengan `slot`, `shortcut`, `name`, `email` (email login saat ini, seperti di tabel), `default`, `dir`, `last_used` (tidak ada jika akun belum pernah dijalankan), `groups`, `share`, `plan`, dan `org`. `share` memetakan setiap item (`mcp`, `settings`, `memory`, `extensions`, `history`) ke grup asalnya, atau ke `"local"`.

`ccam use 2` menjadikan akun di slot 2 sebagai akun default, yaitu akun yang dijalankan jika Anda tidak menyebutkan nama akun dan tidak ada akun yang ditetapkan untuk [folder](/features/folder) saat ini. Perintah ini hanya mengubah `default` di `config.toml` dan tidak menerima opsi.

### Login ulang dan logout

```sh
ccam login work
ccam login --expired
```

`ccam login work` menjalankan login ulang untuk akun `work` yang sudah ada, dengan cara yang sama seperti `ccam add` ([Cara kerjanya](#how-it-works), langkah 5 dan 6). Claude Code hanya memakai email sebagai petunjuk untuk halaman login, jadi Anda bisa saja login ke akun Claude yang berbeda dari sebelumnya. ccam membandingkan login baru dengan `[profile.login]` dan memberitahukannya (`ccam: this login is other@company.com, but work was dev@company.com before.`). Login baru tetap dipakai, dan ccam memberi tahu cara membatalkannya: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Login ke akun Claude lain juga membuang [catatan batas](/features/usage#the-limit-record) akun itu, karena batas tersebut milik akun Claude sebelumnya. Jika ada akun ccam lain yang login ke akun Claude yang sama, ccam memperingatkan bahwa keduanya berbagi batas penggunaan.

`ccam login --expired` menjalankan login, satu per satu, untuk setiap akun yang belum pernah login atau yang login-nya sudah kedaluwarsa: refresh token-nya kedaluwarsa, atau Claude Code menghapus login itu setelah server menolaknya. Sebelum browser pertama terbuka, perintah ini memastikan `config.toml` bisa disimpan. `--expired` adalah satu-satunya opsi `ccam login`.

```sh
ccam logout side
```

`ccam logout side` menjalankan `claude auth logout` di akun itu dan menghapus email yang tersimpan; catatan login tetap ada, jadi login berikutnya dicocokkan dengan catatan itu. Claude Code mencabut login dan menghapus semua yang disimpannya untuk akun itu, termasuk info masuk server MCP. Karena itu, ccam memperingatkan Anda dan bertanya dulu jika:

- login itu menyimpan info masuk MCP;
- akun sedang berjalan (sesinya juga ikut ter-logout);
- folder akun lain memegang login yang sama (folder hasil salinan), yang juga ikut dicabut oleh logout ini.

Contohnya:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` atau `--yes` langsung logout tanpa bertanya. Untuk login sebagai akun Claude lain, `ccam login <name>` saja sudah cukup, dan info masuk MCP tetap dipertahankan.

### Mengganti nama dan menghapus akun

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal` mengganti nama akun `side` menjadi `personal`. Foldernya, data yang disimpan ccam atas nama akun itu, dan catatan sesinya ikut pindah ke nama baru. Akun itu tetap menjadi akun default jika sebelumnya default, dan perintah pintasannya tidak berganti nama dan tetap berfungsi. Perintah ini tidak menerima opsi.

`ccam remove personal` bertanya dulu. Setelah itu, perintah ini me-logout akun jika foldernya dibuat ccam, memindahkan folder itu ke folder sampah di `~/.local/share/ccam/trash/`, dan menghapus pintasan akun. `-y` atau `--yes` menghapus tanpa bertanya. Akun yang didaftarkan dengan `ccam import` mempertahankan folder dan login-nya ([Keamanan dan kasus khusus](#safety-and-edge-cases)).

Kedua perintah ini menolak dijalankan selama Claude Code masih berjalan sebagai akun itu. [Mengganti nama dan menghapus](#rename-and-remove) menjelaskan apa saja yang dipindahkan, dalam urutan apa, dan kapan folder tetap memakai nama lamanya.

### Pelengkapan otomatis shell

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh` mencetak skrip pelengkapan otomatis untuk zsh yang juga melengkapi nama akun; contoh di atas menyimpannya di folder pertama dalam `fpath` zsh. `bash`, `fish` dan `powershell` bekerja dengan cara yang sama, sedangkan shell lain gagal dengan `only bash, zsh, fish and powershell are supported`.

## Cara kerjanya

Menambahkan akun berarti membuat foldernya, bergabung ke grup-grupnya, menyimpan konfigurasi, login, dan membuat pintasan, dengan urutan itu. Saat Anda menjalankan `ccam add work --shortcut ccwork`, ccam menjalankan langkah-langkah ini:

<!-- motion:accounts-add -->

1. ccam memeriksa nama dan pintasan sebelum membuat apa pun.
2. ccam membuat `~/.local/share/ccam/profiles/work/` dengan mode `0700` dan memberi akun nomor slot kosong yang terkecil, sehingga nomor akun yang sudah dihapus dipakai lagi. Akun pertama menjadi akun default.
3. Akun bergabung ke grup-grupnya (`default`, kecuali `--group` atau `--no-group` menentukan lain; akun pertama membuat `default`), dan ccam menautkan folder baru yang masih kosong ke grup-grup itu, misalnya `settings.json` ke `groups/default/settings.json`. Jika langkah ini gagal, folder baru dihapus, karena folder yang tertinggal akan menggagalkan setiap percobaan ulang dengan `folder already exists`.
4. Akun disimpan ke `~/.config/ccam/config.toml` lewat file sementara, `fsync`, lalu `rename`, sehingga crash tidak pernah meninggalkan konfigurasi yang setengah tertulis.
5. ccam menjalankan `claude auth login` dengan `CLAUDE_CONFIG_DIR` diatur ke folder akun, dan `--email` dengan email terakhir akun itu agar halaman login sudah terisi. Jika login gagal, akun tetap ada; ccam menampilkan galatnya dan meminta Anda menjalankan `ccam login work` nanti.
6. ccam membaca `oauthAccount` dari `profiles/work/.claude.json`: email, ID akun dan organisasi, nama organisasi, dan paketnya (`claude_max`, `claude_team` …). File itu bisa berukuran beberapa megabyte, jadi ccam hanya memindai satu kunci itu alih-alih mem-parsing seluruh file. ccam menyimpan detail ini di `[profile.login]` dalam `config.toml`.
7. ccam menautkan `~/.local/bin/ccwork` ke biner ccam (saat dijalankan, biner itu mencari `argv[0]` di `config.toml`), lalu mencatat tautan itu di `~/.local/state/ccam/shortcuts.json`. Jika tautan tidak bisa dibuat, akun tetap ditambahkan, ccam menjelaskan alasannya (`Could not create shortcuts: …`), dan ringkasan menampilkan `shortcut: ccwork (not created; see above)`.

Login bisa memakan waktu beberapa menit, dan sementara itu proses ccam lain mungkin menyimpan konfigurasi. Karena itu, perintah yang menunggu memuat ulang `config.toml`, menerapkan satu perubahan itu saja (di sini, email), lalu menyimpan. `ccam remove` juga memuat ulang setelah bertanya, dengan alasan yang sama.

### Mengganti nama dan menghapus

`ccam rename` dan `ccam remove` bekerja pada folder akun dan pada apa yang disimpan ccam atas nama akun itu di tempat lain, yaitu:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- cache penggunaan `~/.local/state/ccam/usage/<name>.json` dan `<name>.statusline.json`;
- catatan batas `<name>.limit.json`;
- catatan sesi di `~/.local/state/ccam/handoff/<name>/`.

`ccam remove work` menanganinya dengan urutan ini:

<!-- motion:accounts-remove -->

1. `ccam remove` pertama-tama menolak jika akun sedang berjalan, lalu bertanya, dan memeriksa lagi setelah Anda menjawab (untuk menangkap sesi yang dimulai selagi pertanyaan masih terbuka).
2. Sebelum mengubah apa pun, perintah ini memastikan `config.toml` bisa disimpan.
3. Jika akun membagikan ekstensi, ccam menulis ulang `installed_plugins.json` dan `known_marketplaces.json` milik grup, karena Claude Code menyimpan path plugin absolut yang mungkin melewati folder akun ini.
4. Berikutnya, akun terkelola (akun yang foldernya dibuat ccam, bukan yang didaftarkan dengan `ccam import`) di-logout: `claude auth logout` dijalankan di foldernya, sehingga tidak ada login yang masih berlaku tertinggal di folder sampah (atau, di macOS, di item Rantai Kunci (Keychain) yang dinamai menurut folder itu, yang akan diwarisi akun baru dengan nama yang sama). Langkah ini dilewati untuk akun kunci API dan jika folder akun lain memegang login yang sama, karena logout akan ikut mencabutnya. Logout yang gagal dilaporkan, dan penghapusan tetap berlanjut.
5. ccam memindahkan folder ke `~/.local/share/ccam/trash/<name>-<time>/`, akun dikeluarkan dari `config.toml`, path-path di atas dihapus agar akun baru dengan nama yang sama tidak mewarisinya, dan tautan pintasan dihapus: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Jika ternyata `config.toml` tidak bisa disimpan, folder dikembalikan dari folder sampah. Untuk memulihkan akun yang sudah dihapus, pindahkan foldernya kembali dari folder sampah dan login lagi.

`ccam rename` mengganti nama folder dan menulis ulang path plugin di `plugins/` dari folder lama ke folder baru. Path-path di atas ikut dipindahkan ke nama baru, dan akun tetap menjadi default jika sebelumnya default. Catatan sesi juga diperbarui, sehingga `ccam next --continue` tetap menemukannya. Perintah pintasan tetap memakai namanya. Jika penulisan ulang plugin gagal, atau `config.toml` tidak bisa disimpan, nama folder dikembalikan.

Di macOS, dan di Windows jika Claude Code menyimpan login di Manajer Kredensial (Credential Manager), nama folder itu sendiri tidak diubah, karena login dan info masuk MCP disimpan menurut path folder, dan folder yang dipindahkan akan ter-logout. Konfigurasi lalu mencatat folder itu sebagai `folder` di samping nama baru, dan ccam menampilkan `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Keamanan dan kasus khusus

- `ccam rename` dan `ccam remove` menolak dijalankan selama akun sedang berjalan, dengan ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, karena sesi itu terus menulis ke folder akun. Pemeriksaan ini mencakup Claude Code apa pun cara menjalankannya: lewat ccam, `claude` biasa, IDE, sesi latar belakang, dan daemon-nya.
- `ccam rename`, `ccam remove`, dan `ccam logout` menolak dijalankan selama proses ccam lain sedang memperbarui atau mengubah login itu: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Selama perubahan grup sedang berlangsung di proses ccam lain, `ccam rename` dan `ccam remove` menolak dengan `another ccam process is changing the groups right now; try again when it is done`. Jika perubahan grup terakhir terhenti di tengah jalan, keduanya menolak dengan ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- `ccam remove` pada akun yang diimpor mempertahankan folder dan login-nya, untuk `claude` biasa. Jika akun itu berada di grup, akun lebih dulu keluar dari grup-grupnya seperti yang dilakukan `ccam group leave`: setiap item bersama diganti dengan salinan versi grup di dalam folder itu, dan server MCP grup masuk ke `.claude.json`-nya. Setelah itu pendaftarannya dibatalkan: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Cadangan `.claude.json` yang dibuat ccam dipindahkan ke `<folder>/.ccam-backup/mcp-<time>`; jika tidak bisa dipindahkan, cadangan itu tetap di `~/.local/state/ccam/mcp/<name>/backups`, dan pesannya menyebutkan hal itu. `~/.claude` Anda tidak dipindahkan ke folder sampah.
- Dua akun tidak boleh memakai folder yang sama: `config.toml` yang menyebut satu folder dua kali gagal dimuat.
- `ccam add` menolak nama yang foldernya sudah ada di `profiles/`, dan mengarahkan Anda ke `ccam import`. Di macOS, perintah ini juga berhenti jika Rantai Kunci masih menyimpan login atau info masuk MCP untuk path folder baru itu, sisa dari ccam versi lama, dan menyebutkan perintah `security delete-generic-password` untuk menghapusnya. Jika `config.toml` tidak bisa disimpan, folder baru dihapus lagi.
- `ccam import` menolak folder yang sudah terdaftar, path yang bukan folder, dan nama yang sudah dipakai. ccam juga memperingatkan jika folder itu salinan `~/.claude` (login yang sama), meskipun `~/.claude` sendiri tidak terdaftar.
- `ccam logout` bertanya dulu jika akun sedang berjalan; `ccam login` tidak memeriksanya.
- Jika penerusan login tidak bisa menjangkau Claude Code, misalnya karena login sudah berakhir, ccam menampilkan `ccam: could not pass the sign-in to Claude Code:` beserta alasannya. Galat HTTP biasanya berarti kode sudah kedaluwarsa; mulai login lagi.

## Terkait

- [Penyiapan pertama](/docs/quick-start)
- [Berpindah akun](/features/launch)
- [Perintah pintasan](/features/shortcuts)
- [Berbagi antarakun](/features/share)
- [Akun kunci API](/features/api)
