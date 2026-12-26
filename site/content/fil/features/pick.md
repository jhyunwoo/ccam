---
title: "Pagpili ng account para sa mga script"
description: "Ipi-print ng ccam pick para sa script ang account na may pinakamaraming natitira, iba-iba ang account ng sabay na worker, at 75 ang exit code kapag wala."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

Ipi-print ng `ccam pick` ang pangalan ng naka-log in na account na may pinakamaraming natitira, para masimulan ng isang script ang Claude Code gamit ito. Magkakaibang account ang napupunta sa mga worker na sabay-sabay na sinimulan, hangga't may sapat na account na may natitira, kaya kumakalat sa mga account mo ang isang batch ng mga `claude -p` job sa halip na simutin ang iisang account.

## Paggamit

### Pagsisimula ng job sa napiling account

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

Pangalan lang ng account ang ipi-print ng `ccam pick`, kaya sinisimulan ng `ccam "$(ccam pick)"` ang Claude Code bilang account na iyon. Mga exit code: `0` kasama ang pangalan sa standard output, `75` (`EX_TEMPFAIL`) kapag walang account na may natitira o walang naka-log in, at `1` para sa ibang error, gaya ng maling flag. Tingnan sa script kung `75` ang lumabas, o pahintayin ang job gamit ang `--wait` (sa ibaba).

**Mga seat ng Team at Enterprise.** Lumilipat din ang awtomatikong pagpili ng account (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, ang `n` sa dashboard at, kapag in-on mo na, ang [`auto_switch`](/features/auto-switch)) sa pagitan ng mga seat ng iisang Claude Team o Enterprise na organisasyon, at maaaring labag ito sa terms ng Anthropic. Basahin ang [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) at magtanong muna sa organisasyon mo at sa Anthropic bago ka umasa rito.

### Pagkakalat ng sabay-sabay na job

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Tinatandaan ng bawat `ccam pick` ang napili nito nang 2 minuto, at hindi isinasama ng susunod na pick ang account na iyon habang may natitira pa sa iba. Kaya sa tatlong magkakaibang account nagsisimula ang tatlong job sa itaas kapag may natitira sa tatlo ([Paano ito gumagana](#how-it-works)).

### Pagtingin kung bakit napili ang isang account

```sh
ccam pick --json
```

Ipi-print ng `--json` ang account, ang 5-oras at lingguhang usage nito, kung saan galing ang mga numero at kung bakit ito napili:

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Pagbabago sa paraan ng pagpili

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: bilangin din ang lingguhang window ng model na iyon, gaya ng `opus`, para hindi mapili sa isang Opus job ang account na ubos na ang Opus allowance.
- `--max-usage <1-100>`: nauuna ang mga account na mas mababa rito ang usage. Kapag wala ito, ang `auto_max_usage` ang nalalapat, at kung wala rin iyon, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: kinukuha ng `headroom` ang may pinakamaliit na lingguhang usage sa mga account na nasa loob ng 3 puntos ng pinakamababang 5-oras na usage, ng `expiring` ang pinakamaagang 5-oras na reset, ng `expiring-weekly` ang pinakamaagang lingguhang reset, at ng `balance` ang may pinakamaraming natitirang lingguhang quota bawat araw, na inuuna ang may mas kaunting tumatakbong session. Kapag wala ito, ang `auto_strategy` ang nalalapat, at kung wala rin iyon, ang `headroom`.
- `--cross-org`: pumili rin sa mga account ng ibang organisasyon. Kapag wala ito, ang `cross_org` ang nagpapasya, at naka-off ito maliban kung itakda mo.

Ganoon din pumipili ang `ccam --dry-run pick`, pero hindi nito itinatala ang pick, kaya puwedeng piliin ulit ng susunod na pick ang parehong account.

### Kapag walang account na may natitira

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

Sa `--wait`, hinihintay na lang ng ccam na mag-reset ang unang account sa halip na lumabas na may code 75, nang hanggang 5 oras o kung gaano katagal ang ibigay mo. Pagkatapos ng `=` inilalagay ang value: tinatanggihan ang `--wait 30m` kasama ang pahiwatig na `--wait takes its value after '=': --wait=30m`.

Kapag naabot ng account ang limit nito habang tumatakbo ang job, pinapatakbo ulit ng `--fallback` na nasa unahan ng pangalan ng account ang job bilang ibang account ([Patakbuhin ulit sa limit](/features/next#run-again-at-the-limit)).

## Paano ito gumagana

1. Inililista ng ccam ang mga naka-log in na account (hindi kasama ang mga API key account at Console login, dahil wala silang limit) na nasa organisasyon ng account na sisimulan sa folder na ito (tingnan ang [mga organisasyon](/docs/account-selection#staying-in-one-organization)); hindi rin isinasama ang folder na naka-log in sa parehong Claude account ng account na iyon.
2. Kumukuha ito ng lock (`~/.local/state/ccam/picks.lock`), kaya sunud-sunod na nangyayari ang mga pick na sabay na tumatakbo.
3. Sabay-sabay nitong tinitingnan ang usage ng bawat account, gaya ng ginagawa ng `ccam usage`, gamit ang 60 segundong cache. Itinuturing na 100% ang window na iniulat ng Claude Code na puno, hanggang sa reset nito ([ang tala ng limit](/features/usage#the-limit-record)), kaya hindi isinasama ang account na kaaabot lang sa limit nito kahit may natitira pa sa mga naka-save nitong numero.
4. Inaalis muna ang mga account na napili sa nakaraang 2 minuto, ng `ccam pick`, ng `ccam agent` o ng [`auto_switch`](/features/auto-switch) na naglipat ng session doon (`~/.local/state/ccam/picks/<name>`; hindi binibilang ang pick na may timestamp sa hinaharap), at pumipili sa iba pa ang mga [patakaran ng pagpili](/docs/account-selection#choosing-by-usage) ng `ccam next --auto`: nauuna ang mga mas mababa sa `auto_max_usage`, ayon sa strategy, at hindi kailanman ang account na nasa 100%. Kapag nalaktawan dahil dito ang account na pipiliin sana ng mga patakaran, sinasabi iyon ng `reason` ng `--json`: `30% of its 5 hours used; work was picked a moment ago`.
5. Kapag kapipili lang sa lahat ng account na may natitira, ang mga susunod na worker ay napupunta kung saan pinakamalaki ang matitira sa bawat isa: hinahati ng ccam ang natitira sa account (hanggang `auto_max_usage`) sa bilang ng mga worker na ipinadala roon sa nakaraang 2 minuto, kasama ang bago. Kung 80, 80 at 40 point ang natitira, ang sampung worker ay hahatiin sa 4, 4 at 2.
6. Itinatala ang pick at binibitawan ang lock, saka ipi-print ang pangalan.

Mahalaga ang 2 minutong palugit dahil natatagalan bago lumabas sa mga numero ang usage ng bagong job: kung wala ito, iisang account ang makikita ng limang sabay-sabay na sinimulang worker bilang may pinakamaraming natitira.

## Kaligtasan at mga espesyal na kaso

- Binabasa lang ng `ccam pick` ang usage at isinusulat ang oras ng pick; hindi ito nagre-renew ng token, at wala itong binabasang token na hindi binabasa ng `ccam usage`.
- Hindi inirereserba ng pick ang account. Puwede pa ring magsimula ang dalawang script sa parehong account pagkalipas ng 2 minuto; gamitin ang `--fallback` para makabawi kapag naabot ng account na iyon ang limit nito.
- Walang hinahawakang lock ang paghihintay sa `--wait`, kaya tuloy-tuloy ang ibang pick habang naghihintay ito.
- Hindi basta ibinabalik ng `ccam pick` ang account ng folder na itinakda gamit ang [`ccam folder`](/features/folder): pumipili ito ayon sa usage, at ginagamit lang nito ang account ng folder para malaman kung saang organisasyon ito mananatili.

## Kaugnay

- [Paano pumipili ng account ang ccam](/docs/account-selection)
- [Patakbuhin ulit sa limit](/features/next#run-again-at-the-limit)
- [Mga subagent sa ibang account](/features/agent)
- [Usage ng bawat account](/features/usage)
- [Mga API key account](/features/api)
