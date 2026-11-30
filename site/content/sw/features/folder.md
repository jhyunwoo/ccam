---
title: "Akaunti kwa folda"
description: "ccam folder hufanya folda na kila kitu kilicho chini yake kitumie akaunti moja unapoanzisha Claude Code bila jina la akaunti, kama work kwa msimbo wa kampuni."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` huchagua akaunti ya folda, kama `work` kwa msimbo wa kampuni yako: baada ya `ccam folder work ~/code/company`, uanzishaji wowote usio na jina la akaunti ndani ya `~/code/company` au folda zake ndogo huanzisha Claude Code kama `work`. Nje ya folda hiyo, akaunti chaguo-msingi huanza kama awali. Ukitaja akaunti, kwa `ccam personal` au kwa njia fupi kama `ccpersonal`, akaunti hiyo ndiyo huanza kila mara.

## Jinsi ya kutumia

### Kuweka akaunti ya folda

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` huifanya `work` kuwa akaunti ya `~/code/company` na ya kila folda iliyo chini yake. Taja akaunti kwa jina au kwa namba, na folda kama njia isiyo kamili (relative) au kamili (absolute); bila folda, kama katika mstari wa pili, ccam hutumia folda ya sasa. ccam huhifadhi folda baada ya kufuata viungo vyake vya ishara (symbolic links), na kuweka folda tena hubadilisha akaunti yake. Kwa `--dry-run`, ccam huchapisha badiliko bila kulihifadhi.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Kuona folda

```sh
ccam folder
```

`ccam folder` bila hoja huorodhesha folda zilizo na akaunti, kisha akaunti ambayo uanzishaji ungetumia katika folda ya sasa, na sababu yake:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Kuondoa akaunti ya folda

```sh
ccam folder --remove ~/code/company
```

`--remove` hufuta ingizo la folda hiyo hasa, au la folda ya sasa usipotaja folda. Katika folda ndogo inayorithi tu akaunti yake kutoka folda mzazi, ccam hutaja folda mzazi na haiondoi chochote.

### Kuanzisha Claude Code ndani ya folda

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

Ndani ya `~/code/company`, amri hii huendeshwa kama `work`. Uanzishaji ufuatao hutumia akaunti ya folda:

- `ccam -p "…"` na uanzishaji mwingine wowote ambao hoja yake ya kwanza ni chaguo la Claude Code
- `ccam run` bila jina, na `ccam --dry-run`
- `ccam --fallback -p "…"` katika jaribio lake la kwanza
- dashibodi, `ccam` peke yake, ambayo hufunguka kishale kikiwa kwenye akaunti ya folda, hata kama ulifika kwenye folda kupitia kiungo cha ishara

## Jinsi inavyofanya kazi

Kila folda ni ingizo moja la `[[folder]]` katika `~/.config/ccam/config.toml`, faili ambayo kila uanzishaji husoma hata hivyo:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` hugeuza folda kuwa njia kamili, viungo vya ishara vikiwa vimefuatwa, na huihifadhi. Kuweka folda tena hubadilisha akaunti yake.
2. Uanzishaji bila jina huangalia maingizo ya folda. Kukiwa hakuna maingizo, huchukua akaunti chaguo-msingi papo hapo.
3. Vinginevyo hulinganisha folda ya kazi (working directory) na kila `path` kama maandishi: folda yenyewe au iliyo chini yake, kamwe si folda inayoanza tu kwa herufi zile zile (`/code/company` haijumuishi `/code/companyx`). Ingizo lililo ndani zaidi hushinda, kwa hiyo `~/code` inaweza kuwa `personal` huku `~/code/company` ikiwa `work`.
4. Ikiwa tu folda ya kazi, kama ilivyotolewa, hailingani na ingizo lolote, ndipo ccam hufuata viungo vyake vya ishara na kulinganisha tena.
5. Kwenye Windows na macOS, ulinganisho hupuuza herufi kubwa na ndogo, kama mifumo ya faili ya huko inavyofanya kwa kawaida.

Hakuna faili nyingine inayosomwa isipokuwa `config.toml`, kwa hiyo uanzishaji ndani ya folda hauongezi muda unaoweza kupimwa (ms 4.0 kukiwa na maingizo au bila, `hyperfine`, mizunguko 300).

## Usalama na hali maalum

- `ccam rename` huhamishia maingizo ya folda kwenye jina jipya, na `ccam remove` hufuta maingizo ya akaunti iliyoondolewa.
- Ingizo ambalo akaunti yake haipo tena husimamisha uanzishaji usio na jina katika folda hiyo: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` huripoti maingizo kama hayo, pamoja na maingizo ambayo folda zake hazipo tena.
- `ccam next` huchagua kwa zamu au kwa matumizi na haiangalii folda.

## Zinazohusiana

- [Kubadili akaunti](/features/launch)
- [Amri za njia fupi](/features/shortcuts)
- [Kuongeza akaunti](/features/accounts)
- [Marejeo ya amri](/docs/commands)
