---
title: "Asusan Claude Code da yawa a VS Code"
description: "Ba kowace folda asusun Claude nata a extension na Claude Code na VS Code, da profile ɗaya ga kowane asusun ccam. Abin da ke aiki a can da abin da ba ya aiki."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

Extension na Claude Code na VS Code yana amfani da `~/.claude`, ko waɗanne asusai ccam yake da su. Idan ka yi profile na VS Code ɗaya ga kowane asusu, kowace folda tana buɗewa da asusunta:

- Tagogi biyu suna iya aiki da asusai biyu a lokaci guda.
- VS Code yana tuna profile na folda, har bayan an sake farawa.
- Extension ɗin yana amfani da shigar da ccam yake da ita tuni. Ba sai ka sake shiga ba.

A terminal da ke cikin VS Code ba ka buƙatar komai daga cikin wannan: `ccam work` yana aiki a can kamar a kowane terminal.

## Saitawa

Ka yi wannan sau ɗaya ga kowane asusu. Misalin yana amfani da asusun `work` da foldar `~/code/company`.

**1. Nemo foldar asusun.** `ccam list --json` yana buga ta a matsayin `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Ƙirƙiri profile na VS Code.** Buɗe Command Palette, ka gudanar da **Profiles: New Profile…**, ka sa masa suna `work`, sannan ka kwafa daga profile na Default, don extensions da saitunanka su zo tare da shi.

**3. Nuna wa profile ɗin asusun.** A tagar da ke amfani da sabon profile ɗin, ka gudanar da **Preferences: Open User Settings (JSON)**, sannan ka ƙara wannan, da hanyar da ka samu a mataki na 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Ka rubuta cikakkiyar hanya: extension ɗin yana watsi da `~` da hanyoyin da ba cikakku ba (relative paths). A Windows, ka ninka kowane backslash: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Buɗe foldar da profile ɗin.**

```sh
code --profile work ~/code/company
```

Sau na farko ne kaɗai kake buƙatar `--profile`. Daga nan VS Code yana buɗe wannan foldar da profile na `work`, ta kowace hanya ka buɗe ta.

**5. Duba asusun.** A panel na Claude Code, ka rubuta `/` sannan ka zaɓi **Status**. Yana nuna asusun da ka shiga da shi.

## Abin da ke aiki a can

| | A VS Code |
| --- | --- |
| Shiga | Ta asusun kansa, ita ce ta `ccam work` |
| Saitunan da aka raba, `CLAUDE.md`, skills, plugins da tarihin tattaunawa | I, akwai mahaɗansu a foldar asusun ([rabawa](/features/share)) |
| Sabobin MCP da aka raba | Sai bayan ccam ya kwafe su zuwa `.claude.json` na asusun, duba ƙasa |
| Mayar da tattaunawa zuwa wani asusu | A'a. Tun daga siga 2.1.347 extension ɗin [yana ƙin](https://github.com/anthropics/claude-code/issues/117760) ci gaba da tattaunawa a ƙarƙashin wata shiga dabam; yana ba da kwafi |
| `auto_switch`, `relay`, `ccam folder` | A'a, suna aiki ne idan ccam ne ya fara Claude Code |
| [Asusan API](/features/api) | A'a, ccam yana miƙa saitunansu ne idan shi ya fara Claude Code |

**Sabobin MCP.** Yawanci ccam yana miƙa sabobin da aka raba lokacin da yake fara Claude Code, amma a nan VS Code ne ke fara shi. Ka sa `mcp_strategy = "sync"` a saman `~/.config/ccam/config.toml`, sannan ka rufe tagogin VS Code da zaman wannan asusun, domin ccam ba ya rubutu a asusun da ake amfani da shi. Sannan ka gudanar da `ccam work` sau ɗaya: ccam yana kwafar sabobin da aka raba zuwa `.claude.json` na asusun. Ka sake yin haka bayan ka canza sabobin da aka raba.

## Abin da za a guje wa

- **Switch account a extension ɗin.** Yana shigar da foldar kanta cikin wani asusu, don haka `ccam work` ma yana amfani da wancan asusun. Maimakon haka, ka buɗe folda da wani profile.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Yana kama da yana aiki. Amma kowace folda da ka buɗe daga baya a wannan VS Code ɗin ita ma tana samun wannan asusun, kuma bayan an sake farawa asusun ya ɓace.
- **`claudeCode.claudeProcessWrapper`.** Da wrapper, zaman yana farawa a yanayin izini na tsoho, kuma extension ɗin ba ya iya goge zama ko karanta terminal.
- **`.vscode/settings.json` na aikin (project).** VS Code yana watsi da `claudeCode.environmentVariables` a can.

An gwada da VS Code 1.151 da extension na Claude Code 2.1.358 a macOS.
