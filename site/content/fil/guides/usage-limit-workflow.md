---
title: "Ano ang gagawin sa usage limit ng Claude Code"
description: "Hintayin ang reset, o ituloy agad ang parehong usapan sa ibang Claude Code account. Paano gumagana ang 5-oras at lingguhang limit, hakbang-hakbang."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Kapag naabot ng isang account ang usage limit nito (na madalas ding tawaging rate limit), dalawa ang pagpipilian mo: maghintay hanggang mag-reset ang limit, o ituloy ngayon din ang parehong usapan sa isa pang account mo. Sa ccam, isang command lang ang pangalawa: `ccam next --auto --continue`.

## Anong mga limit ang mayroon sa Claude Code?

Sa mga Pro at Max plan, may [5-oras na session limit at lingguhang limit](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan) ang Claude Code. Sakop din ng dalawang limit na ito ang Claude sa web at sa mga app, at sabay na ibinibilang sa dalawa ang bawat paggamit. Kapag naubos ang isa, [magpapakita ang Claude Code ng mensahe](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) gaya ng "You've hit your session limit · resets 3:45pm". Walang maitutulong ang pagpapalit ng model, dahil saklaw ng mga limit ang lahat ng model.

## Opsyon 1: hintayin ang reset

Kung iisa lang ang account mo, maghintay. [Naghihintay sa bukas na session](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) ang mga bagong bersyon ng Claude Code, at kusang itinutuloy ang gawain kapag nag-reset na ang limit. Ipinapakita ng `/usage` sa loob ng Claude Code kung gaano na kalaki ang nagamit mo sa mga limit ng plan mo.

## Opsyon 2: ituloy ngayon sa ibang account

Kung may pangalawa kang account, maitutuloy mo agad ang parehong usapan. Isang beses mo lang itong ise-set up:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Habang nagtatrabaho ka, makikita na sa status line ang account at ang 5-oras na usage nito, kaya hindi ka na mabibigla sa limit.

Kapag naabot ang limit, lumabas sa Claude Code (`/exit`), saka patakbuhin ito:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

Buksan ang usapan sa account na may pinakamaraming natitira:

```sh
ccam next --auto --continue
```

Magsisimula ang Claude Code bilang `work`, dala ang pinakahuling usapan sa kasalukuyang folder at lahat ng napag-usapan na. Kapag shared ang kasaysayan (ang `ccam group set default --add history` sa itaas), iisang usapan ang ginagamit ng dalawang account. Kung hindi, kinokopya ng Claude Code ang usapan papunta sa `work`, at sasabihin ng ccam kung ilang token ang kailangang basahin ulit ng unang sagot.

Kapag may [ccam plugin](/docs/install#claude-code-plugin) sa Claude Code, nagpapakita ng notification ang session na huminto sa limit nito, at itinatala nito ang window na napuno. Kaya hindi na ulit pipiliin ng `ccam next --auto` ang account na iyon bago ito mag-reset. Nag-iiwan naman ang `/ccam:switch` (o `/ccam:switch work`) ng tala tungkol sa usapan para sa `ccam next --continue`, kaya eksaktong ang usapang iyon ang itutuloy nito.

**Mga seat ng Team at Enterprise.** Lumilipat din ang awtomatikong pagpili ng account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ang `n` sa dashboard at, kapag in-on mo na, ang [`auto_switch`](/features/auto-switch)) sa pagitan ng mga seat ng iisang Claude Team o Enterprise na organisasyon, at maaaring labag ito sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.

## Awtomatiko bang nagsi-switch ng account ang ccam?

Ginagawa lang nito iyon kapag in-on mo.

- Bilang default, walang tumatakbong ccam habang nagtatrabaho ka: pinapalitan nito ang sarili ng Claude Code sa pagsisimula, kaya ikaw ang nagpapasya kung kailan magsi-switch. Pinipili ng `ccam next --auto` ang account na may pinakamaraming natitira, sa loob ng iisang Team o Enterprise na organisasyon o sa mga personal na plan ([paano pumipili ang ccam](/docs/account-selection#choosing-by-usage)).
- Kapag may `relay = true` sa `config.toml`, patuloy namang tumatakbo ang ccam kasabay ng session, kaya kusang itinutuloy ng `/ccam:switch` ang usapan, dala ang mga option, permission mode, effort level at agent ng session. Bago nito ilipat ang usapan sa account ng ibang organisasyon, magtatanong muna ang ccam.
- Kapag may `auto_switch = true` (Linux at macOS; experimental), ang ccam na rin ang nagsi-switch: kapag pinahinto ng Claude Code ang session sa limit nito at may natitira pa sa ibang account na kauri nito, tinatapos ng ccam ang session at doon itinutuloy ang usapan ([mga kondisyon at kapalit](/features/auto-switch)).

May ibang tool na nagpapalit na lang ng login ng tumatakbong session; ipinapaliwanag ng [ccam at iba pang account switcher](/compare/account-switchers) ang pagkakaiba.

## Mga dapat tandaan

- Patakbuhin ang `ccam next --continue` sa parehong folder na pinagtrabahuhan mo, dahil nakaimbak ang mga usapan ayon sa project folder.
- Iwasang patakbuhin nang sabay ang dalawang account sa iisang usapan. Babalaan ka ng ccam kapag sinubukan mo.
- Kapag hindi shared ang kasaysayan, kinokopya ang usapan sa kabilang account, at magkahiwalay nang nagbabago ang dalawang kopya pagkatapos. Naiiwan sa unang account ang mga checkpoint na ginagamit ng `/rewind` para ibalik ang code.
- Baka mas malaking bahagi ng limit kaysa karaniwan ang magamit ng unang mensahe sa bagong account, dahil wala pang cache ng usapan ang account na iyon. Sinisimulan naman ito ng `ccam next --continue --brief` mula sa maikling buod.
- Kung puwede kang mag-switch ng account sa ganitong paraan, nakadepende iyan sa terms na sumasaklaw sa bawat account.

Nasa [Usage ng bawat account](/features/usage) at [Pagpapatuloy sa limit](/features/next) ang lahat ng option.
