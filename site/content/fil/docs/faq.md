---
title: "Mga madalas itanong"
metaTitle: "ccam FAQ: maraming Claude Code account"
description: "Mga sagot tungkol sa ccam, mga Claude Code account, usage limit, pag-share, privacy at mga suportadong system."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## Opisyal bang tool ng Anthropic ang ccam?

Hindi. Hindi opisyal na open-source project ang ccam: wala itong kaugnayan sa Anthropic, at hindi ito inendorso ng Anthropic. Ginagamit nito ang setting na `CLAUDE_CONFIG_DIR` na [nakadokumento sa Claude Code](https://code.claude.com/docs/en/env-vars) para sa pagpapatakbo ng maraming account nang sabay.

## Puwede ba akong gumamit ng maraming Claude Code account?

Nakadepende iyan sa terms ng bawat account at, sa mga work account, sa patakaran ng organisasyon mo: ang [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) ng Anthropic para sa Pro at Max, ang [Commercial Terms](https://www.anthropic.com/legal/commercial-terms) nito para sa Team at Enterprise, at ang [Usage Policy](https://www.anthropic.com/legal/aup) nito para sa lahat. Basahin muna ang mga ito bago ka gumamit ng maraming account. Hindi tinataasan, pinagsasama o itinatago ng ccam ang mga limit ng isang account, at humihinto pa rin ang bawat account sa sarili nitong limit. Inililipat nito ang trabaho mo sa isa pa sa mga account mo kapag hiniling mo, o kusa sa limit kapag in-on mo ang [`auto_switch`](/features/auto-switch) (Linux at macOS). Alamin muna kung pinapayagan iyon para sa mga account mo bago mo ito gamitin; ikaw ang magpapasya.

**Mga seat ng Team at Enterprise.** Lumilipat din ang awtomatikong pagpili ng account (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), ang `n` sa dashboard at ang [`auto_switch`](/features/auto-switch) kapag in-on mo ito) sa pagitan ng mga seat ng iisang Claude Team o Enterprise na organisasyon. Ayon sa help center ng Anthropic, "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (nakatalaga sa iisang partikular na tao ang bawat seat ng Team plan, at siya lang ang puwedeng gumamit nito) at "Users can't route their work through another user's account to use that user's remaining usage" (hindi puwedeng idaan ng mga user ang trabaho nila sa account ng ibang user para magamit ang natitirang usage ng user na iyon) ([mga Team plan](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); ganoon din sa [mga Enterprise plan](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Kaya maaaring labag sa terms ng Anthropic ang paggamit ng awtomatikong pagpili sa pagitan ng mga seat. Ikaw ang magpapasya kung gagamitin mo ito roon: magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito. Saklaw ng talata sa itaas ang mga personal na plan (Pro, Max).

## Nalulusutan ba ng ccam ang mga usage limit?

Hindi nito nilalampasan ang sariling limit ng alinmang account: nananatili sa bawat account ang mga limit nito at doon ito humihinto, at hindi tinataasan, pinagsasama o itinatago ng ccam ang mga iyon. Ipinapakita ng ccam ang mga limit, at hinahayaan ka nitong magpatuloy sa isa pa sa mga account mo kapag naubos ang isa; kapag naka-on ang `auto_switch`, kusa nitong ginagawa iyon (tingnan ang susunod na tanong). Sa pagitan ng mga seat ng iisang Team o Enterprise na organisasyon, natitirang usage ng ibang seat ang nagagamit kapag doon ka nagpatuloy, at ipinagbabawal iyon ng help center ng Anthropic kapag seat ito ng ibang user (tingnan ang Mga seat ng Team at Enterprise sa itaas).

## Kaya bang kusang mag-switch ng account ang ccam kapag naabot ng session ang limit nito?

Oo, pero kailangan mo muna itong i-on. Kapag may `auto_switch = true` sa itaas ng `~/.config/ccam/config.toml` (Linux at macOS; naka-off bilang default at experimental), at pinahinto ng Claude Code ang isang interactive session (na sinimulan ng ccam) sa 5-oras, lingguhan, Opus, Sonnet o Fable na limit, tinatapos ng ccam ang session at itinutuloy ang usapan bilang isa pa sa mga account mo na may natitira: ibang seat ng parehong Team o Enterprise na organisasyon, o ibang personal na plan (Pro, Max). Hindi ito kailanman nagsi-switch bago ang limit, hindi nito binabantayan ang usage mo sa background, at hindi nito inilalabas o ipinapasok ang trabaho sa isang Team o Enterprise na organisasyon.

Sa mga seat, inililipat nito ang trabaho mo mula sa isang seat papunta sa iba, at maaaring labag iyon sa terms ng Anthropic (tingnan ang Mga seat ng Team at Enterprise sa itaas). Sa mga personal na plan, hindi ito malinaw na tinutugunan ng terms ng Anthropic: ipinagbabawal ng Consumer Terms ang pag-access sa Services "through automated or non-human means" (sa awtomatiko o hindi pantaong paraan) maliban kung tahasang pinapayagan ito ng Anthropic, at nagpapadala ang bawat paglipat ng isang mensahe sa ngalan mo. Ikaw ang magpapasya kung io-on mo ito.

Nakalista sa [`auto_switch`](/features/auto-switch) ang bawat kondisyon at kung ano ang kapalit ng isang paglipat.

## Paano gumamit ng dalawang Claude Code account sa isang computer?

Bigyan ng sariling configuration folder ang bawat account gamit ang `CLAUDE_CONFIG_DIR`. Ginagawa ito ng ccam para sa iyo: patakbuhin ang `ccam add` para sa bawat account, saka simulan ang mga ito gamit ang `ccam personal` at `ccam work`, o gamit ang mga shortcut na ikaw mismo ang nagpangalan, gaya ng `ccwork`. Ginagabayan ka ng [Unang setup](/docs/quick-start) sa bawat hakbang, at ipinapakita rin ng [gabay](/guides/multiple-claude-code-accounts) kung paano ito gagawin nang mano-mano.

## Paano ko itutuloy ang usapan sa ibang account?

Patakbuhin ang `ccam next --continue` sa folder: dinadala nito ang huling usapan sa folder papunta sa susunod na account (`--auto` para sa account na may pinakamaraming natitira). Sa loob ng Claude Code, ganoon din ang ginagawa ng `/ccam:switch` mula sa [ccam plugin](/docs/install#claude-code-plugin) para sa kasalukuyang session. Kapag nagshe-share ng kasaysayan ng usapan ang dalawang account (`ccam group set default --add history`, o sa sarili nilang group: `ccam group add pair --items history --members work,side`), mismong usapang iyon ang binubuksan ng bagong account; kung hindi, kinokopya ito ng Claude Code sa kasaysayan ng bagong account. Idagdag ang `--brief` para simulan ang bagong account sa maikling buod sa halip na sa buong usapan. Nasa [Pagpapatuloy sa limit](/features/next) ang bawat option.

## Nakikita o ipinapadala ba ng ccam ang login ko?

Hindi kailanman shine-share o kinokopya ng ccam ang Claude login mo sa pagitan ng mga account, at hindi rin nito kinokopya ang mga sign-in ng mga MCP server. Binabasa lang nito ang access token ng isang account para kunin sa usage endpoint ng Anthropic ang usage ng account na iyon: para sa `ccam usage`, sa dashboard, sa `ccam doctor` at sa awtomatikong pagpili (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback`, at `auto_switch` kapag naabot ng session ang limit nito). Nire-renew lang nito ang expired na token sa dashboard at gamit ang `ccam usage --refresh`, at ipinapa-renew nito sa Claude Code ang login na nasa macOS Keychain. Sa `usage_source = "claude"`, wala itong ipinapadalang token kahit saan, at binabasa lang nito ang naka-store na login (ang file, o ang entry sa macOS Keychain) para malaman kung gumagana pa ito. Binabasa ng `ccam ext` at `ccam doctor` ang mga pangalan ng mga MCP sign-in ng isang account, pero hindi ang mga token nito. Walang telemetry ang ccam. Bukod sa mga lookup na iyon, iisa lang ang request na kusa nitong ginagawa: ang pagtingin ng dashboard sa GitHub kung may mas bagong release ng ccam, na walang dalang anumang impormasyon tungkol sa iyo o sa mga account mo.

## Paano mag-sign in sa remote server?

Patakbuhin ang `ccam add` o `ccam login <name>` sa SSH session gaya ng dati. Sa server naghihintay ang Claude Code ng sign-in, kaya mapupunta ang browser sa computer mo sa page na `http://localhost:<port>/callback?code=…` na hindi naglo-load. Kopyahin ang address na iyon mula sa browser at i-paste sa terminal: ipapasa ito ng ccam sa Claude Code sa server, at tatapusin nito ang sign-in. May one-time code ang address, kaya huwag itong ibigay kaninuman.

## Saan nakaimbak ang mga account ko?

Sa `~/.local/share/ccam/profiles/<name>/`, isang folder bawat account. Sa macOS, sa Keychain iniimbak ng Claude Code ang login mismo, sa pangalang hinango sa folder na iyon, kaya hindi binabago ng `ccam rename` ang lumang pangalan ng folder doon.

## Ano ang mangyayari sa dati kong ~/.claude?

Wala, maliban kung patakbuhin mo ang `ccam import` o `ccam migrate`. Inirerehistro ng import ang folder kung nasaan ito, kaya parehong account at settings pa rin ang ginagamit ng karaniwang `claude` at ng `ccam <name>`. Kinokopya naman ng `ccam migrate` ang settings, `CLAUDE.md`, mga extension at MCP server nito sa shared na group na `default`, at binabasa lang nito ang folder.

## Aling mga system ang sinusuportahan ng ccam?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine at iba pa), macOS, at Windows 10 at 11, native man o sa loob ng WSL. Sa Windows, kailangan ng Developer Mode para ma-share ang mga file gaya ng `settings.json`. Gumagana ang mga shared na folder kahit wala ito, pero kapag wala ito, ginagawa ng unang `ccam add` ang group na `default` na mga MCP server at extension lang ang laman ([pag-share sa Windows](/features/share#on-windows)).

## Bakit sa iisang account lang lumalabas ang isang MCP server?

Sa account na iyon lang iniimbak ang mga server na idinagdag sa loob ng session gamit ang `claude mcp add`, at kung walang `-s user`, sa kasalukuyang folder lang. Sasabihin ito sa iyo ng ccam sa susunod mong pagsisimula ng account, at ipinapakita ang mga ito ng `ccam mcp list` at `ccam ext`. Ilipat ang server sa shared na group gamit ang `ccam mcp import <account> <server>`.

## Pinapabagal ba ng ccam ang Claude Code?

Mga 4 millisecond ang naidadagdag kapag sinimulan ang Claude Code gamit ang ccam, ayon sa sukat ng `scripts/perf-check.sh` sa isang laptop. Isang maliit na file ang binabasa ng ccam, sinusuri nito ang mga shared na link, saka nito pinapalitan ang sarili ng `claude`, kaya bilang default, hindi ito tumatakbo habang nagtatrabaho ka. Sa Windows, hindi puwedeng palitan ang isang process, kaya roon, sinisimulan ng ccam ang Claude Code at hinihintay ito, nang walang ibang ginagawa. Kapag naka-on ang `relay` o `auto_switch`, patuloy ring tumatakbo ang ccam sa ganoong paraan kasabay ng bawat interactive session, para maituloy nito ang usapan sa ibang account.

## Paano i-update ang ccam?

Patakbuhin ang `ccam update`. Dina-download nito ang pinakabagong release, sinusuri ang checksum nito, at pinapalitan ang file na `ccam`; sinasabi lang ng `ccam update --check` kung may mas bagong release. Sinasabi rin ng dashboard kapag may mas bagong release, at ini-install ito ng `U` matapos magtanong; hindi kailanman kusang nag-a-update ang ccam. Kung in-install mo ang `.deb` package, i-install na lang ang bagong `.deb` gamit ang apt. Tingnan ang [pag-update](/docs/install#update).

## Paano i-uninstall ang ccam?

Patakbuhin ang `ccam uninstall`. Inililista muna nito ang mga aalisin at nagtatanong, saka nito inaalis ang bawat account (na ina-log out muna), ang mga shortcut command, ang `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` at ang command na `ccam`. Naiiwan ang in-import na `~/.claude`, na may kopya ng lahat ng shine-share nito sa mga group. Tingnan ang [pag-uninstall](/docs/install#uninstall).
