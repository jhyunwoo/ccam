---
title: "Perpindahan akun otomatis"
description: "Jika auto_switch aktif, ccam memindahkan sesi Claude Code yang terhenti karena batas penggunaan ke akun lain yang punya sisa kuota, lalu melanjutkan percakapan."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Dengan `auto_switch = true` (Linux dan macOS), ccam memindahkan sesi ke akun lain dengan sendirinya saat Claude Code menghentikan sesi itu karena batas penggunaan, dan percakapan berlanjut di sana tanpa perlu perintah dari Anda. Fitur ini nonaktif secara default dan masih eksperimental, dan mengaktifkannya bisa melanggar ketentuan paket Anda ([di bawah](#anthropic-s-terms)). Tanpa fitur ini, Anda berpindah sendiri dengan `ccam next --continue` atau `/ccam:switch` ([Melanjutkan saat batas tercapai](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Kursi Team dan Enterprise.** Pada kursi Team dan Enterprise, `auto_switch` memindahkan pekerjaan Anda ke kursi lain di organisasi yang sama, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.

## Cara mengaktifkan

1. Aktifkan [plugin ccam](/docs/install#claude-code-plugin) di setiap akun, dan pakai Claude Code 2.1.214 atau yang lebih baru, yang meneruskan ID prosesnya ke hook plugin (`CLAUDE_PID`).
2. Di [dasbor](/features/dashboard), buka tab Settings, pilih `auto_switch`, tekan `Enter`, lalu konfirmasi; atau tambahkan sendiri pengaturan ini di bagian atas `config.toml`, di atas `[[group]]`, `[[profile]]`, atau `[[folder]]` yang pertama:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Mulai sesi baru lewat ccam: `ccam <name>`, pintasan, atau dasbor. `auto_switch` mengaktifkan [relay](/features/next#relay), sehingga ccam tetap berjalan di samping setiap sesi interaktif alih-alih menggantikan dirinya dengan Claude Code. Konsekuensinya, ada satu proses ccam yang menunggu untuk setiap sesi.
4. Jalankan `ccam doctor`. Selama `auto_switch` aktif, perintah ini memperingatkan tentang akun tanpa plugin ccam dan tentang versi Claude Code yang lebih lama dari 2.1.214, dan untuk kursi, perintah ini mengulangi aturan kursi dari Anthropic ([pemeriksaan](/features/doctor)).

Di Windows, pengaturan ini diabaikan, dan `ccam doctor` memberitahukannya. Di sana, dengan `relay = true`, `/ccam:switch` dan `/exit` tetap memindahkan percakapan ke akun lain.

## Yang terjadi saat batas tercapai

1. Claude Code menghentikan sebuah giliran karena batas penggunaan. Hook plugin memilih akun lain yang punya sisa kuota dan mengakhiri Claude Code.
2. ccam, yang berjalan di samping sesi, menampilkan notifikasi desktop di terminal yang mendukungnya, misalnya `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam mencetak baris pertama dari contoh di atas dan menjalankan `ccam next --continue` untuk sesi itu sebagai akun yang dipilih. Perintah itu mencetak dua baris lainnya dan menjalankan Claude Code dengan opsi, mode izin, tingkat effort, dan agen sesi itu, seperti yang dilakukan relay.
4. Sesi baru dimulai dengan pesan tetap, satu-satunya pesan yang dikirim perpindahan atas nama Anda (perpindahan setelah `/ccam:switch` tidak mengirim apa pun):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Jika yang mencapai batas adalah subagen, pesannya diganti dengan yang ini, karena subagen, workflow, dan perintah latar belakang ikut berhenti bersama sesi lama:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Jika akun baru juga mencapai batasnya, hal yang sama terjadi di sana. Catatan batas mencegah rantai perpindahan kembali ke sebuah akun sebelum akun itu di-reset, jadi jika semua akun penuh, sesi tetap di akun terakhir.

Untuk menghentikan perpindahan yang sudah dimulai, tekan Ctrl+C saat Claude Code sedang ditutup: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Kapan ccam memindahkan sesi

ccam hanya memindahkan sesi jika semua syarat berikut terpenuhi:

1. ccam memulai sesi itu di terminal, tanpa [`--no-auto-switch`](#keep-one-session-on-its-account), dan tetap berjalan di sampingnya. Syarat ini terpenuhi untuk sesi interaktif yang Anda mulai setelah mengaktifkan `auto_switch`. Sesi yang dimulai sebelumnya, atau di bawah ccam versi lama, mendapat notifikasi yang diakhiri dengan ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` Sesi tanpa pengawasan (proses `-p` dan sesi latar belakang), `claude remote-control`, dan Claude Code yang dijalankan tanpa ccam tidak pernah dipindahkan.
2. Akun itu mengaktifkan plugin ccam dan menjalankan Claude Code 2.1.214 atau yang lebih baru.
3. Claude Code menulis permintaan yang ditolak ke percakapan, beserta waktu reset-nya, untuk batas 5 jam, mingguan, Opus, Sonnet, atau Fable akun itu.
   - Saat model Fable sudah menghabiskan jatah mingguannya, Claude Code menampilkan `You've hit your Fable limit` atau `You're out of usage credits`, dan permintaan yang ditolak menyebut jendela mingguan Fable. Itulah batas Fable, dan akun berikutnya harus punya sisa kuota di jendela mingguan Fable miliknya sendiri.
   - Batas pengeluaran, kredit penggunaan yang habis pada permintaan lain, penghentian yang ditetapkan organisasi, pembatasan dari server, dan batas laju kunci API tidak pernah memindahkan sesi.
   - Batas yang dicapai subagen atau agen workflow ikut dihitung, bahkan saat percakapan utama hanya menunggunya. Jika itu batas mingguan Opus, Sonnet, atau Fable, sesi hanya dipindahkan jika percakapan itu sendiri berjalan dengan model tersebut.
4. ccam mengetahui paket akun itu, dari `.claude.json`-nya atau dari apa yang dicatat `ccam login`. Jika tidak, notifikasi diakhiri dengan `ccam does not know personal's plan, so auto_switch leaves this session.`
5. Sesi tidak terhubung ke Remote Control. Sebagai akun lain, sesi itu tidak akan tersambung kembali ke aplikasi yang Anda pakai untuk mengendalikannya, jadi sesi itu tetap di tempat, dan notifikasi memberitahukannya.
6. Batasnya di-reset lebih dari 15 menit dari sekarang. Jika waktu tunggunya lebih singkat, ccam menyerahkan sesi itu kepada Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Anda belum mengetik prompt sejak batas tercapai.
8. Ada akun lain yang punya sisa kuota ([di bawah](#which-account-it-moves-to)).

## Akun tujuan perpindahan

ccam memilih seperti [`ccam next --auto`](/docs/account-selection#choosing-by-usage), dengan `auto_max_usage`, `auto_strategy`, dan model percakapan, di antara akun yang sejenis dengan akun yang Anda tinggalkan: kursi lain di organisasi Team atau Enterprise yang sama, atau paket pribadi lain (Pro atau Max). `cross_org` dan `--cross-org` tidak berlaku di sini. Akun tujuan juga harus punya login yang bisa diperbarui Claude Code, punya paket yang dikenali ccam, tidak mengaktifkan kredit penggunaan, sudah memercayai folder ini di Claude Code, dan, jika percakapan berjalan sebagai agen, berbagi agen itu. [Cara ccam memilih akun](/docs/account-selection#when-auto-switch-chooses) mencantumkan semua syaratnya.

Jendela yang punya [catatan batas](/features/usage#the-limit-record) dihitung penuh, dan akun yang menjadi tujuan perpindahan sesi lain dalam 2 menit terakhir ditaruh di belakang akun lainnya.

## Saat tidak ada yang dipindahkan

Jika tidak ada akun lain yang punya sisa kuota, tidak ada yang dipindahkan: Claude Code menangani batas itu seperti biasa, dengan menunggu di dalam sesi atau menawarkan pilihannya. Notifikasi menyebutkan akun mana yang paling dulu punya sisa kuota lagi, misalnya `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Untuk kursi, notifikasinya berbunyi `None of your other accounts in Acme has room now`.

Jika syarat terakhir untuk akun tujuan menyingkirkan semua akun yang punya sisa kuota, notifikasi menyebutkan akun dan alasannya:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Hook mengetahui bahwa percakapan berjalan sebagai agen dari pengaturan `agent`, atau dari baris berisi nama agen yang ditulis Claude Code ke percakapan sesekali dan saat sesi berakhir. Jika sejauh ini hanya `--agent` sesi itu yang menyebutkannya, dan akun yang dipilih tidak berbagi agen, `ccam next --continue` tidak menjalankan apa pun dan menyimpan catatannya, lalu notifikasi desktop kedua berbunyi ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Pesan galat di error standar menambahkan: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Menahan satu sesi di akunnya

Perpindahan memulai ulang Claude Code, dan agen serta workflow yang sedang berjalan saat itu berhenti. Untuk pekerjaan yang harus tetap dalam satu sesi di satu akun, misalnya pemindaian keamanan yang panjang, mulai sesinya dengan `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Opsi ini diletakkan sebelum nama akun, jadi perintah pintasan seperti `ccwork` tidak bisa menerimanya; pakai `ccam --no-auto-switch work` sebagai gantinya. Opsi ini hanya berlaku untuk sesi itu: `auto_switch` tetap aktif untuk sesi lainnya. Anda tidak bisa menambahkannya ke sesi yang sudah berjalan: ketik `/exit`, lalu lanjutkan percakapan dengan perintah kedua.

Saat batas penggunaan tercapai, sesi tetap di tempatnya, dan notifikasi memberitahukannya: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Claude Code lalu menangani batas itu sendiri; mulai versi 2.1.234, ia menunggu di dalam sesi dan melanjutkan setelah reset batas 5 jam, kecuali jika sesi terhubung ke Remote Control: dalam hal itu, kirim prompt setelah reset. ccam mencatat batas itu seperti biasa, jadi pilihan otomatis melewati akun tersebut sampai saat itu.

Anda tetap bisa memindahkan percakapan sendiri dengan `/ccam:switch` atau `ccam next --continue`. Setelah `/ccam:switch`, relay memulai sesi di akun baru dengan `--no-auto-switch` juga; `ccam next --continue` memulainya tanpa opsi itu. `--no-auto-switch` dan `--fallback` tidak bisa dipakai bersamaan.

## Biaya sebuah perpindahan

- Claude Code dimulai ulang, dan ini memakan waktu beberapa detik.
- Shell latar belakang, server pengembangan, dan agen yang dimulai Claude ikut berhenti bersama sesi lama.
- Akun baru membaca seluruh percakapan lagi pada balasan pertamanya, seperti dengan [`ccam next --continue`](/features/next#continue), dan ccam menyebutkan seberapa besar percakapannya. Perpindahan tidak pernah memakai [`--brief`](/features/next#brief).

## Yang tidak pernah dilakukan

`auto_switch` tidak pernah berpindah sebelum Claude Code melaporkan batas, tidak pernah memantau penggunaan Anda di latar belakang, dan tidak pernah menyalin, memperbarui, atau meneruskan login.

## Ketentuan Anthropic

Pada kursi Team dan Enterprise, `auto_switch` memindahkan pekerjaan Anda ke kursi lain di organisasi yang sama. Pusat bantuan Anthropic menyatakan "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (setiap kursi pada paket Team diberikan kepada satu orang tertentu, dan hanya orang itu yang boleh memakainya) dan "Users can't route their work through another user's account to use that user's remaining usage" (pengguna tidak boleh menyalurkan pekerjaannya lewat akun pengguna lain untuk memakai sisa penggunaan pengguna itu) ([paket Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); begitu pula untuk [paket Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

Untuk paket pribadi (Pro, Max), ketentuan Anthropic tidak menyebutkan apakah akun-akun Anda sendiri boleh saling mengambil alih secara otomatis saat batas tercapai. [Ketentuan Konsumen](https://www.anthropic.com/legal/consumer-terms) melarang mengakses Layanan "through automated or non-human means, whether through a bot, script, or otherwise" (melalui cara otomatis atau non-manusia, baik lewat bot, skrip, maupun cara lain) kecuali Anthropic secara tegas mengizinkannya, dan setiap perpindahan mengirim salah satu pesan tetap tadi atas nama Anda. [Kebijakan Penggunaan](https://www.anthropic.com/legal/aup), yang berlaku sejak 12 November 2026, mencantumkan "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (dengan sengaja melewati atau mengganggu kemampuan, pembatasan, atau pengaman yang ditetapkan dalam produk kami) di antara hal-hal yang dilarangnya.

ccam tidak mengklaim bahwa `auto_switch` mematuhi ketentuan-ketentuan ini. Keputusan untuk mengaktifkannya ada di tangan Anda, begitu pula risikonya: Anthropic dapat menangguhkan akun, atau akses organisasi Team atau Enterprise, jika menilai ketentuannya dilanggar.

## Terkait

- [Melanjutkan saat batas tercapai](/features/next)
- [Cara ccam memilih akun](/docs/account-selection)
- [Penggunaan semua akun](/features/usage)
- [Memeriksa dan memperbaiki](/features/doctor)
