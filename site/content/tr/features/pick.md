---
title: "Betikler için hesap seçme"
description: "ccam pick bir betik için en çok payı kalan hesabı yazdırır, birlikte başlatılan işlere farklı hesaplar verir ve hiçbir hesapta pay yoksa 75 koduyla çıkar."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick`, giriş yapılmış hesaplar arasında en çok payı kalanın adını yazdırır; bir betik de Claude Code'u bu hesapla başlatabilir. Yeterince hesapta pay kaldığı sürece aynı anda başlatılan işlerin her biri farklı bir hesap alır. Böylece bir dizi `claude -p` işi tek bir hesabı tüketmez, hesaplarınıza dağılır.

## Kullanım

### Seçilen hesapta iş başlatma

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` yalnızca hesabın adını yazdırdığı için `ccam "$(ccam pick)"` Claude Code'u o hesapla başlatır. Çıkış kodları: standart çıktıda bir adla birlikte `0`; hiçbir hesapta pay kalmadığında ya da hiçbir hesapta giriş yapılmamışsa `75` (`EX_TEMPFAIL`); hatalı bir seçenek gibi diğer hatalarda `1`. Betiğinizde `75` kodunu denetleyin ya da işi `--wait` ile bekletin (aşağıda).

**Team ve Enterprise koltukları.** Otomatik hesap seçimi (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kontrol panelindeki `n` tuşu ve açtığınızda [`auto_switch`](/features/auto-switch)) aynı Claude Team veya Enterprise kuruluşunun koltukları arasında da geçiş yapar; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.

### Paralel işleri dağıtma

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Her `ccam pick` seçimini 2 dakika boyunca hatırlar; sonraki seçim, başka hesaplarda pay kaldığı sürece o hesabı dışarıda bırakır. Bu yüzden yukarıdaki üç iş, üç hesapta pay varsa üç ayrı hesapta başlar ([Nasıl çalışır](#how-it-works)).

### Hesabın neden seçildiğini görme

```sh
ccam pick --json
```

`--json` hesabı, 5 saatlik ve haftalık kullanımını, sayıların nereden geldiğini ve hesabın neden seçildiğini yazdırır:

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

### Seçim biçimini değiştirme

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: `opus` gibi bir modelin haftalık penceresini de hesaba katar; böylece Opus kotasını tüketmiş bir hesap bir Opus işi için seçilmez.
- `--max-usage <1-100>`: kullanımı bu değerin altında kalan hesaplar öne alınır. Seçenek verilmezse `auto_max_usage` geçerli olur, o da yoksa 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom`, 5 saatlik kullanımı en düşük değere en fazla 3 puan uzak olan hesaplar arasından haftalık kullanımı en az olanı; `expiring`, 5 saatlik penceresi en erken sıfırlananı; `expiring-weekly`, haftalık penceresi en erken sıfırlananı; `balance` ise gün başına en çok haftalık kotası kalanı, çalışan oturumu az olanları öne alarak seçer. Seçenek verilmezse `auto_strategy` geçerli olur, o da yoksa `headroom`.
- `--cross-org`: başka kuruluşların hesaplarını da seçime katar. Seçenek verilmezse `cross_org` karar verir; siz açmadıkça bu ayar kapalıdır.

`ccam --dry-run pick` aynı şekilde seçer ama seçimi kaydetmez; bu yüzden sonraki seçim aynı hesabı verebilir.

### Hiçbir hesapta pay kalmadığında

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` verildiğinde ccam 75 koduyla çıkmak yerine ilk sıfırlanacak hesabı bekler: en fazla 5 saat ya da verdiğiniz süre kadar. Değer `=` işaretinden sonra yazılır: `--wait 30m`, `--wait takes its value after '=': --wait=30m` ipucuyla reddedilir.

Hesap iş sürerken limitine ulaşırsa, hesap adından önce yazılan `--fallback` işi başka bir hesapla yeniden çalıştırır ([Limitte yeniden çalıştırma](/features/next#run-again-at-the-limit)).

## Nasıl çalışır

1. ccam, bu klasörde başlatılacak hesabın kuruluşundaki giriş yapılmış hesapları listeler ([kuruluşlar](/docs/account-selection#staying-in-one-organization) bölümüne bakın). API anahtarlı hesapların ve Console girişlerinin limiti olmadığı için bunlar listeye girmez; o hesapla aynı Claude hesabına giriş yapmış bir klasör de dışarıda kalır.
2. Bir kilit alır (`~/.local/state/ccam/picks.lock`); böylece aynı anda çalışan seçimler sırayla yapılır.
3. Tüm hesapların kullanımını `ccam usage` gibi aynı anda ve 60 saniyelik önbellekle sorgular. Claude Code'un dolu olarak bildirdiği pencere sıfırlanana kadar %100 sayılır ([limit kaydı](/features/usage#the-limit-record)); böylece limitine yeni ulaşmış bir hesap, kayıtlı sayıları hâlâ pay gösterse bile dışarıda kalır.
4. Son 2 dakika içinde seçilmiş hesaplar önce dışarıda bırakılır: `ccam pick` ya da `ccam agent` ile seçilenler ve [`auto_switch`](/features/auto-switch) bir oturumu oraya taşıdığı için seçilmiş sayılanlar (`~/.local/state/ccam/picks/<name>`; zaman damgası gelecekte olan bir seçim sayılmaz). Kalanlar arasından `ccam next --auto` komutunun [seçim kuralları](/docs/account-selection#choosing-by-usage) seçer: önce `auto_max_usage` altındakiler, stratejiye göre; %100'deki bir hesap hiçbir zaman seçilmez. Bu adım, kuralların normalde seçeceği hesabı atlarsa `--json` çıktısındaki `reason` bunu söyler: `30% of its 5 hours used; work was picked a moment ago`.
5. Payı kalan her hesap yakın zamanda seçilmişse sonraki işler, her birine en çok payın kaldığı yere gider: ccam bir hesapta kalan payı (`auto_max_usage` değerine kadar), son 2 dakikada oraya gönderilen işlerin sayısına, yeni iş de dahil, böler. Payları 80, 80 ve 40 puan olan hesaplara on iş 4, 4 ve 2 olarak dağılır.
6. Seçim kaydedilir, kilit bırakılır, ardından ad yazdırılır.

Yeni bir işin kullanımı sayılara biraz geç yansıdığı için 2 dakikalık süre önemlidir: bu süre olmasaydı birlikte başlatılan beş işin hepsi en çok payı kalan hesap olarak aynı hesabı görürdü.

## Güvenlik ve uç durumlar

- `ccam pick` yalnızca kullanımı okur ve seçim zamanını yazar; tokenları `ccam usage` komutunun yaptığının ötesinde asla yenilemez ya da okumaz.
- Seçim hesabı ayırmaz. 2 dakika geçtikten sonra iki betik yine aynı hesapta başlayabilir; o hesap limitine ulaştığında işi kurtarmak için `--fallback` kullanın.
- `--wait` ile beklerken kilit tutulmaz; bu sırada diğer seçimler sürer.
- `ccam pick`, [`ccam folder`](/features/folder) ile klasöre ayarlanmış hesabı olduğu gibi döndürmez: kullanıma göre seçer ve klasörün hesabını yalnızca hangi kuruluşun içinde kalacağını bilmek için kullanır.

## İlgili

- [ccam hesabı nasıl seçer](/docs/account-selection)
- [Limitte yeniden çalıştırma](/features/next#run-again-at-the-limit)
- [Diğer hesaplarda alt ajanlar](/features/agent)
- [Tüm hesapların kullanımı](/features/usage)
- [API anahtarlı hesaplar](/features/api)
