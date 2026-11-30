---
title: "CLAUDE_CONFIG_DIR কী, কীভাবে কাজ করে"
description: "Claude Code-এ CLAUDE_CONFIG_DIR কী করে, ফোল্ডারে কী কী থাকে, macOS লগইন কোথায় রাখে, আর কোন ফাইল অ্যাকাউন্টগুলোর মধ্যে শেয়ার করা যায়।"
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` Claude Code-কে জানিয়ে দেয়, `~/.claude`-এর বদলে কোন ফোল্ডার ব্যবহার করতে হবে। অ্যাকাউন্টের নিজস্ব সবকিছু থাকে সেখানেই: লগইন, সেটিংস, MCP সার্ভার, প্লাগইন আর কথোপকথনের ইতিহাস। তাই ভেরিয়েবলটিতে আলাদা আলাদা ফোল্ডার দিলেই আলাদা আলাদা অ্যাকাউন্ট পেয়ে যান।

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIR কি আনুষ্ঠানিকভাবে সমর্থিত?

হ্যাঁ। Claude Code তার [এনভায়রনমেন্ট ভেরিয়েবলের](https://code.claude.com/docs/en/env-vars) তালিকায় এটিকে কনফিগ ফোল্ডার বদলানোর উপায় হিসেবে রেখেছে, সঙ্গে লিখেছে "useful for running multiple accounts side by side" (একাধিক অ্যাকাউন্ট পাশাপাশি চালাতে কাজে লাগে)। Claude Code-এর [অথেনটিকেশন গাইডেও](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) একাধিক অ্যাকাউন্টে লগইন করতে এটিই ব্যবহার করা হয়েছে। ভেরিয়েবলটি আপনি শেলে বা ইউজার সেটিংসে দিতে পারেন, তবে কোনো প্রকল্পের সেটিংসে নয়।

## ফোল্ডারে কী থাকে?

Claude Code 2.1.309 দিয়ে যাচাই করা:

| পাথ | কী থাকে | শেয়ার করা যায় |
| --- | --- | --- |
| `.credentials.json` | লগইন টোকেন (Linux, Windows), MCP-এর OAuth টোকেন | না |
| `.claude.json` | অ্যাকাউন্টের তথ্য, ইউজার MCP সার্ভার, প্রতিটি প্রকল্পের অবস্থা | না (MCP সার্ভার আলাদাভাবে) |
| `settings.json` | অনুমতি, হুক, মডেল, স্ট্যাটাস লাইন, প্লাগইন | হ্যাঁ |
| `CLAUDE.md` | গ্লোবাল নির্দেশনা | হ্যাঁ |
| `agents/`, `commands/`, `skills/`, `plugins/` | এক্সটেনশন | হ্যাঁ |
| `projects/` | `.jsonl` ফাইল হিসেবে কথোপকথন, প্রতিটি প্রকল্পের মেমোরি | হ্যাঁ |
| `history.jsonl` | প্রম্পটের ইতিহাস | হ্যাঁ |
| `sessions/`, `shell-snapshots/`, `cache/` ও আরও কিছু | চলার সময়ের অবস্থা | না |

## কোথায় সাধারণত ভুল হয়?

**`CLAUDE_CONFIG_DIR` না থাকলে `.claude.json` থাকে `~/.claude`-এর বাইরে।** তখন Claude Code ফাইলটি রাখে ফোল্ডারের পাশে, `~/.claude.json`-এ। এরপর `CLAUDE_CONFIG_DIR=~/.claude` ব্যবহার শুরু করলে Claude Code তখন `~/.claude/.claude.json` খোঁজে, আর আপনার অ্যাকাউন্ট খুঁজে পায় না। `ccam import` দুটি ফাইলকে লিংক করে এই সমস্যা মিটিয়ে দেয়। আগে কখনও `CLAUDE_CONFIG_DIR=~/.claude` দিয়ে চালানোর ফলে `~/.claude`-এর ভেতরে নিজস্ব একটি `.claude.json` থেকে গেলে ccam দুটি ফাইলই যেমন আছে তেমন রাখে এবং সে কথা জানিয়ে দেয়, কারণ কোনটি ঠিক, তা কেবল আপনিই জানেন।

**macOS-এ লগইন থাকে Keychain-এ, ফোল্ডারে নয়।** Claude Code লগইনটি রাখে `Claude Code-credentials` নামে। `CLAUDE_CONFIG_DIR` দেওয়া থাকলে নামের শেষে আরও যোগ হয় `-` এবং ফোল্ডারের পাথের SHA-256-এর প্রথম ৮টি hex অঙ্ক। Keychain আইটেমের অ্যাকাউন্ট নাম হয় `$USER`। ফলে আলাদা ফোল্ডার আলাদা Keychain এন্ট্রি পায়, আর কোনো ফোল্ডার সরালে বা তার নাম বদলালে সেটির লগইন হারিয়ে যায়। এ কারণেই macOS-এ `ccam rename` ফোল্ডারের নাম বদলায় না। Keychain লিখতে না দিলে Claude Code ফোল্ডারের ভেতরের `.credentials.json`-এ লগইন রাখে, যেমনটা [এর ডকুমেন্টেশনে](https://code.claude.com/docs/en/authentication#credential-management) বলা আছে।

**সব সাইন-ইন ফোল্ডারে থাকে না।** API key ছাড়া Claude Console-এর সাইন-ইন থাকে ফোল্ডারের বাইরে, তাই আলাদা ফোল্ডার দিয়েও এমন দুটি সাইন-ইন আলাদা রাখা যায় না। claude.ai লগইন আর API key অবশ্য প্রতিটি ফোল্ডারে আলাদাই থাকে।

## Windows-এ ফোল্ডারটি কোথায়?

ডিফল্টভাবে এটি `%USERPROFILE%\.claude`। লগইন থাকে এর ভেতরের `.credentials.json`-এ। তবে Claude Code-কে Windows Credential Manager ব্যবহার করতে বলা থাকলে লগইন থাকে সেখানে, macOS-এর মতোই ফোল্ডারের পাথ থেকে তৈরি একটি নামে। প্রতিটি বাড়তি অ্যাকাউন্টের জন্য `CLAUDE_CONFIG_DIR`-এ অন্য একটি ফোল্ডার দিন, ঠিক Linux ও macOS-এর মতো।

## ফোল্ডারগুলো কি ফাইল শেয়ার করতে পারে?

সিম্বলিক লিংক দিয়ে পারে: লিংক করা `settings.json` বা `projects/` ফোল্ডারের ভেতর দিয়েই Claude Code পড়ে ও লেখে, আর লিংকটিও অক্ষত রাখে। ব্যতিক্রম শুধু MCP সার্ভার, কারণ লগইন আর এই সার্ভারগুলো থাকে একই `.claude.json`-এ। তাই MCP সার্ভার লিংক না করে `--mcp-config` দিয়ে দিন।

ccam ঠিক এই নিয়মগুলোর ওপরই দাঁড়িয়ে আছে। ccam কীভাবে ফোল্ডার লিংক করে, তা [শেয়ারিং](/features/share) পাতায় দেখুন, আর পুরো চিত্রটি পাবেন [একাধিক অ্যাকাউন্টের গাইডে](/guides/multiple-claude-code-accounts)।
