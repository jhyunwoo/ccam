---
title: "Denetleme ve onarma"
description: "Paylaşım bağlantılarını, dosya izinlerini, girişleri ve Claude Code sürümünü ccam doctor ile denetleyin; güvenle onarılabilenleri ccam doctor --fix ile onarın."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` ccam kurulumunuzu denetler: Claude Code ikili dosyasını, her hesabın klasörünü, girişini ve paylaşım bağlantılarını, paylaşılan MCP sunucularını, kullanım uç noktasını ve kısayol komutlarınızı. `ccam doctor --fix` veri kaybetmeden yapabildiği onarımları yapar; bir dosyanın yerine başka bir şey koyacaksa o dosyayı önce bir yedek klasörüne taşır. `ccam <name>` bir paylaşım bağlantısı sorunu yüzünden durduğunda, dosyaları elle geri yükledikten sonra veya Claude Code'u güncelledikten sonra çalıştırın.

## Kullanım

### Her şeyi denetleme

```sh
ccam doctor
```

`ccam doctor` bütün denetimleri çalıştırır ve hiçbir şeyi değiştirmez; argüman almaz. İlk satır tüm hesapları tek seferde işaretler; böylece başka bir şey okumadan sorunların nerede olduğunu görürsünüz. Altında her hesabın bir kutusu vardır. Hiçbir hesaba ait olmayan bulgular (Claude Code, ortam değişkenleri, eklentiler, MCP sunucuları, kısayollar, klasör kuralları, gruplar ve ayarlar, `auto_switch`) `General` kutusuna girer. Kutu başlığı, hesabın en kötü işaretini ve kaç sorunu olduğunu gösterir. Kutudaki her satır denetlenen bir alandır: her zaman bu sırayla `Folder`, `Login` ve `Share links`, ardından varsa diğerleri. Her satırın başında bir işaret bulunur: `✔` sorun yok, `ℹ` bilgi, `⚠` uyarı, `✘` hata. Sorunsuz bir klasör `✔ Folder  OK` gösterir.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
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

`ccam doctor --fix` repairs what it can.
```

Terminalde kutular terminalin genişliğine uyar, uzun iletiler alt satıra kaydırılır ve terminalin kendi renkleri kullanılır (`NO_COLOR` renkleri kapatır). Bir kutu 29 sütundan daha dar olmaz; böylece dar bir terminalde hiçbir sözcük ortadan bölünmez. Çıktı bir boruya veya dosyaya gönderildiğinde renk kullanılmaz, iletiler ne kaydırılır ne kesilir; böylece `ccam doctor | grep settings.json` satırın tamamını bulur. Bu durumda her kutu en uzun satır kadar geniştir. Kontrol panelinin Health sekmesi de aynı kutuları gösterir.

En az bir `✘` bulgusu onarılmadan kalırsa çıkış kodu `1`, aksi hâlde `0` olur. Uyarılar ve bilgi satırları çalıştırmayı başarısız kılmaz. `--fix` olmadan başarısız olan bir çalıştırmanın sonunda ccam boş bir satır ve `` `ccam doctor --fix` repairs what it can. `` yazar. Yüklenemeyen bir yapılandırma da `1` koduyla ve bir `ccam:` hatasıyla biter.

### Güvenle onarılabilenleri onarma

```sh
ccam doctor --fix
```

`--fix` aynı denetimleri çalıştırır, ardından veri kaybetmeden onarabildiklerini onarır: yerine başka bir şey koyduğu dosyalar önce bir yedek klasörüne gider. Onarımların tek tek listesi [Nasıl çalışır](#how-it-works) bölümündedir. Onarılan her bulgu `→ fixed` ile biter ve artık sorun sayılmaz:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Onarımı önceden görme

```sh
ccam --dry-run doctor --fix
```

`--dry-run` verildiğinde ccam bütün denetimleri çalıştırır ama `--fix` olsa bile hiçbir şeyi onarmaz. `ccam doctor` bulgularını yazdırır ve `--fix` seçeneğinin kenara ayıracaklarını ekler:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Nasıl çalışır

Denetimler sabit bir sırayla çalışır ve bulgular her hesap için ayrı bir kutuda görünür. ccam `~/.config/ccam/config.toml` dosyasını yükler ve denetimleri çalıştırır; her bulgu ait olduğu hesabı ve denetlediği alanı belirtir, ccam da bulguları buna göre kutulara dağıtır. Kuru çalıştırma, `--fix` verilse bile hiçbir şeyi onarmaz.

<!-- motion:doctor-checks -->

Ortadaki blok her hesap için bir kez çalışır. Denetimler ve `--fix` seçeneğinin her birinde yaptığı:

1. **Claude Code sürümü**. `claude` ikili dosyasını başlatıcının yaptığı gibi bulur ve `claude --version` komutunu çalıştırır. İkili dosyanın bulunmaması, `claude_bin` ayarının çalıştırılabilir bir dosyayı göstermemesi ya da `--version` komutunun başarısız olması hatadır. Onarım yok.
2. **Ortamdaki kimlik bilgileri**. `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` veya `ANTHROPIC_AUTH_TOKEN` tanımlıysa uyarır: o kabuktan başlatılan her hesap bu değişkeni devralır ve Claude Code onu hesabın kendi girişine tercih eder. Onarım yok; değişkeni kendiniz kaldırın.
3. **Klasör**. Hesap klasörünün bulunmaması hatadır ve o hesabın denetimlerini bitirir. Grup veya diğer kullanıcılar için izin bitlerinden biri açıksa uyarı verilir; `--fix` `chmod 0700` çalıştırır. İçe aktarılmış bir `~/.claude` klasöründe `~/.claude.json` dosyasının yanı sıra kendine ait bir `.claude.json` da varsa bu bilgi olarak bildirilir: bu durumda `ccam main` ile düz `claude` giriş bilgilerini ve MCP sunucularını ayrı ayrı tutar. Windows'ta izin bitleri olmadığından bu denetim ve aşağıdaki `0600` denetimi orada atlanır; kullanıcı profilinizdeki klasörü erişim listesi korur.
4. **Giriş dosyası**. `.credentials.json`, `lstat` ile denetlenir. Her hesabın kendi tokenı olması gerektiği için dosyanın sembolik bağlantı olması hatadır ve onarılmaz. `0600` dışındaki bir izin modu uyarıdır; `--fix` `chmod 0600` çalıştırır.

   Ardından giriş okunur (macOS'ta önce Anahtar Zinciri'nden). Giriş yoksa ya da giriş dosyasının içinde giriş bulunmuyorsa `ccam login <name>` komutunu gösteren bir uyarı verilir. Süresi dolmuş bir yenileme tokenı ya da sunucu reddettiği için Claude Code'un sildiği bir giriş `` login expired → `ccam login <name>` `` hatasını verir. Süresi dolmuş bir erişim tokenı ise yalnızca bilgidir: Claude Code bu tokenı bir sonraki başlatmada yeniler. ccam, Windows Kimlik Bilgisi Yöneticisi'nde tutulan bir girişi okuyamaz; bu da bilgi olarak bildirilir. Geçerli bir giriş, klasörün şu an giriş yaptığı e-posta adresini ve planı gösterir (`login valid (dev@company.com, Claude Team · Acme)`). Bunların hiçbiri onarılmaz; `ccam login --expired` yeniden girişe ihtiyacı olan her hesapta giriş yapar.
5. **Paylaşım bağlantıları**. Bir öğenin paylaşabileceği her yolu, yalnızca `lstat` ve `readlink` kullanarak hesabın gruplarıyla karşılaştırır. Beş tür sorun bildirir: eksik bağlantı, başka yeri gösteren bağlantı, bağlantı olması gereken yerde gerçek bir dosya, artık yerel olan bir öğeden kalan bağlantı ve doğru olduğu hâlde grup klasörü eksik olan bağlantı (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; başlatma bunu denetlemez). Eksik bağlantı ve eksik grup klasörü uyarıdır, diğerleri hatadır.

   Gruptan hesaba geri kopyalama yarıda kaldıysa bu da bildirilir: `--fix` hazırlanmış tam kopyayı yerine koyar. Ancak bir başlatma o yolu bu arada yeniden oluşturduysa, durumu kendiniz düzeltebilmeniz için tam kopyanın bulunduğu klasörü söyler. ccam'in sonraki bir sürümünde bir öğeye eklenen yollar (geçmiş için `file-history/`, `tasks/` ve `paste-cache/`, ayarlar için `keybindings.json`), hesabın hâlâ kendi kopyası olduğu sürece yalnızca uyarıdır: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Başlatma bu yollar yüzünden asla durmaz.
6. **Bilinmeyen girdiler**. Hesap klasörünün en üst düzeyinde ccam'in tanımadığı adları listeler; bunlar, Claude Code'un klasör düzeninin değiştiğine dair bir ipucudur. Yalnızca bilgi.
7. **Eklenti yolları**. Eklenti kayıtları (`installed_plugins.json`, `known_marketplaces.json`) mutlak yollar saklar. Her grubun `plugins/` klasöründe, bir hesabın klasöründen geçen yollar o hesap kaldırıldığında veya yeniden adlandırıldığında bozulur. `--fix` bu yolları grup klasörünü gösterecek biçimde yeniden yazar; kayıt dosyası tek bir atomik yazmayla güncellenir.
8. **MCP sunucuları**. Her grubun `mcp.json` dosyasını bir kez yükler. Okunamayan dosya hatadır; tanımı geçersiz olan sunucu uyarıdır. Düz `claude` komutunun `~/.claude.json` dosyasında bulunup hiçbir hesabın yüklemediği sunucular için, onları kopyalayan `ccam migrate --mcp` komutunu (birden fazla grup MCP paylaşıyorsa `--group <a|b>` ile) gösteren bir uyarı verilir. Bir grupta yalnızca tek bir hesapta bulunan sunucular, onları paylaştıran `ccam mcp import` komutuyla birlikte bilgi olarak bildirilir. Diğer hesapların giriş yaptığı MCP sunucularına giriş yapmamış bir hesap, `/mcp` ile giriş yapmasını söyleyen bir uyarı alır (ccam girişleri asla kopyalamaz). Onarım yok.
9. **Kullanım yanıtının biçimi**. Önbelleği atlayarak kullanım uç noktasını hesap hesap sorgular ve biri yanıt verene kadar sürdürür; hepsi için tek bir 4 saniyelik zaman aşımı geçerlidir. `usage_source = "claude"` ayarında bunun yerine tek bir hesap için Claude Code'a sorar. Yanıt artık ayrıştırılamıyorsa `ccam usage` komutunun durum satırı önbelleğine geri döneceği konusunda uyarır; hiçbir hesap yanıt vermediyse bunu bilgi olarak bildirir (`could not check the usage response format: …`). Ağa bağlanan tek denetim budur.
10. **Kısayollar**. Yalnızca kısayolu olan bir hesap varsa çalışır. `~/.local/bin` içindeki eksik bağlantılar uyarıdır. ccam'in oluşturduğu ama hâlâ eski bir ccam sürümünü, yani değiştirilmiş ya da taşınmış bir ccam'i çalıştıran kısayollar da öyledir (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). `--fix` yalnızca ccam'in oluşturup `~/.local/state/ccam/shortcuts.json` dosyasına kaydettiği bağlantıları oluşturur ve yeniler; başka dosyalara hiç dokunmaz. Uyarı ancak bu bağlantıların her biri oluşturulabildiyse `→ fixed` ile biter; oluşturulamayan olursa nedeni eklenir. Hâlâ kurulu olan başka bir ccam'i çalıştıran kısayol işini görmeye devam eder, bu yüzden `ccam doctor` onu yalnızca bilgi olarak listeler; `--fix` kısayolu bu ccam ikili dosyasına yönlendirir. `PATH` içinde olmayan bir bin klasörü uyarıdır ve onarılmaz.
11. **Klasörler**. Yalnızca [`ccam folder`](/features/folder) kayıtları varsa çalışır. Hesabı olmayan bir kayıt hatadır, klasörü artık bulunmayan bir kayıt ise uyarıdır. Bir kaydı silmek o klasörde hangi hesabın başlayacağını değiştireceği için ikisi de onarılmaz.
12. **Gruplar ve ayarlar**. Hesap olmayan bir grup üyesi, adı sonradan bir ccam komutunun adı olmuş bir hesap (onu `ccam run <name>` ile başlatın ya da yeniden adlandırın), bilinmeyen bir `theme` veya `usage_source` değeri ve `config.toml` dosyasında ccam'in okumadığı satırlar uyarıdır. Bu son tür genellikle bir `[[group]]`, `[[profile]]` veya `[[folder]]` tablosunun altına yazıldığı için o tablonun parçası sayılan bir ayardır (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`). Yapılandırmayı değiştiren komutlar, bu düzeltilene kadar çalışmaz. Onarım yok.
13. **Girişler**. Her klasörün hangi hesapla giriş yaptığını kendi `.claude.json` dosyasından okur. Bir klasör artık `ccam login` ile kaydedilenden farklı bir hesaba giriş yapmışsa (örneğin bir oturumda `/login` kullanıldıktan sonra) uyarı verilir. İçe aktarılmış ya da ccam'in eski bir sürümüyle oluşturulmuş hesaplar gibi giriş kaydı olmayan bir hesap, kayıtlı e-posta adresiyle karşılaştırılır. Başka bir klasörle aynı Claude hesabına giriş yapmış bir klasör de uyarıdır: ikisi aynı kullanım limitlerini paylaşır. Başka bir klasörle aynı giriş tokenını tutan, yani kopyalanmış bir klasör (düz `claude` komutunun `~/.claude` klasörü de dahil) hatadır: tokenı önce hangisi yenilerse diğerinin girişi düşer. Klasöre kendi girişini vermek için `ccam login <name>` çalıştırın. Onarım yok.
14. **`auto_switch`**. Yalnızca `auto_switch = true` olduğunda çalışır. `General` kutusundaki bir bilgi satırı `auto_switch` ayarının ne yaptığını anlatır ve [açıklamasına](/features/auto-switch) bağlantı verir. Hesaplar arasında koltuklu her plan için (Claude Team, Claude Enterprise) bir satır bu hesapları sayar, `auto_switch` ayarının bir oturumu aynı kuruluşun koltukları arasında taşıdığını söyler, Anthropic'in koltuk kuralını yardım merkezi bağlantısıyla alıntılar ve kararı size bırakır. Hook'lara kendi süreçlerini (`CLAUDE_PID`) bildirmeyen, 2.1.214'ten eski Claude Code sürümleri orada uyarı olarak görünür; bu sürümlerde hiçbir oturum taşınamaz.

    ccam eklentisi olmayan ya da eklentisi kapalı olan bir hesap, kendi kutusunda sorunu Claude Code içinden düzelten komutla birlikte bir uyarı alır: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (veya `/plugin enable ccam@ccam`). API anahtarlı hesaplar bu denetimin dışında kalır. Windows'ta tek satır şudur: `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Onarım yok.

Hesaplardan önce, yarıda kalmış bir **grup değişikliği** `General` kutusunda hata olarak görünür: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` bu değişikliği planlandığı sırayla ve çakışmalarına verilen yanıtlarla tamamlar; o zamana kadar başka bir grup değişikliği, yeniden adlandırma veya kaldırma başlamaz. Değişiklik bitene kadar ccam, etkilenen hesaplar için yalnızca eksik bağlantıları oluşturur. Değişiklik tamamlanamıyorsa hata iletisi, o dosya silinirse değişikliğin geri kalanından vazgeçileceğini söyler.

`ccam --dry-run doctor --fix` bu sırayı (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) ve her hesaba düşen kısmın neleri kenara ayıracağını gösterir. Başka bir ccam sürecinin o anda yürüttüğü grup değişikliği bilgi olarak bildirilir; bu değişiklik sürerken `--fix` hiçbir paylaşım bağlantısını onarmaz (`its share links are not repaired while another ccam changes the groups; …`). `--fix` onarım boyunca `~/.local/state/ccam/group-change.lock` kilidini tutar ve bir değişikliği tamamladıktan sonra `config.toml` dosyasını yeniden okur.

### Paylaşım bağlantılarını onarma

Başlatma yolu eksik bir bağlantıyı anında oluşturur; ama veri kaybına yol açabilecek bir durumda durur ve sizi buraya yönlendirir:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Paylaşım bağlantısı sorunu ne olursa olsun `--fix`, hesabın paylaşımını yeniden planlar: hesabın şu anki ayarlarını hem eski hem yeni durum olarak alır ve planı uygular. ccam her adımı diskteki duruma bakarak çıkarır ve bir `ccam group` değişikliğinin üreteceği planın aynısına ulaşır; bu yüzden onarım, bir gruba katılmakla aynı kurallara uyar.

<!-- motion:doctor-repair -->

Bu örnekte `settings.json` gerçek bir dosyadır. Grupta zaten farklı bir `settings.json` bulunduğu için çakışmada varsayılan seçim olan `keep group` uygulanır ve grubun kopyası kalır. Hesabın dosyası, hesap klasöründeki `.ccam-backup/<time>/settings.json` konumuna taşınır ve ccam bu yolu gruba bağlar. `--fix` bunu da bildirir: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Diğer durumlar:

- Grupta henüz kopya yoksa hesabın dosyası gruba taşınır ve grubun ilk içeriği olur.
- Klasörlerde, grupta olmayan dosyalar gruba taşınır. Grubun kopyasıyla aynı olan dosyalar silinir; farklı olanlar yedeğe gider ve bir notta adlarıyla belirtilir (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Eksik grup klasörü önce oluşturulur.
- `history.jsonl` için varsayılan seçim `merge by line` olur: önce grubun satırları, ardından sizin yeni satırlarınız. Grubun önceki kopyası `.ccam-backup/<time>/group/` içine kaydedilir.
- Başka bir grubu gösteren bağlantı değiştirilir. ccam dışındaki bir klasörü gösteren bağlantı yedeğe gider; grup boşsa grubun ilk içeriği o klasörden gelir.
- Artık yerel olan bir öğeden kalan bağlantı kaldırılır ve hesap, grubun içeriğinin bir kopyasını alır.

Bağlantıların kaldırılması ve grubun kopyasıyla aynı olan dosyaların silinmesi dışında her adım veriyi gruba ya da yedek klasörüne taşır. Hiçbir şey kaybolmaz.

## Güvenlik ve uç durumlar

- Seçeneksiz bir `ccam doctor` hiçbir şeyi değiştirmez. Betiklerde emin olmak için `--fix` ile birlikte `--dry-run` kullanın.
- Çalışan bir hesapta (Claude Code nasıl başlatılmış olursa olsun) `doctor --fix` yalnızca eksik bağlantıları ve eksik grup klasörlerini oluşturur; bu işlemler hiçbir şey kaybettirmez. Oturum, onarımın taşıyacağı dosyalara yazmaya devam ettiği için geriye başka bir sorun kalırsa `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest `` ekler.
- Paylaşım onarımı başarısız olursa ccam o hesap için `could not repair share links: <error>` bildirir ve hesabın bilinmeyen girdi denetimini atlar. Diğer hesaplar yine denetlenir.
- Bir `ccam group` değişikliği yarıda başarısız olursa yeni gruplar zaten kaydedilmiştir ve değişiklik `~/.local/state/ccam/group-change.json` dosyasına not edilir. ccam, değişikliği `ccam doctor --fix` ile tamamlamanızı söyler; bu komut MCP adımları dahil geri kalanını yürütür.
- Sembolik bağlantı olan bir `.credentials.json`, süresi dolmuş bir giriş ve ortamdaki kimlik bilgileri bildirilir ama asla değiştirilmez.
- Eklenti kayıtları atomik olarak yeniden yazılır, ancak `.ccam-backup/` içine kopyalanmaz.

## İlgili

- [Hesaplar arasında paylaşım](/features/share)
- [Mevcut kurulumu kopyalama](/features/migrate)
- [Komut başvurusu](/docs/commands)
