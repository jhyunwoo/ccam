---
title: "Beberapa akun Claude Code di VS Code"
description: "Beri setiap folder akun Claude sendiri di ekstensi Claude Code untuk VS Code, dengan satu profil VS Code per akun ccam. Lihat yang bisa dan tidak bisa dipakai."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

Ekstensi Claude Code untuk VS Code memakai `~/.claude`, akun apa pun yang ada di ccam. Dengan satu profil VS Code per akun, setiap folder terbuka dengan akunnya sendiri:

- Dua jendela bisa menjalankan dua akun secara bersamaan.
- VS Code mengingat profil setiap folder, juga setelah dimulai ulang.
- Ekstensi memakai login yang sudah ada di ccam. Anda tidak perlu login lagi.

Di terminal terintegrasi VS Code, semua ini tidak diperlukan: `ccam work` berjalan di sana seperti di terminal mana pun.

## Menyiapkannya

Lakukan ini sekali per akun. Contoh ini memakai akun `work` dan folder `~/code/company`.

**1. Cari folder akun.** `ccam list --json` menampilkannya sebagai `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Buat profil VS Code.** Buka Command Palette, jalankan **Profiles: New Profile…**, beri nama `work`, dan salin dari profil Default supaya ekstensi dan pengaturan Anda ikut terbawa.

**3. Arahkan profil ke akun.** Di jendela yang memakai profil baru itu, jalankan **Preferences: Open User Settings (JSON)**, lalu tambahkan ini dengan path dari langkah 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Tulis path lengkapnya: ekstensi mengabaikan `~` dan path relatif. Di Windows, tulis setiap garis miring terbalik dua kali: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Buka folder dengan profil itu.**

```sh
code --profile work ~/code/company
```

Anda hanya perlu `--profile` pada kali pertama. Setelah itu VS Code membuka folder tersebut dengan profil `work`, bagaimanapun cara Anda membukanya.

**5. Periksa akunnya.** Di panel Claude Code, ketik `/`, lalu pilih **Status**. Di situ tampil akun yang sedang Anda pakai untuk login.

## Yang bisa dipakai di sana

| | Di VS Code |
| --- | --- |
| Login | Milik akun itu sendiri, sama seperti `ccam work` |
| Pengaturan, `CLAUDE.md`, skill, plugin, dan riwayat percakapan bersama | Ya, semuanya ditautkan ke folder akun ([berbagi](/features/share)) |
| Server MCP bersama | Hanya setelah ccam menyalinnya ke `.claude.json` akun, lihat di bawah |
| Memindahkan percakapan ke akun lain | Tidak. Sejak versi 2.1.347, ekstensi [menolak](https://github.com/anthropics/claude-code/issues/117760) melanjutkan percakapan dengan login lain dan menawarkan salinan |
| `auto_switch`, `relay`, `ccam folder` | Tidak, semuanya bekerja saat ccam yang menjalankan Claude Code |
| [Akun kunci API](/features/api) | Tidak, ccam meneruskan pengaturannya saat menjalankan Claude Code |

**Server MCP.** Biasanya ccam meneruskan server bersama saat menjalankan Claude Code, sedangkan di sini VS Code yang menjalankannya. Tulis `mcp_strategy = "sync"` di bagian atas `~/.config/ccam/config.toml`, lalu tutup jendela VS Code dan sesi akun itu, karena ccam tidak menulis ke akun yang sedang dipakai. Kemudian jalankan `ccam work` sekali: ccam menyalin server bersama ke `.claude.json` akun. Lakukan hal yang sama setelah Anda mengubah server bersama.

## Yang perlu dihindari

- **Switch account di ekstensi.** Pilihan ini membuat folder akun itu sendiri login ke akun lain, jadi `ccam work` juga memakai akun tersebut. Sebagai gantinya, buka folder dengan profil lain.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Cara ini tampak berhasil. Namun, setiap folder yang Anda buka kemudian di VS Code yang sama juga mendapat akun itu, dan setelah dimulai ulang akun itu tidak lagi dipakai.
- **`claudeCode.claudeProcessWrapper`.** Dengan wrapper, sesi dimulai dalam mode izin default, dan ekstensi tidak bisa lagi menghapus sesi atau membaca terminal.
- **`.vscode/settings.json` milik proyek.** VS Code mengabaikan `claudeCode.environmentVariables` di sana.

Diperiksa dengan VS Code 1.151 dan ekstensi Claude Code 2.1.358 di macOS.
