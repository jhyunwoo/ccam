---
title: "Unang setup"
metaTitle: "Unang setup: magdagdag at mag-switch ng account"
description: "Unang setup ng ccam: idagdag ang mga Claude Code account, dalhin ang settings mo, bigyan sila ng shortcut gaya ng ccwork, i-on ang plugin at tingnan ang usage."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Gagabayan ka ng pahinang ito mula sa bagong install hanggang sa makapag-switch ka na sa pagitan ng mga account mo gamit ang isang salita lang. Una, [i-install ang ccam](/docs/install); kailangan nito ang Claude Code. Kung gumagamit ka na ng Claude Code, basahin ang [Gumagamit ka na ba ng ~/.claude?](#already-using-claude) sa dulo ng pahinang ito bago ka magsimula.

## 1. Idagdag ang una mong account

```sh
ccam add
```

Hihingin ng wizard ang pangalan, gaya ng `personal` o `work`, at itatanong kung aling mga item ang ishe-share ng account sa iba mo pang account at kung gagawa ng shortcut command (tingnan ang hakbang 3). Pagkatapos, pinapatakbo nito ang `claude auth login`, na nagbubukas ng browser para makapag-sign in ka. Sa remote na makina, baka mapunta ang browser mo sa `http://localhost:…/callback` na page na hindi naglo-load; i-paste ang address na iyon sa terminal at ang ccam na ang tatapos ng sign-in. Kapag tapos na ang sign-in, makikita mo ito:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Dalhin ang dati mong settings

Kung nagamit mo na ang Claude Code dati, nasa `~/.claude` ang settings, `CLAUDE.md` at mga extension mo, at nasa `~/.claude.json` ang mga MCP server mo. Pagkatapos ng unang account, iaalok ng wizard na kopyahin ang mga ito sa shared na group na `default` para makuha ng bawat account. Kung tumanggi ka, o idinagdag mo ang account nang walang wizard, ikaw mismo ang magpatakbo nito:

```sh
ccam migrate
```

Alinman sa dalawa, ipinapakita muna ng ccam kung ano ang kokopyahin nito, saka ito nagtatanong. Binabasa lang nito ang `~/.claude`, hindi ito kailanman kumokopya ng login, at hindi nito isinasama ang kasaysayan ng usapan maliban kung idagdag mo ang `--history`. Nasa [pagkopya ng dati nang setup](/features/share#copy-an-existing-setup) ang mga detalye.

## 3. Idagdag ang pangalawang account

```sh
ccam add work
```

Hindi na itatanong ng wizard ang pangalan dahil ibinigay mo na ito sa command line, at ipinapakita nito ang mga group na puwedeng salihan, na naka-check ang `default`. Sa pagkakataong ito, bigyan ang account ng sarili nitong shortcut command, gaya ng `ccwork`, para masimulan mo ito sa isang salita. Pagkatapos ng mga group, magtatanong ang wizard:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Pindutin ang `y`, saka mag-type ng pangalan, o pindutin ang Enter para gamitin ang iminumungkahi:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Pagkatapos, mag-sign in sa browser gamit ang isa pang account. Kinukumpirma ng ccam ang account at ang shortcut nito:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Mag-switch ng account

Sinisimulan ng `ccam work` ang Claude Code bilang work account. Kung nilaktawan mo ang tanong tungkol sa shortcut, puwede kang magdagdag nito anumang oras:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Ngayon, sinisimulan ng bawat isa sa mga command na ito ang Claude Code bilang work account (`2` ang numero nito sa `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

Kapag `ccam` lang ang pinatakbo mo, bubukas ang [dashboard](/features/dashboard): pumunta sa isang account gamit ang mga arrow key o ang numero nito, saka pindutin ang Enter. Nasa [Pag-switch ng account](/features/launch) ang lahat ng paraan para simulan ang isang account.

Ipinapasa nang walang pagbabago sa Claude Code ang lahat ng kasunod ng shortcut o ng pangalan ng account, kaya magagamit mo pa rin ang mga option na alam mo na:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. I-on ang plugin at ang status line

Dalawa pang hakbang ang magpapadali sa pagharap sa mga usage limit. Una, i-install ang ccam plugin sa loob ng Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Sinasabihan ka ng plugin kapag huminto ang isang session sa usage limit, at itinatala nito ang limit para hindi piliin ulit ng ccam ang account na iyon nang masyadong maaga. Idinadagdag din nito ang `/ccam:switch`, at hinahayaan nito si Claude na ipasa ang mga bahagi ng isang task sa iba mo pang account gamit ang `ccam agent`. Isang beses mo lang itong i-install: shine-share ng group na `default` ang mga extension at `settings.json`, kaya makukuha ng bawat account doon ang plugin. Ipinapakita ng `ccam ext` kung aling mga account ang naglo-load nito. Ipinapaliwanag ng [Mga skill at plugin](/docs/skills) kung para saan ang bawat skill at command.

Pagkatapos, ilagay ang pangalan ng account at ang usage nito sa status line ng Claude Code:

```sh
ccam statusline install
```

Ganito na ang makikita mo sa status line, halimbawa `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (may bar at oras bago mag-reset ang bawat limit), kaya hindi ka na mabibigla sa limit.

## 6. Piliin kung ano ang ishe-share

Bilang default, shine-share ng mga account ang mga MCP server, `settings.json`, ang global na `CLAUDE.md` at mga extension (agent, command, skill at plugin) sa pamamagitan ng group na `default`. Hindi kasama ang kasaysayan ng usapan. Idagdag ito sa group kung gusto mong maituloy ang usapan sa ibang account:

```sh
ccam group set default --add history
```

Bago ito may baguhin, ipinapakita ng ccam kung ano ang ililipat nito sa bawat account. Nasa [pag-share sa pagitan ng mga account](/features/share) ang mga detalye.

## 7. Tingnan ang usage at magpatuloy kapag naabot ang limit

```sh
ccam usage
ccam next --continue
```

Ipinapakita ng `ccam usage` ang 5-oras at lingguhang usage ng bawat account ([Usage ng bawat account](/features/usage)). Kapag naabot ng isang account ang limit nito, binubuksan ng `ccam next --continue` ang parehong usapan bilang susunod na account, at ganoon din ang ginagawa ng `/ccam:switch` mula sa loob ng Claude Code ([Pagpapatuloy sa limit](/features/next)). Sa Linux at macOS, puwedeng ang [awtomatikong pag-switch](/features/auto-switch) na ang gumawa ng paglipat para sa iyo. Sa mahabang task, puwede ring ipasa ni Claude ang mga bahagi nito sa iba mo pang account gamit ang [`ccam agent`](/features/agent).

## Gumagamit ka na ba ng ~/.claude?

Irehistro ito sa halip na mag-sign in ulit:

```sh
ccam import
```

Mananatili ang folder kung nasaan ito, at gagana pa rin gaya ng dati ang karaniwang `claude`.
