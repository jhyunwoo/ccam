---
title: "Kusasisha ccam"
description: "ccam update huweka toleo jipya zaidi la GitHub mahali pa ccam baada ya ukaguzi wa SHA-256; --check huripoti tu, na --version husakinisha tagi ya toleo fulani."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` hupakua toleo la ccam kutoka GitHub, hulithibitisha kwa `checksums.txt` ya toleo hilo, kisha huweka binary mpya mahali pa ile inayoendeshwa kwa hatua moja ya kubadilisha jina. Itumie ikiwa ulisakinisha ccam kwa script ya usakinishaji au kutoka kwenye archive. [Dashibodi](/features/dashboard) nayo huuliza GitHub kuhusu toleo jipya zaidi kila inapofunguliwa na hukupendekezea toleo hilo. Kitufe `U` hufuata hatua hizo hizo, baada ya kukuuliza kwanza. Amri nyingine haziwasiliani kamwe na GitHub, kwa hiyo hufanya kazi vivyo hivyo hata bila mtandao.

## Jinsi ya kutumia

### Kusakinisha toleo jipya zaidi

```sh
ccam update
```

`ccam update` huiuliza GitHub toleo jipya zaidi ni lipi, kisha hulipakua, hulikagua na huliweka mahali pa ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Kukiwa hakuna toleo jipya zaidi, ccam huchapisha `ccam 0.4.0 is up to date.` na haibadilishi chochote.

### Kuangalia kama kuna toleo jipya zaidi

```sh
ccam update --check
```

`--check` husema tu kama kuna toleo jipya zaidi, na haipakui chochote:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Kusakinisha toleo fulani

```sh
ccam update --version v0.3.0
```

`--version` husakinisha toleo unalolitaja, liwe jipya au la zamani kuliko ulilo nalo, hivyo pia ndiyo njia ya kurudi kwenye toleo la awali. Tagi lazima iwe na umbo la `vMAJOR.MINOR.PATCH`, na inaweza kuwa na kiambishi tamati cha pre-release au cha build; `v` ya mwanzo inaweza kuachwa. Tagi yenye umbo jingine hukataliwa, kwa mfano kwa ujumbe `--version takes a release tag such as v0.3.0, not "1.2"`. Ukitaja toleo ulilo nalo tayari, ccam huchapisha `ccam 0.4.0 is already installed.` `--check` na `--version` haziwezi kutumiwa pamoja.

### Kuona sasisho kabla ya kulifanya

```sh
ccam --dry-run update
```

Kwa `--dry-run`, ccam hutafuta tagi ya toleo jipya zaidi (isipokuwa kama `--version` imetaja tagi) na huipitisha binary katika ukaguzi ule ule, kisha huchapisha kile ambacho ingepakua, kuthibitisha na kubadilisha, bila kupakua chochote:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Jinsi inavyofanya kazi

ccam hukagua kilichopakuliwa kabla ya kugusa binary iliyosakinishwa, na huiweka binary mpya mahali pake kwa hatua moja ya kubadilisha jina. Hakuna sehemu ya msimbo huu inayoendeshwa unapoanzisha Claude Code.

1. ccam hupata binary inayoendeshwa na hufuata viungo vya ishara (symbolic links) hadi kwenye njia yake halisi. Kinachobadilishwa ni faili iliyo kwenye njia hiyo halisi.
2. Bila `--version`, ccam hutuma ombi kwa `<releases>/latest` bila kufuata redirect, na husoma tagi kutoka kwenye kichwa cha `Location` (`…/tag/v0.5.0`). Njia hii hutumia ukurasa wa matoleo badala ya GitHub API, hivyo kikomo cha API cha maombi 60 kwa saa hakihusiki. Utafutaji huu una muda wa kusubiri wa sekunde 10.
3. ccam hukagua kama tagi inalingana na muundo mkali. Tagi huishia ndani ya URL za kupakua na ndani ya amri ya shell inayochapishwa, kwa hiyo tagi yenye `/`, `%`, nafasi tupu au herufi maalum za shell haipiti. Kisha ccam huilinganisha na toleo linaloendeshwa; pre-release huhesabiwa kuwa ya zamani kuliko toleo kamili lenye namba ile ile.
4. ccam huamua kama inaruhusiwa kuibadilisha binary hata kidogo (tazama hapa chini).
5. ccam hupakua `ccam_<os>_<arch>.tar.gz` (kwenye Windows `ccam_windows_<arch>.zip`) na `checksums.txt` kwa wakati mmoja, ndani ya dakika 2 kwa faili zote mbili. Kila upakuaji una kikomo cha MB 256.
6. SHA-256 ya archive lazima ilingane na mstari wake katika `checksums.txt` kabla ya jambo lingine lolote kufanyika. Mstari usipokuwepo, au checksum ikitofautiana, sasisho husimama kwa `nothing was changed`.
7. ccam husoma archive na huchukua faili ya kawaida ya kwanza yenye jina `ccam` (`ccam.exe` kutoka kwenye zip ya Windows). Folda, viungo na maingizo mengine hupuuzwa, na binary nayo ina kikomo cha MB 256.
8. ccam huandika binary mpya kwenye faili ya muda `.ccam.tmp*` iliyo kando ya binary ya zamani, ikiwa na ruhusa (permission bits) za faili ya zamani. Faili hiyo huhifadhiwa kikamilifu kwenye diski, kisha hupewa jina la binary ya zamani na kuchukua mahali pake.

Kigezo cha mazingira `CCAM_RELEASES_URL` hutumika badala ya `https://github.com/jhyunwoo/ccam/releases`, kwa ajili ya kioo (mirror) au majaribio. Anwani hiyo lazima ifuate mpangilio ule ule: `<url>/latest` hufanya redirect kwenda `<url>/tag/<tag>`, na faili za toleo (assets) ziko katika `<url>/download/<tag>/<asset>`.

Mchakato mzima, kuanzia kutafuta tagi hadi kubadilisha jina:

<!-- motion:update-pipeline -->

Archive na `checksums.txt` hupakuliwa sambamba, na hakuna kinachoandikwa hadi checksum ilingane. Kubadilisha jina ni hatua moja isiyogawanyika (atomic): programu ikikatika ghafla au diski ikijaa, utabaki na binary ya zamani au mpya, kamwe si nusu yake. Amri za njia fupi kama `~/.local/bin/ccwork` ni viungo vya ishara (symlinks) vinavyoelekea binary ya ccam, kwa hiyo huendesha toleo jipya bila wewe kubadilisha chochote.

Kwenye Windows, faili ya programu inayoendeshwa haiwezi kubadilishwa wala kufutwa; inaweza tu kubadilishwa jina. ccam huandika binary mpya kwenye `ccam.exe.new`, hubadilisha jina la `ccam.exe` inayoendeshwa kuwa `ccam.exe.old`, kisha hubadilisha jina la faili mpya kuwa `ccam.exe`. Hatua ya mwisho ikishindwa, binary ya zamani hurudishiwa jina lake. Sasisho linalofuata hufuta faili za `ccam.exe.old` linazoweza kufuta; ikiwa kipindi bado kinaendeshwa kutoka `ccam.exe.old` ya awali, badala yake binary inayoendeshwa hupewa jina `ccam.exe.old-<time>`. Njia fupi zilizo hard links badala ya viungo vya ishara ([Amri za njia fupi](/features/shortcuts)) huhuishwa mara baada ya hapo, kwa hiyo nazo huendesha toleo jipya. Hii inahusu hard links za toleo lolote la zamani la ccam ambazo ccam iliziunda, si zile za binary iliyobadilishwa sasa hivi pekee.

### Usakinishaji kupitia kifurushi

Nakala ya ccam iliyosakinishwa kutoka `.deb` ni mali ya apt, na kuibadilisha bila apt kujua kungeiacha hifadhidata ya vifurushi isiendane na faili halisi. Kwa hiyo, kabla ya kupakua, ccam hukagua binary ni mali ya nani:

<!-- motion:update-managed -->

1. Binary iliyo katika `/usr/bin`, `/bin`, `/usr/sbin` au `/sbin` huhesabiwa kuwa inasimamiwa na mfumo wa vifurushi.
2. Mahali pengine, ikiwa `dpkg` imesakinishwa na `dpkg -S <path>` inafaulu, binary nayo huhesabiwa kuwa inasimamiwa na mfumo wa vifurushi.
3. Vinginevyo ccam huunda na kuondoa faili ya muda `.ccam-update-*` kando ya binary, ili kuthibitisha kwamba inaweza kuandika hapo.

Kwa binary inayosimamiwa na mfumo wa vifurushi, ccam husimama na huchapisha hatua za apt:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Kwenye mifumo mingine isiyo Linux, huchapishwa tu mstari wa script ya usakinishaji: kwenye Windows ni `irm https://ccam.dev/install.ps1 | iex`. Folda isipoweza kuandikwa, ccam hupendekeza uendeshe tena script ya usakinishaji, ambayo husakinisha ccam katika `~/.local/bin`.

## Usalama na hali maalum

- Build ya maendeleo huripoti toleo lake kama `dev` na haina toleo rasmi la kulinganisha nalo, kwa hiyo `ccam update` na `ccam update --check` huikataa. `ccam update --version vX.Y.Z` husakinisha toleo rasmi juu yake. Kwa builds zilizotengenezwa kwa `go install`, tazama [Sakinisha ccam](/docs/install#other-ways-to-install).
- Upakuaji ulioshindwa, faili ya toleo isiyopatikana kwa jukwaa lako, au checksum isiyolingana huacha binary iliyosakinishwa kama ilivyokuwa.
- Toleo lisilokuwepo hushindwa kwa `there is no release <tag>`. GitHub ikikataa kwa HTTP 403 au 429, ccam husema huenda ni kikomo cha kasi (rate limit) na hukuomba ujaribu tena baadaye.
- `--check` husoma tu. Haikagui kama binary inasimamiwa na mfumo wa vifurushi, wala kama inaweza kuandikwa.
- `--version` pamoja na tagi ya zamani ndiyo njia ya kurudi kwenye toleo la awali.

## Zinazohusiana

- [Sakinisha ccam](/docs/install)
- [Marejeo ya amri](/docs/commands)
- [Maswali yanayoulizwa mara kwa mara](/docs/faq)
