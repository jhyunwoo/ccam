---
title: "Jak ccam wybiera konto"
description: "Gdy nie podasz konta, ccam wybiera je według folderu, po kolei albo według użycia. Zasady ccam next, --fallback, ccam pick, ccam agent i auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Gdy podasz konto, jak w `ccam work`, albo użyjesz skrótu takiego jak `ccwork`, ccam uruchamia właśnie to konto. Przy każdym innym uruchomieniu ccam wybiera konto za ciebie według jednej z trzech zasad: folderu, w którym jesteś, kolejności albo tego, jaką część swoich limitów zużyło każde konto. Ta strona opisuje te trzy zasady, pokazuje, które polecenie stosuje którą, wyjaśnia priorytety, jakie możesz nadać kontom, i wymienia konta, których ccam nigdy nie wybiera.

## Które polecenia wybierają za ciebie

| Polecenie | Jak wybiera | Inne organizacje |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | Konto folderu, a bez niego konto domyślne ([niżej](#starting-without-an-account-name)) | Nie dotyczy: konto jest z góry ustalone |
| `ccam next` | Konto następne po ostatnio używanym ([po kolei](#taking-turns)) | Tak; z `--continue` tylko przy `cross_org = true` |
| `ccam next --auto`, klawisz `n` w panelu | Konto z największym zapasem ([według użycia](#choosing-by-usage)) | Tylko z `--cross-org` lub przy `cross_org = true` |
| `ccam --fallback` | Podane konto albo konto folderu; gdy osiągnie limit, następne według użycia ([szczegóły](/features/next#run-again-at-the-limit)) | Tylko przy `cross_org = true` |
| `ccam pick` | Według użycia; workery uruchomione razem dostają różne konta ([szczegóły](#spreading-parallel-work)) | Tylko z `--cross-org` lub przy `cross_org = true` |
| `ccam agent` | Według użycia, nigdy konto, które go wywołuje, z wyjątkiem `--pane` ([W herdr](/features/agent#in-herdr)) | Tylko z `--cross-org` lub przy `cross_org = true` |
| [`auto_switch`](/features/auto-switch) | Według użycia, z dodatkowymi warunkami ([szczegóły](#when-auto-switch-chooses)) | Nigdy |
| `/ccam:switch` przy `relay = true` | Podane konto, a bez niego według użycia | Najpierw pyta |

**Miejsca w planach Team i Enterprise.** Automatyczne wybory (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, klawisz `n` w panelu oraz, jeśli go włączysz, [`auto_switch`](/features/auto-switch)) przełączają też między miejscami w tej samej organizacji Claude Team lub Enterprise, co może naruszać warunki Anthropic. Zanim zaczniesz na tym polegać, przeczytaj [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) i skonsultuj to ze swoją organizacją i z Anthropic.

## Uruchamianie bez nazwy konta

Gdy nie podasz nazwy konta, ccam używa:

1. konta ustawionego przez [`ccam folder`](/features/folder) dla folderu, w którym jesteś, albo dla najbliższego folderu nad nim;
2. w przeciwnym razie konta domyślnego, które ustawia `ccam use`;
3. jeśli nie ma konta domyślnego, konta z najniższym numerem w `ccam list`.

Bez nazwy konta uruchamiają Claude Code: `ccam -p "…"` i każde inne wywołanie, którego pierwszy argument jest opcją dla Claude Code, samo `ccam run`, samo `ccam --dry-run` oraz pierwsza próba `ccam --fallback -p "…"`. Panel (samo `ccam`) otwiera się z kursorem na tym koncie.

`ccam next` nie bierze pod uwagę folderów. `ccam pick` korzysta z konta folderu tylko po to, żeby ustalić, w której organizacji pozostać.

## Wybór po kolei

Samo `ccam next` wybiera konta po kolei, według numerów. Przy każdym uruchomieniu ccam zapisuje jego czas w `~/.local/state/ccam/last-used/<name>`, więc wie, które konto było używane ostatnio. Od tego konta idzie dalej według numerów, po ostatnim wraca do pierwszego i bierze pierwsze zalogowane konto:

<!-- motion:next-rotate -->

`work` uruchomiono jako ostatnie, więc przejście zaczyna się za nim. `side` nie ma loginu i zostaje pominięte, a wybór pada na `lab`. Gdyby `lab` też było wylogowane, przejście wróciłoby na początek, do `personal` (`% len` na diagramie).

- Wybór po kolei nigdy nie wskazuje konta, od którego zaczynasz. Gdy nie ma innego zalogowanego konta, kończy się komunikatem `no logged-in account other than <name>`.
- Nie bierze pod uwagę użycia, więc może trafić na konto, które osiągnęło limit. `--auto` tego unika.
- Z `--continue` przejście zaczyna się od konta, na którym jest rozmowa, i pomija konta innej organizacji, chyba że ustawisz `cross_org = true` ([niżej](#staying-in-one-organization)).
- Próbne uruchomienie (`ccam --dry-run next`) nie zapisuje uruchomienia, więc nie przesuwa kolejki.
- Gdy [priorytety](#priority) są włączone, przejście idzie najpierw według priorytetu, a wśród kont o tym samym priorytecie według numeru.

## Wybór według użycia

`ccam next --auto`, klawisz `n` w panelu, `--fallback`, `ccam pick`, `ccam agent`, `auto_switch` i tryb relay wybierają konto z największym zapasem, czyli takie, któremu zostało najwięcej limitów. ccam sprawdza użycie wszystkich kandydatów naraz, tak jak [`ccam usage`](/features/usage), i ocenia każde konto według jego okna 5-godzinnego i tygodniowego. Gdy podany jest model (`--model` dla Claude Code, `ccam pick` lub `ccam agent`), liczy się też własne tygodniowe okno tego modelu (`opus`, `sonnet`, `haiku` lub `fable` w nazwie). Tryb relay i `auto_switch` uwzględniają model, na którym działa rozmowa. Gdy wpisujesz `ccam next --continue --auto` ręcznie, dodaj model po `--` (`-- --model opus`), żeby też się liczył.

ccam dzieli konta na trzy poziomy:

<!-- motion:next-auto -->

1. **Z zapasem**: każde okno jest poniżej `auto_max_usage` (domyślnie 100). Spośród tych kont wybiera strategia.
2. **Powyżej progu**: poniżej 100%, ale na poziomie `auto_max_usage` lub wyżej. Te konta wchodzą w grę tylko wtedy, gdy żadne konto nie ma zapasu, i wtedy wybiera strategia `headroom`. Gdy praca jest rozkładana na konta, konto wybrane przed chwilą trafia na koniec, nawet jeśli trzeba przez to wziąć konto powyżej `auto_max_usage` ([niżej](#spreading-parallel-work)).
3. **Pełne**: okno na poziomie 100% albo nieznane użycie 5-godzinne. ccam nigdy ich nie wybiera, z jednym wyjątkiem: `--fallback` oraz `ccam agent`, który kontynuuje pracę po limicie, próbują kont z nieznanym użyciem na samym końcu.

Strategię wybierasz na karcie Settings w [panelu](/features/dashboard), a ccam zapisuje ją jako `auto_strategy` w `config.toml`; `--strategy` zastępuje ją dla jednego polecenia:

| Strategia | Co wybiera | Kiedy się przydaje |
| --- | --- | --- |
| `headroom` (domyślna) | Spośród kont, których użycie 5-godzinne jest najwyżej 3 punkty procentowe powyżej najniższego, to, które zużyło najmniej tygodniowego limitu. Konto z 12% wygrywa z kontem z 10%, jeśli zużyło mniej tygodniowego limitu, ale konto z 14% już nie | Gdy liczy się największy zapas w tej chwili |
| `expiring` | Konto, którego okno 5-godzinne resetuje się najwcześniej | Gdy chcesz wykorzystać 5-godzinny limit, zanim przepadnie przy resecie |
| `expiring-weekly` | Konto, którego okno tygodniowe resetuje się najwcześniej. Konto o nieznanym resecie tygodniowym idzie na koniec, a remis rozstrzyga 5-godzinne użycie | Gdy chcesz wykorzystać limit tygodniowy, zanim przepadnie przy resecie |
| `balance` | Konto, któremu zostało najwięcej tygodniowego limitu na każdy dzień do resetu tygodnia; każda uruchomiona sesja ccam liczy się na jego niekorzyść | Gdy chcesz równo rozłożyć tygodniowe limity na kilka sesji |

Liczby podlegają tym samym zasadom co w `ccam usage`: ccam używa ponownie liczb młodszych niż 60 sekund, a konto, które nie odpowiada albo którego token dostępu wygasł, ccam ocenia na podstawie zapisanych liczb. Zapisane okno, którego czas resetu minął, liczy się jako 0%. Przy domyślnym źródle `live` na sprawdzenie każdego konta ccam daje 3 sekundy, a wybór nigdy nie odnawia loginu. Przy `usage_source = "claude"` liczby sprawdza sam Claude Code (do 20 sekund lub 50, gdy token zaraz wygaśnie) i przy starcie odnawia token.

Okno, w którym Claude Code odrzucił żądanie, liczy się jako 100% aż do resetu, bez względu na liczby: [plugin ccam](/docs/install#claude-code-plugin) zapisuje limit ([zapis limitu](/features/usage#the-limit-record)). Dzięki temu konto, które właśnie osiągnęło limit, nie zostanie wybrane ponownie przed resetem, nawet gdy jego zapisane liczby są stare. Wcześniej ten stan może się skończyć tylko wtedy, gdy sprawdzenie użycia wykonane co najmniej 5 minut po limicie pokaże zapas w tym oknie, jak po resecie limitu (`/limit-reset` w Claude Code).

W przeciwieństwie do wyboru po kolei `--auto` może wybrać ostatnio używane konto, jeśli nadal ma największy zapas.

## Priorytet

Możesz wskazać ccam, których kont używać najpierw. Nadaj kontu priorytet, liczbę całkowitą 1 lub większą: konto z niższą liczbą jest używane wcześniej. Priorytety liczą się tylko przy `use_priority = true`, więc można je wyłączyć, nie tracąc ich. W [panelu](/features/dashboard) klawisz `p` na karcie Accounts ustawia priorytet wybranego konta, a `Use priorities` na karcie Settings włącza i wyłącza priorytety; możesz też edytować `config.toml`:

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

- **Wybór według użycia**: spośród kont z zapasem (poniżej 100%, ze znanym użyciem 5-godzinnym) brane są pod uwagę tylko te z najniższym numerem priorytetu. Konto jest używane, dopóki nie będzie pełne, nawet powyżej `auto_max_usage`; `auto_max_usage` i strategia wybierają potem spośród kont o tym samym priorytecie, jak wyżej. Gdy każde konto o najniższym numerze jest pełne, używany jest następny numer.
- **Wybór po kolei**: samo `ccam next` przechodzi po kontach w kolejności priorytetów, a potem według numerów.
- Konta bez priorytetu idą za każdym kontem, które go ma.
- Gdy o wyborze zdecydował priorytet, mówi o tym podany powód: `priority 1; 60% of its 5 hours used, the least`.
- `--fallback` próbuje kont z nieznanym użyciem na końcu, w tej samej kolejności.
- Rozkładanie równoległej pracy nadal działa: konto wybrane w ciągu ostatnich 2 minut trafia na koniec, bez względu na priorytet.

## Konta, których ccam nigdy nie wybiera

`ccam next`, `--auto`, `--fallback`, `ccam pick`, `ccam agent` i `auto_switch` pomijają:

- konta bez działającego loginu: nigdy niezalogowane, wylogowane albo z loginem, który całkowicie wygasł (naprawi to `ccam login <name>`);
- konta wyłączone z automatycznego wyboru przez `ccam config set <name>.auto false` albo klawiszem `t` na karcie Accounts panelu. `ccam <name>` nadal je uruchamia, a `auto_switch` nadal przenosi ich własne sesje na inne konta po osiągnięciu limitu;
- konta, które używają klucza API, w tym loginy Console, bo nie mają limitów planu ([Konta z kluczem API](/features/api));
- przy wyborze według użycia konta na poziomie 100% i konta z nieznanym użyciem 5-godzinnym (ale zobacz wyżej poziom „Pełne”);
- konta z tokenem z `claude setup-token`, chyba że zezwolisz na inne organizacje, bo ccam nie wie, czyja to subskrypcja ([Konta z tokenem setup-token](/features/api#setup-token-accounts));
- w przypadku `ccam agent` konto, które go wywołuje, z wyjątkiem `--pane` ([W herdr](/features/agent#in-herdr)).

Klawisz `n` w panelu i ostatni wiersz `ccam usage` biorą pod uwagę tylko liczby użycia i nie sprawdzają loginu, więc mogą wskazać konto z wygasłym loginem. `ccam next --auto` takie konto pomija.

## Pozostawanie w jednej organizacji

Wybory według użycia oraz `ccam next --continue` pozostają wśród kont tego samego rodzaju co konto, które opuszczasz: miejsc w tej samej organizacji Claude Team lub Enterprise albo planów prywatnych (Pro i Max). Dzięki temu praca z konta firmowego nie przechodzi na prywatne ani odwrotnie. Kontem, które opuszczasz, jest: przy `--continue` konto rozmowy, przy `ccam next --auto` ostatnio używane konto, przy `ccam pick` konto folderu, przy `ccam agent` konto wywołujące, a w panelu konto pod kursorem.

- ccam zna organizację każdego konta z jego `.claude.json`, a gdy ten plik jej nie podaje, z tego, co zapisało `ccam login`. Konto, którego organizacji ccam nie potrafi ustalić, pasuje do każdego konta.
- Dwa foldery zalogowane na to samo konto Claude mają wspólne limity, więc jeden nigdy nie przejmuje pracy po drugim, nawet przy `cross_org`.
- `--cross-org` albo `cross_org = true` w `config.toml` pozwala ccam wybierać także w innych organizacjach. `--fallback` i klawisz `n` w panelu reagują tylko na `cross_org = true`.
- `auto_switch` nigdy nie opuszcza organizacji, bez względu na wartość `cross_org`.
- Po `/ccam:switch` przeniesienie do innej organizacji zawsze czeka na twoje „tak” ([szczegóły](/features/next#inside-claude-code)).

Gdy ta zasada nie zostawia żadnego konta do wyboru według użycia, ccam o tym informuje: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Rozkładanie równoległej pracy

Użycie nowego zadania pojawia się w liczbach z opóźnieniem, więc workery uruchomione razem widziałyby to samo konto jako to z największym zapasem. `ccam pick` i `ccam agent` zapisują każdy wybór w `~/.local/state/ccam/picks/<name>` i stawiają konta wybrane w ciągu ostatnich 2 minut za pozostałymi. Dlatego workery uruchomione razem dostają różne konta, dopóki wystarczająco wiele kont ma zapas. Gdy każde konto z zapasem zostało niedawno wybrane, kolejne workery są rozdzielane według zapasu, jaki został na każdym koncie, z uwzględnieniem niedawnych wyborów ([Jak to działa](/features/pick#how-it-works)). `auto_switch` zapisuje swoje przeniesienia tak samo.

Wybory odbywają się pojedynczo, pod blokadą (`~/.local/state/ccam/picks.lock`), więc dwa skrypty startujące razem widzą nawzajem swoje wybory. Wybór nie rezerwuje konta, więc zadaniu, które musi przetrwać limit, daj `--fallback`. Strategia `balance` też rozkłada sesje, bo każda uruchomiona sesja liczy się na niekorzyść swojego konta.

## Jak wybiera auto_switch

[`auto_switch`](/features/auto-switch) wybiera według użycia, tak jak `--auto` (`auto_max_usage`, `auto_strategy` i model rozmowy), spośród kont tego samego rodzaju co konto, które opuszcza. Konto musi przy tym:

- być zalogowane loginem, który Claude Code potrafi odnowić;
- nie być zalogowane na to samo konto Claude;
- nie używać klucza API;
- mieć plan, który ccam zna;
- nie mieć włączonych kredytów użycia, na ile pokazuje to sprawdzenie użycia wykonane przez ccam;
- mieć ten folder oznaczony w Claude Code jako zaufany;
- jeśli rozmowa działa jako agent, współdzielić agentów z kontem, które opuszcza: foldery `agents` i `plugins` oraz `settings.json` muszą być na obu kontach tymi samymi elementami (przez grupę) albo nie istnieć na żadnym z nich.

Konto, na które inna sesja przeniosła się w ciągu ostatnich 2 minut, ustępuje pozostałym. Wybór musi zapaść w ciągu około 6 sekund; gdy sprawdzanie użycia trwa dłużej, sesja zostaje na miejscu. Gdy ustawisz `usage_source = "claude"`, `auto_switch` decyduje wyłącznie na podstawie zapisanych liczb, a ponieważ ccam nie potrafi wtedy ustalić, czy kredyty użycia są włączone, zakłada, że są wyłączone.

## Gdy żadne konto nie ma zapasu

Gdy wybór według użycia niczego nie znajdzie, ccam kończy działanie z kodem 75 (`EX_TEMPFAIL`), więc skrypt może odróżnić „spróbuj później” od błędu; wybór po kolei kończy się natomiast komunikatem `no logged-in account other than <name>` i kodem 1. Gdy żadne konto nie jest zalogowane, ccam wypisuje `no logged-in account to pick`, a gdy każde konto jest pełne albo ma nieznane użycie, `` no account with known usage and headroom (see `ccam usage`) ``.

Z `--wait` polecenia `ccam next --auto`, `ccam pick` i `ccam agent` zamiast tego czekają. ccam czeka do resetu okna pierwszego pełnego konta (30 sekund po czasie resetu, gdy sprawdzenie użycia pokazuje już nowe okno), wypisuje `ccam: no account has room; waiting until 15:10` i wybiera ponownie. Gdy żadne konto nie podaje czasu resetu, sprawdza ponownie po 10 minutach. Samo `--wait` czeka do 5 godzin, a `--wait=2h` ustawia własny limit; wartość podaje się po `=`. Jeśli w tym czasie nic się nie zwolni, ccam kończy działanie z kodem 75. `--fallback` czeka tak samo, gdy `--wait` stoi przed nazwą konta ([szczegóły](/features/next#run-again-at-the-limit)).

`auto_switch` nigdy nie czeka: gdy żadne inne konto nie ma zapasu, Claude Code obsługuje limit jak zwykle ([co wtedy widzisz](/features/auto-switch#when-nothing-moves)).

## Ustawienia

Ustawienia dla wszystkich kont umieszcza się na początku `config.toml`, przed pierwszym `[[group]]`, `[[profile]]` lub `[[folder]]`. Ustawienie umieszczone za którymś z nich należy do tej tabeli: ccam ostrzega o tym przy każdym uruchomieniu, a polecenia, które zapisują konfigurację, odmawiają działania, dopóki go nie przeniesiesz. `ccam config set <setting> <value>` zmienia ustawienie bez otwierania pliku.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Ustawienie | Dla jednego polecenia | Domyślnie |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | brak | brak: `auto_max_usage` obowiązuje dla każdego okna |
| `max_usage` konta | `--max-usage <1-100>` | brak: obowiązuje `auto_max_usage` |
| `auto` konta | brak | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance` lub karta Settings w panelu | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | brak | `false` |

## Powiązane

- [Kontynuacja po osiągnięciu limitu](/features/next)
- [Automatyczne przełączanie kont](/features/auto-switch)
- [Użycie wszystkich kont](/features/usage)
- [Wybór konta dla skryptów](/features/pick)
- [Subagenci na innych kontach](/features/agent)
