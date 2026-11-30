---
title: "CLAUDE_CONFIG_DIR nedir?"
description: "Claude Code'da CLAUDE_CONFIG_DIR değişkeninin işlevi, klasörde saklananlar, macOS'ta girişin yeri ve hesaplar arasında paylaşılabilen dosyalar."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR`, Claude Code'a `~/.claude` yerine hangi klasörü kullanacağını söyler. Hesaba ait her şey bu klasörde durur: giriş, ayarlar, MCP sunucuları, eklentiler ve konuşma geçmişi. Değişkeni farklı klasörlere yönlendirdiğinizde birbirinden ayrı hesaplarınız olur.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIR resmi olarak destekleniyor mu?

Evet. Claude Code bu değişkeni [ortam değişkenleri](https://code.claude.com/docs/en/env-vars) listesinde, yapılandırma klasörünü değiştirmenin yolu olarak sayar ve "useful for running multiple accounts side by side" (birden fazla hesabı yan yana çalıştırmak için kullanışlı) diye tanımlar. [Kimlik doğrulama kılavuzu](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) da birden fazla hesapla giriş yapmak için bu değişkeni kullanır. Değişkeni kabuğunuzda ya da kullanıcı ayarlarında tanımlayabilirsiniz, ama bir projenin ayarlarında tanımlayamazsınız.

## Klasörün içinde neler var?

Claude Code 2.1.309 ile denetlendi:

| Yol | İçerik | Paylaşılabilir mi |
| --- | --- | --- |
| `.credentials.json` | Giriş tokenları (Linux, Windows), MCP OAuth tokenları | Hayır |
| `.claude.json` | Hesap bilgileri, kullanıcı MCP sunucuları, projeye özgü durum | Hayır (MCP sunucuları ayrı bir yolla) |
| `settings.json` | İzinler, hook'lar, model, durum satırı, eklentiler | Evet |
| `CLAUDE.md` | Genel talimatlar | Evet |
| `agents/`, `commands/`, `skills/`, `plugins/` | Uzantılar | Evet |
| `projects/` | `.jsonl` dosyaları hâlinde konuşmalar, projeye özgü bellek | Evet |
| `history.jsonl` | İstem geçmişi | Evet |
| `sessions/`, `shell-snapshots/`, `cache/` ve diğerleri | Çalışma anındaki durum | Hayır |

## Nerelerde takılabilirsiniz?

**`CLAUDE_CONFIG_DIR` ayarlı değilse `.claude.json` dosyası `~/.claude` içinde değildir.** Claude Code bu durumda dosyayı klasörün yanında, `~/.claude.json` olarak tutar. `CLAUDE_CONFIG_DIR=~/.claude` kullanmaya başlarsanız Claude Code bu kez `~/.claude/.claude.json` dosyasını arar ve hesabınızı bulamaz. `ccam import` bu sorunu iki dosyayı birbirine bağlayarak çözer. `~/.claude` içinde, daha önce `CLAUDE_CONFIG_DIR=~/.claude` ile yapılmış bir çalıştırmadan kalma ayrı bir `.claude.json` zaten varsa ccam iki dosyaya da dokunmaz ve durumu bildirir; hangisinin doğru olduğunu yalnızca siz bilebilirsiniz.

**macOS'ta giriş klasörde değil, Anahtar Zinciri'ndedir.** Claude Code girişi `Claude Code-credentials` adıyla saklar. `CLAUDE_CONFIG_DIR` ayarlıysa bu adın sonuna bir `-` ve klasör yolunun SHA-256 özetinin ilk 8 onaltılık basamağı eklenir. Anahtar Zinciri öğesinin hesap adı `$USER` olur. Bu yüzden her klasörün kendi Anahtar Zinciri kaydı vardır ve taşınan ya da adı değişen bir klasör girişini kaybeder. `ccam rename` macOS'ta klasörün adını bu nedenle değiştirmez. Anahtar Zinciri yazmayı reddederse Claude Code, [belgelerinde](https://code.claude.com/docs/en/authentication#credential-management) anlatıldığı gibi klasördeki `.credentials.json` dosyasına geçer.

**Her giriş klasörde durmaz.** API anahtarı olmadan yapılan Claude Console girişi klasörün dışında saklanır; bu yüzden ayrı klasörler böyle iki girişi birbirinden ayıramaz. claude.ai girişleri ve API anahtarları ise her klasörde ayrı tutulur.

## Windows'ta klasör nerede?

Varsayılan konum `%USERPROFILE%\.claude` klasörüdür. Giriş bu klasördeki `.credentials.json` dosyasında durur. Claude Code, Windows Kimlik Bilgisi Yöneticisi'ni kullanacak şekilde ayarlandıysa giriş orada, macOS'taki gibi klasör yolundan türetilen bir adla saklanır. Her ek hesap için `CLAUDE_CONFIG_DIR` değişkenini Linux ve macOS'taki gibi başka bir klasöre ayarlayın.

## Klasörler dosya paylaşabilir mi?

Evet, sembolik bağlantılarla: Claude Code bağlantılı bir `settings.json` dosyası ya da `projects/` klasörü üzerinden okuyup yazar ve bağlantıyı bozmaz. MCP sunucuları ise girişle aynı `.claude.json` dosyasında durduğu için bunun dışında kalır; onları `--mcp-config` ile verin.

ccam tam da bu kuralların üzerine kuruludur. Klasörleri nasıl bağladığını [paylaşım](/features/share) sayfası, genel tabloyu da [birden fazla hesap kılavuzu](/guides/multiple-claude-code-accounts) anlatır.
