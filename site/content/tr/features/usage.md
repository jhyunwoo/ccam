---
title: "Tüm hesapların kullanımı"
description: "ccam usage tüm Claude Code hesaplarının 5 saatlik, haftalık ve model limitlerini aynı anda gösterir; ccam statusline hesabı ve kullanımını Claude Code'a ekler."
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

`ccam usage`, tüm hesaplarda her limitin ne kadarının kullanıldığını tek seferde gösterir: 5 saatlik limit, haftalık limit ve her modelin kendi haftalık limiti (Fable gibi). Uzun bir işe başlamadan önce ya da Claude Code bir limitin yaklaştığını söylediğinde hangi hesapta pay kaldığını görmek için kullanın. `ccam statusline` ise siz çalışırken hesap adını ve kullanımını Claude Code'un durum satırında gösterir. Kullanımın ardındaki tokenları ve tahmini maliyetleri görmek isterseniz `ccam ccusage`, [ccusage](https://ccusage.com) aracını tüm hesapların konuşmaları üzerinde çalıştırır ([aşağıda](#tokens-and-costs-ccam-ccusage)).

## Kullanım

### Tüm hesaplar bir arada

```sh
ccam usage
ccam u
```

`ccam usage` (kısaca `ccam u`) her hesabı sorgular ve her limitin ne kadarının kullanıldığını gösterir. Argüman almaz; kendi önbelleği dışında hiçbir şeyi değiştirmediği için `--dry-run` kabul eder.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Her hesabın numarasını, adını ve sayılarının ne kadar eski olduğunu gösteren bir satırı vardır; `(cached)`, sayıların uç noktadan değil kayıtlı bir dosyadan geldiğini belirtir. Bu satırın altındaki her satır bir limite aittir ve 20 hücrelik bir çubuğu, yüzdeyi ve pencerenin sıfırlanmasına kalan süreyi gösterir: `5-hour`, `Weekly` (tüm modeller), ardından `Fable` gibi her modelin kendi haftalık penceresi. Hesapta bulunmayan bir pencere için `-` görünür. Yüzde %80'de sarıya, %100'de kırmızıya döner. Terminalde tüm hesaplar önce `fetching…` olarak görünür; her hesabın satırları, hesap yanıt verdikçe çizilir.

Claude Code bir pencere dolu olduğu için bir isteği reddettiyse o pencere sıfırlanana kadar %100 görünür. Bunun tek istisnası, limitten en az 5 dakika sonra yapılan bir sorgunun pencerede yeniden pay olduğunu göstermesidir ([limit kaydı](#the-limit-record)).

Giriş yapılmamış bir hesapta `not logged in → ccam login <name>`, API anahtarlı bir hesapta `no limits (API)` görünür. Süresi dolmuş girişler [aşağıda](#expired-logins) anlatılıyor.

Son satır (yalnızca birden fazla hesabınız varsa görünür), [`ccam next --auto`](/features/next) komutunun açacağı hesabı gösterir ve neredeyse aynı kuralları kullanır: `auto_max_usage`, `auto_strategy`, `use_priority = true` iken [öncelikler](/docs/account-selection#priority), çalışan oturumlar ve en son kullandığınız hesabın kuruluşu hesaba katılır; penceresi %100 olan bir hesap asla gösterilmez ([ccam hesabı nasıl seçer](/docs/account-selection#choosing-by-usage)). `ccam next --auto` komutundan farklı olarak girişi denetlemez; bu yüzden girişinin süresi dolmuş bir hesabı da gösterebilir. Varsayılan `headroom` stratejisinde satır `→ Most headroom: <name>` olur; `expiring`, `expiring-weekly` veya `balance` stratejisinde ya da seçime bir öncelik karar verdiğinde nedeni de yazar, örneğin `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Limit dolduğunda o hesapla devam etmek için [Limit dolduğunda devam etme](/features/next) ve [Otomatik hesap değiştirme](/features/auto-switch) sayfalarına bakın.

### Sayıları izleme

```sh
ccam usage --watch
ccam usage --watch=10
```

`--watch`, siz Ctrl+C'ye basana kadar raporu her 60 saniyede bir yeniden çizer; `--watch=10` ise her 10 saniyede bir. 0 ya da daha küçük bir değer de 60 anlamına gelir. Değer `=` işaretinden sonra yazılır: `--watch 10` bir ipucuyla reddedilir.

### Payı kalan hesaplar önce

```sh
ccam usage --usable-first
```

`--usable-first`, payı kalan hesapları, ardından limitte olanları (yeniden kullanılabilir olmasına en az kalandan başlayarak), en sonda da kullanımı bilinmeyenleri listeler. Seçenek verilmezse hesaplar numara sırasındadır.

Bir haftalık satır, hesap haftasının geçen payından en az 15 puan fazlasını kullandıysa `ahead of pace` ile biter. Haftanın ilk gününde görünmez.

### Ayrıntılar ve JSON

```sh
ccam usage -v
ccam usage --json
```

`-v` (`--verbose`), her hesabın altına sayıların nereden geldiğini gösteren bir `source:` satırı ekler: kullanım uç noktası, Claude Code, durum satırı, kayıtlı bir dosya ya da Claude Code'un bildirdiği kullanım limiti. Sayıları bir limit kaydı geçersiz kılıyorsa ardından `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset` gibi bir satır gelir.

`--json`, raporları betikler için JSON olarak yazdırır: `name`, `slot`, `status`, `limits` (hesapta kullanım kredileri açıksa `credits` ile birlikte), `source`, `at`, `error` ve bir limit kaydı pencereleri %100'e çektiğinde `limited` ile `limited_windows`. Hiç hesap yoksa `[]` yazdırır.

### Sayıların kaynağını seçme

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

`--source`, ccam'in sayıları nereden alacağını belirler:

- `live`, her hesabın kendi girişiyle kullanım uç noktasına sorar. `config.toml` içindeki `usage_source` aksini söylemedikçe varsayılan budur.
- `claude`, kullanımı Claude Code'a sorgulatır; böylece ccam hiç token göndermez ([aşağıda](#usage-from-claude-code-itself)).
- `cache` yalnızca kayıtlı sayıları gösterir ve ağ isteği yapmaz.

Başka bir değer `--source must be live, claude or cache` hatasıyla reddedilir. Son 60 saniye içinde yapılmış bir sorgunun sonucu, yeniden sorulmadan kullanılır. `--no-cache` her durumda yeniden sorar; tek istisna, çok fazla istek yüzünden uç noktanın beklemesini istediği hesaplardır ([Sayılar nereden gelir](#where-the-numbers-come-from)).

### Kullanımı Claude Code'dan alma

`config.toml` dosyasının en üstünde (ilk `[[group]]`, `[[profile]]` veya `[[folder]]` satırından önce) `usage_source = "claude"` varsa ya da `--source claude` verilirse ccam giriş tokenını hiç okumaz. Her hesap için hesabın klasöründe `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` başlatır ve Claude Code'un `get_usage` isteğini standart girdiden gönderir (Claude Code 2.1.270 veya sonrası). Claude Code kullanımı kendi girişiyle sorgular ve 5 saatlik, haftalık ve model pencereleriyle yanıt verir.

`--safe-mode`, hesabın hook'larının, MCP sunucularının ve eklentilerinin başlamasını engeller; oturum da kaydedilmez. Her hesap için Claude Code'un bir kez başlaması gerektiğinden (yaklaşık bir saniye) bu kaynak `live` kaynağından yavaştır. Hesaplara aynı anda, her birine 20 saniyelik zaman aşımıyla sorulur ve 60 saniyelik önbellek her zamanki gibi geçerlidir.

Erişim tokenının süresi dolmuş ya da 5 dakika içinde dolacak bir girişe 50 saniye verilir: Claude Code tokenı başlarken yeniler ve yarıda kesilen bir yenileme girişi kaybettirebilir. ccam bir sorgudan vazgeçerse böyle bir yenilemeye 5 saniye daha tanır, sonra Claude Code'dan SIGTERM ile çıkmasını ister; Claude Code başladığı bir yenileme için buna yanıt olarak 2 saniye daha bekler (Windows'ta SIGTERM olmadığından orada süreç sonlandırılır).

Süresi tamamen dolmuş bir girişte Claude Code başlatılmadan `` login expired → `ccam login <name>` `` gösterilir. Claude Code bu isteği deneysel olarak işaretler; yanıt vermeyi bırakırsa ccam kayıtlı sayıları gösterir ve `ccam doctor` durumu bildirir. Claude Code kendi sorgusunun başarısız olduğunu yanıtlarsa ccam, limitsiz bir plan göstermek yerine kayıtlı sayıları `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)` notuyla gösterir.

Claude Code hesabın klasörüne yazdığı için ccam `--dry-run` ile Claude Code'u başlatmaz, kayıtlı sayıları gösterir. `usage_source`, `live` veya `claude` değerini alır; `cache` yalnızca `--source` için geçerli bir seçimdir.

### Başka bir bilgisayardan kullanım

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Aynı hesapları birkaç bilgisayar kullanıyorsa içlerinden biri hepsi için kullanımı sorgulayabilir. `ccam usage import`, `ccam usage --json` çıktısını bir dosyadan ya da `-` ile standart girdiden okur ve hesapları e-posta ile kuruluşa göre eşleştirir. Hiçbir giriş okunmaz ya da gönderilmez. `--hold 10m`, alan bilgisayarın bu hesapları 10 dakika (en çok bir saat) kendisinin sorgulamasını engeller; `--hold 0` bunu sona erdirir. Bir saatten eski çıktı reddedilir, Claude Code'un alan bilgisayarda bildirdiği bir limit ise yerinde kalır.

## Süresi dolmuş girişler

Erişim tokenı birkaç saat geçerlidir ve Claude Code onu başlarken yeniler. Bir Claude Code oturumu girişi kullanırken yapılan bir yenileme o oturumdan çıkış yapılmasına yol açabileceği için `ccam usage` tokenı sizin yerinize yenilemez. Erişim tokenının süresi dolmuş bir hesapta, varsa kayıtlı sayıların üstünde ``access token expired; `ccam <name>` renews it when it starts`` görünür: hesabı bir kez `ccam <name>` ile başlatın, Claude Code tokenı yeniler; ya da `--refresh` verin. [Kontrol paneli](/features/dashboard) de süresi dolmuş tokenları `--refresh` gibi yeniler. Yenileme tokenının süresi geçtiği ya da sunucu reddettiği için Claude Code'un sildiği, yani süresi tamamen dolmuş bir girişte `` login expired → `ccam login <name>` `` görünür; bu durumda yeniden giriş yapmanız gerekir.

```sh
ccam usage --refresh
```

`--refresh` süresi dolmuş erişim tokenlarını yeniler. macOS Anahtar Zinciri'nde saklanan bir girişi, ccam'in hesabın klasöründe bir an başlattığı Claude Code yeniler; bu yüzden çalışan ve içe aktarılmış hesaplarda da işe yarar ve genellikle birkaç saniye (en çok 50) sürer. Diğer girişleri ccam kendisi yeniler, ancak bunu yalnızca çalışan bir Claude Code oturumu (nasıl başlatılmış olursa olsun) bulunmayan hesaplarda yapar ve içe aktarılmış bir `~/.claude` klasöründe hiç yapmaz; bu 30 saniyeye kadar sürebilir ([Tokenları yenileme](#renewing-tokens)). Giriş tokenlarını yeniden yazdığı için `--dry-run` ile birlikte kullanılamaz: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## Durum satırında kullanım

```sh
ccam statusline install
```

Bundan sonra Claude Code durum satırında hesap adını ve kullanımını gösterir, örneğin:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Her pencerenin 8 hücrelik, hücrenin sekizlik dilimleriyle dolan bir çubuğu vardır; ardından yüzdesi ve `↻` işaretinden sonra sıfırlanmasına kalan süre (`42m`, `1h52m`, `4d3h`) gelir. Çubuk ve yüzde %70'in altında yeşil, %70'ten itibaren sarı, %90'dan itibaren kırmızıdır; `NO_COLOR` ayarlıysa renksizdir. `Fable`, hesabın Fable haftalık limitidir. Değeri, ccam'in hesap için kaydettiği sayılardan alınır (durum satırı kullanım uç noktasına hiç sormaz) ve yalnızca bu sayılar onu içeriyorsa ve sıfırlanma zamanı geçmemişse görünür. Bu sayılar bir saatten eskiyse ccam Fable değerini soluk gösterir; [limit kaydı](#the-limit-record) onu %100'de tutuyorsa soluk göstermez. Soluk görünüm `NO_COLOR` altında da kalır; böylece eski bir sayı güncelmiş gibi görünmez. Kullanım %90'a ulaşınca satır ayrıca `→ ccam next --auto --continue` önerir; kendi durum satırı komutunuzu sarmalıyorsa önermez. Bir hesabın zaten bir durum satırı komutu varsa ccam onu korur ve önüne hesap adını ekler. Durum satırı sayılarını da kaydeder; uç nokta yanıt vermediğinde `ccam usage` bu sayıları kullanır ([durum satırı toplayıcısı](#the-status-line-collector)).

`ccam statusline install` seçenek almaz; her hesabın `settings.json` dosyasına `ccam statusline` komutunu yazar. Bu komut, Claude Code'un durum satırı JSON'unu standart girdiden okur. Komutun tek seçeneği `--wrap <command>`: ilk çıktı satırının başına hesap adı eklenecek, var olan bir durum satırı komutunu belirtir. İki komut da `--dry-run` seçeneğini `` --dry-run is not supported by `ccam statusline`; nothing was changed `` mesajıyla reddeder.

## Tokenlar ve maliyetler: `ccam ccusage`

`ccam usage` bir hesabın her limitin ne kadarını kullandığını gösterir. [ccusage](https://ccusage.com) ise Claude Code'un konuşma günlüklerindeki tokenları ve tahmini maliyetleri sayar. Tek başına çalıştırıldığında Claude Code günlüklerini yalnızca `~/.claude` ve `~/.config/claude` klasörlerinde (ya da `CLAUDE_CONFIG_DIR` değişkeninin gösterdiği klasörlerde) arar; bu yüzden görebildiği tek ccam hesabı, `~/.claude` konumunda yerinde içe aktarılmış hesaptır. `ccam ccusage` ise ccusage'ı, `CLAUDE_CONFIG_DIR` konuşması olan tüm hesapların klasörlerini gösterecek şekilde çalıştırır; böylece tek bir rapor hepsini kapsar:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

Tek başına `ccam ccusage`, tüm hesaplar için ccusage'ın günlük raporunu yazdırır. ccam önce kendi seçeneklerini okur; kendisine ait olmayan ilk argümandan itibaren her şey ccusage'a yazdığınız gibi gider: `daily --breakdown` model başına maliyeti ekler, `claude monthly --json` ise yalnızca Claude Code'u aylık olarak, JSON biçiminde raporlar. `ccam ccusage -- --help` ccusage'ın kendi yardımını gösterir. ccam'in değiştirebileceği tek argüman, `bun x` ve `npx` için `--config` argümanıdır (aşağıda).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

`-a` (`--account`), raporu belirttiğiniz hesaplarla sınırlar; hesapları ad ya da numarayla, virgülle ayırarak veya seçeneği tekrarlayarak verebilirsiniz. `blocks --active` geçerli 5 saatlik bloğu gösterir; her hesabın kendi bloğu olduğu için bu raporda tek bir hesap belirtin.

Bun `PATH` üzerindeyse ccam `bun x --bun ccusage` komutunu çalıştırır: Bun, kurduğunuz `ccusage` programını çalıştırır ya da Node.js başlatmadan npm'den indirir. Bun yoksa ccam, kuruluysa `ccusage` komutunu, değilse onu indiren `npx ccusage@latest` komutunu çalıştırır. Bun ve `npx` bulunduğunuz klasörde değil, ccam'in kendi klasöründe (`~/.local/state/ccam/ccusage`) başlar; böylece bulunduğunuz klasördeki bir proje, `node_modules/.bin` klasörüyle, `package.json` dosyasındaki bir `bin` ile ya da `.npmrc` dosyasındaki bir kayıt deposuyla ne çalıştırılacağını belirleyemez. `ccam --dry-run ccusage`, komutu çalıştırmak yerine o klasöre geçen `cd` ile birlikte yazdırır. Hiçbiri yoksa Node.js, Bun veya ccusage kurmanızı söyler. Linux ve macOS'ta ccusage, ccam'in yerini alır; Windows'ta ccam onu bekler ve onun çıkış koduyla çıkar. WSL'de ccam bir Windows sürücüsündeki `ccusage`, `bun` veya `npx` programını atlar; bu program hesap klasörlerini göremeyen bir Windows programı olarak çalışırdı; orada önce bir Windows `ccusage` programı geliyorsa ccam, Linux'ta kurulu olanı başlatır ya da Bun'ın indirmesini sağlar.

- Rapor, klasöründe konuşma (bir `projects` klasörü) bulunan hesapları kapsar. Hesapların bir grup üzerinden paylaştığı bir konuşma bir kez sayılır.
- `-a` verildiğinde, geçmişini bir grup üzerinden paylaşan bir hesap tüm grubun konuşmalarını da getirir ve ccam bunların kime ait olduğunu söyler: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- Bir araç belirtmezseniz ccusage, bulduğu Codex gibi diğer kodlama araçlarını da raporlar: `ccam ccusage claude daily` yalnızca Claude Code'u kapsar.
- ccam'in çalıştırdığı ccusage, ayarlarını (`ccusage.json`) yalnızca `./.ccusage` konumundan ve hesap klasörlerinden okur. Başka bir dosya için `--config` verin: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Bun ve `npx` ccam'in kendi klasöründe başladığından, siz bir dosya belirtmediyseniz ve `./.ccusage/ccusage.json` varsa ccam bu dosyayı onlara `--config` ile verir; göreli bir `--config` yolunu da tam yola çevirir. Bu durumda ccusage, `--pi-path` gibi diğer göreli yolları ccam'in klasörüne göre okur; bu yüzden bunları tam yol olarak verin.
- ccusage, yolunda virgül bulunan bir klasörü iki ayrı klasör olarak okurdu; bu yüzden ccam böyle bir klasörü reddeder ve hesabın adını verir. O hesabı `-a` ile dışarıda bırakın.
- `ccusage` bir ccam komutu olduğundan ccusage adlı bir hesap `ccam run ccusage` ile başlatılır; `ccam doctor` da bunu hatırlatır.

## İstem başına tokenlar: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

`ccam tokens`, bu bilgisayardaki konuşmalardan son 24 saatte gönderilen ve alınan tokenları önce hesap başına, ardından son 25 istemin her biri için sayar. `--hours` daha geriye bakar, `--limit` kaç istemin listeleneceğini belirler (yalnızca toplamlar için 0) ve `-a` tek bir hesapla sınırlar. Sayıları, zamanları, modelleri ve proje klasörlerinin adlarını gösterir; bir istemin ya da yanıtın metnini asla göstermez. Başka bir programa gerek duymaz; günlük, haftalık veya aylık raporlar için `ccam ccusage` kullanın. Zaman içindeki eğilim için kontrol panelinin [Tokens sekmesi](/features/dashboard#the-tokens-tab), saat ve gün başına tokenları gösterir.

`COST`, tokenların Claude API'sinin liste fiyatlarıyla ABD doları cinsinden maliyetidir. İstek istek hesaplanır: girdi, önbellek okumaları, önbellek yazmaları ve çıktı, yanıtı veren modelin fiyatıyla çarpılır. Karşılaştırmak için bir tahmindir; abonelik bununla faturalandırılmaz. Tutarın yanındaki `+`, fiyatını ccam'in bilmediği bir modele yapılan isteklerin dışarıda bırakıldığını, `-` ise bunların hepsinin böyle olduğunu gösterir. Fiyatlar ccam ile birlikte gelir; bu yüzden `ccam update` yeni modellerin fiyatlarını getirir.

Hesaplar geçmişlerini paylaşıyorsa ccam, Claude Code'un konuşmaya yazdığı hesaba ve taşıdığı her konuşma için kendi tuttuğu nota bakar. İkisinin de hangi hesaba ait olduğunu söylemediği istekler `?` olarak listelenir. Başka bir hesap olarak elle sürdürdüğünüz bir konuşma, yine başladığı hesap adına sayılır.

## Nasıl çalışır

### Sayılar nereden gelir

Sayılar üç yerden gelir:

- Anthropic'in kullanım uç noktası `GET https://api.anthropic.com/api/oauth/usage`; her hesabın kendi girişiyle çağrılır. Herkese açık bir belgesi yoktur ve değişebilir; biçimi değişirse `ccam doctor` haber verir.
- Claude Code'un durum satırı komutuna verdiği ve `ccam statusline` komutunun kaydettiği değerler.
- `usage_source = "claude"` ile Claude Code'un kendi sorgusu ([yukarıda](#usage-from-claude-code-itself)).

ccam tüm hesaplara aynı anda, her birine ayrı ayrı sorar ve bir hesap yanıt verir vermez onun satırlarını yeniden çizer. Bağlanmaya 2 saniye, her hesaba toplamda 3 saniye ayrılır. Başarısız olan ya da zamanında yanıt vermeyen hesap kayıtlı sayılarını gösterir; böylece yavaş bir hesap diğerlerini asla bekletmez. Bir yönlendirme tokenı başka bir yere gönderirdi; bu yüzden ccam yönlendirmeleri izlemez. Bir yanıtın da en fazla 1 MB'ını okur.

<!-- motion:usage-fetch -->

`personal` ve `work` zamanında yanıt verir ve canlı sayılar gösterir. `side` 3 saniyeden uzun sürdüğü için ccam bu hesapta canlı sayılar yerine kayıtlı sayıları gösterir. Ardından ccam her hesap için bir blok çizer ve son satırda adı geçecek hesabı seçer.

Tek bir hesap için ccam şu denetimleri sırayla yapar:

<!-- motion:usage-cache -->

1. `--source cache` verildiyse doğrudan kayıtlı sayılara geçer.
2. `--no-cache` verilmediyse ve `~/.local/state/ccam/usage/<name>.json` içinde 60 saniyeden kısa süre önce ölçülmüş canlı bir sonuç varsa bu sonuç kullanılır, ama şimdiki zamana göre değerlendirilir: o zamandan beri sıfırlanmış bir pencere %0 görünür, saatin ilerisine tarihlenmiş bir dosya da taze sayılmaz. `ccam usage` komutunu art arda iki kez çalıştırırsanız hesap başına yalnızca bir istek harcanır.
3. ccam girişi `.credentials.json` dosyasından (ya da macOS Anahtar Zinciri'nden) değiştirmeden okur ve yalnızca `claudeAiOauth` bölümüne bakar. Abonelik girişi yoksa `not logged in`, `.claude.json` bir API anahtarı içeriyorsa `no limits (API)` görünür. Yenileme tokenının süresi dolmuş ya da Claude Code'un sildiği bir girişte `` login expired → `ccam login <name>` `` görünür ve bu hesap sorgulanmaz.
4. Süresi dolmuş erişim tokenı kullanılmaz. `--refresh` verilmediyse hesap, kayıtlı sayılarını ``access token expired; `ccam <name>` renews it when it starts`` notuyla gösterir.
5. Bunların dışında ccam uç noktayı çağırır. 401 veya 403 süresi dolmuş giriş sayılır (`login expired: authentication failed (401)`); başka bir durum kodu ya da okunamayan bir yanıt hata sayılır. İki durumda da kayıtlı sayılara dönülür. Ctrl+C ile kesilen bir sorguda `cancelled` yazar. 429, uç noktanın bu hesap için çok fazla istek aldığını gösterir: ccam yeniden sorma zamanını (`Retry-After` ya da 5 dakika, en fazla bir saat) `<name>.pause` dosyasına yazar, kayıtlı sayıları `rate limited by the usage endpoint; asking again after 15:10` notuyla gösterir ve o zamana kadar bu hesap için uç noktayı `--no-cache` ile bile çağırmaz. Hemen yeniden sormak hız sınırını yalnızca uzatırdı.
6. Geçerli bir yanıt, ölçüldüğü zamanla birlikte `<name>.json` dosyasına yazılır.

Kayıtlı sayılar için ccam en yeni kayıtlı sorguyu (`<name>.json` ya da Claude Code sorgularından gelen `<name>.claude.json`) alır; `<name>.statusline.json` bu sorgudan sonra yazılmışsa durum satırının 5 saatlik ve haftalık pencerelerini sorgunun üzerine yerleştirir. Durum satırında bulunmayan model pencereleri, sorgunun kaydettiği gibi kalır. Sayılar kaydedildikten sonra sıfırlanmış bir pencere %0 görünür; eski yüzde artık geçerli değildir. Örnekteki `personal` hesabının sıfırlanma zamanı olmadan `0%` göstermesinin nedeni budur.

Uç noktanın iki yanıt biçimi vardır. Yeni biçimde `session` (5 saatlik), `weekly_all` ve `weekly_scoped` (model başına) girdilerini içeren bir `limits` dizisi bulunur. Eski biçimde ise `five_hour`, `seven_day`, `seven_day_opus` ve `seven_day_sonnet` nesneleri vardır. ccam ikisini de okur: `limits` dizisi önceliklidir, eski nesneler de onun kapsamadığı yerleri doldurur. Hiç limit içermeyen bir yanıt, değişmiş biçim olarak bildirilir ve `ccam doctor` bunu size söyler.

### Limit kaydı

Claude Code bir turu kullanım limitinde durdurduğunda [ccam eklentisinin](/docs/install#claude-code-plugin) hook'u reddedilen isteği konuşmadan okur: hangi pencerenin dolduğunu (5 saatlik, haftalık, Opus, Sonnet veya Fable) ve ne zaman sıfırlanacağını. Bu bilgiyi `~/.local/state/ccam/usage/<name>.limit.json` dosyasına yazar. ccam bu kaydı, hangi kaynaktan gelirse gelsin bildiği her şeyin üzerine koyar: kayıtlı sayılar ne kadar eski ya da düşük olursa olsun kayıttaki her pencere sıfırlanana kadar %100 sayılır. Böylece `ccam next --auto`, `ccam pick`, `--fallback` ve [`auto_switch`](/features/auto-switch) hesabı o zamandan önce yeniden seçmez.

Limit, sıfırlanma zamanından önce de sona erebilir; örneğin bir limit sıfırlama hakkı kullandığınızda (Claude Code'da `/limit-reset`). Bu yüzden kullanım uç noktasına limitten en az 5 dakika sonra yapılan (ccam'in ya da Claude Code'un) bir sorgu o pencereyi %100'ün altında gösteriyorsa, o pencere için kayda üstün gelir. Durum satırı burada sayılmaz. 5 dakikalık süre, az önce reddedilmiş bir hesabın limiti henüz yansıtmayan sayılara bakılarak yeniden seçilmesini önler.

Başka bir bilgi yoksa hesabın gösterdiği tek şey kayıttır (`-v` ile `source: the usage limit Claude Code reported`). Hook, gözetimsiz oturumlar (`-p` çalıştırmaları ve arka plan oturumları) için kayıt yazmaz; ancak `ccam agent` kendi çalıştırmalarının takıldığı limitleri kaydeder. Bir kuruluşun koyduğu ve yöneticilerinin her an kaldırabileceği durdurmalar için de (örneğin kuruluşun kullanımı bittiğinde ya da bir grubun limiti $0 olduğunda) kayıt yazılmaz. `ccam login` ile başka bir Claude hesabına giriş yaptığınızda kayıt silinir; dosyayı silerseniz de kayıt temizlenir.

### Tokenları yenileme

Yenileme tokenları her yenilemede değişir: birini yenilediğinizde yeni bir yenileme tokenı alırsınız ve eskisi geçersiz olur. Claude Code aynı hesapla çalışırken ccam girişi yenileseydi o oturumdan çıkış yapılırdı. Bu yüzden `ccam usage` tokenları yalnızca okur; `--refresh` vermedikçe asla yazmaz.

ccam macOS Anahtar Zinciri'ne asla yazmaz. Oradaki süresi dolmuş bir giriş için Claude Code'u hesabın klasöründe, [yukarıda](#usage-from-claude-code-itself) anlatılan istekle başlatır: Claude Code girişi başlarken kendi kilitleri altında yeniler; böylece hesabın çalışan oturumlarında giriş açık kalır. ccam ardından yenilenen tokenla kullanım uç noktasına sorar. Bir girişin aynı anda yalnızca bir yenilemesi çalışır ve `ccam rename`, `remove` ile `logout` bu sırada reddeder. Ctrl+C sonrasında başlamış bir yenileme, ccam Claude Code'dan çıkmasını istemeden önce 5 saniye daha alır. Giriş bundan sonra da süresi dolmuş görünüyorsa hesapta `token not renewed: still expired after running Claude Code` görünür.

`.credentials.json` içindeki bir giriş için ccam:

1. düz `claude` bu girişi ccam'in haberi olmadan kullanıyor olabileceği için `ccam import` ile yerinde kaydedilmiş hesapları reddeder;
2. iki ccam süreci aynı tokenı birlikte yenilemesin diye `~/.local/state/ccam/locks/profile-<name>.refresh.lock` kilit dosyasını alır; kilit tutulurken hesapta `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)` görünür. `ccam rename`, `remove` ve `logout` da bu kilidi alır ve bir yenileme sürerken reddeder;
3. kilit altındayken hesabın bir oturumu çalışıyorsa reddeder; oturumun nasıl başlatıldığı önemli değildir (ccam üzerinden, düz `claude` ile, bir IDE'den ya da bir arka plan oturumu ve onun arkasında girişi kendisi yenileyen daemon). Tokenı başka bir süreç zaten yenilemişse isteği atlar;
4. Claude Code hesap klasöründe kendi yenileme kilitlerini (`.oauth_refresh.lock`, `<folder>.lock`) tutuyorsa hiçbir şey göndermez: Claude Code o anda girişi yeniliyordur;
5. yenileme tokenını token uç noktasına gönderir ve yanıtı, Claude Code'un kendi yenilemelerine tanıdığı süre olan 30 saniyeye kadar bekler. Gönderilmiş bir istek Ctrl+C ile bile asla kesilmez: sunucu yenileme tokenını çoktan değiştirmiş olabilir ve yeni giriş yalnızca bu yanıtla gelir. Ctrl+C ya da bir kapanma sinyali (hangup) diğer sorguları bitirir; ccam yanıt kaydedildikten sonra çıkar (Ctrl+C sonrasında 130 koduyla);
6. Claude Code'un yazma kilidi (`.storage-write.lock`) altında kaydeder ve `.credentials.json` dosyasının o anki hâlinde yalnızca token alanlarını değiştirir: Claude Code'un bu arada yazdıkları (örneğin bir MCP girişi) kalır, Claude Code'un bu arada yenilediği bir giriş korunur ve yapılmış bir çıkış asla geri alınmaz. Yanıt yeni yenileme tokenının ömrünü bildiriyorsa bu değer, Claude Code'un yaptığı gibi `refreshTokenExpiresAt` olarak saklanır.

Yenileme gerçekleşmezse nedeni hesap satırında ya da kayıtlı sayıların üstünde yazar: örneğin `token not renewed: a session is running`. İstek gönderildiği hâlde yanıtı kullanılamadıysa ya da kaydedilemediyse `login may be lost: …` görünür ve Claude Code ardından sizden giriş yapmanızı isterse `ccam login <name>` çalıştırmanız önerilir.

### Durum satırı toplayıcısı

Claude Code durum satırı komutunu çalıştırır ve ona boruyla bir JSON belgesi gönderir. ccam bu belgeden model adını ve `rate_limits` değerini okur:

<!-- motion:usage-statusline -->

1. ccam hesabı, Claude Code'u başlatırken kendisinin ayarladığı `CCAM_PROFILE` değişkeninden bulur; bu değişken yoksa `CLAUDE_CONFIG_DIR` değerini hesap klasörleriyle eşleştirir.
2. ccam `rate_limits.five_hour` ve `rate_limits.seven_day` değerlerini okur. API anahtarlı hesaplarda ya da oturumun ilk yanıtından önce JSON'da limit bilgisi bulunmaz; bu durumda hiçbir şey kaydedilmez.
3. ccam `~/.local/state/ccam/usage/<name>.statusline.json` dosyasını yazar. Uç nokta yanıt vermediğinde `ccam usage` bu dosyayı kullanır.
4. ccam `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>` yazdırır. Model bilinmiyorsa yazılmaz, kullanımı bilinmeyen pencere de yazılmaz; kaydedilen sayılarda Fable penceresi varsa (sıfırlanma zamanı geçmemişse) `Fable <bar> N% ↻<left>` bunların ardından gelir. Bir pencerenin ileride bilinen bir sıfırlanma zamanı yoksa `↻` kısmı yazılmaz. `--wrap` verildiyse komutunuzu aynı girdiyle `sh -c` üzerinden çalıştırır ve çıktısını Claude Code'un bir durum satırını gösterdiği gibi yazdırır: boş olmayan her satırı yazar ve ilk satırın başına `[name]` ekler. Başarısız olan bir komutta yalnızca hesap adı görünür. Windows'ta komutu Claude Code'un yaptığı gibi çalıştırır: Git Bash kuruluysa onunla, değilse PowerShell ile.
5. 5 saatlik ya da haftalık kullanım %90 veya üzerindeyse ve başka bir hesap varsa satırın altındaki ikinci satırda `→ ccam next --auto --continue` görünür, örneğin `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. Sarmalanan bir komutun çıktısına bu ipucu eklenmez.

Sarmalanan komutun kendine ait bir süre sınırı yoktur: Claude Code bir durum satırı komutuna 10 dakika tanır ve daha yeni bir güncelleme başladığında çalışmakta olanı durdurur; böylece yavaş bir komut ccam olmadan nasıl görünecekse öyle görünür. Claude Code ccam'i sonlandırdığında komut da sona erer (Linux ve macOS'ta başlattığı tüm süreçlerle birlikte).

`ccam statusline install`, her hesabın `settings.json` dosyasına `statusLine` yazar ve nesnenin `padding`, `refreshInterval` ve `hideVimModeIndicator` gibi diğer anahtarlarını korur. Hesabın zaten bir durum satırı komutu varsa ccam onu `--wrap '<old command>'` olarak, Windows'ta ise iki kabukta da tırnak gerektirmeyen `--wrap-base64 <base64>` olarak saklar. Durum satırı zaten ccam çalıştırıyorsa (başka bir yoldan ya da eski bir sürümün yazdığı gibi tırnaklanmış olarak), ccam onu sarmalamak yerine değiştirir ve sarmaladığı komutu korur.

Windows'ta ccam'in yolu, hem Git Bash'in hem PowerShell'in anladığı biçimde eğik çizgilerle ve ev klasörü için `~` ile yazılır (`~/.local/bin/ccam.exe statusline`). Tırnak gerektiren bir yol, Claude Code'un kullandığı kabuğa göre tam olarak yazılır: Git Bash için `'…'`, PowerShell için `& '…'`. Bir grubun paylaştığı `settings.json` dosyası, bağlantısı aracılığıyla bir kez yazılır; böylece gruptaki her hesap aynı ayarı alır. Komutu yeniden çalıştırırsanız zaten ccam kullanan dosyalar için `(already set)` yazdırılır.

## Güvenlik ve uç durumlar

- `ccam usage`, `--refresh` vermedikçe token dosyalarını asla değiştirmez. Erişim tokenının süresi dolduysa hesabı bir kez `ccam <name>` ile çalıştırın, Claude Code tokenı yeniler. Süresi tamamen dolmuş bir giriş için `ccam login <name>` gerekir.
- `--refresh`, çalışan bir hesabın (Claude Code ccam olmadan başlatılmış olsa bile) ya da içe aktarılmış bir hesabın giriş dosyasına asla dokunmaz; Anahtar Zinciri girişlerini Claude Code'a bırakır. Yenileme reddedilirse kayıtlı sayılar, nedeniyle birlikte gösterilir (`token not renewed: …`).
- Kullanım uç noktasının herkese açık bir belgesi yoktur ve değişebilir. Değişirse kayıtlı sayıları görmeye devam edersiniz; `ccam doctor` da biçim değişikliğini bildirir.
- Ne kayıtlı sayı ne de yanıt varsa hesap satırında `lookup failed:` ve nedeni görünür; örneğin `--source cache` ile `no saved usage`.
- Önbellek dosyaları yalnızca yüzdeleri ve sıfırlanma zamanlarını tutar; asla token tutmaz.

## İlgili

- [ccam hesabı nasıl seçer](/docs/account-selection)
- [Limit dolduğunda devam etme](/features/next)
- [Otomatik hesap değiştirme](/features/auto-switch)
- [Claude Code kullanım limitine ulaştığında ne yapmalı](/guides/usage-limit-workflow)
- [Komut başvurusu](/docs/commands)
