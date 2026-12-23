---
title: "ccam ile herdr ve Herdr uygulamasını kullanma"
description: "ccam'i herdr veya Herdr uygulamasında kullanın: her panelin hesabını görün, yeniden başlatmadan sonra konuşmayı geri alın, işi diğer hesaplara devredin."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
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

Bunu, herdr ya da Herdr uygulamasının çalıştığı her bilgisayarda bir kez, aşağıdaki sırayla yapın. herdr ya da Herdr uygulaması içinde olmayan oturum etkilenmez ve açılacak bir ayar yoktur.

### Sürümleri denetleme

Bir kabukta şunları çalıştırın:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 veya sonrası.** herdr için 0.20.0 yeterlidir. Herdr uygulaması 0.21.0 ister. En son ccam sürümünü almak için `ccam update` çalıştırın.
- **herdr 0.9.2 veya sonrası.** Daha eski herdr, geri yükleme komutunu yok sayar. `herdr status` iki sürüm gösterir: istemcinin sürümü ve `server:` altında çalışan sunucunun sürümü. Geçerli olan sunucunun sürümüdür. `herdr update` sonrasında sunucu yeniden başlayana kadar ikisi farklı olabilir.
- **Herdr uygulaması.** Bu kılavuz Herdr uygulaması 0.1.21 ve motoru herdr-core 0.1.23 ile denetlendi. `hc --version` herdr-core sürümünü yazdırır.

Yalnızca kullandığınızın satırına bakmanız yeterli.

### Panellerin ccam'i bulmasını sağlama

Eklentinin hook'ları `ccam hook herdr` komutunu çalıştırır; geri yükleme ise panelde yeni bir kabukta `ccam run …` komutunu çalıştırır. İkisi için de herdr ya da Herdr uygulamasının başlattığı kabuğun `PATH` içinde `ccam` olmalıdır. Yeni bir panel ya da terminal açın ve şunu çalıştırın:

```sh
command -v ccam
```

Bir yol yazdırmalıdır, örneğin `/home/you/.local/bin/ccam`. Hiçbir şey yazdırmazsa ccam'in bulunduğu klasörü kabuğunuzun başlangıç dosyasındaki (`~/.zshrc` ya da `~/.bashrc` gibi) `PATH` değişkenine ekleyin. Kurulum betiği ccam'i `~/.local/bin` klasörüne, `go install` ise `~/go/bin` klasörüne koyar. Sonra yeni bir panel açın: önceden açık olan panel eski `PATH` değerini korur.

Herdr uygulamasında `herdr-core` ya da `hc` de bu `PATH` içinde olmalıdır (`command -v hc`). herdr için başka bir şey gerekmez; çünkü her panele kendi `herdr` programının yerini o söyler.

### Eklentileri kurma

ccam ile bir oturum başlatın, örneğin `ccam c2`, ve eklentileri Claude Code içinde kurun:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr`, herdr programının kenar çubuğunda ya da terminalin etiketinde hesabı adlandırır ve geri yükleme komutunu gönderir. Bir oturum başladığında ve bir tur bittiğinde `ccam hook herdr` komutunu çalıştırır.
- `ccam`, işi diğer hesaplarınıza kendi penceresinde devretmek içindir ([aşağıda](#hand-work-to-your-other-accounts)). Becerisi, Claude Code'a bunu ne zaman ve nasıl yapacağını söyler. Yalnızca ad ve geri yükleme istiyorsanız atlayın.

Bunları bir kez kurun. `default` grubunda olduğu gibi uzantıları bir grup üzerinden paylaşan bütün hesaplar bunları yükler ([Claude Code eklentisi](/docs/install#claude-code-plugin)). Hangi hesapların yüklediğini görmek için kabukta `ccam ext` çalıştırın:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

`default` gibi bir grup adı, hesabın eklentiyi o gruptan yüklediği anlamına gelir; `account` ise kendi klasöründen yüklediği anlamına gelir. `-`, hesabın eklentiyi yüklemediği demektir: o hesabı başlatın (`ccam c4`) ve eklentileri orada da kurun. `(off)`, eklentinin kurulu ama kapalı olduğunu gösterir. O hesabın bir oturumunda `/plugin` içinden açın.

Eklentileri kurduğunuzda zaten çalışan bir oturum, yeniden başlayana kadar onları yüklemeyebilir.

### herdr programının Claude Code entegrasyonunu dışarıda bırakma

herdr programının Claude Code için kendi entegrasyonu vardır (`herdr integration install claude`). Onu ccam ile kullanmayın. Panelleri o da yeniden açar; yani ikisi de dener. ccam'in komutu önce gelir. Ama ccam'in henüz bildirmediği bir panel, örneğin ilk turunun bitmesini hâlâ bekleyen bir panel, herdr programının kendi `claude --resume` komutuna düşer. Bu komut `~/.claude` ile açar, belki yanlış hesapla.

Entegrasyon, `herdr-agent-state.sh` dosyasını çalıştıran bir `SessionStart` hook'udur. herdr onu, kurulumu yaptığınız kabuğun Claude Code klasörüne yazar. Düz bir kabukta bu `~/.claude` klasörüdür; onu yalnızca düz bir `claude` okur, bu yüzden orada ccam'in oturumlarına zarar vermez. Bir ccam oturumunun içindeki kabukta, örneğin Claude Code'un kendi Bash aracında, o hesabın klasörüdür. `ccam migrate` da hook'u `~/.claude/settings.json` ile birlikte kopyalar. Hesaplarınızda bulmak için:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Bu komutun yazdırdığı her dosya entegrasyonu yükler. Dosyayı açın ve `SessionStart` girdilerinden, komutu `herdr-agent-state.sh` dosyasını çalıştıranı silin. Dosya bir grup üzerinden paylaşılıyorsa yol, `~/.local/share/ccam/groups/` içine giden bir bağlantıdır ve değişiklik o gruptaki bütün hesaplara uygulanır. Bu desen ccam'in oluşturduğu hesapları kapsar. `ccam import` ile kaydettiğiniz hesap eski klasörünü korur; onu `ccam list --json` gösterir.

### Her oturumu ccam ile başlatma

Bir panel ya da terminal açın ve Claude Code'u her zamanki gibi ccam ile başlatın. herdr içinde, varsayılan tuşlarla `ctrl+b` ardından `v` veya `-` paneli böler, `ctrl+b` ardından `c` bir sekme açar.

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

herdr içinde Claude Code'u `herdr agent start --kind claude` ile başlatmayın. Panele düz bir `claude` yazar; bu yüzden o oturumun hesabı olmaz ve ccam onun için kenar çubuğu adı ya da geri yükleme komutu ayarlamaz.

### Çalıştığını denetleme

Bir panelde ya da terminalde `ccam c2` başlatın, bir istem gönderin ve yanıtı bekleyin.

- **herdr içinde** panelin kenar çubuğundaki adı `claude` yerine `claude · c2` olur.
- **Herdr uygulamasında** o terminalde `hc get $HC_TERMINAL_ID` çalıştırın. Claude Code'un isteminden çalıştırmak için önce `!` yazın. Çıktıda `labels` altında `"ccam.account":"c2"` olmalıdır. Ayrıca bir terminalin yeniden başlatmadan sonra geri gelmesi için gereken `"keep":true` da olmalıdır ([aşağıda](#get-the-conversation-back-after-a-restart)).

herdr içinde geri yüklemeyi denemek için sunucusunu `herdr server stop` ile durdurun ve `herdr` programını yeniden çalıştırın. Bu, bütün herdr panellerindeki bütün programları sonlandırır; bu yüzden orada başka bir şey çalışmıyorken yapın. Panel, aynı konuşmada `ccam run c2 --resume …` olarak açılmalıdır. `ctrl+b` ardından `q` ile ayrılmak hiçbir şeyi durdurmaz, bu yüzden geri yükleme gerekmez. herdr, `~/.config/herdr/config.toml` dosyası kapatmadıkça ajan panellerini yeniden açar:

```toml
[session]
resume_agents_on_restore = false
```

Bu satır sizde varsa kaldırın. Herdr uygulaması, motorunun ya da bilgisayarın bir sonraki yeniden başlatılmasında geri yükler.

Bir şey eksikse [Sorunlar ve çözümleri](#problems-and-fixes) bölümüne bakın.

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
- **`--no-auto-switch`.** Bu seçenekle başlattığınız oturum, geri yüklemeden sonra da [kendi hesabında](/features/auto-switch#keep-one-session-on-its-account) kalır.
- **Bypass modu yalnızca oturum ona girebiliyorsa.** Oturum `bypassPermissions` modunda (`--dangerously-skip-permissions` veya `--permission-mode bypassPermissions`) ya da `--allow-dangerously-skip-permissions` ile başladıysa bypass geri gelir. Bunlar olmadan başlayan oturum, konuşma dosyası ne derse desin bypass olmadan geri yüklenir. ccam bunu hook'un girdisinden, ortam değişkenlerinden ya da konuşma dosyasından değil, Claude Code sürecinin kendi başlatma seçeneklerinden okur; çünkü oturumda çalışan bir komut bunları taklit edebilir ya da düzenleyebilir.
- **Windows'ta daha azı geri gelir.** Orada ccam başka bir sürecin başlatma seçeneklerini okuyamaz; bu yüzden komut izin modunu ve eforu taşır, ama hiçbir başlatma seçeneği taşımaz ve asla bypass içermez. Windows'taki Herdr uygulaması etiketi alır, geri yükleme almaz.

ccam komutu, başka bir hesaba geçişte (`relay`, `auto_switch`) kurduğu şekilde kurar; bu yüzden geri yükleme ile geçiş aynı seçenekleri aynı şekilde ele alır. Bir seçenek geri yükleme komutunun sınırlarını aşarsa (herdr içinde sistem isteminde bir `'` ya da ikisinde de 64'ten fazla argüman), komut yalnızca modu, eforu ve `--no-auto-switch` seçeneğini tutar.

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

Konuşmanın henüz biten bir turu yoktu, ya da herdr 0.9.2'den eskidir, ya da herdr programının yapılandırmasında `resume_agents_on_restore = false` vardır ([yukarıda](#check-that-it-works)), ya da herdr programının kendi Claude Code entegrasyonu ccam'in henüz bildirmediği bir paneli yeniden açtı ([yukarıda](#leave-out-herdr-s-claude-code-integration)). Elle devam etmek için panelin klasöründe `ccam c2 --resume` çalıştırın.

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
