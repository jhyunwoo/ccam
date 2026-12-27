---
title: "API anahtarlı hesaplar"
description: "ccam add --api, Anthropic API'si ya da bir ağ geçidi için API anahtarlı hesap ekler; anahtar her başlatmada bir değişkenden veya komuttan okunur, saklanmaz."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API anahtarlı bir hesap, Claude Code'u Claude abonelik girişiyle değil, bir API anahtarıyla başlatır. Anahtar Anthropic API'si için olabileceği gibi, aynı Messages biçimini destekleyen başka bir uç nokta için de olabilir; örneğin bir LiteLLM ya da OpenRouter ağ geçidi. ccam anahtarı saklamaz. Hesap her başladığında anahtarı bir ortam değişkeninden ya da parola yöneticisi gibi bir komuttan okur ve yalnızca o Claude Code sürecine verir.

## Kullanım

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

API anahtarlı hesap da diğer hesaplar gibi gruplara katılır (varsayılan olarak ayarları, `CLAUDE.md` dosyasını, uzantıları ve MCP sunucularını paylaşan `default` grubuna); kısayollarla, `ccam folder` ve `ccam ext` ile de çalışır.

## Seçenekler

| Seçenek | Ne yapar | Varsayılan |
| --- | --- | --- |
| `--api` | Giriş yapmak yerine API anahtarlı bir hesap ekler | kapalı |
| `--key-from env:NAME` | Anahtarı `NAME` ortam değişkeninden okur | |
| `--key-from command:COMMAND` | `COMMAND` komutunu çalıştırır (`sh -c` ile; Windows'ta tırnaklar korunarak, `cmd /d /s /c "…"` içine yazılmış gibi) ve komutun yazdırdığı ilk satırı kullanır | |
| `--base-url <url>` | Uç nokta (`ANTHROPIC_BASE_URL`) | Anthropic API'si |
| `--auth api-key\|bearer` | Anahtarı `ANTHROPIC_API_KEY` (`x-api-key`) ya da `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`; ağ geçitleri genellikle bunu ister) olarak gönderir | `api-key` |
| `--model <model>` | Model (`ANTHROPIC_MODEL`) | Claude Code'un varsayılanı |

Ayarlar `config.toml` dosyasında saklanır:

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## Nasıl çalışır

Hesap her başlatıldığında, olağan denetimlerden sonra ve Claude Code başlamadan önce:

1. ccam anahtarı okur: `env:` kaynağında ortamdan, `command:` kaynağında komutu 30 saniyelik zaman aşımıyla çalıştırarak. Komut terminalde parola isteyebilir; komutun hata çıktısı da terminale gider. Anahtar boşsa başlatma, anahtarın nerede beklendiğini söyleyen bir mesajla durur.
2. Claude Code'un nasıl giriş yapacağını ya da hangi sağlayıcıyı kullanacağını belirleyen, devralınmış tüm değişkenleri kaldırır:
   - anahtarlar ve tokenlar: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - uç nokta: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - sağlayıcı bayrakları: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Böylece kabuğunuzda başka bir iş için ayarlanmış bir anahtar bu hesaba ulaşamaz, bir abonelik girişi de hesabın anahtarının önüne geçemez.
3. Verilmişlerse `ANTHROPIC_BASE_URL` ve `ANTHROPIC_MODEL` değişkenlerini ayarlar; anahtarı da `ANTHROPIC_API_KEY` ya da `ANTHROPIC_AUTH_TOKEN` olarak verir.

Abonelik girişli hesaplar, eskiden olduğu gibi devraldıkları ortamı korur. Etkileşimli bir oturumda Claude Code, ortamda bulduğu anahtarı kullanıp kullanmayacağını bir kez sorabilir.

## Setup-token hesapları

`claude setup-token`, tarayıcıyla giriş yapamadığınız bilgisayarlar için bir Claude aboneliğine ait uzun ömürlü bir token yazdırır. ccam bir hesabı böyle bir tokenla başlatabilir:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API anahtarında olduğu gibi ccam tokenı saklamaz. Her başlatmada okur ve aynı devralınmış değişkenleri kaldırdıktan sonra o Claude Code'a `CLAUDE_CODE_OAUTH_TOKEN` olarak verir.

- Kullanım uç noktası böyle bir tokena yanıt vermez. `ccam usage`, Claude Code'un durum satırında ya da bir limitte bildirdiklerini gösterir; o zamana kadar `usage not known yet` yazar.
- Otomatik seçimler hesabı yalnızca 5 saatlik kullanımı biliniyorsa ve yalnızca `--cross-org` ya da `cross_org = true` ile alır, çünkü ccam tokenın kimin aboneliği olduğunu bilemez. `auto_switch` bir oturumu bu hesaba da bu hesaptan da asla taşımaz.

## Güvenlik ve uç durumlar

- Anahtar `config.toml` dosyasına, bir önbelleğe ya da bir günlüğe asla yazılmaz; `ccam --dry-run gw` da anahtarı okumaz: kuru çalıştırma bir `command:` kaynağını çalıştırmaz. Kuru çalıştırma bunun yerine uç noktayı, modeli ve anahtarın nereden geldiğini gösterir:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Başlatmanın kaldıracağı devralınmış bir değişken, satırın başında `env -u <name>` olarak görünür. Değişkeni boş olan bir `env:` kaynağında kuru çalıştırma da gerçek başlatma gibi başarısız olur.
- `ccam add --api`, `env:` kaynağını hemen denetler ve değişken boşsa uyarır; `command:` kaynağı ise başlatmaya kadar çalıştırılmaz.
- API anahtarlı hesabın girişi olmadığı için `ccam login` ve `ccam logout` böyle bir hesabı reddeder. `ccam doctor` hesabın uç noktasını ve anahtar kaynağını gösterir, `env:` değişkeni boşsa uyarır.
- `ccam usage` bu hesap için `no limits (API)` gösterir. API anahtarının karşılaştırılacak 5 saatlik ya da haftalık limiti olmadığından `ccam next --auto`, `--fallback` ve `ccam pick` yalnızca abonelik hesapları arasından seçer.
- `env` bloğu ya da `apiKeyHelper` içeren paylaşılan bir `settings.json`, API anahtarlı hesaplar dahil gruptaki her hesaba uygulanır. Sağlayıcı ayarlarını paylaşılan ayarların dışında tutun ya da API anahtarlı hesabı `settings` paylaşmayan bir gruba koyun.
- Anahtar ya da token hesabına bağlı kalır: bu hesabın bir oturumunun içinden başka bir hesap başlattığınızda ccam onu aktarmaz.

## İlgili

- [Hesap ekleme](/features/accounts)
- [Hesap değiştirme](/features/launch)
- [Komut başvurusu](/docs/commands)
