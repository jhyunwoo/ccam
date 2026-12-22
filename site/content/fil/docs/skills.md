---
title: Mga skill at plugin
metaTitle: Mga skill at plugin ng ccam para sa Claude Code
description: I-install ang mga Claude Code plugin ng ccam, at alamin kung ano ang ginagawa ng bawat skill at command, kailan ito gagamitin at ano ang sasabihin kay Claude.
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

Command na tina-type mo sa terminal ang `ccam`. Dinadala ito ng mga plugin nito sa Claude Code, kaya puwede kang magtanong sa simpleng salita: "aling account ang may natitira?", "gamitin mo ang iba kong account para dito", "bakit wala rito ang skill na ito?" Patatakbuhin na ni Claude ang tamang `ccam` command para sa iyo.

May tatlong plugin. Ang una lang ang kailangan ng karamihan.

| Plugin | Para saan ito | Ano ang idinadagdag nito |
| --- | --- | --- |
| `ccam` | Paggamit ng mga account mo mula sa loob ng Claude Code | ang skill na `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` at notification kapag naabot ang usage limit |
| `ccam-agents` | Pagbabantay sa mga agent na gumagawa para sa session mo | isang pane sa tabi ng usapan, `/ccam-agents` |
| `ccam-herdr` | Paggamit ng ccam sa herdr o sa Herdr app | mga pangalan ng account sa sidebar ng herdr at sa mga terminal ng Herdr app, mga usapang bumabalik pagkatapos ng restart |

Ang skill ay hanay ng mga tagubilin na binabasa ni Claude kapag tumugma rito ang hiling mo, kaya hindi mo kailangang tandaan ang pangalan nito. Ikaw mismo ang magta-type ng anumang nagsisimula sa `/`. Puwede ring simulan ni Claude nang kusa ang `/ccam:usage`, `/ccam:ext` at `/ccam:agent-driven-development` kapag bagay ang mga ito sa hiling mo. Tumatakbo lang ang `/ccam:switch` kapag ikaw ang nag-type nito.

## Alin ang kailangan ko?

| Gusto mong | Gamitin |
| --- | --- |
| makita kung aling account ang may natitira | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), o magtanong kay Claude |
| ituloy ang usapang ito sa ibang account | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| ipagawa sa iba mong account ang mga bahagi ng malaking task | [ang skill na `ccam`](#the-ccam-skill-ask-in-plain-words): "gamitin mo ang iba kong account para dito" |
| isagawa ang nakasulat na plan, na may review pagkatapos ng bawat task | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| alamin kung bakit nawawala ang isang skill o MCP server sa isang account | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| makita kung aling mga agent ang tumatakbo, at bilang aling account | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| makilala ang mga account mo sa herdr o sa Herdr app | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## I-install ang mga plugin

Kailangan mo munang may ccam mismo ([I-install ang ccam](/docs/install)), at dapat nasa `PATH` na nakikita ng Claude Code ang `ccam`. Kailangan ng mga command sa ibaba ng Claude Code 2.1.292 o mas bago; ibinibigay ng `claude update` ang pinakabagong bersyon.

### 1. I-install

Simulan ang Claude Code gamit ang ccam, halimbawa `ccam work`, at i-type ito sa prompt nito:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Idagdag lang ang dalawa pa kung kailangan mo ang mga ito:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Puwede ka ring mag-install mula sa shell. Ipinapasa ng ccam sa Claude Code ang lahat ng nasa pagkatapos ng pangalan ng account:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Baka hindi ma-load ng session na bukas na ang plugin hangga't hindi mo ito sinisimulan ulit.

### 2. Alamin kung aling mga account ang mayroon nito

Ang lahat ng account na nagshe-share ng mga extension at `settings.json` sa isang group, gaya ng group na `default`, ay naglo-load ng plugin na isang beses mo lang ini-install. Ipinapakita ng `ccam ext` kung sino ang mayroon nito:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

Ibig sabihin ng `default`, galing sa group na iyon ang plugin ng account, at ibig sabihin ng `account`, nasa sarili nitong folder ang plugin. Ibig sabihin ng `-`, wala itong plugin: simulan ang account na iyon (`ccam side`) at i-install din doon. Ibig sabihin ng `(off)`, naka-install ito pero naka-off; i-on ito gamit ang `/plugin` sa isang session ng account na iyon.

### 3. I-update o alisin

Para makakuha ng bagong bersyon, i-type ang `/plugin`, buksan ang plugin sa tab na **Installed** at piliin ang **Update now**, o patakbuhin ito sa shell:

```sh
ccam work plugin update ccam@ccam
```

Galing ang mga plugin sa iisang repository ng ccam, at puwedeng gumamit ng bagong option ng ccam ang bagong skill, kaya patakbuhin din ang `ccam update`.

Para mag-alis ng plugin, i-type ito sa isang session. Para i-off ito nang pansamantala, gamitin ang tab na **Installed**.

```text
/plugin uninstall ccam@ccam
```

Simulan ulit ang session pagkatapos ng update. Pati ang mga pagbabagong ito ay shine-share ng mga account na nagshe-share ng plugin sa isang group: ang i-update, i-off o alisin mo sa isa sa mga ito ay magbabago para sa lahat.

## Ang skill na ccam: magtanong sa simpleng salita

Ito ang skill na pinakamadalas mong magagamit, at hindi mo ito tinatawag. Binabasa ito ni Claude kapag pinag-uusapan mo ang mga account mo, ang usage limit o ang sabay-sabay na trabaho. Itinuturo nito kay Claude kung aling `ccam` command ang sasagot sa tanong mo at kung alin ang dapat niyang iwan sa iyo.

**Gamitin ito kapag**

- malapit ka nang magsimula ng malaking gawain at gusto mong malaman kung aling account ang may natitira para rito;
- sobrang laki ng isang task kaya mauubos nito ang 5-oras na limit ng account na ito;
- marami kang magkakahiwalay na trabaho, gaya ng mga test na aayusin sa tatlong package;
- gusto mo ng pangalawang opinyon sa isang pagbabago mula sa agent na hindi pa nakakakita ng usapan mo;
- gumagana ang isang skill o MCP server sa isang account pero hindi sa iba.

**Ano ang sasabihin**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

Sa ikalawa at ikatlong request, sinisimulan ni Claude ang mga agent gamit ang [`ccam agent`](/features/agent). Bawat isa ay tumatakbo bilang isa sa iba mong account, sa parehong folder at may parehong permission mode ng session mo, at sa account na iyon napupunta ang usage nito. Hinihintay ni Claude ang mga sagot nila at pinagsasama ang mga ito.

**Bago ka magpasa ng trabaho**

- **Hayaang gumawa ng mga pagbabago ang mga agent.** Hindi makakahingi sa iyo ng permission ang isang agent. Sa default na permission mode, puwede itong magbasa, pero hindi ito puwedeng magbago ng file o magpatakbo ng test. Kung dapat nitong gawin iyon, i-switch muna ang session mo sa `acceptEdits` o `auto` sa pamamagitan ng pagpindot sa Shift+Tab. Sa `acceptEdits`, ang mga command lang na pinapayagan ng mga rule mong `permissions.allow` ang pinapatakbo ng agent.
- **Alamin kung aling mga account ang makakatulong.** Mga account na magkapareho ang uri lang ang ginagamit ng ccam: mula sa seat ng Team o Enterprise, ang iba pang seat ng parehong organisasyon; mula sa personal na plan, ang iba mo pang personal na plan. Hindi ginagamit ang mga account na API key.
- **Basahin ang terms.** Puwedeng labag sa terms ng Anthropic ang pagpapatakbo ng trabaho sa ibang seat. Basahin muna ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts).

Para gawin ito ni Claude nang hindi mo kailangang hilingin tuwing may task, isulat ito sa `CLAUDE.md` mo:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Mahalagang malaman**

- Hindi nakikita ng agent ang usapan mo. Nagsusulat si Claude ng task na kayang tumayo nang mag-isa, kaya habang mas malinaw mong sinasabi ang gusto mo, mas maganda ang resulta.
- Nagpapatungan ang mga agent na sabay na nagbabago ng iisang file. Humiling ng mga bahaging hindi nagsasapawan.
- Sa herdr at sa Herdr app, may sariling pane o terminal ang bawat agent. Doon mo masasagot ang mga tanong nito tungkol sa permission, at puwede rin itong tumakbo bilang account na ginagamit mo.
- May sarili ring gastos sa oras at usage ang pagpasa ng trabaho. Para sa maliit na task, hayaang si Claude na ang gumawa nang direkta.
- Sa skill na ito, nagmumungkahi lang si Claude ng mga command na nagla-log in o naglilipat ng file, gaya ng `ccam add`, `ccam login` o `ccam migrate`, sa halip na patakbuhin ang mga ito. Sinasabi rin nito kay Claude na huwag kailanman i-on para sa iyo ang [awtomatikong pag-switch](/features/auto-switch).

## /ccam:usage: tingnan ang usage ng bawat account

Tinitingnan ni Claude ang 5-oras at lingguhang usage ng lahat ng account mo at sinasabi sa iyo, sa isa o dalawang pangungusap, kung alin ang may pinakamaraming natitira, alin ang malapit sa limit at kailan magre-reset ang limit na iyon.

**Gamitin ito kapag** gusto mong mag-check nang mabilis nang hindi umaalis sa usapan: bago ang mahabang task, bago ka magpasa ng trabaho sa ibang account, o kapag nagsisimula nang banggitin ng mga sagot ang isang limit.

```text
/ccam:usage
```

**Mahalagang malaman**

- Para sa buong table, i-type ang `! ccam usage` sa prompt ng Claude Code o patakbuhin ang `ccam usage` sa shell. Gumagana rin ito sa limit, kapag hindi na makapagsulat ng buod si Claude.
- Para laging nakikita ang mga numero, ilagay ang mga ito sa [status line](/features/usage#usage-in-the-status-line).

## /ccam:switch: ituloy sa ibang account

Ipinapasa nito ang usapang ito sa ibang account. Itutuloy mo kung saan ka huminto, kasama ang buong usapan.

**Gamitin ito kapag**

- naabot na ng account na ito ang limit nito, o malapit na, at ayaw mong hintayin ang reset;
- sinimulan mo ang usapan bilang maling account at gusto mo itong ituloy bilang tamang account. Nananatili ang orihinal sa unang account, maliban kung nagshe-share ng kasaysayan ang dalawang account.

```text
/ccam:switch
/ccam:switch side
```

Pagkatapos, i-type ang `/exit` at patakbuhin ito sa parehong folder:

```sh
ccam next --continue
```

Kapag hindi ka nagbigay ng pangalan ng account, kukunin ng ccam ang susunod sa pagkakasunod-sunod, kahit halos puno na ito. Para pumunta sa may pinakamaraming natitira, ito ang patakbuhin:

```sh
ccam next --auto --continue
```

**Mahalagang malaman**

- Gumagana ito kahit sa limit, dahil tinatapos nito ang turn bago pa magpadala ng anuman kay Claude.
- Ikaw lang ang puwedeng magpatakbo nito. Hindi makakapag-switch ng account nang mag-isa si Claude gamit ang command na ito.
- Nagtatanong muna ang ccam kapag nasa labas ng organisasyon ng usapang ito ang account na pinangalanan mo, halimbawa isang personal na plan habang nagtatrabaho ka sa seat ng Team.
- Kapag may `relay = true` sa `config.toml`, ang ccam na ang gagawa ng `/exit` at ng pangalawang command para sa iyo sa Linux at macOS ([Relay](/features/next#relay)).
- Para sa napakahabang usapan, nagsisimula ang `ccam next --continue --brief` ng bagong usapan mula sa buod, na mas mura nang malaki para sa kabilang account.

Sinasabi rin ng plugin kapag huminto ang isang session sa limit, sa pamamagitan ng desktop notification sa mga terminal na may suporta nito. Tingnan ang [Pagpapatuloy sa limit](/features/next#inside-claude-code).

## /ccam:ext: alamin kung ano ang kulang

Tinitingnan ni Claude kung aling mga skill, command, plugin, MCP server at hook ang nilo-load ng bawat account at kung saan galing ang bawat isa. Pagkatapos, sinasabi nito kung ano ang sira at kung aling command ang aayos nito.

**Gamitin ito kapag**

- gumagana ang isang skill, command o MCP server sa isang account pero hindi sa iba;
- kaka-install mo lang ng isang bagay at gusto mong malaman kung aling mga account ang nakakuha nito;
- may MCP server na humihiling na mag-sign in ka ulit sa isang account.

```text
/ccam:ext
```

**Mahalagang malaman**

- Tumitingin lang ito. Para sa buong listahan, patakbuhin ang `ccam ext` sa shell. Para ayusin ang mga sirang link, patakbuhin ang `ccam doctor --fix`; para i-share ang server na sarili lang na idinagdag ng isang account, patakbuhin ang `ccam mcp import <account> <server>`.
- Ipinapaliwanag ng [Pagsusuri ng mga extension](/features/ext) ang bawat column at bawat problemang puwede nitong iulat.

## /ccam:agent-driven-development: isagawa ang isang plan

Isinasagawa nito ang nakasulat na implementation plan, isa-isang task, gamit ang iba mong account. Para sa bawat task, isang agent ang nagsusulat ng code, nagte-test at nagko-commit nito, at ibang agent ang nagre-review. Inaayos at nire-review ulit ang mga importanteng problema bago magsimula ang susunod na task, hanggang limang round. Itinatala para sa dulo ang maliliit na problema at ang mga bukas pa rin pagkatapos noon, kapag nire-review ng isa pang agent ang buong branch.

**Gamitin ito kapag**

- may plan ka na may ilang task na hindi masyadong magkaugnay;
- masyadong mahaba ang trabaho para sa limit ng isang account;
- gusto mong ma-review ang bawat hakbang ng agent na hindi sumulat nito.

**Iba ang gamitin kapag** wala pang plan (ipasulat muna kay Claude ang isa), maliit ang pagbabago, o sobrang magkakabuhol ang mga task kaya dapat gawin nang minsanan. Mas malaki ang usage ng review pagkatapos ng bawat task kaysa sa paggawa ng lahat sa isang usapan.

**Paano gamitin**

1. Maghanda ng plan sa isang file, sa git repository na may kahit isang commit. Kailangan ng bawat task ng heading gaya ng `## Task 1: Add the parser`, na may salitang Ingles na `Task`. Puwede mo itong ipagawa kay Claude: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Basahin ang plan at itama ito. Pagkatapos nito, tuloy-tuloy na itong gagawin ni Claude nang hindi nagtatanong sa bawat hakbang.
3. I-set ang permission mode sa `acceptEdits`, `auto` o `bypassPermissions` sa pamamagitan ng pagpindot sa Shift+Tab. Nakukuha ng mga agent ang parehong mode ng session mo, at sa default mode, hindi sila puwedeng magbago ng file. Sa `acceptEdits`, kailangan din ng mga account ng mga rule na `permissions.allow` para sa mga test at commit command mo.
4. Simulan ito:

```text
/ccam:agent-driven-development docs/plan.md
```

**Mahalagang malaman**

- Gumagana ito sa hiwalay na git worktree o sa isang branch, hindi sa `main`, maliban kung pumayag ka roon.
- Humihinto ito at nagtatanong bago ang anumang hindi na mababawi, may kinalaman sa seguridad o lampas sa branch nito, gaya ng merge o push sa shared na branch, at kapag masyadong malabo ang plan para sundin. Ito na ang magpapasya sa lahat ng iba pa. Sa dulo, inililista nito ang mga desisyong iyon at tinatanong kung ano ang gagawin sa branch.
- Nasa `.ccam/add/` sa repository mo ang progreso, na hindi isinasama ng git. Para magpatuloy pagkatapos ng pahinga, i-type ulit ang parehong command sa parehong folder.
- Ang parehong mga account ang puwedeng tumulong gaya ng sa [skill na `ccam`](#the-ccam-skill-ask-in-plain-words), at pareho ang terms.
- Kapag walang ibang account na may natitira, ang sariling subagent ng session ang gagawa ng hakbang na iyon.
- Hango ito sa isang skill ng superpowers plugin (subagent-driven development). Hindi mo kailangan ang plugin na iyon.

## Ang plugin na ccam-agents: bantayan ang mga agent

Nagbubukas ito ng pane sa tabi ng usapan na nagpapakita, bilang tree, ng mga agent na gumagawa para sa session na ito: ang mga agent sa iba mong account, kasama ang account na kinatatakbuhan ng bawat isa, at ang sariling mga subagent ng Claude Code. May state ang bawat isa, pati kung gaano na katagal itong tumatakbo at ang task nito. Ipinapakita ng status line kung ilan ang tumatakbo.

**Gamitin ito kapag** nagpapasa ka ng trabaho sa ilang agent nang sabay-sabay, o nagsasagawa ng plan, at gusto mong makita ang nangyayari nang hindi nagtatanong kay Claude.

```text
/ccam-agents
```

**Mahalagang malaman**

- Kusang bumubukas ang pane sa unang agent kapag hindi bababa sa 144 column ang lapad ng terminal. Binubuksan ito ng command sa anumang lapad.
- Kailangan nito ng bersyon ng Claude Code na sumusuporta sa mga mod. Kung wala nito, ipini-print ng `ccam agent --list` ang mga agent na tumakbo sa iba mong account.
- Ipinapaliwanag ng [Pane ng mga agent](/docs/install#agents-pane) ang mga simbolo.

## Ang plugin na ccam-herdr: mga pangalan at pagbabalik

Para sa mga nagpapatakbo ng ilang session nang magkakatabi sa herdr o sa Herdr app. Ipinapakita ng sidebar ng herdr kung aling account ang kinatatakbuhan ng bawat session. Iniingatan ng Herdr app ang account bilang label sa terminal, na ipini-print ng `hc get $HC_TERMINAL_ID`; hindi ito ipinapakita ng sidebar nito. Pagkatapos ng restart, ang session na nakatapos na ng kahit isang turn ay bumabalik bilang parehong account, sa parehong usapan (hindi sa Herdr app sa Windows).

**Gamitin ito kapag** nakabukas nang sabay ang ilang account mo sa herdr o sa Herdr app. Sa labas ng dalawang program na iyon, wala itong ginagawa.

Walang command na ita-type: gumagana ito mula sa susunod na session na sisimulan mo gamit ang `ccam <name>`. Nasa [Paggamit ng herdr at ng Herdr app sa ccam](/guides/herdr) ang mga bersyong kailangan nito at isang pagsusuri na gumagana ito.

## Pagsasama-sama ng lahat

**Bago ang malaking task.** I-type ang `/ccam:usage`. Kung halos puno na ang account na ito, simulan ang trabaho sa iba (`ccam side`), o hilingin kay Claude na hatiin ang trabaho sa iba mong account.

**May limit sa gitna ng trabaho.** I-type ang `/ccam:switch`, pagkatapos ang `/exit`, saka patakbuhin ang `ccam next --auto --continue`. Para ang ccam na ang gumawa ng lahat ng ito, basahin muna ang tungkol sa [awtomatikong pag-switch](/features/auto-switch), kasama ang sinasabi ng terms ng Anthropic.

**Feature na buong araw ang aabutin.** Ipasulat kay Claude ang isang plan, basahin ito, saka patakbuhin ang `/ccam:agent-driven-development`. Kapag naka-install ang `ccam-agents`, masusundan mo ang progreso sa pane.

**Bagong MCP server na iisang account lang ang may.** I-type ang `/ccam:ext`, saka patakbuhin ang command na imumungkahi ni Claude.

## Kapag hindi tumutugon ang isang skill

1. I-type ang `/` at hanapin ang `ccam:` sa listahan. Kung wala roon, hindi naka-load ang plugin: patakbuhin ang `ccam ext` sa shell at tingnan ang bahaging `Plugins`.
2. Simulan ulit ang session. Baka hindi pa naka-load ang plugin na na-install o na-update habang bukas ito.
3. I-type ang `! ccam version` sa prompt ng Claude Code. Kung hindi mahanap ang command, idagdag ang folder ng ccam sa `PATH` mo ([I-install ang ccam](/docs/install)) at simulan ulit ang Claude Code.
4. Kung si Claude mismo ang gumagawa ng trabaho kahit gusto mong iba mong account ang gumawa, sabihin ito nang tahasan: "gamitin mo ang `ccam agent`". Puwede mo ring i-type ang `/ccam:ccam` para basahin ni Claude ang skill.
5. Patakbuhin ang `ccam doctor`. Hinahanap nito ang mga sirang link, login at path ng plugin.
