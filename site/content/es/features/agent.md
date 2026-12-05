---
title: "Subagentes en otras cuentas"
description: "ccam agent ejecuta parte de una tarea de Claude Code con otra cuenta y devuelve la respuesta de Claude: así, una tarea larga aprovecha el uso de varias cuentas."
updated: 2026-12-05
order: 6
translation: machine
sourceHash: "94f5f6eb73bb"
---

Los subagentes del propio Claude Code se ejecutan con la cuenta de la sesión que los inicia, por lo que consumen el uso de esa cuenta. `ccam agent "<task>"` ejecuta una tarea con `claude -p` en la misma carpeta, pero con otra de tus cuentas, e imprime la última respuesta de Claude. Si lo llamas desde una sesión de Claude Code, funciona como un subagente que consume el uso de otra cuenta, así que una tarea larga puede seguir adelante cuando la cuenta de la sesión ya se habría quedado sin uso.

## Uso

Claude Code lo ejecuta con su herramienta Bash. Con el [plugin de ccam](/docs/install#claude-code-plugin) instalado, pídelo con tus propias palabras, por ejemplo "usa mis otras cuentas para las partes de esta tarea", o escríbelo en tu CLAUDE.md. El skill del plugin le indica a Claude Code que inicie cada agente en segundo plano, que escriba una tarea que se entienda por sí sola y que dé a los agentes que editan archivos su propia parte o su propio worktree de git.

### Darle una tarea a un agente

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

`ccam agent "<task>"` ejecuta la tarea con `claude -p` en esta carpeta, pero con otra cuenta, y espera a que termine. Las palabras que van después de las opciones se unen en una sola tarea; si no hay ninguna, ccam lee la tarea de la entrada estándar, como en la segunda línea. La última respuesta de Claude va a la salida estándar, y las líneas que empiezan por `ccam:` van a la salida de error estándar e indican la cuenta y la sesión:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

`--json` imprime en su lugar `{account, session_id, result, is_error, accounts}`, donde `accounts` enumera todas las cuentas con las que se ejecutó la tarea.

Códigos de salida: el del propio claude (`0` cuando el agente terminó), `75` (`EX_TEMPFAIL`) cuando ninguna cuenta aparte de la que lo llama tiene margen, y `1` para otros errores, como un agente que intenta iniciar otro.

**Asientos de Team y Enterprise.** `ccam agent` elige la cuenta por sí mismo. Dentro de una misma organización de Claude Team o Enterprise, ejecuta la tarea en otro asiento, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en esta función.

### Elegir el modelo

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

`--model` fija el modelo con el que se ejecuta el agente, y entonces la ventana semanal de ese modelo también cuenta al elegir la cuenta. Sin esta opción, el agente usa el modelo predeterminado de la cuenta. Si la tarea empieza por `-`, ponla después de `--` para que ccam no la lea como una opción.

### Tareas de seguimiento

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

`--resume <id>` continúa la conversación de un agente anterior con una tarea de seguimiento. El id es la sesión que aparece en la primera y en la última línea `ccam:` del agente. ccam ejecuta la tarea de seguimiento en la carpeta en la que se ejecutó el agente, con la misma cuenta si todavía tiene margen y, si no, con otra ([Cómo funciona](#how-it-works), paso 5).

### Cambiar qué cuenta lo ejecuta

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

`ccam agent` elige la cuenta igual que [`ccam pick`](/features/pick) y admite las mismas opciones:

- `--max-usage <1-100>`: las cuentas por debajo de este uso van primero. Sin esta opción, se usa `auto_max_usage` y, si no está definido, 100.
- `--strategy headroom|expiring|balance`: la [regla de elección](/docs/account-selection#choosing-by-usage). Sin esta opción, se usa `auto_strategy` y, si no está definido, `headroom`.
- `--cross-org`: se ejecuta también con cuentas de otras organizaciones. Sin esta opción, decide `cross_org`, que está desactivado salvo que lo actives.
- `--wait[=<duration>]`: si ninguna cuenta tiene margen, espera a que se restablezca la primera en lugar de salir con el código 75, como máximo 5 horas o el tiempo que indiques después de `=`, como en la segunda línea.

### Vista previa de la elección

```sh
ccam --dry-run agent "…"
```

`--dry-run` imprime la cuenta que elegiría ccam y el comando que ejecutaría, sin ejecutarlo.

### Ejecutar un plan completo en otras cuentas

El skill `/ccam:agent-driven-development` del plugin de ccam ejecuta un plan de implementación como lo hace el desarrollo con subagentes de superpowers, con un implementador por tarea, una revisión después de cada tarea y una revisión general al final, pero inicia cada uno de ellos con `ccam agent`, de modo que el uso del plan se reparte entre tus otras cuentas en lugar de recaer en la de la sesión. Para corregir lo que encuentra una revisión, retoma el mismo agente con `--resume`, así que el agente conserva su conversación. Cuando ninguna cuenta tiene margen (código de salida 75), hace ese trabajo con el subagente de la propia sesión. Instala el plugin como se describe en [Plugin de Claude Code](/docs/install#claude-code-plugin) o, si ya lo tienes, ejecuta `/plugin update`.

### Seguir a los agentes

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

`ccam agent --list` muestra los agentes de las últimas 24 horas, y los que siguen en ejecución sin importar cuándo empezaron, del más reciente al más antiguo: la cuenta, el estado, cuándo empezó y su tarea, que es la primera línea de la tarea que diste, recortada a 80 caracteres.

```console
$ ccam agent --list
Account  State    Started  Task
work     running  3m ago   Task 4: add the --list flag to ccam agent
work     running  8m ago   Review task 3: spec compliance and code quality
side     moved    12m ago  Review task 3: spec compliance and code quality → work
side     done     42m ago  Task 3: record the title and the caller session
work     failed   1h ago   Task 2: print the agent state in a table
```

Los estados son:

- `running`: el agente está trabajando.
- `waiting`: su cuenta llegó al límite de uso y ninguna otra tiene margen, así que espera a que una se restablezca (`--wait`).
- `done`: terminó.
- `failed`: terminó con un error, o no quedó ninguna cuenta con la que seguir.
- `moved`: su cuenta llegó al límite de uso y la conversación siguió con otra cuenta. La columna de la tarea termina en `→ <account>`, y la ejecución que continúa es una fila aparte, como la segunda fila de `work` de arriba.
- `stopped`: se interrumpió la ejecución, o se terminó su `ccam agent`.

`--session <id>` limita la lista a los agentes que inició esa sesión de Claude Code, sin importar cuándo, y se puede repetir; `$CLAUDE_CODE_SESSION_ID` es el id de la sesión que ejecuta el comando. Imprime `No agents for this session.` cuando no hay ninguno y, sin `--session`, `No agents in the last 24 hours.` `--json` imprime una lista de objetos (`[]` cuando no hay ninguno) con las claves `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `started_at` y `ended_at` (vacía mientras el agente se ejecuta o espera, o cuando se terminó el proceso). `follows` es el id de sesión de la ejecución que esta continúa: aquella de la que se continuó al llegar a un límite de uso, o la que nombró `--resume`; está vacío en una primera ejecución:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Dentro de Claude Code, el plugin `ccam-agents` muestra esta lista para la sesión en un panel junto a la conversación, como un árbol con los subagentes del propio Claude Code y con cada ejecución que continúa otra debajo de ella, y el número de agentes en ejecución en la línea de estado; consulta [Panel de agentes](/docs/install#agents-pane).

## Cómo funciona

1. **La cuenta que lo llama queda fuera.** La cuenta desde la que se llama a `ccam agent` (la de la sesión que inició ccam o, si no, la de la carpeta que indica `CLAUDE_CONFIG_DIR` o, en último caso, la que inicia esta carpeta) nunca ejecuta el agente, ni tampoco otra carpeta con la sesión iniciada en la misma cuenta de Claude, que comparte sus límites. El agente se queda en la [organización](/docs/account-selection#staying-in-one-organization) de la cuenta que lo llama, salvo que `--cross-org` diga lo contrario.
2. **Elige como `ccam pick`.** El uso se consulta igual que en [`ccam pick`](/features/pick), y los agentes que se inician con menos de 2 minutos de diferencia reciben cuentas distintas mientras haya suficientes con margen.
3. **Se ejecuta con los permisos de la sesión, nunca con más.** Como en `claude -p` no hay nadie que pueda autorizar una herramienta, el agente recibe el modo de permisos y el nivel de esfuerzo de la sesión que lo llamó. Si lo ejecutas desde una terminal, rigen el modo predeterminado de Claude Code y las reglas de permisos de tu configuración. `ccam agent` no tiene ninguna opción que conceda más permisos.
4. **Al llegar a un límite de uso, la conversación sigue en otra cuenta.** Cuando la cuenta del agente llega a su límite, ccam registra el límite como lo haría el [hook del plugin](/features/usage#the-limit-record) y continúa la misma conversación con la cuenta que tiene más margen: Claude Code la copia allí (`--resume <file> --fork-session`), con el primer mensaje "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Cada cuenta se prueba una sola vez.
5. **Cada conversación de agente queda registrada** en `~/.local/state/ccam/agent/<session id>.json` (durante 30 días): la cuenta, la carpeta, el título de la tarea, la cuenta y la sesión de Claude Code que lo llamó, su estado, la sesión que continúa (`follows`, cuando sigue desde otra ejecución) y cuándo empezó y terminó. Mientras el agente se ejecuta, su `ccam agent` mantiene un archivo de bloqueo, `<session id>.lock`, junto al registro; así distingue `--list` a un agente en ejecución de uno cuyo proceso se terminó, y no lee la salida del agente. `--resume <id>` continúa la conversación en su carpeta, con la cuenta que la ejecutó si todavía tiene margen y, si no, con otra. [`ccam next --continue`](/features/next) deja fuera las conversaciones de agentes, así que sigue retomando las tuyas.

## Seguridad y casos límite

- Un agente no puede iniciar sus propios agentes: ccam lo marca con `CCAM_AGENT=1`, y `ccam agent` se niega a ejecutarse dentro de él.
- Si detienes `ccam agent` (con Ctrl+C, con una señal o porque Claude Code interrumpe el comando), el agente también se detiene.
- El agente no ve la conversación desde la que se le llamó, solo su tarea.
- Los agentes que editan los mismos archivos a la vez sobrescriben el trabajo de los demás. Da a cada uno su propia parte de la tarea o su propio worktree de git.
- Cuando la sesión que los llamó pasa a otra cuenta ([`auto_switch`](/features/auto-switch)), los agentes que inició se detienen con ella. Sus conversaciones se conservan: `--resume <id>` las continúa.
- `agent` es un nombre de comando, así que ninguna cuenta nueva puede llamarse `agent`; una que ya exista se sigue iniciando con `ccam run agent`.

## Páginas relacionadas

- [Cómo elige ccam una cuenta](/docs/account-selection)
- [Elegir una cuenta para scripts](/features/pick)
- [Continuar al llegar al límite](/features/next)
- [Sesiones en segundo plano de todas las cuentas](/features/agents)
