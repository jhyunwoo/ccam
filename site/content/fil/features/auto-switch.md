---
title: "Awtomatikong pag-switch"
description: "Kung naka-on ang auto_switch, ililipat ng ccam sa ibang account mong may natitira ang Claude Code session na huminto sa usage limit at doon itutuloy ang usapan."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Kapag may `auto_switch = true` (Linux at macOS), kusang inililipat ng ccam sa ibang account ang session na pinahinto ng Claude Code sa usage limit, at doon nagpapatuloy ang usapan nang hindi ka na nagta-type ng command. Naka-off ito bilang default at eksperimental pa, at baka lumabag sa terms ng plan mo ang pag-on nito ([sa ibaba](#anthropic-s-terms)). Kapag hindi ito naka-on, ikaw mismo ang magsi-switch gamit ang `ccam next --continue` o `/ccam:switch` ([Pagpapatuloy sa limit](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Mga seat ng Team at Enterprise.** Sa mga seat ng Team at Enterprise, inililipat ng `auto_switch` ang trabaho mo sa ibang seat ng parehong organisasyon, na maaaring lumabag sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.

## Paano ito i-on

1. I-on ang [ccam plugin](/docs/install#claude-code-plugin) sa bawat account, at gumamit ng Claude Code 2.1.214 o mas bago, na nagpapasa ng process ID nito sa hook ng plugin (`CLAUDE_PID`).
2. Sa [dashboard](/features/dashboard), buksan ang tab na Settings, piliin ang `auto_switch`, pindutin ang `Enter` at kumpirmahin; o idagdag mismo ang setting sa itaas ng `config.toml`, bago ang unang `[[group]]`, `[[profile]]` o `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Simulan sa ccam ang mga bagong session: sa `ccam <name>`, sa isang shortcut o sa dashboard. Ino-on ng `auto_switch` ang [relay](/features/next#relay), kaya patuloy na tumatakbo ang ccam kasabay ng bawat interactive session sa halip na palitan ang sarili nito ng Claude Code. Isang naghihintay na ccam process bawat session ang kapalit nito.
4. Patakbuhin ang `ccam doctor`. Habang naka-on ang `auto_switch`, nagbababala ito tungkol sa mga account na walang ccam plugin at sa mga bersyon ng Claude Code na mas luma sa 2.1.214, at kapag seat ang account, inuulit nito ang patakaran ng Anthropic sa mga seat ([mga pagsusuri](/features/doctor)).

Sa Windows, hindi pinapansin ang setting na ito, at sinasabi iyon ng `ccam doctor`. Pero doon, kapag may `relay = true`, naililipat pa rin ang usapan sa ibang account gamit ang `/ccam:switch` at `/exit`.

## Ano ang nangyayari sa limit

1. Pinapahinto ng Claude Code ang isang turn sa usage limit. Pumipili ang hook ng plugin ng ibang account na may natitira, at tinatapos nito ang Claude Code.
2. Nagpapakita ng desktop notification ang ccam na tumatakbo kasabay ng session (sa mga terminal na sumusuporta rito), gaya ng `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. Ipi-print ng ccam ang unang linya ng halimbawa sa itaas, at pinapatakbo nito ang `ccam next --continue` para sa session na iyon bilang napiling account. Ang command na iyon ang nagpi-print ng dalawa pang linya, at sinisimulan nito ang Claude Code dala ang mga option, permission mode, effort level at agent ng session, gaya ng ginagawa ng relay.
4. Nagsisimula ang bagong session sa isang nakapirming mensahe. Ito lang ang mensaheng ipinapadala ng paglipat sa ngalan mo (walang ipinapadala ang paglipat pagkatapos ng `/ccam:switch`):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Kapag isang subagent ang umabot sa limit, ito naman ang mensahe, dahil huminto kasama ng lumang session ang mga subagent, workflow at background command:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Kapag naabot din ng bagong account ang limit nito, ganoon din ang nangyayari doon. Dahil sa mga tala ng limit, hindi bumabalik ang sunud-sunod na paglipat sa account na hindi pa nagre-reset, kaya kapag puno na ang lahat ng account, nananatili ang session sa huling account.

Para pigilan ang paglipat na nagsimula na, pindutin ang Ctrl+C habang nagsasara ang Claude Code: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Kailan inililipat ng ccam ang session

Inililipat lang ng ccam ang session kapag totoo ang lahat ng ito:

1. Sinimulan ng ccam ang session sa isang terminal nang walang [`--no-auto-switch`](#keep-one-session-on-its-account), at tumatakbo pa rin ang ccam kasabay ng session. Totoo ito sa mga interactive session na sinimulan mo pagkatapos i-on ang `auto_switch`. Kapag sinimulan ang session bago noon, o sa ilalim ng mas lumang ccam, nagtatapos sa ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` ang notification na nakukuha nito. Hindi kailanman inililipat ang mga session na walang nagbabantay (mga `-p` run at background session), ang `claude remote-control`, at ang Claude Code na sinimulan nang walang ccam.
2. Naka-on ang ccam plugin sa account, at Claude Code 2.1.214 o mas bago ang pinapatakbo nito.
3. Isinulat ng Claude Code sa usapan ang tinanggihang request, kasama ang oras ng reset, para sa 5-oras, lingguhan, Opus, Sonnet o Fable na limit ng account na iyon.
   - Kapag naubos na ng isang Fable model ang lingguhang allowance nito, sinasabi ng Claude Code ang `You've hit your Fable limit` o `You're out of usage credits`, at ang lingguhang window ng Fable ang tinutukoy ng tinanggihang request. Iyon ang Fable limit, at kailangang may natitira pa ang susunod na account sa sarili nitong lingguhang window ng Fable.
   - Hindi kailanman naglilipat ng session ang spend limit, ang pagkaubos ng usage credits sa anumang ibang request, ang pagpapahintong itinakda ng isang organisasyon, ang throttle ng server at ang rate limit ng isang API key.
   - Binibilang ang limit ng subagent o workflow agent, kahit naghihintay lang dito ang pangunahing usapan. Kapag lingguhang limit iyon ng Opus, Sonnet o Fable, lumilipat lang ang session kung sa model na iyon mismo tumatakbo ang usapan.
4. Alam ng ccam ang plan ng account, mula sa `.claude.json` nito o sa itinala ng `ccam login`. Kung hindi, nagtatapos ang notification sa `ccam does not know personal's plan, so auto_switch leaves this session.`
5. Hindi nakakonekta sa Remote Control ang session. Bilang ibang account, hindi na muling kokonekta ang session sa app na ginagamit mo para kontrolin ito, kaya nananatili ito, at sinasabi iyon ng notification.
6. Magre-reset ang limit nang higit sa 15 minuto mula ngayon. Kapag mas maikli ang hihintayin, ipinauubaya ng ccam ang session sa Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Wala ka pang na-type na prompt mula nang maabot ang limit.
8. May natitira ang ibang account ([sa ibaba](#which-account-it-moves-to)).

## Saang account ito lumilipat

Pumipili ang ccam gaya ng [`ccam next --auto`](/docs/account-selection#choosing-by-usage), gamit ang `auto_max_usage`, `auto_strategy` at ang model ng usapan, sa mga account na kauri ng iniiwan mo: ibang seat ng parehong Team o Enterprise na organisasyon, o ibang personal na plan (Pro o Max). Walang epekto rito ang `cross_org` at `--cross-org`. Dapat ding naka-log in ang account gamit ang login na kayang i-renew ng Claude Code, may plan na kilala ng ccam, naka-off ang usage credits, nagtiwala na sa folder na ito sa Claude Code, at, kapag tumatakbo bilang agent ang usapan, nagshe-share ng agent na iyon. Nakalista sa [Paano pumipili ng account ang ccam](/docs/account-selection#when-auto-switch-chooses) ang bawat kondisyon.

Itinuturing na puno ang window na may [tala ng limit](/features/usage#the-limit-record), at nahuhuli sa iba ang account na nilipatan ng ibang session sa nakaraang 2 minuto.

## Kapag walang paglipat

Kapag walang ibang account na may natitira, walang inililipat: ang Claude Code ang bahala sa limit gaya ng dati, naghihintay sa session o nag-aalok ng mga pagpipilian nito. Sinasabi ng notification kung aling account ang unang luluwag, halimbawa `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Para sa mga seat, `None of your other accounts in Acme has room now` ang sinasabi nito.

Kapag hindi pumasa sa mga huling kondisyon sa itaas ang bawat account na may natitira, binabanggit ng notification ang account at ang dahilan:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Nalalaman ng hook na tumatakbo bilang agent ang usapan mula sa setting na `agent`, o mula sa hilerang tumutukoy sa agent, na isinusulat ng Claude Code sa usapan paminsan-minsan at kapag natapos ang session. Kung ang `--agent` pa lang ng session ang tumutukoy rito, at hindi shine-share ng napiling account ang mga agent, walang sinisimulan ang `ccam next --continue` at pinapanatili nito ang tala. Sinasabi naman ng ikalawang desktop notification ang ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Idinadagdag pa ng error sa standard error: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Panatilihin ang isang session sa account nito

Nire-restart ng paglipat ang Claude Code, at humihinto ang mga agent at workflow na tumatakbo sa sandaling iyon. Para sa trabahong kailangang manatili sa iisang session sa iisang account, gaya ng mahabang security scan, simulan ang session nang may `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Inilalagay ang option bago ang pangalan ng account, kaya hindi ito matatanggap ng shortcut gaya ng `ccwork`; gamitin na lang ang `ccam --no-auto-switch work`. Para lang ito sa session na iyon: naka-on pa rin ang `auto_switch` para sa iba. Hindi mo ito maidadagdag sa session na tumatakbo na: i-type ang `/exit`, saka ituloy ang usapan gamit ang ikalawang command.

Sa usage limit, nananatili ang session kung nasaan ito, at sinasabi iyon ng notification: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Pagkatapos, ang Claude Code na mismo ang humahawak sa limit; mula sa bersyon 2.1.234, naghihintay ito sa session at nagpapatuloy pagkatapos ng 5-oras na reset, maliban kung nakakonekta ang session sa Remote Control: kung ganoon, magpadala ng prompt pagkatapos ng reset. Itinatala ng ccam ang limit gaya ng dati, kaya nilalaktawan ng mga awtomatikong pagpili ang account hanggang doon.

Puwede mo pa ring ilipat ang usapan nang ikaw mismo gamit ang `/ccam:switch` o `ccam next --continue`. Pagkatapos ng `/ccam:switch`, sinisimulan din ng relay ang session sa bagong account nang may `--no-auto-switch`; sinisimulan naman ito ng `ccam next --continue` nang wala nito. Hindi gumagana nang magkasama ang `--no-auto-switch` at `--fallback`.

## Ano ang kapalit ng paglipat

- Nagre-restart ang Claude Code, na tumatagal nang ilang segundo.
- Humihinto kasama ng lumang session ang mga background shell, dev server at agent na sinimulan ni Claude.
- Binabasa ulit ng bagong account ang buong usapan sa unang sagot nito, gaya sa [`ccam next --continue`](/features/next#continue), at sinasabi ng ccam kung gaano ito kalaki. Hindi kailanman gumagamit ng [`--brief`](/features/next#brief) ang paglipat.

## Ano ang hindi nito kailanman ginagawa

Hindi kailanman nagsi-switch ang `auto_switch` bago mag-ulat ng limit ang Claude Code, hindi nito binabantayan ang usage mo sa background, at hindi nito kinokopya, nire-renew o ipinapasa ang anumang login.

## Ang terms ng Anthropic

Sa mga seat ng Team at Enterprise, inililipat ng `auto_switch` ang trabaho mo sa ibang seat ng parehong organisasyon. Ayon sa help center ng Anthropic, "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (nakatalaga sa iisang partikular na tao ang bawat seat ng Team plan, at siya lang ang puwedeng gumamit nito) at "Users can't route their work through another user's account to use that user's remaining usage" (hindi puwedeng idaan ng mga user ang trabaho nila sa account ng ibang user para magamit ang natitirang usage ng user na iyon) ([mga Team plan](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); ganoon din sa [mga Enterprise plan](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

Para sa mga personal na plan (Pro, Max), hindi sinasabi ng terms ng Anthropic kung puwedeng awtomatikong pumalit sa isa't isa ang sarili mong mga account kapag naabot ang limit. Ipinagbabawal ng [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) ang pag-access sa Services "through automated or non-human means, whether through a bot, script, or otherwise" (sa awtomatiko o hindi pantaong paraan, bot man, script o iba pa) maliban kung tahasang pinapayagan ito ng Anthropic, at nagpapadala ang paglipat, sa ngalan mo, ng isa sa mga nakapirming mensahe sa itaas. Kabilang sa mga ipinagbabawal ng [Usage Policy](https://www.anthropic.com/legal/aup), na umiiral mula Nobyembre 12, 2026, ang "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (sadyang lampasan o hadlangan ang mga kakayahan, restriksiyon o guardrail na itinakda sa loob ng kanilang mga produkto).

Hindi sinasabi ng ccam na sumusunod ang `auto_switch` sa mga terms na ito. Ikaw ang magpapasya kung io-on ito, at sa iyo rin ang panganib: puwedeng suspindihin ng Anthropic ang isang account, o ang access ng isang Team o Enterprise na organisasyon, kapag naniniwala itong nilabag ang terms.

## Kaugnay

- [Pagpapatuloy sa limit](/features/next)
- [Paano pumipili ng account ang ccam](/docs/account-selection)
- [Usage ng bawat account](/features/usage)
- [Pagsusuri at pag-aayos](/features/doctor)
