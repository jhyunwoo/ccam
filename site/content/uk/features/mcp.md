---
title: "Спільні сервери MCP"
description: "Один список серверів MCP на групу: ccam mcp add, add-json, list, remove та import. ccam передає його через --mcp-config або синхронізує в кожен обліковий запис."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Командою `ccam mcp` сервер MCP можна додати один раз для всіх облікових записів, а `ccam mcp import` робить спільним сервер, який ви додали в сеансі одного з них. Claude Code зберігає користувацькі сервери MCP у `.claude.json` — у тому самому файлі, де лежать дані входу облікового запису, тож спільним цей файл зробити не можна. Тому ccam зберігає спільні сервери в окремому файлі групи, `mcp.json`, і під час запуску передає його кожному обліковому запису групи.

## Як користуватися

`ccam mcp list` нічого не змінює й приймає `--dry-run`, а `add`, `add-json`, `remove` і `import` цей параметр відхиляють і теж нічого не змінюють. `-h` або `--help` після будь-якої з цих команд показує її довідку.

### Додавання сервера

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

`ccam mcp add <name> -- <command>` додає локальний сервер (stdio): Claude Code запускає команду, що стоїть після `--`, разом з її аргументами. `-e` або `--env KEY=VALUE` передає цій команді змінну середовища; параметр можна повторювати.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

`--url` додає віддалений сервер, до якого Claude Code звертається через мережу. `--transport` задає протокол: `http` (за замовчуванням) або `sse`. `--header 'Name: value'` додає до кожного запиту заголовок HTTP, наприклад із токеном, і його теж можна повторювати. `add` потребує або команди після `--`, або `--url`, а без них завершується помилкою `a command to run (after --) or --url is required`. `--header` стосується лише серверів із `--url`, а `--env` — лише серверів із командою.

Зміна діє з наступного запуску кожного облікового запису, а вже запущені сеанси працюють із тими серверами, з якими стартували:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Якщо в групі вже є сервер із такою назвою, команда замінює його визначення й виводить `updated` замість `added`. До облікового запису сервери доходять, лише якщо він входить до цієї групи, а група спільно використовує MCP (`ccam group set <group> --add mcp`). Якщо група цього не робить, `add` про це скаже.

### Додавання сервера з JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

`ccam mcp add-json` приймає той самий JSON, що й `claude mcp add-json`. Визначення має бути об'єктом із полем `command` або `url`.

### Вибір групи

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` або `--group` додає сервер до іншої групи. Без цього параметра `add`, `add-json` і `remove` використовують групу, через яку облікові записи спільно використовують MCP, якщо така група одна, а інакше — `default`. `import` завжди працює з групою, через яку спільно використовує MCP сам обліковий запис, а `list` показує всі групи, тож на ці дві команди `-g` не впливає.

### Перегляд і видалення серверів

```sh
ccam mcp list
ccam mcp remove ctx
```

`ccam mcp list` показує сервери всіх груп:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Під групами команда називає кожен сервер, який не доходить до інших облікових записів:

- `only in account work: pg` — сервер, який обліковий запис додав лише для себе;
- `only in account side, for /home/me/code/app only: notes` — сервер, доданий для однієї теки (звичайним `claude mcp add`, див. нижче);
- `account work has its own …, used in its sessions in place of the group's` — власний сервер облікового запису з такою самою назвою, як у сервера групи;
- `.mcp.json` цієї теки разом з обліковими записами, у яких він чекає на схвалення (`waiting for approval in`);
- сервери, яких немає в жодному обліковому записі (`in no account, only in ~/.claude.json (plain claude's)`), разом із командою [`ccam migrate --mcp`](/features/migrate), що їх копіює.

`ccam mcp remove ctx` видаляє сервер із групи, а також із копій, які запуски Remote Control зробили в `.claude.json` облікових записів.

### Як зробити власні сервери облікового запису спільними

```sh
ccam mcp import work
ccam mcp import work gh --force
```

`ccam mcp import work` переносить сервери, які є лише в `work` (зокрема ті, що в нього є тільки для однієї теки), до групи, через яку він спільно використовує MCP. Потім команда зберігає резервну копію і видаляє ці сервери з його `.claude.json`. Сервер, назва якого в групі вже належить іншому визначенню, команда пропускає. З `--force` вона натомість замінює визначення групи, попередньо зберігши старий `mcp.json`, а з `--keep-local` залишає записи в `.claude.json` облікового запису ([як це працює](#leaving-and-joining)).

## Як це працює

Задіяні файли:

- `~/.local/share/ccam/groups/<group>/mcp.json`: спільні сервери у форматі `{"mcpServers": {…}}`, який читає `--mcp-config`. ccam записує його з режимом `0600`, бо записи серверів часто містять ключі API: спершу в тимчасовий файл, який потім перейменовує, і лише під блокуванням `<group>/.mcp.json.lock`. Тож коли дві команди `ccam mcp add` виконуються одночасно, зберігаються сервери обох.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: власний файл Claude Code із серверами облікового запису. ccam читає з нього лише значення `mcpServers`, шукаючи тільки цей ключ, і під час запуску ніколи не розбирає файл повністю.
- `~/.local/state/ccam/mcp/<name>/`: файл `seen`, `sync-stamp` (з хешем кожної копії, яку записав ccam, щоб відрізнити копію, якої ніхто не змінював, від відредагованої вами), `sync-checked` (те, що стратегія синхронізації бачила востаннє), `kept` (сервери, які обліковий запис зберіг, коли припинив спільне використання MCP) і резервні копії `.claude.json`.

Стратегій дві; потрібну задає параметр `mcp_strategy` у `~/.config/ccam/config.toml`. За замовчуванням діє стратегія «flag»:

<!-- motion:mcp-flag -->

1. ccam знаходить групу, з якої обліковий запис отримує MCP, і одним викликом `stat` перевіряє, що `mcp.json` цієї групи існує, не розбираючи його.
2. ccam ставить `--mcp-config=<path>` одразу після `claude`, перед вашими аргументами, тож ваші власні `--mcp-config` чи `--strict-mcp-config` однаково діють поверх нього.
3. ccam перевіряє, чи змінився `.claude.json` облікового запису після попереднього запуску, і лише тоді розбирає його сервери.
4. ccam замінює себе на Claude Code (`exec`).

Аргумент стоїть одразу після `claude`, перед вашими:

<!-- motion:launch-mcp -->

Шлях передається одним аргументом, `--mcp-config=<path>`, а не двома. `--mcp-config` у Claude Code приймає кілька значень, тож `claude --mcp-config a.json "prompt"` прочитав би запит як другий файл конфігурації й завершився б помилкою `MCP config file not found`. Форма з одним аргументом цього уникає, і запит чи підкоманда після неї працюють. Підкоманду Claude Code ccam визначає з аргументів так само, як сам Claude Code, пропускаючи параметри разом з їхніми значеннями, і не додає цього параметра там, де Claude Code його відхиляє: для `remote-control` або `rc` (див. нижче), для команди фонового сеансу, що стоїть першою (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`), а також для `ccam work mcp list`, `get` і `remove`. Для цих трьох ccam натомість називає сервери групи в стандартному потоці помилок:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Усі інші підкоманди й усі сеанси цей параметр отримують. Сервери з `--mcp-config` Claude Code завантажує на додачу до власних серверів облікового запису, а коли назви збігаються, перемагає запис у `.claude.json`. Стратегія «flag» записує `.claude.json` лише в трьох випадках: для Remote Control, коли обліковий запис припиняє спільне використання MCP чи знову до нього приєднується ([нижче](#leaving-and-joining)), і для `ccam mcp import`.

`claude remote-control` (`rc`) не приймає `--mcp-config`, а його сеанси читають сервери лише з `.claude.json`. Тому для `ccam work rc` ccam цього параметра не додає і, якщо є термінал, запитує, чи скопіювати сервери групи в `.claude.json` (з резервною копією), як це робить стратегія `sync`. Запитання з'являється, доки копії немає, а далі — лише коли змінюється `mcp.json` групи або зникає скопійований сервер ([Remote Control](/guides/remote-control#what-ccam-does)). Оскільки за збігу назв така копія перемагає `--mcp-config`, команди `ccam mcp add`, `add-json`, `remove` і `import` оновлюють копії в інших облікових записах групи:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

Рядок `✓ Updated` з'являється, лише коли копія змінилася. Так само оновлюється й копія, яку створила старіша версія ccam, а також копії після `ccam migrate`.

Сервер, доданий у сеансі командою `claude mcp add`, потрапляє лише до `.claude.json` цього облікового запису. Звичайний `claude mcp add` працює в локальній області: сервер завантажується лише для цього облікового запису й лише в цій теці (з `-s user` він доступний обліковому запису в усіх теках). У момент додавання ccam цього не бачить, бо Claude Code уже замінив процес ccam, тож перевіряє під час наступного запуску. У файлі `seen` записано час зміни `.claude.json` і назви серверів, про які ccam уже повідомляв. Якщо час інший, ccam порівнює назви з групою й один раз виводить підказку для кожного нового сервера, не чекаючи введення, — за обох стратегій:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

Підказка називає й власний сервер облікового запису, що має таку саму назву, як сервер групи, бо в сеансах цього облікового запису перемагає саме його сервер.

З `mcp_strategy = "sync"` сервери видно в `claude mcp list` і `/mcp` як звичайні користувацькі сервери, бо ccam перед запуском записує їх у `.claude.json` кожного облікового запису:

<!-- motion:mcp-sync -->

1. ccam порівнює час зміни `mcp.json` групи з `sync-stamp`, а `.claude.json` облікового запису — з тим, що бачив минулого разу. Якщо не змінилося ні те, ні інше, на цьому все. Інакше ccam ще й перевіряє, чи кожен сервер групи досі є в `.claude.json`, і повертає зниклі копії (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. ccam захоплює власне блокування Claude Code — теку `.claude.json.lock` поруч із файлом, яку створює `mkdir`. Чекає на нього до 2 секунд, а блокування, старше за 10 секунд, вважає застарілим, як і бібліотека блокувань Claude Code.
3. Зберігає поточний `.claude.json` у `backups/` теки стану й залишає 5 найновіших копій.
4. Записує кожен сервер групи в `mcpServers`, видаляє сервери, які записав раніше і яких у групі вже немає, і атомарно записує файл з його початковим режимом — лише якщо щось змінилося. Змінює чи видаляє тільки ті свої копії, яких відтоді ніхто не змінював. Якщо в облікового запису є власний сервер із такою самою назвою, як сервер групи, ccam залишає сервер облікового запису й один раз про це повідомляє: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Записує нову позначку з хешем кожної копії, після чого Claude Code запускається без `--mcp-config`.

Поки працює будь-який сеанс облікового запису, хоч би як було запущено Claude Code, синхронізація не виконується: ccam виводить `ccam: account work is already running, skipping MCP sync`, бо під час роботи Claude Code переписує `.claude.json`. Якщо синхронізація не вдалася, ccam виводить `ccam: MCP sync failed (launching anyway): …` і однаково запускає Claude Code.

### Вихід і приєднання

Обліковий запис, який припиняє спільне використання MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`), зберігає сервери групи: план копіює їх у його `.claude.json` (з резервною копією), а власні сервери з тими самими назвами лишаються як є. З `--fresh` обліковий запис не отримує жодного, а план перелічує сервери, які перестануть завантажуватися. Коли обліковий запис знову приєднується до групи з цими серверами, ccam видаляє збережені копії, яких ніхто не змінював, щоб до нього доходили подальші зміни групи.

`ccam mcp import` переносить власні сервери облікового запису до його групи:

<!-- motion:mcp-import -->

ccam читає сервери облікового запису — власні й ті, що є лише для однієї теки, — і порівнює кожен із сервером групи з тією самою назвою, не зважаючи на порядок ключів і пробіли. Сервер теки стає сервером групи для всіх тек (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); якщо одна назва має два різні визначення для різних тек, ccam її відхиляє. Сервери плагінів ccam не пропонує, бо їх надає сам плагін. Сервер, якого в групі немає або який має там таке саме визначення, копіюється. Відмінний сервер ccam пропускає, бо всі інші облікові записи працюють саме з визначенням групи:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

З `--force` сервер групи замінюється, а попередній `mcp.json` спершу зберігається в `.ccam-backup/<time>/mcp.json` усередині теки групи. Потім ccam видаляє скопійовані записи з `.claude.json` облікового запису — і власні, і записи теки — за одну операцію запису, під тим самим блокуванням і після резервного копіювання в теку стану. Від читання `mcp.json` групи до видалення цих записів ccam тримає файл заблокованим, щоб тим часом ніхто не прибрав сервер із групи. Видаляти записи треба тому, що за збігу назв запис облікового запису переміг би запис групи. З `--keep-local` записи лишаються в `.claude.json` облікового запису.

## Безпека та граничні випадки

- **Входи.** Токени серверів із входом через OAuth зберігаються в `.credentials.json` кожного облікового запису (`mcpOAuth`), а не в списку серверів, тож разом із сервером вхід на ньому спільним не стає. Виконайте вхід на такому сервері один раз у кожному обліковому записі через `/mcp`. ccam ніколи не копіює входів, і [`ccam migrate`](/features/migrate) теж: скопійований токен оновлення виводить із системи всіх інших його власників. [`ccam ext`](/features/ext) і `ccam doctor` називають сервери, на яких обліковий запис не виконав вхід, хоча інший обліковий запис його виконав, а `ccam next --continue` повідомляє, яких входів бракує новому обліковому запису. Файл входу до групи не потрапляє ніколи.
- **Запущені облікові записи.** `import` копіює сервери до групи, але власні записи запущеного облікового запису не чіпає й повідомляє про це; виконайте команду ще раз, коли сеанс завершиться. Синхронізація запущені облікові записи пропускає. Обидві помічають і сеанси Claude Code, запущені без ccam.
- **Копії для Remote Control.** Копію в запущеному обліковому записі ccam не чіпає: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` З `mcp_strategy = "sync"` нічого оновлювати не треба, бо кожен запуск і так синхронізує сервери.
- **Пошкоджені файли.** Якщо `.claude.json` не є коректним JSON, синхронізація залишає його без змін і повідомляє про помилку. Якщо за 2 секунди захопити блокування не вдалося, ccam повідомляє `could not lock … (Claude Code is writing the file)`.
- **Облікові записи без спільного MCP.** `import` відмовляється працювати й радить спершу додати обліковий запис до групи, яка спільно використовує MCP (`ccam group join <group> side`).
- **Назви груп.** `-g` приймає лише назву групи: з неї утворюється тека в `groups/`, тож назви на зразок `../x` відхиляються.

## Пов'язані сторінки

- [Спільне використання між обліковими записами](/features/share)
- [Копіювання наявних налаштувань](/features/migrate)
- [Remote Control з ccam](/guides/remote-control)
- [Довідник команд](/docs/commands)
