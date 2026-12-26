---
title: "ccam ইনস্টল করুন"
metaTitle: "Linux, macOS ও Windows-এ ccam ইনস্টল করুন"
description: "Linux, macOS বা Windows-এ একটি কমান্ডে, Homebrew, .deb বা go install দিয়ে ccam ইনস্টল করুন, আর ccam update দিয়ে আপডেট করুন। আগে Claude Code ইনস্টল থাকতে হবে।"
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam আপনার হয়ে Claude Code চালু করে, তাই আগে [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) ইনস্টল করে নিন, আর দেখে নিন `claude --version` কাজ করছে কি না।

Linux বা macOS-এ টার্মিনালে চালান:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

স্ক্রিপ্টটি আপনার সিস্টেমের রিলিজ ডাউনলোড করে, তার SHA-256 চেকসাম মিলিয়ে দেখে, তারপর `ccam`-কে `~/.local/bin`-এ রাখে। পরে আপনি `ccwork`-এর মতো যেসব শর্টকাট কমান্ড বেছে নেবেন, ccam সেগুলোও এই ফোল্ডারেই তৈরি করে। ফোল্ডারটি আপনার `PATH`-এ না থাকলে `~/.bashrc` বা `~/.zshrc`-এ কোন লাইনটি যোগ করতে হবে, স্ক্রিপ্ট তা প্রিন্ট করে দেয়।

Windows-এ PowerShell খুলে চালান:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

এই স্ক্রিপ্ট `ccam_windows_<arch>.zip` ডাউনলোড করে, তার SHA-256 চেকসাম মিলিয়ে দেখে, তারপর `ccam.exe`-কে রাখে `%USERPROFILE%\.local\bin`-এ, অর্থাৎ যে ফোল্ডারে Claude Code-এর ইনস্টলার `claude.exe` রাখে। ফোল্ডারটি আপনার ইউজার `PATH`-এ এখনও না থাকলে স্ক্রিপ্ট সেটি যোগ করে দেয়, আর `%USERPROFILE%\bin`-এর মতো আগের এন্ট্রিগুলো যেমন ছিল তেমনই রাখে। এরপর নতুন একটি টার্মিনাল খুলুন।

## সমর্থিত সিস্টেম

- x86-64 ও ARM64-এ Linux: Ubuntu, Debian, Fedora, Arch, Alpine ও অন্যান্য ডিস্ট্রিবিউশন। বাইনারিটি স্ট্যাটিক, এর কোনো ডিপেন্ডেন্সি নেই।
- Apple silicon ও Intel-এ macOS।
- x86-64 ও ARM64-এ Windows 10 ও 11, PowerShell, Windows Terminal বা Git Bash-এ:
  - শেয়ার করা ফোল্ডার Developer Mode ছাড়াই কাজ করে।
  - শেয়ার করা ফাইলের (`settings.json`, `CLAUDE.md`, `history.jsonl`) জন্য Developer Mode (Settings > System > For developers) চালু থাকতে হয়, কারণ Windows-এ ফাইলের লিংক তৈরি করা যায় শুধু এই মোডে, অথবা অ্যাডমিনিস্ট্রেটর হিসেবে ([Windows-এ শেয়ার করা](/features/share#on-windows) দেখুন)।
  - Developer Mode ছাড়া প্রথম `ccam add` শুধু MCP সার্ভার ও এক্সটেনশন নিয়ে `default` গ্রুপ তৈরি করে, আর Developer Mode চালু করার পর বাকিগুলো কীভাবে যোগ করবেন তা জানিয়ে দেয়।
- WSL-এর ভেতরে ccam অন্য যেকোনো Linux সিস্টেমের মতোই কাজ করে।

## ইনস্টলের অন্য উপায়

**Homebrew।** macOS ও Linux-এ:

```sh
brew install jhyunwoo/tap/ccam
```

`ccwork`-এর মতো শর্টকাটগুলো তখনও `~/.local/bin`-এই তৈরি হয়, তাই ফোল্ডারটি আপনার `PATH`-এ থাকতে হবে। `brew upgrade`-এর পরেও সেগুলো কাজ করতে থাকে।

**Debian ও Ubuntu প্যাকেজ।** [রিলিজ পাতা](https://github.com/jhyunwoo/ccam/releases) থেকে `ccam_<version>_linux_amd64.deb` ডাউনলোড করে ইনস্টল করুন:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

প্যাকেজটি `/usr/bin/ccam` ইনস্টল করে।

**সোর্স থেকে।** Go 1.26 বা তার নতুন সংস্করণ থাকলে:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

কোনো রিলিজ ট্যাগ (`@latest` বা `@vX.Y.Z`) ইনস্টল করলে ccam সেই সংস্করণই দেখায়, আর `ccam update` ও ড্যাশবোর্ডের আপডেটের প্রস্তাব দুটোই কাজ করে। `@main` থেকে, বা ট্যাগের পরেও কমিট আছে এমন লোকাল চেকআউট থেকে বিল্ড করলে সংস্করণ দেখায় `dev`, আর `--version` না দিলে `ccam update` সেটি আপডেট করতে রাজি হয় না।

**নির্দিষ্ট কোনো সংস্করণ।** `CCAM_VERSION` সেট করুন:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## শেল কমপ্লিশন

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

কমপ্লিশন `ccam`-এর সব কমান্ড ও অপশনে কাজ করে, অ্যাকাউন্টের নামেও।

## Claude Code প্লাগইন

ccam-এর পুরো সুবিধা পেতে ccam প্লাগইন ইনস্টল করুন। ব্যবহারের সীমায় পৌঁছালে নোটিফিকেশন ও সীমার রেকর্ড, `/ccam:switch`, [স্বয়ংক্রিয় অ্যাকাউন্ট বদল](/features/auto-switch), আর Claude-এর [`ccam agent`](/features/agent) ব্যবহার, সবই এই প্লাগইনের ওপর নির্ভর করে। প্লাগইনটি Claude Code-কেও ccam ব্যবহার করতে শেখায়: কোন অ্যাকাউন্টে জায়গা আছে তা দেখা, `ccam pick` দিয়ে আলাদা আলাদা অ্যাকাউন্টে সমান্তরাল `claude -p` worker চালু করা, আর কোনো স্কিল বা MCP সার্ভার কেন পাওয়া যাচ্ছে না তা `ccam ext` দিয়ে ব্যাখ্যা করা। Claude Code-এর ভেতরে ইনস্টল করুন:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

এটি যোগ করে:

- একটি স্কিল, যা লগইন করার বা ফাইল সরানোর কমান্ড প্রস্তাব করে, কিন্তু নিজে কখনও চালায় না;
- `/ccam:usage`, `/ccam:ext` ও `/ccam:switch` কমান্ড;
- স্কিল `/ccam:agent-driven-development`, যা কোনো ইমপ্লিমেন্টেশন পরিকল্পনার কাজগুলো আর সেগুলোর রিভিউ [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts) দিয়ে চালায়, ফলে পরিকল্পনার ব্যবহার আপনার অন্য অ্যাকাউন্টগুলোতে গিয়ে পড়ে (প্লাগইন আগে থেকে থাকলে [আপডেট করুন](/docs/skills#3-update-or-remove));
- দুটি হুক ([বিস্তারিত](/features/next#inside-claude-code))। প্রথমটি কোনো সেশন ব্যবহারের সীমায় থেমে গেলে টার্মিনালে নোটিফিকেশন দেখায়; Linux ও macOS-এ [`auto_switch`](/features/auto-switch) চালু থাকলে এরপর ccam সেশনটি জায়গা আছে এমন অন্য অ্যাকাউন্টে সরিয়ে নেয়। দ্বিতীয়টির সাহায্যে `/ccam:switch [account]` কথোপকথনটি অন্য অ্যাকাউন্টের হাতে তুলে দেয়।

হুকগুলো `ccam` চালায়, তাই Claude Code যে `PATH` দেখে, তাতে ccam থাকতে হবে। প্লাগইনটি একবার ইনস্টল করলেই চলে: যেসব অ্যাকাউন্ট গ্রুপের মাধ্যমে এক্সটেনশন ও `settings.json` শেয়ার করে (যেমন `default` গ্রুপের অ্যাকাউন্টগুলো), সেগুলোর প্রতিটিই এটি লোড করে। কোন কোন অ্যাকাউন্ট এটি লোড করে, তা দেখায় `ccam ext`।

[স্কিল ও প্লাগইন](/docs/skills) পাতায় প্রতিটি স্কিল ও কমান্ডের কথা আছে: সেটি কী করে, কখন কাজে লাগে আর Claude-কে কী বলতে হয়।

## এজেন্ট প্যানেল

`ccam-agents` প্লাগইন কথোপকথনের পাশে একটি প্যানেল যোগ করে। এতে এই সেশনের হয়ে কারা কাজ করছে, তা একটিমাত্র ট্রি-তে দেখায়, রানগুলো যে ক্রমে শুরু হয়েছে সেই ক্রমে। প্রথম লাইনটি মূল সেশন: কোনো [`ccam agent`](/features/agent#watching-agents) রান তার অ্যাকাউন্টের নাম জানালে সেই অ্যাকাউন্টসহ, সঙ্গে `working` বা `idle`, আর অবস্থা ধরে রানের সংখ্যা। এর নিচে থাকে এই সেশনে চালু হওয়া `ccam agent` রান আর Claude Code-এর নিজস্ব subagent (Agent টুল)। প্রতিটির সঙ্গে থাকে তার অবস্থা (চলার সময় একটি স্পিনার, তারপর `✓` শেষ, `✗` ব্যর্থ, `■` থামানো), ccam agent-এর বেলায় অ্যাকাউন্ট, কতক্ষণ ধরে চলছে আর কাজটি কী। যে রান অন্য একটির পরে চলতে থাকে, যেমন ব্যবহারের সীমায় অন্য অ্যাকাউন্ট হিসেবে বা `--resume`-এর মাধ্যমে, সেটি যে রানের পরে এসেছে তারই নিচে বসে। সীমায় যে রান চলতে থেকেছে তাতে দেখায় `↪`, আর তার ধারাবাহিক রানের শিরোনাম হয় `after limit`, সঙ্গে নতুন অ্যাকাউন্ট; আবার খোলা রানে থাকে `↻`। চওড়া প্যানেলে প্রতিটি সারিতে একটি সময়ের বারও থাকে, সব সারির একই অক্ষে। শেষ হওয়া রান সারির সংখ্যার চেয়ে বেশি হলে সবচেয়ে পুরোনোগুলো `… <n> earlier finished`-এ গুটিয়ে যায়। দুই ধরনের যেকোনো রান চললে স্ট্যাটাস লাইনে দেখায় `ccam: <n> agent(s) running`। Claude Code-এর ভেতরে ইনস্টল করুন:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

এর জন্য এমন Claude Code সংস্করণ লাগে যা mods চালায় (2.1.336 দিয়ে পরীক্ষা করা), আর `PATH`-এ `ccam` থাকতে হয়। ccam পুরোনো হলে প্যানেলে লেখা আসে `This needs a newer ccam: run ccam update.`, আর `PATH`-এ `ccam` না থাকলে `ccam was not found on the PATH.` প্যানেলটি নিজে থেকে একবারই খোলে, এই সেশনের দুই ধরনের যেকোনো প্রথম রানের সময়, আর তা-ও শুধু টার্মিনাল অন্তত ১৪৪ কলাম চওড়া হলে। `/ccam-agents` যেকোনো প্রস্থে সেটি খোলে। প্যানেলে শুধু এই সেশনের রান দেখায়: যে সেশন অন্য প্রসেসে সরে গেছে, যেমন [`auto_switch`](/features/auto-switch) ও relay-এর বেলায় হয়, তার এজেন্ট দেখায় না, আর teammate বা workflow-এর এজেন্টও দেখায় না। Claude Code subagent-এর সারি ততক্ষণ থাকে, যতক্ষণ Claude Code প্রসেস চলে। তাই `/clear` সেটি রেখে দেয়, আর Claude Code আবার চালু করলে সেটি আর থাকে না।

## ইনস্টলেশন যাচাই করুন

```sh
ccam version
ccam doctor
```

`ccam doctor` দেখে নেয় Claude Code খুঁজে পাওয়া যাচ্ছে কি না, আর প্রতিটি অ্যাকাউন্ট ফোল্ডার, লিংক ও লগইন ঠিকঠাক আছে কি না। এরপর [প্রথম সেটআপ](/docs/quick-start) শুরু করুন।

## আপডেট

```sh
ccam update --check
ccam update
```

`ccam update --check` শুধু জানায় নতুন রিলিজ এসেছে কি না। `ccam update` আপনার সিস্টেমের রিলিজ ডাউনলোড করে, রিলিজের `checksums.txt`-এর সঙ্গে তার SHA-256 চেকসাম মিলিয়ে দেখে, তারপর এক ধাপে `ccam` ফাইলটি বদলে দেয়। চেকসাম না মিললে কিছুই বদলায় না। `ccwork`-এর মতো শর্টকাটগুলো ccam-এর লিংক, তাই সেগুলো সঙ্গে সঙ্গেই নতুন সংস্করণ চালায়।

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

ড্যাশবোর্ডও (টার্মিনালে আর্গুমেন্ট ছাড়া `ccam`) প্রতিবার খোলার সময় নতুন রিলিজ খোঁজে, আর পেলে সেটি ইনস্টল করার প্রস্তাব দেয়: `U` চেপে নিশ্চিত করুন। অন্য কোনো কমান্ড আপডেট খোঁজে না, আর ccam কখনও না জিজ্ঞেস করে নিজেকে আপডেট করে না। নির্দিষ্ট কোনো রিলিজ, এমনকি পুরোনো রিলিজও, ইনস্টল করতে `--version` দিন। কিছু না বদলে কী ডাউনলোড হবে আর কী বদলাবে, তা দেখতে চালান `ccam --dry-run update`।

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

ইনস্টল স্ক্রিপ্ট আবার চালালেও `~/.local/bin`-এর কপিটি আপডেট হয়। কোনো রিলিজ ট্যাগ থেকে `go install` দিয়ে ccam বিল্ড করে থাকলে `ccam update` চালাতে পারেন, অথবা একই `go install` কমান্ড আবার চালাতে পারেন।

**Windows।** `ccam update` Windows-এর `.zip` ডাউনলোড করে। Windows-এ চলমান প্রোগ্রাম বদলানো যায় না, তাই ccam পুরোনো বাইনারির নাম বদলে `ccam.exe.old` করে দেয়, আর পরের আপডেট সেটি মুছে ফেলে। আগের কোনো `ccam.exe.old` থেকে তখনও কোনো সেশন চললে নামটি হয় `ccam.exe.old-<time>`। হার্ড লিংক শর্টকাটগুলো এর ঠিক পরেই নতুন করে তৈরি হয়। পুরোনো বাইনারি থেকে কোনো Claude Code সেশন তখনও চলতে থাকলেও `install.ps1` আবার চালাতে পারেন; এটিও একইভাবে কাজ করে, আর হার্ড লিংক শর্টকাটগুলো নতুন করে তৈরি করলে প্রিন্ট করে `OK 2 shortcuts now run the new ccam`।

**Homebrew।** Homebrew-এর ইনস্টল করা ccam `ccam update` নিজে বদলায় না, Homebrew-এর ওপরেই ছেড়ে দেয়। সেটি এভাবে আপডেট করুন:

```sh
brew upgrade ccam
```

**Debian ও Ubuntu প্যাকেজ।** `ccam update` apt-এর ইনস্টল করা `/usr/bin/ccam` বদলায় না, বরং এই ধাপগুলো প্রিন্ট করে। [রিলিজ পাতা](https://github.com/jhyunwoo/ccam/releases) থেকে নতুন `ccam_<version>_linux_amd64.deb` ডাউনলোড করে পুরোনোটির ওপরে ইনস্টল করুন:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## আনইনস্টল

`ccam uninstall` ccam-কে আর ccam-এর তৈরি সবকিছু সরিয়ে দেয়। শুরুতে কী কী মুছবে তার তালিকা দেখায়, তারপর জিজ্ঞেস করে:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` শুধু তালিকাটি দেখায়, কিছুই মোছে না। ড্রাই রান ছাড়া চালালে `ccam uninstall` যা করে:

- প্রতিটি অ্যাকাউন্ট `ccam remove`-এর মতো করেই সরিয়ে দেয়। ccam-এর ফোল্ডারে থাকা অ্যাকাউন্ট আগে লগআউট হয়, তারপর ফোল্ডারসহ মুছে যায়; সঙ্গে যায় তার কথোপকথনের ইতিহাস ও সেটিংসও।
- আপনার [ইমপোর্ট করা](/docs/commands) `~/.claude` ফোল্ডার যেখানে আছে সেখানেই থাকে, যাতে সাধারণ `claude` সেটি ব্যবহার করতে পারে। ফোল্ডারটি কোনো গ্রুপে থাকলে যা যা শেয়ার করত, তার একটি করে কপি ফিরে পায়। ccam আগের কোনো স্ট্যাটাস লাইন মুড়ে রেখে থাকলে ফোল্ডারের `settings.json`-এ ccam-এর স্ট্যাটাস লাইনের জায়গায় সেটিই ফিরে আসে। ফোল্ডারটিতে ccam প্লাগইন থাকলে Claude Code-এ চালানোর জন্য ccam `/plugin uninstall` কমান্ডটি প্রিন্ট করে দেয়।
- শর্টকাট কমান্ডগুলো, `~/.config/ccam`, `~/.local/share/ccam` (ccam-এর ট্র্যাশসহ) ও `~/.local/state/ccam` মুছে যায়, সবশেষে `ccam` কমান্ডটি নিজেও।

কোনো অ্যাকাউন্ট চলতে থাকলে ccam আনইনস্টল করে না; আগে সেই অ্যাকাউন্টের Claude Code সেশনগুলো বন্ধ করুন। apt-এর ইনস্টল করা `/usr/bin/ccam` থেকে যায়; পরে `sudo apt remove ccam` দিয়ে সেটি সরান। Homebrew-এর ইনস্টল করা ccam-ও থেকে যায়: `brew uninstall ccam` চালান। Windows-এ চলমান প্রোগ্রাম নিজেকে মুছতে পারে না, তাই `ccam uninstall` শেষে `ccam.exe` মোছার `Remove-Item` কমান্ডটি প্রিন্ট করে দেয়।
