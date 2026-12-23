---
title: "Kubadili akaunti"
description: "Anzisha Claude Code kama akaunti yoyote kwa ccam <name>, namba yake, njia fupi kama ccwork au dashibodi. Hoja huenda kwa claude bila kubadilishwa."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Unabadili akaunti kwa kuanzisha Claude Code kama akaunti unayoitaka: `ccam work`, `ccam 2`, njia fupi kama `ccwork`, au dashibodi. Kila kitu kinachofuata jina huenda kwa `claude` bila kubadilishwa, hivyo unaweza kutumia ccam popote ambapo ungeandika `claude`: kwenye terminal, katika script, au ukipitisha ingizo kwa pipe. Kipindi hubaki kwenye akaunti yake hadi kiishe; ili kuhamishia mazungumzo kwenye akaunti nyingine, tazama [Kuendelea kikomo kikifikiwa](/features/next).

## Jinsi ya kutumia

### Kuanzisha akaunti

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` huanzisha Claude Code kama akaunti `work`, na `ccam 2` huanzisha akaunti yenye namba 2 katika `ccam list`. `ccam run work` ni muundo mrefu wa `ccam work`; `ccam run` bila jina huanzisha akaunti ya folda au akaunti chaguo-msingi ([tazama hapa chini](#without-an-account-name)). Jina la akaunti haliwezi kuwa jina la amri ya ccam kama `add`, `list`, `run` au `usage`, ndiyo maana `ccam <word>` haina utata wowote.

### Kupitisha hoja kwa Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam haisomi hoja zinazofuata jina la akaunti. Huzipitisha kwa `claude` kwa mpangilio ule ule, hivyo `ccam work --resume` huendesha `claude --resume` kama `work`, na `ccam work --help` huonyesha msaada wa Claude Code. `--` baada ya jina ni hiari. Standard input, msimbo wa kutoka (exit code) na ishara (signals) hutenda kama ilivyo kwa `claude`, hivyo unaweza kupitisha ingizo kwa pipe na kuiendesha kutoka kwenye script.

ccam husoma chaguo zake yenyewe kabla ya jina la akaunti tu: `--dry-run` na `--fallback` (tazama hapa chini), `--no-auto-switch`, ambayo [hubakiza kipindi kwenye akaunti yake](/features/auto-switch#keep-one-session-on-its-account) wakati `auto_switch` imewashwa, `-v` au `--version` kama hoja ya kwanza, inayochapisha `ccam <version>`, na `-h` au `--help`, inayoonyesha msaada wa ccam kama `ccam --help` au `ccam run --help`. Baada ya jina, kila hoja ni ya Claude Code, zikiwemo `--dry-run` na `--help`.

### Amri za njia fupi

Njia fupi ni amri maalum ya akaunti moja, kama `ccwork` kwa `work`. `ccam add` hukuuliza kama uiunde, na `ccam shortcut` huiongeza baadaye:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Baada ya hapo `ccwork --resume` hufanya sawa na `ccam work --resume`. [Amri za njia fupi](/features/shortcuts) hueleza jinsi ya kuzibadilisha majina na kuziondoa, pamoja na maelezo ya Windows.

### Dashibodi

`ccam` bila hoja hufungua [dashibodi](/features/dashboard) ikiwa standard input na output ni terminal; vinginevyo huchapisha `ccam list`. Nenda kwenye akaunti (kwa vitufe vya mishale, au kwa kuandika namba yake) kisha ubonyeze `Enter` ili kuianzisha; `n` huanzisha akaunti yenye nafasi kubwa zaidi, na `o` hukupa chaguo la `--continue`, `--resume` au hoja nyingine. Dashibodi hufungwa kabla Claude Code haijaanza, ili terminal irudishwe katika hali yake kwanza.

### Bila jina la akaunti

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Hoja ya kwanza ikianza na `-` na isiwe mojawapo ya chaguo za ccam yenyewe, ccam hukuchagulia akaunti na hupitisha hoja zote kwa Claude Code. Hutumia akaunti iliyowekwa kwa folda ya sasa kwa [`ccam folder`](/features/folder); isipokuwepo, hutumia akaunti chaguo-msingi: ile uliyoiweka kwa `ccam use`, au akaunti yenye namba ndogo kabisa ikiwa hujaweka yoyote ([maelezo zaidi](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` hufanya `work` kuwa akaunti chaguo-msingi. `ccam folder work ~/code/company` hufanya `work` kuwa akaunti ya folda hiyo na ya kila folda iliyo ndani yake, bila kujali akaunti chaguo-msingi ni ipi.

### Kuona amri kabla ya kuanzisha

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` huchapisha amri ambayo ccam ingeendesha, kisha hutoka bila kuanzisha Claude Code. Unaweza kuiandika kama `ccam --dry-run work`, `ccam run --dry-run work` au `ccam --dry-run` (kwa akaunti ya folda au ile chaguo-msingi), na `--dry-run` na `--fallback` zinaweza kuja kwa mpangilio wowote.

Uendeshaji wa majaribio (dry run) huchapisha mstari mmoja unaoweza kuubandika kwenye shell, au kwenye PowerShell ukiwa kwenye Windows. Mstari huo huanza na kile ambacho uanzishaji hubadilisha katika mazingira: `CLAUDE_CONFIG_DIR` na `CCAM_PROFILE` kila mara, `env -u <name>` kwa kigezo kinachoondolewa (kama `CCAM_RELAY` iliyorithiwa), na, kwa [akaunti ya ufunguo wa API](/features/api), endpoint yake, model yake na mahali ufunguo unapotoka (`ANTHROPIC_API_KEY="$WORK_KEY"`), kamwe si ufunguo wenyewe:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

Mstari wa PowerShell hurudisha vigezo kama vilivyokuwa amri ikishaisha, jinsi `VAR=x cmd` inavyofanya kwenye shell. Pia huikabidhi Claude Code mstari wake wa amri kupitia `Start-Process`; kwa sababu hiyo Windows PowerShell 5.1 na PowerShell 7 huuendesha kwa njia ile ile. Uanzishaji unapoweka kigezo kuwa thamani tupu, mstari wa `#` ulio chini yake husema kwamba PowerShell ya kabla ya 7.5 huondoa kigezo cha aina hiyo badala yake. Kwa `claude.cmd` iliyosakinishwa na npm, mstari huo huendesha amri ya `cmd.exe` ambayo uanzishaji ungetumia ([tazama hapa chini](#safety-and-edge-cases)), na hoja ambayo uanzishaji ungeikataa huko hufanya uendeshaji wa majaribio ushindwe pia.

### Kuendesha tena kikomo kikifikiwa

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` hutumika katika uendeshaji wa `-p` na `--print`. Akaunti ikifikia kikomo chake cha matumizi, ccam huendesha amri ile ile tena kama akaunti iliyoingia yenye nafasi kubwa zaidi, na hupitisha matokeo ya uendeshaji uliokamilika pekee ([jinsi inavyoamua](/features/next#run-again-at-the-limit)). Bila `-p`, ccam husimama na hukuelekeza kwa `ccam next --auto --continue`.

## Jinsi inavyofanya kazi

Uanzishaji huongeza takriban ms 4 kabla Claude Code haijaanza. ccam husoma `~/.config/ccam/config.toml`, hupata akaunti, hukagua viungo kati ya folda ya akaunti na vikundi vyake, huongeza seva za MCP za kikundi, hurekodi kipindi, kisha hujibadilisha kuwa `claude`, huku `CLAUDE_CONFIG_DIR` ikiwa folda ya akaunti na `CCAM_PROFILE` ikiwa jina lake. Hakuna sehemu ya ccam inayobaki ikiendeshwa, isipokuwa uwashe `relay` au [`auto_switch`](/features/auto-switch). [Jinsi ccam inavyofanya kazi](/docs/how-it-works#starting-claude-code) hueleza kila hatua.

### Remote Control

`ccam work rc` (au `ccam work remote-control`) huanzisha Remote Control ya Claude Code kama `work`. Vipindi vya Remote Control husoma seva za MCP kutoka `.claude.json` ya akaunti pekee, hivyo akaunti inaposhiriki seva za MCP, ccam hukuuliza kwanza kama izinakili humo ([Kutumia Remote Control na ccam](/guides/remote-control)).

## Usalama na hali maalum

- Shell ikiwa imeweka `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` au `ANTHROPIC_AUTH_TOKEN`, Claude Code inaweza kutumia ufunguo au tokeni hiyo badala ya taarifa za kuingia za akaunti yenyewe; ndiyo maana ccam hukuonya kwenye standard error kabla ya kuanza (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). ccam husoma vigezo hivyo tu; [akaunti ya ufunguo wa API](/features/api) huvifuta badala yake.
- Jina au namba isiyojulikana husimamisha uanzishaji kwa `no account "<name>"` na hukuelekeza kwa `ccam list`. Ikiwa hakuna akaunti kabisa, ccam hukuomba uongeze moja kwa `ccam add <name>`.
- Njia inayoshirikiwa ikigeuka kuwa faili ya kawaida, au ikielekea mahali pasipo sahihi, ccam husimama kwa `stopped because of share link problems:`, huorodhesha matatizo hayo na hukuomba uendeshe `ccam doctor --fix`. Wakati wa uanzishaji, ccam haihamishi data.
- Ikiwa kipindi kingine cha Claude Code kinachoshiriki historia ya mazungumzo na akaunti hii (kikundi kile kile) kinaendeshwa katika folda ile ile, ccam huonya kwamba historia inaweza kuchanganyika na huuliza `Run anyway? [y/N]`. Folda hulinganishwa baada ya viungo vya ishara kufuatwa. Bila terminal (standard input kutoka `/dev/null` huhesabiwa kuwa hakuna terminal), au ikiendeshwa kama kazi ya chinichini, huonyesha onyo na kuendelea. Uendeshaji mpya wa `-p` huanzisha mazungumzo yake wenyewe na haupati onyo; `--version`, `--help` na amri ndogo zisizofungua mazungumzo, kama `mcp`, `auth` au `plugin`, hazikaguliwi kabisa.
- `--dry-run` huruka usawazishaji wa MCP, taarifa ya seva mpya, ujumbe wa `mcp list`, ukaguzi wa historia, alama ya kipindi, kichwa cha terminal na muda wa matumizi ya mwisho, na haifanyi exec. Bado hukagua viungo vya kushiriki, na huunda kiungo kinachokosekana kama uanzishaji wa kawaida ungefanya.
- `ccam work rc` wakati `work` tayari inaendeshwa huiacha `.claude.json` bila kuigusa, husema hivyo, na huanzisha Remote Control bila seva za kikundi; iendeshe tena kipindi kikishaisha ili kuzinakili. Kwa `--dry-run` huchapisha ujumbe huo, lakini haiulizi wala hainakili.
- Kwa `mcp_strategy = "sync"`, usawazishaji ukishindwa huchapisha `ccam: MCP sync failed (launching anyway): …`, na Claude Code huanza na seva ilizokuwa nazo tayari.
- Kwenye Windows, `claude.cmd` iliyosakinishwa na npm huendeshwa katika `cmd.exe`, njia yake kamili na kila hoja zikiwa ndani ya alama za nukuu, ili `cmd.exe` isisome chochote kati yake kama sintaksia yake (`&`, `%PATH%`). Hoja yenye mstari mpya (line break) haiwezi kupitishwa kwa njia hiyo, hivyo hukataliwa, pamoja na ushauri wa kusakinisha Claude Code asilia (native).

## Zinazohusiana

- [Amri za njia fupi](/features/shortcuts)
- [Akaunti kwa folda](/features/folder)
- [Dashibodi](/features/dashboard)
- [Jinsi ccam inavyofanya kazi](/docs/how-it-works)
- [Kutumia Remote Control na ccam](/guides/remote-control)
- [Marejeo ya amri](/docs/commands)
