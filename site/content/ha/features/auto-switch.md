---
title: "Sauya asusu ta atomatik"
description: "Idan auto_switch yana kunne, ccam yana matsar da zaman Claude Code da ya tsaya a iyakar amfani zuwa wani asusunka mai sarari, ya ci gaba da tattaunawar a can."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Da `auto_switch = true` (Linux da macOS), idan Claude Code ya dakatar da zama a iyakar amfani, ccam da kansa yana matsar da zaman zuwa wani asusu, kuma tattaunawar tana ci gaba a can ba tare da ka ba da wani umarni ba. A kashe yake ta tsohuwa, kuma na gwaji ne; kunna shi zai iya saɓa wa sharuɗɗan tsarinka ([a ƙasa](#anthropic-s-terms)). Idan ba ka kunna shi ba, sai ka sauya da kanka ta `ccam next --continue` ko `/ccam:switch` ([Ci gaba idan an kai iyaka](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Kujerun Team da Enterprise.** A kan kujerun Team da Enterprise, `auto_switch` yana matsar da aikinka zuwa wata kujera ta wannan ƙungiyar, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi.

## Kunna shi

1. Ka kunna [plugin ɗin ccam](/docs/install#claude-code-plugin) a kowane asusu, kuma ka yi amfani da Claude Code 2.1.214 ko sabo, wanda ke miƙa process ID ɗinsa ga hook na plugin ɗin (`CLAUDE_PID`).
2. A [dashboard](/features/dashboard), ka buɗe shafin Settings, ka zaɓi `auto_switch`, ka danna `Enter` ka tabbatar; ko ka ƙara saitin da kanka a saman `config.toml`, sama da `[[group]]`, `[[profile]]` ko `[[folder]]` na farko:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Ka fara sababbin zama ta ccam: `ccam <name>`, gajeren umarni ko dashboard. `auto_switch` yana kunna [relay](/features/next#relay), don haka ccam yana ci gaba da gudana tare da kowane zaman mu'amala maimakon ya maye gurbin kansa da Claude Code. Wannan yana buƙatar process ɗaya na ccam mai jira ga kowane zama.
4. Ka gudanar da `ccam doctor`. Yayin da `auto_switch` ke kunne, yana gargaɗi game da asusan da ba su da plugin ɗin ccam, da sigogin Claude Code da ba su kai 2.1.214 ba, kuma ga kujeru yana maimaita ƙa'idar kujeru ta Anthropic ([dubawa](/features/doctor)).

A Windows, ccam yana watsi da wannan saitin, kuma `ccam doctor` yana faɗin haka. Duk da haka, a can, da `relay = true`, `/ccam:switch` da `/exit` suna matsar da tattaunawa zuwa wani asusu.

## Abin da ke faruwa a iyaka

1. Claude Code yana dakatar da amsa a iyakar amfani. Hook na plugin ɗin yana zaɓar wani asusu mai sarari, sannan ya rufe Claude Code.
2. ccam, wanda ke gudana tare da zaman, yana nuna sanarwar desktop a terminals da ke tallafa mata, kamar `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam yana buga layin farko na misalin da ke sama, sannan ya gudanar da `ccam next --continue` ga wannan zaman da asusun da aka zaɓa. Wannan umarnin yana buga sauran layuka biyu, ya fara Claude Code da zaɓuɓɓukan zaman, yanayin izininsa, matakin ƙoƙarinsa da agent ɗinsa, kamar yadda relay ke yi.
4. Sabon zaman yana farawa da ƙayyadadden saƙo, wanda shi kaɗai ne saƙon da sauyawa ke aikawa a madadinka (sauyawa bayan `/ccam:switch` ba ta aika komai):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Idan subagent ne ya kai iyakar, saƙon shi ne wannan maimakon haka, domin subagents, workflows da umarnan bayan fage sun tsaya tare da tsohon zaman:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Idan sabon asusun ma ya kai iyakarsa, haka ne zai faru a can. Rikodin iyaka suna hana sarƙar komawa kan asusu kafin iyakarsa ta sake saitawa, don haka idan kowane asusu ya cika, zaman yana tsayawa a na ƙarshe.

Don dakatar da sauyawar da ta fara, ka danna Ctrl+C yayin da Claude Code ke rufewa: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Lokacin da ccam ke matsar da zama

ccam yana matsar da zama ne kawai idan duk waɗannan sun cika:

1. ccam ne ya fara zaman a terminal, ba tare da [`--no-auto-switch`](#keep-one-session-on-its-account) ba, kuma yana ci gaba da gudana tare da shi. Haka yake ga zaman mu'amala da ka fara bayan ka kunna `auto_switch`. Zaman da aka fara kafin haka, ko ƙarƙashin tsohon ccam, yana samun sanarwa da ke ƙarewa da ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` ccam ba ya taɓa matsar da zaman da babu mai kula da su (gudun `-p` da zaman bayan fage), `claude remote-control`, ko Claude Code da aka fara ba ta ccam ba.
2. Asusun yana da plugin ɗin ccam a kunne, kuma yana amfani da Claude Code 2.1.214 ko sabo.
3. Claude Code ya rubuta buƙatar da aka ƙi a cikin tattaunawar, tare da lokacin da iyakar za ta sake saitawa, ga iyakar awa 5, ta mako, ta Opus, ta Sonnet ko ta Fable ta wannan asusun.
   - Idan wani model na Fable ya cinye kasonsa na mako, Claude Code yana cewa `You've hit your Fable limit` ko `You're out of usage credits`, kuma buƙatar da aka ƙi tana ambaton makon Fable. Wannan ita ce iyakar Fable, kuma asusu na gaba yana buƙatar sarari a cikin makonsa na Fable.
   - Iyakar kashe kuɗi, ƙarewar credits na amfani a kan kowace buƙata dabam, dakatarwar da ƙungiya ta saita, takaita gudu daga sabar da iyakar buƙatun API key ba sa taɓa matsar da zama.
   - Iyakar subagent ko ta agent na workflow tana ƙirguwa, ko da babbar tattaunawar tana jiran sa ne kawai. Idan iyakar ta mako ce ta Opus, Sonnet ko Fable, zaman yana matsawa ne kawai idan tattaunawar kanta tana amfani da wannan model ɗin.
4. ccam ya san tsarin biyan kuɗin asusun, daga `.claude.json` ɗinsa ko daga abin da `ccam login` ya rubuta. Idan bai sani ba, sanarwar tana ƙarewa da `ccam does not know personal's plan, so auto_switch leaves this session.`
5. Ba a haɗa zaman da Remote Control ba. Idan ya koma wani asusu, ba zai sake haɗuwa da manhajar da kake sarrafa shi daga gare ta ba, don haka yana nan a inda yake, kuma sanarwar tana faɗin haka.
6. Iyakar za ta sake saitawa bayan fiye da minti 15 daga yanzu. Idan jiran bai kai haka ba, ccam yana barin zaman a hannun Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Ba ka rubuta wani prompt ba tun bayan iyakar.
8. Wani asusu yana da sarari ([a ƙasa](#which-account-it-moves-to)).

## Asusun da zaman ke komawa kansa

ccam yana zaɓa kamar yadda [`ccam next --auto`](/docs/account-selection#choosing-by-usage) ke yi, da `auto_max_usage`, `auto_strategy` da model ɗin tattaunawar, a cikin asusai irin wanda kake barinsa: wata kujera ta wannan ƙungiyar Team ko Enterprise ɗin, ko wani tsarin kai (Pro ko Max). `cross_org` da `--cross-org` ba sa aiki a nan. Haka kuma, dole ne asusun ya cika waɗannan: yana da shigar da Claude Code zai iya sabuntawa; yana da tsarin biyan kuɗi da ccam ya sani; credits na amfaninsa a kashe suke; ya riga ya amince da wannan foldar a Claude Code; idan kuma tattaunawar tana gudana a ƙarƙashin agent, yana raba wannan agent ɗin. [Yadda ccam ke zaɓar asusu](/docs/account-selection#when-auto-switch-chooses) yana lissafa kowane sharaɗi.

ccam yana ɗaukar tagar da ke da [rikodin iyaka](/features/usage#the-limit-record) a matsayin wadda ta cika, kuma asusun da wani zama ya koma kansa cikin minti 2 da suka wuce yana zuwa bayan sauran.

## Lokacin da babu sauyawa

Idan babu wani asusu da ke da sarari, babu abin da ke matsawa: Claude Code yana tafiyar da iyakar kamar yadda ya saba, ko dai ya jira a cikin zaman, ko ya ba ka zaɓuɓɓukansa. Sanarwar tana faɗin asusun da zai fara samun sarari, misali `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Ga kujeru tana cewa `None of your other accounts in Acme has room now`.

Idan sharuɗɗan asusu na ƙarshe da aka lissafa a sama suka cire duk asusun da ke da sarari, sanarwar tana ambaton asusun da dalilin:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Hook ɗin yana sanin cewa tattaunawa tana gudana a ƙarƙashin agent daga saitin `agent`, ko daga layin da ke ambaton agent ɗin, wanda Claude Code ke rubutawa a cikin tattaunawar lokaci-lokaci da kuma lokacin da zaman ya ƙare. Idan zuwa yanzu `--agent` na zaman ne kaɗai ke ambaton agent ɗin, kuma asusun da aka zaɓa ba ya raba agents ɗin, `ccam next --continue` ba ya fara komai, sai dai ya riƙe bayanin, kuma sanarwar desktop ta biyu tana cewa ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Kuskuren da ke fitowa a standard error yana ƙara da: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Riƙe zama ɗaya a asusunsa

Sauyawa tana sake farawa da Claude Code, kuma agents da workflows da suke gudana a lokacin suna tsayawa. Ga aikin da dole ne ya kasance a zama ɗaya a asusu ɗaya, kamar dogon binciken tsaro, ka fara zaman da `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Zaɓin yana zuwa kafin sunan asusun, don haka gajeren umarni kamar `ccwork` ba zai iya ɗaukarsa ba; yi amfani da `ccam --no-auto-switch work` maimakon haka. Yana aiki ga wannan zaman ne kawai: `auto_switch` yana nan a kunne ga sauran. Ba za ka iya ƙara shi ga zaman da ya riga yana gudana ba: rubuta `/exit`, sannan ka ci gaba da tattaunawar da umarni na biyu.

A iyakar amfani, zaman yana nan a inda yake, kuma sanarwar tana faɗin haka: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Daga nan Claude Code yana kula da iyakar da kansa; daga siga 2.1.234 yana jira a cikin zaman kuma ya ci gaba bayan sake saitin iyakar awa 5, sai dai idan an haɗa zaman da Remote Control: a wannan yanayin ka aika prompt bayan sake saitin. ccam yana rubuta iyakar kamar yadda ya saba, don haka zaɓen atomatik yana tsallake asusun har zuwa lokacin.

Har yanzu za ka iya matsar da tattaunawar da kanka da `/ccam:switch` ko `ccam next --continue`. Bayan `/ccam:switch`, relay yana fara zaman a sabon asusun da `--no-auto-switch` ma; `ccam next --continue` yana fara shi ba tare da shi ba. `--no-auto-switch` da `--fallback` ba sa aiki tare.

## Abin da sauyawa ke jawowa

- Claude Code yana sake farawa, abin da ke ɗaukar 'yan daƙiƙoƙi.
- Shells na bayan fage, dev servers da agents da Claude ya fara suna tsayawa tare da tsohon zaman.
- Sabon asusun yana sake karanta dukan tattaunawar da amsarsa ta farko, kamar da [`ccam next --continue`](/features/next#continue), kuma ccam yana faɗin girmanta. Sauyawa ba ta taɓa amfani da [`--brief`](/features/next#brief).

## Abin da ba ya taɓa yi

`auto_switch` ba ya taɓa sauyawa kafin Claude Code ya ba da rahoton iyaka, ba ya sa ido kan amfaninka a bayan fage, kuma ba ya kwafa, ko sabuntawa, ko miƙa bayanan shiga ga wani.

## Sharuɗɗan Anthropic

A kan kujerun Team da Enterprise, `auto_switch` yana matsar da aikinka zuwa wata kujera ta wannan ƙungiyar. Cibiyar taimako ta Anthropic ta ce "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (ana ba da kowace kujera ta tsarin Team ga mutum ɗaya mai suna, kuma shi kaɗai ne zai iya amfani da ita) da kuma "Users can't route their work through another user's account to use that user's remaining usage" (mai amfani ba zai iya tura aikinsa ta asusun wani don ya ci ragowar amfanin wannan mutumin ba) ([tsare-tsaren Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); haka ma ga [tsare-tsaren Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

Ga tsare-tsaren kai (Pro, Max), sharuɗɗan Anthropic ba su faɗi ko asusanka za su iya karɓar aiki daga junansu ta atomatik idan an kai iyaka ba. [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) sun hana amfani da ayyukan Anthropic (Services) "through automated or non-human means, whether through a bot, script, or otherwise" (ta hanyoyin atomatik ko waɗanda ba na ɗan Adam ba, ko ta bot, ko script, ko wata hanya dabam) sai dai idan Anthropic ta ba da izini a fili, kuma sauyawa tana aika ɗaya daga cikin ƙayyadaddun saƙonnin da ke sama a madadinka. [Usage Policy](https://www.anthropic.com/legal/aup), wadda ke aiki tun 12 ga Nuwamba, 2026, tana lissafa "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (kauce wa, ko tsoma baki a cikin, iyawa, ƙuntatawa ko shingayen kariya da aka kafa a kayayyakinmu da gangan) a cikin abubuwan da ta hana.

ccam ba ya iƙirarin cewa `auto_switch` ya bi waɗannan sharuɗɗa. Kunna shi ya rage naka, haka ma haɗarin: Anthropic za ta iya dakatar da asusu, ko damar ƙungiyar Team ko Enterprise, idan ta yi imani an karya sharuɗɗan.

## Masu alaƙa

- [Ci gaba idan an kai iyaka](/features/next)
- [Yadda ccam ke zaɓar asusu](/docs/account-selection)
- [Amfanin kowane asusu](/features/usage)
- [Dubawa da gyarawa](/features/doctor)
