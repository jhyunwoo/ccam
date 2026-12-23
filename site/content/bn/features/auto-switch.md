---
title: "স্বয়ংক্রিয় অ্যাকাউন্ট বদল"
description: "auto_switch চালু থাকলে ব্যবহারের সীমায় থেমে যাওয়া Claude Code সেশন ccam আপনার এমন অন্য অ্যাকাউন্টে সরিয়ে নেয়, যাতে জায়গা আছে; কথোপকথন চলতে থাকে সেখানেই।"
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

`auto_switch = true` থাকলে (Linux ও macOS), Claude Code কোনো সেশন ব্যবহারের সীমায় থামালে ccam নিজেই সেটি অন্য অ্যাকাউন্টে সরিয়ে নেয়; আপনাকে কোনো কমান্ড দিতে হয় না, কথোপকথন সেখানেই চলতে থাকে। এটি ডিফল্টভাবে বন্ধ, এখনও পরীক্ষামূলক, আর চালু করলে আপনার প্ল্যানের শর্তাবলি ভঙ্গ হতে পারে ([নিচে](#anthropic-s-terms))। চালু না থাকলে অ্যাকাউন্ট বদলাতে হয় নিজেকেই, `ccam next --continue` বা `/ccam:switch` দিয়ে ([সীমায় পৌঁছালে চালিয়ে যাওয়া](/features/next))।

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Team ও Enterprise সিট।** Team ও Enterprise সিটে `auto_switch` আপনার কাজ একই প্রতিষ্ঠানের আরেকটি সিটে সরিয়ে নেয়, আর এতে Anthropic-এর শর্তাবলি ভঙ্গ হতে পারে। এর ওপর ভরসা করার আগে [প্রশ্নোত্তর](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) পড়ুন, আর আপনার প্রতিষ্ঠান ও Anthropic-এর কাছ থেকে নিশ্চিত হয়ে নিন।

## চালু করা

1. প্রতিটি অ্যাকাউন্টে [ccam প্লাগইন](/docs/install#claude-code-plugin) চালু করুন, আর Claude Code 2.1.214 বা তার পরের সংস্করণ ব্যবহার করুন। এই সংস্করণগুলো প্লাগইনের হুককে নিজের প্রসেস ID জানিয়ে দেয় (`CLAUDE_PID`)।
2. [ড্যাশবোর্ডে](/features/dashboard) Settings ট্যাব খুলুন, `auto_switch` বেছে নিন, `Enter` চাপুন আর নিশ্চিত করুন; অথবা নিজে `config.toml`-এর একেবারে ওপরে, প্রথম `[[group]]`, `[[profile]]` বা `[[folder]]`-এর আগে, সেটিংটি যোগ করুন:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. নতুন সেশনগুলো ccam দিয়ে চালু করুন: `ccam <name>`, শর্টকাট বা ড্যাশবোর্ড থেকে। `auto_switch` সঙ্গে [রিলে](/features/next#relay) চালু করে দেয়, তাই ccam নিজের জায়গায় Claude Code বসিয়ে সরে যায় না, প্রতিটি ইন্টারঅ্যাকটিভ সেশনের পাশাপাশি চলতে থাকে। এতে প্রতিটি সেশনের জন্য একটি করে অপেক্ষারত ccam প্রসেস লাগে।
4. `ccam doctor` চালান। `auto_switch` চালু থাকলে এটি ccam প্লাগইন ছাড়া অ্যাকাউন্ট আর 2.1.214-এর চেয়ে পুরোনো Claude Code সংস্করণ নিয়ে সতর্ক করে, আর সিটের বেলায় Anthropic-এর সিটের নিয়মটি আবার মনে করিয়ে দেয় ([যাচাইগুলো](/features/doctor))।

Windows-এ ccam এই সেটিং উপেক্ষা করে, আর `ccam doctor` সে কথা জানিয়ে দেয়। সেখানে `relay = true` থাকলে `/ccam:switch` আর `/exit` দিয়ে এখনও কথোপকথন অন্য অ্যাকাউন্টে সরানো যায়।

## সীমায় পৌঁছালে কী হয়

1. Claude Code কোনো টার্ন ব্যবহারের সীমায় থামায়। প্লাগইনের হুক জায়গা থাকা অন্য একটি অ্যাকাউন্ট বেছে নেয়, আর Claude Code বন্ধ করে দেয়।
2. সেশনের পাশাপাশি চলতে থাকা ccam একটি ডেস্কটপ নোটিফিকেশন দেখায় (যেসব টার্মিনালে তা দেখানো যায়), যেমন `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam ওপরের উদাহরণের প্রথম লাইনটি প্রিন্ট করে, আর বেছে নেওয়া অ্যাকাউন্ট হিসেবে ওই সেশনের জন্য `ccam next --continue` চালায়। এই কমান্ড বাকি দুটি লাইন প্রিন্ট করে, আর রিলের মতোই সেশনের অপশন, permission mode, effort level ও এজেন্ট নিয়ে Claude Code চালু করে।
4. নতুন সেশন শুরু হয় একটি নির্দিষ্ট বার্তা দিয়ে। সরানোর সময় আপনার হয়ে পাঠানো বার্তা শুধু এটিই (`/ccam:switch`-এর পরে সরালে কোনো বার্তাই যায় না):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

কোনো subagent সীমায় পৌঁছে থাকলে এর বদলে নিচের বার্তাটি যায়, কারণ তখন চলতে থাকা subagent, workflow আর ব্যাকগ্রাউন্ড কমান্ডগুলো পুরোনো সেশনের সঙ্গেই থেমে গেছে:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

নতুন অ্যাকাউন্টও সীমায় পৌঁছালে সেখানেও একই ঘটনা ঘটে। সীমার রেকর্ড থাকায় একের পর এক এই বদল কোনো অ্যাকাউন্টে তার রিসেটের আগে ফিরে যায় না, তাই সব অ্যাকাউন্ট পূর্ণ হয়ে গেলে সেশনটি শেষ অ্যাকাউন্টেই থেকে যায়।

সরানোর কাজ শুরু হয়ে গেলে তা থামাতে Claude Code বন্ধ হওয়ার সময় Ctrl+C চাপুন: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam কখন সেশন সরায়

নিচের সবগুলো শর্ত মিললে তবেই ccam সেশন সরায়:

1. সেশনটি ccam কোনো টার্মিনালে, [`--no-auto-switch`](#keep-one-session-on-its-account) ছাড়া, চালু করেছে, আর তার পাশাপাশি চলছে। `auto_switch` চালু করার পরে আপনি যেসব ইন্টারঅ্যাকটিভ সেশন শুরু করেন, সেগুলোর বেলায় এটি খাটে। এর আগে, বা ccam-এর পুরোনো কোনো সংস্করণে শুরু হওয়া সেশন এমন একটি নোটিফিকেশন পায়, যার শেষে থাকে ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` যেসব সেশনের সামনে কেউ থাকে না (`-p` রান ও ব্যাকগ্রাউন্ড সেশন), `claude remote-control`, আর ccam ছাড়া চালু করা Claude Code কখনও সরানো হয় না।
2. অ্যাকাউন্টটিতে ccam প্লাগইন চালু আছে, আর সেটি Claude Code 2.1.214 বা তার পরের সংস্করণ চালায়।
3. ওই অ্যাকাউন্টের ৫ ঘণ্টার, সাপ্তাহিক, Opus, Sonnet বা Fable সীমার জন্য Claude Code ফিরিয়ে দেওয়া অনুরোধটি কথোপকথনে লিখেছে, রিসেটের সময়সহ।
   - কোনো Fable মডেলের সাপ্তাহিক বরাদ্দ ফুরিয়ে গেলে Claude Code জানায় `You've hit your Fable limit` বা `You're out of usage credits`, আর ফিরিয়ে দেওয়া অনুরোধে Fable সপ্তাহের উল্লেখ থাকে। এটিই Fable সীমা; পরের অ্যাকাউন্টের নিজের Fable সপ্তাহে জায়গা থাকতে হবে।
   - খরচের সীমা, অন্য যেকোনো অনুরোধে ব্যবহারের ক্রেডিট ফুরিয়ে যাওয়া, প্রতিষ্ঠানের বসানো বাধা, সার্ভারের থ্রটল আর API key-এর রেট লিমিটে কখনও সেশন সরে না।
   - মূল কথোপকথন তখন শুধু অপেক্ষায় থাকলেও subagent বা workflow এজেন্টের সীমা গোনা হয়। সেটি Opus, Sonnet বা Fable-এর সাপ্তাহিক সীমা হলে, কথোপকথনটি নিজেও ওই মডেলে চললে তবেই সেশন সরে।
4. অ্যাকাউন্টটির প্ল্যান ccam জানে, তার `.claude.json` থেকে বা `ccam login`-এর লিখে রাখা তথ্য থেকে। না জানলে নোটিফিকেশনের শেষে থাকে `ccam does not know personal's plan, so auto_switch leaves this session.`
5. সেশনটি Remote Control-এ যুক্ত নয়। অন্য অ্যাকাউন্ট হিসেবে চালু হলে সেশনটি যে অ্যাপ থেকে আপনি চালাচ্ছেন, তার সঙ্গে আর যুক্ত হতো না; তাই সেশন যেখানে আছে সেখানেই থাকে, আর নোটিফিকেশন সেটি জানায়।
6. সীমা রিসেট হতে এখনও ১৫ মিনিটের বেশি বাকি। অপেক্ষা এর চেয়ে কম হলে ccam সেশনটি Claude Code-এর হাতেই ছেড়ে দেয়: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. সীমায় পৌঁছানোর পরে আপনি কোনো প্রম্পট টাইপ করেননি।
8. অন্য কোনো অ্যাকাউন্টে জায়গা আছে ([নিচে](#which-account-it-moves-to))।

## কোন অ্যাকাউন্টে সরায়

ccam বেছে নেয় [`ccam next --auto`](/docs/account-selection#choosing-by-usage)-এর মতো করেই, `auto_max_usage`, `auto_strategy` আর কথোপকথনের মডেল ধরে, তবে শুধু ছেড়ে যাওয়া অ্যাকাউন্টের মতো একই ধরনের অ্যাকাউন্টের মধ্য থেকে: একই Team বা Enterprise প্রতিষ্ঠানের আরেকটি সিট, অথবা আরেকটি ব্যক্তিগত প্ল্যান (Pro বা Max)। `cross_org` আর `--cross-org` এখানে খাটে না। এ ছাড়া অ্যাকাউন্টটিকে আরও কয়েকটি শর্ত মানতে হয়: এমন লগইন থাকতে হবে, যা Claude Code নবায়ন করতে পারে; প্ল্যানটি ccam-এর জানা থাকতে হবে; ব্যবহারের ক্রেডিট বন্ধ থাকতে হবে; Claude Code-এ এই ফোল্ডারটিকে বিশ্বস্ত বলে মেনে নেওয়া থাকতে হবে; আর কথোপকথনটি এজেন্ট হিসেবে চললে সেই এজেন্ট শেয়ার করা থাকতে হবে। সব শর্তের তালিকা আছে [ccam কীভাবে অ্যাকাউন্ট বেছে নেয়](/docs/account-selection#when-auto-switch-chooses) পাতায়।

[সীমার রেকর্ড](/features/usage#the-limit-record) থাকা উইন্ডো পূর্ণ বলে ধরা হয়, আর গত ২ মিনিটে অন্য কোনো সেশন যে অ্যাকাউন্টে সরে গেছে, সেটি আসে বাকিগুলোর পরে।

## কিছুই না সরলে

অন্য কোনো অ্যাকাউন্টে জায়গা না থাকলে কিছুই সরে না: Claude Code বরাবরের মতো সীমাটি সামলায়, সেশনের ভেতরে অপেক্ষা করে বা নিজের বিকল্পগুলো দেখায়। কোন অ্যাকাউন্ট সবার আগে খালি হবে, নোটিফিকেশন সেটি জানায়, যেমন `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` সিটের বেলায় লেখা থাকে `None of your other accounts in Acme has room now`।

ওপরে বলা শেষ শর্তগুলোর কারণে জায়গা আছে এমন সব অ্যাকাউন্টই বাদ পড়লে, নোটিফিকেশনে অ্যাকাউন্টের নাম আর কারণ থাকে:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

কথোপকথনটি এজেন্ট হিসেবে চলছে কি না, হুক তা জানতে পারে `agent` সেটিং থেকে, অথবা Claude Code মাঝে মাঝে আর সেশন শেষ হওয়ার সময় কথোপকথনে এজেন্টের নাম দিয়ে যে সারি লেখে, তা থেকে। এখন পর্যন্ত শুধু সেশনের `--agent`-এ এজেন্টের নাম থাকলে, আর বেছে নেওয়া অ্যাকাউন্ট এজেন্টগুলো শেয়ার না করলে, `ccam next --continue` কিছুই চালু করে না, নোটটি রেখে দেয়, আর দ্বিতীয় একটি ডেস্কটপ নোটিফিকেশনে জানায় ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` স্ট্যান্ডার্ড এররের ত্রুটিবার্তায় এটুকুও থাকে: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``।

## একটি সেশনকে একটি অ্যাকাউন্টেই রাখা

সরানোর সময় Claude Code নতুন করে চালু হয়, আর সেই মুহূর্তে চলতে থাকা এজেন্ট ও workflow থেমে যায়। যে কাজকে একটি অ্যাকাউন্টে একটি সেশনেই থাকতে হবে, যেমন একটি লম্বা সিকিউরিটি স্ক্যান, তার জন্য সেশনটি `--no-auto-switch` দিয়ে চালু করুন:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

অপশনটি অ্যাকাউন্টের নামের আগে বসে, তাই `ccwork`-এর মতো শর্টকাট এটি নিতে পারে না; তার বদলে `ccam --no-auto-switch work` ব্যবহার করুন। এটি শুধু ওই সেশনের জন্য খাটে: বাকিগুলোর জন্য `auto_switch` চালুই থাকে। আগে থেকে চলতে থাকা সেশনে এটি যোগ করা যায় না: `/exit` লিখুন, তারপর দ্বিতীয় কমান্ডটি দিয়ে কথোপকথনটি আবার খুলুন।

ব্যবহারের সীমায় পৌঁছালে সেশনটি যেখানে আছে সেখানেই থাকে, আর নোটিফিকেশন তা-ই জানায়: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` এরপর Claude Code নিজেই সীমাটি সামলায়; সংস্করণ 2.1.234 থেকে এটি সেশনের ভেতরে অপেক্ষা করে আর ৫ ঘণ্টার সীমা রিসেট হওয়ার পর কাজ চালিয়ে যায়, যদি না সেশনটি Remote Control-এ যুক্ত থাকে: তখন রিসেটের পরে একটি প্রম্পট পাঠান। ccam বরাবরের মতো সীমাটি লিখে রাখে, তাই স্বয়ংক্রিয় বাছাই তত দিন পর্যন্ত অ্যাকাউন্টটিকে বাদ দেয়।

আপনি এখনও `/ccam:switch` বা `ccam next --continue` দিয়ে নিজেই কথোপকথনটি সরাতে পারেন। `/ccam:switch`-এর পর relay নতুন অ্যাকাউন্টেও সেশনটি `--no-auto-switch` দিয়ে চালু করে; `ccam next --continue` সেটি ছাড়াই চালু করে। `--no-auto-switch` আর `--fallback` একসঙ্গে কাজ করে না।

## একবার সরাতে কী খরচ হয়

- Claude Code আবার চালু হয়, তাতে কয়েক সেকেন্ড লাগে।
- Claude-এর চালু করা ব্যাকগ্রাউন্ড শেল, dev সার্ভার আর এজেন্টগুলো পুরোনো সেশনের সঙ্গেই থেমে যায়।
- [`ccam next --continue`](/features/next#continue)-এর মতোই নতুন অ্যাকাউন্ট প্রথম উত্তরে পুরো কথোপকথনটি আবার পড়ে, আর কথোপকথনটি কত বড়, ccam তা জানায়। সরানোর সময় কখনও [`--brief`](/features/next#brief) ব্যবহার হয় না।

## যা কখনও করে না

Claude Code সীমার কথা জানানোর আগে `auto_switch` কখনও অ্যাকাউন্ট বদলায় না, ব্যাকগ্রাউন্ডে আপনার ব্যবহারের ওপর নজর রাখে না, আর কোনো লগইন কপি করে না, নবায়ন করে না, অন্য কোথাও পাঠায়ও না।

## Anthropic-এর শর্তাবলি

Team ও Enterprise সিটে `auto_switch` আপনার কাজ একই প্রতিষ্ঠানের আরেকটি সিটে সরিয়ে নেয়। Anthropic-এর হেল্প সেন্টারে বলা আছে, "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (Team প্ল্যানের প্রতিটি সিট একজন নির্দিষ্ট ব্যক্তির নামে বরাদ্দ, আর শুধু তিনিই সেটি ব্যবহার করতে পারেন) এবং "Users can't route their work through another user's account to use that user's remaining usage" (অন্য ব্যবহারকারীর বাকি থাকা ব্যবহার কাজে লাগাতে কেউ নিজের কাজ সেই ব্যবহারকারীর অ্যাকাউন্টের মধ্য দিয়ে চালাতে পারবেন না) ([Team প্ল্যান](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); [Enterprise প্ল্যানের](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0) ক্ষেত্রেও একই কথা)।

ব্যক্তিগত প্ল্যানের (Pro, Max) বেলায়, সীমায় পৌঁছালে আপনার নিজের অ্যাকাউন্টগুলো স্বয়ংক্রিয়ভাবে একে অপরের কাজ হাতে নিতে পারবে কি না, Anthropic-এর শর্তাবলিতে সে বিষয়ে কিছু বলা নেই। [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) অনুযায়ী, Anthropic স্পষ্টভাবে অনুমতি না দিলে "through automated or non-human means, whether through a bot, script, or otherwise" (বট, স্ক্রিপ্ট বা অন্য যেকোনোভাবে, স্বয়ংক্রিয় বা মানুষ ছাড়া অন্য কোনো উপায়ে) পরিষেবা ব্যবহার করা নিষেধ, আর প্রতিবার সরানোর সময় ccam আপনার হয়ে ওপরের নির্দিষ্ট বার্তাগুলোর একটি পাঠায়। ২০২৬ সালের ১২ নভেম্বর থেকে কার্যকর [Usage Policy](https://www.anthropic.com/legal/aup) যেসব কাজ নিষিদ্ধ করেছে, তার মধ্যে আছে "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (আমাদের পণ্যে রাখা সক্ষমতা, বিধিনিষেধ বা সুরক্ষাব্যবস্থা ইচ্ছাকৃতভাবে এড়িয়ে যাওয়া বা তাতে বাধা দেওয়া)।

`auto_switch` এই শর্তাবলি মেনে চলে, এমন দাবি ccam করে না। এটি চালু করবেন কি না, সে সিদ্ধান্ত আপনার, ঝুঁকিও আপনার: শর্তাবলি ভঙ্গ হয়েছে বলে মনে করলে Anthropic কোনো অ্যাকাউন্ট, বা কোনো Team বা Enterprise প্রতিষ্ঠানের অ্যাক্সেস, স্থগিত করতে পারে।

## সম্পর্কিত

- [সীমায় পৌঁছালে চালিয়ে যাওয়া](/features/next)
- [ccam কীভাবে অ্যাকাউন্ট বেছে নেয়](/docs/account-selection)
- [প্রতিটি অ্যাকাউন্টের ব্যবহার](/features/usage)
- [যাচাই ও মেরামত](/features/doctor)
