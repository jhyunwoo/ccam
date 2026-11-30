---
title: "Diğer hesaplarda alt ajanlar"
description: "ccam agent, Claude Code görevinin bir kısmını başka bir hesabınızla çalıştırıp Claude'un yanıtını getirir; böylece uzun görev birkaç hesabın kullanımını harcar."
updated: 2026-11-30
order: 6
translation: machine
sourceHash: "889c7793c9ba"
---

Claude Code'un kendi alt ajanları, onları başlatan oturumun hesabıyla çalışır ve o hesabın kullanımını harcar. `ccam agent "<task>"` ise bir görevi aynı klasörde diğer hesaplarınızdan biriyle `claude -p` üzerinden çalıştırır ve Claude'un son yanıtını yazdırır. Claude Code içinden çağrıldığında, başka bir hesabın kullanımını harcayan bir alt ajan gibi çalışır; böylece uzun bir görev, oturumun kendi hesabının limiti dolduktan sonra da sürebilir.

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

Çıkış kodları: claude'un kendi kodu (ajan bittiğinde `0`), çağıran hesap dışında hiçbir hesapta pay yoksa `75` (`EX_TEMPFAIL`), bir ajanın başka bir ajan başlatmaya çalışması gibi diğer hatalarda `1`.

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
- `--strategy headroom|expiring|balance`: [seçim kuralı](/docs/account-selection#choosing-by-usage). Seçenek verilmezse `auto_strategy`, o da yoksa `headroom` geçerlidir.
- `--cross-org`: görevi başka kuruluşların hesaplarıyla da çalıştırabilir. Seçenek verilmezse kararı `cross_org` verir; siz açmadıkça bu ayar kapalıdır.
- `--wait[=<duration>]`: hiçbir hesapta pay yoksa 75 koduyla çıkmak yerine ilk sıfırlanacak hesabı bekler; en fazla 5 saat ya da ikinci satırdaki gibi `=` işaretinden sonra verdiğiniz süre kadar.

### Seçimi önizleme

```sh
ccam --dry-run agent "…"
```

`--dry-run` hiçbir şey çalıştırmadan, ccam'in seçeceği hesabı ve çalıştıracağı komutu yazdırır.

## Nasıl çalışır

1. **Çağıran hesap dışarıda kalır.** `ccam agent` komutunun çağrıldığı hesap (ccam'in başlattığı oturumun hesabı, böyle bir oturum yoksa `CLAUDE_CONFIG_DIR` değişkeninin gösterdiği klasörün hesabı, o da yoksa bu klasörün başlattığı hesap) ajanı asla çalıştırmaz. Aynı Claude hesabına giriş yapmış, dolayısıyla limitleri ortak olan başka bir klasör de çalıştırmaz. `--cross-org` aksini söylemedikçe ajan, çağıran hesabın [kuruluşunda](/docs/account-selection#staying-in-one-organization) kalır.
2. **`ccam pick` gibi seçer.** Kullanım [`ccam pick`](/features/pick) gibi sorgulanır; birbirinden en fazla 2 dakika arayla başlatılan ajanlar, yeterince hesapta pay olduğu sürece farklı hesaplar alır.
3. **Oturumun izinleriyle çalışır, fazlasını almaz.** `claude -p` içinde bir araca izin verecek kimse yoktur; bu yüzden ajan, onu çağıran oturumun izin modunu ve efor düzeyini alır. Komut bir terminalden çalıştırıldığında Claude Code'un varsayılan modu ve ayarlarınızdaki izin kuralları geçerlidir. `ccam agent` komutunun daha fazla izin veren bir seçeneği yoktur.
4. **Kullanım limitinde konuşma başka hesapta sürer.** Ajanın hesabı limitine ulaştığında ccam limiti [eklentinin hook'unun](/features/usage#the-limit-record) yapacağı gibi kaydeder ve aynı konuşmayı en çok payı kalan hesapla sürdürür: Claude Code konuşmayı oraya kopyalar (`--resume <file> --fork-session`) ve ilk mesaj şu olur: "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Her hesap bir kez denenir.
5. **Her ajan konuşması kaydedilir.** Kayıt `~/.local/state/ccam/agent/<session id>.json` dosyasında 30 gün tutulur. `--resume <id>` konuşmayı kendi klasöründe sürdürür: onu çalıştıran hesapta hâlâ pay varsa o hesapla, yoksa başka bir hesapla. [`ccam next --continue`](/features/next) ajan konuşmalarını dışarıda bırakır; böylece sizin konuşmanızı bulmaya devam eder.

## Güvenlik ve uç durumlar

- Bir ajan kendi ajanlarını başlatamaz: ccam onu `CCAM_AGENT=1` ile işaretler ve `ccam agent` orada çalışmayı reddeder.
- `ccam agent` durdurulursa (Ctrl+C, bir sinyal ya da Claude Code'un komutu kesmesiyle) ajan da durur.
- Ajan, onu çağıran konuşmayı görmez; yalnızca kendi görevini görür.
- Aynı dosyaları aynı anda düzenleyen ajanlar birbirinin işinin üzerine yazar. Her ajana görevin ayrı bir parçasını ya da kendi git worktree'sini verin.
- Çağıran oturum başka bir hesaba taşınırsa ([`auto_switch`](/features/auto-switch)) başlattığı ajanlar da onunla birlikte durur. Konuşmaları ise kalır: `--resume <id>` onları sürdürür.
- `agent` bir komut adı olduğundan yeni bir hesaba `agent` adı verilemez; daha önce bu adla eklenmiş bir hesap yine `ccam run agent` ile başlar.

## İlgili

- [ccam hesabı nasıl seçer](/docs/account-selection)
- [Betikler için hesap seçme](/features/pick)
- [Limit dolduğunda devam etme](/features/next)
- [Tüm hesapların arka plan oturumları](/features/agents)
