---
title: "Saitin farko"
metaTitle: "Saitin farko: ƙara da sauya asusun Claude Code"
description: "Saita ccam tun daga farko: ƙara asusanka na Claude Code, kawo saitunanka, ba kowanne gajeren umarni kamar ccwork, kunna plugin ɗin, ka kuma duba amfani."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Wannan shafin zai bi da kai tun daga lokacin da ka gama girka ccam har ka kai ga asusan da za ka iya sauyawa tsakaninsu da kalma ɗaya. Ka fara [girka ccam](/docs/install); yana buƙatar Claude Code. Idan kana amfani da Claude Code tuni, ka karanta [Kana amfani da ~/.claude tuni?](#already-using-claude) a ƙarshen shafin kafin ka fara.

## 1. Ƙara asusunka na farko

```sh
ccam add
```

Mataimakin saitawa (wizard) zai tambaye ka suna kamar `personal` ko `work`, abubuwan da asusun zai raba da sauran asusanka, da kuma ko a ƙirƙiri gajeren umarni (duba mataki na 3). Sannan zai gudanar da `claude auth login`, wanda ke buɗe burauza don ka shiga. A kwamfutar nesa, burauzarka na iya tsayawa a shafin `http://localhost:…/callback` da ba ya buɗewa. Ka liƙa wannan adireshin a terminal, sai ccam ya kammala shigar. Idan shigar ta kammala, za ka ga:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Kawo saitunanka da ke akwai

Idan ka taɓa amfani da Claude Code a baya, saitunanka, `CLAUDE.md` da extensions suna cikin `~/.claude`, sabobin MCP naka kuma suna cikin `~/.claude.json`. Bayan asusu na farko, mataimakin saitawa yana tayin kwafe su zuwa rukunin `default` da ake rabawa, don kowane asusu ya same su. Idan ka ce a'a, ko ka ƙara asusun ba tare da mataimakin ba, gudanar da shi da kanka:

```sh
ccam migrate
```

Ko ta wace hanya, ccam zai nuna maka abin da zai kwafa, ya tambaye ka kafin ya fara. Karanta `~/.claude` kawai yake yi, ba ya taɓa kwafar bayanan shiga, kuma ba ya haɗa da tarihin tattaunawa sai ka ƙara `--history`. Don cikakken bayani, duba [kwafar saitin da ke akwai](/features/share#copy-an-existing-setup).

## 3. Ƙara asusu na biyu

```sh
ccam add work
```

Mataimakin ba zai tambayi suna ba, tunda ka riga ka ba da shi a layin umarni. Zai nuna rukunonin da asusun zai shiga, tare da alama a kan `default`. A wannan karon, ka ba asusun gajeren umarninsa, kamar `ccwork`, don ka iya buɗe shi da kalma ɗaya. Bayan rukunonin, mataimakin zai tambaya:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Danna `y`, sannan ka rubuta suna, ko ka danna Enter don amfani da sunan da aka ba da shawara:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Sannan ka shiga da ɗayan asusun a burauza. ccam zai tabbatar da asusun da gajeren umarninsa:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Sauya asusu

`ccam work` yana buɗe Claude Code da asusun work. Idan ka tsallake tambayar gajeren umarni, za ka iya ƙara shi a kowane lokaci:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Yanzu kowanne daga cikin waɗannan umarnai yana buɗe Claude Code da asusun work (`2` ita ce lambarsa a `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

Idan ka gudanar da `ccam` shi kaɗai, zai buɗe [dashboard](/features/dashboard): ka matsa kan asusu da maɓallan kibiya ko da lambarsa, sannan ka danna Enter. Shafin [Sauya asusai](/features/launch) yana nuna duk hanyoyin buɗe asusu.

Duk abin da ke bayan gajeren umarnin ko sunan asusun yana zuwa Claude Code kamar yadda yake, don haka za ka ci gaba da amfani da zaɓuɓɓukan da ka saba da su:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Kunna plugin ɗin da layin matsayi

Ƙarin matakai biyu za su sauƙaƙa maka sha'anin iyakokin amfani. Na farko, girka plugin ɗin ccam a cikin Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Plugin ɗin yana sanar da kai idan zama ya tsaya a iyakar amfani, ya rubuta iyakar don kada ccam ya sake zaɓar wannan asusun da wuri, ya ƙara `/ccam:switch`, kuma ya ba Claude damar miƙa sassan aiki ga sauran asusanka da `ccam agent`. Sau ɗaya kawai za ka girka shi: rukunin `default` yana raba extensions da `settings.json`, don haka kowane asusu da ke cikinsa yana samun plugin ɗin. `ccam ext` yana nuna asusan da ke loda shi. [Skills da plugins](/docs/skills) yana bayyana abin da kowane skill da umarni ke da amfani a kai.

Sannan ka saka sunan asusun da amfaninsa a layin matsayi na Claude Code:

```sh
ccam statusline install
```

Yanzu layin matsayi zai nuna wani abu kamar `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (sanda da lokacin sake saiti ga kowace iyaka), don kada iyaka ta zo maka ba zato.

## 6. Zaɓi abin da za a raba

Ta tsohuwa, asusai suna raba sabobin MCP, `settings.json`, `CLAUDE.md` na gaba ɗaya da extensions (agents, commands, skills da plugins) ta rukunin `default`. Amma ba sa raba tarihin tattaunawa. Ƙara shi a rukunin idan kana so ka ci gaba da tattaunawa daga wani asusu zuwa wani:

```sh
ccam group set default --add history
```

Kafin ccam ya canza wani abu, zai nuna maka abin da zai matsar ga kowane asusu. Don cikakken bayani, duba [rabawa tsakanin asusai](/features/share).

## 7. Duba amfani, ka ci gaba idan an kai iyaka

```sh
ccam usage
ccam next --continue
```

`ccam usage` yana nuna amfanin awa 5 da na mako na kowane asusu ([Amfanin kowane asusu](/features/usage)). Idan wani asusu ya kai iyakarsa, `ccam next --continue` yana buɗe wannan tattaunawar a asusu na gaba, kuma `/ccam:switch` yana yin haka daga cikin Claude Code ([Ci gaba idan an kai iyaka](/features/next)). A Linux da macOS, [sauya asusu ta atomatik](/features/auto-switch) zai iya yi maka wannan sauyawar. Idan aiki ya yi tsawo, Claude zai iya miƙa sassansa ga sauran asusanka da [`ccam agent`](/features/agent).

## Kana amfani da ~/.claude tuni?

Ka yi mata rajista maimakon ka sake shiga:

```sh
ccam import
```

Foldar tana nan a inda take, kuma `claude` kai tsaye yana ci gaba da aiki kamar da.
