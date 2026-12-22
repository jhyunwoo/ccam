---
title: "Ang dashboard"
description: "Sa terminal, nagbubukas ang ccam ng full-screen dashboard ng mga account, group, patakaran sa folder, extension at pagsusuri. Bawat pagbabago, may plano muna."
updated: 2026-12-22
order: 10
translation: machine
sourceHash: "0d72b4ad7953"
---

Kapag pinatakbo mo ang `ccam` nang walang argument at terminal ang standard input at output, magbubukas ito ng full-screen dashboard; kung hindi terminal ang mga ito, ipi-print nito ang `ccam list`. Makikita sa dashboard ang bawat account kasama ang usage at mga group nito, at magagawa mo rito ang ginagawa ng mga command: magsimula ng account, magdagdag, mag-log in, mag-edit ng mga group, magtakda ng patakaran sa folder, maglista ng mga background session, magsuri at mag-ayos. Nagsasara ang dashboard kapag nagsimula ka ng account o nag-attach sa isang background session. Kapag nagdagdag ka naman ng account o nag-log in, sandaling ipinapaubaya ang terminal sa hakbang na iyon, saka bumabalik ang dashboard.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

Sinasabi ng linya sa ilalim ng mga pangalan ng tab, sa isang pangungusap, kung para saan ang kasalukuyang tab. Kapag mas malapad ang terminal, ipinapakita rin ng tab na Accounts ang email ng bawat account. Sa terminal na mga 100 column o mas malapad, makikita sa dulo ng linya ng mga tab, sa alinmang tab, kung naka-on ang [`auto_switch`](/features/auto-switch) (Linux at macOS; hindi ito pinapansin sa Windows); ino-on o ino-off ito ng [tab na Settings](#the-settings-tab). Kapag naka-on ito, inililista ng tab na Health ang kulang pa para gumana ito: Claude Code 2.1.214 o mas bago, at naka-on na ccam plugin sa bawat account na nagsa-sign in gamit ang Claude subscription. Habang naka-on ang [mga priority](/docs/account-selection#priority), sinasabi rin ng linya ng mga tab ang `priority on` kapag may espasyo, at nagdaragdag ang tab na Accounts ng column na `Prio` (`-` kung wala). Kapag ang pagpili ng account ay ayon sa [strategy](/docs/account-selection#choosing-by-usage) na hindi ang default, binabanggit ito ng linya ng mga tab kapag may espasyo: `by weekly reset`, `by 5-hour reset` o `by balance`. Sa makitid na terminal, unang inaalis ang `priority on`, saka ang strategy.

Tuwing bubukas ang dashboard, tinitingnan nito sa background kung may mas bagong release ng ccam sa GitHub. Hindi ito hinihintay ng unang frame, at walang lalabas kapag offline ka. Kapag may bago, may linya sa ilalim ng pamagat na nagrerekomenda nito:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

Nagtatanong muna ang `U`, saka nag-a-update sa parehong paraan ng [`ccam update`](/features/update): sinusuri ang release laban sa mga SHA-256 checksum nito, at napapalitan ang ccam sa isang hakbang. Lumang bersyon pa rin ang dashboard na bukas mo, kaya lumabas ka at patakbuhin ulit ang `ccam`. Kapag hindi puwedeng mag-update mula rito, halimbawa kung in-install ang ccam mula sa `.deb` package, ipinapakita ng dashboard ang payo ring ibinibigay ng `ccam update`, at nananatili ang alok.

Mula sa `config.toml` lang iginuguhit ang unang frame, kaya lumalabas ito nang mabilis, malayo pa sa 100 ms; sumusunod ang usage ng bawat account sa sandaling sumagot ito. May sariling column ang bawat limit: ang 5-oras na window, ang lingguhang window para sa lahat ng model, at ang sariling lingguhang window ng Fable. Kapag `-` ang nakalagay, walang ganoong window ang account. Makikita sa bawat column ang porsiyentong nagamit na at kung gaano katagal pa bago mag-reset ang window (`1h 40m`, `3d 6h`), na patuloy na bumababa habang bukas ang dashboard. Sa terminal na mga 94 column o mas malapad, may bar din sa unahan ng porsiyento. Nagiging dilaw ang porsiyento sa 80% at pula sa 100%. May markang `↻` ang account na may hawak pang limit reset na hindi nagagamit, na puwedeng gamitin ng `/limit-reset` ng Claude Code. Nalalaman lang ito ng ccam mula sa isinulat ng Claude Code sa folder ng account noong huli itong tumakbo roon, kung sa loob ng nakaraang tatlong araw iyon. Kaya puwedeng may hawak pa ring reset ang account na walang marka, at hindi masasabi ng dashboard kung ilan. Kapag pumalya ang isang lookup, malamlam na ipinapakita ang mga naka-cache na value. Nananatiling 100% hanggang sa reset ang window na iniulat ng Claude Code na puno na.

Ang account na nag-expire na ang access token, gaya ng nangyayari pagkalipas ng ilang oras na hindi nagagamit, ay unang nagpapakita ng mga naka-cache na value nito nang malamlam. Samantala, nire-renew ng ccam ang token, gaya ng ginagawa ng [`ccam usage --refresh`](/features/usage#expired-logins), at saka ipinapakita ang mga kasalukuyang value. Kapag hindi na-renew ang token, nananatiling malamlam ang mga value, o may malamlam na `⚠ token expired` kung wala namang value. Sa labas ng macOS Keychain, halimbawa, hindi nire-renew ng ccam ang login ng account na tumatakbo. Kapag nasa folder din ng ibang account ang parehong login, ire-renew lang ito ng ccam kapag pinindot mo ang `r`, dahil mala-log out ang kabilang account sa pag-renew. Kapag `⚠ login expired`, kailangan ng account ang `ccam login`.

Kapag may dalawa o higit pang account, ipinapakita ng linya sa itaas ng table kung gaano na karami ang nagamit sa mga limit ng lahat ng account: para sa bawat window, ang mean na porsiyento ng mga account na nag-uulat nito, at itinuturing na 100% ang account na umabot na sa limit. Ang `All accounts (2 of 3)` ay nangangahulugang may isang account na walang data (nilo-load pa, naka-log out, o API key); sa Fable, ang mga account lang na may Fable window ang binibilang. Sa terminal na mas makitid sa mga 75 column, walang bar ang mga porsiyento ng linyang ito, at sa mas makitid sa mga 62 column, nagsisimula ito sa `All (2 of 3)`. Kapag hindi magkasya sa screen ang lahat ng account, nananatili sa itaas nila ang linyang ito at ang mga head ng column, at binibilang ng `↑ 2 more` at `↓ 1 more` ang mga account na wala sa tanaw.

## Mga tab

| Tab | Ano ang ipinapakita | Mga key |
| --- | --- | --- |
| Accounts | numero, pangalan, email, usage sa 5-oras, lingguhan at Fable kasama ang natitirang oras bago ang bawat reset, huling paggamit, mga group; `✔` ang default, `▸` ang account ng folder na ito, `•` tumatakbo (kasama ang Claude Code na sinimulan nang walang ccam: karaniwang `claude`, isang IDE, mga background session at ang daemon nila), `↻` may hawak na limit reset na hindi pa nagagamit | nasa ibaba |
| Agents | ang inililista ng [`ccam agents`](/features/agents): ang mga background session at bukas na session ng bawat account, kasama ang state, folder at oras ng pagsisimula ng bawat isa (nasa ibaba) | `enter` mag-attach (gaya ng `ccam attach`), `x` ihinto, `r` i-reload |
| Groups | bawat group, ang shine-share nito at ang mga account nito, pati ang mga account na walang group | `enter` i-edit, `n` bago, `e` palitan ang pangalan, `x` alisin |
| Folders | ang mga patakaran ng [`ccam folder`](/features/folder) at kung alin ang nalalapat dito, kahit symbolic link ang dinaanan mo papunta sa folder (sine-save ang mga bagong patakaran nang resolved na ang mga link) | `n` gumamit ng account dito, `enter` baguhin, `x` alisin |
| Extensions | ang ipinapakita ng [`ccam ext`](/features/ext): bawat extension nang isang beses kasama ang mga group na pinanggagalingan nito, `off:` ang mga account na hindi naka-on ang isang plugin, ang sariling mga server ng account na para lang sa folder na ito, `This folder's project`, at ang mga problemang hindi kabilang sa anumang account | `r` i-reload |
| Sign-ins | ang mga MCP server na wala pang sign-in sa bawat account, kasama ang link para mag-sign in at ang state nito (nasa ibaba) | `enter` buksan ang link, `o` buksan ang lahat ng naghihintay na link, `p` i-paste ang redirect URL, `x` laktawan, `r` suriin ulit |
| Health | ang iniuulat ng [`ccam doctor`](/features/doctor), isang kahon bawat account (nasa ibaba) | `f` ayusin ang napiling kahon, `F` ayusin lahat (`doctor --fix`), `↑`/`↓` lumipat ng kahon |
| Settings | kung naka-on ang [mga priority](/docs/account-selection#priority), kung paano [pinipili ang mga account ayon sa usage](/docs/account-selection#choosing-by-usage) at kung naka-on ang [`auto_switch`](/features/auto-switch) (nasa ibaba) | `↑`/`↓` lumipat, `enter` i-on o i-off, o pumili |

Lumilipat ng tab ang `←`/`→` o `Tab`, at inililista ng `?` ang mga key ng kasalukuyang tab. Nire-refresh ng `r` ang usage nang hindi dumadaan sa maikling cache, nire-renew ang mga expired na access token, at nilo-load ulit ang mga tab na Agents, Extensions, Sign-ins at Health. Para lumabas, pindutin ang `q` o `Esc`. Bago lumabas o magsimula ng account, hinihintay muna ang pag-renew na naipadala na: baka napalitan na ng server ang refresh token, at nasa sagot lang nito ang login.

## Mga key sa tab na Accounts

| Key | Ano ang ginagawa |
| --- | --- |
| `Enter` | Simulan ang Claude Code bilang napiling account |
| `1`–`9` | Pumunta sa account na may ganoong numero; i-type nang mabilis ang `1` `2` para sa 12. `Enter` lang ang nagsisimula ng account |
| `↑`/`↓`, `k`/`j` | Lumipat |
| `n` | Simulan ang account na pipiliin ng [`ccam next --auto`](/features/next) ([paano](/docs/account-selection#choosing-by-usage)) |
| `o` | Magsimula nang may mga option: `--continue`, `--resume`, ibang argument, o dry run |
| `u` | Detalye ng usage: ang 5-oras, lingguhan at bawat-model na window kasama ang mga reset nila, kung may hawak ang account na limit reset na hindi pa nagagamit, at kung saan galing ang mga numero |
| `a` | Magdagdag ng account (ang wizard sa ibaba) |
| `l` | Mag-log in ulit |
| `s` | Piliin ang mga group ng account |
| `d` | Gawin itong default na account |
| `f` | Gamitin ito sa kasalukuyang folder |
| `e` | Palitan ang pangalan nito |
| `c` | Magtakda o mag-alis ng shortcut command nito |
| `p` | Itakda ang [priority](/docs/account-selection#priority) nito: 1 o higit pa, ang mas mababang numero ang unang gagamitin; iwanang walang laman kung wala. Binibilang lang ang mga priority habang naka-on ang mga ito sa [tab na Settings](#the-settings-tab) |
| `x` | Alisin ito (nagtatanong muna, at No ang nakapili) |

## Ang tab na Health

Kapag binuksan mo ang tab na Health, pinapatakbo nito ang mga pagsusuri ng [`ccam doctor`](/features/doctor) at ipinapakita ang parehong view: unang linyang may marka ng bawat account, saka isang kahon bawat account. Isang bahaging sinuri ang bawat hilera sa kahon, at nauuna ang `Folder`, `Login` at `Share links`. May marka ang bawat isa: `✔` OK, `ℹ` impormasyon, `⚠` babala o `✘` error, kaya makikita mo agad kung aling account ang may problema at kung saan. Napupunta sa kahong `General` ang mga natuklasang hindi kabilang sa anumang account.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

Lumilipat ng kahon ang `↑`/`↓`, at may border na kulay accent ang napiling kahon. Ang napiling kahon lang ang inaayos ng `f`, sa paraang gagawin ng `ccam doctor --fix`: sa kahon ng isang account, ang account na iyon lang ang inaayos, at sa kahong `General`, ang mga natuklasang hindi kabilang sa anumang account (mga plugin path at shortcut). Sinusuri lang ulit ang iba pang account. Nagtatanong muna ito (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), at kapag walang kailangang ayusin sa isang kahon, `nothing to repair in <name>` lang ang sinasabi nito. Sabay-sabay namang inaayos ng `F` ang lahat, gaya ng `ccam doctor --fix`, at nagsusuri ulit ang `r`.

## Ang tab na Agents

Nasa tab na Agents ang ipinapakita ng [`ccam agents`](/features/agents): ang mga background session at bukas na session ng bawat account, kasama kung aling account ang may-ari ng bawat isa. Sabay-sabay nitong tinatanong ang Claude Code ng bawat account (`claude agents --json`, na may 15 segundong timeout ang bawat isa) sa unang pagbukas mo ng tab, sa `r`, pagkatapos magpahinto ng session, at pagkatapos mabago ang config. Habang hindi pa sumasagot ang lahat, `Asking every account's Claude Code for its sessions…` ang nakasulat.

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

Gaya sa `ccam agents`, ipinapakita ng `State` ang state ng background session at kung ano ang ginagawa ng process nito, o `open` para sa interactive session. Kapag hindi matanong ang isang account, may linyang `✘` sa ilalim ng listahan na nagpapakita ng sinabi ng Claude Code, gaya ng `lab` sa itaas, na naka-off ang agent view. Hindi kasama ang mga tapos nang background session (inililista ang mga ito ng `ccam agents --all`). Kapag sumagot na ang lahat ng account at wala ni isang may session, ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` ang sinasabi ng tab. Sa makitid na terminal, inaalis ng tab ang `Started`, saka ang `Name`, saka ang `Folder`, at pinuputol mula sa kaliwa ang mahahabang folder path.

Kapag pinindot ang `Enter` sa isang background session, nagsasara ang dashboard at bubukas ang session sa terminal na ito bilang account nito, gaya ng `ccam attach <id>`. Hindi na bumabalik ang dashboard (sa Claude Code, dinadala ka ng `←` sa agent view nito at ng `Ctrl+Z` sa shell). Walang ID ang bukas na session, kaya sinasabi lang ng `Enter` at `x` na background session ang kailangan. Nagtatanong muna ang `x`, at `No, keep it` ang nakapili: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Kapag oo ang sagot, pinapatakbo ng ccam ang `claude stop <id>` bilang account na iyon, sinasabi ang ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` o kung bakit hindi ito nagawa, at binabasa ulit ang listahan.

## Ang tab na Sign-ins

May sariling mga sign-in sa mga MCP server ang bawat account, kaya limang sign-in ang kailangan ng isang server na nilo-load ng limang account. Inililista ng tab na Sign-ins ang lahat ng ito sa iisang screen at sinisimulan ang mga ito para sa iyo. Kapag binuksan mo ang tab, at sa `r`, pinapatakbo ng ccam ang `claude mcp list` bilang bawat account nang sabay-sabay sa kasalukuyang folder, na may 60 segundong timeout ang bawat isa, at kinukuha ang mga server na iniuulat nitong `Needs authentication`: ang sariling mga server ng account, ang mga aprubadong project server ng folder, ang mga server ng plugin at ang mga claude.ai connector. Hindi nakalista ang mga server na nakukuha lang ng account mula sa isang group na may default na `mcp_strategy = "flag"`, dahil ibinibigay lang ng ccam ang mga ito sa Claude Code kapag nagsisimula ito ng session, at hindi ito nakikita ng `claude mcp list` at ng `claude mcp login`. Nakalista naman ang mga server ng group na kinopya sa `.claude.json` ng account, dahil sa `mcp_strategy = "sync"` o para sa Remote Control ([pag-share ng MCP](/features/mcp#how-it-works)).

Lumalabas ang mga row habang sumasagot ang bawat account, sa ilalim ng `Checking 3 accounts…`. Kapag nakasagot na ang lahat ng account, pinapatakbo ng ccam ang `claude mcp login <server> --no-browser` bilang account ng bawat row, anim nang sabay-sabay; `queued` ang nakalagay sa iba hanggang may mabakanteng puwesto.

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Terminal hyperlink ang bawat link, na nabubuksan sa karamihan ng terminal sa Ctrl+click o Cmd+click. Binubuksan ng `Enter` ang napiling link sa browser, at nagtatanong muna ang `o` bago buksan ang lahat ng naghihintay na link; walang browser tab na kusang binubuksan ang ccam. Limang minutong hinihintay ng Claude Code ang browser, at binibilang pababa ng state ang oras na iyon. Kapag naubos ito, sinisimulan ulit ng ccam ang sign-in at nagkakaroon ng bagong link ang row, hangga't nakabukas ang dashboard.

Pagkatapos mong mag-approve sa browser, nagiging `✓ signed in` ang row. Nalalaman ito ng ccam mula sa token na naka-save sa account, hindi sa kung paano natapos ang login. Binabawi muna ng login ang dating token ng server, kaya nagsisimula lang ang ccam ng login para sa server na walang token sa account, at sinusuri ulit iyon bago ang bawat pagsisimula; kapag hindi nito mabasa ang mga sign-in ng account, papalya na lang ang row. Walang link na nakukuha ang server na may token na sa account bago pa magsimula ang ccam ng anumang login para rito, gaya kapag nagbago ang address ng server mula nang ma-save ang token; ang sinasabi ng row nito ay `has a token already; sign in again with /mcp in Claude Code`.

Nagpapakita ang pumalyang row ng `✗` at isang linyang nagsasabi kung bakit. Ganito rin natatapos ang row pagkatapos ng tatlong sunod-sunod na timeout na bawat isa ay wala pang dalawa't kalahating minuto mula nang magsimula. Nilalaktawan ng `x` ang isang sign-in hanggang sa susunod na pagsusuri, at sinusuri ulit ng `r` ang bawat account at sinisimulan ulit ang mga pumalya at nilaktawang row.

Kasama ng Claude account ang isang claude.ai connector, kaya iisang connector row lang ang pinaghahatian ng mga account na iisang Claude account. Isa-sign in ng link nito ang alinmang claude.ai account na naka-sign in sa browser sa sandaling iyon, kaya sinasabi ng row kung alin ang gagamitin (`sign in to claude.ai as me@work.example first`), at hindi isinasama ng `o` ang mga link ng connector: buksan ang bawat isa gamit ang `Enter`. Hindi nakikita ng ccam kung kailan natapos ang sign-in ng connector. Nagiging `opened` ang state mula sa `open link` kapag nabuksan na ito ng `Enter`, hindi na nakalista sa susunod na pagsusuri ang connector na naka-sign in na, at gagana ang connector mula sa susunod na pagsisimula ng Claude Code.

Sa machine na inaabot mo sa SSH, nasa ibang computer ang browser. Pagkatapos mong mag-approve, pupunta ito sa address na `http://localhost:…/callback?code=…&state=…` na hindi naglo-load, at sinasabi ng tab ang `On a remote machine, press p and paste the address from the browser after approving.` Kinukuha ng `p` ang address na iyon at ipinapasa sa naghihintay na login. Sinusuri muna ng ccam kung para sa kasalukuyang link ng napiling row ang address, at tinatanggihan nito ang galing sa ibang row o sa expired na link gamit ang `this redirect URL belongs to another sign-in or an expired link`. Walang address na ipe-paste para sa connector.

Patuloy na tumatakbo ang mga sign-in habang tumitingin ka sa ibang tab. Humihinto ang mga ito kapag nagsara ang dashboard, pati kapag ipinapasa nito ang terminal para magdagdag ng account o mag-log in. May linya sa ilalim ng listahan para sa account na hindi nasuri, gaya ng `could not check: claude mcp list did not finish within 1m0s`. Kapag walang kailangang mag-sign in, sinasabi ng tab ang `Every account is signed in to every MCP server it loads.`

## Ang tab na Settings

Nasa tab na Settings ang mga pagpiling nalalapat sa lahat ng account, hindi sa isa lang. Lumilipat sa pagitan ng anim na row nito ang `↑`/`↓`, at binabago ng `Enter` ang row na kinaroroonan ng cursor. Agad na sine-save sa `config.toml` ang bawat pagbabago, at sinasabi ng status line kung ano ang nabago.

```console
  Accounts   Agents   Groups   Folders   Extensions   Sign-ins   Health   Settings   auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- Ino-on o ino-off ng `Use priorities` ang `use_priority`. Itinatakda mo ang numero ng account gamit ang `p` sa tab na Accounts, at binibilang lang ang mga numero habang naka-on ito ([Priority](/docs/account-selection#priority)). `priority is on: the lowest number with room goes first` o `priority is off: accounts are chosen by usage alone` ang sinasabi ng status line.
- Ang apat na row sa ilalim ng `Choose accounts by` ay ang mga [strategy](/docs/account-selection#choosing-by-usage), at ang may marka ang kasalukuyang ginagamit. Kapag pinindot ang `Enter` sa ibang row, pinipili ito at sine-save bilang `auto_strategy`: ang `Most room now` ay `headroom`, ang `Weekly reset soonest` ay `expiring-weekly`, ang `5-hour reset soonest` ay `expiring` at ang `Even weekly use` ay `balance`. Dahil `headroom` ang default, inaalis sa file ang `auto_strategy` kapag pinili ang `Most room now`. Halimbawa, `accounts are now chosen by weekly reset soonest (expiring-weekly)` ang sinasabi ng status line. Walang isinusulat ang `Enter` sa row na may marka. Kapag may `auto_strategy` sa `config.toml` na hindi kilala ng ccam, walang row na may marka, at pinapalitan ito ng pagpili ng alinmang row.
- Ino-on o ino-off ng `auto_switch` ang setting na may parehong pangalan (Linux at macOS). Agad itong ino-off ng `Enter`. Nagtatanong muna kapag ino-on ito, dahil inililipat nito ang mga session mo sa pagitan ng mga account, at ikaw ang magpapasya kung naaayon iyon sa terms ng Anthropic ([detalye](/features/auto-switch#anthropic-s-terms)). Nalalapat ito sa mga session na sisimulan mula noon. Hindi pinapansin ng Windows ang setting: malamlam ang row at may nakasulat na `ignored on Windows`, at sinasabi iyon ng `Enter` at walang sine-save.

## Pagbabago ng mga group

Sa tab na Groups, binubuksan ng `Enter` ang editor: nasa kaliwa ang mga item at nasa kanan ang mga account. Lumilipat sa kabilang panig ang `Tab`, at ino-on o ino-off ng `Space` ang napili. Kulay-abo, kasama ang dahilan, ang item na nakukuha na ng isa sa mga account mula sa ibang group, pati ang account na makakakuha ng iisang item nang dalawang beses, dahil isang group lang ang puwedeng pagmulan ng bawat item. Ipinapakita ng `Enter` ang plano:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Kapag iba ang isang file sa kopya ng group, itatanong muna ng ccam kung ano ang gagawin (panatilihin ang sa group, gamitin ang akin, o pagsamahin). Pagkatapos, tatakbo ang pagbabago sa background gamit ang parehong code ng [`ccam group`](/features/share): sine-save muna ang config, saka inililipat nang sunud-sunod ang data ng bawat account, at napupunta sa `.ccam-backup/` ang mga orihinal. Kapag tumigil mag-share ng MCP ang isang account, naiiwan sa `.claude.json` nito ang mga server ng group.

Tinatanggihan ang pagbabagong maglilipat ng data ng tumatakbong account, at sinasabi kung aling account iyon, kahit nagsimula lang ito habang bukas ang plano. Tinatanggihan din ang planong naluma dahil binago ng ibang ccam process ang mga group, at ito ang mensahe: `the groups changed while this plan waited; nothing was moved, make the change again`. Habang may ibang ccam process na nagbabago ng mga group, `another ccam process is changing the groups right now` ang sinasabi ng bagong pagbabago, pagpapalit ng pangalan o pag-alis. Kapag may pagbabagong huminto sa kalagitnaan, naghihintay ang mga ito hanggang tapusin iyon ng `F` sa tab na Health (o ng `ccam doctor --fix`).

## Pagdaragdag ng account

Binubuksan ng `a` ang wizard na ginagamit din ng `ccam add` sa terminal:

1. Ang pangalan ng account.
2. Paano ito magsa-sign in: Claude subscription ngayon (sa browser), [API key](/features/api), o Claude subscription mamaya.
3. Kung API key: kung saan babasahin ng ccam ang key sa bawat pagsisimula (`env:NAME` o `command:COMMAND`), ang endpoint, kung paano ipinapadala ang key, at ang model.
4. Ang mga group na sasalihan, na naka-check na ang `default` (kung wala pang group, kung ano ang ishe-share ng group na `default`).
5. Isang shortcut command, kung gusto mo.
6. Isang buod na kukumpirmahin mo.

Bumabalik nang isang hakbang ang `Esc`; sa unang hakbang, isinasara nito ang wizard.

## Pag-alis ng account

Nagtatanong muna ang `x` bago may mangyari, at No ang nakapili. Sinasabi rin nito kung ano ang gagawin ng pag-alis: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Walang login na babawiin sa API key account, at hindi ina-log out ang account kapag may ibang account na may hawak ng parehong login. Nananatili ang folder ng in-import na account: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Mga kulay

Sinusunod ng mga kulay ang mga color role sa terminal UI ng Claude Code, kaya bagay ang ccam sa tabi nito. Nakabatay sa pangalan ng bawat group ang kulay nito. Tinatanong ng ccam sa terminal kung ano ang background nito, at pumipili ito ng light o dark na tema. Puwede mo ring itakda ang tema sa itaas ng `config.toml`, bago ang unang `[[group]]`, `[[profile]]` o `[[folder]]`:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Para sa red-green color blindness ang mga temang `-daltonized`, at ginagamit ng mga temang `-ansi` ang sariling 16 na kulay ng terminal. Pinapatay ng `NO_COLOR` ang mga kulay.

## Pagkopya ng mga nadagdag sa ~/.claude

May mga tool na nag-i-install ng mga skill, plugin, hook o MCP server nila sa `~/.claude` at `~/.claude.json`, kung saan binabasa ang mga ito ng karaniwang `claude` pero hindi ng mga account ng ccam. Sa bawat pagbukas ng dashboard, ikinukumpara ng ccam sa background ang mga file na iyon sa nakita nito noong huli. Kapag may bagong item na aabot sa mga account, nagtatanong ito nang isang beses kapag walang ibang dialog na bukas:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- Kinokopya ito ng `1`. Napupunta ang bawat item sa group na nagshe-share nito, kaya isang beses itong nakukuha ng lahat ng miyembro nito, at sa folder ng bawat account na walang nakukuhang item mula sa anumang group. Sinasabi ng status line kung aling mga account ang nakakuha nito.
- Itinatala ng `2` kung ano ang laman ng `~/.claude` ngayon at walang kinokopya: `skipped; ccam asks again when ~/.claude changes`.
- Isinasara ng `Esc` ang dialog at walang itinatala, kaya magtatanong ulit ang susunod na dashboard.

Sa unang beses, wala pang tala ang ccam, kaya ang pamagat ng dialog ay `Copy from ~/.claude` at nakalista rito ang mga mayroon sa `~/.claude` na kulang sa mga account. Kapag walang magbabago, walang itatanong ang dashboard.

Ang kinokopya: `settings.json`, `keybindings.json`, `CLAUDE.md`, ang mga folder na `agents`, `commands`, `skills`, `plugins`, `output-styles` at `rules`, at ang mga user MCP server ng `~/.claude.json`: ang mga item na puwedeng i-share ng isang [group](/features/share), maliban sa kasaysayan ng usapan. Hindi nito binubura ang mga inalis sa `~/.claude`, at hindi nito isinasama ang `hooks/`, `skills/synced/` at mga login token.

- Hindi gagalawin ang file na binago ng isang account. Pinapalitan lang ng ccam ang isang file kapag ang kopya ng account ay ang huling nakita ng ccam sa `~/.claude`; kung hindi, nagtatapos ang status line sa `1 file differs in the accounts and stays as it is`. Pinagsasama naman ang `settings.json` at `keybindings.json`: idinaragdag ang mga bagong key at nananaig ang sariling value ng account. Itinuturo sa folder ng group o ng account ang mga path sa mga plugin registry.
- Isang checkout ang plugin marketplace (`plugins/marketplaces/<name>`), kaya buo itong ina-update ng ccam o hindi talaga: kapag hawak pa ng account ang lahat ng laman nito gaya ng huling nakita ng ccam sa `~/.claude`. Kapag may binago ang account sa alinman sa mga file nito, mananatili ang buong marketplace ayon sa account; kapag kulang sa account ang marketplace na nakita na dati ng ccam, walang makokopya rito. Ang marketplace na bago sa `~/.claude` ay mapupunta sa bawat account.
- Bago palitan o pagsamahin ang isang file, kinokopya muna ito sa `.ccam-backup/<time>/` sa folder ng group o ng account na iyon.
- Hindi isinusulat ang `.claude.json` ng tumatakbong account habang maaari ring magsulat dito ang Claude Code: naghihintay ang mga MCP server nito, sinasabi ng status line na `MCP servers wait until no session runs in side`, at magtatanong ulit ang susunod na dashboard pagkatapos matapos ang session.
- Binabasa lang ang `~/.claude` at `~/.claude.json`. Itinatago ng ccam ang tala nito sa `~/.local/state/ccam/claude-home.json`.

## Kaligtasan at mga espesyal na kaso

- Tinatawag ng dashboard ang parehong mga function na ginagamit ng mga command, kaya umiiral pa rin ang bawat patakaran: may plano bago maglipat ng data, tinatanggihan ang pagbabago sa tumatakbong account, may backup, at hindi kailanman lumalabas sa account ang mga login token nito.
- Walang dry run ang dashboard. Kapag walang pangalan, ipi-print ng `ccam --dry-run` kung paano magsisimula ang account ng folder na ito, at sa isang account, nag-aalok ang `o` ng dry run para sa iisang pagsisimulang iyon.
- Ibinabalik sa dati ang terminal bago magsimula ang Claude Code o bago bumukas ang login.
- Kapag masyadong maliit ang screen para sa isang dialog, ang mga hilera ng tab ang unang nawawala, at pinuputol ang mga linya gamit ang `…` sa halip na i-wrap. Kapag mababa ang screen, ang mga blangkong linya at ang paglalarawan ng tab ang sunod na nawawala, para manatiling nakikita ang linya ng mga pahiwatig ng key. Kapag kulang sa 40 column o 8 hilera, `Too small: ccam needs 40x8 (now 36x7)` lang ang ipinapakita ng dashboard.
- Kapag pinindot ang `Ctrl+C` habang inilalapat ang isang pagbabago, pag-alis, update o pag-aayos, hinihintay muna ng ccam na matapos iyon: `ccam quits when it is done.` ang sinasabi ng status line.
- Kapag na-update na ng `U` ang ccam, hindi na lumalabas ulit ang alok pagbalik ng dashboard mula sa pagdaragdag ng account o sa login.

## Kaugnay

- [Pag-share sa pagitan ng mga account](/features/share)
- [Pag-switch ng account](/features/launch)
- [Pagdaragdag ng mga account](/features/accounts)
- [Usage ng bawat account](/features/usage)
