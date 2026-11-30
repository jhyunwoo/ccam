---
title: "Claude Code की उपयोग सीमा पूरी होने पर क्या करें"
description: "रीसेट का इंतज़ार करें या वही बातचीत तुरंत दूसरे Claude Code अकाउंट पर जारी रखें। 5 घंटे और साप्ताहिक सीमाएँ कैसे काम करती हैं, क़दम-दर-क़दम।"
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

जब कोई अकाउंट अपनी उपयोग सीमा तक पहुँच जाता है (इसे अक्सर rate limit भी कहते हैं), तो आपके पास दो रास्ते होते हैं: सीमा रीसेट होने तक इंतज़ार करें, या वही बातचीत अभी अपने किसी दूसरे अकाउंट पर जारी रखें। ccam के साथ दूसरे रास्ते के लिए बस एक कमांड चाहिए: `ccam next --auto --continue`।

## Claude Code की कौन-सी सीमाएँ हैं?

Pro और Max प्लान पर Claude Code में [5 घंटे की session सीमा और एक साप्ताहिक सीमा](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan) होती है। दोनों सीमाएँ वेब और ऐप वाले Claude के साथ साझा होती हैं, और हर उपयोग दोनों में एक साथ गिना जाता है। कोई सीमा पूरी हो जाए, तो Claude Code "You've hit your session limit · resets 3:45pm" जैसा [संदेश दिखाता है](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit)। मॉडल बदलने से कोई फ़ायदा नहीं होता, क्योंकि सीमाएँ सभी मॉडल पर लागू होती हैं।

## विकल्प 1: रीसेट का इंतज़ार करें

अगर आपके पास एक ही अकाउंट है, तो इंतज़ार करें। Claude Code के हाल के वर्ज़न [खुले session में ही इंतज़ार करते हैं](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) और सीमा रीसेट होते ही काम अपने-आप आगे बढ़ा देते हैं। Claude Code के अंदर `/usage` दिखाता है कि आपने अपने प्लान की सीमाओं का कितना हिस्सा इस्तेमाल कर लिया है।

## विकल्प 2: अभी दूसरे अकाउंट पर जारी रखें

अगर आपके पास दूसरा अकाउंट है, तो वही बातचीत तुरंत जारी रख सकते हैं। इसके लिए एक बार यह सेटअप करें:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

अब काम करते समय स्टेटस लाइन में अकाउंट और उसका 5 घंटे का उपयोग दिखता रहता है, इसलिए सीमा अचानक सामने नहीं आती।

सीमा पूरी होने पर Claude Code से बाहर निकलें (`/exit`), फिर यह चलाएँ:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

बातचीत को सबसे ज़्यादा गुंजाइश वाले अकाउंट में खोलें:

```sh
ccam next --auto --continue
```

Claude Code `work` अकाउंट से शुरू होता है और मौजूदा फ़ोल्डर की सबसे हाल की बातचीत खोलता है, जिसमें अब तक कही गई हर बात शामिल है। इतिहास साझा हो (ऊपर वाला `ccam group set default --add history`), तो दोनों अकाउंट उसी बातचीत पर काम करते हैं। इसके बिना Claude Code बातचीत को `work` में कॉपी कर देता है, और ccam बताता है कि पहले जवाब को कितने tokens दोबारा पढ़ने होंगे।

Claude Code में [ccam plugin](/docs/install#claude-code-plugin) हो, तो सीमा पर रुकने वाला session एक notification दिखाता है और भरी हुई विंडो दर्ज कर लेता है, ताकि `ccam next --auto` उस अकाउंट को रीसेट से पहले दोबारा न चुने। `/ccam:switch` (या `/ccam:switch work`) बातचीत को `ccam next --continue` के लिए नोट कर लेता है, ताकि ठीक वही बातचीत आगे चले।

**Team और Enterprise सीटें।** अपने-आप होने वाले चुनाव (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, डैशबोर्ड का `n` और, चालू करने के बाद, [`auto_switch`](/features/auto-switch)) एक ही Claude Team या Enterprise संगठन की सीटों के बीच भी स्विच करते हैं, और यह Anthropic की शर्तों का उल्लंघन हो सकता है। इस पर भरोसा करने से पहले [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) पढ़ें और अपने संगठन और Anthropic से पूछ लें।

## क्या ccam अपने-आप अकाउंट स्विच करता है?

सिर्फ़ तब, जब आप इसे चालू करें।

- डिफ़ॉल्ट रूप से आपके काम के दौरान ccam चल नहीं रहा होता: वह Claude Code शुरू करके ख़ुद को उससे बदल देता है, इसलिए स्विच कब करना है, यह आप तय करते हैं। `ccam next --auto` किसी एक Team या Enterprise संगठन के अंदर, या व्यक्तिगत प्लानों के बीच, सबसे ज़्यादा गुंजाइश वाला अकाउंट चुनता है ([ccam कैसे चुनता है](/docs/account-selection#choosing-by-usage))।
- `config.toml` में `relay = true` हो, तो ccam session के साथ-साथ चलता रहता है। तब `/ccam:switch` बातचीत को अपने-आप जारी रखता है, और session के विकल्प, permission mode, effort level और agent भी वही रहते हैं। बातचीत को किसी दूसरे संगठन के अकाउंट पर ले जाने से पहले ccam आपसे पूछता है।
- `auto_switch = true` हो (Linux और macOS; अभी प्रायोगिक), तो स्विच भी ccam ख़ुद करता है: जब Claude Code session को उसकी सीमा पर रोक दे और उसी तरह के किसी दूसरे अकाउंट में गुंजाइश हो, तो ccam session ख़त्म करके बातचीत वहाँ जारी रखता है ([शर्तें और क़ीमत](/features/auto-switch))।

कुछ दूसरे टूल इसकी जगह चलते हुए session का लॉगिन बदल देते हैं; यह फ़र्क़ [ccam और दूसरे अकाउंट स्विचर](/compare/account-switchers) में समझाया गया है।

## ध्यान रखने वाली बातें

- `ccam next --continue` उसी फ़ोल्डर में चलाएँ जिसमें आप काम कर रहे थे, क्योंकि बातचीत हर प्रोजेक्ट फ़ोल्डर के हिसाब से सेव होती है।
- एक ही बातचीत पर एक साथ दो अकाउंट न चलाएँ। ऐसी कोशिश पर ccam चेतावनी देता है।
- इतिहास साझा न हो, तो बातचीत दूसरे अकाउंट में कॉपी हो जाती है और फिर दोनों कॉपियाँ अलग-अलग आगे बढ़ती हैं। `/rewind` जिन checkpoints से कोड वापस लाता है, वे पहले अकाउंट के पास ही रहते हैं।
- नए अकाउंट पर पहला संदेश उसकी सीमा का आम से ज़्यादा हिस्सा ख़र्च कर सकता है, क्योंकि उस अकाउंट ने अभी बातचीत को cache नहीं किया है। `ccam next --continue --brief` पूरी बातचीत की जगह एक छोटे सारांश से शुरुआत करता है।
- इस तरह अकाउंट्स के बीच स्विच करने की अनुमति है या नहीं, यह हर अकाउंट पर लागू शर्तों पर निर्भर करता है।

सारे विकल्पों के लिए [हर अकाउंट का उपयोग](/features/usage) और [सीमा पर काम जारी रखना](/features/next) देखें।
