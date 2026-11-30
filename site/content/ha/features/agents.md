---
title: "Zaman bayan fage na kowane asusu"
description: "ccam agents yana lissafa agents na bayan fage da zaman da ke buɗe na dukan asusanka na Claude Code a tebur ɗaya, ccam attach kuma yana buɗe ɗaya ta ID ɗinsa."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code yana ajiye zaman bayan fage (`claude --bg`, agent view) daban ga kowane asusu: `claude agents` yana nuna zaman asusun da yake aiki da shi kaɗai. `ccam agents` yana tambayar kowane asusu a lokaci ɗaya, sannan ya lissafa su tare, `ccam attach <id|name>` kuma yana buɗe zaman bayan fage da asusun da ya fara shi, ko wane ne.

## Amfani

### Fara zaman bayan fage

```sh
ccam work --bg "fix the flaky test"
```

`--bg` zaɓi ne na Claude Code kansa. ccam yana miƙa shi kamar kowane argument da ke bayan sunan asusu, don haka zaman yana gudana a bayan fage da asusun `work`.

### Lissafa zaman kowane asusu

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` yana tambayar kowane asusu a lokaci ɗaya, sannan ya lissafa zamansu a tebur ɗaya, sabo a farko:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` yana nuna yanayin zaman bayan fage (`working`, `blocked`, `done`, `failed`, `stopped`) da abin da process ɗinsa ke yi (`busy`, `waiting`, `idle`); zaman mu'amala da ke buɗe yana nuna `open`.

`--all` yana lissafa har zaman bayan fage da suka gama, suka gaza ko aka dakatar da su. `--json` yana buga zaman a JSON don rubutun umarni, kowanne tare da `account` ɗin da yake nasa.

### Buɗe zama

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` yana buɗe zaman bayan fage da asusun da ya fara shi. Farkon ID da babu wani mai irinsa ya isa, kamar a layi na biyu. Idan kuma ka ba da kalmar da ba farkon wani ID ba ce, ccam yana kwatanta ta da sunayen zaman ba tare da la'akari da manya ko ƙananan haruffa ba, kamar a layi na uku.

Duk abin da ke bayan ID yana zuwa `claude attach` ba tare da canji ba, har da flags: `ccam attach 49ec --dry-run` yana miƙa `--dry-run` ga Claude Code. Idan kana so ccam ya buga umarnin maimakon haka, ka saka `--dry-run` kafin ID ɗin (`ccam --dry-run attach 49ec` ko `ccam attach --dry-run 49ec`).

## Yadda yake aiki

1. Ga kowane asusu, ccam yana gudanar da `claude agents --json` (tare da `--all` idan ka bayar da shi) da `CLAUDE_CONFIG_DIR` na asusun, duka a lokaci guda, kowanne da iyakar lokaci ta daƙiƙa 15. Wannan yana karanta jerin zaman asusun kansa ne, kuma ba ya fara sabis na bayan fage na Claude Code.
2. ccam yana ba kowace shigarwa sunan asusunta, sannan ya jera su bisa lokacin farawa, sabo a farko. Asusun da bai amsa ba, ccam yana ambatonsa a standard error, ya bar shi a waje, sannan ya fita da lamba 1, don kada rubutun umarni ya ɗauki gazawa a matsayin jeri maras komai.
3. `ccam attach` yana neman `jobs/<id>` a foldar kowane asusu, inda Claude Code ke ajiye zaman bayan fage, sannan ya gudanar da `claude attach <id>` da wannan asusun, kamar yadda `ccam <name>` ke fara Claude Code. Kalmar da ba farkon ID ba ce, ccam yana kwatanta ta da sunayen zaman ba tare da la'akari da manya ko ƙananan haruffa ba; kalmar da ke kama da ID kuwa ba ya taɓa ɗaukar ta a matsayin suna.

## Tsaro da yanayi na musamman

- ID na zaman bayan fage na asusu ɗaya ne: `claude attach` da ka gudanar da wani asusu ba zai iya samun su ba. Wannan matsalar ce `ccam attach` ke warwarewa.
- Idan zaman da ke asusu biyu suna da farkon ID ɗaya ko kalma ɗaya a sunansu, `ccam attach` yana lissafa su, ya nemi ID ko suna mafi tsawo.
- ccam yana miƙa sabobin MCP da yake rabawa ga Claude Code da `--mcp-config=<file>` a argument ɗaya, wanda `claude agents` da `claude attach` ke karɓa; zaman bayan fage suna ci gaba da amfani da wannan fayil idan sun sake farawa.
- Sabis na bayan fage na asusun API key yana ɗaukar key ɗinsa daga shell ɗin da ya fara shi. Ka fara zaman bayan fage na farko na irin wannan asusu ta ccam (`ccam gw --bg …`), don sabis ɗin ya samu key ɗin.

## Masu alaƙa

- [Sauya asusai](/features/launch)
- [Zaɓar asusu don rubutun umarni](/features/pick)
- [Dashboard](/features/dashboard)
