---
title: "Amfani da herdr da Herdr app tare da ccam"
description: "Yi amfani da ccam a herdr ko Herdr app: duba asusun kowane pane ko terminal, dawo da tattaunawa bayan sake farawa, ka kuma ba wasu asusunka aiki."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

[herdr](https://github.com/ogulcancelik/herdr) da Herdr app dukansu suna sanya zaman Claude Code da yawa a allo ɗaya. ccam yana aiki da su duka biyu, don haka kowane zama yana riƙe asusunsa. Kana samun abubuwa uku:

- Kana iya sanin asusun da kowane zama yake gudana da shi.
- Bayan sake farawa, zama yana dawowa da asusu ɗaya, a cikin tattaunawa ɗaya.
- Zama zai iya ba wasu asusunka aiki, a taga da kake kallon yadda yake aiki.

Ba tare da ccam ba, babu ɗaya daga cikin waɗannan da yake faruwa:

- Kowane zama `claude` ne kawai, don haka ba ka iya bambance asusun.
- Bayan sake farawa, herdr yana sake buɗe zama da `claude --resume` na yau da kullum. Wannan yana amfani da `~/.claude`, ba foldar asusun ba, don haka ba a samun tattaunawar, ko ta buɗe a ƙarƙashin asusun da bai dace ba.
- Bayan sake farawa, Herdr app yana dawo da terminal a matsayin shell mara komai.
- Aikin da aka ba wani asusu yana gudana ba tare da ka gan shi ba.

## Wanne kake amfani da shi?

Programs biyu ne daban-daban.

| | herdr | Herdr app |
| --- | --- | --- |
| Menene shi | Terminal multiplexer ne don agents na coding. Umarninsa shi ne `herdr`. | Desktop app ne. Injinsa shi ne herdr-core. Umarninsa su ne `herdr-app` da `hc`. |
| Claude Code yana gudana a | pane | terminal (tab) |
| Kana cikinsa idan | `echo $HERDR_ENV` yana buga `1` | `echo $HC_TERMINAL_ID` yana buga adireshi kamar `t1w` |

Idan herdr yana gudana a cikin terminal na Herdr app, ccam yana ɗaukarsa a matsayin herdr. Wannan shafi yana ba da matakan da suke iri ɗaya sau ɗaya, yana kuma yi wa waɗanda suka bambanta alama.

Misalan suna amfani da asusu biyu, `c2` da `c3`. Yi amfani da sunayen asusunka. `ccam list` yana nuna su.

## Saitawa

Ka yi wannan sau ɗaya a kowace kwamfuta da herdr ko Herdr app yake gudana a ciki, a jerin da ke ƙasa. Zaman da ba ya cikin herdr ko Herdr app ba ya shafuwa, kuma babu saiti da za a kunna.

### Duba sigogi

Ka gudanar da waɗannan a shell:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 ko mafi sabo.** 0.20.0 ya isa ga herdr. Herdr app yana buƙatar 0.21.0. Ka gudanar da `ccam update` don samun ccam na baya-bayan nan.
- **herdr 0.9.2 ko mafi sabo.** Tsohon herdr yana yin watsi da umarnin mayarwa. `herdr status` yana nuna sigogi biyu, na client da na sabar da take gudana a ƙarƙashin `server:`. Na sabar ne yake da muhimmanci. Bayan `herdr update`, su biyun na iya bambanta har sai sabar ta sake farawa.
- **Herdr app.** An duba wannan jagora da Herdr app 0.1.21 da injinsa, herdr-core 0.1.23. `hc --version` yana buga siga ta herdr-core.

Layin wanda kake amfani da shi kaɗai kake buƙata.

### Tabbatar panes suna samun ccam

Hooks na plugin ɗin suna gudanar da `ccam hook herdr`, mayarwa kuma yana gudanar da `ccam run …` a sabon shell a cikin pane. Duka biyun suna buƙatar `ccam` ya kasance a cikin `PATH` na shell da herdr ko Herdr app yake farawa. Ka buɗe sabon pane ko terminal ka gudanar da:

```sh
command -v ccam
```

Ya kamata ya buga hanya, kamar `/home/you/.local/bin/ccam`. Idan bai buga komai ba, ka ƙara foldar da ccam yake ciki a `PATH` a fayil ɗin farawa na shell ɗinka, kamar `~/.zshrc` ko `~/.bashrc`. Rubutun girkawa yana sanya ccam a `~/.local/bin`, `go install` kuma a `~/go/bin`. Sannan ka buɗe sabon pane: wanda aka riga aka buɗe yana riƙe tsohon `PATH` ɗinsa.

A Herdr app, dole ne `herdr-core` ko `hc` ma su kasance a cikin wannan `PATH` (`command -v hc`). herdr ba ya buƙatar wani abu, domin yana gaya wa kowane pane inda `herdr` nasa yake.

### Girka plugins

Ka fara zama da ccam, misali `ccam c2`, ka girka plugins a cikin Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` yana ba asusun suna a sidebar na herdr ko a label na terminal, yana kuma aika umarnin mayarwa. Yana gudanar da `ccam hook herdr` idan zama ya fara da kuma idan amsa ta ƙare.
- `ccam` don ba wasu asusunka aiki ne a taga na kansu ([a ƙasa](#hand-work-to-your-other-accounts)). Skill ɗinsa yana gaya wa Claude Code lokacin da yadda zai yi haka. Ka tsallake shi idan sunan da mayarwa kaɗai kake so.

Ka girka su sau ɗaya. Asusun da suke raba extensions ta rukuni, kamar yadda rukunin `default` yake yi, duk suna ɗora su ([plugin na Claude Code](/docs/install#claude-code-plugin)). Don ganin waɗanne asusu ne suke ɗora su, ka gudanar da `ccam ext` a shell:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Sunan rukuni kamar `default` yana nufin asusun yana ɗora plugin ɗin daga wannan rukuni, `account` kuma yana nufin daga foldarsa. `-` yana nufin asusun ba ya ɗora shi: ka fara wannan asusun (`ccam c4`) ka girka plugins a can ma. `(off)` yana nufin an girka plugin ɗin amma an kashe shi. Ka kunna shi a `/plugin` a cikin zaman wannan asusun.

Zaman da yake gudana tun kafin ka girka plugins ƙila ba zai ɗora su ba har sai ya sake farawa.

### Ka bar haɗin Claude Code na herdr

herdr yana da haɗin Claude Code na kansa (`herdr integration install claude`). Kada ka yi amfani da shi tare da ccam. Shi ma yana sake buɗe panes, don haka duka biyun za su yi ƙoƙari. Umarnin ccam shi ne na farko. Amma pane da ccam bai riga ya ba da rahotonsa ba, misali wanda har yanzu yake jiran amsarsa ta farko ta ƙare, yana komawa ga `claude --resume` na herdr kansa. Wannan yana buɗewa a ƙarƙashin `~/.claude`, mai yiwuwa da asusun da bai dace ba.

Haɗin hook ne na `SessionStart` wanda yake gudanar da `herdr-agent-state.sh`. herdr yana rubuta shi a foldar Claude Code ta shell da ka girka shi daga gare ta. Daga shell na yau da kullum wannan `~/.claude` ce, wadda `claude` na yau da kullum kaɗai yake karantawa, don haka a can ba ya cutar da zaman ccam. Daga shell a cikin zaman ccam, kamar Bash tool na Claude Code kansa, foldar wannan asusun ce. `ccam migrate` yana kwafar hook ɗin ma tare da `~/.claude/settings.json`. Don samunsa a asusunka:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Kowane fayil da wannan ya buga yana ɗora haɗin. Ka buɗe shi ka share shigarwar `SessionStart` da umarninta yake gudanar da `herdr-agent-state.sh`. Idan an raba fayil ɗin ta rukuni, hanyar mahaɗi ce zuwa `~/.local/share/ccam/groups/`, kuma canjin yana shafar kowane asusu a rukunin. Tsarin yana ɗaukar asusun da ccam ya ƙirƙira. Asusun da ka yi wa rajista da `ccam import` yana riƙe foldar da yake da ita, wadda `ccam list --json` yake nunawa.

### Fara kowane zama da ccam

Ka buɗe pane ko terminal ka fara Claude Code da ccam, kamar yadda ka saba. A herdr, da maɓallan tsoho, `ctrl+b` sannan `v` ko `-` yana raba pane, `ctrl+b` sannan `c` kuma yana buɗe tab.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

`ccam c2` yana fara asusun `c2`. `ccam "$(ccam pick)"` yana fara asusun da ya fi sarari, don haka panes da aka buɗe ɗaya bayan ɗaya suna rarrabuwa a kan asusunka ([Zaɓar asusu don rubutun umarni](/features/pick)).

Zaman da ccam ya fara ne kaɗai yake da asusu. `claude` na yau da kullum ba na ccam ba ne, kuma ccam ba ya yin komai a kansa. Wannan ya haɗa da tab ɗin Claude a menu na + na Herdr app, wanda yake fara `claude` na yau da kullum. A Herdr app, ka gudanar da `ccam c2` a cikin terminal, ko ka buɗe tab da yake fara maka shi:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Wannan yana buɗe tab mai suna `c2`, a foldar da kake ciki, wanda yake gudanar da `ccam c2`. Idan ka nemi Claude Code ya buɗe maka wani Claude Code, skill ɗin plugin ɗin ccam yana yin haka ma, don haka sabon zaman yana da asusu.

A herdr, kada ka fara Claude Code da `herdr agent start --kind claude`. Yana rubuta `claude` na yau da kullum a cikin pane, don haka wannan zaman ba shi da asusu, kuma ccam ba ya saita sunan sidebar ko umarnin mayarwa a gare shi.

### Duba cewa yana aiki

Ka fara `ccam c2` a pane ko terminal, ka aika prompt ɗaya, ka jira amsa.

- **A herdr,** sunan pane a sidebar yana canjawa daga `claude` zuwa `claude · c2`.
- **A Herdr app,** ka gudanar da `hc get $HC_TERMINAL_ID` a cikin wannan terminal. Ka rubuta `!` da farko don gudanar da shi daga prompt na Claude Code. Output ɗin ya kamata ya ɗauki `"ccam.account":"c2"` a ƙarƙashin `labels`. Ya kamata kuma ya ɗauki `"keep":true`, wanda terminal yake buƙata don ya dawo bayan sake farawa ([a ƙasa](#get-the-conversation-back-after-a-restart)).

Don gwada mayarwa a herdr, ka tsayar da sabar tasa da `herdr server stop` ka sake gudanar da `herdr`. Wannan yana kawo ƙarshen kowane program a kowane pane na herdr, don haka ka yi shi lokacin da babu wani abu da yake gudana a can. Pane ya kamata ya buɗe a matsayin `ccam run c2 --resume …` a tattaunawa ɗaya. Cire haɗi da `ctrl+b` sannan `q` ba ya tsayar da komai, don haka ba ya buƙatar mayarwa. herdr yana sake buɗe panes na agents sai dai idan `~/.config/herdr/config.toml` ya kashe haka:

```toml
[session]
resume_agents_on_restore = false
```

Ka cire wannan layi idan kana da shi. Herdr app yana mayarwa a sake farawa na gaba na injinsa ko na kwamfutar.

Idan wani abu ya ɓace, duba [Matsaloli da gyara](#problems-and-fixes).

## Duba asusun da zama yake amfani da shi

**A herdr,** sunan pane a sidebar yana canjawa daga `claude` zuwa `claude · c2` cikin daƙiƙa kaɗan. Rubutu ɗaya ne da ccam yake sanyawa a taken terminal. herdr yana cire sunan idan Claude Code ya fita.

**A Herdr app,** terminal yana samun label, `ccam.account=c2`. Ka gudanar da wannan a cikin terminal don ganinsa:

```sh
hc get $HC_TERMINAL_ID
```

Sidebar na app ɗin har yanzu yana nuna sunan tab ko taken Claude Code ga zamanka naka, domin app ɗin ba shi da wurin da program zai sa sunan asusu a can. Asusun yana bayyana a layukan taimako na agents ([a ƙasa](#hand-work-to-your-other-accounts)). Idan zaman ya ci gaba da wani asusu, misali a iyakar amfani, label ɗin yana canjawa tare da shi.

## Dawo da tattaunawa bayan sake farawa

Bayan amsa ta ƙare, ccam yana gaya wa herdr ko Herdr app yadda za a sake buɗe zaman. Idan ya sake farawa, yana gudanar da wannan umarni a foldar zaman:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Tattaunawar tana buɗewa a matsayin `c2`, kuma ka dawo inda ka tsaya.

- **A herdr,** wannan yana faruwa idan herdr ya sake farawa. Kowane pane da ccam ya ba da rahotonsa yana sake buɗewa da umarninsa.
- **A Herdr app,** wannan yana faruwa idan injin app ɗin ya sake farawa ko kwamfutar ta sake tashi, kuma ga terminal da aka riƙe kaɗai. Terminal da aka riƙe wanda ccam bai ba da rahotonsa ba yana sake buɗewa a matsayin shell mara komai a foldarsa. Terminal da ba a riƙe ba ba a mayar da shi.

Ana riƙe terminals da ka buɗe a taga na app ɗin. Wanda aka buɗe ta wata hanya, misali daga mobile app, ƙila ba a riƙe shi ba. `hc get $HC_TERMINAL_ID` yana nuna ko an riƙe terminal, kuma wannan yana kunna shi:

```sh
hc keep $HC_TERMINAL_ID
```

### Abin da mayarwa ke dawowa da shi

Zaman yana dawowa yadda yake:

- **Yanayin izini da matakin ƙoƙari.** Yanayin da zaman yake ciki lokacin da amsa ta ƙare, har da wanda ka canza da Shift+Tab, da matakin ƙoƙarinsa. Ana rubuta `default` ma, don saitin `permissions.defaultMode` na asusun kada ya ba zaman da aka mayar wani yanayi daban.
- **Zaɓuɓɓukan farawa da `--resume` ba ya dawo da su.** Zaɓuɓɓukan da ka bayar lokacin da ka fara zaman, kamar `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` da zaɓuɓɓukan tools da system prompt. Ba a saka prompt, `--worktree` da zaɓuɓɓukan da suke zaɓar tattaunawa ba. Sabobin MCP da ake rabawa ba sa buƙatar wani zaɓi a cikin umarnin, domin `ccam run` yana sake ƙara su.
- **`--no-auto-switch`.** Zaman da ka fara da shi yana nan [a asusunsa](/features/auto-switch#keep-one-session-on-its-account) bayan mayarwa ma.
- **Yanayin bypass sai idan zaman zai iya shiga shi.** Yana dawowa idan zaman ya fara a yanayin `bypassPermissions` (`--dangerously-skip-permissions` ko `--permission-mode bypassPermissions`) ko tare da `--allow-dangerously-skip-permissions`. Zaman da ya fara ba tare da su ba ana mayar da shi ba tare da bypass ba, duk abin da fayil ɗin tattaunawa ya ce. ccam yana karanta wannan daga zaɓuɓɓukan farawa na process ɗin Claude Code kansa, ba daga abin da aka ba hook ɗin ba, ba daga environment variables ɗinsa ba, ba kuma daga fayil ɗin tattaunawa ba, waɗanda umarnin da ke gudana a cikin zaman zai iya ƙirƙira ko gyarawa.
- **Windows yana dawo da ƙasa.** A can ccam ba zai iya karanta zaɓuɓɓukan farawa na wani process ba, don haka umarnin yana ɗauke da yanayin izini da matakin ƙoƙari amma babu zaɓuɓɓukan farawa, kuma ba ya ɗauke da bypass ko kaɗan. Herdr app a Windows yana samun label ne kawai, babu mayarwa.

ccam yana gina umarnin kamar yadda yake yi wajen sauya zuwa wani asusu (`relay`, `auto_switch`), don haka mayarwa da sauyawa suna kula da zaɓuɓɓuka iri ɗaya ta hanya ɗaya. Idan wani zaɓi ya karya iyakokin umarnin mayarwa (`'` a cikin system prompt a herdr, ko fiye da arguments 64 a ɗayansu), umarnin yana riƙe yanayi, matakin ƙoƙari da `--no-auto-switch` kawai.

## Ba wasu asusunka aiki

Daga zaman Claude Code a herdr ko Herdr app, `ccam agent --pane "<task>"` yana gudanar da aikin a matsayin Claude Code na mu'amala a taga na kansa, da ɗaya daga cikin asusunka. Asusun zaman da kansa zai iya zama shi. Kana kallon yadda yake aiki, kana amsa tambayoyin izininsa, kuma amsarsa tana komawa zamanka.

Da wuya ka rubuta wannan umarni da kanka. Idan plugin ɗin `ccam` yana nan, ka gaya wa Claude Code da kalmomi masu sauƙi, misali "duba wannan canji a ɗaya daga cikin sauran asusuna, ka bar ni in kalla". Skill ɗin plugin ɗin yana sa Claude Code ya fara agent ɗin da `--pane`, a herdr da kuma a Herdr app. `/ccam:agent-driven-development` yana yin haka ga kowane aiki na tsari. Ba a buƙatar plugin ɗin `ccam-herdr` don wannan.

**A herdr,** agent ɗin yana buɗewa a sabon pane kusa da naka, ba tare da ɗaukar focus ba. Sidebar yana ba shi suna `claude · c3 · agent`. herdr yana nuna sanarwa idan yana jiranka. Pane ɗin yana nan a buɗe idan agent ya gama, kuma ba da ƙarin aiki zai iya sake amfani da shi.

**A Herdr app,** agent ɗin yana buɗewa a terminal na taimako a ƙarƙashin zamanka. Sidebar yana nuna shi a matsayin layi mai sunan asusun, `c3`. Idan akwai terminal da ke buɗe mai wannan suna, layin shi ne `c3-2`.

- Ka danna layin don ganin abin da agent ɗin yake yi da kuma amsa tambayoyin izininsa.
- Idan yana jiranka, app ɗin yana yi wa tab ɗinsa da space ɗinsa alama a matsayin masu buƙatarka.
- Idan ya amsa, ccam yana kawo ƙarshensa kuma yana cire terminal ɗin, don haka layin yana ɓacewa. Zamanka yana samun amsar.
- A iyakar amfani, agent ɗin yana ci gaba da wani asusu a sabon terminal, kuma ccam yana cire tsohon.
- Idan gudun ya gaza ko ka dakatar da shi, terminal ɗin yana nan don ka karanta shi da `hc read <terminal>`.
- Ba da ƙarin aiki da `--resume` yana buɗe sabon terminal.

Zamanka yana ganin waɗannan layuka a Herdr app:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Layi na biyu yana bayyana idan agent ya tsaya don tambayar izini. A herdr, waɗannan layuka biyu suna ambaton pane maimakon terminal: `ccam: agent runs as c3 in herdr pane w1:p4; session …` da `ccam: the agent in pane w1:p4 is waiting for you`.

Idan ka nemi Claude Code ya fara wani Claude Code, yana farawa ta ccam ba da `hc run … claude` ba, don haka agent ɗin yana samun asusu, iyakokin ccam kuma suna aiki. A Herdr app, ccam yana taɓa terminals da ya buɗe kawai. Ba ya taɓa dakatar da injin app ɗin ko sake farawa shi. [A cikin herdr](/features/agent#in-herdr) yana bayyana yadda `--pane` yake aiki gaba ɗaya.

## Iyakoki

- **Kafin amsa ta farko ta ƙare.** Claude Code yana rubuta fayil ɗin tattaunawa bayan prompt ɗinka na farko, kuma tattaunawar da babu ba za a iya ci gaba da ita ba. Sake farawa kafin hakan ba ya mayar da zaman. Label ɗin asusu ko sunan sidebar ya riga ya kasance.
- **Nan da nan bayan `/clear`.** Sabon zaman ba shi da fayil ɗin tattaunawa tukuna, don haka umarnin mayarwa na baya yana nan har sai amsa ta gaba ta ƙare. Sake farawa a tsakanin yana buɗe tattaunawar kafin `/clear`.
- **Zaman `claude -w`.** Claude Code yana ajiye tattaunawar a ƙarƙashin worktree, ana kuma gudanar da umarnin mayarwa a foldar zaman, don haka `--resume` na iya rasa samunta. Ba a ɗauki zaɓin `--worktree` ba.
- **Pane da Claude Code ya fita a cikinsa a baya (herdr).** herdr na iya watsar da sunan sidebar da ake aika lokacin da sabon zama ya fara a irin wannan pane. Sunan yana bayyana bayan amsa ta farko ta ƙare.
- **Zaman da aka buɗe da `--resume` ko `--continue` (herdr).** ccam yana aika umarnin a farko, amma ƙila herdr bai riga ya lura da Claude Code ba, sai ya ƙi shi. Ƙarshen amsa ta farko yana sake aika shi. Sake farawa kafin hakan ba ya mayar da pane.
- **Tsohon herdr.** Kafin 0.9.2, herdr yana yin watsi da umarnin mayarwa.
- **Terminal da aka yi kafin Herdr app ya ba terminals token.** Irin wannan terminal yana samun label, amma ccam ba zai iya sanya hannu a kan record ɗin mayarwa dominsa ba. Ka buɗe sabon terminal.
- **Wani mai aika record na mayarwa (Herdr app).** Idan Claude Code ko wani program ya fara aika nasa record na mayarwa don zama ɗaya, na ƙarshe ne yake nasara. ccam yana aika ɗaya bayan kowace amsa, don haka na ccam ne yawanci yake zama.

Waɗannan suna bin takardun da source na herdr 0.9.5 da herdr-core 0.1.23. Ɗayansu zai iya canza yadda yake karɓar rahotanni.

## Matsaloli da gyara

### Kuskuren hook yana bayyana a kowane farkon zama da ƙarshen amsa

Plugin ɗin ya fi ccam ɗinka sabo, wanda bai san `ccam hook herdr` ba tukuna (`ccam hook --help` yana nuna hooks da ccam ɗinka yake da su). Ka gudanar da `ccam update`.

### Sidebar har yanzu yana nuna `claude` (herdr)

Ka tabbatar `echo $HERDR_ENV` yana buga `1` a cikin pane, cewa ka fara zaman da `ccam <name>` (`claude` kawai ba na ccam ba ne), kuma asusun yana ɗora plugin ɗin: `ccam ext` yana lissafa shi. A pane da Claude Code ya fita a cikinsa a baya, sunan yana bayyana idan amsa ta farko ta ƙare ([Iyakoki](#limits)).

### Terminal ba shi da label ɗin `ccam.account` (Herdr app)

Ka tabbatar `echo $HC_TERMINAL_ID` yana buga adireshi, cewa ka fara zaman da `ccam <name>` ba daga tab ɗin Claude na menu na + ba, kuma asusun yana ɗora plugin ɗin (`ccam ext`). Label ɗin yana buƙatar `herdr-core` ko `hc` a cikin `PATH` ɗin da Claude Code yake gani. Shell da ka shiga da ssh daga terminal na app ɗin yana da `HC_TERMINAL_ID` amma ƙila ba shi da su, kuma a lokacin ccam ba ya yin komai.

### Bayan sake farawa pane ya buɗe da asusun da bai dace ba, ko bai buɗe ba (herdr)

Tattaunawar ba ta da wata amsa da ta ƙare tukuna, ko herdr ya girmi 0.9.2, ko `resume_agents_on_restore = false` yana cikin saitin herdr ([a sama](#check-that-it-works)), ko kuma haɗin Claude Code na herdr kansa ya sake buɗe pane da ccam bai riga ya ba da rahotonsa ba ([a sama](#leave-out-herdr-s-claude-code-integration)). Don ci gaba da hannu, ka gudanar da `ccam c2 --resume` a foldar pane.

### Bayan sake farawa terminal shell ne mara komai, ko ya ɓace (Herdr app)

Shell mara komai yana nufin tattaunawar ba ta da wata amsa da ta ƙare tukuna, ko an yi terminal kafin app ɗin ya ba terminals token, ko kuma ba ccam ne ya fara zaman ba. Terminal da ya ɓace ba a riƙe shi ba: a gaba ka gudanar da `hc keep $HC_TERMINAL_ID` ([a sama](#get-the-conversation-back-after-a-restart)). Don ci gaba da hannu, ka gudanar da `ccam c2 --resume` a cikin folda.

### Zaman da aka mayar ba shi da wani zaɓi

Umarnin yana ɗauke da zaɓuɓɓukan da aka fara process ɗin Claude Code da su. Zaɓin da ka saita daga baya, misali da `/add-dir`, ba ya cikinsu. Umarnin da ya karya iyakokin umarnin mayarwa (duba [Abin da mayarwa ke dawowa da shi](#what-a-restore-brings-back)) yana riƙe yanayi da matakin ƙoƙari kawai.

### `--pane needs herdr or the Herdr app`

`ccam agent --pane` yana fita da lambar 2 tare da wannan saƙo idan ba ya gudana daga zaman Claude Code a cikin herdr ko Herdr app. Ka fara zaman a pane ko terminal. A Herdr app, dole ne `herdr-core` ko `hc` ma su kasance a cikin `PATH`.

### Terminal na taimako ya ci gaba da buɗewa (Herdr app)

ccam yana barin terminal na agent da ya gaza ko ka dakatar da shi, don ka ga dalili. Ka karanta shi da `hc read t5k`, ka cire shi da `hc rm t5k` idan ka gama. ccam da kansa yana cire terminal bayan amsa, ko idan agent ya ci gaba da wani asusu a iyakar amfani.

### ccam ya kasa fara agent a terminal (Herdr app)

ccam yana faɗin ɗaya daga cikin abubuwa uku:

- `herdr-core could not start the agent in a Herdr terminal (…)` ko `the Herdr terminal did not start ccam`. Babu abin da ya gudana a terminal. ccam yana cire terminal da ya buɗe ya kuma gudanar da aikin a bayan fage maimakon haka, kamar yadda `ccam agent` yake yi ba tare da `--pane` ba.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. ccam ya fara a terminal amma ya gaza kafin Claude Code ya gudana, misali saboda ba a samu `claude` ba. ccam yana fita da `1` yana barin terminal ɗin, wanda yake nuna kuskuren.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. ccam yana fita da `1` yana barin terminal ɗin don ka karanta.

## Abin da ccam ke yi

`ccam hook herdr` yana gudana a farkon zama da kuma a ƙarshen kowace amsa. Yana tsayawa ga zaman da babu wanda yake zaune a gabansa (`claude -p`, zaman bayan fage), ga workers na `ccam agent`, ga amsar subagent, da kuma ga zaman da ba ccam ya fara ba.

- **A herdr,** yana gudanar da `herdr pane report-metadata … --display-agent "claude · c2"` don sunan, kuma, idan fayil ɗin tattaunawa yana nan kuma na asusun ne, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` don umarnin mayarwa.
- **A Herdr app,** yana gudanar da `hc label <terminal> ccam.account=c2`, kuma yana rubuta record na mayarwa don umarni ɗaya a terminal na Claude Code. Ana sanya hannu a kan record ɗin da token na terminal ɗin da kansa, don haka app ɗin yana karɓarsa ne kawai daga program da ke cikin wannan terminal.

Kowace kira zuwa `herdr` ko `hc` tana samun daƙiƙa 2, ana yin watsi da kowane kuskure, kuma hook ɗin ba ya buga komai, don haka program da ba ya nan ko mai jinkiri ba ya taɓa bayyana a matsayin kuskuren hook. Yana saita sunan, label ɗin da umarnin mayarwa kawai. Abin da app ɗin yake nunawa a matsayin matsayin Claude Code (working, idle, blocked) har yanzu na app ɗin ne: ccam ba ya taɓa ba da rahotonsa. Idan Claude Code ya fita, duka biyun suna manta umarnin mayarwa. Aika shi kuma a kowace amsa ba shi da lahani, kuma ta haka rahoton da aka ƙi yake samun wata dama.

## Masu alaƙa

- [Sauya asusai](/features/launch)
- [Subagents a kan wasu asusai: a cikin herdr](/features/agent#in-herdr)
- [Zaɓar asusu don rubutun umarni](/features/pick)
- [Ci gaba idan an kai iyaka](/features/next)
- [Girka ccam](/docs/install)
