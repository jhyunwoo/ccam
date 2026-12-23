---
title: "অ্যাকাউন্ট বদল"
description: "ccam <name>, নম্বর, ccwork-এর মতো শর্টকাট বা ড্যাশবোর্ড দিয়ে যেকোনো অ্যাকাউন্ট হিসেবে Claude Code চালু করুন। আর্গুমেন্টগুলো হুবহু claude-এ যায়।"
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

অ্যাকাউন্ট বদলাতে হলে যে অ্যাকাউন্ট চান, সেই অ্যাকাউন্ট হিসেবে Claude Code চালু করুন: `ccam work`, `ccam 2`, `ccwork`-এর মতো শর্টকাট, অথবা ড্যাশবোর্ড দিয়ে। নামের পরে যা লিখবেন, সবই হুবহু `claude`-এ যায়, তাই যেখানে `claude` লিখতেন সেখানেই এটি ব্যবহার করুন: টার্মিনালে, স্ক্রিপ্টে, বা পাইপ দিয়ে ইনপুট পাঠিয়ে। চালু হওয়া সেশন শেষ পর্যন্ত একই অ্যাকাউন্টে থাকে; কথোপকথন অন্য অ্যাকাউন্টে নিয়ে যাওয়ার উপায় আছে [সীমায় পৌঁছালে চালিয়ে যাওয়া](/features/next) পাতায়।

## ব্যবহার

### অ্যাকাউন্ট চালু করা

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` অ্যাকাউন্ট `work` হিসেবে Claude Code চালু করে, আর `ccam 2` চালু করে `ccam list`-এর ২ নম্বর অ্যাকাউন্ট। `ccam run work` হলো `ccam work`-এর পূর্ণ রূপ; নাম ছাড়া `ccam run` চালু করে ফোল্ডারের অ্যাকাউন্ট বা ডিফল্ট অ্যাকাউন্ট ([নিচে](#without-an-account-name))। `add`, `list`, `run` বা `usage`-এর মতো ccam কমান্ডের নাম অ্যাকাউন্টের নাম হতে পারে না, তাই `ccam <word>` নিয়ে কখনও বিভ্রান্তি হয় না।

### Claude Code-এ আর্গুমেন্ট পাঠানো

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

অ্যাকাউন্টের নামের পরের আর্গুমেন্টগুলো ccam পড়ে না, একই ক্রমে `claude`-এ পাঠিয়ে দেয়। তাই `ccam work --resume` দিলে `work` হিসেবে `claude --resume` চলে, আর `ccam work --help` দিলে দেখা যায় Claude Code-এর সাহায্য। নামের পরে `--` দেওয়া ঐচ্ছিক। স্ট্যান্ডার্ড ইনপুট, এক্সিট কোড ও সিগন্যাল `claude`-এর মতোই কাজ করে, তাই পাইপ দিয়ে ইনপুট পাঠাতে পারেন, স্ক্রিপ্ট থেকেও চালাতে পারেন।

ccam নিজের অপশন পড়ে শুধু অ্যাকাউন্টের নামের আগে: `--dry-run` ও `--fallback` (নিচে দেখুন); `--no-auto-switch`, যা `auto_switch` চালু থাকলে [সেশনটিকে তার অ্যাকাউন্টেই রাখে](/features/auto-switch#keep-one-session-on-its-account); প্রথম আর্গুমেন্ট হিসেবে `-v` বা `--version` (প্রিন্ট করে `ccam <version>`); আর `-h` বা `--help` (ccam-এর সাহায্য দেখায়, যেমন `ccam --help` বা `ccam run --help`)। নামের পরের প্রতিটি আর্গুমেন্টই Claude Code-এর, `--dry-run` ও `--help`-ও।

### শর্টকাট কমান্ড

শর্টকাট হলো একটি অ্যাকাউন্টের নিজস্ব কমান্ড, যেমন `work`-এর জন্য `ccwork`। `ccam add` শর্টকাট তৈরি করার প্রস্তাব দেয়, আর পরে যোগ করতে চাইলে আছে `ccam shortcut`:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

এরপর `ccwork --resume` ঠিক `ccam work --resume`-এর কাজই করে। নাম বদলানো, সরানো আর Windows-এর কথা আছে [শর্টকাট কমান্ড](/features/shortcuts) পাতায়।

### ড্যাশবোর্ড

স্ট্যান্ডার্ড ইনপুট ও আউটপুট টার্মিনাল হলে আর্গুমেন্ট ছাড়া `ccam` [ড্যাশবোর্ড](/features/dashboard) খোলে, নইলে `ccam list` প্রিন্ট করে। কোনো অ্যাকাউন্টে গিয়ে (অ্যারো কী দিয়ে, বা নম্বর টাইপ করে) `Enter` চাপলে সেটি চালু হয়; `n` চালু করে সবচেয়ে বেশি জায়গা থাকা অ্যাকাউন্ট, আর `o` দিয়ে `--continue`, `--resume` বা অন্য আর্গুমেন্ট বেছে নেওয়া যায়। Claude Code চালু হওয়ার আগেই ড্যাশবোর্ড বন্ধ হয়, তাই টার্মিনাল আগে স্বাভাবিক অবস্থায় ফেরে।

### অ্যাকাউন্টের নাম ছাড়া

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

প্রথম আর্গুমেন্ট `-` দিয়ে শুরু হলে, আর সেটি ccam-এর নিজের কোনো ফ্ল্যাগ না হলে, ccam আপনার হয়ে অ্যাকাউন্ট বেছে নেয় এবং সব আর্গুমেন্ট Claude Code-এ পাঠায়। চলতি ফোল্ডারের জন্য [`ccam folder`](/features/folder) দিয়ে অ্যাকাউন্ট ঠিক করা থাকলে সেটি নেয়, নইলে ডিফল্ট অ্যাকাউন্ট: `ccam use` দিয়ে ঠিক করা অ্যাকাউন্ট, আর তা ঠিক করা না থাকলে সবচেয়ে ছোট নম্বরের অ্যাকাউন্ট ([বিস্তারিত](/docs/account-selection#starting-without-an-account-name))।

`ccam use work` দিলে `work` হয় ডিফল্ট অ্যাকাউন্ট। `ccam folder work ~/code/company` দিলে ওই ফোল্ডার ও তার ভেতরের সব ফোল্ডারের অ্যাকাউন্ট হয় `work`, ডিফল্ট যা-ই হোক।

### চালু করার আগে দেখে নেওয়া

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` দিলে ccam যে কমান্ড চালাত সেটি প্রিন্ট করে, Claude Code চালু না করেই বেরিয়ে যায়। `ccam --dry-run work`, `ccam run --dry-run work` আর `ccam --dry-run` (ফোল্ডারের বা ডিফল্ট অ্যাকাউন্টের জন্য), তিনভাবেই এটি কাজ করে; `--dry-run` ও `--fallback` যেকোনো ক্রমে দেওয়া যায়।

ড্রাই রান একটিমাত্র লাইন প্রিন্ট করে; লাইনটি শেলে, বা Windows-এ PowerShell-এ, পেস্ট করেই চালাতে পারেন। লাইনটির শুরুতে থাকে চালু করার সময় এনভায়রনমেন্টে কী বদলায়: সবসময় `CLAUDE_CONFIG_DIR` ও `CCAM_PROFILE`; বাদ দেওয়া প্রতিটি ভেরিয়েবলের জন্য `env -u <name>` (যেমন আগে থেকে সেট থাকা `CCAM_RELAY`); আর [API key অ্যাকাউন্ট](/features/api) হলে তার এন্ডপয়েন্ট, মডেল, আর key কোথা থেকে আসে তা (`ANTHROPIC_API_KEY="$WORK_KEY"`); key নিজে কখনও নয়:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

শেলে `VAR=x cmd` যেমন করে, PowerShell-এর লাইনটিও কাজ শেষে ভেরিয়েবলগুলো আগের অবস্থায় ফিরিয়ে দেয়। লাইনটি `Start-Process` দিয়ে Claude Code-কে কমান্ড লাইন দেয়, তাই Windows PowerShell 5.1 আর PowerShell 7 এটি একইভাবে চালায়। চালু করার সময় ccam কোনো ভেরিয়েবলে খালি মান বসালে তার নিচের একটি `#` লাইনে লেখা থাকে: 7.5-এর আগের PowerShell এমন ভেরিয়েবল খালি না রেখে মুছে দেয়। npm-এর ইনস্টল করা `claude.cmd`-এর বেলায় লাইনটি ঠিক সেই `cmd.exe` কমান্ডই চালায়, যেটি দিয়ে ccam আসলে Claude Code চালু করত ([নিচে](#safety-and-edge-cases))। তাই যে আর্গুমেন্ট সত্যিকারের চালু করার সময় ccam নিত না, সেটি থাকলে ড্রাই রানও ব্যর্থ হয়।

### সীমায় পৌঁছালে আবার চালানো

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` হলো `-p` ও `--print` রানের জন্য। অ্যাকাউন্টটি ব্যবহারের সীমায় পৌঁছালে লগইন করা অ্যাকাউন্টগুলোর মধ্যে যেটিতে সবচেয়ে বেশি জায়গা আছে, ccam সেটি হিসেবে একই কমান্ড আবার চালায়; আউটপুট দেয় শুধু সেই রানের, যেটি শেষ পর্যন্ত চলেছে ([কীভাবে সিদ্ধান্ত নেয়](/features/next#run-again-at-the-limit))। `-p` না থাকলে ccam থেমে যায় আর `ccam next --auto --continue` চালাতে বলে।

## কীভাবে কাজ করে

ccam দিয়ে চালু করলে Claude Code শুরু হওয়ার আগে বাড়তি লাগে প্রায় ৪ ms। ccam `~/.config/ccam/config.toml` পড়ে, অ্যাকাউন্টটি খুঁজে নেয়, অ্যাকাউন্ট ফোল্ডার আর তার গ্রুপগুলোর মধ্যের লিংক যাচাই করে, গ্রুপের MCP সার্ভারগুলো যোগ করে, সেশনটি লিখে রাখে, তারপর নিজের জায়গায় `claude` বসিয়ে দেয়। তখন `CLAUDE_CONFIG_DIR`-এ থাকে অ্যাকাউন্ট ফোল্ডার আর `CCAM_PROFILE`-এ অ্যাকাউন্টের নাম। `relay` বা [`auto_switch`](/features/auto-switch) চালু না করলে ccam-এর কিছুই চলতে থাকে না। প্রতিটি ধাপের ব্যাখ্যা আছে [ccam কীভাবে কাজ করে](/docs/how-it-works#starting-claude-code) পাতায়।

### Remote Control

`ccam work rc` (বা `ccam work remote-control`) `work` হিসেবে Claude Code-এর Remote Control চালু করে। Remote Control সেশন MCP সার্ভার পড়ে শুধু অ্যাকাউন্টের `.claude.json` থেকে, তাই অ্যাকাউন্টটি MCP সার্ভার শেয়ার করলে ccam আগে সেগুলো ওই ফাইলে কপি করার প্রস্তাব দেয় ([ccam দিয়ে Remote Control ব্যবহার](/guides/remote-control))।

## নিরাপত্তা ও বিশেষ ক্ষেত্র

- শেলে `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` বা `ANTHROPIC_AUTH_TOKEN` সেট থাকলে Claude Code অ্যাকাউন্টের নিজের লগইনের বদলে সেই key বা টোকেন ব্যবহার করতে পারে। তাই চালু করার আগে ccam স্ট্যান্ডার্ড এররে সতর্ক করে (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`)। ccam ভেরিয়েবলগুলো শুধু পড়ে; তবে [API key অ্যাকাউন্ট](/features/api) চালু করার সময় এগুলো মুছে দেয়।
- অচেনা নাম বা নম্বর দিলে ccam `no account "<name>"` দেখিয়ে থেমে যায়, আর `ccam list` দেখতে বলে। কোনো অ্যাকাউন্টই না থাকলে `ccam add <name>` দিয়ে একটি যোগ করতে বলে।
- শেয়ার করা কোনো পাথ সাধারণ ফাইল হয়ে গেলে, বা ভুল জায়গা নির্দেশ করলে, ccam `stopped because of share link problems:` দেখিয়ে থেমে যায়, সমস্যাগুলোর তালিকা দেয়, আর `ccam doctor --fix` চালাতে বলে। চালু করার সময় ccam কোনো ডেটা সরায় না।
- এই অ্যাকাউন্টের সঙ্গে কথোপকথনের ইতিহাস শেয়ার করে (একই গ্রুপ) এমন অন্য কোনো Claude Code সেশন একই ফোল্ডারে চলতে থাকলে ইতিহাস মিশে যেতে পারে বলে ccam সতর্ক করে, আর জিজ্ঞেস করে `Run anyway? [y/N]`। ফোল্ডার মেলানো হয় সিম্বলিক লিংক খুলে, আসল পাথ ধরে। টার্মিনাল না থাকলে (স্ট্যান্ডার্ড ইনপুট `/dev/null` থেকে এলেও টার্মিনাল নেই ধরা হয়), বা ব্যাকগ্রাউন্ডের কোনো জব থেকে চালালে, ccam সতর্কবার্তা দেখিয়ে চালিয়ে যায়। নতুন `-p` রান নিজের আলাদা কথোপকথন শুরু করে, তাই সতর্কবার্তা পায় না। আর `--version`, `--help` এবং যেসব সাবকমান্ড কোনো কথোপকথন খোলে না, যেমন `mcp`, `auth` বা `plugin`, সেগুলোর বেলায় ccam কিছুই যাচাই করে না।
- `--dry-run` দিলে এগুলো বাদ যায়: MCP সিঙ্ক, নতুন সার্ভারের নোটিস, `mcp list`-এর নোট, ইতিহাস যাচাই, সেশন চিহ্নিত করা, টার্মিনালের শিরোনাম আর শেষ ব্যবহারের সময়; exec-ও হয় না। তবে শেয়ার লিংক ঠিকই যাচাই করে, আর সাধারণভাবে চালু করার মতোই হারানো লিংক তৈরি করে।
- `work` আগে থেকেই চলতে থাকলে `ccam work rc` `.claude.json`-এ হাত দেয় না, সেটি জানায়, আর গ্রুপের সার্ভার ছাড়াই Remote Control চালু করে; সার্ভারগুলো কপি করতে সেশন শেষ হওয়ার পর আবার চালান। `--dry-run` দিলে বার্তাটি প্রিন্ট করে, কিন্তু জিজ্ঞেসও করে না, কপিও করে না।
- `mcp_strategy = "sync"` সেটিংয়ে সিঙ্ক ব্যর্থ হলে ccam প্রিন্ট করে `ccam: MCP sync failed (launching anyway): …`, আর Claude Code আগে থেকে থাকা সার্ভারগুলো নিয়েই চালু হয়।
- Windows-এ npm-এর ইনস্টল করা `claude.cmd` চলে `cmd.exe`-এ, পূর্ণ পাথ ও প্রতিটি আর্গুমেন্ট উদ্ধৃতিচিহ্নে মুড়ে, যাতে `cmd.exe` কোনোটিকেই নিজের সিনট্যাক্স (`&`, `%PATH%`) হিসেবে না পড়ে। লাইন ব্রেক আছে এমন আর্গুমেন্ট এভাবে পাঠানো যায় না, তাই ccam সেটি নেয় না, আর নেটিভ Claude Code ইনস্টল করার পরামর্শ দেয়।

## সম্পর্কিত

- [শর্টকাট কমান্ড](/features/shortcuts)
- [ফোল্ডার অনুযায়ী অ্যাকাউন্ট](/features/folder)
- [ড্যাশবোর্ড](/features/dashboard)
- [ccam কীভাবে কাজ করে](/docs/how-it-works)
- [ccam দিয়ে Remote Control ব্যবহার](/guides/remote-control)
- [কমান্ড রেফারেন্স](/docs/commands)
