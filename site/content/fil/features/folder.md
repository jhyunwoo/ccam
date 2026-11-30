---
title: "Mga account ayon sa folder"
description: "Sa ccam folder, iisang account, gaya ng work, ang gagamitin ng folder at ng laman nito kapag sinimulan ang Claude Code nang walang pangalan ng account."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

Pinipili ng `ccam folder` ang account para sa isang folder, gaya ng `work` para sa code ng kompanya mo. Pagkatapos ng `ccam folder work ~/code/company`, `work` ang gagamitin tuwing sisimulan mo ang Claude Code nang walang pangalan ng account sa `~/code/company` o sa alinmang subfolder nito. Sa labas nito, ang default na account pa rin ang sinisimulan, gaya ng dati. Kapag binanggit mo ang isang account, gamit ang `ccam personal` o ang shortcut gaya ng `ccpersonal`, laging ang account na iyon ang sinisimulan.

## Paggamit

### Pagtatakda ng account ng isang folder

```sh
ccam folder work ~/code/company
ccam folder personal
```

Ginagawa ng `ccam folder work ~/code/company` na `work` ang account ng `~/code/company` at ng bawat folder sa ilalim nito. Ibigay ang account ayon sa pangalan o numero, at ang folder bilang relative o absolute na path; kapag walang folder, gaya sa pangalawang linya, ang kasalukuyang folder ang ginagamit ng ccam. Sine-save ng ccam ang folder nang naresolba na ang mga symbolic link nito, at kapag itinakda ulit ang isang folder, napapalitan ang account nito. Sa `--dry-run`, ipi-print ng ccam ang pagbabago nang hindi ito sine-save.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Pagtingin sa mga folder

```sh
ccam folder
```

Kapag walang argument, inililista ng `ccam folder` ang mga folder na may account, saka ang account na gagamitin ng pagsisimula sa kasalukuyang folder, at kung bakit:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Pag-alis ng account ng isang folder

```sh
ccam folder --remove ~/code/company
```

Binubura ng `--remove` ang entry ng mismong folder na iyon, o ng kasalukuyang folder kapag wala kang ibinigay. Sa subfolder na nagmamana lang ng account mula sa isang parent folder, binabanggit ng ccam ang parent folder at walang inaalis.

### Pagsisimula ng Claude Code sa folder

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

Sa loob ng `~/code/company`, tumatakbo ito bilang `work`. Ginagamit ng mga pagsisimulang ito ang account ng folder:

- `ccam -p "…"` at anumang ibang pagsisimula na ang unang argument ay option para sa Claude Code
- `ccam run` na walang pangalan, at `ccam --dry-run`
- `ccam --fallback -p "…"` sa unang subok nito
- ang dashboard, ang `ccam` na walang kasunod, na nagbubukas nang nakatapat ang cursor sa account ng folder, kahit narating mo ang folder sa pamamagitan ng symbolic link

## Paano ito gumagana

Isang `[[folder]]` entry sa `~/.config/ccam/config.toml` ang bawat folder, ang file na binabasa naman talaga ng bawat pagsisimula:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. Ginagawang absolute path ng `ccam folder` ang folder, na naresolba na ang mga symbolic link, at sine-save ito. Kapag itinakda ulit ang isang folder, napapalitan ang account nito.
2. Tinitingnan ng pagsisimulang walang pangalan ang mga folder entry. Kapag walang entry, agad nitong kinukuha ang default na account.
3. Kung may entry, ikinukumpara nito ang working directory sa bawat `path` bilang string: ang folder mismo o folder na nasa ilalim nito, hindi kailanman ang folder na pareho lang ang mga unang titik (hindi saklaw ng `/code/company` ang `/code/companyx`). Ang pinakamalalim na entry ang nananaig, kaya puwedeng `personal` ang `~/code` habang `work` ang `~/code/company`.
4. Kapag walang tumugma sa working directory kung paano ito ibinigay, saka lang nireresolba ng ccam ang mga symbolic link nito at nagkukumpara ulit.
5. Sa Windows at macOS, hindi pinapansin ng paghahambing ang malaki at maliit na titik, gaya ng karaniwang ginagawa ng mga file system nila.

Walang ibang file na binabasa bukod sa `config.toml`, kaya walang nasusukat na dagdag na oras ang pagsisimula sa loob ng isang folder (4.0 ms may entry man o wala, `hyperfine`, 300 run).

## Kaligtasan at mga espesyal na kaso

- Dinadala ng `ccam rename` ang mga folder entry sa bagong pangalan, at binubura ng `ccam remove` ang mga entry ng inalis na account.
- Kapag wala na ang account ng isang entry, humihinto ang pagsisimulang walang pangalan sa folder na iyon: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. Iniuulat ng `ccam doctor` ang ganitong mga entry, pati ang mga entry na wala na ang folder.
- Pumipili ang `ccam next` ayon sa salitan o sa usage, at hindi ito tumitingin sa mga folder.

## Kaugnay

- [Pag-switch ng account](/features/launch)
- [Mga shortcut command](/features/shortcuts)
- [Pagdaragdag ng mga account](/features/accounts)
- [Sanggunian ng mga command](/docs/commands)
