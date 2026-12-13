---
title: "Amfani da herdr tare da ccam"
description: "Duba asusun ccam da kowane pane na herdr ke gudana da shi, ka sake buɗe tattaunawar pane da asusu ɗaya bayan herdr ya sake farawa, ta plugin ɗin ccam-herdr."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "cc8eb04e59d7"
---

[herdr](https://github.com/ogulcancelik/herdr) terminal multiplexer ne don agents na coding. Idan kana gudanar da Claude Code a cikin panes da yawa na herdr, kowanne da asusun ccam daban, abubuwa biyu suna lalacewa idan babu taimako. Sidebar yana nuna kowane pane a matsayin `claude`, don haka ba za ka iya sanin asusun da pane yake amfani da shi ba. Kuma idan herdr ya sake farawa tare da haɗin Claude Code da aka girka, yana sake buɗe kowane pane da `claude --resume <id>` na yau da kullum, wanda yake amfani da `~/.claude` maimakon foldar asusun, don haka ba a samun tattaunawar, ko kuma ta buɗe a ƙarƙashin asusun da bai dace ba.

Plugin ɗin `ccam-herdr` yana gyara duka biyun. Yana gaya wa herdr asusun da kowane pane yake gudana da shi (sidebar yana nuna `claude · work`) da kuma umarnin da yake sake buɗe tattaunawar da wannan asusun.

## Saitawa

Kana buƙatar herdr 0.9.2 ko mafi sabo, wanda yake karɓar umarnin mayarwa daga wani program, da kuma sakin ccam da ke ɗauke da `ccam hook herdr` (wanda ya fi 0.19.0 sabo). Ka gudanar da `ccam update` don samun ccam na baya-bayan nan, sannan ka girka plugin ɗin a cikin Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Plugin ɗin yana ƙara hooks na `SessionStart` da `Stop` waɗanda suke gudanar da `ccam hook herdr`, don haka dole ne `ccam` ya kasance a cikin `PATH` ɗin da Claude Code yake gani. Ka girka shi sau ɗaya: asusun da suke raba extensions ta rukuni, kamar yadda rukunin `default` yake yi, duk suna ɗora shi, kuma `ccam ext` yana nuna waɗanne asusu ne ([plugin na Claude Code](/docs/install#claude-code-plugin)). Babu wani abu da ke canjawa: babu saiti da za a kunna, kuma zaman da ba ya cikin pane na herdr ba ya shafuwa.

## Fara zama a cikin panes

Ka gudanar da ccam a cikin pane na herdr kamar yadda ka saba:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

`ccam work` yana fara asusun `work`. `ccam "$(ccam pick)"` yana fara asusun da ya fi sarari, don haka panes da aka buɗe ɗaya bayan ɗaya suna rarrabuwa a kan asusunka ([Zaɓar asusu don rubutun umarni](/features/pick)). A cikin daƙiƙa kaɗan, sunan pane a sidebar na herdr yana canjawa daga `claude` zuwa `claude · work`, wato rubutun da ccam yake sanyawa a taken terminal. herdr yana cire sunan idan Claude Code ya fita.

## Abin da mayarwa ke dawowa da shi

Bayan amsa ta ƙare, herdr yana san yadda zai sake buɗe pane. Idan ka sake fara herdr, yana gudanar da wannan umarni a foldar pane, wato foldar da tattaunawar take ciki:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

Tattaunawar tana buɗewa a matsayin `work`, zaman kuma yana dawowa yadda yake:

- **Yanayin izini da matakin ƙoƙari.** Yanayin da zaman yake ciki lokacin da amsa ta ƙare, har da wanda ka canza da Shift+Tab, da matakin ƙoƙarinsa. Ana rubuta `default` ma, don saitin `permissions.defaultMode` na asusun kada ya ba zaman da aka mayar wani yanayi daban.
- **Zaɓuɓɓukan farawa da `--resume` ba ya dawo da su.** Zaɓuɓɓukan da ka bayar lokacin da ka fara zaman, kamar `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` da zaɓuɓɓukan tools da system prompt. Ba a saka prompt, `--worktree` da zaɓuɓɓukan da suke zaɓar tattaunawa ba. Sabobin MCP da ake rabawa ba sa buƙatar wani zaɓi a cikin umarnin, domin `ccam run` yana sake ƙara su.
- **Yanayin bypass sai idan zaman zai iya shiga shi.** Yana dawowa idan zaman ya fara a yanayin `bypassPermissions` (`--dangerously-skip-permissions` ko `--permission-mode bypassPermissions`) ko tare da `--allow-dangerously-skip-permissions`. Zaman da ya fara ba tare da su ba ana mayar da shi ba tare da bypass ba, duk abin da fayil ɗin tattaunawa ya ce. ccam yana karanta wannan daga zaɓuɓɓukan farawa na process ɗin Claude Code kansa, ba daga abin da aka ba hook ɗin ba, ba daga environment variables ɗinsa ba, ba kuma daga fayil ɗin tattaunawa ba, waɗanda umarnin da ke gudana a cikin zaman zai iya ƙirƙira ko gyarawa.
- **Windows yana dawo da ƙasa.** A can ccam ba zai iya karanta zaɓuɓɓukan farawa na wani process ba, don haka umarnin yana ɗauke da yanayin izini da matakin ƙoƙari amma babu zaɓuɓɓukan farawa, kuma ba ya ɗauke da bypass ko kaɗan.

ccam yana gina umarnin kamar yadda yake yi wajen sauya zuwa wani asusu (`relay`, `auto_switch`), don haka mayarwa da sauyawa suna kula da zaɓuɓɓuka iri ɗaya ta hanya ɗaya. Idan wani zaɓi ya karya iyakokin herdr don umarnin mayarwa (`'` a cikin system prompt, ko fiye da arguments 64), umarnin yana riƙe yanayi da matakin ƙoƙari kawai.

## Iyakoki

- **Kafin amsa ta farko ta ƙare.** Claude Code yana rubuta fayil ɗin tattaunawa bayan prompt ɗinka na farko, kuma tattaunawar da babu ba za a iya ci gaba da ita ba. Sake farawar herdr kafin hakan ba ya mayar da pane. Sunan da ke sidebar ya riga ya kasance.
- **Nan da nan bayan `/clear`.** Sabon zaman ba shi da fayil ɗin tattaunawa tukuna, don haka herdr yana riƙe umarnin tattaunawar kafin `/clear` har sai amsa ta gaba ta ƙare. Sake farawa a tsakanin yana buɗe tsohuwar tattaunawar.
- **Pane da Claude Code ya fita a cikinsa a baya.** herdr na iya watsar da sunan sidebar da ake aika lokacin da sabon zama ya fara a irin wannan pane. Sunan yana bayyana bayan amsa ta farko ta ƙare.
- **Zaman da aka buɗe da `--resume` ko `--continue`.** ccam yana aika umarnin a farko, amma herdr bai riga ya lura da Claude Code ba, don haka yana ƙi shi. Ƙarshen amsa ta farko yana sake aika shi. Sake farawa kafin hakan ba ya mayar da pane.
- **Zaman `claude -w`.** Claude Code yana ajiye tattaunawar a ƙarƙashin worktree, herdr kuma yana gudanar da umarnin mayarwa a foldar pane, don haka `--resume` na iya rasa samunta. Ba a ɗauki zaɓin `--worktree` ba.
- **Tsohon herdr.** Kafin 0.9.2, herdr yana yin watsi da umarnin mayarwa.

Waɗannan suna bin takardun herdr 0.9.5 da source ɗinsa. herdr na iya canza yadda yake karɓar rahotanni.

## Haɗin herdr na Claude Code

Ba ka buƙatar `herdr integration install claude` tare da ccam, kuma ya fi kyau a bar shi. Dukansu za su sake buɗe pane, umarnin ccam shi ne na farko. Amma pane da ccam bai riga ya ba da rahotonsa ba, kamar wanda har yanzu yake jiran amsarsa ta farko ta ƙare, zai koma ga `claude --resume` na herdr kansa, wanda yake buɗewa a ƙarƙashin `~/.claude`, mai yiwuwa da asusun da bai dace ba.

`herdr agent start --kind claude` yana rubuta `claude` a cikin shell ɗin pane, don haka ba ya wucewa ta ccam: wannan pane ba shi da asusu, ba shi da suna a sidebar kuma ba shi da umarnin mayarwa daga ccam. Maimakon haka, ka buɗe pane ka gudanar da `ccam <name>` a cikin shell ɗinsa. Don ba wani asusu aiki a pane, yi amfani da `ccam agent --pane` ([a ƙasa](#agents-on-other-accounts-in-a-pane)).

## Agents a kan wasu asusai a cikin pane

Daga zaman Claude Code a cikin pane na herdr, `ccam agent --pane "<task>"` yana gudanar da aikin a matsayin Claude Code na mu'amala a sabon pane kusa da naka, da ɗaya daga cikin asusanka, har da na zaman da kansa. Sidebar yana ba pane ɗin suna `claude · <account> · agent`, kai ne ke amsa tambayoyin izinin agent a pane ɗin, kuma herdr yana nuna sanarwa idan yana jiranka. Wannan yana buƙatar herdr da ccam kawai, ba plugin ɗin `ccam-herdr` ba. ccam ba ya ba herdr umarnin mayarwa ga waɗannan panes: bayan herdr ya sake farawa, `ccam agent --pane --resume <id>` yana ci gaba da tattaunawar. [A cikin herdr](/features/agent#in-herdr) yana bayyana yadda yake aiki.

## Abin da ccam ke yi

`ccam hook herdr` yana gudana a farkon zama da kuma a ƙarshen kowace amsa:

1. Yana duba ko yana gudana a cikin pane na herdr (`HERDR_ENV=1`, `HERDR_PANE_ID` da `HERDR_BIN_PATH` an saita su). A wajen herdr, yana tsayawa kafin ya karanta komai.
2. Yana tsayawa ga zaman da babu wanda yake zaune a gabansa (`claude -p`, zaman bayan fage), ga workers na `ccam agent` (`ccam agent --pane` yana saita sunan pane ɗinsa a sidebar da kansa), ga amsar subagent, da kuma ga zaman da ba ccam ya fara ba.
3. Yana ba herdr sunan pane: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Idan fayil ɗin tattaunawa yana nan kuma na asusun ne, yana gina umarnin mayarwa daga yanayin zaman, matakin ƙoƙarinsa da zaɓuɓɓukan farawa na process ɗin Claude Code, sannan ya ba da rahotonsa: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Yana magana da herdr ta program ɗin `herdr` kaɗai, yana ba kowace kira daƙiƙa 2, yana yin watsi da kowane kuskure, kuma ba ya buga komai, don haka herdr da ba ya nan ko mai jinkiri ba ya taɓa bayyana a matsayin kuskuren hook. Yana saita sunan da umarnin mayarwa kawai. Abin da herdr yake nunawa a matsayin matsayin agent (yana aiki, ba ya aiki, an toshe) har yanzu na herdr ne, daga allo. Idan herdr ya ga Claude Code ya fita, yana cire duka biyun. herdr yana karɓar rahoto iri ɗaya sau biyu ba tare da canza komai ba, don haka maimaita shi a kowace amsa ba shi da lahani, kuma ta haka rahoton da aka ƙi yake samun wata dama.

## Matsaloli da gyara

### Kuskuren hook yana bayyana a kowane farkon zama da ƙarshen amsa

Plugin ɗin ya fi ccam ɗinka sabo, wanda bai san `ccam hook herdr` ba tukuna (`ccam hook --help` yana nuna hooks da ccam ɗinka yake da su). Ka gudanar da `ccam update`.

### Sidebar har yanzu yana nuna `claude`

Ka tabbatar `echo $HERDR_ENV` yana buga `1` a cikin pane, cewa ka fara zaman da `ccam <name>` (`claude` kawai ba na ccam ba ne), kuma asusun yana ɗora plugin ɗin: `ccam ext` yana lissafa shi. A pane da Claude Code ya fita a cikinsa a baya, sunan yana bayyana idan amsa ta farko ta ƙare ([Iyakoki](#limits)).

### Bayan sake farawa pane ya buɗe da asusun da bai dace ba, ko bai buɗe ba

Tattaunawar ba ta da wata amsa da ta ƙare tukuna, ko herdr ya girmi 0.9.2, ko kuma haɗin Claude Code na herdr kansa ya sake buɗe pane da ccam bai riga ya ba da rahotonsa ba ([a sama](#the-herdr-integration-for-claude-code)). Don ci gaba da hannu, ka gudanar da `ccam work --resume` a foldar pane.

### Zaman da aka mayar ba shi da wani zaɓi

Umarnin yana ɗauke da zaɓuɓɓukan da aka fara process ɗin Claude Code da su. Zaɓin da ka saita daga baya, misali da `/add-dir`, ba ya cikinsu. Umarnin da ya karya ƙa'idojin herdr (duba [Abin da mayarwa ke dawowa da shi](#what-a-restore-brings-back)) yana riƙe yanayi da matakin ƙoƙari kawai.

## Masu alaƙa

- [Sauya asusai](/features/launch)
- [Subagents a kan wasu asusai: a cikin herdr](/features/agent#in-herdr)
- [Zaɓar asusu don rubutun umarni](/features/pick)
- [Ci gaba idan an kai iyaka](/features/next)
- [Girka ccam](/docs/install)
