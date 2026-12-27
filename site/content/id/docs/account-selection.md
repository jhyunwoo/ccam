---
title: "Cara ccam memilih akun"
description: "Tanpa nama akun, ccam memilih menurut folder, giliran, atau penggunaan. Inilah aturan di balik ccam next, --fallback, ccam pick, ccam agent, dan auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Jika Anda menyebutkan akun, seperti pada `ccam work` atau lewat pintasan seperti `ccwork`, ccam menjalankan akun itu. Pada peluncuran lainnya, ccam memilihkan akun untuk Anda dengan salah satu dari tiga aturan: menurut folder tempat Anda berada, secara bergiliran, atau menurut seberapa banyak batas setiap akun sudah terpakai. Halaman ini menjelaskan ketiga aturan itu, perintah mana memakai aturan yang mana, prioritas yang bisa Anda berikan ke akun, dan akun mana yang tidak pernah dipilih.

## Perintah yang memilihkan akun

| Perintah | Cara memilih | Organisasi lain |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | Akun folder, atau akun default jika tidak ada ([di bawah](#starting-without-an-account-name)) | Tidak berlaku: akunnya sudah pasti |
| `ccam next` | Akun setelah akun yang terakhir Anda pakai ([bergiliran](#taking-turns)) | Ya; dengan `--continue`, hanya jika `cross_org = true` |
| `ccam next --auto`, tombol `n` di dasbor | Akun dengan sisa kuota terbanyak ([menurut penggunaan](#choosing-by-usage)) | Hanya dengan `--cross-org` atau `cross_org = true` |
| `ccam --fallback` | Akun yang Anda sebutkan, atau akun folder; saat akun itu mencapai batasnya, akun berikutnya menurut penggunaan ([detail](/features/next#run-again-at-the-limit)) | Hanya dengan `cross_org = true` |
| `ccam pick` | Menurut penggunaan, dan worker yang dimulai bersamaan mendapat akun yang berbeda ([detail](#spreading-parallel-work)) | Hanya dengan `--cross-org` atau `cross_org = true` |
| `ccam agent` | Menurut penggunaan, tidak pernah akun yang memanggilnya, kecuali dengan `--pane` ([Di herdr](/features/agent#in-herdr)) | Hanya dengan `--cross-org` atau `cross_org = true` |
| [`auto_switch`](/features/auto-switch) | Menurut penggunaan, dengan syarat tambahan ([detail](#when-auto-switch-chooses)) | Tidak pernah |
| `/ccam:switch` dengan `relay = true` | Akun yang Anda sebutkan, atau menurut penggunaan jika tidak ada | Bertanya dulu kepada Anda |

**Kursi Team dan Enterprise.** Pilihan otomatis (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, tombol `n` di dasbor, dan [`auto_switch`](/features/auto-switch) jika Anda mengaktifkannya) juga berpindah antarkursi dalam organisasi Claude Team atau Enterprise yang sama, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.

## Memulai tanpa nama akun

Peluncuran tanpa nama akun memakai:

1. akun yang ditetapkan dengan [`ccam folder`](/features/folder) untuk folder tempat Anda berada, atau untuk folder terdekat di atasnya;
2. jika tidak ada, akun default, yang ditetapkan dengan `ccam use`;
3. jika belum ada akun default, akun dengan nomor terkecil di `ccam list`.

Peluncuran berikut tidak menyebutkan akun: `ccam -p "…"` dan peluncuran lain yang argumen pertamanya berupa opsi untuk Claude Code, `ccam run` dan `ccam --dry-run` yang dipakai tanpa nama, serta percobaan pertama `ccam --fallback -p "…"`. Dasbor (`ccam` saja) terbuka dengan kursor di akun tersebut.

`ccam next` tidak melihat folder. `ccam pick` memakai akun folder hanya untuk mengetahui di organisasi mana akun harus dipilih.

## Bergiliran

`ccam next` biasa memilih akun secara bergiliran menurut urutan nomor. Setiap peluncuran lewat ccam menulis waktunya ke `~/.local/state/ccam/last-used/<name>`, sehingga ccam tahu akun mana yang terakhir Anda pakai. Dari akun itu, ccam menelusuri nomor ke depan, kembali dari nomor terakhir ke nomor pertama, dan mengambil akun pertama yang sudah login:

<!-- motion:next-rotate -->

`work` paling baru diluncurkan, jadi penelusuran dimulai setelahnya. `side` tidak punya login sehingga dilewati, dan `lab` yang dipilih. Seandainya `lab` juga sudah logout, penelusuran akan berputar kembali ke `personal` (`% len` di diagram).

- Giliran tidak pernah kembali ke akun asal. Jika tidak ada akun lain yang sudah login, ccam berhenti dengan `no logged-in account other than <name>`.
- Cara ini tidak melihat penggunaan, jadi bisa jatuh ke akun yang sudah mencapai batasnya. `--auto` menghindari hal itu.
- Dengan `--continue`, penelusuran dimulai dari akun pemilik percakapan dan melewati akun dari organisasi lain, kecuali `cross_org = true` ([di bawah](#staying-in-one-organization)).
- Dry run (`ccam --dry-run next`) tidak mencatat peluncuran, jadi giliran tidak bergeser.
- Jika [prioritas](#priority) aktif, penelusuran mengikuti prioritas lebih dulu, lalu nomor di antara akun yang prioritasnya sama.

## Memilih menurut penggunaan

`ccam next --auto`, tombol `n` di dasbor, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch`, dan relay memilih akun dengan sisa kuota terbanyak, yaitu akun yang batasnya paling banyak tersisa. ccam mengecek penggunaan semua kandidat sekaligus, seperti yang dilakukan [`ccam usage`](/features/usage), lalu menilai setiap akun dari jendela 5 jam dan jendela mingguannya. Jika sebuah model disebutkan (`--model` untuk Claude Code, `ccam pick`, atau `ccam agent`), jendela mingguan khusus model itu juga dihitung (jika namanya mengandung `opus`, `sonnet`, `haiku`, atau `fable`). Relay dan `auto_switch` menghitung model yang dipakai percakapan; untuk `ccam next --continue --auto` yang Anda ketik sendiri, tambahkan model setelah `--` (`-- --model opus`) agar model itu ikut dihitung.

ccam membagi akun ke dalam tiga tingkat:

<!-- motion:next-auto -->

1. **Ada sisa kuota**: setiap jendela berada di bawah `auto_max_usage` (default 100). Strategi memilih di antara akun-akun ini.
2. **Di atas ambang**: di bawah 100%, tetapi sama dengan atau di atas `auto_max_usage`. Hanya dipakai jika tidak ada akun yang punya sisa kuota, dan saat itu strategi `headroom` yang memilih. Jika pekerjaan disebar ke beberapa akun, akun yang baru saja dipilih ditaruh paling akhir, meskipun karenanya ccam harus mengambil akun yang melewati `auto_max_usage` ([di bawah](#spreading-parallel-work)).
3. **Penuh**: ada jendela yang sudah 100%, atau penggunaan 5 jamnya tidak diketahui ccam. Akun di tingkat ini tidak pernah dipilih. Pengecualiannya: `--fallback`, dan `ccam agent` yang melanjutkan setelah batas tercapai, tetap mencoba akun yang penggunaannya tidak diketahui sebagai pilihan terakhir.

Pilih strategi di tab Settings [dasbor](/features/dashboard), yang menyimpannya sebagai `auto_strategy` di `config.toml`; `--strategy` menimpanya untuk satu perintah:

| Strategi | Yang diambil | Cocok untuk |
| --- | --- | --- |
| `headroom` (default) | Di antara akun yang penggunaan 5 jamnya paling banyak 3 poin di atas yang terendah, akun yang paling sedikit memakai jatah mingguannya. Akun di 12% mengalahkan akun di 10% jika jatah mingguannya lebih sedikit terpakai, tetapi akun di 14% tidak | Sisa kuota terbanyak saat ini |
| `expiring` | Akun yang jendela 5 jamnya paling cepat di-reset | Memakai kuota 5 jam sebelum hangus karena di-reset |
| `expiring-weekly` | Akun yang jendela mingguannya paling cepat di-reset. Akun yang waktu reset mingguannya tidak diketahui ditaruh paling akhir, dan penggunaan 5 jam menentukan jika seri | Memakai kuota mingguan sebelum hangus karena di-reset |
| `balance` | Akun dengan sisa kuota mingguan terbanyak per hari sampai minggunya di-reset, dengan setiap sesi ccam yang sedang berjalan di akun itu dihitung sebagai pengurang | Menghabiskan kuota mingguan secara merata di beberapa sesi |

Angka-angkanya mengikuti aturan `ccam usage`: angka yang berumur kurang dari 60 detik dipakai ulang, dan akun yang tidak menjawab, atau yang token aksesnya sudah kedaluwarsa, dinilai dari angka yang tersimpan. Jendela tersimpan yang waktu reset-nya sudah lewat dihitung 0%. Dengan sumber default `live`, pengecekan setiap akun mendapat waktu 3 detik dan pemilihan tidak pernah memperbarui login; dengan `usage_source = "claude"`, Claude Code sendiri yang mengecek angkanya (paling lama 20 detik, atau 50 detik jika token hampir kedaluwarsa) dan memperbarui token saat dimulai.

Jika Claude Code menolak permintaan karena sebuah jendela penuh, jendela itu dihitung 100% sampai di-reset, apa pun yang ditunjukkan angkanya, karena [plugin ccam](/docs/install#claude-code-plugin) mencatat batas tersebut ([catatan batas](/features/usage#the-limit-record)). Dengan begitu, akun yang baru saja mencapai batasnya tidak dipilih lagi sebelum di-reset, meskipun angka tersimpannya sudah lama. Catatan itu hanya berakhir lebih cepat jika pengecekan penggunaan yang dilakukan 5 menit atau lebih setelah batas tercapai menunjukkan sisa kuota di jendela itu, misalnya setelah reset batas (`/limit-reset` di Claude Code).

Berbeda dengan cara bergiliran, `--auto` bisa memilih akun yang terakhir Anda pakai jika akun itu masih punya sisa kuota terbanyak.

## Prioritas

Anda bisa memberi tahu ccam akun mana yang dipakai lebih dulu. Beri akun sebuah prioritas, yaitu bilangan bulat 1 atau lebih: angka yang lebih kecil dipakai lebih dulu. Prioritas hanya berlaku selama `use_priority = true`, jadi Anda bisa mematikannya tanpa kehilangan nilainya. Di [dasbor](/features/dashboard), `p` di tab Accounts mengatur prioritas akun yang dipilih, dan `Use priorities` di tab Settings menyalakan atau mematikan prioritas; atau ubah `config.toml`:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Memilih menurut penggunaan**: dari akun yang punya sisa kuota (di bawah 100%, dengan penggunaan 5 jam yang diketahui), hanya akun dengan nomor prioritas terendah yang dipertimbangkan. Sebuah akun dipakai sampai penuh, bahkan melewati `auto_max_usage`; `auto_max_usage` dan strategi kemudian memilih di antara akun yang prioritasnya sama, seperti di atas. Jika semua akun dengan nomor terendah sudah penuh, nomor berikutnya dipakai.
- **Bergiliran**: `ccam next` biasa menelusuri akun menurut urutan prioritas, lalu menurut nomor.
- Akun tanpa prioritas ditaruh setelah semua akun yang punya prioritas.
- Jika prioritas yang menentukan pilihan, alasannya menyebutkannya: `priority 1; 60% of its 5 hours used, the least`.
- `--fallback` mencoba akun yang penggunaannya tidak diketahui paling akhir, dengan urutan yang sama.
- Penyebaran pekerjaan paralel tetap berlaku: akun yang dipilih dalam 2 menit terakhir ditaruh paling akhir, apa pun prioritasnya.

## Akun yang tidak pernah dipilih

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent`, dan `auto_switch` tidak menyertakan:

- akun tanpa login yang berfungsi: belum pernah login, sudah logout, atau login-nya sudah kedaluwarsa sepenuhnya (`ccam login <name>` memperbaikinya);
- akun yang Anda keluarkan dengan `ccam config set <name>.auto false`, atau dengan `t` di tab Accounts dasbor. `ccam <name>` tetap menjalankannya, dan `auto_switch` tetap memindahkan sesinya sendiri ke akun lain saat batas tercapai;
- akun yang memakai kunci API, termasuk login Console, karena akun seperti ini tidak punya batas paket ([Akun kunci API](/features/api));
- untuk pilihan menurut penggunaan, akun yang sudah 100% dan akun yang penggunaan 5 jamnya tidak diketahui (tetapi lihat tingkat Penuh di atas);
- akun yang memakai token dari `claude setup-token`, kecuali Anda mengizinkan organisasi lain, karena ccam tidak bisa mengetahui langganan siapa yang dipakai token itu ([Akun setup-token](/features/api#setup-token-accounts));
- untuk `ccam agent`, akun yang memanggilnya, kecuali dengan `--pane` ([Di herdr](/features/agent#in-herdr)).

Tombol `n` di dasbor dan baris terakhir `ccam usage` hanya melihat angka penggunaan dan tidak memeriksa login, jadi keduanya bisa menyebut akun yang login-nya sudah kedaluwarsa. `ccam next --auto` melewati akun seperti itu.

## Tetap dalam satu organisasi

Pilihan menurut penggunaan, begitu juga `ccam next --continue`, tetap berada di antara akun yang sejenis dengan akun yang Anda tinggalkan: kursi dari organisasi Claude Team atau Enterprise yang sama, atau paket pribadi (Pro dan Max). Dengan begitu, pekerjaan dari akun perusahaan tidak berlanjut di akun pribadi, begitu pula sebaliknya. Akun yang Anda tinggalkan adalah akun pemilik percakapan untuk `--continue`, akun yang terakhir Anda pakai untuk `ccam next --auto`, akun folder untuk `ccam pick`, akun pemanggil untuk `ccam agent`, dan akun di bawah kursor di dasbor.

- ccam mengetahui organisasi setiap akun dari `.claude.json`-nya, atau dari apa yang dicatat `ccam login` jika file itu tidak menyebutkannya. Akun yang organisasinya tidak bisa dipastikan ccam boleh dipasangkan dengan akun mana pun.
- Dua folder yang login ke akun Claude yang sama berbagi batas akun itu, jadi yang satu tidak pernah menggantikan yang lain, bahkan dengan `cross_org`.
- `--cross-org`, atau `cross_org = true` di `config.toml`, membolehkan ccam memilih di organisasi lain juga. `--fallback` dan tombol `n` di dasbor hanya mengikuti `cross_org = true`.
- `auto_switch` tidak pernah keluar dari organisasi, apa pun nilai `cross_org`.
- Setelah `/ccam:switch`, perpindahan ke organisasi lain selalu menunggu persetujuan Anda ([detail](/features/next#inside-claude-code)).

Jika aturan ini tidak menyisakan satu akun pun untuk pilihan menurut penggunaan, ccam memberitahukannya: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Menyebar pekerjaan paralel

Penggunaan dari pekerjaan baru butuh waktu untuk muncul di angka, jadi worker yang dimulai bersamaan akan melihat akun yang sama sebagai akun dengan sisa kuota terbanyak. `ccam pick` dan `ccam agent` mencatat setiap pilihan di `~/.local/state/ccam/picks/<name>` dan menaruh akun yang dipilih dalam 2 menit terakhir di belakang akun lain. Karena itu, worker yang dimulai bersamaan mendapat akun yang berbeda selama masih cukup akun yang punya sisa kuota. Jika semua akun yang punya sisa kuota baru saja dipilih, worker berikutnya dibagi menurut sisa kuota tiap akun, dengan memperhitungkan pilihan terbaru ([Cara kerjanya](/features/pick#how-it-works)). `auto_switch` mencatat perpindahannya dengan cara yang sama.

Pemilihan berjalan satu per satu dengan memegang lock (`~/.local/state/ccam/picks.lock`), sehingga dua skrip yang dimulai bersamaan melihat pilihan satu sama lain. Pilihan tidak memesan akun; beri `--fallback` pada pekerjaan yang harus tetap selesai meski kena batas. Strategi `balance` juga menyebar sesi, karena setiap sesi yang berjalan dihitung sebagai pengurang bagi akunnya.

## Saat auto_switch memilih

[`auto_switch`](/features/auto-switch) memilih menurut penggunaan seperti `--auto` (`auto_max_usage`, `auto_strategy`, dan model percakapan), di antara akun yang sejenis dengan akun yang ditinggalkannya. Akun tujuan juga harus:

- punya login yang bisa diperbarui Claude Code;
- tidak login ke akun Claude yang sama;
- tidak memakai kunci API;
- punya paket yang dikenali ccam;
- tidak mengaktifkan kredit penggunaan, sejauh yang terlihat dari pengecekan penggunaan ccam sendiri;
- sudah memercayai folder ini di Claude Code;
- jika percakapan berjalan sebagai agen, berbagi agen dengan akun yang ditinggalkan: folder `agents` dan `plugins` serta `settings.json` miliknya masing-masing harus benar-benar sama (lewat grup), atau sama-sama tidak ada di kedua akun.

Akun yang menjadi tujuan perpindahan sesi lain dalam 2 menit terakhir ditaruh di belakang akun lain. Pilihan harus dibuat dalam sekitar 6 detik; jika pengecekan penggunaan butuh waktu lebih lama, sesi tetap di akunnya. Dengan `usage_source = "claude"`, `auto_switch` memutuskan hanya dari angka tersimpan, dan karena ccam tidak bisa mengetahui apakah kredit penggunaan aktif, ccam menganggapnya nonaktif.

## Saat tidak ada akun yang punya sisa kuota

Jika pilihan menurut penggunaan tidak menemukan akun, ccam keluar dengan kode 75 (`EX_TEMPFAIL`), agar skrip bisa membedakan "coba lagi nanti" dari kegagalan; cara bergiliran justru berhenti dengan `no logged-in account other than <name>` dan kode 1. ccam menampilkan `no logged-in account to pick` jika tidak ada akun yang sudah login, dan `` no account with known usage and headroom (see `ccam usage`) `` jika setiap akun sudah penuh atau penggunaannya tidak diketahui.

Dengan `--wait`, `ccam next --auto`, `ccam pick`, dan `ccam agent` menunggu alih-alih keluar. ccam menunggu reset pertama di antara akun-akun yang penuh (30 detik setelah waktu reset, saat pengecekan penggunaan sudah menunjukkan jendela baru), menampilkan `ccam: no account has room; waiting until 15:10`, lalu memilih lagi. Jika tidak ada akun yang menyebutkan waktu reset-nya, ccam memeriksa lagi setelah 10 menit. `--wait` saja menunggu paling lama 5 jam, dan `--wait=2h` menetapkan batas waktunya; nilainya ditulis setelah `=`. Jika sampai batas waktu itu belum ada akun yang punya sisa kuota, ccam keluar dengan kode 75. `--fallback` menunggu dengan cara yang sama jika `--wait` ditulis sebelum nama akun ([detail](/features/next#run-again-at-the-limit)).

`auto_switch` tidak pernah menunggu: jika tidak ada akun lain yang punya sisa kuota, Claude Code menangani batas itu seperti biasa ([yang akan Anda lihat](/features/auto-switch#when-nothing-moves)).

## Pengaturan

Pengaturan untuk semua akun ditaruh di bagian atas `config.toml`, di atas `[[group]]`, `[[profile]]`, atau `[[folder]]` yang pertama. Pengaturan yang ditulis di bawah salah satunya dianggap milik tabel itu: ccam memperingatkannya di setiap peluncuran, dan perintah yang menyimpan konfigurasi menolak berjalan sampai pengaturan itu dipindahkan. `ccam config set <setting> <value>` mengubah pengaturan tanpa membuka file.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Pengaturan | Untuk satu perintah | Default |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | tidak ada | tidak ada: `auto_max_usage` berlaku untuk setiap jendela |
| `max_usage` milik akun | `--max-usage <1-100>` | tidak ada: `auto_max_usage` berlaku |
| `auto` milik akun | tidak ada | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`, atau tab Settings di dasbor | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | tidak ada | `false` |

## Terkait

- [Melanjutkan saat batas tercapai](/features/next)
- [Perpindahan akun otomatis](/features/auto-switch)
- [Penggunaan semua akun](/features/usage)
- [Memilih akun untuk skrip](/features/pick)
- [Subagen di akun lain](/features/agent)
