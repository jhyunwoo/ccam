---
title: "ccam ve diğer Claude Code hesap değiştirme araçları"
description: "ccam'i claude-swap, CCS, clausona, clauth, CAAM, cux ve diğer Claude Code hesap değiştirme araçlarıyla karşılaştırın, hangi yaklaşımın neye uyduğunu görün."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Claude Code hesaplarını değiştiren araçlar iki yoldan birini izler. Çoğu, tek `~/.claude` klasörünün içindeki girişi değiştirir; bu yüzden aynı anda yalnızca bir hesap etkin olur. ccam'in de aralarında bulunduğu diğerleri ise `CLAUDE_CONFIG_DIR` ile her hesaba kendi klasörünü verir. Böylece her hesapta giriş açık kalır ve birkaç hesap aynı anda çalışabilir. ccam buna paylaşılan ayarları ve MCP sunucularını ekler, bir konuşmayı da başka bir hesabın klasöründe sürdürür.

## Tek girişi değiştirmek mi, ayrı klasörler mi?

**Girişi değiştirme** yönteminde tek klasör vardır; bu yüzden ayarlar, MCP sunucuları ve geçmiş de bütün hesaplar için aynıdır. Geçiş hızlıdır ve çalışan bir oturum yeni girişi devralabilir. Ama aynı anda yalnızca bir hesap etkin olur ve bu, bütün terminaller ve düzenleyiciler için birden geçerlidir.

Araç, girişi değiştirebilmek için diğer her hesabın girişinin bir kopyasını saklar ve geçişte bu kopyayı yerine yazar. Claude Code bir girişi yenilerken içindeki yenileme tokenını da değiştirir; bu yüzden saklanan her kopyanın çalışan oturumlarla sürekli eşitlenmesi gerekir. Geçişten sonra girişi düşen ya da yeniden `/login` isteyen hesaplar, bu projelerin en sık düzelttiği sorunlar arasındadır.

**Ayrı klasörler**, [Claude Code belgelerinin anlattığı](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) yöntemdir. Her hesapta giriş açık kalır; bir iş oturumuyla kişisel bir oturumu yan yana çalıştırabilirsiniz. Her giriş kendi klasöründe durur ve Claude Code onu orada her zamanki gibi yeniler. Bedeli ise şu: bir araç paylaştırmadıkça her klasör kendi ayarları, MCP sunucuları ve geçmişiyle başlar.

## Araçların karşılaştırması

Bilgiler her projenin kendi belgelerinden ve kaynak kodundan 20 Ekim 2026'da derlendi (clausona: v0.12.0-beta). "Belgelenmemiş", özelliğin olmadığı anlamına gelmez; yalnızca projenin bu konuda bir şey söylemediğini gösterir.

| Araç | Yaklaşım | Aynı anda birden fazla hesap | 5 saatlik ve haftalık kullanım | Limite ulaşıldığında | Platformlar |
| --- | --- | --- | --- | --- | --- |
| ccam | Ayrı klasörler | Evet | Evet, `ccam usage` | Oturumda bir bildirim; `ccam next --auto --continue` veya `/ccam:switch` konuşmayı, geçmiş paylaşılmasa bile en çok payı kalan hesaba taşır; isteğe bağlı `auto_switch` (Linux, macOS) bunu kendiliğinden yapar; `ccam --fallback` `-p` işlerini yeniden çalıştırır; `ccam pick` paralel işleri hesaplara dağıtır | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Girişi değiştirir; `cswap run` ile ayrı klasörler | Evet, `cswap run` ile | Evet | `cswap auto` bir eşikte girişi değiştirir; çalışan oturum sürer | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Ayrı klasörler | Evet | Kısmen | Hesap havuzları istekleri yerel bir proxy üzerinden sıradaki hesaba iletir | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Ayrı klasörler | Evet | Evet | Rotalar her çalıştırmadan önce kotası kalan bir hesap seçer, sıfırlanmayı bekleyebilir ve paralel işlere ayrı ayrı hesaplar verir | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Girişi değiştirir; `clauth start` ile ayrı klasörler | Evet, `clauth start` ile | Evet | Yedek hesaplardan oluşan bir zincirde sıradakine geçer | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Girişi değiştirir ya da yalıtılmış profiller kullanır | Evet, yalıtılmış profillerle | Evet | `caam run` etkileşimsiz komutları başka bir hesapta yeniden dener | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Girişi değiştirir ve `claude` komutunu sarmalar | Hayır, tek etkin hesap | Evet | Girişi değiştirir ve aynı konuşmayı sürdürür | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Girişi değiştirir | Hayır | Evet | İsteğe bağlı olarak bir eşikte geçer | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Girişi değiştirir | Hayır | Evet | İsteğe bağlı olarak %100'de geçer | macOS |

ccswap, claude-swap'ten çatallanmış (fork) bir araçtır ve Codex girişlerini de yönetir. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) ve [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) da her hesaba kendi klasörünü verir. Bu araçların birçoğu Codex veya Gemini gibi başka kodlama ajanlarını da destekler.

## Araçların yapısı

| Araç | Yazıldığı dil | Claude Code çalışırken | Girişleri bir yerden başka yere kopyalar mı | Hesapların paylaşabildikleri |
| --- | --- | --- | --- | --- |
| ccam | Go, tek statik ikili dosya | Varsayılan olarak hiçbir şey: ccam yerini `claude` programına bırakır (bunun mümkün olmadığı Windows'ta Claude Code'un kapanmasını bekler); `relay` veya `auto_switch` açıkken ccam etkileşimli oturumların yanında çalışmayı sürdürür | Hayır | Gruplar: her grup paylaştığı öğeleri ve hesaplarını belirtir; bir hesap birkaç grupta olabilir |
| claude-swap | Python 3.12+, uv veya pipx ile kurulur | `cswap run` ile hiçbir şey; `cswap auto` ve menü çubuğu uygulaması çalışmayı sürdürür | Evet, girişi değiştirdiğinde | `cswap run` ile: ayarlar, `CLAUDE.md` ve uzantılar bir arada, geçmiş isteğe bağlı; MCP sunucuları her başlatmada kopyalanır |
| CCS | Node.js 18+ veya Bun | CCS üst süreç olarak kalır; havuzlar yerel bir proxy ekler | Hesap klasörleri için hayır; havuzlar kendi girişlerini tutar | Her hesap için paylaşılan ya da yerel, geçmiş bağlam gruplarında; MCP sunucuları kopyalanır |
| clausona | TypeScript, Node.js 20+ | Düz `claude` bir kabuk fonksiyonu üzerinden çalışır; `clausona run` Node'u üst süreç olarak tutar; her çıkıştan sonra arka planda bir Node süreci çalışır | Hayır, ama boştaki hesapların kullanımını okumak için tokenlarını kendisi yeniler | Hesaba özgü dosyalar dışında her şey, tek bir ana hesaptan; geçmiş isteğe bağlı; `claude mcp add` ile eklenen sunucular paylaşılmaz |
| clauth | Rust | clauth üst süreç olarak kalır | Evet, girişi değiştirdiğinde | `~/.claude` klasörünün tamamı ya da hiçbir şey |
| CAAM | Go | Moda bağlı; isteğe bağlı bir daemon | Evet, kasa (vault) modunda | Moda göre sabit; MCP sunucuları her başlatmada kopyalanır |
| cux | Go | `claude` komutunun çevresinde bir sarmalayıcı kalır | Evet | Her şey: tek klasör |
| CCSwitcher, Claude Switcher | macOS uygulamaları (Swift, Python) | Menü çubuğu uygulaması | Evet | Her şey: tek klasör |

## ccam'in güçlü yanları

### Girişler Claude Code'un koyduğu yerde kalır

ccam bir Claude girişini asla bir yerden başka bir yere kopyalamaz. Her hesabın girişi kendi klasöründe, macOS'ta ise o klasöre ait Anahtar Zinciri öğesinde durur; girişi yenileyen program da Claude Code'dur. Eşitliği bozulabilecek, saklanmış bir kopya yoktur. `ccam import` ile kaydedilen mevcut bir `~/.claude`, düz `claude` komutunun kullandığı Anahtar Zinciri öğesini korur; böylece hangi yoldan başlatırsanız başlatın giriş açık kalır.

Süresi dolmuş bir tokenı ccam yalnızca kontrol panelinde ve `ccam usage --refresh` ile yeniler. macOS Anahtar Zinciri'ndeki bir giriş için Claude Code'u bir an başlatır ve tokenı onun yenilemesini sağlar. Diğer girişleri kendisi yeniler: önce bir kilit alır. O hesap çalışıyorsa (Claude Code nasıl başlatılmış olursa olsun; arka plan oturumları ve onların daemon süreci de dahil) ya da Claude Code o girişi o sırada kendisi yeniliyorsa işlemi reddeder. Böylece çalışan bir oturumun tokenını asla değiştirmez.

### Varsayılan olarak sizinle Claude Code arasında hiçbir şey çalışmaz

ccam bir dosya okur, bağlantılarını denetler ve yerini `claude` programına bırakır (`exec`). Varsayılan olarak siz çalışırken arada hiçbir ccam süreci, sarmalayıcı, proxy veya daemon yoktur: standart girdi, sinyaller ve çıkış kodu Claude Code'a aittir, istekleri de doğrudan Anthropic'e gider. Windows'ta bir süreç kendini başka bir programla değiştiremediği için ccam orada Claude Code'u aynı konsolla başlatır ve başka hiçbir şey yapmadan çıkış kodunu bekler. `relay = true` veya `auto_switch = true` ayarlıysa ccam, bir konuşmayı başka bir hesapta sürdürebilmek için etkileşimli oturumların yanında aynı şekilde çalışmayı sürdürür; Claude Code'un istekleri yine doğrudan Anthropic'e gider.

Bir hesabı bu yolla başlattığınızda yaklaşık 4 ms eklenir; 95. yüzdelikte ek süre 6 ms'nin altındadır ve bellek kullanımı en fazla 8 MB'a çıkar ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh), hyperfine ile, 300 çalıştırma). Aynı dizüstü bilgisayarda yalnızca Python yorumlayıcısının açılması 13 ms, Node.js'in açılması 31 ms sürer (program daha hiçbir şey yapmadan).

### Neyin paylaşılacağına gruplar karar verir

MCP sunucuları, `settings.json`, `CLAUDE.md`, uzantılar (ajanlar, komutlar, beceriler, eklentiler) ve konuşma geçmişi beş ayrı öğedir. Her grup, paylaştığı öğeleri ve içindeki hesapları adlarıyla belirtir. Böylece iki iş hesabı geçmişlerini bir `work` grubunda paylaşırken kişisel bir hesap kendi geçmişini tutar; üçü de aynı MCP sunucularını `default` üzerinden paylaşır. `ccam group set work --add memory` gruptaki bütün hesapları tek bir planla günceller; [kontrol paneli](/features/dashboard) aynı işi onay kutularıyla yapar ve bir hesabın başka bir gruptan zaten aldığı öğeyi gri gösterir.

- MCP sunucuları başlatmada `--mcp-config` ile verilir. Bu yüzden bir başlatma varsayılan olarak `.claude.json` dosyasına, yani Claude Code'un çalışırken yeniden yazdığı dosyaya hiç dokunmaz. ccam bu dosyaya yalnızca bunu açıkça söyleyen adımlarda, Claude Code'un kilidi altında ve yedek alarak yazar: Remote Control için size sorduktan sonra, bir hesap MCP paylaşımından ayrıldığında ya da yeniden katıldığında ve `ccam mcp import` sırasında. `ccam mcp add` bir sunucuyu bütün grup için bir kez ekler.
- Diğer öğeler grup klasörüne giden bağlantılardır; bir hesapta yaptığınız değişiklik bu yüzden diğerlerinde hemen görünür. Başlatmada hiçbir şey kopyalanmaz.
- Girişler, `.claude.json` ve çalışma anındaki durum asla paylaşılmaz.

### Her değişiklik önce gösterilir ve yedeklenir

`ccam group` ve `ccam migrate` bir şeyi taşımadan önce plan yazdırır ve onay ister. Bir dosya hesapla grubu arasında farklıysa seçimi siz yaparsınız: grubunkini korumak, sizinkini kullanmak ya da JSON'u birleştirmek. Klasörlerin içinde grubun kopyası kalır ve plan, farklı olan dosyaları adlarıyla sayar. Orijinaller `.ccam-backup/<time>/` klasörüne gider; kaldırılan bir hesaptan önce çıkış yapılır, klasörü de bir çöp klasörüne taşınır. Dosyalar tek bir yeniden adlandırmayla değiştirildiği için yarıda kalan bir yazma eski dosyayı yerinde bırakır. `--dry-run`, başlatmanın, paylaşımın, kurulum kopyalamanın, kısayolların, güncellemelerin ve onarımların ne yapacağını gösterir. `ccam doctor --fix` bozuk bağlantıları ve izinleri onarır.

### Sıradaki hesapta aynı konuşma

`ccam next --auto --continue` bütün hesapların kullanımını aynı anda sorar, en çok payı kalanı açar ve konuşmaya orada devam eder. Geçmiş paylaşılıyorsa bu gerçekten aynı konuşmadır. Paylaşılmıyorsa Claude Code konuşmayı yeni hesaba kopyalar (`--resume <file> --fork-session`) ve ccam, ilk yanıtın kaç tokenı yeniden okuyacağını söyler.

Bir limit oturumu durdurduğunda ccam eklentisinin hook'u bir bildirim gösterir; `/ccam:switch` de konuşmayı başka bir hesaba devreder. Ne zaman geçileceğine varsayılan olarak siz karar verirsiniz. `auto_switch` açıksa (Linux, macOS) oturumu ccam kendisi taşır; ancak yalnızca Claude Code oturumu bir limitte durdurduktan sonra ve yalnızca ayrıldığı hesapla aynı türden bir hesaba: aynı kuruluşun başka bir koltuğuna ya da başka bir kişisel plana ([ayrıntılar](/features/auto-switch)).

Kullanımınızı arka planda izleyen hiçbir şey yoktur. Otomatik seçimler de varsayılan olarak işi bir Team veya Enterprise kuruluşunun ne dışına ne de içine taşır; böylece bir şirket konuşması yanlışlıkla kişisel bir hesaba düşmez. Bir hesap %90'a ulaştığında durum satırı bu komutu önerir.

Betikler sizi bekleyemez; bu yüzden onlar için geçişi `ccam --fallback work -p "…"` yapar: hesap limitine ulaşınca aynı komut en çok payı kalan hesapla yeniden çalışır ve yalnızca tamamlanan çalıştırmanın çıktısı yazdırılır. Kullanım limitinden kaynaklanmayan bir hata olduğu gibi iletilir. Paralel işlerde `ccam pick` her işe payı kalan farklı bir hesap verir; hiçbir hesapta pay kalmadığında ikisi de 75 koduyla çıkar.

### Her klasörde doğru hesap

`ccam folder work ~/code/company` komutundan sonra o klasörün içinde hesap adı verilmeden yapılan her başlatma `work` hesabını kullanır; diğer projeleriniz varsayılan hesapta kalır. Ayar, her başlatmanın zaten okuduğu `config.toml` dosyasında durduğu için hiç zaman kaybettirmez.

### Tek ikili dosya, doğrulanan indirmeler

ccam, Linux, macOS ve Windows'ta çalışan, yaklaşık 10 MB'lık statik bir ikili dosyadır; ayrıca bir çalışma zamanı kurmanız gerekmez. Kurulum betikleri (`install.sh`, `install.ps1`) ve `ccam update` her indirmeyi sürümün SHA-256 sağlama toplamlarıyla doğrular. ccam, size sormadan asla güncellenmez. Telemetrisi yoktur. Yaptığı istekler yalnızca şunlardır: hesaplarınız için Anthropic'e gönderilen kullanım sorguları (paralel, 3 saniyelik zaman aşımı ve 60 saniyelik önbellekle), kontrol paneli açılırken GitHub'da daha yeni bir sürüm olup olmadığına bakılması ve sizin istediğiniz indirmeler. `usage_source = "claude"` ayarında bu sorgular bile Claude Code üzerinden geçer ve ccam hiç token göndermez.

## Diğer araçların öne çıktığı noktalar

- claude-swap, clauth, cux, CAAM ve CCSwitcher, bir hesap kullanım eşiğini aştığında çalışan etkileşimli bir oturumu kendiliğinden başka bir hesaba geçirebilir. ccam, `-p` çalıştırmalarını `--fallback` ile başka hesaba geçirir; etkileşimli bir oturumu ise yalnızca `auto_switch` açıkken (Linux, macOS) ve yalnızca Claude Code oturumu bir limitte durdurduktan sonra kendiliğinden taşır. Diğer durumlarda oturumu siz taşırsınız: limitte bir bildirim gelir, siz de `/ccam:switch` yazarsınız.
- Geliştirici Modu kapalı bir Windows'ta ccam klasörleri paylaşabilir ama `settings.json` gibi tek tek dosyaları paylaşamaz (ilk `ccam add` bu durumda yalnızca MCP sunucularını ve uzantıları paylaşır); claude-swap ve CCS ise orada bu dosyaları kopyalar.
- CCSwitcher, Claude Switcher ve claude-swap kullanımı macOS menü çubuğunda gösterir.
- CCS, clausona, CAAM, clauth, ccswap ve Claude Switcher, Codex'i ve başka kodlama ajanlarını da yönetir.
- clausona ayrıca uzantıları hesap başına açıp kapatır (ccam'in `ccam ext` komutu bunları yalnızca gösterir), yerel token maliyetini kendisi izler (ccam bu işi [ccusage](https://ccusage.com) aracına bırakır: `ccam ccusage`) ve tmux ile diğer terminallerde çok sayıda paralel iş yürüten Claude Code eklentileri sunar.
- CAAM, CCSwitcher ve Claude Switcher Homebrew ile kurulabilir; clauth ve CAAM ise sürüm sağlama toplamlarını imzalar. ccam kendi betiğiyle, bir `.deb` paketiyle ya da `go install` ile kurulur ve sağlama toplamlarını imza olmadan denetler.

## Hangisi size uyar?

Aynı anda tek hesap kullanıyorsanız ya da çalışan bir oturumun yeniden başlamadan (daha limite ulaşmadan bile) hesap değiştirmesini istiyorsanız giriş değiştiren bir araç seçin. Hesapların yan yana çalışmasını, tek bir ortak kurulumu, sıradaki hesapta aynı konuşmayı ve varsayılan olarak Claude Code'un yanında hiçbir şeyin çalışmamasını istiyorsanız Linux, macOS veya Windows'ta ccam'i seçin. Hiçbir şey paylaşmanız gerekmiyorsa [düz kabuk takma adları](/compare/aliases) yeterlidir.

Birden fazla hesap kullanıp kullanamayacağınız, her hesabın tabi olduğu koşullara bağlıdır. Başlamadan önce bu koşulları okuyun.

**Team ve Enterprise koltukları.** Otomatik hesap seçimi (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kontrol panelindeki `n` tuşu ve açtığınızda [`auto_switch`](/features/auto-switch)) aynı Claude Team veya Enterprise kuruluşunun koltukları arasında da geçiş yapar; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.
