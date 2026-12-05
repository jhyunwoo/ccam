---
title: "Tek bilgisayarda birden fazla Claude Code hesabı"
description: "Birden fazla Claude Code hesabını CLAUDE_CONFIG_DIR ile yan yana çalıştırın: kabuk takma adlarıyla elle ya da ccam ile otomatik kurun, hesaplar arasında geçin."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Her hesaba kendi yapılandırma klasörünü verin. Claude Code hangi klasörü kullanacağını `CLAUDE_CONFIG_DIR` ortam değişkeninden okur. Her klasör kendi girişini, ayarlarını ve geçmişini tuttuğu için her hesapta giriş açık kalır ve hesapları aynı anda çalıştırabilirsiniz. Bunu bir kabuk takma adıyla (alias) elle kurabilir ya da işi ccam'e bırakabilirsiniz.

## Elle nasıl kurulur?

[Claude Code belgelerinin anlattığı](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) yöntem budur. Her ek hesap için `~/.bashrc` veya `~/.zshrc` dosyasına bir satır ekleyin:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Yeni bir terminal açıp `claude-work` komutunu çalıştırın. Klasör yeni olduğu için Claude Code giriş yapmanızı ister. Bundan sonra `claude` ilk hesabınızı, `claude-work` de ikincisini başlatır.

WSL kullanmadığınız Windows'ta aynı işi, profilinize (`notepad $PROFILE`) eklediğiniz bir PowerShell fonksiyonu görür:

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Takma ad yönteminde neler eksik kalır?

İki hesap için gayet iyi çalışır. Bilmeniz gerekenler:

- Her klasör boş başlar: ayar, `CLAUDE.md`, MCP sunucusu, ajan ya da beceri yoktur. Gerekenleri kopyalar veya bağlarsınız; kopyaları eşitlemek de size kalır.
- Takma adlar yalnızca etkileşimli kabuklarda tanımlıdır. Betikler, Makefile'lar ve diğer programlar onları görmez.
- MCP sunucuları girişle birlikte `.claude.json` dosyasında durur; bu yüzden klasörler arasında öylece bağlanamaz.
- Konuşmalar başladıkları hesapta kalır; bir konuşmaya başka bir hesapta devam edemezsiniz.
- Tüm hesapların kullanımını bir arada gösteren bir şey yoktur.

## Bunun yerine /login ile hesap değiştirebilir miyim?

Evet, yalnızca arada bir geçiş yapıyorsanız. Claude Code içinde `/login` yazdığınızda bulunduğunuz klasörün [hesabı değişir](https://code.claude.com/docs/en/quickstart). Aynı anda yalnızca bir hesapta giriş açık olur; bu yüzden her geçişte yeniden giriş yaparsınız ve iki hesabı yan yana çalıştıramazsınız. Ayrı klasörlerde bu iki sorun da yoktur.

## ccam ile nasıl kurulur?

ccam aynı fikri otomatikleştirir ve eksik parçaları tamamlar:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Artık `ccam personal` ve `ccam work` iki hesabı başlatır; iş hesabına verdiğiniz kısayol olan `ccwork` da öyle. Bunlar takma ad değil gerçek programlar olduğu için betiklerde de çalışır. Listeden hesap seçmek için tek başına `ccam` yazın; bir hesabı varsayılan yapmak için `ccam use work` çalıştırın.

Ayarlar, `CLAUDE.md`, MCP sunucuları ve uzantılar baştan paylaşılır. `ccam next --continue` bir konuşmaya diğer hesapta devam eder. Konuşma geçmişini paylaşmayı açarsanız iki hesap bir kopya üzerinde değil, aynı konuşma üzerinde çalışır. `ccam usage` tüm hesapların 5 saatlik ve haftalık kullanımını bir arada gösterir.

Zaten `~/.claude` kullanıyorsanız o hesabı yeniden eklemek yerine `ccam import` çalıştırın. Ayarlarını, MCP sunucularını ve uzantılarını paylaşılan `default` grubuna kopyalamak isterseniz `ccam migrate` çalıştırın.

## Hangi hesabın çalıştığını nasıl anlarım?

Claude Code içinde `/status`, giriş yaptığınız hesabı gösterir. ccam'de `ccam statusline install` komutunu bir kez çalıştırmanız yeter: durum satırı hesap adını ve kullanımını sürekli gösterir, örneğin `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Windows ve WSL'de de çalışır mı?

Claude Code [Windows'ta doğrudan ve WSL içinde](https://code.claude.com/docs/en/setup) çalışır. `CLAUDE_CONFIG_DIR` ikisinde de geçerlidir; bu yüzden WSL'siz Windows'ta yukarıdaki takma ad ya da PowerShell fonksiyonu yeterlidir. ccam de Windows'ta doğrudan çalışır: PowerShell'de `irm https://ccam.dev/install.ps1 | iex` ile, WSL içinde ise Linux komutuyla kurun. Kısayollar `ccwork.exe` olur ve `settings.json` gibi dosyaları paylaşmak için Geliştirici Modu gerekir ([ccam kurulumu](/docs/install)).

## Sorun giderme

**Claude Code her seferinde giriş yapmamı istiyor.** Yeni bir klasördeki ilk başlatma her zaman giriş ister. İstemeye devam ediyorsa girişin süresi dolmuş ya da giriş silinmiştir: `ccam login work` çalıştırın (veya takma adı bir kez başlatıp giriş yapın).

**Bir MCP sunucusu yalnızca bir hesapta görünüyor.** Bir oturumda `claude mcp add` ile eklenen sunucular o hesaba, `-s user` verilmediyse yalnızca o klasöre aittir. Böyle bir sunucuyu tüm hesaplara taşımak için `ccam mcp import work <server>` çalıştırın.

**Ayarlar hesaplar arasında farklı.** `ccam share work`, hesabın neleri hangi grup üzerinden paylaştığını yazdırır. `ccam group join default work` önce neyin değişeceğini gösterir, ardından hesap da `default` grubunun paylaştığı her şeyi paylaşmaya başlar. `ccam doctor --fix` bozuk bağlantıları onarır ve değiştirdiği her dosyanın yedeğini tutar.

**İki hesap aynı konuşmayı açıyor.** Aynı konuşma üzerinde iki hesapla aynı anda çalışmaktan kaçının. Bunu denediğinizde ccam sizi uyarır.

## Hangisini seçmeliyim?

İki hesabınız varsa ve hiçbir şeyi paylaşmayacaksanız takma ad yeterlidir. Paylaşılan ayarlar ve MCP sunucuları, daha fazla hesap, kullanımı bir bakışta görmek ya da konuşmalara devam etmek istiyorsanız ccam sizi bu takip işinden kurtarır. [Takma adlarla karşılaştırma](/compare/aliases) farkları yan yana listeler; [ccam ve diğer hesap değiştirme araçları](/compare/account-switchers) ise tek bir girişi değiştiren araçları ele alır.

Birden fazla hesap kullanıp kullanamayacağınız, her hesabın tabi olduğu koşullara bağlıdır. Başlamadan önce bu koşulları okuyun.

**Team ve Enterprise koltukları.** Otomatik hesap seçimi (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, kontrol panelindeki `n` tuşu ve açtığınızda [`auto_switch`](/features/auto-switch)) aynı Claude Team veya Enterprise kuruluşunun koltukları arasında da geçiş yapar; bu da Anthropic'in koşullarını ihlal edebilir. Buna güvenmeden önce [SSS'yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) okuyun, kuruluşunuza ve Anthropic'e danışın.
