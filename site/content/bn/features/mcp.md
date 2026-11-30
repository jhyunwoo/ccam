---
title: "শেয়ার করা MCP সার্ভার"
description: "ccam mcp add, add-json, list, remove ও import দিয়ে প্রতিটি গ্রুপে MCP সার্ভারের একটি তালিকা রাখুন, যা --mcp-config দিয়ে যায় বা প্রতি অ্যাকাউন্টে সিঙ্ক হয়।"
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

একটি MCP সার্ভার একবারে আপনার সব অ্যাকাউন্টে যোগ করতে `ccam mcp` ব্যবহার করুন। কোনো সেশনের ভেতরে একটি অ্যাকাউন্টে যোগ করা সার্ভার বাকি অ্যাকাউন্টগুলোর সঙ্গে শেয়ার করতে আছে `ccam mcp import`। Claude Code ইউজার MCP সার্ভারগুলো রাখে `.claude.json`-এ, আর অ্যাকাউন্টের লগইনও থাকে সেই একই ফাইলে, তাই ফাইলটি অ্যাকাউন্টগুলোর মধ্যে শেয়ার করা যায় না। এর বদলে ccam শেয়ার করা সার্ভারগুলো গ্রুপের আলাদা একটি ফাইলে (`mcp.json`) রাখে, আর চালু করার সময় ফাইলটি গ্রুপের প্রতিটি অ্যাকাউন্টকে দেয়।

## ব্যবহার

`ccam mcp list` কিছু বদলায় না, আর `--dry-run`-ও নেয়। `add`, `add-json`, `remove` ও `import` এটি নেয় না, কিছু না বদলেই থেমে যায়। এগুলোর যেকোনোটির পরে `-h` বা `--help` দিলে সেই কমান্ডের সাহায্য দেখায়।

### সার্ভার যোগ করা

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` একটি লোকাল (stdio) সার্ভার যোগ করে: `--`-এর পরের কমান্ডটি Claude Code তার আর্গুমেন্টসহ চালায়। `-e` বা `--env KEY=VALUE` দিয়ে সেই কমান্ডকে একটি এনভায়রনমেন্ট ভেরিয়েবল দেওয়া যায়, আর এটি একাধিকবার দেওয়া চলে।

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` এমন একটি রিমোট সার্ভার যোগ করে, যার সঙ্গে Claude Code নেটওয়ার্কে যোগাযোগ করে। কীভাবে যোগাযোগ হবে, তা ঠিক করে `--transport`: `http` (ডিফল্ট) বা `sse`। `--header 'Name: value'` প্রতিটি অনুরোধের সঙ্গে একটি HTTP হেডার পাঠায়, যেমন কোনো টোকেন; এটিও একাধিকবার দেওয়া চলে। `add`-এর জন্য `--`-এর পরে একটি কমান্ড অথবা `--url` লাগবেই, না হলে `a command to run (after --) or --url is required` দেখিয়ে ব্যর্থ হয়। `--header` খাটে শুধু `--url` সার্ভারে, আর `--env` শুধু কমান্ড সার্ভারে।

প্রতিটি অ্যাকাউন্ট পরের বার চালু হলে বদলটি কার্যকর হয়; চলমান সেশনগুলো যে সার্ভার নিয়ে শুরু হয়েছিল, সেগুলোই রাখে:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

গ্রুপে আগে থেকে আছে এমন নাম আবার যোগ করলে পুরোনো সংজ্ঞাটি বদলে যায়, আর `added`-এর বদলে প্রিন্ট হয় `updated`। অ্যাকাউন্টটি ওই গ্রুপে থাকলে আর গ্রুপটি MCP শেয়ার করলে তবেই সার্ভারগুলো অ্যাকাউন্টে পৌঁছায় (`ccam group set <group> --add mcp`); গ্রুপটি MCP শেয়ার না করলে `add` সেটি জানিয়ে দেয়।

### JSON থেকে সার্ভার যোগ করা

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` আর `claude mcp add-json` একই JSON নেয়। সংজ্ঞাটি হতে হবে `command` বা `url`-সহ একটি অবজেক্ট।

### গ্রুপ বেছে নেওয়া

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` বা `--group` দিয়ে সার্ভারটি অন্য কোনো গ্রুপে রাখা যায়। এটি না দিলে `add`, `add-json` ও `remove` নেয়: কোনো অ্যাকাউন্ট MCP শেয়ার করে এমন গ্রুপ একটিই থাকলে সেটি, নইলে `default`। `import` সবসময় সেই গ্রুপ নেয়, যার মাধ্যমে অ্যাকাউন্টটি MCP শেয়ার করে, আর `list` সব গ্রুপই দেখায়, তাই এ দুটিতে `-g` কিছু বদলায় না।

### সার্ভারের তালিকা দেখা ও সার্ভার সরানো

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` প্রতিটি গ্রুপের সার্ভার দেখায়:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

গ্রুপগুলোর নিচে থাকে সেই সব সার্ভারের নাম, যেগুলো অন্য অ্যাকাউন্টে পৌঁছায় না:

- কোনো অ্যাকাউন্ট শুধু নিজের জন্য যে সার্ভার যোগ করেছে, তার বেলায় `only in account work: pg`;
- শুধু একটি ফোল্ডারের জন্য যোগ করা সার্ভারের বেলায় `only in account side, for /home/me/code/app only: notes` (সাধারণ `claude mcp add`, নিচে দেখুন);
- অ্যাকাউন্টের নিজের কোনো সার্ভারের নাম গ্রুপের কোনো সার্ভারের নামের সঙ্গে মিলে গেলে `account work has its own …, used in its sessions in place of the group's`;
- এই ফোল্ডারের `.mcp.json`, সঙ্গে সেই অ্যাকাউন্টগুলোর নাম, যেগুলোর অনুমোদনের অপেক্ষায় সেটি আছে (`waiting for approval in`);
- যে সার্ভারগুলো `in no account, only in ~/.claude.json (plain claude's)`, সঙ্গে সেগুলো কপি করার [`ccam migrate --mcp`](/features/migrate) কমান্ড।

`ccam mcp remove ctx` সার্ভারটি গ্রুপ থেকে সরায়, আর Remote Control চালু করার সময় অ্যাকাউন্টগুলোর `.claude.json`-এ যে কপি তৈরি হয়েছিল, সেগুলো থেকেও।

### অ্যাকাউন্টের নিজের সার্ভার শেয়ার করা

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` শুধু `work`-এর কাছে থাকা সার্ভারগুলো (শুধু এক ফোল্ডারের জন্য রাখা সার্ভারসহ) অ্যাকাউন্টটির MCP গ্রুপে সরিয়ে নেয়, তারপর ব্যাকআপ রেখে সেগুলো তার `.claude.json` থেকে মুছে দেয়। গ্রুপে একই নামের সার্ভার অন্য সংজ্ঞায় আগে থেকেই থাকলে সেটি বাদ যায়। `--force` দিলে ccam এর বদলে পুরোনো `mcp.json` সংরক্ষণ করে গ্রুপের সংজ্ঞাটিই বদলে দেয়, আর `--keep-local` দিলে এন্ট্রিগুলো অ্যাকাউন্টের `.claude.json`-এ থেকে যায় ([কীভাবে](#leaving-and-joining))।

## কীভাবে কাজ করে

যে ফাইলগুলো এতে জড়িত:

- `~/.local/share/ccam/groups/<group>/mcp.json`: শেয়ার করা সার্ভারগুলো, `{"mcpServers": {…}}` আকারে, অর্থাৎ যে ফরম্যাট `--mcp-config` পড়ে। ফাইলটি লেখা হয় আগে একটি অস্থায়ী ফাইলে, তারপর নাম বদলে; মোড থাকে `0600`, কারণ সার্ভারের এন্ট্রিতে প্রায়ই API key থাকে। লেখা হয় শুধু `<group>/.mcp.json.lock` লক নিয়ে, তাই একই সময়ে চালানো দুটি `ccam mcp add` কমান্ডের দুটির সার্ভারই থেকে যায়।
- `~/.local/share/ccam/profiles/<name>/.claude.json`: Claude Code-এর নিজের ফাইল, যাতে অ্যাকাউন্টের সার্ভারগুলো থাকে। ccam এর শুধু `mcpServers` মানটি পড়ে, ফাইলে কেবল ওই একটি কী খুঁজে; চালু করার পথে কখনও পুরো ফাইল পার্স করে না।
- `~/.local/state/ccam/mcp/<name>/`: `seen` ফাইল; `sync-stamp` (ccam-এর লেখা প্রতিটি কপির হ্যাশসহ, যাতে কেউ বদলায়নি এমন কপি আর আপনার সম্পাদনা করা কপি আলাদা করে চেনা যায়); `sync-checked` (সিঙ্ক কৌশল শেষবার যা দেখেছে); `kept` (MCP শেয়ার ছাড়ার সময় অ্যাকাউন্টটি যে সার্ভারগুলো রেখে দিয়েছে); আর `.claude.json`-এর ব্যাকআপ।

কৌশল দুটি, আর কোনটি চলবে তা ঠিক করে `~/.config/ccam/config.toml`-এর `mcp_strategy`। ডিফল্ট হলো ফ্ল্যাগ কৌশল:

<!-- motion:mcp-flag -->

1. ccam অ্যাকাউন্টের MCP গ্রুপ খুঁজে বের করে, আর একটিমাত্র `stat` দিয়ে দেখে নেয় গ্রুপের `mcp.json` আছে কি না; ফাইলটি পার্স করে না।
2. ccam `claude`-এর ঠিক পরে, আপনার নিজের আর্গুমেন্টগুলোর আগে `--mcp-config=<path>` বসায়; তাই আপনার দেওয়া `--mcp-config` বা `--strict-mcp-config` এর ওপরে তখনও খাটে।
3. শেষবার চালু করার পর অ্যাকাউন্টের `.claude.json` বদলেছে কি না, ccam তা দেখে; বদলে থাকলে তবেই এর সার্ভারগুলো পার্স করে।
4. ccam নিজের জায়গায় Claude Code বসিয়ে দেয় (`exec`)।

আর্গুমেন্টটি বসে `claude`-এর ঠিক পরে, আপনার আর্গুমেন্টগুলোর আগে:

<!-- motion:launch-mcp -->

পাথটি যায় দুটি নয়, একটিমাত্র আর্গুমেন্ট হিসেবে: `--mcp-config=<path>`। Claude Code-এর `--mcp-config` একাধিক মান নেয়, তাই `claude --mcp-config a.json "prompt"` লিখলে Claude Code প্রম্পটটিকে দ্বিতীয় কনফিগ ফাইল ভেবে পড়ত, আর `MCP config file not found` দেখিয়ে ব্যর্থ হতো। এক আর্গুমেন্টের রূপে এই সমস্যা হয় না, তাই এর পরে প্রম্পট বা সাবকমান্ড দিলেও কাজ করে। Claude Code-এর মতোই ccam অপশনগুলোকে তাদের মানসহ বাদ দিয়ে আর্গুমেন্ট থেকে সাবকমান্ড পড়ে। যেখানে Claude Code ফ্ল্যাগটি নেয় না, সেখানে ccam সেটি দেয়ও না: `remote-control` বা `rc`-এ (নিচে দেখুন), প্রথমেই দেওয়া কোনো ব্যাকগ্রাউন্ড সেশনের কমান্ডে (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), আর `ccam work mcp list`, `get` ও `remove`-এ। শেষের তিনটিতে ccam এর বদলে স্ট্যান্ডার্ড এররে গ্রুপের সার্ভারগুলোর নাম জানিয়ে দেয়:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

বাকি সব সাবকমান্ড আর প্রতিটি সেশন ফ্ল্যাগটি পায়। Claude Code অ্যাকাউন্টের নিজের সার্ভারের পাশাপাশি `--mcp-config`-এর সার্ভারগুলোও লোড করে; নাম মিলে গেলে প্রাধান্য পায় `.claude.json`-এর এন্ট্রি। ফ্ল্যাগ কৌশল `.claude.json`-এ লেখে কেবল এই ক্ষেত্রগুলোতে: Remote Control-এর জন্য, কোনো অ্যাকাউন্ট MCP শেয়ার ছাড়লে বা আবার যোগ দিলে ([নিচে](#leaving-and-joining)), আর `ccam mcp import`-এর জন্য।

`claude remote-control` (`rc`) কোনো `--mcp-config` নেয় না, আর এর সেশনগুলো সার্ভার পড়ে শুধু `.claude.json` থেকে। তাই `ccam work rc`-এ ccam ফ্ল্যাগটি দেয় না; টার্মিনালে চালালে জিজ্ঞেস করে, `sync` কৌশলের মতো গ্রুপের সার্ভারগুলো ব্যাকআপ রেখে `.claude.json`-এ কপি করবে কি না। কপি তৈরি না হওয়া পর্যন্ত প্রতিবার জিজ্ঞেস করে; তারপর আবার জিজ্ঞেস করে শুধু গ্রুপের `mcp.json` বদলালে বা কপি করা কোনো সার্ভার হারিয়ে গেলে ([Remote Control](/guides/remote-control#what-ccam-does))। নাম মিলে গেলে এমন কপি `--mcp-config`-এর ওপর প্রাধান্য পায়, তাই `ccam mcp add`, `add-json`, `remove` ও `import` গ্রুপের অন্য অ্যাকাউন্টগুলোর কাছে থাকা কপিগুলোও হালনাগাদ করে:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

`✓ Updated` লাইনটি আসে শুধু কোনো কপি বদলালে। ccam-এর কোনো পুরোনো সংস্করণের তৈরি কপিও একইভাবে হালনাগাদ হয়, `ccam migrate`-এর পরের কপিও।

সেশনের ভেতরে `claude mcp add` দিয়ে যোগ করা সার্ভার যায় শুধু ওই অ্যাকাউন্টের `.claude.json`-এ। সাধারণ `claude mcp add` লোকাল স্কোপ ব্যবহার করে: সার্ভারটি লোড হয় শুধু ওই অ্যাকাউন্টে, শুধু ওই ফোল্ডারে (`-s user` দিলে অ্যাকাউন্টটি সব ফোল্ডারেই সেটি পায়)। ঘটনাটি ঘটার সময় ccam তা দেখতে পায় না, কারণ ততক্ষণে Claude Code ccam প্রসেসের জায়গা নিয়ে নিয়েছে; তাই ccam পরের বার চালু করার সময় যাচাই করে। `seen` ফাইলে থাকে `.claude.json`-এর পরিবর্তনের সময় আর আগে জানানো সার্ভারগুলোর নাম। সময় না মিললে ccam নামগুলো গ্রুপের সঙ্গে মিলিয়ে দেখে, আর ইনপুটের অপেক্ষা না করেই প্রতিটি নতুন সার্ভারের জন্য একবার করে একটি পরামর্শ প্রিন্ট করে। দুই কৌশলেই এমন হয়:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

অ্যাকাউন্টের নিজের কোনো সার্ভারের নাম গ্রুপের কোনো সার্ভারের সঙ্গে মিলে গেলে পরামর্শে সেটির নামও থাকে, কারণ ওই অ্যাকাউন্টের সেশনে তার নিজের সার্ভারটিই প্রাধান্য পায়।

`mcp_strategy = "sync"` দিলে সার্ভারগুলো `claude mcp list` আর `/mcp`-এ সাধারণ ইউজার সার্ভার হিসেবে দেখা যায়, আর চালু করার আগে ccam সেগুলো প্রতিটি অ্যাকাউন্টের `.claude.json`-এ লিখে দেয়:

<!-- motion:mcp-sync -->

1. ccam গ্রুপের `mcp.json`-এর পরিবর্তনের সময় `sync-stamp`-এর সঙ্গে, আর অ্যাকাউন্টের `.claude.json` শেষবার দেখা অবস্থার সঙ্গে মিলিয়ে দেখে। কোনোটিই না বদলালে আর কিছু হয় না। বদলালে সেই সঙ্গে দেখে নেয়, গ্রুপের প্রতিটি সার্ভার এখনও `.claude.json`-এ আছে কি না, আর হারিয়ে যাওয়া কপি ফিরিয়ে বসায় (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`)।
2. Claude Code-এর নিজের লকটি নেয়: ফাইলের পাশে `mkdir` দিয়ে তৈরি `.claude.json.lock` ফোল্ডার। সর্বোচ্চ ২ সেকেন্ড অপেক্ষা করে, আর Claude Code-এর লক লাইব্রেরির মতোই ১০ সেকেন্ডের বেশি পুরোনো লককে অচল বলে ধরে।
3. বর্তমান `.claude.json` স্টেট ফোল্ডারের `backups/`-এ সংরক্ষণ করে, আর সবচেয়ে নতুন ৫টি রেখে দেয়।
4. `mcpServers`-এ গ্রুপের প্রতিটি সার্ভার বসায়, আগে নিজের লেখা যে সার্ভারগুলো গ্রুপে আর নেই সেগুলো সরায়, আর কিছু বদলালে তবেই ফাইলটি আগের মোড বজায় রেখে অ্যাটমিকভাবে লেখে। নিজের লেখা কপিগুলোর মধ্যে শুধু সেগুলোই বদলায় বা সরায়, যেগুলো এর মধ্যে কেউ বদলায়নি। গ্রুপের কোনো সার্ভারের নামে অ্যাকাউন্টের নিজের সার্ভার থাকলে ccam অ্যাকাউন্টের সার্ভারটিই রাখে, আর একবার তা জানিয়ে দেয়: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`।
5. প্রতিটি কপির হ্যাশসহ নতুন স্ট্যাম্প লিখে রাখে, আর Claude Code চালু হয় `--mcp-config` ছাড়াই।

Claude Code চলার সময় `.claude.json` নতুন করে লেখে, তাই অ্যাকাউন্টের কোনো সেশন চলতে থাকলে (Claude Code যেভাবেই চালু হোক) সিঙ্ক বাদ যায়, সঙ্গে বার্তা আসে `ccam: account work is already running, skipping MCP sync`। সিঙ্ক ব্যর্থ হলে ccam `ccam: MCP sync failed (launching anyway): …` প্রিন্ট করে, তবু চালু করে।

### গ্রুপ ছাড়া ও আবার যোগ দেওয়া

যে অ্যাকাউন্ট MCP শেয়ার করা বন্ধ করে (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`), সেটি গ্রুপের সার্ভারগুলো রেখে দেয়: পরিকল্পনা অনুযায়ী ব্যাকআপ রেখে সেগুলো তার `.claude.json`-এ কপি হয়, আর একই নামের নিজের সার্ভারগুলো যেমন ছিল তেমনই থাকে। `--fresh` দিলে কোনো সার্ভারই পায় না, আর পরিকল্পনায় সেই সার্ভারগুলোর তালিকা থাকে, যেগুলো আর লোড হবে না। পরে ওই সার্ভারগুলো আছে এমন কোনো গ্রুপে আবার যোগ দিলে, রেখে দেওয়া কপিগুলোর মধ্যে যেগুলো কেউ বদলায়নি, সেগুলো সরে যায়, যাতে গ্রুপে পরে করা বদলগুলো অ্যাকাউন্টে পৌঁছায়।

`ccam mcp import` অ্যাকাউন্টের নিজের সার্ভারগুলো তার গ্রুপে সরিয়ে নেয়:

<!-- motion:mcp-import -->

ccam অ্যাকাউন্টের সার্ভারগুলো পড়ে, নিজের সার্ভার আর শুধু এক ফোল্ডারের জন্য রাখা সার্ভার দুটিই, আর প্রতিটিকে গ্রুপের একই নামের সার্ভারের সঙ্গে মিলিয়ে দেখে; কী-এর ক্রম আর ফাঁকা জায়গা তুলনায় ধরে না। ফোল্ডারের সার্ভার গ্রুপে গিয়ে সব ফোল্ডারের সার্ভার হয়ে যায় (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); একই নামে দুটি আলাদা ফোল্ডার-সংজ্ঞা থাকলে ccam সেটি নেয় না। প্লাগইনের সার্ভারগুলো ইমপোর্টের তালিকায় আসে না, কারণ প্লাগইন নিজেই সেগুলো নিয়ে আসে। গ্রুপে যে সার্ভার নেই, বা একই সংজ্ঞায় আছে, সেটি কপি হয়। সংজ্ঞা আলাদা হলে সার্ভারটি বাদ যায়, কারণ বাকি সব অ্যাকাউন্ট গ্রুপের সংজ্ঞাই ব্যবহার করে:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

`--force` দিলে গ্রুপের সার্ভারটি বদলে যায়, তবে তার আগে পুরোনো `mcp.json` গ্রুপ ফোল্ডারের ভেতরে `.ccam-backup/<time>/mcp.json`-এ সংরক্ষিত হয়। এরপর ccam একই লক নিয়ে, স্টেট ফোল্ডারে একটি ব্যাকআপ রেখে, অ্যাকাউন্টের `.claude.json` থেকে কপি করা এন্ট্রিগুলো সরায়; নিজের আর ফোল্ডারের এন্ট্রি সরে একবারের লেখাতেই। গ্রুপের `mcp.json` পড়ার মুহূর্ত থেকে ওই এন্ট্রিগুলো সরানো পর্যন্ত ccam ফাইলটি লক করে রাখে, যাতে এর মাঝে কেউ গ্রুপ থেকে সার্ভারটি সরিয়ে ফেলতে না পারে। এটি দরকার, কারণ নাম মিলে গেলে অ্যাকাউন্টের এন্ট্রি গ্রুপের এন্ট্রির ওপর প্রাধান্য পেত। `--keep-local` দিলে এন্ট্রিগুলো অ্যাকাউন্টের `.claude.json`-এ থেকে যায়।

## নিরাপত্তা ও বিশেষ ক্ষেত্র

- **সাইন-ইন।** OAuth দিয়ে সাইন ইন করা সার্ভারের টোকেন সার্ভারের তালিকায় থাকে না, থাকে প্রতিটি অ্যাকাউন্টের `.credentials.json`-এ (`mcpOAuth`)। তাই সার্ভার শেয়ার করলে তার সাইন-ইন শেয়ার হয় না; প্রতিটি অ্যাকাউন্টে একবার করে `/mcp` দিয়ে সাইন ইন করুন। ccam কখনও সাইন-ইন কপি করে না, [`ccam migrate`](/features/migrate)-ও করে না: কপি করা রিফ্রেশ টোকেন একই টোকেনের বাকি সব ধারককে লগআউট করে দেয়। কোন সার্ভারে অন্য অ্যাকাউন্ট সাইন ইন করা আছে অথচ এই অ্যাকাউন্ট নেই, তা জানায় [`ccam ext`](/features/ext) আর `ccam doctor`; আর নতুন অ্যাকাউন্টে কোন কোন সার্ভারের সাইন-ইন নেই, তা বলে দেয় `ccam next --continue`। গ্রুপ কখনও কোনো লগইন ফাইল পায় না।
- **চলমান অ্যাকাউন্ট।** `import` গ্রুপে কপি করে ঠিকই, কিন্তু চলমান অ্যাকাউন্টের নিজের এন্ট্রিগুলোতে হাত দেয় না, আর সেটি জানিয়ে দেয়; সেশন শেষ হলে আবার চালান। সিঙ্ক চলমান অ্যাকাউন্ট বাদ দেয়। ccam ছাড়া চালু হওয়া Claude Code সেশনও দুটিই চিনতে পারে।
- **Remote Control-এর কপি।** ccam চলমান অ্যাকাউন্টের কপিতে হাত দেয় না: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` `mcp_strategy = "sync"` থাকলে কিছুই হালনাগাদ করতে হয় না, কারণ প্রতিবার চালু করার সময়ই সিঙ্ক হয়।
- **ভাঙা ফাইল।** `.claude.json` বৈধ JSON না হলে সিঙ্ক ফাইলটিতে হাত না দিয়ে ত্রুটিটি জানায়। ২ সেকেন্ডের মধ্যে লক নেওয়া না গেলে ccam জানায় `could not lock … (Claude Code is writing the file)`।
- **যে অ্যাকাউন্ট MCP শেয়ার করে না।** `import` কাজ করে না, আর বলে আগে অ্যাকাউন্টটিকে MCP শেয়ার করে এমন কোনো গ্রুপে রাখতে (`ccam group join <group> side`)।
- **গ্রুপের নাম।** `-g` শুধু গ্রুপের নাম নেয়; নামটি `groups/`-এর নিচে একটি ফোল্ডার হয়, তাই `../x`-এর মতো নাম ccam নেয় না।

## সম্পর্কিত

- [অ্যাকাউন্টগুলোর মধ্যে শেয়ার](/features/share)
- [আগের সেটআপ কপি করা](/features/migrate)
- [ccam দিয়ে Remote Control ব্যবহার](/guides/remote-control)
- [কমান্ড রেফারেন্স](/docs/commands)
