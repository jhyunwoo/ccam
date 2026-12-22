---
title: "Subagen di akun lain"
description: "ccam agent menjalankan sebagian tugas Claude Code sebagai akun lain Anda dan mengembalikan balasan Claude, jadi satu tugas panjang memakai kuota beberapa akun."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Subagen bawaan Claude Code berjalan sebagai akun sesi yang memulainya, jadi subagen itu memakai kuota akun tersebut. `ccam agent "<task>"` menjalankan sebuah tugas dengan `claude -p` di folder yang sama sebagai salah satu akun Anda yang lain, lalu mencetak balasan terakhir Claude. Jika dipanggil dari sesi Claude Code, perintah ini bekerja seperti subagen yang memakai kuota akun lain, sehingga satu tugas panjang tetap bisa berlanjut setelah akun sesi itu sendiri seharusnya sudah kehabisan kuota. Di dalam [herdr atau aplikasi Herdr](/guides/herdr), agen bisa berjalan di panel atau terminal tersendiri, sehingga Anda bisa memantaunya dan menjawab prompt izinnya ([Di herdr](#in-herdr)).

## Penggunaan

Claude Code menjalankannya lewat alat Bash-nya. Jika [plugin ccam](/docs/install#claude-code-plugin) terpasang, minta saja dengan kata-kata biasa, misalnya "pakai akun saya yang lain untuk bagian-bagian tugas ini", atau tulis permintaan itu di CLAUDE.md Anda. Skill plugin itu meminta Claude Code memulai setiap agen di latar belakang, menulis tugas yang lengkap dan berdiri sendiri, dan memberi agen yang mengedit file bagiannya sendiri atau git worktree sendiri.

### Memberi tugas kepada agen

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` menjalankan tugas itu dengan `claude -p` di folder ini sebagai akun lain dan menunggu sampai selesai. Kata-kata setelah opsi digabung menjadi satu tugas; jika tidak ada, ccam membaca tugas dari input standar, seperti di baris kedua. Balasan terakhir Claude dikirim ke output standar, sedangkan baris yang diawali `ccam:` dikirim ke error standar dan menyebutkan akun serta sesinya:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Sebagai gantinya, `--json` mencetak `{account, session_id, result, is_error, accounts}`, dengan `accounts` berisi setiap akun yang menjalankan tugas itu.

Kode keluar: kode keluar claude sendiri (`0` jika agen selesai), `75` (`EX_TEMPFAIL`) jika tidak ada akun selain akun pemanggil yang punya sisa kuota (dengan `--pane`, jika tidak ada satu akun pun yang punya), dan `1` untuk galat lain, seperti agen yang mencoba memulai agen lain.

**Kursi Team dan Enterprise.** `ccam agent` memilih akun dengan sendirinya. Di dalam satu organisasi Claude Team atau Enterprise, perintah ini menjalankan tugas di kursi lain, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.

### Memilih model

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` menentukan model yang dipakai agen, dan jendela mingguan model itu lalu ikut dihitung dalam pemilihan akun. Tanpa opsi ini, agen memakai model default akun. Tulis tugas setelah `--` jika tugasnya diawali `-`, agar ccam tidak membacanya sebagai opsi.

### Menindaklanjuti

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` melanjutkan percakapan agen sebelumnya dengan tugas lanjutan. ID-nya adalah sesi yang disebutkan di baris `ccam:` pertama dan terakhir agen itu. ccam menjalankan tugas lanjutan di folder tempat agen itu berjalan, sebagai akun yang menjalankannya jika akun itu masih punya sisa kuota, atau sebagai akun lain jika tidak ([Cara kerjanya](#how-it-works), langkah 5).

### Mengubah akun yang menjalankan agen

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` memilih akun dengan cara yang sama seperti [`ccam pick`](/features/pick) dan menerima opsi yang sama:

- `--max-usage <1-100>`: akun yang penggunaannya di bawah nilai ini didahulukan. Tanpa opsi ini, `auto_max_usage` yang berlaku, atau 100 jika tidak diatur.
- `--strategy headroom|expiring|expiring-weekly|balance`: [aturan pemilihan](/docs/account-selection#choosing-by-usage). Tanpa opsi ini, `auto_strategy` yang berlaku, atau `headroom` jika tidak diatur.
- `--cross-org`: juga menjalankan agen sebagai akun dari organisasi lain. Tanpa opsi ini, `cross_org` yang menentukan, dan pengaturan itu nonaktif kecuali Anda mengaturnya.
- `--wait[=<duration>]`: jika tidak ada akun yang punya sisa kuota, tunggu sampai ada akun yang di-reset alih-alih keluar dengan kode 75, paling lama 5 jam atau selama waktu yang Anda tulis setelah `=`, seperti di baris kedua.

### Melihat pratinjau pilihan

```sh
ccam --dry-run agent "…"
```

`--dry-run` mencetak akun yang akan dipilih ccam dan perintah yang akan dijalankannya, tanpa menjalankannya.

### Menjalankan seluruh rencana di akun lain

Skill plugin ccam, `/ccam:agent-driven-development`, menjalankan rencana implementasi seperti subagent-driven development di superpowers: ada implementer untuk setiap tugas, review setelah setiap tugas, dan review menyeluruh di akhir. Bedanya, setiap langkah dimulai dengan `ccam agent`, sehingga penggunaan rencana itu tersebar ke akun Anda yang lain, bukan ke akun sesi itu sendiri. Untuk memperbaiki temuan review, skill ini menindaklanjuti agen yang sama dengan `--resume`, sehingga agen tetap memegang percakapannya. Jika tidak ada akun yang punya sisa kuota (kode keluar 75), pekerjaan itu dikerjakan oleh subagen sesi itu sendiri. Pasang plugin seperti yang dijelaskan di [Plugin Claude Code](/docs/install#claude-code-plugin), atau [perbarui plugin itu](/docs/skills#3-update-or-remove) jika Anda sudah memasangnya.

### Memantau agen

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` menampilkan agen dalam 24 jam terakhir, ditambah agen yang masih berjalan sekalipun dimulai lebih lama dari itu, dengan yang terbaru di atas: akun, status, kapan dimulai, dan tugasnya, yaitu baris pertama dari tugas yang Anda berikan, dipotong sampai 80 karakter.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Status yang ada:

- `starting`: agen yang dimulai dengan `--pane` sedang membuka Claude Code-nya di panel dan belum mulai mengerjakan tugas.
- `running`: agen sedang bekerja. Agen di panel herdr atau terminal aplikasi Herdr menampilkan `pane <id>` setelah statusnya, seperti baris pertama di atas.
- `waiting`: akunnya mencapai batas penggunaan dan tidak ada akun lain yang punya sisa kuota, jadi agen menunggu salah satunya di-reset (`--wait`).
- `done`: agen selesai.
- `failed`: agen berakhir dengan galat, atau tidak ada lagi akun yang tersisa untuk melanjutkannya.
- `moved`: akunnya mencapai batas penggunaan dan percakapan dilanjutkan sebagai akun lain. Kolom tugas diakhiri `→ <account>`, dan proses yang melanjutkan menjadi baris tersendiri, seperti baris `work` kedua di atas.
- `stopped`: proses dihentikan di tengah jalan, atau `ccam agent` yang menjalankannya dimatikan.

`--session <id>` membatasi daftar pada agen yang dimulai oleh sesi Claude Code itu, sekalipun sudah lama, dan bisa diberikan lebih dari sekali; `$CLAUDE_CODE_SESSION_ID` adalah ID sesi yang menjalankan perintah ini. Jika tidak ada agen, perintah ini mencetak `No agents for this session.`, dan tanpa `--session`, `No agents in the last 24 hours.` `--json` mencetak daftar objek (`[]` jika kosong) dengan kunci `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at`, dan `ended_at` (kosong selama agen berjalan atau menunggu, atau jika agen dimatikan). `follows` adalah ID sesi proses yang dilanjutkan oleh proses ini: proses asal sebelum pindah saat batas penggunaan tercapai, atau proses yang disebut `--resume`; nilainya kosong untuk proses pertama. `pane` adalah panel herdr, atau terminal aplikasi Herdr, milik agen yang dimulai dengan `--pane`, dan kosong untuk agen lain:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Di dalam Claude Code, plugin `ccam-agents` menampilkan daftar ini untuk sesi ini di panel di samping percakapan, sebagai pohon bersama subagen bawaan Claude Code dan dengan setiap proses yang melanjutkan proses lain di bawahnya, serta jumlah agen yang berjalan di status line; lihat [Panel agen](/docs/install#agents-pane).

## Di herdr

[herdr](https://github.com/ogulcancelik/herdr) adalah multiplexer terminal untuk agen coding, dan aplikasi Herdr adalah aplikasi desktop untuk menjalankannya ([Memakai herdr dan aplikasi Herdr dengan ccam](/guides/herdr)). Dari sesi Claude Code di panel herdr atau terminal aplikasi Herdr, `--pane` menjalankan agen sebagai Claude Code interaktif di panel baru di samping panel Anda (di aplikasi Herdr, di terminal pembantu di bawah sesi Anda), sehingga Anda bisa melihatnya bekerja dan menjawab prompt izinnya:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Panel terbuka tanpa merebut fokus, dan sidebar herdr menamainya `claude · <account> · agent`; Anda tidak perlu [plugin ccam-herdr](/guides/herdr) untuk itu. Agen lain dari sesi yang sama ditumpuk di bawah panel agen terbaru yang masih terbuka, jadi panel Anda sendiri hanya menyempit satu kali. Di aplikasi Herdr, sidebar menampilkan agen sebagai baris pembantu yang dinamai sesuai akunnya, dan Anda mengeklik baris itu untuk memantaunya. Baris di error standar menyebutkan panelnya:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Baris kedua muncul saat agen berhenti untuk prompt izin, dan baris ketiga adalah jawaban terakhir agen. Di aplikasi Herdr, dua baris pertama menyebut terminal, bukan panel.

- **Akun.** ccam memilihnya seperti [`ccam pick`](/features/pick), dengan opsi yang sama seperti di atas, dan akun sesi yang memanggilnya juga menjadi kandidat. Jika akun itu yang terpilih, error standar menulis `(this session's account)`. Folder lain yang login ke akun Claude yang sama tetap tidak diikutkan, begitu pula organisasi lain kecuali Anda memberi `--cross-org`. Tanpa `--pane`, `ccam agent` tetap tidak pernah berjalan sebagai akun yang memanggilnya. Agen hanya mendapat mode izin dan tingkat effort sesi pemanggil, tidak lebih, seperti [di bawah](#how-it-works).
- **Prompt izin.** Anda menjawabnya di panel. Saat agen berhenti untuk salah satunya, herdr menampilkan notifikasi `ccam: agent on <account> needs you`, dan ccam mencetak `ccam: the agent in pane <pane> is waiting for you`. Aplikasi Herdr menandai tab terminal itu sebagai butuh perhatian Anda, bukan menampilkan notifikasi. Sesi Claude Code yang memanggil agen tidak menjawab untuk Anda.
- **Pertanyaan tentang tugas.** Agen berjalan tanpa alat AskUserQuestion, jadi pertanyaan semacam itu ditulis agen di jawabannya, yang kembali ke sesi pemanggil sebagai hasil. Sesi itu menjawab dengan `--resume`.
- **Saat selesai.** ccam menunggu giliran agen selesai, lalu mengakhiri Claude Code milik agen; menekan Esc di panel untuk menyela agen bukan akhir, jadi ccam terus menunggu jawaban berikutnya. Panel tetap terbuka dan menampilkan satu baris dari ccam tentang cara agen berakhir, lalu jawaban terakhir agen. Output-nya sama seperti tanpa `--pane`, dan `--json` menambahkan panel: `{account, session_id, result, is_error, accounts, pane}`. Di aplikasi Herdr, ccam menghapus terminal setelah agen menjawab, atau setelah agen berlanjut sebagai akun lain karena batas penggunaan, dan membiarkannya setelah proses yang gagal atau dihentikan, sehingga Anda bisa membaca penyebabnya di terminal.
- **Menindaklanjuti.** `ccam agent --pane --resume <id> "<follow-up>"` membuka kembali percakapan di panel yang sama selama panel itu masih terbuka dan shell-nya berada di prompt. Jika Anda sudah menutup panel itu, atau menjalankan program lain di dalamnya, ccam membuka panel baru sebagai gantinya. ccam tidak menutup panel herdr saat agen berakhir. Tutup dengan `herdr pane close <pane>` jika Anda sudah selesai dengannya; ccam hanya menangani panel yang dibukanya sendiri. Aplikasi Herdr selalu membuka terminal baru untuk tindak lanjut.
- **Saat batas penggunaan tercapai,** percakapan berlanjut sebagai akun lain, seperti tanpa `--pane`: di panel yang sama setelah shell-nya kembali ke prompt, jika tidak, di panel baru (di aplikasi Herdr selalu di terminal baru). Setelah `--wait` menunggu sebuah akun di-reset, percakapan selalu berlanjut di panel baru, karena Anda mungkin sudah memakai panel lama di sela waktu itu.
- **Saat panel tidak bisa menjalankan ccam (herdr).** ccam memulai agen dengan mengetik perintah `ccam` yang pendek di shell panel, jadi `ccam` harus ada di `PATH` shell itu. Jika panel tidak menjalankannya, ccam menutup panel yang dibukanya untuk proses ini (panel yang dipakai ulang oleh `--resume` tetap terbuka), menyebutkan alasannya di error standar, dan menjalankan tugas di latar belakang sebagai gantinya. Jika ccam sudah berjalan di panel tetapi herdr tidak mengenali Claude Code milik agen, ccam menghentikannya, menutup panel, lalu keluar dengan kode `1`. Jika ccam di panel gagal sebelum Claude Code berjalan, misalnya karena `claude` tidak ditemukan, panel tetap terbuka dengan error itu, dan ccam keluar dengan kode `1`. Aplikasi Herdr memulai ccam lewat path lengkapnya, tanpa shell, jadi ccam tidak perlu ada di PATH mana pun di sana. Kegagalannya berakhir dengan cara yang sama: terminal yang tidak menjalankan ccam dihapus dan tugas berjalan di latar belakang, sedangkan terminal tempat ccam atau Claude Code gagal tetap ada agar Anda bisa membacanya.
- **Di luar herdr dan di Windows.** `--pane` di luar panel herdr dan terminal aplikasi Herdr keluar dengan kode `2`. Di Windows, agen dijalankan di latar belakang dan hal itu disebutkan di error standar, karena Claude Code di sana hanya bisa diakhiri dengan mematikannya.

Jika [plugin ccam](/docs/install#claude-code-plugin) terpasang, skill-nya dan `/ccam:agent-driven-development` menambahkan `--pane` ke agen yang mereka mulai setiap kali Claude Code berjalan di dalam herdr atau aplikasi Herdr, dan menutup panel herdr yang mereka buka setelah selesai (ccam sendiri yang menghapus terminal aplikasi Herdr). Jika Anda sudah memasang plugin itu, [perbarui](/docs/skills#3-update-or-remove).

## Cara kerjanya

1. **Pemanggil tidak diikutkan.** Akun yang memanggil `ccam agent` (akun sesi yang dimulai ccam, atau jika tidak ada, akun yang foldernya disebutkan oleh `CLAUDE_CONFIG_DIR`, atau jika itu pun tidak ada, akun yang akan dijalankan di folder ini) tidak pernah menjalankan agen (kecuali dengan [`--pane`](#in-herdr)), begitu pula folder lain yang login ke akun Claude yang sama, karena folder itu berbagi batas dengannya. Agen tetap berada di [organisasi](/docs/account-selection#staying-in-one-organization) pemanggil, kecuali `--cross-org` menentukan lain.
2. **Pemilihannya seperti `ccam pick`.** Penggunaan dicek dengan cara yang sama seperti [`ccam pick`](/features/pick), dan agen yang dimulai dalam selang 2 menit satu sama lain mendapat akun yang berbeda selama masih cukup akun yang punya sisa kuota.
3. **Agen berjalan dengan izin sesi itu, tidak pernah lebih.** Di `claude -p` tidak ada orang yang bisa menyetujui pemakaian alat, jadi agen mendapat mode izin dan tingkat effort dari sesi yang memanggilnya. Jika dijalankan dari terminal, yang berlaku adalah mode default Claude Code dan aturan izin di pengaturan Anda. `ccam agent` tidak punya opsi yang memberi izin lebih.
4. **Saat batas penggunaan tercapai, percakapan berlanjut.** Saat akun agen mencapai batasnya, ccam mencatat batas itu seperti yang dilakukan [hook plugin](/features/usage#the-limit-record) dan melanjutkan percakapan yang sama sebagai akun dengan sisa kuota terbanyak: Claude Code menyalinnya ke sana (`--resume <file> --fork-session`), dengan pesan pertama "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Setiap akun dicoba sekali.
5. **Setiap percakapan agen dicatat** di `~/.local/state/ccam/agent/<session id>.json` (30 hari): akun, folder, judul tugas, akun dan sesi Claude Code yang memanggilnya, statusnya, sesi yang dilanjutkannya (`follows`, jika berlanjut dari proses lain), panel herdr atau terminal aplikasi Herdr tempat agen berjalan (`--pane`), serta kapan dimulai dan berakhir. Selama agen berjalan, `ccam agent` miliknya memegang file lock, `<session id>.lock`, di samping catatan itu; dengan itulah `--list` membedakan agen yang masih berjalan dari agen yang dimatikan, dan tidak membaca output agen. `--resume <id>` melanjutkan percakapan di foldernya, sebagai akun yang menjalankannya jika akun itu masih punya sisa kuota, atau sebagai akun lain jika tidak. [`ccam next --continue`](/features/next) tidak mengikutkan percakapan agen, sehingga perintah itu tetap melanjutkan percakapan Anda sendiri.

## Keamanan dan kasus khusus

- Agen tidak bisa memulai agennya sendiri: ccam menandainya dengan `CCAM_AGENT=1`, dan `ccam agent` menolak berjalan di sana.
- Menghentikan `ccam agent` (dengan Ctrl+C, sinyal, atau saat Claude Code menyela perintah itu) juga menghentikan agennya. Dengan `--pane`, hal itu mengakhiri Claude Code milik agen dan membiarkan panel atau terminalnya tetap terbuka.
- Agen tidak melihat percakapan yang memanggilnya, hanya tugasnya.
- Agen yang mengedit file yang sama pada saat bersamaan akan saling menimpa hasil kerjanya. Beri setiap agen bagian tugasnya sendiri, atau git worktree sendiri.
- Saat sesi pemanggil pindah ke akun lain ([`auto_switch`](/features/auto-switch)), agen yang dimulainya ikut berhenti. Percakapan agen itu tetap ada: `--resume <id>` melanjutkannya.
- `agent` adalah nama perintah, jadi tidak ada akun baru yang boleh dinamai `agent`; akun lama dengan nama itu tetap bisa dijalankan dengan `ccam run agent`.

## Terkait

- [Cara ccam memilih akun](/docs/account-selection)
- [Memilih akun untuk skrip](/features/pick)
- [Melanjutkan saat batas tercapai](/features/next)
- [Sesi latar belakang semua akun](/features/agents)
