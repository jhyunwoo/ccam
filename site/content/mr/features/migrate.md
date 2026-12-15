---
title: "आधीचा सेटअप कॉपी करणे"
description: "ccam migrate ने आधीपासून असलेल्या ~/.claude मधील सेटिंग्ज, CLAUDE.md, एक्स्टेंशन्स आणि MCP सर्व्हर ccam च्या गटात कॉपी करा."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

ccam वापरण्याआधी तुम्ही Claude Code वापरत असाल, तर तुमचा सेटअप `~/.claude` आणि `~/.claude.json` मध्ये आहे. `ccam migrate` तो शेअरिंगच्या गटात कॉपी करते, त्यामुळे त्या गटामार्फत ते आयटम शेअर करणारे प्रत्येक खाते तुमच्या आधीच्याच सेटअपने सुरू होते. ccam स्रोत फोल्डर फक्त वाचते, आणि साधे `claude` आधीसारखेच चालत राहते. पहिल्या `ccam add` नंतर हे एकदा चालवा. `~/.claude.json` मध्ये MCP सर्व्हर असतील तर पहिले `ccam add` आपल्या सूचनेत त्यांची नावे सांगते.

त्यानंतर [डॅशबोर्ड](/features/dashboard#copying-what-claude-gained) `~/.claude` वर स्वतःच लक्ष ठेवतो: एखादे टूल तिथे skill, plugin किंवा MCP सर्व्हर इन्स्टॉल करते, तेव्हा ते नवे सगळे प्रत्येक खात्यात कॉपी करण्याचे तो सुचवतो. हाताने कॉपी करण्यासाठी, आयटम एक एक करून किंवा तुम्ही नाव दिलेल्या गटात, `ccam migrate` हाच मार्ग राहतो.

## वापर

### चेकलिस्ट वापरून कॉपी करणे

```sh
ccam migrate
```

`ccam migrate` हे `~/.claude` मधून `default` गटात कॉपी करते. टर्मिनलवर आयटमचे पर्याय आणि `--yes` न देता चालवल्यास ccam आधी एक चेकलिस्ट दाखवते:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Space (किंवा `x`) cursor खालचा आयटम निवडतो किंवा निवड काढतो, बाणांच्या कळा किंवा `j`/`k` cursor हलवतात, Enter योजना दाखवते, आणि Esc, `q` किंवा Ctrl+C दाबल्यास ccam `Cancelled.` छापते. स्रोतात काहीच नसलेल्या आयटमवर `not found` अशी खूण असते. सगळ्या निवडी काढल्यास ccam `Nothing selected.` छापते आणि थांबते.

मग ccam योजना छापते आणि कॉपी करण्याआधी विचारते:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

गटाचा परिणाम फक्त त्याच्या खात्यांवर, आणि फक्त तो शेअर करत असलेल्या आयटम्सवर होतो, म्हणून सारांशात गटातील खात्यांची यादी असते. कॉपी केलेल्यांपैकी एखादा आयटम गट शेअर करत नसेल, किंवा काही खाती गटात नसतील, तर ते बदलणाऱ्या `ccam group set <group> --add <items>` आणि `ccam group join <group> <accounts>` कमांड्स ccam छापते.

### योजना आधी पाहणे

```sh
ccam --dry-run migrate
```

`--dry-run` योजना छापते, आणि कोणताही प्रश्न विचारण्याआधी किंवा कॉपी करण्याआधी थांबते. चेकलिस्ट तरीही दिसते, त्यामुळे निवडलेल्या आयटम्सची योजना आधी पाहता येते.

### चेकलिस्टशिवाय आयटम निवडणे

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

आयटमचे पर्याय दिल्यास फक्त तेच आयटम कॉपी होतात, आणि ccam चेकलिस्ट दाखवत नाही:

- `--settings`: `settings.json`;
- `--memory`: global `CLAUDE.md`;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` आणि `rules/`;
- `--mcp`: user MCP सर्व्हर (`.claude.json` मधील `mcpServers`);
- `--history`: संभाषण इतिहास (`projects/` आणि `history.jsonl`).

`-y` किंवा `--yes` न विचारता कॉपी करते, आणि conflict असल्यास गटाची प्रत ठेवते. आयटमचे पर्याय दिले नसतील आणि ccam चेकलिस्ट दाखवत नसेल (टर्मिनल नसेल किंवा तुम्ही `--yes` दिले असेल), तर ccam संभाषण इतिहास सोडून सगळे कॉपी करते. `projects/` खूप मोठा असू शकतो, म्हणून इतिहास डीफॉल्टनुसार वगळला जातो.

### दुसऱ्या फोल्डरमधून किंवा दुसऱ्या गटात कॉपी करणे

```sh
ccam migrate ~/.claude-work --group work
```

फोल्डरचा आर्ग्युमेंट कोणत्या Claude Code फोल्डरमधून कॉपी करायचे ते सांगतो; तो नसेल तर ccam `~/.claude` वापरते. `-g` किंवा `--group` कोणत्या गटात कॉपी करायचे ते सांगतो; तो नसेल तर `default`. `on`, `off`, `local` आणि `none` ही नावे ccam नाकारते, उदा. `"off" cannot be a group name` असे सांगून.

## हे कसे काम करते

काहीही कॉपी करण्याआधी ccam पूर्ण योजना तयार करते: आयटम निवडते, स्रोत आणि गट वाचते, आणि प्रत्येक पाथचे नियोजन करते. तुम्ही पुष्टी देईपर्यंत ccam काहीही लिहीत नाही.

1. **स्रोत शोधणे.** पाथ अस्तित्वात नसेल, तो फोल्डर नसेल, किंवा त्यात Claude Code ची ओळखीची एकही नोंद नसेल, तर ccam तो नाकारते. फक्त MCP सर्व्हर कॉपी करायचे असतील तर `~/.claude` रिकामा असला किंवा नसला तरी चालते, पण `~/.claude.json` मध्ये सर्व्हर असायला हवेत. ccam त्या फोल्डरची `.claude.json` शोधते: फोल्डरच्या आत, किंवा आत ती नसलेल्या `~/.claude` साठी त्याच्या शेजारची `~/.claude.json`. `CLAUDE_CONFIG_DIR` सेट नसताना Claude Code ती तिथेच ठेवते.
2. **आयटमचे पाथ ठरवणे.** प्रत्येक पाथ गट वापरतात त्याच परवानगी-यादीतून (allow list) येतो. MCP सर्व्हर `.claude.json` मधून वाचताना ccam संपूर्ण फाइल parse करत नाही, फक्त ती एक key शोधते.
3. **फक्त कॉपी, हलवणे कधीच नाही.** फाइल्स `~/.local/share/ccam/groups/<group>/` मध्ये जातात: ccam आधी लक्ष्य फाइलशेजारी तात्पुरती फाइल लिहिते आणि मग तिचे नाव बदलते, त्यामुळे कॉपी मध्येच थांबली तरी अर्धवट फाइल कधीच राहत नाही. MCP सर्व्हर ccam गटाच्या `mcp.json` चा lock घेऊन त्या फाइलमध्ये लिहिते: मधल्या वेळात दुसऱ्या ccam process ने जोडलेला सर्व्हरही टिकतो, आणि [Remote Control](/guides/remote-control) साठी केलेल्या प्रती नंतर अपडेट होतात.

प्रत्येक आयटम स्रोतातील एका पाथला गटातील एका पाथशी जोडतो:

<!-- motion:migrate-items -->

इतिहासाच्या दोन ओळी तुटक रेषेने दाखवल्या आहेत, कारण त्या फक्त `--history` दिल्यावरच कॉपी होतात. `.credentials.json` आणि `.claude.json` या फाइल्स ccam च्या कधीच शेअर न होणाऱ्या फाइल्सच्या यादीत आहेत, आणि त्या कधीच गटापर्यंत पोहोचत नाहीत. त्यांपैकी एखादी पाथच्या यादीत दिसलीच तर ccam internal error देऊन थांबते, आणि फोल्डर तपासताना ccam त्यांना नावावरूनच वगळते.

ccam प्रत्येक पाथला एक स्थिती देते, आणि योजनेतील प्रत्येक ओळ तीच स्थिती सांगते:

<!-- motion:migrate-states -->

- **Missing**: स्रोतात नाही, किंवा फोल्डर हवा तिथे फाइल आहे. प्रत्येक आयटमसाठी एकदाच `not found, skipped` असे दिसते.
- **Linked**: स्रोताचा पाथ आधीच गटाच्या प्रतीकडे जातो, उदा. स्रोत ccam च्या खात्याचा फोल्डर असेल तेव्हा.
- **Same**: गटाकडे आधीच अगदी तशीच प्रत आहे.
- **New**: गटात हे नाही, म्हणून ते पूर्ण कॉपी होते.
- **Merge**: दोन्हीकडे असलेला फोल्डर. ccam फक्त गटात नसलेल्या फाइल्स जोडते; वेगळ्या असलेल्या फाइल्स गटात आहेत तशाच राहतात, आणि योजनेत `group copies kept` असे दिसते. `plugins/` साठी `installed_plugins.json` आणि `known_marketplaces.json` या registries ccam एकत्र करते, आणि plugins चे absolute पाथ गटाच्या फोल्डरकडे वळवते.
- **Conflict**: दोन्हीकडे असलेली पण मजकूर वेगळा असलेली फाइल. प्रत्येक फाइलसाठी तुम्ही यांपैकी एक निवडता: `keep group`, `use mine`, आणि शिवाय `.json` फाइल्ससाठी `merge JSON` (खोलवर एकत्रीकरण; मूल्ये वेगळी असल्यास गटाचे मूल्य राहते) किंवा `history.jsonl` साठी `merge by line`. व्याख्या वेगळी असलेला MCP सर्व्हरही conflict असतो, आणि त्यासाठी `keep group` किंवा `use mine` हे पर्याय असतात. Enter दाबल्यास यादीतला पहिला पर्याय निवडला जातो; `--yes` नेहमी गटाची प्रत ठेवते.

ही चेकलिस्ट `ccam add` वापरते तशाच प्रकारची आहे. नसलेले आयटम ccam पाथ आणि MCP सर्व्हरची यादी तपासून ओळखते आणि त्यांवर खूण करते.

### MCP साइन-इन्स

OAuth ने साइन इन करणारे MCP सर्व्हर आपले tokens सर्व्हरच्या यादीत नाही, तर लॉगिन फाइलमध्ये, म्हणजे `.credentials.json` मध्ये `mcpOAuth` खाली, ठेवतात. ccam ते कॉपी करत नाही. कॉपी केलेल्या साइन-इनमध्ये मूळ साइन-इनचेच refresh token असते, आणि पहिल्या नूतनीकरणाच्या वेळी सर्व्हर ते token बदलतो. मग ते token असलेले बाकीचे सगळे, मूळ `~/.claude` सुद्धा, त्या सर्व्हरमधून लॉग आउट होतात. म्हणून स्रोत साइन इन असलेला प्रत्येक सर्व्हर कॉपी करताना, `/mcp` ने स्वतः साइन इन करावे लागेल अशी गटातील खाती योजनेतील `sign-ins` ओळ सांगते, आणि सारांशात ही यादी पुन्हा येते. token नसलेली नोंद साइन-इन नसते, म्हणून ती यादीत येत नाही. आधीच स्वतःचे साइन-इन असलेले खाते, आणि गट आपलीच व्याख्या ठेवतो असा सर्व्हर, हेही यादीत येत नाहीत. ccam कोणतीही लॉगिन फाइल लिहीत नाही.

## सुरक्षितता आणि अपवादात्मक स्थिती

- ccam स्रोत फक्त वाचते. त्यातली कोणतीही फाइल ते हलवत, लिंक करत किंवा बदलत नाही, आणि स्रोताचे लॉगिन कधीच लिहीत नाही. macOS वर लॉगिन Keychain मधून वाचले जाऊ शकते; तिथेही हेच लागू आहे.
- गटातील फाइल बदलण्याआधी, मग ती `use mine` मुळे, एकत्रीकरणामुळे किंवा आधीच्या `mcp.json` मध्ये नवे MCP सर्व्हर आल्यामुळे बदलत असो, गटाची प्रत `<group>/.ccam-backup/<time>/` मध्ये सेव्ह होते. प्रत्येक वेळी चालवताना फोल्डरचे नाव वेगळे असते, त्यामुळे एकाच सेकंदात दोनदा चालवले तरी एकमेकांचे बॅकअप पुसले जात नाहीत. सारांशात ccam हा पाथ छापते.
- `--yes` असताना प्रत्येक conflict मध्ये गटाची प्रत राहते, आणि त्याऐवजी स्वतः कसे निवडायचे तेही ccam सांगते: तीच कमांड `--yes` शिवाय चालवा.
- काहीच बदलणार नसेल तर ccam `Nothing to copy.` छापते; प्रत्येक conflict मध्ये गटाची प्रत राहणार असेल तर `Nothing to copy: the group keeps its own copies.`
- कॉपी अर्ध्यावर अयशस्वी झाली तर ccam `The source folder was not changed. Group files replaced so far are saved in` आणि त्यापुढे बॅकअप फोल्डर सांगून थांबते. हीच कमांड पुन्हा चालवल्यास पूर्ण कॉपी न झालेल्या फाइल्स कॉपी होतात.
- अनेक गट MCP शेअर करत असतील तर `ccam doctor`, `ccam ext` आणि `ccam mcp list` सुचवत असलेल्या कमांड्स `ccam migrate --mcp --group <a|b>` अशा असतात.
- स्रोत नसेल तर ccam `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>` असे सांगून थांबते.

## संबंधित

- [खात्यांमधील शेअरिंग](/features/share)
- [तपासणी आणि दुरुस्ती](/features/doctor)
- [एका कॉम्प्युटरवर अनेक Claude Code खाती वापरा](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR समजून घ्या](/guides/claude-config-dir)
