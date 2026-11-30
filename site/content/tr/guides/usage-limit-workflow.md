---
title: "Claude Code kullanım limitine ulaştığında ne yapmalı"
description: "Sıfırlanmayı bekleyin ya da aynı konuşmaya hemen başka bir Claude Code hesabında devam edin. 5 saatlik ve haftalık limitlerin işleyişi, adım adım."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Bir hesap kullanım limitine (çoğu zaman rate limit diye de anılır) ulaştığında iki seçeneğiniz vardır: limitin sıfırlanmasını beklemek ya da aynı konuşmaya hemen başka bir hesabınızda devam etmek. ccam ile ikincisi için tek bir komut yeter: `ccam next --auto --continue`.

## Claude Code'un hangi limitleri var?

Pro ve Max planlarında Claude Code'un [5 saatlik bir oturum limiti ve bir haftalık limiti](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan) vardır. İkisi de web'deki ve uygulamalardaki Claude ile ortaktır ve her kullanım ikisinden aynı anda düşülür. Biri dolduğunda Claude Code "You've hit your session limit · resets 3:45pm" gibi [bir ileti gösterir](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit). Limitler bütün modelleri kapsadığı için model değiştirmek işe yaramaz.

## Seçenek 1: sıfırlanmayı bekleyin

Tek hesabınız varsa bekleyin. Claude Code'un yeni sürümleri [açık oturumda bekler](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) ve limit sıfırlanınca göreve kendiliğinden devam eder. Claude Code içindeki `/usage`, planınızın limitlerinden ne kadarını kullandığınızı gösterir.

## Seçenek 2: hemen başka bir hesapta devam edin

İkinci bir hesabınız varsa aynı konuşmaya hemen devam edebilirsiniz. Kurulumu bir kez yapmanız yeter:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Artık siz çalışırken durum satırı hesabı ve 5 saatlik kullanımını gösterir; böylece limit sizi hazırlıksız yakalamaz.

Limite ulaşınca Claude Code'dan çıkın (`/exit`), ardından şunu çalıştırın:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

Konuşmayı en çok payı kalan hesapta açın:

```sh
ccam next --auto --continue
```

Claude Code `work` hesabıyla, bu klasördeki en son konuşmayla ve o ana kadar söylenen her şeyle başlar. Geçmiş paylaşılıyorsa (yukarıdaki `ccam group set default --add history`) iki hesap aynı konuşma üzerinde çalışır. Paylaşılmıyorsa Claude Code konuşmayı `work` hesabına kopyalar ve ccam ilk yanıtın kaç tokenı yeniden okuması gerektiğini söyler.

Claude Code'da [ccam eklentisi](/docs/install#claude-code-plugin) kuruluysa limitte duran oturum bir bildirim gösterir ve dolan pencereyi kaydeder; böylece `ccam next --auto` o hesabı sıfırlanmadan yeniden seçmez. `/ccam:switch` (veya `/ccam:switch work`) konuşmayı not eder ve `ccam next --continue` tam olarak o konuşmaya devam eder.

**Team ve Enterprise koltukları.** Otomatik hesap seçimi (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kontrol panelindeki `n` tuşu ve açtığınızda [`auto_switch`](/features/auto-switch)) aynı Claude Team veya Enterprise kuruluşunun koltukları arasında da geçiş yapar; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.

## ccam hesapları otomatik olarak değiştirir mi?

Yalnızca siz açarsanız.

- Varsayılan olarak ccam oturum boyunca çalışmaz: Claude Code'u başlatır ve yerini ona bırakır; ne zaman geçiş yapacağınıza siz karar verirsiniz. `ccam next --auto` en çok payı kalan hesabı seçer ve seçimini tek bir Team veya Enterprise kuruluşunun içinde ya da kişisel planlar arasında yapar ([ccam nasıl seçer](/docs/account-selection#choosing-by-usage)).
- `config.toml` içinde `relay = true` varsa ccam bunun yerine oturumun yanında çalışmayı sürdürür. Böylece `/ccam:switch`, oturumun seçeneklerini, izin modunu, efor düzeyini ve ajanını koruyarak konuşmaya kendiliğinden devam eder. Konuşmayı başka bir kuruluşun hesabına taşımadan önce ccam size sorar.
- `auto_switch = true` ile (Linux ve macOS; deneysel) geçişi de ccam kendisi yapar: Claude Code oturumu limitte durdurduğunda ve aynı türden başka bir hesapta pay kaldığında ccam oturumu sonlandırır ve konuşmaya o hesapta devam eder ([koşullar ve maliyetler](/features/auto-switch)).

Bazı araçlar ise çalışan oturumun girişini değiştirir; farkı [ccam ve diğer hesap değiştirme araçları](/compare/account-switchers) sayfası anlatır.

## Dikkat edilecek noktalar

- `ccam next --continue` komutunu çalıştığınız klasörde çalıştırın; konuşmalar her proje klasörü için ayrı saklanır.
- Aynı konuşmada iki hesabı aynı anda çalıştırmaktan kaçının. Denerseniz ccam sizi uyarır.
- Geçmiş paylaşılmıyorsa konuşma diğer hesaba kopyalanır ve iki kopya ayrı yollarda ilerler; `/rewind` komutunun kodu geri yüklerken kullandığı kontrol noktaları ilk hesapta kalır.
- O hesap konuşmayı henüz önbelleğe almadığı için yeni hesaptaki ilk ileti limitin normalden büyük bir kısmını harcayabilir. `ccam next --continue --brief` ise yeni hesabı konuşmanın kısa bir özetiyle başlatır.
- Hesaplar arasında bu şekilde geçiş yapıp yapamayacağınız, her hesabın tabi olduğu koşullara bağlıdır.

Bütün seçenekler için [Tüm hesapların kullanımı](/features/usage) ve [Limit dolduğunda devam etme](/features/next) sayfalarına bakın.
