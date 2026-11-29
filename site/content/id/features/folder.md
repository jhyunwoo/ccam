---
title: "Akun per folder"
description: "ccam folder membuat sebuah folder dan semua subfoldernya memakai satu akun saat Claude Code dijalankan tanpa nama akun, misalnya work untuk kode kantor Anda."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` menetapkan akun untuk sebuah folder, misalnya `work` untuk kode kantor Anda. Setelah `ccam folder work ~/code/company`, setiap peluncuran tanpa nama akun di `~/code/company` atau subfoldernya menjalankan Claude Code sebagai `work`. Di luar folder itu, akun default tetap dijalankan seperti biasa. Jika Anda menyebut nama akun, dengan `ccam personal` atau pintasan seperti `ccpersonal`, akun itulah yang selalu dijalankan.

## Penggunaan

### Menetapkan akun untuk folder

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` menjadikan `work` akun untuk `~/code/company` dan setiap folder di bawahnya. Sebutkan akun dengan nama atau nomornya, dan folder dengan path relatif atau absolut; tanpa folder, seperti di baris kedua, ccam memakai folder saat ini. ccam menyimpan path asli folder itu, setelah semua tautan simboliknya diikuti, dan jika folder yang sama ditetapkan lagi, akunnya diganti. Dengan `--dry-run`, ccam menampilkan perubahan tanpa menyimpannya.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Melihat daftar folder

```sh
ccam folder
```

Tanpa argumen, `ccam folder` menampilkan daftar folder yang punya akun, lalu akun yang akan dipakai peluncuran di folder saat ini, beserta alasannya:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Menghapus akun dari folder

```sh
ccam folder --remove ~/code/company
```

`--remove` menghapus entri yang persis untuk folder itu, atau untuk folder saat ini jika Anda tidak menyebut folder. Di subfolder yang hanya mewarisi akunnya dari folder induk, ccam menyebutkan folder induk itu dan tidak menghapus apa pun.

### Menjalankan Claude Code di folder itu

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

Di dalam `~/code/company`, perintah ini berjalan sebagai `work`. Peluncuran berikut memakai akun folder:

- `ccam -p "…"` dan peluncuran lain yang argumen pertamanya berupa opsi untuk Claude Code
- `ccam run` tanpa nama, dan `ccam --dry-run`
- `ccam --fallback -p "…"` untuk percobaan pertamanya
- dasbor (`ccam` saja), yang terbuka dengan kursor di akun folder, bahkan jika Anda sampai ke folder itu lewat tautan simbolik

## Cara kerjanya

Setiap folder disimpan sebagai satu entri `[[folder]]` di `~/.config/ccam/config.toml`, file yang memang dibaca di setiap peluncuran:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` mengubah folder menjadi path absolut, dengan semua tautan simbolik diikuti, lalu menyimpannya. Menetapkan folder yang sama lagi mengganti akunnya.
2. Peluncuran tanpa nama melihat entri folder. Jika tidak ada entri sama sekali, akun default langsung dipakai.
3. Jika ada, direktori kerja dibandingkan dengan setiap `path` sebagai string: yang cocok hanya folder itu sendiri atau folder di bawahnya, tidak pernah folder yang sekadar diawali huruf yang sama (`/code/company` tidak mencakup `/code/companyx`). Entri terdalam yang menang, jadi `~/code` bisa memakai `personal` sementara `~/code/company` memakai `work`.
4. Hanya jika direktori kerja, apa adanya, tidak cocok dengan entri mana pun, ccam mengikuti tautan simboliknya dan membandingkan sekali lagi.
5. Di Windows dan macOS, perbandingan ini tidak membedakan huruf besar dan kecil, seperti sistem file keduanya pada umumnya.

Tidak ada file lain selain `config.toml` yang dibaca, jadi peluncuran di dalam folder tidak menambah waktu yang terukur (4,0 ms dengan maupun tanpa entri, `hyperfine`, 300 kali percobaan).

## Keamanan dan kasus khusus

- `ccam rename` memindahkan entri folder ke nama baru, dan `ccam remove` menghapus entri milik akun yang dihapus.
- Entri yang akunnya sudah tidak ada menghentikan peluncuran tanpa nama di folder itu: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` melaporkan entri seperti ini, juga entri yang foldernya sudah hilang.
- `ccam next` memilih secara bergiliran atau menurut penggunaan, dan tidak melihat folder.

## Terkait

- [Berpindah akun](/features/launch)
- [Perintah pintasan](/features/shortcuts)
- [Menambahkan akun](/features/accounts)
- [Referensi perintah](/docs/commands)
