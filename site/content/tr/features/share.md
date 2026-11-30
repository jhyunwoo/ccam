---
title: "Hesaplar arasında paylaşım"
description: "ccam grupları MCP sunucularını, settings.json, CLAUDE.md, uzantıları ve konuşma geçmişini Claude Code hesapları arasında paylaşır; her giriş ayrı kalır."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Her hesap kendi girişini korur. Geri kalan her şey **gruplar** üzerinden paylaşılabilir: grup, paylaştığı öğeleri ve içindeki hesapları belirler; ccam da bu hesapların her birinin dosyalarını tek bir klasöre (`~/.local/share/ccam/groups/<group>/`) bağlar. Böylece bir hesapta yaptığınız değişiklik hepsinde görünür.

## Neler paylaşılabilir

| Öğe | Paylaşılan |
| --- | --- |
| `mcp` | MCP sunucuları: grubun `mcp.json` dosyası, başlangıçta Claude Code'a verilir ([Paylaşılan MCP sunucuları](/features/mcp)) |
| `settings` | `settings.json`: izinler, hook'lar, model, durum satırı |
| `memory` | genel `CLAUDE.md` |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | konuşma geçmişi: `projects/` ve `history.jsonl`; böylece bir konuşmaya başka bir hesap devam edebilir |

İlk hesabınız, konuşma geçmişi dışında her şeyi paylaşan `default` grubunu oluşturur; aksini söylemediğiniz sürece sonraki hesaplar da bu gruba katılır. Bir hesabın gruplarından hiçbiri bir öğeyi paylaşmıyorsa o öğe hesabın kendi klasöründe kalır.

Giriş dosyaları `.credentials.json` ve `.claude.json` asla paylaşılmaz. ccam yalnızca sabit bir listedeki yolları bağlar ve bu iki dosya listede yoktur.

## Gruplar

En sık yapılan değişiklik, bir hesaptaki konuşmalara başka bir hesapta devam edebilmektir. Bunun için gruba geçmişi ekleyin:

```sh
ccam group set default --add history
```

Bundan sonra `default` grubundaki tüm hesaplar tek bir konuşma geçmişini paylaşır. Bir hesap birkaç grupta olabilir, ancak her öğe yalnızca tek bir gruptan gelir. Geçmişi diğer hesaplarınızla değil de yalnızca `work` ile `side` arasında paylaşmak için geçmişi `default` dışında tutun ve bu ikisine ayrı bir grup verin. Bu kurulum `config.toml` içinde şöyle görünür:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work`, bir hesabın neyi hangi grup üzerinden paylaştığını gösterir. Aynı değişiklikleri [kontrol panelinin](/features/dashboard) **Groups** sekmesinde de yapabilirsiniz; bir hesabın gruplarını seçmek için hesabın üzerindeyken `s` tuşuna basın.

## Kullanım

Hesaplar adla ya da numarayla, öğeler ise `mcp`, `settings`, `memory`, `extensions` ve `history` değerlerinden oluşan, virgülle ayrılmış bir listeyle verilir. Hesap eklerken gruplarını `ccam add --group <group>` (birden çok kez verilebilir) ya da `--no-group` ile seçersiniz ([Hesap ekleme](/features/accounts)).

### Grupları görme

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (ya da `ccam group list`) grupları, her birinin neyi paylaştığını ve hesaplarını listeler. `ccam group show default` bunlara grubun klasörünü ve MCP sunucularını da ekler. `ccam share work` ise öbür taraftan bakar: tek bir hesabın neyi, hangi grup üzerinden paylaştığını gösterir.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Grup oluşturma

```sh
ccam group add team --items history --members work,side
```

`ccam group add`, `--items` ile verilen öğeleri `--members` ile verilen hesaplar arasında paylaşan bir grup oluşturur. `--members` seçeneğini atlayıp hesapları sonradan `ccam group join` ile ekleyebilirsiniz. Hesaplardaki bu öğelerin kopyaları grubun klasörüne taşınır: ilk kopya klasörü doldurur, diğerleri onunla birleştirilir ve farklı olan her dosya hesabın yedeğinde saklanır ([Bir hesap paylaşmaya başladığında](#when-an-account-starts-sharing)). Hangi hesabın kopyasının önce gireceğini `--from <account>` belirler; bu seçenek yoksa önce varsayılan hesap, ardından numara sırasıyla diğer hesaplar gelir.

### Grubun paylaştıklarını değiştirme

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add` ile gruptaki her hesap öğeleri paylaşmaya başlar, `--remove` ile paylaşmayı bırakır; ikisi birlikte verilebilir. `--items` bunun yerine listenin tamamını belirler ve bu ikisiyle birlikte kullanılamaz. Bir öğeyi paylaşmayı bırakan hesap, grubun içeriğinin bir kopyasını saklar; `--fresh` ile o içerik olmadan başlar (içe aktarılmış bir klasör yine de kopya tutar). `--from`, `ccam group add` komutundaki gibi çalışır.

### Gruba hesap ekleme ve gruptan çıkarma

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal`, `personal` hesabını `team` grubuna koyar; hesap böylece grubun öğelerini paylaşmaya başlar. Bu öğelerden birini zaten başka bir gruptan alan hesap reddedilir; `--replace` önce hesabı o gruptan çıkarır. `ccam group leave team side`, `side` hesabını gruptan çıkarır: hesap, MCP sunucuları dahil grubun öğelerinin bir kopyasını saklar ya da `--fresh` ile onlar olmadan başlar ([Bir hesap paylaşmayı bıraktığında](#when-an-account-stops-sharing)). İki komut da aynı anda birkaç hesap alabilir.

### Grubu yeniden adlandırma ve kaldırma

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` grubu yalnızca yapılandırmada yeniden adlandırır; hiçbir şey taşınmaz. `ccam group remove pair --leave` önce grubun hesaplarını gruptan çıkarır (her birinde öğelerin bir kopyası kalır), sonra grubu kaldırır. `--leave` verilmezse hâlâ hesabı olan bir grup kaldırılmaz ([ayrıntılar](#renaming-removing-and-the-old-format)).

### Planlar, sorular ve kuru çalıştırma

```sh
ccam --dry-run group set default --add history
```

Veri taşıyan her komut bir plan yazdırır, grubun kopyasından farklı olan her dosyayı size sorar ve bir şeyi değiştirmeden önce `Proceed? [y/N]` diye onay ister:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` planı yazdırır ve hiçbir şeyi değiştirmez; zaten hiçbir şey taşımayan `ccam group rename` bu seçeneği reddeder. `--prefer group|mine|merge`, sormak yerine her çakışmayı aynı şekilde çözer. `-y` ya da `--yes` sormadan çalışır; çakışmalar o zaman `--prefer` seçeneğine, o da yoksa her dosyanın varsayılanına göre çözülür ([çakışmalar](#how-it-works)).

## Bir hesap paylaşmaya başladığında

Bir hesap bir öğeyi paylaşmaya başladığında (bir gruba katıldığında ya da grubu o öğeyi eklediğinde) ccam:

1. her hesap için taşıyacağı, kopyalayacağı ya da bağlayacağı her dosyanın planını yazdırır ve başlamadan önce sorar;
2. grup henüz boşsa hesabın dosyalarını grup klasörüne taşır, boş değilse grupta henüz olmayan dosyaları ekler;
3. aynı dosya iki tarafta farklıysa grubun sürümünü mü koruyacağını, sizinkini mi kullanacağını yoksa JSON'u mu birleştireceğini sorar;
4. özgün dosyanızı hesap klasörünün içindeki `.ccam-backup/<time>/` altında saklar;
5. özgün dosyanın yerine gruba giden bir bağlantı koyar.

Konuşma dosyaları oturum kimliklerine göre adlandırıldığı için birkaç hesabın geçmişi çakışmadan birleşir.

Oturum, taşınan dosyalara yazmayı sürdürdüğü için Claude Code bir hesapla çalışırken ccam o hesabı değiştirmez; Claude Code'un nasıl başlatıldığı (arka plan oturumları dahil) fark etmez. Önce oturumdan çıkın. ccam kaydetmeden hemen önce yeniden denetler; böylece ccam yanıtınızı beklerken başlayan bir oturumu da yakalar.

## Bir hesap paylaşmayı bıraktığında

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` tek bir hesabı gruptan çıkarır, `ccam group set default --remove history` ise bütün bir grubun bir öğeyi paylaşmasını durdurur. İki durumda da bağlantı kaldırılır ve hesap, grubun o anki içeriğinin kendine ait bir kopyasını alır; grubun MCP sunucuları da hesabın kendi `.claude.json` dosyasına, hesabın kendi sunucularının yanına girer. Bunun yerine boş başlamak için `--fresh` ekleyin; plan o zaman yüklenmeyi bırakacak MCP sunucularını listeler. `~/.claude` gibi içe aktarılmış bir klasör her zaman bir kopya tutar. Grup ise içeriğini diğer hesaplar için korur.

## Mevcut bir kurulumu kopyalama

Claude Code'u ccam'den önce kullandıysanız ayarlarınız `~/.claude` içinde, MCP sunucularınız da `~/.claude.json` içindedir. `ccam migrate` bunları bir gruba kopyalar; böylece bu öğeleri paylaşan her hesapta hepsi hazır olur:

```sh
ccam migrate
```

ccam neyi kopyalayacağını gösterir ve önce sorar. `~/.claude` klasörünü yalnızca okur, hiçbir girişi kopyalamaz; konuşma geçmişini de yalnızca `--history` ile kopyalar. Kontrol listesi, seçenekler ve MCP girişleri [Mevcut kurulumu kopyalama](/features/migrate) sayfasında anlatılır.

## MCP sunucuları

Claude Code, MCP sunucularını girişle birlikte `.claude.json` dosyasında saklar; bu yüzden o dosya paylaşılamaz. ccam bunun yerine grubun sunucularını grubun `mcp.json` dosyasında tutar ve Claude Code'u `--mcp-config=<group>/mcp.json` ile başlatır:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Bir oturum içinde `claude mcp add` ile eklediğiniz sunucu o hesapta kalır; hesap bir sonraki başlatıldığında ccam sunucunun adını, onu gruba taşıyan komutla birlikte gösterir (`ccam mcp import work gh`). OAuth ile giriş yapan sunucuların girişleri her hesabın kendi girişiyle birlikte saklanır; bu yüzden her hesapta `/mcp` ile bir kez giriş yapın. Komutlar, `sync` stratejisi ve Remote Control [Paylaşılan MCP sunucuları](/features/mcp) sayfasında anlatılır.

## Aynı klasörde iki hesap

Konuşma geçmişini paylaşan hesaplar aynı dosyalara yazar. Aynı gruptan başka bir hesabın zaten çalıştığı bir klasörde ikinci bir Claude Code oturumu başlatırsanız ccam sizi uyarır ve devam edip etmeyeceğinizi sorar.

## Nasıl çalışır

Kullanılan dosyalar:

- `~/.config/ccam/config.toml`: `[[group]]` girdileri: `name`, `items`, `members` ve klasörün adı farklıysa `dir`.
- `~/.local/share/ccam/profiles/<name>/`: hesabın `CLAUDE_CONFIG_DIR` klasörü.
- `~/.local/share/ccam/groups/<folder>/`: paylaşılan kopyalar.

`config.toml` okunurken her hesabın grupları öğe başına tek bir klasöre çözümlenir. Bu işlem beş hesap için yaklaşık 25 µs sürer; bu yüzden bir başlatma yine yalnızca `config.toml` dosyasını okur. Bir hesabın aynı öğeyi iki gruptan alacağı bir yapılandırma hatadır ve düzeltilene kadar hiçbir şey başlamaz.

Değişiklikler yapılandırmanın bir kopyası üzerinde yapılır:

1. Komut kopyayı düzenler ve bu sırada kurallar denetlenir.
2. ccam eskiyle yeniyi karşılaştırır ve öğeleri değişen her hesap için bir plan oluşturur. Planlar art arda oluşturulur ve her biri öncekilerin grup klasörlerine ne koyacağını görür; böylece kopyasını gruba yalnızca ilk hesap taşır. Grubun ilk kopyası sırasıyla şuralardan gelir: grup klasörü (zaten bir kopyası varsa), `--from` hesabı, varsayılan hesap, ardından numara sırasıyla diğer hesaplar.
3. Bu hesaplardan biri çalışıyorsa ccam değişikliği reddeder; Claude Code'un nasıl başlatıldığı fark etmez (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``). Geliştirici Modu kapalı bir Windows'ta bir dosya için bağlantı gerekecekse de reddeder.
4. ccam çakışmaları çözer (sorarak ya da `--prefer` ile), planı yazdırır ve onay ister.
5. ccam kaydetmeden hemen önce yeniden denetler. ccam yanıtlarınızı beklerken bir hesap başladıysa değişiklik durur; bu arada başka bir ccam süreci aynı grupları değiştirdiyse de durur (`the groups changed while this plan waited; nothing was moved, make the change again`). Hiçbir şey taşınmadan önce yeni yapılandırma kaydedilir ve değişiklik `~/.local/state/ccam/group-change.json` dosyasına not edilir. Bir adım yarıda kalırsa not yerinde durur: `ccam doctor --fix` değişikliği MCP adımları dahil, kendi sırasıyla ve verdiğiniz yanıtlarla tamamlar. O zamana kadar başka bir grup değişikliği başlamaz (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Önce MCP adımları çalışır. Hesaplar uzantıları bir gruptan çıkardığında, grubun eklenti listelerindeki yollar bir hesabın klasöründen geçiyorsa grup klasörüne yönlendirilir (planda `group plugin lists:`). Ardından planlar sırayla çalışır. Her adım veriyi gruba ya da yedek klasörüne taşır; yalnızca grubun kopyasıyla birebir aynı olan dosyalar yedeklenmek yerine silinir.

ccam her öğenin kapsadığı yolların bir izin listesini tutar. Bu listede olmayan hiçbir şey bir gruba ulaşamaz. ccam ayrıca `.credentials.json` ve `.claude.json` dosyalarını asla paylaşılmayacak dosyalar olarak tanımlar; bunlardan biri listede görünürse dahili bir hatayla durur. `mcp` öğesinin yolu yoktur: sunucu listesi `.claude.json` içinde durduğu için [MCP paylaşımı](/features/mcp) grubun `mcp.json` dosyası üzerinden çalışır.

`side` geçmişi paylaşmaya başladığında, grupta zaten içerik varsa tek bir klasöre, `projects/` klasörüne şunlar olur:

<!-- motion:share-on -->

Grupta o yolda henüz hiçbir şey yoksa onu ilk paylaşan bu hesaptır ve klasörü olduğu gibi oraya taşınır. Aksi hâlde grupta bulunmayan her dosya gruba taşınır; iki tarafta da bulunan dosyalar hesabın klasöründe kalır, yani grubun sürümü korunur. Grubunkiyle aynı olan dosyalar silinir; plan da farklı olanların adını verir (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Ardından hesabın klasörü, hesap klasörünün içindeki `.ccam-backup/<time>/` altına gider ve yerine bir bağlantı konur. Grubun girdisi, katılan hesabın kendi girdisine giden bir bağlantıysa hesabın içeriği bu bağlantının yerine gruba girer. Konuşma dosyaları oturum kimliklerine göre adlandırıldığı için birkaç hesabın geçmişi çakışmadan birleşir. `plugins/` kayıt dosyaları hesap klasöründen geçen mutlak yollar saklar; ccam bu yolları grubun klasörüne yönlendirir ve grubun zaten bir kayıt dosyası varsa hesabın girdilerini onunla birleştirir.

Gruptan ayrılırken bağlantı tersine çevrilir:

<!-- motion:share-off -->

ccam önce grubun o anki içeriğini hesap klasöründeki `.ccam-backup/incomplete-<name>` içine kopyalar ve bağlantıyı ancak kopya tamamlandığında değiştirir. Kopyalama yarıda kalırsa bağlantı yerinde kalır ve `ccam doctor --fix` yeniden kopyalar (böyle bir tamamlamanın planında `restore <entry>: … (copied back from the group before a stop)` görünür). Grup, içeriğini diğer hesaplar için korur.

- ccam bağlantıyı yalnızca, plan oluşturulduğundaki gibi hâlâ gruplar klasörünü gösteriyorsa kaldırır. O zamandan beri değişmiş bir yol (örneğin bağlantının yerinde duran gerçek bir dosya) olduğu gibi bırakılır ve değişiklik durur.
- `--fresh` ile kopyalama atlanır.
- Bir öğeyi klasörü henüz boş olan bir gruba taşıyan hesap, gördüklerinin bir kopyasını yanında getirir; böylece dosyalarını korur. Bu kopya tamamlanana kadar `<group>/.ccam-incomplete-<name>` içinde hazırlanır.
- MCP paylaşmayı bırakan hesap grubun sunucularını korur: sunucular hesabın kendi `.claude.json` dosyasına girer (yedek alınır). Hesabın aynı adlı bir sunucusu zaten varsa o sunucu olduğu gibi kalır. `--fresh` ile plan bunun yerine yüklenmeyi bırakacak sunucuları listeler. Hesap gruba yeniden katılınca kimsenin değiştirmediği kopyalar kaldırılır.
- Bir hesap `extensions` paylaşımından ayrıldığında grubun eklenti listelerindeki yollar, ayrılan hesabın klasöründen geçtikleri yerlerde grup klasörüne yönlendirilir; diğer hesaplar için yeniden yazılan yollar aynı eklentilere çıkar.

İki tarafta da bulunan ve içeriği farklı olan tek bir dosya çakışmadır:

<!-- motion:share-conflict -->

`settings.json` gibi tek dosyalar için seçimi siz yaparsınız; klasörlerin içinde grubun kopyası kalır ve plan farklı olan dosyaların adını verir. Seçenekler dosyaya göre değişir; ilki varsayılandır:

| Dosya | Seçenekler |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Diğer `.json` dosyaları | `keep group`, `use mine`, `merge JSON` |
| Geri kalan her şey | `keep group`, `use mine` |

`merge JSON` nesneleri özyinelemeli olarak birleştirir, dizileri yinelenen öğeleri atarak uç uca ekler ve iki taraf aynı anahtara farklı değer verdiğinde grubun değerini korur; böylece diğer hesaplar hiçbir değişiklik görmez. `keep group` dışındaki her seçenek önce grubun kopyasını hesabın `.ccam-backup/<time>/group/` klasörüne kaydeder. Sizin dosyanız her zaman yedeğe gider.

ccam her başlatmada listedeki her yolu, yalnızca `lstat` ve `readlink` kullanarak hesabın gruplarıyla karşılaştırır. Eksik bağlantı anında oluşturulur. Bağlantı olması gereken yerde gerçek bir dosya, yanlış yeri gösteren bir bağlantı ya da eskimiş bir bağlantı başlatmayı durdurur ve `ccam doctor --fix` komutunu gösterir.

### Yeniden adlandırma, kaldırma ve eski biçim

- `ccam group rename` yalnızca yapılandırmayı değiştirir. Klasör adını korur, grup da bu adı `dir` olarak kaydeder; böylece hiçbir şey taşınmaz ve hiçbir şey kaybolamaz.
- `ccam group remove`, `--leave` eklemedikçe hesabı olan bir grubu kaldırmaz. Bu durumda her hesap bir kopya saklar; klasör de başka bir grup kullanmıyorsa `~/.local/share/ccam/trash/` klasörüne gider.
- Gruplar gelmeden önce `config.toml` her hesap için bir `[profile.share]` tablosu tutuyordu. ccam bu biçimi hiçbir şeyi taşımadan gruplar olarak okur. İlk kaydedişte yeni biçimi yazar ve eski dosyayı `config.toml.bak` olarak saklar. Aynı hesapların paylaştığı öğeler, adını klasörden alan tek bir grup olur; geri kalanlar `default-history` gibi adlar alır ve aynı klasörü kullanmayı sürdürür.

### Windows'ta

Windows sembolik bağlantıları yalnızca Geliştirici Modu'nda (Ayarlar > Sistem > Geliştiriciler için) ya da yönetici hesabıyla oluşturur. Bu yetki yoksa paylaşılan bir klasör, Claude Code için aynı şekilde çalışan bir dizin bağlantı noktasına (junction) dönüşür. Paylaşılan bir dosya (`settings.json`, `CLAUDE.md`, `history.jsonl`) ise yalnızca sembolik bağlantı olabilir; bu yüzden böyle bir bağlantı gerektiren grup değişikliği hiçbir şey taşınmadan reddedilir. Aynı nedenle Windows'taki ilk `ccam add`, `default` grubunu yalnızca `mcp` ve `extensions` ile oluşturur ve bunu belirtir; ayarları, belleği ya da geçmişi paylaşan bir grubu `ccam add --group` ile verirseniz komut reddedilir.

## Bir şey bozulduğunda

```sh
ccam doctor
ccam doctor --fix
```

Paylaşılan bir yol sıradan bir dosyaya dönüşmüşse (örneğin bir yedeği elle geri yükledikten sonra), ccam Claude Code'u başlatmadan durur ve `ccam doctor --fix` komutunu gösterir. Onarım yolu yeniden gruba bağlar: grubun kopyası yoksa dosya grubun kopyası olur; varsa grup kendi kopyasını korur, sizinki de `--fix` komutunun adını verdiği bir yedeğe gider. Yarıda kalmış bir grup değişikliğini de `ccam doctor --fix` tamamlar ([Denetleme ve onarma](/features/doctor)).

## Güvenlik ve uç durumlar

- **Çalışan hesaplar.** Oturum, onu ccam başlatmış olsun ya da olmasın (düz `claude`, bir IDE, arka plan oturumları) bu dosyalara yazmayı sürdürür; bu yüzden Claude Code, değişikliğin taşıdığı hesaplardan biriyle çalışırken değişiklik reddedilir. Denetim kaydetmeden hemen önce yinelenir. Ayrılma ve katılma yalnızca adı verilen hesabı etkiler; `extensions` paylaşımından ayrılınca grubun eklenti listelerindeki yollar da yeniden yazılır, ama diğer hesaplar için anlamları değişmez. `--dry-run` yine de planı yazdırır.
- **Yedekler.** Her plan, hesap klasöründe kendi `.ccam-backup/<time>/` klasörünü alır. ccam bu yedekleri asla silmez.
- **Kendi bağlantılarınız.** Bir yol zaten sizin oluşturduğunuz bir bağlantıysa (örneğin bir dotfiles deposuna) ve grup boşsa, ccam bağlantının hedefini gruba kopyalar, bağlantının kendisini de yedeğe taşır. Hedefe dokunulmaz.
- **İçe aktarılmış klasörler.** `ccam import` ile yerinde kaydedilmiş bir hesap (örneğin `~/.claude`) yerinde değişir; böylece düz `claude` da değişikliği görür. Plan bunu belirtir. Böyle bir hesap gruptan ayrılırken `--fresh` ile bile her zaman bir kopya saklar; `ccam remove` da hesabı unutmadan önce onu gruplarından bu şekilde çıkarır. Hesap bir gruptayken paylaşılan dosyaları grup klasöründe durur; bu yüzden `~/.local/share/ccam` klasörünü silmeden önce hesabı kaldırın (ya da gruplardan çıkarın).
- **Bir klasörde iki hesap.** Geçmişi paylaşan hesaplar aynı dosyalara yazar. Birinin zaten çalıştığı bir klasörde ikincisi başlarken ccam uyarır ve sorar.
- **Elle düzenleme.** `members` listesinde hesap olmayan bir ad varsa ccam onu yok sayar, `ccam doctor` da bunu bildirir. `local`, `on`, `off` ve `none` grup adı olarak kullanılamaz.

## İlgili

- [Paylaşılan MCP sunucuları](/features/mcp)
- [Mevcut kurulumu kopyalama](/features/migrate)
- [Kontrol paneli](/features/dashboard)
- [ccam nasıl çalışır](/docs/how-it-works)
- [Komut başvurusu](/docs/commands)
