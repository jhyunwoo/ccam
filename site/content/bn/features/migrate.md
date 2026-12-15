---
title: "আগের সেটআপ কপি করা"
description: "ccam migrate দিয়ে আগে থেকে থাকা ~/.claude-এর সেটিংস, CLAUDE.md, এক্সটেনশন ও MCP সার্ভার একটি ccam গ্রুপে কপি করুন।"
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

ccam-এর আগে থেকেই Claude Code ব্যবহার করে থাকলে আপনার সেটআপ আছে `~/.claude` আর `~/.claude.json`-এ। `ccam migrate` সেটি একটি শেয়ার গ্রুপে কপি করে, ফলে গ্রুপের মাধ্যমে ওই আইটেমগুলো শেয়ার করে এমন প্রতিটি অ্যাকাউন্ট আপনার এখনকার সেটআপ নিয়েই শুরু করে। উৎস ফোল্ডারটি ccam শুধু পড়ে, আর সাধারণ `claude` আগের মতোই চলে। প্রথম `ccam add`-এর পরে কমান্ডটি একবার চালান; `~/.claude.json`-এ MCP সার্ভার থাকলে প্রথম `ccam add` তার পরামর্শে সেগুলোর নাম জানিয়ে দেয়।

এরপর [ড্যাশবোর্ড](/features/dashboard#copying-what-claude-gained) নিজেই `~/.claude`-এর ওপর নজর রাখে: কোনো টুল সেখানে স্কিল, প্লাগইন বা MCP সার্ভার ইনস্টল করলে ড্যাশবোর্ড নতুন জিনিসগুলো সব অ্যাকাউন্টে কপি করার প্রস্তাব দেয়। হাতে কপি করতে হলে, আইটেম ধরে ধরে বা আপনার দেওয়া নামের গ্রুপে, `ccam migrate`-ই উপায়।

## ব্যবহার

### চেকলিস্ট দেখে কপি করা

```sh
ccam migrate
```

`ccam migrate` চালালে `~/.claude` থেকে `default` গ্রুপে কপি হয়। টার্মিনালে চালালে, আর কোনো আইটেম অপশন বা `--yes` না দিলে, ccam আগে একটি চেকলিস্ট দেখায়:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space (বা `x`) চাপলে কার্সরের নিচের আইটেমটি বাছা হয় বা বাদ যায়। অ্যারো কী বা `j`/`k` দিয়ে ওপরে-নিচে যান, Enter চাপলে পরিকল্পনা দেখায়, আর Esc, `q` বা Ctrl+C চাপলে প্রিন্ট হয় `Cancelled.`। উৎসে যে আইটেমের কিছুই নেই, তার পাশে লেখা থাকে `not found`। সব আইটেম থেকে টিক তুলে দিলে ccam `Nothing selected.` প্রিন্ট করে থেমে যায়।

তারপর ccam পরিকল্পনাটি প্রিন্ট করে, আর কপি করার আগে জিজ্ঞেস করে:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

গ্রুপের প্রভাব পড়ে শুধু তার নিজের অ্যাকাউন্টগুলোতে, আর তাও শুধু তার শেয়ার করা আইটেমগুলোতে, তাই সারাংশে গ্রুপের অ্যাকাউন্টগুলোর তালিকা থাকে। কপি করা কোনো আইটেম গ্রুপটি শেয়ার না করলে, বা কিছু অ্যাকাউন্ট গ্রুপে না থাকলে, ccam সেটি বদলানোর কমান্ডগুলোও প্রিন্ট করে: `ccam group set <group> --add <items>` আর `ccam group join <group> <accounts>`।

### পরিকল্পনা আগে দেখে নেওয়া

```sh
ccam --dry-run migrate
```

`--dry-run` পরিকল্পনাটি প্রিন্ট করে, আর কোনো প্রশ্ন বা কপির আগেই থেমে যায়। চেকলিস্ট তখনও আসে, তাই কোনো বাছাইয়ের ফল কী হবে, তা আগে দেখে নিতে পারেন।

### চেকলিস্ট ছাড়া আইটেম বেছে নেওয়া

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

আইটেম অপশন দিলে ccam শুধু সেই আইটেমগুলোই কপি করে, চেকলিস্ট দেখায় না:

- `--settings`: `settings.json`;
- `--memory`: গ্লোবাল `CLAUDE.md`;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` ও `rules/`;
- `--mcp`: ইউজার MCP সার্ভার (`.claude.json`-এর `mcpServers`);
- `--history`: কথোপকথনের ইতিহাস (`projects/` ও `history.jsonl`)।

`-y` বা `--yes` দিলে ccam জিজ্ঞেস না করেই কপি করে, আর দ্বন্দ্ব হলে গ্রুপের কপি রাখে। কোনো আইটেম অপশন না দিলে, আর চেকলিস্টও না এলে (টার্মিনাল না থাকায়, বা `--yes` দেওয়ায়), ccam কথোপকথনের ইতিহাস ছাড়া সবকিছু কপি করে। ইতিহাস ডিফল্টভাবে বাদ থাকে, কারণ `projects/` অনেক বড় হতে পারে।

### অন্য ফোল্ডার থেকে বা অন্য গ্রুপে কপি করা

```sh
ccam migrate ~/.claude-work --group work
```

কোন Claude Code ফোল্ডার থেকে কপি হবে, তা ফোল্ডার আর্গুমেন্টে দিন; না দিলে ccam `~/.claude` নেয়। কোন গ্রুপে কপি হবে, তা `-g` বা `--group` দিয়ে দিন; না দিলে `default`। `on`, `off`, `local` ও `none` নামগুলো ccam ফিরিয়ে দেয়, যেমন `"off" cannot be a group name` দেখিয়ে।

## কীভাবে কাজ করে

কিছু কপি করার আগে ccam পুরো একটি পরিকল্পনা তৈরি করে: আইটেমগুলো বেছে নেয়, উৎস আর গ্রুপ পড়ে, তারপর প্রতিটি পাথের পরিকল্পনা করে। আপনি সম্মতি না দেওয়া পর্যন্ত কিছুই লেখা হয় না।

1. **উৎস খোঁজা।** পাথটি না থাকলে, ফোল্ডার না হলে, বা তাতে Claude Code-এর চেনা কোনো এন্ট্রি না থাকলে ccam সেটি নেয় না। শুধু MCP সার্ভার কপি করার সময় `~/.claude.json`-এ সার্ভার থাকলে `~/.claude` খালি বা অনুপস্থিত হলেও চলে। ccam ফোল্ডারটির নিজের `.claude.json` খুঁজে নেয়: ফোল্ডারের ভেতরে, অথবা `~/.claude`-এর ভেতরে না থাকলে তার পাশের `~/.claude.json`। `CLAUDE_CONFIG_DIR` সেট করা না থাকলে Claude Code ফাইলটি সেখানেই রাখে।
2. **আইটেম থেকে পাথ।** গ্রুপগুলো যে অনুমোদিত তালিকা ব্যবহার করে, প্রতিটি পাথ আসে সেই তালিকা থেকেই। ccam পুরো ফাইল পার্স না করে শুধু ওই একটি কী খুঁজে `.claude.json` থেকে MCP সার্ভারগুলো পড়ে।
3. **কপি, কখনও সরানো নয়।** ফাইলগুলো প্রথমে লক্ষ্যের পাশে একটি অস্থায়ী ফাইলে লেখা হয়, তারপর নাম বদলে `~/.local/share/ccam/groups/<group>/`-এ বসে; তাই কপি মাঝপথে থেমে গেলেও অর্ধেক লেখা ফাইল কখনও থেকে যায় না। MCP সার্ভারগুলো লক নিয়ে গ্রুপের `mcp.json`-এ লেখা হয়: এর মধ্যে অন্য কোনো ccam প্রসেস কোনো সার্ভার যোগ করলে সেটিও থেকে যায়, আর [Remote Control](/guides/remote-control)-এর জন্য তৈরি কপিগুলো পরে হালনাগাদ হয়।

প্রতিটি আইটেম উৎসের একটি পাথকে গ্রুপের একটি পাথের সঙ্গে জোড়ে:

<!-- motion:migrate-items -->

ইতিহাসের সারি দুটি ড্যাশ দিয়ে আঁকা, কারণ সেগুলো কপি হয় শুধু `--history` দিলে। ccam যে ফাইলগুলো কখনও শেয়ার করে না, তার তালিকায় আছে `.credentials.json` ও `.claude.json`, আর এগুলো কখনও গ্রুপে পৌঁছায় না: পাথগুলোর মধ্যে এগুলোর কোনোটি কখনও দেখা দিলে ccam অভ্যন্তরীণ ত্রুটি দিয়ে থেমে যায়, আর ফোল্ডার ঘুরে দেখার সময় নাম দেখেই এগুলো বাদ দেয়।

ccam প্রতিটি পাথকে একটি অবস্থা দেয়, আর পরিকল্পনার প্রতিটি লাইন সেই অবস্থাই জানায়:

<!-- motion:migrate-states -->

- **Missing**: উৎসে নেই, অথবা যেখানে ফোল্ডার থাকার কথা সেখানে একটি ফাইল। প্রতিটি আইটেমে একবার `not found, skipped` হিসেবে তালিকায় আসে।
- **Linked**: উৎসের পাথ আগে থেকেই গ্রুপের কপিতে গিয়ে পৌঁছায়, যেমন উৎসটি ccam-এর কোনো অ্যাকাউন্ট ফোল্ডার হলে।
- **Same**: গ্রুপে আগে থেকেই হুবহু একই বিষয়বস্তু আছে।
- **New**: গ্রুপে এটি নেই, তাই পুরোটাই কপি হয়।
- **Merge**: দুই দিকেই আছে এমন ফোল্ডার। ccam শুধু গ্রুপে না থাকা ফাইলগুলো যোগ করে; যে ফাইলগুলো আলাদা, সেগুলো গ্রুপে যেমন আছে তেমনই থাকে, আর পরিকল্পনায় লেখা থাকে `group copies kept`। `plugins/`-এর বেলায় `installed_plugins.json` ও `known_marketplaces.json` রেজিস্ট্রি দুটি মার্জ হয়, আর প্লাগইনের পূর্ণ পাথগুলো নতুন করে লেখা হয়, যাতে সেগুলো গ্রুপের ফোল্ডারের দিকে নির্দেশ করে।
- **Conflict**: দুই দিকেই আছে, কিন্তু বিষয়বস্তু আলাদা এমন ফাইল। প্রতিটি ফাইলের জন্য আপনি বেছে নেন `keep group` বা `use mine`; সঙ্গে `.json` ফাইলে `merge JSON` (গভীর মার্জ, যেখানে মান না মিললে গ্রুপের মানই থাকে), আর `history.jsonl`-এ `merge by line`। সংজ্ঞা আলাদা এমন MCP সার্ভারও দ্বন্দ্ব, তাতে বিকল্প `keep group` বা `use mine`। Enter চাপলে তালিকার প্রথম বিকল্পটিই বাছা হয়; `--yes` সবসময় গ্রুপের কপি রাখে।

চেকলিস্টটি `ccam add`-এর চেকলিস্টের মতোই; কোন আইটেম নেই, ccam তা পাথগুলো আর MCP সার্ভারের তালিকা দেখে চিহ্নিত করে।

### MCP সাইন-ইন

OAuth দিয়ে সাইন ইন করা MCP সার্ভারের টোকেন সার্ভারের তালিকায় থাকে না, থাকে লগইন ফাইলে: `.credentials.json`-এর `mcpOAuth`-এর নিচে। ccam এগুলো কপি করে না। কপি করা সাইন-ইনে মূলটির একই রিফ্রেশ টোকেন থাকে, আর প্রথমবার নবায়নের সময় সার্ভার সেই টোকেন বদলে দেয়: তখন টোকেনটির বাকি সব ধারক, উৎস `~/.claude`-সহ, ওই সার্ভার থেকে লগআউট হয়ে যায়। তাই উৎস যে সার্ভারগুলোতে সাইন ইন করা আছে, সেগুলোর প্রতিটি কপি করার সময় পরিকল্পনার `sign-ins` লাইনে গ্রুপের সেই অ্যাকাউন্টগুলোর নাম থাকে, যেগুলোকে `/mcp` দিয়ে নিজে সাইন ইন করতে হবে; সারাংশেও কথাটি আবার থাকে। টোকেন ছাড়া এন্ট্রি সাইন-ইন নয়, তাই তালিকায় আসে না। যে অ্যাকাউন্টের নিজের সাইন-ইন আগে থেকেই আছে, সেটিও আসে না, আর যে সার্ভারের বেলায় গ্রুপ নিজের সংজ্ঞাই রাখে, সেটিও না। কোনো লগইন ফাইল লেখা হয় না।

## নিরাপত্তা ও বিশেষ ক্ষেত্র

- উৎস ccam শুধু পড়ে। এর কোনো ফাইল সরানো, লিংক করা বা বদলানো হয় না, আর উৎসের লগইন কখনও লেখা হয় না; macOS-এও না, যেখানে লগইনটি Keychain থেকে পড়া হতে পারে।
- গ্রুপের কোনো ফাইল বদলানোর আগে, তা `use mine`-এর জন্য হোক, মার্জের জন্য হোক, বা আগে থেকে থাকা `mcp.json`-এ নতুন MCP সার্ভারের জন্য, গ্রুপের কপিটি `<group>/.ccam-backup/<time>/`-এ সংরক্ষিত হয়। প্রতিবার চালানোয় ফোল্ডারের নাম আলাদা হয়, তাই একই সেকেন্ডে দুবার চালালেও একটির ব্যাকআপের ওপর অন্যটি লেখে না। পাথটি সারাংশে প্রিন্ট হয়।
- `--yes` দিলে প্রতিটি দ্বন্দ্বে গ্রুপের কপিই থাকে, আর ccam জানিয়ে দেয় কীভাবে নিজে বেছে নেবেন: একই কমান্ড `--yes` ছাড়া চালান।
- কিছুই বদলানোর না থাকলে ccam প্রিন্ট করে `Nothing to copy.`; সব দ্বন্দ্বে গ্রুপের কপিই থাকলে প্রিন্ট করে `Nothing to copy: the group keeps its own copies.`
- কপি মাঝপথে ব্যর্থ হলে ccam `The source folder was not changed. Group files replaced so far are saved in` আর তার পরে ব্যাকআপ ফোল্ডারের নাম দেখিয়ে থেমে যায়। আবার চালালে যে ফাইলগুলো পুরোপুরি কপি হয়নি, সেগুলো কপি হয়।
- একাধিক গ্রুপ MCP শেয়ার করলে `ccam doctor`, `ccam ext` ও `ccam mcp list` যে কমান্ড প্রস্তাব করে, তা হয় `ccam migrate --mcp --group <a|b>`।
- উৎস না থাকলে কমান্ডটি শেষ হয় এই বার্তায়: `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`।

## সম্পর্কিত

- [অ্যাকাউন্টগুলোর মধ্যে শেয়ার](/features/share)
- [যাচাই ও মেরামত](/features/doctor)
- [এক কম্পিউটারে একাধিক Claude Code অ্যাকাউন্ট চালান](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR-এর ব্যাখ্যা](/guides/claude-config-dir)
