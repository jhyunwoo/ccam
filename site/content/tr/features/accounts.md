---
title: "Hesap ekleme"
description: "ccam add ile Claude Code hesabı ekleyin, uzak makinede giriş yapın, mevcut klasörleri ccam import ile kaydedin; hesapları listeleyin, yeniden adlandırın, silin."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Her ccam hesabı, kendi girişi olan ayrı bir Claude Code yapılandırma klasörüdür. `ccam add` yeni bir hesap oluşturup giriş yapar; `ccam import` ise `~/.claude` gibi zaten var olan bir klasörü kaydeder. Hesapları listelemeyi, yeniden adlandırmayı ve kaldırmayı da bu sayfada bulabilirsiniz.

## Kullanım

Bir komutun `<name|number>` aldığı her yerde hesap adını ya da yuva numarasını (`ccam list` çıktısındaki `#` sütunu) verebilirsiniz. `ccam list` ve `ccam completion` hiçbir şeyi değiştirmediği için `--dry-run` kabul eder. Hesapları değiştiren komutlar (`add`, `login`, `logout`, `use`, `rename`, `remove` ve `import`) ise bu seçeneği, kendi adlarını anarak `` --dry-run is not supported by `ccam add`; nothing was changed `` mesajıyla reddeder.

### Yeni hesap ekleme

```sh
ccam add
```

Terminalde seçeneksiz çalıştırılan `ccam add` bir sihirbaz açar. Sihirbaz şu adımlardan geçer:

1. hesap adı (komutta vermediyseniz);
2. hesabın nasıl giriş yapacağı: hemen Claude girişi, API anahtarı ya da daha sonra Claude girişi;
3. hangi gruplara katılacağı; `default` işaretli gelir (henüz hiç grup yoksa `default` grubunun neleri paylaşacağını gösterir);
4. `Create a shortcut command for work? [y/N]`;
5. onaylamanız için bir özet.

`Esc` bir adım geri gider. Özetten sonra ccam hesabı oluşturur; hemen Claude girişini seçtiyseniz giriş sayfasını tarayıcınızda açan `claude auth login` komutunu başlatır.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

`--group`, `--no-group`, `--shortcut` veya `--no-login` seçeneklerinden biri verildiğinde ya da komut terminal olmadan (örneğin bir borudan) çalıştırıldığında sihirbaz atlanır; bu durumda ad vermek zorunludur. ccam her seçeneği şöyle ele alır:

- `--shortcut <command>`: ccam, hiçbir şey oluşturmadan önce komut adını [kısayol kurallarına](/features/shortcuts) göre denetler ve komutu son adım olarak `~/.local/bin` içinde oluşturur. Bu seçenek verilmezse kısayol oluşturulmaz.
- `--group <group>`: hesap `default` yerine bu gruba katılır. Birden fazla gruba katılmak için seçeneği tekrarlayın. `default` yoksa ccam onu oluşturur, ancak henüz var olmayan başka bir grubu reddeder ve `ccam group add` komutunu önerir.
- `--no-group`: hesap hiçbir gruba katılmaz ve hiçbir şey paylaşmaz.
- `--no-login`: ccam hesabı giriş yapmadan oluşturur. Daha sonra `ccam login <name>` ile giriş yapın.
- `--api --key-from <source>`: hesap, Claude girişi yerine API anahtarı kullanır ([API anahtarlı hesaplar](/features/api)).

Hesap adları `a-z`, `0-9`, `-` ve `_` karakterlerinden oluşur, 1 ile 32 karakter uzunluğundadır ve harf ya da rakamla başlar. Ad yalnızca rakamlardan oluşamaz; `ccam 2` 2 numaralı yuva demektir. Ad bir ccam komutu da olamaz (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`); böylece `ccam <name>` hiçbir zaman belirsiz kalmaz.

Eklediğiniz ilk hesap varsayılan hesap olur. `--group` verilmezse yeni hesap `default` grubuna katılır. Bu grubu ilk hesap oluşturur ve grup MCP sunucularını, ayarları, `CLAUDE.md` dosyasını ve uzantıları paylaşır ([hesaplar arasında paylaşım](/features/share)). Windows'ta dosyalar yalnızca Geliştirici Modu'nda bağlanabilir. Bu mod kapalıysa ilk hesap `default` grubunu yalnızca `mcp` ve `extensions` ile oluşturur ve bunu bildirir (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`). Ayarları, belleği veya geçmişi paylaşan bir grubu `--group` ile verirseniz ccam bunu reddeder.

### Uzak bir makinede giriş yapma

SSH üzerinden çalışırken `claude auth login` komutunun tarayıcı tarafı bozulabilir. Claude Code girişi uzak makinedeki bir geri çağırma sunucusunda (`http://localhost:<port>/callback`) bekler; oysa girişi tamamlayan tarayıcı sizin bilgisayarınızda çalışır. Bu adres orada hiçbir yere çıkmaz ve tarayıcı `ERR_CONNECTION_REFUSED` gibi bir hata gösterir. Adres yine de tek kullanımlık kodu taşıdığı için ccam bu kodu yerine ulaştırabilir:

<!-- motion:accounts-relay -->

ccam terminalinizi Claude Code'a devretmez. Claude Code'un standart girdisini bir boruya bağlar ve yazdığınız her satırı bu boruya kopyalar; böylece Claude Code'un `Paste code here` istemine yapıştırdığınız kod da yerine ulaşır. Satır bir geri çağırma adresiyse ccam onu yalnızca şu koşullarda kabul eder: ana makine `localhost`, `127.0.0.1` veya `[::1]` olmalı, port belirtilmeli, yol `/callback` olmalı ve hem `code` hem `state` bulunmalıdır; `http://` yazılmayabilir. Ardından ccam, tarayıcının yapacağı gibi bu adrese sunucunun kendisinden istek gönderir; zaman aşımı 10 saniyedir ve yönlendirmeler izlenmez. İstek, bekleyen `claude auth login` komutunun geri çağırma sunucusuna ulaşır (şemadaki kesikli çizgi). Claude Code kodu alır ve girişi kaydeder (Linux'ta hesap klasöründeki `.credentials.json` dosyasına). Yapıştırılan bir satır, ccam'in başka bir ana makineye bağlanmasına asla yol açamaz.

ccam, giriş başlamadan önce şunu yazdırır:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Kod iletilince `→ Passed the sign-in to Claude Code on this machine.` yazdırır.

Giriş terminalde girdi beklerken ccam terminalin yankısını ve satır modunu kapatır, yazdığınız her karakter için bir `*` gösterir; böylece yapıştırdığınız kod ya da geri çağırma adresi ekranda görünmez. Satır düzenlemeyi ccam kendisi yapar: `Enter` satırı gönderir, `Backspace` bir karakter siler, boş satırda `Ctrl+D` girdiyi bitirir. Giriş bittiğinde ve ccam'i yine sonlandıran `Ctrl+C`, `SIGTERM` veya `SIGHUP` geldiğinde terminal eski hâline döner. Standart girdi ve standart hata bir terminale bağlı değilse satırlar geldikleri gibi kopyalanır.

### Var olan bir klasörü kaydetme

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

`ccam import` yeni bir klasör oluşturmaz; var olan klasörü bulunduğu yerde, `config.toml` içinde `dir` olarak kaydeder. Klasörü asla taşımaz veya kopyalamaz: kopyalanan bir yenileme tokenı, kopyaların birbirinin girişini geçersiz kılmasına yol açar.

Klasör belirtilmezse kaydedilmemiş `~/.claude` ve `~/.claude-*` klasörlerini arar ve her biri için sorar; `-y` veya `--yes` bulduğu her klasörü sormadan içe aktarır. Adlar klasörden türetilir (`~/.claude` için `main`, `~/.claude-work` için `work`, `~/.claude-2` için `acct2`). ccam bir ad türetemezse ya da ad kullanılıyorsa klasörü, çalıştırmanız gereken `--name` komutuyla birlikte listeler. Bulunan klasörlerden biri başarısız olursa `Skipped <path>: <reason>` olarak bildirilir, diğerleri içe aktarılır.

`ccam import ~/.claude-ops --name ops` yalnızca o klasörü `ops` adıyla kaydeder; `--name` verilmezse ad, yukarıdaki gibi klasörden gelir. `--name` yalnızca bir klasörle birlikte çalışır; bu yüzden `ccam import --name ops` komutu `--name needs a folder: ccam import <folder> --name ops` hatasıyla reddedilir.

ccam önce bütün sorularını sorar, sonra `config.toml` dosyasını yeniden yükleyip klasörleri kaydeder; böylece başka ccam komutlarının bu arada kaydettiği değişiklikler kaybolmaz. `✓` satırları kayıttan sonra gelir.

`CLAUDE_CONFIG_DIR` ayarlı değilse Claude Code `.claude.json` dosyasını ev klasörünüzde, `~/.claude` klasörünün yanında tutar. Bu yüzden `~/.claude` klasörünü içe aktardığınızda klasörün kendine ait bir `.claude.json` dosyası yoksa ccam, `~/.claude.json` dosyasını gösteren `~/.claude/.claude.json` bağlantısını oluşturur. Böylece düz `claude` ile `ccam main` aynı hesabı görür.

`~/.claude.json` dururken `~/.claude` klasörünün kendine ait bir `.claude.json` dosyası da varsa ccam ikisine de dokunmaz ve bunu bildirir. Bu durumda `ccam main` içtekini, düz `claude` ise dıştakini kullanır; giriş bilgileri ve MCP sunucuları birbirinden ayrı kalır. Tek dosya kalsın istiyorsanız içtekini bir bağlantıyla değiştirin ([doctor](/features/doctor) da bunu bildirir).

Klasör, kayıtlı bir hesapla aynı girişi taşıyorsa (kopyalanmış bir klasör) ccam bunu söyler: girişi ilk yenileyen, diğerinin girişini geçersiz kılar. Bu yüzden klasörü kullanmadan önce `ccam login <name>` çalıştırın.

İçe aktarılan hesaplar siz bir gruba ekleyene kadar (`ccam group join <group> <name>`) hiçbir grupta değildir ve bu hesaplar için kısayol oluşturulmaz.

### Hesapları listeleme ve varsayılanı seçme

```sh
ccam list
ccam list --json
ccam use 2
```

`ccam list` (ya da `ccam ls`) yuvayı, adı, kısayolu, e-postayı, grupları ve son kullanımı gösterir; varsayılan hesabın önünde `*` bulunur. Gösterilen e-posta, klasörde şu anda giriş yapılmış hesabınkidir (klasörün `.claude.json` dosyasından okunur). ccam'in kaydettiğinden farklıysa kayıtlı e-posta arkasından `(was …)` olarak gelir:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

Hesaplar birden fazla kuruluşa aitse `ccam list` bir `Organization` sütunu ekler (kişisel planlarda `personal` yazar).

`ccam list --json` hesapları betikler için JSON olarak yazdırır. Her hesap şu alanları olan bir nesnedir: `slot`, `shortcut`, `name`, `email` (tablodaki gibi geçerli girişin e-postası), `default`, `dir`, `last_used` (hesap hiç başlatılmadıysa yer almaz), `groups`, `share`, `plan` ve `org`. `share`, her öğeyi (`mcp`, `settings`, `memory`, `extensions`, `history`) geldiği grupla ya da `"local"` ile eşler.

`ccam use 2`, 2 numaralı yuvadaki hesabı varsayılan yapar. Varsayılan hesap, hesap adı vermediğinizde ve bulunduğunuz [klasöre](/features/folder) bir hesap atanmamışsa başlayan hesaptır. Komut yalnızca `config.toml` içindeki `default` değerini değiştirir ve seçenek almaz.

### Yeniden giriş yapma ve çıkış yapma

```sh
ccam login work
ccam login --expired
```

`ccam login work`, var olan `work` hesabında `ccam add` gibi yeniden giriş yapar ([Nasıl çalışır](#how-it-works), 5. ve 6. adımlar). Claude Code e-postayı giriş sayfası için yalnızca bir ipucu olarak kullanır; bu yüzden öncekinden farklı bir Claude hesabına giriş yapmış olabilirsiniz. ccam yeni girişi `[profile.login]` ile karşılaştırır ve fark varsa söyler (`ccam: this login is other@company.com, but work was dev@company.com before.`). Yeni girişi korur ve nasıl geri alacağınızı da belirtir: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Başka bir Claude hesabına giriş yaptığınızda hesabın [limit kaydı](/features/usage#the-limit-record) da silinir; o limitler önceki hesaba aitti. Başka bir ccam hesabı aynı Claude hesabına giriş yapmışsa ccam, ikisinin kullanım limitlerini paylaştığı konusunda uyarır.

`ccam login --expired`, hiç giriş yapılmamış ya da girişinin süresi dolmuş her hesapta sırayla giriş yapar. Süresi dolmuş giriş, yenileme tokenının süresi geçmiş ya da sunucu reddettiği için Claude Code'un sildiği giriştir. Komut, ilk tarayıcı açılmadan önce `config.toml` dosyasının kaydedilebildiğini denetler. `ccam login` komutunun `--expired` dışında seçeneği yoktur.

```sh
ccam logout side
```

`ccam logout side`, hesapta `claude auth logout` komutunu çalıştırır ve kayıtlı e-postayı temizler. Giriş kaydı ise kalır ve bir sonraki giriş onunla karşılaştırılır. Claude Code girişi iptal eder ve hesap için sakladığı her şeyi (MCP sunucusu girişleri dahil) siler. Bu yüzden ccam şu durumlarda sizi uyarır ve önce sorar:

- girişe bağlı MCP girişleri varsa;
- hesap çalışıyorsa (oturumlarından da çıkış yapılır);
- başka bir hesabın klasörü aynı girişi taşıyorsa (kopyalanmış bir klasör); çıkış o girişi de iptal eder.

Örneğin:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` veya `--yes` sormadan çıkış yapar. Başka bir Claude hesabıyla giriş yapmak için tek başına `ccam login <name>` yeterlidir; bu komut MCP girişlerini de korur.

### Hesapları yeniden adlandırma ve kaldırma

```sh
ccam rename side personal
ccam remove personal
```

`ccam rename side personal`, `side` hesabının adını `personal` yapar. Hesabın klasörü, ccam'in hesap adıyla tuttuğu durum dosyaları ve oturum notları yeni ada taşınır. Hesap varsayılansa varsayılan kalır; kısayol komutu da kendi adını korur ve çalışmaya devam eder. Komut seçenek almaz.

`ccam remove personal` önce onay ister. Ardından klasörü ccam oluşturduysa hesaptan çıkış yapar, klasörü `~/.local/share/ccam/trash/` altındaki çöp klasörüne taşır ve hesabın kısayolunu siler. `-y` veya `--yes` sormadan kaldırır. `ccam import` ile kaydedilmiş bir hesabın klasörü ve girişi yerinde kalır ([Güvenlik ve uç durumlar](#safety-and-edge-cases)).

Claude Code o hesapla çalışırken iki komut da reddeder. Neyin hangi sırayla taşındığını ve klasörün ne zaman eski adını koruduğunu [Yeniden adlandırma ve kaldırma](#rename-and-remove) bölümü anlatır.

### Kabuk tamamlama

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

`ccam completion zsh`, hesap adlarını da tamamlayan bir zsh tamamlama betiği yazdırır; örnekte betik, zsh `fpath` listesinin ilk klasörüne kaydedilir. `bash`, `fish` ve `powershell` de aynı şekilde çalışır; başka bir kabuk verilirse komut `only bash, zsh, fish and powershell are supported` hatasıyla başarısız olur.

## Nasıl çalışır

Hesap eklerken ccam sırasıyla klasörü oluşturur, hesabı gruplarına katar, yapılandırmayı kaydeder, giriş yapar ve kısayolu oluşturur. `ccam add work --shortcut ccwork` çalıştırdığınızda ccam şu adımları izler:

<!-- motion:accounts-add -->

1. ccam, hiçbir şey oluşturmadan önce adı ve kısayolu denetler.
2. ccam `~/.local/share/ccam/profiles/work/` klasörünü `0700` izniyle oluşturur ve hesaba boştaki en küçük yuva numarasını verir; böylece kaldırılmış bir hesabın numarası yeniden kullanılır. İlk hesap varsayılan olur.
3. Hesap gruplarına katılır (`--group` veya `--no-group` aksini söylemedikçe `default`; `default` grubunu ilk hesap oluşturur) ve ccam yeni, boş klasörü bu gruplara bağlar; örneğin `settings.json` dosyasını `groups/default/settings.json` dosyasına. Bu adım başarısız olursa yeni klasör silinir; geride kalan bir klasör her yeni denemeyi `folder already exists` hatasıyla engellerdi.
4. Hesap önce geçici bir dosyaya yazılır, ardından `fsync` ve `rename` ile `~/.config/ccam/config.toml` dosyasına kaydedilir; böylece bir çökme asla yarım yazılmış bir yapılandırma bırakmaz.
5. ccam, `CLAUDE_CONFIG_DIR` hesap klasörünü gösterecek şekilde `claude auth login` komutunu başlatır; giriş sayfası dolu gelsin diye hesabın son e-postasını da `--email` ile verir. Giriş başarısız olursa hesap yerinde kalır; ccam hatayı yazdırır ve daha sonra `ccam login work` çalıştırmanızı söyler.
6. ccam, `profiles/work/.claude.json` dosyasından `oauthAccount` değerini okur: e-posta, hesap ve kuruluş kimlikleri, kuruluşun adı ve plan (`claude_max`, `claude_team` …). Bu dosya birkaç megabayt olabileceği için ccam dosyanın tamamını ayrıştırmaz, yalnızca bu anahtarı arar. Bu ayrıntıları `config.toml` içinde `[profile.login]` altında saklar.
7. ccam, ccam ikili dosyasını gösteren `~/.local/bin/ccwork` bağlantısını oluşturur (ikili dosya başlarken `argv[0]` değerini `config.toml` içinde arar) ve bağlantıyı `~/.local/state/ccam/shortcuts.json` dosyasına kaydeder. Bağlantı oluşturulamazsa hesap yine de eklenir; ccam nedenini söyler (`Could not create shortcuts: …`) ve özette `shortcut: ccwork (not created; see above)` görünür.

Giriş dakikalar sürebilir ve bu arada başka bir ccam süreci yapılandırmayı kaydedebilir. Bu yüzden bekleyen komutlar `config.toml` dosyasını yeniden yükler, yalnızca kendi değişikliğini (burada e-postayı) uygular ve kaydeder. `ccam remove` da aynı nedenle onay sorusundan sonra dosyayı yeniden yükler.

### Yeniden adlandırma ve kaldırma

`ccam rename` ve `ccam remove` yalnızca hesabın klasörüne değil, ccam'in hesap adıyla başka yerlerde tuttuğu şu dosyalara da dokunur:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- kullanım önbellekleri `~/.local/state/ccam/usage/<name>.json` ve `<name>.statusline.json`;
- limit kaydı `<name>.limit.json`;
- `~/.local/state/ccam/handoff/<name>/` içindeki oturum notları.

`ccam remove work` bunları şu sırayla ele alır:

<!-- motion:accounts-remove -->

1. `ccam remove` hesap çalışıyorsa önce reddeder, sonra onay ister ve yanıtınızdan sonra yeniden denetler (soru açıkken başlatılan bir oturum da böylece yakalanır).
2. Hiçbir şeyi değiştirmeden önce `config.toml` dosyasının kaydedilebildiğini denetler.
3. Claude Code eklentilerin mutlak yollarını saklar ve bu yollar bu hesabın klasöründen geçiyor olabilir. Bu yüzden hesap uzantıları paylaşıyorsa ccam grubun `installed_plugins.json` ve `known_marketplaces.json` dosyalarını yeniden yazar.
4. Ardından yönetilen hesaptan (`ccam import` ile kaydedilen değil, klasörünü ccam'in oluşturduğu hesaptan) çıkış yapılır: `claude auth logout` hesabın klasöründe çalışır; böylece çöp klasöründe (macOS'ta ise klasörün adını taşıyan ve ileride aynı adla eklenen bir hesabın devralacağı bir Anahtar Zinciri öğesinde) geçerli bir giriş kalmaz. Bu adım API anahtarlı hesaplarda atlanır. Başka bir hesabın klasörü aynı girişi taşıdığında da atlanır; yoksa çıkış o girişi de iptal ederdi. Çıkış başarısız olursa bu bildirilir ve kaldırma sürer.
5. ccam klasörü `~/.local/share/ccam/trash/<name>-<time>/` konumuna taşır, hesabı `config.toml` dosyasından çıkarır, aynı adla eklenecek bir hesap devralmasın diye yukarıdaki yolları siler ve kısayol bağlantısını kaldırır: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

`config.toml` sonunda yine de kaydedilemezse klasör çöp klasöründen geri getirilir. Kaldırılmış bir hesabı kurtarmak için klasörü çöp klasöründen geri taşıyın ve yeniden giriş yapın.

`ccam rename` klasörü yeniden adlandırır ve `plugins/` içindeki eklenti yollarını eski klasör yerine yenisini gösterecek şekilde yeniden yazar. Yukarıdaki yolları yeni ada taşır; hesap varsayılansa varsayılan kalır. Oturum notlarını da günceller; böylece `ccam next --continue` onları bulmaya devam eder. Kısayol komutu adını korur. Eklenti yolları yeniden yazılamazsa ya da `config.toml` kaydedilemezse klasöre eski adı geri verilir.

macOS'ta, ayrıca Claude Code girişleri Kimlik Bilgisi Yöneticisi'nde saklıyorsa Windows'ta, giriş ve MCP girişleri klasörün yoluna bağlı olarak saklanır; taşınan bir klasörün girişi kaybolurdu. Bu yüzden bu sistemlerde klasörün kendisi eski adını korur: yapılandırma klasörü yeni adın yanında `folder` olarak kaydeder ve ccam `its folder stays …: the macOS Keychain keeps the login under the folder's path` mesajını gösterir.

## Güvenlik ve uç durumlar

- Oturum klasöre yazmaya devam ettiği için `ccam rename` ve `ccam remove`, hesap çalışırken ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)`` mesajıyla reddeder. Denetim, Claude Code nasıl başlatılmış olursa olsun geçerlidir: ccam üzerinden, düz `claude` ile ya da bir IDE'den açılan oturumlar, arka plan oturumları ve bunların daemon'ı da sayılır.
- Başka bir ccam süreci aynı girişi yenilerken ya da değiştirirken `ccam rename`, `ccam remove` ve `ccam logout` şu mesajla reddeder: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Başka bir ccam sürecinde grup değişikliği sürerken `ccam rename` ve `ccam remove`, `another ccam process is changing the groups right now; try again when it is done` mesajıyla; yarıda kalmış bir değişiklikten sonra ise ``the last group change stopped halfway; finish it with `ccam doctor --fix` first`` mesajıyla reddeder.
- İçe aktarılmış bir hesapta `ccam remove`, düz `claude` kullanmaya devam edebilmeniz için klasörü ve girişi korur. Hesap gruplardaysa önce `ccam group leave` komutunun yaptığı gibi bu gruplardan ayrılır: paylaşılan her öğe klasörde grubunkinin bir kopyasına dönüşür, grubun MCP sunucuları da hesabın `.claude.json` dosyasına yazılır. Ardından hesabın kaydı silinir: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. ccam'in hesabın `.claude.json` dosyası için aldığı yedekler `<folder>/.ccam-backup/mcp-<time>` içine taşınır; taşınamazlarsa `~/.local/state/ccam/mcp/<name>/backups` içinde kalır ve mesaj bunu belirtir. `~/.claude` klasörünüz çöp klasörüne taşınmaz.
- İki hesap aynı klasörü kullanamaz: aynı klasörü iki kez içeren bir `config.toml` yüklenmez.
- `ccam add`, `profiles/` içinde klasörü zaten bulunan bir adı reddeder ve `ccam import` komutunu önerir. macOS'ta Anahtar Zinciri'nde yeni klasörün yoluna ait, ccam'in eski bir sürümünden kalma bir giriş ya da MCP girişleri varsa da işlemi durdurur ve bunları silen `security delete-generic-password` komutunu verir. `config.toml` kaydedilemezse yeni klasör yeniden silinir.
- `ccam import` zaten kayıtlı bir klasörü, klasör olmayan bir yolu ve kullanımdaki bir adı reddeder. Klasör `~/.claude` klasörünün bir kopyasıysa (aynı giriş), `~/.claude` kayıtlı olmasa bile ccam uyarır.
- `ccam logout` hesap çalışıyorsa önce sorar; `ccam login` bunu denetlemez.
- Kod Claude Code'a iletilemezse (örneğin giriş sona erdikten sonra) ccam nedeniyle birlikte `ccam: could not pass the sign-in to Claude Code:` yazdırır. HTTP hatası genellikle kodun süresinin dolduğunu gösterir; girişi yeniden başlatın.

## İlgili

- [İlk kurulum](/docs/quick-start)
- [Hesap değiştirme](/features/launch)
- [Kısayol komutları](/features/shortcuts)
- [Hesaplar arasında paylaşım](/features/share)
- [API anahtarlı hesaplar](/features/api)
