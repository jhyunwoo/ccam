---
title: "Tunakuletea ccam"
description: "Kwa nini ccam ilitengenezwa, inavyowasaidia watu wenye akaunti kadhaa za Claude Code, na jinsi inavyofanya kazi bila kukusumbua."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam ni zana ndogo ya mstari wa amri kwa watu wanaotumia zaidi ya akaunti moja ya Claude Code kwenye kompyuta ile ile, kwa mfano akaunti ya binafsi pamoja na ya kazi, au akaunti kadhaa kwa ajili ya mradi mmoja mrefu.

## Tatizo

Claude Code inaweza kutumia akaunti kadhaa kupitia [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir), folda moja kwa kila akaunti. Lakini kiutendaji, kila folda ni kama kisiwa. Mipangilio, `CLAUDE.md`, seva za MCP, agents na skills lazima uvisanidi upya katika kila folda, na uhakikishe kwa mkono kwamba vinabaki sawa. Mazungumzo hubaki pale yalipoanzia. Na akaunti moja ikifikia kikomo chake cha matumizi, hutajua hadi ujaribu kuitumia.

## Kile ccam inachofanya

- `ccam add` huunda folda, hukuongoza kuingia, na ukipenda, huipa akaunti njia fupi yenye jina unalochagua mwenyewe, kama `ccwork`.
- `ccam work` na `ccwork` huanzisha Claude Code kama akaunti hiyo, na hupitisha kila hoja bila kuibadilisha.
- Seva za MCP, mipangilio, `CLAUDE.md` na viendelezi hushirikiwa kwa viungo, nawe huchagua kipengele kwa kipengele na akaunti kwa akaunti. Taarifa za kuingia hazishirikiwi kamwe.
- `ccam usage` huonyesha matumizi ya saa 5 na ya wiki ya kila akaunti, na `ccam next --continue` huendeleza mazungumzo kwenye akaunti inayofuata.

## Bila kuingilia kazi yako

Zana unayoiendesha kabla ya kila kipindi haipaswi kukuchelewesha kwa namna unayoweza kuigundua. ccam husoma faili moja ya usanidi, hukagua viungo vinavyoshirikiwa kwa mwito mmoja au miwili ya mfumo (system calls) kwa kila kiungo, kisha hujibadilisha kuwa `claude`. Huongeza takriban milisekunde 4, na kwa chaguo-msingi haiendeshwi tena unapofanya kazi.

ccam pia ni makini na faili zako. Kabla ya kubadilisha kile kinachoshirikiwa, huchapisha mpango, na huweka faili asili katika folda ya nakala rudufu. `ccam doctor` hukagua viungo, ruhusa na taarifa za kuingia, na hurekebisha kile inachoweza kurekebisha bila hatari.

## Jaribu ccam

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

Ukurasa wa [Usanidi wa kwanza](/docs/quick-start) hukuongoza hatua kwa hatua kuongeza akaunti mbili, na mwongozo wa [jinsi ya kutumia akaunti kadhaa za Claude Code](/guides/multiple-claude-code-accounts) hueleza mbinu hii ukiwa na ccam na bila ccam.

ccam ni programu huria (open source) na si rasmi: haihusiani na Anthropic wala haijaidhinishwa nayo. Kama unaruhusiwa kutumia zaidi ya akaunti moja au la, hilo hutegemea masharti yanayohusu kila akaunti. Tunakaribisha maoni na tafsiri kwenye [GitHub](https://github.com/jhyunwoo/ccam).
