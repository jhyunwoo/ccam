---
title: "ccam dan pengalih akun Claude Code lainnya"
description: "Perbandingan ccam dengan Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux, dan pengalih akun Claude Code lain: fitur, harga, kecepatan, dan kecocokan."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Alat untuk berganti akun Claude Code memakai salah satu dari dua pendekatan. Sebagian besar menukar login di dalam satu folder `~/.claude`, sehingga hanya satu akun yang aktif pada satu waktu. Sebagian lagi, termasuk ccam, memberi setiap akun folder sendiri dengan `CLAUDE_CONFIG_DIR`, sehingga semua akun tetap login dan beberapa akun bisa berjalan bersamaan. ccam menambahkan pengaturan dan server MCP bersama, dan bisa melanjutkan percakapan di folder akun lain. Paradev adalah aplikasi desktop untuk menjalankan banyak agen coding, dengan pergantian akun sebagai salah satu fiturnya.

Singkatnya: ccam paling cocok jika Anda memakai Claude Code di terminal dengan beberapa akun dan menginginkan alat yang gratis, tanpa pendaftaran dan, secara default, tanpa apa pun yang berjalan di sampingnya. Paradev lebih cocok jika Anda ingin satu aplikasi untuk Claude Code, Codex, dan agen lain. Alat yang menukar login cocok jika sesi yang sedang berjalan perlu berpindah akun sebelum mencapai batas. [Mana yang cocok?](#which-one-fits) berisi rinciannya.

## Menukar satu login atau folder terpisah?

**Menukar login** berarti hanya ada satu set pengaturan, server MCP, dan riwayat, karena foldernya cuma satu. Perpindahannya cepat, dan sesi yang sedang berjalan bisa langsung memakai login yang baru, meskipun Claude Code versi terbaru mungkin menahan sesi itu sampai Anda mengonfirmasi pergantian akun. Namun, hanya satu akun yang aktif pada satu waktu, untuk semua terminal dan editor sekaligus.

Untuk menukar login, alat semacam ini menyimpan salinan login setiap akun lain, lalu menuliskannya ke tempat login aktif saat dibutuhkan. Claude Code mengganti refresh token di dalam login setiap kali memperbaruinya, jadi setiap salinan yang tersimpan harus terus diselaraskan dengan sesi yang sedang berjalan. Akun yang ter-logout atau harus `/login` lagi setelah berpindah termasuk masalah yang paling sering diperbaiki proyek semacam ini.

**Folder terpisah** adalah cara yang [dijelaskan dalam dokumentasi Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Semua akun tetap login, dan Anda bisa menjalankan sesi kerja dan sesi pribadi berdampingan. Setiap login tetap berada di foldernya sendiri, dan Claude Code memperbaruinya seperti biasa. Konsekuensinya, setiap folder dimulai dengan pengaturan, server MCP, dan riwayatnya sendiri, kecuali ada alat yang membagikannya.

## Perbandingan alat

Diambil dari dokumentasi dan kode sumber setiap proyek pada 2026-12-26. Tidak satu pun alat lain yang diinstal atau dijalankan untuk halaman ini.

| Alat | Pendekatan | Beberapa akun sekaligus | Penggunaan 5 jam dan mingguan | Saat batas tercapai | Platform |
| --- | --- | --- | --- | --- | --- |
| ccam | Folder terpisah | Ya | Ya, `ccam usage` | Notifikasi desktop, dengan plugin ccam; `ccam next --auto --continue` memindahkan percakapan ke akun dengan sisa kuota terbanyak, dengan atau tanpa riwayat bersama; `/ccam:switch` menyerahkannya ke akun yang Anda sebut atau akun berikutnya; `auto_switch` opsional (Linux, macOS) memindahkannya sendiri; `ccam --fallback` menjalankan ulang tugas `-p`; `ccam pick` menyebar worker ke beberapa akun | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Aplikasi desktop; satu folder per akun, atau login disimpan di router Paradev | Ya | Ya, di aplikasi | Akun Local: agen baru dimulai di akun pertama dalam urutan Anda yang masih punya sisa kuota, dan di chat yang berhenti Anda memilih **Switch account**; akun Managed: router-nya mencoba akun secara berurutan | macOS; Linux (eksperimental) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Menukar login; folder terpisah dengan `cswap run` | Ya, dengan `cswap run` | Ya | `cswap auto` menukar login saat ambang tercapai (default 90%); sesi yang berjalan berlanjut setelah Anda mengonfirmasi, atau tanpa bertanya jika pengecekan itu dimatikan | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Folder terpisah; proxy lokal untuk kumpulan akun | Ya | Sebagian: lewat aplikasi menu bar macOS; untuk akun proxy juga lewat satu perintah dan dasbor web | Akun yang ditambahkan ke proxy saling mengambil alih; akun dengan folder sendiri tidak | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Folder terpisah | Ya | Ya | Rute memilih akun yang masih punya kuota sebelum `clausona run` dimulai, bisa menunggu reset, dan memberi setiap worker akun yang berbeda; sesi yang berjalan tetap di akunnya | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Menukar login; folder terpisah dengan `clauth start` | Ya, dengan `clauth start` | Ya | Rantai akun cadangan opsional yang berpindah sesaat sebelum batas tercapai, selama aplikasi terminal atau daemon-nya berjalan | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Menukar login, atau profil terisolasi | Ya, dengan profil terisolasi | Ya | `caam run` mencoba ulang perintah non-interaktif di akun lain | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Menukar login dan membungkus `claude` | Tidak, satu akun aktif | Ya | Menukar login, memulai ulang Claude Code, dan melanjutkan percakapan yang sama | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Menukar login | Tidak | Ya | Perpindahan opsional saat ambang tercapai | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Menukar login | Tidak | Ya | Perpindahan opsional pada 100% | macOS |

ccswap adalah fork claude-swap yang juga mengelola login Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile), dan [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) juga memberi setiap akun folder sendiri. Beberapa alat ini juga menangani agen coding lain, seperti Codex atau Gemini.

## Harga dan lisensi

| Alat | Harga | Lisensi | Pendaftaran ke pembuatnya |
| --- | --- | --- | --- |
| ccam | Gratis, semua fitur | MIT | Tidak |
| Paradev | Paket Free: aplikasi desktop, command line, dan workspace lokal, dengan beberapa akun. [Paket berbayar](https://paradev.com/pricing): Pro $20 per pengguna per bulan ($16 jika ditagih tahunan) menambahkan akses jarak jauh, aplikasi ponsel, otomatisasi, dan workspace cloud; Team $60 ($54 jika ditagih tahunan); Ultra $200; Enterprise sesuai permintaan | MIT | Ya, dengan GitHub atau Google, termasuk di paket Free |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Gratis | MIT | Tidak |
| CAAM | Gratis | MIT dengan klausul tambahan yang tidak memberi hak apa pun kepada OpenAI atau Anthropic | Tidak |
| cux | Gratis | GPL-3.0 | Tidak |
| Claude Switcher | Gratis | MIT menurut README-nya; repositorinya tidak punya file lisensi | Tidak |

Dalam semua kasus, langganan Claude Anda dibayar ke Anthropic. Tidak ada alat di halaman ini yang sudah termasuk penggunaan Claude.

## Fitur demi fitur

"–" berarti dokumentasi maupun kode sumbernya tidak menunjukkan fitur itu. Kondisinya tertulis di dalam sel.

| Fitur | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Beberapa akun sekaligus | Ya | Ya | Ya | Ya | Ya | Ya | Ya | Tidak | Tidak | Tidak |
| Memindahkan sesi yang berjalan dengan sendirinya | Opsional, saat batas tercapai (Linux, macOS) | Akun Managed, lewat router-nya | Opsional | Akun proxy | – | Opsional | Opsional, di tmux atau WezTerm | Ya | Opsional | Opsional |
| Menukar sesi yang berjalan sebelum batas tercapai | Tidak | – | Ya | – | – | Ya | – | Dengan ambang yang lebih rendah | Ya | – |
| Percakapan yang sama di akun berikutnya | Ya, sebagai salinan jika tanpa riwayat bersama | Ya | Ya | Dengan riwayat bersama | Dengan riwayat bersama | Ya | Dengan riwayat bersama | Ya | Ya | Ya |
| Menjalankan ulang tugas `claude -p` saat batas tercapai | Ya | – | – | – | – | – | Ya | – | – | – |
| Memilih akun dengan sisa kuota untuk agen atau skrip baru | Ya, berdasarkan penggunaan | Ya, sesuai urutan Anda | Ya, dengan mengganti login | Akun proxy | Ya, berdasarkan penggunaan | Ya | Ya, berdasarkan penggunaan | – | – | – |
| Memilih item yang dibagikan antarakun | Per item, per grup | Daftar tetap | Pengaturan dan riwayat | Pengaturan dan riwayat | Riwayat | Semua atau tidak sama sekali | Ekstensi, per item | Satu folder | Satu folder | Satu folder |
| Akun per folder proyek | Ya | – | Ya | – | Ya | – | Ya | Ya | – | – |
| Kunci API | Ya | Ya | Ya, kecuali dengan `cswap run` | Ya | Ya | Ya | Ya | – | – | – |
| Jumlah token atau biaya | Token; biaya lewat ccusage | Keduanya | Token | Keduanya | Keduanya | Keduanya | Keduanya | Token | Keduanya | – |
| Agen coding lain | Tidak | Codex dan banyak lagi | Tidak | Codex, Droid | Codex | Codex | Codex, Gemini, dan lainnya | – | Tidak | Codex |
| Antarmuka selain perintah | Dasbor terminal, menu bar lewat SwiftBar | Aplikasi desktop | Dasbor terminal, menu bar | Dasbor web, menu bar | Dasbor terminal | Dasbor terminal | Dasbor terminal dan web | – | Menu bar, widget | Menu bar |
| Membuat git worktree per agen | Hanya sesi Remote Control | Ya | Hanya sesi Remote Control | – | Dengan plugin-nya | – | – | – | – | – |
| Output JSON untuk skrip | Ya | Ya | Ya | Ya | Ya | Ya | Ya | Beberapa perintah | – | – |

## Yang ditawarkan setiap alat, dan apakah ccam punya

| Alat | Keunggulannya | Di ccam |
| --- | --- | --- |
| Paradev | Satu jendela untuk banyak agen: worktree per tugas, diff dan pull request, workspace cloud, aplikasi ponsel, otomatisasi | Beberapa akun, penggunaannya, penyiapan dan riwayat bersama: ya. Dari ponsel: dengan [Remote Control milik Claude Code](/guides/remote-control). Worktree, diff, workspace cloud, dan otomatisasi: tidak |
| claude-swap | Berpindah sebelum batas tercapai; satu jendela Claude Desktop per akun; ekspor dan impor akun | Satu jendela Claude Desktop per akun, dengan `ccam desktop` (macOS, Windows; eksperimental). Memindahkan sesi hanya setelah batas tercapai; tanpa ekspor |
| CCS | Model pihak ketiga dan lokal, dasbor web, proxy yang menyebar permintaan | [Akun kunci API](/features/api) untuk endpoint berformat Anthropic, dasbor terminal; tanpa proxy |
| clausona | Rute yang memilih akun per proses, server MCP aktif atau nonaktif per akun, plugin yang menjalankan sekumpulan worker | `ccam pick` dan `ccam next --auto` memilih berdasarkan penggunaan, grup menentukan akun mana yang mendapat server MCP, [`ccam agent`](/features/agent) menjalankan subagen di akun lain |
| clauth | Rantai akun cadangan, menyerahkan prompt ke akun lain dari dalam Claude Code, pertanyaan izin di ponsel | `auto_switch` setelah batas tercapai, `ccam agent`; dari ponsel dengan Remote Control |
| CAAM | Banyak agen, percobaan ulang `claude -p`, masa tunggu dan skor kesehatan, sinkronisasi lewat SSH | Percobaan ulang dengan `--fallback`, dan catatan batas yang melewati akun yang penuh; tanpa agen lain, tanpa sinkronisasi |
| cux | Melanjutkan sesi yang terhenti dengan sendirinya, kumpulan akun per proyek, percobaan ulang setelah galat API | `auto_switch`, dan [satu akun per folder](/features/folder); tanpa kumpulan akun, tanpa percobaan ulang setelah galat API |
| CCSwitcher, Claude Switcher | Penggunaan dan pergantian akun di menu bar macOS | Penggunaan di terminal, [dasbor](/features/dashboard), dan status line Claude Code, serta di menu bar dengan `ccam menubar`, yang membutuhkan SwiftBar |

## Orca, T3 Code, dan cc-switch

Ketiga aplikasi desktop ini bisa jauh lebih banyak daripada sekadar pindah akun, jadi tidak masuk dalam tabel di atas. Semuanya gratis dengan lisensi MIT, dan berjalan di macOS, Windows, dan Linux. Informasinya diambil dari dokumentasi dan kode sumber masing-masing pada 2026-12-26; tidak ada yang dipasang atau dijalankan.

- **[Orca](https://github.com/stablyai/orca)** menjalankan berbagai jenis agen dalam satu jendela, dan punya aplikasi ponsel. Setiap akun Claude yang Anda tambahkan mendapat folder sendiri, dan memilih akun lain berlaku untuk sesi baru. Orca menampilkan penggunaan setiap akun, dan bisa memindahkan sesi ke akun berikutnya saat kena batas; dokumentasinya menjelaskan hal itu untuk Codex, dan kode sumbernya juga mencakup Claude. Orca mengirim data penggunaan dengan pengenal acak kecuali Anda mematikannya.
- **[T3 Code](https://github.com/pingdotgg/t3code)** mengendalikan Claude Code, Codex, dan agen lain dari desktop, browser, atau ponsel. Untuk akun Claude kedua, Anda membuat folder, login di sana dengan `CLAUDE_CONFIG_DIR`, lalu menambahkannya di pengaturan. Percakapan tetap berada di folder tempat ia dimulai, dan pindah akun otomatis sengaja tidak disediakan. T3 Code mengirim sebagian data penggunaan kecuali Anda mematikannya.
- **[cc-switch](https://github.com/farion1231/cc-switch)** mengganti penyedia dan model yang dipakai Claude Code, Codex, dan alat lain. Dengan beberapa langganan Claude, cc-switch menukar login untuk semua terminal dan editor sekaligus, atau membuka terminal di folder milik satu akun. Aplikasi ini menampilkan sisa kuota langganan, dan memang dirancang untuk tidak mengganti akun saat salah satunya hampir habis.

ccam hanya mengurus akun, di terminal yang sudah Anda pakai: ccam membagikan penyiapan item demi item, melanjutkan percakapan sebagai akun lain, dan memilih akun untuk skrip. Untuk aplikasi yang mewadahi agen Anda, pilih Orca atau T3 Code; untuk sering mengganti penyedia dan model, pilih cc-switch.

## Paradev atau ccam?

Paradev (sebelumnya Superset) adalah workspace, sedangkan ccam adalah launcher. Keduanya bisa memberi setiap akun folder sendiri, menampilkan penggunaan 5 jam dan mingguan setiap akun, membagikan pengaturan, ekstensi, dan server MCP, serta melanjutkan percakapan di akun lain. Perbedaannya:

- **Tempat Anda bekerja.** Urutan akun Paradev berlaku untuk agen yang dimulai lewat Paradev: di aplikasinya, di terminalnya, atau dengan command line-nya. ccam bekerja di terminal mana pun dan di skrip, termasuk di Windows.
- **Saat batas tercapai.** Dengan akun Local, Paradev memulai agen baru di akun pertama dalam urutan Anda yang masih punya sisa kuota, dan chat yang berhenti Anda pindahkan sendiri. Dengan akun Managed, router-nya mencoba akun secara berurutan. ccam memilih berdasarkan sisa kuota setiap akun, menjalankan ulang tugas `claude -p` dengan `--fallback`, dan memindahkan sesi yang berhenti dengan sendirinya jika Anda mengaktifkan `auto_switch` (Linux, macOS).
- **Tempat login disimpan.** Formulir tambah akun di Paradev dimulai dengan **Managed**, yang menyimpan login di router Paradev agar juga berfungsi di workspace cloud. Permintaan Claude Code lalu melewati router itu, menurut [catatan pengembang Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), meskipun FAQ-nya menyatakan bahwa Paradev tidak pernah mem-proxy panggilan model. **Local** menyimpan login di komputer Anda. Dengan ccam, login selalu tetap di komputer Anda, dan permintaan langsung menuju endpoint akun.
- **Berbagi.** Paradev membagikan daftar yang tetap. Di ccam Anda memilih per item dan per akun.
- **Pendaftaran dan telemetri.** Paradev perlu login dan mengirim data penggunaan kecuali Anda mematikannya. ccam tidak punya keduanya.
- **Semua yang ada di sekitar agen.** Worktree, diff, pull request, browser, workspace cloud, dan aplikasi ponsel ada di Paradev dan tidak ada di ccam.

## Cara alat-alat ini dibuat

| Alat | Bahasa | Selama Claude Code berjalan | Menyalin login antartempat | Yang bisa dibagikan antarakun |
| --- | --- | --- | --- | --- |
| ccam | Go, satu biner statis | Secara default tidak ada: ccam menggantikan dirinya dengan `claude` (di Windows, yang tidak memungkinkan hal itu, ccam menunggu Claude Code keluar); jika `relay` atau `auto_switch` aktif, ccam tetap berjalan di samping sesi interaktif, dan dengan `--fallback` serta `ccam agent`, ccam tetap menjadi proses induk | Tidak | Grup: setiap grup menyebutkan item yang dibagikannya dan akun anggotanya; satu akun bisa masuk ke beberapa grup |
| Paradev | TypeScript, aplikasi desktop (Electron) | Aplikasi dan layanan latar belakangnya; akun Managed menambahkan router Paradev | Akun Local: tidak; akun Managed disimpan di router | Daftar tetap dari `~/.claude`: pengaturan, `CLAUDE.md`, ekstensi, server MCP, riwayat |
| claude-swap | Python 3.12+, diinstal dengan uv atau pipx | Tidak ada dengan `cswap run` (di Windows, claude-swap menunggu Claude Code); `cswap auto` dan aplikasi menu bar tetap berjalan | Ya, saat menukar login dan ke dalam folder milik `cswap run` | Dengan `cswap run`: pengaturan, `CLAUDE.md`, skill, perintah, agen, dan aturan sekaligus, tanpa plugin; riwayat bisa dimatikan; server MCP disalin di setiap peluncuran |
| CCS | Node.js 18+ atau Bun | CCS tetap menjadi proses induk; pool menambahkan proxy lokal | Tidak untuk folder akunnya; pool menyimpan login sendiri | Bersama atau lokal per akun, riwayat dalam grup konteks; server MCP disalin |
| clausona | TypeScript, Node.js 20+ | `claude` biasa berjalan lewat fungsi shell; `clausona run` mempertahankan Node sebagai proses induk; ada proses Node di latar belakang setiap kali Claude Code keluar | Tidak, tetapi clausona memperbarui sendiri token akun yang sedang menganggur untuk membaca penggunaannya | Semuanya kecuali file per akun, dari satu akun utama; percakapan opsional; server yang ditambahkan dengan `claude mcp add` tidak dibagikan |
| clauth | Rust | Dengan `clauth start`, clauth tetap menjadi proses induk; aplikasi terminal atau daemon-nya untuk perpindahan otomatis | Ya, saat menukar login | Seluruh `~/.claude`, atau tidak sama sekali |
| CAAM | Go | Tergantung mode; daemon opsional | Ya, dalam mode vault dan shallow | Tergantung mode: satu folder, ekstensi pilihan, atau riwayat bersama dengan pengaturan terpisah |
| cux | Go | Wrapper tetap membungkus `claude` | Ya | Semuanya: satu folder |
| CCSwitcher, Claude Switcher | Aplikasi macOS (Swift, Python) | Aplikasi menu bar | Ya | Semuanya: satu folder |

## Kecepatan dan ukuran

Hanya ccam yang diukur untuk halaman ini. Angka lainnya adalah yang dipublikasikan setiap proyek, dan angka-angka itu mengukur hal yang berbeda, jadi tidak bisa dipakai untuk meranking alat. Ukuran unduhan adalah ukuran rilis terbaru per 2026-12-26.

| Alat | Kecepatan yang dipublikasikan | Unduhan |
| --- | --- | --- |
| ccam | Menambah sekitar 4 ms pada setiap peluncuran | 4 sampai 5 MB |
| Paradev | – | 240 sampai 275 MB |
| claude-swap | – | Paket Python; perlu Python |
| CCS | – | Paket npm; perlu Node.js atau Bun |
| clausona | Sepersepuluh detik atau lebih saat clausona sendiri dimulai; `claude` biasa umumnya dimulai dari skrip yang di-cache tanpa clausona | 1,5 MB; perlu Node.js |
| clauth | – | 21 sampai 30 MB |
| CAAM | Sekitar 50 ms untuk menukar login | 11 sampai 12 MB, terkompresi |
| cux | Sekitar 2 detik untuk memulai ulang Claude Code di akun berikutnya | 6,5 sampai 7 MB |
| CCSwitcher | – | 7,5 MB |
| Claude Switcher | – | 16 MB |

## Keunggulan ccam

### Login tetap di tempat Claude Code menyimpannya

ccam tidak pernah menyalin login Claude dari satu tempat ke tempat lain. Login setiap akun tetap berada di foldernya sendiri, atau di macOS, di item Rantai Kunci (Keychain) milik folder itu, dan yang memperbaruinya adalah Claude Code. Tidak ada salinan tersimpan yang bisa tidak sinkron. `~/.claude` yang sudah ada dan didaftarkan dengan `ccam import` tetap memakai item Rantai Kunci yang dipakai `claude` biasa, jadi akun itu tetap login, dijalankan dengan cara mana pun.

ccam memperbarui token yang kedaluwarsa hanya di dasbor dan dengan `ccam usage --refresh`. Untuk login di Rantai Kunci macOS, ccam menjalankan Claude Code sebentar dan meminta Claude Code memperbarui token. Login lain diperbarui ccam sendiri, kecuali pada `~/.claude` yang diimpor: ccam memegang lock lebih dulu, lalu menolak selama akun itu sedang berjalan, bagaimanapun Claude Code dijalankan (termasuk sesi latar belakang dan daemon-nya), dan selama Claude Code sendiri sedang memperbarui login tersebut. Dengan begitu, ccam tidak pernah mengganti token yang sedang dipakai sesi aktif.

### Secara default, tidak ada yang berjalan di antara Anda dan Claude Code

ccam membaca satu file, memeriksa tautannya, lalu menggantikan dirinya dengan `claude` (`exec`). Secara default, selama Anda bekerja tidak ada proses ccam, wrapper, proxy, atau daemon: input standar, sinyal, dan kode keluar sepenuhnya milik Claude Code, dan permintaannya langsung dikirim ke Anthropic. Windows tidak bisa mengganti sebuah proses, jadi di sana ccam menjalankan Claude Code dengan konsol yang sama dan menunggu kode keluarnya, tanpa melakukan hal lain. Jika `relay = true` atau `auto_switch = true`, ccam tetap berjalan dengan cara yang sama di samping sesi interaktif, agar bisa melanjutkan percakapan di akun lain; permintaan Claude Code tetap langsung dikirim ke Anthropic.

Menjalankan akun dengan cara ini menambah sekitar 4 ms, di bawah 6 ms pada persentil ke-95, dengan memori puncak 12 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) dengan hyperfine, 300 kali percobaan). Di laptop yang sama, memulai interpreter Python saja butuh 13 ms dan Node.js 31 ms, sebelum program apa pun mulai bekerja.

### Grup menentukan apa yang dibagikan

Server MCP, `settings.json`, `CLAUDE.md`, ekstensi (agen, perintah, skill, plugin), dan riwayat percakapan adalah lima item yang terpisah. Grup menyebutkan item yang dibagikannya dan akun anggotanya. Jadi, dua akun kerja bisa berbagi riwayat di grup `work`, sementara akun pribadi tetap menyimpan riwayatnya sendiri, dan ketiganya berbagi server MCP yang sama lewat `default`. `ccam group set work --add memory` memperbarui semua akun di grup itu dalam satu rencana. [Dasbor](/features/dashboard) melakukan hal yang sama dengan kotak centang, dan menampilkan item yang sudah didapat sebuah akun dari grup lain dalam warna abu-abu.

- Server MCP diteruskan dengan `--mcp-config` saat peluncuran, jadi secara default peluncuran tidak pernah menyentuh `.claude.json`, file yang ditulis ulang Claude Code selama berjalan. ccam hanya menulis ke sana pada langkah yang menyebutkannya dengan jelas, dengan memegang lock Claude Code dan menyimpan cadangan: untuk Remote Control setelah bertanya, saat akun keluar dari atau kembali ke berbagi MCP, saat `ccam mcp` mengubah server yang disalin ke sana, saat Anda menyalin server dari `~/.claude`, dan untuk `ccam mcp import`. `ccam mcp add` cukup menambahkan server sekali untuk seluruh grup.
- Item lainnya berupa tautan ke folder grup, jadi perubahan di satu akun langsung terlihat di akun lainnya. Tidak ada yang disalin saat peluncuran.
- Login, `.claude.json`, dan data runtime tidak pernah dibagikan.

### Setiap perubahan ditampilkan dulu dan dicadangkan

`ccam group` dan `ccam migrate` menampilkan rencana dan bertanya dulu sebelum memindahkan apa pun. Jika sebuah file berbeda antara akun dan grupnya, Anda yang memilih: pertahankan milik grup, pakai milik Anda, atau gabungkan JSON-nya. Di dalam folder, salinan grup yang dipertahankan, dan rencananya menyebutkan file yang berbeda. File asli dipindahkan ke `.ccam-backup/<time>/`, akun yang dihapus di-logout dan foldernya masuk ke folder sampah, dan file diganti dengan satu operasi rename, sehingga penulisan yang terputus tetap menyisakan file lama. `--dry-run` menunjukkan apa yang akan dilakukan peluncuran, berbagi, migrasi, pintasan, pembaruan, dan perbaikan. `ccam doctor --fix` memperbaiki tautan dan izin yang rusak.

### Percakapan yang sama di akun berikutnya

`ccam next --auto --continue` menanyakan penggunaan semua akun sekaligus, membuka akun dengan sisa kuota terbanyak, lalu melanjutkan percakapannya. Jika riwayat dibagikan, percakapannya tetap sama; jika tidak, Claude Code menyalinnya ke akun baru (`--resume <file> --fork-session`), dan ccam memberi tahu berapa token yang harus dibaca ulang untuk balasan pertama.

Saat sesi terhenti karena batas, hook plugin ccam menampilkan notifikasi di terminal yang mendukungnya, dan `/ccam:switch` meneruskan percakapan ke akun lain. Secara default, Andalah yang menentukan kapan berpindah. Jika `auto_switch` aktif (Linux, macOS), ccam memindahkan sesi itu sendiri, tetapi hanya setelah Claude Code menghentikannya karena batas, dan hanya ke akun yang sejenis dengan akun yang ditinggalkan: kursi lain dari organisasi yang sama, atau paket pribadi lain ([detail](/features/auto-switch)).

Tidak ada yang memantau penggunaan Anda di latar belakang, dan secara default pilihan berdasarkan penggunaan tetap berada dalam organisasi Team atau Enterprise yang sama, atau di antara paket pribadi, selama ccam mengetahui paket kedua akun, jadi percakapan kantor tidak masuk ke akun pribadi secara tidak sengaja. Dengan `ccam statusline`, status line menyarankan perintah itu begitu sebuah akun mencapai 90%.

Skrip tidak bisa menunggu Anda, jadi `ccam --fallback work -p "…"` yang berpindah akun untuknya: saat akun mencapai batasnya, perintah yang sama dijalankan lagi sebagai akun dengan sisa kuota terbanyak, dan hanya output dari proses yang selesai yang dicetak. Kegagalan yang bukan karena batas penggunaan diteruskan apa adanya. Untuk worker paralel, `ccam pick` memberi setiap worker akun berbeda yang masih punya sisa kuota, dan keduanya keluar dengan kode 75 jika semua akun sudah kehabisan kuota.

### Akun yang tepat di setiap folder

`ccam folder work ~/code/company` membuat setiap peluncuran tanpa nama akun di dalam folder itu memakai `work`, sementara proyek Anda yang lain tetap memakai akun default. Pengaturan ini disimpan di `config.toml` yang sama yang dibaca setiap peluncuran, jadi tidak menambah waktu sedikit pun.

### Satu biner, unduhan yang terverifikasi

ccam adalah biner statis berukuran sekitar 12 MB tanpa runtime yang perlu diinstal, untuk Linux, macOS, dan Windows. Skrip instalasi (`install.sh`, `install.ps1`) dan `ccam update` mencocokkan setiap unduhan dengan checksum SHA-256 rilisnya, dan ccam tidak pernah memperbarui diri tanpa bertanya. ccam tidak punya telemetri: satu-satunya permintaan yang dikirimnya adalah pengecekan penggunaan akun Anda ke Anthropic, secara paralel dengan batas waktu 3 detik dan cache 60 detik, pembaruan token login yang kedaluwarsa di dasbor dan dengan `ccam usage --refresh`, pengecekan rilis baru di GitHub oleh dasbor saat dibuka, dan unduhan yang Anda minta. Dengan `usage_source = "claude"`, pengecekan penggunaan pun dilakukan lewat Claude Code, dan ccam tidak mengirim token apa pun.

## Kelebihan alat lain

- Paradev adalah workspace lengkap: membuat worktree, menampilkan diff dan pull request, menjalankan agen di cloud, dan punya aplikasi ponsel. ccam hanya menjalankan Claude Code.
- claude-swap, clauth, dan CCSwitcher bisa menukar login di bawah sesi yang sedang berjalan sebelum akun mencapai batasnya, dan cux secara default memulai ulang sesi di akun berikutnya. ccam memindahkan proses `-p` dengan `--fallback`, dan hanya memindahkan sendiri sesi interaktif jika `auto_switch` aktif (Linux, macOS), itu pun hanya setelah Claude Code menghentikannya karena batas. Jika tidak, Anda sendiri yang memindahkannya, dibantu notifikasi saat batas tercapai dan `/ccam:switch`.
- Di Windows tanpa Mode Pengembang, ccam bisa membagikan folder tetapi tidak bisa membagikan file tunggal seperti `settings.json` (dalam keadaan ini, `ccam add` yang pertama hanya membagikan server MCP dan ekstensi); claude-swap dan CCS menyalin file seperti itu di sana.
- CCSwitcher, Claude Switcher, claude-swap, dan CCS punya aplikasi menu bar macOS sendiri; menu ccam membutuhkan SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap, dan Claude Switcher juga mengelola Codex dan agen coding lainnya.
- clausona juga bisa menyalakan dan mematikan server MCP per akun (di ccam, hal itu ditentukan oleh grup), menghitung sendiri biaya token lokal (ccam menghitung token dengan `ccam tokens` dan menyerahkan biaya ke [ccusage](https://ccusage.com): `ccam ccusage`), dan menyertakan plugin Claude Code yang menjalankan sekumpulan worker di tmux dan terminal lain.
- CAAM, CCSwitcher, dan Claude Switcher bisa diinstal dengan Homebrew, dan clauth serta CAAM menandatangani checksum rilisnya. ccam juga bisa diinstal dengan Homebrew, dan memeriksa checksum tanpa tanda tangan.

## Mana yang cocok?

Tidak ada alat yang terbaik untuk semua orang. Untuk menjalankan beberapa akun Claude Code dari terminal, kami merekomendasikan ccam, dan kami sendiri yang membuatnya, jadi cocokkan tabel di atas dengan kebutuhan Anda.

- **ccam**: akun berdampingan, satu penyiapan bersama, percakapan yang sama di akun berikutnya dan, secara default, tidak ada apa pun yang berjalan di samping Claude Code. Gratis, tanpa pendaftaran, di Linux, macOS, dan Windows.
- **Paradev**: beberapa jenis agen dalam satu aplikasi desktop, dengan worktree dan code review, di macOS. Gratis untuk pekerjaan lokal; akses jarak jauh, aplikasi ponsel, dan cloud berbayar.
- **claude-swap, clauth, atau CCSwitcher**: sesi yang sedang berjalan yang berpindah akun sebelum batas tercapai. claude-swap dan clauth juga bisa menjalankan akun berdampingan; CCSwitcher adalah aplikasi menu bar macOS dengan satu akun aktif.
- **CCS**: model pihak ketiga dan lokal di samping akun Claude Anda, serta Codex.
- **clausona, clauth, atau CAAM**: akun Codex juga, dikelola dari terminal.
- **[Alias shell biasa](/compare/aliases)**: dua akun tanpa apa pun yang dibagikan.

Boleh tidaknya Anda memakai lebih dari satu akun bergantung pada ketentuan yang berlaku untuk masing-masing akun. Baca ketentuan itu sebelum mulai.

**Kursi Team dan Enterprise.** Pemilihan akun otomatis (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, tombol `n` di dasbor, dan [`auto_switch`](/features/auto-switch) jika Anda mengaktifkannya) juga berpindah antarkursi dalam organisasi Claude Team atau Enterprise yang sama, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.
