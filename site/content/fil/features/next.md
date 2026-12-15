---
title: "Pagpapatuloy sa limit"
description: "Sa usage limit, dinadala ng ccam next --continue ang usapan sa ibang account, ipinapasa ito ng /ccam:switch, at inuulit ng --fallback ang mga -p job."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Kapag pinahinto ng usage limit ang Claude Code, puwede kang maghintay ng reset o magpatuloy agad bilang isa pa sa mga account mo. Apat na paraan ang ibinibigay ng ccam para makapagpatuloy:

- Binubuksan ng `ccam next --continue` ang huling usapan sa folder na ito bilang ibang account, nagshe-share man o hindi ng kasaysayan ang dalawa ([sa ibaba](#continue)). Bagong session naman bilang susunod na account ang binubuksan ng simpleng `ccam next`.
- Sa loob ng Claude Code, sinasabi sa iyo ng [ccam plugin](#inside-claude-code) kapag pinahinto ng limit ang isang session, at ipinapasa ng `/ccam:switch` ang usapan.
- Kapag naka-on ang [awtomatikong pag-switch](/features/auto-switch) (Linux at macOS), kusang inililipat ng ccam ang interactive session na pinahinto ng Claude Code sa limit nito.
- Para sa mga script na nagpapatakbo ng `claude -p`, pinapatakbo ulit ng `ccam --fallback` ang command bilang ibang account ([sa ibaba](#run-again-at-the-limit)).

## Paggamit

### Paglipat sa susunod na account

```sh
ccam next
```

Nagsisimula ang `ccam next` ng bagong Claude Code session bilang susunod na account: ang naka-log in na account na kasunod ng huli mong ginamit, ayon sa pagkakasunod-sunod ng numero, o ayon sa pagkakasunod-sunod ng [priority](/docs/account-selection#priority) kapag `use_priority = true`. Ipi-print ng ccam ang paglipat bilang `→ <from> → <to>` sa standard error, saka nito sisimulan ang Claude Code bilang bagong account, sa parehong paraan ng `ccam <name>`. Tumutukoy ang `<from>` sa account na huli mong ginamit, o, kapag may `--continue`, sa account na may-ari ng usapan.

**Mga seat ng Team at Enterprise.** Lumilipat din ang awtomatikong pagpili ng account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ang `n` sa dashboard at, kapag in-on mo na, ang [`auto_switch`](/features/auto-switch)) sa pagitan ng mga seat ng iisang Claude Team o Enterprise na organisasyon, at maaaring labag ito sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.

### Pagpili ng account na may pinakamaraming natitira

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

Sabay-sabay na hinahanap ng `--auto` ang usage ng bawat account, gaya ng ginagawa ng `ccam usage`, at pinipili ang naka-log in na account na may pinakamaraming natitira; nilalaktawan nito ang mga account na nasa 100% ([paano](/docs/account-selection#choosing-by-usage)). Sinasabi naman ng linyang `→` ang dahilan ng pagpili. Dalawang option ang nagbabago sa pagraranggo nito sa mga account:

- `--max-usage <1-100>`: nauuna ang mga account na mas mababa sa usage na ito, at saka lang ang iba kapag walang mas mababa rito. Kapag walang option, ang `auto_max_usage` sa `config.toml` ang nalalapat, at kung wala rin iyon, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: kinukuha ng `headroom` ang may pinakamaliit na lingguhang usage sa mga account na nasa loob ng 3 puntos ng pinakamababang 5-oras na usage; ng `expiring`, ang account na unang magre-reset ang 5-oras na window; ng `expiring-weekly`, ang account na unang magre-reset ang linggo nito; at ng `balance`, ang may pinakamaraming natitirang lingguhang quota bawat araw ([mga strategy](/docs/account-selection#choosing-by-usage)). Kapag walang option, ang `auto_strategy` ang nalalapat, at kung wala rin iyon, ang `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: pumili rin ng mga account ng ibang organisasyon. Kapag wala ito, nananatili ang ccam sa organisasyon ng account na iniiwan mo, maliban kung may `cross_org = true` ([mga organisasyon](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: kapag walang account na may natitira, hintayin ang unang mag-reset sa halip na lumabas na may code 75. Hanggang 5 oras ang hinihintay ng ccam, o kung gaano katagal ang ibigay mo (`--wait=2h`). Inilalagay ang value pagkatapos ng `=`: tinatanggihan ang `--wait 2h` kasama ang pahiwatig na `--wait takes its value after '=': --wait=2h` ([mga detalye](/docs/account-selection#when-no-account-has-room)).

Gumagana lang ang apat na option na ito kasama ang `--auto`.

### Pagpapatuloy ng usapan

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

Binubuksan ng `--continue` (`-c`) ang huling usapan sa folder na ito sa bagong account, sa halip na bagong session, nagshe-share man o hindi ng kasaysayan ang dalawang account. Kapag kasama ang `--auto`, napupunta ang usapan sa account na may pinakamaraming natitira. Ipinapaliwanag ng [`--continue`](#continue) sa ibaba kung paano hinahanap ng ccam ang usapan at kung paano ito dinadala sa bagong account.

Gumagana lang ang `--brief` kasama ang `--continue`. Sa halip na i-resume ang buong usapan, nagsisimula ang bagong account ng bagong usapan mula sa buod ng huling usapan na isinusulat ng ccam, kaya hindi na nito binabasa ulit ang buong usapan ([`--brief`](#brief)).

### Pagpapasa ng mga option sa Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

Sinisimulan ng `--dsp` ang Claude Code na may `--dangerously-skip-permissions`, na para bang ibinigay mo ang option na iyon pagkatapos ng `--`. Hindi tulad ng `ccam <name>`, na nagpapasa ng lahat ng kasunod ng pangalan, binabasa mismo ng `ccam next` ang mga argument nito. Kaya inilalagay pagkatapos ng `--` ang iba pang option ng Claude Code, gaya ng `--model`, at ipinapasa ng ccam ang mga iyon sa `claude` nang walang pagbabago; sa `--continue`, nauuna sa mga iyon ang mga argument ng `--resume`. Kapag walang `--`, humihinto ang ccam na may `ccam: unknown flag: --model`.

### Pag-preview ng pipiliin

```sh
ccam --dry-run next --auto
```

Ipi-print ng `--dry-run` ang `→ <from> → <to>` at ang command line na patatakbuhin sana ng ccam, nang hindi sinisimulan ang Claude Code o itinatala ang pagsisimula, kaya hindi umuusad ang salitan. Kapag may `--continue` din, sinasabi rin nito kung aling usapan ang itutuloy:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Paano ito gumagana

Isinusulat ng bawat pagsisimula sa ccam ang oras nito sa `~/.local/state/ccam/last-used/<name>`, at binabasa ng `ccam next` ang mga file na ito para malaman kung aling account ang huli mong ginamit.

1. Inililista ng ccam ang mga account na may gumaganang login: Claude login sa `.credentials.json`, o sa Keychain sa macOS, na hindi pa tuluyang nag-expire o binura ng Claude Code. Walang plan limit ang mga account na gumagamit ng API key, at hindi kailanman pinipili ang mga iyon.
2. Kapag walang `--auto`, nagsasalitan ang mga account: nagsisimula ang ccam pagkatapos ng huli mong ginamit na account at kinukuha ang susunod na naka-log in na account ayon sa numero; kapag `use_priority = true`, ayon sa priority, saka sa numero. Sa `--continue`, nagsisimula ito sa account na may hawak ng usapan at nananatili sa organisasyon nito, maliban kung may `cross_org = true`.
3. Sa `--auto`, sabay-sabay na hinahanap ng ccam ang usage ng bawat account, gaya ng ginagawa ng `ccam usage`, at kinukuha ang may pinakamaraming natitira; kapag `use_priority = true`, ang mga account lang na may pinakamababang numero ng priority na may natitira pa ang isinasaalang-alang. Hindi isinasama ang mga account na nasa 100%, ang mga account ng ibang organisasyon (maliban kung may `--cross-org`) at ang mga folder na naka-log in sa parehong Claude account.
4. Saka sinisimulan ng ccam ang napiling account nang eksaktong gaya ng `ccam <name>`: sinusuri nito ang mga link ng account, inilalapat ang pag-share ng MCP, itinatala ang session, at pinapalitan ang sarili nito ng Claude Code ([Pag-switch ng account](/features/launch)).

Hakbang-hakbang na ipinapaliwanag ng [Paano pumipili ng account ang ccam](/docs/account-selection) ang dalawang patakaran, kasama ang mga setting na nagbabago sa mga ito (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) at kung ano ang nangyayari kapag walang account na may natitira: lumalabas ang ccam na may code 75, o sa `--wait`, hinihintay nito ang unang reset.

### --continue

1. Hinahanap ng ccam ang huling usapan sa folder na ito sa bawat account: sa mga file na `<session>.jsonl` sa `projects/<folder>/` (ang working folder ang pangalan ng folder, na naresolba ang mga link at ginawang `-` ang bawat character na hindi titik o numero, gaya ng pagpapangalan ng Claude Code), ang may pinakabagong prompt o sagot. Nilalaktawan ang mga session na walang ganito, gaya ng session na nagpatakbo lang ng `/mcp`, `/usage` o `/status`, o ang walang lamang file. Kung nag-iwan ng tala ang isang session (dahil sa usage limit o `/ccam:switch`, tingnan sa ibaba) at walang usapang may prompt o sagot nang higit sa 2 minuto pagkatapos nito, ang mismong session na iyon ang ginagamit; hindi binibilang ang mga hilerang isinusulat ng Claude Code sa `/exit`.
2. Ang account na may-ari nito ang account na iniiwan mo, at pinipili ang bagong account gaya ng nasa itaas, sa loob ng parehong organisasyon maliban kung may `cross_org = true` (o `--cross-org` kasama ang `--auto`). Kapag ilang account ang nagshe-share ng kasaysayang iyon, itinuturing itong pag-aari ng account na huling nagpatakbo ng usapan ayon sa `.claude.json` nito (`lastSessionId`); kung wala, ng account na huling ginamit.
3. Kung shine-share ng bagong account ang kasaysayang iyon (parehong group folder), sinisimulan ng ccam ang `claude --resume <session id>`, ang mismong usapang iyon (kung `--continue` ang ginamit, alinmang pinakabago sa folder ang bubuksan).
4. Kung hindi, sinisimulan nito ang `claude --resume <the conversation's file> --fork-session`: kinokopya ng Claude Code ang buong usapan, sa ilalim ng bagong session ID, sa sariling kasaysayan ng bagong account, at nananatili ang orihinal gaya ng dati. Mula noon, nahahanap na ito ng `--continue` ng bagong account.
5. Maliban kung magbigay ka ng `--agent` pagkatapos ng `--`, ipinapasa rin ng ccam ang agent na ginagamit ng usapan: ang setting na `agent` sa `.claude/settings.local.json` o `.claude/settings.json` ng folder, o sa `settings.json` ng account; kung wala, ang agent na binabanggit sa huling hilerang `agent-setting` ng usapan. Hindi ibinabalik ng Claude Code ang agent kapag kinokopya nito ang usapan (hakbang 4), kaya magpapatuloy sana ito bilang default na agent nito, na may lahat ng tool. Kapag hindi shine-share ng bagong account ang mga agent, plugin at settings ng luma (ang parehong mga folder na `agents` at `plugins` at ang `settings.json`, sa pamamagitan ng isang group), nagdadagdag ang ccam ng isa pang linya kasunod ng linyang tungkol sa paglipat: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

Sinasabi ng ccam kung gaano kalaki ang usapan, dahil babasahin ulit ng bagong account ang lahat ng ito sa unang sagot nito. Hindi kailanman shine-share ang mga prompt cache sa pagitan ng mga organisasyon, at sariling organisasyon ang bawat personal na plan, kaya kapag magkaiba ang organisasyon ng dalawang account, idinadagdag ng ccam ang `prompt caches are not shared between organizations, so the first reply reads it all again`. Kapag may mga MCP server na naka-sign in ang lumang account pero hindi ang bago, inililista ng ccam ang mga iyon: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Kapag shine-share ang `history` sa isang group, wala nang pagkopya, iisang usapan lang ang nananatili, at shine-share din ang mga checkpoint na ginagamit ng `/rewind` para ibalik ang code (`file-history/`).

### --brief

Nire-resume ng `--continue` ang buong usapan, at binabasa ulit ng bagong account ang lahat ng ito sa unang sagot nito. Bagong usapan naman ang sinisimulan ng `ccam next --continue --brief`, mula sa buod ng lumang usapan na isinusulat ng ccam nang hindi nagtatanong sa isang model:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

Ito ang laman ng buod, sa ganitong pagkakasunod-sunod; isinasama lang ang bawat bahagi kapag may laman ito:

1. ang pamagat ng usapan;
2. ang path ng transcript nito, para mahanapan ni Claude kapag kailangan nito ng detalye;
3. ang una mong request, kapag mahigit sa apat ang mga request mo;
4. ang buod na isinulat ng Claude Code noong huli nitong kinompact ang usapan;
5. ang huli mong apat na request, kasama ang mga `!` command at slash command gaya ng pagkaka-type mo;
6. ang huling sagot ni Claude;
7. ang todo list;
8. ang 10 file na huling binago ni Claude;
9. ang `git status --short --branch` ng folder, hanggang 800 character.

Hanggang 10 item lang ang itinatabi sa todo list: inaalis muna ang mga tapos nang item, saka ang mga hakbang na pinakamalayo pa, kaya naiiwan ang kasalukuyang hakbang at ang mga kasunod nito. Pinuputol sa gitna ang mahahabang bahagi, at nananatiling wala pang 16,000 character ang buong buod.

Sine-save ito ng ccam bilang `~/.local/state/ccam/brief/<session>.md`, na ikaw lang ang makakabasa, at inaalis ng susunod na `--brief` ang mga buod na mas matanda sa 7 araw. Nagsisimula ang Claude Code sa iisang prompt, at ina-attach nito ang file na binabanggit doon: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Pumapalit sa huling pangungusap ang prompt na ibibigay mo pagkatapos ng `--` (`Then: <your prompt>`), at sumusunod dito ang iba mo pang option pagkatapos ng `--`.

Tinatapos ng Claude Code ang mention sa `"` at pinuputol ito sa `#`, kaya kapag may alinman sa mga ito ang path ng buod, binabanggit ito ng ccam gamit ang path na relative sa working folder. Kapag may ganito rin ang relative path na iyon, binabanggit na lang ng prompt ang file, at binabasa ito ni Claude gamit ang Read tool nito, na nagtatanong muna dahil nasa labas ng mga working folder ang file (sa `-p` run na nasa Manual mode, tinatanggihan ng Claude Code ang pagbasa at nagpapatuloy si Claude nang walang buod).

Ipi-print ng `ccam --dry-run next --continue --brief` ang buod at wala itong sine-save. Nananatili ang lumang usapan gaya ng dati, at ang sinasabi lang ng buod ang alam ng bago, kaya gamitin ang `--brief` kapag mas mahalaga ang task kaysa sa bawat detalye kung paano ka nakarating doon. Kapag walang `--continue`, humihinto ang ccam na may `--brief works with --continue`; kapag hindi nito mabasa ang usapan o wala itong makitang maibubuod, humihinto ito at sinasabing kayang i-resume nang buo ang usapan ng `ccam next --continue` na walang `--brief`. Laging nire-resume ng [relay](#relay) at ng [`auto_switch`](#auto-switch) ang buong usapan. Inilalagay pagkatapos ng `--` ang sariling option na `--brief` ng Claude Code, gaya ng iba pa nitong option.

## Sa loob ng Claude Code

Nagdadagdag ang [ccam plugin](/docs/install#claude-code-plugin) ng dalawang hook (Claude Code 2.1.78 o mas bago):

- Kapag huminto ang isang turn sa usage limit, itinatala nito ang usapan at nagpapakita ito ng desktop notification sa mga terminal na sumusuporta rito (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Kilala nito ang bawat mensaheng itinuturing ng Claude Code na usage limit: ang 5-oras, lingguhan, karaniwan at model na limit (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` para sa allowance ng isang model), ang usage credits at spend limit, at ang organisasyong nagpahinto sa account.

  Kapag naisulat na ng Claude Code sa usapan ang tinanggihang request, itinatala rin ng hook ang punong window hanggang sa reset nito ([ang tala ng limit](/features/usage#the-limit-record)), maliban sa pagpapahintong itinakda ng isang organisasyon, na puwedeng alisin ng mga admin nito anumang oras. Hindi usage limit ang maikling throttle ng server o ang rate limit ng isang API key, kaya hindi ito ginagalaw ng hook, gayundin ang mga session na walang nagbabantay (mga `-p` run at background session). Itinuturing na paghinto ng session ang paghinto ng subagent o workflow agent sa usage limit, kahit naghihintay lang dito ang pangunahing usapan: isinusulat ng Claude Code ang tinanggihang request na iyon sa sariling file ng agent sa `subagents` folder ng session, at doon ito binabasa ng hook. Kapag sabay-sabay na huminto ang ilang agent, iisang tala at iisang notification lang ang nakukuha ng session.

  Naghihintay rin sa session ang Claude Code 2.1.234 at mas bago, at kusa itong nagpapatuloy pagkatapos ng 5-oras na reset; binibigyan ka ng notification ng pagpipiliang mag-switch na lang, at kapag naka-on ang [`auto_switch`](/features/auto-switch) (Linux at macOS), ang ccam ang magsi-switch para sa iyo kapag may natitira ang ibang account. Kapag walang ibang account na puwedeng pumalit, dahil walang ibang account na kabilang sa parehong Team o Enterprise na organisasyon, o walang ibang personal na plan (kapag naka-on ang `cross_org`, puwede ang alinmang ibang Claude account), nagtatapos na lang ang notification sa `You have no other personal plans, so ccam cannot move this conversation.` o `You have no other accounts in Acme, so ccam cannot move this conversation.`
- Itinatala ng `/ccam:switch [account]` ang usapan at tinatapos ang turn bago pa makagawa ng anumang request: i-type ang `/exit`, saka patakbuhin ang `ccam next --continue` para ituloy ito sa account na tinukoy mo (o sa susunod na account). Sa session na wala pang usapan, sinasabi nitong walang maitutuloy. Tumatakbo lang ito kapag ikaw mismo ang nag-type nito: mula sa plugin 0.3.2, hindi kayang patakbuhin ni Claude ang `/ccam:switch`, at kapag galing ito sa job na ini-schedule ni Claude (CronCreate, ScheduleWakeup o `.claude/scheduled_tasks.json`), plain text lang ang dating nito kay Claude.

  Kapag nasa labas ng organisasyon ng usapan ang account na tinukoy mo (seat ng ibang Team o Enterprise na organisasyon, personal na plan para sa usapang nasa seat o ang kabaligtaran, o API key account sa alinmang panig), nagtatanong muna ang `ccam next --continue`, anuman ang sabihin ng `cross_org`: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Ganoon din ang tanong nito bago gamitin ang account na ito mismo ang pumili kapag wala kang tinukoy, na puwedeng kunin mula sa ibang organisasyon kapag may `cross_org = true`: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. `y` o `yes` lang ang naglilipat ng usapan; sa Linux at macOS, itinatapon muna ang mga key na na-type bago ang tanong. Kapag iba ang sagot, o walang terminal na mapagtatanungan, naiiwan ang usapan at ang tala kung nasaan ang mga ito: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (kung ccam ang pumili ng account, pipili ulit ang `ccam next --continue`). Gaya sa mga awtomatikong pagpili, tugma sa alinmang organisasyon ang account na hindi matukoy ng ccam ang organisasyon.

Nasa `~/.local/state/ccam/handoff/<account>/<session>.json` ang tala, isang file bawat session, kaya hindi kailanman napapatungan ng dalawang session ng iisang account ang tala ng isa't isa. Itinatago ito nang 12 oras at isang beses lang ginagamit, kapag magsisimula na ang susunod na session; kapag pumalya ang pagsisimula, naiiwan ito para sa susunod na subok. Nakatali ito sa folder kung saan nagsimula ang session, kahit pagkatapos ng `cd` sa shell ng Claude Code. Ina-update ng `ccam rename` ang mga pangalan dito; kung naalis na ang account na binabanggit nito, sasabihin iyon ng ccam at pipili ito gaya ng dati.

### Relay

Kapag may `relay = true` sa itaas ng `config.toml`, patuloy na tumatakbo ang ccam kasabay ng mga interactive session sa halip na palitan ang sarili nito ng Claude Code, at pagkatapos ng `/ccam:switch`, kusa nitong itinutuloy ang usapan ng session na iyon (hindi nito ginagamit ang talang iniwan ng ibang session): tinatapos ng hook ang Claude Code, at pinapatakbo ng ccam ang `ccam next --continue` gamit ang tala ng session na iyon. Kapag walang tinukoy na account, kinukuha nito ang may pinakamaraming natitira, na isinasaalang-alang ang model ng usapan, at kung account ng ibang organisasyon iyon, na pinapayagan ng `cross_org = true`, nagtatanong muna ito, gaya ng nasa itaas, bago ilipat doon ang usapan. Sa Windows, hindi kayang tapusin ng hook ang Claude Code: i-type ang `/exit`, at itutuloy ito ng ccam. Hindi rin ito tinatapos ng hook para sa account na nasa labas ng organisasyon ng usapan: sinasabi nito ang `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, at magtatanong ang ccam, gaya ng nasa itaas, kapag na-type mo na ang `/exit`. Isang naghihintay na ccam process bawat session ang kapalit nito, kaya naka-off ito bilang default.

Pinapanatili ng session na idinaan sa relay ang hindi naibabalik ng pag-resume ng usapan: mga option gaya ng `--add-dir`, `--mcp-config`, ang mga listahan ng tool, `--settings`, `--plugin-dir` at ang mga option ng system prompt, ang permission mode ng usapan, ang effort level ng session at ang agent na ginagamit ng usapan (tingnan ang [`--continue`](#continue)). Ang Claude Code mismo ang nagbabalik ng `--model` at `--name` mula sa usapan. Inililista sa `ccam: not carried over: …` ang anumang iba pa (`--worktree`, `--debug`, `--remote-control`, mga option na hindi kilala ng ccam). Hindi kailanman nagtatanong ang paglipat tungkol sa shared na kasaysayan, at itinatapon ang anumang na-type mo habang tumatakbo ito; iisa lang ang puwede nitong itanong: ang tanong bago lumipat sa account ng ibang organisasyon.

Itinutuloy lang ng relay ang usapan kapag natapos ang Claude Code sa paraang hiniling ng `/ccam:switch`: hindi kapag nauna kang nag-type ng `/exit`, pumindot ng Ctrl+C habang natatapos ito, o nakatanggap ang ccam ng hangup o ibang signal, at hindi rin kapag wala na ang terminal. Sa ganoong kaso, naiiwan ang tala, at itutuloy ito ng `ccam next --continue` sa ibang pagkakataon. Hindi tinatapos ng hook ang session na sinimulan sa ilalim ng relay ng mas lumang bersyon ng ccam, o ang session na walang nagbabantay (mga `-p` run at background session); sa halip, ang mensaheng nagsasabing i-type ang `/exit` ang nakukuha nito. Tumatakbo nang walang relay ang `claude remote-control`.

### `auto_switch`

Kapag may `auto_switch = true` sa itaas ng `config.toml` (Linux at macOS), ang ccam na mismo ang naglilipat kapag pinahinto ng Claude Code ang isang interactive session sa usage limit at may natitira ang ibang account na kauri nito: tinatapos ng hook ng plugin ang Claude Code, at itinutuloy ng ccam ang usapan doon gaya ng ginagawa ng [relay](#relay) pagkatapos ng `/ccam:switch`. Naka-off ito bilang default at eksperimental pa, at baka lumabag sa [terms ng plan mo](/features/auto-switch#anthropic-s-terms) ang pag-on nito. Ipinapaliwanag ng [Awtomatikong pag-switch](/features/auto-switch) kung paano ito i-on, kailan ito naglilipat ng session, ano ang kapalit ng paglipat, ano ang hindi nito kailanman ginagawa, at ano ang sinasabi ng terms ng Anthropic.

## Patakbuhin ulit sa limit

Ginagamit ang `ccam next` para sa interactive session na huminto na. Hindi ka kayang hintayin ng non-interactive na run, gaya ng `claude -p` sa isang script o naka-schedule na job, kaya sa `--fallback` bago ang pangalan ng account, ang ccam na ang magsi-switch para dito:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Kapag walang pangalan ng account, gaya sa ikalawang linya, tumatakbo ang unang subok bilang account ng folder o bilang default na account. Mahabang anyo ng `ccam --fallback work` ang `ccam run --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. Gumagana lang ang `--fallback` kasama ang `-p` o `--print`; kung hindi, humihinto ang ccam at itinuturo ang `ccam next --auto --continue`.
2. Isang beses lang binabasa ang standard input na ipina-pipe, hanggang 10 MiB, at ibinibigay ito sa bawat subok. Gaya ng Claude Code, naghihintay ang ccam nang hanggang 3 segundo para magsimulang dumating ang input (maliban sa `--input-format stream-json`); kung nananatiling bukas ang pipe pero walang ipinapadala, walang input na makukuha ang run, at sinasabi iyon ng ccam sa standard error.
3. Sinisimulan ng ccam ang `claude` bilang child process sa halip na gamitin ang `exec`, pinipigil ang standard output nito, at ipinapasa ang standard error habang dumarating ito.
4. Kapag lumabas ang `claude` na may 0, o pumalya dahil sa ibang dahilan, ipinapasa nang walang pagbabago ang pinigil na output at ang exit code. Ganoon din sa run na tinapos ng signal (exit code na higit sa 128): hiniling itong huminto, kaya hindi na ito pinapatakbo ulit.
5. Itinuturing na usage limit ang pagpalya kapag iyon ang sinasabi ng mensahe ng Claude Code (alinman sa mga mensahe ng usage limit na kilala ng [hook](#inside-claude-code), kahit nasa loob ng output na `--output-format json` o `stream-json`), o kapag ipinapakita ng usage ng account na nasa 100% ang 5-oras, lingguhan o `--model` na window nito (kasama ang tala ng limit).
6. Saka itinatapon ang output ng subok na iyon at pinapatakbo ang parehong command bilang ibang naka-log in na account: ang pipiliin ng `--auto` ([paano](/docs/account-selection#choosing-by-usage)), saka ang mga account na hindi matingnan ang usage, ayon sa numero (kapag `use_priority = true`, ayon muna sa priority). Nilalaktawan ang mga account na nasa 100%, hindi kailanman sinusubukan ang mga account na may API key login, at hanggang isang beses lang sinusubukan ang bawat account.
7. Kapag kasama sa mga argument ang `-c`, `--continue`, `-r` o `--resume`, ang mga account lang sa parehong history group ang sinusubukan, para mahanap ang usapan.
8. Ang mga account lang ng parehong organisasyon ang sinusubukan, gaya sa `--auto` (inaalis ito ng `cross_org = true`).

Pinipili ang susunod na account ayon sa parehong mga patakaran ng `--auto` (`auto_max_usage`, `auto_strategy`, ang window ng `--model`). Kapag wala nang natitirang account, ipi-print ng ccam ang output ng huling subok, sasabihing walang naka-log in na account na may natitira pa, at lalabas na may code 75. Sa `--wait` bago ang pangalan ng account (`ccam --fallback --wait=2h work -p …`), hinihintay na lang nitong mag-reset ang unang account, saka puwede nitong subukan ulit ang bawat account; lagi muna itong naghihintay nang kahit isang beses, kaya hindi agad pinapatakbo ulit ang account na kaaabot lang sa limit nito. Nililimitahan ng tagal ang kabuuang oras ng paghihintay ng run, hindi ang bawat paghihintay. Kapag isinulat ito nang may espasyo (`--wait 30m`), tinatanggihan ito kasama ang parehong pahiwatig ng `ccam next`. Gumagana ang `--` sa unahan ng mga argument ng Claude Code gaya ng sa anumang pagsisimula (`ccam --fallback work -- -p …`). Ipi-print ng `ccam --dry-run --fallback work -p …` ang command ng unang subok.

Hindi kusang inililipat ang mga interactive session maliban kung i-on mo ang [`auto_switch`](/features/auto-switch). Kapag pinatakbo mo na ang `ccam statusline install`, idinadagdag ng status line ang `→ ccam next --auto --continue` kapag umabot na sa 90% ang 5-oras o lingguhang usage, maliban kung nagwa-wrap ito ng sarili mong status line command ([Usage ng bawat account](/features/usage)).

## Kaligtasan at mga espesyal na kaso

- Hindi kailanman pinipili ang mga account na walang login. Kapag walang ibang naka-log in na account, humihinto ang simpleng `ccam next` na may `no logged-in account other than <name>`.
- Sa `--continue` at walang usapan sa folder: `no account has a conversation in <folder> to continue`.
- Sa `--auto`, kapag walang natirang account dahil sa patakaran ng organisasyon: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Sa `--auto` at walang naka-log in na account: `no logged-in account to pick`. Kapag puno ang bawat account o hindi alam ang usage nito: `` no account with known usage and headroom (see `ccam usage`) ``. Parehong nagtatapos ang dalawa sa exit code 75.
- Gumagana lang ang `--max-usage`, `--strategy`, `--wait` at `--cross-org` kasama ang `--auto`, at tinatanggihan ang value na labas sa 1-100 o ang hindi kilalang strategy.
- Usapan lang ang kinokopya ng fork, hindi ang iba pang state ng account: hindi kasama ang mga checkpoint sa `file-history/` ng orihinal na account maliban kung shine-share ang kasaysayan.
- Gumagawa ng mga network request ang `--auto` kahit may `--dry-run`. Nagbabasa lang ito, at hindi kailanman sumusulat sa mga token file.
- Dumadaan sa parehong ruta ng `ccam <name>` ang pagsisimula ng napiling account, kaya pareho rin ang mga pagsusuri, kasama ang babala kapag may tumatakbo nang ibang Claude Code session sa folder na ito na nagshe-share ng parehong kasaysayan.
- Isinusulat lang ang `last-used` kapag talagang nagsimula ang Claude Code. Hindi ito ginagalaw ng `--dry-run`, kaya hindi umuusad ang salitan dahil sa dry run.
- Pinipigil ng `--fallback` ang standard output hanggang matapos ang isang subok, kaya buong dumarating sa dulo ang streaming output gaya ng `--output-format stream-json`. Hindi magagamit ang `--fallback` ng client na nagsi-stream ng `stream-json` na input at naghihintay ng sagot bago magpadala ng iba pa. Mananatili ang mga pagbabagong ginawa ng unang subok sa mga file bago nito naabot ang limit; uulitin ng susunod na subok ang prompt mula sa simula.

## Kaugnay

- [Paano pumipili ng account ang ccam](/docs/account-selection)
- [Awtomatikong pag-switch](/features/auto-switch)
- [Usage ng bawat account](/features/usage)
- [Pag-share sa pagitan ng mga account](/features/share)
- [Ano ang gagawin sa usage limit ng Claude Code](/guides/usage-limit-workflow)
