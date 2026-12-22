---
title: "Diğer hesaplarda alt ajanlar"
description: "ccam agent, Claude Code görevinin bir kısmını başka bir hesabınızla çalıştırıp Claude'un yanıtını getirir; böylece uzun görev birkaç hesabın kullanımını harcar."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Claude Code'un kendi alt ajanları, onları başlatan oturumun hesabıyla çalışır ve o hesabın kullanımını harcar. `ccam agent "<task>"` ise bir görevi aynı klasörde diğer hesaplarınızdan biriyle `claude -p` üzerinden çalıştırır ve Claude'un son yanıtını yazdırır. Claude Code içinden çağrıldığında, başka bir hesabın kullanımını harcayan bir alt ajan gibi çalışır; böylece uzun bir görev, oturumun kendi hesabının limiti dolduktan sonra da sürebilir. [herdr ya da Herdr uygulaması](/guides/herdr) içinde ajan bunun yerine kendi panelinde ya da terminalinde çalışabilir; orada onu izler, izin istemlerini yanıtlarsınız ([herdr içinde](#in-herdr)).

## Kullanım

Claude Code bu komutu Bash aracıyla çalıştırır. [ccam eklentisi](/docs/install#claude-code-plugin) kuruluysa bunu Claude'dan düz bir cümleyle isteyin (örneğin "bu görevin parçaları için diğer hesaplarımı kullan") ya da aynı isteği CLAUDE.md dosyanıza yazın. Eklentinin becerisi Claude Code'a her ajanı arka planda başlatmasını, tek başına anlaşılır bir görev yazmasını ve dosya düzenleyen ajanlara kendi parçalarını ya da kendi git worktree'lerini vermesini söyler.

### Ajana görev verme

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` görevi bu klasörde başka bir hesapla `claude -p` üzerinden çalıştırır ve bitmesini bekler. Seçeneklerden sonra gelen sözcükler tek bir görev olarak birleştirilir; hiç sözcük yoksa ccam görevi, ikinci satırdaki gibi standart girdiden okur. Claude'un son yanıtı standart çıktıya gider. `ccam:` ile başlayan satırlar ise standart hataya gider ve hesapla oturumu belirtir:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` bunun yerine `{account, session_id, result, is_error, accounts}` yazdırır; buradaki `accounts`, görevin çalıştığı tüm hesapları listeler.

Çıkış kodları: claude'un kendi kodu (ajan bittiğinde `0`), çağıran hesap dışında hiçbir hesapta pay yoksa (`--pane` ile hiçbir hesapta pay yoksa) `75` (`EX_TEMPFAIL`), bir ajanın başka bir ajan başlatmaya çalışması gibi diğer hatalarda `1`.

**Team ve Enterprise koltukları.** `ccam agent` hesabı kendisi seçer. Bir Claude Team veya Enterprise kuruluşunun içinde görevi başka bir koltukta çalıştırır; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.

### Modeli seçme

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model`, ajanın çalışacağı modeli belirler; bu modelin haftalık penceresi de o zaman hesap seçiminde sayılır. Seçenek verilmezse ajan, hesabın varsayılan modelini kullanır. Görev `-` ile başlıyorsa ccam onu bir seçenek sanmasın diye görevi `--` işaretinden sonra yazın.

### Devam görevi verme

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>`, önceki bir ajanın konuşmasını yeni bir devam göreviyle sürdürür. Kimlik, ajanın ilk ve son `ccam:` satırlarında yazan oturum kimliğidir. ccam devam görevini ajanın çalıştığı klasörde çalıştırır: ajanı çalıştıran hesapta hâlâ pay varsa o hesapla, yoksa başka bir hesapla ([Nasıl çalışır](#how-it-works), 5. adım).

### Hesap seçimini değiştirme

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` hesabı [`ccam pick`](/features/pick) komutunun yaptığı gibi seçer ve aynı seçenekleri alır:

- `--max-usage <1-100>`: kullanımı bu değerin altındaki hesaplar önce gelir. Seçenek verilmezse `auto_max_usage`, o da yoksa 100 geçerlidir.
- `--strategy headroom|expiring|expiring-weekly|balance`: [seçim kuralı](/docs/account-selection#choosing-by-usage). Seçenek verilmezse `auto_strategy`, o da yoksa `headroom` geçerlidir.
- `--cross-org`: görevi başka kuruluşların hesaplarıyla da çalıştırabilir. Seçenek verilmezse kararı `cross_org` verir; siz açmadıkça bu ayar kapalıdır.
- `--wait[=<duration>]`: hiçbir hesapta pay yoksa 75 koduyla çıkmak yerine ilk sıfırlanacak hesabı bekler; en fazla 5 saat ya da ikinci satırdaki gibi `=` işaretinden sonra verdiğiniz süre kadar.

### Seçimi önizleme

```sh
ccam --dry-run agent "…"
```

`--dry-run` hiçbir şey çalıştırmadan, ccam'in seçeceği hesabı ve çalıştıracağı komutu yazdırır.

### Bir planın tamamını diğer hesaplarda çalıştırma

ccam eklentisinin `/ccam:agent-driven-development` becerisi, bir uygulama planını superpowers'ın alt ajanlı geliştirmesi gibi çalıştırır: her görev için bir uygulayıcı, her görevden sonra bir inceleme ve sonda kapsamlı bir inceleme. Fark şudur: hepsini `ccam agent` ile başlatır; böylece planın kullanımı oturumun kendi hesabına değil, diğer hesaplarınıza dağılır. Bir incelemenin bulduklarını düzeltmek için aynı ajana `--resume` ile devam görevi verir; ajan konuşmasını korur. Hiçbir hesapta pay kalmadığında (çıkış kodu 75) o işi oturumun kendi alt ajanıyla yapar. Eklentiyi [Claude Code eklentisi](/docs/install#claude-code-plugin) bölümündeki gibi kurun; zaten kuruluysa [güncelleyin](/docs/skills#3-update-or-remove).

### Ajanları izleme

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` son 24 saatin ajanlarını, ne kadar önce başlamış olursa olsun hâlâ çalışan ajanları da, en yeniden en eskiye doğru gösterir: hesabı, durumu, başlama zamanını ve görevini. Görev sütunu, verdiğiniz görevin ilk satırıdır ve 80 karakterde kesilir.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Durumlar şunlardır:

- `starting`: `--pane` ile başlatılan ajan, Claude Code'unu panelde açıyor ve görevi henüz üstlenmedi.
- `running`: ajan çalışıyor. Bir herdr panelindeki ya da Herdr uygulaması terminalindeki ajan, durumdan sonra `pane <id>` gösterir; yukarıdaki ilk satır gibi.
- `waiting`: hesabı kullanım limitine ulaştı ve başka hiçbir hesapta pay yok; bir hesabın sıfırlanmasını bekliyor (`--wait`).
- `done`: ajan bitti.
- `failed`: ajan bir hatayla bitti ya da sürdürebileceği hiçbir hesap kalmadı.
- `moved`: hesabı kullanım limitine ulaştı ve konuşma başka bir hesapla sürdü. Görev sütunu `→ <account>` ile biter; sürdürülen çalıştırma, yukarıdaki ikinci `work` satırı gibi ayrı bir satırdır.
- `stopped`: çalıştırma yarıda kesildi ya da `ccam agent` süreci sonlandırıldı.

`--session <id>`, listeyi o Claude Code oturumunun başlattığı ajanlarla sınırlar (ne kadar önce başlamış olursa olsun) ve birden çok kez verilebilir; `$CLAUDE_CODE_SESSION_ID`, komutu çalıştıran oturumun kimliğidir. Ajan yoksa `No agents for this session.`, `--session` verilmemişse `No agents in the last 24 hours.` yazdırır. `--json`, nesnelerden oluşan bir liste yazdırır (ajan yoksa `[]`); anahtarlar `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` ve `ended_at` olur (ajan çalışırken ya da beklerken ve süreci sonlandırıldığında bu alan boştur). `follows`, bu çalıştırmanın sürdürdüğü çalıştırmanın oturum kimliğidir: kullanım limitinde kendisinden devam edilen çalıştırma ya da `--resume` ile verilen çalıştırma; ilk çalıştırmada boştur. `pane`, `--pane` ile başlatılan bir ajanın herdr paneli ya da Herdr uygulaması terminalidir; diğer ajanlarda boştur:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Claude Code içinde `ccam-agents` eklentisi, bu oturum için bu listeyi konuşmanın yanındaki bir panelde, Claude Code'un kendi alt ajanlarıyla birlikte bir ağaç olarak ve başka bir çalıştırmayı sürdüren her çalıştırmayı onun altında gösterir; çalışan ajan sayısını da durum satırında gösterir; bkz. [Ajanlar paneli](/docs/install#agents-pane).

## herdr içinde

[herdr](https://github.com/ogulcancelik/herdr), kodlama ajanları için bir terminal çoklayıcısıdır, Herdr uygulaması ise onları çalıştırmak için bir masaüstü uygulamasıdır ([ccam ile herdr ve Herdr uygulamasını kullanma](/guides/herdr)). Bir herdr panelindeki ya da Herdr uygulaması terminalindeki Claude Code oturumundan `--pane`, ajanı sizin panelinizin yanında yeni bir panelde (Herdr uygulamasında oturumunuzun altındaki bir yardımcı terminalde) etkileşimli bir Claude Code olarak çalıştırır; böylece onun çalışmasını izleyebilir ve izin istemlerini yanıtlayabilirsiniz:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

Panel odağı almadan açılır ve herdr kenar çubuğu onu `claude · <account> · agent` diye adlandırır; bunun için [ccam-herdr eklentisi](/guides/herdr) gerekmez. Aynı oturumun diğer ajanları, açık olan en yeni ajan panelinin altına dizilir; bu yüzden kendi paneliniz bir kez daralır. Herdr uygulamasında kenar çubuğu ajanı hesabının adını taşıyan bir yardımcı satır olarak gösterir ve onu izlemek için satıra tıklarsınız. Standart hata satırları paneli belirtir:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

İkinci satır, ajan bir izin istemi için durduğunda görünür; üçüncüsü ajanın son yanıtıdır. Herdr uygulamasında ilk iki satır paneli değil terminali belirtir.

- **Hesap.** ccam hesabı [`ccam pick`](/features/pick) komutunun yaptığı gibi, yukarıdakiyle aynı seçeneklerle seçer; ajanı çağıran oturumun hesabı da bir adaydır. Seçilen hesap o olduğunda standart hata `(this session's account)` yazar. Aynı Claude hesabına giriş yapmış diğer klasörler yine dışarıda kalır; `--cross-org` seçeneğini vermedikçe diğer kuruluşlar da. `--pane` olmadan `ccam agent` hâlâ hiçbir zaman onu çağıran hesapla çalışmaz. Ajan, çağıran oturumun izin modunu ve efor düzeyini alır, fazlasını almaz; bkz. [aşağıda](#how-it-works).
- **İzin istemleri.** Bunları panelde yanıtlarsınız. Ajan biri için durduğunda herdr `ccam: agent on <account> needs you` bildirimini gösterir ve ccam `ccam: the agent in pane <pane> is waiting for you` satırını yazdırır. Herdr uygulaması bildirim göstermek yerine terminalin sekmesini sizi bekliyor diye işaretler. Ajanı çağıran Claude Code sizin yerinize yanıt vermez.
- **Görevle ilgili sorular.** Ajan AskUserQuestion aracı olmadan çalışır; bu yüzden böyle bir soruyu yanıtına yazar ve yanıt, sonuç olarak onu çağıran oturuma döner. O oturum `--resume` ile yanıtlar.
- **Ne zaman biter.** ccam ajanın turunun bitmesini bekler, sonra ajanın Claude Code'unu sonlandırır; ajanı yarıda kesmek için panelde Esc tuşuna basmak bir bitiş sayılmaz, bu yüzden ccam ajanın sonraki yanıtını beklemeyi sürdürür. Panel açık kalır ve ccam'den ajanın nasıl bittiğini anlatan bir satır, ardından ajanın son yanıtını gösterir. Çıktı `--pane` olmadan olanla aynıdır ve `--json` paneli ekler: `{account, session_id, result, is_error, accounts, pane}`. Herdr uygulamasında ccam, ajan yanıt verdiğinde ya da kullanım limitinde başka bir hesapla sürdüğünde terminali kaldırır; başarısız olan ya da durdurulan bir çalıştırmadan sonra ise nedenini terminalde okuyabilmeniz için bırakır.
- **Devam görevi verme.** `ccam agent --pane --resume <id> "<follow-up>"` konuşmayı, panel hâlâ açıksa ve kabuğu komut isteminde bekliyorsa aynı panelde yeniden açar. Paneli kapattıysanız ya da içinde başka bir program başlattıysanız ccam bunun yerine yeni bir panel açar. Ajan bittiğinde ccam bir herdr panelini kapatmaz. İşiniz bitince bir paneli `herdr pane close <pane>` ile kapatın; ccam yalnızca kendi açtığı panellere dokunur. Herdr uygulaması bir devam görevi için her zaman yeni bir terminal açar.
- **Kullanım limitinde** konuşma, `--pane` olmadan olduğu gibi, başka bir hesapla sürer: kabuk komut istemine döndüyse aynı panelde, aksi halde yeni bir panelde (Herdr uygulamasında her zaman yeni bir terminalde). `--wait` bir hesabın sıfırlanmasını bekledikten sonra konuşma her zaman yeni bir panelde sürer, çünkü bu arada eski paneli siz kullanmış olabilirsiniz.
- **Panel ccam'i başlatamadığında (herdr).** ccam ajanı, panelin kabuğuna kısa bir `ccam` komutu yazarak başlatır; bu yüzden `ccam`, o kabuğun `PATH` içinde olmalıdır. Panel onu başlatmazsa ccam bu çalıştırma için açtığı paneli kapatır (`--resume` ile yeniden kullanılan panel açık kalır), nedenini standart hataya yazar ve görevi bunun yerine arka planda çalıştırır. ccam panelde başlamış ama herdr ajanın Claude Code'unu tanımamışsa ccam onu durdurur, paneli kapatır ve `1` koduyla çıkar. ccam panelde Claude Code çalışmadan önce başarısız olursa, örneğin `claude` bulunamadığı için, panel bu hatayla açık kalır ve ccam `1` koduyla çıkar. Herdr uygulaması ccam'i tam yoluyla, kabuk olmadan başlatır; bu yüzden orada ccam'in herhangi bir PATH içinde olması gerekmez. Hataları aynı şekilde biter: ccam'i başlatmayan terminal kaldırılır ve görev arka planda çalışır; ccam ya da Claude Code'un başarısız olduğu bir terminal ise okumanız için kalır.
- **herdr dışında ve Windows'ta.** Bir herdr paneli ile Herdr uygulaması terminali dışında `--pane`, `2` koduyla çıkar. Windows'ta ajanı arka planda çalıştırır ve bunu standart hataya yazar; çünkü orada bir Claude Code ancak süreci sonlandırılarak bitirilebilir.

[ccam eklentisi](/docs/install#claude-code-plugin) kuruluysa becerisi ve `/ccam:agent-driven-development`, Claude Code herdr ya da Herdr uygulaması içinde çalıştığında başlattıkları ajanlara `--pane` ekler ve açtıkları herdr panellerini işleri bitince kapatır (Herdr uygulaması terminalini ccam'in kendisi kaldırır). Eklenti zaten kuruluysa [güncelleyin](/docs/skills#3-update-or-remove).

## Nasıl çalışır

1. **Çağıran hesap dışarıda kalır.** `ccam agent` komutunun çağrıldığı hesap (ccam'in başlattığı oturumun hesabı, böyle bir oturum yoksa `CLAUDE_CONFIG_DIR` değişkeninin gösterdiği klasörün hesabı, o da yoksa bu klasörün başlattığı hesap) ajanı [`--pane`](#in-herdr) dışında asla çalıştırmaz. Aynı Claude hesabına giriş yapmış, dolayısıyla limitleri ortak olan başka bir klasör de çalıştırmaz. `--cross-org` aksini söylemedikçe ajan, çağıran hesabın [kuruluşunda](/docs/account-selection#staying-in-one-organization) kalır.
2. **`ccam pick` gibi seçer.** Kullanım [`ccam pick`](/features/pick) gibi sorgulanır; birbirinden en fazla 2 dakika arayla başlatılan ajanlar, yeterince hesapta pay olduğu sürece farklı hesaplar alır.
3. **Oturumun izinleriyle çalışır, fazlasını almaz.** `claude -p` içinde bir araca izin verecek kimse yoktur; bu yüzden ajan, onu çağıran oturumun izin modunu ve efor düzeyini alır. Komut bir terminalden çalıştırıldığında Claude Code'un varsayılan modu ve ayarlarınızdaki izin kuralları geçerlidir. `ccam agent` komutunun daha fazla izin veren bir seçeneği yoktur.
4. **Kullanım limitinde konuşma başka hesapta sürer.** Ajanın hesabı limitine ulaştığında ccam limiti [eklentinin hook'unun](/features/usage#the-limit-record) yapacağı gibi kaydeder ve aynı konuşmayı en çok payı kalan hesapla sürdürür: Claude Code konuşmayı oraya kopyalar (`--resume <file> --fork-session`) ve ilk mesaj şu olur: "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Her hesap bir kez denenir.
5. **Her ajan konuşması kaydedilir.** Kayıt `~/.local/state/ccam/agent/<session id>.json` dosyasında 30 gün tutulur: hesap, klasör, görevin başlığı, ajanı çağıran hesap ve Claude Code oturumu, durum, sürdürdüğü oturum (`follows`, başka bir çalıştırmadan devam ediyorsa), çalıştığı herdr paneli ya da Herdr uygulaması terminali (`--pane`) ile başlama ve bitiş zamanı. Ajan çalışırken `ccam agent` süreci, kaydın yanında `<session id>.lock` adlı bir kilit dosyası tutar; `--list` çalışan bir ajanı sonlandırılmış olandan böyle ayırır ve ajanın çıktısını okumaz. `--resume <id>` konuşmayı kendi klasöründe sürdürür: onu çalıştıran hesapta hâlâ pay varsa o hesapla, yoksa başka bir hesapla. [`ccam next --continue`](/features/next) ajan konuşmalarını dışarıda bırakır; böylece sizin konuşmanızı bulmaya devam eder.

## Güvenlik ve uç durumlar

- Bir ajan kendi ajanlarını başlatamaz: ccam onu `CCAM_AGENT=1` ile işaretler ve `ccam agent` orada çalışmayı reddeder.
- `ccam agent` durdurulursa (Ctrl+C, bir sinyal ya da Claude Code'un komutu kesmesiyle) ajan da durur. `--pane` ile bu, ajanın Claude Code'unu sonlandırır ve panelini ya da terminalini açık bırakır.
- Ajan, onu çağıran konuşmayı görmez; yalnızca kendi görevini görür.
- Aynı dosyaları aynı anda düzenleyen ajanlar birbirinin işinin üzerine yazar. Her ajana görevin ayrı bir parçasını ya da kendi git worktree'sini verin.
- Çağıran oturum başka bir hesaba taşınırsa ([`auto_switch`](/features/auto-switch)) başlattığı ajanlar da onunla birlikte durur. Konuşmaları ise kalır: `--resume <id>` onları sürdürür.
- `agent` bir komut adı olduğundan yeni bir hesaba `agent` adı verilemez; daha önce bu adla eklenmiş bir hesap yine `ccam run agent` ile başlar.

## İlgili

- [ccam hesabı nasıl seçer](/docs/account-selection)
- [Betikler için hesap seçme](/features/pick)
- [Limit dolduğunda devam etme](/features/next)
- [Tüm hesapların arka plan oturumları](/features/agents)
