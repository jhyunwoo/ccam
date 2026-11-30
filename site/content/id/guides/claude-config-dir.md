---
title: "Memahami CLAUDE_CONFIG_DIR"
description: "Fungsi CLAUDE_CONFIG_DIR di Claude Code, apa saja isi foldernya, tempat macOS menyimpan login, dan file mana yang bisa dibagikan antarakun."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` memberi tahu Claude Code folder mana yang dipakai sebagai pengganti `~/.claude`. Semua yang khusus untuk satu akun ada di sana: login, pengaturan, server MCP, plugin, dan riwayat percakapan. Arahkan variabel ini ke folder yang berbeda, dan setiap akun pun terpisah.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## Apakah CLAUDE_CONFIG_DIR didukung secara resmi?

Ya. Claude Code mencantumkannya dalam daftar [variabel lingkungan](https://code.claude.com/docs/en/env-vars) sebagai cara mengganti folder konfigurasi, yang "berguna untuk menjalankan beberapa akun secara berdampingan". [Panduan autentikasinya](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) juga memakainya untuk login dengan beberapa akun. Anda bisa menetapkannya di shell atau di pengaturan pengguna, tetapi tidak di pengaturan proyek.

## Apa saja isi folder itu?

Diperiksa dengan Claude Code 2.1.309:

| Path | Isi | Bisa dibagikan |
| --- | --- | --- |
| `.credentials.json` | Token login (Linux, Windows), token OAuth MCP | Tidak |
| `.claude.json` | Detail akun, server MCP pengguna, status per proyek | Tidak (server MCP dibagikan dengan cara lain) |
| `settings.json` | Izin, hook, model, status line, plugin | Ya |
| `CLAUDE.md` | Instruksi global | Ya |
| `agents/`, `commands/`, `skills/`, `plugins/` | Ekstensi | Ya |
| `projects/` | Percakapan dalam bentuk file `.jsonl`, memori per proyek | Ya |
| `history.jsonl` | Riwayat prompt | Ya |
| `sessions/`, `shell-snapshots/`, `cache/`, dan lainnya | Data runtime | Tidak |

## Apa yang sering membingungkan?

**Tanpa `CLAUDE_CONFIG_DIR`, `.claude.json` tidak berada di dalam `~/.claude`.** Dalam kondisi itu, Claude Code menyimpannya di `~/.claude.json`, di samping folder tersebut. Begitu Anda mulai memakai `CLAUDE_CONFIG_DIR=~/.claude`, Claude Code mencari `~/.claude/.claude.json` dan tidak menemukan akun Anda. `ccam import` mengatasinya dengan menautkan keduanya. Jika `~/.claude` sudah punya `.claude.json` sendiri, sisa dari saat Anda pernah menjalankan Claude Code dengan `CLAUDE_CONFIG_DIR=~/.claude`, ccam membiarkan kedua file itu dan memberitahukannya, karena hanya Anda yang tahu mana yang benar.

**Di macOS, login disimpan di Rantai Kunci (Keychain), bukan di folder.** Claude Code menyimpannya dengan nama `Claude Code-credentials`. Jika `CLAUDE_CONFIG_DIR` ditetapkan, nama itu juga diakhiri dengan `-` dan 8 digit heksadesimal pertama dari hash SHA-256 path folder. Nama akun item Rantai Kunci itu adalah `$USER`. Karena itu, setiap folder mendapat entri Rantai Kunci sendiri, dan folder yang dipindahkan atau diganti namanya kehilangan login-nya. Itulah sebabnya `ccam rename` tidak mengubah nama folder di macOS. Jika Rantai Kunci menolak penyimpanan, Claude Code beralih ke `.credentials.json` di dalam folder, seperti yang dijelaskan [dokumentasinya](https://code.claude.com/docs/en/authentication#credential-management).

**Tidak semua login tersimpan di folder.** Login Claude Console tanpa kunci API disimpan di luar folder, sehingga folder terpisah tidak bisa memisahkan dua login semacam itu. Login claude.ai dan kunci API disimpan per folder.

## Di mana folder itu di Windows?

Secara default, foldernya `%USERPROFILE%\.claude`. Login disimpan di `.credentials.json` di dalamnya, atau di Manajer Kredensial Windows (Credential Manager) jika Claude Code diatur untuk memakainya, dengan nama yang diturunkan dari path folder seperti di macOS. Untuk setiap akun tambahan, tetapkan `CLAUDE_CONFIG_DIR` ke folder lain, sama seperti di Linux dan macOS.

## Bisakah beberapa folder berbagi file?

Bisa, dengan tautan simbolik: Claude Code membaca dan menulis melalui `settings.json` atau folder `projects/` yang ditautkan, dan tautannya tetap utuh. Pengecualiannya adalah server MCP, karena server MCP tersimpan di `.claude.json` bersama login. Teruskan server MCP lewat `--mcp-config`.

Aturan-aturan inilah yang menjadi dasar cara kerja ccam. Lihat [berbagi antarakun](/features/share) untuk cara ccam menautkan folder, dan [panduan memakai beberapa akun](/guides/multiple-claude-code-accounts) untuk gambaran besarnya.
