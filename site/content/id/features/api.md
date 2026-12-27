---
title: "Akun kunci API"
description: "ccam add --api menambahkan akun kunci API untuk API Anthropic atau gateway; kunci dibaca saat peluncuran dari variabel atau perintah, tidak pernah disimpan."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Akun kunci API menjalankan Claude Code dengan kunci API, bukan dengan login langganan Claude. Kuncinya bisa untuk API Anthropic atau untuk endpoint apa pun yang memakai format Messages yang sama, seperti gateway LiteLLM atau OpenRouter. ccam tidak menyimpan kunci itu. ccam membacanya setiap kali akun dijalankan, dari variabel lingkungan atau dari perintah seperti pengelola kata sandi, dan hanya menyerahkannya ke proses Claude Code tersebut.

## Penggunaan

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

Akun kunci API bergabung ke grup seperti akun lain (secara default ke grup `default`, yang membagikan pengaturan, `CLAUDE.md`, ekstensi, dan server MCP), dan bisa dipakai dengan pintasan, `ccam folder`, dan `ccam ext`.

## Opsi

| Opsi | Fungsinya | Default |
| --- | --- | --- |
| `--api` | Menambahkan akun kunci API alih-alih login | nonaktif |
| `--key-from env:NAME` | Membaca kunci dari variabel lingkungan `NAME` | |
| `--key-from command:COMMAND` | Menjalankan `COMMAND` (dengan `sh -c`, atau di Windows persis seperti diketik di dalam `cmd /d /s /c "…"`, dengan tanda kutip dipertahankan) dan memakai baris pertama yang dicetaknya | |
| `--base-url <url>` | Endpoint (`ANTHROPIC_BASE_URL`) | API Anthropic |
| `--auth api-key\|bearer` | Mengirim kunci sebagai `ANTHROPIC_API_KEY` (`x-api-key`) atau sebagai `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, yang biasanya diminta gateway) | `api-key` |
| `--model <model>` | Model (`ANTHROPIC_MODEL`) | default Claude Code |

Pengaturan ini disimpan di `config.toml`:

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## Cara kerjanya

Di setiap peluncuran akun ini, setelah pemeriksaan biasa dan sebelum Claude Code dimulai:

1. ccam membaca kunci: `env:` dari lingkungan, `command:` dengan menjalankan perintah itu dengan batas waktu 30 detik. Perintah boleh meminta kata sandi di terminal; output galatnya juga dikirim ke terminal. Kunci yang kosong menghentikan peluncuran dengan pesan yang menyebutkan dari mana kunci itu seharusnya didapat.
2. ccam menghapus setiap variabel warisan yang menentukan cara Claude Code login atau penyedia yang dipakainya:
   - kunci dan token: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - sakelar penyedia: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Kunci yang Anda atur di shell untuk keperluan lain tidak bisa sampai ke akun ini, dan login langganan tidak bisa mengalahkan kunci akun ini.
3. ccam mengatur `ANTHROPIC_BASE_URL` dan `ANTHROPIC_MODEL` jika ditentukan, dan memasang kunci sebagai `ANTHROPIC_API_KEY` atau `ANTHROPIC_AUTH_TOKEN`.

Akun dengan login langganan tetap memakai lingkungan yang diwarisinya, seperti sebelumnya. Dalam sesi interaktif, Claude Code mungkin bertanya sekali apakah kunci yang ditemukannya di lingkungan boleh dipakai.

## Akun setup-token

`claude setup-token` mencetak token berumur panjang untuk langganan Claude, untuk komputer yang tidak bisa login lewat browser. ccam bisa menjalankan akun dengan token seperti itu:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Seperti kunci API, token ini tidak disimpan ccam. ccam membacanya setiap kali akun dijalankan dan meneruskannya ke Claude Code akun itu sebagai `CLAUDE_CODE_OAUTH_TOKEN`, setelah menghapus variabel warisan yang sama.

- Endpoint penggunaan tidak menjawab token seperti ini. `ccam usage` menampilkan apa yang dilaporkan Claude Code di status line atau saat batas tercapai, dan `usage not known yet` sebelum itu.
- Pilihan otomatis hanya mengambil akun ini jika penggunaan 5 jamnya diketahui, dan hanya dengan `--cross-org` atau `cross_org = true`, karena ccam tidak bisa mengetahui langganan siapa yang dipakai token itu. `auto_switch` tidak pernah memindahkan sesi ke atau dari akun ini.

## Keamanan dan kasus khusus

- Kunci tidak pernah ditulis ke `config.toml`, cache, atau log, dan `ccam --dry-run gw` tidak membacanya: dry run tidak menjalankan sumber `command:`. Sebagai gantinya, dry run menampilkan endpoint, model, dan asal kunci:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Variabel warisan yang dihapus peluncuran ditampilkan sebagai `env -u <name>` di awal. Jika sumbernya `env:` dan variabelnya kosong, dry run gagal seperti peluncuran sungguhan.
- `ccam add --api` langsung memeriksa sumber `env:` dan memperingatkan jika variabelnya kosong; sumber `command:` baru dijalankan saat peluncuran.
- `ccam login` dan `ccam logout` menolak akun kunci API, karena akun seperti ini tidak punya login. `ccam doctor` menampilkan endpoint dan sumber kuncinya, dan memperingatkan jika variabel `env:` kosong.
- `ccam usage` menampilkan `no limits (API)` untuk akun ini. `ccam next --auto`, `--fallback`, dan `ccam pick` hanya memilih di antara akun langganan, karena kunci API tidak punya batas 5 jam atau batas mingguan untuk dibandingkan.
- `settings.json` bersama yang berisi blok `env` atau `apiKeyHelper` berlaku untuk setiap akun di grup, termasuk akun kunci API. Jangan taruh pengaturan penyedia di pengaturan bersama, atau masukkan akun kunci API ke grup tanpa `settings`.
- Kunci atau token tetap bersama akunnya: saat Anda menjalankan akun lain dari dalam sesi akun ini, ccam tidak meneruskannya.

## Terkait

- [Menambahkan akun](/features/accounts)
- [Berpindah akun](/features/launch)
- [Referensi perintah](/docs/commands)
