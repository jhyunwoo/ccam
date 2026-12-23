---
title: "Berpindah akun"
description: "Jalankan Claude Code sebagai akun mana pun dengan ccam <name>, nomornya, pintasan seperti ccwork, atau dasbor. Argumen diteruskan ke claude tanpa diubah."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Untuk berpindah akun, jalankan Claude Code sebagai akun yang Anda inginkan: `ccam work`, `ccam 2`, pintasan seperti `ccwork`, atau dasbor. Semua yang ada setelah nama akun diteruskan ke `claude` tanpa diubah, jadi pakailah di mana pun Anda biasa mengetik `claude`: di terminal, di skrip, atau dengan input dari pipe. Sesi tetap memakai akunnya sampai berakhir; untuk membawa percakapan ke akun lain, lihat [Melanjutkan saat batas tercapai](/features/next).

## Penggunaan

### Menjalankan akun

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` menjalankan Claude Code sebagai akun `work`, dan `ccam 2` menjalankan akun bernomor 2 di `ccam list`. `ccam run work` adalah bentuk panjang `ccam work`; `ccam run` tanpa nama menjalankan akun untuk folder ini atau akun default ([di bawah](#without-an-account-name)). Nama akun tidak boleh sama dengan nama perintah ccam seperti `add`, `list`, `run`, atau `usage`, sehingga `ccam <word>` tidak pernah ambigu.

### Meneruskan argumen ke Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam tidak membaca argumen setelah nama akun. Semuanya diteruskan ke `claude` dengan urutan yang sama, jadi `ccam work --resume` menjalankan `claude --resume` sebagai `work`, dan `ccam work --help` menampilkan bantuan Claude Code. `--` setelah nama boleh ditulis, boleh juga tidak. Input standar, kode keluar, dan sinyal berperilaku sama seperti pada `claude`, jadi Anda bisa mengalirkan input lewat pipe dan menjalankannya dari skrip.

ccam hanya membaca opsinya sendiri sebelum nama akun: `--dry-run` dan `--fallback` (lihat di bawah), `--no-auto-switch`, yang [menahan sesi di akunnya](/features/auto-switch#keep-one-session-on-its-account) saat `auto_switch` aktif, `-v` atau `--version` sebagai argumen pertama, yang mencetak `ccam <version>`, serta `-h` atau `--help`, yang menampilkan bantuan ccam jika ditulis sebagai `ccam --help` atau `ccam run --help`. Setelah nama akun, setiap argumen menjadi milik Claude Code, termasuk `--dry-run` dan `--help`.

### Perintah pintasan

Pintasan adalah perintah tersendiri untuk satu akun, seperti `ccwork` untuk `work`. `ccam add` menawarkan untuk membuatnya, dan `ccam shortcut` bisa menambahkannya belakangan:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Setelah itu, `ccwork --resume` melakukan hal yang sama dengan `ccam work --resume`. [Perintah pintasan](/features/shortcuts) membahas cara mengganti nama dan menghapus pintasan, juga pintasan di Windows.

### Dasbor

`ccam` tanpa argumen membuka [dasbor](/features/dashboard) jika input dan output standar berupa terminal; jika tidak, ccam menampilkan `ccam list`. Pilih akun (dengan tombol panah, atau dengan mengetik nomornya), lalu tekan `Enter` untuk menjalankannya; `n` menjalankan akun dengan sisa kuota terbanyak, dan `o` menawarkan `--continue`, `--resume`, atau argumen lain. Dasbor ditutup sebelum Claude Code dimulai, jadi terminal dipulihkan lebih dulu.

### Tanpa nama akun

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Jika argumen pertama diawali `-` dan bukan salah satu flag ccam sendiri, ccam memilihkan akun untuk Anda dan meneruskan semua argumen ke Claude Code. ccam memakai akun yang ditetapkan untuk folder saat ini dengan [`ccam folder`](/features/folder). Jika tidak ada, ccam memakai akun default, yaitu akun yang ditetapkan dengan `ccam use`, atau akun dengan nomor terkecil jika Anda belum menetapkannya ([detail](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` menjadikan `work` akun default. `ccam folder work ~/code/company` menjadikan `work` akun untuk folder itu dan semua folder di bawahnya, apa pun akun default-nya.

### Melihat pratinjau peluncuran

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` mencetak perintah yang akan dijalankan ccam, lalu keluar tanpa menjalankan Claude Code. Opsi ini bisa ditulis sebagai `ccam --dry-run work`, `ccam run --dry-run work`, atau `ccam --dry-run` (untuk akun folder atau akun default). `--dry-run` dan `--fallback` boleh ditulis dalam urutan mana pun.

Dry run mencetak satu baris yang bisa Anda tempel ke shell, atau ke PowerShell di Windows. Baris itu diawali dengan apa yang diubah peluncuran di lingkungan: selalu `CLAUDE_CONFIG_DIR` dan `CCAM_PROFILE`, `env -u <name>` untuk variabel yang dibuang (seperti `CCAM_RELAY` yang diwarisi), dan, untuk [akun kunci API](/features/api), endpoint-nya, modelnya, serta asal kuncinya (`ANTHROPIC_API_KEY="$WORK_KEY"`), tetapi tidak pernah kunci itu sendiri:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Baris PowerShell mengembalikan variabel-variabel itu sesudahnya, seperti yang dilakukan `VAR=x cmd` di shell, dan menyerahkan baris perintah ke Claude Code lewat `Start-Process`, sehingga Windows PowerShell 5.1 dan PowerShell 7 menjalankannya dengan cara yang sama. Jika peluncuran mengatur sebuah variabel ke nilai kosong, baris `#` di bawahnya memberi tahu bahwa PowerShell sebelum 7.5 justru menghapus variabel seperti itu. Untuk `claude.cmd` yang dipasang npm, baris itu menjalankan perintah `cmd.exe` yang akan dipakai peluncuran ([di bawah](#safety-and-edge-cases)), dan argumen yang akan ditolak peluncuran di sana juga menggagalkan dry run.

### Menjalankan ulang saat batas tercapai

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` ditujukan untuk proses `-p` dan `--print`. Saat akun mencapai batas penggunaannya, ccam menjalankan lagi perintah yang sama sebagai akun dengan sisa kuota terbanyak di antara akun yang sudah login, dan hanya meneruskan output dari proses yang selesai ([cara ccam memutuskannya](/features/next#run-again-at-the-limit)). Tanpa `-p`, ccam berhenti dan mengarahkan Anda ke `ccam next --auto --continue`.

## Cara kerjanya

Peluncuran menambah sekitar 4 ms sebelum Claude Code dimulai. ccam membaca `~/.config/ccam/config.toml`, mencari akun, memeriksa tautan antara folder akun dan grup-grupnya, menambahkan server MCP grup, mencatat sesi, lalu menggantikan dirinya dengan `claude`, dengan `CLAUDE_CONFIG_DIR` berisi folder akun dan `CCAM_PROFILE` berisi nama akun. Tidak ada bagian ccam yang tetap berjalan, kecuali Anda mengaktifkan `relay` atau [`auto_switch`](/features/auto-switch). [Cara kerja ccam](/docs/how-it-works#starting-claude-code) menjelaskan setiap langkahnya.

### Remote Control

`ccam work rc` (atau `ccam work remote-control`) menjalankan Remote Control milik Claude Code sebagai `work`. Sesi Remote Control hanya membaca server MCP dari `.claude.json` akun itu, jadi jika akun itu membagikan server MCP, ccam menawarkan untuk menyalinnya ke sana lebih dulu ([Memakai Remote Control dengan ccam](/guides/remote-control)).

## Keamanan dan kasus khusus

- Jika shell mengatur `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY`, atau `ANTHROPIC_AUTH_TOKEN`, Claude Code mungkin memakai kunci atau token itu alih-alih login akun itu sendiri, jadi ccam memperingatkan Anda di error standar sebelum memulai (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam hanya membaca variabel-variabel itu; [akun kunci API](/features/api) justru mengosongkannya.
- Jika nama atau nomor tidak dikenal, ccam berhenti dengan `no account "<name>"` dan mengarahkan Anda ke `ccam list`. Jika belum ada akun sama sekali, ccam meminta Anda menambahkannya dengan `ccam add <name>`.
- Jika sebuah path bersama berubah menjadi file biasa atau menunjuk ke tempat yang salah, ccam berhenti dengan `stopped because of share link problems:`, mencantumkan masalahnya, dan meminta Anda menjalankan `ccam doctor --fix`. ccam tidak memindahkan data saat peluncuran.
- Jika sesi Claude Code lain yang berbagi riwayat percakapan dengan akun ini (grup yang sama) sedang berjalan di folder yang sama, ccam memperingatkan bahwa riwayatnya bisa bercampur dan bertanya `Run anyway? [y/N]`. Folder dicocokkan setelah tautan simbolik di-resolve. Tanpa terminal (input standar dari `/dev/null` dianggap tanpa terminal), atau dari job di latar belakang, ccam menampilkan peringatan itu lalu melanjutkan. Proses `-p` yang baru memulai percakapannya sendiri dan tidak mendapat peringatan; `--version`, `--help`, dan subperintah yang tidak membuka percakapan, seperti `mcp`, `auth`, atau `plugin`, sama sekali tidak diperiksa.
- `--dry-run` melewati sinkronisasi MCP, pemberitahuan server baru, catatan `mcp list`, pengecekan riwayat, penanda sesi, judul terminal, dan waktu terakhir dipakai, dan tidak menggantikan dirinya dengan Claude Code. Opsi ini tetap memeriksa tautan berbagi, dan membuat tautan yang hilang seperti peluncuran biasa.
- `ccam work rc` saat `work` sudah berjalan tidak menyentuh `.claude.json`, memberitahukannya, lalu menjalankan Remote Control tanpa server grup; jalankan lagi setelah sesi itu berakhir untuk menyalinnya. Dengan `--dry-run`, ccam menampilkan pesannya tetapi tidak bertanya ataupun menyalin.
- Dengan `mcp_strategy = "sync"`, sinkronisasi yang gagal menampilkan `ccam: MCP sync failed (launching anyway): …`, dan Claude Code dimulai dengan server yang sudah ada padanya.
- Di Windows, `claude.cmd` yang dipasang npm berjalan di `cmd.exe` dengan path lengkapnya dan setiap argumen diberi tanda kutip, agar `cmd.exe` tidak membaca satu pun sebagai sintaksnya sendiri (`&`, `%PATH%`). Argumen yang berisi baris baru tidak bisa diteruskan dengan cara itu dan ditolak, disertai saran untuk memasang Claude Code versi native.

## Terkait

- [Perintah pintasan](/features/shortcuts)
- [Akun per folder](/features/folder)
- [Dasbor](/features/dashboard)
- [Cara kerja ccam](/docs/how-it-works)
- [Memakai Remote Control dengan ccam](/guides/remote-control)
- [Referensi perintah](/docs/commands)
