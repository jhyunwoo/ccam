---
title: "Ang ccam at iba pang Claude Code account switcher"
description: "Ang ccam kumpara sa Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux at iba pang Claude Code account switcher: feature, presyo, bilis at bagay na gamit."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

Dalawa ang paraang sinusunod ng mga tool sa pag-switch ng Claude Code account. Pinapalitan ng karamihan ang login sa loob ng iisang folder na `~/.claude`, kaya isang account lang ang aktibo sa bawat pagkakataon. Binibigyan naman ng iba, kasama ang ccam, ng sariling folder ang bawat account gamit ang `CLAUDE_CONFIG_DIR`, kaya nananatiling naka-sign in ang bawat account at puwedeng tumakbo nang sabay ang ilan. Nagdadagdag pa ang ccam ng shared na settings at MCP server, at itinutuloy nito ang usapan sa folder ng ibang account. Desktop app ang Paradev para magpatakbo ng maraming coding agent, at isa sa mga feature nito ang pag-switch ng account.

Sa madaling sabi: pinakabagay ang ccam kung gumagamit ka ng Claude Code sa terminal na may ilang account at gusto mo itong libre, walang sign-up at, bilang default, walang tumatakbong kasabay. Mas bagay ang Paradev kung gusto mo ng isang app para sa Claude Code, Codex at iba pang agent. Bagay ang tool na nagpapalit ng login kung dapat magpalit ng account ang tumatakbong session bago nito maabot ang limit. Nasa [Alin ang bagay sa iyo?](#which-one-fits) ang mga detalye.

## Pagpapalit ng iisang login o magkakahiwalay na folder?

**Sa pagpapalit ng login**, iisang hanay lang ng settings, MCP server at kasaysayan ang mayroon, dahil iisa lang ang folder. Mabilis ang pag-switch, at puwedeng gamitin agad ng tumatakbong session ang bagong login, kahit na maaaring pigilan ng mga bagong bersyon ng Claude Code ang session na iyon hanggang makumpirma mo ang pagpapalit ng account. Pero isang account lang ang aktibo sa bawat pagkakataon, para sa lahat ng terminal at editor nang sabay-sabay.

Para makapagpalit, nagtatabi ang tool ng kopya ng login ng bawat iba pang account at isinusulat ito sa lugar ng aktibong login. Tuwing nire-renew ng Claude Code ang isang login, pinapalitan nito ang refresh token, kaya kailangang i-sync ang bawat naka-save na kopya sa mga session na tumatakbo. Kabilang sa mga problemang pinakamadalas ayusin ng mga proyektong ito ang mga account na na-log out, o nangangailangan ulit ng `/login`, pagkatapos ng pag-switch.

**Magkakahiwalay na folder** ang paraang [inilalarawan sa dokumentasyon ng Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Nananatiling naka-log in ang bawat account, at puwede mong patakbuhin nang sabay ang isang work at isang personal na session. Nasa sariling folder ang bawat login, at doon ito nire-renew ng Claude Code gaya ng dati. Ang kapalit: may sariling settings, MCP server at kasaysayan ang bawat folder sa simula, maliban kung i-share ng isang tool ang mga ito.

## Paghahambing ng mga tool

Kinuha mula sa sariling dokumentasyon at source code ng bawat proyekto noong 2026-12-26. Hindi in-install o pinatakbo ang alinman sa ibang tool para sa pahinang ito.

| Tool | Paraan | Sabay-sabay na account | 5-oras at lingguhang usage | Kapag naabot ang limit | Mga platform |
| --- | --- | --- | --- | --- | --- |
| ccam | Magkakahiwalay na folder | Oo | Oo, `ccam usage` | Desktop notification, gamit ang ccam plugin; inililipat ng `ccam next --auto --continue` ang usapan sa account na may pinakamaraming natitira, shared man o hindi ang kasaysayan; ipinapasa ito ng `/ccam:switch` sa account na pinangalanan mo o sa susunod; kusa itong inililipat ng opsyonal na `auto_switch` (Linux, macOS); pinapatakbo ulit ng `ccam --fallback` ang mga `-p` job; ipinapamahagi ng `ccam pick` ang mga worker | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | Desktop app; isang folder bawat account, o mga login na nasa router ng Paradev | Oo | Oo, sa app | Mga Local account: sinisimulan ang mga bagong agent sa una sa order mo na may natitira, at sa tumigil na chat, pipiliin mo ang **Switch account**; mga Managed account: sunud-sunod silang sinusubukan ng router nito | macOS; Linux (experimental) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Pinapalitan ang login; magkakahiwalay na folder gamit ang `cswap run` | Oo, gamit ang `cswap run` | Oo | Pinapalitan ng `cswap auto` ang login sa isang threshold (90% bilang default); nagpapatuloy ang tumatakbong session kapag nakumpirma mo, o nang hindi nagtatanong kung i-off mo ang check na iyon | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Magkakahiwalay na folder; local proxy para sa mga pooled na account | Oo | Bahagya: ang macOS menu bar app nito; para sa mga proxy account, may command at web dashboard din | Nagpapalitan ang mga account na idinagdag sa proxy; hindi ang mga account na may sariling folder | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Magkakahiwalay na folder | Oo | Oo | Pumipili ang mga route ng account na may quota bago magsimula ang `clausona run`, puwedeng maghintay ng reset, at nagbibigay ng magkakaibang account sa mga worker; nananatili ang tumatakbong session | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Pinapalitan ang login; magkakahiwalay na folder gamit ang `clauth start` | Oo, gamit ang `clauth start` | Oo | Opsyonal na fallback chain na nagsi-switch ilang sandali bago ang limit, habang tumatakbo ang terminal app o daemon nito | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Pinapalitan ang login, o mga isolated profile | Oo, gamit ang mga isolated profile | Oo | Inuulit ng `caam run` ang mga non-interactive na command sa ibang account | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Pinapalitan ang login at nagsisilbing wrapper ng `claude` | Hindi, iisang aktibong account | Oo | Pinapalitan ang login, nire-restart ang Claude Code at itinutuloy ang parehong usapan | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Pinapalitan ang login | Hindi | Oo | Opsyonal na pag-switch sa isang threshold | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Pinapalitan ang login | Hindi | Oo | Opsyonal na pag-switch sa 100% | macOS |

Fork ng claude-swap ang ccswap, at namamahala rin ito ng mga Codex login. Binibigyan din ng [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) at [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) ng sariling folder ang bawat account. May ilan sa mga tool na ito na humahawak din ng ibang coding agent, gaya ng Codex o Gemini.

## Presyo at license

| Tool | Presyo | License | Sign-up sa gumagawa |
| --- | --- | --- | --- |
| ccam | Libre, lahat ng feature | MIT | Hindi |
| Paradev | Free plan: desktop app, command line at mga local workspace, na may ilang account. [Mga bayad na plan](https://paradev.com/pricing): ang Pro na $20 kada user kada buwan ($16 kapag taunang bayad) ay may dagdag na remote access, mga phone app, automation at mga cloud workspace; Team $60 ($54 kapag taunang bayad); Ultra $200; Enterprise kapag hiniling | MIT | Oo, gamit ang GitHub o Google, kahit sa Free plan |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Libre | MIT | Hindi |
| CAAM | Libre | MIT na may rider (dagdag na clause) na hindi nagbibigay ng karapatan sa OpenAI o Anthropic | Hindi |
| cux | Libre | GPL-3.0 | Hindi |
| Claude Switcher | Libre | MIT ayon sa README nito; walang license file ang repository | Hindi |

Sa Anthropic binabayaran ang mga Claude subscription mo sa lahat ng kaso. Walang tool sa pahinang ito na may kasamang Claude usage.

## Paghahambing ng bawat feature

Ibig sabihin ng "–", hindi lumalabas ang feature sa dokumentasyon o sa source. Nakasaad sa cell ang mga kondisyon.

| Feature | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Sabay-sabay na account | Oo | Oo | Oo | Oo | Oo | Oo | Oo | Hindi | Hindi | Hindi |
| Kusang naglilipat ng tumatakbong session | Opsyonal, sa limit (Linux, macOS) | Mga Managed account, sa pamamagitan ng router nito | Opsyonal | Mga proxy account | – | Opsyonal | Opsyonal, sa tmux o WezTerm | Oo | Opsyonal | Opsyonal |
| Nagsi-switch ng tumatakbong session bago ang limit | Hindi | – | Oo | – | – | Oo | – | Kapag mas mababa ang threshold | Oo | – |
| Parehong usapan sa susunod na account | Oo, bilang kopya kapag walang shared na kasaysayan | Oo | Oo | Kapag shared ang kasaysayan | Kapag shared ang kasaysayan | Oo | Kapag shared ang kasaysayan | Oo | Oo | Oo |
| Pinapatakbo ulit ang `claude -p` job sa limit | Oo | – | – | – | – | – | Oo | – | – | – |
| Pumipili ng account na may natitira para sa bagong agent o script | Oo, ayon sa usage | Oo, ayon sa order mo | Oo, sa pagpapalit ng login | Mga proxy account | Oo, ayon sa usage | Oo | Oo, ayon sa usage | – | – | – |
| Pagpili kung anong mga item ang shine-share ng mga account | Bawat item, bawat group | Nakatakdang listahan | Settings at kasaysayan | Settings at kasaysayan | Kasaysayan | Lahat o wala | Mga extension, isa-isang item | Iisang folder | Iisang folder | Iisang folder |
| Account bawat project folder | Oo | – | Oo | – | Oo | – | Oo | Oo | – | – |
| Mga API key | Oo | Oo | Oo, maliban sa `cswap run` | Oo | Oo | Oo | Oo | – | – | – |
| Bilang ng token o gastos | Mga token; gastos sa pamamagitan ng ccusage | Pareho | Mga token | Pareho | Pareho | Pareho | Pareho | Mga token | Pareho | – |
| Ibang coding agent | Wala | Codex at marami pa | Wala | Codex, Droid | Codex | Codex | Codex, Gemini at iba pa | – | Wala | Codex |
| Interface bukod sa mga command | Terminal dashboard, menu bar sa pamamagitan ng SwiftBar | Desktop app | Terminal dashboard, menu bar | Web dashboard, menu bar | Terminal dashboard | Terminal dashboard | Terminal at web dashboard | – | Menu bar, mga widget | Menu bar |
| Gumagawa ng git worktree bawat agent | Mga Remote Control session lang | Oo | Mga Remote Control session lang | – | Sa mga plugin nito | – | – | – | – | – |
| JSON output para sa mga script | Oo | Oo | Oo | Oo | Oo | Oo | Oo | Ilang command | – | – |

## Ano ang inaalok ng bawat tool, at mayroon ba nito ang ccam

| Tool | Saan ito kilala | Sa ccam |
| --- | --- | --- |
| Paradev | Isang window para sa maraming agent: worktree bawat task, mga diff at pull request, mga cloud workspace, mga phone app, automation | Ilang account, ang usage nila, shared na setup at kasaysayan: mayroon. Mula sa phone: gamit ang [Remote Control ng Claude Code](/guides/remote-control). Mga worktree, diff, cloud workspace at automation: wala |
| claude-swap | Nagsi-switch bago ang limit; isang Claude Desktop window bawat account; export at import ng mga account | Isang Claude Desktop window bawat account, gamit ang `ccam desktop` (macOS, Windows; experimental). Inililipat lang ang session pagkatapos ng limit; walang export |
| CCS | Mga third-party at local na model, web dashboard, proxy na nagpapamahagi ng mga request | [Mga API key account](/features/api) para sa mga endpoint na nasa format ng Anthropic, terminal dashboard; walang proxy |
| clausona | Mga route na pumipili ng account bawat run, mga MCP server na naka-on o off bawat account, mga plugin na nagpapatakbo ng maraming worker | Pumipili ayon sa usage ang `ccam pick` at `ccam next --auto`, ang mga group ang nagpapasya kung sino ang may mga MCP server, nagpapatakbo ang [`ccam agent`](/features/agent) ng mga subagent sa ibang account |
| clauth | Fallback chain, pagpasa ng prompt sa ibang account mula sa loob ng Claude Code, mga tanong sa permission sa phone | `auto_switch` pagkatapos ng limit, `ccam agent`; sa phone, gamit ang Remote Control |
| CAAM | Maraming agent, pag-retry ng `claude -p`, mga cooldown at health score, sync sa SSH | Nagre-retry gamit ang `--fallback`, at tala ng limit na nilalaktawan ang mga account na puno na; walang ibang agent, walang sync |
| cux | Kusang nagpapatuloy ng tumigil na session, account pool bawat project, pag-retry pagkatapos ng API error | `auto_switch`, at [isang account bawat folder](/features/folder); walang account pool, walang retry pagkatapos ng API error |
| CCSwitcher, Claude Switcher | Usage at pag-switch sa menu bar ng macOS | Usage sa terminal, sa [dashboard](/features/dashboard) at sa status line ng Claude Code, at sa menu bar gamit ang `ccam menubar`, na nangangailangan ng SwiftBar |

## Orca, T3 Code at cc-switch

Marami pang nagagawa ang tatlong desktop app na ito bukod sa pagpapalit ng account, kaya wala sila sa mga table sa itaas. Libre ang lahat, nasa MIT license, at tumatakbo sa macOS, Windows at Linux. Kinuha ito sa sarili nilang documentation at source code noong 2026-12-26; wala sa mga ito ang in-install o pinatakbo.

- Ang **[Orca](https://github.com/stablyai/orca)** ay nagpapatakbo ng maraming uri ng agent sa iisang window, at may app sa phone. Sariling folder ang nakukuha ng bawat Claude account na idinadagdag mo, at sa mga bagong session umaaplay ang pagpili ng ibang account. Ipinapakita nito ang usage ng bawat account, at kaya nitong ilipat ang session sa susunod kapag naabot ang limit; sa Codex ito inilalarawan ng documentation, at sakop din ng source ang Claude. Nagpapadala ito ng usage data gamit ang mga random na identifier maliban kung i-off mo.
- Ang **[T3 Code](https://github.com/pingdotgg/t3code)** ay kumokontrol sa Claude Code, Codex at iba pang agent mula sa desktop, browser o phone. Para sa ikalawang Claude account, gagawa ka ng folder, magla-log in doon gamit ang `CLAUDE_CONFIG_DIR` at idadagdag ito sa settings. Nananatili ang usapan sa folder kung saan ito nagsimula, at sadyang walang awtomatikong pag-switch. Nagpapadala ito ng ilang usage data maliban kung i-off mo.
- Ang **[cc-switch](https://github.com/farion1231/cc-switch)** ay nagpapalit ng provider at model na ginagamit ng Claude Code, Codex at iba pang tool. Kung marami kang Claude subscription, pinapalitan nito ang login ng lahat ng terminal at editor nang sabay-sabay, o nagbubukas ng terminal sa sariling folder ng isang account. Ipinapakita nito ang natitirang quota, at sadyang hindi nagpapalit ng account kapag paubos na ang isa.

Mga account lang ang inaasikaso ng ccam, sa terminal na ginagamit mo na: isi-share nito ang setup nang item-by-item, itinutuloy ang usapan bilang ibang account, at pumipili ng account para sa mga script. Kung app na nakapalibot sa mga agent mo ang gusto mo, piliin ang Orca o T3 Code; kung madalas kang magpalit ng provider at model, cc-switch.

## Paradev o ccam?

Workspace ang Paradev (dating Superset), at launcher ang ccam. Pareho silang kayang magbigay ng sariling folder sa bawat account, magpakita ng 5-oras at lingguhang usage ng bawat account, mag-share ng settings, extension at MCP server, at magtuloy ng usapan bilang ibang account. Magkaiba sila sa mga sumusunod:

- **Saan ka nagtatrabaho.** Nalalapat lang ang order ng account ng Paradev sa mga agent na sinimulan sa pamamagitan ng Paradev: sa app nito, sa mga terminal nito o gamit ang command line nito. Gumagana ang ccam sa anumang terminal at sa mga script, pati sa Windows.
- **Sa limit.** Sa mga Local account, sinisimulan ng Paradev ang mga bagong agent sa una sa order mo na may natitira, at ikaw mismo ang naglilipat ng tumigil na chat. Sa mga Managed account, sunud-sunod silang sinusubukan ng router nito. Pumipili ang ccam ayon sa natitira ng bawat account, pinapatakbo ulit ang mga `claude -p` job gamit ang `--fallback`, at kusa nitong inililipat ang tumigil na session kapag in-on mo ang `auto_switch` (Linux, macOS).
- **Saan napupunta ang mga login.** Nagsisimula sa **Managed** ang form ng Paradev para magdagdag ng account, na iniimbak ang login sa router ng Paradev para gumana rin ito sa mga cloud workspace. Dumadaan na sa router na iyon ang mga request ng Claude Code, ayon sa [mga developer note ng Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), bagaman sinasabi ng FAQ nito na hindi kailanman nagpo-proxy ng mga model call ang Paradev. Pinapanatili ng **Local** ang login sa computer mo. Sa ccam, laging nasa computer mo ang login, at diretso sa endpoint ng account ang mga request.
- **Pag-share.** Nagsha-share ang Paradev ng nakatakdang listahan. Sa ccam, pipili ka bawat item at bawat account.
- **Sign-up at telemetry.** Kailangan ng Paradev ng sign-in at nagpapadala ito ng usage data maliban kung i-off mo. Wala ni isa sa dalawa ang ccam.
- **Lahat ng nasa paligid ng agent.** Nasa Paradev ang mga worktree, diff, pull request, browser, cloud workspace at phone app, at wala ang mga ito sa ccam.

## Paano ginawa ang mga ito

| Tool | Wikang ginamit | Habang tumatakbo ang Claude Code | Kinokopya ang login sa ibang lugar | Ano ang puwedeng i-share ng mga account |
| --- | --- | --- | --- | --- |
| ccam | Go, isang static binary | Wala bilang default: pinapalitan ng ccam ang sarili nito ng `claude` (sa Windows, na hindi iyon puwede, hinihintay nitong lumabas ang Claude Code); kapag naka-on ang `relay` o `auto_switch`, patuloy na tumatakbo ang ccam kasabay ng mga interactive session, at sa `--fallback` at `ccam agent`, nananatili ito bilang parent process | Hindi | Mga group: tinutukoy ng bawat isa ang mga item na shine-share nito at ang mga account nito; puwedeng nasa ilang group ang isang account |
| Paradev | TypeScript, desktop app (Electron) | Ang app at ang background service nito; nagdadagdag ng router ng Paradev ang mga Managed account | Mga Local account: hindi; nakaimbak sa router ang mga Managed account | Nakatakdang listahan mula sa `~/.claude`: settings, `CLAUDE.md`, mga extension, MCP server, kasaysayan |
| claude-swap | Python 3.12+, ini-install gamit ang uv o pipx | Wala sa `cswap run` (sa Windows, hinihintay nito ang Claude Code); patuloy na tumatakbo ang `cswap auto` at ang menu bar app | Oo, kapag pinapalitan nito ang login at papunta sa mga folder ng `cswap run` | Sa `cswap run`: settings, `CLAUDE.md`, skill, command, agent at rule nang magkakasama, hindi ang mga plugin; puwedeng i-off ang kasaysayan; kinokopya ang mga MCP server sa bawat pagsisimula |
| CCS | Node.js 18+ o Bun | Nananatili ang CCS bilang parent process; nagdadagdag ang mga pool ng local proxy | Hindi para sa mga account folder nito; may sariling login ang mga pool | Shared o local bawat account, kasaysayan sa mga context group; kinokopya ang mga MCP server |
| clausona | TypeScript, Node.js 20+ | Dumadaan ang karaniwang `claude` sa isang shell function; nananatiling parent ang Node sa `clausona run`; may background Node process pagkatapos ng bawat paglabas | Hindi, pero ito mismo ang nagre-renew ng mga token ng mga idle na account para mabasa ang usage nila | Lahat maliban sa mga file ng bawat account, mula sa iisang primary; opsyonal ang mga usapan; hindi shine-share ang mga server na idinagdag gamit ang `claude mcp add` |
| clauth | Rust | Sa `clauth start`, nananatili ang clauth bilang parent process; ang terminal app o daemon nito para sa awtomatikong pag-switch | Oo, kapag pinapalitan nito ang login | Ang buong `~/.claude`, o wala |
| CAAM | Go | Depende sa mode; may opsyonal na daemon | Oo, sa vault at shallow mode nito | Depende sa mode: iisang folder, mga piniling extension, o shared na kasaysayan na may magkakahiwalay na settings |
| cux | Go | May wrapper na nananatili sa paligid ng `claude` | Oo | Lahat: iisang folder |
| CCSwitcher, Claude Switcher | Mga macOS app (Swift, Python) | Ang menu bar app | Oo | Lahat: iisang folder |

## Bilis at laki

Ang ccam lang ang sinukat para sa pahinang ito. Ang iba pang numero ay inilalathala ng bawat proyekto at magkakaiba ang sinusukat ng mga ito, kaya hindi nito nire-rank ang mga tool. Ang laki ng download ay mula sa pinakabagong release noong 2026-12-26.

| Tool | Inilalathalang bilis | Download |
| --- | --- | --- |
| ccam | Mga 4 ms ang naidadagdag sa bawat pagsisimula | 4 hanggang 5 MB |
| Paradev | – | 240 hanggang 275 MB |
| claude-swap | – | Python package; kailangan ng Python |
| CCS | – | npm package; kailangan ng Node.js o Bun |
| clausona | 0.1 segundo o higit pa kapag nagsimula ang clausona mismo; karaniwang nagsisimula ang karaniwang `claude` mula sa naka-cache na script nang wala ito | 1.5 MB; kailangan ng Node.js |
| clauth | – | 21 hanggang 30 MB |
| CAAM | Mga 50 ms para mag-switch ng login | 11 hanggang 12 MB, compressed |
| cux | Mga 2 segundo para i-restart ang Claude Code sa susunod na account | 6.5 hanggang 7 MB |
| CCSwitcher | – | 7.5 MB |
| Claude Switcher | – | 16 MB |

## Saan magaling ang ccam

### Nananatili ang mga login kung saan inilagay ng Claude Code

Hindi kailanman kinokopya ng ccam ang isang Claude login mula sa isang lugar papunta sa iba. Nananatili ang login ng bawat account sa sarili nitong folder, o sa macOS, sa sariling Keychain item ng folder na iyon, at ang Claude Code ang nagre-renew nito. Walang naka-save na kopya na puwedeng mawala sa sync. Ginagamit pa rin ng dati nang `~/.claude` na inirehistro gamit ang `ccam import` ang Keychain item na ginagamit ng karaniwang `claude`, kaya naka-sign in ito alinman ang gamitin mo.

Nire-renew lang ng ccam ang expired na token sa dashboard at gamit ang `ccam usage --refresh`. Para sa login sa macOS Keychain, sandali nitong sinisimulan ang Claude Code at ipinapa-renew rito ang token. Ang anumang ibang login, mismong ccam ang nagre-renew, maliban sa na-import na `~/.claude`: kumukuha muna ito ng lock, at tumatanggi ito habang tumatakbo ang account na iyon, paano man sinimulan ang Claude Code (kasama ang mga background session at ang daemon nila), at habang nire-renew ng Claude Code mismo ang login na iyon. Kaya hindi nito pinapalitan ang token habang may session na gumagamit nito.

### Bilang default, walang tumatakbo sa pagitan mo at ng Claude Code

Isang file lang ang binabasa ng ccam, sinusuri ang mga link, saka pinapalitan ang sarili ng `claude` (`exec`). Bilang default, walang ccam process, wrapper, proxy o daemon habang nagtatrabaho ka: sa Claude Code ang standard input, mga signal at exit code, at diretso sa Anthropic ang mga request nito. Hindi puwedeng palitan ang isang process sa Windows, kaya roon, sinisimulan ng ccam ang Claude Code sa parehong console at hinihintay ang exit code nito, nang walang ibang ginagawa. Kapag may `relay = true` o `auto_switch = true`, patuloy ring tumatakbo ang ccam sa ganoong paraan kasabay ng mga interactive session, para maituloy nito ang usapan sa ibang account; diretso pa rin sa Anthropic ang mga request ng Claude Code.

Mga 4 ms ang naidadagdag ng pagsisimula ng account sa ganitong paraan, wala pang 6 ms sa 95th percentile, at 12 MB ang pinakamataas na memory ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) gamit ang hyperfine, 300 run). Sa parehong laptop, 13 ms na ang pagsisimula ng Python interpreter lang, at 31 ms ang Node.js, bago pa may gawin ang isang program.

### Ang mga group ang nagpapasya kung ano ang shine-share

Limang magkakahiwalay na item ang mga MCP server, `settings.json`, `CLAUDE.md`, mga extension (agent, command, skill, plugin) at kasaysayan ng usapan. Tinutukoy ng isang group ang mga item na shine-share nito at ang mga account na kasali rito. Kaya puwedeng mag-share ng kasaysayan ang dalawang work account sa group na `work` habang may sariling kasaysayan ang isang personal na account, at iisang hanay ng MCP server ang ginagamit ng tatlo sa pamamagitan ng `default`. Ina-update ng `ccam group set work --add memory` ang bawat account sa group sa iisang plano; ganoon din ang ginagawa ng [dashboard](/features/dashboard) gamit ang mga checkbox, at kinukulayan nito ng abo ang item na nakukuha na ng isang account mula sa ibang group.

- Ipinapasa ang mga MCP server gamit ang `--mcp-config` sa pagsisimula, kaya bilang default, hindi ginagalaw ng pagsisimula ang `.claude.json`, ang file na isinusulat ulit ng Claude Code habang tumatakbo ito. Nagsusulat lang doon ang ccam sa mga hakbang na nagsasabi nito, habang hawak ang lock ng Claude Code at may backup: para sa Remote Control matapos magtanong, kapag umalis o muling sumali ang isang account sa pag-share ng MCP, kapag binago ng `ccam mcp` ang mga server na kinopya roon, kapag kinopya mo ang mga server mula sa `~/.claude`, at para sa `ccam mcp import`. Isang beses lang nagdadagdag ang `ccam mcp add` ng server para sa buong group.
- Mga link papunta sa group folder ang iba pang item, kaya agad na lumalabas sa ibang account ang pagbabagong ginawa sa isa. Walang kinokopya sa pagsisimula.
- Hindi kailanman shine-share ang mga login, ang `.claude.json` at ang state habang tumatakbo.

### Ipinapakita muna at bina-back up ang bawat pagbabago

Nagpi-print ng plano ang `ccam group` at `ccam migrate`, at nagtatanong muna ang mga ito bago maglipat ng kahit ano. Kapag magkaiba ang isang file sa account at sa group nito, ikaw ang pipili: panatilihin ang sa group, gamitin ang sa iyo, o pagsamahin ang JSON. Sa loob ng mga folder, nananatili ang kopya ng group, at binabanggit ng plano ang mga file na magkaiba. Napupunta sa `.ccam-backup/<time>/` ang mga orihinal, ina-log out ang inalis na account at napupunta ang folder nito sa trash folder, at pinapalitan ang mga file sa iisang rename, kaya naiiwan ang lumang file kapag naantala ang pagsulat. Ipinapakita ng `--dry-run` ang gagawin ng pagsisimula, pag-share, pag-migrate, mga shortcut, update at pag-aayos. Inaayos ng `ccam doctor --fix` ang mga sirang link at permission.

### Ang parehong usapan sa susunod na account

Sabay-sabay na tinitingnan ng `ccam next --auto --continue` ang usage ng bawat account, binubuksan ang may pinakamaraming natitira, at itinutuloy ang usapan. Kapag shared ang kasaysayan, iisang usapan ito; kung hindi, kinokopya ito ng Claude Code sa bagong account (`--resume <file> --fork-session`), at sinasabi ng ccam kung ilang token ang babasahin ulit ng unang sagot.

Kapag pinahinto ng limit ang isang session, nagpapakita ng notification ang hook ng ccam plugin sa mga terminal na may suporta rito, at ipinapasa ng `/ccam:switch` ang usapan. Bilang default, ikaw ang nagpapasya kung kailan magsi-switch. Kapag naka-on ang `auto_switch` (Linux, macOS), ang ccam na ang naglilipat ng session, pero pagkatapos lang itong pahintuin ng Claude Code sa limit, at sa account lang na kauri ng iniiwan nito: ibang seat ng parehong organisasyon, o ibang personal na plan ([mga detalye](/features/auto-switch)).

Walang nagbabantay sa usage mo sa background, at bilang default, nananatili sa iisang Team o Enterprise na organisasyon, o sa mga personal na plan, ang mga pagpili ayon sa usage, basta alam ng ccam ang plan ng dalawang account, kaya hindi aksidenteng mapupunta sa pribadong account ang usapan ng kompanya. Sa `ccam statusline`, iminumungkahi ng status line ang command kapag umabot na sa 90% ang isang account.

Hindi puwedeng maghintay sa iyo ang mga script, kaya ang `ccam --fallback work -p "…"` ang nagsi-switch para sa kanila: kapag naabot ng account ang limit nito, pinapatakbo ulit ang parehong command bilang account na may pinakamaraming natitira, at ang output lang ng run na natapos ang ipi-print. Ipinapasa nang walang pagbabago ang pagpalyang hindi dahil sa usage limit. Sa mga parallel worker, binibigyan ng `ccam pick` ang bawat isa ng ibang account na may natitira, at lumalabas ang dalawa na may code 75 kapag wala nang account na may natitira.

### Ang tamang account sa bawat folder

Sa `ccam folder work ~/code/company`, `work` ang gagamitin ng bawat pagsisimula na walang pangalan ng account sa loob ng folder na iyon, habang nananatili sa default na account ang iba mo pang project. Nasa parehong `config.toml` na binabasa ng bawat pagsisimula ang setting, kaya hindi ito nagdadagdag ng oras.

### Iisang binary, sinusuring download

Static binary ang ccam na mga 12 MB, at walang runtime na kailangang i-install, para sa Linux, macOS at Windows. Sinusuri ng mga install script (`install.sh`, `install.ps1`) at ng `ccam update` ang bawat download laban sa mga SHA-256 checksum ng release, at laging nagtatanong muna ang ccam bago mag-update. Wala itong telemetry. Ito lang ang mga request na ginagawa nito: mga usage lookup sa Anthropic para sa mga account mo, nang sabay-sabay, na may 3 segundong timeout at 60 segundong cache; ang pag-renew ng mga expired na login sa dashboard at gamit ang `ccam usage --refresh`; ang pagtingin ng dashboard sa GitHub kung may mas bagong release kapag binuksan ito; at ang mga download na hiniling mo. Sa `usage_source = "claude"`, dumadaan sa Claude Code kahit ang mga lookup na iyon, at walang token na ipinapadala ang ccam.

## Kung saan mas marami ang nagagawa ng ibang tool

- Buong workspace ang Paradev: gumagawa ito ng mga worktree, nagpapakita ng mga diff at pull request, nagpapatakbo ng mga agent sa cloud at may mga phone app. Claude Code lang ang pinapatakbo ng ccam.
- Kayang palitan ng claude-swap, clauth at CCSwitcher ang login sa ilalim ng tumatakbong session bago maabot ng account ang limit nito, at bilang default, nire-restart ng cux ang session sa susunod na account. Nagsi-switch ang ccam ng mga `-p` run gamit ang `--fallback`, at kusa lang nitong inililipat ang interactive session kapag naka-on ang `auto_switch` (Linux, macOS), at pagkatapos lang itong pahintuin ng Claude Code sa limit; kung hindi, ikaw ang maglilipat nito, sa tulong ng notification sa limit at ng `/ccam:switch`.
- Sa Windows na walang Developer Mode, nagshe-share ang ccam ng mga folder pero hindi ng mga indibidwal na file gaya ng `settings.json` (kaya mga MCP server at extension lang ang shine-share ng unang `ccam add`); kinokopya naman ng claude-swap at CCS ang mga iyon doon.
- May sariling macOS menu bar app ang CCSwitcher, Claude Switcher, claude-swap at CCS; nangangailangan ng SwiftBar ang menu ng ccam.
- Namamahala rin ang Paradev, CCS, clausona, CAAM, clauth, ccswap at Claude Switcher ng Codex at iba pang coding agent.
- Ino-on at ino-off din ng clausona ang mga MCP server bawat account (sa ccam, mga group ang nagpapasya niyan), ito mismo ang sumusubaybay sa gastos ng local token (binibilang ng ccam ang mga token gamit ang `ccam tokens` at ipinapaubaya ang gastos sa [ccusage](https://ccusage.com): `ccam ccusage`), at may kasama itong mga Claude Code plugin na nagpapatakbo ng maraming worker sa tmux at iba pang terminal.
- Nai-install ang CAAM, CCSwitcher at Claude Switcher gamit ang Homebrew, at pinipirmahan ng clauth at CAAM ang mga release checksum nila. Nai-install din ang ccam gamit ang Homebrew, at sinusuri nito ang mga checksum nang walang pirma.

## Alin ang bagay sa iyo?

Walang tool na pinakamainam para sa lahat. Para sa pagpapatakbo ng ilang Claude Code account mula sa terminal, ccam ang inirerekomenda namin, at kami ang gumawa nito, kaya ihambing ang mga table sa sarili mong pangangailangan.

- **ccam**: magkakatabing account, iisang shared na setup, ang parehong usapan sa susunod na account at, bilang default, walang tumatakbong kasabay ng Claude Code. Libre, walang sign-up, sa Linux, macOS at Windows.
- **Paradev**: iba't ibang uri ng agent sa iisang desktop app, na may mga worktree at code review, sa macOS. Libre para sa local na trabaho; bayad ang remote access, mga phone app at ang cloud.
- **claude-swap, clauth o CCSwitcher**: tumatakbong session na nagpapalit ng account bago ang limit. Kayang patakbuhin nang magkakatabi ang mga account ng claude-swap at clauth; menu bar app sa macOS ang CCSwitcher na may iisang aktibong account.
- **CCS**: mga third-party at local na model sa tabi ng mga Claude account mo, at Codex.
- **clausona, clauth o CAAM**: pati mga Codex account, na pinamamahalaan mula sa terminal.
- **[Mga simpleng shell alias](/compare/aliases)**: dalawang account na walang shine-share.

Kung puwede kang gumamit ng higit sa isang account, nakadepende iyan sa terms na sumasaklaw sa bawat isa. Basahin muna ang mga iyon bago ka magsimula.

**Mga seat ng Team at Enterprise.** Lumilipat din ang awtomatikong pagpili ng account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ang `n` sa dashboard at, kapag in-on mo na, ang [`auto_switch`](/features/auto-switch)) sa pagitan ng mga seat ng iisang Claude Team o Enterprise na organisasyon, at maaaring labag ito sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.
