---
title: "API key অ্যাকাউন্ট"
description: "ccam add --api Anthropic-এর API বা কোনো গেটওয়ের জন্য API key অ্যাকাউন্ট যোগ করে; key চালু করার সময় ভেরিয়েবল বা কমান্ড থেকে পড়া হয়, কখনও সংরক্ষিত হয় না।"
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

API key অ্যাকাউন্ট Claude-এর সাবস্ক্রিপশন লগইনের বদলে API key দিয়ে Claude Code চালু করে। key-টি হতে পারে Anthropic-এর API-এর, অথবা একই Messages ফরম্যাট বোঝে এমন যেকোনো এন্ডপয়েন্টের, যেমন LiteLLM বা OpenRouter গেটওয়ে। ccam key সংরক্ষণ করে না। অ্যাকাউন্টটি যতবার চালু হয়, ccam ততবার কোনো এনভায়রনমেন্ট ভেরিয়েবল বা পাসওয়ার্ড ম্যানেজারের মতো কোনো কমান্ড থেকে key পড়ে নেয়, আর সেটি শুধু ওই Claude Code প্রসেসকেই দেয়।

## ব্যবহার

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

API key অ্যাকাউন্টও অন্য যেকোনো অ্যাকাউন্টের মতো গ্রুপে যোগ দেয় (ডিফল্টভাবে `default` গ্রুপে, যা সেটিংস, `CLAUDE.md`, এক্সটেনশন ও MCP সার্ভার শেয়ার করে), আর শর্টকাট, `ccam folder` ও `ccam ext`-এর সঙ্গেও কাজ করে।

## অপশন

| অপশন | কী করে | ডিফল্ট |
| --- | --- | --- |
| `--api` | লগইনের বদলে API key অ্যাকাউন্ট যোগ করে | বন্ধ |
| `--key-from env:NAME` | এনভায়রনমেন্ট ভেরিয়েবল `NAME` থেকে key পড়ে | |
| `--key-from command:COMMAND` | `COMMAND` চালায় (`sh -c` দিয়ে, বা Windows-এ যেমন লিখেছেন তেমনভাবে `cmd /d /s /c "…"`-এর ভেতরে, উদ্ধৃতিচিহ্নসহ), আর তার প্রিন্ট করা প্রথম লাইনটি নেয় | |
| `--base-url <url>` | এন্ডপয়েন্ট (`ANTHROPIC_BASE_URL`) | Anthropic-এর API |
| `--auth api-key\|bearer` | key পাঠায় `ANTHROPIC_API_KEY` (`x-api-key`) হিসেবে, অথবা `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, যা গেটওয়েগুলো সাধারণত চায়) হিসেবে | `api-key` |
| `--model <model>` | মডেল (`ANTHROPIC_MODEL`) | Claude Code-এর ডিফল্ট |

সেটিংসগুলো থাকে `config.toml`-এ:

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

## কীভাবে কাজ করে

অ্যাকাউন্টটি প্রতিবার চালু হওয়ার সময়, সাধারণ যাচাইগুলোর পরে আর Claude Code শুরু হওয়ার আগে:

1. ccam key পড়ে: `env:` হলে এনভায়রনমেন্ট থেকে, `command:` হলে কমান্ডটি চালিয়ে, ৩০ সেকেন্ডের টাইমআউট দিয়ে। কমান্ডটি টার্মিনালে পাসওয়ার্ড চাইতে পারে; তার ত্রুটির আউটপুটও টার্মিনালেই আসে। key খালি হলে চালু করা থেমে যায়, আর বার্তায় বলা থাকে key কোথায় পাওয়ার কথা ছিল।
2. Claude Code কীভাবে সাইন ইন করবে বা কোন প্রোভাইডার ব্যবহার করবে, তা ঠিক করে এমন যেকোনো ভেরিয়েবল আগে থেকে সেট করা থাকলে ccam সেটি সরিয়ে দেয়:
   - key ও টোকেন: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - এন্ডপয়েন্ট: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - প্রোভাইডার বাছাইয়ের সুইচ: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`।

   ফলে অন্য কোনো কাজের জন্য শেলে সেট করা key এই অ্যাকাউন্টে পৌঁছাতে পারে না, আর কোনো সাবস্ক্রিপশন লগইনও এর key-এর ওপর অগ্রাধিকার পায় না।
3. দেওয়া থাকলে `ANTHROPIC_BASE_URL` ও `ANTHROPIC_MODEL` সেট করে, আর key-টি বসায় `ANTHROPIC_API_KEY` বা `ANTHROPIC_AUTH_TOKEN`-এ।

সাবস্ক্রিপশন লগইনের অ্যাকাউন্টগুলো আগের মতোই যে এনভায়রনমেন্ট পায়, সেটিই রাখে। ইন্টারঅ্যাকটিভ সেশনে Claude Code একবার জিজ্ঞেস করতে পারে, এনভায়রনমেন্টে পাওয়া key-টি ব্যবহার করবে কি না।

## Setup-token অ্যাকাউন্ট

`claude setup-token` একটি Claude সাবস্ক্রিপশনের জন্য দীর্ঘ মেয়াদের একটি টোকেন প্রিন্ট করে, এমন কম্পিউটারের জন্য যেখানে ব্রাউজারে সাইন ইন করা যায় না। ccam এমন একটি টোকেন দিয়েও অ্যাকাউন্ট চালু করতে পারে:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

API key-এর মতোই ccam টোকেন সংরক্ষণ করে না। প্রতিবার চালুর সময় সেটি পড়ে নেয়, আগে থেকে সেট করা একই ভেরিয়েবলগুলো সরিয়ে দেয়, তারপর ওই Claude Code-কে `CLAUDE_CODE_OAUTH_TOKEN` হিসেবে দেয়।

- ব্যবহারের এন্ডপয়েন্ট এমন টোকেনে সাড়া দেয় না। `ccam usage` দেখায় শুধু সেটুকু, যা Claude Code স্ট্যাটাস লাইনে বা সীমায় পৌঁছানোর সময় জানিয়েছে; তার আগে দেখায় `usage not known yet`।
- স্বয়ংক্রিয় বাছাই অ্যাকাউন্টটি নেয় শুধু তখনই, যখন তার ৫ ঘণ্টার ব্যবহার জানা, আর শুধু `--cross-org` বা `cross_org = true` থাকলে, কারণ টোকেনটি কার সাবস্ক্রিপশনের, তা ccam বুঝতে পারে না। `auto_switch` কখনও কোনো সেশন এই অ্যাকাউন্টে বা এই অ্যাকাউন্ট থেকে সরায় না।

## নিরাপত্তা ও বিশেষ ক্ষেত্র

- key কখনও `config.toml`, কোনো ক্যাশ বা লগে লেখা হয় না, আর `ccam --dry-run gw` key পড়ে না: ড্রাই রানে `command:` সোর্স চালানো হয় না। তার বদলে ড্রাই রান দেখায় এন্ডপয়েন্ট, মডেল আর key কোথা থেকে আসবে:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  চালু করার সময় আগে থেকে সেট করা যে ভেরিয়েবল সরানো হবে, সেটি শুরুতে `env -u <name>` হিসেবে দেখায়। `env:` সোর্সের ভেরিয়েবল খালি হলে ড্রাই রানও ঠিক সেভাবেই ব্যর্থ হয়, যেভাবে আসলে চালু করলে ব্যর্থ হতো।
- `env:` সোর্স হলে `ccam add --api` সেটি সঙ্গে সঙ্গেই যাচাই করে, আর ভেরিয়েবল খালি থাকলে সতর্ক করে; `command:` সোর্স অবশ্য চালু করার আগে চালানো হয় না।
- API key অ্যাকাউন্টের কোনো লগইন নেই, তাই `ccam login` ও `ccam logout` এমন অ্যাকাউন্টে কাজ করে না। `ccam doctor` এর এন্ডপয়েন্ট ও key-এর সোর্স দেখায়, আর `env:` ভেরিয়েবল খালি হলে সতর্ক করে।
- `ccam usage` এমন অ্যাকাউন্টের জন্য দেখায় `no limits (API)`। `ccam next --auto`, `--fallback` ও `ccam pick` শুধু সাবস্ক্রিপশন অ্যাকাউন্টগুলোর মধ্যে থেকে বেছে নেয়, কারণ API key-এর ক্ষেত্রে তুলনা করার মতো কোনো ৫ ঘণ্টার বা সাপ্তাহিক সীমা নেই।
- শেয়ার করা `settings.json`-এ `env` ব্লক বা `apiKeyHelper` থাকলে তা গ্রুপের প্রতিটি অ্যাকাউন্টে খাটে, API key অ্যাকাউন্টেও। প্রোভাইডারের সেটিংস শেয়ার করা সেটিংসের বাইরে রাখুন, অথবা API key অ্যাকাউন্টটিকে `settings` শেয়ার করে না এমন কোনো গ্রুপে রাখুন।
- key বা টোকেন তার অ্যাকাউন্টের কাছেই থাকে: এই অ্যাকাউন্টের কোনো সেশনের ভেতর থেকে অন্য অ্যাকাউন্ট চালু করলে ccam সেটি এগিয়ে দেয় না।

## সম্পর্কিত

- [অ্যাকাউন্ট যোগ করা](/features/accounts)
- [অ্যাকাউন্ট বদল](/features/launch)
- [কমান্ড রেফারেন্স](/docs/commands)
