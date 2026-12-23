---
title: "தானியங்கிக் கணக்கு மாற்றம்"
description: "auto_switch இயக்கத்தில் இருந்தால், பயன்பாட்டு வரம்பில் நின்ற Claude Code அமர்வை இடம் மீதமுள்ள உங்கள் வேறொரு கணக்குக்கு ccam நகர்த்தி, அங்கே உரையாடலைத் தொடரும்."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

`auto_switch = true` என்று அமைத்தால் (Linux, macOS), Claude Code ஓர் அமர்வைப் பயன்பாட்டு வரம்பில் நிறுத்தும்போது ccam அதைத் தானாகவே வேறொரு கணக்குக்கு நகர்த்தும்; நீங்கள் எந்தக் கட்டளையும் தராமலே உரையாடல் அங்கே தொடரும். இயல்பாக இது முடக்கப்பட்டிருக்கும்; இன்னும் சோதனை நிலையில்தான் உள்ளது. இயக்கத்தில் வைத்தால், உங்கள் திட்டத்தின் விதிமுறைகளை மீற நேரலாம் ([கீழே](#anthropic-s-terms)). முடக்கியே வைத்திருந்தால், `ccam next --continue` அல்லது `/ccam:switch` கொண்டு நீங்களே கணக்கு மாறலாம் ([வரம்பை எட்டியதும் தொடர்தல்](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Team, Enterprise இருக்கைகள்.** இந்த இருக்கைகளில் `auto_switch` உங்கள் வேலையை அதே நிறுவனத்தின் வேறோர் இருக்கைக்கு நகர்த்தும். இது Anthropic-இன் விதிமுறைகளை மீறக்கூடும். இதை நம்பியிருக்கும் முன், [கேள்வி பதில்](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) பக்கத்தைப் படித்து, உங்கள் நிறுவனத்திடமும் Anthropic-இடமும் கேட்டு உறுதிசெய்யுங்கள்.

## இயக்கத்தில் வைத்தல்

1. ஒவ்வொரு கணக்கிலும் [ccam plugin](/docs/install#claude-code-plugin)-ஐ இயக்கத்தில் வையுங்கள். Claude Code 2.1.214 அல்லது அதற்குப் பிந்தைய பதிப்பைப் பயன்படுத்துங்கள்; இந்தப் பதிப்பிலிருந்துதான் Claude Code தன் process ID-ஐ plugin-இன் hook-க்கு அனுப்புகிறது (`CLAUDE_PID`).
2. [டாஷ்போர்டில்](/features/dashboard) Settings தாவலைத் திறந்து, `auto_switch`-ஐத் தேர்ந்தெடுத்து, `Enter` அழுத்தி உறுதிசெய்யுங்கள்; அல்லது நீங்களே `config.toml`-இன் மேற்பகுதியில், முதல் `[[group]]`, `[[profile]]` அல்லது `[[folder]]`-க்கு மேலே இந்த அமைப்பைச் சேருங்கள்:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. புதிய அமர்வுகளை ccam வழியாகத் தொடங்குங்கள்: `ccam <name>`, குறுக்குவழி அல்லது டாஷ்போர்டு. `auto_switch`, [relay](/features/next#relay)-ஐயும் இயக்கத்தில் வைக்கும். அதனால் ccam தன்னை Claude Code-ஆல் மாற்றிக்கொள்ளாமல், ஒவ்வோர் interactive அமர்வுடனும் சேர்ந்து இயங்கிக்கொண்டிருக்கும். இதற்கு ஒவ்வொரு அமர்வுக்கும் காத்திருக்கும் ஒரு ccam process தேவை.
4. `ccam doctor`-ஐ இயக்குங்கள். `auto_switch` இயக்கத்தில் இருக்கும்போது, ccam plugin இல்லாத கணக்குகள் பற்றியும் 2.1.214-ஐவிடப் பழைய Claude Code பதிப்புகள் பற்றியும் எச்சரிக்கும்; இருக்கைகளுக்கு Anthropic-இன் இருக்கை விதியை நினைவூட்டும் ([சரிபார்ப்புகள்](/features/doctor)).

Windows-இல் ccam இந்த அமைப்பைக் கண்டுகொள்ளாது; `ccam doctor` அதைச் சொல்லும். ஆனாலும் அங்கே `relay = true` இருந்தால், `/ccam:switch`-க்குப் பிறகு `/exit` தட்டச்சு செய்து உரையாடலை வேறொரு கணக்குக்கு நகர்த்தலாம்.

## வரம்பு வந்தால் என்ன நடக்கும்

1. Claude Code ஒரு turn-ஐப் பயன்பாட்டு வரம்பில் நிறுத்தும். plugin-இன் hook இடம் உள்ள வேறொரு கணக்கைத் தேர்ந்தெடுத்து, Claude Code-ஐ முடித்து வைக்கும்.
2. அமர்வுடன் சேர்ந்து இயங்கும் ccam, அறிவிப்புகளை ஆதரிக்கும் டெர்மினல்களில் desktop அறிவிப்பைக் காட்டும், எடுத்துக்காட்டாக `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. மேலே உள்ள எடுத்துக்காட்டின் முதல் வரியை அச்சிட்டு, தேர்ந்தெடுத்த கணக்கில் அந்த அமர்வுக்காக ccam `ccam next --continue`-ஐ இயக்கும். அந்தக் கட்டளை மற்ற இரண்டு வரிகளையும் அச்சிட்டு, relay செய்வது போலவே அமர்வின் options, permission mode, effort நிலை, agent ஆகியவற்றுடன் Claude Code-ஐத் தொடங்கும்.
4. புதிய அமர்வு ஒரு நிலையான செய்தியுடன் தொடங்கும். நகர்வு உங்கள் சார்பில் அனுப்பும் ஒரே செய்தி இதுதான் (`/ccam:switch`-க்குப் பிறகு நடக்கும் நகர்வு எதையும் அனுப்பாது):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

subagents, workflows, பின்னணிக் கட்டளைகள் எல்லாம் பழைய அமர்வுடன் நின்றுவிடுவதால், வரம்பை எட்டியது ஒரு subagent என்றால், அதற்குப் பதிலாக இந்தச் செய்தி வரும்:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

புதிய கணக்கும் வரம்பை எட்டினால், அங்கேயும் இதுவே நடக்கும். மீட்டமைப்புக்கு முன் ஒரு கணக்குக்கு இந்தச் சங்கிலி திரும்பிச் செல்வதை வரம்புப் பதிவுகள் தடுக்கும்; அதனால் எல்லாக் கணக்குகளும் நிரம்பியிருந்தால், அமர்வு கடைசிக் கணக்கிலேயே இருக்கும்.

தொடங்கிவிட்ட நகர்வை நிறுத்த, Claude Code மூடிக்கொண்டிருக்கும்போதே Ctrl+C அழுத்துங்கள்: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## ccam எப்போது அமர்வை நகர்த்தும்

இவை அனைத்தும் பொருந்தினால் மட்டுமே ccam ஓர் அமர்வை நகர்த்தும்:

1. ccam அந்த அமர்வை [`--no-auto-switch`](#keep-one-session-on-its-account) இல்லாமல் ஒரு டெர்மினலில் தொடங்கி, அதனுடன் சேர்ந்து இயங்கிக்கொண்டிருக்க வேண்டும். `auto_switch`-ஐ இயக்கத்தில் வைத்த பிறகு நீங்கள் தொடங்கும் interactive அமர்வுகளுக்கு இது பொருந்தும். அதற்கு முன்போ, பழைய ccam-இன் கீழோ தொடங்கிய அமர்வுக்கு வரும் அறிவிப்பு ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` என்று முடியும். கவனிப்பின்றி இயங்கும் அமர்வுகளையும் (`-p` இயக்கங்கள், பின்னணி அமர்வுகள்), `claude remote-control`-ஐயும், ccam இல்லாமல் தொடங்கிய Claude Code-ஐயும் ccam ஒருபோதும் நகர்த்தாது.
2. கணக்கில் ccam plugin இயக்கத்தில் இருக்க வேண்டும்; அதன் Claude Code பதிப்பு 2.1.214 அல்லது அதற்குப் பிந்தையதாக இருக்க வேண்டும்.
3. அந்தக் கணக்கின் 5 மணி நேர, வாராந்திர, Opus, Sonnet அல்லது Fable வரம்பால் மறுக்கப்பட்ட கோரிக்கையை, வரம்பு மீட்டமைக்கப்படும் நேரத்துடன் Claude Code உரையாடலில் எழுதியிருக்க வேண்டும்.
   - ஒரு Fable model தன் வாராந்திர ஒதுக்கீட்டைத் தீர்த்துவிட்டால், Claude Code `You've hit your Fable limit` அல்லது `You're out of usage credits` என்று சொல்லும்; மறுக்கப்பட்ட கோரிக்கை Fable வாரத்தைக் குறிப்பிடும். இதுதான் Fable வரம்பு. அடுத்த கணக்கிலும் அதன் சொந்த Fable வாரத்தில் இடம் இருக்க வேண்டும்.
   - செலவு வரம்பு, வேறு எந்தக் கோரிக்கையிலாவது பயன்பாட்டு credits தீர்ந்துபோவது, நிறுவனம் விதித்த நிறுத்தம், சர்வர் throttle, API key-இன் rate limit ஆகியவற்றால் அமர்வு ஒருபோதும் நகராது.
   - முதன்மை உரையாடல் வெறுமனே காத்திருக்கும்போதுகூட, subagent அல்லது workflow agent எட்டிய வரம்பும் இதில் அடங்கும். அது வாராந்திர Opus, Sonnet அல்லது Fable வரம்பு என்றால், உரையாடலே அந்த model-இல் இயங்கினால் மட்டுமே அமர்வு நகரும்.
4. கணக்கின் திட்டம் ccam-க்குத் தெரிந்திருக்க வேண்டும்: அதன் `.claude.json`-இலிருந்தோ, `ccam login` பதிவுசெய்ததிலிருந்தோ. தெரியாவிட்டால், அறிவிப்பு `ccam does not know personal's plan, so auto_switch leaves this session.` என்று முடியும்.
5. அமர்வு Remote Control-உடன் இணைந்திருக்கக் கூடாது. வேறொரு கணக்கில் தொடர்ந்தால், நீங்கள் அதைக் கட்டுப்படுத்தும் app-உடன் அது மீண்டும் இணையாது. அதனால் அமர்வு இருந்த கணக்கிலேயே இருக்கும்; அறிவிப்பும் அதைச் சொல்லும்.
6. வரம்பு மீட்டமைக்கப்பட இன்னும் 15 நிமிடங்களுக்கு மேல் இருக்க வேண்டும். காத்திருப்பு அதைவிடக் குறைவு என்றால், ccam அமர்வை Claude Code-இடமே விட்டுவிடும்: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. வரம்புக்குப் பிறகு நீங்கள் எந்த prompt-ஐயும் தட்டச்சு செய்திருக்கக் கூடாது.
8. வேறொரு கணக்கில் இடம் இருக்க வேண்டும் ([கீழே](#which-account-it-moves-to)).

## எந்தக் கணக்குக்கு நகர்த்தும்

நீங்கள் விட்டுச் செல்லும் கணக்கின் அதே வகைக் கணக்குகளுக்குள், [`ccam next --auto`](/docs/account-selection#choosing-by-usage) செய்வது போலவே `auto_max_usage`, `auto_strategy`, உரையாடலின் model ஆகியவற்றைக் கொண்டு ccam தேர்ந்தெடுக்கும். அதே வகை என்றால்: அதே Team அல்லது Enterprise நிறுவனத்தின் வேறோர் இருக்கை, அல்லது வேறொரு தனிப்பட்ட திட்டம் (Pro அல்லது Max). `cross_org`-உம் `--cross-org`-உம் இங்கே பொருந்தாது. அதோடு, அந்தக் கணக்கு Claude Code புதுப்பிக்கக்கூடிய உள்நுழைவுடன் உள்நுழைந்திருக்க வேண்டும்; அதன் திட்டம் ccam-க்குத் தெரிந்திருக்க வேண்டும்; பயன்பாட்டு credits முடக்கப்பட்டிருக்க வேண்டும்; Claude Code-இல் இந்தக் கோப்புறைக்கு நம்பிக்கை அளித்திருக்க வேண்டும்; உரையாடல் ஓர் agent ஆக இயங்கினால், அந்த agent-ஐப் பகிர வேண்டும். எல்லா நிபந்தனைகளையும் [ccam கணக்கை எப்படித் தேர்ந்தெடுக்கிறது](/docs/account-selection#when-auto-switch-chooses) பக்கத்தில் பார்க்கலாம்.

[வரம்புப் பதிவு](/features/usage#the-limit-record) உள்ள கால அளவை ccam நிரம்பியதாகவே கருதும். கடந்த 2 நிமிடங்களில் வேறோர் அமர்வு நகர்ந்து சென்ற கணக்கு மற்றவற்றுக்குப் பின்னால் வரும்.

## எதுவும் நகராதபோது

வேறு எந்தக் கணக்கிலும் இடம் இல்லாவிட்டால், எதுவும் நகராது. Claude Code வழக்கம்போலவே வரம்பைக் கையாளும்: அமர்விலேயே காத்திருக்கும், அல்லது தன் தேர்வுகளைக் காட்டும். எந்தக் கணக்கில் முதலில் இடம் கிடைக்கும் என்று அறிவிப்பு சொல்லும், எடுத்துக்காட்டாக `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` இருக்கைகளுக்கு `None of your other accounts in Acme has room now` என்று சொல்லும்.

மேலே சொன்ன கடைசி நிபந்தனைகள் இடம் உள்ள எல்லாக் கணக்குகளையும் விலக்கிவிட்டால், அறிவிப்பு அந்தக் கணக்கையும் காரணத்தையும் சொல்லும்:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

உரையாடல் ஓர் agent ஆக இயங்குகிறது என்பதை hook `agent` அமைப்பிலிருந்து அறியும்; அல்லது, Claude Code அவ்வப்போதும் அமர்வு முடியும்போதும் உரையாடலில் எழுதும், agent-இன் பெயரைக் குறிப்பிடும் வரியிலிருந்து அறியும். இதுவரை அமர்வின் `--agent` மட்டுமே அதைக் குறிப்பிட்டிருந்து, தேர்ந்தெடுத்த கணக்கு agents-ஐப் பகிராவிட்டால், `ccam next --continue` எதையும் தொடங்காமல் குறிப்பை வைத்திருக்கும். அப்போது இரண்டாவது desktop அறிவிப்பு இப்படிச் சொல்லும்: ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` standard error-இல் வரும் பிழைச் செய்தி இதையும் சேர்க்கும்: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## ஓர் அமர்வை அதன் கணக்கிலேயே வைத்திருத்தல்

அமர்வை நகர்த்தும்போது Claude Code மீண்டும் தொடங்கும்; அந்த நேரத்தில் இயங்கும் agents, workflows நின்றுவிடும். ஒரு நீண்ட பாதுகாப்பு ஆய்வு (security scan) போல, ஒரே கணக்கில் ஒரே அமர்வில் இருந்தாக வேண்டிய பணிக்கு, அமர்வை `--no-auto-switch`-உடன் தொடங்குங்கள்:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

இந்த option கணக்குப் பெயருக்கு முன் வர வேண்டும்; அதனால் `ccwork` போன்ற குறுக்குவழியால் அதை ஏற்க முடியாது. அதற்குப் பதிலாக `ccam --no-auto-switch work`-ஐப் பயன்படுத்துங்கள். அது அந்த அமர்வுக்கு மட்டுமே பொருந்தும்: மற்ற அமர்வுகளுக்கு `auto_switch` இயக்கத்திலேயே இருக்கும். ஏற்கெனவே இயங்கிக்கொண்டிருக்கும் அமர்வில் இதைச் சேர்க்க முடியாது: `/exit` தட்டச்சு செய்து, பிறகு இரண்டாவது கட்டளையால் உரையாடலைத் தொடருங்கள்.

பயன்பாட்டு வரம்பு வந்தால் அமர்வு இருக்கும் இடத்திலேயே இருக்கும்; அறிவிப்பும் அதைச் சொல்லும்: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` அதன் பிறகு Claude Code-ஏ வரம்பைக் கையாளும்; 2.1.234 பதிப்பு முதல் அது அமர்விலேயே காத்திருந்து 5 மணி நேர மீட்டமைப்புக்குப் பிறகு தொடரும். ஆனால் அமர்வு Remote Control-உடன் இணைந்திருந்தால் அப்படித் தொடராது: அப்போது மீட்டமைப்புக்குப் பிறகு ஒரு prompt அனுப்புங்கள். ccam வழக்கம்போல வரம்பைப் பதிவுசெய்யும்; அதனால் அதுவரை தானியங்கித் தேர்வுகள் இந்தக் கணக்கைத் தவிர்க்கும்.

`/ccam:switch` அல்லது `ccam next --continue` கொண்டு உரையாடலை நீங்களே இன்னும் நகர்த்தலாம். `/ccam:switch`-க்குப் பிறகு relay புதிய கணக்கிலும் அமர்வை `--no-auto-switch`-உடன் தொடங்கும்; `ccam next --continue` அது இல்லாமல் தொடங்கும். `--no-auto-switch`-உம் `--fallback`-உம் ஒன்றாக வேலை செய்யாது.

## ஒரு நகர்வுக்குக் கொடுக்கும் விலை

- Claude Code மீண்டும் தொடங்கும்; அதற்குச் சில வினாடிகள் ஆகும்.
- Claude தொடங்கிய பின்னணி shells, dev servers, agents எல்லாம் பழைய அமர்வுடன் நின்றுவிடும்.
- [`ccam next --continue`](/features/next#continue) போலவே, புதிய கணக்கு தன் முதல் பதிலின்போது முழு உரையாடலையும் மீண்டும் படிக்கும்; உரையாடல் எவ்வளவு பெரியது என்று ccam சொல்லும். நகர்வு ஒருபோதும் [`--brief`](/features/next#brief)-ஐப் பயன்படுத்தாது.

## இது ஒருபோதும் செய்யாதவை

Claude Code வரம்பைத் தெரிவிக்கும் முன் `auto_switch` ஒருபோதும் கணக்கை மாற்றாது. பின்னணியில் உங்கள் பயன்பாட்டைக் கண்காணிக்காது. எந்த உள்நுழைவையும் நகலெடுக்காது, புதுப்பிக்காது, வேறு கணக்குக்குக் கைமாற்றாது.

## Anthropic-இன் விதிமுறைகள்

Team, Enterprise இருக்கைகளில் `auto_switch` உங்கள் வேலையை அதே நிறுவனத்தின் வேறோர் இருக்கைக்கு நகர்த்தும். Anthropic-இன் உதவி மையம் இப்படிச் சொல்கிறது: "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (Team திட்டத்தின் ஒவ்வோர் இருக்கையும் பெயர் குறிப்பிட்ட ஒருவருக்கு ஒதுக்கப்படும்; அவர் மட்டுமே அதைப் பயன்படுத்தலாம்), "Users can't route their work through another user's account to use that user's remaining usage" (இன்னொரு பயனரின் மீதமுள்ள பயன்பாட்டைச் செலவிட, பயனர்கள் தங்கள் வேலையை அவருடைய கணக்கு வழியாக அனுப்பக் கூடாது) ([Team திட்டங்கள்](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); [Enterprise திட்டங்களுக்கும்](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0) இதுவே பொருந்தும்).

தனிப்பட்ட திட்டங்களில் (Pro, Max), வரம்பு வந்தால் உங்கள் சொந்தக் கணக்குகள் ஒன்றின் வேலையை மற்றொன்று தானாக எடுத்துக்கொள்ளலாமா என்று Anthropic-இன் விதிமுறைகள் சொல்லவில்லை. Anthropic வெளிப்படையாக அனுமதிக்காதவரை, "through automated or non-human means, whether through a bot, script, or otherwise" (bot, ஸ்கிரிப்ட் என எதன் மூலமாக இருந்தாலும், தானியங்கி அல்லது மனிதரல்லாத வழிகளில்) சேவைகளை அணுகுவதை [நுகர்வோர் விதிமுறைகள்](https://www.anthropic.com/legal/consumer-terms) (Consumer Terms) தடைசெய்கின்றன; ஒரு நகர்வு, மேலே உள்ள நிலையான செய்திகளில் ஒன்றை உங்கள் சார்பில் அனுப்புகிறது. 2026 நவம்பர் 12 முதல் நடைமுறையில் உள்ள [பயன்பாட்டுக் கொள்கை](https://www.anthropic.com/legal/aup) (Usage Policy), தான் தடைசெய்பவற்றில் "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (எங்கள் தயாரிப்புகளில் அமைத்துள்ள திறன்கள், கட்டுப்பாடுகள், பாதுகாப்பு வரம்புகளை வேண்டுமென்றே தவிர்ப்பது அல்லது அவற்றில் குறுக்கிடுவது) என்பதையும் பட்டியலிடுகிறது.

`auto_switch` இந்த விதிமுறைகளுக்கு இணங்குகிறது என்று ccam கூறவில்லை. இதை இயக்கத்தில் வைப்பதா என்பது உங்கள் முடிவு; அதன் இடரும் உங்களுடையதே. விதிமுறைகள் மீறப்பட்டதாக Anthropic கருதினால், ஒரு கணக்கையோ, ஒரு Team அல்லது Enterprise நிறுவனத்தின் அணுகலையோ இடைநிறுத்தலாம்.

## தொடர்புடைய பக்கங்கள்

- [வரம்பை எட்டியதும் தொடர்தல்](/features/next)
- [ccam கணக்கை எப்படித் தேர்ந்தெடுக்கிறது](/docs/account-selection)
- [எல்லாக் கணக்குகளின் பயன்பாடு](/features/usage)
- [சரிபார்த்தலும் சரிசெய்தலும்](/features/doctor)
