---
title: "Subagen di akun lain"
description: "ccam agent menjalankan sebagian tugas Claude Code sebagai akun lain Anda dan mengembalikan balasan Claude, jadi satu tugas panjang memakai kuota beberapa akun."
updated: 2026-11-30
order: 6
translation: machine
sourceHash: "889c7793c9ba"
---

Subagen bawaan Claude Code berjalan sebagai akun sesi yang memulainya, jadi subagen itu memakai kuota akun tersebut. `ccam agent "<task>"` menjalankan sebuah tugas dengan `claude -p` di folder yang sama sebagai salah satu akun Anda yang lain, lalu mencetak balasan terakhir Claude. Jika dipanggil dari sesi Claude Code, perintah ini bekerja seperti subagen yang memakai kuota akun lain, sehingga satu tugas panjang tetap bisa berlanjut setelah akun sesi itu sendiri seharusnya sudah kehabisan kuota.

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

Kode keluar: kode keluar claude sendiri (`0` jika agen selesai), `75` (`EX_TEMPFAIL`) jika tidak ada akun selain akun pemanggil yang punya sisa kuota, dan `1` untuk galat lain, seperti agen yang mencoba memulai agen lain.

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
- `--strategy headroom|expiring|balance`: [aturan pemilihan](/docs/account-selection#choosing-by-usage). Tanpa opsi ini, `auto_strategy` yang berlaku, atau `headroom` jika tidak diatur.
- `--cross-org`: juga menjalankan agen sebagai akun dari organisasi lain. Tanpa opsi ini, `cross_org` yang menentukan, dan pengaturan itu nonaktif kecuali Anda mengaturnya.
- `--wait[=<duration>]`: jika tidak ada akun yang punya sisa kuota, tunggu sampai ada akun yang di-reset alih-alih keluar dengan kode 75, paling lama 5 jam atau selama waktu yang Anda tulis setelah `=`, seperti di baris kedua.

### Melihat pratinjau pilihan

```sh
ccam --dry-run agent "…"
```

`--dry-run` mencetak akun yang akan dipilih ccam dan perintah yang akan dijalankannya, tanpa menjalankannya.

## Cara kerjanya

1. **Pemanggil tidak diikutkan.** Akun yang memanggil `ccam agent` (akun sesi yang dimulai ccam, atau jika tidak ada, akun yang foldernya disebutkan oleh `CLAUDE_CONFIG_DIR`, atau jika itu pun tidak ada, akun yang akan dijalankan di folder ini) tidak pernah menjalankan agen, begitu pula folder lain yang login ke akun Claude yang sama, karena folder itu berbagi batas dengannya. Agen tetap berada di [organisasi](/docs/account-selection#staying-in-one-organization) pemanggil, kecuali `--cross-org` menentukan lain.
2. **Pemilihannya seperti `ccam pick`.** Penggunaan dicek dengan cara yang sama seperti [`ccam pick`](/features/pick), dan agen yang dimulai dalam selang 2 menit satu sama lain mendapat akun yang berbeda selama masih cukup akun yang punya sisa kuota.
3. **Agen berjalan dengan izin sesi itu, tidak pernah lebih.** Di `claude -p` tidak ada orang yang bisa menyetujui pemakaian alat, jadi agen mendapat mode izin dan tingkat effort dari sesi yang memanggilnya. Jika dijalankan dari terminal, yang berlaku adalah mode default Claude Code dan aturan izin di pengaturan Anda. `ccam agent` tidak punya opsi yang memberi izin lebih.
4. **Saat batas penggunaan tercapai, percakapan berlanjut.** Saat akun agen mencapai batasnya, ccam mencatat batas itu seperti yang dilakukan [hook plugin](/features/usage#the-limit-record) dan melanjutkan percakapan yang sama sebagai akun dengan sisa kuota terbanyak: Claude Code menyalinnya ke sana (`--resume <file> --fork-session`), dengan pesan pertama "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Setiap akun dicoba sekali.
5. **Setiap percakapan agen dicatat** di `~/.local/state/ccam/agent/<session id>.json` (30 hari). `--resume <id>` melanjutkannya di foldernya, sebagai akun yang menjalankannya jika akun itu masih punya sisa kuota, atau sebagai akun lain jika tidak. [`ccam next --continue`](/features/next) tidak mengikutkan percakapan agen, sehingga perintah itu tetap melanjutkan percakapan Anda sendiri.

## Keamanan dan kasus khusus

- Agen tidak bisa memulai agennya sendiri: ccam menandainya dengan `CCAM_AGENT=1`, dan `ccam agent` menolak berjalan di sana.
- Menghentikan `ccam agent` (dengan Ctrl+C, sinyal, atau saat Claude Code menyela perintah itu) juga menghentikan agennya.
- Agen tidak melihat percakapan yang memanggilnya, hanya tugasnya.
- Agen yang mengedit file yang sama pada saat bersamaan akan saling menimpa hasil kerjanya. Beri setiap agen bagian tugasnya sendiri, atau git worktree sendiri.
- Saat sesi pemanggil pindah ke akun lain ([`auto_switch`](/features/auto-switch)), agen yang dimulainya ikut berhenti. Percakapan agen itu tetap ada: `--resume <id>` melanjutkannya.
- `agent` adalah nama perintah, jadi tidak ada akun baru yang boleh dinamai `agent`; akun lama dengan nama itu tetap bisa dijalankan dengan `ccam run agent`.

## Terkait

- [Cara ccam memilih akun](/docs/account-selection)
- [Memilih akun untuk skrip](/features/pick)
- [Melanjutkan saat batas tercapai](/features/next)
- [Sesi latar belakang semua akun](/features/agents)
