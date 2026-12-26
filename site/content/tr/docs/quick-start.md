---
title: "İlk kurulum"
metaTitle: "İlk kurulum: Claude Code hesabı ekleme ve değiştirme"
description: "ccam'i baştan kurun: Claude Code hesaplarınızı ekleyin, ayarlarınızı taşıyın, her birine ccwork gibi bir kısayol verin, eklentiyi açın ve kullanımı izleyin."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Bu sayfa sizi yeni bir kurulumdan, aralarında tek kelimeyle geçiş yapabileceğiniz hesaplara kadar götürür. Önce [ccam'i kurun](/docs/install); ccam'in çalışması için Claude Code gerekir. Claude Code'u zaten kullanıyorsanız başlamadan önce bu sayfanın sonundaki [Zaten ~/.claude kullanıyor musunuz?](#already-using-claude) bölümünü okuyun.

## 1. İlk hesabınızı ekleyin

```sh
ccam add
```

Sihirbaz `personal` veya `work` gibi bir ad ister, hesabın diğer hesaplarınızla hangi öğeleri paylaşacağını ve bir kısayol komutu oluşturulup oluşturulmayacağını sorar (3. adıma bakın). Ardından `claude auth login` komutunu çalıştırır ve giriş yapmanız için tarayıcı açılır. Uzak bir makinede tarayıcınız, yüklenmeyen bir `http://localhost:…/callback` sayfasında kalabilir; bu adresi terminale yapıştırdığınızda girişi ccam tamamlar. Giriş bitince şunu görürsünüz:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Mevcut ayarlarınızı taşıyın

Claude Code'u daha önce kullandıysanız ayarlarınız, `CLAUDE.md` dosyanız ve uzantılarınız `~/.claude` içinde, MCP sunucularınız ise `~/.claude.json` içindedir. İlk hesaptan sonra sihirbaz, her hesabın bunları alması için hepsini paylaşılan `default` grubuna kopyalamayı önerir. Hayır dediyseniz ya da hesabı sihirbaz olmadan eklediyseniz komutu kendiniz çalıştırın:

```sh
ccam migrate
```

Her iki durumda da ccam neyi kopyalayacağını gösterir ve önce onayınızı ister. `~/.claude` klasörünü yalnızca okur, girişleri asla kopyalamaz ve `--history` eklemediğiniz sürece konuşma geçmişini dışarıda bırakır. Ayrıntılar için [mevcut bir kurulumu kopyalama](/features/share#copy-an-existing-setup) bölümüne bakın.

## 3. İkinci hesabı ekleyin

```sh
ccam add work
```

Adı komut satırında verdiğiniz için sihirbaz adı sormaz ve hesabın katılacağı grupları `default` işaretli olarak gösterir. Bu kez hesaba `ccwork` gibi kendine ait bir kısayol komutu verin; böylece hesabı tek kelimeyle başlatabilirsiniz. Gruplardan sonra sihirbaz şunu sorar:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

`y` tuşuna basıp bir ad yazın ya da önerilen adı kullanmak için doğrudan Enter'a basın:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Ardından tarayıcıda diğer hesabınızla giriş yapın. ccam hesabı ve kısayolunu onaylar:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Hesap değiştirin

`ccam work`, Claude Code'u work hesabıyla başlatır. Kısayol sorusunu atladıysanız kısayolu istediğiniz zaman ekleyebilirsiniz:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Artık bu komutların her biri Claude Code'u work hesabıyla başlatır (`2`, hesabın `ccam list` çıktısındaki numarasıdır):

```sh
ccwork
ccam work
ccam 2
```

Tek başına `ccam` çalıştırdığınızda [kontrol paneli](/features/dashboard) açılır: ok tuşlarıyla ya da numarasını yazarak bir hesabın üzerine gelin ve Enter'a basın. Bir hesabı başlatmanın tüm yollarını [Hesap değiştirme](/features/launch) sayfasında bulabilirsiniz.

Kısayoldan ya da hesap adından sonra yazdığınız her şey Claude Code'a olduğu gibi iletilir; böylece bildiğiniz seçenekleri kullanmaya devam edersiniz:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Eklentiyi ve durum satırını açın

Kullanım limitleriyle başa çıkmayı kolaylaştıran iki adım daha var. Önce Claude Code içinde ccam eklentisini kurun:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Eklenti, bir oturum kullanım limitinde durduğunda size haber verir ve ccam o hesabı çok erken yeniden seçmesin diye limiti kaydeder. Ayrıca `/ccam:switch` komutunu ekler; Claude da eklenti sayesinde bir görevin parçalarını `ccam agent` ile diğer hesaplarınıza verebilir. Bir kez kurmanız yeterlidir: `default` grubu uzantıları ve `settings.json` dosyasını paylaştığı için gruptaki her hesap eklentiyi alır. Eklentiyi hangi hesapların yüklediğini `ccam ext` gösterir. [Beceriler ve eklentiler](/docs/skills) sayfası her becerinin ve komutun ne işe yaradığını anlatır.

Ardından hesap adını ve kullanımını Claude Code'un durum satırına ekleyin:

```sh
ccam statusline install
```

Durum satırında artık örneğin `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` yazar (her limit için bir çubuk ve sıfırlanmaya kalan süre); böylece limit sizi hazırlıksız yakalamaz.

## 6. Neyin paylaşılacağını seçin

Varsayılan olarak MCP sunucuları, `settings.json`, genel `CLAUDE.md` ve uzantılar (ajanlar, komutlar, beceriler ve eklentiler) `default` grubu üzerinden hesaplar arasında paylaşılır. Konuşma geçmişi paylaşılmaz. Konuşmalara başka hesaplarda devam etmek istiyorsanız geçmişi de gruba ekleyin:

```sh
ccam group set default --add history
```

ccam, bir şeyi değiştirmeden önce her hesap için neleri taşıyacağını gösterir. Ayrıntılar için [hesaplar arasında paylaşım](/features/share) sayfasına bakın.

## 7. Kullanımı izleyin, limit dolunca devam edin

```sh
ccam usage
ccam next --continue
```

`ccam usage`, tüm hesapların 5 saatlik ve haftalık kullanımını gösterir ([Tüm hesapların kullanımı](/features/usage)). Bir hesap limitine ulaştığında `ccam next --continue` aynı konuşmayı sıradaki hesapta açar; Claude Code içinden aynı işi `/ccam:switch` yapar ([Limit dolduğunda devam etme](/features/next)). Linux ve macOS'ta bu geçişi [otomatik hesap değiştirme](/features/auto-switch) sizin yerinize yapabilir. Uzun bir görevde Claude, işin bir kısmını [`ccam agent`](/features/agent) ile diğer hesaplarınıza da verebilir.

## Zaten ~/.claude kullanıyor musunuz?

Yeniden giriş yapmak yerine bu klasörü kaydedin:

```sh
ccam import
```

Klasör olduğu yerde kalır ve düz `claude` eskisi gibi çalışmaya devam eder.
