---
title: "Paano pumipili ng account ang ccam"
description: "Kapag walang pangalan ng account, pumipili ang ccam ayon sa folder, salitan o usage: patakaran ng ccam next, --fallback, ccam pick, ccam agent at auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Kapag binanggit mo ang pangalan ng account, gaya ng sa `ccam work`, o gumamit ka ng shortcut gaya ng `ccwork`, ang account na iyon ang sinisimulan ng ccam. Sa lahat ng iba pang pagsisimula, ccam ang pumipili para sa iyo, ayon sa isa sa tatlong patakaran: ang folder na kinaroroonan mo, ang pagsasalitan ng mga account, o kung gaano na kalaki ang nagamit ng bawat account sa mga limit nito. Ipinapaliwanag ng pahinang ito ang tatlong patakaran, kung aling command ang gumagamit ng alin, ang mga priority na puwede mong ibigay sa mga account, at kung aling mga account ang hindi kailanman pinipili.

## Aling mga command ang pumipili para sa iyo

| Command | Paano pumipili | Ibang organisasyon |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | Ang account ng folder, kung wala ay ang default na account ([sa ibaba](#starting-without-an-account-name)) | Walang pinipili: nakatakda na ang account |
| `ccam next` | Ang kasunod ng account na huli mong ginamit ([salitan](#taking-turns)) | Oo; sa `--continue`, kapag may `cross_org = true` lang |
| `ccam next --auto`, ang `n` sa dashboard | Ang account na may pinakamaraming natitira ([ayon sa usage](#choosing-by-usage)) | Kapag may `--cross-org` o `cross_org = true` lang |
| `ccam --fallback` | Ang account na tinukoy mo, o ang sa folder; pagdating nito sa limit, ang susunod ayon sa usage ([detalye](/features/next#run-again-at-the-limit)) | Kapag may `cross_org = true` lang |
| `ccam pick` | Ayon sa usage, at magkakaibang account ang napupunta sa mga worker na sabay-sabay na sinimulan ([detalye](#spreading-parallel-work)) | Kapag may `--cross-org` o `cross_org = true` lang |
| `ccam agent` | Ayon sa usage, pero hindi kailanman ang account na tumawag dito, maliban sa `--pane` ([Sa herdr](/features/agent#in-herdr)) | Kapag may `--cross-org` o `cross_org = true` lang |
| [`auto_switch`](/features/auto-switch) | Ayon sa usage, na may dagdag na mga kondisyon ([detalye](#when-auto-switch-chooses)) | Hindi kailanman |
| `/ccam:switch` na may `relay = true` | Ang account na tinukoy mo, kung wala ay ayon sa usage | Nagtatanong muna sa iyo |

**Mga seat ng Team at Enterprise.** Lumilipat din ang mga awtomatikong pagpili (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ang `n` sa dashboard at, kapag in-on mo na, ang [`auto_switch`](/features/auto-switch)) sa pagitan ng mga seat ng iisang Claude Team o Enterprise na organisasyon, at maaaring labag ito sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.

## Pagsisimula nang walang pangalan ng account

Ito ang ginagamit ng pagsisimulang walang pangalan ng account:

1. ang account na itinakda gamit ang [`ccam folder`](/features/folder) para sa folder na kinaroroonan mo, o para sa pinakamalapit na folder sa itaas nito;
2. kung wala, ang default na account, na itinatakda ng `ccam use`;
3. kung walang default na account, ang account na may pinakamababang numero sa `ccam list`.

Walang pangalan ng account sa mga pagsisimulang ito: ang `ccam -p "…"` at anumang ibang pagsisimula na ang unang argument ay option para sa Claude Code, ang `ccam run` at `ccam --dry-run` na walang kasunod na pangalan, at ang unang subok ng `ccam --fallback -p "…"`. Bumubukas ang dashboard (`ccam` lang) na nakatapat ang cursor sa account na iyon.

Hindi tumitingin sa mga folder ang `ccam next`. Ginagamit lang ng `ccam pick` ang account ng folder para malaman kung saang organisasyon ito mananatili.

## Pagsasalitan

Sa karaniwang `ccam next`, nagsasalitan ang mga account ayon sa numero. Tuwing may sinisimulan ang ccam, isinusulat nito ang oras sa `~/.local/state/ccam/last-used/<name>`, kaya alam nito kung aling account ang huli mong ginamit. Mula roon, sinusundan nito pasulong ang mga numero, bumabalik sa una pagkalampas sa huli, at kinukuha ang unang account na naka-log in:

<!-- motion:next-rotate -->

Ang `work` ang pinakahuling sinimulan, kaya sa kasunod nito nagsisimula ang paghahanap. Walang login ang `side` kaya nilalaktawan ito, at ang `lab` ang napipili. Kung naka-log out din ang `lab`, iikot pabalik ang paghahanap hanggang sa `personal` (ang `% len` sa diagram).

- Hindi kailanman napupunta ang salitan sa account na pinanggalingan mo. Kapag walang ibang naka-log in na account, humihinto ito na may `no logged-in account other than <name>`.
- Hindi nito tinitingnan ang usage, kaya puwede itong mapunta sa account na naabot na ang limit. Iyan ang iniiwasan ng `--auto`.
- Sa `--continue`, nagsisimula ang paghahanap sa account na may hawak ng usapan at nilalaktawan ang mga account ng ibang organisasyon, maliban kung `cross_org = true` ([sa ibaba](#staying-in-one-organization)).
- Walang itinatalang pagsisimula ang dry run (`ccam --dry-run next`), kaya hindi nito inuusad ang salitan.
- Kapag naka-on ang [mga priority](#priority), priority muna ang sinusundan ng paghahanap, at saka ang numero sa mga account na pareho ang priority.

## Pagpili ayon sa usage

Ganito pumipili ang `ccam next --auto`, ang `n` sa dashboard, ang `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` at ang relay: kinukuha nila ang account na may pinakamaraming natitira, ibig sabihin, ang may pinakamalaki pang hindi nagagamit sa mga limit nito. Sabay-sabay na tinitingnan ng ccam ang usage ng bawat kandidato, gaya ng ginagawa ng [`ccam usage`](/features/usage), at hinuhusgahan ang bawat account ayon sa 5-oras na window at lingguhang window nito. Kapag may tinukoy na model (`--model` para sa Claude Code, `ccam pick` o `ccam agent`), binibilang din ang sariling lingguhang window ng model na iyon (`opus`, `sonnet`, `haiku` o `fable` sa pangalan). Ang model na ginagamit ng usapan ang binibilang ng relay at ng `auto_switch`. Sa `ccam next --continue --auto` na ikaw mismo ang nagta-type, idagdag ang model pagkatapos ng `--` (`-- --model opus`) para mabilang ito.

Hinahati ng ccam ang mga account sa tatlong antas:

<!-- motion:next-auto -->

1. **May natitira** (Room): mas mababa sa `auto_max_usage` (100 bilang default) ang bawat window. Sa mga account na ito pumipili ang strategy.
2. **Lampas** (Over): mas mababa sa 100% pero nasa `auto_max_usage` na o lampas pa. Ginagamit lang kapag walang account na may natitira, at ang strategy na `headroom` ang pumipili sa kanila. Kapag ikinakalat ang trabaho sa mga account, inihuhuli ang account na kapipili lang, kahit lampas na sa `auto_max_usage` ang mapipiling account dahil dito ([sa ibaba](#spreading-parallel-work)).
3. **Puno** (Full): may window na nasa 100%, o hindi alam ng ccam ang 5-oras na usage. Hindi kailanman pinipili, maliban sa isang kaso: sinusubukan ng `--fallback`, at ng `ccam agent` na nagpapatuloy pagkatapos ng limit, ang mga account na hindi alam ang usage bilang huling opsyon.

Piliin ang strategy sa tab na Settings ng [dashboard](/features/dashboard), na nagse-save nito bilang `auto_strategy` sa `config.toml`; ino-override ito ng `--strategy` para sa iisang command:

| Strategy | Kinukuha | Bagay para sa |
| --- | --- | --- |
| `headroom` (default) | Sa mga account na hindi lalampas nang 3 puntos sa pinakamababang 5-oras na usage, ang may pinakakaunting nagamit sa linggo nito. Panalo ang account na nasa 12% laban sa nasa 10% kapag mas kaunti ang nagamit nito sa linggo, pero hindi ang nasa 14% | Pinakamaraming natitira ngayon |
| `expiring` | Ang account na pinakamaagang magre-reset ang 5-oras na window | Paggamit sa 5-oras na quota bago ito mag-reset nang hindi nagagamit |
| `expiring-weekly` | Ang account na pinakamaagang magre-reset ang lingguhang window. Huli ang account na hindi alam ang lingguhang reset, at ang 5-oras na usage ang magpapasya kapag magkapantay | Paggamit sa lingguhang quota bago ito mag-reset nang hindi nagagamit |
| `balance` | Ang account na may pinakamalaking natitirang lingguhang quota bawat araw hanggang mag-reset ang linggo nito, at ibinabawas dito ang bawat ccam session na tumatakbo rito | Pantay na paggastos ng mga lingguhang quota sa ilang session |

Pareho ng sa `ccam usage` ang mga patakaran sa mga numero: muling ginagamit ang mga numerong wala pang 60 segundo ang tanda, at sa mga naka-save na numero hinuhusgahan ang account na hindi sumasagot o nag-expire na ang access token. Itinuturing na 0% ang naka-save na window na lumipas na ang oras ng reset. Sa default na source na `live`, 3 segundo ang ibinibigay sa lookup ng bawat account, at walang login na nire-renew ang pagpili. Sa `usage_source = "claude"`, ang Claude Code mismo ang kumukuha ng mga numero (hanggang 20 segundo, o 50 kapag malapit nang mag-expire ang token) at nire-renew nito ang token habang nagsisimula.

Kapag tumanggi ang Claude Code sa isang request dahil sa limit ng isang window, 100% na ang turing sa window na iyon hanggang sa reset nito, anuman ang sabihin ng mga numero: itinatala ng [ccam plugin](/docs/install#claude-code-plugin) ang limit ([ang tala ng limit](/features/usage#the-limit-record)). Kaya hindi pinipili ulit bago mag-reset ang account na kaaabot lang sa limit nito, kahit luma na ang mga naka-save nitong numero. Mas maaga lang itong natatapos sa isang kaso: kapag ang usage lookup na ginawa 5 minuto o higit pa pagkatapos ng limit ay nagpapakitang may natitira na ulit sa window na iyon, gaya pagkatapos ng limit reset (`/limit-reset` sa Claude Code).

Hindi tulad ng salitan, puwedeng piliin ng `--auto` ang account na huli mong ginamit kung ito pa rin ang may pinakamaraming natitira.

## Priority

Puwede mong sabihin sa ccam kung aling mga account ang gagamitin muna. Bigyan ng priority ang isang account, isang buong numero na 1 o higit pa: ang mas mababang numero ang unang gagamitin. Binibilang lang ang mga priority habang `use_priority = true`, kaya puwede mo silang i-off nang hindi nawawala ang mga ito. Sa [dashboard](/features/dashboard), itinatakda ng `p` sa tab na Accounts ang priority ng napiling account at ino-on o ino-off ng `Use priorities` sa tab na Settings ang mga priority; o i-edit ang `config.toml`:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Pagpili ayon sa usage**: sa mga account na may natitira (mas mababa sa 100%, at kilala ang 5-oras na usage), ang mga may pinakamababang numero ng priority lang ang isinasaalang-alang. Ginagamit ang isang account hanggang mapuno ito, kahit lampas sa `auto_max_usage`; ang `auto_max_usage` at ang strategy ang pipili sa mga account na pareho ang priority, gaya ng nasa itaas. Kapag puno na ang lahat ng account na may pinakamababang numero, ang susunod na numero ang gagamitin.
- **Pagsasalitan**: sinusundan ng karaniwang `ccam next` ang mga account ayon sa priority, at saka ayon sa numero.
- Ang mga account na walang priority ay nasa hulihan ng lahat ng account na mayroon nito.
- Kapag ang priority ang nagpasya sa pagpili, sinasabi iyon ng dahilan: `priority 1; 60% of its 5 hours used, the least`.
- Sinusubukan ng `--fallback` sa hulihan ang mga account na hindi kilala ang usage, sa parehong ayos.
- Umiiral pa rin ang pagpapakalat ng parallel na trabaho: ang account na napili sa nakalipas na 2 minuto ay napupunta sa dulo, anuman ang priority nito.

## Mga account na hindi kailanman pinipili

Hindi isinasama ng `ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` at `auto_switch` ang:

- mga account na walang gumaganang login: hindi pa naka-log in kahit kailan, naka-log out, o may login na tuluyan nang nag-expire (naaayos iyon ng `ccam login <name>`);
- mga account na inalis mo gamit ang `ccam config set <name>.auto false`, o ang `t` sa tab na Accounts ng dashboard. Sinisimulan pa rin sila ng `ccam <name>`, at inilalayo pa rin ng `auto_switch` ang sarili nilang mga session sa limit;
- mga account na gumagamit ng API key, pati ang mga Console login, dahil wala silang plan limit ([Mga API key account](/features/api));
- mga account na gumagamit ng token mula sa `claude setup-token`, maliban kung pinapayagan mo ang ibang organisasyon, dahil hindi masasabi ng ccam kung kaninong subscription ang token ([Mga setup-token account](/features/api#setup-token-accounts));
- sa pagpili ayon sa usage, ang mga account na nasa 100% at ang mga hindi alam ang 5-oras na usage (pero tingnan ang antas na Puno sa itaas);
- sa `ccam agent`, ang account na tumawag dito, maliban sa `--pane` ([Sa herdr](/features/agent#in-herdr)).

Sa mga numero ng usage lang tumitingin ang `n` sa dashboard at ang huling linya ng `ccam usage`, at hindi nila tinitingnan ang login, kaya puwede nilang ituro ang account na nag-expire na ang login. Nilalaktawan iyon ng `ccam next --auto`.

## Pananatili sa iisang organisasyon

Nananatili ang mga pagpili ayon sa usage, pati ang `ccam next --continue`, sa mga account na kauri ng account na iniiwan mo: mga seat ng iisang Claude Team o Enterprise na organisasyon, o mga personal na plan (Pro at Max). Kaya hindi napupunta sa pribadong account ang trabaho mula sa account ng kompanya, at ganoon din pabaligtad. Ito ang itinuturing na account na iniiwan mo: ang account ng usapan sa `--continue`, ang huli mong ginamit sa `ccam next --auto`, ang account ng folder sa `ccam pick`, ang tumawag na account sa `ccam agent`, at ang account na nakatapat sa cursor sa dashboard.

- Nalalaman ng ccam ang organisasyon ng bawat account mula sa `.claude.json` nito, o mula sa itinala ng `ccam login` kapag walang sinasabi ang file na iyon. Puwedeng itapat sa kahit anong account ang account na hindi matukoy ng ccam ang organisasyon.
- Iisa ang limit ng dalawang folder na naka-log in sa iisang Claude account, kaya hindi puwedeng pumalit ang isa sa isa pa, kahit may `cross_org`.
- Sa `--cross-org`, o sa `cross_org = true` sa `config.toml`, puwede ring pumili ang ccam sa ibang organisasyon. `cross_org = true` lang ang sinusunod ng `--fallback` at ng `n` sa dashboard.
- Hindi kailanman lumalabas sa organisasyon ang `auto_switch`, anuman ang nakatakda sa `cross_org`.
- Pagkatapos ng `/ccam:switch`, laging hinihintay ang pagsang-ayon mo bago lumipat sa ibang organisasyon ([detalye](/features/next#inside-claude-code)).

Kapag wala nang matirang account para sa pagpili ayon sa usage dahil sa patakarang ito, sinasabi iyon ng ccam: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Pagkakalat ng sabay-sabay na trabaho

Natatagalan bago lumabas sa mga numero ang usage ng bagong job, kaya iisang account sana ang makikita ng lahat ng sabay-sabay na sinimulang worker bilang may pinakamaraming natitira. Itinatala ng `ccam pick` at `ccam agent` ang bawat pick sa `~/.local/state/ccam/picks/<name>`, at inilalagay sa hulihan ang mga account na napili sa nakaraang 2 minuto. Kaya magkakaibang account ang napupunta sa mga sabay-sabay na sinimulang worker, hangga't may sapat na account na may natitira. Kapag kapipili lang sa lahat ng account na may natitira, hinahati ang mga susunod na worker ayon sa natitira sa bawat account, at binibilang ang mga pick kamakailan ([Paano ito gumagana](/features/pick#how-it-works)). Ganito rin itinatala ng `auto_switch` ang mga paglipat nito.

Isa-isang nangyayari ang mga pick sa ilalim ng lock (`~/.local/state/ccam/picks.lock`), kaya nakikita ng dalawang script na sabay na nagsimula ang pick ng isa't isa. Hindi inirereserba ng pick ang account; bigyan ng `--fallback` ang job na kailangang makaraos kahit maabot ang limit. Ikinakalat din ng strategy na `balance` ang mga session, dahil ibinabawas sa account ang bawat session na tumatakbo rito.

## Kapag pumipili ang auto_switch

Pumipili ang [`auto_switch`](/features/auto-switch) ayon sa usage gaya ng `--auto` (`auto_max_usage`, `auto_strategy` at ang model ng usapan), sa mga account na kauri ng iniiwan nito. Bukod doon, ganito dapat ang account:

- naka-log in gamit ang login na kayang i-renew ng Claude Code;
- hindi naka-log in sa parehong Claude account ng iniiwang account;
- hindi gumagamit ng API key;
- may plan na kilala ng ccam;
- walang naka-on na usage credits, ayon sa sariling usage lookup ng ccam;
- nagtiwala na sa folder na ito sa Claude Code;
- kapag tumatakbo bilang agent ang usapan, may kaparehong mga agent ng iniiwang account: dapat iisa mismo (sa pamamagitan ng isang group) ang mga folder na `agents` at `plugins` at ang `settings.json` ng dalawa, o wala ang bawat isa sa pareho.

Nahuhuli sa iba ang account na nilipatan ng ibang session sa nakaraang 2 minuto. Kailangang makapili sa loob ng mga 6 na segundo; kapag mas matagal ang mga usage lookup, hindi lumilipat ang session. Sa `usage_source = "claude"`, sa mga naka-save na numero lang nagpapasya ang `auto_switch`, at dahil hindi matukoy ng ccam sa ganoong kaso kung naka-on ang usage credits, ipinapalagay nitong naka-off ang mga ito.

## Kapag walang account na may natitira

Kapag walang nahanap ang pagpili ayon sa usage, lumalabas ang ccam na may code 75 (`EX_TEMPFAIL`), para mapagkaiba ng script ang "subukan mamaya" sa tunay na pagpalya. Humihinto naman ang salitan na may `no logged-in account other than <name>` at code 1. Sinasabi ng ccam ang `no logged-in account to pick` kapag walang naka-log in na account, at ang `` no account with known usage and headroom (see `ccam usage`) `` kapag puno ang lahat ng account o hindi alam ang usage nila.

Sa `--wait`, naghihintay na lang ang `ccam next --auto`, `ccam pick` at `ccam agent`. Hinihintay ng ccam na mag-reset ang window ng unang punong account (30 segundo pagkatapos ng oras ng reset, kapag ipinapakita na ng usage lookup ang bagong window). Nagpi-print ito ng `ccam: no account has room; waiting until 15:10`, at saka pumipili ulit. Kapag walang account na nagsasabi kung kailan ito magre-reset, tumitingin ulit ito pagkalipas ng 10 minuto. Hanggang 5 oras naghihintay ang `--wait` nang walang value, at itinatakda ng `--wait=2h` ang hangganan; pagkatapos ng `=` inilalagay ang value. Kapag walang lumuwag sa takdang oras, lumalabas ang ccam na may 75. Ganito rin naghihintay ang `--fallback` kapag may `--wait` bago ang pangalan ng account ([detalye](/features/next#run-again-at-the-limit)).

Hindi kailanman naghihintay ang `auto_switch`: kapag walang ibang account na may natitira, ang Claude Code ang bahala sa limit gaya ng dati ([ang makikita mo](/features/auto-switch#when-nothing-moves)).

## Settings

Sa itaas ng `config.toml` inilalagay ang settings para sa lahat ng account, bago ang unang `[[group]]`, `[[profile]]` o `[[folder]]`. Sa table na iyon napapabilang ang setting na nasa ilalim ng isa sa mga iyon: nagbababala ang ccam tungkol dito sa bawat pagsisimula, at tumatanggi ang mga command na nagse-save ng config hangga't hindi ito nalilipat. Binabago ng `ccam config set <setting> <value>` ang isang setting nang hindi binubuksan ang file.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Setting | Para sa iisang command | Default |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | wala | wala: sakop ng `auto_max_usage` ang bawat window |
| `max_usage` ng isang account | `--max-usage <1-100>` | wala: sakop ng `auto_max_usage` |
| `auto` ng isang account | wala | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance`, o ang tab na Settings ng dashboard | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | wala | `false` |

## Kaugnay

- [Pagpapatuloy sa limit](/features/next)
- [Awtomatikong pag-switch](/features/auto-switch)
- [Usage ng bawat account](/features/usage)
- [Pagpili ng account para sa mga script](/features/pick)
- [Mga subagent sa ibang account](/features/agent)
