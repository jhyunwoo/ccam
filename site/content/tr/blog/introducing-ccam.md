---
title: "ccam ile tanışın"
description: "ccam'in neden yazıldığı, birden fazla Claude Code hesabı olanlar için ne yaptığı ve siz çalışırken nasıl aradan çekildiği."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam, aynı bilgisayarda birden fazla Claude Code hesabı kullananlar için yazılmış küçük bir komut satırı aracıdır. Bunlar bir kişisel ve bir iş hesabı olabileceği gibi, uzun bir proje için açılmış birkaç hesap da olabilir.

## Sorun

Claude Code, [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir) sayesinde birden fazla hesabı destekler: her hesaba bir klasör. Ama pratikte her klasör bir adadır. Ayarları, `CLAUDE.md` dosyasını, MCP sunucularını, ajanları ve becerileri her klasörde yeniden kurmanız ve elle eşitlemeniz gerekir. Konuşmalar başladıkları yerde kalır. Bir hesabın kullanım limitine ulaştığını da ancak deneyince öğrenirsiniz.

## ccam ne yapar

- `ccam add` klasörü oluşturur, girişi başlatır ve isterseniz hesaba `ccwork` gibi, adını kendiniz koyduğunuz bir kısayol verir.
- `ccam work` ve `ccwork`, Claude Code'u o hesapla başlatır ve bütün argümanları olduğu gibi iletir.
- MCP sunucuları, ayarlar, `CLAUDE.md` ve uzantılar bağlantılarla, öğe öğe ve hesap hesap paylaşılır. Girişler asla paylaşılmaz.
- `ccam usage` bütün hesapların 5 saatlik ve haftalık kullanımını gösterir; `ccam next --continue` konuşmayı sıradaki hesapta kaldığı yerden sürdürür.

## Aradan çekilmek

Her oturumdan önce çalıştırdığınız bir aracın, fark edeceğiniz kadar bir yükü olmamalı. ccam tek bir yapılandırma dosyası okur, paylaşılan bağlantıların her birini bir ya da iki sistem çağrısıyla denetler ve ardından yerini `claude` programına bırakır. Başlatmaya yaklaşık 4 milisaniye ekler ve varsayılan olarak siz çalışırken arka planda kalmaz.

Dosyalarınıza da özen gösterir. Paylaşımdaki her değişiklik, başlamadan önce bir plan yazdırır ve orijinalleri bir yedek klasöründe saklar. `ccam doctor` bağlantıları, izinleri ve girişleri denetler; güvenle onarabildiklerini onarır.

## Deneyin

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

[İlk kurulum](/docs/quick-start) iki hesap eklemeyi adım adım gösterir; [Tek bilgisayarda birden fazla Claude Code hesabı](/guides/multiple-claude-code-accounts) kılavuzu da yaklaşımı ccam ile ve ccam olmadan anlatır.

ccam açık kaynaklıdır ve resmi değildir: Anthropic ile bağlantılı değildir, Anthropic'in onayını da almamıştır. Birden fazla hesap kullanıp kullanamayacağınız, her hesabın tabi olduğu koşullara bağlıdır. Geri bildirimlerinizi ve çevirilerinizi [GitHub](https://github.com/jhyunwoo/ccam) üzerinden bekliyoruz.
