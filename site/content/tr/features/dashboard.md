---
title: "Kontrol paneli"
description: "ccam terminalde hesaplar, gruplar, klasör kuralları, uzantılar ve denetimler için tam ekran bir kontrol paneli açar; her değişiklikten önce planı görürsünüz."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

`ccam` komutunu argümansız çalıştırdığınızda, standart girdi ve çıktı bir terminale bağlıysa tam ekran bir kontrol paneli açılır; değilse `ccam list` çıktısı yazdırılır. Panel her hesabı kullanımı ve gruplarıyla birlikte gösterir; komutların yaptığı işleri de yapar: başlatma, hesap ekleme, giriş yapma, grupları değiştirme, klasör kuralı belirleme, arka plan oturumlarını listeleme, denetleme ve onarma. Bir hesabı başlattığınızda ya da bir arka plan oturumuna bağlandığınızda panel kapanır. Hesap ekleme ve giriş ise terminali kısa bir süreliğine devralır, ardından kontrol paneli geri gelir.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Sekme adlarının altındaki satır, açık sekmenin ne işe yaradığını tek cümleyle anlatır. Daha geniş bir terminalde Accounts sekmesi her hesabın e-posta adresini de gösterir. Terminal yaklaşık 92 sütun veya daha genişse, hangi sekmede olursanız olun sekme satırının sonunda [`auto_switch`](/features/auto-switch) ayarının açık olup olmadığı görünür (Linux ve macOS; Windows bu ayarı yok sayar); ayarı [Settings sekmesi](#the-settings-tab) açar veya kapatır. Ayar açıksa Health sekmesi, ayarın çalışması için hâlâ eksik olanları listeler: Claude Code 2.1.214 veya üstü ve Claude aboneliğiyle giriş yapan her hesapta ccam eklentisinin açık olması. [Öncelikler](/docs/account-selection#priority) açıkken sekme satırı, yer varsa `priority on` da der; Accounts sekmesine `Prio` sütunu eklenir (öncelik yoksa `-`). Hesaplar varsayılan dışında bir [stratejiyle](/docs/account-selection#choosing-by-usage) seçiliyorsa sekme satırı, yer varsa stratejinin adını da yazar: `by weekly reset`, `by 5-hour reset` veya `by balance`. Terminal dar olduğunda önce `priority on`, sonra strateji adı satırdan düşer.

Kontrol paneli her açılışta arka planda GitHub'a daha yeni bir ccam sürümü olup olmadığını sorar. İlk kare bu yanıtı beklemez; çevrimdışıysanız hiçbir şey gösterilmez. Yeni sürüm varsa başlığın altındaki bir satır güncellemeyi önerir:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` önce onay ister, sonra [`ccam update`](/features/update) gibi günceller: sürüm SHA-256 sağlama toplamlarıyla doğrulanır ve ccam'in yerine tek adımda geçer. İçinde bulunduğunuz panel hâlâ eski sürümdür; çıkıp `ccam` komutunu yeniden başlatın. Güncelleme buradan yapılamıyorsa (örneğin ccam `.deb` paketiyle kurulduysa) kontrol paneli `ccam update` komutunun verdiği yönlendirmeyi gösterir ve güncelleme satırı ekranda kalır.

İlk kare yalnızca `config.toml` dosyasından çizilir ve 100 ms'nin çok altında ekrana gelir; kullanım sayıları her hesap yanıt verdikçe dolar. Her limitin kendi sütunu vardır: 5 saatlik pencere, tüm modeller için haftalık pencere ve Fable'ın kendi haftalık penceresi. `-`, hesapta böyle bir pencere olmadığını gösterir. Sütun, kullanılan yüzdeyi ve pencerenin sıfırlanmasına kalan süreyi (`1h 40m`, `3d 6h`) gösterir; panel açık kaldıkça bu süre geri sayar. Terminal yaklaşık 94 sütun veya daha genişse yüzdenin önüne bir çubuk da çizilir. Yüzde %80'de sarıya, %100'de kırmızıya döner. `↻`, kullanılmamış bir limit sıfırlama hakkı olan hesabı işaretler; bu hakkı Claude Code'da `/limit-reset` ile kullanabilirsiniz. ccam bunu yalnızca Claude Code'un o hesabın klasöründe son çalıştığında kaydettiği bilgiden öğrenir; bu çalışmanın da son üç gün içinde olması gerekir. Bu yüzden işareti olmayan bir hesapta da böyle bir hak olabilir ve panel kaç hak olduğunu bilemez. Bir sorgu başarısız olursa önbellekteki değerler soluk gösterilir. Claude Code'un dolu bildirdiği bir pencere sıfırlanana kadar %100 görünür.

Erişim tokenının süresi dolmuş bir hesap (birkaç saat kullanılmadığında olur) önce önbellekteki değerlerini soluk gösterir; ccam bu arada tokenı, [`ccam usage --refresh`](/features/usage#expired-logins) gibi yeniler ve ardından güncel değerleri gösterir. Token yenilenemezse değerler soluk kalır; hiç değer yoksa soluk bir `⚠ token expired` görünür. Örneğin macOS Anahtar Zinciri dışında ccam, çalışan bir hesabın girişini yenilemez. Başka bir hesabın klasörü aynı girişi tutuyorsa ccam onu yalnızca siz `r` tuşuna bastığınızda yeniler, çünkü yenileme öbür hesabın oturumunu kapatır. `⚠ login expired` ise hesabın `ccam login` ile yeniden giriş yapması gerektiğini bildirir.

İki veya daha fazla hesap varsa tablonun üstündeki satır, bütün hesapların limitlerinin ne kadarının kullanıldığını gösterir: her pencere için, o pencereyi bildiren hesapların yüzde ortalaması alınır; limitine ulaşmış hesap %100 sayılır. `All accounts (2 of 3)`, bir hesabın verisi olmadığı anlamına gelir (hâlâ yükleniyor, çıkış yapılmış ya da API anahtarlı bir hesap); Fable için yalnızca Fable penceresi olan hesaplar sayılır. Yaklaşık 75 sütundan dar bir terminalde bu satır yüzdeleri çubuksuz gösterir, yaklaşık 62 sütunun altında ise `All (2 of 3)` ile başlar. Hesapların hepsi ekrana sığmadığında bu satır ve sütun başlıkları hesapların üstünde sabit kalır; `↑ 2 more` ve `↓ 1 more` görünmeyen hesapları sayar.

## Sekmeler

| Sekme | Gösterdikleri | Tuşlar |
| --- | --- | --- |
| Accounts | numara, ad, e-posta; sıfırlanmalara kalan süreyle birlikte 5 saatlik, haftalık ve Fable kullanımı; son kullanım, gruplar. `✔` varsayılan hesap, `▸` bu klasörün hesabı, `•` çalışıyor (ccam olmadan başlatılan Claude Code da sayılır: düz `claude`, bir IDE, arka plan oturumları ve bunların daemon süreci), `↻` kullanılmamış bir limit sıfırlama hakkı var | aşağıda |
| Agents | [`ccam agents`](/features/agents) komutunun listeledikleri: tüm hesapların arka plan oturumları ve açık oturumları; durumları, klasörleri ve başlama zamanlarıyla (aşağıda) | `enter` bağlanır (`ccam attach` gibi), `x` durdurur, `r` yeniden yükler |
| Tokens | saat veya gün başına gönderilen ve alınan tokenlar, bütün hesapların ya da tek bir hesabın, grafik ve tablo olarak (aşağıda) | `d` saat veya gün, `a` sonraki hesap, `↑`/`↓` gezinir, `r` yeniden sayar |
| Groups | her grup, neleri paylaştığı ve hesapları; ayrıca hiçbir grupta olmayan hesaplar | `enter` düzenler, `n` yeni grup oluşturur, `e` yeniden adlandırır, `x` kaldırır |
| Folders | [`ccam folder`](/features/folder) kuralları ve burada geçerli olan kural; klasöre sembolik bağlantı üzerinden gelmiş olsanız bile (yeni kurallar, bağlantılar çözülerek saklanır) | `n` bu klasöre bir hesap atar, `enter` değiştirir, `x` kaldırır |
| Extensions | [`ccam ext`](/features/ext) komutunun gösterdikleri: her uzantı bir kez ve geldiği gruplarla; `off:` ile bir eklentinin açık olmadığı hesaplar, hesabın yalnızca bu klasörde geçerli kendi sunucuları, `This folder's project` ve hiçbir hesaba ait olmayan sorunlar | `r` yeniden yükler |
| Sign-ins | her hesabın hâlâ giriş yapması gereken MCP sunucuları; giriş bağlantısı ve durumuyla (aşağıda) | `enter` bağlantıyı açar, `o` bekleyen tüm bağlantıları açar, `p` yönlendirme URL'sini yapıştırır, `x` atlar, `r` yeniden denetler |
| Health | [`ccam doctor`](/features/doctor) komutunun bildirdikleri, her hesap için bir kutuda (aşağıda) | `f` seçili kutuyu onarır, `F` hepsini onarır (`doctor --fix`), `↑`/`↓` kutular arasında gezinir |
| Settings | [önceliklerin](/docs/account-selection#priority) açık olup olmadığı, hesapların [kullanıma göre nasıl seçildiği](/docs/account-selection#choosing-by-usage) ve [`auto_switch`](/features/auto-switch) ayarının açık olup olmadığı (aşağıda) | `↑`/`↓` gezinir, `enter` açar, kapatır ya da seçer |

`←`/`→` veya `Tab` sekmeler arasında geçer, `?` açık sekmenin tuşlarını listeler. `r` kısa süreli önbelleği atlayıp süresi dolmuş erişim tokenlarını yenileyerek kullanımı tazeler; Agents, Tokens, Extensions, Sign-ins ve Health sekmelerini de yeniden yükler. `q` veya `Esc` panelden çıkar. Gönderilmiş bir yenileme isteği varsa çıkış ya da bir hesabı başlatma onu bekler: sunucu yenileme tokenını değiştirmiş olabilir ve girişi yalnızca sunucunun yanıtı taşır.

## Accounts sekmesindeki tuşlar

| Tuş | Ne yapar |
| --- | --- |
| `Enter` | Seçili hesapla Claude Code'u başlatır |
| `1`–`9` | O numaralı hesaba gider; 12 için `1` `2` tuşlarına hızlıca basın. Yalnızca `Enter` başlatır |
| `↑`/`↓`, `k`/`j` | Seçimi taşır |
| `n` | [`ccam next --auto`](/features/next) komutunun seçeceği hesabı başlatır ([nasıl seçildiği](/docs/account-selection#choosing-by-usage)) |
| `o` | Seçeneklerle başlatır: `--continue`, `--resume`, başka argümanlar ya da kuru çalıştırma |
| `u` | Kullanım ayrıntıları: sıfırlanma zamanlarıyla birlikte 5 saatlik, haftalık ve model pencereleri, hesapta kullanılmamış bir limit sıfırlama hakkı olup olmadığı ve sayıların nereden geldiği |
| `a` | Hesap ekler (aşağıdaki sihirbaz) |
| `l` | Yeniden giriş yapar |
| `s` | Hesabın gruplarını seçer |
| `d` | Hesabı varsayılan hesap yapar |
| `f` | Hesabı bu klasörün hesabı yapar |
| `e` | Hesabı yeniden adlandırır |
| `c` | Hesabın kısayol komutunu ayarlar veya kaldırır |
| `p` | Hesabın [önceliğini](/docs/account-selection#priority) ayarlar: 1 veya daha büyük, küçük sayı önce kullanılır; boş bırakırsanız öncelik yoktur. Öncelikler yalnızca [Settings sekmesinde](#the-settings-tab) açıkken geçerlidir |
| `x` | Hesabı kaldırır (önce sorar, Hayır seçili gelir) |

## Health sekmesi

Health sekmesi, açtığınızda [`ccam doctor`](/features/doctor) denetimlerini çalıştırır ve aynı görünümü çizer: önce her hesabın işaretini gösteren bir satır, ardından her hesap için bir kutu. Kutudaki her satır denetlenen bir alanı gösterir; önce `Folder`, `Login` ve `Share links` gelir. Satırlar `✔` sorun yok, `ℹ` bilgi, `⚠` uyarı veya `✘` hata ile işaretlenir; böylece hangi hesabın nerede sorunu olduğunu bir bakışta görürsünüz. Hiçbir hesaba ait olmayan bulgular `General` kutusuna girer.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` kutudan kutuya geçer; seçili kutunun kenarlığı vurgu rengindedir. `f` yalnızca seçili kutuyu `ccam doctor --fix` gibi onarır: bir hesabın kutusunda yalnızca o hesabı, `General` kutusunda ise hiçbir hesaba ait olmayan bulguları (eklenti yolları ve kısayollar) onarır; diğer hesaplar yalnızca yeniden denetlenir. Onarmadan önce sorar (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``). Onarılacak bir şey olmayan kutu için yalnızca `nothing to repair in <name>` yazar. `F`, `ccam doctor --fix` gibi her şeyi bir kerede onarır; `r` yeniden denetler.

## Agents sekmesi

Agents sekmesi, [`ccam agents`](/features/agents) komutunun yazdırdıklarını gösterir: tüm hesapların arka plan oturumlarını ve açık oturumlarını, her birinin ait olduğu hesapla birlikte. Sekmeyi ilk açtığınızda, `r` tuşuna bastığınızda, bir oturum durdurulduktan sonra ve yapılandırma değiştiğinde tüm hesapların Claude Code'una aynı anda sorar (`claude agents --json`, her biri için 15 saniyelik zaman aşımıyla). Hepsi yanıt verene kadar `Asking every account's Claude Code for its sessions…` yazar.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State`, `ccam agents` çıktısında olduğu gibi arka plan oturumunun durumunu ve sürecinin o an ne yaptığını gösterir; etkileşimli bir oturumda `open` yazar. Bir hesap sorgulanamazsa listenin altındaki `✘` satırı Claude Code'un ne dediğini gösterir (yukarıdaki örnekte ajan görünümü kapalı olan `lab` hesabı gibi). Biten arka plan oturumları listelenmez (`ccam agents --all` onları da listeler). Tüm hesaplar yanıt verdiği hâlde hiçbirinde oturum yoksa sekmede ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` yazar. Dar bir terminalde sekme önce `Started`, sonra `Name`, sonra `Folder` sütununu gizler ve uzun klasör yollarını soldan kısaltır.

Bir arka plan oturumunda `Enter`, kontrol panelini kapatır ve oturumu `ccam attach <id>` gibi kendi hesabıyla bu terminalde açar; panel geri gelmez (Claude Code'da `←` ajan görünümüne, `Ctrl+Z` kabuğa götürür). Açık oturumların kimliği olmadığından `Enter` ve `x` bunlarda yalnızca bir arka plan oturumu gerektiğini söyler. `x` önce sorar ve `No, keep it` seçili gelir: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Evet derseniz ccam o hesapla `claude stop <id>` komutunu çalıştırır, ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` ya da neden durduramadığını yazar ve listeyi yeniden okur.

## Tokens sekmesi

Tokens sekmesi, hesapların her saatte kaç token kullandığını ve bunların API fiyatlarıyla maliyetini gösterir; böylece işin ne zaman yapıldığını ve günler içinde nasıl değiştiğini görürsünüz. [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens) komutuyla aynı istekleri, bu bilgisayardaki konuşmalardan sayar: claude.ai kullanımı ve aynı hesapların başka bir bilgisayardaki kullanımı sayıya girmez.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

Grafikte en yeni saat sağda, tabloda ise en üsttedir; `▲` seçili saati işaretler. `Tokens`, `Sent` ile `Received` değerlerinin toplamıdır. `Cost`, bunların Claude API'sinin liste fiyatlarıyla ABD doları cinsinden maliyetidir; karşılaştırmak için bir tahmindir, abonelik bununla faturalandırılmaz. `Sent`, bir isteğin taşıdığı her şeydir: yeni girdi, istem önbelleğinden okunanlar ve önbelleğe yazılanlar. `From cache`, bunun önbellekten okunan payıdır. `d` saatler (son 30 gün) ile günler arasında geçiş yapar, `a` ise bütün hesaplardan tokenı olan her bir hesaba sırayla geçer. `?`, hesabı hiçbir kaynaktan anlaşılamayan istekleri ve kaldırılmış hesapları gösterir. 22 satırdan kısa bir terminalde tablo grafik olmadan gösterilir.

Claude Code eski konuşmaları siler; `cleanupPeriodDays` başka bir şey söylemedikçe bunu 30 gün sonra yapar. Bu yüzden ccam her saatin sayılarını `~/.local/state/ccam/token-hours.json` dosyasında saklar: zamanlar, hesap adları, sayılar ve maliyetler tutulur, bir istemin ya da yanıtın metni asla tutulmaz. Sekmeyi ilk açtığınızda ccam son 30 günü okur, bu birkaç saniye sürebilir; sonrasında yalnızca o zamandan beri gelenleri okur. Sayım, sekmeyi açtığınızda ve `r` tuşuna bastığınızda yapılır; arka planda hiçbir şey çalışmaz. Bu yüzden boşluk kalmaması için sekmeyi en az 30 günde bir açın.

## Sign-ins sekmesi

Her hesabın MCP girişleri kendine aittir; bu yüzden beş hesabın yüklediği bir sunucu beş ayrı giriş ister. Sign-ins sekmesi bu girişlerin hepsini tek ekranda listeler ve sizin yerinize başlatır. Sekmeyi açtığınızda ve `r` tuşuna bastığınızda ccam, geçerli klasörde her hesap olarak aynı anda `claude mcp list` komutunu çalıştırır (her biri için 60 saniyelik zaman aşımıyla) ve komutun `Needs authentication` olarak bildirdiği sunucuları tutar: hesabın kendi sunucuları, klasörün onaylanmış proje sunucuları, eklenti sunucuları ve claude.ai bağlayıcıları. Bir hesabın yalnızca varsayılan `mcp_strategy = "flag"` ayarlı bir gruptan aldığı sunucular listelenmez; çünkü ccam bunları Claude Code'a yalnızca bir oturum başlatırken verir, `claude mcp list` ve `claude mcp login` komutları da onları görmez. `mcp_strategy = "sync"` ayarıyla ya da Remote Control için hesabın `.claude.json` dosyasına kopyalanan grup sunucuları ise listelenir ([MCP paylaşımı](/features/mcp#how-it-works)).

Satırlar her hesap yanıt verdikçe `Checking 3 accounts…` satırının altında belirir. Tüm hesaplar yanıt verince ccam her satır için o satırın hesabı olarak `claude mcp login <server> --no-browser` komutunu çalıştırır, aynı anda en fazla altı tane; diğerleri yer açılana kadar `queued` gösterir.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Her bağlantı bir terminal köprüsüdür; çoğu terminal bunu Ctrl+tıklama veya Cmd+tıklama ile açar. `Enter` seçili bağlantıyı tarayıcıda açar, `o` ise önce sorar, sonra bekleyen tüm bağlantıları açar; ccam kendiliğinden hiçbir tarayıcı sekmesi açmaz. Claude Code tarayıcıyı beş dakika bekler ve durum bu süreyi geri sayar. Süre dolunca ccam girişi yeniden başlatır ve satır yeni bir bağlantı alır; bu, kontrol paneli açık kaldığı sürece devam eder.

Tarayıcıda onay verdikten sonra satır `✓ signed in` durumuna geçer. ccam bunu girişin nasıl bittiğinden değil, hesabın kaydettiği tokendan anlar. Bir giriş önce sunucunun mevcut tokenını iptal eder; bu yüzden ccam girişi yalnızca hesabın tokenı olmayan bir sunucu için başlatır ve her başlatmadan hemen önce bunu yeniden denetler. Hesabın girişlerini okuyamazsa satır bunun yerine başarısız olur. ccam bir sunucu için herhangi bir giriş başlatmadan önce hesabın o sunucu için zaten tokenı varsa, örneğin sunucunun adresi token kaydedildikten sonra değiştiyse, sunucu bağlantı almaz; satırında `has a token already; sign in again with /mcp in Claude Code` yazar.

Başarısız bir satır `✗` ve nedenini anlatan tek bir satır gösterir. Her biri kendi başlangıcından iki buçuk dakikadan kısa süre sonra gelen art arda üç zaman aşımı da satırı bu şekilde sonlandırır. `x` bir girişi bir sonraki denetime kadar atlar; `r` tüm hesapları yeniden denetler, başarısız ve atlanmış satırları yeniden başlatır.

Bir claude.ai bağlayıcısı Claude hesabına bağlıdır; bu yüzden aynı Claude hesabı olan hesaplar tek bir bağlayıcı satırını paylaşır. Bağlayıcının bağlantısı, tarayıcı o anda hangi claude.ai hesabıyla oturum açmışsa o hesapla giriş yapar; bu nedenle satır hangisinin kullanılacağını söyler (`sign in to claude.ai as me@work.example first`) ve `o` bağlayıcı bağlantılarını dışarıda bırakır: her birini `Enter` ile açın. ccam bir bağlayıcı girişinin bittiğini göremez. `Enter` bağlantıyı açınca durum `open link` değerinden `opened` değerine geçer; bir sonraki denetim, girişi yapılmış bir bağlayıcıyı artık listelemez ve bağlayıcı Claude Code'un bir sonraki başlatılışından itibaren çalışır.

SSH ile bağlandığınız bir makinede tarayıcı başka bir bilgisayarda çalışır. Onay verdikten sonra tarayıcı açılmayan bir `http://localhost:…/callback?code=…&state=…` adresine gider ve sekme `On a remote machine, press p and paste the address from the browser after approving.` iletisini gösterir. `p` bu adresi alır ve bekleyen girişe iletir. ccam önce adresin seçili satırın geçerli bağlantısına ait olduğunu denetler; başka bir satırın ya da süresi dolmuş bir bağlantının adresini `this redirect URL belongs to another sign-in or an expired link` iletisiyle reddeder. Bağlayıcıda yapıştırılacak bir adres yoktur.

Girişler siz başka sekmelere bakarken de sürer. Kontrol paneli kapanınca durur; bir hesap eklemek ya da giriş yapmak için terminali devrettiğinde de durur. Denetlenemeyen bir hesap için listenin altına `could not check: claude mcp list did not finish within 1m0s` gibi bir satır eklenir. Hiçbir girişe gerek yoksa sekme `Every account is signed in to every MCP server it loads.` iletisini gösterir.

## Settings sekmesi

Settings sekmesi, tek bir hesabı değil bütün hesapları ilgilendiren seçimleri tutar. `↑`/`↓` sekmenin altı satırı arasında gezinir, `Enter` seçili satırı değiştirir. Her değişiklik hemen `config.toml` dosyasına kaydedilir ve durum satırı neyin değiştiğini söyler.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` satırı `use_priority` ayarını açar veya kapatır. Hesabın numarasını Accounts sekmesinde `p` tuşuyla verirsiniz; numaralar yalnızca bu satır açıkken geçerlidir ([Öncelik](/docs/account-selection#priority)). Durum satırı `priority is on: the lowest number with room goes first` veya `priority is off: accounts are chosen by usage alone` der.
- `Choose accounts by` altındaki dört satır [stratejilerdir](/docs/account-selection#choosing-by-usage); işaretli olan geçerlidir. Başka bir satırda `Enter` o stratejiyi seçer ve `auto_strategy` olarak kaydeder: `Most room now` satırı `headroom`, `Weekly reset soonest` satırı `expiring-weekly`, `5-hour reset soonest` satırı `expiring`, `Even weekly use` satırı `balance` olarak kaydedilir. `headroom` varsayılan olduğu için `Most room now` satırını seçmek `auto_strategy` ayarını dosyadan kaldırır. Durum satırı örneğin `accounts are now chosen by weekly reset soonest (expiring-weekly)` der. İşaretli satırda `Enter` hiçbir şey yazmaz. `config.toml` dosyasında ccam'in tanımadığı bir `auto_strategy` değeri varsa hiçbir satır işaretli olmaz; herhangi bir satırı seçmek bu değeri değiştirir.
- `auto_switch` satırı aynı adlı ayarı açar veya kapatır (Linux ve macOS). `Enter` ayarı hemen kapatır. Açmadan önce sorar; çünkü ayar oturumlarınızı hesaplar arasında taşır ve bunun Anthropic'in koşullarına uyup uymadığına siz karar verirsiniz ([ayrıntılar](/features/auto-switch#anthropic-s-terms)). Ayar, ondan sonra başlatılan oturumlara uygulanır. Windows bu ayarı yok sayar: satır soluk gösterilir ve `ignored on Windows` yazar; `Enter` bunu söyler ve hiçbir şey kaydetmez.

## Grupları değiştirme

Groups sekmesinde `Enter` düzenleyiciyi açar: solda öğeler, sağda hesaplar. `Tab` iki taraf arasında geçer, `Space` seçimi açıp kapatır. Hesaplardan birinin zaten başka bir gruptan aldığı öğe, nedeniyle birlikte gri gösterilir; bir öğeyi iki kez alacak hesap da öyle. Bir öğe yalnızca tek bir gruptan gelebilir. `Enter` planı gösterir:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Bir dosya grubun kopyasından farklıysa ccam önce ne yapılacağını sorar (grubunkini koru, benimkini kullan ya da birleştir). Ardından değişiklik arka planda, [`ccam group`](/features/share) ile aynı kodla yürür: önce yapılandırma kaydedilir, sonra her hesabın verisi sırayla taşınır ve orijinaller `.ccam-backup/` klasörüne gider. MCP paylaşımından ayrılan bir hesap, grubun sunucularını kendi `.claude.json` dosyasında tutar.

Çalışan bir hesabın verisini taşıyacak bir değişiklik, hesap plan ekrandayken başlatılmış olsa bile hesabın adı belirtilerek reddedilir. Başka bir ccam süreci grupları değiştirdiği için eskiyen bir plan da `the groups changed while this plan waited; nothing was moved, make the change again` iletisiyle reddedilir. Başka bir ccam süreci grupları değiştirirken yeni bir değişiklik, yeniden adlandırma ya da kaldırma denemesine `another ccam process is changing the groups right now` yanıtı verilir. Yarıda kalmış bir değişiklik varsa bu işlemler, Health sekmesindeki `F` (veya `ccam doctor --fix`) o değişikliği tamamlayana kadar bekler.

## Hesap ekleme

`a`, `ccam add` komutunun terminalde açtığı sihirbazın aynısını açar:

1. Hesap adı.
2. Giriş yöntemi: Claude aboneliğiyle şimdi (tarayıcıda), bir [API anahtarıyla](/features/api) ya da Claude aboneliğiyle daha sonra.
3. API anahtarı seçildiyse: ccam'in anahtarı her başlatmada nereden okuyacağı (`env:NAME` veya `command:COMMAND`), uç nokta, anahtarın nasıl gönderileceği ve model.
4. Katılacağı gruplar; `default` işaretli gelir (henüz grup yoksa `default` grubunun neleri paylaşacağı).
5. İsterseniz bir kısayol komutu.
6. Onaylamanız için bir özet.

`Esc` bir adım geri gider; ilk adımda sihirbazı kapatır.

## Hesap kaldırma

`x` hiçbir şey yapmadan önce sorar (Hayır seçili gelir) ve kaldırmanın ne yapacağını anlatır: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` API anahtarlı bir hesapta iptal edilecek bir giriş yoktur; aynı girişi başka bir hesap da tutuyorsa hesaptan çıkış yapılmaz. İçe aktarılmış bir hesabın klasörü yerinde kalır: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Renkler

Renkler Claude Code'un terminal arayüzündeki rolleri izler; böylece ccam onun yanında yabancı durmaz. Grup adları, adlarından türetilen bir renk alır. ccam terminale arka plan rengini sorar ve açık ya da koyu temayı ona göre seçer. Temayı kendiniz belirlemek için `config.toml` dosyasının en üstüne, ilk `[[group]]`, `[[profile]]` veya `[[folder]]` satırından önce yazın:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

`-daltonized` temaları kırmızı-yeşil renk körlüğü içindir; `-ansi` temaları terminalin kendi 16 rengini kullanır. `NO_COLOR` renkleri kapatır.

## ~/.claude'a eklenenleri kopyalama

Bazı araçlar beceri, eklenti, hook ya da MCP sunucularını `~/.claude` ve `~/.claude.json` içine kurar. Düz `claude` bunları okur, ccam hesapları ise okumaz. Kontrol paneli her açıldığında ccam, bu dosyaları son görüşüyle arka planda karşılaştırır. Hesaplara ulaşacak yeni bir şey varsa, başka hiçbir iletişim kutusu açık değilken bir kez sorar:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` bunları kopyalar. Her öğe, onu paylaşan gruba gider; böylece bütün üyeleri öğeyi bir kez alır. Öğeyi hiçbir gruptan almayan her hesabın klasörüne de kopyalanır. Durum satırı hangi hesapların öğeyi aldığını söyler.
- `2`, `~/.claude` içindekileri not eder ve hiçbir şey kopyalamaz: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` iletişim kutusunu kapatır ve hiçbir şey not etmez; bir sonraki kontrol paneli yine sorar.

İlk seferde ccam'in henüz kaydı yoktur. Bu yüzden iletişim kutusunun başlığı `Copy from ~/.claude` olur ve `~/.claude` içinde olup hesaplarda bulunmayanları listeler. Hiçbir şey değişmeyecekse kontrol paneli bir şey sormaz.

Kopyaladıkları: `settings.json`, `keybindings.json`, `CLAUDE.md`, `agents`, `commands`, `skills`, `plugins`, `output-styles` ve `rules` klasörleri ile `~/.claude.json` içindeki kullanıcı MCP sunucuları. Bunlar, konuşma geçmişi hariç, bir [grubun](/features/share) paylaşabileceği öğelerdir. `~/.claude` içinden kaldırılanları silmez; `hooks/`, `skills/synced/` ve giriş tokenlarını da dışarıda bırakır.

- Bir hesabın değiştirdiği dosya olduğu gibi kalır. ccam bir dosyayı ancak hesaptaki kopya, ccam'in `~/.claude` içinde son gördüğü kopyayla aynıyken değiştirir; aksi halde durum satırı `1 file differs in the accounts and stays as it is` ile biter. `settings.json` ve `keybindings.json` ise birleştirilir: yeni anahtarlar eklenir, hesabın kendi değerleri geçerli olur. Eklenti kayıtlarındaki yollar grubun ya da hesabın klasörünü gösterecek şekilde ayarlanır.
- Bir eklenti marketplace'i (`plugins/marketplaces/<name>`) tek bir checkout'tur; bu yüzden ccam onu ya bütünüyle günceller ya hiç güncellemez: yalnızca hesap, marketplace'in tamamını ccam'in `~/.claude` içinde son gördüğü hâliyle taşıyorsa. Hesap dosyalarından herhangi birini değiştirdiyse marketplace'in tamamı hesaptaki hâliyle kalır; hesapta ccam'in daha önce gördüğü bir marketplace yoksa hiçbiri kopyalanmaz. `~/.claude` içinde yeni olan bir marketplace bütün hesaplara ulaşır.
- Değiştirilen ya da birleştirilen dosya önce, ilgili grubun ya da hesabın klasöründeki `.ccam-backup/<time>/` içine kopyalanır.
- Çalışan bir hesabın `.claude.json` dosyasına, Claude Code da yazıyor olabileceği sürece yazılmaz: MCP sunucuları bekler, durum satırı `MCP servers wait until no session runs in side` der ve oturum bittikten sonraki ilk kontrol paneli yine sorar.
- `~/.claude` ve `~/.claude.json` yalnızca okunur. ccam kaydını `~/.local/state/ccam/claude-home.json` dosyasında tutar.

## Güvenlik ve uç durumlar

- Kontrol paneli komutlarla aynı işlevleri çağırır, dolayısıyla bütün kurallar burada da geçerlidir: veri taşınmadan önce plan gösterilir, çalışan hesaplarda değişiklik reddedilir, yedek alınır ve giriş tokenları hesabından hiç çıkmaz.
- Kontrol panelinin kuru çalıştırması yoktur: ad verilmeden çalıştırılan `ccam --dry-run`, bu klasörün hesabının nasıl başlayacağını yazdırır; bir hesapta `o` ise yalnızca o başlatma için kuru çalıştırma sunar.
- Claude Code başlamadan veya giriş ekranı açılmadan önce terminal eski hâline getirilir.
- Ekran bir iletişim kutusuna yetmeyecek kadar küçükse önce sekmenin satırları gizlenir; satırlar alt satıra kaydırılmaz, `…` ile kesilir. Kısa bir ekranda ardından boş satırlar ve sekme açıklaması da gizlenir; böylece tuş ipuçları satırı görünür kalır. Ekran 40 sütundan dar veya 8 satırdan kısaysa kontrol paneli yalnızca `Too small: ccam needs 40x8 (now 36x7)` gösterir.
- Bir değişiklik, kaldırma, güncelleme veya onarım uygulanırken basılan `Ctrl+C` işlemin bitmesini bekler; durum satırında `ccam quits when it is done.` yazar.
- `U` ccam'i güncelledikten sonra, panel bir hesap eklemeden ya da girişten döndüğünde güncelleme önerisi yeniden çıkmaz.

## İlgili

- [Hesaplar arasında paylaşım](/features/share)
- [Hesap değiştirme](/features/launch)
- [Hesap ekleme](/features/accounts)
- [Tüm hesapların kullanımı](/features/usage)
