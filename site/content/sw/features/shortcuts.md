---
title: "Amri za njia fupi"
description: "Ipe akaunti amri yake yenyewe, kama ccwork, kwa ccam shortcut, na uunde upya viungo vilivyo katika ~/.local/bin kwa ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Njia fupi ni amri unayoipa jina mwenyewe, inayoanzisha Claude Code kama akaunti moja: `ccwork --resume` hufanya kile ambacho `ccam work --resume` hufanya. Ni kiungo kinachoelekea ccam ndani ya `~/.local/bin`, kwa hiyo unaweza kuitumia katika bash, zsh, script na kitu kingine chochote kinachoendesha programu kutoka `PATH`. Njia fupi ni za hiari; ziunde kwa akaunti unazoanzisha mara kwa mara.

## Jinsi ya kutumia

### Kuunda njia fupi

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` huunda amri `ccwork`, inayoanzisha Claude Code kama `work`; `ccam shortcut 2 ccside` hufanya vivyo hivyo kwa akaunti yenye namba 2. Unapoongeza akaunti, `--shortcut` huunda njia fupi yake katika hatua hiyo hiyo:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Akaunti inaweza kuwa na njia fupi moja tu, inayohifadhiwa kama `shortcut` katika `~/.config/ccam/config.toml`. Msaidizi wa usanidi (wizard) wa `ccam add` huuliza `Create a shortcut command for <name>? [y/N]` kisha `Shortcut name [cc<name>]:`. Nje ya msaidizi huo, `ccam add` huunda njia fupi ikiwa tu umetoa `--shortcut`. `ccam list` huonyesha njia fupi ya kila akaunti, au `-`.

Kanuni za majina, zinazokaguliwa kwa mpangilio huu:

- herufi 1 hadi 64 kati ya `a-z`, `0-9`, `.`, `-` na `_`, zikianza kwa herufi au tarakimu;
- si `ccam`, `claude` wala amri ya ccam kama `run` au `usage`;
- si njia fupi ya akaunti nyingine;
- si faili iliyopo tayari katika `~/.local/bin`, isipokuwa ikiwa ni kiungo ambacho ccam iliunda (kwa mfano njia fupi ya akaunti hii yenyewe);
- si jina la programu nyingine inayoweza kuendeshwa iliyo kwenye `PATH` yako.

`config.toml` hukaguliwa kwa kanuni hizo hizo inapopakiwa. Ukihariri njia fupi kwa mkono na ikavunja muundo wa jina, ikawa `claude` au `ccam`, au ikatumiwa na akaunti mbili, kila amri hushindwa kwa ujumbe unaotaja akaunti hiyo hadi uirekebishe.

Kwa `--dry-run`, `ccam shortcut` hukagua jina na huchapisha `Would set the shortcut of work to ccwork.` bila kuhifadhi chochote wala kuunda kiungo.

### Kuonyesha, kubadilisha jina na kuondoa njia fupi

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

`ccam shortcut work` bila amri huonyesha njia fupi ya akaunti. Ukitoa amri mpya, njia fupi hubadilishwa jina: ccam hufuta kiungo cha zamani na huunda kipya. `--remove` hufuta njia fupi na kiungo chake. Kwa `--dry-run`, uondoaji huchapisha `Would remove ccwork, the shortcut of work.` na haubadilishi chochote.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Ukitoa amri pamoja na `--remove`, ccam husimama kwa `give a command or --remove, not both`. Kuweka jina ambalo akaunti tayari inalo huchapisha `work: ccwork (unchanged)` na huunda upya kiungo chake ikiwa hakipo.

### Kutumia njia fupi

```sh
ccwork -p "summarise" --output-format json
```

Njia fupi hupitisha kila hoja kwa Claude Code, kama `ccam <name>` inavyofanya kwa hoja zilizo baada ya jina. Hii inajumuisha `--dry-run` na `--help`: ili kuona uanzishaji kabla haujafanyika, tumia `ccam --dry-run work`.

### Kuunda viungo upya

```sh
ccam shims install
```

`ccam shims install` huunda kila kiungo cha njia fupi kinachokosekana na huelekeza vilivyopitwa na wakati kwenye binary ya ccam iliyotumika kuiendesha, kwa mfano baada ya kuhamisha ccam. Faili inayozuia njia fupi moja haizuii nyingine. Amri hii haipokei hoja na hukataa `--dry-run` kwa `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Jinsi inavyofanya kazi

Kabla ya kuhifadhi jina la njia fupi, ccam hulikagua katika folda ya bin na katika kila folda nyingine iliyo kwenye `PATH`:

<!-- motion:shortcuts-check -->

Jina hupitia ukaguzi mmoja baada ya mwingine, kwa mpangilio. Kando ya kila ukaguzi kuna jina ambalo ukaguzi huo hulikataa: `Work` halilingani na muundo, `run` ni amri ya ccam, `ccside` ni ya akaunti nyingine, `ccfile` ni faili iliyopo katika `~/.local/bin`, na `git` ingeficha `/usr/bin/git`. Jina huhifadhiwa na kuundiwa kiungo pale tu linapopita kila ukaguzi.

1. ccam hulinganisha jina na `^[a-z0-9][a-z0-9._-]{0,63}$`, kisha na majina ya amri za ccam yenyewe na njia fupi za akaunti nyingine. Huangalia `~/.local/bin/<name>`, na katika kila folda nyingine iliyo kwenye `PATH` hukataa faili inayoweza kuendeshwa yenye jina hilo ambayo si kiungo kinachoelekea ccam.
2. ccam huhifadhi `config.toml` kupitia faili ya muda, `fsync` na `rename`.
3. ccam hufuta kiungo cha njia fupi ya zamani, lakini ikiwa tu ni kiungo kinachoelekea ccam.
4. ccam hupitia kila njia fupi iliyosanidiwa kwa mpangilio wa majina na huunda kila kiungo kinachokosekana, yaani kiungo cha ishara (symbolic link) kinachoelekea njia halisi ya binary ya ccam. Faili inayozuia njia fupi moja haizuii nyingine; ujumbe wa hitilafu huitaja kila moja.

ccam hurekodi kila kiungo inachounda, na binary ambayo kila kiungo huendesha, katika `~/.local/state/ccam/shortcuts.json`. Kiungo huhesabiwa kuwa cha ccam kinapoelekea njia ya ccam, au kiungo na njia ya ccam vinapoishia kwenye faili ile ile. Kiungo kilichorekodiwa ambacho binary yake imehamishwa au kubadilishwa tangu hapo (binary ya ccam imehamishiwa folda nyingine, au ccam imesakinishwa upya) kimepitwa na wakati, na ccam hukielekeza kwenye binary hii ya ccam. Kiungo kilichorekodiwa kinachoelekea nakala nyingine ya ccam iliyosakinishwa huachwa kama kilivyo. Kila uondoaji, na kila ukaguzi kabla ya kuandika juu ya faili, hufuata masharti haya, kwa hiyo ccam haigusi faili ambazo haikuziunda, kama nakala yako mwenyewe ya ccam au kiungo ulichokiunda mwenyewe.

Unapoendesha njia fupi, ccam haihitaji kitu kingine isipokuwa jina ulilocharaza:

<!-- motion:shortcuts-link -->

Shell hupata `ccwork` kwenye `PATH`, kernel hufuata kiungo na huanzisha binary ya ccam, na jina lililotumika kuianzisha (`argv[0]`) bado ni `ccwork`. ccam ikianzishwa kwa jina lolote lisilo `ccam`, hupakia `config.toml` mara moja tu na hutafuta akaunti ambayo `shortcut` yake ni jina hilo. Kisha hufuata hatua zile zile za [`ccam <name>`](/features/launch), usanidi ukiwa tayari umepakiwa, na hupitisha hoja zako kwa `claude` bila kuzigusa.

Kwa nini kiungo cha ishara na si alias ya shell au script ya kufunika (wrapper)? Kiungo cha ishara hufanya kazi katika kila shell na katika script, huepuka kuanzisha shell ya ziada, jambo ambalo lingegharimu takriban ms 1 hadi 2, na uanzishaji bado husoma faili moja tu. `scripts/perf-check.sh` hupima njia fupi kwa `hyperfine` na kuzilinganisha na kikomo kile kile cha ms 10 (p95) kinachotumika kwa `ccam <name>`.

### Kwenye Windows

Njia fupi ni `ccwork.exe` ndani ya `%USERPROFILE%\.local\bin`, na ccam huondoa `.exe` (bila kujali herufi kubwa au ndogo) kabla ya kutafuta, kwa hiyo `ccwork`, `ccwork.exe` na `CCWORK.EXE` zote huanzisha `work`. ccam kwanza huunda kiungo cha ishara (symbolic link), ambacho Windows huruhusu katika Developer Mode au kwa msimamizi. Bila haki hiyo huunda hard link: jina la pili la faili ile ile ya `ccam.exe`, ambalo halihitaji ruhusa maalum. Hard link huhesabiwa kuwa ya ccam ikiwa ni faili ile ile na `ccam.exe`.

Hard link daima huendesha faili ambayo iliundwa kutoka kwayo, kwa hiyo `ccam update` inapoweka faili mpya mahali pa `ccam.exe`, huhuisha kila njia fupi iliyo hard link na huchapisha `✓ shortcut ccwork renewed`. Kuendesha `install.ps1` tena hufanya vivyo hivyo kupitia `ccam shims install` (`OK 2 shortcuts now run the new ccam`), na ndivyo zinavyofanya `ccam shims install` na `ccam doctor --fix` kwa njia fupi yoyote iliyo nakala ya toleo la zamani la ccam. Ukaguzi wa jina hutafuta `<name>` pamoja na kila kiendelezi cha faili kilicho katika `PATHEXT` (`.exe`, `.cmd` na kadhalika) katika folda nyingine za `PATH`.

Charaza njia fupi ndani ya shell (PowerShell, cmd.exe, Git Bash). Kiungo cha ishara kinachofunguliwa kutoka Explorer, kidirisha cha Run au `Start-Process` huanza kama `ccam` ya kawaida, ambayo hufungua dashibodi badala ya akaunti.

## Usalama na hali maalum

- **Kiungo kisicho cha akaunti yoyote.** Ikiwa kiungo kinachoelekea ccam ndani ya `~/.local/bin` kina jina ambalo hakuna akaunti inayolitumia, kwa mfano baada ya kuhariri `shortcut` katika `config.toml` kwa mkono, ccam hairudi kwenye akaunti chaguo-msingi. Husimama kwa `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Weka jina tena kwa `ccam shortcut`, au futa kiungo.
- **Faili zilizopo.** ccam haiandiki kamwe juu ya faili ambayo haikuiunda. `ccam shims install` huripoti `<path> already exists and is not a ccam link, so it was left alone` na bado huunda viungo vingine. Katika hali hiyo `ccam add` na `ccam import` huchapisha `shortcut: ccwork (not created; see above)`.
- **Binary ya ccam iliyohamishwa.** Ukihamisha binary ya ccam, viungo ambavyo ccam iliunda huelekea njia ambayo haipo tena. `ccam shims install` (au `ccam doctor --fix`) huvielekeza kwenye binary ya ccam iliyotumika kuiendesha.
- **Kubadilisha jina na kuondoa.** `ccam rename` huacha jina la njia fupi kama lilivyo, na kiungo huendelea kufanya kazi, kwa sababu kinaelekea ccam, na ccam hutafuta jina hilo katika `config.toml`. `ccam remove` hufuta kiungo cha akaunti. `ccam shortcut <account> <new>` hufuta kiungo cha zamani kabla ya kuunda kipya.
- **PATH.** ccam inapounda kiungo na `~/.local/bin` haimo kwenye `PATH` yako, huchapisha `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` ikifuatiwa na mstari wa `export PATH=...` wa kuongeza. Kwenye Windows, badala yake, huchapisha mstari wa PowerShell unaoongeza folda hiyo kwenye `PATH` ya mtumiaji wako.
- **Kukagua baadaye.** `ccam doctor` huripoti `missing shortcuts in /home/me/.local/bin: ccwork`, njia fupi zinazoendesha toleo la zamani la ccam, na huonya ikiwa folda haimo kwenye `PATH`. `ccam doctor --fix` huunda viungo vinavyokosekana na huhuisha vilivyopitwa na wakati, na husema `→ fixed` kwa vile tu ilivyoviunda. Njia fupi inayoendesha ccam nyingine ambayo bado imesakinishwa hufanya kazi, kwa hiyo `ccam doctor` huiorodhesha kama taarifa tu; `ccam doctor --fix` huielekeza kwenye binary ya ccam iliyotumika kuiendesha, na `ccam add` na `ccam import` huionyesha kama ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Zinazohusiana

- [Kubadili akaunti](/features/launch)
- [Kuongeza akaunti](/features/accounts)
- [Marejeo ya amri](/docs/commands#shortcuts)
- [Sakinisha ccam](/docs/install)
