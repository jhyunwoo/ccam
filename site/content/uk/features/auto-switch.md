---
title: "Автоматичне перемикання"
description: "З увімкненим auto_switch ccam переносить сеанс Claude Code, зупинений на ліміті використання, в інший ваш обліковий запис із запасом і продовжує там розмову."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

З `auto_switch = true` (Linux і macOS) ccam сам переносить сеанс до іншого облікового запису, коли Claude Code зупиняє його на ліміті використання, і розмова триває там без жодної команди від вас. За замовчуванням ця експериментальна можливість вимкнена, а її ввімкнення може порушувати умови вашого плану ([нижче](#anthropic-s-terms)). Без неї ви перемикаєтеся самі — командою `ccam next --continue` або `/ccam:switch` ([Продовження роботи після ліміту](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Місця в планах Team і Enterprise.** Якщо ви працюєте на місці в плані Team чи Enterprise, `auto_switch` переносить вашу роботу на інше місце тієї самої організації, а це може порушувати умови Anthropic. Перш ніж на це покладатися, прочитайте [відповідь у FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) і уточніть усе у своїй організації та в Anthropic.

## Як увімкнути

1. Увімкніть [плагін ccam](/docs/install#claude-code-plugin) у кожному обліковому записі й працюйте з Claude Code 2.1.214 або новішим: починаючи з цієї версії, Claude Code передає хуку плагіна ідентифікатор свого процесу (`CLAUDE_PID`).
2. У [панелі керування](/features/dashboard) відкрийте вкладку Settings, виберіть `auto_switch`, натисніть `Enter` і підтвердьте; або додайте налаштування самі на початок `config.toml`, над першим `[[group]]`, `[[profile]]` або `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Запускайте нові сеанси через ccam: `ccam <name>`, коротку команду або панель керування. `auto_switch` вмикає [ретранслятор](/features/next#relay), тож ccam не замінює себе на Claude Code, а працює поруч із кожним інтерактивним сеансом. Для кожного сеансу це означає ще один процес ccam, що чекає.
4. Виконайте `ccam doctor`. Поки `auto_switch` увімкнено, він попереджає про облікові записи без плагіна ccam і про версії Claude Code, старіші за 2.1.214, а для місць у планах Team і Enterprise нагадує, що про них каже Anthropic ([перевірки](/features/doctor)).

У Windows це налаштування ігнорується, і `ccam doctor` про це каже. Там із `relay = true` перенести розмову до іншого облікового запису, як і раніше, можна через `/ccam:switch` і `/exit`.

## Що відбувається, коли ліміт вичерпано

1. Claude Code зупиняє хід на ліміті використання. Хук плагіна вибирає інший обліковий запис, де є запас, і завершує Claude Code.
2. ccam, що працює поруч із сеансом, показує сповіщення на робочому столі в терміналах, які це підтримують, наприклад `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam виводить перший рядок наведеного вище прикладу й виконує для цього сеансу `ccam next --continue` від імені вибраного облікового запису. Ця команда виводить два інші рядки й запускає Claude Code з параметрами, режимом дозволів, рівнем зусиль і агентом сеансу — так само, як ретранслятор.
4. Новий сеанс починається з наперед заданого повідомлення — єдиного, яке перенесення надсилає від вашого імені (перенесення після `/ccam:switch` не надсилає нічого):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Якщо ліміту досяг субагент, повідомлення інше, бо субагенти, робочі процеси й фонові команди зупинилися разом зі старим сеансом:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Якщо й новий обліковий запис досягне ліміту, там станеться те саме. Записи про ліміти не дають ланцюжку повернутися до облікового запису до його скидання, тож коли заповнено всі облікові записи, сеанс лишається на останньому.

Щоб зупинити перенесення, яке вже почалося, натисніть Ctrl+C, поки Claude Code закривається: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Коли ccam переносить сеанс

ccam переносить сеанс, лише коли виконано всі ці умови:

1. ccam запустив сеанс у терміналі без [`--no-auto-switch`](#keep-one-session-on-its-account) і працює поруч із ним. Так буває з інтерактивними сеансами, які ви запускаєте після ввімкнення `auto_switch`. Сеанс, запущений раніше або старішою версією ccam, отримує сповіщення, що закінчується так: ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` Сеанси без нагляду (запуски `-p` і фонові сеанси), `claude remote-control` і Claude Code, запущений без ccam, не переносяться ніколи.
2. В обліковому записі ввімкнено плагін ccam і працює Claude Code 2.1.214 або новіший.
3. Claude Code записав у розмову відхилений запит разом із часом скидання — для 5-годинного чи тижневого ліміту цього облікового запису або для його ліміту Opus, Sonnet чи Fable.
   - Коли модель Fable вичерпала свою тижневу квоту, Claude Code пише `You've hit your Fable limit` або `You're out of usage credits`, а відхилений запит називає тиждень Fable. Це і є ліміт Fable, і наступний обліковий запис мусить мати запас у власному тижні Fable.
   - Ліміт витрат, вичерпані кредити використання на будь-якому іншому запиті, зупинка, встановлена організацією, обмеження з боку сервера й обмеження частоти запитів для ключа API ніколи не переносять сеанс.
   - Ліміт субагента чи агента робочого процесу теж зараховується, навіть якщо основна розмова лише чекає на нього. Якщо це тижневий ліміт Opus, Sonnet чи Fable, сеанс переноситься, лише коли сама розмова працює на цій моделі.
4. ccam знає план облікового запису — з його `.claude.json` або з того, що записав `ccam login`. Якщо ні, сповіщення закінчується так: `ccam does not know personal's plan, so auto_switch leaves this session.`
5. Сеанс не під'єднано до Remote Control. В іншому обліковому записі він не під'єднався б знову до застосунку, з якого ви ним керуєте, тож лишається на місці, і сповіщення про це каже.
6. До скидання ліміту лишається більше 15 хвилин. Якщо чекати менше, ccam не втручається, і сеанс чекає на скидання в Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Після ліміту ви не вводили жодного запиту.
8. Інший обліковий запис має запас ([нижче](#which-account-it-moves-to)).

## До якого облікового запису переходить сеанс

ccam вибирає так само, як [`ccam next --auto`](/docs/account-selection#choosing-by-usage), з урахуванням `auto_max_usage`, `auto_strategy` і моделі розмови, але лише серед облікових записів того самого типу, що й той, який ви залишаєте: іншого місця в тій самій організації Team чи Enterprise або іншого особистого плану (Pro чи Max). `cross_org` і `--cross-org` тут не діють. Крім того, обліковий запис повинен мати вхід, який Claude Code може оновити, і план, відомий ccam, не мати ввімкнених кредитів використання, довіряти цій теці в Claude Code, а коли розмова йде від імені агента, — спільно використовувати цього агента. Повний перелік умов наведено на сторінці [Як ccam вибирає обліковий запис](/docs/account-selection#when-auto-switch-chooses).

Вікно із [записом про ліміт](/features/usage#the-limit-record) вважається заповненим, а обліковий запис, до якого за останні 2 хвилини перейшов інший сеанс, іде після решти.

## Коли нічого не переноситься

Якщо в жодного іншого облікового запису немає запасу, нічого не переноситься: Claude Code обробляє ліміт як зазвичай — чекає в сеансі або пропонує свої варіанти. Сповіщення каже, який обліковий запис звільниться першим, наприклад `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Для місць воно каже `None of your other accounts in Acme has room now`.

Якщо останні з наведених вище умов відсіюють усі облікові записи, де є запас, сповіщення називає обліковий запис і причину:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

Про те, що розмова йде від імені агента, хук дізнається з налаштування `agent` або з рядка з назвою агента, який Claude Code час від часу й наприкінці сеансу записує в розмову. Якщо поки що агента називає лише параметр `--agent` сеансу, а у вибраного облікового запису немає спільних агентів, `ccam next --continue` нічого не запускає й зберігає нотатку, а друге сповіщення на робочому столі каже: ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Повідомлення, яке ccam виводить у стандартний потік помилок, додає: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Як залишити один сеанс у його обліковому записі

Перенесення перезапускає Claude Code, а агенти й робочі процеси, що виконуються в цю мить, зупиняються. Для роботи, яка має лишитися в одному сеансі в одному обліковому записі, наприклад тривалого сканування безпеки, запустіть сеанс з `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Параметр ставиться перед назвою облікового запису, тож коротка команда на зразок `ccwork` прийняти його не може; натомість використайте `ccam --no-auto-switch work`. Він діє лише для цього сеансу: для решти `auto_switch` лишається увімкненим. Додати його до вже запущеного сеансу не можна: введіть `/exit`, а потім продовжте розмову другою командою.

На ліміті використання сеанс лишається там, де він є, і сповіщення про це каже: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Далі Claude Code обробляє ліміт сам; починаючи з версії 2.1.234 він чекає в сеансі й продовжує після скидання 5-годинного ліміту, хіба що сеанс під'єднано до Remote Control: тоді надішліть запит після скидання. ccam записує ліміт як зазвичай, тому до того часу автоматичний вибір пропускає цей обліковий запис.

Перенести розмову самостійно, як і раніше, можна через `/ccam:switch` або `ccam next --continue`. Після `/ccam:switch` ретранслятор запускає сеанс у новому обліковому записі теж із `--no-auto-switch`; `ccam next --continue` запускає його без цього параметра. `--no-auto-switch` і `--fallback` не працюють разом.

## Чого коштує перенесення

- Claude Code перезапускається, а це займає кілька секунд.
- Фонові оболонки, сервери розробки й агенти, які запустив Claude, зупиняються разом зі старим сеансом.
- Новий обліковий запис перечитує всю розмову під час першої відповіді, як і з [`ccam next --continue`](/features/next#continue), і ccam повідомляє, наскільки вона велика. [`--brief`](/features/next#brief) перенесення не застосовує ніколи.

## Чого auto_switch ніколи не робить

`auto_switch` ніколи не перемикає, доки Claude Code не повідомить про ліміт, ніколи не стежить за вашим використанням у фоні й ніколи не копіює, не оновлює і не передає дані входу.

## Умови Anthropic

Якщо ви працюєте на місці в плані Team чи Enterprise, `auto_switch` переносить вашу роботу на інше місце тієї самої організації. У довідковому центрі Anthropic сказано: «Each seat on a Team plan is assigned to one named individual, and only that person may use it» (кожне місце в плані Team закріплене за однією конкретною людиною, і користуватися ним може лише вона) та «Users can't route their work through another user's account to use that user's remaining usage» (користувачі не можуть спрямовувати свою роботу через обліковий запис іншого користувача, щоб витратити його залишок використання) ([плани Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); те саме стосується [планів Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

Щодо особистих планів (Pro, Max) умови Anthropic не кажуть, чи можуть ваші власні облікові записи автоматично підміняти один одного, коли вичерпано ліміт. [Умови для споживачів](https://www.anthropic.com/legal/consumer-terms) (Consumer Terms) забороняють доступ до Сервісів «through automated or non-human means, whether through a bot, script, or otherwise» (автоматизованими засобами або без участі людини — через бота, скрипт чи в інший спосіб), якщо Anthropic прямо цього не дозволяє, а перенесення надсилає від вашого імені одне з наведених вище наперед заданих повідомлень. [Політика використання](https://www.anthropic.com/legal/aup) (Usage Policy), чинна з 12 листопада 2026 року, серед заборонених дій називає «Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products» (навмисно обходити можливості, обмеження чи запобіжники, встановлені в наших продуктах, або втручатися в їхню роботу).

ccam не стверджує, що `auto_switch` відповідає цим умовам. Вмикати його чи ні — вирішувати вам, і ризик теж ваш: Anthropic може призупинити обліковий запис або доступ організації Team чи Enterprise, якщо вважатиме, що умови порушено.

## Пов'язані сторінки

- [Продовження роботи після ліміту](/features/next)
- [Як ccam вибирає обліковий запис](/docs/account-selection)
- [Використання всіх облікових записів](/features/usage)
- [Перевірка та виправлення](/features/doctor)
