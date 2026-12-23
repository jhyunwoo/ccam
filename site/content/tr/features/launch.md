---
title: "Hesap değiştirme"
description: "Claude Code'u istediğiniz hesapla ccam <name>, hesap numarası, ccwork gibi bir kısayol ya da kontrol paneliyle başlatın. Argümanlar claude'a olduğu gibi gider."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Hesap değiştirmek için Claude Code'u istediğiniz hesapla başlatırsınız: `ccam work`, `ccam 2`, `ccwork` gibi bir kısayol ya da kontrol paneliyle. Addan sonra yazdığınız her şey `claude` komutuna olduğu gibi iletilir; bu yüzden ccam'i `claude` yazacağınız her yerde kullanabilirsiniz: terminalde, bir betikte ya da girdiyi boruyla aktarırken. Bir oturum, bitene kadar kendi hesabında kalır. Bir konuşmayı başka bir hesaba taşımak için [Limit dolduğunda devam etme](/features/next) sayfasına bakın.

## Kullanım

### Hesap başlatma

```sh
ccam work
ccam 2
ccam run work
```

`ccam work`, Claude Code'u `work` hesabıyla başlatır; `ccam 2` ise `ccam list` çıktısında 2 numarayla görünen hesabı başlatır. `ccam run work`, `ccam work` komutunun uzun biçimidir; adsız `ccam run` klasörün hesabını ya da varsayılan hesabı başlatır ([aşağıda](#without-an-account-name)). Hesap adları `add`, `list`, `run` veya `usage` gibi ccam komut adlarıyla aynı olamaz; böylece `ccam <word>` hiçbir zaman belirsiz kalmaz.

### Claude Code'a argüman iletme

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam hesap adından sonraki argümanları okumaz, aynı sırayla `claude` komutuna iletir. Yani `ccam work --resume`, `work` hesabıyla `claude --resume` çalıştırır; `ccam work --help` de Claude Code'un yardımını gösterir. Addan sonra `--` yazmak isteğe bağlıdır. Standart girdi, çıkış kodu ve sinyaller `claude` ile aynı şekilde davranır; böylece girdiyi boruyla aktarabilir ve komutu betiklerden çalıştırabilirsiniz.

ccam kendi seçeneklerini yalnızca hesap adından önce okur: `--dry-run` ve `--fallback` (aşağıda), `auto_switch` açıkken [oturumu kendi hesabında tutan](/features/auto-switch#keep-one-session-on-its-account) `--no-auto-switch`, ilk argüman olarak verildiğinde `ccam <version>` yazdıran `-v` veya `--version` ve ccam'in yardımını `ccam --help` ya da `ccam run --help` olarak gösteren `-h` veya `--help`. Addan sonra gelen her argüman (`--dry-run` ve `--help` dahil) Claude Code'a aittir.

### Kısayol komutları

Kısayol, tek bir hesaba ait ayrı bir komuttur; örneğin `work` için `ccwork`. `ccam add` hesap eklerken bir kısayol oluşturmayı önerir, `ccam shortcut` ise sonradan ekler:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Bundan sonra `ccwork --resume`, `ccam work --resume` ile aynı işi yapar. Kısayolları yeniden adlandırmayı, kaldırmayı ve Windows'taki durumu [Kısayol komutları](/features/shortcuts) sayfası anlatır.

### Kontrol paneli

Argümansız `ccam`, standart girdi ve çıktı bir terminale bağlıysa [kontrol panelini](/features/dashboard) açar, değilse `ccam list` çıktısını yazdırır. Bir hesabın üzerine gelin (ok tuşlarıyla ya da numarasını yazarak) ve başlatmak için `Enter` tuşuna basın; `n` en çok payı kalan hesabı başlatır, `o` ise `--continue`, `--resume` veya başka argümanlar sunar. Kontrol paneli Claude Code başlamadan önce kapanır; böylece terminal önce eski hâline döner.

### Hesap adı vermeden

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

İlk argüman `-` ile başlıyor ve ccam'in kendi seçeneklerinden biri değilse ccam hesabı sizin yerinize seçer ve tüm argümanları Claude Code'a iletir. Geçerli klasöre [`ccam folder`](/features/folder) ile atanmış hesabı, o yoksa varsayılan hesabı kullanır. Varsayılan hesap, `ccam use` ile ayarladığınız hesaptır; ayarlamadıysanız en küçük numaralı hesap ([ayrıntılar](/docs/account-selection#starting-without-an-account-name)).

`ccam use work`, `work` hesabını varsayılan yapar. `ccam folder work ~/code/company` ise varsayılan hangisi olursa olsun `work` hesabını o klasörün ve altındaki tüm klasörlerin hesabı yapar.

### Başlatmayı önizleme

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run`, ccam'in çalıştıracağı komutu yazdırır ve Claude Code'u başlatmadan çıkar. `ccam --dry-run work`, `ccam run --dry-run work` ve (klasörün hesabı ya da varsayılan hesap için) `ccam --dry-run` biçimlerinde çalışır; `--dry-run` ile `--fallback` iki sırada da yazılabilir.

Kuru çalıştırma, bir kabuğa (Windows'ta PowerShell'e) yapıştırabileceğiniz tek bir satır yazdırır. Satır, başlatmanın ortamda değiştirdikleriyle başlar: her zaman `CLAUDE_CONFIG_DIR` ve `CCAM_PROFILE`; kaldırılan bir değişken için (devralınmış bir `CCAM_RELAY` gibi) `env -u <name>`; bir [API anahtarlı hesap](/features/api) için de uç noktası, modeli ve anahtarın nereden geldiği (`ANTHROPIC_API_KEY="$WORK_KEY"`). Anahtarın kendisi asla yazılmaz:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

PowerShell satırı, kabuktaki `VAR=x cmd` biçiminde olduğu gibi değişkenleri iş bitince eski değerlerine döndürür ve komut satırını Claude Code'a `Start-Process` ile iletir; böylece Windows PowerShell 5.1 ve PowerShell 7 satırı aynı şekilde çalıştırır. Başlatma bir değişkene boş değer atıyorsa altına eklenen `#` satırı, 7.5'ten önceki PowerShell sürümlerinin böyle bir değişkeni boş bırakmak yerine kaldırdığını belirtir. npm ile kurulmuş bir `claude.cmd` için satır, başlatmanın kullanacağı `cmd.exe` komutunu çalıştırır ([aşağıda](#safety-and-edge-cases)); başlatmanın orada reddedeceği bir argüman kuru çalıştırmayı da başarısız kılar.

### Limitte yeniden çalıştırma

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback`, `-p` ve `--print` çalıştırmaları içindir. Hesap kullanım limitine ulaşırsa ccam aynı komutu, giriş yapılmış hesaplar arasında en çok payı kalan hesapla yeniden çalıştırır ve yalnızca tamamlanan çalıştırmanın çıktısını iletir ([nasıl karar verdiği](/features/next#run-again-at-the-limit)). `-p` yoksa ccam durur ve `ccam next --auto --continue` komutunu önerir.

## Nasıl çalışır

ccam üzerinden başlattığınızda Claude Code açılmadan önce yaklaşık 4 ms eklenir. ccam `~/.config/ccam/config.toml` dosyasını okur, hesabı bulur, hesap klasörüyle grupları arasındaki bağlantıları denetler, grubun MCP sunucularını ekler, oturumu kaydeder ve kendini `claude` ile değiştirir. Bu sırada `CLAUDE_CONFIG_DIR` hesap klasörünü, `CCAM_PROFILE` de hesap adını gösterir. `relay` ya da [`auto_switch`](/features/auto-switch) açık değilse ccam'den geriye çalışan hiçbir şey kalmaz. Her adımı [ccam nasıl çalışır](/docs/how-it-works#starting-claude-code) sayfası tek tek anlatır.

### Remote Control

`ccam work rc` (ya da `ccam work remote-control`), Claude Code'un Remote Control özelliğini `work` hesabıyla başlatır. Remote Control oturumları MCP sunucularını yalnızca hesabın `.claude.json` dosyasından okur; bu yüzden hesap MCP sunucularını paylaşıyorsa ccam önce sunucuları oraya kopyalamayı önerir ([ccam ile Remote Control kullanma](/guides/remote-control)).

## Güvenlik ve uç durumlar

- Kabukta `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` veya `ANTHROPIC_AUTH_TOKEN` ayarlıysa Claude Code hesabın kendi girişi yerine o anahtarı ya da tokenı kullanabilir; bu yüzden ccam başlatmadan önce standart hataya bir uyarı yazar (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam bu değişkenleri yalnızca okur; [API anahtarlı bir hesap](/features/api) ise onları temizler.
- Bilinmeyen bir ad ya da numara `no account "<name>"` hatasıyla durur ve `ccam list` komutunu önerir. Hiç hesap yoksa ccam, `ccam add <name>` ile bir hesap eklemenizi ister.
- Paylaşılan bir yol sıradan bir dosyaya dönüşmüşse ya da yanlış yeri gösteriyorsa ccam `stopped because of share link problems:` ile durur, sorunları listeler ve `ccam doctor --fix` çalıştırmanızı ister. Başlatma sırasında veri taşımaz.
- Bu hesapla konuşma geçmişini paylaşan (aynı gruptaki) başka bir Claude Code oturumu aynı klasörde çalışıyorsa ccam geçmişin karışabileceği konusunda uyarır ve `Run anyway? [y/N]` diye sorar. Klasörler, sembolik bağlantılar çözüldükten sonra karşılaştırılır. Terminal yoksa (`/dev/null` üzerinden gelen standart girdi de terminal sayılmaz) ya da komut arka planda bir iş olarak çalışıyorsa ccam uyarıyı gösterip devam eder. Yeni bir `-p` çalıştırması kendi konuşmasını başlattığı için uyarı almaz; `--version`, `--help` ve `mcp`, `auth` veya `plugin` gibi konuşma açmayan alt komutlar ise hiç denetlenmez.
- `--dry-run`, MCP eşitlemesini, yeni sunucu bildirimini, `mcp list` notunu, geçmiş denetimini, oturum işaretini, terminal başlığını ve son kullanım zamanını atlar, exec de yapmaz. Paylaşım bağlantılarını yine denetler ve eksik bir bağlantıyı normal bir başlatmanın yapacağı gibi oluşturur.
- `work` zaten çalışırken verilen `ccam work rc`, `.claude.json` dosyasına dokunmaz, bunu bildirir ve Remote Control'ü grubun sunucuları olmadan başlatır. Sunucuları kopyalamak için oturum kapandıktan sonra komutu yeniden çalıştırın. `--dry-run` ile mesajı yazdırır ama ne sorar ne de kopyalar.
- `mcp_strategy = "sync"` ayarlıyken başarısız bir eşitleme `ccam: MCP sync failed (launching anyway): …` yazdırır ve Claude Code zaten tanımlı olan sunucularıyla başlar.
- Windows'ta npm ile kurulmuş bir `claude.cmd`, tam yoluyla ve her argümanı tırnak içinde olacak şekilde `cmd.exe` içinde çalışır; böylece `cmd.exe` hiçbir argümanı kendi sözdizimi (`&`, `%PATH%`) olarak okumaz. Satır sonu içeren bir argüman bu yolla iletilemez; reddedilir ve Claude Code'un yerel (native) sürümünü kurmanız önerilir.

## İlgili

- [Kısayol komutları](/features/shortcuts)
- [Klasöre göre hesaplar](/features/folder)
- [Kontrol paneli](/features/dashboard)
- [ccam nasıl çalışır](/docs/how-it-works)
- [ccam ile Remote Control kullanma](/guides/remote-control)
- [Komut başvurusu](/docs/commands)
