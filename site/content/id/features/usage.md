---
title: "Penggunaan semua akun"
description: "ccam usage menampilkan batas 5 jam, mingguan, dan per model semua akun Claude Code sekaligus; ccam statusline menampilkan akun dan penggunaannya di Claude Code."
updated: 2026-12-27
order: 3
translation: machine
sourceHash: "964d690e841c"
---

`ccam usage` menampilkan seberapa banyak setiap batas sudah terpakai di semua akun sekaligus: batas 5 jam, batas mingguan, dan batas mingguan khusus setiap model (seperti Fable). Pakai perintah ini sebelum memulai tugas yang panjang, atau saat Claude Code memberi tahu bahwa batas sudah dekat, untuk melihat akun mana yang masih punya sisa kuota. `ccam statusline` menampilkan nama akun dan penggunaannya di status line Claude Code selama Anda bekerja. Untuk melihat token dan perkiraan biaya di balik penggunaan itu, `ccam ccusage` menjalankan [ccusage](https://ccusage.com) pada percakapan semua akun ([di bawah](#tokens-and-costs-ccam-ccusage)).

## Penggunaan

### Semua akun sekaligus

```sh
ccam usage
ccam u
```

`ccam usage`, atau singkatnya `ccam u`, mengecek setiap akun dan menampilkan seberapa banyak setiap batasnya sudah terpakai. Perintah ini tidak menerima argumen, tetapi menerima `--dry-run`, karena tidak mengubah apa pun selain cache-nya sendiri.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Setiap akun mendapat satu baris berisi nomor, nama, dan umur angka-angkanya; `(cached)` berarti angkanya berasal dari file tersimpan, bukan dari endpoint. Di bawahnya, setiap batas mendapat satu baris berisi bilah 20 sel, persentase, dan waktu sampai jendelanya di-reset: `5-hour`, `Weekly` (semua model), lalu jendela mingguan khusus setiap model, seperti `Fable`. Jendela yang tidak dimiliki akun itu menampilkan `-`. Persentase berubah kuning pada 80% dan merah pada 100%. Di terminal, semua akun langsung muncul sebagai `fetching…`, lalu baris setiap akun digambar begitu akun itu menjawab.

Jika Claude Code menolak permintaan karena sebuah jendela sudah penuh, jendela itu menampilkan 100% sampai di-reset, kecuali pengecekan yang dilakukan paling cepat 5 menit setelah batas tercapai menunjukkan jendela itu kembali punya sisa kuota ([catatan batas](#the-limit-record)).

Akun yang belum login menampilkan `not logged in → ccam login <name>`, dan akun kunci API menampilkan `no limits (API)`. Login yang kedaluwarsa dibahas [di bawah](#expired-logins).

Baris terakhir, yang hanya muncul jika Anda punya lebih dari satu akun, menyebutkan akun yang akan dibuka [`ccam next --auto`](/features/next), dengan aturan yang hampir sama: `auto_max_usage`, `auto_strategy`, [prioritas](/docs/account-selection#priority) jika `use_priority = true`, sesi yang sedang berjalan, dan organisasi akun yang terakhir Anda pakai, serta tidak pernah menyebut akun yang punya jendela di 100% ([Cara ccam memilih akun](/docs/account-selection#choosing-by-usage)). Berbeda dengan `ccam next --auto`, baris ini tidak memeriksa login, jadi bisa saja menyebut akun yang login-nya sudah kedaluwarsa. Dengan strategi default `headroom`, baris itu berbunyi `→ Most headroom: <name>`; dengan `expiring`, `expiring-weekly`, atau `balance`, atau ketika prioritas yang menentukan pilihan, baris itu menyertakan alasannya, seperti `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Untuk melanjutkan sebagai akun itu saat batas tercapai, lihat [Melanjutkan saat batas tercapai](/features/next) dan [Perpindahan akun otomatis](/features/auto-switch).

### Memantau angka

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch` menggambar ulang laporan setiap 60 detik sampai Anda menekan Ctrl+C, dan `--watch=10` setiap 10 detik. Nilai 0 atau kurang juga berarti 60. Nilainya ditulis setelah `=`: `--watch 10` ditolak dengan petunjuk.

### Akun dengan sisa kuota lebih dulu

```sh
ccam usage --usable-first
```

`--usable-first` menampilkan akun yang punya sisa kuota lebih dulu, lalu akun yang kena batas, dimulai dari yang paling cepat bisa dipakai lagi, lalu akun yang penggunaannya tidak diketahui. Tanpa opsi ini, akun diurutkan menurut nomor.

Baris mingguan diakhiri `ahead of pace` jika akun sudah memakai paling sedikit 15 poin lebih banyak dari bagian minggu yang sudah berlalu. Tanda ini tidak muncul pada hari pertama dalam seminggu.

### Detail dan JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`) menambahkan baris `source:` di bawah setiap akun: asal angka-angkanya (endpoint penggunaan, Claude Code, status line, file tersimpan, atau batas penggunaan yang dilaporkan Claude Code). Jika catatan batas menggantikan angka-angka itu, baris seperti `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset` menyusul.

`--json` mencetak laporan sebagai JSON untuk skrip: `name`, `slot`, `status`, `limits` (dengan `credits` jika kredit penggunaan akun itu aktif), `source`, `at`, `error`, serta `limited` dan `limited_windows` jika catatan batas menetapkan jendela menjadi 100%. Jika tidak ada akun, perintah ini mencetak `[]`.

### Memilih sumber angka

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source` menentukan cara ccam mendapatkan angkanya:

- `live` bertanya ke endpoint penggunaan dengan login setiap akun. Ini default-nya, kecuali `usage_source` di `config.toml` menyatakan lain.
- `claude` meminta Claude Code yang mengecek penggunaan, jadi ccam tidak mengirim token apa pun ([di bawah](#usage-from-claude-code-itself)).
- `cache` hanya menampilkan angka tersimpan dan tidak membuat permintaan jaringan.

Nilai lain gagal dengan `--source must be live, claude or cache`. Hasil pengecekan yang umurnya kurang dari 60 detik dipakai lagi alih-alih bertanya ulang; `--no-cache` tetap bertanya ulang, kecuali untuk akun yang diminta endpoint untuk menunggu setelah terlalu banyak permintaan ([Asal angka penggunaan](#where-the-numbers-come-from)).

### Penggunaan dari Claude Code sendiri

Dengan `usage_source = "claude"` di bagian atas `config.toml` (di atas `[[group]]`, `[[profile]]`, atau `[[folder]]` yang pertama), atau dengan `--source claude`, ccam sama sekali tidak membaca token login. Untuk setiap akun, ccam menjalankan `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` di folder akun itu dan mengirim permintaan `get_usage` Claude Code lewat input standar (Claude Code 2.1.270 atau yang lebih baru). Claude Code mengecek penggunaan dengan login-nya sendiri dan menjawab dengan jendela 5 jam, mingguan, dan per model.

`--safe-mode` mencegah hook, server MCP, dan plugin akun itu dijalankan, dan tidak ada sesi yang disimpan. Setiap akun perlu menjalankan Claude Code satu kali (sekitar satu detik), jadi sumber ini lebih lambat daripada `live`. Semua akun ditanya sekaligus, masing-masing dengan batas waktu 20 detik, dan cache 60 detik berlaku seperti biasa.

Login yang token aksesnya sudah kedaluwarsa, atau akan kedaluwarsa dalam 5 menit, mendapat 50 detik, karena Claude Code memperbaruinya saat dimulai, dan pembaruan yang terputus bisa menghilangkan login. Jika ccam berhenti menunggu, ccam memberi pembaruan seperti itu 5 detik lagi, lalu meminta Claude Code keluar dengan SIGTERM, dan Claude Code menunggu 2 detik lagi untuk pembaruan yang sudah dimulainya (Windows tidak punya SIGTERM, jadi di sana prosesnya dihentikan paksa).

Login yang sudah kedaluwarsa sepenuhnya menampilkan `` login expired → `ccam login <name>` `` tanpa menjalankan Claude Code. Claude Code menandai permintaan ini sebagai eksperimental, jadi jika permintaan itu berhenti dijawab, ccam menampilkan angka tersimpan dan `ccam doctor` melaporkannya. Jika Claude Code menjawab bahwa pengecekannya sendiri gagal, ccam menampilkan angka tersimpan dengan `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, bukan paket tanpa batas.

Jika `--dry-run` dipakai, ccam tidak menjalankan Claude Code, karena Claude Code menulis ke folder akun; sebagai gantinya, ccam menampilkan angka tersimpan. `usage_source` menerima `live` atau `claude`; `cache` hanya bisa dipilih lewat `--source`.

### Penggunaan dari komputer lain

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Jika beberapa komputer menjalankan akun yang sama, satu komputer bisa mengecek penggunaan untuk semuanya. `ccam usage import` membaca output `ccam usage --json` dari file, atau dari input standar dengan `-`, dan mencocokkan akun menurut email dan organisasi. Tidak ada login yang dibaca atau dikirim. `--hold 10m` mencegah komputer penerima mengecek sendiri akun-akun itu selama 10 menit (paling lama satu jam); `--hold 0` mengakhirinya. Output yang umurnya lebih dari satu jam ditolak, dan batas yang dilaporkan Claude Code di komputer penerima tetap berlaku.

## Login yang kedaluwarsa

Token akses berlaku beberapa jam, dan Claude Code memperbaruinya saat dimulai. `ccam usage` tidak memperbaruinya untuk Anda, karena memperbarui login saat sesi Claude Code sedang memakainya bisa membuat sesi itu ter-logout. Akun yang token aksesnya sudah kedaluwarsa menampilkan ``access token expired; `ccam <name>` renews it when it starts``, di atas angka tersimpannya jika ada: jalankan akun itu sekali dengan `ccam <name>` dan Claude Code akan memperbarui tokennya, atau tambahkan `--refresh`. [Dasbor](/features/dashboard) memperbarui token yang kedaluwarsa seperti `--refresh`. Login yang sudah kedaluwarsa sepenuhnya, karena refresh token-nya kedaluwarsa atau Claude Code menghapusnya setelah server menolaknya, menampilkan `` login expired → `ccam login <name>` `` dan perlu login baru.

```sh
ccam usage --refresh
```

Dengan `--refresh`, ccam memperbarui token akses yang kedaluwarsa. Login yang tersimpan di Rantai Kunci (Keychain) macOS diperbarui oleh Claude Code, yang dijalankan ccam sebentar di folder akun itu, jadi ini juga berlaku untuk akun yang sedang berjalan dan akun yang diimpor, dan biasanya hanya butuh beberapa detik (paling lama 50). Login lain diperbarui ccam sendiri, tetapi hanya untuk akun yang tidak punya sesi Claude Code yang sedang berjalan, bagaimanapun sesi itu dijalankan, dan tidak pernah di `~/.claude` yang diimpor; pembaruan itu bisa memakan waktu hingga 30 detik ([Memperbarui token](#renewing-tokens)). Opsi ini tidak bisa digabung dengan `--dry-run`, karena menulis ulang token login: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## Penggunaan di status line

```sh
ccam statusline install
```

Setelah itu, Claude Code menampilkan nama akun dan penggunaannya di status line, misalnya:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Setiap jendela punya bar 8 sel, yang terisi per seperdelapan sel, lalu persentasenya dan, setelah `↻`, sisa waktu sampai di-reset (`42m`, `1h52m`, `4d3h`). Bar dan persentase berwarna hijau di bawah 70%, kuning mulai 70%, dan merah mulai 90%; jika `NO_COLOR` diatur, keduanya tanpa warna. `Fable` adalah batas mingguan Fable akun itu, diambil dari angka yang sudah disimpan ccam untuk akun tersebut (status line tidak pernah menanyakannya ke endpoint penggunaan), dan baris ini hanya muncul jika angka itu memuatnya dan waktu reset-nya belum lewat. ccam meredupkannya jika angka itu sudah lebih dari satu jam, kecuali [catatan batas](#the-limit-record) menahannya di 100%; warna redup tetap ada saat `NO_COLOR` diatur, supaya angka lama tidak terlihat seperti angka terkini. Mulai 90%, baris itu juga menyarankan `→ ccam next --auto --continue`, kecuali baris itu membungkus perintah status line Anda sendiri. Jika sebuah akun sudah punya perintah status line, ccam mempertahankannya dan menaruh nama akun di depannya. Status line juga menyimpan angkanya, yang dipakai `ccam usage` saat endpoint tidak menjawab ([pengumpul data status line](#the-status-line-collector)).

`ccam statusline install` tidak menerima opsi. Perintah ini menulis perintah `ccam statusline` ke `settings.json` setiap akun. Perintah itu membaca JSON status line dari Claude Code lewat input standar, dan satu-satunya opsinya adalah `--wrap <command>`: perintah status line yang sudah ada, yang baris output pertamanya diberi nama akun di depannya. Keduanya menolak `--dry-run` dengan `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Token dan biaya: `ccam ccusage`

`ccam usage` menampilkan seberapa banyak setiap batas sebuah akun sudah terpakai. [ccusage](https://ccusage.com) menghitung hal lain: token dan perkiraan biaya dalam log percakapan Claude Code. Jika dijalankan sendiri, ccusage hanya mencari log Claude Code di `~/.claude` dan `~/.config/claude` (atau di folder yang ditunjuk `CLAUDE_CONFIG_DIR`), jadi satu-satunya akun ccam yang bisa dilihatnya adalah akun yang diimpor di tempatnya di `~/.claude`. `ccam ccusage` menjalankannya dengan `CLAUDE_CONFIG_DIR` berisi folder setiap akun yang punya percakapan, sehingga satu laporan mencakup semuanya:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

`ccam ccusage` saja mencetak laporan harian ccusage untuk semua akun. ccam membaca opsinya sendiri lebih dulu, dan mulai dari argumen pertama yang bukan opsi ccam, semuanya diteruskan ke ccusage persis seperti yang Anda ketik: `daily --breakdown` menambahkan biaya per model, dan `claude monthly --json` hanya mencakup Claude Code, per bulan, dalam format JSON. `ccam ccusage -- --help` menampilkan bantuan ccusage sendiri. Satu-satunya argumen yang mungkin diubah ccam adalah `--config`, untuk `bun x` dan `npx` (lihat di bawah).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`) membatasi laporan ke akun yang Anda sebutkan, dengan nama atau nomor, dipisahkan koma atau dengan mengulang opsinya. `blocks --active` menampilkan blok 5 jam yang sedang berjalan, dan setiap akun punya bloknya sendiri, jadi sebutkan satu akun saja untuk laporan ini.

ccam menjalankan `ccusage` jika sudah terinstal; jika tidak, `bun x ccusage`; dan jika itu pun tidak ada, `npx ccusage@latest`. Dua yang terakhir mengunduh ccusage dari npm. Keduanya dimulai di folder ccam sendiri (`~/.local/state/ccam/ccusage`), bukan di folder tempat Anda berada, sehingga proyek di sana tidak bisa menentukan apa yang dijalankan keduanya lewat `node_modules/.bin`, `bin` di `package.json`, atau registri di `.npmrc` miliknya. `ccam --dry-run ccusage` mencetak perintah yang akan dijalankan, beserta `cd` ke folder itu, alih-alih menjalankannya. Jika tidak ada satu pun yang tersedia, ccam meminta Anda menginstal Node.js, Bun, atau ccusage. Di Linux dan macOS, ccusage menggantikan ccam; di Windows, ccam menunggunya dan keluar dengan kode keluar ccusage. Di WSL, ccam melewati `ccusage`, `bun`, atau `npx` yang ada di drive Windows, karena program itu akan berjalan sebagai program Windows tanpa folder akun.

- Laporan mencakup akun yang foldernya berisi percakapan (folder `projects`). Percakapan yang dibagikan antarakun lewat grup hanya dihitung sekali.
- Dengan `-a`, akun yang berbagi riwayat lewat grup ikut membawa percakapan seluruh grup, dan ccam menyebutkan milik siapa saja: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- ccusage juga melaporkan alat coding lain yang ditemukannya, seperti Codex, kecuali Anda menyebut salah satunya: `ccam ccusage claude daily` hanya mencakup Claude Code.
- Saat dijalankan ccam, ccusage hanya membaca pengaturannya (`ccusage.json`) dari `./.ccusage` dan folder akun. `--config` menunjuk file lain: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Karena `bun x` dan `npx` dimulai di folder ccam sendiri, ccam meneruskan `./.ccusage/ccusage.json` ke keduanya lewat `--config` jika file itu ada dan Anda tidak menunjuk file lain, dan mengubah `--config` yang relatif menjadi path lengkap. Akibatnya, ccusage membaca path relatif lain, seperti `--pi-path`, dari folder ccam, jadi tulis path seperti itu dengan lengkap.
- ccusage akan membaca folder yang path-nya mengandung koma sebagai dua folder, jadi ccam menolaknya dan menyebutkan akunnya; keluarkan akun itu dari laporan dengan `-a`.
- `ccusage` adalah perintah ccam, jadi akun bernama ccusage dijalankan dengan `ccam run ccusage`; `ccam doctor` memberitahukan hal ini.

## Token per prompt: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens` menghitung token yang dikirim dan diterima dalam 24 jam terakhir, pertama per akun, lalu untuk setiap dari 25 prompt terbaru, berdasarkan percakapan di komputer ini. `--hours` melihat lebih jauh ke belakang, `--limit` menentukan jumlah prompt yang ditampilkan (0 untuk total saja), dan `-a` membatasi pada satu akun. Perintah ini menampilkan angka, waktu, model, dan nama folder proyek, tidak pernah isi prompt atau balasan. Tidak ada program lain yang dibutuhkan; untuk biaya, pakai `ccam ccusage`.

Jika akun berbagi riwayat, ccam berpedoman pada akun yang ditulis Claude Code ke dalam percakapan dan pada catatannya sendiri untuk setiap percakapan yang dipindahkannya. Permintaan yang akunnya tidak diketahui dari keduanya ditampilkan sebagai `?`. Percakapan yang Anda lanjutkan secara manual sebagai akun lain tetap dihitung untuk akun tempat percakapan itu dimulai.

## Cara kerjanya

### Asal angka penggunaan

Angka-angkanya berasal dari tiga tempat:

- Endpoint penggunaan Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, yang dipanggil dengan login masing-masing akun. Endpoint ini tidak didokumentasikan secara publik dan bisa berubah; `ccam doctor` memberi tahu Anda jika formatnya berubah.
- Nilai yang diberikan Claude Code ke perintah status line-nya, yang disimpan `ccam statusline`.
- Pengecekan oleh Claude Code sendiri, dengan `usage_source = "claude"` ([di atas](#usage-from-claude-code-itself)).

ccam mengecek semua akun sekaligus, masing-masing dengan pengecekannya sendiri, dan menggambar ulang baris sebuah akun begitu akun itu menjawab. Koneksi ke endpoint boleh memakan waktu hingga 2 detik, dan setiap akun mendapat total 3 detik. Akun yang gagal atau tidak menjawab tepat waktu menampilkan angka tersimpannya, jadi satu akun yang lambat tidak pernah menahan akun lain. ccam tidak mengikuti pengalihan, karena pengalihan akan mengirim token ke tempat lain, dan hanya membaca jawaban paling banyak 1 MB.

<!-- motion:usage-fetch -->

`personal` dan `work` menjawab tepat waktu dan menampilkan angka terkini. `side` butuh lebih dari 3 detik, jadi ccam menampilkan angka tersimpannya. ccam lalu menggambar satu blok per akun dan memilih akun yang disebut di baris terakhir.

Untuk satu akun, urutan pemeriksaannya seperti ini:

<!-- motion:usage-cache -->

1. Dengan `--source cache`, ccam langsung memakai angka tersimpan.
2. Kecuali ada `--no-cache`, hasil dari endpoint di `~/.local/state/ccam/usage/<name>.json` yang diukur kurang dari 60 detik lalu dipakai lagi, dinilai menurut waktu sekarang: jendela yang sudah di-reset sejak itu menampilkan 0%, dan file yang tanggalnya mendahului jam sistem tidak dianggap baru. Menjalankan `ccam usage` dua kali berturut-turut hanya memakan satu permintaan per akun.
3. ccam membaca login dari `.credentials.json` (atau Rantai Kunci macOS) tanpa mengubahnya, dan hanya bagian `claudeAiOauth`-nya. Jika tidak ada login langganan, akun menampilkan `not logged in`, atau `no limits (API)` jika `.claude.json` berisi kunci API. Login yang refresh token-nya sudah kedaluwarsa, atau yang sudah dihapus Claude Code, menampilkan `` login expired → `ccam login <name>` `` dan tidak dicek.
4. Token akses yang kedaluwarsa tidak dipakai. Tanpa `--refresh`, akun menampilkan angka tersimpannya dengan ``access token expired; `ccam <name>` renews it when it starts``.
5. Jika tidak, ccam memanggil endpoint. 401 atau 403 dianggap login kedaluwarsa (`login expired: authentication failed (401)`), sedangkan status lain atau jawaban yang tidak bisa dibaca dianggap galat; keduanya kembali ke angka tersimpan. Pengecekan yang dihentikan dengan Ctrl+C menampilkan `cancelled`. 429 berarti endpoint sudah menerima terlalu banyak permintaan untuk akun ini: ccam menulis `<name>.pause` berisi waktu untuk bertanya lagi (`Retry-After`, atau 5 menit, paling lama satu jam), menampilkan angka tersimpan dengan `rate limited by the usage endpoint; asking again after 15:10`, dan tidak memanggil endpoint untuk akun itu sampai waktu tersebut, bahkan dengan `--no-cache`. Bertanya lagi saat itu juga hanya akan memperpanjang pembatasan.
6. Jawaban yang berhasil ditulis ke `<name>.json` bersama waktu pengukurannya.

Untuk angka tersimpan, ccam mengambil pengecekan tersimpan yang terbaru (`<name>.json`, atau `<name>.claude.json` dari pengecekan Claude Code) dan, jika `<name>.statusline.json` ditulis setelahnya, menimpakan jendela 5 jam dan mingguan dari status line ke atasnya; jendela per model, yang tidak ada di status line, tetap seperti yang disimpan pengecekan itu. Jendela yang sudah di-reset sejak angkanya disimpan menampilkan 0%, karena persentase lama sudah tidak berlaku. Itulah sebabnya `personal` di contoh menampilkan `0%` tanpa waktu reset.

Endpoint punya dua format jawaban. Format yang lebih baru punya array `limits` dengan entri `session` (5 jam), `weekly_all`, dan `weekly_scoped` (per model). Format yang lebih lama punya objek `five_hour`, `seven_day`, `seven_day_opus`, dan `seven_day_sonnet`. ccam membaca keduanya: array `limits` diutamakan, dan objek lama mengisi apa yang tidak dicakupnya. Jawaban tanpa batas sama sekali dilaporkan sebagai format yang berubah, dan `ccam doctor` memberitahukannya.

### Catatan batas

Saat Claude Code menghentikan sebuah giliran karena batas penggunaan, hook [plugin ccam](/docs/install#claude-code-plugin) membaca permintaan yang ditolak dari percakapan: jendela mana yang penuh (5 jam, mingguan, Opus, Sonnet, atau Fable) dan kapan jendela itu di-reset. Hook menulisnya ke `~/.local/state/ccam/usage/<name>.limit.json`. ccam menimpakan catatan ini di atas apa pun yang diketahuinya, dari sumber mana pun: setiap jendela di dalamnya dihitung 100% sampai di-reset, betapapun lama atau rendahnya angka tersimpan, sehingga `ccam next --auto`, `ccam pick`, `--fallback`, dan [`auto_switch`](/features/auto-switch) tidak memilih akun itu lagi sebelum waktunya.

Sebuah batas bisa berakhir sebelum waktu reset-nya, misalnya saat Anda memakai reset batas (`/limit-reset` di Claude Code). Karena itu, catatan untuk sebuah jendela kalah oleh pengecekan endpoint penggunaan (oleh ccam maupun Claude Code) yang dilakukan 5 menit atau lebih setelah batas tercapai dan menunjukkan jendela itu di bawah 100%. Status line tidak dihitung. Jeda 5 menit itu mencegah akun yang baru saja ditolak dipilih lagi berdasarkan angka yang belum menunjukkan batasnya.

Jika tidak ada informasi lain, hanya catatan itulah yang ditampilkan untuk akun tersebut (`source: the usage limit Claude Code reported` dengan `-v`). Hook tidak menulis catatan untuk sesi tanpa pengawasan (proses `-p` dan sesi latar belakang), meskipun `ccam agent` mencatat batas yang dicapai prosesnya sendiri. Hook juga tidak menulis catatan untuk penghentian yang ditetapkan organisasi (misalnya saat organisasi kehabisan penggunaan atau batas sebuah grup diatur ke $0), karena admin organisasi bisa mencabutnya kapan saja. `ccam login` ke akun Claude lain membuang catatan itu; menghapus filenya juga menghapus catatan.

### Memperbarui token

Refresh token berotasi: memperbaruinya memberi Anda refresh token baru dan membatalkan yang lama. Jika ccam memperbarui login saat Claude Code sedang berjalan sebagai akun yang sama, sesi itu akan ter-logout. Karena itu, `ccam usage` membaca token tetapi tidak pernah menulisnya, kecuali Anda menambahkan `--refresh`.

ccam tidak pernah menulis ke Rantai Kunci macOS. Untuk login kedaluwarsa di sana, ccam menjalankan Claude Code di folder akun itu dengan permintaan yang dijelaskan [di atas](#usage-from-claude-code-itself): Claude Code memperbarui login saat dimulai, dengan lock-nya sendiri, sehingga sesi akun itu yang sedang berjalan tetap login. Setelah itu ccam menanyakan endpoint penggunaan dengan token yang baru. Hanya satu pembaruan untuk satu login yang berjalan pada satu waktu, dan `ccam rename`, `remove`, dan `logout` menolak berjalan selama itu. Setelah Ctrl+C, pembaruan yang sudah dimulai diberi 5 detik lagi sebelum ccam meminta Claude Code keluar. Jika login masih kedaluwarsa sesudahnya, akun menampilkan `token not renewed: still expired after running Claude Code`.

Untuk login di `.credentials.json`, ccam:

1. menolak akun yang didaftarkan di tempatnya dengan `ccam import`, karena `claude` biasa mungkin memakai login itu tanpa sepengetahuan ccam;
2. mengambil file lock, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, sehingga dua proses ccam tidak pernah memperbarui token yang sama bersamaan; selama lock itu dipegang, akun menampilkan `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. `ccam rename`, `remove`, dan `logout` juga mengambil lock ini, dan menolak berjalan selama pembaruan sedang berlangsung;
3. sambil memegang lock, menolak jika ada sesi akun itu yang sedang berjalan, bagaimanapun sesi itu dijalankan (lewat ccam, `claude` biasa, IDE, atau sesi latar belakang beserta daemon di baliknya, yang memperbarui login sendiri), dan melewati permintaan jika proses lain sudah memperbarui token;
4. tidak mengirim apa pun selama Claude Code memegang lock pembaruannya sendiri di folder akun (`.oauth_refresh.lock`, `<folder>.lock`), karena saat itu Claude Code sedang memperbarui login tersebut;
5. mengirim refresh token ke endpoint token dan menunggu jawabannya hingga 30 detik, sama dengan waktu yang diberikan Claude Code untuk pembaruannya sendiri. Permintaan yang sudah terkirim tidak pernah dihentikan, bahkan oleh Ctrl+C: server mungkin sudah merotasi refresh token, dan hanya responsnya yang membawa login baru. Ctrl+C atau hangup mengakhiri pengecekan lainnya, dan ccam keluar (130 setelah Ctrl+C) begitu jawaban tersimpan;
6. menyimpan sambil memegang lock tulis Claude Code (`.storage-write.lock`) dan hanya mengubah kolom token di `.credentials.json` sesuai isinya saat itu: apa yang ditulis Claude Code sementara itu (info masuk MCP) tetap ada, login yang diperbarui Claude Code sementara itu dipertahankan, dan logout tidak pernah dibatalkan. Jika jawaban menyebutkan masa berlaku refresh token yang baru, nilai itu disimpan sebagai `refreshTokenExpiresAt`, seperti yang dilakukan Claude Code.

Refresh yang tidak berhasil menyebutkan alasannya, di baris akun atau di atas angka tersimpannya: misalnya `token not renewed: a session is running`, atau `login may be lost: …` jika permintaan sudah terkirim tetapi jawabannya tidak bisa dipakai atau disimpan, disertai saran untuk menjalankan `ccam login <name>` jika Claude Code kemudian meminta Anda login.

### Pengumpul data status line

Claude Code menjalankan perintah status line dan mengalirkan dokumen JSON kepadanya. ccam membaca nama model dan `rate_limits` dari dokumen itu:

<!-- motion:usage-statusline -->

1. ccam menentukan akun dari `CCAM_PROFILE`, yang diatur ccam saat menjalankan Claude Code, atau, jika tidak ada, dengan mencocokkan `CLAUDE_CONFIG_DIR` dengan folder akun.
2. ccam membaca `rate_limits.five_hour` dan `rate_limits.seven_day`. JSON itu tidak berisi rate limit untuk akun kunci API, atau sebelum respons pertama sesi; dalam kasus itu, tidak ada yang disimpan.
3. ccam menulis `~/.local/state/ccam/usage/<name>.statusline.json`. `ccam usage` memakainya saat endpoint tidak menjawab.
4. ccam mencetak `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. Model dihilangkan jika tidak diketahui, dan sebuah jendela dihilangkan jika penggunaannya tidak diketahui; `Fable <bar> N% ↻<left>` menyusul setelahnya jika angka tersimpan punya jendela itu (dengan reset yang belum lewat), dan bagian `↻` dihilangkan jika sebuah jendela tidak punya waktu reset yang diketahui di depan. Jika ada `--wrap`, ccam menjalankan perintah Anda lewat `sh -c` dengan input yang sama dan mencetak output-nya seperti cara Claude Code menampilkan status line: setiap baris yang tidak kosong, dengan `[name]` di depan baris pertama. Perintah yang gagal hanya menampilkan nama akun. Di Windows, ccam menjalankan perintah itu seperti Claude Code: dengan Git Bash jika terinstal, atau dengan PowerShell jika tidak.
5. Jika penggunaan 5 jam atau mingguan sudah 90% atau lebih dan ada akun lain, baris kedua di bawah baris itu menampilkan `→ ccam next --auto --continue`, misalnya `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. Output perintah yang dibungkus tidak mendapat petunjuk seperti itu.

Perintah yang dibungkus tidak punya batas waktu sendiri: Claude Code memberi perintah status line waktu 10 menit dan menghentikan proses yang sedang berjalan saat pembaruan yang lebih baru dimulai, jadi perintah yang lambat tampil sama seperti tanpa ccam. Saat Claude Code mengakhiri ccam, perintah itu juga berakhir (di Linux dan macOS, bersama setiap proses yang dijalankannya).

`ccam statusline install` menulis `statusLine` ke `settings.json` setiap akun dan mempertahankan kunci lain di objek itu, seperti `padding`, `refreshInterval`, dan `hideVimModeIndicator`. Jika sebuah akun sudah punya perintah status line, ccam menyimpannya sebagai `--wrap '<old command>'`; di Windows sebagai `--wrap-base64 <base64>`, yang tidak memerlukan tanda kutip di kedua shell. Jika status line sudah menjalankan ccam (dari path lain, atau dengan tanda kutip gaya versi lama), ccam menggantinya alih-alih membungkusnya, dan mempertahankan perintah yang dibungkusnya.

Di Windows, path ke ccam ditulis dengan garis miring biasa dan `~` untuk folder home (`~/.local/bin/ccam.exe statusline`), yang dimengerti Git Bash maupun PowerShell. Path yang memerlukan tanda kutip ditulis lengkap untuk shell yang dipakai Claude Code: `'…'` untuk Git Bash, `& '…'` untuk PowerShell. `settings.json` yang dibagikan lewat grup ditulis sekali, lewat tautannya, sehingga setiap akun di grup itu ikut mendapatkannya. Menjalankan perintah ini lagi menampilkan `(already set)` untuk file yang sudah memakai ccam.

## Keamanan dan kasus khusus

- `ccam usage` tidak pernah mengubah file token kecuali Anda menambahkan `--refresh`. Jika token akses sudah kedaluwarsa, jalankan akun itu sekali dengan `ccam <name>`, dan Claude Code akan memperbaruinya. Login yang sudah kedaluwarsa sepenuhnya memerlukan `ccam login <name>`.
- `--refresh` tidak pernah menyentuh file login akun yang sedang berjalan (bahkan jika Claude Code dijalankan tanpa ccam) atau akun yang diimpor, dan menyerahkan login di Rantai Kunci kepada Claude Code. Refresh yang ditolak menampilkan angka tersimpan beserta alasannya (`token not renewed: …`).
- Endpoint penggunaan tidak didokumentasikan secara publik dan bisa berubah. Jika itu terjadi, Anda tetap melihat angka tersimpan, dan `ccam doctor` melaporkan perubahan format.
- Jika tidak ada angka tersimpan dan tidak ada jawaban, baris akun menampilkan `lookup failed:` beserta alasannya, misalnya `no saved usage` dengan `--source cache`.
- File cache hanya berisi persentase dan waktu reset, tidak pernah token.

## Terkait

- [Cara ccam memilih akun](/docs/account-selection)
- [Melanjutkan saat batas tercapai](/features/next)
- [Perpindahan akun otomatis](/features/auto-switch)
- [Saat Claude Code mencapai batas penggunaan](/guides/usage-limit-workflow)
- [Referensi perintah](/docs/commands)
