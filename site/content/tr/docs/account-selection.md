---
title: "ccam hesabı nasıl seçer"
description: "Hesap adı vermediğinizde ccam klasöre, sıraya ya da kullanıma göre bir hesap seçer. ccam next, --fallback, ccam pick, ccam agent ve auto_switch'in kuralları."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Bir hesabın adını verdiğinizde (örneğin `ccam work` ile ya da `ccwork` gibi bir kısayolla) ccam o hesabı başlatır. Diğer tüm başlatmalarda hesabı ccam sizin yerinize üç kuraldan biriyle seçer: bulunduğunuz klasöre göre, sırayla ya da her hesabın limitlerinin ne kadarını kullandığına göre. Bu sayfa üç kuralı, hangi komutun hangisini kullandığını, hesaplara verebileceğiniz öncelikleri ve hangi hesapların hiç seçilmediğini anlatır.

## Hangi komutlar sizin yerinize seçer

| Komut | Nasıl seçer | Diğer kuruluşlar |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | Klasörün hesabı, yoksa varsayılan hesap ([aşağıda](#starting-without-an-account-name)) | Seçim yapılmaz: hesap bellidir |
| `ccam next` | En son kullandığınız hesaptan sonraki hesap ([sırayla seçme](#taking-turns)) | Evet; `--continue` ile yalnızca `cross_org = true` olduğunda |
| `ccam next --auto`, kontrol panelindeki `n` | En çok payı kalan hesap ([kullanıma göre](#choosing-by-usage)) | Yalnızca `--cross-org` veya `cross_org = true` ile |
| `ccam --fallback` | Adını verdiğiniz hesap ya da klasörün hesabı; limit dolunca kullanıma göre sıradaki hesap ([ayrıntılar](/features/next#run-again-at-the-limit)) | Yalnızca `cross_org = true` ile |
| `ccam pick` | Kullanıma göre; birlikte başlatılan işler farklı hesaplar alır ([ayrıntılar](#spreading-parallel-work)) | Yalnızca `--cross-org` veya `cross_org = true` ile |
| `ccam agent` | Kullanıma göre; `--pane` dışında onu çağıran hesap asla seçilmez ([herdr içinde](/features/agent#in-herdr)) | Yalnızca `--cross-org` veya `cross_org = true` ile |
| [`auto_switch`](/features/auto-switch) | Kullanıma göre, ek koşullarla ([ayrıntılar](#when-auto-switch-chooses)) | Asla |
| `relay = true` iken `/ccam:switch` | Adını verdiğiniz hesap, yoksa kullanıma göre | Önce size sorar |

**Team ve Enterprise koltukları.** Otomatik seçimler (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kontrol panelindeki `n` tuşu ve açtığınızda [`auto_switch`](/features/auto-switch)) aynı Claude Team veya Enterprise kuruluşunun koltukları arasında da geçiş yapar; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.

## Hesap adı vermeden başlatma

Hesap adı verilmeyen bir başlatma şu hesabı kullanır:

1. bulunduğunuz klasör ya da onun üstündeki en yakın klasör için [`ccam folder`](/features/folder) ile ayarlanmış hesap;
2. böyle bir hesap yoksa `ccam use` ile ayarlanan varsayılan hesap;
3. varsayılan hesap da yoksa `ccam list` içinde numarası en küçük olan hesap.

Şu başlatmalarda hesap adı verilmez: `ccam -p "…"` ve ilk argümanı Claude Code'a ait bir seçenek olan diğer tüm başlatmalar, tek başına `ccam run` ve `ccam --dry-run`, bir de `ccam --fallback -p "…"` komutunun ilk denemesi. Kontrol paneli (tek başına `ccam`) açıldığında imleç bu hesabın üzerinde durur.

`ccam next` klasörlere bakmaz. `ccam pick` ise klasörün hesabını yalnızca hangi kuruluşun içinde kalacağını bilmek için kullanır.

## Sırayla seçme

Yalın `ccam next`, hesapları numara sırasıyla dolaşır. ccam üzerinden yapılan her başlatma zamanını `~/.local/state/ccam/last-used/<name>` dosyasına yazar; böylece ccam en son hangi hesabı kullandığınızı bilir. O hesaptan başlayıp numaralarda ilerler, sonuncudan sonra başa döner ve giriş yapılmış ilk hesabı alır:

<!-- motion:next-rotate -->

En son `work` başlatıldığı için tarama ondan sonra başlar. `side` hesabında giriş olmadığından atlanır ve `lab` seçilir. `lab` hesabından da çıkış yapılmış olsaydı tarama başa dönüp `personal` hesabına ulaşırdı (şemadaki `% len`).

- Sırayla seçme, başladığınız hesabı asla yeniden seçmez. Giriş yapılmış başka bir hesap yoksa `no logged-in account other than <name>` mesajıyla durur.
- Kullanıma bakmadığı için limitine ulaşmış bir hesaba denk gelebilir. `--auto` bunu önler.
- `--continue` ile tarama konuşmanın bulunduğu hesaptan başlar ve `cross_org = true` değilse başka kuruluşların hesaplarını atlar ([aşağıda](#staying-in-one-organization)).
- Kuru çalıştırma (`ccam --dry-run next`) başlatma kaydetmediği için sırayı ilerletmez.
- [Öncelikler](#priority) açıkken tarama önce önceliğe, aynı önceliğe sahip hesaplar arasında numaraya göre ilerler.

## Kullanıma göre seçme

`ccam next --auto`, kontrol panelindeki `n`, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` ve aktarıcı, en çok payı kalan hesabı, yani limitlerinden en fazlası kalan hesabı seçer. ccam tüm adayların kullanımını [`ccam usage`](/features/usage) gibi aynı anda sorgular ve her hesabı 5 saatlik penceresine ve haftalık penceresine göre değerlendirir. Bir model belirtildiğinde (Claude Code'a, `ccam pick` ya da `ccam agent` komutuna `--model` ile), o modelin kendi haftalık penceresi de hesaba katılır (model adında `opus`, `sonnet`, `haiku` ya da `fable` geçiyorsa). Aktarıcı ve `auto_switch`, konuşmanın çalıştığı modeli hesaba katar. Kendiniz yazdığınız bir `ccam next --continue --auto` komutunda modelin hesaba katılması için modeli `--` sonrasına ekleyin (`-- --model opus`).

ccam hesapları üç kademeye ayırır:

<!-- motion:next-auto -->

1. **Pay kalan**: her penceresi `auto_max_usage` değerinin (varsayılan 100) altında olan hesaplar. Strateji bu hesaplar arasından seçer.
2. **Eşik üstü**: %100'ün altında ama `auto_max_usage` değerinde ya da üstünde olan hesaplar. Yalnızca hiçbir hesapta pay kalmadığında kullanılır ve o zaman seçimi `headroom` stratejisi yapar. İşler hesaplara dağıtılırken az önce seçilmiş bir hesap en sona kalır; gerekirse `auto_max_usage` üstündeki bir hesap alınır ([aşağıda](#spreading-parallel-work)).
3. **Dolu**: bir penceresi %100'de olan ya da 5 saatlik kullanımını ccam'in bilmediği hesaplar. Hiç seçilmezler; yalnızca `--fallback` ve limitten sonra devam eden `ccam agent`, kullanımı bilinmeyen hesapları en son dener.

Stratejiyi [kontrol panelinin](/features/dashboard) Settings sekmesinden seçersiniz; seçim `config.toml` içinde `auto_strategy` olarak kaydedilir. Tek bir komut için `--strategy` bu ayarı geçersiz kılar:

| Strateji | Seçtiği hesap | Uygun olduğu iş |
| --- | --- | --- |
| `headroom` (varsayılan) | 5 saatlik kullanımı en düşük değere en fazla 3 puan uzak olan hesaplar arasından haftasının en azını kullanmış olan. Haftasının daha azını kullanmışsa %12'deki bir hesap %10'dakini geçer, %14'teki ise geçemez | Şu anda en çok pay |
| `expiring` | 5 saatlik penceresi en erken sıfırlanan hesap | 5 saatlik kotayı sıfırlanıp boşa gitmeden harcamak |
| `expiring-weekly` | Haftalık penceresi en erken sıfırlanan hesap. Haftalık sıfırlanma zamanı bilinmeyen hesap en sona kalır; beraberlikte 5 saatlik kullanım belirler | Haftalık kotayı sıfırlanıp boşa gitmeden harcamak |
| `balance` | Haftası sıfırlanana kadar gün başına en çok haftalık kotası kalan hesap; hesapta çalışan her ccam oturumu hesabın aleyhine sayılır | Haftalık kotaları birden çok oturuma eşit dağıtmak |

Sayılar `ccam usage` kurallarına uyar: 60 saniyeden eski olmayan sayılar yeniden kullanılır; yanıt vermeyen ya da erişim tokenının süresi dolmuş bir hesap, kaydedilmiş sayılarına göre değerlendirilir. Sıfırlanma zamanı geçmiş kayıtlı bir pencere %0 sayılır. Varsayılan `live` kaynağında her hesabın sorgusuna 3 saniye tanınır ve seçim sırasında hiçbir giriş yenilenmez. `usage_source = "claude"` ayarında ise sayıları Claude Code kendisi sorgular (en fazla 20 saniye, token süresi dolmak üzereyse 50 saniye) ve başlarken tokenı yeniler.

Claude Code'un bir isteği reddettiği pencere, sayılar ne derse desin sıfırlanana kadar %100 sayılır: limiti [ccam eklentisi](/docs/install#claude-code-plugin) kaydeder ([limit kaydı](/features/usage#the-limit-record)). Böylece limitine yeni ulaşmış bir hesap, kayıtlı sayıları eski olsa bile sıfırlanmadan önce yeniden seçilmez. Bu durumu daha erken yalnızca limitten en az 5 dakika sonra yapılan ve o pencerede pay gösteren bir kullanım sorgusu bitirir; örneğin bir limit sıfırlama hakkı kullandıktan sonra (Claude Code'da `/limit-reset`).

Sırayla seçmeden farklı olarak `--auto`, en çok pay hâlâ en son kullandığınız hesaptaysa o hesabı da seçebilir.

## Öncelik

ccam'e hangi hesapları önce kullanacağını söyleyebilirsiniz. Bir hesaba öncelik verin: 1 veya daha büyük bir tam sayı; küçük sayı önce kullanılır. Öncelikler yalnızca `use_priority = true` iken geçerlidir; böylece onları kaybetmeden kapatabilirsiniz. [Kontrol panelinde](/features/dashboard) Accounts sekmesindeki `p` tuşu seçili hesabın önceliğini ayarlar, Settings sekmesindeki `Use priorities` satırı öncelikleri açıp kapatır; ya da `config.toml` dosyasını düzenleyin:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Kullanıma göre seçme**: payı kalan hesaplar (%100'ün altında, 5 saatlik kullanımı bilinen) arasından yalnızca en düşük öncelik numarasına sahip olanlar dikkate alınır. Bir hesap, `auto_max_usage` değerini aşsa bile dolana kadar kullanılır; ardından `auto_max_usage` ve strateji, yukarıdaki gibi aynı önceliğe sahip hesaplar arasından seçer. En düşük numaralı bütün hesaplar doluysa bir sonraki numaraya geçilir.
- **Sırayla seçme**: yalın `ccam next` hesapları öncelik sırasıyla, ardından numara sırasıyla dolaşır.
- Önceliği olmayan hesaplar, önceliği olan bütün hesapların arkasına gelir.
- Seçime öncelik karar verdiyse gerekçe bunu söyler: `priority 1; 60% of its 5 hours used, the least`.
- `--fallback`, kullanımı bilinmeyen hesapları aynı sırayla en son dener.
- Paralel işleri dağıtma yine geçerlidir: son 2 dakika içinde seçilen hesap, önceliği ne olursa olsun en sona gider.

## Hiç seçilmeyen hesaplar

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` ve `auto_switch` şu hesapları dışarıda bırakır:

- geçerli bir girişi olmayan hesaplar: hiç giriş yapılmamış, çıkış yapılmış ya da girişinin süresi tamamen dolmuş hesaplar (`ccam login <name>` bunu düzeltir);
- `ccam config set <name>.auto false` ile ya da kontrol panelindeki Accounts sekmesinde `t` ile çıkardığınız hesaplar. `ccam <name>` onları yine başlatır, `auto_switch` de kendi oturumlarını limitte yine başka hesaba taşır;
- Console girişleri dahil, API anahtarı kullanan hesaplar; bunların plan limiti yoktur ([API anahtarlı hesaplar](/features/api));
- kullanıma göre seçimlerde, %100'deki hesaplar ve 5 saatlik kullanımı bilinmeyen hesaplar (yukarıdaki Dolu kademesindeki istisnaya da bakın);
- `claude setup-token` ile alınan bir token kullanan hesaplar; başka kuruluşlara izin vermediyseniz, çünkü ccam tokenın kimin aboneliği olduğunu bilemez ([Setup-token hesapları](/features/api#setup-token-accounts));
- `ccam agent` için, onu çağıran hesap; `--pane` bunun dışındadır ([herdr içinde](/features/agent#in-herdr)).

Kontrol panelindeki `n` ve `ccam usage` çıktısının son satırı yalnızca kullanım sayılarına bakar, girişi denetlemez; bu yüzden girişinin süresi dolmuş bir hesabı önerebilirler. `ccam next --auto` ise böyle bir hesabı atlar.

## Tek bir kuruluşta kalma

Kullanıma göre seçimler ve `ccam next --continue`, ayrıldığınız hesapla aynı türden hesaplar arasında kalır: aynı Claude Team veya Enterprise kuruluşunun koltukları ya da kişisel planlar (Pro ve Max). Böylece şirket hesabındaki bir iş kişisel bir hesapta sürmez, tersi de olmaz. Ayrıldığınız hesap, `--continue` ile konuşmanın hesabı, `ccam next --auto` için en son kullandığınız hesap, `ccam pick` için klasörün hesabı, `ccam agent` için onu çağıran hesap, kontrol panelinde de imlecin üzerinde durduğu hesaptır.

- ccam her hesabın kuruluşunu o hesabın `.claude.json` dosyasından, dosyada bu bilgi yoksa `ccam login` komutunun kaydettiklerinden öğrenir. Kuruluşunu ccam'in belirleyemediği bir hesap herhangi bir hesapla eşleşebilir.
- Aynı Claude hesabına giriş yapmış iki klasör o hesabın limitlerini paylaşır; bu yüzden `cross_org` açık olsa bile biri diğerinin yerine geçmez.
- `--cross-org` ya da `config.toml` içindeki `cross_org = true`, ccam'in başka kuruluşlardan da seçmesine izin verir. `--fallback` ve kontrol panelindeki `n` yalnızca `cross_org = true` ayarına uyar.
- `cross_org` ne derse desin `auto_switch` kuruluşun dışına asla çıkmaz.
- `/ccam:switch` sonrasında başka bir kuruluşa geçiş her zaman onayınızı bekler ([ayrıntılar](/features/next#inside-claude-code)).

Bu kural kullanıma göre seçim için hiç hesap bırakmazsa ccam bunu söyler: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Paralel işleri dağıtma

Yeni bir işin kullanımı sayılara biraz geç yansır; bu yüzden birlikte başlatılan işlerin hepsi en çok payı kalan hesap olarak aynı hesabı görürdü. `ccam pick` ve `ccam agent` her seçimi `~/.local/state/ccam/picks/<name>` dosyasına kaydeder ve son 2 dakikada seçilmiş hesapları diğerlerinin arkasına koyar. Böylece yeterince hesapta pay kaldığı sürece birlikte başlatılan işler farklı hesaplar alır. Payı kalan her hesap yakın zamanda seçilmişse sonraki işler, yakın zamandaki seçimler de hesaba katılarak her hesapta kalan paya göre dağıtılır ([Nasıl çalışır](/features/pick#how-it-works)). `auto_switch` da taşımalarını aynı şekilde kaydeder.

Seçimler bir kilit altında (`~/.local/state/ccam/picks.lock`) teker teker yapılır; böylece birlikte başlayan iki betik birbirinin seçimini görür. Seçim, hesabı ayırmaz; limite rağmen tamamlanması gereken bir işe `--fallback` verin. Çalışan her oturum kendi hesabının aleyhine sayıldığı için `balance` stratejisi de oturumları dağıtır.

## auto_switch seçerken

[`auto_switch`](/features/auto-switch), ayrıldığı hesapla aynı türden hesaplar arasından `--auto` gibi kullanıma göre seçer (`auto_max_usage`, `auto_strategy` ve konuşmanın modeli). Seçilecek hesap ayrıca:

- Claude Code'un yenileyebileceği bir girişi olmalı;
- aynı Claude hesabına giriş yapmış olmamalı;
- API anahtarı kullanmamalı;
- ccam'in bildiği bir planda olmalı;
- ccam'in kendi kullanım sorgusunun gösterdiği kadarıyla kullanım kredileri açık olmamalı;
- Claude Code'da bu klasöre güvenmiş olmalı;
- konuşma bir ajan olarak çalışıyorsa ayrılan hesabın ajanlarını paylaşmalı: `agents` ve `plugins` klasörleri ile `settings.json` dosyası (bir grup üzerinden) birebir aynı olmalı ya da ikisinde de bulunmamalı.

Son 2 dakika içinde başka bir oturumun taşındığı hesap diğerlerinin arkasına geçer. Seçimin yaklaşık 6 saniye içinde yapılması gerekir; kullanım sorguları daha uzun sürerse oturum olduğu yerde kalır. `usage_source = "claude"` ayarında `auto_switch` yalnızca kayıtlı sayılara göre karar verir. ccam o durumda kullanım kredilerinin açık olup olmadığını bilemediği için kapalı olduklarını varsayar.

## Hiçbir hesapta pay kalmadığında

Kullanıma göre seçim hiçbir hesap bulamazsa ccam 75 koduyla (`EX_TEMPFAIL`) çıkar; böylece bir betik "sonra yeniden dene" durumunu bir hatadan ayırt edebilir. Sırayla seçme ise `no logged-in account other than <name>` mesajı ve 1 koduyla durur. Hiçbir hesapta giriş yoksa ccam `no logged-in account to pick`, tüm hesaplar doluysa ya da kullanımları bilinmiyorsa `` no account with known usage and headroom (see `ccam usage`) `` yazar.

`--wait` verildiğinde `ccam next --auto`, `ccam pick` ve `ccam agent` çıkmak yerine bekler. ccam, dolu hesaplar arasında penceresi ilk sıfırlanacak hesabı bekleyerek uyur (sıfırlanma zamanından 30 saniye sonrasına, yani kullanım sorgusunun yeni pencereyi gösterdiği ana kadar), `ccam: no account has room; waiting until 15:10` yazar ve yeniden seçer. Hiçbir hesap ne zaman sıfırlanacağını bildirmiyorsa 10 dakika sonra yeniden bakar. Tek başına `--wait` en fazla 5 saat bekler; `--wait=2h` bu sınırı belirler ve değer `=` işaretinden sonra yazılır. Süre içinde hiçbir hesap boşalmazsa ccam 75 koduyla çıkar. `--fallback` da hesap adından önce `--wait` verildiğinde aynı şekilde bekler ([ayrıntılar](/features/next#run-again-at-the-limit)).

`auto_switch` asla beklemez: başka hiçbir hesapta pay yoksa limiti Claude Code her zamanki gibi ele alır ([ne görürsünüz](/features/auto-switch#when-nothing-moves)).

## Ayarlar

Tüm hesaplar için geçerli ayarlar `config.toml` dosyasının en üstüne, ilk `[[group]]`, `[[profile]]` ya da `[[folder]]` satırının üstüne yazılır. Bunlardan birinin altına yazılan ayar o tabloya ait sayılır: ccam her başlatmada bu konuda uyarır, yapılandırmayı kaydeden komutlar da ayar yerine taşınana kadar çalışmayı reddeder. `ccam config set <setting> <value>` dosyayı açmadan bir ayarı değiştirir.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Ayar | Tek bir komut için | Varsayılan |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | yok | yok: `auto_max_usage` her pencere için geçerlidir |
| Bir hesabın `max_usage` ayarı | `--max-usage <1-100>` | yok: `auto_max_usage` geçerlidir |
| Bir hesabın `auto` ayarı | yok | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance` ya da kontrol panelindeki Settings sekmesi | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | yok | `false` |

## İlgili

- [Limit dolduğunda devam etme](/features/next)
- [Otomatik hesap değiştirme](/features/auto-switch)
- [Tüm hesapların kullanımı](/features/usage)
- [Betikler için hesap seçme](/features/pick)
- [Diğer hesaplarda alt ajanlar](/features/agent)
