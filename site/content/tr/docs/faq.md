---
title: "Sık sorulan sorular"
metaTitle: "ccam SSS: birden fazla Claude Code hesabı"
description: "ccam, Claude Code hesapları, kullanım limitleri, paylaşım, gizlilik ve desteklenen sistemler hakkında sık sorulan soruların yanıtları."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## ccam resmi bir Anthropic aracı mı?

Hayır. ccam resmi olmayan, açık kaynaklı bir projedir; Anthropic ile bağlantılı değildir, Anthropic'in onayını da almamıştır. Birden fazla hesabı yan yana çalıştırmak için [Claude Code'un belgelediği](https://code.claude.com/docs/en/env-vars) `CLAUDE_CONFIG_DIR` ayarını kullanır.

## Birden fazla Claude Code hesabı kullanmama izin var mı?

Bu, her hesabın koşullarına, iş hesaplarında da kuruluşunuzun politikasına bağlıdır. Anthropic'in Pro ve Max için [Tüketici Koşulları](https://www.anthropic.com/legal/consumer-terms), Team ve Enterprise için [Ticari Koşulları](https://www.anthropic.com/legal/commercial-terms) ve hepsi için [Kullanım Politikası](https://www.anthropic.com/legal/aup) geçerlidir. Birden fazla hesap kullanmadan önce bunları okuyun. ccam bir hesabın limitlerini yükseltmez, birleştirmez ya da gizlemez; her hesap yine kendi limitinde durur. İşinizi başka bir hesabınıza siz istediğinizde taşır; [`auto_switch`](/features/auto-switch) ayarını açtıysanız (Linux ve macOS) bir limitte kendiliğinden de taşır. Bunun hesaplarınız için izinli olup olmadığını kullanmadan önce kontrol edin; karar sizindir.

**Team ve Enterprise koltukları.** Otomatik hesap seçimi (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), kontrol panelindeki `n` tuşu ve açtığınızda [`auto_switch`](/features/auto-switch)) aynı Claude Team veya Enterprise kuruluşunun koltukları arasında da geçiş yapar. Anthropic'in yardım merkezinde şöyle yazar: "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (Team planındaki her koltuk adı belli tek bir kişiye atanır ve onu yalnızca o kişi kullanabilir) ve "Users can't route their work through another user's account to use that user's remaining usage" (kullanıcılar, başka bir kullanıcının kalan kullanımından yararlanmak için işlerini o kullanıcının hesabı üzerinden yürütemez) ([Team planları](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); [Enterprise planları](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0) için de aynısı geçerlidir). Bu yüzden otomatik seçimi koltuklar arasında kullanırsanız Anthropic'in koşullarını ihlal etmiş olabilirsiniz. Koltuklarda kullanıp kullanmayacağınıza siz karar verirsiniz: buna güvenmeden önce kuruluşunuza ve Anthropic'e danışın. Kişisel planlar (Pro, Max) için yukarıdaki paragraf geçerlidir.

## ccam kullanım limitlerini atlatır mı?

Hiçbir hesabın kendi limitini aşmaz: her hesap limitlerini korur ve onlara ulaşınca durur; ccam bu limitleri yükseltmez, birleştirmez ya da gizlemez. ccam limitleri gösterir; bir hesabın kullanımı bittiğinde de başka bir hesabınızda devam edebilirsiniz. `auto_switch` açıksa bu geçişi ccam kendisi yapar (bir sonraki soruya bakın). Aynı Team veya Enterprise kuruluşunun koltukları arasında başka bir koltukta devam ettiğinizde o koltuğun kalan kullanımını harcarsınız; Anthropic'in yardım merkezi ise bunu başka bir kullanıcının koltuğu için yasaklar (yukarıdaki Team ve Enterprise koltukları bölümüne bakın).

## Bir oturum limitine ulaştığında ccam hesabı kendiliğinden değiştirebilir mi?

Yalnızca siz açarsanız. `~/.config/ccam/config.toml` dosyasının en üstünde `auto_switch = true` varsa (Linux ve macOS; varsayılan olarak kapalı ve deneysel), Claude Code etkileşimli bir oturumu (ccam'in başlattığı bir oturumu) 5 saatlik, haftalık, Opus, Sonnet veya Fable limitinde durdurduğunda ccam oturumu sonlandırır. Konuşma, payı kalan başka bir hesabınızla sürer: aynı Team veya Enterprise kuruluşunun başka bir koltuğuyla ya da başka bir kişisel planla (Pro, Max). ccam şunları asla yapmaz: limitten önce hesap değiştirmek, kullanımınızı arka planda izlemek, işi bir Team veya Enterprise kuruluşunun dışına ya da içine taşımak.

Koltuklarda işinizi bir koltuktan diğerine taşır; bu da Anthropic'in koşullarını ihlal edebilir (yukarıdaki Team ve Enterprise koltukları bölümüne bakın). Kişisel planlar için Anthropic'in koşulları bu konuyu açıkça ele almaz: Tüketici Koşulları, Anthropic açıkça izin vermedikçe Hizmetlere "through automated or non-human means" (otomatik veya insan dışı yollarla) erişmeyi yasaklar; bir taşıma ise sizin adınıza bir mesaj gönderir. Ayarı açıp açmamak sizin kararınızdır.

Bütün koşulları ve bir taşımanın bedelini [`auto_switch`](/features/auto-switch) sayfası listeler.

## Tek bilgisayarda iki Claude Code hesabını nasıl kullanırım?

`CLAUDE_CONFIG_DIR` ile her hesaba kendi yapılandırma klasörünü verin. ccam bunu sizin yerinize yapar: her hesap için `ccam add` çalıştırın, sonra hesapları `ccam personal` ve `ccam work` ile ya da `ccwork` gibi adını kendiniz koyduğunuz kısayollarla başlatın. [İlk kurulum](/docs/quick-start) sayfası bunu adım adım anlatır; [kılavuz](/guides/multiple-claude-code-accounts) ise işin elle nasıl yapıldığını da gösterir.

## Bir konuşmaya başka bir hesapta nasıl devam ederim?

Klasörde `ccam next --continue` çalıştırın: komut klasörün son konuşmasını sıradaki hesaba taşır (en çok payı kalan hesap için `--auto` ekleyin). Claude Code'da [ccam eklentisinin](/docs/install#claude-code-plugin) `/ccam:switch` komutu aynı işi içinde bulunduğunuz oturum için yapar. İki hesap konuşma geçmişini paylaşıyorsa (`ccam group set default --add history` ya da yalnızca ikisini içeren bir grupla: `ccam group add pair --items history --members work,side`) yeni hesap tam da o konuşmayı açar; paylaşmıyorsa Claude Code konuşmayı yeni hesabın geçmişine kopyalar. Yeni hesabı konuşmanın tamamıyla değil, kısa bir özetle başlatmak için `--brief` ekleyin. Bütün seçenekler [Limit dolduğunda devam etme](/features/next) sayfasındadır.

## ccam giriş bilgilerimi görür ya da bir yere gönderir mi?

ccam, Claude girişinizi hesaplar arasında asla paylaşmaz ya da kopyalamaz; MCP sunucularının girişlerini de kopyalamaz. Bir hesabın erişim tokenını yalnızca o hesabın kullanımını Anthropic'in kullanım uç noktasına sormak için okur. Bunu `ccam usage`, kontrol paneli, `ccam doctor` ve otomatik seçim (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback` ve bir oturum limitine ulaştığında `auto_switch`) için yapar. Süresi dolmuş bir tokenı yalnızca kontrol panelinde ve `ccam usage --refresh` ile yeniler; macOS Anahtar Zinciri'ndeki bir girişi ise Claude Code'a yenilettirir. `usage_source = "claude"` ayarında hiçbir yere token göndermez; kayıtlı girişi (dosyayı ya da macOS Anahtar Zinciri kaydını) yalnızca hâlâ geçerli olup olmadığını anlamak için okur. `ccam ext` ve `ccam doctor`, bir hesabın MCP girişlerinin yalnızca adlarını okur, tokenlarını asla okumaz. ccam'de telemetri yoktur. Bu sorguların dışında kendiliğinden yaptığı tek istek, kontrol panelinin GitHub'da daha yeni bir ccam sürümü olup olmadığına bakmasıdır; bu istek de sizinle ya da hesaplarınızla ilgili hiçbir bilgi taşımaz.

## Uzak bir sunucuda nasıl giriş yaparım?

SSH oturumunda her zamanki gibi `ccam add` veya `ccam login <name>` çalıştırın. Claude Code girişin tamamlanmasını sunucuda beklediği için bilgisayarınızdaki tarayıcı, açılmayan bir `http://localhost:<port>/callback?code=…` sayfasında kalır. Bu adresi tarayıcıdan kopyalayıp terminale yapıştırın: ccam adresi sunucudaki Claude Code'a iletir, Claude Code da girişi tamamlar. Adreste tek kullanımlık bir kod vardır; kimseyle paylaşmayın.

## Hesaplarım nerede saklanır?

Her hesap için bir klasör olmak üzere `~/.local/share/ccam/profiles/<name>/` altında. macOS'ta Claude Code girişin kendisini Anahtar Zinciri'nde, bu klasörden türetilen bir adla saklar; bu yüzden `ccam rename` orada klasörün eski adını korur.

## Mevcut ~/.claude klasörüme ne olur?

`ccam import` ya da `ccam migrate` çalıştırmadığınız sürece hiçbir şey. İçe aktarma klasörü olduğu yerde kaydeder; böylece düz `claude` ile `ccam <name>` aynı hesabı ve ayarları kullanmayı sürdürür. `ccam migrate` ise klasörün ayarlarını, `CLAUDE.md` dosyasını, uzantılarını ve MCP sunucularını paylaşılan `default` grubuna kopyalar; klasörü yalnızca okur.

## ccam hangi sistemleri destekler?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine ve diğerleri), macOS ve Windows 10 ile 11 (doğrudan ya da WSL içinde). Windows'ta `settings.json` gibi dosyaları paylaşmak için Geliştirici Modu gerekir. Paylaşılan klasörler Geliştirici Modu olmadan da çalışır; bu durumda ilk `ccam add`, `default` grubunu yalnızca MCP sunucuları ve uzantılarla oluşturur ([Windows'ta paylaşım](/features/share#on-windows)).

## Bir MCP sunucusu neden yalnızca bir hesapta görünüyor?

Bir oturumun içinde `claude mcp add` ile eklenen sunucular yalnızca o hesap için, `-s user` verilmediyse de yalnızca geçerli klasör için saklanır. Hesabı bir sonraki başlatışınızda ccam bunu size bildirir; `ccam mcp list` ve `ccam ext` de bu sunucuları gösterir. Sunucuyu `ccam mcp import <account> <server>` ile paylaşılan gruba taşıyın.

## ccam, Claude Code'u yavaşlatır mı?

Claude Code'u ccam üzerinden başlattığınızda yaklaşık 4 milisaniye eklenir; bu süre bir dizüstü bilgisayarda `scripts/perf-check.sh` ile ölçüldü. ccam küçük bir dosya okur, paylaşılan bağlantıları denetler ve ardından yerini `claude` programına bırakır; bu yüzden varsayılan olarak siz çalışırken ortada bir ccam süreci kalmaz. Windows'ta bir süreç kendini başka bir programla değiştiremediği için ccam orada Claude Code'u başlatır ve başka hiçbir şey yapmadan onu bekler. `relay` veya `auto_switch` açıksa ccam, konuşmayı başka bir hesapta sürdürebilmek için her etkileşimli oturumun yanında aynı şekilde çalışmayı sürdürür.

## ccam'i nasıl güncellerim?

`ccam update` çalıştırın. Komut en son sürümü indirir, sağlama toplamını denetler ve `ccam` dosyasını yenisiyle değiştirir; `ccam update --check` ise yalnızca daha yeni bir sürüm olup olmadığını söyler. Yeni bir sürüm çıktığında kontrol paneli de bunu bildirir; `U` tuşuna basarsanız ccam önce sorar, sonra sürümü kurar. ccam asla kendiliğinden güncellenmez. `.deb` paketini kurduysanız bunun yerine yeni `.deb` dosyasını apt ile kurun. Ayrıntılar için [Güncelleme](/docs/install#update) bölümüne bakın.

## ccam'i nasıl kaldırırım?

`ccam uninstall` çalıştırın. Komut önce nelerin silineceğini listeler ve onayınızı ister; ardından her hesabı (önce çıkış yaparak), kısayol komutlarını, `~/.config/ccam`, `~/.local/share/ccam` ve `~/.local/state/ccam` klasörlerini ve `ccam` komutunu kaldırır. İçe aktarılmış bir `~/.claude` yerinde kalır ve gruplarında paylaştıklarının bir kopyasını kendinde tutar. Ayrıntılar için [Kaldırma](/docs/install#uninstall) bölümüne bakın.
