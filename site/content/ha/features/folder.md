---
title: "Asusai bisa folda"
description: "ccam folder yana sa folda da foldojin da ke cikinta su yi amfani da asusu ɗaya idan ka fara Claude Code babu sunan asusu, kamar work ga aikin kamfaninka."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` yana zaɓar asusun wata folda, kamar `work` ga lambar tushe ta kamfaninka: bayan `ccam folder work ~/code/company`, duk farawar da ba ta ambaci asusu ba a `~/code/company` ko foldojin da ke cikinta tana fara Claude Code da asusun `work`. A wajen wannan foldar, asusun tsoho yana farawa kamar da. Idan ka ambaci asusu, da `ccam personal` ko gajeren umarni kamar `ccpersonal`, koyaushe wannan asusun ne ke farawa.

## Amfani

### Saita asusun folda

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` yana sa `work` ya zama asusun `~/code/company` da kowace folda da ke ƙarƙashinta. Ka ba da asusun ta suna ko lamba, foldar kuma da hanya ta dangi (relative) ko cikakkiya (absolute); idan ba ka ba da folda ba, kamar a layi na biyu, ccam yana amfani da foldar da kake ciki. ccam yana ajiye foldar bayan ya warware symbolic links ɗinta, kuma idan ka sake saita folda, sabon asusun yana maye gurbin na da. Da `--dry-run`, ccam yana buga canjin ba tare da ya ajiye shi ba.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Ganin foldoji

```sh
ccam folder
```

`ccam folder` ba tare da arguments ba yana lissafa foldojin da ke da asusu, sannan ya nuna asusun da farawa za ta yi amfani da shi a foldar da kake ciki, da dalilin hakan:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Cire asusun folda

```sh
ccam folder --remove ~/code/company
```

`--remove` yana goge shigarwar ainihin wannan foldar kaɗai, ko ta foldar da kake ciki idan ba ka ba da ko ɗaya ba. Idan kana cikin ƙaramar folda da ba ta da shigarwa ta kanta, sai dai tana gadon asusu daga foldar da ke samanta, ccam yana ambaton foldar ta saman, kuma ba ya cire komai.

### Fara Claude Code a cikin foldar

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

A cikin `~/code/company`, wannan yana gudana da asusun `work`. Waɗannan farawa suna amfani da asusun foldar:

- `ccam -p "…"` da duk wata farawa da argument ɗinta na farko zaɓi ne na Claude Code
- `ccam run` ba tare da suna ba, da `ccam --dry-run`
- `ccam --fallback -p "…"` a yunƙurinsa na farko
- dashboard, wato `ccam` shi kaɗai, wanda ke buɗewa da cursor ɗinsa a kan asusun foldar, ko da ka isa foldar ta symbolic link

## Yadda yake aiki

Kowace folda shigarwa ɗaya ce ta `[[folder]]` a `~/.config/ccam/config.toml`, fayil ɗin da dama kowace farawa ke karantawa:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` yana mayar da foldar zuwa cikakkiyar hanya, bayan ya warware symbolic links, sannan ya ajiye ta. Sake saita folda yana maye gurbin asusunta.
2. Farawar da ba ta da suna tana duba shigarwar foldoji. Idan babu shigarwa ko ɗaya, tana ɗaukar asusun tsoho nan take.
3. In ba haka ba, tana kwatanta foldar aiki da kowane `path` a matsayin rubutu: foldar kanta ko wadda ke ƙarƙashinta, ba foldar da kawai take farawa da haruffa iri ɗaya ba (`/code/company` ba ya shafar `/code/companyx`). Shigarwa mafi zurfi ce ke rinjaye, don haka `~/code` zai iya zama `personal` alhali `~/code/company` na `work` ne.
4. Sai idan foldar aikin, kamar yadda aka bayar da ita, ba ta dace da kowace shigarwa ba, sannan ccam yake warware symbolic links ɗinta ya sake kwatantawa.
5. A Windows da macOS, kwatantawar ba ta kula da bambancin manyan haruffa da ƙanana, kamar yadda tsarin fayilolinsu yakan yi.

ccam ba ya karanta wani fayil ban da `config.toml`, don haka farawa a cikin folda ba ta ƙara lokacin da za a iya aunawa (ms 4.0 da shigarwa ko babu, `hyperfine`, gudu 300).

## Tsaro da yanayi na musamman

- `ccam rename` yana kai shigarwar foldoji zuwa sabon sunan, `ccam remove` kuma yana goge shigarwar asusun da aka cire.
- Shigarwar da asusunta ya daina wanzuwa tana dakatar da farawar da ba ta ambaci suna ba a wannan foldar: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` yana ba da rahoton irin waɗannan shigarwa, da shigarwar da foldarsu ta ɓace.
- `ccam next` yana zaɓa bi da bi ko bisa amfani, kuma ba ya duba foldoji.

## Masu alaƙa

- [Sauya asusai](/features/launch)
- [Gajerun umarni](/features/shortcuts)
- [Ƙara asusai](/features/accounts)
- [Bayanin umarnai](/docs/commands)
