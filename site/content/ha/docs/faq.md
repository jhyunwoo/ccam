---
title: "Tambayoyin da ake yawan yi"
metaTitle: "Tambayoyi game da ccam: asusun Claude Code da dama"
description: "Amsoshi game da ccam, asusun Claude Code, iyakokin amfani, rabawa, sirri da tsarukan aiki da ccam ke tallafawa."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## Shin ccam kayan aikin Anthropic ne na hukuma?

A'a. ccam aikin open-source ne da ba na hukuma ba: ba shi da alaƙa da Anthropic, kuma Anthropic ba ta amince da shi ba. Yana amfani da saitin `CLAUDE_CONFIG_DIR`, wanda [takardun Claude Code suka bayyana](https://code.claude.com/docs/en/env-vars) don gudanar da asusai da dama gefe da gefe.

## Shin an yarda in yi amfani da asusun Claude Code da dama?

Wannan ya dogara ne da sharuɗɗan kowane asusu, kuma ga asusan aiki, da manufofin ƙungiyarka: [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) na Anthropic ga Pro da Max, [Commercial Terms](https://www.anthropic.com/legal/commercial-terms) ɗinta ga Team da Enterprise, da [Usage Policy](https://www.anthropic.com/legal/aup) ɗinta ga kowa. Ka duba su kafin ka yi amfani da asusai da dama. ccam ba ya ɗaga iyakokin asusu, ba ya haɗa su, kuma ba ya ɓoye su; kowane asusu yana ci gaba da tsayawa a iyakarsa. Yana matsar da aikinka zuwa wani daga cikin asusanka idan ka nema, ko da kansa a iyaka idan ka kunna [`auto_switch`](/features/auto-switch) (Linux da macOS). Ka duba ko an yarda da hakan ga asusanka kafin ka yi amfani da shi; kai ne za ka yanke shawara.

**Kujerun Team da Enterprise.** Zaɓin asusu na atomatik (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), `n` a dashboard, da [`auto_switch`](/features/auto-switch) idan ka kunna shi) yana kuma sauyawa tsakanin kujerun ƙungiyar Claude Team ko Enterprise ɗaya. Cibiyar taimako ta Anthropic ta ce "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (ana ba da kowace kujera ta tsarin Team ga mutum ɗaya mai suna, kuma shi kaɗai ne zai iya amfani da ita) da "Users can't route their work through another user's account to use that user's remaining usage" (mai amfani ba zai iya tura aikinsa ta asusun wani don ya ci ragowar amfanin wannan mutumin ba) ([tsare-tsaren Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); haka ma ga [tsare-tsaren Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Saboda haka amfani da zaɓi na atomatik tsakanin kujeru zai iya saɓa wa sharuɗɗan Anthropic. Ko za ka yi amfani da shi a can ya rage naka: ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi. Sakin layin da ke sama ne ya shafi tsare-tsaren kai (Pro, Max).

## Shin ccam yana ketare iyakokin amfani?

Ba ya wuce iyakar kowane asusu: kowane asusu yana riƙe iyakokinsa, kuma yana tsayawa a kansu; ccam ba ya ɗaga su, ba ya haɗa su, ba ya kuma ɓoye su. ccam yana nuna maka su, kuma idan iyakar wani asusu ta ƙare, yana ba ka damar ci gaba a wani daga cikin asusanka; idan `auto_switch` yana kunne, yana yin hakan da kansa (duba tambaya ta gaba). Tsakanin kujerun ƙungiyar Team ko Enterprise ɗaya, ci gaba a wata kujera yana cin ragowar amfanin wannan kujerar, abin da cibiyar taimako ta Anthropic ta hana idan kujerar ta wani mutum ce (duba Kujerun Team da Enterprise a sama).

## Shin ccam zai iya sauya asusu da kansa idan zama ya kai iyakarsa?

Sai idan ka kunna hakan. Da `auto_switch = true` a saman `~/.config/ccam/config.toml` (Linux da macOS; a kashe yake ta tsohuwa, kuma na gwaji ne), idan Claude Code ya dakatar da zaman mu'amala (wanda ccam ya fara) a iyakar awa 5, ta mako, ko ta Opus, Sonnet ko Fable, ccam yana rufe zaman, sannan ya ci gaba da tattaunawar da wani daga cikin asusanka mai sarari: wata kujera ta wannan ƙungiyar Team ko Enterprise, ko wani tsarin kai (Pro, Max). Ba ya taɓa sauyawa kafin iyaka, ba ya sa ido kan amfaninka a bayan fage, kuma ba ya taɓa fitar da aiki daga ƙungiyar Team ko Enterprise, ko shigar da shi cikinta.

A kan kujeru, yana matsar da aikinka daga wata kujera zuwa wata, abin da zai iya saɓa wa sharuɗɗan Anthropic (duba Kujerun Team da Enterprise a sama). Ga tsare-tsaren kai kuwa, sharuɗɗan Anthropic ba su yi magana a fili kan wannan ba: Consumer Terms sun hana amfani da Services "through automated or non-human means" (ta hanyoyin atomatik ko waɗanda ba na ɗan Adam ba) sai dai idan Anthropic ta ba da izini a fili, kuma kowace sauyawa tana aika saƙo ɗaya a madadinka. Kunna shi ya rage naka.

[`auto_switch`](/features/auto-switch) yana lissafa kowane sharaɗi, da abin da sauyawa ke jawowa.

## Ta yaya zan yi amfani da asusun Claude Code biyu a kwamfuta ɗaya?

Ka ba kowane asusu foldar saitinsa da `CLAUDE_CONFIG_DIR`. ccam yana yi maka wannan: ka gudanar da `ccam add` ga kowane asusu, sannan ka fara su da `ccam personal` da `ccam work`, ko da gajerun umarnin da ka sa wa suna da kanka, kamar `ccwork`. [Saitin farko](/docs/quick-start) yana bi da kai mataki-mataki, [jagorar](/guides/multiple-claude-code-accounts) kuma tana nuna yadda ake yi da hannu.

## Ta yaya zan ci gaba da tattaunawa a wani asusu?

Ka gudanar da `ccam next --continue` a cikin foldar: yana kai tattaunawar ƙarshe ta foldar zuwa asusu na gaba (`--auto` don wanda ya fi sarari). A cikin Claude Code, `/ccam:switch` na [plugin ɗin ccam](/docs/install#claude-code-plugin) yana yin haka ga zaman da kake ciki. Idan asusun biyu suna raba tarihin tattaunawa (`ccam group set default --add history`, ko rukuni nasu na musamman: `ccam group add pair --items history --members work,side`), sabon asusun yana buɗe ainihin wannan tattaunawar; in ba haka ba, Claude Code yana kwafar ta zuwa tarihin sabon asusun. Ka ƙara `--brief` don sabon asusun ya fara da taƙaitawa maimakon dukan tattaunawar. [Ci gaba idan an kai iyaka](/features/next) yana bayanin kowane zaɓi.

## Shin ccam yana ganin bayanan shigata, ko yana aika su?

ccam ba ya taɓa raba ko kwafar shigar Claude ɗinka tsakanin asusai, kuma ba ya taɓa kwafar shigar sabobin MCP. Yana karanta access token na asusu ne kawai don ya tambayi endpoint na amfani na Anthropic game da amfanin wannan asusun: don `ccam usage`, dashboard, `ccam doctor` da zaɓi na atomatik (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback`, da `auto_switch` idan zama ya kai iyakarsa). Yana sabunta token da ya ƙare ne kawai a dashboard da kuma da `ccam usage --refresh`, kuma yana sa Claude Code ya sabunta shigar da ke cikin Keychain na macOS. Da `usage_source = "claude"`, ba ya aika token zuwa ko'ina, kuma yana karanta shigar da aka ajiye (fayil ɗin, ko abin da ke Keychain na macOS) ne kawai don ya san ko har yanzu tana aiki. `ccam ext` da `ccam doctor` suna karanta sunayen shigar MCP na asusu, ba token ɗinsu ba. ccam ba shi da telemetry. Ban da waɗannan, buƙata ɗaya tilo da yake yi da kansa ita ce dubawar da dashboard ke yi a GitHub game da sabon sakin ccam, kuma ba ta ɗauke da wani bayani game da kai ko asusanka.

## Ta yaya zan shiga a sabar da ke nesa?

Ka gudanar da `ccam add` ko `ccam login <name>` a cikin zaman SSH kamar yadda ka saba. Claude Code yana jiran shigar a kan sabar, don haka burauzar kwamfutarka za ta ƙare a shafin `http://localhost:<port>/callback?code=…` wanda ba ya buɗewa. Ka kwafi wannan adireshin daga burauzar, ka liƙa shi a terminal: ccam zai miƙa shi ga Claude Code a kan sabar, sannan Claude Code ya kammala shigar. Adireshin yana ɗauke da lambar amfani sau ɗaya, don haka kada ka ba kowa shi.

## A ina ake ajiye asusana?

A `~/.local/share/ccam/profiles/<name>/`, folda ɗaya ga kowane asusu. A macOS, Claude Code yana ajiye ainihin bayanan shigar a Keychain, da sunan da ya samo daga wannan foldar, saboda haka a can `ccam rename` ba ya canza sunan foldar.

## Me zai faru da ~/.claude da nake da shi?

Babu abin da zai faru, sai idan ka gudanar da `ccam import` ko `ccam migrate`. Import yana yi wa foldar rajista a inda take, don haka `claude` kai tsaye da `ccam <name>` suna ci gaba da amfani da asusu da saituna iri ɗaya. `ccam migrate` yana kwafar saitunanta, `CLAUDE.md`, extensions da sabobin MCP zuwa rukunin `default` da ake rabawa, kuma karanta foldar kawai yake yi.

## Waɗanne tsarukan aiki ne ccam ke tallafawa?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine da sauransu), macOS, da Windows 10 da 11, kai tsaye ko a cikin WSL. A Windows, raba fayiloli kamar `settings.json` yana buƙatar Developer Mode. Foldojin da ake rabawa suna aiki ba tare da shi ba, kuma idan babu shi, `ccam add` na farko yana ƙirƙirar rukunin `default` da sabobin MCP da extensions kaɗai ([rabawa a Windows](/features/share#on-windows)).

## Me ya sa sabar MCP ke bayyana a asusu ɗaya kawai?

Sabobin da ka ƙara a cikin zama da `claude mcp add`, Claude Code yana ajiye su ga wannan asusun kaɗai, kuma idan babu `-s user`, ga foldar da kake ciki kaɗai. ccam zai faɗa maka a karo na gaba da ka fara asusun, kuma `ccam mcp list` da `ccam ext` suna nuna su. Ka matsar da sabar zuwa rukunin da ake rabawa da `ccam mcp import <account> <server>`.

## Shin ccam yana rage saurin Claude Code?

Fara Claude Code ta ccam yana ƙara kusan millisecond 4, kamar yadda `scripts/perf-check.sh` ya auna a kwamfutar tafi-da-gidanka. ccam yana karanta ƙaramin fayil ɗaya, ya duba mahaɗan da ake rabawa, sannan ya maye gurbin kansa da `claude`, don haka ta tsohuwa ba ya gudana yayin da kake aiki. Windows ba zai iya maye gurbin process ba, shi ya sa a can ccam yana fara Claude Code ya jira shi, ba tare da ya yi wani abu dabam ba. Idan `relay` ko `auto_switch` yana kunne, ccam yana ci gaba da gudana haka tare da kowane zaman mu'amala, don ya iya ci gaba da tattaunawar a wani asusu.

## Ta yaya zan sabunta ccam?

Ka gudanar da `ccam update`. Yana sauke saki mafi sabo, ya duba checksum ɗinsa, sannan ya maye gurbin fayil ɗin `ccam`; `ccam update --check` kuma faɗa maka ko akwai sabon saki kawai yake yi. Dashboard ma yana sanar da kai idan akwai sabon saki, kuma `U` yana girka shi bayan ya tambaye ka; ccam ba ya sabunta kansa da kansa. Idan ka girka kunshin `.deb`, ka girka sabon `.deb` da apt maimakon haka. Duba [sabuntawa](/docs/install#update).

## Ta yaya zan cire ccam?

Ka gudanar da `ccam uninstall`. Yana lissafa abin da zai tafi, ya tambaye ka tukuna, sannan ya cire kowane asusu (bayan ya fitar da shi daga shiga), gajerun umarni, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` da umarnin `ccam`. `~/.claude` da aka shigo da shi yana nan, tare da kwafin abin da yake rabawa a rukunoninsa. Duba [Girka ccam](/docs/install#uninstall).
