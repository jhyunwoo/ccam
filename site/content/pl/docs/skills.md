---
title: "Skille i pluginy"
metaTitle: "Skille i pluginy ccam dla Claude Code"
description: "Zainstaluj pluginy ccam dla Claude Code i sprawdź, co robi każdy skill i polecenie, kiedy go użyć i co powiedzieć Claude, żeby go uruchomić."
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

`ccam` to polecenie, które wpisujesz w terminalu. Pluginy wprowadzają je do Claude Code, więc możesz pytać zwykłymi słowami: „które konto ma zapas?”, „użyj do tego moich innych kont”, „dlaczego brakuje tu tego skilla?”. Claude uruchamia wtedy odpowiednie polecenie `ccam`.

Są trzy pluginy. Większość osób potrzebuje tylko pierwszego.

| Plugin | Do czego służy | Co dodaje |
| --- | --- | --- |
| `ccam` | Praca z kontami z wnętrza Claude Code | skill `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` i powiadomienie o limicie użycia |
| `ccam-agents` | Podgląd agentów, którzy pracują dla twojej sesji | panel obok rozmowy, `/ccam-agents` |
| `ccam-herdr` | Używanie ccam w herdr lub aplikacji Herdr | nazwy kont na pasku bocznym herdr i na terminalach aplikacji Herdr, rozmowy, które wracają po restarcie |

Skill to zestaw instrukcji, które Claude czyta, gdy pasuje do nich twoja prośba, więc nie musisz pamiętać jego nazwy. To, co zaczyna się od `/`, wpisujesz samodzielnie. Claude może też sam uruchomić `/ccam:usage`, `/ccam:ext` i `/ccam:agent-driven-development`, gdy pasują do twojej prośby. `/ccam:switch` działa tylko wtedy, gdy wpiszesz go ty.

## Którego potrzebuję?

| Chcesz | Użyj |
| --- | --- |
| zobaczyć, które konto ma zapas | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage) albo zapytaj Claude |
| kontynuować tę rozmowę na innym koncie | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| żeby twoje pozostałe konta zrobiły części dużego zadania | [skill `ccam`](#the-ccam-skill-ask-in-plain-words): „użyj do tego moich innych kont” |
| wykonać spisany plan z przeglądem po każdym zadaniu | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| sprawdzić, dlaczego skill lub serwer MCP nie działa na jednym koncie | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| zobaczyć, którzy agenci działają i jako które konto | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| odróżniać konta w herdr lub aplikacji Herdr | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Instalacja pluginów

Najpierw potrzebny jest sam ccam ([Instalacja ccam](/docs/install)), a `ccam` musi być w `PATH`, który widzi Claude Code. Polecenia poniżej wymagają Claude Code 2.1.292 lub nowszego; `claude update` pobiera najnowszą wersję.

### 1. Zainstaluj

Uruchom Claude Code przez ccam, na przykład `ccam work`, i wpisz w jego prompcie:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Pozostałe dwa dodaj tylko wtedy, gdy ich chcesz:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Można też zainstalować plugin z powłoki. ccam przekazuje Claude Code wszystko, co podasz po nazwie konta:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Sesja, która była już otwarta, może nie załadować pluginu, dopóki nie uruchomisz jej ponownie.

### 2. Sprawdź, które konta go mają

Konta, które współdzielą rozszerzenia i `settings.json` przez grupę, tak jak robi to grupa `default`, ładują plugin zainstalowany raz. `ccam ext` pokazuje, kto go ma:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` oznacza, że konto dostaje plugin z tej grupy, a `account` – że ma go we własnym folderze. `-` oznacza, że konto nie ma pluginu: uruchom to konto (`ccam side`) i zainstaluj plugin także tam. `(off)` oznacza, że plugin jest zainstalowany, ale wyłączony; włącz go przez `/plugin` w sesji tego konta.

### 3. Zaktualizuj lub usuń

Aby pobrać nową wersję, wpisz `/plugin`, otwórz plugin na karcie **Installed** i wybierz **Update now** albo uruchom w powłoce:

```sh
ccam work plugin update ccam@ccam
```

Pluginy pochodzą z tego samego repozytorium co ccam, a nowy skill może używać nowej opcji ccam, więc uruchom też `ccam update`.

Aby usunąć plugin, wpisz to w sesji. Aby wyłączyć go na jakiś czas, użyj karty **Installed**.

```text
/plugin uninstall ccam@ccam
```

Po aktualizacji uruchom sesję ponownie. Konta, które współdzielą plugin przez grupę, współdzielą też te zmiany: to, co zaktualizujesz, wyłączysz lub usuniesz w jednym z nich, zmienia się we wszystkich.

## Skill ccam: pytaj zwykłymi słowami

To skill, którego użyjesz najczęściej, i nie wywołujesz go ręcznie: Claude czyta go, gdy mówisz o kontach, limicie użycia lub pracy równoległej. Uczy Claude, które polecenie `ccam` odpowiada na twoje pytanie i które musi zostawić tobie.

**Kiedy użyć:**

- gdy zaczynasz coś dużego i chcesz wiedzieć, które konto ma na to zapas;
- gdy jedno zadanie jest tak duże, że zużyłoby 5-godzinny limit tego konta;
- gdy masz kilka niezależnych prac, na przykład testy do poprawienia w trzech pakietach;
- gdy chcesz usłyszeć drugą opinię o zmianie od agenta, który nie widział twojej rozmowy;
- gdy skill lub serwer MCP działa na jednym koncie, a na innym nie.

**Co powiedzieć**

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

Przy drugiej i trzeciej prośbie Claude uruchamia agentów przez [`ccam agent`](/features/agent). Każdy działa jako inne twoje konto, w tym samym folderze i z tym samym trybem uprawnień co twoja sesja, a jego użycie liczy się na to konto. Claude czeka na ich odpowiedzi i łączy je w jedną.

**Zanim przekażesz pracę**

- **Pozwól agentom wprowadzać zmiany.** Agent nie może poprosić cię o zgodę. W domyślnym trybie uprawnień może czytać, ale nie może zmieniać plików ani uruchamiać testów. Jeśli ma to robić, najpierw przełącz sesję na `acceptEdits` lub `auto` klawiszami Shift+Tab. W `acceptEdits` agent uruchamia tylko te polecenia, na które pozwalają twoje reguły `permissions.allow`.
- **Sprawdź, które konta mogą pomóc.** ccam używa tylko kont tego samego rodzaju: z miejsca w planie Team lub Enterprise – innych miejsc tej samej organizacji, z planu prywatnego – twoich pozostałych planów prywatnych. Kont z kluczem API nie używa.
- **Sprawdź warunki.** Uruchamianie pracy na innym miejscu może naruszać warunki Anthropic. Najpierw przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts).

Aby Claude robił to bez proszenia za każdym razem, zapisz to w `CLAUDE.md`:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Warto wiedzieć**

- Agent nie widzi twojej rozmowy. Claude pisze dla niego zadanie, które da się zrozumieć samo z siebie, więc im jaśniej powiesz, czego chcesz, tym lepszy wynik.
- Agenci, którzy jednocześnie zmieniają ten sam plik, nadpisują sobie nawzajem pracę. Proś o części, które na siebie nie zachodzą.
- W herdr i aplikacji Herdr każdy agent otwiera się we własnym panelu lub terminalu. Tam możesz odpowiadać na jego pytania o uprawnienia; może też działać jako konto, którego teraz używasz.
- Przekazanie pracy kosztuje trochę czasu i własnego użycia. Przy małym zadaniu pozwól Claude zrobić je bezpośrednio.
- Skill każe Claude proponować polecenia, które logują lub przenoszą pliki, takie jak `ccam add`, `ccam login` czy `ccam migrate`, zamiast je uruchamiać. Mówi też Claude, żeby nigdy nie włączał za ciebie [automatycznego przełączania kont](/features/auto-switch).

## /ccam:usage: użycie wszystkich kont

Claude sprawdza użycie 5-godzinne i tygodniowe wszystkich twoich kont i w jednym lub dwóch zdaniach mówi, które ma największy zapas, które są blisko limitu i kiedy ten limit się resetuje.

**Kiedy użyć:** gdy chcesz szybko sprawdzić, nie wychodząc z rozmowy: przed długim zadaniem, przed przekazaniem pracy innym kontom albo gdy odpowiedzi zaczynają wspominać o limicie.

```text
/ccam:usage
```

**Warto wiedzieć**

- Pełną tabelę zobaczysz, wpisując `! ccam usage` w prompcie Claude Code albo uruchamiając `ccam usage` w powłoce. Działa to także na limicie, gdy Claude nie może już napisać podsumowania.
- Aby mieć liczby stale na widoku, umieść je na [pasku stanu](/features/usage#usage-in-the-status-line).

## /ccam:switch: kontynuacja na innym koncie

Przekazuje tę rozmowę innemu kontu. Pracujesz dalej od miejsca przerwania, z całą rozmową.

**Kiedy użyć:**

- gdy to konto osiągnęło limit albo zaraz go osiągnie, a nie chcesz czekać na reset;
- gdy rozmowa zaczęła się na niewłaściwym koncie i chcesz ją kontynuować na właściwym. Oryginał zostaje na pierwszym koncie, chyba że oba konta współdzielą historię.

```text
/ccam:switch
/ccam:switch side
```

Potem wpisz `/exit` i uruchom w tym samym folderze:

```sh
ccam next --continue
```

Jeśli nie podasz konta, ccam weźmie następne w kolejności, nawet jeśli jest prawie pełne. Aby przejść na to z największym zapasem, uruchom zamiast tego:

```sh
ccam next --auto --continue
```

**Warto wiedzieć**

- Działa też na limicie, bo kończy turę, zanim cokolwiek zostanie wysłane do Claude.
- Uruchomić go możesz tylko ty. Claude nie może za pomocą tego polecenia sam przełączyć kont.
- ccam najpierw pyta, gdy wskazane konto jest spoza organizacji tej rozmowy, na przykład plan prywatny, gdy pracujesz na miejscu w planie Team.
- Przy `relay = true` w `config.toml` ccam wykonuje `/exit` i drugie polecenie za ciebie w systemach Linux i macOS ([Relay](/features/next#relay)).
- Przy bardzo długiej rozmowie `ccam next --continue --brief` zaczyna nową rozmowę od podsumowania, co kosztuje drugie konto znacznie mniej.

Plugin informuje też, gdy sesja zatrzyma się na limicie, powiadomieniem na pulpicie w terminalach, które je obsługują. Zobacz [Kontynuacja po osiągnięciu limitu](/features/next#inside-claude-code).

## /ccam:ext: sprawdzanie, czego brakuje

Claude sprawdza, które skille, polecenia, pluginy, serwery MCP i hooki ładuje każde konto i skąd pochodzi każdy z nich. Potem mówi, co jest zepsute i które polecenie to naprawia.

**Kiedy użyć:**

- gdy skill, polecenie lub serwer MCP działa na jednym koncie, a na innym nie;
- gdy coś właśnie zainstalowano i chcesz wiedzieć, które konta to dostały;
- gdy serwer MCP prosi o ponowne zalogowanie na jednym koncie.

```text
/ccam:ext
```

**Warto wiedzieć**

- Tylko sprawdza, niczego nie zmienia. Pełną listę wypisze `ccam ext` w powłoce. Aby naprawić uszkodzone linki, uruchom `ccam doctor --fix`; aby współdzielić serwer, który jedno konto dodało na własną rękę, uruchom `ccam mcp import <account> <server>`.
- [Sprawdzanie rozszerzeń](/features/ext) wyjaśnia każdą kolumnę i każdy problem, który może zgłosić.

## /ccam:agent-driven-development: wykonanie planu

Wykonuje spisany plan implementacji zadanie po zadaniu, korzystając z twoich pozostałych kont. Przy każdym zadaniu jeden agent pisze kod, testuje go i zatwierdza w commicie, a drugi go przegląda. Ważne problemy są poprawiane i przeglądane ponownie przed następnym zadaniem, w co najwyżej pięciu rundach. Drobne, a także te, które nadal są otwarte po tych rundach, trafiają na listę na koniec, gdy jeszcze jeden agent przegląda całą gałąź.

**Kiedy użyć:**

- gdy masz plan z kilkoma zadaniami, które nie zależą ściśle od siebie;
- gdy praca jest za długa jak na limit jednego konta;
- gdy chcesz, żeby każdy krok przejrzał agent, który go nie pisał.

**Kiedy wybrać coś innego:** gdy nie ma jeszcze planu (poproś Claude, żeby najpierw go napisał), zmiana jest mała albo zadania są tak splątane, że trzeba je zrobić za jednym razem. Przegląd po każdym zadaniu kosztuje więcej użycia niż zrobienie wszystkiego w jednej rozmowie.

**Jak tego użyć**

1. Miej plan w pliku, w repozytorium git z co najmniej jednym commitem. Każde zadanie potrzebuje nagłówka takiego jak `## Task 1: Add the parser`, z angielskim słowem `Task`. Możesz o to poprosić Claude: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Przeczytaj plan i popraw go. Potem Claude przechodzi przez niego bez pytania na każdym kroku.
3. Ustaw tryb uprawnień na `acceptEdits`, `auto` lub `bypassPermissions` klawiszami Shift+Tab. Agenci dostają ten sam tryb co twoja sesja, a w trybie domyślnym nie mogą zmieniać plików. W `acceptEdits` konta potrzebują też reguł `permissions.allow` dla poleceń testów i commitów.
4. Uruchom go:

```text
/ccam:agent-driven-development docs/plan.md
```

**Warto wiedzieć**

- Pracuje w osobnym git worktree lub na gałęzi, a nie na `main`, chyba że się na to zgodzisz.
- Zatrzymuje się i pyta przed wszystkim, czego nie da się cofnąć, co dotyczy bezpieczeństwa albo wykracza poza jego gałąź, na przykład przed merge lub push do wspólnej gałęzi, a także gdy plan jest zbyt niejasny, żeby go wykonać. Wszystko inne rozstrzyga sam. Na końcu wypisuje te decyzje i pyta, co zrobić z gałęzią.
- Postęp jest zapisywany w `.ccam/add/` w twoim repozytorium; git go ignoruje. Aby kontynuować po przerwie, wpisz to samo polecenie w tym samym folderze.
- Mogą pomagać te same konta co przy [skillu `ccam`](#the-ccam-skill-ask-in-plain-words) i obowiązują te same warunki.
- Gdy żadne inne konto nie ma zapasu, ten jeden krok wykonuje własny subagent sesji.
- To adaptacja skilla z pluginu superpowers (subagent-driven development). Tego pluginu nie potrzebujesz.

## Plugin ccam-agents: podgląd agentów

Otwiera obok rozmowy panel, który pokazuje agentów pracujących dla tej sesji jako drzewo: agentów na twoich pozostałych kontach, z kontem, jako które każdy działa, oraz własnych subagentów Claude Code. Każdy ma stan, czas działania i zadanie. Pasek stanu pokazuje, ilu działa.

**Kiedy użyć:** gdy przekazujesz pracę kilku agentom naraz albo wykonujesz plan i chcesz widzieć, co się dzieje, bez pytania Claude.

```text
/ccam-agents
```

**Warto wiedzieć**

- Panel otwiera się sam przy pierwszym agencie, gdy terminal ma co najmniej 144 kolumny szerokości. Polecenie otwiera go przy dowolnej szerokości.
- Wymaga wersji Claude Code, która obsługuje mods. Bez tego `ccam agent --list` wypisuje agentów, którzy działali na twoich pozostałych kontach.
- [Panel agentów](/docs/install#agents-pane) wyjaśnia symbole.

## Plugin ccam-herdr: nazwy i przywracanie

Dla osób, które uruchamiają kilka sesji obok siebie w herdr lub aplikacji Herdr. Pasek boczny herdr pokazuje, jako które konto działa każda sesja. Aplikacja Herdr zachowuje konto jako etykietę terminala, którą wypisuje `hc get $HC_TERMINAL_ID`; jej pasek boczny jej nie pokazuje. Po restarcie sesja, która zakończyła co najmniej jedną turę, wraca jako to samo konto, w tej samej rozmowie (nie w aplikacji Herdr w systemie Windows).

**Kiedy użyć:** gdy trzymasz otwartych kilka kont naraz w herdr lub aplikacji Herdr. Poza tymi dwoma programami nic nie robi.

Nie ma polecenia do wpisania: działa od następnej sesji uruchomionej przez `ccam <name>`. [herdr i aplikacja Herdr z ccam](/guides/herdr) podaje potrzebne wersje i sposób sprawdzenia, czy działa.

## Wszystko razem

**Przed dużym zadaniem.** Wpisz `/ccam:usage`. Jeśli to konto jest prawie pełne, zacznij pracę na innym (`ccam side`) albo poproś Claude, żeby rozdzielił pracę między twoje pozostałe konta.

**Limit w środku pracy.** Wpisz `/ccam:switch`, potem `/exit`, a następnie uruchom `ccam next --auto --continue`. Aby ccam robił to wszystko za ciebie, najpierw przeczytaj o [automatycznym przełączaniu kont](/features/auto-switch), w tym o tym, co mówią warunki Anthropic.

**Funkcja na cały dzień.** Poproś Claude o plan, przeczytaj go, a potem uruchom `/ccam:agent-driven-development`. Z zainstalowanym `ccam-agents` postęp śledzisz w panelu.

**Nowy serwer MCP, który ma tylko jedno konto.** Wpisz `/ccam:ext`, a potem uruchom polecenie, które zaproponuje Claude.

## Gdy skill nie reaguje

1. Wpisz `/` i poszukaj `ccam:` na liście. Jeśli go nie ma, plugin nie jest załadowany: uruchom `ccam ext` w powłoce i zajrzyj do części `Plugins`.
2. Uruchom sesję ponownie. Plugin zainstalowany lub zaktualizowany w trakcie sesji może jeszcze nie być załadowany.
3. Wpisz `! ccam version` w prompcie Claude Code. Jeśli polecenie nie zostanie znalezione, dodaj folder ccam do `PATH` ([Instalacja ccam](/docs/install)) i uruchom Claude Code ponownie.
4. Jeśli Claude robi pracę sam, choć mają ją wykonać twoje inne konta, powiedz to wprost: „użyj `ccam agent`”. Możesz też wpisać `/ccam:ccam`, żeby Claude przeczytał skill.
5. Uruchom `ccam doctor`. Znajduje uszkodzone linki, loginy i ścieżki pluginów.
