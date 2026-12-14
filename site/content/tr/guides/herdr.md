---
title: "ccam ile herdr ve Herdr uygulamasını kullanma"
description: "ccam'i herdr veya Herdr uygulamasında kullanın: her panelin hesabını görün, yeniden başlatmadan sonra konuşmayı geri alın, işi diğer hesaplara devredin."
updated: 2026-12-14
order: 0
translation: machine
sourceHash: "1cadc7d6865d"
---

[herdr](https://github.com/ogulcancelik/herdr) ve Herdr uygulaması, birkaç Claude Code oturumunu tek ekranda toplar. ccam ikisiyle de çalışır; böylece her oturum kendi hesabını korur. Üç şey elde edersiniz:

- Her oturumun hangi hesapla çalıştığını görebilirsiniz.
- Yeniden başlatmadan sonra oturum aynı hesapla, aynı konuşmada geri gelir.
- Bir oturum bir görevi diğer hesaplarınıza devredebilir; ajanın çalışmasını izlediğiniz bir pencerede.

ccam olmadan bunların hiçbiri olmaz:

- Her oturum yalnızca `claude` olarak görünür; bu yüzden hesapları ayırt edemezsiniz.
- Yeniden başlatmadan sonra herdr oturumu düz bir `claude --resume` ile açar. Bu komut hesabın klasörü yerine `~/.claude` klasörünü kullanır; bu yüzden konuşma bulunamaz ya da yanlış hesapla açılır.
- Yeniden başlatmadan sonra Herdr uygulaması terminali boş bir kabuk olarak geri getirir.
- Başka bir hesaba devredilen görev gözünüzün önünde olmadan çalışır.

## Hangisini kullanıyorsunuz?

Bunlar iki ayrı programdır.

| | herdr | Herdr uygulaması |
| --- | --- | --- |
| Nedir | Kodlama ajanları için bir terminal çoklayıcısı. Komutu `herdr`. | Bir masaüstü uygulaması. Motoru herdr-core. Komutları `herdr-app` ve `hc`. |
| Claude Code şurada çalışır | Bir panel | Bir terminal (bir sekme) |
| İçinde olduğunuzu şuradan anlarsınız | `echo $HERDR_ENV` komutu `1` yazdırır | `echo $HC_TERMINAL_ID` komutu `t1w` gibi bir adres yazdırır |

herdr, Herdr uygulamasının bir terminalinde çalışıyorsa ccam onu herdr sayar. Bu sayfa, aynı olan adımları bir kez verir ve farklı olanları işaretler.

Örneklerde iki hesap var: `c2` ve `c3`. Kendi hesap adlarınızı kullanın. `ccam list` onları gösterir.

## Kurulum

0.20.0'dan yeni bir ccam sürümü ve herdr 0.9.2 veya sonrası ya da Herdr uygulaması gerekir (Herdr uygulaması 0.1.21 ile denetlendi). En son ccam sürümünü almak için `ccam update` çalıştırın. Ardından eklentiyi Claude Code içinde kurun:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Eklenti, bir oturum başladığında ve bir tur bittiğinde `ccam hook herdr` komutunu çalıştırır. Bunun için `ccam`, Claude Code'un gördüğü `PATH` içinde olmalıdır.

Eklentiyi bir kez kurun. `default` grubunda olduğu gibi uzantıları bir grup üzerinden paylaşan bütün hesaplar eklentiyi yükler. Hangi hesapların yüklediğini `ccam ext` gösterir ([Claude Code eklentisi](/docs/install#claude-code-plugin)).

Açılacak bir ayar yoktur. herdr ya da Herdr uygulaması içinde olmayan oturum etkilenmez.

İşi diğer hesaplara devretmek için `ccam` eklentisini de kurun. Becerisi, Claude Code'a bunu ne zaman ve nasıl yapacağını söyler:

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

### Her oturumu ccam ile başlatma

Bir panel ya da terminal açın ve Claude Code'u her zamanki gibi ccam ile başlatın:

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` komutu `c2` hesabını başlatır. `ccam "$(ccam pick)"` komutu en çok payı kalan hesabı başlatır; böylece birbiri ardına açılan paneller hesaplarınıza dağılır ([Betikler için hesap seçme](/features/pick)).

Yalnızca ccam'in başlattığı oturumun bir hesabı vardır. Düz bir `claude` ccam'e ait değildir ve ccam onun için hiçbir şey yapmaz. Düz bir `claude` başlatan, Herdr uygulamasının + menüsündeki Claude sekmesi de buna dahildir. Herdr uygulamasında bir terminalde `ccam c2` çalıştırın ya da onu sizin için başlatan bir sekme açın:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Bu, geçerli klasörde `c2` adlı ve `ccam c2` çalıştıran bir sekme açar. Claude Code'dan sizin için başka bir Claude Code açmasını isterseniz ccam eklentisinin becerisi aynısını yapar; böylece yeni oturumun bir hesabı olur.

herdr içinde şu iki şeyi kullanmayın:

- **herdr programının kendi Claude Code entegrasyonu** (`herdr integration install claude`). Panelleri o da yeniden açar; yani ikisi de dener. ccam'in komutu önce gelir. Ama ccam'in henüz bildirmediği bir panel, örneğin ilk turunun bitmesini hâlâ bekleyen bir panel, herdr programının kendi `claude --resume` komutuna düşer. Bu komut `~/.claude` ile açar, belki yanlış hesapla.
- **`herdr agent start --kind claude`.** Panele düz bir `claude` yazar; bu yüzden o oturumun hesabı olmaz ve ccam onun için kenar çubuğu adı ya da geri yükleme komutu ayarlamaz.

## Bir oturumun hangi hesabı kullandığını görme

**herdr içinde** panelin kenar çubuğundaki adı birkaç saniye içinde `claude` yerine `claude · c2` olur. Bu, ccam'in terminal başlığına yazdığı metinle aynıdır. Claude Code kapanınca herdr adı kaldırır.

**Herdr uygulamasında** terminal bir etiket alır: `ccam.account=c2`. Görmek için terminalde şunu çalıştırın:

```sh
hc get $HC_TERMINAL_ID
```

Uygulamanın kenar çubuğu, kendi oturumunuz için hâlâ sekme adını ya da Claude Code'un başlığını gösterir; çünkü uygulamada bir programın oraya hesap adı koyabileceği bir yer yoktur. Hesap, ajanların yardımcı satırlarında görünür ([aşağıda](#hand-work-to-your-other-accounts)). Oturum başka bir hesapla sürerse, örneğin bir kullanım limitinde, etiket de onunla değişir.

## Yeniden başlatmadan sonra konuşmayı geri alma

Bir tur bittikten sonra ccam, herdr programına ya da Herdr uygulamasına oturumun nasıl yeniden açılacağını bildirir. Yeniden başladığında oturumun klasöründe şu komutu çalıştırır:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Konuşma `c2` hesabıyla açılır ve kaldığınız yere dönersiniz.

- **herdr içinde** bu, herdr yeniden başladığında olur. ccam'in bildirdiği her panel kendi komutuyla yeniden açılır.
- **Herdr uygulamasında** bu, uygulamanın motoru yeniden başladığında ya da bilgisayar yeniden açıldığında olur ve yalnızca saklanan bir terminal için geçerlidir. ccam'in bildirmediği saklanan bir terminal, klasöründe boş bir kabuk olarak açılır. Saklanmayan bir terminal geri yüklenmez.

Uygulamanın penceresinde açtığınız terminaller saklanır. Başka bir yolla, örneğin mobil uygulamadan açılan terminal saklanmamış olabilir. `hc get $HC_TERMINAL_ID` komutu bir terminalin saklanıp saklanmadığını gösterir, şu komut ise saklamayı açar:

```sh
hc keep $HC_TERMINAL_ID
```

### Geri yüklemenin geri getirdikleri

Oturum olduğu gibi geri gelir:

- **İzin modu ve efor.** Tur bittiğinde oturumun içinde bulunduğu mod (Shift+Tab ile değiştirdiğiniz mod dahil) ve oturumun efor düzeyi. `default` da yazılır; böylece hesabın `permissions.defaultMode` ayarı geri yüklenen oturuma başka bir mod vermez.
- **`--resume` ile geri gelmeyen başlatma seçenekleri.** Oturumu başlatırken verdiğiniz seçenekler: `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` ile araç ve sistem istemi seçenekleri gibi. İstem, `--worktree` ve bir konuşma seçen seçenekler dışarıda bırakılır. Paylaşılan MCP sunucuları için komutta seçenek gerekmez, çünkü `ccam run` onları yeniden ekler.
- **Bypass modu yalnızca oturum ona girebiliyorsa.** Oturum `bypassPermissions` modunda (`--dangerously-skip-permissions` veya `--permission-mode bypassPermissions`) ya da `--allow-dangerously-skip-permissions` ile başladıysa bypass geri gelir. Bunlar olmadan başlayan oturum, konuşma dosyası ne derse desin bypass olmadan geri yüklenir. ccam bunu hook'un girdisinden, ortam değişkenlerinden ya da konuşma dosyasından değil, Claude Code sürecinin kendi başlatma seçeneklerinden okur; çünkü oturumda çalışan bir komut bunları taklit edebilir ya da düzenleyebilir.
- **Windows'ta daha azı geri gelir.** Orada ccam başka bir sürecin başlatma seçeneklerini okuyamaz; bu yüzden komut izin modunu ve eforu taşır, ama hiçbir başlatma seçeneği taşımaz ve asla bypass içermez. Windows'taki Herdr uygulaması etiketi alır, geri yükleme almaz.

ccam komutu, başka bir hesaba geçişte (`relay`, `auto_switch`) kurduğu şekilde kurar; bu yüzden geri yükleme ile geçiş aynı seçenekleri aynı şekilde ele alır. Bir seçenek geri yükleme komutunun sınırlarını aşarsa (herdr içinde sistem isteminde bir `'` ya da ikisinde de 64'ten fazla argüman), komut yalnızca modu ve eforu tutar.

## İşi diğer hesaplarınıza devretme

herdr ya da Herdr uygulaması içindeki bir Claude Code oturumundan `ccam agent --pane "<task>"`, görevi kendi penceresinde etkileşimli bir Claude Code olarak, hesaplarınızdan biriyle çalıştırır. Oturumun kendi hesabı da olabilir. Ajanın çalışmasını izlersiniz, izin istemlerini yanıtlarsınız ve yanıtı oturumunuza döner.

Bu komutu nadiren kendiniz yazarsınız. `ccam` eklentisi kuruluyken Claude Code'a düz bir dille söyleyin, örneğin "bu değişikliği diğer hesaplarımdan birinde incele, ben de izleyeyim". Eklentinin becerisi, Claude Code'un ajanı `--pane` ile başlatmasını sağlar; herdr içinde de Herdr uygulamasında da. `/ccam:agent-driven-development` bunu bir planın her görevi için yapar. Bunun için `ccam-herdr` eklentisi gerekmez.

**herdr içinde** ajan, sizin panelinizin yanında yeni bir panelde, odağı almadan açılır. Kenar çubuğu onu `claude · c3 · agent` diye adlandırır. Ajan sizi beklerken herdr bir bildirim gösterir. Ajan bitince panel açık kalır ve bir devam görevi onu yeniden kullanabilir.

**Herdr uygulamasında** ajan, oturumunuzun altındaki bir yardımcı terminalde açılır. Kenar çubuğu onu hesabın adını taşıyan bir satır olarak gösterir: `c3`. Bu adda bir terminal zaten açıksa satır `c3-2` olur.

- Ajanın ne yaptığını görmek ve izin istemlerini yanıtlamak için satıra tıklayın.
- Ajan sizi beklerken uygulama onun sekmesini ve space alanını sizi bekliyor diye işaretler.
- Ajan yanıt verince ccam onu sonlandırır ve terminali kaldırır; satır kaybolur. Oturumunuz yanıtı alır.
- Kullanım limitinde ajan başka bir hesapla yeni bir terminalde sürer ve ccam eskisini kaldırır.
- Çalıştırma başarısız olursa ya da onu durdurursanız terminal kalır; `hc read <terminal>` ile okuyabilirsiniz.
- `--resume` ile bir devam görevi yeni bir terminal açar.

Oturumunuz Herdr uygulamasında şu satırları görür:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

İkinci satır, ajan bir izin istemi için durduğunda görünür. herdr içinde bu iki satır terminal yerine paneli belirtir: `ccam: agent runs as c3 in herdr pane w1:p4; session …` ve `ccam: the agent in pane w1:p4 is waiting for you`.

Claude Code'dan başka bir Claude Code başlatmasını isterseniz bunu `hc run … claude` ile değil ccam üzerinden başlatır; böylece ajanın bir hesabı olur ve ccam'in limitleri uygulanır. Herdr uygulamasında ccam yalnızca kendi açtığı terminallere dokunur. Uygulamanın motorunu asla durdurmaz ya da yeniden başlatmaz. `--pane` seçeneğinin nasıl çalıştığını [herdr içinde](/features/agent#in-herdr) bölümü ayrıntılı anlatır.

## Sınırlar

- **İlk tur bitmeden önce.** Claude Code konuşma dosyasını ilk isteminizden sonra yazar ve var olmayan bir konuşma sürdürülemez. Bundan önce yeniden başlatma oturumu geri yüklemez. Hesap etiketi ya da kenar çubuğu adı zaten görünür.
- **`/clear` komutundan hemen sonra.** Yeni oturumun henüz konuşma dosyası yoktur; bu yüzden önceki geri yükleme komutu, sonraki tur bitene kadar kalır. Arada yeniden başlatma, `/clear` öncesindeki konuşmayı açar.
- **`claude -w` oturumları.** Claude Code konuşmayı worktree altında saklar, geri yükleme komutu ise oturumun klasöründe çalışır; bu yüzden `--resume` konuşmayı bulamayabilir. `--worktree` seçeneği taşınmaz.
- **Claude Code'un daha önce kapandığı bir panel (herdr).** Böyle bir panelde yeni oturum başlarken gönderilen kenar çubuğu adını herdr yok sayabilir. Ad, ilk tur bittikten sonra görünür.
- **`--resume` veya `--continue` ile açılan oturum (herdr).** ccam komutu başta gönderir, ama herdr Claude Code'u henüz fark etmemiş olabilir ve komutu reddeder. İlk turun sonu komutu yeniden gönderir. Ondan önce yeniden başlatma paneli geri yüklemez.
- **Eski herdr sürümü.** 0.9.2'den önce herdr, geri yükleme komutunu yok sayar.
- **Herdr uygulaması terminallere token vermeden önce oluşturulmuş bir terminal.** Böyle bir terminal etiketi alır, ama ccam onun için geri yükleme kaydı imzalayamaz. Yeni bir terminal açın.
- **Geri yükleme kayıtlarının başka bir göndericisi (Herdr uygulaması).** Claude Code ya da başka bir program aynı oturum için kendi geri yükleme kaydını göndermeye başlarsa sonuncusu geçerli olur. ccam her turdan sonra bir kayıt gönderir; bu yüzden genellikle ccam'inki kalır.

Bunlar herdr 0.9.5 ve herdr-core 0.1.23 sürümlerinin belgelerine ve kaynak koduna dayanır. İkisi de raporları kabul etme biçimini değiştirebilir.

## Sorunlar ve çözümleri

### Her oturum başında ve tur sonunda bir hook hatası görünüyor

Eklenti, kurulu ccam sürümünüzden yenidir; o sürüm `ccam hook herdr` komutunu henüz bilmez (`ccam hook --help` komutu sürümünüzdeki hook'ları gösterir). `ccam update` çalıştırın.

### Kenar çubuğu hâlâ `claude` gösteriyor (herdr)

Panelde `echo $HERDR_ENV` komutunun `1` yazdırdığını, oturumu `ccam <name>` ile başlattığınızı (düz bir `claude` oturumu ccam'e ait değildir) ve hesabın eklentiyi yüklediğini denetleyin: `ccam ext` onu listeler. Claude Code'un daha önce kapandığı bir panelde ad, ilk tur bittiğinde görünür ([Sınırlar](#limits)).

### Terminalde `ccam.account` etiketi yok (Herdr uygulaması)

`echo $HC_TERMINAL_ID` komutunun bir adres yazdırdığını, oturumu + menüsündeki Claude sekmesinden değil `ccam <name>` ile başlattığınızı ve hesabın eklentiyi yüklediğini (`ccam ext`) denetleyin. Etiket için Claude Code'un gördüğü `PATH` içinde `herdr-core` ya da `hc` olmalıdır. Uygulama terminalinden ssh ile girdiğiniz bir kabukta `HC_TERMINAL_ID` bulunur ama bunlar bulunmayabilir; o zaman ccam hiçbir şey yapmaz.

### Yeniden başlatmadan sonra panel yanlış hesapla açıldı ya da hiç açılmadı (herdr)

Konuşmanın henüz biten bir turu yoktu, ya da herdr 0.9.2'den eskidir, ya da herdr programının kendi Claude Code entegrasyonu ccam'in henüz bildirmediği bir paneli yeniden açtı ([yukarıda](#start-each-session-with-ccam)). Elle devam etmek için panelin klasöründe `ccam c2 --resume` çalıştırın.

### Yeniden başlatmadan sonra terminal boş bir kabuk ya da kayıp (Herdr uygulaması)

Boş kabuk, konuşmanın henüz biten bir turu olmadığı, terminalin uygulama terminallere token vermeden önce oluşturulduğu ya da oturumu ccam'in başlatmadığı anlamına gelir. Kaybolan terminal saklanmamıştı: bir dahaki sefere `hc keep $HC_TERMINAL_ID` çalıştırın ([yukarıda](#get-the-conversation-back-after-a-restart)). Elle devam etmek için klasörde `ccam c2 --resume` çalıştırın.

### Geri yüklenen oturumda bir seçenek eksik

Komut, Claude Code sürecinin başlatıldığı seçenekleri taşır. Sonradan, örneğin `/add-dir` ile, verdiğiniz bir seçenek bunların arasında değildir. Geri yükleme komutunun sınırlarını aşan bir komut ([Geri yüklemenin geri getirdikleri](#what-a-restore-brings-back) bölümüne bakın) yalnızca modu ve eforu tutar.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane`, herdr ya da Herdr uygulaması içindeki bir Claude Code oturumundan çalışmadığında 2 koduyla ve bu iletiyle çıkar. Oturumu bir panelde ya da terminalde başlatın. Herdr uygulamasında `herdr-core` ya da `hc` de `PATH` içinde olmalıdır.

### Bir yardımcı terminal açık kaldı (Herdr uygulaması)

ccam, başarısız olan ya da sizin durdurduğunuz ajanın terminalini, nedenini görebilmeniz için bırakır. Onu `hc read t5k` ile okuyun, işiniz bitince `hc rm t5k` ile kaldırın. Yanıttan sonra ya da ajan kullanım limitinde başka bir hesapla sürdüğünde terminali ccam'in kendisi kaldırır.

### ccam ajanı bir terminalde başlatamadı (Herdr uygulaması)

ccam şu üç şeyden birini söyler:

- `herdr-core could not start the agent in a Herdr terminal (…)` veya `the Herdr terminal did not start ccam`. Terminalde hiçbir şey çalışmadı. ccam açtığı terminali kaldırır ve görevi bunun yerine arka planda çalıştırır; `--pane` olmadan `ccam agent` de böyle yapar.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam terminalde başladı ama Claude Code çalışmadan önce başarısız oldu, örneğin `claude` bulunamadığı için. ccam `1` koduyla çıkar ve hatayı gösteren terminali bırakır.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam `1` koduyla çıkar ve terminali okumanız için bırakır.

## ccam ne yapar

`ccam hook herdr`, bir oturumun başında ve her turun sonunda çalışır. Başında kimsenin olmadığı bir oturumda (`claude -p`, arka plan oturumları), `ccam agent` işlerinde, bir alt ajanın turunda ve ccam'in başlatmadığı bir oturumda durur.

- **herdr içinde** ad için `herdr pane report-metadata … --display-agent "claude · c2"` komutunu, konuşma dosyası varsa ve hesaba aitse geri yükleme komutu için `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` komutunu çalıştırır.
- **Herdr uygulamasında** `hc label <terminal> ccam.account=c2` komutunu çalıştırır ve Claude Code'un terminaline aynı komut için bir geri yükleme kaydı yazar. Kayıt terminalin kendi tokenıyla imzalanır; bu yüzden uygulama onu yalnızca o terminaldeki bir programdan kabul eder.

`herdr` ya da `hc` için her çağrıya 2 saniye tanınır, her hata yok sayılır ve hook hiçbir şey yazdırmaz; bu yüzden eksik ya da yavaş bir program hiçbir zaman hook hatası olarak görünmez. Yalnızca adı, etiketi ve geri yükleme komutunu ayarlar. Claude Code için gösterilen durum (working, idle, blocked) herdr programına ya da uygulamaya ait kalır: ccam onu asla bildirmez. Claude Code kapanınca ikisi de geri yükleme komutunu unutur. Her turda yeniden göndermek zararsızdır ve reddedilen bir rapora bir şans daha böyle verilir.

## İlgili

- [Hesap değiştirme](/features/launch)
- [Diğer hesaplarda alt ajanlar: herdr içinde](/features/agent#in-herdr)
- [Betikler için hesap seçme](/features/pick)
- [Limit dolduğunda devam etme](/features/next)
- [ccam kurulumu](/docs/install)
