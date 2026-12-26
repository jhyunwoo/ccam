---
title: "Memilih akun untuk skrip"
description: "ccam pick mencetak akun dengan sisa kuota terbanyak bagi skrip, memberi worker yang dimulai bersamaan akun berbeda, dan keluar dengan kode 75 jika semua penuh."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` mencetak nama akun dengan sisa kuota terbanyak di antara akun yang sudah login, agar skrip bisa menjalankan Claude Code dengan akun itu. Worker yang dimulai bersamaan masing-masing mendapat akun berbeda selama masih cukup akun yang punya sisa kuota, sehingga sekumpulan pekerjaan `claude -p` tersebar ke akun-akun Anda alih-alih menghabiskan satu akun saja.

## Penggunaan

### Menjalankan pekerjaan di akun yang dipilih

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` hanya mencetak nama akun, jadi `ccam "$(ccam pick)"` menjalankan Claude Code sebagai akun itu. Kode keluarnya: `0` dengan nama akun di output standar, `75` (`EX_TEMPFAIL`) jika tidak ada akun yang punya sisa kuota atau belum ada akun yang login, dan `1` untuk galat lain, misalnya flag yang salah. Periksa kode `75` di skrip, atau biarkan pekerjaan menunggu dengan `--wait` (lihat di bawah).

**Kursi Team dan Enterprise.** Pemilihan akun otomatis (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, tombol `n` di dasbor, dan [`auto_switch`](/features/auto-switch) jika Anda mengaktifkannya) juga berpindah antarkursi dalam organisasi Claude Team atau Enterprise yang sama, dan hal ini bisa melanggar ketentuan Anthropic. Baca [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) dan tanyakan dulu kepada organisasi Anda dan Anthropic sebelum mengandalkannya.

### Menyebar pekerjaan paralel

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Setiap `ccam pick` mengingat pilihannya selama 2 menit, dan pemilihan berikutnya melewati akun itu selama masih ada akun lain yang punya sisa kuota. Karena itu, tiga pekerjaan di atas dimulai di tiga akun yang berbeda jika ada tiga akun yang punya sisa kuota ([Cara kerjanya](#how-it-works)).

### Melihat alasan sebuah akun dipilih

```sh
ccam pick --json
```

`--json` mencetak akun yang dipilih, penggunaan 5 jam dan mingguannya, asal angka-angka itu, dan alasan akun itu dipilih:

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Mengubah cara memilih

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: ikut menghitung jendela mingguan model itu, misalnya `opus`, supaya akun yang jatah Opus-nya sudah habis tidak dipilih untuk pekerjaan Opus.
- `--max-usage <1-100>`: akun yang penggunaannya di bawah angka ini didahulukan. Tanpa opsi ini, yang berlaku adalah `auto_max_usage`, atau 100 jika pengaturan itu pun tidak ada.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` mengambil akun dengan penggunaan mingguan paling sedikit di antara akun yang penggunaan 5 jamnya paling banyak 3 poin di atas yang terendah, `expiring` mengambil akun yang jendela 5 jamnya paling cepat di-reset, `expiring-weekly` mengambil akun yang jendela mingguannya paling cepat di-reset, dan `balance` mengambil akun dengan sisa kuota mingguan per hari terbanyak, dengan akun yang sesi berjalannya lebih sedikit didahulukan. Tanpa opsi ini, yang berlaku adalah `auto_strategy`, atau `headroom` jika pengaturan itu pun tidak ada.
- `--cross-org`: ikut memilih akun dari organisasi lain. Tanpa opsi ini, `cross_org` yang menentukan, dan pengaturan itu nonaktif kecuali Anda mengaktifkannya.

`ccam --dry-run pick` memilih dengan cara yang sama, tetapi tidak mencatat pilihannya, jadi pemilihan berikutnya bisa saja jatuh ke akun yang sama.

### Saat tidak ada akun yang punya sisa kuota

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

Alih-alih keluar dengan kode 75, `--wait` menunggu sampai ada akun yang di-reset, paling lama 5 jam atau selama waktu yang Anda tentukan. Nilainya ditulis setelah `=`: `--wait 30m` ditolak dengan petunjuk `--wait takes its value after '=': --wait=30m`.

Jika akun itu mencapai batasnya di tengah pekerjaan, `--fallback` yang ditulis sebelum nama akun menjalankan ulang pekerjaan itu sebagai akun lain ([Jalankan ulang saat batas tercapai](/features/next#run-again-at-the-limit)).

## Cara kerjanya

1. ccam menyusun daftar akun yang sudah login (akun kunci API dan login Console tidak punya batas, jadi tidak disertakan) di organisasi akun yang akan dijalankan di folder ini (lihat [organisasi](/docs/account-selection#staying-in-one-organization)); folder yang login ke akun Claude yang sama dengan akun itu juga tidak disertakan.
2. ccam mengambil lock (`~/.local/state/ccam/picks.lock`), sehingga pemilihan yang berjalan bersamaan dikerjakan bergantian.
3. ccam mengecek penggunaan semua akun sekaligus, dengan cara yang sama seperti `ccam usage`, memakai cache 60 detik. Jendela yang dilaporkan penuh oleh Claude Code dihitung 100% sampai di-reset ([catatan batas](/features/usage#the-limit-record)), jadi akun yang baru saja mencapai batasnya tidak diikutkan meskipun angka tersimpannya masih menunjukkan sisa kuota.
4. Akun yang dipilih dalam 2 menit terakhir, entah oleh `ccam pick`, oleh `ccam agent`, atau oleh [`auto_switch`](/features/auto-switch) yang memindahkan sesi ke sana (`~/.local/state/ccam/picks/<name>`; pilihan dengan stempel waktu di masa depan tidak dihitung), disisihkan lebih dulu, lalu [aturan pemilihan](/docs/account-selection#choosing-by-usage) `ccam next --auto` memilih di antara sisanya: akun di bawah `auto_max_usage` didahulukan, pilihan mengikuti strategi, dan akun di 100% tidak pernah dipilih. Jika langkah ini melewati akun yang sebenarnya akan dipilih aturan itu, `reason` di `--json` menyebutkannya: `30% of its 5 hours used; work was picked a moment ago`.
5. Jika semua akun yang punya sisa kuota baru saja dipilih, worker berikutnya diarahkan ke tempat yang sisa kuotanya paling banyak untuk tiap worker: ccam membagi sisa kuota akun (sampai `auto_max_usage`) dengan jumlah worker yang dikirim ke sana dalam 2 menit terakhir, termasuk yang baru. Dengan sisa kuota 80, 80, dan 40 poin, sepuluh worker terbagi menjadi 4, 4, dan 2.
6. Pilihan dicatat dan lock dilepas, lalu nama akun dicetak.

Rentang 2 menit ini penting karena penggunaan dari pekerjaan baru butuh waktu untuk muncul di angka: tanpa rentang itu, lima worker yang dimulai bersamaan akan sama-sama melihat akun yang sama sebagai akun dengan sisa kuota terbanyak.

## Keamanan dan kasus khusus

- `ccam pick` hanya membaca penggunaan dan menulis waktu pemilihan; perintah ini tidak pernah memperbarui atau membaca token melebihi apa yang dilakukan `ccam usage`.
- Pemilihan tidak memesan akun. Dua skrip tetap bisa dimulai di akun yang sama setelah 2 menit; pakai `--fallback` untuk memulihkan pekerjaan saat akun itu mencapai batasnya.
- Menunggu dengan `--wait` tidak memegang lock, jadi pemilihan lain tetap berjalan selama itu.
- `ccam pick` tidak sekadar mengembalikan akun folder yang ditetapkan dengan [`ccam folder`](/features/folder): perintah ini memilih menurut penggunaan, dan memakai akun folder hanya untuk mengetahui organisasi mana yang harus dipertahankan.

## Terkait

- [Cara ccam memilih akun](/docs/account-selection)
- [Jalankan ulang saat batas tercapai](/features/next#run-again-at-the-limit)
- [Subagen di akun lain](/features/agent)
- [Penggunaan semua akun](/features/usage)
- [Akun kunci API](/features/api)
