---
title: "Melanjutkan saat batas tercapai"
description: "Saat akun mencapai batas penggunaan, ccam next --continue membawa percakapan ke akun lain, /ccam:switch menyerahkannya, dan --fallback mengulang tugas -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Saat batas penggunaan menghentikan Claude Code, Anda bisa menunggu reset atau langsung lanjut sebagai salah satu akun Anda yang lain. ccam menyediakan empat cara untuk melanjutkan:

- `ccam next --continue` membuka percakapan terakhir di folder ini sebagai akun lain, baik kedua akun berbagi riwayat maupun tidak ([di bawah](#continue)). `ccam next` saja membuka sesi baru sebagai akun berikutnya.
- Di dalam Claude Code, [plugin ccam](#inside-claude-code) memberi tahu Anda saat batas menghentikan sesi, dan `/ccam:switch` menyerahkan percakapan ke akun lain.
- Jika [perpindahan akun otomatis](/features/auto-switch) diaktifkan (Linux dan macOS), ccam sendiri yang memindahkan sesi interaktif yang dihentikan Claude Code karena batas.
- Untuk skrip yang menjalankan `claude -p`, `ccam --fallback` menjalankan perintah itu lagi sebagai akun lain ([di bawah](#run-again-at-the-limit)).

## Penggunaan

### Pindah ke akun berikutnya

```sh
ccam next
```

`ccam next` memulai sesi Claude Code baru sebagai akun berikutnya, yaitu akun berikutnya yang sudah login, menurut urutan nomor atau, jika `use_priority = true`, menurut urutan [prioritas](/docs/account-selection#priority), setelah akun yang terakhir Anda pakai. ccam menampilkan perpindahannya sebagai `→ <from> → <to>` di error standar, lalu menjalankan Claude Code sebagai akun baru dengan cara yang sama seperti `ccam <name>`. `<from>` adalah akun yang terakhir Anda pakai, atau, dengan `--continue`, akun pemilik percakapan.

**Kursi Team dan Enterprise.** Pemilihan akun otomatis (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, tombol `n` di dasbor, dan [`auto_switch`](/features/auto-switch) jika Anda mengaktifkannya) juga berpindah antarkursi dalam organisasi Claude Team atau Enterprise yang sama, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.

### Memilih akun dengan sisa kuota terbanyak

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto` mengecek penggunaan semua akun sekaligus, seperti `ccam usage`, lalu memilih akun dengan sisa kuota terbanyak di antara akun yang sudah login, dan melewati akun yang sudah 100% ([caranya](/docs/account-selection#choosing-by-usage)). Baris `→` lalu menyebutkan alasan pilihan itu. Dua opsi mengubah cara akun diperingkat:

- `--max-usage <1-100>`: akun yang penggunaannya di bawah nilai ini didahulukan, dan akun lain baru dipakai jika tidak ada yang di bawahnya. Tanpa opsi ini, `auto_max_usage` di `config.toml` yang berlaku, atau 100 jika tidak diatur.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` mengambil akun dengan penggunaan mingguan paling sedikit di antara akun yang penggunaan 5 jamnya paling banyak 3 poin di atas yang terendah, `expiring` mengambil akun yang jendela 5 jamnya paling cepat di-reset, `expiring-weekly` mengambil akun yang jendela mingguannya paling cepat di-reset, dan `balance` mengambil akun dengan sisa kuota mingguan terbanyak per hari ([strategi](/docs/account-selection#choosing-by-usage)). Tanpa opsi ini, `auto_strategy` yang berlaku, atau `headroom` jika tidak diatur.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: juga memilih akun dari organisasi lain. Tanpa opsi ini, ccam tetap berada di organisasi akun yang Anda tinggalkan, kecuali `cross_org = true` ([organisasi](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: jika tidak ada akun yang punya sisa kuota, tunggu sampai ada akun yang di-reset alih-alih keluar dengan kode 75. ccam menunggu paling lama 5 jam, atau selama waktu yang Anda tentukan (`--wait=2h`). Nilainya ditulis setelah `=`: `--wait 2h` ditolak dengan petunjuk `--wait takes its value after '=': --wait=2h` ([detail](/docs/account-selection#when-no-account-has-room)).

Keempat opsi ini hanya berlaku bersama `--auto`.

### Melanjutkan percakapan

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`) membuka percakapan terakhir di folder ini di akun baru, bukan sesi baru, baik kedua akun berbagi riwayat maupun tidak. Jika dipakai bersama `--auto`, percakapan dibawa ke akun dengan sisa kuota terbanyak. Bagian [`--continue`](#continue) di bawah menjelaskan cara ccam menemukan percakapan itu dan membawanya.

`--brief` hanya berlaku bersama `--continue`. Alih-alih melanjutkan seluruh percakapan, akun baru memulai percakapan baru dari ringkasan yang ditulis ccam tentang percakapan terakhir, jadi akun itu tidak perlu membaca ulang seluruh percakapan ([`--brief`](#brief)).

### Meneruskan opsi ke Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp` menjalankan Claude Code dengan `--dangerously-skip-permissions`, seolah-olah Anda menulis opsi itu setelah `--`. Tidak seperti `ccam <name>`, yang meneruskan semua yang ada setelah nama, `ccam next` membaca argumennya sendiri. Karena itu, opsi Claude Code lainnya, seperti `--model`, ditulis setelah `--`, dan ccam meneruskannya ke `claude` tanpa diubah; dengan `--continue`, argumen `--resume` ditempatkan sebelum opsi-opsi itu. Tanpa `--`, ccam berhenti dengan `ccam: unknown flag: --model`.

### Melihat pratinjau pilihan

```sh
ccam --dry-run next --auto
```

`--dry-run` mencetak `→ <from> → <to>` dan baris perintah yang akan dijalankan ccam, tanpa menjalankan Claude Code atau mencatat peluncuran, jadi giliran tidak bergeser. Jika `--continue` juga dipakai, ccam ikut menyebutkan percakapan mana yang akan dilanjutkan:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Cara kerjanya

Setiap peluncuran lewat ccam menulis waktunya ke `~/.local/state/ccam/last-used/<name>`, dan `ccam next` membaca file-file ini untuk mengetahui akun mana yang terakhir Anda pakai.

1. ccam mendata akun yang login-nya masih berfungsi: login Claude di `.credentials.json`, atau di macOS di Rantai Kunci (Keychain), yang belum kedaluwarsa sepenuhnya atau dihapus Claude Code. Akun yang memakai kunci API tidak punya batas paket dan tidak pernah dipilih.
2. Tanpa `--auto`, ccam memilih secara bergiliran: mulai dari akun setelah akun yang terakhir Anda pakai, ccam mengambil akun berikutnya yang sudah login menurut urutan nomor; dengan `use_priority = true`, menurut urutan prioritas, lalu menurut nomor. Dengan `--continue`, ccam mulai dari akun pemilik percakapan dan tetap di organisasinya, kecuali `cross_org = true`.
3. Jika `--auto` dipakai, ccam mengecek penggunaan semua akun sekaligus, seperti `ccam usage`, dan mengambil akun dengan sisa kuota terbanyak; dengan `use_priority = true`, hanya akun dengan nomor prioritas terendah yang masih punya sisa kuota yang dipertimbangkan. Akun yang sudah 100%, akun dari organisasi lain (kecuali dengan `--cross-org`), dan folder yang login ke akun Claude yang sama tidak diikutkan.
4. ccam lalu menjalankan akun yang dipilih persis seperti `ccam <name>`: memeriksa tautan akun, menerapkan pembagian MCP, mendaftarkan sesi, dan menggantikan dirinya dengan Claude Code ([Berpindah akun](/features/launch)).

[Cara ccam memilih akun](/docs/account-selection) menjelaskan kedua aturan itu langkah demi langkah, beserta pengaturan yang mengubahnya (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) dan apa yang terjadi jika tidak ada akun yang punya sisa kuota: ccam keluar dengan kode 75, atau, dengan `--wait`, menunggu reset pertama.

### --continue

1. ccam mencari percakapan terakhir di folder ini di setiap akun: di antara file `<session>.jsonl` di `projects/<folder>/` (nama foldernya adalah folder kerja, dengan tautan di-resolve dan setiap karakter selain huruf atau angka diubah menjadi `-`, seperti cara Claude Code menamainya), ccam mengambil yang punya prompt atau balasan terbaru. Sesi tanpa prompt atau balasan, seperti sesi yang hanya menjalankan `/mcp`, `/usage`, atau `/status`, atau file kosong, dilewati. Jika sebuah sesi meninggalkan catatan (karena batas penggunaan atau `/ccam:switch`, lihat di bawah) dan tidak ada percakapan yang punya prompt atau balasan lebih dari 2 menit setelahnya, sesi itulah yang dipakai; baris yang ditulis Claude Code saat `/exit` tidak dihitung.
2. Akun pemilik percakapan itu adalah akun yang Anda tinggalkan, dan akun baru dipilih seperti di atas, di dalam organisasi yang sama kecuali `cross_org = true` (atau `--cross-org` bersama `--auto`). Jika beberapa akun berbagi riwayat itu, pemiliknya adalah akun yang menurut `.claude.json`-nya terakhir menjalankan percakapan itu (`lastSessionId`), atau, jika tidak ada, akun yang terakhir dipakai.
3. Jika akun baru berbagi riwayat itu (folder grup yang sama), ccam menjalankan `claude --resume <session id>`, yaitu tepat percakapan itu (`--continue` akan membuka percakapan mana pun yang paling baru di folder itu).
4. Jika tidak, ccam menjalankan `claude --resume <the conversation's file> --fork-session`: Claude Code menyalin seluruh percakapan, dengan ID sesi baru, ke riwayat akun baru, sedangkan aslinya tetap seperti semula. Sejak itu, `--continue` di akun baru akan menemukannya.
5. Kecuali Anda menambahkan `--agent` setelah `--`, ccam juga meneruskan agen yang dipakai percakapan itu: pengaturan `agent` di `.claude/settings.local.json` atau `.claude/settings.json` folder itu atau di `settings.json` akun, atau, jika tidak ada, agen yang disebutkan baris `agent-setting` terakhir di percakapan. Claude Code tidak memulihkan agen saat menyalin percakapan (langkah 4), sehingga percakapan akan berlanjut sebagai agen default-nya, dengan semua alat. Jika akun baru tidak berbagi agen, plugin, dan pengaturan dengan akun lama (folder `agents` dan `plugins` serta `settings.json` yang sama, lewat grup), ccam menambahkan satu baris setelah baris tentang perpindahan: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

ccam menyebutkan seberapa besar percakapannya, karena akun baru membaca seluruhnya lagi pada balasan pertamanya. Cache prompt tidak pernah dibagikan antarorganisasi, dan setiap paket pribadi adalah organisasi tersendiri, jadi jika kedua akun berasal dari organisasi yang berbeda, ccam menambahkan `prompt caches are not shared between organizations, so the first reply reads it all again`. Jika akun lama sudah login ke server MCP yang belum dimasuki akun baru, ccam menyebutkannya: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Membagikan `history` dalam grup menghindari penyalinan, menjaga satu percakapan saja, dan juga membagikan checkpoint yang dipakai `/rewind` untuk memulihkan kode (`file-history/`).

### --brief

`--continue` melanjutkan seluruh percakapan, dan akun baru membaca semuanya lagi pada balasan pertamanya. `ccam next --continue --brief` justru memulai percakapan baru, dari ringkasan percakapan lama yang ditulis ccam tanpa bertanya ke model:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Ringkasan itu memuat hal-hal berikut, dengan urutan ini dan hanya jika ada isinya:

1. judul percakapan;
2. path transkripnya, agar Claude bisa mencarinya saat butuh detail tertentu;
3. permintaan pertama Anda, jika ada lebih dari empat permintaan;
4. ringkasan yang ditulis Claude Code saat terakhir kali memadatkan (compact) percakapan;
5. empat permintaan terakhir Anda, dengan perintah `!` dan perintah garis miring persis seperti yang Anda ketik;
6. balasan terakhir Claude;
7. daftar tugas (todo);
8. 10 file yang terakhir diubah Claude;
9. `git status --short --branch` folder itu, hingga 800 karakter.

Daftar tugas menyimpan paling banyak 10 item: item yang sudah selesai dibuang lebih dulu, lalu langkah yang paling jauh di depan, sehingga langkah saat ini dan langkah-langkah berikutnya tetap ada. Bagian yang panjang dipotong di tengah, dan seluruh ringkasan dijaga di bawah 16.000 karakter.

ccam menyimpannya sebagai `~/.local/state/ccam/brief/<session>.md`, yang hanya bisa Anda baca, dan `--brief` berikutnya menghapus ringkasan yang lebih lama dari 7 hari. Claude Code dimulai dengan satu prompt, dan melampirkan file yang disebut di dalamnya: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Prompt yang Anda tulis setelah `--` menggantikan kalimat terakhir (`Then: <your prompt>`), dan opsi Anda yang lain setelah `--` menyusul di belakangnya.

Claude Code mengakhiri sebuah mention di `"` dan memotongnya di `#`, jadi jika path ringkasan mengandung salah satunya, ccam menyebut file itu dengan path relatif dari folder kerja. Jika path itu pun mengandung salah satunya, prompt hanya menyebutkan file itu tanpa mention, dan Claude membacanya dengan alat Read-nya, yang meminta izin dulu karena file itu berada di luar folder kerja (dalam proses `-p` dengan mode Manual, Claude Code menolak pembacaan itu dan Claude melanjutkan tanpa ringkasan).

`ccam --dry-run next --continue --brief` mencetak ringkasan dan tidak menyimpan apa pun. Percakapan lama tetap seperti semula, dan percakapan baru hanya tahu apa yang tertulis di ringkasan, jadi pakai `--brief` jika tugasnya lebih penting daripada setiap detail tentang bagaimana Anda sampai di titik itu. Tanpa `--continue`, ccam berhenti dengan `--brief works with --continue`; jika ccam tidak bisa membaca percakapan atau tidak menemukan apa pun untuk diringkas, ccam berhenti dan memberi tahu bahwa `ccam next --continue` tanpa `--brief` akan melanjutkannya secara utuh. [Relay](#relay) dan [`auto_switch`](#auto-switch) selalu melanjutkan seluruh percakapan. Opsi `--brief` milik Claude Code sendiri ditulis setelah `--`, seperti opsinya yang lain.

## Di dalam Claude Code

[Plugin ccam](/docs/install#claude-code-plugin) menambahkan dua hook (Claude Code 2.1.78 atau yang lebih baru):

- Saat sebuah giliran berhenti karena batas penggunaan, hook menandai percakapan itu dan menampilkan notifikasi desktop di terminal yang mendukungnya (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Hook ini mengenali setiap pesan yang dianggap Claude Code sebagai batas penggunaan: batas 5 jam, mingguan, biasa, dan model (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` untuk jatah sebuah model), kredit penggunaan dan batas pengeluaran, serta organisasi yang menghentikan akun.

  Jika Claude Code sudah menulis permintaan yang ditolak ke percakapan, hook juga mencatat jendela itu sebagai penuh sampai waktu reset-nya ([catatan batas](/features/usage#the-limit-record)), kecuali untuk penghentian yang ditetapkan organisasi, yang bisa dicabut adminnya kapan saja. Pembatasan singkat dari server (throttle) atau batas laju (rate limit) kunci API bukanlah batas penggunaan dan dibiarkan saja, begitu pula sesi tanpa pengawasan (proses `-p` dan sesi latar belakang). Subagen atau agen workflow yang berhenti karena batas penggunaan dihitung sebagai berhentinya sesi itu, bahkan saat percakapan utama hanya menunggunya: Claude Code menulis permintaan yang ditolak itu ke file agen itu sendiri di folder `subagents` sesi tersebut, dan hook membacanya di sana. Jika beberapa agen berhenti sekaligus, sesi itu hanya mendapat satu catatan dan satu notifikasi.

  Claude Code 2.1.234 dan yang lebih baru juga menunggu di dalam sesi dan melanjutkan sendiri setelah reset 5 jam; notifikasi itu memberi Anda pilihan untuk berpindah akun alih-alih menunggu, dan jika [`auto_switch`](/features/auto-switch) aktif (Linux dan macOS), ccam berpindah untuk Anda saat ada akun lain yang punya sisa kuota. Jika tidak ada akun lain yang boleh mengambil alih, karena tidak ada akun lain di organisasi Team atau Enterprise yang sama, atau tidak ada paket pribadi lain (dengan `cross_org` aktif, akun Claude lain mana pun boleh), notifikasi itu justru diakhiri dengan `You have no other personal plans, so ccam cannot move this conversation.` atau `You have no other accounts in Acme, so ccam cannot move this conversation.`
- `/ccam:switch [account]` menandai percakapan dan mengakhiri giliran sebelum permintaan apa pun dikirim: ketik `/exit`, lalu jalankan `ccam next --continue` untuk melanjutkannya di akun yang Anda sebutkan (atau di akun berikutnya). Di sesi yang belum punya percakapan, perintah ini memberi tahu bahwa tidak ada yang bisa dilanjutkan. Perintah ini hanya berjalan jika Anda sendiri yang mengetiknya: sejak plugin 0.3.2, Claude tidak bisa menjalankan `/ccam:switch`, dan tugas yang dijadwalkan Claude (CronCreate, ScheduleWakeup, atau `.claude/scheduled_tasks.json`) meneruskannya ke Claude sebagai teks biasa.

  Jika akun yang Anda sebutkan berada di luar organisasi percakapan itu (kursi organisasi Team atau Enterprise lain, paket pribadi untuk percakapan di kursi atau sebaliknya, atau akun kunci API di salah satu sisi), `ccam next --continue` bertanya dulu, apa pun nilai `cross_org`: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. ccam juga bertanya hal yang sama sebelum pindah ke akun yang dipilihnya sendiri saat Anda tidak menyebutkan akun, yang dengan `cross_org = true` boleh berasal dari organisasi lain: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Hanya `y` atau `yes` yang memindahkannya; di Linux dan macOS, tombol yang diketik sebelum pertanyaan muncul dibuang lebih dulu. Jawaban lain, atau tidak adanya terminal untuk bertanya, membiarkan percakapan dan catatannya tetap di tempat: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (setelah ccam memilih sendiri, `ccam next --continue` memilih lagi). Seperti pada pilihan otomatis, akun yang organisasinya tidak bisa dipastikan ccam dianggap cocok dengan akun mana pun.

Catatan itu disimpan di `~/.local/state/ccam/handoff/<account>/<session>.json`, satu file per sesi, sehingga dua sesi dari satu akun tidak pernah saling menimpa catatan. Catatan disimpan selama 12 jam dan dipakai sekali, saat sesi berikutnya akan dimulai; jika peluncuran gagal, catatan itu tetap ada untuk percobaan berikutnya. Catatan itu terikat pada folder tempat sesi dimulai, bahkan setelah `cd` di shell Claude Code. `ccam rename` memperbarui nama akun di dalamnya; jika akun yang disebut di dalamnya sudah dihapus, ccam memberitahukannya dan memilih seperti biasa.

### Relay

Dengan `relay = true` di bagian atas `config.toml`, ccam tetap berjalan di samping sesi interaktif alih-alih menggantikan dirinya dengan Claude Code. Setelah `/ccam:switch`, ccam melanjutkan percakapan sesi itu dengan sendirinya (catatan yang ditinggalkan sesi lain tidak diproses): hook mengakhiri Claude Code, lalu ccam menjalankan `ccam next --continue` dengan catatan sesi itu. Jika tidak ada akun yang disebutkan, ccam mengambil akun dengan sisa kuota terbanyak, dengan memperhitungkan model percakapan itu. Jika akun itu berasal dari organisasi lain (hanya mungkin dengan `cross_org = true`), ccam mengajukan pertanyaan di atas sebelum memindahkan percakapan ke sana. Di Windows, hook tidak bisa mengakhiri Claude Code: ketik `/exit`, dan ccam akan melanjutkannya. Hook juga tidak mengakhiri Claude Code jika akun tujuan berada di luar organisasi percakapan: hook menampilkan `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, dan ccam mengajukan pertanyaan di atas setelah Anda mengetik `/exit`. Semua ini memerlukan satu proses ccam yang menunggu per sesi, itulah sebabnya relay nonaktif secara default.

Sesi yang diteruskan relay mempertahankan apa yang tidak dipulihkan saat melanjutkan percakapan: opsi seperti `--add-dir`, `--mcp-config`, daftar alat, `--settings`, `--plugin-dir`, dan opsi system prompt, mode izin percakapan, tingkat effort sesi, dan agen yang dipakai percakapan itu (lihat [`--continue`](#continue)). Claude Code sendiri memulihkan `--model` dan `--name` dari percakapan. Selebihnya (`--worktree`, `--debug`, `--remote-control`, opsi yang tidak dikenal ccam) disebutkan dalam `ccam: not carried over: …`. Perpindahan ini tidak pernah menanyakan soal riwayat bersama, dan apa yang Anda ketik selama perpindahan berlangsung dibuang; satu-satunya pertanyaannya adalah pertanyaan sebelum pindah ke akun organisasi lain.

Relay hanya melanjutkan percakapan jika Claude Code berakhir dengan cara yang diminta `/ccam:switch`: tidak jika Anda lebih dulu mengetik `/exit`, menekan Ctrl+C saat Claude Code sedang berakhir, atau ccam menerima hangup atau sinyal lain, dan tidak jika terminalnya sudah tertutup. Dalam kasus itu catatannya tetap ada, dan `ccam next --continue` bisa melanjutkannya nanti. Hook tidak mengakhiri sesi yang dimulai di bawah relay ccam versi lama, atau sesi tanpa pengawasan (proses `-p` dan sesi latar belakang); sesi seperti itu mendapat pesan `/exit` sebagai gantinya. `claude remote-control` berjalan tanpa relay.

### `auto_switch`

Dengan `auto_switch = true` di bagian atas `config.toml` (Linux dan macOS), ccam sendiri yang berpindah akun saat Claude Code menghentikan sesi interaktif karena batas penggunaan dan ada akun lain yang sejenis dan masih punya sisa kuota: hook plugin mengakhiri Claude Code, lalu ccam melanjutkan percakapan di akun itu seperti yang dilakukan [relay](#relay) setelah `/ccam:switch`. Fitur ini nonaktif secara default dan masih eksperimental, dan mengaktifkannya bisa melanggar [ketentuan paket Anda](/features/auto-switch#anthropic-s-terms). [Perpindahan akun otomatis](/features/auto-switch) menjelaskan cara mengaktifkannya, kapan sesi dipindahkan, apa biaya sebuah perpindahan, apa yang tidak pernah dilakukannya, dan apa isi ketentuan Anthropic.

## Jalankan ulang saat batas tercapai

`ccam next` ditujukan untuk sesi interaktif yang sudah berhenti. Proses non-interaktif, seperti `claude -p` di skrip atau tugas terjadwal, tidak bisa menunggu Anda, jadi `--fallback` sebelum nama akun membuat ccam berpindah akun untuknya:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Tanpa nama akun, seperti di baris kedua, percobaan pertama berjalan sebagai akun folder atau akun default. `ccam run --fallback work` adalah bentuk panjang `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` hanya berlaku bersama `-p` atau `--print`; jika tidak, ccam berhenti dan mengarahkan ke `ccam next --auto --continue`.
2. Input standar dari pipe dibaca sekali, hingga 10 MiB, dan diteruskan ke setiap percobaan. Seperti Claude Code, ccam menunggu paling lama 3 detik sampai input mulai masuk (kecuali dengan `--input-format stream-json`); jika pipe tetap terbuka tetapi tidak mengirim apa pun, proses berjalan tanpa input dan ccam mencatatnya di error standar.
3. ccam menjalankan `claude` sebagai proses anak alih-alih `exec`, menahan output standarnya, dan meneruskan error standar begitu muncul.
4. Jika `claude` keluar dengan 0, atau gagal karena alasan lain, output yang ditahan dan kode keluarnya diteruskan tanpa diubah. Begitu pula proses yang diakhiri sinyal (kode keluar di atas 128): proses itu memang diminta berhenti, jadi tidak dijalankan lagi.
5. Sebuah kegagalan dianggap batas penggunaan jika pesan Claude Code menyatakannya, yaitu salah satu pesan batas penggunaan yang dikenali [hook](#inside-claude-code), termasuk di dalam output `--output-format json` atau `stream-json`, atau jika penggunaan akun menunjukkan jendela 5 jam, mingguan, atau `--model`-nya di 100% (termasuk catatan batas).
6. Lalu output percobaan itu dibuang, dan perintah yang sama dijalankan sebagai akun lain yang sudah login: akun yang akan dipilih `--auto` ([caranya](/docs/account-selection#choosing-by-usage)), lalu akun yang penggunaannya tidak bisa dicek, menurut urutan nomor (dengan `use_priority = true`, menurut prioritas lebih dulu). Akun yang sudah 100% dilewati, akun dengan login kunci API tidak pernah dicoba, dan setiap akun dicoba paling banyak sekali.
7. Jika ada `-c`, `--continue`, `-r`, atau `--resume` di antara argumen, hanya akun dalam grup riwayat yang sama yang dicoba, agar percakapannya bisa ditemukan.
8. Hanya akun dari organisasi yang sama yang dicoba, seperti pada `--auto` (`cross_org = true` mencabut aturan ini).

Akun berikutnya dipilih dengan aturan yang sama seperti `--auto` (`auto_max_usage`, `auto_strategy`, jendela `--model`). Jika tidak ada akun yang tersisa, ccam mencetak output percobaan terakhir, menyatakan bahwa tidak ada akun yang sudah login dan masih punya sisa kuota, lalu keluar dengan kode 75. Dengan `--wait` sebelum nama akun (`ccam --fallback --wait=2h work -p …`), ccam justru menunggu sampai ada akun yang di-reset, lalu bisa mencoba setiap akun lagi; ccam selalu menunggu setidaknya satu kali dulu, sehingga akun yang baru saja mencapai batasnya tidak langsung dijalankan lagi. Durasinya membatasi total waktu tunggu proses itu, bukan setiap kali menunggu. Jika ditulis dengan spasi (`--wait 30m`), opsi itu ditolak dengan petunjuk yang sama seperti pada `ccam next`. `--` di depan argumen Claude Code berfungsi seperti pada peluncuran lain (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` mencetak perintah percobaan pertama.

Sesi interaktif tidak berpindah akun dengan sendirinya kecuali Anda mengaktifkan [`auto_switch`](/features/auto-switch). Jika Anda sudah menjalankan `ccam statusline install`, status line menambahkan `→ ccam next --auto --continue` begitu penggunaan 5 jam atau mingguan mencapai 90%, kecuali status line itu membungkus perintah status line Anda sendiri ([Penggunaan semua akun](/features/usage)).

## Keamanan dan kasus khusus

- Akun tanpa login tidak pernah dipilih. Jika tidak ada akun lain yang sudah login, `ccam next` biasa berhenti dengan `no logged-in account other than <name>`.
- Dengan `--continue` dan tidak ada percakapan di folder itu: `no account has a conversation in <folder> to continue`.
- Dengan `--auto`, jika aturan organisasi tidak menyisakan akun apa pun: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Dengan `--auto` dan tidak ada akun yang sudah login: `no logged-in account to pick`. Jika setiap akun penuh atau penggunaannya tidak diketahui: `` no account with known usage and headroom (see `ccam usage`) ``. Keduanya berakhir dengan kode keluar 75.
- `--max-usage`, `--strategy`, `--wait`, dan `--cross-org` hanya berlaku bersama `--auto`, dan nilai di luar 1-100 atau strategi yang tidak dikenal ditolak.
- Fork hanya menyalin percakapan, bukan data lain akun itu: checkpoint di `file-history/` akun asal tidak ikut terbawa kecuali riwayat dibagikan.
- `--auto` membuat permintaan jaringan bahkan dengan `--dry-run`. Opsi ini hanya membaca, dan tidak pernah menulis file token.
- Akun yang dipilih dijalankan lewat jalur yang sama dengan `ccam <name>`, jadi pemeriksaan yang sama berlaku, termasuk peringatan jika sesi Claude Code lain yang berbagi riwayat yang sama sudah berjalan di folder ini.
- `last-used` hanya ditulis saat Claude Code benar-benar dimulai. `--dry-run` tidak menyentuhnya, jadi dry run tidak menggeser giliran.
- `--fallback` menahan output standar sampai sebuah percobaan selesai, jadi output streaming seperti `--output-format stream-json` baru tiba sekaligus di akhir. Klien yang mengalirkan input `stream-json` dan menunggu balasan sebelum mengirim lebih banyak tidak bisa memakai `--fallback`. File yang sudah diubah percobaan pertama sebelum mencapai batas tetap berubah; percobaan berikutnya memulai prompt dari awal.

## Terkait

- [Cara ccam memilih akun](/docs/account-selection)
- [Perpindahan akun otomatis](/features/auto-switch)
- [Penggunaan semua akun](/features/usage)
- [Berbagi antarakun](/features/share)
- [Saat Claude Code mencapai batas penggunaan](/guides/usage-limit-workflow)
