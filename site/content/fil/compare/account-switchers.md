---
title: "Ang ccam at iba pang Claude Code account switcher"
description: "Ang ccam kumpara sa claude-swap, CCS, clausona, clauth, CAAM, cux at iba pang Claude Code account switcher, at aling paraan ang bagay sa aling gamit."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

Dalawa ang paraang sinusunod ng mga tool sa pag-switch ng Claude Code account. Pinapalitan ng karamihan ang login sa loob ng iisang folder na `~/.claude`, kaya isang account lang ang aktibo sa bawat pagkakataon. Binibigyan naman ng iba, kasama ang ccam, ng sariling folder ang bawat account gamit ang `CLAUDE_CONFIG_DIR`, kaya nananatiling naka-sign in ang bawat account at puwedeng tumakbo nang sabay ang ilan. Nagdadagdag pa ang ccam ng shared na settings at MCP server, at itinutuloy nito ang usapan sa folder ng ibang account.

## Pagpapalit ng iisang login o magkakahiwalay na folder?

**Sa pagpapalit ng login**, iisang hanay lang ng settings, MCP server at kasaysayan ang mayroon, dahil iisa lang ang folder. Mabilis ang pag-switch, at puwedeng gamitin agad ng tumatakbong session ang bagong login. Pero isang account lang ang aktibo sa bawat pagkakataon, para sa lahat ng terminal at editor nang sabay-sabay.

Para makapagpalit, nagtatabi ang tool ng kopya ng login ng bawat iba pang account at isinusulat ito sa lugar ng aktibong login. Tuwing nire-renew ng Claude Code ang isang login, pinapalitan nito ang refresh token, kaya kailangang i-sync ang bawat naka-save na kopya sa mga session na tumatakbo. Kabilang sa mga problemang pinakamadalas ayusin ng mga proyektong ito ang mga account na na-log out, o nangangailangan ulit ng `/login`, pagkatapos ng pag-switch.

**Magkakahiwalay na folder** ang paraang [inilalarawan sa dokumentasyon ng Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Nananatiling naka-log in ang bawat account, at puwede mong patakbuhin nang sabay ang isang work at isang personal na session. Nasa sariling folder ang bawat login, at doon ito nire-renew ng Claude Code gaya ng dati. Ang kapalit: may sariling settings, MCP server at kasaysayan ang bawat folder sa simula, maliban kung i-share ng isang tool ang mga ito.

## Paghahambing ng mga tool

Kinuha mula sa sariling dokumentasyon at source code ng bawat proyekto noong 2026-10-20 (clausona: v0.12.0-beta). Kapag sinabing "hindi nakadokumento", hindi ito binabanggit ng proyekto; hindi ibig sabihing wala ang feature.

| Tool | Paraan | Sabay-sabay na account | 5-oras at lingguhang usage | Kapag naabot ang limit | Mga platform |
| --- | --- | --- | --- | --- | --- |
| ccam | Magkakahiwalay na folder | Oo | Oo, `ccam usage` | Notification sa session; inililipat ng `ccam next --auto --continue` o ng `/ccam:switch` ang usapan sa account na may pinakamaraming natitira, shared man o hindi ang kasaysayan; kusa itong inililipat ng opsyonal na `auto_switch` (Linux, macOS); pinapatakbo ulit ng `ccam --fallback` ang mga `-p` job; ipinapamahagi ng `ccam pick` ang mga worker | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Pinapalitan ang login; magkakahiwalay na folder gamit ang `cswap run` | Oo, gamit ang `cswap run` | Oo | Pinapalitan ng `cswap auto` ang login sa isang threshold; nagpapatuloy ang tumatakbong session | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Magkakahiwalay na folder | Oo | Bahagya | Ipinapasa ng mga account pool ang mga request sa susunod na account gamit ang local proxy | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Magkakahiwalay na folder | Oo | Oo | Pumipili ang mga route ng account na may quota bago ang bawat run, puwedeng maghintay ng reset, at nagbibigay ng magkakaibang account sa mga worker | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Pinapalitan ang login; magkakahiwalay na folder gamit ang `clauth start` | Oo, gamit ang `clauth start` | Oo | Lumilipat pababa sa isang fallback chain | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Pinapalitan ang login, o mga isolated profile | Oo, gamit ang mga isolated profile | Oo | Inuulit ng `caam run` ang mga non-interactive na command sa ibang account | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Pinapalitan ang login at nagsisilbing wrapper ng `claude` | Hindi, iisang aktibong account | Oo | Pinapalitan ang login at itinutuloy ang parehong usapan | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Pinapalitan ang login | Hindi | Oo | Opsyonal na pag-switch sa isang threshold | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Pinapalitan ang login | Hindi | Oo | Opsyonal na pag-switch sa 100% | macOS |

Fork ng claude-swap ang ccswap, at namamahala rin ito ng mga Codex login. Binibigyan din ng [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) at [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) ng sariling folder ang bawat account. May ilan sa mga tool na ito na humahawak din ng ibang coding agent, gaya ng Codex o Gemini.

## Paano ginawa ang mga ito

| Tool | Wikang ginamit | Habang tumatakbo ang Claude Code | Kinokopya ang login sa ibang lugar | Ano ang puwedeng i-share ng mga account |
| --- | --- | --- | --- | --- |
| ccam | Go, isang static binary | Wala bilang default: pinapalitan ng ccam ang sarili nito ng `claude` (sa Windows, na hindi iyon puwede, hinihintay nitong lumabas ang Claude Code); kapag naka-on ang `relay` o `auto_switch`, patuloy na tumatakbo ang ccam kasabay ng mga interactive session | Hindi | Mga group: tinutukoy ng bawat isa ang mga item na shine-share nito at ang mga account nito; puwedeng nasa ilang group ang isang account |
| claude-swap | Python 3.12+, ini-install gamit ang uv o pipx | Wala sa `cswap run`; patuloy na tumatakbo ang `cswap auto` at ang menu bar app | Oo, kapag pinapalitan nito ang login | Sa `cswap run`: settings, `CLAUDE.md` at extension nang magkakasama, opsyonal ang kasaysayan; kinokopya ang mga MCP server sa bawat pagsisimula |
| CCS | Node.js 18+ o Bun | Nananatili ang CCS bilang parent process; nagdadagdag ang mga pool ng local proxy | Hindi para sa mga account folder nito; may sariling login ang mga pool | Shared o local bawat account, kasaysayan sa mga context group; kinokopya ang mga MCP server |
| clausona | TypeScript, Node.js 20+ | Dumadaan ang karaniwang `claude` sa isang shell function; nananatiling parent ang Node sa `clausona run`; may background Node process pagkatapos ng bawat paglabas | Hindi, pero ito mismo ang nagre-renew ng mga token ng mga idle na account para mabasa ang usage nila | Lahat maliban sa mga file ng bawat account, mula sa iisang primary; opsyonal ang kasaysayan; hindi shine-share ang mga server na idinagdag gamit ang `claude mcp add` |
| clauth | Rust | Nananatili ang clauth bilang parent process | Oo, kapag pinapalitan nito ang login | Ang buong `~/.claude`, o wala |
| CAAM | Go | Depende sa mode; may opsyonal na daemon | Oo, sa vault mode nito | Nakatakda ayon sa mode; kinokopya ang mga MCP server sa bawat pagsisimula |
| cux | Go | May wrapper na nananatili sa paligid ng `claude` | Oo | Lahat: iisang folder |
| CCSwitcher, Claude Switcher | Mga macOS app (Swift, Python) | Ang menu bar app | Oo | Lahat: iisang folder |

## Saan magaling ang ccam

### Nananatili ang mga login kung saan inilagay ng Claude Code

Hindi kailanman kinokopya ng ccam ang isang Claude login mula sa isang lugar papunta sa iba. Nananatili ang login ng bawat account sa sarili nitong folder, o sa macOS, sa sariling Keychain item ng folder na iyon, at ang Claude Code ang nagre-renew nito. Walang naka-save na kopya na puwedeng mawala sa sync. Ginagamit pa rin ng dati nang `~/.claude` na inirehistro gamit ang `ccam import` ang Keychain item na ginagamit ng karaniwang `claude`, kaya naka-sign in ito alinman ang gamitin mo.

Nire-renew lang ng ccam ang expired na token sa dashboard at gamit ang `ccam usage --refresh`. Para sa login sa macOS Keychain, sandali nitong sinisimulan ang Claude Code at ipinapa-renew rito ang token. Ang anumang ibang login, mismong ccam ang nagre-renew: kumukuha muna ito ng lock, at tumatanggi ito habang tumatakbo ang account na iyon, paano man sinimulan ang Claude Code (kasama ang mga background session at ang daemon nila), at habang nire-renew ng Claude Code mismo ang login na iyon. Kaya hindi nito pinapalitan ang token habang may session na gumagamit nito.

### Bilang default, walang tumatakbo sa pagitan mo at ng Claude Code

Isang file lang ang binabasa ng ccam, sinusuri ang mga link, saka pinapalitan ang sarili ng `claude` (`exec`). Bilang default, walang ccam process, wrapper, proxy o daemon habang nagtatrabaho ka: sa Claude Code ang standard input, mga signal at exit code, at diretso sa Anthropic ang mga request nito. Hindi puwedeng palitan ang isang process sa Windows, kaya roon, sinisimulan ng ccam ang Claude Code sa parehong console at hinihintay ang exit code nito, nang walang ibang ginagawa. Kapag may `relay = true` o `auto_switch = true`, patuloy ring tumatakbo ang ccam sa ganoong paraan kasabay ng mga interactive session, para maituloy nito ang usapan sa ibang account; diretso pa rin sa Anthropic ang mga request ng Claude Code.

Mga 4 ms ang naidadagdag ng pagsisimula ng account sa ganitong paraan, wala pang 6 ms sa 95th percentile, at 8 MB ang pinakamataas na memory ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) gamit ang hyperfine, 300 run). Sa parehong laptop, 13 ms na ang pagsisimula ng Python interpreter lang, at 31 ms ang Node.js, bago pa may gawin ang isang program.

### Ang mga group ang nagpapasya kung ano ang shine-share

Limang magkakahiwalay na item ang mga MCP server, `settings.json`, `CLAUDE.md`, mga extension (agent, command, skill, plugin) at kasaysayan ng usapan. Tinutukoy ng isang group ang mga item na shine-share nito at ang mga account na kasali rito. Kaya puwedeng mag-share ng kasaysayan ang dalawang work account sa group na `work` habang may sariling kasaysayan ang isang personal na account, at iisang hanay ng MCP server ang ginagamit ng tatlo sa pamamagitan ng `default`. Ina-update ng `ccam group set work --add memory` ang bawat account sa group sa iisang plano; ganoon din ang ginagawa ng [dashboard](/features/dashboard) gamit ang mga checkbox, at kinukulayan nito ng abo ang item na nakukuha na ng isang account mula sa ibang group.

- Ipinapasa ang mga MCP server gamit ang `--mcp-config` sa pagsisimula, kaya bilang default, hindi ginagalaw ng pagsisimula ang `.claude.json`, ang file na isinusulat ulit ng Claude Code habang tumatakbo ito. Nagsusulat lang doon ang ccam sa mga hakbang na nagsasabi nito, habang hawak ang lock ng Claude Code at may backup: para sa Remote Control matapos magtanong, kapag umalis o muling sumali ang isang account sa pag-share ng MCP, at para sa `ccam mcp import`. Isang beses lang nagdadagdag ang `ccam mcp add` ng server para sa buong group.
- Mga link papunta sa group folder ang iba pang item, kaya agad na lumalabas sa ibang account ang pagbabagong ginawa sa isa. Walang kinokopya sa pagsisimula.
- Hindi kailanman shine-share ang mga login, ang `.claude.json` at ang state habang tumatakbo.

### Ipinapakita muna at bina-back up ang bawat pagbabago

Nagpi-print ng plano ang `ccam group` at `ccam migrate`, at nagtatanong muna ang mga ito bago maglipat ng kahit ano. Kapag magkaiba ang isang file sa account at sa group nito, ikaw ang pipili: panatilihin ang sa group, gamitin ang sa iyo, o pagsamahin ang JSON. Sa loob ng mga folder, nananatili ang kopya ng group, at binabanggit ng plano ang mga file na magkaiba. Napupunta sa `.ccam-backup/<time>/` ang mga orihinal, ina-log out ang inalis na account at napupunta ang folder nito sa trash folder, at pinapalitan ang mga file sa iisang rename, kaya naiiwan ang lumang file kapag naantala ang pagsulat. Ipinapakita ng `--dry-run` ang gagawin ng pagsisimula, pag-share, pag-migrate, mga shortcut, update at pag-aayos. Inaayos ng `ccam doctor --fix` ang mga sirang link at permission.

### Ang parehong usapan sa susunod na account

Sabay-sabay na tinitingnan ng `ccam next --auto --continue` ang usage ng bawat account, binubuksan ang may pinakamaraming natitira, at itinutuloy ang usapan. Kapag shared ang kasaysayan, iisang usapan ito; kung hindi, kinokopya ito ng Claude Code sa bagong account (`--resume <file> --fork-session`), at sinasabi ng ccam kung ilang token ang babasahin ulit ng unang sagot.

Kapag pinahinto ng limit ang isang session, nagpapakita ng notification ang hook ng ccam plugin, at ipinapasa ng `/ccam:switch` ang usapan. Bilang default, ikaw ang nagpapasya kung kailan magsi-switch. Kapag naka-on ang `auto_switch` (Linux, macOS), ang ccam na ang naglilipat ng session, pero pagkatapos lang itong pahintuin ng Claude Code sa limit, at sa account lang na kauri ng iniiwan nito: ibang seat ng parehong organisasyon, o ibang personal na plan ([mga detalye](/features/auto-switch)).

Walang nagbabantay sa usage mo sa background, at bilang default, hindi kailanman inilalabas o ipinapasok ng mga awtomatikong pagpili ang trabaho sa isang Team o Enterprise na organisasyon, kaya hindi aksidenteng mapupunta sa pribadong account ang usapan ng kompanya. Iminumungkahi ng status line ang command kapag umabot na sa 90% ang isang account.

Hindi puwedeng maghintay sa iyo ang mga script, kaya ang `ccam --fallback work -p "…"` ang nagsi-switch para sa kanila: kapag naabot ng account ang limit nito, pinapatakbo ulit ang parehong command bilang account na may pinakamaraming natitira, at ang output lang ng run na natapos ang ipi-print. Ipinapasa nang walang pagbabago ang pagpalyang hindi dahil sa usage limit. Sa mga parallel worker, binibigyan ng `ccam pick` ang bawat isa ng ibang account na may natitira, at lumalabas ang dalawa na may code 75 kapag wala nang account na may natitira.

### Ang tamang account sa bawat folder

Sa `ccam folder work ~/code/company`, `work` ang gagamitin ng bawat pagsisimula na walang pangalan ng account sa loob ng folder na iyon, habang nananatili sa default na account ang iba mo pang project. Nasa parehong `config.toml` na binabasa ng bawat pagsisimula ang setting, kaya hindi ito nagdadagdag ng oras.

### Iisang binary, sinusuring download

Static binary ang ccam na mga 10 MB, at walang runtime na kailangang i-install, para sa Linux, macOS at Windows. Sinusuri ng mga install script (`install.sh`, `install.ps1`) at ng `ccam update` ang bawat download laban sa mga SHA-256 checksum ng release, at laging nagtatanong muna ang ccam bago mag-update. Wala itong telemetry. Ito lang ang mga request na ginagawa nito: mga usage lookup sa Anthropic para sa mga account mo, nang sabay-sabay, na may 3 segundong timeout at 60 segundong cache; ang pagtingin ng dashboard sa GitHub kung may mas bagong release kapag binuksan ito; at ang mga download na hiniling mo. Sa `usage_source = "claude"`, dumadaan sa Claude Code kahit ang mga lookup na iyon, at walang token na ipinapadala ang ccam.

## Kung saan mas marami ang nagagawa ng ibang tool

- Kayang kusang i-switch ng claude-swap, clauth, cux, CAAM at CCSwitcher ang tumatakbong interactive session kapag lumampas ang isang account sa isang usage threshold. Nagsi-switch ang ccam ng mga `-p` run gamit ang `--fallback`, at kusa lang nitong inililipat ang interactive session kapag naka-on ang `auto_switch` (Linux, macOS), at pagkatapos lang itong pahintuin ng Claude Code sa limit; kung hindi, ikaw ang maglilipat nito, sa tulong ng notification sa limit at ng `/ccam:switch`.
- Sa Windows na walang Developer Mode, nagshe-share ang ccam ng mga folder pero hindi ng mga indibidwal na file gaya ng `settings.json` (kaya mga MCP server at extension lang ang shine-share ng unang `ccam add`); kinokopya naman ng claude-swap at CCS ang mga iyon doon.
- Ipinapakita ng CCSwitcher, Claude Switcher at claude-swap ang usage sa menu bar ng macOS.
- Namamahala rin ang CCS, clausona, CAAM, clauth, ccswap at Claude Switcher ng Codex at iba pang coding agent.
- Ino-on at ino-off din ng clausona ang mga extension bawat account (ipinapakita lang ang mga ito ng `ccam ext` ng ccam), ito mismo ang sumusubaybay sa gastos ng local token (ipinapaubaya iyon ng ccam sa [ccusage](https://ccusage.com): `ccam ccusage`), at may kasama itong mga Claude Code plugin na nagpapatakbo ng maraming worker sa tmux at iba pang terminal.
- Nai-install ang CAAM, CCSwitcher at Claude Switcher gamit ang Homebrew, at pinipirmahan ng clauth at CAAM ang mga release checksum nila. Nai-install ang ccam gamit ang script nito, isang `.deb` o `go install`, at sinusuri nito ang mga checksum nang walang pirma.

## Alin ang bagay sa iyo?

Pumili ng tool na nagpapalit ng login kung isang account lang ang ginagamit mo sa bawat pagkakataon, o kung gusto mong mag-switch ng account ang tumatakbong session nang hindi nagre-restart, kahit bago pa nito maabot ang limit. Piliin ang ccam kung gusto mo ng magkakatabing account, iisang shared na setup, ang parehong usapan sa susunod na account at, bilang default, walang tumatakbong kasabay ng Claude Code, sa Linux, macOS o Windows. Kung wala kang kailangang i-share, sapat na ang [mga simpleng shell alias](/compare/aliases).

Kung puwede kang gumamit ng higit sa isang account, nakadepende iyan sa terms na sumasaklaw sa bawat isa. Basahin muna ang mga iyon bago ka magsimula.

**Mga seat ng Team at Enterprise.** Lumilipat din ang awtomatikong pagpili ng account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ang `n` sa dashboard at, kapag in-on mo na, ang [`auto_switch`](/features/auto-switch)) sa pagitan ng mga seat ng iisang Claude Team o Enterprise na organisasyon, at maaaring labag ito sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.
