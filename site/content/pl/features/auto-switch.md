---
title: "Automatyczne przełączanie kont"
description: "Gdy włączysz auto_switch, ccam przenosi sesję Claude Code zatrzymaną na limicie użycia na inne twoje konto z zapasem i tam kontynuuje rozmowę."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Przy `auto_switch = true` (Linux i macOS) ccam sam przenosi sesję na inne konto, gdy Claude Code zatrzyma ją na limicie użycia, a rozmowa toczy się tam dalej bez żadnego polecenia z twojej strony. Funkcja jest domyślnie wyłączona i eksperymentalna, a jej włączenie może naruszać warunki twojego planu ([niżej](#anthropic-s-terms)). Bez niej przełączasz konto ręcznie, przez `ccam next --continue` lub `/ccam:switch` ([Kontynuacja po osiągnięciu limitu](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Miejsca w planach Team i Enterprise.** Jeśli korzystasz z miejsca w planie Team lub Enterprise, `auto_switch` przenosi twoją pracę na inne miejsce w tej samej organizacji, co może naruszać warunki Anthropic. Zanim zaczniesz na tym polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.

## Włączanie

1. Włącz [plugin ccam](/docs/install#claude-code-plugin) na każdym koncie i używaj Claude Code 2.1.214 lub nowszego. Od tej wersji Claude Code przekazuje hookowi pluginu identyfikator swojego procesu (`CLAUDE_PID`).
2. W [panelu](/features/dashboard) otwórz kartę Settings, zaznacz `auto_switch`, naciśnij `Enter` i potwierdź albo dodaj ustawienie samodzielnie na początku `config.toml`, przed pierwszym `[[group]]`, `[[profile]]` lub `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Uruchamiaj nowe sesje przez ccam: `ccam <name>`, skrót albo panel. `auto_switch` włącza [tryb relay](/features/next#relay), więc ccam działa dalej obok każdej sesji interaktywnej, zamiast zastępować się procesem Claude Code. Kosztuje to jeden czekający proces ccam na sesję.
4. Uruchom `ccam doctor`. Przy włączonym `auto_switch` polecenie ostrzega o kontach bez pluginu ccam i o wersjach Claude Code starszych niż 2.1.214, a przy miejscach w planach Team i Enterprise przypomina zasadę Anthropic dotyczącą miejsc ([sprawdzenia](/features/doctor)).

W systemie Windows ccam ignoruje to ustawienie, o czym informuje `ccam doctor`. Przy `relay = true` rozmowę można tam jednak przenieść na inne konto przez `/ccam:switch` i `/exit`.

## Co się dzieje po osiągnięciu limitu

1. Claude Code zatrzymuje turę na limicie użycia. Hook pluginu wybiera inne konto z zapasem i kończy Claude Code.
2. ccam, który działa obok sesji, pokazuje powiadomienie na pulpicie w terminalach, które je obsługują, na przykład `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam wypisuje pierwszy wiersz przykładu z początku strony i uruchamia dla tej sesji `ccam next --continue` jako wybrane konto. To polecenie wypisuje dwa pozostałe wiersze i uruchamia Claude Code z opcjami sesji, jej trybem uprawnień, poziomem wysiłku i agentem, tak jak robi to tryb relay.
4. Nowa sesja zaczyna się od stałej wiadomości. To jedyna wiadomość, którą przeniesienie wysyła w twoim imieniu (przeniesienie po `/ccam:switch` nie wysyła niczego):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Gdy limit osiągnął subagent, wiadomość jest inna. Razem ze starą sesją zatrzymało się wszystko, co w niej wtedy działało (subagenci, przepływy pracy i polecenia w tle), więc nowa sesja zaczyna się od tej wiadomości:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Jeśli nowe konto też osiągnie limit, dzieje się tam to samo. Zapisy limitów nie pozwalają, by łańcuch przeniesień wrócił na konto przed jego resetem, więc gdy wszystkie konta są pełne, sesja zostaje na ostatnim z nich.

Aby zatrzymać przeniesienie, które już się zaczęło, naciśnij Ctrl+C, gdy Claude Code się zamyka: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Kiedy ccam przenosi sesję

ccam przenosi sesję tylko wtedy, gdy spełnione są wszystkie te warunki:

1. ccam uruchomił sesję w terminalu, bez [`--no-auto-switch`](#keep-one-session-on-its-account), i działa obok niej. Dotyczy to sesji interaktywnych uruchomionych po włączeniu `auto_switch`. Sesja uruchomiona wcześniej albo przez starszą wersję ccam dostaje powiadomienie zakończone tekstem ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` ccam nigdy nie przenosi sesji nienadzorowanych (przebiegów `-p` i sesji w tle), `claude remote-control` ani Claude Code uruchomionego bez ccam.
2. Konto ma włączony plugin ccam i używa Claude Code 2.1.214 lub nowszego.
3. Claude Code zapisał w rozmowie odrzucone żądanie wraz z czasem resetu dla jednego z limitów tego konta: 5-godzinnego, tygodniowego, Opus, Sonnet lub Fable.
   - Gdy model Fable wyczerpie swój tygodniowy przydział, Claude Code pisze `You've hit your Fable limit` lub `You're out of usage credits`, a odrzucone żądanie wskazuje tygodniowe okno Fable. To jest limit Fable, więc następne konto musi mieć zapas we własnym tygodniowym oknie Fable.
   - Sesji nigdy nie przenosi limit wydatków, wyczerpanie kredytów użycia przy każdym innym żądaniu, zatrzymanie ustawione przez organizację, dławienie po stronie serwera ani limit liczby żądań klucza API.
   - Liczy się też limit subagenta lub agenta przepływu pracy, nawet gdy główna rozmowa tylko na niego czeka. Jeśli jest to tygodniowy limit Opus, Sonnet lub Fable, ccam przenosi sesję tylko wtedy, gdy sama rozmowa działa na tym modelu.
4. ccam zna plan konta z jego `.claude.json` albo z tego, co zapisało `ccam login`. W przeciwnym razie powiadomienie kończy się tekstem `ccam does not know personal's plan, so auto_switch leaves this session.`
5. Sesja nie jest połączona z Remote Control. Jako inne konto nie połączyłaby się ponownie z aplikacją, z której nią sterujesz, więc zostaje na miejscu, a powiadomienie o tym informuje.
6. Limit resetuje się za ponad 15 minut. Przy krótszym czekaniu ccam zostawia sesję Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Od osiągnięcia limitu nie wpisano w sesji żadnego promptu.
8. Inne konto ma zapas ([niżej](#which-account-it-moves-to)).

## Na które konto trafia sesja

ccam wybiera konto tak jak [`ccam next --auto`](/docs/account-selection#choosing-by-usage), czyli z uwzględnieniem `auto_max_usage`, `auto_strategy` i modelu rozmowy, ale tylko spośród kont tego samego rodzaju co konto, które opuszczasz: innych miejsc w tej samej organizacji Team lub Enterprise albo innych planów prywatnych (Pro lub Max). `cross_org` i `--cross-org` nie mają tu zastosowania. Konto musi też być zalogowane loginem, który Claude Code potrafi odnowić, mieć plan znany ccam, mieć wyłączone kredyty użycia i mieć ten folder oznaczony w Claude Code jako zaufany, a jeśli rozmowa działa jako agent, musi współdzielić tego agenta. Wszystkie warunki wymienia strona [Jak ccam wybiera konto](/docs/account-selection#when-auto-switch-chooses).

Okno z [zapisem limitu](/features/usage#the-limit-record) liczy się jako pełne, a konto, na które inna sesja przeniosła się w ciągu ostatnich 2 minut, ustępuje pozostałym.

## Gdy sesja zostaje na miejscu

Gdy żadne inne konto nie ma zapasu, nic się nie przenosi: Claude Code obsługuje limit jak zwykle, czyli czeka w sesji albo proponuje swoje opcje. Powiadomienie podaje, które konto zwolni się pierwsze, na przykład `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` W przypadku miejsc w organizacji Team lub Enterprise powiadomienie brzmi zamiast tego `None of your other accounts in Acme has room now`.

Gdy wszystkie konta z zapasem odpadają z powodu ostatnich warunków opisanych wyżej, powiadomienie podaje konto i przyczynę:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Hook dowiaduje się, że rozmowa działa jako agent, z ustawienia `agent` albo z wiersza z nazwą agenta. Claude Code zapisuje taki wiersz w rozmowie co jakiś czas i na koniec sesji. Jeśli na razie agenta wskazuje tylko opcja `--agent` sesji, a wybrane konto nie współdzieli agentów, `ccam next --continue` niczego nie uruchamia i zachowuje notatkę. Drugie powiadomienie na pulpicie informuje wtedy: ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Komunikat wypisany na standardowe wyjście błędów dodaje: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Pozostawienie jednej sesji na jej koncie

Przeniesienie uruchamia Claude Code ponownie, a działający w tym momencie agenci i przepływy pracy zatrzymują się. Przy pracy, która musi pozostać w jednej sesji na jednym koncie, takiej jak długie skanowanie bezpieczeństwa, uruchom sesję z `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Opcję wpisuje się przed nazwą konta, więc skrót taki jak `ccwork` nie może jej przyjąć; użyj wtedy `ccam --no-auto-switch work`. Dotyczy ona tylko tej sesji: dla pozostałych `auto_switch` pozostaje włączone. Nie można jej dodać do sesji, która już działa: wpisz `/exit`, a potem wznów rozmowę drugim poleceniem.

Po osiągnięciu limitu użycia sesja zostaje tam, gdzie jest, a powiadomienie o tym informuje: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Claude Code obsługuje wtedy limit samodzielnie; od wersji 2.1.234 czeka w sesji i kontynuuje po resecie limitu 5-godzinnego, chyba że sesja jest połączona z Remote Control: wtedy po resecie wyślij prompt. ccam zapisuje limit jak zwykle, więc wybór automatyczny pomija to konto do tego czasu.

Rozmowę nadal możesz przenieść samodzielnie przez `/ccam:switch` lub `ccam next --continue`. Po `/ccam:switch` tryb relay uruchamia sesję na nowym koncie również z `--no-auto-switch`; `ccam next --continue` uruchamia ją bez tej opcji. `--no-auto-switch` i `--fallback` nie działają razem.

## Ile kosztuje przeniesienie

- Claude Code uruchamia się ponownie, co trwa kilka sekund.
- Razem ze starą sesją kończy się wszystko, co Claude w niej uruchomił: powłoki w tle, serwery deweloperskie i agenci.
- Nowe konto przy pierwszej odpowiedzi czyta całą rozmowę od nowa, tak jak przy [`ccam next --continue`](/features/next#continue), a ccam podaje jej rozmiar. Przeniesienie nigdy nie używa [`--brief`](/features/next#brief).

## Czego nigdy nie robi

`auto_switch` nigdy nie przełącza konta, zanim Claude Code zgłosi limit, nigdy nie śledzi twojego użycia w tle i nigdy nie kopiuje, nie odnawia ani nie przekazuje loginu.

## Warunki Anthropic

W planach Team i Enterprise `auto_switch` przenosi twoją pracę na inne miejsce w tej samej organizacji. Centrum pomocy Anthropic ([plany Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); podobnie w przypadku [planów Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)) podaje: „Each seat on a Team plan is assigned to one named individual, and only that person may use it” (każde miejsce w planie Team jest przypisane do jednej, imiennie wskazanej osoby i tylko ona może z niego korzystać) oraz „Users can't route their work through another user's account to use that user's remaining usage” (użytkownicy nie mogą kierować swojej pracy przez konto innego użytkownika, żeby wykorzystać pozostały mu limit).

W przypadku planów prywatnych (Pro, Max) warunki Anthropic nie mówią, czy twoje własne konta mogą automatycznie przejmować od siebie pracę po osiągnięciu limitu. [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) zabraniają korzystania z usług „through automated or non-human means, whether through a bot, script, or otherwise” (w sposób zautomatyzowany lub bez udziału człowieka, za pomocą bota, skryptu lub w inny sposób), chyba że Anthropic wyraźnie na to pozwala. Tymczasem przeniesienie wysyła w twoim imieniu jedną ze stałych wiadomości opisanych wyżej. [Usage Policy](https://www.anthropic.com/legal/aup), obowiązująca od 12 listopada 2026 r., wymienia wśród zakazanych działań „Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products” (celowe obchodzenie lub zakłócanie funkcji, ograniczeń lub zabezpieczeń wbudowanych w nasze produkty).

ccam nie twierdzi, że funkcja `auto_switch` jest zgodna z tymi warunkami. To ty decydujesz, czy ją włączyć, i ty ponosisz ryzyko: Anthropic może zawiesić konto albo dostęp organizacji Team lub Enterprise, jeśli uzna, że warunki zostały naruszone.

## Powiązane

- [Kontynuacja po osiągnięciu limitu](/features/next)
- [Jak ccam wybiera konto](/docs/account-selection)
- [Użycie wszystkich kont](/features/usage)
- [Sprawdzanie i naprawa](/features/doctor)
