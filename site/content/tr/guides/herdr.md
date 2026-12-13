---
title: "ccam ile herdr kullanma"
description: "Her herdr panelinin hangi ccam hesabıyla çalıştığını görün ve herdr yeniden başladıktan sonra panelin konuşmasını aynı hesapla açın: ccam-herdr eklentisi."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "981c7e79e4f9"
---

[herdr](https://github.com/ogulcancelik/herdr), kodlama ajanları için bir terminal çoklayıcısıdır. Claude Code'u birkaç herdr panelinde, her birini farklı bir ccam hesabıyla çalıştırıyorsanız, yardım olmadan iki şey ters gider. Kenar çubuğu her paneli `claude` olarak gösterir; bu yüzden bir panelin hangi hesabı kullandığını anlayamazsınız. Ayrıca herdr, Claude Code entegrasyonu kuruluyken yeniden başladığında her paneli düz bir `claude --resume <id>` ile açar. Bu komut hesabın klasörü yerine `~/.claude` klasörünü kullanır; bu yüzden konuşma bulunamaz ya da yanlış hesapla açılır.

`ccam-herdr` eklentisi ikisini de düzeltir. Her panelin hangi hesapla çalıştığını (kenar çubuğunda `claude · work` görünür) ve konuşmayı o hesapla yeniden açan komutu herdr programına bildirir.

## Kurulum

Bir programdan geri yükleme komutu kabul eden herdr 0.9.2 veya sonrası ile `ccam hook herdr` içeren bir ccam sürümü (0.20.0 veya sonrası) gerekir. En son ccam sürümünü almak için `ccam update` çalıştırın, ardından eklentiyi Claude Code içinde kurun:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Eklenti, `ccam hook herdr` komutunu çalıştıran `SessionStart` ve `Stop` hook'ları ekler; bu yüzden `ccam`, Claude Code'un gördüğü `PATH` içinde olmalıdır. Bir kez kurun: `default` grubunda olduğu gibi uzantıları bir grup üzerinden paylaşan bütün hesaplar eklentiyi yükler ve hangi hesapların yüklediğini `ccam ext` gösterir ([Claude Code eklentisi](/docs/install#claude-code-plugin)). Başka hiçbir şey değişmez: eklentiyi açmak için bir ayar yoktur ve bir herdr panelinde olmayan oturum etkilenmez.

## Oturumları panellerde başlatma

ccam'i bir herdr panelinde her zamanki gibi çalıştırın:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` komutu `work` hesabını başlatır. `ccam "$(ccam pick)"` komutu en çok payı kalan hesabı başlatır; böylece birbiri ardına açılan paneller hesaplarınıza dağılır ([Betikler için hesap seçme](/features/pick)). Birkaç saniye içinde herdr kenar çubuğunda panelin adı `claude` yerine `claude · work` olur; bu, ccam'in terminal başlığına yazdığı metinle aynıdır. Claude Code kapanınca herdr adı kaldırır.

## Geri yüklemenin geri getirdikleri

Bir tur bittikten sonra herdr panelin nasıl yeniden açılacağını bilir. herdr yeniden başladığında bu komutu panelin klasöründe, yani konuşmanın ait olduğu klasörde çalıştırır:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Konuşma `work` hesabıyla açılır ve oturum olduğu gibi geri gelir:

- **İzin modu ve efor.** Tur bittiğinde oturumun içinde bulunduğu mod (Shift+Tab ile değiştirdiğiniz mod dahil) ve oturumun efor düzeyi. `default` da yazılır; böylece hesabın `permissions.defaultMode` ayarı geri yüklenen oturuma başka bir mod vermez.
- **`--resume` ile geri gelmeyen başlatma seçenekleri.** Oturumu başlatırken verdiğiniz seçenekler: `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` ile araç ve sistem istemi seçenekleri gibi. İstem, `--worktree` ve bir konuşma seçen seçenekler dışarıda bırakılır. Paylaşılan MCP sunucuları için komutta seçenek gerekmez, çünkü `ccam run` onları yeniden ekler.
- **Bypass modu yalnızca oturum ona girebiliyorsa.** Oturum `bypassPermissions` modunda (`--dangerously-skip-permissions` veya `--permission-mode bypassPermissions`) ya da `--allow-dangerously-skip-permissions` ile başladıysa bypass geri gelir. Bunlar olmadan başlayan oturum, konuşma dosyası ne derse desin bypass olmadan geri yüklenir. ccam bunu hook'un girdisinden, ortam değişkenlerinden ya da konuşma dosyasından değil, Claude Code sürecinin kendi başlatma seçeneklerinden okur; çünkü oturumda çalışan bir komut bunları taklit edebilir ya da düzenleyebilir.
- **Windows'ta daha azı geri gelir.** Orada ccam başka bir sürecin başlatma seçeneklerini okuyamaz; bu yüzden komut izin modunu ve eforu taşır, ama hiçbir başlatma seçeneği taşımaz ve asla bypass içermez.

ccam komutu, başka bir hesaba geçişte (`relay`, `auto_switch`) kurduğu şekilde kurar; bu yüzden geri yükleme ile geçiş aynı seçenekleri aynı şekilde ele alır. Bir seçenek geri yükleme komutu için herdr sınırlarını aşarsa (sistem isteminde bir `'` ya da 64'ten fazla argüman), komut yalnızca modu ve eforu tutar.

## Sınırlar

- **İlk tur bitmeden önce.** Claude Code konuşma dosyasını ilk isteminizden sonra yazar ve var olmayan bir konuşma sürdürülemez. Bundan önce herdr yeniden başlarsa panel geri yüklenmez. Kenar çubuğundaki ad zaten görünür.
- **`/clear` komutundan hemen sonra.** Yeni oturumun henüz konuşma dosyası yoktur; bu yüzden herdr, sonraki tur bitene kadar `/clear` öncesindeki konuşmanın komutunu tutar. Arada yeniden başlatma eski konuşmayı açar.
- **Claude Code'un daha önce kapandığı bir panel.** Böyle bir panelde yeni oturum başlarken gönderilen kenar çubuğu adını herdr yok sayabilir. Ad, ilk tur bittikten sonra görünür.
- **`--resume` veya `--continue` ile açılan oturum.** ccam komutu başta gönderir, ama herdr Claude Code'u henüz fark etmemiş olabilir ve komutu reddeder. İlk turun sonu komutu yeniden gönderir. Ondan önce yeniden başlatma paneli geri yüklemez.
- **`claude -w` oturumları.** Claude Code konuşmayı worktree altında saklar, herdr ise geri yükleme komutunu panelin klasöründe çalıştırır; bu yüzden `--resume` konuşmayı bulamayabilir. `--worktree` seçeneği taşınmaz.
- **Eski herdr sürümü.** 0.9.2'den önce herdr, geri yükleme komutunu yok sayar.

Bunlar herdr 0.9.5 sürümünün belgelerine ve kaynak koduna dayanır. herdr raporları kabul etme biçimini değiştirebilir.

## Claude Code için herdr entegrasyonu

ccam ile `herdr integration install claude` komutuna gerek yoktur ve onu kurmamak daha iyidir. İkisi de bir paneli yeniden açardı; ccam'in komutu önce gelir. Ama ccam'in henüz bildirmediği bir panel, örneğin ilk turunun bitmesini hâlâ bekleyen bir panel, herdr programının kendi `claude --resume` komutuna düşer. Bu komut `~/.claude` ile açar, belki yanlış hesapla.

`herdr agent start --kind claude` komutu panelin kabuğuna `claude` yazar; bu yüzden ccam üzerinden geçmez: o panelin ccam'den gelen bir hesabı, kenar çubuğu adı ve geri yükleme komutu olmaz. Bunun yerine bir panel açın ve kabuğunda `ccam <name>` çalıştırın. Bir görevi bir panelde başka bir hesaba vermek için `ccam agent --pane` komutunu kullanın ([aşağıda](#agents-on-other-accounts-in-a-pane)).

## Bir panelde diğer hesaplarda çalışan ajanlar

Bir herdr panelindeki Claude Code oturumundan `ccam agent --pane "<task>"`, görevi sizin panelinizin yanında yeni bir panelde etkileşimli bir Claude Code olarak, hesaplarınızdan biriyle çalıştırır; oturumun kendi hesabı da buna dahildir. Kenar çubuğu paneli `claude · <account> · agent` diye adlandırır, ajanın izin istemlerini panelde yanıtlarsınız ve ajan sizi beklerken herdr bir bildirim gösterir. Bunun için yalnızca herdr ve ccam gerekir, `ccam-herdr` eklentisi gerekmez. ccam bu paneller için herdr programına geri yükleme komutu vermez: herdr yeniden başladıktan sonra `ccam agent --pane --resume <id>` konuşmayı sürdürür. Nasıl çalıştığı [herdr içinde](/features/agent#in-herdr) bölümünde anlatılır.

## ccam ne yapar

`ccam hook herdr`, bir oturumun başında ve her turun sonunda çalışır:

1. Bir herdr panelinde çalıştığını denetler (`HERDR_ENV=1`, `HERDR_PANE_ID` ve `HERDR_BIN_PATH` ayarlı). herdr dışında hiçbir şey okumadan durur.
2. Başında kimsenin olmadığı bir oturumda (`claude -p`, arka plan oturumları), `ccam agent` işlerinde (`ccam agent --pane` panelinin kenar çubuğu adını kendisi ayarlar), bir alt ajanın turunda ve ccam'in başlatmadığı bir oturumda durur.
3. Panelin adını herdr programına bildirir: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Konuşma dosyası varsa ve hesaba aitse, geri yükleme komutunu oturumun modundan, eforundan ve Claude Code sürecinin başlatma seçeneklerinden kurar ve bildirir: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

herdr ile yalnızca `herdr` programı üzerinden konuşur, her çağrıya 2 saniye tanır, her hatayı yok sayar ve hiçbir şey yazdırmaz; bu yüzden eksik ya da yavaş bir herdr hiçbir zaman hook hatası olarak görünmez. Yalnızca adı ve geri yükleme komutunu ayarlar. Ajan durumunu (working, idle, blocked) herdr yine ekrandan kendisi belirler. herdr Claude Code'un kapandığını görünce ikisini de bırakır. herdr aynı raporu hiçbir şeyi değiştirmeden yeniden kabul eder; bu yüzden her turda tekrarlamak zararsızdır ve reddedilen bir rapora bir şans daha böyle verilir.

## Sorunlar ve çözümleri

### Her oturum başında ve tur sonunda bir hook hatası görünüyor

Eklenti, kurulu ccam sürümünüzden yenidir; o sürüm `ccam hook herdr` komutunu henüz bilmez (`ccam hook --help` komutu sürümünüzdeki hook'ları gösterir). `ccam update` çalıştırın.

### Kenar çubuğu hâlâ `claude` gösteriyor

Panelde `echo $HERDR_ENV` komutunun `1` yazdırdığını, oturumu `ccam <name>` ile başlattığınızı (düz bir `claude` oturumu ccam'e ait değildir) ve hesabın eklentiyi yüklediğini denetleyin: `ccam ext` onu listeler. Claude Code'un daha önce kapandığı bir panelde ad, ilk tur bittiğinde görünür ([Sınırlar](#limits)).

### Yeniden başlatmadan sonra panel yanlış hesapla açıldı ya da hiç açılmadı

Konuşmanın henüz biten bir turu yoktu, ya da herdr 0.9.2'den eskidir, ya da herdr programının kendi Claude Code entegrasyonu ccam'in henüz bildirmediği bir paneli yeniden açtı ([yukarıda](#the-herdr-integration-for-claude-code)). Elle devam etmek için panelin klasöründe `ccam work --resume` çalıştırın.

### Geri yüklenen oturumda bir seçenek eksik

Komut, Claude Code sürecinin başlatıldığı seçenekleri taşır. Sonradan, örneğin `/add-dir` ile, verdiğiniz bir seçenek bunların arasında değildir. herdr kurallarını çiğneyen bir komut ([Geri yüklemenin geri getirdikleri](#what-a-restore-brings-back) bölümüne bakın) yalnızca modu ve eforu tutar.

## İlgili

- [Hesap değiştirme](/features/launch)
- [Diğer hesaplarda alt ajanlar: herdr içinde](/features/agent#in-herdr)
- [Betikler için hesap seçme](/features/pick)
- [Limit dolduğunda devam etme](/features/next)
- [ccam kurulumu](/docs/install)
