---
title: "Klasöre göre hesaplar"
description: "ccam folder, Claude Code'u hesap adı vermeden başlattığınızda bir klasörün ve altındakilerin tek bir hesabı kullanmasını sağlar; örneğin şirket kodu için work."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` bir klasörün hesabını belirler; örneğin şirket kodunuz için `work`. `ccam folder work ~/code/company` komutundan sonra `~/code/company` ya da alt klasörlerinde hesap adı vermeden yaptığınız her başlatmada Claude Code `work` hesabıyla açılır. Bu klasörün dışında eskisi gibi varsayılan hesap başlar. Bir hesabın adını verdiğinizde ise (`ccam personal` ile ya da `ccpersonal` gibi bir kısayolla) her zaman o hesap başlar.

## Kullanım

### Klasörün hesabını ayarlama

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company`, `~/code/company` ve altındaki her klasör için `work` hesabını ayarlar. Hesabı adıyla ya da numarasıyla, klasörü göreli ya da mutlak yoluyla verin; ikinci satırdaki gibi klasör vermezseniz ccam geçerli klasörü kullanır. ccam klasörü, sembolik bağlantıları çözümlenmiş hâliyle kaydeder; aynı klasörü yeniden ayarlarsanız hesabı değişir. `--dry-run` ile ccam değişikliği kaydetmeden yazdırır.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Klasörleri görme

```sh
ccam folder
```

Argümansız `ccam folder`, hesabı ayarlanmış klasörleri, ardından geçerli klasörde bir başlatmanın hangi hesabı kullanacağını ve nedenini listeler:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Klasörün hesabını kaldırma

```sh
ccam folder --remove ~/code/company
```

`--remove` tam olarak o klasörün girdisini, klasör vermezseniz geçerli klasörünkini siler. Hesabını yalnızca bir üst klasörden devralan bir alt klasörde ccam üst klasörün adını verir ve hiçbir şeyi kaldırmaz.

### Klasörde Claude Code'u başlatma

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

`~/code/company` içinde bu komut `work` hesabıyla çalışır. Klasörün hesabını şu başlatmalar kullanır:

- `ccam -p "…"` ve ilk argümanı Claude Code'a ait bir seçenek olan diğer tüm başlatmalar
- adsız `ccam run` ve `ccam --dry-run`
- ilk denemesinde `ccam --fallback -p "…"`
- kontrol paneli (tek başına `ccam`): klasöre sembolik bir bağlantı üzerinden gelmiş olsanız bile açıldığında imleç klasörün hesabının üzerinde durur

## Nasıl çalışır

Her klasör, her başlatmanın zaten okuduğu `~/.config/ccam/config.toml` dosyasında bir `[[folder]]` girdisidir:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` klasörü, sembolik bağlantıları çözümlenmiş mutlak bir yola çevirir ve kaydeder. Aynı klasörü yeniden ayarlarsanız hesabı değişir.
2. Adsız bir başlatma klasör girdilerine bakar. Hiç girdi yoksa hemen varsayılan hesabı alır.
3. Girdi varsa çalışma dizinini her `path` değeriyle dize olarak karşılaştırır: klasörün kendisi ya da altındaki bir klasör eşleşir, yalnızca aynı harflerle başlayan bir klasör ise asla eşleşmez (`/code/company`, `/code/companyx` klasörünü kapsamaz). En derindeki girdi kazanır; böylece `~/code` için `personal`, `~/code/company` için `work` ayarlanabilir.
4. Çalışma dizini olduğu hâliyle hiçbir girdiyle eşleşmezse ccam ancak o zaman dizinin sembolik bağlantılarını çözümler ve yeniden karşılaştırır.
5. Windows ve macOS'ta karşılaştırma büyük/küçük harf ayrımı yapmaz; bu sistemlerin dosya sistemleri de genelde böyle davranır.

`config.toml` dışında hiçbir dosya okunmaz; bu yüzden bir klasör içindeki başlatma ölçülebilir bir süre eklemez (girdi olsun olmasın 4,0 ms; `hyperfine`, 300 çalıştırma).

## Güvenlik ve uç durumlar

- `ccam rename` klasör girdilerini yeni ada taşır; `ccam remove` ise kaldırılan hesabın girdilerini siler.
- Hesabı artık bulunmayan bir girdi, o klasörde adsız bir başlatmayı durdurur: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` böyle girdileri ve klasörü silinmiş girdileri bildirir.
- `ccam next` sırayla ya da kullanıma göre seçer ve klasörlere bakmaz.

## İlgili

- [Hesap değiştirme](/features/launch)
- [Kısayol komutları](/features/shortcuts)
- [Hesap ekleme](/features/accounts)
- [Komut başvurusu](/docs/commands)
