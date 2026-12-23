---
title: "Cambiar de cuenta"
description: "Inicia Claude Code con cualquier cuenta mediante ccam <name>, su número, un atajo como ccwork o el panel. Los argumentos llegan a claude sin cambios."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Para cambiar de cuenta, inicia Claude Code con la cuenta que quieras: `ccam work`, `ccam 2`, un atajo como `ccwork` o el panel. Todo lo que va después del nombre llega a `claude` sin cambios, así que puedes usar ccam en cualquier sitio donde escribirías `claude`: en una terminal, en un script o con la entrada por una tubería. Una sesión se queda en su cuenta hasta que termina; para llevar una conversación a otra cuenta, consulta [Continuar al llegar al límite](/features/next).

## Uso

### Iniciar una cuenta

```sh
ccam work
ccam 2
ccam run work
```

`ccam work` inicia Claude Code con la cuenta `work`, y `ccam 2`, con la cuenta que tiene el número 2 en `ccam list`. `ccam run work` es la forma larga de `ccam work`; `ccam run` sin nombre inicia la cuenta de la carpeta o la predeterminada ([más abajo](#without-an-account-name)). Los nombres de cuenta no pueden coincidir con nombres de comandos de ccam como `add`, `list`, `run` o `usage`, así que `ccam <word>` nunca es ambiguo.

### Pasar argumentos a Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

ccam no lee los argumentos que van después del nombre de la cuenta. Se los pasa a `claude` en el mismo orden, así que `ccam work --resume` ejecuta `claude --resume` con la cuenta `work`, y `ccam work --help` muestra la ayuda de Claude Code. Un `--` después del nombre es opcional. La entrada estándar, el código de salida y las señales se comportan igual que con `claude`, de modo que puedes pasarle la entrada por una tubería y ejecutarlo desde scripts.

ccam solo lee sus propias opciones antes del nombre de la cuenta: `--dry-run` y `--fallback` (más abajo), `--no-auto-switch`, que [mantiene la sesión en su cuenta](/features/auto-switch#keep-one-session-on-its-account) cuando `auto_switch` está activado, `-v` o `--version` como primer argumento, que imprime `ccam <version>`, y `-h` o `--help`, que muestra la ayuda de ccam si escribes `ccam --help` o `ccam run --help`. Después del nombre, todos los argumentos son de Claude Code, incluidos `--dry-run` y `--help`.

### Atajos

Un atajo es un comando propio para una sola cuenta, como `ccwork` para `work`. `ccam add` te ofrece crear uno, y `ccam shortcut` te permite agregarlo más adelante:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

A partir de ahí, `ccwork --resume` hace lo mismo que `ccam work --resume`. En [Atajos](/features/shortcuts) se explica cómo renombrarlos, quitarlos y usarlos en Windows.

### El panel

`ccam` sin argumentos abre el [panel](/features/dashboard) cuando la entrada y la salida estándar son una terminal; si no, imprime `ccam list`. Ve a una cuenta (con las flechas o escribiendo su número) y pulsa `Enter` para iniciarla; `n` inicia la cuenta con más margen y `o` ofrece `--continue`, `--resume` u otros argumentos. El panel se cierra antes de que arranque Claude Code, y así la terminal se restaura primero.

### Sin nombre de cuenta

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Si el primer argumento empieza por `-` y no es una de las opciones propias de ccam, ccam elige la cuenta por ti y le pasa todos los argumentos a Claude Code. Usa la cuenta asignada a la carpeta actual con [`ccam folder`](/features/folder) o, si no hay ninguna, la cuenta predeterminada: la que elegiste con `ccam use` o, si no elegiste ninguna, la que tiene el número más bajo ([detalles](/docs/account-selection#starting-without-an-account-name)).

`ccam use work` convierte `work` en la cuenta predeterminada. `ccam folder work ~/code/company` asigna `work` a esa carpeta y a todas sus subcarpetas, sea cual sea la predeterminada.

### Vista previa de un inicio

```sh
ccam --dry-run work -p "fix the tests"
```

`--dry-run` imprime el comando que ejecutaría ccam y sale sin iniciar Claude Code. Funciona en las formas `ccam --dry-run work`, `ccam run --dry-run work` y `ccam --dry-run` (para la cuenta de la carpeta o la predeterminada), y `--dry-run` y `--fallback` pueden ir en cualquier orden.

La ejecución de prueba imprime una sola línea que podrías pegar en un shell, o en PowerShell en Windows. Empieza con lo que el inicio cambia en el entorno: siempre `CLAUDE_CONFIG_DIR` y `CCAM_PROFILE`, `env -u <name>` para cada variable que descarta (como un `CCAM_RELAY` heredado) y, en una [cuenta con clave de API](/features/api), su endpoint, su modelo y de dónde sale la clave (`ANTHROPIC_API_KEY="$WORK_KEY"`), nunca la clave en sí:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

La línea de PowerShell restaura las variables al terminar, como hace `VAR=x cmd` en un shell, y le pasa a Claude Code su línea de comandos mediante `Start-Process`, de modo que Windows PowerShell 5.1 y PowerShell 7 la ejecutan igual. Si un inicio asigna un valor vacío a una variable, una línea `#` debajo avisa de que las versiones de PowerShell anteriores a la 7.5 eliminan esa variable en lugar de vaciarla. Para un `claude.cmd` instalado con npm, la línea ejecuta el comando de `cmd.exe` que usaría el inicio ([más abajo](#safety-and-edge-cases)), y un argumento que el inicio rechazaría en ese caso también hace fallar la ejecución de prueba.

### Volver a ejecutar al llegar al límite

```sh
ccam --fallback work -p "fix the tests"
```

`--fallback` es para las ejecuciones con `-p` y `--print`. Cuando la cuenta llega a su límite de uso, ccam vuelve a ejecutar el mismo comando con la cuenta que tenga más margen entre las que tienen la sesión iniciada, y solo transmite la salida de la ejecución que terminó ([cómo decide](/features/next#run-again-at-the-limit)). Sin `-p`, ccam se detiene y te remite a `ccam next --auto --continue`.

## Cómo funciona

Un inicio agrega unos 4 ms antes de que arranque Claude Code. ccam lee `~/.config/ccam/config.toml`, busca la cuenta, comprueba los enlaces entre la carpeta de la cuenta y sus grupos, agrega los servidores MCP del grupo, registra la sesión y se reemplaza a sí mismo por `claude`, con `CLAUDE_CONFIG_DIR` apuntando a la carpeta de la cuenta y `CCAM_PROFILE` con su nombre. No queda nada de ccam en ejecución, salvo que actives `relay` o [`auto_switch`](/features/auto-switch). En [Cómo funciona ccam](/docs/how-it-works#starting-claude-code) se describe cada paso.

### Remote Control

`ccam work rc` (o `ccam work remote-control`) inicia el Remote Control de Claude Code con la cuenta `work`. Las sesiones de Remote Control solo leen los servidores MCP del `.claude.json` de la cuenta, así que, si la cuenta comparte servidores MCP, ccam ofrece copiarlos ahí primero ([Usar Remote Control con ccam](/guides/remote-control)).

## Seguridad y casos límite

- Si en el shell está definida la variable `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` o `ANTHROPIC_AUTH_TOKEN`, Claude Code puede usar esa clave o ese token en lugar del inicio de sesión de la cuenta, así que ccam te avisa en la salida de error estándar antes de arrancar (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). Solo lee las variables; una [cuenta con clave de API](/features/api), en cambio, las borra.
- Un nombre o un número desconocido detiene el inicio con `no account "<name>"` y te remite a `ccam list`. Si no hay ninguna cuenta, ccam te pide que agregues una con `ccam add <name>`.
- Si una ruta compartida se ha convertido en un archivo normal o apunta a un lugar equivocado, ccam se detiene con `stopped because of share link problems:`, enumera los problemas y te pide que ejecutes `ccam doctor --fix`. Durante el inicio no mueve datos.
- Si en la misma carpeta se está ejecutando otra sesión de Claude Code que comparte el historial de conversaciones con esta cuenta (del mismo grupo), ccam avisa de que el historial se puede mezclar y pregunta `Run anyway? [y/N]`. La carpeta se compara con los enlaces simbólicos resueltos. Sin terminal (una entrada estándar desde `/dev/null` cuenta como si no la hubiera), o desde un trabajo en segundo plano, muestra el aviso y continúa. Una ejecución `-p` nueva inicia su propia conversación y no recibe ningún aviso; `--version`, `--help` y los subcomandos que no abren ninguna conversación, como `mcp`, `auth` o `plugin`, no se comprueban.
- `--dry-run` omite la sincronización de MCP, el aviso de servidores nuevos, la nota de `mcp list`, la comprobación del historial, el marcador de sesión, el título y la hora del último uso, y no hace exec. Sí comprueba los enlaces compartidos, y crea un enlace que falte igual que un inicio normal.
- Si `work` ya está en ejecución, `ccam work rc` no toca `.claude.json`, te lo indica e inicia Remote Control sin los servidores del grupo; vuelve a ejecutarlo cuando termine la sesión para copiarlos. Con `--dry-run` imprime el mensaje, pero no pregunta ni copia nada.
- Con `mcp_strategy = "sync"`, si falla la sincronización se imprime `ccam: MCP sync failed (launching anyway): …` y Claude Code arranca con los servidores que ya tenía.
- En Windows, un `claude.cmd` instalado con npm se ejecuta en `cmd.exe` con la ruta completa y cada argumento entre comillas, para que `cmd.exe` no interprete ninguno como su propia sintaxis (`&`, `%PATH%`). Un argumento con un salto de línea no se puede pasar así y se rechaza, con la recomendación de instalar la versión nativa de Claude Code.

## Páginas relacionadas

- [Atajos](/features/shortcuts)
- [Cuentas por carpeta](/features/folder)
- [El panel](/features/dashboard)
- [Cómo funciona ccam](/docs/how-it-works)
- [Usar Remote Control con ccam](/guides/remote-control)
- [Referencia de comandos](/docs/commands)
