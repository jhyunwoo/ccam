---
title: "Kilka kont Claude Code na jednym komputerze"
description: "Uruchamiaj kilka kont Claude Code równolegle dzięki CLAUDE_CONFIG_DIR, ręcznie z aliasami powłoki albo automatycznie z ccam, i przełączaj się między nimi."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Daj każdemu kontu osobny folder konfiguracji. Claude Code odczytuje ścieżkę folderu ze zmiennej środowiskowej `CLAUDE_CONFIG_DIR`, a każdy folder ma własny login, ustawienia i historię, więc wszystkie konta pozostają zalogowane i mogą działać jednocześnie. Możesz to skonfigurować ręcznie, aliasem powłoki, albo zostawić to ccam.

## Jak to skonfigurować ręcznie?

Ten sposób [opisuje dokumentacja Claude Code](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Dodaj do `~/.bashrc` lub `~/.zshrc` po jednym wierszu dla każdego dodatkowego konta:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Otwórz nowy terminal i uruchom `claude-work`. Folder jest nowy, więc Claude Code poprosi o zalogowanie. Od tej pory `claude` to twoje pierwsze konto, a `claude-work` drugie.

W systemie Windows bez WSL to samo zrobi funkcja PowerShell w profilu (`notepad $PROFILE`):

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## Czego brakuje w podejściu z aliasami?

Przy dwóch kontach aliasy sprawdzają się dobrze. Warto jednak pamiętać o kilku sprawach:

- Każdy folder jest na początku pusty: nie ma w nim ustawień, `CLAUDE.md`, serwerów MCP, agentów ani skilli. To, czego potrzebujesz, kopiujesz lub linkujesz, a o zgodność kopii dbasz samodzielnie.
- Aliasy istnieją tylko w interaktywnych powłokach. Skrypty, pliki Makefile i inne programy ich nie widzą.
- Serwery MCP są zapisane w `.claude.json`, obok loginu, więc nie da się ich po prostu współdzielić między folderami przez link.
- Rozmowa zostaje na koncie, na którym się zaczęła, więc nie da się jej kontynuować na innym.
- Nic nie pokazuje użycia wszystkich kont naraz.

## Czy zamiast tego można przełączać konta przez /login?

Tak, jeśli przełączasz się tylko od czasu do czasu. `/login` wpisane w Claude Code [zmienia konto](https://code.claude.com/docs/en/quickstart) folderu, w którym jesteś. Naraz zalogowane jest tylko jedno konto, więc przy każdej zmianie logujesz się od nowa i nie uruchomisz dwóch kont równolegle. Osobne foldery rozwiązują oba problemy.

## Jak to skonfigurować z ccam?

ccam automatyzuje ten sam pomysł i dodaje to, czego brakuje:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Teraz `ccam personal` i `ccam work` uruchamiają oba konta, a `ccwork`, skrót nadany kontu służbowemu, robi to samo. To prawdziwe programy, a nie aliasy, więc działają też w skryptach. Samo `ccam` pozwala wybrać konto z listy, a `ccam use work` ustawia konto domyślne.

Ustawienia, `CLAUDE.md`, serwery MCP i rozszerzenia są współdzielone od początku. `ccam next --continue` kontynuuje rozmowę na drugim koncie. Gdy włączysz współdzielenie historii rozmów, oba konta pracują nad tą samą rozmową, a nie nad jej kopią. `ccam usage` pokazuje naraz 5-godzinne i tygodniowe użycie wszystkich kont.

Jeśli już korzystasz z `~/.claude`, zamiast dodawać to konto od nowa, uruchom `ccam import`. Możesz też uruchomić `ccam migrate`, żeby skopiować ustawienia, serwery MCP i rozszerzenia z tego folderu do współdzielonej grupy `default`.

## Jak sprawdzić, które konto działa?

W Claude Code `/status` pokazuje, z jakiego konta korzystasz. Z ccam wystarczy raz uruchomić `ccam statusline install`, a pasek stanu będzie stale pokazywał nazwę konta i jego użycie, na przykład `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Czy to działa w systemie Windows i w WSL?

Claude Code działa [natywnie w systemie Windows i w WSL](https://code.claude.com/docs/en/setup). `CLAUDE_CONFIG_DIR` działa w obu przypadkach, więc w natywnym Windows wystarczy opisany wyżej alias lub funkcja PowerShell. ccam też działa natywnie w systemie Windows: zainstaluj go w PowerShell poleceniem `irm https://ccam.dev/install.ps1 | iex` albo w WSL poleceniem dla systemu Linux. Skróty stają się wtedy plikami `ccwork.exe`, a współdzielenie plików takich jak `settings.json` wymaga Trybu dewelopera ([Instalacja ccam](/docs/install)).

## Rozwiązywanie problemów

**Claude Code za każdym razem prosi o zalogowanie.** Przy pierwszym uruchomieniu w nowym folderze Claude Code zawsze o to prosi. Jeśli prośba wraca, login wygasł albo został usunięty: uruchom `ccam login work` (albo uruchom raz alias i zaloguj się).

**Serwer MCP jest widoczny tylko na jednym koncie.** Serwery dodane w trakcie sesji przez `claude mcp add` należą do tego konta, a bez `-s user` tylko do bieżącego folderu. Przenieś serwer na wszystkie konta poleceniem `ccam mcp import work <server>`.

**Ustawienia różnią się między kontami.** `ccam share work` wypisuje, co konto współdzieli i przez którą grupę; `ccam group join default work` pokazuje, co się zmieni, a potem sprawia, że konto współdzieli to samo co `default`. `ccam doctor --fix` naprawia zepsute linki i zachowuje kopię zapasową każdego zmienianego pliku.

**Dwa konta otwierają tę samą rozmowę.** Nie pracuj nad jedną rozmową na dwóch kontach jednocześnie. ccam ostrzeże cię, gdy spróbujesz.

## Co wybrać?

Dla dwóch kont, które niczego nie współdzielą, wystarczy alias. Gdy chcesz współdzielić ustawienia i serwery MCP, mieć więcej kont, widzieć użycie na pierwszy rzut oka albo kontynuować rozmowy, ccam oszczędzi ci ręcznego pilnowania tego wszystkiego. [Porównanie z aliasami](/compare/aliases) zestawia różnice w jednej tabeli, a strona [ccam i inne narzędzia do przełączania kont](/compare/account-switchers) omawia narzędzia, które zamiast tego podmieniają jeden login.

Czy wolno ci używać więcej niż jednego konta, zależy od warunków, które obowiązują każde z nich. Przeczytaj je, zanim zaczniesz.

**Miejsca w planach Team i Enterprise.** Automatyczny wybór konta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, klawisz `n` w panelu oraz, jeśli go włączysz, [`auto_switch`](/features/auto-switch)) przełącza też między miejscami w tej samej organizacji Claude Team lub Enterprise, co może naruszać warunki Anthropic. Zanim zaczniesz na nim polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.
