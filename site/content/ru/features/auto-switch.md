---
title: "Автоматическое переключение"
description: "С включённым auto_switch ccam переносит сессию Claude Code, остановленную на лимите использования, в другой ваш аккаунт с запасом и продолжает там разговор."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

С `auto_switch = true` (Linux и macOS) ccam сам переносит сессию в другой аккаунт, когда Claude Code останавливает её на лимите использования, и разговор продолжается там без единой команды с вашей стороны. По умолчанию эта функция выключена и пока экспериментальная, а включив её, вы можете нарушить условия своего тарифа ([ниже](#anthropic-s-terms)). Без неё вы переключаетесь сами — командой `ccam next --continue` или `/ccam:switch` ([Продолжение работы при лимите](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Места в тарифах Team и Enterprise.** На местах Team и Enterprise `auto_switch` переносит вашу работу на другое место той же организации, а это может нарушать условия Anthropic. Прежде чем на это полагаться, прочитайте [FAQ](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) и уточните вопрос у своей организации и у Anthropic.

## Как включить

1. Включите [плагин ccam](/docs/install#claude-code-plugin) во всех аккаунтах и используйте Claude Code 2.1.214 или новее: начиная с этой версии Claude Code передаёт хуку плагина идентификатор своего процесса (`CLAUDE_PID`).
2. На [панели](/features/dashboard) откройте вкладку Settings, выберите `auto_switch`, нажмите `Enter` и подтвердите; либо добавьте настройку сами в начало `config.toml`, над первым `[[group]]`, `[[profile]]` или `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Запускайте новые сессии через ccam: командой `ccam <name>`, короткой командой или с панели. `auto_switch` включает [режим relay](/features/next#relay), поэтому ccam не заменяет себя на Claude Code, а продолжает работать рядом с каждой интерактивной сессией. Цена этого — один ожидающий процесс ccam на сессию.
4. Выполните `ccam doctor`. Пока `auto_switch` включён, эта команда предупреждает об аккаунтах без плагина ccam и о версиях Claude Code старше 2.1.214, а для мест напоминает правило Anthropic о местах ([проверки](/features/doctor)).

В Windows эта настройка игнорируется, и `ccam doctor` об этом сообщает. Там с `relay = true` перенести разговор в другой аккаунт по-прежнему можно через `/ccam:switch` и `/exit`.

## Что происходит на лимите

1. Claude Code останавливает ответ на лимите использования. Хук плагина выбирает другой аккаунт с запасом и завершает Claude Code.
2. ccam, работающий рядом с сессией, показывает уведомление на рабочем столе (если терминал это умеет), например `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. ccam выводит первую строку из примера выше и выполняет для этой сессии `ccam next --continue` от имени выбранного аккаунта. Эта команда выводит две остальные строки и запускает Claude Code с параметрами сессии, режимом разрешений, уровнем усилий и агентом — так же, как в режиме relay.
4. Новая сессия начинается с фиксированного сообщения. Это единственное сообщение, которое перенос отправляет от вашего имени (перенос после `/ccam:switch` не отправляет ничего):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Если в лимит упёрся субагент, вместо него отправляется такое сообщение, потому что субагенты, workflow и фоновые команды остановились вместе со старой сессией:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Если и новый аккаунт упрётся в лимит, там повторится то же самое. Записи о лимитах не дают цепочке вернуться к аккаунту раньше его сброса, поэтому, когда заполнены все аккаунты, сессия остаётся на последнем.

Чтобы остановить уже начатый перенос, нажмите Ctrl+C, пока Claude Code закрывается: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Когда ccam переносит сессию

ccam переносит сессию, только если выполнены все эти условия:

1. ccam запустил сессию в терминале без [`--no-auto-switch`](#keep-one-session-on-its-account) и продолжает работать рядом с ней. Это верно для интерактивных сессий, запущенных после включения `auto_switch`. Сессия, запущенная раньше или под более старым ccam, получает уведомление, которое заканчивается словами ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` Сессии без участия пользователя (запуски с `-p` и фоновые сессии), `claude remote-control` и Claude Code, запущенный без ccam, не переносятся никогда.
2. У аккаунта включён плагин ccam, и в нём работает Claude Code 2.1.214 или новее.
3. Claude Code записал в разговор отклонённый запрос со временем сброса — для 5-часового или недельного лимита этого аккаунта либо для его лимита Opus, Sonnet или Fable.
   - Когда модель Fable исчерпала недельную квоту, Claude Code пишет `You've hit your Fable limit` или `You're out of usage credits`, а в отклонённом запросе указано недельное окно Fable. Это и есть лимит Fable, и у следующего аккаунта должен быть запас в его собственном недельном окне Fable.
   - Лимит расходов, исчерпанные кредиты использования при любом другом запросе, остановка, заданная организацией, ограничение со стороны сервера и ограничение частоты запросов для ключа API сессию никогда не переносят.
   - Лимит субагента или агента из workflow тоже учитывается, даже если основной разговор в это время только ждёт его. Если это недельный лимит Opus, Sonnet или Fable, сессия переносится, только когда на этой модели работает сам разговор.
4. ccam знает тариф аккаунта — из его `.claude.json` или из того, что записал `ccam login`. Если не знает, уведомление заканчивается словами `ccam does not know personal's plan, so auto_switch leaves this session.`
5. Сессия не подключена к Remote Control. Под другим аккаунтом она не подключилась бы заново к приложению, из которого вы ею управляете, поэтому остаётся на месте, и уведомление об этом сообщает.
6. До сброса лимита больше 15 минут. Если ждать меньше, ccam не вмешивается и оставляет сессию самому Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. После лимита вы не вводили новый запрос.
8. У другого аккаунта есть запас ([ниже](#which-account-it-moves-to)).

## В какой аккаунт переносится сессия

ccam выбирает так же, как [`ccam next --auto`](/docs/account-selection#choosing-by-usage), с учётом `auto_max_usage`, `auto_strategy` и модели разговора, но только среди аккаунтов того же вида, что и покидаемый: другое место той же организации Team или Enterprise или другой личный тариф (Pro или Max). `cross_org` и `--cross-org` здесь не действуют. Кроме того, у аккаунта должны быть вход, который Claude Code может обновить, и известный ccam тариф, а кредиты использования — выключены. Эта папка должна быть для него доверенной в Claude Code, а если разговор идёт от имени агента, этот агент должен быть у аккаунтов общим. Все условия перечислены на странице [«Как ccam выбирает аккаунт»](/docs/account-selection#when-auto-switch-chooses).

Окно с [записью о лимите](/features/usage#the-limit-record) считается заполненным, а аккаунт, в который другая сессия перешла за последние 2 минуты, идёт после остальных.

## Когда ничего не переносится

Если ни у одного другого аккаунта нет запаса, ничего не переносится: Claude Code обрабатывает лимит как обычно — ждёт в сессии или предлагает свои варианты. Уведомление сообщает, какой аккаунт освободится первым, например `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Для мест в нём будет `None of your other accounts in Acme has room now`.

Если из-за последних условий из предыдущего раздела не подходит ни один аккаунт с запасом, уведомление называет аккаунт и причину:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

О том, что разговор идёт от имени агента, хук узнаёт из настройки `agent` или из строки с именем агента, которую Claude Code время от времени, а также при завершении сессии записывает в разговор. Если пока агента называет только параметр `--agent` сессии, а у выбранного аккаунта агенты не общие, `ccam next --continue` ничего не запускает и сохраняет заметку, а второе уведомление на рабочем столе сообщает: ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` Сообщение об ошибке в стандартном потоке ошибок добавляет: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``.

## Как оставить одну сессию на её аккаунте

Перенос перезапускает Claude Code, и агенты и workflow, работающие в этот момент, останавливаются. Для работы, которая должна остаться в одной сессии на одном аккаунте, например долгого сканирования безопасности, запустите сессию с `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

Параметр ставится перед именем аккаунта, поэтому короткая команда вроде `ccwork` принять его не может; используйте вместо неё `ccam --no-auto-switch work`. Он действует только на эту сессию: для остальных `auto_switch` остаётся включённым. Добавить его к уже запущенной сессии нельзя: введите `/exit`, а затем продолжите разговор второй командой.

На лимите использования сессия остаётся там, где она есть, и уведомление об этом сообщает: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` Дальше Claude Code обрабатывает лимит сам; начиная с версии 2.1.234 он ждёт в сессии и продолжает после сброса 5-часового лимита, если только сессия не подключена к Remote Control: тогда после сброса отправьте запрос. ccam записывает лимит как обычно, поэтому до тех пор автоматический выбор пропускает этот аккаунт.

Перенести разговор самому по-прежнему можно через `/ccam:switch` или `ccam next --continue`. После `/ccam:switch` relay тоже запускает сессию в новом аккаунте с `--no-auto-switch`; `ccam next --continue` запускает её без него. `--no-auto-switch` и `--fallback` вместе не работают.

## Чем приходится платить за перенос

- Claude Code перезапускается, а это занимает несколько секунд.
- Фоновые оболочки, серверы разработки и агенты, которые запустил Claude, останавливаются вместе со старой сессией.
- Новый аккаунт перечитывает весь разговор при первом ответе, как и при [`ccam next --continue`](/features/next#continue), и ccam сообщает размер разговора. Перенос никогда не использует [`--brief`](/features/next#brief).

## Чего эта функция никогда не делает

`auto_switch` никогда не переключает аккаунт раньше, чем Claude Code сообщит о лимите, не следит за вашим использованием в фоне и никогда не копирует, не обновляет и не передаёт данные входа.

## Условия Anthropic

На местах Team и Enterprise `auto_switch` переносит вашу работу на другое место той же организации. В справочном центре Anthropic ([тарифы Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); то же сказано для [тарифов Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)) сказано: «Each seat on a Team plan is assigned to one named individual, and only that person may use it» (каждое место в тарифе Team закреплено за одним конкретным человеком, и пользоваться им может только он) и «Users can't route their work through another user's account to use that user's remaining usage» (пользователи не могут направлять свою работу через аккаунт другого пользователя, чтобы расходовать его оставшийся лимит).

Для личных тарифов (Pro, Max) условия Anthropic ничего не говорят о том, могут ли ваши собственные аккаунты автоматически подменять друг друга на лимите. [Consumer Terms](https://www.anthropic.com/legal/consumer-terms) запрещают доступ к сервисам «through automated or non-human means, whether through a bot, script, or otherwise» (автоматизированными или иными нечеловеческими средствами, будь то бот, скрипт или что-то ещё), если Anthropic явно этого не разрешила, а перенос отправляет от вашего имени одно из фиксированных сообщений, приведённых выше. [Usage Policy](https://www.anthropic.com/legal/aup), действующая с 12 ноября 2026 года, относит к запрещённому «Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products» (намеренно обходить возможности, ограничения или защитные механизмы, встроенные в продукты Anthropic, или вмешиваться в их работу).

ccam не утверждает, что `auto_switch` соответствует этим условиям. Включать ли его — решать вам, и риск тоже ваш: если Anthropic сочтёт, что условия нарушены, она может приостановить работу аккаунта или доступ организации Team или Enterprise.

## См. также

- [Продолжение работы при лимите](/features/next)
- [Как ccam выбирает аккаунт](/docs/account-selection)
- [Использование всех аккаунтов](/features/usage)
- [Проверка и исправление](/features/doctor)
