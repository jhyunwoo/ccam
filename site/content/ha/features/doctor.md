---
title: "Dubawa da gyarawa"
description: "Ka duba mahaɗan rabawa, izinin fayiloli, shiga da sigar Claude Code da ccam doctor, sannan ka gyara abin da babu haɗari a gyarawa da ccam doctor --fix."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` yana duba yadda ccam ɗinka yake a girke: binary na Claude Code, foldar kowane asusu, shigarsa da mahaɗan rabawarsa, sabobin MCP da aka raba, endpoint na amfani, da gajerun umarninka. `ccam doctor --fix` yana gyara abin da zai iya gyarawa ba tare da wani bayani ya ɓace ba, kuma duk fayil ɗin da zai maye gurbinsa, yakan fara matsar da shi zuwa foldar ajiya. Ka gudanar da shi idan `ccam <name>` ya tsaya saboda matsalar mahaɗin rabawa, bayan ka maido da fayiloli da hannu, ko bayan ka sabunta Claude Code.

## Amfani

### Duba komai

```sh
ccam doctor
```

`ccam doctor` yana gudanar da kowace dubawa ba tare da ya canza komai ba, kuma ba ya karɓar arguments. Layin farko yana yi wa dukan asusai alama a lokaci ɗaya, don ka ga inda matsalolin suke kafin ka karanta wani abu dabam. A ƙasansa, kowane asusu yana da akwatinsa. Sakamakon da ba na wani asusu ba (Claude Code, environment variables, plugins, sabobin MCP, gajerun umarni, ƙa'idodin foldoji, rukunoni da saituna, `auto_switch`) yana shiga akwatin `General`. Taken akwati yana nuna mafi munin alamar asusun da yawan matsalolinsa. Kowane layi a ciki fanni ɗaya ne da aka duba, kuma yana da alama: `✔` lafiya, `ℹ` bayani, `⚠` gargaɗi, `✘` kuskure. Layukan farko koyaushe su ne `Folder`, `Login` da `Share links`, a wannan tsarin, sannan sauran. Foldar da babu matsala a cikinta tana nuna `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

A terminal, akwatunan suna bin faɗin terminal ɗin, dogayen saƙonni suna naɗewa zuwa layi na gaba, kuma ccam yana amfani da launukan terminal ɗin kansa (`NO_COLOR` yana kashe su). Faɗin akwati ba ya taɓa gaza ginshiƙi 29, don haka babu kalmar da ake yankewa a terminal mai ƙunci. Idan ka tura sakamakon zuwa bututu (pipe) ko fayil, babu launuka, kuma ccam ba ya naɗe ko yanke kowane saƙo, saboda haka `ccam doctor | grep settings.json` yana samun layin gaba ɗaya. A lokacin, faɗin kowane akwati daidai yake da layi mafi tsawo. Shafin Health na dashboard yana nuna akwatuna iri ɗaya.

Lambar fita ita ce `1` idan aƙalla sakamako ɗaya mai `✘` ya rage ba a gyara shi ba, in ba haka ba kuma `0`. Gargaɗi da bayani ba sa taɓa sa gudanarwar ta gaza. Idan gudanarwar ta gaza ba tare da `--fix` ba, ccam yana ƙarewa da layi mara komai sannan `` `ccam doctor --fix` repairs what it can. ``. Idan ccam ya kasa loda config, shi ma yana ƙarewa da `1` da kuskuren `ccam:`.

### Gyara abin da babu haɗari a gyarawa

```sh
ccam doctor --fix
```

`--fix` yana gudanar da dubawa iri ɗaya, sannan ya gyara abin da zai iya gyarawa ba tare da wani bayani ya ɓace ba: fayilolin da zai maye gurbinsu suna fara zuwa foldar ajiya, kuma kowane gyara yana cikin jerin da ke ƙarƙashin [Yadda yake aiki](#how-it-works). Duk sakamakon da aka gyara yana ƙarewa da `→ fixed`, kuma ba a ƙara ɗaukarsa matsala ba:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Ganin gyara kafin a yi shi

```sh
ccam --dry-run doctor --fix
```

Da `--dry-run`, ccam yana gudanar da kowace dubawa amma ba ya gyara komai, ko da akwai `--fix`. Yana buga sakamakon `ccam doctor`, sannan ya ƙara abin da `--fix` zai ajiye a gefe:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Yadda yake aiki

Dubawar tana bin tsari ƙayyadadde, kuma sakamakon yana bayyana a akwati ɗaya ga kowane asusu. ccam yana loda `~/.config/ccam/config.toml`, sannan ya gudanar da dubawar. Kowane sakamako yana ambaton asusun da yake nasa da fannin da aka duba, sai ccam ya tara sakamakon cikin akwatuna. Dry run ba ya taɓa gyara komai, ko da akwai `--fix`.

<!-- motion:doctor-checks -->

Toshen da ke tsakiyar zanen yana gudana sau ɗaya ga kowane asusu. Ga dubawar, da abin da `--fix` ke yi a kowanne mataki:

1. **Sigar Claude Code**. Yana nemo binary na `claude` kamar yadda ake yi a farawa, sannan ya gudanar da `claude --version`. Rashin binary, `claude_bin` da ba fayil ɗin da za a iya gudanarwa ba ne, ko `--version` da ya gaza, duka kuskure ne. Babu gyara.
2. **Bayanan shiga a environment**. Yana gargaɗi idan an saita `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` ko `ANTHROPIC_AUTH_TOKEN`: kowane asusu da ka fara daga wannan shell yana gadon ƙimar, kuma Claude Code yana fifita ta a kan shigar asusun kansa. Babu gyara; ka cire ta da kanka.
3. **Folda**. Idan foldar asusu ta ɓace, kuskure ne, kuma dubawar wannan asusun ta tsaya a nan. Idan izinin foldar yana da wani bit na group ko other a kunne, gargaɗi ne; `--fix` yana gudanar da `chmod 0700`. `~/.claude` da aka shigo da shi, wanda ke da `.claude.json` nasa a gefen `~/.claude.json`, bayani ne: a wannan yanayin `ccam main` da `claude` kai tsaye suna riƙe bayanan shiga da sabobin MCP daban-daban. Windows ba shi da permission bits, shi ya sa a can ccam yake tsallake wannan dubawar da ta `0600` da ke ƙasa; foldar da ke cikin profile ɗin mai amfaninka tana da kariyar jerin izininta (access list).
4. **Fayil ɗin shiga**. ccam yana duba `.credentials.json` da `lstat`. Idan symlink ne, kuskure ne, domin dole kowane asusu ya kasance da nasa token, kuma ccam ba ya gyara wannan. Mode da ba `0600` ba gargaɗi ne; `--fix` yana gudanar da `chmod 0600`.

   Sannan ccam yana karanta shigar (a macOS, daga Keychain da farko). Rashin shiga, ko fayil ɗin shiga da babu shiga a cikinsa, gargaɗi ne da ke nuna maka `ccam login <name>`. Refresh token da ya ƙare, ko shigar da Claude Code ya share bayan sabar ta ƙi ta, yana ba da kuskuren `` login expired → `ccam login <name>` ``. Access token da ya ƙare kuwa bayani ne kawai, domin Claude Code yana sabunta shi a farawa ta gaba. Shigar da ke ajiye a Windows Credential Manager bayani ne, domin ccam ba zai iya karanta ta ba. Shiga mai inganci yana nuna imel ɗin da foldar ke shiga da shi yanzu, da tsarin biyan kuɗin (`login valid (dev@company.com, Claude Team · Acme)`). Babu ɗaya daga cikin waɗannan da ake gyarawa; `ccam login --expired` yana shigar da kowane asusu da ke buƙatar hakan.
5. **Mahaɗan rabawa**. Yana duba kowace hanyar da za a iya rabawa, ya kwatanta ta da rukunonin asusun, ta amfani da `lstat` da `readlink` kawai. Yana gano nau'i biyar: mahaɗin da ya ɓace, mahaɗin da ke nuna wani wuri dabam, fayil na gaske a inda ya kamata mahaɗi ya kasance, mahaɗin da ya rage na abin da yanzu ya koma na gida, da mahaɗi daidai wanda foldar rukuninsa ta ɓace (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; farawa ba ta duba wannan). Mahaɗin da ya ɓace da foldar rukuni da ta ɓace gargaɗi ne, sauran kuma kurakurai ne.

   Yana kuma ba da rahoton kwafa daga rukuni zuwa asusu da ya tsaya rabi: `--fix` yana saka cikakken kwafin da aka shirya a wurinsa. Amma idan wata farawa ta sake ƙirƙirar hanyar tun daga lokacin, yana ambaton foldar da ke riƙe da cikakken kwafin, don ka warware lamarin da kanka. Hanyoyin da sabuwar sigar ccam ta ƙara wa wani abu (`file-history/`, `tasks/` da `paste-cache/` a tarihi, `keybindings.json` a saituna) gargaɗi ne kawai muddin asusun yana da nasa kwafin: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Farawa ba ta taɓa tsayawa saboda su.
6. **Abubuwan da ba a sani ba**. Yana lissafa sunayen da ke saman foldar asusun waɗanda ccam bai san su ba; hakan na iya nuna cewa Claude Code ya canza tsarin foldarsa. Bayani ne kawai.
7. **Hanyoyin plugins**. Rajistocin plugins (`installed_plugins.json`, `known_marketplaces.json`) suna ajiye cikakkun hanyoyi. A cikin `plugins/` na kowane rukuni, hanyoyin da ke bi ta foldar wani asusu suna lalacewa idan an cire asusun ko an sauya masa suna. `--fix` yana sake rubuta su zuwa foldar rukunin, a rubutu ɗaya na atomic a fayil ɗin rajistar.
8. **Sabobin MCP**. Yana loda `mcp.json` na kowane rukuni sau ɗaya. Fayil ɗin da ba a iya karantawa kuskure ne; sabar da ma'anarta ba ta da inganci gargaɗi ce. Sabobin da ke cikin `~/.claude.json` na `claude` kai tsaye, waɗanda babu asusun da ke loda su, gargaɗi ne da ke ambaton umarnin `ccam migrate --mcp` da ke kwafar su (tare da `--group <a|b>` idan rukunoni da dama suna raba MCP). Sabobin da asusu ɗaya kawai na rukuni ke da su bayani ne, tare da umarnin `ccam mcp import` da ke raba su. Asusun da bai shiga sabobin MCP da sauran asusai suka shiga ba yana samun gargaɗi cewa ya shiga da `/mcp` (ccam ba ya taɓa kwafar shiga). Babu gyara.
9. **Tsarin amsar amfani**. Yana tambayar endpoint na amfani, ba tare da cache ba, game da asusu ɗaya bayan ɗaya har sai ɗaya ya amsa, duka a cikin iyakar lokaci ɗaya ta daƙiƙa 4. Da `usage_source = "claude"`, maimakon haka yana tambayar Claude Code game da asusu ɗaya. Idan ccam ya daina iya karanta amsar, yana gargaɗi cewa `ccam usage` zai koma ga cache na layin matsayi; idan babu asusun da ya amsa, sai ya faɗi haka da bayani (`could not check the usage response format: …`). Wannan ce kaɗai dubawar da ke amfani da network.
10. **Gajerun umarni**. Sai idan wani asusu yana da gajeren umarni. Mahaɗan da suka ɓace a `~/.local/bin` gargaɗi ne, haka ma gajerun umarnin da ccam ya ƙirƙira idan har yanzu suna gudanar da tsohuwar sigar ccam, wato wadda aka maye gurbinta ko aka matsar da ita (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). `--fix` yana ƙirƙira ko sabunta mahaɗan da ccam ya ƙirƙira kuma ya rubuta a `~/.local/state/ccam/shortcuts.json` kawai, kuma ba ya taɓa wasu fayiloli. Gargaɗin yana ƙarewa da `→ fixed` ne kawai idan an ƙirƙiri kowanne daga cikin waɗannan mahaɗai; idan ɗaya ya gagara, ccam yana ƙara dalilin. Gajeren umarnin da ke gudanar da wani ccam da har yanzu yake a girke yana aiki, don haka `ccam doctor` bayani kawai yake bayarwa a kansa; `--fix` yana karkatar da shi zuwa wannan binary na ccam. Foldar bin da ba ta cikin `PATH` gargaɗi ce, kuma ccam ba ya gyara ta.
11. **Foldoji**. Sai idan akwai shigarwar [`ccam folder`](/features/folder). Shigarwar da asusunta babu shi kuskure ce, kuma shigarwar da foldarta ta ɓace gargaɗi ce. ccam ba ya gyara ko ɗaya daga cikinsu, domin cire shigarwa zai canza asusun da ke farawa a can.
12. **Rukunoni da saituna**. Waɗannan gargaɗi ne: memban rukuni da ba asusu ba ne; asusun da sunansa ya zama umarnin ccam tun daga lokacin (ka fara shi da `ccam run <name>` ko ka sauya masa suna); `theme` ko `usage_source` da ccam bai sani ba; da layukan `config.toml` da ccam ba ya karantawa. Nau'in ƙarshe yawanci saiti ne da aka saka a ƙarƙashin tebur na `[[group]]`, `[[profile]]` ko `[[folder]]`, abin da ke sa ya zama ɓangaren wannan teburin (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`). Umarnan da ke canza config suna ƙin aiki har sai an gyara shi. Babu gyara.
13. **Shiga**. Yana karanta asusun da kowace folda ke shiga da shi daga `.claude.json` ɗinta. Foldar da yanzu take shiga da wani asusu dabam da wanda `ccam login` ya rubuta (misali bayan `/login` a cikin zama) gargaɗi ce. Asusun da ba shi da rikodin shiga, kamar wanda aka shigo da shi ko wanda tsohuwar sigar ccam ta ƙirƙira, ccam yana kwatanta shi da imel ɗinsa da aka rubuta. Foldar da ke shiga da asusun Claude ɗaya da wata folda ita ma gargaɗi ce: su biyun suna raba iyakokin amfaninsu. Foldar da ke riƙe da token na shiga iri ɗaya da wata, wato foldar da aka kwafa (har da `~/.claude` na `claude` kai tsaye), kuskure ce, domin duk wadda ta fara sabunta token ɗin tana fitar da ɗayar daga shiga; ka gudanar da `ccam login <name>` don ka ba ta nata. Babu gyara.
14. **`auto_switch`**. Sai idan `auto_switch = true`. Bayani a akwatin `General` yana faɗin abin da `auto_switch` ke yi, tare da mahaɗi zuwa [bayaninsa](/features/auto-switch). Ga kowane tsari mai kujeru a cikin asusanka (Claude Team, Claude Enterprise), wani layi yana ambaton su, ya bayyana cewa `auto_switch` yana matsar da zama tsakanin kujerun ƙungiya ɗaya, ya kawo ƙa'idar kujeru ta Anthropic tare da mahaɗin cibiyar taimakonta, sannan ya bar maka zaɓin. Sigogin Claude Code da ba su kai 2.1.214 ba, waɗanda ba sa gaya wa hooks process ɗinsu (`CLAUDE_PID`), gargaɗi ne a can, domin babu zaman da za a iya matsarwa.

    Asusun da ba shi da plugin ɗin ccam, ko wanda plugin ɗin yake a kashe a cikinsa, yana samun gargaɗi a akwatinsa, tare da umarnin da ke gyara hakan a cikin Claude Code: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (ko `/plugin enable ccam@ccam`). Asusan API key ba sa cikin wannan dubawar. A Windows, layi ɗaya kawai ake nunawa: `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Babu gyara.

Kafin a duba asusai, **canjin rukuni** da ya tsaya rabi kuskure ne a akwatin `General`: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` yana kammala shi bisa tsarin da aka shirya shi, tare da amsoshin da aka bayar ga rikice-rikicensa; kafin nan, babu wani canjin rukuni, sauya suna ko cirewa da ke farawa. Har sai an kammala shi, ccam yana ƙirƙirar mahaɗan da suka ɓace ne kawai ga asusan da abin ya shafa. Idan ba za a iya kammala shi ba, kuskuren yana cewa cire wannan fayil yana nufin ka haƙura da sauran canjin.

`ccam --dry-run doctor --fix` yana nuna tsarin (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) da abin da ɓangaren kowane asusu zai ajiye a gefe. Canjin rukuni da wani process na ccam ke aiwatarwa a yanzu bayani ne, kuma muddin yana gudana, `--fix` ba ya gyara ko ɗaya daga cikin mahaɗan rabawa (`its share links are not repaired while another ccam changes the groups; …`). `--fix` yana riƙe `~/.local/state/ccam/group-change.lock` yayin da yake gyarawa, kuma yana sake karanta `config.toml` bayan ya kammala canji.

### Gyara mahaɗan rabawa

Hanyar farawa tana ƙirƙirar mahaɗin da ya ɓace nan take, amma idan akwai abin da zai iya sa bayanai su ɓace, sai ta tsaya ta tura ka nan:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Ga kowace matsalar mahaɗin rabawa, `--fix` yana sake shirya rabawar asusun, inda saitunansa na yanzu suke zama tsohon yanayi da sabon yanayi a lokaci ɗaya, sannan ya aiwatar da shirin. ccam yana gina kowane mataki bisa abin da ke kan faifai, don haka shirin da yake samu iri ɗaya ne da wanda canjin `ccam group` zai bayar, kuma gyaran yana bin ƙa'idodin da shiga rukuni ke bi.

<!-- motion:doctor-repair -->

A nan `settings.json` fayil ne na gaske. Tunda rukunin yana da wani `settings.json` dabam tuni, rikicin yana ɗaukar zaɓinsa na tsoho, `keep group`, don haka kwafin rukunin ne ke zama. Fayil ɗin asusun yana komawa `.ccam-backup/<time>/settings.json` a cikin foldar asusun, sannan ccam ya haɗa hanyar da rukunin ta mahaɗi. `--fix` yana faɗin haka: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Sauran yanayi:

- Idan rukunin ba shi da kwafi tukuna, fayil ɗin asusun yana shiga rukunin, ya zama abin da ke cikinsa na farko.
- Ga folda, fayilolin da rukunin ba shi da su suna shiga rukunin. ccam yana goge fayilolin da suka yi daidai da kwafin rukunin. Waɗanda suka bambanta kuma suna zuwa ajiya, sannan wani bayani yana ambaton su (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Idan foldar rukunin ta ɓace, ccam yana fara ƙirƙirar ta.
- Ga `history.jsonl`, zaɓin tsoho shi ne `merge by line`: layukan rukunin, sannan sababbin layukanka. ccam yana ajiye kwafin rukunin na baya a `.ccam-backup/<time>/group/`.
- Mahaɗi zuwa wani rukuni dabam, ccam yana maye gurbinsa. Mahaɗi zuwa foldar da ke wajen ccam yana zuwa ajiya, kuma idan rukunin babu komai a ciki, abin da ke cikin foldar ne ke zama farkon abin rukunin.
- Mahaɗin da ya rage na abin da yanzu ya koma na gida, ccam yana cire shi, kuma asusun yana samun kwafin abin da ke cikin rukunin.

Ban da cire mahaɗai da goge fayilolin da suka yi daidai da kwafin rukunin, kowane mataki yana matsar da bayanai ne zuwa cikin rukunin ko foldar ajiya. Babu abin da ke ɓacewa.

## Tsaro da yanayi na musamman

- `ccam doctor` shi kaɗai ba ya taɓa canza komai. A rubutun umarni, ka haɗa `--dry-run` da `--fix` don ka tabbata.
- Ga asusun da ke aiki, ko ta yaya aka fara Claude Code, `doctor --fix` yana ƙirƙirar mahaɗan da suka ɓace da foldojin rukuni da suka ɓace ne kawai, abin da ba ya sa komai ya ɓace. Idan wani abu dabam ya rage, yana ƙara `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, domin zaman yana ci gaba da rubutu a fayilolin da gyaran zai matsar.
- Idan gyaran rabawa ya gaza, ccam yana ba da rahoton `could not repair share links: <error>` ga wannan asusun, kuma yana tsallake dubawar abubuwan da ba a sani ba na asusun. Duk da haka yana ci gaba da duba sauran asusai.
- Idan canjin `ccam group` ya gaza a tsakiya, sababbin rukunonin sun riga sun ajiyu, kuma ccam ya rubuta canjin a `~/.local/state/ccam/group-change.json`. ccam yana gaya maka ka kammala da `ccam doctor --fix`, wanda ke aiwatar da sauran canjin, har da matakan MCP.
- ccam yana ba da rahoton `.credentials.json` da ke symlink, shigar da ta ƙare da bayanan shiga a environment, amma ba ya taɓa canza su.
- ccam yana sake rubuta rajistar plugins a atomic, amma ba ya ajiye kwafin tsohon fayil a `.ccam-backup/`.

## Masu alaƙa

- [Rabawa tsakanin asusai](/features/share)
- [Kwafar saitin da ke akwai](/features/migrate)
- [Bayanin umarnai](/docs/commands)
