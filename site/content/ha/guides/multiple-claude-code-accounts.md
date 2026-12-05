---
title: "Amfani da asusun Claude Code da dama a kwamfuta ɗaya"
description: "Ka gudanar da asusun Claude Code da dama gefe da gefe da CLAUDE_CONFIG_DIR, da hannu ta shell alias ko ta atomatik da ccam, sannan ka sauya tsakaninsu."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Ka ba kowane asusu foldar saiti daban. Claude Code yana karanta foldar daga environment variable ɗin `CLAUDE_CONFIG_DIR`, kuma kowace folda tana riƙe shigarta, saitunanta da tarihinta. Saboda haka kowane asusu yana nan a shiga, kuma za ka iya gudanar da su a lokaci ɗaya. Za ka iya saita hakan da hannu ta shell alias, ko ka bar ccam ya yi maka.

## Ta yaya zan saita shi da hannu?

Wannan ita ce hanyar da [takardun Claude Code suka bayyana](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Ka ƙara layi ɗaya ga kowane ƙarin asusu a `~/.bashrc` ko `~/.zshrc`:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Ka buɗe sabon terminal ka gudanar da `claude-work`. Claude Code zai ce ka shiga, domin foldar sabuwa ce. Daga nan, `claude` shi ne asusunka na farko, `claude-work` kuma na biyu.

A Windows ba tare da WSL ba, function na PowerShell a cikin profile ɗinka (`notepad $PROFILE`) yana yin aiki iri ɗaya:

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Me hanyar alias ba ta kula da shi ba?

Tana aiki sosai ga asusu biyu. Ga abubuwan da ya kamata ka sani:

- Kowace folda tana farawa babu komai: babu saituna, babu `CLAUDE.md`, babu sabobin MCP, babu agents ko skills. Kai ne za ka kwafa abin da kake buƙata ko ka haɗa shi ta mahaɗi, sannan ka riƙa daidaita kwafin da kanka.
- Alias yana aiki ne kawai a shell na mu'amala. Rubutun umarni, Makefiles da sauran shirye-shirye ba sa ganin sa.
- Sabobin MCP suna cikin `.claude.json`, tare da bayanan shiga, don haka ba za ka iya kawai haɗa su tsakanin foldoji ta mahaɗi ba.
- Tattaunawa tana zama a asusun da aka fara ta, don haka ba za ka iya ci gaba da ita a wani asusu ba.
- Babu abin da ke nuna amfanin dukan asusai a lokaci ɗaya.

## Zan iya sauya asusu da /login maimakon haka?

E, idan kana sauyawa ne jefi-jefi. Idan ka rubuta `/login` a cikin Claude Code, yana [sauya asusun](https://code.claude.com/docs/en/quickstart) foldar da kake ciki. Asusu ɗaya ne kawai ke cikin shiga a lokaci guda, don haka a kowane sauyi sai ka sake shiga, kuma ba za ka iya gudanar da asusu biyu gefe da gefe ba. Foldoji daban-daban suna kauce wa matsalolin biyu.

## Ta yaya zan saita shi da ccam?

ccam yana yin wannan abu ɗaya ta atomatik, kuma yana cike sauran giɓin:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Yanzu `ccam personal` da `ccam work` suna fara asusun biyu, haka ma `ccwork`, gajeren umarnin da ka ba asusun aiki. Tunda shirye-shirye ne na gaske, ba alias ba, suna aiki a rubutun umarni ma. Ka gudanar da `ccam` shi kaɗai don ka zaɓi asusu daga jeri, ko `ccam use work` don ka mai da shi asusun tsoho.

Ana raba saituna, `CLAUDE.md`, sabobin MCP da extensions tun daga farko. `ccam next --continue` yana ci gaba da tattaunawa a ɗayan asusun. Idan ka kunna raba tarihin tattaunawa, asusun biyu suna aiki a kan tattaunawa ɗaya, ba a kan kwafinta ba. `ccam usage` yana nuna amfanin awa 5 da na mako na kowane asusu a lokaci ɗaya.

Idan kana amfani da `~/.claude` tuni, ka gudanar da `ccam import` maimakon ka sake ƙara wannan asusun, ko `ccam migrate` don ka kwafi saitunansa, sabobin MCP da extensions ɗinsa zuwa rukunin `default` da ake rabawa.

## Ta yaya zan san asusun da ke aiki?

A cikin Claude Code, `/status` yana nuna asusun da ka shiga da shi. Da ccam, ka gudanar da `ccam statusline install` sau ɗaya, sannan layin matsayi zai riƙa nuna sunan asusun da amfaninsa koyaushe, misali `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Shin wannan yana aiki a Windows da WSL?

Claude Code yana aiki [kai tsaye a Windows da kuma cikin WSL](https://code.claude.com/docs/en/setup). `CLAUDE_CONFIG_DIR` yana aiki a duka biyun, don haka alias ko function na PowerShell da ke sama ya isa a Windows ba tare da WSL ba. ccam ma yana aiki a Windows kanta: ka girka shi a PowerShell da `irm https://ccam.dev/install.ps1 | iex`, ko a cikin WSL da umarnin Linux. Gajerun umarni suna zama `ccwork.exe`, kuma raba fayiloli kamar `settings.json` yana buƙatar Developer Mode ([Girka ccam](/docs/install)).

## Magance matsaloli

**Claude Code yana ce mini in shiga a duk lokacin da na fara shi.** Farawar farko a sabuwar folda koyaushe tana neman shiga. Idan ya ci gaba da tambaya, shigar ta ƙare ko an cire ta: ka gudanar da `ccam login work` (ko ka fara alias ɗin sau ɗaya ka shiga).

**Sabar MCP tana bayyana a asusu ɗaya kawai.** Sabobin da ka ƙara a cikin zama da `claude mcp add` na wannan asusun ne, kuma idan babu `-s user`, na wannan foldar kaɗai. Ka matsar da sabar zuwa dukan asusai da `ccam mcp import work <server>`.

**Saituna sun bambanta tsakanin asusai.** `ccam share work` yana buga abin da asusun ke rabawa da kuma ta wane rukuni; `ccam group join default work` yana sa ya raba abin da `default` ke rabawa, bayan ya nuna maka abin da zai canza. `ccam doctor --fix` yana gyara mahaɗan da suka lalace, kuma yana ajiye kwafin kowane fayil da ya canza.

**Asusu biyu sun buɗe tattaunawa ɗaya.** Ka guji aiki a kan tattaunawa ɗaya a asusu biyu a lokaci guda. ccam yana gargaɗinka idan ka yi ƙoƙarin hakan.

## Wanne zan zaɓa?

Ga asusu biyu da babu abin da suke rabawa, alias ya isa. Idan kana son saituna da sabobin MCP da ake rabawa, ƙarin asusai, ganin amfani a kallo ɗaya, ko ci gaba da tattaunawa, ccam yana ɗauke maka wahalar lura da komai da kanka. [Kwatanta da alias](/compare/aliases) yana jera bambance-bambancen gefe da gefe, [ccam da sauran masu sauya asusu](/compare/account-switchers) kuma yana bayani kan kayan aikin da ke musanya shiga ɗaya maimakon haka.

Ko an yarda ka yi amfani da asusu fiye da ɗaya ya dogara ne da sharuɗɗan da suka shafi kowanne. Ka karanta waɗannan sharuɗɗan kafin ka fara.

**Kujerun Team da Enterprise.** Zaɓin asusu na atomatik (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, `n` a dashboard, da kuma [`auto_switch`](/features/auto-switch) da zarar ka kunna shi) yana kuma sauyawa tsakanin kujerun ƙungiyar Claude Team ko Enterprise ɗaya, abin da zai iya saɓa wa sharuɗɗan Anthropic. Ka karanta [Tambayoyin da ake yawan yi](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts), kuma ka tuntuɓi ƙungiyarka da Anthropic kafin ka dogara da shi.
