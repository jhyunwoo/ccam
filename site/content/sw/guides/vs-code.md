---
title: "Akaunti kadhaa za Claude Code katika VS Code"
description: "Ipe kila folda akaunti yake ya Claude katika kiendelezi cha Claude Code cha VS Code: profile moja kwa kila akaunti ya ccam. Kinachofanya kazi na kisichofanya."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

Kiendelezi cha Claude Code cha VS Code hutumia `~/.claude`, hata ccam iwe na akaunti zipi. Ukiwa na profile moja ya VS Code kwa kila akaunti, kila folda hufunguka kwa akaunti yake:

- Madirisha mawili yanaweza kuendesha akaunti mbili kwa wakati mmoja.
- VS Code hukumbuka profile ya folda, hata baada ya kuanzishwa upya.
- Kiendelezi hutumia taarifa za kuingia ambazo ccam tayari inazo. Huhitaji kuingia tena.

Katika terminal iliyo ndani ya VS Code huhitaji lolote kati ya haya: `ccam work` hufanya kazi humo kama katika terminal yoyote.

## Kuweka usanidi

Fanya hivi mara moja kwa kila akaunti. Mfano huu hutumia akaunti ya `work` na folda ya `~/code/company`.

**1. Tafuta folda ya akaunti.** `ccam list --json` huichapisha kama `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Tengeneza profile ya VS Code.** Fungua Command Palette, endesha **Profiles: New Profile…**, ipe jina `work` na unakili kutoka profile ya Default, ili viendelezi na mipangilio yako ije pamoja nayo.

**3. Elekeza profile kwenye akaunti.** Katika dirisha linalotumia profile mpya, endesha **Preferences: Open User Settings (JSON)** na uongeze hii, ukitumia njia ya hatua ya 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Andika njia kamili: kiendelezi hupuuza `~` na njia zisizo kamili (relative paths). Kwenye Windows, andika kila backslash mara mbili: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Fungua folda kwa profile hiyo.**

```sh
code --profile work ~/code/company
```

Unahitaji `--profile` mara ya kwanza tu. Tangu hapo VS Code hufungua folda hiyo kwa profile ya `work`, kwa njia yoyote utakayoifungua.

**5. Kagua akaunti.** Katika paneli ya Claude Code, andika `/` na uchague **Status**. Huonyesha akaunti uliyoingia nayo.

## Kinachofanya kazi humo

| | Katika VS Code |
| --- | --- |
| Taarifa za kuingia | Za akaunti yenyewe, zile zile za `ccam work` |
| Mipangilio inayoshirikiwa, `CLAUDE.md`, skills, plugins na historia ya mazungumzo | Ndiyo, vimeunganishwa kwa viungo katika folda ya akaunti ([kushiriki](/features/share)) |
| Seva za MCP zinazoshirikiwa | Baada tu ya ccam kuzinakili kwenye `.claude.json` ya akaunti, tazama hapa chini |
| Kuhamisha mazungumzo kwenda akaunti nyingine | Hapana. Tangu toleo 2.1.347 kiendelezi [hukataa](https://github.com/anthropics/claude-code/issues/117760) kuendeleza mazungumzo chini ya akaunti nyingine iliyoingia; hutoa nakala |
| `auto_switch`, `relay`, `ccam folder` | Hapana, hufanya kazi ccam inapoanzisha Claude Code |
| [Akaunti za API](/features/api) | Hapana, ccam hupitisha mipangilio yake inapoanzisha Claude Code |

**Seva za MCP.** Kwa kawaida ccam hupitisha seva zinazoshirikiwa inapoanzisha Claude Code, na hapa VS Code ndiyo huianzisha. Weka `mcp_strategy = "sync"` juu kabisa ya `~/.config/ccam/config.toml` na ufunge madirisha ya VS Code na vipindi vya akaunti hiyo, kwa sababu ccam haiandiki kwenye akaunti inayotumika. Kisha endesha `ccam work` mara moja: ccam hunakili seva zinazoshirikiwa kwenye `.claude.json` ya akaunti. Fanya hivyo tena baada ya kubadilisha seva zinazoshirikiwa.

## Mambo ya kuepuka

- **Switch account katika kiendelezi.** Huiingiza folda yenyewe kwenye akaunti nyingine, hivyo `ccam work` pia hutumia akaunti hiyo. Badala yake, fungua folda kwa profile nyingine.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Huonekana kama inafanya kazi. Lakini kila folda utakayofungua baadaye katika VS Code hiyo hiyo hupata akaunti hiyo pia, na baada ya kuanzishwa upya akaunti hiyo haipo tena.
- **`claudeCode.claudeProcessWrapper`.** Ukitumia wrapper, vipindi huanza katika hali ya ruhusa ya chaguo-msingi, na kiendelezi hakiwezi tena kufuta vipindi wala kusoma terminal.
- **`.vscode/settings.json` ya mradi.** VS Code hupuuza `claudeCode.environmentVariables` humo.

Imekaguliwa kwa VS Code 1.151 na kiendelezi cha Claude Code 2.1.358 kwenye macOS.
