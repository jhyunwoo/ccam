---
title: "Paylaşılan MCP sunucuları"
description: "ccam mcp add, add-json, list, remove ve import ile her grup için tek bir MCP sunucu listesi tutun; liste --mcp-config ile verilir ya da her hesaba eşitlenir."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

`ccam mcp` ile bir MCP sunucusunu tüm hesaplarınıza tek seferde ekleyin; `ccam mcp import` ile de bir oturumda eklediğiniz sunucuyu diğer hesaplarla paylaşın. Claude Code kullanıcı MCP sunucularını, hesabın girişini de tutan `.claude.json` dosyasında saklar; bu yüzden bu dosya hesaplar arasında paylaşılamaz. ccam ise paylaşılan sunucuları bir grup dosyasında, `mcp.json` içinde tutar ve başlatmada bu dosyayı grubun her hesabına verir.

## Kullanım

`ccam mcp list` hiçbir şeyi değiştirmez ve `--dry-run` kabul eder; `add`, `add-json`, `remove` ve `import` ise bu seçeneği reddeder ve hiçbir şeyi değiştirmez. Herhangi birinden sonra yazılan `-h` ya da `--help` o komutun yardımını gösterir.

### Sunucu ekleme

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` yerel (stdio) bir sunucu ekler: Claude Code `--` sonrasındaki komutu argümanlarıyla birlikte çalıştırır. `-e` ya da `--env KEY=VALUE` bu komuta bir ortam değişkeni verir ve birden çok kez kullanılabilir.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url`, Claude Code'un ağ üzerinden ulaştığı uzak bir sunucu ekler. Bağlantının türünü `--transport` belirler: varsayılan `http` ya da `sse`. `--header 'Name: value'` her istekle birlikte bir HTTP başlığı gönderir (örneğin bir token) ve birden çok kez kullanılabilir. `add` için `--` sonrasında bir komut ya da `--url` gerekir; ikisi de yoksa komut `a command to run (after --) or --url is required` hatasıyla başarısız olur. `--header` yalnızca `--url` sunucularına, `--env` de yalnızca komut sunucularına uygulanır.

Değişiklik her hesabın bir sonraki başlatılmasından itibaren geçerli olur; çalışan oturumlar başladıkları sunucularla devam eder:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Grupta zaten bulunan bir adı eklerseniz o sunucunun tanımı değişir ve ccam `added` yerine `updated` yazdırır. Sunucular bir hesaba ancak hesap o gruptaysa ve grup MCP paylaşıyorsa ulaşır (`ccam group set <group> --add mcp`); grup paylaşmıyorsa `add` bunu söyler.

### JSON'dan sunucu ekleme

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json`, `claude mcp add-json` ile aynı JSON'u alır. Tanım, `command` ya da `url` içeren bir nesne olmalıdır.

### Grubu seçme

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` ya da `--group` sunucuyu başka bir gruba koyar. Bu seçenek yoksa `add`, `add-json` ve `remove`, hesapların MCP paylaştığı tek bir grup varsa onu, yoksa `default` grubunu kullanır. `import` her zaman hesabın MCP paylaştığı grubu kullanır, `list` de tüm grupları gösterir; bu yüzden `-g` bu ikisini etkilemez.

### Sunucuları listeleme ve kaldırma

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` tüm grupların sunucularını gösterir:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Grupların altında, diğer hesaplara ulaşmayan her sunucuyu da belirtir:

- bir hesabın yalnızca kendisi için eklediği sunucuyu `only in account work: pg` satırıyla;
- tek bir klasör için eklenmiş sunucuyu (yalın `claude mcp add`, aşağıya bakın) `only in account side, for /home/me/code/app only: notes` satırıyla;
- bir hesabın, grup sunucusuyla aynı adı taşıyan kendi sunucusunu `account work has its own …, used in its sessions in place of the group's` satırıyla;
- bu klasörün `.mcp.json` dosyasını, onu onaylaması beklenen hesaplarla birlikte (`waiting for approval in`);
- `in no account, only in ~/.claude.json (plain claude's)` olan sunucuları, onları kopyalayan [`ccam migrate --mcp`](/features/migrate) komutuyla birlikte.

`ccam mcp remove ctx` sunucuyu gruptan ve Remote Control başlatmalarının hesapların `.claude.json` dosyalarında oluşturduğu kopyalardan kaldırır.

### Bir hesabın kendi sunucularını paylaşma

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work`, yalnızca `work` hesabında bulunan sunucuları (tek bir klasör için tanımlananlar dahil) hesabın MCP paylaştığı gruba taşır ve yedek aldıktan sonra hesabın `.claude.json` dosyasından siler. Grubun aynı adla farklı bir tanım kullandığı sunucu atlanır. `--force` bunun yerine eski `mcp.json` dosyasını kaydettikten sonra grubun tanımını değiştirir; `--keep-local` ise girdileri hesabın `.claude.json` dosyasında bırakır ([nasıl yapıldığı](#leaving-and-joining)).

## Nasıl çalışır

Kullanılan dosyalar:

- `~/.local/share/ccam/groups/<group>/mcp.json`: paylaşılan sunucular, `--mcp-config` seçeneğinin okuduğu `{"mcpServers": {…}}` biçiminde. Sunucu girdileri çoğu zaman API anahtarı taşıdığı için dosya `0600` izniyle, geçici bir dosya ve yeniden adlandırma yoluyla yazılır. Yazma yalnızca `<group>/.mcp.json.lock` kilidi altında yapılır; böylece aynı anda çalışan iki `ccam mcp add` komutunun ikisi de sunucusunu korur.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: hesabın sunucularını tutan, Claude Code'a ait dosya. ccam bu dosyada yalnızca `mcpServers` anahtarını tarayıp değerini okur; başlatma yolunda dosyanın tamamını asla ayrıştırmaz.
- `~/.local/state/ccam/mcp/<name>/`: `seen` dosyası, `sync-stamp` (ccam'in yazdığı her kopyanın hash'iyle; böylece ccam kimsenin değiştirmediği bir kopyayı sizin düzenlediğiniz bir kopyadan ayırt edebilir), `sync-checked` (eşitleme stratejisinin en son gördükleri), `kept` (hesabın MCP paylaşımından ayrılırken sakladığı sunucular) ve `.claude.json` yedekleri.

`~/.config/ccam/config.toml` içindeki `mcp_strategy` ile seçilen iki strateji vardır. Varsayılan, bayrak (flag) stratejisidir:

<!-- motion:mcp-flag -->

1. ccam hesabın MCP grubunu bulur ve grubun `mcp.json` dosyasının var olduğunu, dosyayı ayrıştırmadan tek bir `stat` ile denetler.
2. ccam `--mcp-config=<path>` argümanını `claude` sözcüğünün hemen arkasına, sizin argümanlarınızın önüne koyar; böylece kendi `--mcp-config` ya da `--strict-mcp-config` seçenekleriniz bunun üzerine uygulanmaya devam eder.
3. ccam hesabın `.claude.json` dosyasının son başlatmadan beri değişip değişmediğine bakar ve yalnızca değiştiyse sunucularını ayrıştırır.
4. ccam yerini Claude Code'a bırakır (`exec`).

Argüman `claude` sözcüğünün hemen arkasına, sizinkilerin önüne girer:

<!-- motion:launch-mcp -->

Yol iki argüman olarak değil, tek argüman olarak verilir: `--mcp-config=<path>`. Claude Code'un `--mcp-config` seçeneği birden çok değer alır; bu yüzden `claude --mcp-config a.json "prompt"` komutu, istemi ikinci bir yapılandırma dosyası sanır ve `MCP config file not found` hatasıyla başarısız olur. Tek argümanlı biçim bunu önler; böylece arkasından gelen bir istem ya da alt komut sorunsuz çalışır. ccam, Claude Code'un alt komutunu argümanlardan Claude Code'un yaptığı gibi okur (seçenekleri değerleriyle birlikte atlayarak) ve Claude Code'un bu bayrağı reddettiği yerlerde onu eklemez: `remote-control` ya da `rc` için (aşağıda), başta verilen bir arka plan oturumu komutu için (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`) ve `ccam work mcp list`, `get` ve `remove` için. Bu son üçünde ccam bunun yerine grubun sunucularını standart hataya yazar:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Diğer tüm alt komutlar ve tüm oturumlar bayrağı alır. Claude Code, `--mcp-config` sunucularını hesabın kendi sunucularına ek olarak yükler; ad çakışmasında `.claude.json` içindeki girdi kazanır. Bayrak stratejisi `.claude.json` dosyasına yalnızca şu durumlarda yazar: Remote Control için, bir hesap MCP paylaşımından ayrıldığında ya da yeniden katıldığında ([aşağıda](#leaving-and-joining)) ve `ccam mcp import` için.

`claude remote-control` (kısaca `rc`), `--mcp-config` seçeneğini kabul etmez; bu komutla açılan oturumlar sunucuları yalnızca `.claude.json` dosyasından okur. `ccam work rc` için ccam bayrağı eklemez; terminaldeyse grubun sunucularını `.claude.json` dosyasına kopyalayıp kopyalamayacağını sorar (kopyalama, `sync` stratejisinde olduğu gibi yedek alınarak yapılır). Kopya oluşana kadar sorar; sonra yalnızca grubun `mcp.json` dosyası değiştiğinde ya da kopyalanan bir sunucu silindiğinde yeniden sorar ([Remote Control](/guides/remote-control#what-ccam-does)). Böyle bir kopya ad çakışmasında `--mcp-config` karşısında kazandığı için `ccam mcp add`, `add-json`, `remove` ve `import`, grubun diğer hesaplarındaki kopyaları da günceller:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

`✓ Updated` satırı yalnızca bir kopya değiştiğinde görünür. ccam'in eski bir sürümünün oluşturduğu kopya da, `ccam migrate` sonrasında oluşan kopya da aynı şekilde güncellenir.

Bir oturumda `claude mcp add` ile eklenen sunucu yalnızca o hesabın `.claude.json` dosyasına girer. Yalın `claude mcp add` yerel kapsamı kullanır: sunucu yalnızca o hesapta ve yalnızca o klasörde yüklenir (`-s user` sunucuyu hesabın tüm klasörlerinde kullanılabilir yapar). Claude Code ccam sürecinin yerini çoktan almış olduğundan ccam bunu olduğu anda göremez ve bir sonraki başlatmada denetler. `seen` dosyası `.claude.json` dosyasının değiştirilme zamanını ve daha önce bildirilen sunucu adlarını tutar. Zaman farklıysa ccam adları grupla karşılaştırır ve her iki stratejide de her yeni sunucu için bir kez, girdi beklemeden bir ipucu yazdırır:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

O hesabın oturumlarında hesabın sunucusu kazandığı için ipucu, bir grup sunucusuyla aynı adı taşıyan hesap sunucusunu da belirtir.

`mcp_strategy = "sync"` ayarında sunucular `claude mcp list` ve `/mcp` içinde sıradan kullanıcı sunucuları olarak görünür; ccam onları başlatmadan önce her hesabın `.claude.json` dosyasına yazar:

<!-- motion:mcp-sync -->

1. ccam grubun `mcp.json` dosyasının değiştirilme zamanını `sync-stamp` ile, hesabın `.claude.json` dosyasını da en son gördüğüyle karşılaştırır. İkisi de değişmediyse başka hiçbir şey yapılmaz. Değiştiyse her grup sunucusunun hâlâ `.claude.json` içinde olup olmadığını da denetler ve silinmiş bir kopyayı geri koyar (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Claude Code'un kendi kilidini alır: dosyanın yanında `mkdir` ile oluşturulan `.claude.json.lock` klasörü. En fazla 2 saniye bekler ve Claude Code'un kilit kütüphanesi gibi 10 saniyeden eski bir kilidi eskimiş sayar.
3. Mevcut `.claude.json` dosyasını durum klasöründeki `backups/` altına kaydeder ve en yeni 5 yedeği tutar.
4. Her grup sunucusunu `mcpServers` içine yazar, daha önce yazdığı ama grupta artık bulunmayan sunucuları kaldırır ve yalnızca bir şey değiştiyse dosyayı özgün izinleriyle atomik olarak yazar. Yalnızca kendi yazdığı ve o zamandan beri kimsenin değiştirmediği kopyaları değiştirir ya da kaldırır. Hesabın bir grup sunucusuyla aynı adı taşıyan kendi sunucusu varsa ccam hesabın sunucusunu korur ve bunu bir kez söyler: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Yeni damgayı her kopyanın hash'iyle birlikte kaydeder ve Claude Code `--mcp-config` olmadan başlar.

Claude Code çalışırken `.claude.json` dosyasını yeniden yazdığı için hesabın bir oturumu çalışıyorsa (Claude Code nasıl başlatılmış olursa olsun) eşitleme `ccam: account work is already running, skipping MCP sync` mesajıyla atlanır. Başarısız bir eşitleme `ccam: MCP sync failed (launching anyway): …` yazdırır ve başlatma yine de sürer.

### Ayrılma ve katılma

MCP paylaşmayı bırakan hesap (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) grubun sunucularını korur: plan bunları yedek alarak hesabın `.claude.json` dosyasına kopyalar; hesabın aynı adlı kendi sunucuları olduğu gibi kalır. `--fresh` ile hesap hiçbirini almaz ve plan yüklenmeyi bırakacak sunucuları listeler. Hesap bu sunucuların bulunduğu bir gruba yeniden katıldığında, kimsenin değiştirmediği saklı kopyalar kaldırılır; böylece grubun sonraki düzenlemeleri hesaba ulaşır.

`ccam mcp import`, bir hesabın kendi sunucularını hesabın grubuna taşır:

<!-- motion:mcp-import -->

ccam hesabın sunucularını (kendi sunucularını ve yalnızca tek bir klasör için tanımladıklarını) okur ve her birini anahtar sırasını ve boşlukları yok sayarak grubun aynı adlı sunucusuyla karşılaştırır. Klasör sunucusu her klasörde geçerli bir grup sunucusuna dönüşür (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); iki farklı klasör tanımı olan bir ad reddedilir. Eklenti sunucularını eklentinin kendisi getirdiği için bunlar önerilmez. Grupta bulunmayan ya da grupta aynı tanımla bulunan sunucu kopyalanır. Farklı tanımlı olan atlanır; diğer tüm hesaplar grubun tanımını kullanır:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

`--force` ile grubun sunucusu değiştirilir; önceki `mcp.json` önce grup klasöründeki `.ccam-backup/<time>/mcp.json` dosyasına kaydedilir. Ardından ccam kopyalanan girdileri (hesabın kendi girdileri ve klasör girdileri) aynı kilit altında, durum klasörüne yedek aldıktan sonra tek bir yazmayla hesabın `.claude.json` dosyasından siler. ccam, grubun `mcp.json` dosyasını okuduğu andan bu girdiler silinene kadar kilitli tutar; böylece arada kimse sunucuyu gruptan kaldıramaz. Ad çakışmasında hesabın girdisi grubunkine üstün geleceği için bu kilit gereklidir. `--keep-local` ile girdiler hesabın `.claude.json` dosyasında kalır.

## Güvenlik ve uç durumlar

- **Girişler.** OAuth ile giriş yapan sunucular tokenlarını sunucu listesinde değil, her hesabın `.credentials.json` dosyasında (`mcpOAuth`) tutar; bu yüzden bir sunucuyu paylaştığınızda girişi paylaşılmaz. Her hesapta `/mcp` ile bir kez giriş yapın. ccam girişleri asla kopyalamaz, [`ccam migrate`](/features/migrate) da kopyalamaz: kopyalanan yenileme tokenı, onu taşıyan diğer herkesin girişini geçersiz kılar. [`ccam ext`](/features/ext) ve `ccam doctor`, başka bir hesap giriş yapmışken bir hesabın giriş yapmadığı sunucuları belirtir; `ccam next --continue` de yeni hesapta hangilerinin eksik olduğunu söyler. Gruba hiçbir zaman giriş dosyası girmez.
- **Çalışan hesaplar.** `import` gruba kopyalar ama çalışan bir hesabın kendi girdilerine dokunmaz ve bunu söyler; oturum bittikten sonra komutu yeniden çalıştırın. Eşitleme çalışan hesapları atlar. İkisi de ccam olmadan başlatılan Claude Code oturumlarını algılar.
- **Remote Control kopyaları.** Çalışan bir hesabın kopyasına dokunulmaz: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` `mcp_strategy = "sync"` ayarında her başlatma eşitleme yaptığı için hiçbir şeyin güncellenmesi gerekmez.
- **Bozuk dosyalar.** `.claude.json` geçerli bir JSON değilse eşitleme dosyaya dokunmaz ve hatayı bildirir. Kilit 2 saniye içinde alınamazsa ccam `could not lock … (Claude Code is writing the file)` bildirir.
- **MCP paylaşmayan hesaplar.** `import` reddeder ve hesabı önce MCP paylaşan bir gruba koymanızı söyler (`ccam group join <group> side`).
- **Grup adları.** `-g` yalnızca grup adı alır; ad `groups/` altında bir klasöre dönüştüğü için `../x` gibi adlar reddedilir.

## İlgili

- [Hesaplar arasında paylaşım](/features/share)
- [Mevcut kurulumu kopyalama](/features/migrate)
- [ccam ile Remote Control kullanma](/guides/remote-control)
- [Komut başvurusu](/docs/commands)
