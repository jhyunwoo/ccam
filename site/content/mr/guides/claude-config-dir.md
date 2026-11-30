---
title: "CLAUDE_CONFIG_DIR समजून घ्या"
description: "Claude Code मध्ये CLAUDE_CONFIG_DIR काय करते, त्या फोल्डरमध्ये काय साठवले जाते, macOS लॉगिन कुठे ठेवते, आणि खात्यांमध्ये कोणत्या फाइल्स शेअर करता येतात."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

`CLAUDE_CONFIG_DIR` Claude Code ला `~/.claude` ऐवजी कोणता फोल्डर वापरायचा ते सांगते. खात्याशी संबंधित सगळे काही तिथेच असते: लॉगिन, सेटिंग्ज, MCP सर्व्हर, plugins आणि संभाषण इतिहास. या variable मध्ये वेगवेगळे फोल्डर दिले की तुम्हाला वेगवेगळी खाती मिळतात.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## CLAUDE_CONFIG_DIR ला अधिकृत पाठिंबा आहे का?

हो. Claude Code आपल्या [environment variables च्या यादीत](https://code.claude.com/docs/en/env-vars) config फोल्डर बदलण्याचा मार्ग म्हणून याचा उल्लेख करते, आणि तो "useful for running multiple accounts side by side" (अनेक खाती एकाच वेळी चालवण्यासाठी उपयोगी) असल्याचे सांगते. Claude Code चे [लॉगिनबद्दलचे मार्गदर्शक](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) अनेक खात्यांनी लॉग इन करण्यासाठी हाच variable वापरते. तो तुमच्या शेलमध्ये किंवा वापरकर्त्याच्या सेटिंग्जमध्ये सेट करता येतो, पण प्रकल्पाच्या सेटिंग्जमध्ये नाही.

## फोल्डरमध्ये काय असते?

Claude Code 2.1.309 सोबत तपासलेली यादी:

| पाथ | काय असते | शेअर करता येते का |
| --- | --- | --- |
| `.credentials.json` | लॉगिन tokens (Linux, Windows), MCP OAuth tokens | नाही |
| `.claude.json` | खात्याची माहिती, user MCP सर्व्हर, प्रत्येक प्रकल्पाची स्थिती | नाही (MCP सर्व्हर वेगळ्या मार्गाने) |
| `settings.json` | परवानग्या, hooks, मॉडेल, स्टेटस लाइन, plugins | हो |
| `CLAUDE.md` | सगळ्या प्रकल्पांना लागू होणाऱ्या सूचना | हो |
| `agents/`, `commands/`, `skills/`, `plugins/` | एक्स्टेंशन्स | हो |
| `projects/` | `.jsonl` फाइल्सच्या रूपातील संभाषणे, प्रत्येक प्रकल्पाची मेमरी | हो |
| `history.jsonl` | prompts चा इतिहास | हो |
| `sessions/`, `shell-snapshots/`, `cache/` आणि इतर | चालू असतानाची स्थिती | नाही |

## लोक कुठे अडखळतात?

**`CLAUDE_CONFIG_DIR` नसेल तर `.claude.json` `~/.claude` च्या आत नसते.** अशा वेळी Claude Code ती फोल्डरच्या शेजारी `~/.claude.json` या नावाने ठेवते. तुम्ही `CLAUDE_CONFIG_DIR=~/.claude` वापरायला सुरुवात केली, तर Claude Code त्याऐवजी `~/.claude/.claude.json` शोधते आणि त्याला तुमचे खाते सापडत नाही. `ccam import` या दोन फाइल्स लिंक करून हे सांभाळते. `CLAUDE_CONFIG_DIR=~/.claude` सह आधी कधी चालवल्यामुळे `~/.claude` मध्ये आधीच स्वतःची `.claude.json` असेल, तर ccam दोन्ही फाइल्स तशाच ठेवते आणि तसे सांगते, कारण त्यातली कोणती बरोबर हे फक्त तुम्हालाच माहीत असते.

**macOS वर लॉगिन फोल्डरमध्ये नसून Keychain मध्ये असते.** Claude Code ते `Claude Code-credentials` या नावाने साठवते. `CLAUDE_CONFIG_DIR` सेट असेल तर या नावाच्या शेवटी `-` आणि फोल्डरच्या पाथच्या SHA-256 चे पहिले 8 hex अंकही जोडले जातात. Keychain आयटमचे account नाव `$USER` असते. त्यामुळे प्रत्येक फोल्डरला स्वतंत्र Keychain नोंद मिळते, आणि फोल्डर हलवला किंवा त्याचे नाव बदलले की त्याचे लॉगिन हरवते; म्हणूनच macOS वर `ccam rename` फोल्डरचे नाव बदलत नाही. Keychain ने लिहू दिले नाही, तर Claude Code त्याऐवजी फोल्डरमधील `.credentials.json` वापरते, असे [त्याच्या दस्तऐवजात](https://code.claude.com/docs/en/authentication#credential-management) सांगितले आहे.

**प्रत्येक साइन-इन फोल्डरमध्ये नसते.** API key शिवायचे Claude Console साइन-इन फोल्डरच्या बाहेर साठवले जाते, त्यामुळे वेगवेगळे फोल्डर अशी दोन साइन-इन वेगळी ठेवू शकत नाहीत. claude.ai लॉगिन आणि API keys मात्र प्रत्येक फोल्डरमध्ये वेगळे राहतात.

## Windows वर फोल्डर कुठे असतो?

डीफॉल्टनुसार तो `%USERPROFILE%\.claude` असतो. लॉगिन त्याच्या आतल्या `.credentials.json` मध्ये असते. Claude Code ला Windows Credential Manager वापरायला सांगितले असेल, तर लॉगिन तिथे असते, आणि macOS प्रमाणेच त्याचे नाव फोल्डरच्या पाथवरून बनवलेले असते. Linux आणि macOS प्रमाणेच, प्रत्येक जास्तीच्या खात्यासाठी `CLAUDE_CONFIG_DIR` वेगळ्या फोल्डरवर सेट करा.

## फोल्डर फाइल्स शेअर करू शकतात का?

हो, symbolic link चालतात: Claude Code लिंक केलेल्या `settings.json` मधून किंवा `projects/` फोल्डरमधून नेहमीसारखे वाचते-लिहिते, आणि लिंक तशीच ठेवते. MCP सर्व्हर याला अपवाद आहेत, कारण ते लॉगिनसोबत `.claude.json` मध्ये असतात; ते त्याऐवजी `--mcp-config` ने द्या.

ccam नेमके याच नियमांवर उभे आहे. ते फोल्डर कसे लिंक करते ते [शेअरिंग](/features/share) मध्ये, आणि संपूर्ण चित्र [अनेक खात्यांच्या मार्गदर्शकात](/guides/multiple-claude-code-accounts) पाहा.
