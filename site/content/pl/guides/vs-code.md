---
title: "Kilka kont Claude Code w VS Code"
description: "Przypisz każdemu folderowi własne konto Claude w rozszerzeniu Claude Code dla VS Code: jeden profil VS Code na konto ccam. Co tam działa, a co nie."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

Rozszerzenie Claude Code dla VS Code używa `~/.claude`, niezależnie od tego, jakie konta ma ccam. Gdy każde konto ma swój profil VS Code, każdy folder otwiera się z własnym kontem:

- Dwa okna mogą jednocześnie używać dwóch kont.
- VS Code pamięta profil folderu, także po ponownym uruchomieniu.
- Rozszerzenie korzysta z loginu, który ccam już ma. Nie logujesz się ponownie.

W zintegrowanym terminalu VS Code nic z tego nie jest potrzebne: `ccam work` działa tam jak w każdym terminalu.

## Konfiguracja

Zrób to raz dla każdego konta. Przykład używa konta `work` i folderu `~/code/company`.

**1. Znajdź folder konta.** `ccam list --json` wypisuje go jako `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Utwórz profil VS Code.** Otwórz paletę poleceń, uruchom **Profiles: New Profile…**, nadaj profilowi nazwę `work` i skopiuj go z profilu domyślnego, żeby przenieść swoje rozszerzenia i ustawienia.

**3. Wskaż w profilu konto.** W oknie, które używa nowego profilu, uruchom **Preferences: Open User Settings (JSON)** i dodaj poniższy fragment ze ścieżką z kroku 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Podaj pełną ścieżkę: rozszerzenie ignoruje `~` i ścieżki względne. W systemie Windows podwój każdy ukośnik odwrotny: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Otwórz folder z tym profilem.**

```sh
code --profile work ~/code/company
```

Opcja `--profile` jest potrzebna tylko za pierwszym razem. Od tej pory VS Code otwiera ten folder z profilem `work`, niezależnie od tego, jak go otworzysz.

**5. Sprawdź konto.** W panelu Claude Code wpisz `/` i wybierz **Status**. Zobaczysz konto, na które jesteś zalogowany.

## Co tam działa

| | W VS Code |
| --- | --- |
| Login | Własny login konta, ten sam co w `ccam work` |
| Współdzielone ustawienia, `CLAUDE.md`, skille, pluginy i historia rozmów | Tak, w folderze konta są do nich linki ([współdzielenie](/features/share)) |
| Współdzielone serwery MCP | Dopiero gdy ccam skopiuje je do `.claude.json` konta, zobacz niżej |
| Przenoszenie rozmowy na inne konto | Nie. Od wersji 2.1.347 rozszerzenie [odmawia](https://github.com/anthropics/claude-code/issues/117760) kontynuowania rozmowy z innym loginem; proponuje kopię |
| `auto_switch`, `relay`, `ccam folder` | Nie, działają, gdy to ccam uruchamia Claude Code |
| [Konta z kluczem API](/features/api) | Nie, ccam przekazuje ich ustawienia, gdy uruchamia Claude Code |

**Serwery MCP.** Zwykle ccam przekazuje współdzielone serwery, gdy uruchamia Claude Code, a tutaj uruchamia go VS Code. Wpisz `mcp_strategy = "sync"` na początku `~/.config/ccam/config.toml` i zamknij okna VS Code oraz sesje tego konta, bo ccam nie zapisuje niczego na koncie, które jest w użyciu. Potem uruchom raz `ccam work`: ccam skopiuje współdzielone serwery do `.claude.json` konta. Zrób to samo po każdej zmianie współdzielonych serwerów.

## Czego unikać

- **Switch account w rozszerzeniu.** Loguje sam folder na inne konto, więc `ccam work` też używa tego konta. Zamiast tego otwórz folder z innym profilem.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Wygląda, jakby działało. Ale każdy folder, który później otworzysz w tym samym VS Code, też dostaje to konto, a po ponownym uruchomieniu konto znika.
- **`claudeCode.claudeProcessWrapper`.** Z takim wrapperem sesje startują w domyślnym trybie uprawnień, a rozszerzenie nie może już usuwać sesji ani odczytywać terminala.
- **Plik `.vscode/settings.json` projektu.** VS Code ignoruje w nim `claudeCode.environmentVariables`.

Sprawdzono z VS Code 1.151 i rozszerzeniem Claude Code 2.1.358 w systemie macOS.
