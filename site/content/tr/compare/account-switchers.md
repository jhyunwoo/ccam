---
title: "ccam ve diğer Claude Code hesap değiştirme araçları"
description: "ccam'i Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux ve diğer Claude Code hesap değiştirme araçlarıyla özellik, fiyat ve hız açısından karşılaştırın."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Claude Code hesaplarını değiştiren araçlar iki yoldan birini izler. Çoğu, tek `~/.claude` klasörünün içindeki girişi değiştirir; bu yüzden aynı anda yalnızca bir hesap etkin olur. ccam'in de aralarında bulunduğu diğerleri ise `CLAUDE_CONFIG_DIR` ile her hesaba kendi klasörünü verir. Böylece her hesapta giriş açık kalır ve birkaç hesap aynı anda çalışabilir. ccam buna paylaşılan ayarları ve MCP sunucularını ekler, bir konuşmayı da başka bir hesabın klasöründe sürdürür. Paradev, birçok kodlama ajanını çalıştırmak için bir masaüstü uygulamasıdır; hesap değiştirme de özellikleri arasındadır.

Kısacası: Claude Code'u terminalde birkaç hesapla kullanıyorsanız ve ücretsiz, kayıt gerektirmeyen, varsayılan olarak yanında hiçbir şeyin çalışmadığı bir araç istiyorsanız ccam en uygunudur. Claude Code, Codex ve diğer ajanlar için tek bir uygulama istiyorsanız Paradev daha uygundur. Çalışan bir oturumun limite ulaşmadan hesap değiştirmesi gerekiyorsa girişi değiştiren bir araç uygundur. Ayrıntılar için [Hangisi size uyar?](#which-one-fits) bölümüne bakın.

## Tek girişi değiştirmek mi, ayrı klasörler mi?

**Girişi değiştirme** yönteminde tek klasör vardır; bu yüzden ayarlar, MCP sunucuları ve geçmiş de bütün hesaplar için aynıdır. Geçiş hızlıdır ve çalışan bir oturum yeni girişi devralabilir; ancak Claude Code'un son sürümleri, hesap değişikliğini siz onaylayana kadar o oturumu bekletebilir. Ama aynı anda yalnızca bir hesap etkin olur ve bu, bütün terminaller ve düzenleyiciler için birden geçerlidir.

Araç, girişi değiştirebilmek için diğer her hesabın girişinin bir kopyasını saklar ve geçişte bu kopyayı yerine yazar. Claude Code bir girişi yenilerken içindeki yenileme tokenını da değiştirir; bu yüzden saklanan her kopyanın çalışan oturumlarla sürekli eşitlenmesi gerekir. Geçişten sonra girişi düşen ya da yeniden `/login` isteyen hesaplar, bu projelerin en sık düzelttiği sorunlar arasındadır.

**Ayrı klasörler**, [Claude Code belgelerinin anlattığı](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) yöntemdir. Her hesapta giriş açık kalır; bir iş oturumuyla kişisel bir oturumu yan yana çalıştırabilirsiniz. Her giriş kendi klasöründe durur ve Claude Code onu orada her zamanki gibi yeniler. Bedeli ise şu: bir araç paylaştırmadıkça her klasör kendi ayarları, MCP sunucuları ve geçmişiyle başlar.

## Araçların karşılaştırması

Bilgiler her projenin kendi belgelerinden ve kaynak kodundan 26 Aralık 2026'da derlendi. Bu sayfa için diğer araçların hiçbiri kurulmadı ya da çalıştırılmadı.

| Araç | Yaklaşım | Aynı anda birden fazla hesap | 5 saatlik ve haftalık kullanım | Limite ulaşıldığında | Platformlar |
| --- | --- | --- | --- | --- | --- |
| ccam | Ayrı klasörler | Evet | Evet, `ccam usage` | Bir masaüstü bildirimi (ccam eklentisiyle); `ccam next --auto --continue` konuşmayı, geçmiş paylaşılmasa bile en çok payı kalan hesaba taşır; `/ccam:switch` konuşmayı adını verdiğiniz hesaba ya da sıradakine devreder; isteğe bağlı `auto_switch` (Linux, macOS) bunu kendiliğinden yapar; `ccam --fallback` `-p` işlerini yeniden çalıştırır; `ccam pick` paralel işleri hesaplara dağıtır | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Masaüstü uygulaması; hesap başına bir klasör ya da girişlerin Paradev'in router'ında tutulması | Evet | Evet, uygulamada | Local hesaplar: yeni ajanlar sıranızdaki payı kalan ilk hesapta başlar, durmuş bir sohbette **Switch account** seçeneğini seçersiniz; Managed hesaplar: router bunları sırayla dener | macOS; Linux (deneysel) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Girişi değiştirir; `cswap run` ile ayrı klasörler | Evet, `cswap run` ile | Evet | `cswap auto` bir eşikte girişi değiştirir (varsayılan %90); çalışan oturum, siz onaylayınca sürer; bu denetimi kapatırsanız sormadan sürer | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Ayrı klasörler; havuzdaki hesaplar için yerel bir proxy | Evet | Kısmen: macOS menü çubuğu uygulaması; proxy hesapları için ayrıca bir komut ve web kontrol paneli | Proxy'ye eklenen hesaplar birbirinin yerini alır; kendi klasörü olan hesaplar almaz | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Ayrı klasörler | Evet | Evet | Rotalar `clausona run` başlamadan önce kotası kalan bir hesap seçer, sıfırlanmayı bekleyebilir ve paralel işlere ayrı ayrı hesaplar verir; çalışan oturum olduğu gibi kalır | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Girişi değiştirir; `clauth start` ile ayrı klasörler | Evet, `clauth start` ile | Evet | İsteğe bağlı yedek hesap zinciri limitten kısa süre önce geçer; bunun için terminal uygulaması ya da daemon çalışıyor olmalıdır | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Girişi değiştirir ya da yalıtılmış profiller kullanır | Evet, yalıtılmış profillerle | Evet | `caam run` etkileşimsiz komutları başka bir hesapta yeniden dener | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Girişi değiştirir ve `claude` komutunu sarmalar | Hayır, tek etkin hesap | Evet | Girişi değiştirir, Claude Code'u yeniden başlatır ve aynı konuşmayı sürdürür | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Girişi değiştirir | Hayır | Evet | İsteğe bağlı olarak bir eşikte geçer | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Girişi değiştirir | Hayır | Evet | İsteğe bağlı olarak %100'de geçer | macOS |

ccswap, claude-swap'ten çatallanmış (fork) bir araçtır ve Codex girişlerini de yönetir. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) ve [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) da her hesaba kendi klasörünü verir. Bu araçların birçoğu Codex veya Gemini gibi başka kodlama ajanlarını da destekler.

## Fiyat ve lisans

| Araç | Fiyat | Lisans | Üreticiye kayıt |
| --- | --- | --- | --- |
| ccam | Ücretsiz, bütün özellikler | MIT | Hayır |
| Paradev | Free plan: masaüstü uygulaması, komut satırı ve yerel çalışma alanları, birden fazla hesapla. [Ücretli planlar](https://paradev.com/pricing): Pro kullanıcı başına ayda $20 (yıllık faturalamada $16) uzaktan erişim, telefon uygulamaları, otomasyonlar ve bulut çalışma alanları ekler; Team $60 (yıllık faturalamada $54); Ultra $200; Enterprise talep üzerine | MIT | Evet, GitHub veya Google ile; Free planında da |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Ücretsiz | MIT | Hayır |
| CAAM | Ücretsiz | MIT, OpenAI'ya ve Anthropic'e hiçbir hak tanımayan ek bir maddeyle | Hayır |
| cux | Ücretsiz | GPL-3.0 | Hayır |
| Claude Switcher | Ücretsiz | README'sine göre MIT; depoda lisans dosyası yok | Hayır |

Claude abonelikleri her durumda Anthropic'e ödenir. Bu sayfadaki hiçbir araç Claude kullanımını içermez.

## Özellik özellik

"–", ne belgelerde ne de kaynak kodda özelliğin görünmediği anlamına gelir. Koşullar hücrenin içindedir.

| Özellik | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Aynı anda birden fazla hesap | Evet | Evet | Evet | Evet | Evet | Evet | Evet | Hayır | Hayır | Hayır |
| Çalışan bir oturumu kendiliğinden taşır | İsteğe bağlı, limitte (Linux, macOS) | Managed hesaplar, router üzerinden | İsteğe bağlı | Proxy hesapları | – | İsteğe bağlı | İsteğe bağlı, tmux veya WezTerm'de | Evet | İsteğe bağlı | İsteğe bağlı |
| Çalışan bir oturumu limitten önce değiştirir | Hayır | – | Evet | – | – | Evet | – | Daha düşük bir eşikle | Evet | – |
| Sıradaki hesapta aynı konuşma | Evet, geçmiş paylaşılmıyorsa kopya olarak | Evet | Evet | Paylaşılan geçmişle | Paylaşılan geçmişle | Evet | Paylaşılan geçmişle | Evet | Evet | Evet |
| Limitte `claude -p` işini yeniden çalıştırır | Evet | – | – | – | – | – | Evet | – | – | – |
| Yeni bir ajan veya betik için payı kalan hesabı seçer | Evet, kullanıma göre | Evet, sizin sıranıza göre | Evet, girişi değiştirerek | Proxy hesapları | Evet, kullanıma göre | Evet | Evet, kullanıma göre | – | – | – |
| Hesapların neyi paylaşacağını seçme | Her öğe, grup başına | Sabit liste | Ayarlar ve geçmiş | Ayarlar ve geçmiş | Geçmiş | Hepsi ya da hiçbiri | Uzantılar, öğe öğe | Tek klasör | Tek klasör | Tek klasör |
| Proje klasörü başına hesap | Evet | – | Evet | – | Evet | – | Evet | Evet | – | – |
| API anahtarları | Evet | Evet | Evet, `cswap run` ile değil | Evet | Evet | Evet | Evet | – | – | – |
| Token sayıları veya maliyetler | Tokenlar; maliyetler ccusage üzerinden | İkisi de | Tokenlar | İkisi de | İkisi de | İkisi de | İkisi de | Tokenlar | İkisi de | – |
| Diğer kodlama ajanları | Hayır | Codex ve çok daha fazlası | Hayır | Codex, Droid | Codex | Codex | Codex, Gemini ve daha fazlası | – | Hayır | Codex |
| Komutların dışındaki arayüz | Terminal kontrol paneli, SwiftBar üzerinden menü çubuğu | Masaüstü uygulaması | Terminal kontrol paneli, menü çubuğu | Web kontrol paneli, menü çubuğu | Terminal kontrol paneli | Terminal kontrol paneli | Terminal ve web kontrol panelleri | – | Menü çubuğu, widget'lar | Menü çubuğu |
| Ajan başına bir git worktree oluşturur | Yalnızca Remote Control oturumları | Evet | Yalnızca Remote Control oturumları | – | Eklentileriyle | – | – | – | – | – |
| Betikler için JSON çıktısı | Evet | Evet | Evet | Evet | Evet | Evet | Evet | Bazı komutlarda | – | – |

## Her aracın öne çıkan yanı ve ccam'de karşılığı

| Araç | Neyle öne çıkar | ccam'de |
| --- | --- | --- |
| Paradev | Birçok ajan için tek pencere: görev başına bir worktree, diff'ler ve pull request'ler, bulut çalışma alanları, telefon uygulamaları, otomasyonlar | Birden fazla hesap, kullanımları, ortak kurulum ve geçmiş: var. Telefondan: [Claude Code'un Remote Control özelliğiyle](/guides/remote-control). Worktree'ler, diff'ler, bulut çalışma alanları ve otomasyonlar: yok |
| claude-swap | Limitten önce geçer; hesap başına bir Claude Desktop penceresi; hesapları dışa ve içe aktarma | Hesap başına bir Claude Desktop penceresi, `ccam desktop` ile (macOS, Windows; deneysel). Oturumu yalnızca limitten sonra taşır; dışa aktarma yok |
| CCS | Üçüncü taraf ve yerel modeller, bir web kontrol paneli, istekleri dağıtan bir proxy | Anthropic biçimindeki uç noktalar için [API anahtarlı hesaplar](/features/api), bir terminal kontrol paneli; proxy yok |
| clausona | Her çalıştırma için hesap seçen rotalar, hesap başına açılıp kapanan MCP sunucuları, çok sayıda paralel iş yürüten eklentiler | `ccam pick` ve `ccam next --auto` kullanıma göre seçer, MCP sunucularını kimin alacağına gruplar karar verir, [`ccam agent`](/features/agent) alt ajanları başka hesaplarda çalıştırır |
| clauth | Yedek hesap zinciri, Claude Code'un içinden bir istemi başka bir hesaba devretme, telefonda izin soruları | Limitten sonra `auto_switch`, `ccam agent`; telefondan Remote Control ile |
| CAAM | Birçok ajan, `claude -p` yeniden denemeleri, bekleme süreleri ve sağlık puanları, SSH üzerinden eşitleme | `--fallback` ile yeniden deneme ve dolu hesapları atlayan bir limit kaydı; başka ajan yok, eşitleme yok |
| cux | Durmuş bir oturumu kendiliğinden sürdürür, proje başına bir hesap havuzu, API hatalarından sonra yeniden deneme | `auto_switch` ve [klasör başına bir hesap](/features/folder); havuz yok, API hatalarından sonra yeniden deneme yok |
| CCSwitcher, Claude Switcher | macOS menü çubuğunda kullanım ve hesap değiştirme | Terminalde kullanım, [kontrol paneli](/features/dashboard) ve Claude Code'un durum satırı ve `ccam menubar` ile menü çubuğu; bunun için SwiftBar gerekir |

## Orca, T3 Code ve cc-switch

Bu üç masaüstü uygulaması hesap değiştirmekten çok daha fazlasını yapar; bu yüzden yukarıdaki tablolarda yer almazlar. Hepsi ücretsiz ve MIT lisanslıdır; macOS, Windows ve Linux'ta çalışır. Bilgiler 26 Aralık 2026 tarihinde kendi belgelerinden ve kaynak kodlarından alındı; hiçbiri kurulmadı veya çalıştırılmadı.

- **[Orca](https://github.com/stablyai/orca)** birçok türde ajanı tek pencerede çalıştırır ve bir telefon uygulaması vardır. Eklediğiniz her Claude hesabı kendi klasörünü alır; başka bir hesap seçmek yeni oturumlar için geçerlidir. Her hesabın kullanımını gösterir ve limite gelindiğinde bir oturumu sıradaki hesaba taşıyabilir; belgeler bunu Codex için anlatır, kaynak kod Claude'u da kapsar. Siz kapatmadıkça rastgele tanımlayıcılarla kullanım verisi gönderir.
- **[T3 Code](https://github.com/pingdotgg/t3code)** Claude Code'u, Codex'i ve diğer ajanları masaüstünden, tarayıcıdan veya telefondan yönetir. İkinci bir Claude hesabı için bir klasör oluşturur, `CLAUDE_CONFIG_DIR` ile orada oturum açar ve ayarlardan eklersiniz. Bir konuşma, başladığı klasörde kalır; otomatik geçiş bilerek konmamıştır. Siz kapatmadıkça bir miktar kullanım verisi gönderir.
- **[cc-switch](https://github.com/farion1231/cc-switch)** Claude Code, Codex ve diğer araçların kullandığı sağlayıcıyı ve modeli değiştirir. Birden fazla Claude aboneliğinde ya girişi tüm terminaller ve düzenleyiciler için bir anda değiştirir ya da bir hesabın kendi klasöründe bir terminal açar. Kalan kotayı gösterir ve tasarımı gereği, biri azaldığında hesap değiştirmez.

ccam yalnızca hesaplarla ilgilenir, hem de zaten kullandığınız terminalde: kurulumu öğe öğe paylaşır, bir konuşmayı başka bir hesapla sürdürür ve betikler için hesap seçer. Ajanlarınızın çevresinde bir uygulama istiyorsanız Orca veya T3 Code'u, sağlayıcı ve modeli sık değiştiriyorsanız cc-switch'i seçin.

## Paradev mi, ccam mi?

Paradev (eski adıyla Superset) bir çalışma alanıdır, ccam ise bir başlatıcı. İkisi de her hesaba kendi klasörünü verebilir, bütün hesapların 5 saatlik ve haftalık kullanımını gösterebilir, ayarları, uzantıları ve MCP sunucularını paylaştırabilir ve bir konuşmayı başka bir hesap olarak sürdürebilir. Farkları şunlardır:

- **Nerede çalışırsınız.** Paradev'in hesap sırası, Paradev üzerinden başlatılan ajanlar için geçerlidir: uygulamasında, terminallerinde ya da komut satırıyla. ccam herhangi bir terminalde ve betiklerde, Windows'ta da çalışır.
- **Limitte.** Local hesaplarda Paradev yeni ajanları sıranızdaki payı kalan ilk hesapta başlatır; durmuş bir sohbeti siz taşırsınız. Managed hesaplarda router bunları sırayla dener. ccam her hesabın kalan payına göre seçer, `claude -p` işlerini `--fallback` ile yeniden çalıştırır ve `auto_switch` açıksa (Linux, macOS) durmuş bir oturumu kendisi taşır.
- **Girişler nereye gider.** Paradev'in hesap ekleme formu **Managed** ile açılır; bu seçenek girişi Paradev'in router'ında saklar, böylece giriş bulut çalışma alanlarında da çalışır. [Paradev'in geliştirici notlarına](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md) göre Claude Code'un istekleri bu durumda router üzerinden geçer; ancak SSS'si, Paradev'in model çağrılarını hiçbir zaman proxy üzerinden geçirmediğini söyler. **Local** girişi bilgisayarınızda tutar. ccam'de giriş her zaman bilgisayarınızda kalır ve istekler doğrudan hesabın uç noktasına gider.
- **Paylaşım.** Paradev sabit bir listeyi paylaşır. ccam'de öğe öğe ve hesap hesap seçersiniz.
- **Kayıt ve telemetri.** Paradev giriş yapmayı gerektirir ve kapatmazsanız kullanım verisi gönderir. ccam'de ikisi de yoktur.
- **Ajanın çevresindeki her şey.** Worktree'ler, diff'ler, pull request'ler, bir tarayıcı, bulut çalışma alanları ve telefon uygulamaları Paradev'de vardır, ccam'de yoktur.

## Araçların yapısı

| Araç | Yazıldığı dil | Claude Code çalışırken | Girişleri bir yerden başka yere kopyalar mı | Hesapların paylaşabildikleri |
| --- | --- | --- | --- | --- |
| ccam | Go, tek statik ikili dosya | Varsayılan olarak hiçbir şey: ccam yerini `claude` programına bırakır (bunun mümkün olmadığı Windows'ta Claude Code'un kapanmasını bekler); `relay` veya `auto_switch` açıkken ccam etkileşimli oturumların yanında çalışmayı sürdürür; `--fallback` ve `ccam agent` ile ise üst süreç olarak kalır | Hayır | Gruplar: her grup paylaştığı öğeleri ve hesaplarını belirtir; bir hesap birkaç grupta olabilir |
| Paradev | TypeScript, masaüstü uygulaması (Electron) | Uygulama ve arka plan hizmeti; Managed hesaplar Paradev'in router'ını ekler | Local hesaplar: hayır; Managed hesaplar router'da saklanır | `~/.claude` içinden sabit bir liste: ayarlar, `CLAUDE.md`, uzantılar, MCP sunucuları, geçmiş |
| claude-swap | Python 3.12+, uv veya pipx ile kurulur | `cswap run` ile hiçbir şey (Windows'ta Claude Code'u bekler); `cswap auto` ve menü çubuğu uygulaması çalışmayı sürdürür | Evet, girişi değiştirdiğinde ve `cswap run` klasörlerine | `cswap run` ile: ayarlar, `CLAUDE.md`, beceriler, komutlar, ajanlar ve kurallar bir arada, eklentiler hariç; geçmiş kapatılabilir; MCP sunucuları her başlatmada kopyalanır |
| CCS | Node.js 18+ veya Bun | CCS üst süreç olarak kalır; havuzlar yerel bir proxy ekler | Hesap klasörleri için hayır; havuzlar kendi girişlerini tutar | Her hesap için paylaşılan ya da yerel, geçmiş bağlam gruplarında; MCP sunucuları kopyalanır |
| clausona | TypeScript, Node.js 20+ | Düz `claude` bir kabuk fonksiyonu üzerinden çalışır; `clausona run` Node'u üst süreç olarak tutar; her çıkıştan sonra arka planda bir Node süreci çalışır | Hayır, ama boştaki hesapların kullanımını okumak için tokenlarını kendisi yeniler | Hesaba özgü dosyalar dışında her şey, tek bir ana hesaptan; konuşmalar isteğe bağlı; `claude mcp add` ile eklenen sunucular paylaşılmaz |
| clauth | Rust | `clauth start` ile clauth üst süreç olarak kalır; otomatik geçiş için terminal uygulaması ya da daemon | Evet, girişi değiştirdiğinde | `~/.claude` klasörünün tamamı ya da hiçbir şey |
| CAAM | Go | Moda bağlı; isteğe bağlı bir daemon | Evet, kasa (vault) ve shallow modlarında | Moda bağlı: tek klasör, seçilen uzantılar ya da ayrı ayarlarla paylaşılan geçmiş |
| cux | Go | `claude` komutunun çevresinde bir sarmalayıcı kalır | Evet | Her şey: tek klasör |
| CCSwitcher, Claude Switcher | macOS uygulamaları (Swift, Python) | Menü çubuğu uygulaması | Evet | Her şey: tek klasör |

## Hız ve boyut

Bu sayfa için yalnızca ccam ölçüldü. Diğer rakamlar her projenin yayımladığı değerlerdir; farklı şeyleri ölçtükleri için araçları sıralamaz. İndirme boyutları, 26 Aralık 2026'daki en son sürüme aittir.

| Araç | Yayımlanan hız | İndirme |
| --- | --- | --- |
| ccam | Her başlatmaya yaklaşık 4 ms ekler | 4 ila 5 MB |
| Paradev | – | 240 ila 275 MB |
| claude-swap | – | Python paketi; Python gerekir |
| CCS | – | npm paketi; Node.js veya Bun gerekir |
| clausona | clausona'nın kendisi başlarken saniyenin onda biri ya da daha fazlası; düz `claude` genellikle onsuz, önbellekteki bir betikten başlar | 1,5 MB; Node.js gerekir |
| clauth | – | 21 ila 30 MB |
| CAAM | Bir girişi değiştirmek yaklaşık 50 ms | 11 ila 12 MB, sıkıştırılmış |
| cux | Claude Code'u sıradaki hesapta yeniden başlatmak yaklaşık 2 saniye | 6,5 ila 7 MB |
| CCSwitcher | – | 7,5 MB |
| Claude Switcher | – | 16 MB |

## ccam'in güçlü yanları

### Girişler Claude Code'un koyduğu yerde kalır

ccam bir Claude girişini asla bir yerden başka bir yere kopyalamaz. Her hesabın girişi kendi klasöründe, macOS'ta ise o klasöre ait Anahtar Zinciri öğesinde durur; girişi yenileyen program da Claude Code'dur. Eşitliği bozulabilecek, saklanmış bir kopya yoktur. `ccam import` ile kaydedilen mevcut bir `~/.claude`, düz `claude` komutunun kullandığı Anahtar Zinciri öğesini korur; böylece hangi yoldan başlatırsanız başlatın giriş açık kalır.

Süresi dolmuş bir tokenı ccam yalnızca kontrol panelinde ve `ccam usage --refresh` ile yeniler. macOS Anahtar Zinciri'ndeki bir giriş için Claude Code'u bir an başlatır ve tokenı onun yenilemesini sağlar. Diğer girişleri, içe aktarılmış bir `~/.claude` dışında, kendisi yeniler: önce bir kilit alır. O hesap çalışıyorsa (Claude Code nasıl başlatılmış olursa olsun; arka plan oturumları ve onların daemon süreci de dahil) ya da Claude Code o girişi o sırada kendisi yeniliyorsa işlemi reddeder. Böylece çalışan bir oturumun tokenını asla değiştirmez.

### Varsayılan olarak sizinle Claude Code arasında hiçbir şey çalışmaz

ccam bir dosya okur, bağlantılarını denetler ve yerini `claude` programına bırakır (`exec`). Varsayılan olarak siz çalışırken arada hiçbir ccam süreci, sarmalayıcı, proxy veya daemon yoktur: standart girdi, sinyaller ve çıkış kodu Claude Code'a aittir, istekleri de doğrudan Anthropic'e gider. Windows'ta bir süreç kendini başka bir programla değiştiremediği için ccam orada Claude Code'u aynı konsolla başlatır ve başka hiçbir şey yapmadan çıkış kodunu bekler. `relay = true` veya `auto_switch = true` ayarlıysa ccam, bir konuşmayı başka bir hesapta sürdürebilmek için etkileşimli oturumların yanında aynı şekilde çalışmayı sürdürür; Claude Code'un istekleri yine doğrudan Anthropic'e gider.

Bir hesabı bu yolla başlattığınızda yaklaşık 4 ms eklenir; 95. yüzdelikte ek süre 6 ms'nin altındadır ve bellek kullanımı en fazla 12 MB'a çıkar ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh), hyperfine ile, 300 çalıştırma). Aynı dizüstü bilgisayarda yalnızca Python yorumlayıcısının açılması 13 ms, Node.js'in açılması 31 ms sürer (program daha hiçbir şey yapmadan).

### Neyin paylaşılacağına gruplar karar verir

MCP sunucuları, `settings.json`, `CLAUDE.md`, uzantılar (ajanlar, komutlar, beceriler, eklentiler) ve konuşma geçmişi beş ayrı öğedir. Her grup, paylaştığı öğeleri ve içindeki hesapları adlarıyla belirtir. Böylece iki iş hesabı geçmişlerini bir `work` grubunda paylaşırken kişisel bir hesap kendi geçmişini tutar; üçü de aynı MCP sunucularını `default` üzerinden paylaşır. `ccam group set work --add memory` gruptaki bütün hesapları tek bir planla günceller; [kontrol paneli](/features/dashboard) aynı işi onay kutularıyla yapar ve bir hesabın başka bir gruptan zaten aldığı öğeyi gri gösterir.

- MCP sunucuları başlatmada `--mcp-config` ile verilir. Bu yüzden bir başlatma varsayılan olarak `.claude.json` dosyasına, yani Claude Code'un çalışırken yeniden yazdığı dosyaya hiç dokunmaz. ccam bu dosyaya yalnızca bunu açıkça söyleyen adımlarda, Claude Code'un kilidi altında ve yedek alarak yazar: Remote Control için size sorduktan sonra, bir hesap MCP paylaşımından ayrıldığında ya da yeniden katıldığında, `ccam mcp` komutu oraya kopyalanmış sunucuları değiştirdiğinde, sunucuları `~/.claude` içinden kopyaladığınızda ve `ccam mcp import` sırasında. `ccam mcp add` bir sunucuyu bütün grup için bir kez ekler.
- Diğer öğeler grup klasörüne giden bağlantılardır; bir hesapta yaptığınız değişiklik bu yüzden diğerlerinde hemen görünür. Başlatmada hiçbir şey kopyalanmaz.
- Girişler, `.claude.json` ve çalışma anındaki durum asla paylaşılmaz.

### Her değişiklik önce gösterilir ve yedeklenir

`ccam group` ve `ccam migrate` bir şeyi taşımadan önce plan yazdırır ve onay ister. Bir dosya hesapla grubu arasında farklıysa seçimi siz yaparsınız: grubunkini korumak, sizinkini kullanmak ya da JSON'u birleştirmek. Klasörlerin içinde grubun kopyası kalır ve plan, farklı olan dosyaları adlarıyla sayar. Orijinaller `.ccam-backup/<time>/` klasörüne gider; kaldırılan bir hesaptan önce çıkış yapılır, klasörü de bir çöp klasörüne taşınır. Dosyalar tek bir yeniden adlandırmayla değiştirildiği için yarıda kalan bir yazma eski dosyayı yerinde bırakır. `--dry-run`, başlatmanın, paylaşımın, kurulum kopyalamanın, kısayolların, güncellemelerin ve onarımların ne yapacağını gösterir. `ccam doctor --fix` bozuk bağlantıları ve izinleri onarır.

### Sıradaki hesapta aynı konuşma

`ccam next --auto --continue` bütün hesapların kullanımını aynı anda sorar, en çok payı kalanı açar ve konuşmaya orada devam eder. Geçmiş paylaşılıyorsa bu gerçekten aynı konuşmadır. Paylaşılmıyorsa Claude Code konuşmayı yeni hesaba kopyalar (`--resume <file> --fork-session`) ve ccam, ilk yanıtın kaç tokenı yeniden okuyacağını söyler.

Bir limit oturumu durdurduğunda ccam eklentisinin hook'u, bildirimi destekleyen terminallerde bir bildirim gösterir; `/ccam:switch` de konuşmayı başka bir hesaba devreder. Ne zaman geçileceğine varsayılan olarak siz karar verirsiniz. `auto_switch` açıksa (Linux, macOS) oturumu ccam kendisi taşır; ancak yalnızca Claude Code oturumu bir limitte durdurduktan sonra ve yalnızca ayrıldığı hesapla aynı türden bir hesaba: aynı kuruluşun başka bir koltuğuna ya da başka bir kişisel plana ([ayrıntılar](/features/auto-switch)).

Kullanımınızı arka planda izleyen hiçbir şey yoktur. Kullanıma göre yapılan seçimler de, ccam her iki hesabın planını biliyorsa, varsayılan olarak aynı Team veya Enterprise kuruluşunun içinde ya da kişisel planlar arasında kalır; böylece bir şirket konuşması yanlışlıkla kişisel bir hesaba düşmez. `ccam statusline` ile durum satırı, bir hesap %90'a ulaştığında bu komutu önerir.

Betikler sizi bekleyemez; bu yüzden onlar için geçişi `ccam --fallback work -p "…"` yapar: hesap limitine ulaşınca aynı komut en çok payı kalan hesapla yeniden çalışır ve yalnızca tamamlanan çalıştırmanın çıktısı yazdırılır. Kullanım limitinden kaynaklanmayan bir hata olduğu gibi iletilir. Paralel işlerde `ccam pick` her işe payı kalan farklı bir hesap verir; hiçbir hesapta pay kalmadığında ikisi de 75 koduyla çıkar.

### Her klasörde doğru hesap

`ccam folder work ~/code/company` komutundan sonra o klasörün içinde hesap adı verilmeden yapılan her başlatma `work` hesabını kullanır; diğer projeleriniz varsayılan hesapta kalır. Ayar, her başlatmanın zaten okuduğu `config.toml` dosyasında durduğu için hiç zaman kaybettirmez.

### Tek ikili dosya, doğrulanan indirmeler

ccam, Linux, macOS ve Windows'ta çalışan, yaklaşık 12 MB'lık statik bir ikili dosyadır; ayrıca bir çalışma zamanı kurmanız gerekmez. Kurulum betikleri (`install.sh`, `install.ps1`) ve `ccam update` her indirmeyi sürümün SHA-256 sağlama toplamlarıyla doğrular. ccam, size sormadan asla güncellenmez. Telemetrisi yoktur. Yaptığı istekler yalnızca şunlardır: hesaplarınız için Anthropic'e gönderilen kullanım sorguları (paralel, 3 saniyelik zaman aşımı ve 60 saniyelik önbellekle), kontrol panelinde ve `ccam usage --refresh` ile süresi dolmuş girişlerin yenilenmesi, kontrol paneli açılırken GitHub'da daha yeni bir sürüm olup olmadığına bakılması ve sizin istediğiniz indirmeler. `usage_source = "claude"` ayarında bu sorgular bile Claude Code üzerinden geçer ve ccam hiç token göndermez.

## Diğer araçların öne çıktığı noktalar

- Paradev tam bir çalışma alanıdır: worktree oluşturur, diff'leri ve pull request'leri gösterir, ajanları bulutta çalıştırır ve telefon uygulamaları vardır. ccam yalnızca Claude Code'u çalıştırır.
- claude-swap, clauth ve CCSwitcher, hesap limitine ulaşmadan çalışan bir oturumun altındaki girişi değiştirebilir; cux ise varsayılan olarak oturumu sıradaki hesapta yeniden başlatır. ccam, `-p` çalıştırmalarını `--fallback` ile başka hesaba geçirir; etkileşimli bir oturumu ise yalnızca `auto_switch` açıkken (Linux, macOS) ve yalnızca Claude Code oturumu bir limitte durdurduktan sonra kendiliğinden taşır. Diğer durumlarda oturumu siz taşırsınız: limitte bir bildirim gelir, siz de `/ccam:switch` yazarsınız.
- Geliştirici Modu kapalı bir Windows'ta ccam klasörleri paylaşabilir ama `settings.json` gibi tek tek dosyaları paylaşamaz (ilk `ccam add` bu durumda yalnızca MCP sunucularını ve uzantıları paylaşır); claude-swap ve CCS ise orada bu dosyaları kopyalar.
- CCSwitcher, Claude Switcher, claude-swap ve CCS'nin kendi macOS menü çubuğu uygulaması vardır; ccam'in menüsü SwiftBar gerektirir.
- Paradev, CCS, clausona, CAAM, clauth, ccswap ve Claude Switcher, Codex'i ve başka kodlama ajanlarını da yönetir.
- clausona ayrıca MCP sunucularını hesap başına açıp kapatır (ccam bunu grup üzerinden belirler), yerel token maliyetini kendisi izler (ccam tokenları `ccam tokens` ile sayar, maliyetleri [ccusage](https://ccusage.com) aracına bırakır: `ccam ccusage`) ve tmux ile diğer terminallerde çok sayıda paralel iş yürüten Claude Code eklentileri sunar.
- CAAM, CCSwitcher ve Claude Switcher Homebrew ile kurulabilir; clauth ve CAAM ise sürüm sağlama toplamlarını imzalar. ccam da Homebrew ile kurulur ve sağlama toplamlarını imza olmadan denetler.

## Hangisi size uyar?

Herkes için en iyi olan tek bir araç yoktur. Terminalden birkaç Claude Code hesabı çalıştırmak için ccam'i öneriyoruz; onu biz geliştiriyoruz, bu yüzden tabloları kendi ihtiyaçlarınıza göre denetleyin.

- **ccam**: yan yana hesaplar, tek bir ortak kurulum, sıradaki hesapta aynı konuşma ve varsayılan olarak Claude Code'un yanında hiçbir şeyin çalışmaması. Ücretsizdir, kayıt gerektirmez; Linux, macOS ve Windows'ta çalışır.
- **Paradev**: tek bir masaüstü uygulamasında birkaç tür ajan; worktree'ler ve kod incelemesiyle, macOS'ta. Yerel çalışma için ücretsizdir; uzaktan erişim, telefon uygulamaları ve bulut ücretlidir.
- **claude-swap, clauth veya CCSwitcher**: limitten önce hesap değiştiren çalışan bir oturum. claude-swap ve clauth hesapları yan yana da çalıştırabilir; CCSwitcher, tek etkin hesaplı bir macOS menü çubuğu uygulamasıdır.
- **CCS**: Claude hesaplarınızın yanında üçüncü taraf ve yerel modeller ile Codex.
- **clausona, clauth veya CAAM**: Codex hesapları da, bir terminalden yönetilir.
- **[Düz kabuk takma adları](/compare/aliases)**: hiçbir şeyin paylaşılmadığı iki hesap.

Birden fazla hesap kullanıp kullanamayacağınız, her hesabın tabi olduğu koşullara bağlıdır. Başlamadan önce bu koşulları okuyun.

**Team ve Enterprise koltukları.** Otomatik hesap seçimi (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kontrol panelindeki `n` tuşu ve açtığınızda [`auto_switch`](/features/auto-switch)) aynı Claude Team veya Enterprise kuruluşunun koltukları arasında da geçiş yapar; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.
