---
title: "Tüm hesapların arka plan oturumları"
description: "ccam agents tüm hesaplarınızın Claude Code arka plan ajanlarını ve açık oturumlarını tek bir tabloda listeler; ccam attach bir oturumu kimliğiyle açar."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code arka plan oturumlarını (`claude --bg`, ajan görünümü) hesap başına tutar: `claude agents` yalnızca o an hangi hesapla çalışıyorsa o hesabın oturumlarını gösterir. `ccam agents` tüm hesaplara aynı anda sorar ve oturumları bir arada listeler; `ccam attach <id|name>` ise bir arka plan oturumunu, onu hangi hesap başlattıysa o hesapla açar.

## Kullanım

### Arka plan oturumu başlatma

```sh
ccam work --bg "fix the flaky test"
```

`--bg`, Claude Code'un kendi seçeneğidir. ccam bu seçeneği, hesap adından sonra gelen diğer argümanlar gibi değiştirmeden iletir; böylece oturum arka planda `work` hesabıyla çalışır.

### Tüm hesapların oturumlarını listeleme

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` tüm hesaplara aynı anda sorar ve oturumlarını, en yenisi başta olmak üzere tek bir tabloda listeler:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` sütunu, arka plan oturumunun durumunu (`working`, `blocked`, `done`, `failed`, `stopped`) ve sürecinin o anda ne yaptığını (`busy`, `waiting`, `idle`) gösterir; açık bir etkileşimli oturumda burada `open` yazar.

`--all`, bitmiş, başarısız olmuş ya da durdurulmuş arka plan oturumlarını da listeler. `--json` oturumları betikler için JSON olarak yazdırır; her oturumun ait olduğu hesap `account` alanındadır.

### Arka plan oturumunu açma

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>`, bir arka plan oturumunu onu başlatan hesapla açar. İkinci satırdaki gibi kimliğin benzersiz bir öneki yeterlidir; üçüncü satırdaki gibi kimlik öneki olmayan bir sözcük ise büyük/küçük harfe bakılmadan oturum adlarıyla eşleştirilir.

Kimlikten sonra gelen her şey (seçenekler dahil) `claude attach` komutuna değiştirilmeden gider: `ccam attach 49ec --dry-run`, `--dry-run` seçeneğini Claude Code'a verir. Bunun yerine komutu yazdırmak istiyorsanız `--dry-run` seçeneğini kimlikten önce yazın (`ccam --dry-run attach 49ec` ya da `ccam attach --dry-run 49ec`).

## Nasıl çalışır

1. ccam her hesap için, hesabın `CLAUDE_CONFIG_DIR` değeriyle `claude agents --json` komutunu çalıştırır (`--all` verildiyse onunla birlikte). Komutlar paralel çalışır ve her birinin 15 saniyelik bir zaman aşımı vardır. Komut hesabın kendi oturum listesini okur, Claude Code'un arka plan hizmetini başlatmaz.
2. Her girdiye hesabın adı eklenir ve liste başlangıç zamanına göre, en yenisi başta olacak şekilde sıralanır. Yanıt vermeyen hesabın adı standart hataya yazılır ve hesap listeye alınmaz. ccam ardından 1 koduyla çıkar; böylece bir betik hatayı boş liste sanmaz.
3. `ccam attach`, Claude Code'un arka plan oturumlarını tuttuğu `jobs/<id>` yolunu her hesabın klasöründe arar ve `ccam <name>` komutunun Claude Code'u başlattığı şekilde `claude attach <id>` komutunu o hesapla çalıştırır. Kimlik öneki olmayan bir sözcük büyük/küçük harf ayrımı yapılmadan oturum adlarıyla eşleştirilir; kimliğe benzeyen bir sözcük ise hiçbir zaman ad olarak alınmaz.

## Güvenlik ve uç durumlar

- Arka plan oturumlarının kimlikleri tek bir hesaba aittir: başka bir hesapla çalıştırılan `claude attach` onları bulamaz. `ccam attach` tam da bu sorunu çözer.
- İki hesaptaki oturumların kimlik öneki ya da adındaki bir sözcük aynıysa `ccam attach` bu oturumları listeler ve daha uzun bir kimlik ya da ad ister.
- ccam paylaşılan MCP sunucularını Claude Code'a tek argümanlık `--mcp-config=<file>` biçimiyle verir; `claude agents` ve `claude attach` bu biçimi kabul eder. Arka plan oturumları yeniden başladığında da bu dosyayı kullanmayı sürdürür.
- API anahtarlı bir hesabın arka plan hizmeti, anahtarını kendisini başlatan kabuktan alır. Böyle bir hesabın ilk arka plan oturumunu ccam üzerinden başlatın (`ccam gw --bg …`); böylece anahtar hizmete ulaşır.

## İlgili

- [Hesap değiştirme](/features/launch)
- [Betikler için hesap seçme](/features/pick)
- [Kontrol paneli](/features/dashboard)
