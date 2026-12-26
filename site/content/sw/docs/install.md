---
title: "Sakinisha ccam"
metaTitle: "Sakinisha ccam kwenye Linux, macOS na Windows"
description: "Sakinisha ccam kwenye Linux, macOS au Windows kwa amri moja, Homebrew, .deb au go install, na uisasishe kwa ccam update. Sakinisha Claude Code kwanza."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam huanzisha Claude Code kwa niaba yako, hivyo sakinisha [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) kwanza na uhakikishe kwamba `claude --version` inafanya kazi.

Kwenye Linux au macOS, endesha amri hii kwenye terminal:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

Script hii hupakua toleo linalofaa mfumo wako, hukagua checksum yake ya SHA-256 na huweka `ccam` katika `~/.local/bin`. Humo ndimo ccam pia huunda amri za njia fupi utakazochagua baadaye, kama `ccwork`. Ikiwa folda hiyo haimo kwenye `PATH` yako, script huchapisha mstari unaopaswa kuuongeza kwenye `~/.bashrc` au `~/.zshrc`.

Kwenye Windows, endesha amri hii katika PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

Script hupakua `ccam_windows_<arch>.zip`, hukagua checksum yake ya SHA-256 na huweka `ccam.exe` katika `%USERPROFILE%\.local\bin`, folda ile ile ambamo kisakinishi cha Claude Code huweka `claude.exe`. Ikiwa folda hiyo bado haimo kwenye `PATH` ya mtumiaji (user PATH), script huiongeza na huacha maingizo mengine, kama `%USERPROFILE%\bin`, jinsi yalivyo. Baada ya hapo fungua terminal mpya.

## Mifumo inayoungwa mkono

- Linux kwenye x86-64 na ARM64: Ubuntu, Debian, Fedora, Arch, Alpine na distribution nyingine. Binary ni static na haitegemei kitu kingine chochote.
- macOS kwenye Apple silicon na Intel.
- Windows 10 na 11 kwenye x86-64 na ARM64, katika PowerShell, Windows Terminal au Git Bash:
  - Folda zinazoshirikiwa hufanya kazi bila Developer Mode.
  - Faili zinazoshirikiwa (`settings.json`, `CLAUDE.md`, `history.jsonl`) zinahitaji Developer Mode (Settings > System > For developers), kwa sababu Windows huruhusu viungo vya faili viundwe katika hali hiyo pekee, au na msimamizi (administrator); tazama [kushiriki kwenye Windows](/features/share#on-windows).
  - Bila Developer Mode, `ccam add` ya kwanza huunda kikundi cha `default` kikishiriki seva za MCP na viendelezi pekee, na hukueleza jinsi ya kuongeza vilivyobaki baada ya kuwasha Developer Mode.
- Ndani ya WSL, ccam hufanya kazi kama kwenye mfumo mwingine wowote wa Linux.

## Njia nyingine za kusakinisha

**Homebrew.** Kwenye macOS na Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Njia fupi kama `ccwork` bado huundwa katika `~/.local/bin`, hivyo folda hiyo lazima iwe kwenye `PATH` yako. Huendelea kufanya kazi baada ya `brew upgrade`.

**Kifurushi cha Debian na Ubuntu.** Pakua `ccam_<version>_linux_amd64.deb` kutoka [ukurasa wa matoleo](https://github.com/jhyunwoo/ccam/releases) kisha ukisakinishe:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

Kifurushi husakinisha `/usr/bin/ccam`.

**Kutoka msimbo chanzo.** Ukiwa na Go 1.26 au toleo jipya zaidi:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Ukisakinisha tagi ya toleo (`@latest` au `@vX.Y.Z`), ccam huripoti toleo hilo, na `ccam update` pamoja na pendekezo la sasisho kwenye dashibodi hufanya kazi. Ukijenga kutoka `@main`, au kutoka nakala ya ndani (checkout) yenye commits baada ya tagi, ccam huripoti `dev`, na `ccam update` huikataa isipokuwa utoe `--version`.

**Toleo mahususi.** Weka `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Ukamilishaji wa amri kwenye shell

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

Ukamilishaji hushughulikia kila amri na kila chaguo la `ccam`, pamoja na majina ya akaunti.

## Plugin ya Claude Code

Sakinisha plugin ya ccam ili upate manufaa yote ya ccam: arifa na rekodi ya kikomo pale kikomo cha matumizi kinapofikiwa, `/ccam:switch`, [kubadili akaunti kiotomatiki](/features/auto-switch) na uwezo wa Claude kutumia [`ccam agent`](/features/agent) vyote vinaitegemea plugin hii. Plugin pia huifundisha Claude Code yenyewe kutumia ccam: kuangalia akaunti ipi bado ina nafasi, kuanzisha workers wa `claude -p` sambamba kwenye akaunti tofauti kwa `ccam pick`, na kueleza kwa `ccam ext` kwa nini skill au seva ya MCP haipo. Isakinishe ndani ya Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Plugin huongeza:

- skill inayopendekeza amri zinazoingia kwenye akaunti au zinazohamisha faili, lakini haiziendeshi kamwe;
- amri `/ccam:usage`, `/ccam:ext` na `/ccam:switch`;
- skill `/ccam:agent-driven-development`, inayoendesha kazi za mpango na mapitio yake kupitia [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), ili matumizi ya mpango huo yaangukie kwenye akaunti zako nyingine (ikiwa tayari unayo plugin, [isasishe](/docs/skills#3-update-or-remove));
- hooks mbili ([maelezo zaidi](/features/next#inside-claude-code)). Moja huonyesha arifa kwenye terminal kipindi kinaposimama kwenye kikomo cha matumizi; kwenye Linux na macOS, [`auto_switch`](/features/auto-switch) ikiwa imewashwa, ccam kisha huhamishia kipindi hicho kwenye akaunti nyingine yenye nafasi. Nyingine huiwezesha `/ccam:switch [account]` kukabidhi mazungumzo kwa akaunti nyingine.

Hooks huendesha `ccam`, hivyo ccam lazima iwe kwenye `PATH` ambayo Claude Code inaiona. Inatosha kusakinisha plugin mara moja: akaunti zote zinazoshiriki viendelezi na `settings.json` kupitia kikundi, kama kikundi cha `default` kinavyofanya, huipakia. `ccam ext` huonyesha akaunti zinazoipakia.

[Skills na plugins](/docs/skills) huelezea kila skill na amri: inafanya nini, inafaa lini na cha kumwambia Claude.

## Kidirisha cha agents

Plugin ya `ccam-agents` huongeza kidirisha (pane) kando ya mazungumzo kinachoonyesha nani anayefanya kazi kwa kipindi hiki, kama mti kwa mpangilio ambao uendeshaji ulianza. Mstari wa kwanza ni kipindi kikuu, pamoja na akaunti yake mara [`ccam agent`](/features/agent#watching-agents) inapoitaja, `working` au `idle`, na idadi ya uendeshaji kwa kila hali. Chini yake kuna uendeshaji wa `ccam agent` ulioanzishwa na kipindi hiki na subagents wa Claude Code wenyewe (zana ya Agent), kila mmoja akiwa na hali yake (kizungushio kinapoendeshwa, kisha `✓` imekamilika, `✗` imeshindwa, `■` imesimamishwa), akaunti kwa ccam agent, muda ambao umekuwa ukiendeshwa na kazi yake. Uendeshaji unaoendelea baada ya mwingine, kama akaunti nyingine kwenye kikomo cha matumizi au kupitia `--resume`, hutundikwa chini ya ule unaoufuata. Uendeshaji uliondelea kwenye kikomo huonyesha `↪`, na mwendelezo wake unaitwa `after limit` pamoja na akaunti mpya; uendeshaji wa kuendeleza mazungumzo (resume) huwekewa alama `↻`. Kwenye kidirisha kipana, kila safu pia ina upau wa muda kwenye mhimili unaoshirikiwa. Uendeshaji uliokamilika ukiwa mwingi kuliko safu, ya zamani zaidi hukunjwa kuwa `… <n> earlier finished`. Mstari wa hali (status line) huonyesha `ccam: <n> agent(s) running` wakati wowote uendeshaji wa aina yoyote kati ya hizo mbili unaendelea. Isakinishe ndani ya Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Inahitaji toleo la Claude Code linaloendesha mods (limejaribiwa na 2.1.336) na `ccam` kwenye `PATH`; ukiwa na ccam ya zamani, kidirisha husema `This needs a newer ccam: run ccam update.`, na `ccam` isipokuwepo kwenye `PATH`, husema `ccam was not found on the PATH.` Kidirisha hujifungua chenyewe mara moja tu, uendeshaji wa kwanza wa kipindi hiki wa aina yoyote unapoanza, na tu wakati terminal ina upana wa angalau safu 144. `/ccam-agents` hukifungua kwa upana wowote. Kinaonyesha uendeshaji wa kipindi hiki pekee: agents wa kipindi kilichohamia mchakato mwingine, kama [`auto_switch`](/features/auto-switch) na relay zinavyofanya, hawaonekani, wala teammates au workflow agents. Safu ya subagent wa Claude Code hudumu kwa muda wa mchakato wa Claude Code, hivyo `/clear` huibakiza, na hutoweka Claude Code ikianzishwa upya.

## Kagua usakinishaji

```sh
ccam version
ccam doctor
```

`ccam doctor` hukagua kwamba Claude Code inapatikana, na kwamba kila folda ya akaunti, kila kiungo na taarifa zote za kuingia viko sawa. Kisha endelea na [usanidi wa kwanza](/docs/quick-start).

## Kusasisha

```sh
ccam update --check
ccam update
```

`ccam update --check` hukuambia tu kama kuna toleo jipya zaidi. `ccam update` hupakua toleo la mfumo wako, hulinganisha checksum yake ya SHA-256 na `checksums.txt` ya toleo hilo, kisha hubadilisha faili ya `ccam` kwa hatua moja. Checksum isipolingana, hakuna kinachobadilishwa. Njia fupi kama `ccwork` ni viungo vinavyoelekea ccam, hivyo huendesha toleo jipya papo hapo.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

Dashibodi (`ccam` bila hoja, kwenye terminal) nayo hukagua kama kuna toleo jipya kila inapofunguliwa, na likiwepo hukupendekezea: bonyeza `U` kisha uthibitishe. Hakuna amri nyingine inayokagua masasisho, na ccam haijisasishi kamwe bila kukuuliza. Ili kusakinisha toleo fulani, hata la zamani, tumia `--version`. `ccam --dry-run update` huonyesha kile ambacho kingepakuliwa na kubadilishwa, bila kubadilisha chochote.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Kuendesha script ya usakinishaji tena pia husasisha nakala iliyo katika `~/.local/bin`. Ikiwa ulijenga ccam kwa `go install` kutoka tagi ya toleo, unaweza kuendesha `ccam update`, au kuendesha tena amri ile ile ya `go install`.

**Windows.** `ccam update` hupakua `.zip` ya Windows. Kwenye Windows programu inayoendeshwa haiwezi kubadilishwa, hivyo binary ya zamani hubadilishwa jina kuwa `ccam.exe.old`, na sasisho linalofuata huifuta; kipindi kikiwa bado kinaendeshwa kutoka `ccam.exe.old` ya awali, jina huwa `ccam.exe.old-<time>`. Njia fupi zilizo hard links husasishwa mara baada ya hapo. Kuendesha `install.ps1` tena hufanya vivyo hivyo, hata kipindi cha Claude Code kikiwa bado kinaendeshwa kutoka binary ya zamani, na huchapisha `OK 2 shortcuts now run the new ccam` inaposasisha njia fupi zilizo hard links.

**Homebrew.** `ccam update` huiachia Homebrew kazi ya kusasisha ccam iliyosakinishwa na Homebrew. Isasishe kwa:

```sh
brew upgrade ccam
```

**Kifurushi cha Debian na Ubuntu.** `ccam update` haibadilishi `/usr/bin/ccam` iliyosakinishwa na apt; badala yake huchapisha hatua hizi. Pakua `ccam_<version>_linux_amd64.deb` mpya kutoka [ukurasa wa matoleo](https://github.com/jhyunwoo/ccam/releases) na ukisakinishe juu ya kile cha zamani:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Kuondoa ccam

`ccam uninstall` huondoa ccam na kila kitu ilichounda. Kwanza huorodhesha kitakachoondolewa, kisha huuliza:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` huonyesha orodha hiyo tu, bila kuondoa chochote. Bila chaguo hilo, `ccam uninstall` hufanya haya:

- Kila akaunti huondolewa kama `ccam remove` inavyofanya. Kwa akaunti iliyo katika folda za ccam, ccam hutoka kwanza kwenye akaunti hiyo, kisha huifuta pamoja na folda yake, ikiwemo historia ya mazungumzo na mipangilio.
- Folda ya `~/.claude` [uliyoisajili](/docs/commands) hubaki pale ilipo kwa ajili ya `claude` ya kawaida. Ikiwa iko katika kikundi, hupata tena nakala ya kila kitu ilichoshiriki. Mstari wa hali wa ccam huondolewa katika `settings.json` yake, na mstari wa hali ambao ccam iliufunika, ikiwa ulikuwepo, hurudi mahali pake. Ikiwa ina plugin ya ccam, ccam huchapisha amri ya `/plugin uninstall` unayopaswa kuendesha ndani ya Claude Code.
- Amri za njia fupi, `~/.config/ccam`, `~/.local/share/ccam` (pamoja na folda ya taka ya ccam) na `~/.local/state/ccam` hufutwa, kisha amri ya `ccam` yenyewe.

ccam hukataa kuendelea wakati akaunti yoyote inaendeshwa; kwanza funga vipindi vyake vya Claude Code. `/usr/bin/ccam` iliyosakinishwa na apt hubaki; iondoe baadaye kwa `sudo apt remove ccam`. Iliyosakinishwa na Homebrew pia hubaki: `brew uninstall ccam`. Kwenye Windows programu inayoendeshwa haiwezi kujifuta yenyewe, hivyo `ccam uninstall` humalizia kwa kuchapisha amri ya `Remove-Item` inayofuta `ccam.exe`.
