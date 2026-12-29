---
title: "Komut başvurusu"
metaTitle: "ccam komut başvurusu"
description: "ccam'in bütün komutları ve seçenekleri bir arada: ccam add ve ccam <name> ile başlayıp ccam usage, ccam next ve ccam doctor'a kadar."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

Bir komutun ne yapacağını, o işi gerçekten yapmadan görmek için önüne `--dry-run` yazın; örneğin `ccam --dry-run work`. Bu seçenek Claude Code'u başlatan komutlarda (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) ve `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` ile `doctor --fix` komutlarında çalışır. `list`, `usage`, `share` ve `ext` gibi yalnızca okuyan komutlar seçeneği kabul eder; zaten hiçbir şeyi değiştirmezler. Geri kalan komutlar ise çalışmak yerine seçeneği reddeder; `group rename` de bunlardan biridir.

<!-- commands -->

## Hesap ekleme ve kaldırma

- `ccam add` sihirbazı açar: ad, giriş, gruplar ve kısayol.
- `ccam add work --group default --group team`, `work` hesabını sihirbaz olmadan ekler ve iki gruba birden koyar.
- `ccam add side --shortcut ccside` ayrıca `side` hesabını başlatan `ccside` komutunu oluşturur.
- `ccam add ci --no-login`, `ci` hesabını giriş yapmadan oluşturur; girişi daha sonra `ccam login ci` ile yaparsınız.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY`, Claude girişi yerine API anahtarıyla çalışan bir hesap ekler. ccam anahtarı her başlatmada okur ve hiçbir yerde saklamaz ([API anahtarlı hesaplar](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI`, `claude setup-token` ile alınan bir tokenla giriş yapan bir hesap ekler; token aynı şekilde her başlatmada okunur ([Setup-token hesapları](/features/api#setup-token-accounts)).
- `ccam login --expired`, girişi artık çalışmayan bütün hesaplarda sırayla giriş yapar; Claude Code'un sildiği girişler de buna dahildir.
- `ccam logout side`, `side` hesabından çıkış yapar; girişle birlikte MCP girişleri de gidecekse önce sorar.
- `ccam rename work job`, `work` hesabının adını `job` yapar. Anahtar Zinciri girişi klasörün yoluna göre sakladığı için macOS'ta klasörün adı değişmez.
- `ccam remove side` önce sorar. Yönetilen bir hesapta (`ccam import` ile kaydedilen değil, klasörünü ccam'in oluşturduğu hesapta) aynı girişi başka bir hesap tutmuyorsa çıkış yapar, ardından klasörü `~/.local/share/ccam/trash` altına taşır. İçe aktarılmış bir hesap kaldırıldığında gruplarından çıkar ve paylaşılan her öğenin bir kopyası klasöründe kalır.
- `ccam import ~/.claude-old --name old`, elinizdeki bir klasörü yerinden oynatmadan `old` adıyla kaydeder; ccam bir girişi asla taşımaz ya da kopyalamaz.

Klasör verilmeden çalıştırılan `ccam import`, `~/.claude` ve `~/.claude-*` klasörlerini arar ve her biri için sorar. Kaydedilemeyen klasör `Skipped <path>: <reason>` olarak bildirilir, diğerleri kaydedilir. Bir klasörün adı zaten kullanılıyorsa o klasörü `ccam import <folder> --name <name>` ile tek başına içe aktarın.

`ccam rename`, `ccam remove` ve `ccam group` komutları, Claude Code bir hesapla çalışırken o hesabı değiştirmeyi reddeder; Claude Code'un nasıl başlatıldığı fark etmez (arka plan oturumları da buna dahildir). Önce oturumdan çıkın. Yarım kalmış bir grup değişikliği varken de reddederler: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

`ccam list --json` her hesabı yuva numarası, kısayolu, e-postası ve klasörüyle yazdırır. `groups` dizisi hesabın gruplarını listeler; `share` nesnesi de her öğeyi (`mcp`, `settings`, `memory`, `extensions`, `history`) geldiği grupla ya da `local` ile eşler.

## Claude Code'u başlatma

`ccam <name|number> [arguments]`, Claude Code'u o hesapla başlatır. ccam addan sonraki argümanları okumaz, aynı sırayla `claude` komutuna verir; standart girdi, çıkış kodu ve sinyaller de `claude` komutunu doğrudan çalıştırdığınızdaki gibi davranır. Addan sonra `--` yazmak isteğe bağlıdır.

`ccam` komutuna hesap adı vermeden argüman verirseniz (örneğin `ccam -p "summarise"`), geçerli klasöre atanmış hesap, böyle bir hesap yoksa varsayılan hesap kullanılır:

- `ccam folder work ~/code/company`, `work` hesabını `~/code/company` ve altındaki bütün klasörlerin hesabı yapar.
- `ccam folder` bu klasörleri ve geçerli klasörde kullanılan hesabı listeler.
- `ccam folder --remove ~/code/company` o klasörün kaydını siler.
- `ccam use work`, `work` hesabını varsayılan hesap yapar.

Hesap adından önce yazılan `--fallback` (örneğin `ccam --fallback work -p "fix the tests"`) `-p`/`--print` çalıştırmaları içindir. Hesap kullanım limitine ulaşırsa ccam aynı komutu giriş yapılmış hesaplar arasında en çok payı kalanla yeniden çalıştırır ve yalnızca tamamlanan çalıştırmanın çıktısını yazdırır. Ayrıntılar için [Klasöre göre hesaplar](/features/folder) sayfasına ve [Limitte yeniden çalıştırma](/features/next#run-again-at-the-limit) bölümüne bakın.

Hesap adından önce yazılan `--no-auto-switch` (örneğin `ccam --no-auto-switch work`), `auto_switch = true` diğer oturumları taşırken o oturumu kullanım limitinde kendi hesabında tutar. [Bir oturumu kendi hesabında tutma](/features/auto-switch#keep-one-session-on-its-account) bölümüne bakın.

`ccwork` gibi bir kısayol da kendi hesabını aynı şekilde başlatır: `ccwork --resume`, `ccam work --resume` ile aynı işi yapar. Aşağıdaki [Kısayollar](/docs/commands#shortcuts) bölümüne bakın.

## Kısayollar

- `ccam shortcut work ccwork`, `work` için `ccwork` kısayolunu oluşturur; hesabın zaten bir kısayolu varsa onun adını değiştirir.
- `ccam shortcut work` kısayolu gösterir.
- `ccam shortcut work --remove` kısayolu siler.

Kısayol, adını kendiniz koyduğunuz ve Claude Code'u tek bir hesapla başlatan komuttur. `ccam work` gibi her argümanı Claude Code'a olduğu gibi iletir; bu yüzden `ccwork --resume` ve `ccwork -p "hi"` beklediğiniz gibi çalışır. Kısayol aslında `~/.local/bin` içinde ccam'e giden bir bağlantıdır.

Kısayollar isteğe bağlıdır. `ccam add` sihirbazı kısayol isteyip istemediğinizi sorar, `ccam add <name> --shortcut <command>` ise sormadan oluşturur. `ccam list` her hesabın kısayolunu gösterir; kısayolu olmayan hesapta `-` yazar.

Kısayol adlarında a-z, 0-9, `.`, `-` ve `_` karakterleri kullanılabilir. Ad bir ccam komutu, başka bir hesabın kısayolu ya da `PATH` içindeki başka bir programın adı olamaz. `~/.local/bin` içinde ccam'in oluşturmadığı bir dosyanın (örneğin kendi ccam kopyanızın ya da bağlantınızın) adı da olamaz. `config.toml` içinde elle düzenlenmiş bir kısayol bu kurallara uymuyorsa, adı `claude` ya da `ccam` ise veya iki hesaba birden verilmişse `config.toml` yüklenmez ve hata iletisi hesabın adını verir.

`ccam rename` kısayolun adını korur, `ccam remove` ise kısayolu hesapla birlikte siler. `ccam shims install` bütün hesapların bağlantılarını yeniden oluşturur (örneğin ccam'i başka bir yere taşıdıktan sonra). Bir kısayolun yerinde başka bir dosya bulunması diğer kısayolları engellemez.

## Kullanım ve geçiş

- `ccam usage` (kısaca `ccam u`) tüm hesapların 5 saatlik ve haftalık kullanımını gösterir. `--watch` görünümü 60 saniyede bir yeniden çizer, `--json` sonucu betiklere uygun biçimde yazdırır, `--source claude` ise sorguyu Claude Code'a bırakır; böylece ccam hiç token göndermez. `--usable-first` payı kalan hesapları başa alır.
- `ccam usage import`, başka bir bilgisayarın ölçtüğü kullanımı devralır ([Başka bir bilgisayardan kullanım](/features/usage#usage-from-another-computer)).
- `ccam tokens`, son 24 saatte her hesabın ve her istemin gönderdiği ve aldığı tokenları sayar ve bunların API fiyatlarıyla maliyetini gösterir ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` bu klasördeki son konuşmaya sıradaki hesapla devam eder; `--brief` ile son konuşmanın özetinden yeni bir konuşma başlatır.
- `ccam next --auto` en çok payı kalan hesabı başlatır. `--max-usage 80` kullanımı %80'in altındaki hesapları öne alır; `--wait` ise hiçbir hesapta pay yoksa bir sıfırlanmayı bekler.
- `ccam next -c --auto --dsp` ikisini birden yapar ve Claude Code'u `--dangerously-skip-permissions` seçeneğiyle başlatır.
- `ccam pick` betikler için en çok payı kalan hesabı yazdırır; `ccam "$(ccam pick)" -p "…"` de o hesapla bir iş başlatır.
- `ccam agent "…"` bir görevi alt ajan gibi başka bir hesapla çalıştırır; `ccam agent --resume <id> "…"` ise o ajana bir devam görevi verir.
- `ccam agents` tüm hesapların arka plan oturumlarını listeler; `ccam attach 49ec0028` de bu oturumlardan birini kimliğiyle ya da adıyla, onu başlatan hesapla açar.
- `ccam ccusage claude daily`, ccusage ile Claude Code'un tüm hesaplardaki token kullanımını ve maliyetini raporlar; `ccam ccusage -a work blocks --active` ise tek bir hesabın içinde bulunduğu 5 saatlik bloğu gösterir.

**Team ve Enterprise koltukları.** Otomatik hesap seçimi (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kontrol panelindeki `n` tuşu ve açtığınızda [`auto_switch`](/features/auto-switch)) aynı Claude Team veya Enterprise kuruluşunun koltukları arasında da geçiş yapar; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.

- `next --auto`, `--fallback`, `ccam pick` ve `ccam agent` aynı yöntemle seçer ([ccam hesabı nasıl seçer](/docs/account-selection)): önce kullanımı `auto_max_usage` (`config.toml`, varsayılan 100) değerinin altında kalan hesaplara bakar, aralarından `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` veya `balance`; kontrol panelindeki Settings sekmesi bunu ayarlar) ile seçer ve `--model` ile verilen modelin haftalık penceresini de hesaba katar. %100'deki bir hesabı (Claude Code'un dolu bildirdiği pencere, sıfırlanana kadar %100 sayılır) ya da API anahtarıyla giriş yapan bir hesabı asla seçmezler. Başladıkları hesabın kuruluşu içinde kalırlar; daha geniş aramak için `--cross-org` ya da `cross_org = true` gerekir. `use_priority = true` iken en düşük `priority` numarasına sahip ve hâlâ payı kalan hesaplar öne geçer ([Öncelik](/docs/account-selection#priority)).
- `--wait` değerini `=` işaretinden sonra alır (`--wait=2h`); boşlukla yazılırsa bir ipucuyla reddedilir. Seçilebilecek hesap yoksa bu komutlar 75 koduyla çıkar; `--wait` verilmişse ilk sıfırlanacak hesabı bekler.
- `ccam next --continue` bir konuşmayı geçmiş paylaşmayan hesaplar arasında bile taşır; bu durumda Claude Code konuşmayı yeni hesaba kopyalar. `--brief` ile ise yeni hesap yeni bir konuşma başlatır: başlangıç noktası, ccam'in son konuşmadan hiçbir model kullanmadan çıkardığı özettir ([`--brief`](/features/next#brief)).
- `ccam <name>` komutundan farklı olarak `ccam next` kendi seçeneklerini okur; bu yüzden Claude Code'un seçenekleri `--` işaretinden sonra yazılır. Bu işaret olmadan ccam `unknown flag` hatasıyla durur.
- `ccam agent` bir görevi bu klasörde, çağrıldığı hesaptan farklı bir hesapla `claude -p` üzerinden çalıştırır. Çağıran oturumun izin modunu ve efor düzeyini kullanır, sonunda Claude'un son yanıtını yazdırır. O hesap limitine ulaşırsa konuşma başka bir hesapla sürer ([Diğer hesaplarda alt ajanlar](/features/agent)). herdr ya da Herdr uygulaması içinde `--pane` görevi bunun yerine yeni bir panelde ya da terminalde etkileşimli bir Claude Code olarak çalıştırır ve çağıran hesabı da kullanabilir ([herdr içinde](/features/agent#in-herdr)).
- Claude Code içinde eklentinin `/ccam:switch [account]` komutu konuşmayı başka bir hesaba devreder; eklentinin hook'ları da `ccam hook` komutunu çalıştırır.
- `config.toml` içinde `auto_switch = true` ayarlıysa (Linux ve macOS; varsayılan olarak kapalı), limit hook'u ccam'in başlattığı etkileşimli bir oturumu da sonlandırır ve konuşmayı payı kalan başka bir hesapta sürdürür. Bu hesap yalnızca aynı türden olabilir: aynı kuruluşun başka bir koltuğu ya da başka bir kişisel plan ([`auto_switch`](/features/auto-switch)).

Ayrıntılar için [Limit dolduğunda devam etme](/features/next), [Betikler için hesap seçme](/features/pick), [Diğer hesaplarda alt ajanlar](/features/agent) ve [Tüm hesapların arka plan oturumları](/features/agents) sayfalarına bakın.

## Ayarlar

- `ccam config` bütün ayarları ve değerlerini listeler; `ccam config --help` her birini açıklar.
- `ccam config set auto_max_usage 80` değeri denetledikten sonra bir ayarı değiştirir.
- `ccam config set work.auto false`, `work` hesabını otomatik seçimlerin dışında bırakır; `ccam work` yine de onu başlatır.
- `ccam config set work.slot 1`, `work` hesabının numarasını değiştirir. Kullanımda olan bir numara karşılıklı değiştirilir.
- `ccam config unset auto_max_usage` bir ayarı varsayılanına döndürür.

Tek bir hesabın ayarları `<account>.<setting>` biçiminde yazılır: `auto`, `max_usage`, `priority` ve `slot`. `ccam config get <setting>` bir değeri betik için yazdırır, `ccam config path` ise `config.toml` dosyasının nerede olduğunu gösterir. Otomatik seçim ayarlarının ne yaptığı [ccam hesabı nasıl seçer](/docs/account-selection#settings) sayfasındadır.

## Menü çubuğu ve Claude Desktop

- `ccam menubar install`, [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`) üzerinden bütün hesapların kullanımını macOS menü çubuğuna koyar. Menü ayrıca Claude Code'u bir hesapla açar, varsayılan hesabı ayarlar ve bir hesap için otomatik seçimi kapatıp açar. `ccam menubar uninstall` bunu kaldırır.
- `ccam desktop work`, `work` için normal pencerenizin ve diğer hesaplarınızın pencerelerinin yanında bir Claude Desktop penceresi açar. `ccam desktop` pencereleri listeler, `ccam desktop work --delete` ise birinin klasörünü siler.

`ccam desktop` deneyseldir ve macOS ile Windows'ta çalışır. Her pencere, kurulu uygulamanın `--user-data-dir` ile kendi veri klasöründe başlatılmış hâlidir. Anthropic bu seçeneği Claude Desktop için belgelemez; bu yüzden sonraki bir sürüm onu kabul etmeyebilir. Her pencerede bir kez giriş yapın: ccam hiçbir girişi kopyalamaz ve hangi hesapta oturum açtığınızı denetlemez. Normal Claude Desktop uygulamanız ve verileri okunmaz, değiştirilmez. Windows'ta uygulama kullanıcı başına kurulmuş olmalıdır; kapatılan bir pencere, **File** ve ardından **Exit** seçeneğini seçene kadar çalışmaya devam eder.

## Paylaşım

- `ccam group` grupları, her grubun neleri paylaştığını ve hangi hesapları içerdiğini listeler.
- `ccam group add team --items history --members work,side`, `work` ile `side` arasında konuşma geçmişini paylaşan `team` grubunu oluşturur.
- `ccam group set default --add history` ile `default` grubundaki her hesap geçmişi paylaşmaya başlar.
- `ccam group join team personal`, `personal` hesabını `team` grubuna ekler.
- `ccam group leave team side --fresh`, `side` hesabını `team` grubundan çıkarır; `--fresh` verildiği için hesap, grubun öğelerinin bir kopyasıyla değil, bu öğeler olmadan devam eder.
- `ccam share work`, `work` hesabının neleri hangi grup üzerinden paylaştığını gösterir.

Grup, öğeleri kendi hesapları arasında paylaştırır. Bir hesap birden fazla grupta olabilir, ama her öğe yalnızca tek bir gruptan gelir. Ayrıntılar için [hesaplar arasında paylaşım](/features/share) sayfasına bakın.

## Mevcut kurulumu kopyalama

- `ccam migrate`, `~/.claude` klasörünü `default` grubuna kopyalar.
- `ccam --dry-run migrate` planı gösterir, hiçbir şey kopyalamaz.
- `ccam migrate ~/.claude-work --group work --settings --mcp`, `~/.claude-work` klasöründen yalnızca `settings.json` dosyasını ve MCP sunucularını `work` grubuna kopyalar.
- `ccam migrate --history --yes` yalnızca konuşma geçmişini, sormadan kopyalar.

`ccam migrate`, bir Claude Code klasöründeki `settings.json`, `CLAUDE.md`, uzantılar ve kullanıcı MCP sunucularını bir gruba kopyalar; böylece bu öğeleri paylaşan her hesap onları da alır. Kaynak klasör yalnızca okunur.

- `--settings`, `--memory`, `--extensions`, `--mcp` ve `--history` yalnızca adını verdiğiniz öğeleri kopyalar. Bu seçenekler verilmezse terminalde bir kontrol listesinden seçim yaparsınız; konuşma geçmişi dışında her şey işaretli gelir. Terminal yoksa konuşma geçmişi dışındaki her şey kopyalanır.
- `--mcp`, `~/.claude` boşsa ya da hiç yoksa ama `~/.claude.json` içinde sunucular varsa da çalışır.
- `-g` veya `--group` grubu seçer.
- `-y` veya `--yes` sormadan kopyalar; bir dosya farklıysa grubun kopyasını korur.

Kopyalanan bir giriş, aynı girişi tutan diğer hesapların girişini düşürdüğü için MCP girişleri kopyalanmaz; plan, `/mcp` ile giriş yapacak hesapları adlarıyla belirtir. Ayrıntılar için [mevcut kurulumu kopyalama](/features/migrate) sayfasına bakın.

## MCP sunucuları

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code`, bir komut çalıştıran sunucuyu gruptaki her hesap için ekler.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"`, her istekte gönderilecek bir başlıkla birlikte uzak bir sunucu ekler.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'`, `claude mcp add-json` komutunun kabul ettiği JSON'dan bir sunucu ekler.
- `ccam mcp list` her grubun sunucularını ve yalnızca tek bir hesapta bulunan sunucuları listeler.
- `ccam mcp import work gh`, yalnızca `work` hesabında olan `gh` sunucusunu hesabın grubuna taşır.
- `ccam mcp remove fs` bir sunucuyu gruptan kaldırır.

`ccam mcp import <account>`, yalnızca o hesapta bulunan sunucuları hesabın grubuna taşır. Hesabın yalnızca tek bir klasör için tanımladığı sunucular (yalın `claude mcp add`) da buna dahildir; bunlar taşındıktan sonra her klasörde yüklenir. Adı grupta zaten başka bir tanım için kullanılan sunucu atlanır. Grubun kopyasını hesabınkiyle değiştirmek için `--force` ekleyin; ccam grubun kopyasını önce yedekler.

## Bakım

- `ccam doctor` ccam kurulumunu denetler ve hiçbir şeyi değiştirmez; `ccam doctor --fix` güvenle onarılabilenleri yedek alarak onarır ([Denetleme ve onarma](/features/doctor)).
- `ccam statusline install` hesap adını ve kullanımını Claude Code'un durum satırına ekler.
- `ccam ext` her hesabın becerilerini, komutlarını, MCP sunucularını ve hook'larını, ayrıca bunların yüklenmesini engelleyen sorunları gösterir.
- `ccam shims install` kısayol bağlantılarını yeniden oluşturur.
- `ccam update` en son ccam sürümünü kurar; `ccam update --check` yalnızca daha yeni bir sürüm olup olmadığını söyler.
- `ccam uninstall` bütün hesapları, ccam'in klasörlerini ve ccam'in kendisini kaldırır.
- `ccam version`, `ccam -v` ve `ccam --version` sürümü yazdırır.
- `ccam completion bash`, bash için tamamlama betiğini yazdırır; `zsh`, `fish` ve `powershell` için de aynı şekilde çalışır.

`ccam update`, ccam'i değiştirmeden önce sürümün SHA-256 sağlama toplamını denetler; `--version v0.2.0` ise belirli bir sürümü kurar. `.deb` paketinden kurulmuş bir ccam ise apt ile güncellenir. Ayrıntılar için [güncelleme](/docs/install#update) bölümüne bakın.

`ccam uninstall` neleri kaldıracağını listeler ve önce sorar: her hesabı (`ccam remove` gibi), kısayol komutlarını, ccam'in klasörlerini ve `ccam` komutunu. İçe aktarılmış bir klasör olduğu yerde kalır. Ayrıntılar için [kaldırma](/docs/install#uninstall) bölümüne bakın.

## Dosyalar

| Yol | İçerik |
| --- | --- |
| `~/.config/ccam/config.toml` | Hesaplar, gruplar ve ayarlar (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). Ayarlar en üste, ilk `[[group]]`, `[[profile]]` veya `[[folder]]` satırının üstüne yazılır. Bir tablonun altına yazılan ayar o tablonun parçası sayılır; bu yüzden ccam her başlatmada ve `ccam doctor` çıktısında uyarır, yapılandırmayı kaydeden komutlar da ayar yukarı taşınana kadar çalışmaz. ccam dosyayı kaydederken ayarların, tabloların ve hesapların üstündeki ve sonrasındaki yorumları, adını değiştirdiğiniz hesabın ya da grubun yorumlarını da korur; kaldırdığınız hesabın yorumları ile birden çok satıra yayılan bir değerin içindeki yorumlar silinir |
| `~/.local/share/ccam/profiles/<name>/` | Her hesabın `CLAUDE_CONFIG_DIR` klasörü |
| `~/.local/share/ccam/desktop/<name>/` | Her hesabın Claude Desktop penceresinin veri klasörü |
| `~/.local/share/ccam/groups/<group>/` | Paylaşılan ayarlar, MCP sunucuları, uzantılar ve geçmiş |
| `~/.local/state/ccam/` | Kullanım önbelleği, limit kayıtları, kilitler, notlar ve diğer durum bilgileri (tablonun altındaki listeye bakın) |
| `~/.local/bin/<shortcut>` | `ccwork` gibi kısayol komutları; ccam'e giden bağlantılar |

Durum klasöründe şunlar bulunur:

- kullanım önbelleği ve limit kayıtları (`usage/<name>.json`, `usage/<name>.limit.json`);
- son kullanım zamanları;
- oturum işaretleri ve kilitler (`locks/`);
- ccam'in oluşturduğu kısayollar (`shortcuts.json`);
- tamamlanmamış bir grup değişikliği (`group-change.json`);
- ccam'in `~/.claude` ve `~/.claude.json` dosyalarına son baktığında içerikleri; böylece kontrol paneli yalnızca o günden sonra değişenleri önerir (`claude-home.json`);
- `/ccam:switch` komutunun ve limit hook'unun bıraktığı notlar (`handoff/<account>/<session>.json`);
- `ccam pick`, `ccam agent` ve `auto_switch` için her hesabın en son seçildiği zaman (`picks/<name>`; bir seçim 2 dakika boyunca sayılır);
- bir konuşmanın başka bir hesaba ne zaman ve hangisine taşındığı, 180 gün saklanır (`moves/<session id>`);
- kontrol panelinin [Tokens sekmesinde](/features/dashboard#the-tokens-tab) gösterilen, her saatin tokenları (`token-hours.json`);
- 7 gün saklanan `--brief` özetleri (`brief/<session>.md`);
- `ccam agent` komutunun yürüttüğü ve 30 gün saklanan konuşmalar (`agent/<session id>.json`).

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` veya `XDG_STATE_HOME` ayarlarsanız bu klasörlerin yeri değişir. Windows'ta `~`, `%USERPROFILE%` klasörüdür ve kısayollar `<shortcut>.exe` olur.
