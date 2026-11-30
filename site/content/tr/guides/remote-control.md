---
title: "ccam ile Remote Control kullanma"
description: "Claude Code Remote Control'ü ccam <name> rc ile her hesapla başlatın: geçerli seçenekler, ccam'in MCP sunucularını neden kopyalamayı önerdiği ve sorun giderme."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc`, Claude Code'un Remote Control özelliğini `work` hesabıyla başlatır; böylece bu bilgisayardaki oturumları claude.ai/code üzerinden ya da Claude mobil uygulamasından yönetebilirsiniz. Komut `claude rc` gibi çalışır; tek fark şudur: hesap MCP sunucularını paylaşıyorsa ccam bu sunucuları hesabın `.claude.json` dosyasına kopyalayıp kopyalamayacağını bir kez sorar. Remote Control oturumlarının sunucuları okuduğu tek yer bu dosyadır.

## Başlatma

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` Remote Control'ü `work` hesabıyla, `ccam 2 rc` ise `ccam list` çıktısında 2 numaralı hesapla başlatır. `remote-control`, `rc` komutunun uzun adıdır. [Kısayollar](/features/shortcuts) da aynı şekilde çalışır: `ccwork rc`, `ccam work rc` ile aynıdır. Komutu, işinizi yapacağınız klasörde çalıştırın, ardından `work` ile aynı Claude hesabıyla giriş yapılmış claude.ai/code'u ya da Claude uygulamasını açın.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc` sonrasındaki seçenekler Remote Control'e değiştirilmeden gider: `--name laptop` claude.ai/code'da görünen oturuma ad verir, `--spawn worktree` ise her yeni oturumu kendi git worktree'sinde başlatır ([Remote Control seçenekleri](#remote-control-options)).

```sh
ccam --dry-run work rc
```

Hesap adından önce yazılan `--dry-run`, komutu çalıştırmak yerine yazdırır ([ccam seçenekleri](#ccam-options-and-settings)).

## Seçenekler

Burada iki tür seçenek bir araya gelir: hesap adından önce yazılan ya da ccam ayarlarında duran ccam seçenekleri ve `rc` sonrasına yazılıp Claude Code'a değiştirilmeden ulaşan Remote Control seçenekleri.

### ccam seçenekleri ve ayarları

| Seçenek veya ayar | Ne yapar | Varsayılan |
| --- | --- | --- |
| `--dry-run` (hesaptan önce) | Ortamı ve komutu, varsa MCP bildirimini de yazdırır. Ne soru sorar ne de kopyalar | kapalı |
| `~/.config/ccam/config.toml` dosyasının en üstünde `mcp_strategy = "sync"` | Grubun sunucularını, Remote Control olsun olmasın her başlatmadan önce `.claude.json` dosyasına kopyalar; böylece hiçbir şey sorulmaz | `"flag"` |
| `ccam group leave <group> work` | Hesabı, MCP'yi paylaştığı gruptan çıkarır. Grubun sunucuları hesabın kendi sunucuları olarak `.claude.json` dosyasına kopyalanır; böylece Remote Control onları bulur ve hiçbir şey sorulmaz. `--fresh` ile hesap yalnızca kendi sunucularıyla başlar | `default` grubunda |

Hesap MCP sunucularını paylaşıyorsa ve `.claude.json` dosyasında grubun güncel listesi yoksa ya da kopyalanmış bir sunucu dosyadan silinmişse ccam şunu sorar: `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` sunucuları kopyalar; `N` ya da Enter onlarsız başlatır.

### Remote Control seçenekleri

`rc` sonrasındaki her şey Claude Code'a aittir. Aşağıdakiler Claude Code 2.1.304 sürümündeki `claude remote-control` seçenekleridir; kendi sürümünüzün listesini `ccam work rc --help` yazdırır.

| Seçenek | Ne yapar |
| --- | --- |
| `--name <name>` | claude.ai/code'da gösterilen oturum adı |
| `--remote-control-session-name-prefix <prefix>` | Otomatik oluşturulan oturum adlarının öneki (varsayılan: ana makine adı) |
| `-c`, `--continue` | Remote Control'ün bu klasör için en son kaydettiği oturuma, yaklaşık 4 saat içindeyse yeniden bağlanır |
| `--session-id <id>` | Belirli bir oturuma yeniden bağlanır |
| `--permission-mode <mode>` | Yeni oturumların izin modu: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` veya `plan` |
| `--spawn <mode>` | `same-dir` (varsayılan), `worktree` (her oturum için bir git worktree) veya `session` (tek oturum; oturum bitince çıkar) |
| `--capacity <N>` | `same-dir` ve `worktree` modunda aynı anda açık olabilecek en fazla oturum sayısı (varsayılan 32) |
| `--[no-]create-session-in-dir` | Başlangıçta geçerli klasörde ilk oturumu oluşturur (varsayılan açık) |
| `--[no-]chrome` | Yeni oturumlarda Claude in Chrome (varsayılan kapalı) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Hata ayıklama ve ayrıntılı çıktı |

ccam, Claude Code'a verilen komutu Claude Code'un yaptığı gibi okur (seçenekleri değerleriyle birlikte atlayarak); bu yüzden `ccam work rc --name laptop` de `ccam work --model opus rc` de Remote Control'ü başlatır. ccam'in tanımadığı bir seçenek değersiz sayılır; işi garantiye almak için `rc` komutunu hesap adının hemen arkasına yazın.

## ccam ne yapar

Başlatma her zamanki yolu izler ([Hesap değiştirme](/features/launch)); tek fark MCP adımındadır:

<!-- motion:launch-rc -->

1. ccam, her başlatmada olduğu gibi hesabı bulur, paylaşım bağlantılarını denetler ve `claude` yolunu çözer.
2. Komutun `rc` veya `remote-control` olduğunu görür ve `--mcp-config` argümanını eklemez.
3. Hesap MCP sunucularını paylaşıyorsa grubun `mcp.json` dosyasını `~/.local/state/ccam/mcp/work/` içindeki `sync-stamp` ile karşılaştırır ve grubun her sunucusunun hâlâ `.claude.json` içinde olup olmadığını denetler. `.claude.json` güncel sunucuları zaten içeriyorsa ya da grubun hiç sunucusu yoksa doğrudan 6. adıma geçer.
4. Aksi hâlde oturumlarda eksik kalacak sunucuları adlarıyla sayar:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. `y` yanıtında `.claude.json` dosyasının yedeğini kaydeder, Claude Code'un kendi kilidini alır, grubun sunucularını `mcpServers` içine ekler ve hesabın diğer sunucularını korur. Hesabın, grup sunucularından biriyle aynı adı taşıyan kendi sunucusu varsa ccam hesabınkini korur ve bunu bildirir. `N` yanıtında, terminal yoksa ya da hesap çalışıyorsa hiçbir şeyi değiştirmez ve bunu bildirir:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Oturumu kaydeder, `CLAUDE_CONFIG_DIR` değişkenini hesap klasörüne ayarlar ve `exec` ile yerini `claude rc` komutuna bırakır.

Remote Control bundan sonra bir sunucu olarak çalışmaya devam eder. Sizin için başlattığı her oturum bu sürecin alt sürecidir, yani `work` olarak çalışır: `work` hesabının girişini, ayarlarını ve konuşma geçmişini kullanır, harcadığı da `work` hesabının kullanım limitinden düşer. ccam'in başlattığı bir Remote Control sunucusu çalıştığı sürece ccam hesabı çalışıyor sayar. Düz `claude remote-control` ile başlatılmış bir sunucu ise yalnızca oturumu varken sayılır; henüz oturumu olmayan böyle bir sunucuyu ccam göremez.

Farkı kuru çalıştırmada görebilirsiniz. Normal bir başlatma grubun sunucularını argüman olarak taşır, Remote Control taşımaz:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Neden böyle çalışır

**Remote Control `--mcp-config` almaz.** Normal başlatmalarda ccam grubun sunucularını Claude Code'a `--mcp-config=<path>` olarak verir ve Claude Code'un dosyalarına hiç yazmaz. `claude remote-control` bu seçeneği komut adından önce verilirse reddeder, sonra verilirse de kabul etmez; bu yüzden ccam 0.6.0'dan önce `ccam work rc`, MCP sunucularını paylaşan her hesapta başarısız oluyordu. ccam artık bu seçeneği eklemiyor.

**Oturumlar sunucuları yalnızca `.claude.json` dosyasından okur.** Remote Control'ün başlattığı oturumlar komut satırındaki seçenekleri devralmaz. Kullanıcı MCP sunucularını bulabildikleri tek yer hesabın `.claude.json` dosyasıdır. Bu dosya hesabın giriş bilgilerini ve klasör başına durumunu da tuttuğu için ccam onu `settings.json` gibi paylaşılan bir kopyaya bağlayamaz. Paylaşılan listeyi oturumlara ulaştırmanın tek yolu, sunucuları bu dosyaya kopyalamaktır.

**ccam yazmadan önce sorar.** Varsayılan flag stratejisinde ccam başlatma sırasında `.claude.json` dosyasına dokunmaz. Remote Control, oraya yazmak zorunda olduğu tek başlatmadır; bu yüzden önce sorar, yedek alır ve `mcpServers` dışında hiçbir şeye dokunmaz. (Başlatmalar dışında MCP paylaşımından ayrılmak ya da ona katılmak ve `ccam mcp import` da planlarında belirtildiği gibi bu dosyaya yazar.)

**Hesap çalışırken yazmaz.** Claude Code oturum boyunca `.claude.json` dosyasını yeniden yazar; dışarıdan yapılan bir değişiklik kaybolur ya da üzerine yazılır. Bu yüzden hesabın tek bir oturumu bile çalışıyorsa ccam kopyalamayı atlar; başka bir Remote Control sunucusu ve ccam olmadan başlatılmış Claude Code da buna dahildir.

**Her değişiklikte bir kez sorar.** Kopyalamadan sonra `sync-stamp`, grubun `mcp.json` dosyasının değiştirilme zamanını tutar. ccam yalnızca bu dosya değiştiğinde (örneğin `ccam mcp add` sonrasında) ya da kopyalanmış bir sunucu `.claude.json` dosyasından silindiğinde yeniden sorar. `N` yanıtını verirseniz henüz bir kopya olmadığı için her Remote Control başlatmasında sorar.

**`ccam mcp` kopyaları güncel tutar.** Adlar çakıştığında `.claude.json` içindeki kayıt `--mcp-config` seçeneğine üstün gelir; yani eski bir kopya normal başlatmalarda da daha yeni bir tanımı gölgede bırakır. Bu nedenle `ccam mcp add`, `add-json`, `remove` ve `import` ile `ccam migrate`, çalışmayan her hesaptaki kopyaları günceller ve bir kopya değiştiğinde bunu bildirir:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Terminal yoksa yanıt hayırdır.** Remote Control çoğu zaman bir betikten, bir hizmetten ya da `nohup` ile, yani yanıt verecek kimsenin olmadığı bir yerden çalıştırılır. ccam bu durumda beklemez, sunucular olmadan başlar.

## Sorunlar ve çözümleri

### Remote Control oturumlarında paylaşılan MCP sunucuları eksik

Soruya `N` yanıtı verildi, terminal yoktu ya da hesap çalışıyordu. Remote Control'ü durdurun, hesabın diğer oturumlarını kapatın ve `ccam work rc` komutunu bir terminalde yeniden çalıştırıp `y` yanıtını verin. Bir daha sorulmasın istiyorsanız `~/.config/ccam/config.toml` içinde `mcp_strategy = "sync"` ayarlayın. Açık bir oturumdaki sunucular oturum sürerken değişmez; kopyalamadan sonra yeni bir oturum başlatın.

### "Account work is running, so its .claude.json is left alone"

`work` hesabının bir oturumu hâlâ açık: normal bir `ccam work`, bir kısayol ya da başka bir Remote Control sunucusu. O oturumdan çıkın ve `ccam work rc` komutunu yeniden çalıştırın. Başka bir hesabın çalıştırdığı oturumlar sayılmaz.

### ccam her seferinde soruyor

Sunucuları henüz kopyalamadınız. Bir kez `y` yanıtı verin ya da `mcp_strategy = "sync"` ayarlayın. Remote Control'de bu sunucuları hiç istemiyorsanız hesabın MCP paylaşımını sunucuları tutmadan bitirin: `ccam group leave default work --fresh`. Ya da MCP'yi, hesabın üyesi olmadığı ayrı bir grupta tutun. Seçeneksiz bir `ccam group leave` grubun sunucularını hesabın `.claude.json` dosyasına kopyalar; böylece sunucular Remote Control'de de olur.

### `ccam work rc` hemen `--mcp-config` ile ilgili bir hatayla başarısız oluyor

ccam sürümünüz 0.6.0'dan eski ve Remote Control'e `--mcp-config` geçiriyor. `ccam update` çalıştırın. Güncel bir ccam'de aynı hata, `rc` öncesinde değer alan bilinmeyen bir seçenek olduğunu ve ccam'in bu değeri komut sandığını gösterir; `rc` komutunu hesap adının hemen arkasına yazın.

### `ccam mcp` ile yapılan değişiklik Remote Control'e ulaşmıyor

`ccam mcp add` ve `remove` kopyaları yalnızca çalışmayan hesaplarda günceller ve bunu bildirir: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control'ü durdurup yeniden başlatın; ccam değişen `mcp.json` dosyasını görür ve yeniden sorar.

### Grubunki yerine kendi sunucum kullanılıyor

Hesabın, grup sunucularından biriyle aynı adı taşıyan kendi sunucusu varsa kopyalama onu yerinde bırakır ve bunu bildirir: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Grubunkini kullanmak için hesabınkini kaldırın (`claude mcp remove -s user <name>`). Kendi sürümünüzü bütün hesaplara vermek içinse onu `ccam mcp import work <server> --force` ile gruba taşıyın. `.claude.json` yedekleri `~/.local/state/ccam/mcp/work/backups/` içindedir; bu klasörde en yeni beş yedek tutulur.

### Kopyalanan sunucuları kaldırmak istiyorum

`ccam mcp remove <server>` sunucuyu gruptan ve bütün kopyalardan kaldırır. Kopyalamadan önceki duruma dönmek için, hesabın hiçbir oturumu çalışmıyorken `~/.local/state/ccam/mcp/work/backups/` içindeki en yeni yedeği geri yükleyin.

### Remote Control klasöre güvenip güvenmeyeceğinizi soruyor ya da terminal olmadan çıkıyor

Klasör güveni her hesabın kendi `.claude.json` dosyasında saklanır; bu yüzden `personal` hesabıyla güvendiğiniz bir klasör `work` için yenidir. O klasörde bir kez `ccam work` çalıştırıp onay verin, ardından Remote Control'ü orada başlatın.

### "You must be logged in with a Claude account that has a subscription"

Remote Control, Claude aboneliğiyle yapılmış bir giriş ister. Hesabın e-posta adresini `ccam list` ile kontrol edin, gerekirse `ccam login work` ile yeniden giriş yapın.

### Oturum telefonda görünmüyor

Claude uygulamasında ya da claude.ai/code'da başka bir Claude hesabıyla giriş yapılmış. O hesabı, `ccam list` komutunun `work` için gösterdiği e-posta adresiyle karşılaştırın.

### ccam, bu klasörde başka bir Claude Code oturumunun konuşma geçmişini paylaştığı konusunda uyarıyor

Aynı geçmiş grubundaki başka bir hesap aynı klasörde çalışıyor. İki hesaptan aynı konuşmayı sürdüren oturumlar geçmişi birbirine karıştırabilir. Yalnızca farklı konuşmalar üzerinde çalışacaklarsa `y` yanıtı verin; değilse Remote Control'ü başka bir klasörde başlatın.

## İlgili

- [Hesap değiştirme](/features/launch)
- [Paylaşılan MCP sunucuları](/features/mcp)
- [Hesaplar arasında paylaşım](/features/share)
- [Hesap ekleme](/features/accounts)
