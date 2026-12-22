---
title: Beceriler ve eklentiler
metaTitle: Claude Code için ccam becerileri ve eklentileri
description: ccam'in Claude Code eklentilerini kurun. Her becerinin ve komutun ne yaptığını, ne zaman kullanılacağını ve başlatmak için Claude'a ne söyleneceğini görün.
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` bir terminalde yazdığınız komuttur. Eklentileri onu Claude Code'a getirir; böylece düz bir dille isteyebilirsiniz: "hangi hesabın payı kalmış?", "bunun için diğer hesaplarımı kullan", "bu beceri burada neden yok?" Claude da doğru `ccam` komutunu sizin yerinize çalıştırır.

Üç eklenti vardır. Çoğu kişi yalnızca ilkine ihtiyaç duyar.

| Eklenti | Ne işe yarar | Ne ekler |
| --- | --- | --- |
| `ccam` | Hesaplarınızla Claude Code içinden çalışmak | `ccam` becerisi, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` ve kullanım limitinde bir bildirim |
| `ccam-agents` | Oturumunuz için çalışan ajanları izlemek | konuşmanın yanında bir panel, `/ccam-agents` |
| `ccam-herdr` | ccam'i herdr'de ya da Herdr uygulamasında kullanmak | herdr'in kenar çubuğunda ve Herdr uygulaması terminallerinde hesap adları, yeniden başlatmadan sonra geri gelen konuşmalar |

Beceri, isteğiniz uyduğunda Claude'un okuduğu bir yönerge kümesidir; bu yüzden adını hatırlamanız gerekmez. `/` ile başlayanı siz yazarsınız. İsteğiniz uyduğunda Claude, `/ccam:usage`, `/ccam:ext` ve `/ccam:agent-driven-development` komutlarını kendiliğinden de başlatabilir. `/ccam:switch` yalnızca siz yazdığınızda çalışır.

## Hangisine ihtiyacım var?

| İstediğiniz | Kullanın |
| --- | --- |
| hangi hesabın payı kaldığını görmek | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage) ya da Claude'a sorun |
| bu konuşmayı başka bir hesapta sürdürmek | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| büyük bir görevin parçalarını diğer hesaplarınıza yaptırmak | [`ccam` becerisi](#the-ccam-skill-ask-in-plain-words): "bunun için diğer hesaplarımı kullan" |
| yazılı bir planı, her görevden sonra inceleme yaparak yürütmek | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| bir hesapta bir beceri ya da MCP sunucusunun neden eksik olduğunu bulmak | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| hangi ajanların, hangi hesap olarak çalıştığını görmek | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| hesaplarınızı herdr'de ya da Herdr uygulamasında birbirinden ayırmak | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Eklentileri kurma

Önce ccam'in kendisi gerekir ([ccam kurulumu](/docs/install)) ve `ccam`, Claude Code'un gördüğü `PATH` içinde olmalıdır. Aşağıdaki komutlar Claude Code 2.1.292 veya sonrasını gerektirir; en yeni sürümü `claude update` getirir.

### 1. Kurma

Claude Code'u ccam ile başlatın, örneğin `ccam work`, ve isteminde şunu yazın:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Diğer ikisini yalnızca istiyorsanız ekleyin:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Kabuktan da kurabilirsiniz. ccam, hesap adından sonraki her şeyi Claude Code'a iletir:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Zaten açık olan bir oturum, onu yeniden başlatana kadar eklentiyi yüklemeyebilir.

### 2. Hangi hesaplarda olduğuna bakma

Uzantıları ve `settings.json` dosyasını bir grup üzerinden paylaşan hesaplar (`default` grubu gibi), bir kez kurduğunuz eklentiyi hepsi yükler. Kimde olduğunu `ccam ext` gösterir:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default`, hesabın eklentiyi o gruptan aldığı anlamına gelir; `account` ise eklentinin hesabın kendi klasöründe olduğunu gösterir. `-`, hesapta eklenti olmadığı anlamına gelir: o hesabı başlatın (`ccam side`) ve eklentiyi orada da kurun. `(off)` kurulu ama kapalı demektir; o hesabın bir oturumunda `/plugin` ile açın.

### 3. Güncelleme ya da kaldırma

Yeni bir sürüm almak için `/plugin` yazın, eklentiyi **Installed** sekmesinde açın ve **Update now** seçeneğini seçin. Ya da kabukta şunu çalıştırın:

```sh
ccam work plugin update ccam@ccam
```

Eklentiler ccam ile aynı depodan gelir ve yeni bir beceri ccam'in yeni bir seçeneğini kullanabilir; bu yüzden `ccam update` komutunu da çalıştırın.

Bir eklentiyi kaldırmak için oturumda şunu yazın. Geçici olarak kapatmak için **Installed** sekmesini kullanın.

```text
/plugin uninstall ccam@ccam
```

Güncellemeden sonra oturumu yeniden başlatın. Eklentiyi bir grup üzerinden paylaşan hesaplar bu değişiklikleri de paylaşır: birinde güncellediğiniz, kapattığınız ya da kaldırdığınız eklenti hepsinde değişir.

## ccam becerisi: sade bir dille isteyin

Bu en çok kullanacağınız beceridir ve onu siz çağırmazsınız. Claude, hesaplarınızdan, bir kullanım limitinden ya da paralel işten söz ettiğinizde onu okur. Sorunuza hangi `ccam` komutunun yanıt verdiğini ve hangilerini size bırakması gerektiğini Claude'a öğretir.

**Ne zaman kullanılır**

- büyük bir işe başlamak üzeresiniz ve hangi hesabın payı olduğunu öğrenmek istiyorsunuz;
- tek bir görev o kadar büyük ki bu hesabın 5 saatlik limitini tüketir;
- birbirinden bağımsız birkaç işiniz var; örneğin üç pakette düzeltilecek testler;
- bir değişiklik için, konuşmanızı görmemiş bir ajandan ikinci bir görüş istiyorsunuz;
- bir beceri ya da MCP sunucusu bir hesapta çalışıyor ama diğerinde çalışmıyor.

**Ne söylemeli**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

İkinci ve üçüncü istekte Claude, ajanları [`ccam agent`](/features/agent) ile başlatır. Her biri diğer hesaplarınızdan biri olarak, aynı klasörde ve oturumunuzla aynı izin modunda çalışır; kullanımı da o hesaba yazılır. Claude yanıtları bekler ve bir araya getirir.

**İş dağıtmadan önce**

- **Ajanların değişiklik yapmasına izin verin.** Bir ajan sizden izin isteyemez. Varsayılan izin modunda okuyabilir, ancak dosyaları değiştiremez ya da test çalıştıramaz. Bunu istiyorsanız önce Shift+Tab ile oturumunuzu `acceptEdits` ya da `auto` izin moduna alın. `acceptEdits` modunda bir ajan yalnızca `permissions.allow` kurallarınızın izin verdiği komutları çalıştırır.
- **Hangi hesapların yardım edebileceğini bilin.** ccam yalnızca aynı türden hesapları kullanır: Team veya Enterprise koltuğundaysanız aynı kuruluşun diğer koltuklarını, kişisel plandaysanız diğer kişisel planlarınızı. API anahtarlı hesaplar kullanılmaz.
- **Koşullara bakın.** İşi başka bir koltukta çalıştırmak Anthropic'in koşullarını ihlal edebilir. Önce [SSS](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) sayfasını okuyun.

Claude'un bunu her seferinde sorulmadan yapmasını istiyorsanız `CLAUDE.md` dosyanıza yazın:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Bilmeniz gerekenler**

- Bir ajan konuşmanızı görmez. Claude ona kendi başına anlaşılır bir görev yazar; bu yüzden ne istediğinizi ne kadar açık söylerseniz sonuç o kadar iyi olur.
- Aynı dosyayı aynı anda değiştiren ajanlar birbirinin değişikliğini ezer. Birbiriyle çakışmayan parçalar isteyin.
- herdr'de ve Herdr uygulamasında her ajan kendi panelinde ya da terminalinde açılır. İzin sorularını orada yanıtlayabilirsiniz; ajan, kullandığınız hesap olarak da çalışabilir.
- İşi devretmenin kendine ait bir zaman ve kullanım maliyeti vardır. Küçük bir görevi Claude doğrudan yapsın.
- Beceri, Claude'un giriş yapan ya da dosya taşıyan komutları (`ccam add`, `ccam login` veya `ccam migrate` gibi) çalıştırmak yerine önermesini sağlar. Claude'a [otomatik hesap değiştirmeyi](/features/auto-switch) sizin yerinize asla açmamasını da söyler.

## /ccam:usage: bütün hesapların kullanımını görün

Claude, bütün hesaplarınızın 5 saatlik ve haftalık kullanımına bakar; hangisinin en çok payı kaldığını, hangilerinin limite yakın olduğunu ve o limitin ne zaman sıfırlanacağını bir iki cümleyle söyler.

**Ne zaman kullanılır:** konuşmadan ayrılmadan hızlıca bakmak istediğinizde, örneğin uzun bir görevden önce, işi diğer hesaplara vermeden önce ya da yanıtlar bir limitten söz etmeye başladığında.

```text
/ccam:usage
```

**Bilmeniz gerekenler**

- Tablonun tamamı için Claude Code isteminde `! ccam usage` yazın ya da kabukta `ccam usage` çalıştırın. Bu, Claude'un artık özet yazamadığı limitte de çalışır.
- Sayıları her zaman görünür tutmak için [durum satırına](/features/usage#usage-in-the-status-line) koyun.

## /ccam:switch: başka bir hesapta devam edin

Bu konuşmayı başka bir hesaba devreder. Kaldığınız yerden, konuşmanın tamamıyla devam edersiniz.

**Ne zaman kullanılır**

- bu hesap limitine ulaştı ya da ulaşmak üzere ve sıfırlanmayı beklemek istemiyorsunuz;
- bir konuşmayı yanlış hesapla başlattınız ve doğru hesapla sürdürmek istiyorsunuz. İki hesap geçmişini paylaşmıyorsa asıl konuşma ilk hesapta kalır.

```text
/ccam:switch
/ccam:switch side
```

Ardından `/exit` yazın ve aynı klasörde şunu çalıştırın:

```sh
ccam next --continue
```

Hesap adı vermezseniz ccam, neredeyse dolu olsa bile sıradaki hesabı alır. En çok payı kalan hesaba geçmek için bunun yerine şunu çalıştırın:

```sh
ccam next --auto --continue
```

**Bilmeniz gerekenler**

- Limitte de çalışır, çünkü Claude'a hiçbir şey gönderilmeden turu bitirir.
- Yalnızca siz çalıştırabilirsiniz. Claude bu komutla hesabı kendi başına değiştiremez.
- Adını verdiğiniz hesap bu konuşmanın kuruluşunun dışındaysa (örneğin Team koltuğunda çalışırken bir kişisel plan) ccam önce sorar.
- `config.toml` dosyasında `relay = true` varsa ccam, Linux ve macOS'ta `/exit` adımını ve ikinci komutu sizin yerinize yapar ([Aktarıcı](/features/next#relay)).
- Çok uzun bir konuşmada `ccam next --continue --brief` bir özetten yeni bir konuşma başlatır; bu, diğer hesaba çok daha az maliyetlidir.

Eklenti ayrıca bir oturum limitte durduğunda da size haber verir; bildirimi destekleyen terminallerde masaüstü bildirimi gösterir. Bkz. [Limit dolduğunda devam etme](/features/next#inside-claude-code).

## /ccam:ext: neyin eksik olduğunu bulun

Claude, her hesabın hangi becerileri, komutları, eklentileri, MCP sunucularını ve hook'ları yüklediğini ve her birinin nereden geldiğini kontrol eder. Sonra neyin bozuk olduğunu ve hangi komutun onu düzelttiğini söyler.

**Ne zaman kullanılır**

- bir beceri, komut ya da MCP sunucusu bir hesapta çalışıyor ama diğerinde çalışmıyor;
- yeni bir şey kurdunuz ve hangi hesapların onu aldığını öğrenmek istiyorsunuz;
- bir MCP sunucusu bir hesapta sizden yeniden giriş yapmanızı istiyor.

```text
/ccam:ext
```

**Bilmeniz gerekenler**

- Yalnızca bakar. Tam liste için kabukta `ccam ext` çalıştırın. Bozuk bağlantıları onarmak için `ccam doctor --fix` çalıştırın; bir hesabın kendi başına eklediği bir sunucuyu paylaşmak için `ccam mcp import <account> <server>` çalıştırın.
- [Hesap başına uzantılar](/features/ext) her sütunu ve bildirebileceği her sorunu açıklar.

## /ccam:agent-driven-development: bir planı yürütün

Yazılı bir uygulama planını, diğer hesaplarınızı kullanarak görev görev yürütür. Her görev için bir ajan kodu yazar, test eder ve commit'ler; başka bir ajan da onu inceler. Önemli sorunlar, bir sonraki görev başlamadan önce düzeltilir ve yeniden incelenir; bu en çok beş turda olur. Küçük sorunlar ve bu turlardan sonra hâlâ açık kalanlar sona not edilir; sonda bir ajan daha bütün dalı inceler.

**Ne zaman kullanılır**

- birbirine sıkı sıkıya bağlı olmayan birkaç görevden oluşan bir planınız var;
- iş tek bir hesabın limitine sığmayacak kadar uzun;
- her adımın, onu yazmamış bir ajan tarafından incelenmesini istiyorsunuz.

**Şu durumlarda başka bir yol seçin:** henüz plan yoksa (önce Claude'dan bir plan yazmasını isteyin), değişiklik küçükse ya da görevler birbirine o kadar dolanmışsa ki tek seferde yapılmaları gerekiyorsa. Her görevden sonra yapılan inceleme, her şeyi tek konuşmada yapmaktan daha çok kullanım harcar.

**Nasıl kullanılır**

1. Planı, en az bir commit'i olan bir git deposunda bir dosyada hazır bulundurun. Her görevin `## Task 1: Add the parser` gibi bir başlığı olmalı ve başlıkta İngilizce `Task` sözcüğü bulunmalı. Bunu Claude'dan isteyebilirsiniz: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Planı okuyun ve düzeltin. Bundan sonra Claude, her adımda sormadan planı baştan sona yürütür.
3. Shift+Tab ile izin modunu `acceptEdits`, `auto` ya da `bypassPermissions` yapın. Ajanlar oturumunuzla aynı modu alır ve varsayılan modda dosyaları değiştiremez. `acceptEdits` modunda hesapların ayrıca test ve commit komutlarınız için `permissions.allow` kurallarına ihtiyacı vardır.
4. Başlatın:

```text
/ccam:agent-driven-development docs/plan.md
```

**Bilmeniz gerekenler**

- Siz kabul etmedikçe `main` üzerinde değil, ayrı bir git worktree'sinde ya da bir dalda çalışır.
- Geri alınamayan, güvenlikle ilgili ya da kendi dalının ötesine uzanan her şeyden önce (örneğin bir merge ya da paylaşılan bir dala push) ve plan izlenemeyecek kadar belirsiz olduğunda durur ve sorar. Geri kalan her şeye kendisi karar verir. Sonda bu kararları listeler ve dalla ne yapılacağını sorar.
- İlerleme, deponuzda git'in yok saydığı `.ccam/add/` klasöründe tutulur. Bir moladan sonra devam etmek için aynı klasörde aynı komutu yeniden yazın.
- [`ccam` becerisinde](#the-ccam-skill-ask-in-plain-words) olduğu gibi aynı hesaplar yardım edebilir ve aynı koşullar geçerlidir.
- Başka hiçbir hesapta pay kalmadığında o adımı oturumun kendi alt ajanı yapar.
- superpowers eklentisinin bir becerisinden (subagent-driven development) uyarlanmıştır. O eklentiye ihtiyacınız yoktur.

## ccam-agents eklentisi: ajanları izleyin

Konuşmanın yanında, bu oturum için çalışan ajanları bir ağaç olarak gösteren bir panel açar: diğer hesaplarınızdaki ajanlar (her birinin hangi hesap olarak çalıştığıyla birlikte) ve Claude Code'un kendi alt ajanları. Her birinin durumu, ne kadar süredir çalıştığı ve görevi gösterilir. Durum satırı kaç ajanın çalıştığını gösterir.

**Ne zaman kullanılır:** aynı anda birkaç ajana iş verdiğinizde ya da bir planı yürüttüğünüzde ve Claude'a sormadan neler olduğunu görmek istediğinizde.

```text
/ccam-agents
```

**Bilmeniz gerekenler**

- Terminal en az 144 sütun genişliğindeyse panel ilk ajanda kendiliğinden açılır. Komut paneli her genişlikte açar.
- Mod çalıştırabilen bir Claude Code sürümü gerekir. Yoksa `ccam agent --list` diğer hesaplarınızda çalışmış ajanları yazdırır.
- [Ajanlar paneli](/docs/install#agents-pane) simgeleri açıklar.

## ccam-herdr eklentisi: adlar ve geri yükleme

herdr'de ya da Herdr uygulamasında birkaç oturumu yan yana çalıştıranlar içindir. herdr'in kenar çubuğu her oturumun hangi hesap olarak çalıştığını gösterir. Herdr uygulaması hesabı terminal üzerinde bir etiket olarak tutar; bunu `hc get $HC_TERMINAL_ID` yazdırır, kenar çubuğu göstermez. Yeniden başlatmadan sonra, en az bir turu bitirmiş bir oturum aynı hesap olarak ve aynı konuşmada geri gelir (Windows'ta Herdr uygulamasında geçerli değildir).

**Ne zaman kullanılır:** herdr'de ya da Herdr uygulamasında aynı anda birkaç hesabı açık tutuyorsanız. Bu iki programın dışında hiçbir şey yapmaz.

Yazacağınız bir komut yoktur: `ccam <name>` ile başlattığınız bir sonraki oturumdan itibaren çalışır. [ccam ile herdr ve Herdr uygulamasını kullanma](/guides/herdr) sayfası gereken sürümleri ve çalıştığını doğrulayan bir denetimi içerir.

## Hepsini bir araya getirme

**Büyük bir görevden önce.** `/ccam:usage` yazın. Bu hesap neredeyse doluysa işi başka bir hesapta başlatın (`ccam side`) ya da Claude'dan işi diğer hesaplarınıza dağıtmasını isteyin.

**İşin ortasında bir limit.** `/ccam:switch` yazın, sonra `/exit` yazın, ardından `ccam next --auto --continue` çalıştırın. Bunların hepsini ccam'in sizin yerinize yapmasını istiyorsanız önce [otomatik hesap değiştirme](/features/auto-switch) sayfasını, Anthropic'in koşullarının ne dediği dahil, okuyun.

**Bütün gün süren bir özellik.** Claude'dan bir plan isteyin, okuyun, sonra `/ccam:agent-driven-development` çalıştırın. `ccam-agents` kuruluysa ilerlemeyi panelden izleyebilirsiniz.

**Yalnızca bir hesapta olan yeni bir MCP sunucusu.** `/ccam:ext` yazın, sonra Claude'un önerdiği komutu çalıştırın.

## Bir beceri tepki vermezse

1. `/` yazın ve listede `ccam:` arayın. Orada hiçbir şey yoksa eklenti yüklenmemiştir: kabukta `ccam ext` çalıştırın ve `Plugins` bölümüne bakın.
2. Oturumu yeniden başlatın. Oturum açıkken kurulan ya da güncellenen bir eklenti henüz yüklenmemiş olabilir.
3. Claude Code isteminde `! ccam version` yazın. Komut bulunamazsa ccam'in klasörünü `PATH` değişkenine ekleyin ([ccam kurulumu](/docs/install)) ve Claude Code'u yeniden başlatın.
4. Diğer hesaplarınızın yapmasını istediğiniz hâlde Claude işi kendisi yapıyorsa bunu adıyla söyleyin: "`ccam agent` kullan". Claude'un beceriyi okuması için `/ccam:ccam` da yazabilirsiniz.
5. `ccam doctor` çalıştırın. Bozuk bağlantıları, girişleri ve eklenti yollarını bulur.
