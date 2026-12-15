---
title: "Mevcut kurulumu kopyalama"
description: "ccam migrate ile var olan bir ~/.claude klasörünün ayarlarını, CLAUDE.md dosyasını, uzantılarını ve MCP sunucularını bir ccam grubuna kopyalayın."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Claude Code'u ccam'den önce kullandıysanız kurulumunuz `~/.claude` ve `~/.claude.json` içindedir. `ccam migrate` bu kurulumu bir paylaşım grubuna kopyalar; böylece bu öğeleri grup üzerinden paylaşan her hesap, şu anki kurulumunuzla başlar. Kaynak klasör yalnızca okunur, düz `claude` da eskisi gibi çalışır. Komutu ilk `ccam add` işleminizden sonra bir kez çalıştırın; `~/.claude.json` içinde MCP sunucuları varsa ilk `ccam add` bunları ipucunda adlarıyla anar.

Bundan sonra [kontrol paneli](/features/dashboard#copying-what-claude-gained) `~/.claude` klasörünü kendiliğinden izler: bir araç oraya beceri, eklenti ya da MCP sunucusu kurduğunda, yeni şeyleri her hesaba kopyalamayı önerir. `ccam migrate` ise elle kopyalamanın yolu olarak kalır: öğe öğe ya da adını verdiğiniz bir gruba.

## Kullanım

### Kontrol listesiyle kopyalama

```sh
ccam migrate
```

`ccam migrate`, `~/.claude` klasöründen `default` grubuna kopyalar. Terminalde, öğe seçeneği ve `--yes` vermediğinizde ccam önce bir kontrol listesi gösterir:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space (ya da `x`) imlecin üzerindeki öğeyi işaretler veya işaretini kaldırır, ok tuşları ya da `j`/`k` imleci taşır, Enter planı gösterir; Esc, `q` veya Ctrl+C ise `Cancelled.` yazdırır. Kaynakta karşılığı olmayan öğeler `not found` olarak işaretlenir. Tüm işaretleri kaldırırsanız ccam `Nothing selected.` yazdırır ve durur.

Ardından ccam planı yazdırır ve kopyalamadan önce onay ister:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Grup yalnızca kendi hesaplarını ve yalnızca paylaştığı öğeleri etkiler; bu yüzden özet, grubun hesaplarını listeler. Grup kopyalanan öğelerden birini paylaşmıyorsa ya da bazı hesaplar grupta değilse ccam, bunu değiştirecek `ccam group set <group> --add <items>` ve `ccam group join <group> <accounts>` komutlarını yazdırır.

### Planı önizleme

```sh
ccam --dry-run migrate
```

`--dry-run` planı yazdırır ve soru sormadan, hiçbir şey kopyalamadan durur. Kontrol listesi yine görünür; böylece bir seçimi de önizleyebilirsiniz.

### Kontrol listesi olmadan öğe seçme

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Öğe seçenekleri yalnızca adını verdiğiniz öğeleri kopyalar; ccam bu durumda kontrol listesi göstermez:

- `--settings`: `settings.json`;
- `--memory`: genel `CLAUDE.md`;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` ve `rules/`;
- `--mcp`: kullanıcı MCP sunucuları (`.claude.json` içindeki `mcpServers`);
- `--history`: konuşma geçmişi (`projects/` ve `history.jsonl`).

`-y` ya da `--yes` sormadan kopyalar ve çakışmada grubun kopyasını korur. Öğe seçeneği vermediyseniz ve ccam kontrol listesi göstermiyorsa (terminal olmadığı ya da `--yes` verdiğiniz için) konuşma geçmişi dışındaki her şey kopyalanır. `projects/` büyük olabileceği için geçmiş varsayılan olarak dışarıda kalır.

### Başka bir klasörden ya da başka bir gruba kopyalama

```sh
ccam migrate ~/.claude-work --group work
```

Klasör argümanı, içeriği kopyalanacak Claude Code klasörünü belirtir; argüman verilmezse ccam `~/.claude` klasörünü kullanır. İçeriğin kopyalanacağı grubu `-g` ya da `--group` belirtir; seçenek verilmezse grup `default` olur. `on`, `off`, `local` ve `none` adları, örneğin `"off" cannot be a group name` hatasıyla reddedilir.

## Nasıl çalışır

ccam bir şey kopyalamadan önce eksiksiz bir plan çıkarır: öğeleri seçer, kaynağı ve grubu okur, her yolu planlar. Siz onaylayana kadar hiçbir şey yazılmaz.

1. **Kaynağı bulma.** ccam var olmayan, klasör olmayan ya da bilinen hiçbir Claude Code girdisi içermeyen bir yolu reddeder. Yalnızca MCP sunucuları kopyalanacaksa, `~/.claude.json` içinde sunucu olduğu sürece `~/.claude` klasörünün boş olması ya da hiç bulunmaması sorun olmaz. ccam klasöre ait `.claude.json` dosyasını bulur: klasörün içindekini ya da (içinde böyle bir dosya olmayan `~/.claude` için) yanındaki `~/.claude.json` dosyasını. `CLAUDE_CONFIG_DIR` ayarlı değilken Claude Code bu dosyayı orada tutar.
2. **Öğeleri yollarla eşleme.** Her yol, grupların kullandığı izin listesinin aynısından gelir. MCP sunucuları `.claude.json` dosyasından, dosyanın tamamı ayrıştırılmadan yalnızca o tek anahtar taranarak okunur.
3. **Taşımadan kopyalama.** Dosyalar `~/.local/share/ccam/groups/<group>/` altına, hedefin yanında açılıp sonra yeniden adlandırılan geçici bir dosya üzerinden yazılır; böylece yarıda kesilen bir kopyalama asla yarım dosya bırakmaz. MCP sunucuları grubun `mcp.json` dosyasına, dosyanın kilidi alınarak yazılır: bu arada başka bir ccam sürecinin eklediği sunucu korunur, [Remote Control](/guides/remote-control) için yapılmış kopyalar da ardından güncellenir.

Her öğe bir kaynak yolunu bir grup yoluna eşler:

<!-- motion:migrate-items -->

Geçmişe ait iki satır yalnızca `--history` ile kopyalandığı için kesik çizgiyle çizilmiştir. `.credentials.json` ve `.claude.json`, ccam'in asla paylaşılmayan dosyalar listesindedir ve gruba hiçbir zaman ulaşmaz: bunlardan biri yollar arasında görünürse ccam dahili bir hatayla durur, klasör taraması da bu iki dosyayı adlarından tanıyıp atlar.

ccam her yola bir durum verir; plan satırlarının her biri bu durumu anlatır:

<!-- motion:migrate-states -->

- **Missing** (eksik): kaynakta yok ya da klasör beklenen yerde bir dosya var. Her öğe için bir kez `not found, skipped` olarak listelenir.
- **Linked** (bağlı): kaynak yol zaten grubun kopyasına çıkıyor; örneğin kaynak bir ccam profil klasörüyse.
- **Same** (aynı): grupta birebir aynı içerik zaten var.
- **New** (yeni): grupta yok, bu yüzden bütünüyle kopyalanır.
- **Merge** (birleştirme): iki tarafta da bulunan bir klasör. ccam yalnızca grupta olmayan dosyaları ekler; farklı olan dosyalar gruptaki hâliyle kalır ve plan `group copies kept` der. `plugins/` için `installed_plugins.json` ve `known_marketplaces.json` kayıt dosyaları birleştirilir, mutlak eklenti yolları da grubun klasörünü gösterecek biçimde yeniden yazılır.
- **Conflict** (çakışma): iki tarafta da bulunan ve içeriği farklı olan bir dosya. Seçimi dosya başına siz yaparsınız: `keep group` ya da `use mine`; `.json` dosyalarında bunlara ek olarak `merge JSON` (değerler çakıştığında grubun kazandığı derin birleştirme), `history.jsonl` için de `merge by line`. Tanımı farklı olan bir MCP sunucusu da `keep group` ve `use mine` seçenekleriyle bir çakışmadır. Listedeki ilk seçenek, Enter'a bastığınızda uygulanan varsayılandır; `--yes` her zaman grubun kopyasını korur.

Kontrol listesi, `ccam add` komutunun kullandığıyla aynı türdendir; ccam eksik öğeleri yollara ve MCP sunucu listesine bakarak işaretler.

### MCP girişleri

OAuth ile giriş yapan MCP sunucuları tokenlarını sunucu listesinde değil, giriş dosyasında, `.credentials.json` içindeki `mcpOAuth` altında tutar. ccam bunları kopyalamaz. Kopyalanan bir giriş, özgün girişle aynı yenileme tokenını taşır ve sunucu bu tokenı ilk yenilemede değiştirir: kaynak `~/.claude` dahil, aynı tokenı taşıyan diğer herkesin o sunucudaki girişi geçersiz olur. Bu yüzden kaynağın giriş yapmış olduğu her kopyalanan sunucu için planın `sign-ins` satırı, `/mcp` ile kendileri giriş yapması gereken grup hesaplarını listeler; özet de bunu yineler. Tokenı olmayan bir girdi giriş sayılmaz ve listelenmez; zaten kendi girişi olan hesap ve grubun kendi tanımını koruduğu sunucu da listelenmez. Hiçbir giriş dosyası yazılmaz.

## Güvenlik ve uç durumlar

- Kaynak yalnızca okunur. İçindeki hiçbir dosya taşınmaz, bağlanmaz ya da değiştirilmez; kaynağın girişine de hiçbir zaman yazılmaz (girişin Anahtar Zinciri'nden okunabildiği macOS dahil).
- `use mine`, bir birleştirme ya da var olan bir `mcp.json` dosyasına eklenen yeni MCP sunucuları bir grup dosyasını değiştirmeden önce grubun kopyası `<group>/.ccam-backup/<time>/` altına kaydedilir. Klasör adı her çalıştırmada benzersizdir; böylece aynı saniyede yapılan iki çalıştırma birbirinin yedeğinin üzerine yazmaz. Yedeğin yolu özette yazar.
- `--yes` ile her çakışmada grubun kopyası korunur ve ccam, seçimi kendiniz nasıl yapabileceğinizi söyler: aynı komutu `--yes` olmadan çalıştırın.
- Değişecek bir şey yoksa ccam `Nothing to copy.`, her çakışmada grubun kopyası korunuyorsa `Nothing to copy: the group keeps its own copies.` yazdırır.
- Kopyalama yarıda başarısız olursa ccam `The source folder was not changed. Group files replaced so far are saved in` ve ardından yedek klasörünü yazarak durur. Komutu yeniden çalıştırırsanız tam kopyalanamamış dosyalar kopyalanır.
- Birden çok grup MCP paylaşıyorsa `ccam doctor`, `ccam ext` ve `ccam mcp list` komutlarının önerdiği komut `ccam migrate --mcp --group <a|b>` biçiminde olur.
- Kaynak bulunamazsa komut `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>` mesajıyla biter.

## İlgili

- [Hesaplar arasında paylaşım](/features/share)
- [Denetleme ve onarma](/features/doctor)
- [Tek bilgisayarda birden fazla Claude Code hesabı](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR nedir?](/guides/claude-config-dir)
