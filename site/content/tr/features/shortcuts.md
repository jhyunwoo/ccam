---
title: "Kısayol komutları"
description: "ccam shortcut ile bir hesaba ccwork gibi kendi komutunu verin, ~/.local/bin içindeki bağlantıları da ccam shims install ile yeniden oluşturun."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Kısayol, adını kendiniz koyduğunuz ve Claude Code'u belirli bir hesapla başlatan komuttur: `ccwork --resume`, `ccam work --resume` ile aynı işi yapar. Kısayol, `~/.local/bin` içinde ccam'e giden bir bağlantıdır; bu yüzden bash, zsh, betikler ve programları `PATH` üzerinden çalıştıran her yerde çalışır. Kısayollar isteğe bağlıdır; sık başlattığınız hesaplar için oluşturun.

## Kullanım

### Kısayol oluşturma

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork`, Claude Code'u `work` hesabıyla başlatan `ccwork` komutunu oluşturur; `ccam shortcut 2 ccside` aynısını 2 numaralı hesap için yapar. Hesap eklerken `--shortcut` kısayolu aynı adımda oluşturur:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Bir hesabın en fazla bir kısayolu olur; kısayol `~/.config/ccam/config.toml` içinde `shortcut` olarak saklanır. `ccam add` sihirbazı önce `Create a shortcut command for <name>? [y/N]`, ardından `Shortcut name [cc<name>]:` diye sorar. Sihirbaz dışında `ccam add` kısayolu yalnızca `--shortcut` ile oluşturur. `ccam list` her hesabın kısayolunu, kısayolu yoksa `-` gösterir.

Ad şu kurallara göre, bu sırayla denetlenir:

- ad `a-z`, `0-9`, `.`, `-` ve `_` karakterlerinden oluşmalı, harf ya da rakamla başlamalı ve 1 ile 64 karakter arasında olmalı;
- `ccam`, `claude` ya da `run`, `usage` gibi bir ccam komutu olmamalı;
- başka bir hesabın kısayolu olmamalı;
- `~/.local/bin` içinde var olan bir dosya olmamalı; ccam'in oluşturduğu bir bağlantı (bu hesabın kendi kısayolu gibi) bunun dışındadır;
- `PATH` içindeki başka bir yürütülebilir dosyanın adı olmamalı.

`config.toml` yüklenirken de aynı kurallara göre denetlenir. Bir kısayolu elle düzenler ve kalıba uymayan bir ad, `claude` ya da `ccam` adını veya iki hesabın kullandığı bir adı verirseniz, siz düzeltene kadar her komut hesabın adını veren bir mesajla başarısız olur.

`--dry-run` ile `ccam shortcut` adı denetler ve hiçbir şeyi kaydetmeden ya da bağlamadan `Would set the shortcut of work to ccwork.` yazdırır.

### Kısayolu gösterme, yeniden adlandırma ve kaldırma

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

Komut adı verilmeden çalıştırılan `ccam shortcut work`, hesabın kısayolunu gösterir. Yeni bir komut adı verirseniz kısayol yeniden adlandırılır: ccam eski bağlantıyı siler ve yenisini oluşturur. `--remove` kısayolu ve bağlantısını siler. `--dry-run` ile kaldırma işlemi `Would remove ccwork, the shortcut of work.` yazdırır ve hiçbir şeyi değiştirmez.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Komut adıyla `--remove` seçeneğini birlikte verirseniz komut `give a command or --remove, not both` hatasıyla durur. Hesabın zaten taşıdığı adı yeniden verirseniz ccam `work: ccwork (unchanged)` yazdırır ve bağlantı eksikse yeniden oluşturur.

### Kısayolu kullanma

```sh
ccwork -p "summarise" --output-format json
```

Kısayol, `ccam <name>` komutunun addan sonraki argümanlara yaptığı gibi her argümanı Claude Code'a iletir. `--dry-run` ve `--help` de buna dahildir: bir başlatmayı önizlemek için `ccam --dry-run work` kullanın.

### Bağlantıları yeniden oluşturma

```sh
ccam shims install
```

`ccam shims install` eksik olan her kısayol bağlantısını oluşturur, eskimiş olanları da komutu çalıştırdığınız ccam ikili dosyasına yönlendirir (örneğin ccam'i taşıdıktan sonra). Bir kısayolun yerinde başka bir dosya bulunması diğerlerini durdurmaz. Komut argüman almaz ve `--dry-run` seçeneğini `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed `` mesajıyla reddeder.

## Nasıl çalışır

ccam bir kısayol adını kaydetmeden önce adı bin klasöründe ve `PATH` içindeki diğer tüm klasörlerde denetler:

<!-- motion:shortcuts-check -->

Ad, denetimlerden sırayla geçer. Her denetimin yanında o denetimin reddettiği bir ad durur: `Work` kalıba uymaz, `run` bir ccam komutudur, `ccside` başka bir hesaba aittir, `ccfile`, `~/.local/bin` içinde zaten bulunan bir dosyadır, `git` ise `/usr/bin/git` dosyasını gölgede bırakırdı. Yalnızca tüm denetimlerden geçen ad kaydedilir ve bağlanır.

1. ccam adı önce `^[a-z0-9][a-z0-9._-]{0,63}$` kalıbıyla, ardından ccam'in kendi komut adlarıyla ve diğer hesapların kısayollarıyla karşılaştırır. `~/.local/bin/<name>` yoluna bakar; `PATH` içindeki diğer klasörlerin birinde bu adı taşıyan ve ccam'e giden bir bağlantı olmayan bir yürütülebilir dosya varsa adı reddeder.
2. ccam `config.toml` dosyasını önce geçici bir dosyaya yazar, ardından `fsync` ve `rename` ile kaydeder.
3. ccam eski kısayolun bağlantısını siler, ama yalnızca ccam'e giden bir bağlantıysa.
4. ccam yapılandırılmış tüm kısayolları ad sırasıyla dolaşır ve eksik her bağlantıyı, ccam ikili dosyasının gerçek yoluna giden bir sembolik bağlantı olarak oluşturur. Bir kısayolun yerinde başka bir dosya bulunması diğerlerini durdurmaz; hata mesajı her birinin adını verir.

ccam oluşturduğu her bağlantıyı ve her bağlantının çalıştırdığı ikili dosyayı `~/.local/state/ccam/shortcuts.json` dosyasına kaydeder. Bir bağlantı ccam yolunu gösteriyorsa ya da bağlantı ile ccam yolu aynı dosyaya çıkıyorsa ccam'in kendi bağlantısı sayılır. Kayıtlı bir bağlantının ikili dosyası o zamandan beri taşınmış ya da değiştirilmişse (ccam ikili dosyası başka bir klasöre taşınmış ya da yeniden kurulmuşsa) bağlantı eskimiş sayılır ve ccam onu bu ccam ikili dosyasına yönlendirir. Kurulu başka bir ccam kopyasına giden kayıtlı bağlantı olduğu gibi bırakılır. Her silme ve üzerine yazma işlemi bu denetimlerden geçer; böylece ccam kendisinin oluşturmadığı dosyalara (kendi ccam kopyanız ya da kendi oluşturduğunuz bir bağlantı gibi) dokunmaz.

Bir kısayolu çalıştırdığınızda ccam'in ihtiyaç duyduğu tek şey yazdığınız addır:

<!-- motion:shortcuts-link -->

Kabuk `ccwork` komutunu `PATH` içinde bulur, çekirdek bağlantıyı izleyip ccam ikili dosyasını başlatır; programın başlatıldığı ad (`argv[0]`) hâlâ `ccwork` olur. `ccam` dışında bir adla başlatılan ccam, `config.toml` dosyasını bir kez yükler ve `shortcut` değeri bu ad olan hesabı bulur. Ardından yapılandırmayı yeniden okumadan [`ccam <name>`](/features/launch) ile aynı adımları izler ve argümanlarınızı `claude` programına dokunmadan iletir.

Neden kabuk takma adı ya da sarmalayıcı betik değil de sembolik bağlantı? Sembolik bağlantı her kabukta ve betiklerde çalışır, yaklaşık 1 ile 2 ms'ye mal olacak fazladan bir kabuk başlatmayı önler ve başlatma yine tek bir dosya okur. `scripts/perf-check.sh`, bir kısayolu `hyperfine` ile, `ccam <name>` için geçerli olan 10 ms (p95) sınırına göre ölçer.

### Windows'ta

Burada kısayol, `%USERPROFILE%\.local\bin` içindeki `ccwork.exe` dosyasıdır. ccam aramadan önce `.exe` uzantısını (büyük/küçük harfe bakmadan) atar; böylece `ccwork`, `ccwork.exe` ve `CCWORK.EXE` komutlarının üçü de `work` hesabını başlatır. ccam önce sembolik bağlantı oluşturur; Windows buna Geliştirici Modu'nda ya da yöneticiye izin verir. Bu yetki yoksa sabit bağlantı oluşturur: aynı `ccam.exe` dosyası için ikinci bir ad. Bunun için ayrıcalık gerekmez. Sabit bağlantı, `ccam.exe` ile aynı dosyaysa ccam'in kendi bağlantısı sayılır.

Sabit bağlantı her zaman oluşturulduğu dosyayı çalıştırır. Bu yüzden `ccam update`, `ccam.exe` yerine yeni bir dosya koyduğunda sabit bağlantılı her kısayolu yeniler ve `✓ shortcut ccwork renewed` yazdırır. `install.ps1` betiğini yeniden çalıştırdığınızda betik aynı işi `ccam shims install` üzerinden yapar (`OK 2 shortcuts now run the new ccam`); `ccam shims install` ve `ccam doctor --fix` de ccam'in eski bir sürümünün kopyası olan kısayollar için aynısını yapar. Ad denetimi, diğer `PATH` klasörlerinde `<name>` adını `PATHEXT` içindeki her uzantıyla (`.exe`, `.cmd` vb.) arar.

Kısayolu bir kabukta (PowerShell, cmd.exe, Git Bash) yazın. Dosya Gezgini'nden, Çalıştır iletişim kutusundan ya da `Start-Process` ile açılan sembolik bağlantı yalın `ccam` olarak başlar ve hesap yerine kontrol panelini açar.

## Güvenlik ve uç durumlar

- **Hiçbir hesabın sahiplenmediği bağlantı.** `~/.local/bin` içinde ccam'e giden bir bağlantının adını hiçbir hesap kullanmıyorsa (örneğin `config.toml` içindeki `shortcut` değerini elle düzenledikten sonra) ccam varsayılan hesaba geçmez, `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) `` mesajıyla durur. Adı `ccam shortcut` ile yeniden ayarlayın ya da bağlantıyı silin.
- **Var olan dosyalar.** ccam kendi oluşturmadığı bir dosyanın yerine asla başka dosya koymaz. `ccam shims install` bu durumda `<path> already exists and is not a ccam link, so it was left alone` bildirir ve diğer bağlantıları yine oluşturur. `ccam add` ve `ccam import` de o zaman `shortcut: ccwork (not created; see above)` yazdırır.
- **Taşınmış ccam ikili dosyası.** ccam ikili dosyasını taşırsanız ccam'in oluşturduğu bağlantılar artık var olmayan bir yolu gösterir. `ccam shims install` (ya da `ccam doctor --fix`) bu bağlantıları, komutu çalıştırdığınız ccam ikili dosyasına yönlendirir.
- **Yeniden adlandırma ve kaldırma.** `ccam rename` kısayol adını korur. Bağlantı ccam'i gösterdiği ve ccam adı `config.toml` içinde aradığı için bağlantı çalışmayı sürdürür. `ccam remove` hesabın bağlantısını siler. `ccam shortcut <account> <new>` yenisini oluşturmadan önce eski bağlantıyı siler.
- **PATH.** ccam bir bağlantı oluşturduğunda `~/.local/bin` klasörü `PATH` içinde değilse `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` ve ardından eklemeniz gereken `export PATH=...` satırını yazdırır. Windows'ta ise bunun yerine klasörü kullanıcı `PATH` değişkeninize ekleyen PowerShell satırını yazdırır.
- **Sonradan denetleme.** `ccam doctor`, `missing shortcuts in /home/me/.local/bin: ccwork` satırını ve ccam'in eski bir sürümünü çalıştıran kısayolları bildirir; klasör `PATH` içinde değilse uyarır. `ccam doctor --fix` eksik bağlantıları oluşturur, eskimiş olanları yeniler ve yalnızca oluşturduklarının yanında `→ fixed` der. Hâlâ kurulu olan başka bir ccam'i çalıştıran kısayol çalışır; bu yüzden `ccam doctor` onu yalnızca bilgi olarak listeler. `ccam doctor --fix` böyle bir kısayolu komutu çalıştırdığınız ccam ikili dosyasına yönlendirir; `ccam add` ve `ccam import` ise onu ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)`` olarak gösterir.

## İlgili

- [Hesap değiştirme](/features/launch)
- [Hesap ekleme](/features/accounts)
- [Komut başvurusu](/docs/commands#shortcuts)
- [ccam kurulumu](/docs/install)
