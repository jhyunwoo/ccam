---
title: "ccam kurulumu"
metaTitle: "Linux, macOS ve Windows'ta ccam kurulumu"
description: "ccam'i Linux, macOS veya Windows'a tek komutla, Homebrew, .deb paketi ya da go install ile kurun, ccam update ile güncelleyin. Önce Claude Code kurulu olmalı."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam, Claude Code'u sizin yerinize başlatır. Bu yüzden önce [Claude Code'u](https://docs.claude.com/en/docs/claude-code/overview) kurun ve `claude --version` komutunun çalıştığından emin olun.

Linux veya macOS'ta bir terminalde şunu çalıştırın:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Betik, sisteminize uygun sürümü indirir, SHA-256 sağlama toplamını doğrular ve `ccam` dosyasını `~/.local/bin` klasörüne koyar. ccam, daha sonra seçeceğiniz `ccwork` gibi kısayol komutlarını da bu klasörde oluşturur. Klasör `PATH` içinde değilse betik, `~/.bashrc` veya `~/.zshrc` dosyasına eklemeniz gereken satırı yazdırır.

Windows'ta şunu PowerShell'de çalıştırın:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Betik `ccam_windows_<arch>.zip` dosyasını indirir, SHA-256 sağlama toplamını doğrular ve `ccam.exe` dosyasını `%USERPROFILE%\.local\bin` klasörüne koyar; Claude Code'un yükleyicisi de `claude.exe` dosyasını bu klasöre kurar. Klasör kullanıcı `PATH` değişkeninizde henüz yoksa betik onu ekler ve `%USERPROFILE%\bin` gibi girdileri olduğu gibi bırakır. Ardından yeni bir terminal açın.

## Desteklenen sistemler

- x86-64 ve ARM64 üzerinde Linux: Ubuntu, Debian, Fedora, Arch, Alpine ve diğer dağıtımlar. İkili dosya statiktir, hiçbir bağımlılık gerektirmez.
- Apple silicon ve Intel üzerinde macOS.
- x86-64 ve ARM64 üzerinde Windows 10 ve 11; PowerShell, Windows Terminal veya Git Bash içinde:
  - Paylaşılan klasörler Geliştirici Modu olmadan da çalışır.
  - Paylaşılan dosyalar (`settings.json`, `CLAUDE.md`, `history.jsonl`) için Geliştirici Modu (Ayarlar > Sistem > Geliştiriciler için) gerekir: Windows'ta dosyalara bağlantıyı yalnızca bu mod açıkken ya da yönetici olarak oluşturabilirsiniz. Ayrıntılar için [Windows'ta paylaşım](/features/share#on-windows) bölümüne bakın.
  - Geliştirici Modu kapalıyken ilk `ccam add`, `default` grubunu yalnızca MCP sunucuları ve uzantılarla oluşturur ve Geliştirici Modu açıldıktan sonra gerisini nasıl ekleyeceğinizi söyler.
- WSL içinde ccam, diğer Linux sistemlerindeki gibi çalışır.

## Diğer kurulum yolları

**Homebrew.** macOS ve Linux'ta:

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork` gibi kısayollar yine `~/.local/bin` klasöründe oluşturulur; bu yüzden bu klasörün `PATH` içinde olması gerekir. `brew upgrade` sonrasında da çalışmaya devam ederler.

**Debian ve Ubuntu paketi.** `ccam_<version>_linux_amd64.deb` dosyasını [sürümler sayfasından](https://github.com/jhyunwoo/ccam/releases) indirip kurun:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Paket, ccam'i `/usr/bin/ccam` olarak kurar.

**Kaynak koddan.** Go 1.26 veya daha yeni bir sürümle:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Bir sürüm etiketini (`@latest` veya `@vX.Y.Z`) kurarsanız ccam o sürümü bildirir; `ccam update` ve kontrol panelindeki güncelleme önerisi de çalışır. `@main` derlemesi ya da etiketten sonra yeni commit'ler içeren yerel bir çalışma kopyasının derlemesi ise sürüm olarak `dev` bildirir ve `--version` vermediğiniz sürece `ccam update` bu derlemeyi güncellemez.

**Belirli bir sürüm.** `CCAM_VERSION` değişkenini ayarlayın:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Kabuk tamamlama

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Tamamlama, hesap adları dahil her `ccam` komutunu ve seçeneğini kapsar.

## Claude Code eklentisi

ccam'den tam verim almak için ccam eklentisini kurun. Kullanım limitine takıldığınızda gelen bildirim ve tutulan limit kaydı, `/ccam:switch`, [otomatik hesap değiştirme](/features/auto-switch) ve Claude'un [`ccam agent`](/features/agent) komutunu kullanabilmesi bu eklentiye bağlıdır. Eklenti, Claude Code'a ccam'i kullanmayı da öğretir: hangi hesapta pay kaldığına bakmayı, `ccam pick` ile farklı hesaplarda paralel `claude -p` süreçleri başlatmayı ve eksik bir beceriyi ya da MCP sunucusunu `ccam ext` ile açıklamayı. Eklentiyi Claude Code içinde kurun:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Eklentinin ekledikleri:

- giriş yapan veya dosya taşıyan komutları öneren ama bunları hiçbir zaman kendisi çalıştırmayan bir beceri;
- `/ccam:usage`, `/ccam:ext` ve `/ccam:switch` komutları;
- `/ccam:agent-driven-development` becerisi: bir planın görevlerini ve incelemelerini [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) ile çalıştırır; böylece planın kullanımı diğer hesaplarınıza düşer (eklenti zaten kuruluysa [güncelleyin](/docs/skills#3-update-or-remove));
- iki hook ([ayrıntılar](/features/next#inside-claude-code)). Biri, bir oturum kullanım limitinde durduğunda terminalde bildirim gösterir; Linux ve macOS'ta [`auto_switch`](/features/auto-switch) açıksa ccam ardından oturumu payı kalan başka bir hesaba taşır. Diğeri sayesinde `/ccam:switch [account]` konuşmayı başka bir hesaba devredebilir.

Hook'lar `ccam` komutunu çalıştırdığı için ccam, Claude Code'un gördüğü `PATH` içinde olmalıdır. Eklentiyi bir kez kurmanız yeterlidir: `default` grubundaki gibi uzantıları ve `settings.json` dosyasını bir grup üzerinden paylaşan hesapların hepsi eklentiyi yükler. Hangi hesapların yüklediğini `ccam ext` gösterir.

[Beceriler ve eklentiler](/docs/skills) sayfası her becerinin ve komutun ne yaptığını, ne zaman kullanılacağını ve Claude'a ne söyleneceğini anlatır.

## Ajanlar paneli

`ccam-agents` eklentisi, konuşmanın yanına bu oturum için kimin çalıştığını gösteren bir panel ekler. Panel, çalıştırmaları başlama sırasına göre tek bir ağaç olarak gösterir. İlk satır ana oturumdur: bir [`ccam agent`](/features/agent#watching-agents) çalıştırması hesabı belirttikten sonra hesabıyla, `working` ya da `idle` durumuyla ve çalıştırmaların duruma göre sayılarıyla yazılır. Altında bu oturumun başlattığı `ccam agent` çalıştırmaları ile Claude Code'un kendi alt ajanları (Agent aracı) yer alır. Her satırda durum (çalışırken bir döner gösterge, sonra bitti için `✓`, başarısız için `✗`, durduruldu için `■`), ccam ajanı için hesap, ne kadar süredir çalıştığı ve görevi bulunur. Başka bir çalıştırmadan sonra devam eden çalıştırma (kullanım limitinde başka bir hesapla ya da `--resume` ile), devam ettiği çalıştırmanın altına asılır. Limitte devam edilen çalıştırmada `↪` görünür, devamının başlığı yeni hesapla birlikte `after limit` olur; devam ettirilen bir çalıştırma `↻` ile işaretlenir. Geniş bir panelde her satırda ortak bir eksen üzerinde bir süre çubuğu da bulunur. Biten çalıştırma sayısı satır sayısını aşınca en eskiler `… <n> earlier finished` satırında toplanır. Durum satırı, iki türden herhangi bir çalıştırma çalıştığı sürece `ccam: <n> agent(s) running` yazar. Eklentiyi Claude Code içinde kurun:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Eklenti için mod çalıştırabilen bir Claude Code sürümü (2.1.336 ile denendi) ve `PATH` içinde `ccam` gerekir. ccam eski bir sürümse panel `This needs a newer ccam: run ccam update.` yazar; `PATH` içinde `ccam` yoksa `ccam was not found on the PATH.` yazar. Panel, bu oturumun iki türden ilk çalıştırmasında yalnızca bir kez ve yalnızca terminal en az 144 sütun genişliğindeyse kendiliğinden açılır. `/ccam-agents` her genişlikte açar. Panel yalnızca bu oturumun çalıştırmalarını gösterir: [`auto_switch`](/features/auto-switch) ve relay gibi başka bir sürece taşınmış bir oturumun ajanları ile takım arkadaşları (teammates) ve iş akışı ajanları görünmez. Claude Code alt ajanının satırı Claude Code süreci kadar kalır; `/clear` onu korur, Claude Code yeniden başlatılınca kaybolur.

## Kurulumu denetleme

```sh
ccam version
ccam doctor
```

`ccam doctor`, Claude Code'un bulunabildiğini ve her hesap klasörünün, bağlantının ve girişin yolunda olduğunu denetler. Ardından [ilk kurulumla](/docs/quick-start) devam edin.

## Güncelleme

```sh
ccam update --check
ccam update
```

`ccam update --check` yalnızca daha yeni bir sürüm olup olmadığını söyler. `ccam update` ise sisteminize uygun sürümü indirir, SHA-256 sağlama toplamını sürümün `checksums.txt` dosyasıyla karşılaştırır ve ardından `ccam` dosyasını tek adımda değiştirir. Sağlama toplamı tutmazsa hiçbir şey değişmez. `ccwork` gibi kısayollar ccam'e giden bağlantılar olduğundan yeni sürümü hemen çalıştırır.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Kontrol paneli (terminalde argümansız `ccam`) da her açılışında yeni bir sürüm olup olmadığına bakar ve varsa önerir: `U` tuşuna basıp onaylayın. Başka hiçbir komut güncelleme olup olmadığına bakmaz ve ccam size sormadan asla güncellenmez. Eski bir sürüm de dahil olmak üzere belirli bir sürümü kurmak için `--version` seçeneğini verin. `ccam --dry-run update`, hiçbir şeyi değiştirmeden neyin indirileceğini ve neyin değiştirileceğini gösterir.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Kurulum betiğini yeniden çalıştırırsanız `~/.local/bin` içindeki kopya da güncellenir. ccam'i bir sürüm etiketinden `go install` ile derlediyseniz `ccam update` komutunu ya da aynı `go install` komutunu yeniden çalıştırabilirsiniz.

**Windows.** `ccam update`, Windows için `.zip` dosyasını indirir. Windows'ta çalışan bir program değiştirilemediği için eski ikili dosyanın adı `ccam.exe.old` yapılır ve bir sonraki güncelleme bu dosyayı siler. Önceki bir `ccam.exe.old` dosyasından çalışan bir oturum hâlâ açıksa ad `ccam.exe.old-<time>` olur. Sabit bağlantı olan kısayollar hemen ardından yenilenir. `install.ps1` betiğini yeniden çalıştırdığınızda da aynı şey olur (bir Claude Code oturumu hâlâ eski ikili dosyadan çalışıyor olsa bile); betik sabit bağlantılı kısayolları yenilediğinde `OK 2 shortcuts now run the new ccam` yazdırır.

**Homebrew.** `ccam update`, Homebrew ile kurulmuş bir ccam'i Homebrew'a bırakır. Onu şu komutla güncelleyin:

```sh
brew upgrade ccam
```

**Debian ve Ubuntu paketi.** `ccam update`, apt ile kurulmuş bir `/usr/bin/ccam` dosyasını değiştirmez; bunun yerine şu adımları yazdırır: yeni `ccam_<version>_linux_amd64.deb` dosyasını [sürümler sayfasından](https://github.com/jhyunwoo/ccam/releases) indirin ve eskisinin üzerine kurun:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Kaldırma

`ccam uninstall`, ccam'i ve oluşturduğu her şeyi kaldırır. Önce nelerin silineceğini listeler ve onayınızı ister:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` yalnızca bu listeyi gösterir, hiçbir şeyi kaldırmaz. Bu seçenek olmadan `ccam uninstall` şunları yapar:

- Her hesap `ccam remove` komutundaki gibi kaldırılır. ccam'in klasörlerindeki bir hesaptan önce çıkış yapılır, ardından hesap klasörüyle, konuşma geçmişiyle ve ayarlarıyla birlikte silinir.
- [İçe aktardığınız](/docs/commands) bir `~/.claude` klasörü, düz `claude` kullanmaya devam edebilmeniz için yerinde kalır. Klasör bir gruptaysa paylaştığı her şeyin bir kopyasını geri alır. `settings.json` dosyasındaki ccam durum satırı, ccam'in sarmaladığı bir durum satırı varsa yerini ona bırakır. Klasörde ccam eklentisi kuruluysa ccam, Claude Code içinde çalıştırmanız gereken `/plugin uninstall` komutunu yazdırır.
- Kısayol komutları, `~/.config/ccam`, `~/.local/share/ccam` (ccam'in çöp klasörü dahil) ve `~/.local/state/ccam` silinir; en son da `ccam` komutunun kendisi.

Çalışan bir hesap varsa ccam kaldırmayı reddeder; önce o hesabın Claude Code oturumlarını kapatın. apt ile kurulmuş bir `/usr/bin/ccam` yerinde kalır; onu ardından `sudo apt remove ccam` ile kaldırın. Homebrew ile kurulmuş olan da yerinde kalır: `brew uninstall ccam`. Windows'ta çalışan bir program kendini silemez; bu yüzden `ccam uninstall` son olarak `ccam.exe` için `Remove-Item` komutunu yazdırır.
