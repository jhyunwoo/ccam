---
title: "Instal ccam"
metaTitle: "Instal ccam di Linux, macOS, dan Windows"
description: "Instal ccam di Linux, macOS, atau Windows dengan satu perintah, Homebrew, .deb, atau go install, lalu perbarui dengan ccam update. Pasang Claude Code dulu."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam menjalankan Claude Code untuk Anda, jadi instal [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) lebih dulu dan pastikan `claude --version` bisa dijalankan.

Di Linux atau macOS, jalankan perintah ini di terminal:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Skrip ini mengunduh rilis yang sesuai dengan sistem Anda, memeriksa checksum SHA-256-nya, lalu menaruh `ccam` di `~/.local/bin`. Di folder itu pula ccam nanti membuat perintah pintasan yang Anda pilih, seperti `ccwork`. Kalau folder itu belum ada di `PATH`, skrip menampilkan baris yang perlu ditambahkan ke `~/.bashrc` atau `~/.zshrc`.

Di Windows, jalankan perintah ini di PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Skrip ini mengunduh `ccam_windows_<arch>.zip`, memeriksa checksum SHA-256-nya, lalu menaruh `ccam.exe` di `%USERPROFILE%\.local\bin`, folder yang juga dipakai installer Claude Code untuk `claude.exe`. Jika folder itu belum ada di `PATH` pengguna Anda, skrip menambahkannya tanpa mengubah entri lain seperti `%USERPROFILE%\bin`. Setelah itu, buka terminal baru.

## Sistem yang didukung

- Linux di x86-64 dan ARM64: Ubuntu, Debian, Fedora, Arch, Alpine, dan distribusi lain. Binernya statis, tanpa dependensi apa pun.
- macOS di Apple silicon dan Intel.
- Windows 10 dan 11 di x86-64 dan ARM64, lewat PowerShell, Windows Terminal, atau Git Bash:
  - Folder bersama bisa dipakai tanpa Mode Pengembang (Developer Mode).
  - File bersama (`settings.json`, `CLAUDE.md`, `history.jsonl`) memerlukan Mode Pengembang (Pengaturan > Sistem > Untuk pengembang), karena di Windows hanya mode itu, atau administrator, yang boleh membuat tautan ke file; lihat [berbagi di Windows](/features/share#on-windows).
  - Tanpa Mode Pengembang, `ccam add` yang pertama membuat grup `default` khusus untuk server MCP dan ekstensi, lalu menjelaskan cara menambahkan sisanya setelah Mode Pengembang aktif.
- Di dalam WSL, ccam bekerja seperti di sistem Linux lainnya.

## Cara instal lainnya

**Homebrew.** Di macOS dan Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Pintasan seperti `ccwork` tetap dibuat di `~/.local/bin`, jadi folder itu harus ada di `PATH` Anda. Pintasan itu tetap berfungsi setelah `brew upgrade`.

**Paket Debian dan Ubuntu.** Unduh `ccam_<version>_linux_amd64.deb` dari [halaman rilis](https://github.com/jhyunwoo/ccam/releases), lalu instal:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Paket ini memasang `/usr/bin/ccam`.

**Dari kode sumber.** Dengan Go 1.26 atau yang lebih baru:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Jika Anda menginstal tag rilis (`@latest` atau `@vX.Y.Z`), ccam melaporkan versi itu, sehingga `ccam update` dan tawaran pembaruan di dasbor bisa dipakai. Build dari `@main`, atau dari checkout lokal yang punya commit setelah sebuah tag, melaporkan `dev`, dan `ccam update` menolak build seperti itu kecuali Anda menambahkan `--version`.

**Versi tertentu.** Atur `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Pelengkapan otomatis shell

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Pelengkapan otomatis mencakup semua perintah dan opsi `ccam`, termasuk nama akun.

## Plugin Claude Code

Pasang plugin ccam agar ccam bisa dimanfaatkan sepenuhnya. Notifikasi dan catatan batas saat batas penggunaan tercapai, `/ccam:switch`, [perpindahan akun otomatis](/features/auto-switch), serta pemakaian [`ccam agent`](/features/agent) oleh Claude semuanya bergantung pada plugin ini. Plugin ini juga mengajari Claude Code cara memakai ccam: mengecek akun mana yang masih punya sisa kuota, menjalankan worker `claude -p` paralel di akun yang berbeda dengan `ccam pick`, dan menjelaskan skill atau server MCP yang hilang dengan `ccam ext`. Pasang dari dalam Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Plugin ini menambahkan:

- skill yang menyarankan perintah untuk login atau memindahkan file, tetapi tidak pernah menjalankannya sendiri;
- perintah `/ccam:usage`, `/ccam:ext`, dan `/ccam:switch`;
- skill `/ccam:agent-driven-development`, yang menjalankan tugas-tugas dalam sebuah rencana beserta review-nya lewat [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), sehingga penggunaan rencana itu jatuh ke akun Anda yang lain (jika plugin sudah terpasang, [perbarui plugin itu](/docs/skills#3-update-or-remove));
- dua hook ([detail](/features/next#inside-claude-code)). Hook pertama menampilkan notifikasi di terminal saat sesi berhenti karena batas penggunaan; di Linux dan macOS, jika [`auto_switch`](/features/auto-switch) aktif, ccam lalu memindahkan sesi itu ke akun lain yang masih punya sisa kuota. Hook kedua memungkinkan `/ccam:switch [account]` menyerahkan percakapan ke akun lain.

Kedua hook menjalankan `ccam`, jadi perintah itu harus ada di `PATH` yang dilihat Claude Code. Plugin cukup dipasang sekali: semua akun yang berbagi ekstensi dan `settings.json` lewat grup, seperti grup `default`, ikut memuatnya. `ccam ext` menunjukkan akun mana saja yang memuatnya.

[Skill dan plugin](/docs/skills) menjelaskan setiap skill dan perintah: fungsinya, kapan dipakai, dan apa yang perlu Anda katakan ke Claude.

## Panel agen

Plugin `ccam-agents` menambahkan panel di samping percakapan yang menampilkan siapa saja yang bekerja untuk sesi ini, sebagai satu pohon menurut urutan proses dimulai. Baris pertama adalah sesi utama, dengan akunnya setelah proses [`ccam agent`](/features/agent#watching-agents) menyebutkannya, `working` atau `idle`, dan jumlah proses menurut statusnya. Di bawahnya ada proses `ccam agent` yang dimulai sesi ini dan subagen bawaan Claude Code (alat Agent), masing-masing dengan statusnya (spinner selama berjalan, lalu `✓` selesai, `✗` gagal, `■` dihentikan), akun untuk agen ccam, sudah berapa lama berjalan, dan tugasnya. Proses yang berlanjut setelah proses lain, sebagai akun lain saat batas penggunaan tercapai atau lewat `--resume`, digantung di bawah proses yang dilanjutkannya. Proses yang dilanjutkan karena batas ditandai `↪`, dan lanjutannya berjudul `after limit` dengan akun yang baru; resume ditandai `↻`. Di panel yang lebar, setiap baris juga punya bar waktu pada sumbu yang sama. Jika proses yang sudah selesai lebih banyak daripada baris yang tersedia, yang paling lama diringkas menjadi `… <n> earlier finished`. Status line menampilkan `ccam: <n> agent(s) running` selama ada proses dari kedua jenis itu yang berjalan. Pasang dari dalam Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Plugin ini butuh Claude Code versi yang menjalankan mod (diuji dengan 2.1.336) dan `ccam` di `PATH`; dengan ccam yang lebih lama, panel menampilkan `This needs a newer ccam: run ccam update.`, dan tanpa `ccam` di `PATH`, panel menampilkan `ccam was not found on the PATH.` Panel terbuka sendiri satu kali, saat proses pertama sesi ini dari jenis mana pun dimulai, dan hanya jika lebar terminal minimal 144 kolom. `/ccam-agents` membukanya di lebar berapa pun. Panel hanya menampilkan proses sesi ini: agen dari sesi yang pindah ke proses lain, seperti pada [`auto_switch`](/features/auto-switch) dan relay, tidak muncul, begitu pula teammate dan agen workflow. Baris subagen Claude Code bertahan selama proses Claude Code berjalan, jadi `/clear` tidak menghapusnya, dan baris itu hilang saat Claude Code dimulai ulang.

## Periksa instalasi

```sh
ccam version
ccam doctor
```

`ccam doctor` memastikan Claude Code ditemukan dan semua folder akun, tautan, serta login dalam kondisi baik. Lanjutkan ke [penyiapan pertama](/docs/quick-start).

## Perbarui ccam

```sh
ccam update --check
ccam update
```

`ccam update --check` hanya memberi tahu apakah ada rilis yang lebih baru. `ccam update` mengunduh rilis untuk sistem Anda, mencocokkan checksum SHA-256-nya dengan `checksums.txt` dari rilis itu, lalu mengganti file `ccam` dalam satu langkah. Jika checksum tidak cocok, tidak ada yang diubah. Pintasan seperti `ccwork` hanyalah tautan ke ccam, jadi pintasan itu langsung menjalankan versi baru.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Dasbor (`ccam` tanpa argumen, di terminal) juga mengecek rilis baru setiap kali dibuka, lalu menawarkannya jika ada: tekan `U` dan konfirmasi. Selain dasbor, tidak ada perintah yang mengecek pembaruan, dan ccam tidak pernah memperbarui diri tanpa bertanya. Untuk memasang rilis tertentu, termasuk rilis yang lebih lama, tambahkan `--version`. `ccam --dry-run update` menampilkan apa yang akan diunduh dan diganti tanpa mengubah apa pun.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Menjalankan skrip instalasi sekali lagi juga memperbarui salinan di `~/.local/bin`. Jika Anda membangun ccam dengan `go install` dari tag rilis, Anda bisa menjalankan `ccam update` atau mengulang perintah `go install` yang sama.

**Windows.** `ccam update` mengunduh `.zip` untuk Windows. Di Windows, program yang sedang berjalan tidak bisa diganti, jadi biner lama diganti namanya menjadi `ccam.exe.old` dan baru dihapus pada pembaruan berikutnya. Jika masih ada sesi yang berjalan dari `ccam.exe.old` sebelumnya, namanya menjadi `ccam.exe.old-<time>`. Pintasan yang berupa hard link langsung diperbarui sesudahnya. Menjalankan `install.ps1` lagi bekerja dengan cara yang sama, bahkan saat sesi Claude Code masih berjalan dari biner lama, dan menampilkan `OK 2 shortcuts now run the new ccam` setelah memperbarui pintasan hard link.

**Homebrew.** `ccam update` menyerahkan pembaruan ccam yang dipasang Homebrew kepada Homebrew. Perbarui dengan:

```sh
brew upgrade ccam
```

**Paket Debian dan Ubuntu.** `ccam update` tidak mengganti `/usr/bin/ccam` yang dipasang apt, tetapi menampilkan langkah berikut. Unduh `ccam_<version>_linux_amd64.deb` yang baru dari [halaman rilis](https://github.com/jhyunwoo/ccam/releases), lalu instal di atas versi lama:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Hapus instalasi

`ccam uninstall` menghapus ccam beserta semua yang dibuatnya. Sebelum itu, perintah ini menampilkan daftar apa saja yang akan dihapus, lalu meminta konfirmasi:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` hanya menampilkan daftar itu tanpa menghapus apa pun. Jika dijalankan tanpa opsi itu, `ccam uninstall` melakukan hal berikut:

- Setiap akun dihapus seperti yang dilakukan `ccam remove`. Akun yang foldernya ada di folder ccam di-logout lebih dulu, lalu dihapus bersama foldernya, termasuk riwayat percakapan dan pengaturannya.
- Folder `~/.claude` yang Anda [impor](/docs/commands) tetap di tempatnya agar `claude` biasa masih bisa memakainya. Jika folder itu ada di sebuah grup, folder itu mendapat kembali salinan semua yang dibagikannya. Status line ccam di `settings.json`-nya diganti dengan status line yang sebelumnya dibungkus ccam, jika ada. Jika folder itu memasang plugin ccam, ccam menampilkan perintah `/plugin uninstall` yang perlu dijalankan di Claude Code.
- Perintah pintasan, `~/.config/ccam`, `~/.local/share/ccam` (beserta folder sampah ccam), dan `~/.local/state/ccam` dihapus, disusul perintah `ccam` itu sendiri.

ccam menolak menghapus selama masih ada akun yang berjalan; tutup dulu sesi Claude Code akun itu. `/usr/bin/ccam` yang dipasang apt tidak ikut terhapus; hapus sesudahnya dengan `sudo apt remove ccam`. ccam yang dipasang Homebrew juga tidak ikut terhapus: `brew uninstall ccam`. Di Windows, program yang sedang berjalan tidak bisa menghapus dirinya sendiri, jadi `ccam uninstall` diakhiri dengan menampilkan perintah `Remove-Item` untuk `ccam.exe`.
