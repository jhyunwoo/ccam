---
title: "ccam nasıl çalışır"
description: "ccam her Claude Code hesabını ayrı klasörde tutar, Claude Code'u yaklaşık 4 ms'de başlatır, dosyaları bağlantılarla paylaşır ve her hesabın kullanımını bilir."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

ccam bir başlatıcıdır. Her hesaba ayrı bir Claude Code yapılandırma klasörü verir, Claude Code'u o klasörle başlatır ve sonra aradan çekilir: geri kalan her şeyi Claude Code her zamanki gibi yapar. İşin içindeki birkaç parçayı tanırsanız ccam'in ne yapacağını önceden kestirebilirsiniz: bir komutun hangi hesabı kullandığını, hesapların neleri paylaştığını, kullanım sayılarının nereden geldiğini ve ccam'in hangi durumlarda çalışmayı sürdürdüğünü.

## Hesap bir klasördür

Claude Code girişini, ayarlarını ve konuşma geçmişini tek bir klasörde tutar. Bu klasör varsayılan olarak `~/.claude` olur; `CLAUDE_CONFIG_DIR` başka bir klasör gösteriyorsa Claude Code onu kullanır. ccam hesabı da böyle bir klasördür: ccam'in oluşturduğu bir hesap için `~/.local/share/ccam/profiles/<name>/`, `ccam import` ile yerinde kaydettiğiniz bir hesap için de `~/.claude` gibi kendi klasörünüz. Klasörde nelerin bulunduğunu [CLAUDE_CONFIG_DIR nedir?](/guides/claude-config-dir) sayfası listeler.

Giriş, Claude Code'un koyduğu yerde kalır: klasörün içindeki `.credentials.json` dosyasında ya da macOS'ta Anahtar Zinciri'nde, klasörün yoluna bağlı bir kayıtta. ccam bir girişi asla kopyalamaz, taşımaz. Hesapları, grupları ve klasör kurallarını `~/.config/ccam/config.toml` listeler; bir başlatmanın okuduğu tek yapılandırma dosyası da budur.

## Claude Code'u başlatma

Komut satırından Claude Code'a kadar her başlatma aynı adımlardan geçer:

<!-- motion:launch -->

1. ccam `config.toml` dosyasını okur ve hesabı adından ya da numarasından bulur. Ad verilmemişse klasörün hesabını ya da varsayılan hesabı alır ([ccam hesabı nasıl seçer](/docs/account-selection#starting-without-an-account-name)).
2. `claude` yürütülebilir dosyasını bulur. Yol, dosyanın değiştirilme zamanı ve `PATH` değerinin hash'iyle birlikte `~/.local/state/ccam/claude-path` dosyasında önbelleğe alınır; ccam `PATH` içinde ancak bunlardan biri değişirse yeniden arama yapar. `config.toml` içindeki `claude_bin` ile kendi yolunuzu verebilirsiniz (`~/` genişletilir). Bu yol yürütülebilir bir dosya değilse başlatma, daha hiçbir şey yazılmadan `claude_bin X is not an executable file. Check claude_bin in config.toml` hatasıyla durur. ccam'in kendisi olan bir `claude` reddedilir; yoksa ccam kendini çağırıp döngüye girerdi.
3. Hesap klasörüyle grupları arasındaki bağlantıları, öğe başına bir ya da iki sistem çağrısıyla denetler. Eksik bağlantı anında oluşturulur. Veri kaybettirebilecek bir durum ise başlatmayı durdurur ve `ccam doctor --fix` komutunu gösterir.
4. Grubun MCP sunucularını, sizin argümanlarınızdan önce tek bir `--mcp-config=<path>` argümanı olarak ekler ([Paylaşılan MCP sunucuları](/features/mcp)).
5. Oturumu `~/.local/state/ccam/locks/profile-<name>/` altına kaydeder; böylece diğer ccam komutları hesabın çalıştığını bilir. Bu hesabın konuşma geçmişini paylaşan başka bir oturum aynı klasörde çalışıyorsa uyarır. Kayıt yazılamazsa başlatma durmaz: `ccam: could not mark the session as running (…); starting Claude Code anyway`. Bir hesabın çalışıp çalışmadığına bakan denetimler, hesap klasöründeki Claude Code kayıtlarını da okur. Bu sayede ccam olmadan başlatılan Claude Code'u da görürler: düz `claude`, bir IDE, arka plan oturumları.
6. Terminal başlığını `claude · <name>` yapar, başlatma zamanını `~/.local/state/ccam/last-used/<name>` dosyasına yazar ve `exec` ile yerini `claude` programına bırakır.

Claude Code başladığında `CLAUDE_CONFIG_DIR` hesap klasörünü, `CCAM_PROFILE` de hesap adını içerir. ccam bu değişkenlerin devralınan değerlerini ve devralınan bir `CCAM_RELAY` değişkenini temizler. `ccam import` ile kaydedilmiş bir `~/.claude` için macOS ve Windows'ta `CLAUDE_SECURESTORAGE_CONFIG_DIR` değişkenini de boş bırakır; böylece hesap ile düz `claude` aynı kayıtlı girişi (Anahtar Zinciri'ndekini ya da Kimlik Bilgisi Yöneticisi'ndekini) kullanır.

ccam yerini `claude` programına bıraktığı için bellekte kalmaz. Tuş vuruşlarınız ve sinyaller doğrudan Claude Code'a gider, çıkış kodu da Claude Code'unkidir. Argümanlar Claude Code'a yazdığınız gibi ulaşır, hiçbir zaman bir kabuk dizesinden geçmez. Windows'ta `exec` olmadığından ccam orada `claude.exe` programını aynı ortam, argümanlar ve konsolla bir alt süreç olarak başlatır, bitmesini bekler ve onun çıkış koduyla çıkar. Ctrl+C, Claude Code'a doğrudan konsoldan ulaştığı için ccam beklerken Ctrl+C'yi yok sayar.

Oturumdan sonra yapılacak işler (örneğin `claude mcp add` ile eklediğiniz bir MCP sunucusunu fark etmek) bir sonraki başlatmada yapılır.

`ccwork` gibi bir kısayol da aynı yolu izler. ccam kısayolu başlatıldığı addan, `ccam <name>` komutunu da ilk argümanından tanır. ccam'in tam komut ayrıştırıcısından yalnızca `ccam usage` gibi ccam komutları geçer:

<!-- motion:launch-route -->

ccam, Claude Code başlamadan önce yaklaşık 4 ms ekler; `scripts/perf-check.sh` bunun için 10 ms'lik bir bütçe uygular. Her adımın ne kadar sürdüğünü görmek için `CCAM_TRACE=1` ayarlayın:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Gruplarla paylaşım

Grup, seçilen öğeleri hesapları arasında tek bir klasör üzerinden paylaşır: `~/.local/share/ccam/groups/<group>/`. Paylaşılan bir öğenin her hesaptaki kopyası, grubun kopyasına giden bir bağlantıdır; bu yüzden bir hesapta yaptığınız değişiklik hepsinde görünür. Paylaşılabilen öğeler MCP sunucuları, `settings.json`, genel `CLAUDE.md`, uzantılar (ajanlar, komutlar, beceriler, eklentiler, çıktı stilleri ve kurallar) ve konuşma geçmişidir. İlk hesabınız, konuşma geçmişi dışında her şeyi paylaşan `default` grubunu oluşturur.

Giriş dosyaları `.credentials.json` ve `.claude.json` asla paylaşılmaz: ccam yalnızca sabit bir listedeki yolları bağlar ve bu iki dosya listede yoktur. ccam bir şeyi taşımadan önce bir plan gösterir ve yerini aldığı her şeyin yedeğini saklar. Grupların tüm ayrıntıları [Hesaplar arasında paylaşım](/features/share) sayfasındadır.

## Kullanım sayıları nereden gelir

`ccam usage`, Anthropic'in kullanım uç noktasına tüm hesapları aynı anda, her birini kendi girişiyle sorar ve hesap başına en fazla 3 saniye bekler. 60 saniyeden eski olmayan sayılar yeniden kullanılır. Yanıt vermeyen bir hesap için ccam kaydettiği son sayıları gösterir; siz çalışırken durum satırının kaydettiği sayılar da bunlara dahildir. `usage_source = "claude"` ayarında sayıları Claude Code kendisi sorgular ve ccam hiç token göndermez.

Claude Code bir oturumu kullanım limitinde durdurduğunda ccam eklentisi hangi pencerenin dolduğunu ve ne zaman sıfırlanacağını kaydeder. O zamana kadar bu pencere, diğer sayılar ne derse desin %100 sayılır; böylece ccam aynı hesabı vaktinden önce yeniden seçmez. Tek istisna, limitten en az 5 dakika sonra yapılan bir kullanım sorgusunun pencerede yeniden pay göstermesidir. Kaynaklar, önbellek ve limit kaydı [Tüm hesapların kullanımı](/features/usage) sayfasında anlatılır.

## Claude Code eklentisi

[ccam eklentisi](/docs/install#claude-code-plugin), Claude Code'u ccam'e bağlar:

- Bir tur kullanım limitinde durduğunda bir hook çalışır. Bu hook bildirim gösterir, limiti kaydeder ve konuşmayı not eder; böylece `ccam next --continue` tam olarak o konuşmayı sürdürür. [`auto_switch`](/features/auto-switch) açıksa başka bir hesaba taşımayı da başlatır.
- `/ccam:switch`, konuşmayı başka bir hesapla sürdürmek üzere not eder ve turu bitirir ([Limit dolduğunda devam etme](/features/next#inside-claude-code)).
- `/ccam:usage` ve `/ccam:ext`, tüm hesapların kullanımını ve uzantılarını Claude Code içinde gösterir.
- Bir beceri, Claude'a ccam'i nasıl kullanacağını anlatır: hangi hesapta pay kaldığını, [`ccam agent`](/features/agent) ile bir işi başka bir hesapla nasıl çalıştıracağını ve ccam'in ayarlarına ne zaman dokunmaması gerektiğini.

Eklenti olmadan da geri kalan her şey çalışır. Ancak ccam etkileşimli bir oturumdaki limiti o zaman yalnızca kullanım sayılarından öğrenir; `--fallback` ve `ccam agent` limiti yine Claude Code'un kendi çıktısından okur.

## ccam ne zaman çalışmayı sürdürür

Varsayılan olarak siz çalışırken ccam'in hiçbir parçası çalışmaz: ccam yerini Claude Code'a bırakır. Yalnızca şu durumlarda çalışmayı sürdürür:

- `relay = true` veya `auto_switch = true` ayarında (Linux ve macOS), her etkileşimli oturumun yanında; böylece `/ccam:switch` sonrasında ya da limitte konuşmayı başka bir hesapla sürdürebilir ([Aktarıcı](/features/next#relay));
- `--fallback` ile: bu seçenek `claude -p` komutunu bir alt süreç olarak çalıştırır, böylece komutu başka bir hesapla yeniden çalıştırabilir ([Limitte yeniden çalıştırma](/features/next#run-again-at-the-limit));
- `ccam agent` için: bu komut `claude -p` komutunu başka bir hesapla çalıştırır ve Claude'un yanıtını yazdırır;
- `exec` bulunmayan Windows'ta, Claude Code'un kapanmasını beklerken.

## ccam'in asla yapmadıkları

- Arka planda çalışmaz, kullanımınızı izlemez. `auto_switch` ancak Claude Code bir oturumu limitinde durdurduktan sonra harekete geçer.
- Bir girişi asla kopyalamaz, paylaşmaz ya da başkasına aktarmaz; MCP sunucularının girişlerini de kopyalamaz. Süresi dolmuş bir erişim tokenını yalnızca kontrol panelinde ve `ccam usage --refresh` ile yeniler ve bunu da yalnızca çalışmayan hesaplarda yapar. macOS Anahtar Zinciri'ndeki bir girişi, ccam'in bir an başlattığı Claude Code yeniler.
- Claude Code bir hesapla çalışırken o hesabın dosyalarını taşımaz: siz oturumdan çıkana kadar grup değişiklikleri, yeniden adlandırma ve kaldırma işlemleri reddedilir.
- Telemetri içermez. Kendiliğinden yaptığı istekler yalnızca her hesabın kendi girişiyle yapılan kullanım sorguları ve kontrol panelinin daha yeni bir ccam sürümü olup olmadığını GitHub'da denetlemesidir.

## ccam'in tuttuğu dosyalar

- `~/.config/ccam/config.toml`: hesaplar, gruplar, klasör kuralları ve ayarlar.
- `~/.local/share/ccam/profiles/<name>/`: her hesabın Claude Code klasörü.
- `~/.local/share/ccam/groups/<group>/`: her grubun paylaştıkları.
- `~/.local/state/ccam/`: kullanım önbellekleri ve limit kayıtları, başlatma zamanları, oturum işaretleri, `ccam next --continue` için notlar ve diğer durum bilgileri.
- `~/.local/state/ccam/claude-home.json`: ccam'in `~/.claude` ve `~/.claude.json` içinde en son gördükleri; böylece kontrol paneli yalnızca o günden beri değişenleri önerir.
- `~/.local/bin/<shortcut>`: kısayol komutları (ccam'e giden bağlantılar).

`XDG_CONFIG_HOME`, `XDG_DATA_HOME` ve `XDG_STATE_HOME` bu klasörlerin yerini değiştirir. Tüm dosyaların listesi [komut başvurusunda](/docs/commands#files) bulunur.

## İlgili

- [ccam hesabı nasıl seçer](/docs/account-selection)
- [Hesap değiştirme](/features/launch)
- [Hesaplar arasında paylaşım](/features/share)
- [CLAUDE_CONFIG_DIR nedir?](/guides/claude-config-dir)
