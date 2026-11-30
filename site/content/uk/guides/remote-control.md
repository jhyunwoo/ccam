---
title: "Remote Control з ccam"
description: "Remote Control від імені будь-якого облікового запису через ccam <name> rc: які параметри діють, навіщо ccam копіює спільні сервери MCP і як усунути проблеми."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

`ccam work rc` запускає Remote Control у Claude Code від імені облікового запису `work`, тож сеансами на цьому комп'ютері можна керувати з claude.ai/code або з мобільного застосунку Claude. Команда працює як `claude rc`, лише з однією відмінністю. Якщо обліковий запис має спільні сервери MCP, ccam один раз запитає, чи скопіювати їх у `.claude.json` облікового запису: сеанси Remote Control читають сервери тільки з цього файлу.

## Запуск

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

`ccam work rc` запускає Remote Control від імені облікового запису `work`, а `ccam 2 rc` — від імені облікового запису з номером 2 у `ccam list`. `remote-control` — довга назва `rc`. [Коротка команда](/features/shortcuts) працює так само: `ccwork rc` означає те саме, що `ccam work rc`. Виконайте команду в теці, де хочете працювати, а тоді відкрийте claude.ai/code або застосунок Claude, де виконано вхід у той самий обліковий запис Claude, що й у `work`.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

Параметри після `rc` потрапляють у Remote Control без змін: `--name laptop` дає сеансу назву, яку показує claude.ai/code, а `--spawn worktree` запускає кожен новий сеанс в окремому робочому дереві git ([параметри Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

`--dry-run` перед назвою облікового запису виводить команду, але не виконує її ([параметри ccam](#ccam-options-and-settings)).

## Параметри

Тут трапляються параметри двох видів. Власні параметри ccam пишуть перед назвою облікового запису або задають у налаштуваннях ccam. Параметри Remote Control пишуть після `rc`, і до Claude Code вони доходять без змін.

### Параметри й налаштування ccam

| Параметр або налаштування | Що робить | За замовчуванням |
| --- | --- | --- |
| `--dry-run` (перед назвою облікового запису) | Виводить середовище й команду, а також повідомлення про MCP, якщо воно є. Нічого не питає й не копіює | вимкнено |
| `mcp_strategy = "sync"` на початку `~/.config/ccam/config.toml` | Копіює сервери групи в `.claude.json` перед кожним запуском, з Remote Control чи без, тож запитання не з'являється ніколи | `"flag"` |
| `ccam group leave <group> work` | Виводить обліковий запис із групи, через яку він отримує спільні сервери MCP. Сервери групи копіюються в його `.claude.json` як власні, тож Remote Control їх має й нічого не питає; з `--fresh` обліковий запис лишається тільки зі своїми серверами | у групі `default` |

Якщо обліковий запис має спільні сервери MCP, а в його `.claude.json` немає поточного списку групи або з нього зник скопійований сервер, ccam питає `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. `y` копіює сервери, а `N` чи Enter запускає Remote Control без них.

### Параметри Remote Control

Усе після `rc` належить Claude Code. Нижче наведено параметри `claude remote-control` у Claude Code 2.1.304; список для вашої версії виводить `ccam work rc --help`.

| Параметр | Що робить |
| --- | --- |
| `--name <name>` | Назва сеансу, яку показує claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Префікс для автоматичних назв сеансів (за замовчуванням — ім'я хоста) |
| `-c`, `--continue` | Знову під'єднується до сеансу, який Remote Control востаннє записав для цієї теки, якщо відтоді минуло не більше ніж приблизно 4 години |
| `--session-id <id>` | Знову під'єднується до конкретного сеансу |
| `--permission-mode <mode>` | Режим дозволів для нових сеансів: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` або `plan` |
| `--spawn <mode>` | `same-dir` (за замовчуванням), `worktree` (окреме робоче дерево git для кожного сеансу) або `session` (один сеанс; Remote Control завершується разом із ним) |
| `--capacity <N>` | Найбільша кількість одночасних сеансів у режимах `same-dir` і `worktree` (за замовчуванням 32) |
| `--[no-]create-session-in-dir` | Під час запуску створює перший сеанс у поточній теці (за замовчуванням увімкнено) |
| `--[no-]chrome` | Claude in Chrome для нових сеансів (за замовчуванням вимкнено) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Налагоджувальний і докладний вивід |

ccam розбирає команду Claude Code так само, як сам Claude Code: пропускає параметри разом з їхніми значеннями. Тому і `ccam work rc --name laptop`, і `ccam work --model opus rc` запускають Remote Control. Параметр, якого ccam не знає, вважається параметром без значення, тож для певності ставте `rc` одразу після назви облікового запису.

## Що робить ccam

Запуск іде звичайним шляхом ([Перемикання облікових записів](/features/launch)), і відрізняється лише крок MCP:

<!-- motion:launch-rc -->

1. ccam знаходить обліковий запис, перевіряє його спільні посилання й визначає шлях до `claude`, як і під час будь-якого запуску.
2. Бачить, що команда — `rc` або `remote-control`, і не додає `--mcp-config`.
3. Якщо обліковий запис має спільні сервери MCP, ccam порівнює `mcp.json` групи з `sync-stamp` у `~/.local/state/ccam/mcp/work/` і перевіряє, чи кожен сервер групи досі є в `.claude.json`. Якщо `.claude.json` уже містить поточні сервери або в групі їх немає, ccam одразу переходить до кроку 6.
4. Інакше ccam називає сервери, яких бракуватиме сеансам:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Після `y` ccam робить резервну копію `.claude.json`, захоплює власне блокування Claude Code, додає сервери групи в `mcpServers` і лишає решту серверів облікового запису. Якщо в облікового запису є власний сервер із тією самою назвою, що й сервер групи, ccam залишає сервер облікового запису й попереджає про це. Після `N`, без термінала або поки обліковий запис працює, ccam нічого не змінює й повідомляє:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Нарешті ccam реєструє сеанс, задає в `CLAUDE_CONFIG_DIR` теку облікового запису й через `exec` замінює себе на `claude rc`.

Далі Remote Control працює як сервер. Кожен сеанс, який він для вас запускає, — дочірній процес цього сервера, тож працює як `work`: із входом, налаштуваннями й історією розмов `work`, а його використання зараховується до ліміту `work`. Поки працює сервер Remote Control, запущений через ccam, обліковий запис для ccam вважається запущеним. Сервер, запущений звичайним `claude remote-control`, враховується, лише поки в нього є сеанси: сервера без сеансів ccam не бачить.

Різницю видно в пробному запуску. Звичайний запуск передає сервери групи аргументом, а Remote Control — ні:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Чому саме так

**Remote Control не приймає `--mcp-config`.** Під час звичайного запуску ccam передає сервери групи в Claude Code як `--mcp-config=<path>` і ніколи не пише у файли Claude Code. Але `claude remote-control` відхиляє цей параметр перед назвою своєї команди, а після назви теж його не приймає. Тому до ccam 0.6.0 `ccam work rc` завершувався помилкою в кожному обліковому записі зі спільними серверами MCP. Тепер ccam цей параметр не додає.

**Сеанси Remote Control читають сервери лише з `.claude.json`.** Сеанси, які запускає Remote Control, не успадковують параметрів командного рядка. Сервери MCP користувача вони знаходять тільки в `.claude.json` облікового запису. У цьому ж файлі лежать дані входу облікового запису й стан кожної теки, тож замінити його посиланням на спільну копію, як `settings.json`, ccam не може. Єдиний спосіб дати сеансам спільний список — скопіювати сервери в цей файл.

**ccam питає, перш ніж писати.** Зі стратегією за замовчуванням («flag») ccam під час запуску залишає `.claude.json` без змін. Remote Control — єдиний запуск, коли туди доводиться писати, тож ccam спершу питає, робить резервну копію і змінює лише `mcpServers`. (Поза запуском туди також пишуть `ccam mcp import`, вихід зі спільного використання MCP і повернення до нього; про це попереджають їхні плани.)

**Поки обліковий запис працює, ccam туди не пише.** Під час сеансу Claude Code сам переписує `.claude.json`, і зміна ззовні загубилася б або її було б перезаписано. Тому ccam нічого не копіює, поки працює будь-який сеанс облікового запису, зокрема інший сервер Remote Control чи Claude Code, запущений без ccam.

**Запитання з'являється раз на кожну зміну.** Після копіювання `sync-stamp` зберігає час зміни `mcp.json` групи. Знову ccam запитає, лише коли цей файл зміниться (наприклад, після `ccam mcp add`) або коли скопійований сервер зникне з `.claude.json`. Якщо ви відповіли `N`, копії ще немає, тож запитання з'являтиметься під час кожного запуску Remote Control.

**`ccam mcp` стежить, щоб копії були актуальні.** Коли назви збігаються, запис у `.claude.json` має перевагу над `--mcp-config`, тож стара копія перекрила б новіше визначення й під час звичайних запусків. Тому `ccam mcp add`, `add-json`, `remove` і `import`, а також `ccam migrate` оновлюють копії в кожному обліковому записі, який зараз не працює, і повідомляють, якщо копія змінилася:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Без термінала відповідь — «ні».** Remote Control часто запускають зі скрипта, як службу або через `nohup`, і відповісти там нікому. Тоді ccam не чекає, а запускає Remote Control без серверів.

## Проблеми та як їх виправити

### У сеансах Remote Control немає спільних серверів MCP

На запитання відповіли `N`, термінала не було або обліковий запис саме працював. Зупиніть Remote Control, закрийте інші сеанси облікового запису й знову виконайте `ccam work rc` у терміналі, а на запитання відповідайте `y`. Щоб запитання більше не з'являлося, задайте `mcp_strategy = "sync"` у `~/.config/ccam/config.toml`. Поки сеанс працює, його набір серверів не змінюється, тож після копіювання почніть новий сеанс.

### «Account work is running, so its .claude.json is left alone»

Сеанс `work` досі відкритий: звичайний `ccam work`, коротка команда або інший сервер Remote Control. Завершіть його й знову виконайте `ccam work rc`. Сеанси інших облікових записів не заважають.

### ccam питає щоразу

Ви ще не скопіювали сервери. Відповідайте `y` один раз або задайте `mcp_strategy = "sync"`. Якщо сервери в Remote Control вам не потрібні взагалі, вимкніть для облікового запису спільні сервери MCP, не зберігаючи їх: `ccam group leave default work --fresh`. Або винесіть MCP в окрему групу, до якої цей обліковий запис не входить. Звичайний `ccam group leave` копіює сервери групи в `.claude.json` облікового запису, і Remote Control їх отримує.

### `ccam work rc` одразу завершується з помилкою про `--mcp-config`

Ваш ccam старіший за 0.6.0 і передає `--mcp-config` у Remote Control. Виконайте `ccam update`. В актуальному ccam та сама помилка означає, що перед `rc` стояв невідомий параметр зі значенням і ccam прийняв це значення за команду. Ставте `rc` одразу після назви облікового запису.

### Зміна через `ccam mcp` не доходить до Remote Control

`ccam mcp add` і `remove` оновлюють копії лише в облікових записах, які зараз не працюють, і попереджають про це: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Зупиніть Remote Control і запустіть його знову: ccam побачить змінений `mcp.json` і запитає ще раз.

### Замість сервера групи працює мій власний

Якщо в облікового запису є власний сервер із тією самою назвою, що й сервер групи, копіювання залишає його на місці й повідомляє: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Щоб працював сервер групи, видаліть сервер облікового запису (`claude mcp remove -s user <name>`). Щоб ваша версія дісталася всім обліковим записам, перенесіть її в групу командою `ccam mcp import work <server> --force`. Резервні копії `.claude.json` лежать у `~/.local/state/ccam/mcp/work/backups/`, де зберігаються п'ять найновіших.

### Потрібно прибрати скопійовані сервери

`ccam mcp remove <server>` видаляє сервер із групи та з усіх копій. Щоб повернутися до стану перед копіюванням, відновіть найновішу резервну копію з `~/.local/state/ccam/mcp/work/backups/`, поки жоден сеанс облікового запису не працює.

### Remote Control питає, чи довіряти теці, або завершується без термінала

Довіра до тек зберігається в `.claude.json` окремо для кожного облікового запису, тож тека, якій ви довіряєте в `personal`, для `work` нова. Один раз виконайте `ccam work` у цій теці й погодьтеся, а тоді запускайте там Remote Control.

### «You must be logged in with a Claude account that has a subscription»

Для Remote Control потрібен вхід через підписку Claude. Перевірте електронну адресу облікового запису в `ccam list` і, якщо треба, увійдіть знову командою `ccam login work`.

### Сеанс не з'являється на телефоні

У застосунку Claude чи на claude.ai/code виконано вхід в інший обліковий запис Claude. Порівняйте його з електронною адресою, яку `ccam list` показує для `work`.

### ccam попереджає, що в цій теці працює інший сеанс Claude Code зі спільною історією розмов

У тій самій теці вже працює інший обліковий запис із тієї самої групи історії. Якщо сеанси з обох облікових записів продовжуватимуть одну розмову, історія може переплутатися. Відповідайте `y`, лише якщо вони працюватимуть з різними розмовами, або запустіть Remote Control в іншій теці.

## Пов'язані сторінки

- [Перемикання облікових записів](/features/launch)
- [Спільні сервери MCP](/features/mcp)
- [Спільне використання між обліковими записами](/features/share)
- [Додавання облікових записів](/features/accounts)
