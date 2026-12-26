---
title: "VS Code'da birden fazla Claude Code hesabı"
description: "VS Code için Claude Code uzantısında her klasöre kendi Claude hesabını verin: her ccam hesabı için bir VS Code profili. Orada neler çalışır, neler çalışmaz."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

VS Code için Claude Code uzantısı, ccam'de hangi hesaplar olursa olsun `~/.claude` klasörünü kullanır. Her hesap için bir VS Code profili oluşturursanız her klasör kendi hesabıyla açılır:

- İki pencere aynı anda iki hesabı kullanabilir.
- VS Code, bir klasörün profilini yeniden başlatmadan sonra da hatırlar.
- Uzantı, ccam'de zaten bulunan girişi kullanır. Yeniden giriş yapmazsınız.

VS Code'un tümleşik terminalinde bunların hiçbirine gerek yoktur: `ccam work` orada da her terminalde olduğu gibi çalışır.

## Kurulum

Bunu her hesap için bir kez yapın. Örnekte `work` hesabı ve `~/code/company` klasörü kullanılıyor.

**1. Hesabın klasörünü bulun.** `ccam list --json` bu klasörü `dir` olarak yazdırır:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Bir VS Code profili oluşturun.** Komut paletini açın, **Profiles: New Profile…** komutunu çalıştırın, profile `work` adını verin ve uzantılarınızla ayarlarınız da gelsin diye varsayılan profilden kopyalayın.

**3. Profili hesaba yönlendirin.** Yeni profili kullanan bir pencerede **Preferences: Open User Settings (JSON)** komutunu çalıştırın ve 1. adımdaki yolla şunu ekleyin:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Yolun tamamını yazın: uzantı `~` işaretini ve göreli yolları yok sayar. Windows'ta her ters eğik çizgiyi çift yazın: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Klasörü bu profille açın.**

```sh
code --profile work ~/code/company
```

`--profile` yalnızca ilk seferinde gerekir. Sonrasında klasörü nasıl açarsanız açın, VS Code onu `work` profiliyle açar.

**5. Hesabı denetleyin.** Claude Code panelinde `/` yazıp **Status** öğesini seçin. Hangi hesapla giriş yaptığınızı gösterir.

## Orada neler çalışır

| | VS Code'da |
| --- | --- |
| Giriş | Hesabın kendi girişi, `ccam work` ile aynı |
| Paylaşılan ayarlar, `CLAUDE.md`, beceriler, eklentiler ve konuşma geçmişi | Evet, hesabın klasörüne bağlantıyla eklenir ([paylaşım](/features/share)) |
| Paylaşılan MCP sunucuları | Yalnızca ccam bunları hesabın `.claude.json` dosyasına kopyaladıktan sonra, aşağıya bakın |
| Konuşmayı başka bir hesaba taşıma | Hayır. Uzantı 2.1.347 sürümünden beri bir konuşmayı başka bir girişle sürdürmeyi [reddeder](https://github.com/anthropics/claude-code/issues/117760); bir kopya önerir |
| `auto_switch`, `relay`, `ccam folder` | Hayır, bunlar Claude Code'u ccam başlattığında çalışır |
| [API anahtarlı hesaplar](/features/api) | Hayır, ccam bu hesapların ayarlarını Claude Code'u başlatırken iletir |

**MCP sunucuları.** ccam paylaşılan sunucuları normalde Claude Code'u başlatırken iletir; burada ise onu VS Code başlatır. `~/.config/ccam/config.toml` dosyasının en üstüne `mcp_strategy = "sync"` yazın ve o hesabın VS Code pencerelerini ve oturumlarını kapatın, çünkü ccam kullanımdaki bir hesaba yazmaz. Ardından `ccam work` komutunu bir kez çalıştırın: ccam paylaşılan sunucuları hesabın `.claude.json` dosyasına kopyalar. Paylaşılan sunucuları değiştirdikten sonra da aynısını yapın.

## Nelerden kaçınmalı

- **Uzantıdaki Switch account.** Klasörün kendisinde başka bir hesaba giriş yapar; bu yüzden `ccam work` da o hesabı kullanır. Bunun yerine bir klasörü başka bir profille açın.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Çalışıyor gibi görünür. Ancak aynı VS Code'da sonradan açtığınız her klasör de o hesabı alır ve yeniden başlatmadan sonra hesap kaybolur.
- **`claudeCode.claudeProcessWrapper`.** Bir sarmalayıcıyla oturumlar varsayılan izin modunda başlar, uzantı da artık oturumları silemez ve terminali okuyamaz.
- **Projenin `.vscode/settings.json` dosyası.** VS Code burada `claudeCode.environmentVariables` ayarını yok sayar.

macOS'ta VS Code 1.151 ve Claude Code uzantısı 2.1.358 ile denetlendi.
