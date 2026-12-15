---
title: "Limit dolduğunda devam etme"
description: "Hesap kullanım limitine ulaşınca ccam next --continue konuşmayı başka bir hesaba taşır, /ccam:switch onu devreder, --fallback -p işlerini yeniden çalıştırır."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Kullanım limiti Claude Code'u durdurduğunda sıfırlanmayı bekleyebilir ya da hemen başka bir hesabınızla devam edebilirsiniz. ccam devam etmeniz için dört yol sunar:

- `ccam next --continue`, bu klasördeki son konuşmayı başka bir hesapla açar; iki hesabın geçmişi paylaşıp paylaşmaması fark etmez ([aşağıda](#continue)). Yalın `ccam next` ise sıradaki hesapla yeni bir oturum açar.
- Claude Code içinde [ccam eklentisi](#inside-claude-code) bir limit oturumu durdurduğunda size haber verir; `/ccam:switch` de konuşmayı başka bir hesaba devreder.
- [Otomatik hesap değiştirme](/features/auto-switch) açıksa (Linux ve macOS) ccam, Claude Code'un limitte durdurduğu etkileşimli bir oturumu kendiliğinden taşır.
- `claude -p` çalıştıran betiklerde `ccam --fallback` komutu başka bir hesapla yeniden çalıştırır ([aşağıda](#run-again-at-the-limit)).

## Kullanım

### Sıradaki hesaba geçme

```sh
ccam next
```

`ccam next`, sıradaki hesapla yeni bir Claude Code oturumu başlatır. Sıradaki hesap, numara sırasına göre, `use_priority = true` iken [öncelik](/docs/account-selection#priority) sırasına göre en son kullandığınız hesaptan sonra gelen ve giriş yapılmış ilk hesaptır. ccam geçişi standart hataya `→ <from> → <to>` olarak yazdırır, ardından Claude Code'u yeni hesapla `ccam <name>` gibi başlatır. `<from>`, en son kullandığınız hesaptır; `--continue` ile ise konuşmanın ait olduğu hesaptır.

**Team ve Enterprise koltukları.** Otomatik hesap seçimi (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kontrol panelindeki `n` tuşu ve açtığınızda [`auto_switch`](/features/auto-switch)) aynı Claude Team veya Enterprise kuruluşunun koltukları arasında da geçiş yapar; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.

### En çok payı kalan hesabı seçme

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

`--auto`, tüm hesapların kullanımını `ccam usage` gibi aynı anda sorgular ve %100'deki hesapları atlayarak, giriş yapılmış hesaplar arasından en çok payı kalanı seçer ([nasıl seçtiği](/docs/account-selection#choosing-by-usage)). Bu durumda `→` satırı seçimin nedenini de verir. Hesapların nasıl sıralanacağını iki seçenek değiştirir:

- `--max-usage <1-100>`: kullanımı bu değerin altındaki hesaplar önce gelir; diğerleri yalnızca bu değerin altında hiç hesap yoksa seçilir. Seçenek verilmezse `config.toml` içindeki `auto_max_usage`, o da yoksa 100 geçerlidir.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom`, 5 saatlik kullanımı en düşük olana en fazla 3 puan yakın hesaplar arasından haftalık kullanımı en az olanı; `expiring`, 5 saatlik penceresi ilk sıfırlanacak hesabı; `expiring-weekly`, haftası ilk sıfırlanacak hesabı; `balance` ise gün başına en çok haftalık kotası kalan hesabı alır ([stratejiler](/docs/account-selection#choosing-by-usage)). Seçenek verilmezse `auto_strategy`, o da yoksa `headroom` geçerlidir.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: başka bir kuruluşun hesaplarını da seçer. Bu seçenek verilmezse ve `cross_org = true` ayarlı değilse ccam, ayrıldığınız hesabın kuruluşu içinde kalır ([kuruluşlar](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: hiçbir hesapta pay yoksa 75 koduyla çıkmak yerine ilk sıfırlanacak hesabı bekler. ccam en fazla 5 saat ya da verdiğiniz süre kadar bekler (`--wait=2h`). Değer `=` işaretinden sonra yazılır: `--wait 2h` yazarsanız komut `--wait takes its value after '=': --wait=2h` ipucuyla reddedilir ([ayrıntılar](/docs/account-selection#when-no-account-has-room)).

Bu dört seçenek yalnızca `--auto` ile birlikte çalışır.

### Konuşmaya devam etme

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

`--continue` (`-c`), yeni bir oturum yerine bu klasördeki son konuşmayı yeni hesapta açar; iki hesabın geçmişi paylaşıp paylaşmaması fark etmez. `--auto` ile birlikte kullanıldığında konuşma en çok payı kalan hesaba gider. ccam'in konuşmayı nasıl bulup taşıdığını aşağıdaki [`--continue`](#continue) bölümü anlatır.

`--brief` yalnızca `--continue` ile çalışır. Yeni hesap konuşmanın tamamını sürdürmek yerine, ccam'in son konuşmadan çıkardığı bir özetle yeni bir konuşma başlatır; böylece bütün konuşmayı yeniden okumaz ([`--brief`](#brief)).

### Claude Code'a seçenek iletme

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

`--dsp`, Claude Code'u `--dangerously-skip-permissions` seçeneğiyle başlatır; bu seçeneği `--` sonrasında vermişsiniz gibi çalışır. Addan sonraki her şeyi olduğu gibi ileten `ccam <name>` komutunun aksine `ccam next` argümanlarını kendisi okur. Bu yüzden `--model` gibi Claude Code'un diğer seçenekleri `--` işaretinden sonra yazılır ve ccam bunları `claude` komutuna olduğu gibi iletir; `--continue` kullanıldığında `--resume` argümanları bunların önüne gelir. `--` olmadan ccam `ccam: unknown flag: --model` hatasıyla durur.

### Seçimi önizleme

```sh
ccam --dry-run next --auto
```

`--dry-run`, Claude Code'u başlatmadan ve başlatma kaydı tutmadan `→ <from> → <to>` satırını ve ccam'in çalıştıracağı komut satırını yazdırır; böylece sıra ilerlemez. `--continue` de verilmişse hangi konuşmaya devam edileceğini de söyler:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Nasıl çalışır

ccam üzerinden yapılan her başlatma, zamanını `~/.local/state/ccam/last-used/<name>` dosyasına yazar; `ccam next` de en son hangi hesabı kullandığınızı bu dosyalardan öğrenir.

1. ccam, geçerli bir girişi olan hesapları listeler: `.credentials.json` içinde (macOS'ta Anahtar Zinciri'nde) duran, süresi tamamen dolmamış ve Claude Code'un silmediği bir Claude girişi. API anahtarı kullanan hesapların plan limitleri yoktur ve bu hesaplar hiçbir zaman seçilmez.
2. `--auto` yoksa ccam hesapları sırayla dolaşır: en son kullandığınız hesaptan sonra başlar ve numara sırasına göre giriş yapılmış ilk hesabı alır; `use_priority = true` iken önce öncelik sırasına, sonra numaraya göre. `--continue` ile konuşmayı tutan hesaptan başlar ve `cross_org = true` değilse o hesabın kuruluşu içinde kalır.
3. `--auto` ile ccam tüm hesapların kullanımını `ccam usage` gibi aynı anda sorgular ve en çok payı kalanı alır; `use_priority = true` iken yalnızca payı hâlâ olan, en düşük öncelik numaralı hesaplar dikkate alınır. %100'deki hesaplar, başka bir kuruluşun hesapları (`--cross-org` verilmedikçe) ve aynı Claude hesabına giriş yapmış klasörler dışarıda kalır.
4. Ardından ccam seçilen hesabı tam olarak `ccam <name>` gibi başlatır: hesabın bağlantılarını denetler, MCP paylaşımını uygular, oturumu kaydeder ve kendini Claude Code ile değiştirir ([Hesap değiştirme](/features/launch)).

İki kuralı da, bunları değiştiren ayarlarla (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) birlikte [ccam hesabı nasıl seçer](/docs/account-selection) sayfası adım adım anlatır. Hiçbir hesapta pay kalmadığında ne olacağı da orada anlatılır: ccam 75 koduyla çıkar ya da `--wait` verilmişse ilk sıfırlanmayı bekler.

### --continue

1. ccam bu klasörün son konuşmasını tüm hesaplarda arar: `projects/<folder>/` içindeki `<session>.jsonl` dosyalarından en yeni istemi ya da yanıtı olanı seçer (klasör adı, Claude Code'un adlandırma biçimiyle bağlantıları çözülmüş çalışma klasörüdür; harf ya da rakam dışındaki her karakter `-` olur). İstemi ya da yanıtı olmayan oturumlar atlanır; örneğin yalnızca `/mcp`, `/usage` veya `/status` çalıştırılmış bir oturum ya da boş bir dosya. Bir oturum not bıraktıysa (kullanım limiti ya da `/ccam:switch`, aşağıya bakın) ve hiçbir konuşmada nottan 2 dakikadan daha sonra bir istem ya da yanıt yoksa, en yeni konuşma yerine tam olarak o oturum kullanılır; Claude Code'un `/exit` sırasında yazdığı satırlar sayılmaz.
2. Konuşmanın ait olduğu hesap, ayrıldığınız hesaptır. Yeni hesap yukarıdaki gibi seçilir; `cross_org = true` (ya da `--auto` ile `--cross-org`) yoksa aynı kuruluşun içinden. Birden fazla hesap bu geçmişi paylaşıyorsa konuşma, `.claude.json` dosyasına göre konuşmayı en son çalıştırmış hesaba (`lastSessionId`), bu bilgi yoksa en son kullanılan hesaba aittir.
3. Yeni hesap bu geçmişi paylaşıyorsa (aynı grup klasörü) ccam `claude --resume <session id>` başlatır, yani tam olarak o konuşmayı açar (`--continue` ise klasördeki en yeni konuşma hangisiyse onu açardı).
4. Paylaşmıyorsa `claude --resume <the conversation's file> --fork-session` başlatır: Claude Code konuşmanın tamamını yeni bir oturum kimliğiyle yeni hesabın kendi geçmişine kopyalar; asıl konuşma olduğu gibi kalır. Bundan sonra yeni hesabın `--continue` seçeneği bu kopyayı bulur.
5. `--` sonrasında `--agent` vermediyseniz ccam, konuşmanın çalıştığı ajanı da aktarır: klasörün `.claude/settings.local.json` ya da `.claude/settings.json` dosyasındaki veya hesabın `settings.json` dosyasındaki `agent` ayarı; bunlar yoksa konuşmanın son `agent-setting` satırında adı geçen ajan. Claude Code bir konuşmayı kopyalarken (4. adım) ajanı geri getirmez ve konuşma varsayılan ajanla, bütün araçlar açık olarak sürerdi. Yeni hesap eskisinin ajanlarını, eklentilerini ve ayarlarını (bir grup üzerinden aynı `agents` ve `plugins` klasörleri ile `settings.json`) paylaşmıyorsa ccam, taşımayla ilgili satırın ardından şu satırı ekler: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

Yeni hesap ilk yanıtında konuşmanın tamamını yeniden okuduğu için ccam konuşmanın ne kadar büyük olduğunu da söyler. İstem önbellekleri kuruluşlar arasında asla paylaşılmaz ve her kişisel plan ayrı bir kuruluş sayılır; bu yüzden iki hesap farklı kuruluşlardaysa ccam `prompt caches are not shared between organizations, so the first reply reads it all again` notunu ekler. Eski hesap, yenisinin giriş yapmadığı MCP sunucularına giriş yapmışsa ccam bunları sayar: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Bir grupta `history` paylaşırsanız kopyalamaya gerek kalmaz, tek bir konuşma tutulur ve `/rewind` komutunun kodu geri yüklerken kullandığı kontrol noktaları (`file-history/`) da ortak olur.

### --brief

`--continue` konuşmanın tamamını sürdürür ve yeni hesap ilk yanıtında hepsini yeniden okur. `ccam next --continue --brief` ise bunun yerine yeni bir konuşma başlatır; bu konuşma, ccam'in bir modele sormadan eski konuşmadan çıkardığı bir özetle başlar:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Özet şunları, bu sırayla ve yalnızca söylenecek bir şey varsa içerir:

1. konuşmanın başlığı;
2. Claude bir ayrıntıya ihtiyaç duyduğunda içinde arama yapabilsin diye konuşma dökümünün yolu;
3. dörtten fazla isteğiniz olduysa ilk isteğiniz;
4. Claude Code'un konuşmayı en son sıkıştırdığında yazdığı özet;
5. `!` komutları ve eğik çizgi komutları yazdığınız gibi olmak üzere son dört isteğiniz;
6. Claude'un son yanıtı;
7. yapılacaklar listesi;
8. Claude'un en son değiştirdiği 10 dosya;
9. klasörün `git status --short --branch` çıktısı (en fazla 800 karakter).

Yapılacaklar listesi en fazla 10 öğe tutar: önce tamamlanan öğeler, sonra en ilerideki adımlar çıkarılır; böylece geçerli adım ve hemen sonrakiler kalır. Uzun bölümler ortadan kesilir ve özetin tamamı 16.000 karakterin altında kalır.

ccam özeti yalnızca sizin okuyabileceğiniz şekilde `~/.local/state/ccam/brief/<session>.md` olarak kaydeder; bir sonraki `--brief` de 7 günden eski özetleri siler. Claude Code tek bir istemle başlar ve istemde anılan dosyayı ekler: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` `--` sonrasında bir istem verirseniz bu istem son cümlenin yerini alır (`Then: <your prompt>`); `--` sonrasındaki diğer seçenekleriniz de ondan sonra gelir.

Claude Code bir dosya anmasını `"` karakterinde bitirir, `#` karakterinde de keser. Bu yüzden özetin yolunda bunlardan biri varsa ccam dosyayı çalışma klasörüne göreli yoluyla anar. Göreli yolda da biri varsa istem dosyayı yalnızca adıyla belirtir ve Claude dosyayı Read aracıyla okur; dosya çalışma klasörlerinin dışında olduğu için araç önce izin ister (Manual modundaki bir `-p` çalıştırmasında Claude Code okumayı reddeder ve Claude özet olmadan devam eder).

`ccam --dry-run next --continue --brief` özeti yazdırır ve hiçbir şey kaydetmez. Eski konuşma olduğu gibi kalır; yeni konuşma ise yalnızca özette yazanları bilir. Bu yüzden `--brief` seçeneğini, görevin kendisi oraya nasıl vardığınızın her ayrıntısından daha önemliyse kullanın. `--continue` olmadan ccam `--brief works with --continue` ile durur. Konuşmayı okuyamazsa ya da içinde özetlenecek bir şey bulamazsa yine durur ve `--brief` olmadan `ccam next --continue` komutunun konuşmayı bütünüyle sürdüreceğini söyler. [Aktarıcı](#relay) ve [`auto_switch`](#auto-switch) her zaman konuşmanın tamamını sürdürür. Claude Code'un kendi `--brief` seçeneği de diğer seçenekleri gibi `--` sonrasına yazılır.

## Claude Code içinde

[ccam eklentisi](/docs/install#claude-code-plugin) iki hook ekler (Claude Code 2.1.78 veya sonrası):

- Bir tur kullanım limitinde durduğunda hook konuşmayı not eder ve destekleyen terminallerde (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty) bir masaüstü bildirimi gösterir: ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Claude Code'un kullanım limiti saydığı her mesajı tanır: 5 saatlik, haftalık, genel ve model limitleri (`You've hit your session limit`, `You've hit your limit`, bir modelin kotası için `You've reached your …`), kullanım kredileri ve harcama limitleri, hesabı durduran bir kuruluş.

  Claude Code reddedilen isteği konuşmaya yazdıysa hook, dolan pencereyi sıfırlanana kadar kaydeder ([limit kaydı](/features/usage#the-limit-record)). Bir kuruluşun koyduğu durdurma bunun dışındadır; kuruluşun yöneticileri bu durdurmayı her an kaldırabilir. Kısa bir sunucu kısıtlaması ya da bir API anahtarının hız sınırı kullanım limiti değildir ve hook bunlara dokunmaz; gözetimsiz oturumlara (`-p` çalıştırmaları ve arka plan oturumları) da dokunmaz. Kullanım limitinde duran bir alt ajan ya da iş akışı ajanı, ana konuşma yalnızca onu bekliyor olsa bile oturumun durması sayılır: Claude Code reddedilen isteği oturumun `subagents` klasöründe ajanın kendi dosyasına yazar, hook da onu oradan okur. Birkaç ajan aynı anda durursa oturum tek bir not ve tek bir bildirim alır.

  Claude Code 2.1.234 ve sonrası ayrıca oturumda bekler ve 5 saatlik limit sıfırlanınca kendiliğinden devam eder; bildirim size bunun yerine hesap değiştirme seçeneği sunar. [`auto_switch`](/features/auto-switch) açıksa (Linux ve macOS) başka bir hesapta pay olduğunda geçişi ccam sizin yerinize yapar. Konuşmayı devralabilecek başka hesap yoksa, yani aynı Team veya Enterprise kuruluşuna ait başka bir hesap ya da başka bir kişisel plan bulunmuyorsa (`cross_org` açıkken başka herhangi bir Claude hesabı devralabilir), bildirim bunun yerine `You have no other personal plans, so ccam cannot move this conversation.` veya `You have no other accounts in Acme, so ccam cannot move this conversation.` ile biter.
- `/ccam:switch [account]` konuşmayı not eder ve hiçbir istek gönderilmeden turu bitirir: `/exit` yazın, ardından konuşmaya adını verdiğiniz hesapta (ya da sıradaki hesapta) devam etmek için `ccam next --continue` çalıştırın. Henüz konuşması olmayan bir oturumda devam edilecek bir şey olmadığını söyler. Komutu yalnızca sizin yazdığınız metin çalıştırır: eklentinin 0.3.2 sürümünden itibaren Claude `/ccam:switch` çalıştıramaz; Claude'un zamanladığı bir iş (CronCreate, ScheduleWakeup veya `.claude/scheduled_tasks.json`) de komutu Claude'a düz metin olarak iletir.

  Adını verdiğiniz hesap konuşmanın kuruluşu dışındaysa (başka bir Team veya Enterprise kuruluşunun koltuğu, koltuktaki bir konuşma için kişisel plan ya da tersi, veya iki taraftan birinde API anahtarlı bir hesap), `cross_org` ne derse desin `ccam next --continue` önce sorar: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Siz hesap adı vermediğinizde kendi seçtiği hesap için de aynı soruyu sorar; `cross_org = true` ayarı bu hesabın başka bir kuruluştan seçilmesine izin verir: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Konuşmayı yalnızca `y` veya `yes` yanıtı taşır; Linux ve macOS'ta sorudan önce basılmış tuşlar önce atılır. Başka bir yanıt verirseniz ya da soruyu soracak terminal yoksa konuşma ve not oldukları yerde kalır: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (hesabı ccam seçtiyse `ccam next --continue` yeniden seçer). Otomatik seçimlerde olduğu gibi, kuruluşunu ccam'in belirleyemediği bir hesap her kuruluşa uygun sayılır.

Not, oturum başına bir dosya olarak `~/.local/state/ccam/handoff/<account>/<session>.json` içinde durur; böylece bir hesabın iki oturumu birbirinin notunun üzerine asla yazmaz. Not 12 saat saklanır ve bir sonraki oturum başlamak üzereyken bir kez kullanılır; başlatma başarısız olursa not sonraki deneme için kalır. Claude Code'un kabuğunda `cd` yapılmış olsa bile not, oturumun başladığı klasöre aittir. `ccam rename` nottaki adları günceller; notta adı geçen hesap o arada kaldırılmışsa ccam bunu söyler ve her zamanki gibi seçim yapar.

### Aktarıcı

`config.toml` dosyasının en üstünde `relay = true` varsa ccam kendini Claude Code ile değiştirmez, etkileşimli oturumların yanında çalışmaya devam eder ve `/ccam:switch` sonrasında o oturumun konuşmasını kendiliğinden sürdürür (başka bir oturumun bıraktığı not dikkate alınmaz): hook Claude Code'u sonlandırır, ccam de o oturumun notuyla `ccam next --continue` çalıştırır. Hesap adı verilmemişse konuşmanın modelini de hesaba katarak en çok payı kalan hesabı alır; `cross_org = true` bu hesabın başka bir kuruluştan olmasına izin veriyorsa konuşmayı oraya taşımadan önce yukarıdaki soruyu sorar. Windows'ta hook Claude Code'u sonlandıramaz: `/exit` yazın, ccam konuşmayı sürdürür. Konuşmanın kuruluşu dışındaki bir hesap için de hook Claude Code'u sonlandırmaz; bunun yerine `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).` der ve siz `/exit` yazdıktan sonra ccam yukarıdaki soruyu sorar. Bunun bedeli oturum başına bekleyen bir ccam sürecidir; aktarıcının varsayılan olarak kapalı olmasının nedeni de budur.

Aktarılan oturum, bir konuşmayı sürdürmenin geri getirmediği şeyleri korur: `--add-dir`, `--mcp-config`, araç listeleri, `--settings`, `--plugin-dir` ve sistem istemi seçenekleri gibi seçenekleri; konuşmanın izin modunu, oturumun efor düzeyini ve konuşmanın çalıştığı ajanı ([`--continue`](#continue) bölümüne bakın). `--model` ve `--name` seçeneklerini Claude Code konuşmadan kendisi geri yükler. Bunların dışındaki her şey (`--worktree`, `--debug`, `--remote-control`, ccam'in tanımadığı seçenekler) `ccam: not carried over: …` satırında listelenir. Geçiş, paylaşılan geçmiş sorusunu hiç sormaz ve geçiş sürerken yazdıklarınız atılır; sorduğu tek soru, başka bir kuruluşun hesabına geçmeden önceki sorudur.

Aktarıcı konuşmayı yalnızca Claude Code `/ccam:switch` isteğine uygun biçimde kapandıysa sürdürür. Önce siz `/exit` yazdıysanız, Claude Code kapanırken Ctrl+C'ye bastıysanız, ccam bir kapanma sinyali (hangup) ya da başka bir sinyal aldıysa veya terminal artık yoksa sürdürmez. Bu durumda not kalır ve `ccam next --continue` konuşmayı daha sonra sürdürür. ccam'in eski bir sürümünün aktarıcısıyla başlatılmış bir oturumu ya da gözetimsiz bir oturumu (`-p` çalıştırmaları ve arka plan oturumları) hook sonlandırmaz; bu oturumlar bunun yerine `/exit` mesajını alır. `claude remote-control` aktarıcı olmadan çalışır.

### `auto_switch`

`config.toml` dosyasının en üstünde `auto_switch = true` varsa (Linux ve macOS), Claude Code etkileşimli bir oturumu kullanım limitinde durdurduğunda ve aynı türden başka bir hesapta pay olduğunda geçişi ccam kendisi yapar: eklentinin hook'u Claude Code'u sonlandırır, ccam de konuşmayı [aktarıcının](#relay) `/ccam:switch` sonrasında yaptığı gibi o hesapta sürdürür. Bu ayar varsayılan olarak kapalıdır ve deneyseldir; açarsanız [planınızın koşullarını](/features/auto-switch#anthropic-s-terms) ihlal edebilirsiniz. Nasıl açılacağını, bir oturumu ne zaman taşıdığını, taşımanın bedelini, asla yapmadıklarını ve Anthropic'in koşullarının ne dediğini [Otomatik hesap değiştirme](/features/auto-switch) sayfası anlatır.

## Limitte yeniden çalıştırma

`ccam next` durmuş bir etkileşimli oturum içindir. Etkileşimsiz bir çalıştırma, yani bir betikteki ya da zamanlanmış bir işteki `claude -p`, sizi bekleyemez; bu yüzden hesap adından önce `--fallback` yazarsanız geçişi onun yerine ccam yapar:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

İkinci satırdaki gibi hesap adı verilmezse ilk deneme klasörün hesabıyla ya da varsayılan hesapla çalışır. `ccam run --fallback work`, `ccam --fallback work` komutunun uzun biçimidir.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. `--fallback` yalnızca `-p` veya `--print` ile birlikte çalışır; aksi hâlde ccam durur ve `ccam next --auto --continue` komutunu önerir.
2. Borudan gelen standart girdi bir kez, en fazla 10 MiB okunur ve her denemeye verilir. Claude Code'un yaptığı gibi ccam de girdinin başlamasını en fazla 3 saniye bekler (`--input-format stream-json` dışında); boru açık kalıp hiçbir şey göndermezse çalıştırma girdisiz başlar ve ccam bunu standart hataya not düşer.
3. ccam, `claude` komutunu `exec` yerine bir alt süreç olarak başlatır, standart çıktısını bekletir ve standart hatayı geldikçe iletir.
4. `claude` 0 ile çıkarsa ya da başka bir nedenle başarısız olursa bekletilen çıktı ve çıkış kodu olduğu gibi iletilir. Bir sinyalle sonlandırılan çalıştırmada da (128'in üzerinde bir çıkış kodu) durum aynıdır: çalıştırmadan durması istenmiştir ve yeniden çalıştırılmaz.
5. Bir hata şu durumlarda kullanım limiti sayılır: Claude Code'un mesajı bunu söylüyorsa, yani [hook'un](#inside-claude-code) tanıdığı kullanım limiti mesajlarından biri geliyorsa (`--output-format json` veya `stream-json` çıktısının içinde de), ya da hesabın kullanımı 5 saatlik, haftalık veya `--model` penceresini %100 gösteriyorsa (limit kaydı dahil).
6. Bu durumda o denemenin çıktısı atılır ve aynı komut giriş yapılmış başka bir hesapla çalışır: önce `--auto` ile seçilecek hesap ([nasıl seçildiği](/docs/account-selection#choosing-by-usage)), ardından numara sırasıyla (`use_priority = true` iken önce önceliğe göre) kullanımı sorgulanamayan hesaplar. %100'deki hesaplar atlanır, API anahtarıyla giriş yapan hesaplar hiç denenmez ve her hesap en fazla bir kez denenir.
7. Argümanlar arasında `-c`, `--continue`, `-r` veya `--resume` varsa konuşma bulunabilsin diye yalnızca aynı geçmiş grubundaki hesaplar denenir.
8. `--auto` ile olduğu gibi yalnızca aynı kuruluşun hesapları denenir (`cross_org = true` bu sınırı kaldırır).

Sıradaki hesap `--auto` ile aynı kurallarla seçilir (`auto_max_usage`, `auto_strategy`, `--model` penceresi). Denenecek hesap kalmadığında ccam son denemenin çıktısını yazdırır, giriş yapılmış hiçbir hesapta pay kalmadığını söyler ve 75 koduyla çıkar. Hesap adından önce `--wait` verilirse (`ccam --fallback --wait=2h work -p …`) bunun yerine ilk sıfırlanacak hesabı bekler, ardından tüm hesapları yeniden deneyebilir. Limitine yeni ulaşmış bir hesap hemen yeniden çalıştırılmasın diye her zaman önce en az bir kez bekler. Süre, her beklemeyi ayrı ayrı değil, çalıştırmanın toplam bekleme süresini sınırlar. Değer boşlukla yazılırsa (`--wait 30m`) `ccam next` ile aynı ipucuyla reddedilir. Claude Code argümanlarından önce gelen bir `--`, her başlatmada olduğu gibi çalışır (`ccam --fallback work -- -p …`). `ccam --dry-run --fallback work -p …` ilk denemenin komutunu yazdırır.

[`auto_switch`](/features/auto-switch) açmadıkça etkileşimli oturumlarda hesap kendiliğinden değişmez. `ccam statusline install` çalıştırdıysanız durum satırı, 5 saatlik ya da haftalık kullanım %90'a ulaştığında `→ ccam next --auto --continue` önerisini ekler; kendi durum satırı komutunuzu sarmalıyorsa eklemez ([Tüm hesapların kullanımı](/features/usage)).

## Güvenlik ve uç durumlar

- Girişi olmayan hesaplar asla seçilmez. Giriş yapılmış başka hesap yoksa yalın `ccam next`, `no logged-in account other than <name>` ile durur.
- `--continue` verildiği hâlde klasörde konuşma yoksa: `no account has a conversation in <folder> to continue`.
- `--auto` ile kuruluş kuralı hiç hesap bırakmazsa: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- `--auto` ile giriş yapılmış hiç hesap yoksa: `no logged-in account to pick`. Her hesap doluysa ya da kullanımı bilinmiyorsa: `` no account with known usage and headroom (see `ccam usage`) ``. İkisi de 75 çıkış koduyla biter.
- `--max-usage`, `--strategy`, `--wait` ve `--cross-org` yalnızca `--auto` ile çalışır; 1-100 aralığı dışındaki bir değer ya da bilinmeyen bir strateji reddedilir.
- Çatallama konuşmayı kopyalar, hesabın diğer durum bilgilerini kopyalamaz: geçmiş paylaşılmıyorsa asıl hesabın `file-history/` içindeki kontrol noktaları gelmez.
- `--auto`, `--dry-run` ile bile ağ isteği yapar. Yalnızca okur; token dosyalarına asla yazmaz.
- Seçilen hesap `ccam <name>` ile aynı yoldan başlar; bu yüzden aynı denetimler uygulanır. Aynı geçmişi paylaşan başka bir Claude Code oturumu bu klasörde zaten çalışıyorsa verilen uyarı da bunlara dahildir.
- `last-used` yalnızca Claude Code gerçekten başladığında yazılır. `--dry-run` ona dokunmaz; bu yüzden kuru çalıştırma sırayı ilerletmez.
- `--fallback` standart çıktıyı deneme bitene kadar beklettiği için `--output-format stream-json` gibi akış hâlindeki çıktılar sonda tek parça olarak gelir. `stream-json` girdisini akış olarak gönderen ve devamını göndermeden önce yanıtları bekleyen bir istemci `--fallback` kullanamaz. İlk denemenin limite takılmadan önce değiştirdiği dosyalar değişmiş olarak kalır; sonraki deneme istemi baştan başlatır.

## İlgili

- [ccam hesabı nasıl seçer](/docs/account-selection)
- [Otomatik hesap değiştirme](/features/auto-switch)
- [Tüm hesapların kullanımı](/features/usage)
- [Hesaplar arasında paylaşım](/features/share)
- [Claude Code kullanım limitine ulaştığında ne yapmalı](/guides/usage-limit-workflow)
