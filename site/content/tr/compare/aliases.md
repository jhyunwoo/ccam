---
title: "ccam ile kabuk takma adlarının karşılaştırması"
description: "Birden fazla Claude Code hesabı çalıştırmak için CLAUDE_CONFIG_DIR ile tanımlanan kabuk takma adlarını ve ccam'i özellik özellik karşılaştırır."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Birden fazla Claude Code hesabı çalıştırmanın en basit yolu, her hesap için bir kabuk takma adı (alias) tanımlamaktır. ccam da özünde aynı şeyi yapar; üstüne paylaşım, hesap değiştirme ve kullanım takibi ekler.

## Takma adlarla kurulum

Her ek hesap için `~/.bashrc` veya `~/.zshrc` dosyasına bir satır ekleyin, yeni bir terminal açın ve giriş yapmak için takma adı bir kez çalıştırın:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

`claude` ilk hesabınız olarak kalır, `claude-work` ise ikinci hesabı başlatır. [Claude Code belgelerinin anlattığı](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) yöntem budur.

## ccam ile kurulum

ccam'i kurun ve hesabı ekleyin. Bu örnekte hesaba kendi kısayol komutu da verilir:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

`ccam work` ve `ccwork` hesabı başlatır; ikisi betiklerde de çalışır.

## Yan yana

| | Kabuk takma adı | ccam |
| --- | --- | --- |
| Ayrı girişler | Evet | Evet |
| Hesap başına kurulum | `~/.bashrc` dosyasını düzenleyip giriş yapmak | `ccam add` |
| Betiklerde ve diğer programlarda çalışma | Hayır, takma adlar yalnızca kabukta geçerlidir | Evet, `ccam work` ve `ccwork` gibi kısayollar gerçek komutlardır |
| Paylaşılan ayarlar, `CLAUDE.md`, uzantılar | Elle kopyalanır ya da bağlanır | Evet; öğe öğe seçilir, yedek alınır |
| Paylaşılan MCP sunucuları | Elle, her hesapta ayrı ayrı | Bir kez `ccam mcp add` |
| Konuşmaya başka hesapta devam etme | Hayır | `ccam next --continue` |
| Tüm hesapların kullanımı | Hayır | `ccam usage` |
| En çok payı kalan hesabı seçme | Hayır | `ccam next --auto` |
| Limitte bir `-p` işini başka hesapla yeniden çalıştırma | Hayır | `ccam --fallback` |
| Her proje klasörü için ayrı hesap | Hayır | `ccam folder` |
| Durum satırında hesap adı | Hayır | `ccam statusline install` |
| Bozuk bağlantıları onarma | Elle | `ccam doctor --fix` |
| Ek yazılım | Yok | Tek bir statik ikili dosya |

İki hesabınız varsa ve aralarında hiçbir şeyin paylaşılmasını istemiyorsanız takma adları seçin. Hesapların tek bir kurulum gibi çalışmasını istiyorsanız ccam'i seçin. Takma adlarla başlayıp sonradan ccam'e geçebilirsiniz: `ccam import`, var olan `~/.claude-*` klasörlerini yerlerinden oynatmadan kaydeder.

[Tek bilgisayarda birden fazla Claude Code hesabı](/guides/multiple-claude-code-accounts) kılavuzu iki yaklaşımı da adım adım anlatır; [ccam ve diğer hesap değiştirme araçları](/compare/account-switchers) ise ccam'i tek bir girişi değiştiren araçlarla karşılaştırır.
