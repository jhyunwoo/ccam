---
title: "Skills da plugins"
metaTitle: "Skills da plugins na ccam don Claude Code"
description: "Girka plugins na ccam don Claude Code, ka ga abin da kowane skill da umarni ke yi, lokacin amfani da shi da abin da za ka faɗa wa Claude don ya fara shi."
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` umarni ne da kake rubutawa a terminal. Plugins ɗinsa suna kawo shi cikin Claude Code, don ka iya tambaya da kalmomi na yau da kullum: "wane asusu ne ke da sarari?", "yi amfani da sauran asusuna don wannan", "me ya sa wannan skill ɗin ba ya nan a nan?" Sai Claude ya gudanar maka da umarnin `ccam` da ya dace.

Plugins guda uku ne. Yawancin mutane suna buƙatar na farko ne kawai.

| Plugin | Abin da ake amfani da shi don | Abin da yake ƙarawa |
| --- | --- | --- |
| `ccam` | Aiki da asusanka daga cikin Claude Code | skill ɗin `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` da sanarwa idan an kai iyakar amfani |
| `ccam-agents` | Kallon agents da ke yi wa zamanka aiki | taga a gefen tattaunawar, `/ccam-agents` |
| `ccam-herdr` | Amfani da ccam a herdr ko Herdr app | sunayen asusai a sidebar na herdr da a terminals na Herdr app, tattaunawa da ke dawowa bayan sake farawa |

Skill tarin umarnai ne da Claude ke karantawa idan buƙatarka ta dace da shi, don haka ba sai ka tuna sunansa ba. Abin da ya fara da `/` kai ne ke rubuta shi. Claude kuma yana iya fara `/ccam:usage`, `/ccam:ext` da `/ccam:agent-driven-development` da kansa idan buƙatarka ta dace. `/ccam:switch` yana gudana ne kawai idan kai ka rubuta shi.

## Wanne nake buƙata?

| Abin da kake so | Abin da za ka yi amfani da shi |
| --- | --- |
| ka ga asusun da ke da sarari | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), ko ka tambayi Claude |
| ka ci gaba da wannan tattaunawar a wani asusu | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| ka sa sauran asusanka su yi sassan wani babban aiki | [skill ɗin `ccam`](#the-ccam-skill-ask-in-plain-words): "yi amfani da sauran asusuna don wannan" |
| ka aiwatar da shirin da aka rubuta, da bita bayan kowane aiki | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| ka gano dalilin da ya sa skill ko sabar MCP ba ta nan a asusu ɗaya | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| ka ga agents da ke gudana, da asusun da kowanne ke amfani da shi | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| ka bambanta asusanka a herdr ko Herdr app | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Girka plugins

Kana buƙatar ccam kansa tukuna ([Girka ccam](/docs/install)), kuma dole `ccam` ya kasance a cikin `PATH` da Claude Code ke gani. Umarnan da ke ƙasa suna buƙatar Claude Code 2.1.292 ko sama da haka; `claude update` yana kawo sabuwar siga.

### 1. Girka

Ka fara Claude Code da ccam, misali `ccam work`, sannan ka rubuta wannan a prompt ɗinsa:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Ka ƙara sauran biyun ne kawai idan kana so:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Za ka iya girkawa daga shell ma. ccam yana miƙa duk abin da ke bayan sunan asusun ga Claude Code:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Zaman da ke buɗe tuni ba zai loda plugin ɗin ba har sai ka sake fara shi.

### 2. Duba asusan da ke da shi

Asusan da ke raba extensions da `settings.json` ta rukuni, kamar yadda rukunin `default` ke yi, duk suna loda plugin da ka girka sau ɗaya. `ccam ext` yana nuna wanda ke da shi:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` yana nufin asusun yana samun plugin ɗin daga wannan rukunin, `account` kuma yana nufin asusun yana da shi a foldarsa. `-` yana nufin ba shi da plugin ɗin: ka fara wannan asusun (`ccam side`) ka girka masa shi ma. `(off)` yana nufin an girka shi amma an kashe shi; ka kunna shi da `/plugin` a zaman wannan asusun.

### 3. Sabunta ko cire

Don samun sabuwar siga, ka rubuta `/plugin`, ka buɗe plugin ɗin a shafin **Installed**, ka zaɓi **Update now**, ko ka gudanar da wannan a shell:

```sh
ccam work plugin update ccam@ccam
```

Plugins suna fitowa ne daga repository ɗaya da ccam, kuma sabon skill na iya amfani da sabon zaɓi na ccam, don haka ka gudanar da `ccam update` shi ma.

Don cire plugin, ka rubuta wannan a zama. Don kashe shi na ɗan lokaci, ka yi amfani da shafin **Installed**.

```text
/plugin uninstall ccam@ccam
```

Ka sake fara zaman bayan sabuntawa. Asusan da ke raba plugin ɗin ta rukuni suna raba waɗannan canje-canje ma: abin da ka sabunta, ka kashe ko ka cire a ɗaya daga cikinsu yana canzawa ga dukansu.

## Skill ɗin ccam: ka tambaya da kalmomi na yau da kullum

Wannan skill ɗin shi ne za ka fi amfani da shi, kuma ba ka kiran sa. Claude yana karanta shi idan ka yi magana game da asusanka, iyakar amfani ko aiki a lokaci guda. Yana koya wa Claude umarnin `ccam` da ke amsa tambayarka da wanda dole ya bar maka.

**Ka yi amfani da shi idan**

- kana shirin fara wani babban aiki kuma kana son sanin asusun da ke da sarari a gare shi;
- aiki ɗaya ya yi girma har zai cinye iyakar awa 5 ta wannan asusun;
- kana da ayyuka masu zaman kansu da dama, kamar gyaran gwaje-gwaje a packages uku;
- kana son ra'ayi na biyu game da wani canji daga agent da bai ga tattaunawarka ba;
- skill ko sabar MCP tana aiki a asusu ɗaya amma ba a wani ba.

**Abin da za ka faɗa**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

Ga buƙata ta biyu da ta uku, Claude yana fara agents da [`ccam agent`](/features/agent). Kowanne yana gudana a matsayin wani asusunka, a folda ɗaya kuma da yanayin izini ɗaya da na zamanka, kuma ana ƙirga amfaninsa a kan wannan asusun. Claude yana jiran amsoshinsu ya haɗa su.

**Kafin ka raba aiki**

- **Ka bar agents su yi canje-canje.** Agent ba zai iya tambayarka izini ba. A yanayin izini na tsoho yana iya karantawa, amma ba zai iya canza fayiloli ko gudanar da gwaje-gwaje ba. Idan kana son ya yi hakan, ka fara sauya zamanka zuwa `acceptEdits` ko `auto` ta danna Shift+Tab. A `acceptEdits`, agent yana gudanar da umarnan da dokokin `permissions.allow` naka suka yarda da su kawai.
- **Ka san asusan da za su iya taimakawa.** ccam yana amfani da asusu iri ɗaya kawai: daga kujerar Team ko Enterprise, sauran kujerun ƙungiya ɗaya; daga tsarin kai, sauran tsare-tsaren kai naka. Ba a amfani da asusan API key.
- **Ka duba sharuɗɗan.** Gudanar da aiki a wata kujera na iya karya sharuɗɗan Anthropic. Ka karanta [Tambayoyi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) tukuna.

Don Claude ya yi haka ba sai an nemi hakan a kowane lokaci ba, ka rubuta shi a `CLAUDE.md` ɗinka:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Abin lura**

- Agent ba ya ganin tattaunawarka. Claude yana rubuta masa aiki da ke tsaye da kansa, don haka idan ka faɗi abin da kake so a fili, sakamakon zai fi kyau.
- Agents da ke canza fayil ɗaya a lokaci guda suna share aikin juna. Ka nemi sassan da ba sa haɗuwa.
- A herdr da Herdr app, kowane agent yana buɗewa a pane ko terminal nasa. A can za ka iya amsa tambayoyin izininsa, kuma yana iya gudana da asusun da kake amfani da shi ma.
- Raba aiki yana ci wa kansa lokaci da amfani. Don ƙaramin aiki, ka bar Claude ya yi shi kai tsaye.
- Skill ɗin yana sa Claude ya ba da shawarar umarnan da ke shigar da asusu ko matsar da fayiloli, kamar `ccam add`, `ccam login` ko `ccam migrate`, maimakon ya gudanar da su. Yana kuma gaya wa Claude kada ya taɓa kunna maka [sauya asusu ta atomatik](/features/auto-switch).

## /ccam:usage: ka ga amfanin kowane asusu

Claude yana duba amfanin awa 5 da na mako na dukan asusanka, ya gaya maka cikin jimla ɗaya ko biyu wane ne ke da sarari mafi yawa, waɗanne ne ke kusa da iyaka da kuma lokacin da wannan iyakar za ta sake saiti.

**Ka yi amfani da shi idan** kana son dubawa da sauri ba tare da barin tattaunawar ba: kafin dogon aiki, kafin ka ba wasu asusai aiki, ko idan amsoshi sun fara ambaton iyaka.

```text
/ccam:usage
```

**Abin lura**

- Don cikakken tebur, ka rubuta `! ccam usage` a prompt na Claude Code ko ka gudanar da `ccam usage` a shell. Wannan yana aiki a iyaka ma, lokacin da Claude ba zai iya rubuta taƙaitaccen bayani ba.
- Don ka riƙa ganin lambobin a kowane lokaci, ka saka su a [layin matsayi](/features/usage#usage-in-the-status-line).

## /ccam:switch: ka ci gaba a wani asusu

Yana miƙa wannan tattaunawar ga wani asusu. Kana ci gaba daga inda ka tsaya, da dukan tattaunawar.

**Ka yi amfani da shi idan**

- wannan asusun ya kai iyakarsa, ko ya kusa kaiwa, kuma ba ka son jiran sake saiti;
- ka fara tattaunawa da asusun da bai dace ba kuma kana son ci gaba da ita da wanda ya dace. Ta asali tana nan a asusun farko, sai dai idan asusun biyu suna raba tarihinsu.

```text
/ccam:switch
/ccam:switch side
```

Sannan ka rubuta `/exit`, ka gudanar da wannan a folda ɗaya:

```sh
ccam next --continue
```

Idan ba ka ambaci asusu ba, ccam yana ɗaukar na gaba a jere, ko da ya kusa cika. Don zuwa wanda ke da sarari mafi yawa, ka gudanar da wannan maimakon:

```sh
ccam next --auto --continue
```

**Abin lura**

- Yana aiki a iyaka ma, domin yana kawo ƙarshen turn kafin a aika wani abu ga Claude.
- Kai kaɗai za ka iya gudanar da shi. Claude ba zai iya sauya asusu da kansa da wannan umarnin ba.
- ccam yana tambaya tukuna idan asusun da ka ambata yana wajen ƙungiyar wannan tattaunawar, misali tsarin kai idan kana aiki a kujerar Team.
- Da `relay = true` a `config.toml`, ccam yana yin `/exit` da umarni na biyu maka a Linux da macOS ([Relay](/features/next#relay)).
- Don tattaunawa mai tsayi sosai, `ccam next --continue --brief` yana fara sabuwa daga taƙaitaccen bayani, wanda ke ci wa ɗayan asusun ƙarancin amfani sosai.

Plugin ɗin yana kuma sanar da kai idan zama ya tsaya a iyaka, da sanarwar desktop a terminals da ke tallafa mata. Duba [Ci gaba a iyaka](/features/next#inside-claude-code).

## /ccam:ext: ka gano abin da ya ɓace

Claude yana duba skills, umarnai, plugins, sabobin MCP da hooks da kowane asusu ke loda, da inda kowanne ya fito. Sannan ya gaya maka abin da ya lalace da umarnin da zai gyara shi.

**Ka yi amfani da shi idan**

- skill, umarni ko sabar MCP yana aiki a asusu ɗaya amma ba a wani ba;
- ka girka wani abu yanzu kuma kana son sanin asusan da suka samu;
- sabar MCP tana neman ka sake shiga a asusu ɗaya.

```text
/ccam:ext
```

**Abin lura**

- Yana dubawa ne kawai. Don cikakken jeri, ka gudanar da `ccam ext` a shell. Don gyara mahaɗai da suka karye, ka gudanar da `ccam doctor --fix`; don raba sabar da asusu ɗaya ya ƙara da kansa, ka gudanar da `ccam mcp import <account> <server>`.
- [Extensions a kowane asusu](/features/ext) yana bayyana kowane ginshiƙi da kowace matsala da zai iya ba da rahoto.

## /ccam:agent-driven-development: ka aiwatar da shiri

Yana aiwatar da shirin aiwatarwa da aka rubuta, aiki bayan aiki, ta amfani da sauran asusanka. Ga kowane aiki, agent ɗaya yana rubuta code ɗin, ya gwada shi, ya yi commit, wani agent kuma ya yi bitarsa. Ana gyara manyan matsaloli a sake yin bita kafin aiki na gaba ya fara, cikin zagaye biyar a mafi yawa. Ƙanana, da duk wanda ya rage a buɗe bayan haka, ana rubuta su don ƙarshe, lokacin da wani agent ɗaya ya yi bitar dukan branch ɗin.

**Ka yi amfani da shi idan**

- kana da shiri mai ayyuka da dama da ba sa dogara da juna sosai;
- aikin ya yi tsayi fiye da iyakar asusu ɗaya;
- kana son kowane mataki ya yi bita daga agent wanda bai rubuta shi ba.

**Ka yi amfani da wata hanya idan** babu shiri tukuna (ka roƙi Claude ya rubuta ɗaya tukuna), canjin ƙarami ne, ko ayyukan sun ɗaure da juna har sai a yi su gaba ɗaya. Bita bayan kowane aiki yana kashe amfani fiye da yin komai a tattaunawa ɗaya.

**Yadda ake amfani da shi**

1. Ka sami shiri a fayil, a git repository mai commit ɗaya aƙalla. Kowane aiki yana buƙatar heading kamar `## Task 1: Add the parser`, da kalmar Turanci `Task`. Za ka iya roƙon Claude ya rubuta maka shi: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Ka karanta shirin ka gyara shi. Bayan haka, Claude yana bi ta cikinsa ba tare da tambaya a kowane mataki ba.
3. Ka saita yanayin izini zuwa `acceptEdits`, `auto` ko `bypassPermissions` ta danna Shift+Tab. Agents suna samun yanayi ɗaya da na zamanka, kuma a yanayin tsoho ba za su iya canza fayiloli ba. A `acceptEdits`, asusan kuma suna buƙatar dokokin `permissions.allow` don umarnan gwajinka da na commit.
4. Ka fara shi:

```text
/ccam:agent-driven-development docs/plan.md
```

**Abin lura**

- Yana aiki a git worktree daban ko a branch, ba a `main` ba, sai dai idan ka amince da hakan.
- Yana tsayawa ya tambaya kafin duk wani abu da ba za a iya mayarwa ba, mai alaƙa da tsaro ko wanda ya wuce branch ɗinsa, kamar merge ko push zuwa branch da aka raba, da kuma idan shirin bai fito fili ba har ba za a iya bin sa ba. Duk sauran abubuwa yana yanke shawara a kansu da kansa. A ƙarshe yana lissafa waɗannan shawarwari kuma ya tambayi abin da za a yi da branch ɗin.
- Ana ajiye ci gaba a `.ccam/add/` a repository ɗinka, wanda git ke yin watsi da shi. Don ci gaba bayan hutu, ka sake rubuta umarni ɗaya a folda ɗaya.
- Asusan da za su iya taimakawa iri ɗaya ne da na [skill ɗin `ccam`](#the-ccam-skill-ask-in-plain-words), kuma sharuɗɗa iri ɗaya suna aiki.
- Idan babu wani asusu mai sarari, subagent na zaman da kansa yake yin wannan matakin maimakon.
- An samo shi ne daga skill na plugin ɗin superpowers (subagent-driven development). Ba ka buƙatar wannan plugin ɗin.

## Plugin ɗin ccam-agents: ka kalli agents

Yana buɗe taga a gefen tattaunawar da ke nuna agents da ke yi wa wannan zaman aiki a matsayin itace: agents a sauran asusanka, tare da asusun da kowanne ke gudana da shi, da subagents na Claude Code da kansa. Kowanne yana da yanayinsa, tsawon lokacin da ya yi yana gudana da aikinsa. Layin matsayi yana nuna yawan masu gudana.

**Ka yi amfani da shi idan** kana ba agents da dama aiki a lokaci guda, ko kana aiwatar da shiri, kuma kana son ganin abin da ke faruwa ba tare da ka tambayi Claude ba.

```text
/ccam-agents
```

**Abin lura**

- Tagar tana buɗewa da kanta a agent na farko idan terminal ɗin yana da faɗin ginshiƙai 144 aƙalla. Umarnin yana buɗe ta a kowane faɗi.
- Yana buƙatar siga ta Claude Code da ke tallafa wa mods. Idan babu ita, `ccam agent --list` yana buga agents da suka gudana a sauran asusanka.
- [Agents pane](/docs/install#agents-pane) yana bayyana alamomin.

## Plugin ɗin ccam-herdr: suna da maidowa

Ga masu gudanar da zamanai da dama a lokaci guda a herdr ko Herdr app. Sidebar na herdr yana nuna asusun da kowane zama ke gudana da shi. Herdr app yana ajiye asusun a matsayin label a terminal ɗin, wanda `hc get $HC_TERMINAL_ID` ke bugawa; sidebar ɗinsa ba ya nuna shi. Bayan sake farawa, zaman da ya kammala turn ɗaya aƙalla yana dawowa da asusu ɗaya, a tattaunawa ɗaya (ba a Herdr app a Windows ba).

**Ka yi amfani da shi idan** kana buɗe asusai da dama a lokaci guda a herdr ko Herdr app. A wajen waɗannan shirye-shiryen biyu ba ya yin komai.

Babu umarnin da za a rubuta: yana aiki daga zama na gaba da ka fara da `ccam <name>`. [Amfani da herdr da Herdr app tare da ccam](/guides/herdr) yana da sigogin da yake buƙata da dubawar cewa yana aiki.

## Haɗa su wuri ɗaya

**Kafin babban aiki.** Ka rubuta `/ccam:usage`. Idan wannan asusun ya kusa cika, ka fara aikin a wani (`ccam side`), ko ka roƙi Claude ya raba aikin a kan sauran asusanka.

**Iyaka a tsakiyar aikinka.** Ka rubuta `/ccam:switch`, sannan `/exit`, sannan ka gudanar da `ccam next --auto --continue`. Don ccam ya yi maka dukan wannan, ka karanta [sauya asusu ta atomatik](/features/auto-switch) tukuna, har da abin da sharuɗɗan Anthropic suka ce.

**Aikin fasali da ke ɗaukar yini duka.** Ka roƙi Claude ya yi shiri, ka karanta shi, sannan ka gudanar da `/ccam:agent-driven-development`. Idan an girka `ccam-agents`, za ka iya bin ci gaban a taga.

**Sabuwar sabar MCP da asusu ɗaya kaɗai ke da ita.** Ka rubuta `/ccam:ext`, sannan ka gudanar da umarnin da Claude ya ba da shawara.

## Idan skill bai amsa ba

1. Ka rubuta `/` ka nemi `ccam:` a jerin. Idan babu komai, ba a loda plugin ɗin ba: ka gudanar da `ccam ext` a shell ka duba sashen `Plugins`.
2. Ka sake fara zaman. Plugin da aka girka ko aka sabunta yayin da zaman ke buɗe ba zai loda ba tukuna.
3. Ka rubuta `! ccam version` a prompt na Claude Code. Idan ba a sami umarnin ba, ka ƙara foldar ccam a `PATH` ɗinka ([Girka ccam](/docs/install)) ka sake fara Claude Code.
4. Idan Claude yana yin aikin da kansa ko da yake kana son sauran asusanka su yi shi, ka faɗa masa a fili: "yi amfani da `ccam agent`". Kana kuma iya rubuta `/ccam:ccam` don Claude ya karanta skill ɗin.
5. Ka gudanar da `ccam doctor`. Yana gano mahaɗai, bayanan shiga da hanyoyin plugin da suka lalace.
