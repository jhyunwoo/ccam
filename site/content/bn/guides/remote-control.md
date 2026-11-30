---
title: "ccam দিয়ে Remote Control ব্যবহার"
description: "ccam <name> rc দিয়ে যেকোনো অ্যাকাউন্ট হিসেবে Claude Code Remote Control চালান: কোন অপশন খাটে, ccam কেন শেয়ার করা MCP সার্ভার কপি করতে চায়, আর সমস্যার সমাধান।"
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` দিয়ে `work` অ্যাকাউন্ট হিসেবে Claude Code-এর Remote Control চালু হয়, ফলে claude.ai/code বা Claude মোবাইল অ্যাপ থেকে এই কম্পিউটারের সেশনগুলো নিয়ন্ত্রণ করতে পারেন। কমান্ডটি `claude rc`-এর মতোই কাজ করে, পার্থক্য শুধু একটি: অ্যাকাউন্টটি MCP সার্ভার শেয়ার করলে ccam একবার জিজ্ঞেস করে, সেগুলো অ্যাকাউন্টের `.claude.json`-এ কপি করবে কি না। কারণ Remote Control-এর সেশনগুলো সার্ভারের তালিকা পড়ে শুধু ওই ফাইল থেকেই।

## চালু করুন

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` চালালে Remote Control `work` অ্যাকাউন্ট হিসেবে চালু হয়, আর `ccam 2 rc` চালালে `ccam list`-এর ২ নম্বর অ্যাকাউন্ট হিসেবে। `remote-control` হলো `rc`-এর পুরো নাম। [শর্টকাটও](/features/shortcuts) একইভাবে কাজ করে: `ccwork rc` মানে `ccam work rc`। যে ফোল্ডারে কাজ করতে চান, কমান্ডটি সেখানে চালান। তারপর claude.ai/code বা Claude অ্যাপ খুলুন; সেখানে `work`-এর সেই একই Claude অ্যাকাউন্টে সাইন ইন করা থাকতে হবে।

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

`rc`-এর পরের অপশনগুলো হুবহু Remote Control-এর কাছে যায়: `--name laptop` claude.ai/code-এ দেখানো সেশনের নাম ঠিক করে, আর `--spawn worktree` প্রতিটি নতুন সেশন তার নিজের git worktree-তে চালু করে ([Remote Control-এর অপশন](#remote-control-options))।

```sh
ccam --dry-run work rc
```

অ্যাকাউন্টের আগে `--dry-run` দিলে কমান্ডটি চলে না, শুধু প্রিন্ট হয় ([ccam-এর অপশন](#ccam-options-and-settings))।

## অপশন

এখানে দুই ধরনের অপশন একসঙ্গে আসে। ccam-এর নিজের অপশন বসে অ্যাকাউন্টের নামের আগে, অথবা থাকে ccam-এর সেটিংসে। Remote Control-এর অপশন বসে `rc`-এর পরে, আর হুবহু Claude Code-এর কাছে পৌঁছায়।

### ccam-এর অপশন ও সেটিংস

| অপশন বা সেটিং | কী করে | ডিফল্ট |
| --- | --- | --- |
| `--dry-run` (অ্যাকাউন্টের আগে) | এনভায়রনমেন্ট ও কমান্ড প্রিন্ট করে, আর MCP নিয়ে কোনো নোটিশ থাকলে সেটিও। কিছু জিজ্ঞেসও করে না, কপিও করে না | বন্ধ |
| `~/.config/ccam/config.toml`-এর একেবারে ওপরে `mcp_strategy = "sync"` | প্রতিবার চালু করার আগে গ্রুপের সার্ভারগুলো `.claude.json`-এ কপি করে, Remote Control হোক বা না হোক, তাই কখনও কিছু জিজ্ঞেস করতে হয় না | `"flag"` |
| `ccam group leave <group> work` | যে গ্রুপ অ্যাকাউন্টটির সঙ্গে MCP শেয়ার করে, সেখান থেকে অ্যাকাউন্টটিকে বের করে আনে। গ্রুপের সার্ভারগুলো অ্যাকাউন্টের নিজের সার্ভার হিসেবে তার `.claude.json`-এ কপি হয়, তাই Remote Control সেগুলো পায়, আর ccam কিছু জিজ্ঞেসও করে না; `--fresh` দিলে অ্যাকাউন্টটি শুরু করে শুধু নিজের সার্ভারগুলো নিয়ে | `default`-এ থাকে |

অ্যাকাউন্টটি MCP সার্ভার শেয়ার করলে, আর তার `.claude.json`-এ গ্রুপের বর্তমান তালিকা না থাকলে বা কপি করা কোনো সার্ভার সেখান থেকে হারিয়ে গেলে ccam জিজ্ঞেস করে `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`। `y` দিলে সার্ভারগুলো কপি হয়; `N` বা Enter দিলে সেগুলো ছাড়াই চালু হয়।

### Remote Control-এর অপশন

`rc`-এর পরের সবকিছু Claude Code-এর। নিচের অপশনগুলো Claude Code 2.1.304-এর `claude remote-control`-এর; আপনার সংস্করণের তালিকা দেখতে চালান `ccam work rc --help`।

| অপশন | কী করে |
| --- | --- |
| `--name <name>` | claude.ai/code-এ দেখানো সেশনের নাম |
| `--remote-control-session-name-prefix <prefix>` | স্বয়ংক্রিয়ভাবে তৈরি সেশন-নামের শুরুর অংশ (ডিফল্ট: হোস্টের নাম) |
| `-c`, `--continue` | এই ফোল্ডারের জন্য Remote Control সবশেষে যে সেশনটি রেকর্ড করেছে, প্রায় ৪ ঘণ্টার মধ্যে হলে তাতে আবার যুক্ত হয় |
| `--session-id <id>` | নির্দিষ্ট একটি সেশনে আবার যুক্ত হয় |
| `--permission-mode <mode>` | নতুন সেশনের permission mode: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` বা `plan` |
| `--spawn <mode>` | `same-dir` (ডিফল্ট), `worktree` (প্রতিটি সেশনের জন্য একটি git worktree) বা `session` (একটিই সেশন; সেটি শেষ হলে Remote Control-ও বন্ধ হয়) |
| `--capacity <N>` | `same-dir` ও `worktree` মোডে একসঙ্গে সর্বোচ্চ কতগুলো সেশন চলবে (ডিফল্ট ৩২) |
| `--[no-]create-session-in-dir` | শুরুতেই চলতি ফোল্ডারে প্রথম একটি সেশন তৈরি করে (ডিফল্টভাবে চালু) |
| `--[no-]chrome` | নতুন সেশনের জন্য Claude in Chrome (ডিফল্টভাবে বন্ধ) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | ডিবাগ ও বিস্তারিত আউটপুট |

Claude Code যেভাবে তার কমান্ড খুঁজে বের করে, ccam-ও সেভাবেই করে: অপশনগুলোকে তাদের মানসহ পেরিয়ে যায়। তাই `ccam work rc --name laptop` আর `ccam work --model opus rc` দুটোই Remote Control চালু করে। ccam যে অপশন চেনে না, সেটিকে মান ছাড়া অপশন বলে ধরে নেয়। তাই নিরাপদ থাকতে অ্যাকাউন্টের নামের ঠিক পরেই `rc` লিখুন।

## ccam কী করে

চালু হওয়ার ধাপগুলো স্বাভাবিক পথেই চলে ([অ্যাকাউন্ট বদল](/features/launch)), শুধু MCP-র ধাপে একটি পরিবর্তন আছে:

<!-- motion:launch-rc -->

1. অন্য যেকোনো বার চালু করার মতোই ccam অ্যাকাউন্টটি খুঁজে নেয়, তার শেয়ার লিংক যাচাই করে, আর `claude` কোথায় আছে তা বের করে।
2. কমান্ডটি `rc` বা `remote-control` বলে চিনতে পেরে `--mcp-config` বাদ দেয়।
3. অ্যাকাউন্টটি MCP সার্ভার শেয়ার করলে গ্রুপের `mcp.json`-কে `~/.local/state/ccam/mcp/work/`-এর `sync-stamp`-এর সঙ্গে মিলিয়ে দেখে, আর গ্রুপের প্রতিটি সার্ভার এখনও `.claude.json`-এ আছে কি না, তা-ও যাচাই করে। `.claude.json`-এ আগে থেকেই বর্তমান সার্ভারগুলো থাকলে, বা গ্রুপে কোনো সার্ভারই না থাকলে, সোজা ৬ নম্বর ধাপে চলে যায়।
4. তা না হলে সেশনগুলো কোন কোন সার্ভার পাবে না, সেগুলোর নাম জানায়:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. `y` দিলে `.claude.json`-এর একটি ব্যাকআপ রাখে, Claude Code-এর নিজের লক নেয়, গ্রুপের সার্ভারগুলো `mcpServers`-এ যোগ করে, আর অ্যাকাউন্টের অন্য সার্ভারগুলো যেমন আছে রেখে দেয়। গ্রুপের কোনো সার্ভারের নামে অ্যাকাউন্টের নিজের একটি সার্ভার থাকলে ccam অ্যাকাউন্টেরটিই রাখে এবং সে কথা জানায়। `N` দিলে, টার্মিনাল না থাকলে, বা অ্যাকাউন্টটি চলতে থাকলে কিছুই বদলায় না, আর সেটিও জানিয়ে দেয়:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. সেশনটি রেকর্ড করে, `CLAUDE_CONFIG_DIR`-এ অ্যাকাউন্টের ফোল্ডার বসায়, তারপর `exec` দিয়ে নিজের জায়গায় `claude rc` চালু করে।

এরপর Remote Control একটি সার্ভার হিসেবে চলতে থাকে। আপনার জন্য এটি যে সেশনই চালু করুক, সেটি ওই প্রসেসের চাইল্ড, তাই সেশনটি চলে `work` হিসেবে: `work`-এর লগইন, সেটিংস ও কথোপকথনের ইতিহাস নিয়ে, আর খরচ হয় `work`-এর ব্যবহারের সীমা থেকে। ccam-এর চালু করা Remote Control সার্ভার যতক্ষণ চলে, ccam ততক্ষণ অ্যাকাউন্টটিকে চলমান বলে ধরে। সাধারণ `claude remote-control` দিয়ে চালু করা সার্ভার শুধু ততক্ষণই চলমান বলে গণ্য হয়, যতক্ষণ তাতে কোনো সেশন থাকে; যে সার্ভারে এখনও কোনো সেশন নেই, ccam সেটি দেখতে পায় না।

ড্রাই রানে পার্থক্যটি চোখে পড়ে। সাধারণভাবে চালু করলে গ্রুপের সার্ভারগুলো একটি আর্গুমেন্ট হিসেবে যায়, Remote Control-এ যায় না:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## কেন এভাবে কাজ করে

**Remote Control `--mcp-config` নেয় না।** সাধারণভাবে চালু করার সময় ccam গ্রুপের সার্ভারগুলো `--mcp-config=<path>` হিসেবে Claude Code-কে দেয়, আর Claude Code-এর ফাইলে কখনও লেখে না। কিন্তু `claude remote-control` কমান্ডের নামের আগে এই অপশন দিলে মানে না, আর নামের পরে দিলেও নেয় না। তাই ccam 0.6.0-এর আগে, যে অ্যাকাউন্টই MCP সার্ভার শেয়ার করত, তাতে `ccam work rc` ব্যর্থ হতো। এখন ccam অপশনটি বাদ দেয়।

**এর সেশনগুলো সার্ভার পড়ে শুধু `.claude.json` থেকে।** Remote Control যে সেশনগুলো চালু করে, সেগুলো কমান্ড লাইনের অপশন পায় না। ইউজার MCP সার্ভার তারা খুঁজে পায় একটিই জায়গায়: অ্যাকাউন্টের `.claude.json`-এ। ওই ফাইলে অ্যাকাউন্টের লগইনের তথ্য আর প্রতিটি ফোল্ডারের অবস্থাও থাকে, তাই `settings.json`-এর মতো একে শেয়ার করা কপির সঙ্গে লিংক করা যায় না। সেশনগুলোকে শেয়ার করা তালিকা দেওয়ার একমাত্র উপায় হলো সার্ভারগুলো এই ফাইলে কপি করা।

**লেখার আগে ccam জিজ্ঞেস করে।** ডিফল্ট ফ্ল্যাগ কৌশলে চালু করার সময় ccam `.claude.json`-এ হাত দেয় না। শুধু Remote Control চালু করার সময়ই ccam-কে ওই ফাইলে লিখতে হয়, তাই আগে জিজ্ঞেস করে, ব্যাকআপ রাখে, আর `mcpServers` ছাড়া আর কিছুতে হাত দেয় না। (চালু করার বাইরেও কয়েকটি কাজ সেখানে লেখে: MCP শেয়ারিং থেকে বেরিয়ে যাওয়া বা তাতে যোগ দেওয়া, আর `ccam mcp import`; তাদের পরিকল্পনাতেই সে কথা বলা থাকে।)

**অ্যাকাউন্ট চলার সময় ccam লেখে না।** সেশন চলাকালে Claude Code `.claude.json` নতুন করে লেখে, তাই বাইরে থেকে করা পরিবর্তন হয় হারিয়ে যেত, নয়তো চাপা পড়ত। এ কারণে অ্যাকাউন্টের কোনো সেশন চলতে থাকলে ccam কপি করে না, সেটি অন্য কোনো Remote Control সার্ভার হোক বা ccam ছাড়া চালু করা Claude Code।

**প্রতিটি পরিবর্তনে একবারই জিজ্ঞেস করে।** কপির পরে `sync-stamp`-এ গ্রুপের `mcp.json`-এর পরিবর্তনের সময় লেখা থাকে। ccam আবার জিজ্ঞেস করে শুধু ওই ফাইল বদলালে (যেমন `ccam mcp add`-এর পরে), অথবা কপি করা কোনো সার্ভার `.claude.json` থেকে হারিয়ে গেলে। `N` দিলে কোনো কপি তৈরি হয় না, তাই Remote Control যতবার চালু করবেন, ততবারই জিজ্ঞেস করে।

**`ccam mcp` কপিগুলো হালনাগাদ রাখে।** নাম মিলে গেলে `--mcp-config`-এর চেয়ে `.claude.json`-এর এন্ট্রিই প্রাধান্য পায়, তাই পুরোনো কপি থাকলে সাধারণ চালুতেও নতুন সংজ্ঞাটি চাপা পড়ে যেত। সে কারণে `ccam mcp add`, `add-json`, `remove` ও `import`, আর `ccam migrate`, চলছে না এমন প্রতিটি অ্যাকাউন্টের কপি হালনাগাদ করে, আর কোনো কপি বদলালে সে কথা জানায়:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**টার্মিনাল না থাকলে উত্তর 'না'।** Remote Control প্রায়ই চলে কোনো স্ক্রিপ্ট, সার্ভিস বা `nohup` থেকে, যেখানে উত্তর দেওয়ার কেউ থাকে না। তখন ccam অপেক্ষা না করে সার্ভারগুলো ছাড়াই চালু করে।

## সমস্যা ও সমাধান

### Remote Control সেশনে শেয়ার করা MCP সার্ভারগুলো নেই

প্রশ্নের উত্তরে `N` দেওয়া হয়েছিল, টার্মিনাল ছিল না, অথবা অ্যাকাউন্টটি চলছিল। Remote Control বন্ধ করুন, অ্যাকাউন্টের অন্য সেশনগুলোও বন্ধ করুন, তারপর টার্মিনালে আবার `ccam work rc` চালিয়ে `y` দিন। এই প্রশ্ন আর দেখতে না চাইলে `~/.config/ccam/config.toml`-এ `mcp_strategy = "sync"` দিন। সেশন চলার সময় তার সার্ভারের তালিকা বদলায় না, তাই কপির পরে নতুন সেশন শুরু করুন।

### "Account work is running, so its .claude.json is left alone"

`work`-এর কোনো সেশন এখনও খোলা আছে: সাধারণ `ccam work`, কোনো শর্টকাট, বা অন্য কোনো Remote Control সার্ভার। সেটি থেকে বেরিয়ে আবার `ccam work rc` চালান। অন্য অ্যাকাউন্টের চালানো সেশন এখানে গোনা হয় না।

### ccam প্রতিবার জিজ্ঞেস করে

আপনি এখনও সার্ভারগুলো কপি করেননি। একবার `y` দিন, অথবা `mcp_strategy = "sync"` সেট করুন। Remote Control-এ এই সার্ভারগুলো একেবারেই না চাইলে সার্ভারগুলো না রেখেই অ্যাকাউন্টটির সঙ্গে MCP শেয়ার করা বন্ধ করুন: `ccam group leave default work --fresh`। অথবা MCP রাখুন আলাদা একটি গ্রুপে, যেখানে এই অ্যাকাউন্ট নেই। শুধু `ccam group leave` দিলে গ্রুপের সার্ভারগুলো অ্যাকাউন্টের `.claude.json`-এ কপি হয়, ফলে Remote Control সেগুলো পেয়ে যায়।

### `ccam work rc` সঙ্গে সঙ্গে `--mcp-config` নিয়ে ত্রুটি দেখিয়ে থেমে যায়

আপনার ccam 0.6.0-এর চেয়ে পুরোনো, আর সেটি Remote Control-কে `--mcp-config` পাঠায়। `ccam update` চালান। হালনাগাদ ccam-এ একই ত্রুটির মানে, `rc`-এর আগে ccam-এর অচেনা কোনো অপশন মানসহ বসেছে, আর ccam সেই মানটিকেই কমান্ড ভেবে নিয়েছে। অ্যাকাউন্টের নামের ঠিক পরেই `rc` লিখুন।

### `ccam mcp` দিয়ে করা পরিবর্তন Remote Control-এ পৌঁছায় না

`ccam mcp add` ও `remove` শুধু চলছে না এমন অ্যাকাউন্টগুলোতেই কপি হালনাগাদ করে, আর সে কথা জানিয়েও দেয়: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Remote Control বন্ধ করে আবার চালু করুন; ccam বদলে যাওয়া `mcp.json` দেখে আবার জিজ্ঞেস করবে।

### গ্রুপের সার্ভারের বদলে আমার নিজের সার্ভার ব্যবহার হচ্ছে

গ্রুপের কোনো সার্ভারের নামে অ্যাকাউন্টের নিজের একটি সার্ভার থাকলে কপি করার সময় সেটি যেমন আছে তেমনই থাকে, আর ccam সে কথা জানায়: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`। গ্রুপেরটি ব্যবহার করতে অ্যাকাউন্টেরটি সরিয়ে দিন (`claude mcp remove -s user <name>`)। আপনার সংস্করণটি সব অ্যাকাউন্টকে দিতে চাইলে `ccam mcp import work <server> --force` দিয়ে সেটি গ্রুপে নিয়ে যান। `.claude.json`-এর ব্যাকআপ থাকে `~/.local/state/ccam/mcp/work/backups/`-এ, যেখানে সবচেয়ে নতুন পাঁচটি রাখা হয়।

### কপি করা সার্ভারগুলো সরাতে চাই

`ccam mcp remove <server>` একটি সার্ভার গ্রুপ থেকে আর প্রতিটি কপি থেকে সরিয়ে দেয়। কপির আগের অবস্থায় ফিরতে চাইলে, অ্যাকাউন্টের কোনো সেশন চলছে না এমন সময়ে `~/.local/state/ccam/mcp/work/backups/` থেকে সবচেয়ে নতুন ব্যাকআপটি ফিরিয়ে আনুন।

### Remote Control জানতে চায় ফোল্ডারটি বিশ্বস্ত কি না, অথবা টার্মিনাল ছাড়া বেরিয়ে যায়

কোন ফোল্ডার বিশ্বস্ত, তা প্রতিটি অ্যাকাউন্টের `.claude.json`-এ আলাদা করে লেখা থাকে। তাই `personal` হিসেবে যে ফোল্ডারকে বিশ্বস্ত বলেছেন, `work`-এর কাছে সেটি নতুন। ওই ফোল্ডারে একবার `ccam work` চালিয়ে সম্মতি দিন, তারপর সেখানে Remote Control চালু করুন।

### "You must be logged in with a Claude account that has a subscription"

Remote Control-এর জন্য Claude সাবস্ক্রিপশনের লগইন লাগে। `ccam list`-এ অ্যাকাউন্টের ইমেইল দেখে নিন, আর দরকার হলে `ccam login work` দিয়ে আবার সাইন ইন করুন।

### ফোনে সেশনটি দেখা যায় না

Claude অ্যাপ বা claude.ai/code অন্য একটি Claude অ্যাকাউন্টে সাইন ইন করা আছে। `ccam list`-এ `work`-এর জন্য যে ইমেইল দেখায়, তার সঙ্গে মিলিয়ে দেখুন।

### ccam সতর্ক করে: এই ফোল্ডারে অন্য একটি Claude Code সেশন কথোপকথনের ইতিহাস শেয়ার করছে

একই ইতিহাস-গ্রুপের অন্য একটি অ্যাকাউন্ট একই ফোল্ডারে চলছে। দুটি অ্যাকাউন্ট থেকে একই কথোপকথন চালিয়ে গেলে ইতিহাস জট পাকিয়ে যেতে পারে। দুটি সেশন আলাদা আলাদা কথোপকথনে কাজ করবে, এমন হলে তবেই `y` দিন; নইলে Remote Control অন্য কোনো ফোল্ডারে চালু করুন।

## সম্পর্কিত

- [অ্যাকাউন্ট বদল](/features/launch)
- [শেয়ার করা MCP সার্ভার](/features/mcp)
- [অ্যাকাউন্টগুলোর মধ্যে শেয়ার](/features/share)
- [অ্যাকাউন্ট যোগ করা](/features/accounts)
