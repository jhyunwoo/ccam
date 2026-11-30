---
title: "ccam'i güncelleme"
description: "ccam update, SHA-256 denetiminden sonra ccam'i GitHub'daki en son sürümle değiştirir; --check yalnızca bildirir, --version belirli bir sürüm etiketini kurar."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` GitHub'dan bir ccam sürümü indirir, sürümün `checksums.txt` dosyasıyla doğrular ve çalışan ikili dosyayı tek bir yeniden adlandırmayla değiştirir. ccam'i kurulum betiğiyle ya da bir arşivden kurduysanız bu komutu kullanın. [Kontrol paneli](/features/dashboard) de her açılışta GitHub'a en son sürümü sorar ve yeni sürümü `U` tuşuyla kurmayı önerir; tuşa bastığınızda ccam onayınızı aldıktan sonra aynı adımları çalıştırır. Diğer komutlar GitHub'a hiç bağlanmaz; bu yüzden çevrimdışıyken de aynı şekilde çalışır.

## Kullanım

### En son sürümü kurma

```sh
ccam update
```

`ccam update` GitHub'a en son sürümü sorar, sürümü indirir, doğrular ve ccam'i onunla değiştirir:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Daha yeni bir sürüm yoksa ccam `ccam 0.4.0 is up to date.` yazdırır ve hiçbir şeyi değiştirmez.

### Yeni sürüm olup olmadığına bakma

```sh
ccam update --check
```

`--check` yalnızca daha yeni bir sürüm olup olmadığını söyler, hiçbir şey indirmez:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Belirli bir sürümü kurma

```sh
ccam update --version v0.3.0
```

`--version` adını verdiğiniz sürümü kurar; bu sürüm sizdekinden yeni de olabilir, eski de. Önceki bir sürüme dönmenin yolu da budur. Etiket `vMAJOR.MINOR.PATCH` biçiminde olmalıdır; sonuna isteğe bağlı bir ön sürüm ya da derleme eki gelebilir, baştaki `v` yazılmayabilir. Başka her biçim hata verir, örneğin `--version takes a release tag such as v0.3.0, not "1.2"`. Verdiğiniz etiket zaten kurulu olan sürümse ccam `ccam 0.4.0 is already installed.` yazdırır. `--check` ile `--version` birlikte kullanılamaz.

### Güncellemeyi önizleme

```sh
ccam --dry-run update
```

`--dry-run` ile ccam en son etiketi bulur (`--version` bir etiket vermediyse) ve ikili dosya üzerinde aynı denetimleri yapar; ardından hiçbir şey indirmeden neyi indireceğini, neyle doğrulayacağını ve neyi değiştireceğini yazdırır:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Nasıl çalışır

ccam, kurulu ikili dosyaya dokunmadan önce indirdiği dosyayı denetler ve ikili dosyayı tek bir yeniden adlandırmayla değiştirir. Claude Code'u başlattığınızda bu kodun hiçbiri çalışmaz.

1. ccam çalışan ikili dosyayı bulur ve sembolik bağlantıları çözümleyerek gerçek yolunu belirler. Değiştirilen dosya, bu gerçek yoldaki dosyadır.
2. `--version` verilmemişse ccam `<releases>/latest` adresini yönlendirmeyi izlemeden ister ve etiketi `Location` başlığından okur (`…/tag/v0.5.0`). Bu yol GitHub API'si yerine sürümler sayfasını kullandığı için API'nin saatte 60 isteklik sınırı uygulanmaz. Sorgu 10 saniye sonra zaman aşımına uğrar.
3. ccam etiketi katı bir kalıpla denetler. Etiket indirme URL'lerine ve yazdırılan bir kabuk komutuna girdiği için `/`, `%`, boşluk ya da kabuk karakterleri içeren hiçbir şey geçemez. ccam ardından etiketi çalışan sürümle karşılaştırır; bir ön sürüm, ait olduğu sürümden önce sıralanır.
4. ccam ikili dosyayı değiştirip değiştiremeyeceğine karar verir (aşağıya bakın).
5. ccam `ccam_<os>_<arch>.tar.gz` (Windows'ta `ccam_windows_<arch>.zip`) ve `checksums.txt` dosyalarını aynı anda indirir; ikisi için toplam 2 dakika tanınır. Her indirme en fazla 256 MB olabilir.
6. Başka hiçbir şey yapılmadan önce arşivin SHA-256 değeri `checksums.txt` içindeki satırıyla eşleşmelidir. Satır eksikse ya da sağlama toplamı farklıysa güncelleme `nothing was changed` mesajıyla durur.
7. ccam arşivi okur ve `ccam` adlı ilk normal dosyayı alır (Windows zip arşivinde `ccam.exe`). Klasörler, bağlantılar ve diğer girdiler yok sayılır; ikili dosya da en fazla 256 MB olabilir.
8. ccam yeni ikili dosyayı, eski dosyanın izin bitleriyle, ikili dosyanın yanındaki geçici bir `.ccam.tmp*` dosyasına yazar; dosya diske kesin olarak yazıldıktan sonra eskisinin üzerine yeniden adlandırılır.

`CCAM_RELEASES_URL` ortam değişkeni, bir yansı ya da testler için `https://github.com/jhyunwoo/ccam/releases` adresinin yerini alır. Bu adres de aynı düzende olmalıdır: `<url>/latest`, `<url>/tag/<tag>` adresine yönlendirir; dosyalar `<url>/download/<tag>/<asset>` altında bulunur.

Etiket sorgusundan yeniden adlandırmaya kadar tüm akış:

<!-- motion:update-pipeline -->

Arşiv ve `checksums.txt` paralel indirilir; sağlama toplamı eşleşene kadar hiçbir şey yazılmaz. Yeniden adlandırma atomik olduğu için bir çökme ya da dolan bir disk geride ya eski ikili dosyayı ya da yenisini bırakır, asla yarım bir dosya bırakmaz. `~/.local/bin/ccwork` gibi kısayol komutları ccam ikili dosyasına giden sembolik bağlantılar olduğundan, hiçbir değişiklik gerekmeden yeni sürümü çalıştırır.

Windows'ta çalışan bir programın dosyası değiştirilemez ya da silinemez, yalnızca yeniden adlandırılabilir. ccam yeni ikili dosyayı `ccam.exe.new` olarak yazar, çalışan `ccam.exe` dosyasının adını `ccam.exe.old`, yeni dosyanınkini de `ccam.exe` yapar. Son adım başarısız olursa eski ikili dosyaya eski adı geri verilir. Bir sonraki güncelleme silebildiği `ccam.exe.old` dosyalarını siler; daha önceki bir `ccam.exe.old` dosyasından hâlâ bir oturum çalışıyorsa çalışan ikili dosyanın adı bunun yerine `ccam.exe.old-<time>` olur. Sembolik değil de sabit bağlantı olan kısayollar ([Kısayol komutları](/features/shortcuts)) hemen ardından yenilenir; böylece onlar da yeni sürümü çalıştırır. Bu yenileme yalnızca az önce değiştirilen ikili dosyaya giden bağlantıları değil, ccam'in oluşturduğu ve ccam'in daha eski herhangi bir sürümüne giden sabit bağlantıları da kapsar.

### Paket yöneticisiyle yapılan kurulumlar

`.deb` paketinden kurulan bir ccam kopyasını apt yönetir; dosya apt dışından değiştirilirse paket veritabanı dosyayla uyumsuz kalır. Bu yüzden ccam, indirmeye başlamadan önce ikili dosyanın kime ait olduğuna bakar:

<!-- motion:update-managed -->

1. `/usr/bin`, `/bin`, `/usr/sbin` ya da `/sbin` içindeki ikili dosya paket yöneticisine ait sayılır.
2. Dosya başka bir yerdeyse, `dpkg` kuruluysa ve `dpkg -S <path>` başarılı olursa yine paket yöneticisine ait sayılır.
3. Bunların dışında ccam, oraya yazabildiğinden emin olmak için ikili dosyanın yanında geçici bir `.ccam-update-*` dosyası oluşturup siler.

İkili dosya paket yöneticisine aitse ccam durur ve apt adımlarını yazdırır:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Linux dışındaki sistemlerde yalnızca kurulum betiği satırı yazdırılır: Windows'ta `irm https://ccam.dev/install.ps1 | iex`. Klasöre yazılamıyorsa ccam, ccam'i `~/.local/bin` içine kuran kurulum betiğini yeniden çalıştırmayı önerir.

## Güvenlik ve uç durumlar

- Geliştirme derlemesi sürümünü `dev` olarak bildirir ve karşılaştırılacak bir sürümü yoktur; bu yüzden `ccam update` ve `ccam update --check` böyle bir derlemeyi reddeder. `ccam update --version vX.Y.Z` ise derlemenin üzerine bir sürüm kurar. `go install` ile yapılmış derlemeler için [ccam kurulumu](/docs/install#other-ways-to-install) sayfasına bakın.
- Başarısız bir indirme, platformunuz için eksik bir dosya ya da sağlama toplamı uyuşmazlığı kurulu ikili dosyayı olduğu gibi bırakır.
- Var olmayan bir sürüm `there is no release <tag>` hatası verir. GitHub isteği HTTP 403 ya da 429 ile reddederse ccam bunun büyük olasılıkla bir hız sınırı olduğunu söyler ve daha sonra yeniden denemenizi ister.
- `--check` yalnızca okur. İkili dosyanın paket yöneticisine ait ya da yazılabilir olup olmadığını denetlemez.
- Önceki bir sürüme dönmek için `--version` seçeneğine daha eski bir etiket verin.

## İlgili

- [ccam kurulumu](/docs/install)
- [Komut başvurusu](/docs/commands)
- [Sık sorulan sorular](/docs/faq)
