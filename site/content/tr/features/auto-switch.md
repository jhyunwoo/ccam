---
title: "Otomatik hesap değiştirme"
description: "auto_switch açıkken ccam, kullanım limitinde duran bir Claude Code oturumunu payı kalan başka bir hesabınıza taşır ve konuşmayı orada sürdürür."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

`auto_switch = true` ayarlıyken (Linux ve macOS), Claude Code bir oturumu kullanım limitinde durdurduğunda ccam oturumu kendiliğinden başka bir hesaba taşır; konuşma da sizden komut beklemeden orada sürer. Ayar varsayılan olarak kapalıdır ve deneyseldir; açarsanız planınızın koşullarını ihlal edebilirsiniz ([aşağıda](#anthropic-s-terms)). Ayar kapalıyken hesabı kendiniz `ccam next --continue` ya da `/ccam:switch` ile değiştirirsiniz ([Limit dolduğunda devam etme](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Team ve Enterprise koltukları.** Bu koltuklarda `auto_switch` işinizi aynı kuruluşun başka bir koltuğuna taşır; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.

## Özelliği açma

1. Her hesapta [ccam eklentisini](/docs/install#claude-code-plugin) açın ve Claude Code 2.1.214 veya sonrasını kullanın; bu sürümler süreç kimliğini eklentinin hook'una iletir (`CLAUDE_PID`).
2. [Kontrol panelinde](/features/dashboard) Settings sekmesini açın, `auto_switch` satırını seçin, `Enter` tuşuna basıp onaylayın ya da ayarı kendiniz `config.toml` dosyasının en üstüne, ilk `[[group]]`, `[[profile]]` veya `[[folder]]` satırının üstüne ekleyin:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Yeni oturumları ccam üzerinden başlatın: `ccam <name>`, bir kısayol ya da kontrol paneliyle. `auto_switch` [aktarıcıyı](/features/next#relay) da açar; böylece ccam kendini Claude Code ile değiştirmez, her etkileşimli oturumun yanında çalışmayı sürdürür. Bunun bedeli oturum başına bekleyen bir ccam sürecidir.
4. `ccam doctor` çalıştırın. Komut, `auto_switch` açıkken ccam eklentisi olmayan hesaplar ve 2.1.214'ten eski Claude Code sürümleri için uyarır, koltuklarda da Anthropic'in koltuk kuralını hatırlatır ([denetimler](/features/doctor)).

Windows'ta bu ayar yok sayılır ve `ccam doctor` bunu bildirir; yine de `relay = true` ayarlıyken `/ccam:switch` ve ardından `/exit`, konuşmayı başka bir hesaba taşır.

## Limit dolduğunda ne olur

1. Claude Code bir turu kullanım limitinde durdurur. Eklentinin hook'u payı kalan başka bir hesap seçer ve Claude Code'u sonlandırır.
2. Oturumun yanında çalışan ccam, destekleyen terminallerde bir masaüstü bildirimi gösterir, örneğin `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam yukarıdaki örneğin ilk satırını yazdırır ve o oturum için seçilen hesapla `ccam next --continue` çalıştırır. Bu komut diğer iki satırı yazdırır ve aktarıcının yaptığı gibi Claude Code'u oturumun seçenekleri, izin modu, efor düzeyi ve ajanıyla başlatır.
4. Yeni oturum sabit bir mesajla başlar. Bir taşımanın sizin adınıza gönderdiği tek mesaj budur (`/ccam:switch` sonrasındaki bir taşıma hiçbir şey göndermez):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Limite bir alt ajan takıldıysa alt ajanlar, iş akışları ve arka plan komutları eski oturumla birlikte durmuştur; bu yüzden mesaj bunun yerine şudur:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Yeni hesap da limitine ulaşırsa aynı şey orada da olur. Limit kayıtları, zincirin sıfırlanmamış bir hesaba geri dönmesini önler; bu yüzden her hesap dolduğunda oturum sonuncusunda kalır.

Başlamış bir taşımayı durdurmak için Claude Code kapanırken Ctrl+C'ye basın: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam bir oturumu ne zaman taşır

ccam bir oturumu yalnızca şu koşulların hepsi sağlanıyorsa taşır:

1. Oturumu ccam bir terminalde [`--no-auto-switch`](#keep-one-session-on-its-account) olmadan başlatmıştır ve yanında çalışmaya devam eder. `auto_switch` ayarını açtıktan sonra başlattığınız etkileşimli oturumlar bu koşulu sağlar. Ayar açılmadan önce ya da ccam'in eski bir sürümüyle başlatılmış bir oturum, ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` ile biten bir bildirim alır. Gözetimsiz oturumlar (`-p` çalıştırmaları ve arka plan oturumları), `claude remote-control` ve ccam olmadan başlatılan Claude Code asla taşınmaz.
2. Hesapta ccam eklentisi açıktır ve hesap Claude Code 2.1.214 veya sonrasını çalıştırır.
3. Claude Code, hesabın 5 saatlik, haftalık, Opus, Sonnet veya Fable limiti için reddedilen isteği sıfırlanma zamanıyla birlikte konuşmaya yazmıştır.
   - Bir Fable modeli haftalık kotasını tükettiğinde Claude Code `You've hit your Fable limit` ya da `You're out of usage credits` der ve reddedilen istekte Fable haftası belirtilir. Bu Fable limitidir; sonraki hesabın kendi Fable haftasında payı kalmış olmalıdır.
   - Harcama limiti, kullanım kredilerinin başka bir istekte bitmesi, bir kuruluşun koyduğu durdurma, sunucu kısıtlaması ve bir API anahtarının hız sınırı bir oturumu asla taşımaz.
   - Bir alt ajanın ya da iş akışı ajanının limiti, ana konuşma yalnızca onu bekliyor olsa bile sayılır. Bu limit haftalık Opus, Sonnet veya Fable limitiyse oturum yalnızca konuşmanın kendisi o modelde çalışıyorsa taşınır.
4. ccam hesabın planını bilir; bunu hesabın `.claude.json` dosyasından ya da `ccam login` komutunun kaydettiklerinden öğrenir. Bilmiyorsa bildirim `ccam does not know personal's plan, so auto_switch leaves this session.` ile biter.
5. Oturum Remote Control'e bağlı değildir. Başka bir hesaba geçen oturum, onu yönettiğiniz uygulamaya yeniden bağlanamazdı; bu yüzden olduğu yerde kalır ve bildirim bunu söyler.
6. Limitin sıfırlanmasına 15 dakikadan fazla vardır. Bekleme daha kısaysa ccam oturumu Claude Code'a bırakır: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Limitten bu yana bir istem yazmamışsınızdır.
8. Başka bir hesapta pay vardır ([aşağıda](#which-account-it-moves-to)).

## Hangi hesaba taşır

ccam, [`ccam next --auto`](/docs/account-selection#choosing-by-usage) komutunun yaptığı gibi `auto_max_usage`, `auto_strategy` ve konuşmanın modeline bakarak seçer. Adaylar, ayrıldığınız hesapla aynı türden hesaplardır: aynı Team veya Enterprise kuruluşunun başka bir koltuğu ya da başka bir kişisel plan (Pro veya Max). `cross_org` ve `--cross-org` burada geçerli değildir. Hesabın ayrıca Claude Code'un yenileyebileceği bir girişi ve ccam'in bildiği bir planı olmalı; kullanım kredileri kapalı olmalı, hesap Claude Code'da bu klasöre güvenmiş olmalı ve konuşma bir ajan olarak çalışıyorsa o ajanı paylaşmalıdır. Koşulların tamamını [ccam hesabı nasıl seçer](/docs/account-selection#when-auto-switch-chooses) sayfası listeler.

[Limit kaydı](/features/usage#the-limit-record) olan bir pencere dolu sayılır. Son 2 dakika içinde başka bir oturumun taşındığı hesap da diğerlerinin arkasına geçer.

## Hiçbir şey taşınmadığında

Başka hiçbir hesapta pay yoksa hiçbir şey taşınmaz: Claude Code limiti her zamanki gibi ele alır, oturumda bekler ya da kendi seçeneklerini sunar. Bildirim, hangi hesabın önce boşalacağını söyler, örneğin `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Koltuklarda ise `None of your other accounts in Acme has room now` der.

Payı kalan hesapların hepsi yukarıdaki son hesap koşullarına takılırsa bildirim, hesabı ve nedenini belirtir:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Hook, konuşmanın bir ajan olarak çalıştığını `agent` ayarından ya da Claude Code'un konuşmaya zaman zaman ve oturum bittiğinde yazdığı, ajanın adını veren satırdan öğrenir. Ajanın adını şimdiye kadar yalnızca oturumun `--agent` seçeneği veriyorsa ve seçilen hesap ajanları paylaşmıyorsa `ccam next --continue` hiçbir şey başlatmaz ve notu saklar. İkinci bir masaüstü bildirimi de şunu söyler: ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Standart hataya yazılan hata mesajı ayrıca şunu ekler: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Bir oturumu kendi hesabında tutma

Bir taşıma Claude Code'u yeniden başlatır ve o anda çalışan ajanlar ile iş akışları durur. Uzun bir güvenlik taraması gibi tek bir hesapta tek bir oturumda kalması gereken işler için oturumu `--no-auto-switch` ile başlatın:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Seçenek hesap adından önce yazılır, bu yüzden `ccwork` gibi bir kısayol onu alamaz; bunun yerine `ccam --no-auto-switch work` kullanın. Yalnızca o oturum için geçerlidir: diğerlerinde `auto_switch` açık kalır. Zaten çalışan bir oturuma ekleyemezsiniz: `/exit` yazın, ardından konuşmayı ikinci komutla sürdürün.

Kullanım limitinde oturum olduğu yerde kalır ve bildirim bunu söyler: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Bu durumda limiti Claude Code kendisi ele alır; 2.1.234 sürümünden itibaren oturumda bekler ve 5 saatlik sıfırlanmadan sonra devam eder. Oturum Remote Control'e bağlıysa bu geçerli değildir: o zaman sıfırlanmadan sonra bir istem gönderin. ccam limiti her zamanki gibi kaydeder; bu yüzden otomatik seçimler o zamana kadar hesabı atlar.

Konuşmayı yine `/ccam:switch` ya da `ccam next --continue` ile kendiniz taşıyabilirsiniz. `/ccam:switch` sonrasında aktarıcı, oturumu yeni hesapta da `--no-auto-switch` ile başlatır; `ccam next --continue` ise onsuz başlatır. `--no-auto-switch` ile `--fallback` birlikte çalışmaz.

## Taşımanın bedeli

- Claude Code yeniden başlar; bu birkaç saniye sürer.
- Claude'un başlattığı arka plan kabukları, geliştirme sunucuları ve ajanlar eski oturumla birlikte durur.
- Yeni hesap, [`ccam next --continue`](/features/next#continue) ile olduğu gibi ilk yanıtında konuşmanın tamamını yeniden okur; ccam de konuşmanın ne kadar büyük olduğunu söyler. Taşıma asla [`--brief`](/features/next#brief) kullanmaz.

## Asla yapmadıkları

`auto_switch` şunları asla yapmaz: Claude Code bir limit bildirmeden hesap değiştirmek, kullanımınızı arka planda izlemek, bir girişi kopyalamak, yenilemek ya da başka bir hesaba aktarmak.

## Anthropic'in koşulları

Team ve Enterprise koltuklarında `auto_switch` işinizi aynı kuruluşun başka bir koltuğuna taşır. Anthropic'in yardım merkezinde şöyle yazar: "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (Team planındaki her koltuk adı belli tek bir kişiye atanır ve onu yalnızca o kişi kullanabilir) ve "Users can't route their work through another user's account to use that user's remaining usage" (kullanıcılar, başka bir kullanıcının kalan kullanımından yararlanmak için işlerini o kullanıcının hesabı üzerinden yürütemez) ([Team planları](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); [Enterprise planları](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0) için de aynısı geçerlidir).

Kişisel planlarda (Pro, Max) Anthropic'in koşulları, kendi hesaplarınızın bir limitte birbirinin yerine otomatik olarak geçip geçemeyeceği konusunda bir şey söylemez. [Tüketici Koşulları](https://www.anthropic.com/legal/consumer-terms), Anthropic açıkça izin vermedikçe Hizmetlere "through automated or non-human means, whether through a bot, script, or otherwise" (bot, betik ya da başka bir yolla, otomatik veya insan dışı yollarla) erişmeyi yasaklar; bir taşıma ise yukarıdaki sabit mesajlardan birini sizin adınıza gönderir. 12 Kasım 2026'dan beri yürürlükte olan [Kullanım Politikası](https://www.anthropic.com/legal/aup), yasakladığı şeyler arasında "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (ürünlerimizdeki yetenekleri, kısıtlamaları veya güvenlik önlemlerini kasıtlı olarak atlatmak ya da bunlara müdahale etmek) maddesini sayar.

ccam, `auto_switch` özelliğinin bu koşullara uyduğunu iddia etmez. Açıp açmamak sizin kararınızdır, riski de size aittir: Anthropic, koşulların ihlal edildiğini düşündüğünde bir hesabı ya da bir Team veya Enterprise kuruluşunun erişimini askıya alabilir.

## İlgili

- [Limit dolduğunda devam etme](/features/next)
- [ccam hesabı nasıl seçer](/docs/account-selection)
- [Tüm hesapların kullanımı](/features/usage)
- [Denetleme ve onarma](/features/doctor)
