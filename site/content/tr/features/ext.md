---
title: "Uzantıları inceleme"
description: "ccam ext her hesabın yüklediği becerileri, komutları, eklentileri, MCP sunucularını ve hook'ları, nereden geldiklerini ve neyin bozuk olduğunu gösterir."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

`ccam ext` şu soruyu yanıtlar: "Bu beceri (ya da MCP sunucusu) neden bir hesapta çalışıyor da diğerinde çalışmıyor?" Her hesap için Claude Code'un yüklediği uzantıları ve her birinin nereden geldiğini listeler: bir paylaşım grubu, hesabın kendi klasörü ya da içinde bulunduğunuz proje. Tablonun altında da bir uzantının beklediğiniz gibi yüklenmesini engelleyen sorunları sıralar. Hiçbir şeyi değiştirmez.

## Kullanım

```sh
ccam ext
ccam ext work
```

`ccam ext` tüm hesapları yan yana gösterir, `ccam ext work` ise yalnızca `work` hesabını (hesabı adıyla ya da numarasıyla verebilirsiniz):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

Her hücre, o öğenin o hesaptaki kaynağını gösterir: paylaşım grubu (`default`); öğe hesabın kendi klasöründeyse `account`; hesabın yalnızca bu klasör için tanımladığı bir MCP sunucusunda `local`; hesapta yoksa `-`. Kurulu ama açılmamış bir eklentinin kaynağının arkasında `(off)` yazar. `!` sorunlu bir öğeyi işaretler, sorunun açıklaması tablonun altındadır. Yalnızca düz `claude` kurulumunda bulunan sunucular gibi hiçbir hesaba ait olmayan sorunlar, hesap adı olmadan en sonda listelenir.

```sh
ccam ext --json
```

`--json` aynı raporu betikler için yazdırır (`accounts`, proje, `problems`); Claude Code'un ağ üzerinden ulaştığı MCP sunucularında `remote` alanı da bulunur. Hiç hesap yoksa rapor `accounts: []` ile yazdırılır.

## Neleri okur

| Tür | Nerede | Gösterilen kaynak |
| --- | --- | --- |
| Beceriler | `skills/` içinde `SKILL.md` dosyası bulunan her klasör | `skills/` bağlantısının gösterdiği grup ya da `account` |
| Komutlar, ajanlar | `commands/` ve `agents/` altındaki `.md` dosyaları; alt klasördekiler `folder/name` biçiminde | grup ya da `account` |
| Eklentiler | `plugins/installed_plugins.json`; hesabın ve projenin ayarlarındaki `enabledPlugins` ile açılır ya da kapanır. Yalnızca tek bir proje için kurulmuş eklenti yalnızca o projede görünür | grup ya da `account`; açık değilse `(off)` |
| MCP sunucuları | grubun `mcp.json` dosyası (MCP paylaşılıyorsa), hesabın `.claude.json` dosyası (kendi sunucuları ve yalnızca bu klasör için tanımladıkları) ve eklentilerinin sunucuları, `plugin:<plugin>:<server>` biçiminde | grup, `account` ya da `local` |
| Hook'lar | `settings.json` içindeki `hooks`, olay başına sayılarak | grup ya da `account` |
| Bu proje | geçerli klasördeki `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` ve `.mcp.json` | bir kez listelenir; klasöre güvenmemiş bir hesap, `.mcp.json` sunucuları için bir sorun alır |

## Bildirdiği sorunlar

- **Bozuk bağlantılar**: `skills/`, `commands/` ya da `agents/` içinde hedefi silinmiş bir bağlantı ya da var olmayan bir yeri gösteren paylaşılan bir klasör (`skills`, `commands`, `agents`, `plugins`). Bunu, eksik grup klasörünü yeniden oluşturan `ccam doctor --fix` ile onarın.
- **`SKILL.md` dosyası olmayan beceri klasörü**: Claude Code bu klasörü atlar.
- **İki yerde farklı tanımlanmış MCP sunucusu**: grubun `mcp.json` dosyası ile hesabın `.claude.json` dosyası ya da bunlardan biri ile projenin `.mcp.json` dosyası. İki yerdeki tanımlar birebir aynıysa (`mcp_strategy = "sync"` böyle yazar) sorun yoktur. Hesabın kendi sunucusunu `ccam mcp import <account> <server>` ile gruba taşıyın.
- **Geçerli bir JSON olmayan `installed_plugins.json`**, `enabledPlugins` içinde adı geçmeyen eklenti ve klasörü eksik eklenti.
- **Yalnızca tek bir hesabın yüklediği sunucular**: yalnızca bu hesabın `.claude.json` dosyasında bulunan ve gruptaki diğer hesapların yüklemediği sunucu ile hesabın bu klasöre ait yerel kapsamındaki sunucu (`-s user` verilmezse `claude mcp add` sunucuyu buraya ekler). Her birinin yanında, onu paylaşacak `ccam mcp import` komutu verilir. Düz `claude` kurulumunun `~/.claude.json` dosyasında bulunan ve hiçbir hesabın yüklemediği sunucuların yanında ise `ccam migrate --mcp` komutu verilir.
- **Onay bekleyen proje sunucusu**: hesap klasöre henüz güvenmediği için Claude Code bir kez sorar; o zamana kadar projenin `.mcp.json` sunucuları bekler. Sorun satırı, sunucuları nerede onaylayacağınızı söyler: ayarlar grubundaki hesapların ya da bu hesabın `settings.json` dosyasındaki `"enabledMcpjsonServers"`. Bir git deposunun ana çalışma ağacına verilen güven, deponun diğer çalışma ağaçları için de geçerlidir.
- **Girişler ve bağlayıcılar**: başka bir hesap giriş yapmışken bu hesapta giriş gerektiren MCP sunucusu (bir giriş yalnızca tek bir hesapta geçerlidir; `/mcp` ile giriş yapın) ve başka bir hesabın kullandığı ama bu hesabın kullanmadığı claude.ai bağlayıcıları.

## Güvenlik ve uç durumlar

- `ccam ext` hiçbir şeyi değiştirmez ve ağ isteği yapmaz. Sunucu adlarını ve hook sayılarını okur; MCP tanımlarındaki `env` ya da başlık değerlerini asla okumaz. Giriş denetimi için her hesabın girişindeki MCP girişlerinin adlarını okur (macOS'ta Anahtar Zinciri'nden), tokenları asla okumaz; bunu da yalnızca başka bir hesabın da yüklediği bir sunucuyu yükleyen hesaplar için yapar.
- Diskte ne varsa onu gösterir. Yönetilen ayarların engellediği bir sunucu yine görünür; ayarlarda kapatılmış bir eklentinin yanında `(off)` yazar.
- Projenin `.claude` klasörünü ve `.mcp.json` dosyasını da rapora katmak için komutu proje klasöründe çalıştırın.

## İlgili

- [Hesaplar arasında paylaşım](/features/share)
- [Paylaşılan MCP sunucuları](/features/mcp)
- [Denetleme ve onarma](/features/doctor)
