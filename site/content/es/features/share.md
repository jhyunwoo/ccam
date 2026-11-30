---
title: "Compartir entre cuentas"
description: "Los grupos de ccam comparten servidores MCP, settings.json, CLAUDE.md, extensiones e historial entre cuentas de Claude Code, sin mezclar los inicios de sesión."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Cada cuenta conserva su propio inicio de sesión. Todo lo demás se puede compartir mediante **grupos**: un grupo indica qué elementos comparte y qué cuentas lo forman, y ccam enlaza los archivos de esas cuentas con una sola carpeta, `~/.local/share/ccam/groups/<group>/`, así que un cambio hecho en una cuenta aparece en todas.

## Qué se puede compartir

| Elemento | Qué se comparte |
| --- | --- |
| `mcp` | Los servidores MCP: el `mcp.json` del grupo, que se le pasa a Claude Code al arrancar ([Servidores MCP compartidos](/features/mcp)) |
| `settings` | `settings.json`: permisos, hooks, modelo, línea de estado |
| `memory` | el `CLAUDE.md` global |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | el historial de conversaciones: `projects/` y `history.jsonl`, para que otra cuenta pueda continuar una conversación |

Tu primera cuenta crea el grupo `default`, que lo comparte todo excepto el historial de conversaciones, y las cuentas que agregues después se unen a él salvo que indiques otra cosa. Si ninguno de los grupos de una cuenta comparte un elemento, ese elemento se queda en la carpeta propia de la cuenta.

Los archivos de inicio de sesión, `.credentials.json` y `.claude.json`, nunca se comparten. ccam solo enlaza rutas de una lista fija, y estos dos no están en ella.

## Grupos

El cambio más habitual es continuar en una cuenta las conversaciones de otra. Para eso, agrega el historial al grupo:

```sh
ccam group set default --add history
```

A partir de ahí, todas las cuentas de `default` comparten un mismo historial de conversaciones. Una cuenta puede estar en varios grupos, pero cada elemento le llega de un solo grupo. Para compartir el historial entre `work` y `side`, pero no con tus otras cuentas, deja el historial fuera de `default` y crea un grupo aparte para las dos. En `config.toml`, esa configuración queda así:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

`ccam share work` muestra lo que comparte una cuenta y a través de qué grupo. En la pestaña **Groups** del [panel](/features/dashboard) puedes hacer los mismos cambios; pulsa `s` sobre una cuenta para elegir sus grupos.

## Uso

Las cuentas se indican por nombre o por número, y los elementos, como una lista separada por comas de `mcp`, `settings`, `memory`, `extensions` y `history`. Al agregar una cuenta, eliges sus grupos con `ccam add --group <group>` (que se puede repetir) o con `--no-group` ([Agregar cuentas](/features/accounts)).

### Ver los grupos

```sh
ccam group
ccam group show default
ccam share work
```

`ccam group` (o `ccam group list`) lista los grupos, lo que comparte cada uno y sus cuentas. `ccam group show default` muestra además la carpeta del grupo y sus servidores MCP. `ccam share work` lo mira desde el otro lado: lo que comparte una cuenta y a través de qué grupo.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Crear un grupo

```sh
ccam group add team --items history --members work,side
```

`ccam group add` crea un grupo que comparte los elementos que indicas con `--items` entre las cuentas que indicas con `--members`. Puedes omitir `--members` y agregar las cuentas más tarde con `ccam group join`. Las copias de esos elementos que tiene cada cuenta pasan a la carpeta del grupo: la primera copia la llena y las demás se combinan con ella, y cada archivo que difiere se guarda en la copia de seguridad de la cuenta ([Cuando una cuenta empieza a compartir](#when-an-account-starts-sharing)). `--from <account>` elige qué copia entra primero; sin esta opción, va primero la de la cuenta predeterminada y después las demás, por número.

### Cambiar lo que comparte un grupo

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

`--add` hace que todas las cuentas del grupo empiecen a compartir los elementos, y `--remove`, que dejen de hacerlo; puedes usar las dos opciones a la vez. `--items`, en cambio, fija la lista completa y no se puede combinar con ellas. Una cuenta que deja de compartir un elemento conserva una copia del contenido del grupo, y con `--fresh` empieza sin él (una carpeta importada conserva la copia de todos modos). `--from` funciona igual que en `ccam group add`.

### Agregar y sacar cuentas

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

`ccam group join team personal` agrega `personal` a `team`, con lo que empieza a compartir los elementos del grupo. Si la cuenta ya recibe alguno de esos elementos de otro grupo, ccam la rechaza; `--replace` la saca antes de ese grupo. `ccam group leave team side` saca a `side`, que conserva una copia de los elementos del grupo, incluidos los servidores MCP, o empieza sin ellos con `--fresh` ([Cuando una cuenta deja de compartir](#when-an-account-stops-sharing)). Los dos comandos admiten varias cuentas a la vez.

### Renombrar y quitar un grupo

```sh
ccam group rename team pair
ccam group remove pair --leave
```

`ccam group rename team pair` cambia el nombre del grupo solo en la configuración, así que no se mueve nada. `ccam group remove pair --leave` saca las cuentas del grupo, cada una con una copia de sus elementos, y después quita el grupo; sin `--leave`, ccam se niega a quitar un grupo que todavía tiene cuentas ([detalles](#renaming-removing-and-the-old-format)).

### Planes, preguntas y ejecuciones de prueba

```sh
ccam --dry-run group set default --add history
```

Todo comando que mueve datos imprime un plan, te pregunta qué hacer con cada archivo que difiere de la copia del grupo y, antes de cambiar nada, pide confirmación con `Proceed? [y/N]`:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

`--dry-run` imprime el plan y no cambia nada; `ccam group rename`, que no mueve nada, la rechaza. `--prefer group|mine|merge` resuelve todos los conflictos de la misma forma, sin preguntar. Con `-y` o `--yes`, el comando se ejecuta sin preguntar, y los conflictos siguen `--prefer` o, si no lo indicas, la opción predeterminada de cada archivo ([conflictos](#how-it-works)).

## Cuando una cuenta empieza a compartir

Cuando una cuenta empieza a compartir un elemento (porque se une a un grupo o porque su grupo agrega el elemento), ccam:

1. imprime un plan con cada archivo que va a mover, copiar o enlazar en cada cuenta, y pregunta antes de empezar;
2. mueve los archivos de la cuenta a la carpeta del grupo si el grupo todavía está vacío, o agrega los archivos que el grupo aún no tiene;
3. si un mismo archivo es distinto en los dos lados, pregunta si quieres conservar la versión del grupo, usar la tuya o combinar el JSON;
4. guarda tu original en `.ccam-backup/<time>/`, dentro de la carpeta de la cuenta;
5. reemplaza el original por un enlace al grupo.

Como cada archivo de conversación se llama como su ID de sesión, los historiales de varias cuentas se combinan sin conflictos.

ccam no cambia una cuenta mientras Claude Code se está ejecutando con ella, sin importar cómo se haya iniciado (incluidas las sesiones en segundo plano), porque la sesión sigue escribiendo en los archivos que se están moviendo. Sal primero de esa sesión. ccam vuelve a comprobarlo justo antes de guardar, de modo que también detecta una sesión que se inició mientras esperaba tu respuesta.

## Cuando una cuenta deja de compartir

```sh
ccam group leave team work
ccam group set default --remove history
```

`ccam group leave team work` saca una cuenta de un grupo, y `ccam group set default --remove history` hace que todo un grupo deje de compartir un elemento. En los dos casos se quita el enlace y la cuenta recibe su propia copia del contenido actual del grupo; los servidores MCP del grupo pasan a su propio `.claude.json`, junto a los servidores que ya tuviera. Si prefieres empezar vacío, agrega `--fresh`; el plan enumera entonces los servidores MCP que dejan de cargarse. Una carpeta importada, como `~/.claude`, siempre conserva una copia. El grupo conserva su contenido para las demás cuentas.

## Copiar una configuración existente

Si usabas Claude Code antes de ccam, tu configuración está en `~/.claude` y tus servidores MCP, en `~/.claude.json`. `ccam migrate` los copia a un grupo, para que los reciban todas las cuentas que comparten esos elementos:

```sh
ccam migrate
```

ccam muestra lo que va a copiar y pregunta antes. Solo lee `~/.claude`, nunca copia un inicio de sesión y solo copia el historial de conversaciones con `--history`. En [Copiar una configuración existente](/features/migrate) se explican la lista de selección, las opciones y los inicios de sesión de MCP.

## Servidores MCP

Claude Code guarda los servidores MCP en `.claude.json`, junto con el inicio de sesión, así que ese archivo no se puede compartir. En su lugar, ccam guarda los servidores de un grupo en el `mcp.json` del grupo e inicia Claude Code con `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Un servidor que agregas dentro de una sesión con `claude mcp add` se queda en esa cuenta; en el siguiente inicio, ccam lo nombra junto con el comando que lo mueve al grupo (`ccam mcp import work gh`). Los servidores que usan OAuth guardan su inicio de sesión junto al de cada cuenta, así que tienes que iniciar sesión en ellos una vez por cuenta con `/mcp`. En [Servidores MCP compartidos](/features/mcp) se explican los comandos, la estrategia `sync` y Remote Control.

## Dos cuentas en la misma carpeta

Las cuentas que comparten el historial de conversaciones escriben en los mismos archivos. Si inicias una segunda sesión de Claude Code en una carpeta donde ya se está ejecutando otra cuenta del mismo grupo, ccam te avisa y te pregunta si quieres continuar.

## Cómo funciona

Los archivos que intervienen:

- `~/.config/ccam/config.toml`: las entradas `[[group]]`, con `name`, `items`, `members` y, si el nombre de la carpeta es distinto, `dir`.
- `~/.local/share/ccam/profiles/<name>/`: el `CLAUDE_CONFIG_DIR` de la cuenta.
- `~/.local/share/ccam/groups/<folder>/`: las copias compartidas.

Al leer `config.toml`, los grupos de cada cuenta se resuelven en una carpeta por elemento. Con cinco cuentas, esto tarda unos 25 µs, por lo que un inicio sigue leyendo solo `config.toml`. Una configuración en la que una cuenta recibiría un elemento de dos grupos es un error, y no arranca nada hasta que se corrige.

Un cambio trabaja sobre una copia de la configuración:

1. El comando edita la copia, que comprueba las reglas.
2. ccam compara la configuración anterior con la nueva y construye un plan para cada cuenta cuyos elementos cambian. Los planes se construyen uno tras otro, y cada uno ve lo que los anteriores van a poner en las carpetas de los grupos, así que solo la primera cuenta mueve su copia al grupo. La primera copia del grupo sale, por este orden, de la carpeta del grupo (si ya tiene una), de la cuenta de `--from`, de la cuenta predeterminada y, por último, de las demás cuentas por número.
3. ccam se niega si una de esas cuentas está en ejecución, sin importar cómo se haya iniciado Claude Code (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), y también en Windows sin el modo de desarrollador si algún archivo necesitaría un enlace.
4. ccam resuelve los conflictos (preguntando o con `--prefer`), imprime el plan y pide confirmación.
5. Justo antes de guardar, ccam vuelve a comprobarlo todo. Si una cuenta se inició mientras ccam esperaba tus respuestas, el cambio se detiene; también se detiene si otro proceso de ccam cambió los mismos grupos entretanto (`the groups changed while this plan waited; nothing was moved, make the change again`). La configuración nueva se guarda antes de mover nada, y el cambio queda anotado en `~/.local/state/ccam/group-change.json`. Si un paso se detiene a medias, la nota se queda: `ccam doctor --fix` termina el cambio en su orden, con las respuestas que diste, incluidos los pasos de MCP, y hasta entonces no empieza ningún otro cambio de grupos (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Primero se ejecutan los pasos de MCP. Cuando hay cuentas que sacan las extensiones de un grupo, las listas de plugins del grupo se cambian para que apunten a la carpeta del grupo allí donde sus rutas pasan por la carpeta de una cuenta (`group plugin lists:` en el plan). Después, los planes se ejecutan por orden. Cada paso mueve datos al grupo o a la carpeta de copias de seguridad; solo los archivos idénticos a la copia del grupo se eliminan en lugar de ir a la copia de seguridad.

ccam mantiene una lista con las rutas permitidas para cada elemento. Nada que esté fuera de ella puede llegar nunca a un grupo. Además, ccam declara `.credentials.json` y `.claude.json` como archivos que nunca se comparten, y se detiene con un error interno si alguno de los dos aparece alguna vez en la lista. El elemento `mcp` no tiene rutas: la lista de servidores está dentro de `.claude.json`, por lo que [el uso compartido de MCP](/features/mcp) funciona mediante el `mcp.json` del grupo.

Esto es lo que le pasa a una carpeta, `projects/`, cuando `side` empieza a compartir el historial y el grupo ya tiene contenido:

<!-- motion:share-on -->

Si el grupo todavía no tiene nada en esa ruta, la cuenta es la primera en compartirla y su carpeta se mueve allí tal cual. Si no, cada archivo que le falta al grupo se mueve a él, y los archivos que existen en los dos lados se quedan en la carpeta de la cuenta, de modo que se conserva la versión del grupo. Los archivos idénticos a los del grupo se eliminan, y el plan nombra los que difieren (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Después, la carpeta que tenía la cuenta pasa a `.ccam-backup/<time>/`, dentro de la carpeta de la cuenta, y en su lugar queda un enlace. Si la entrada del grupo es a su vez un enlace a la entrada de la propia cuenta que se une, el contenido de la cuenta ocupa en el grupo el lugar de ese enlace. Cada archivo de conversación se llama como su ID de sesión, así que los historiales de varias cuentas se combinan sin choques. Los registros de `plugins/` guardan rutas absolutas que pasan por la carpeta de la cuenta; ccam cambia esas rutas para que apunten a la carpeta del grupo y combina las entradas de la cuenta con el registro que el grupo ya tenga.

Salir de un grupo hace el camino inverso:

<!-- motion:share-off -->

Primero, ccam copia el contenido actual del grupo en `.ccam-backup/incomplete-<name>`, dentro de la carpeta de la cuenta, y solo reemplaza el enlace cuando la copia está completa. Si la copia se interrumpe, el enlace se queda en su sitio y `ccam doctor --fix` vuelve a copiar (el plan de esa finalización muestra `restore <entry>: … (copied back from the group before a stop)`). El grupo conserva su contenido para las demás cuentas.

- ccam solo quita el enlace si sigue apuntando dentro de la carpeta de grupos igual que cuando se creó el plan. Una ruta que ha cambiado desde entonces, como un archivo real donde estaba el enlace, se deja como está, y el cambio se detiene.
- Con `--fresh`, se omite la copia.
- Una cuenta que mueve un elemento a un grupo cuya carpeta todavía está vacía se lleva una copia de lo que veía y así conserva sus archivos. Esa copia se prepara en `<group>/.ccam-incomplete-<name>` hasta que está completa.
- Una cuenta que deja de compartir MCP conserva los servidores del grupo: pasan a su propio `.claude.json` (se guarda una copia de seguridad), salvo cuando la cuenta ya tiene un servidor con el mismo nombre, que se queda como está. Con `--fresh`, el plan enumera en su lugar los servidores que dejan de cargarse. Al volver a unirse, se quitan las copias que nadie ha cambiado.
- Dejar de compartir `extensions` también hace que las listas de plugins del grupo apunten a la carpeta del grupo allí donde sus rutas pasaban por la carpeta de la cuenta que sale; para las demás cuentas, las rutas reescritas llevan a los mismos plugins.

Un archivo suelto que existe en los dos lados con distinto contenido es un conflicto:

<!-- motion:share-conflict -->

En los archivos sueltos, como `settings.json`, eliges tú; dentro de las carpetas se queda la copia del grupo, y el plan nombra los archivos que difieren. Las opciones dependen del archivo, y la primera es la predeterminada:

| Archivo | Opciones |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Otros archivos `.json` | `keep group`, `use mine`, `merge JSON` |
| Cualquier otro | `keep group`, `use mine` |

`merge JSON` combina los objetos de forma recursiva, une los arreglos sin duplicados y, cuando los dos lados dan valores distintos a la misma clave, se queda con el del grupo, de modo que las demás cuentas no notan ningún cambio. Todas las opciones excepto `keep group` guardan primero la copia del grupo en la carpeta `.ccam-backup/<time>/group/` de la cuenta. Tu propio archivo siempre va a la copia de seguridad.

En cada inicio, ccam compara cada ruta de la lista con los grupos de la cuenta usando solo `lstat` y `readlink`. Si falta un enlace, lo crea en el momento. Un archivo real donde debería haber un enlace, un enlace que apunta a un lugar equivocado o un enlace obsoleto detienen el inicio y remiten a `ccam doctor --fix`.

### Renombrar, quitar y el formato anterior

- `ccam group rename` solo cambia la configuración. La carpeta conserva su nombre y el grupo lo registra como `dir`, así que no se mueve nada y no se puede perder nada.
- `ccam group remove` se niega a quitar un grupo que tiene cuentas, salvo que agregues `--leave`. En ese caso, cada cuenta conserva una copia, y la carpeta va a `~/.local/share/ccam/trash/`, salvo que la use otro grupo.
- Antes de que existieran los grupos, `config.toml` guardaba una tabla `[profile.share]` por cuenta. ccam lee ese formato como grupos sin mover nada. La primera vez que guarda, escribe el formato nuevo y conserva el archivo anterior como `config.toml.bak`. Los elementos que comparten las mismas cuentas pasan a ser un grupo con el nombre de la carpeta; el resto recibe nombres como `default-history` y sigue usando la misma carpeta.

### En Windows

Windows solo crea enlaces simbólicos en el modo de desarrollador (Configuración > Sistema > Para programadores) o para un administrador. Sin ese permiso, una carpeta compartida se convierte en una unión de directorios, que para Claude Code funciona igual. Un archivo compartido (`settings.json`, `CLAUDE.md`, `history.jsonl`) solo puede ser un enlace simbólico, por lo que un cambio de grupo que lo necesite se rechaza antes de mover nada. Por el mismo motivo, en Windows el primer `ccam add` crea el grupo `default` solo con `mcp` y `extensions` (y lo avisa), y `ccam add --group` se rechaza si el grupo comparte la configuración, la memoria o el historial.

## Cuando algo se rompe

```sh
ccam doctor
ccam doctor --fix
```

Si una ruta compartida se ha convertido en un archivo normal, por ejemplo porque restauraste una copia de seguridad a mano, ccam se detiene antes de iniciar Claude Code y te remite a `ccam doctor --fix`. La reparación vuelve a enlazar la ruta con el grupo: si el grupo no tiene copia, el archivo pasa a ser la copia del grupo; si la tiene, el grupo conserva la suya, y la tuya va a una copia de seguridad que `--fix` nombra. `ccam doctor --fix` también termina un cambio de grupo que se detuvo a medias ([Comprobar y reparar](/features/doctor)).

## Seguridad y casos límite

- **Cuentas en ejecución.** Un cambio se rechaza mientras Claude Code se está ejecutando con alguna de las cuentas que mueve, la haya iniciado ccam o no (`claude` a secas, un IDE, sesiones en segundo plano), porque la sesión sigue escribiendo en esos archivos. La comprobación se repite justo antes de guardar. Salir de un grupo o unirse a él afecta solo a la cuenta indicada; dejar de compartir `extensions` también reescribe rutas en las listas de plugins del grupo, sin cambiar lo que significan para las demás. `--dry-run` sigue imprimiendo el plan.
- **Copias de seguridad.** Cada plan tiene su propia carpeta `.ccam-backup/<time>/` dentro de la carpeta de la cuenta. ccam nunca las elimina.
- **Tus propios enlaces.** Si una ruta ya es un enlace que creaste tú, por ejemplo a un repositorio de dotfiles, y el grupo está vacío, ccam copia el destino del enlace al grupo y mueve el enlace en sí a la copia de seguridad. El destino no se toca.
- **Carpetas importadas.** Una cuenta registrada en su sitio con `ccam import` (como `~/.claude`) cambia en su sitio, por lo que `claude` a secas también ve el cambio; el plan lo indica. Cuando sale de un grupo, siempre conserva una copia, incluso con `--fresh`, y `ccam remove` la saca así de sus grupos antes de olvidar la cuenta. Mientras está en un grupo, sus archivos compartidos están en la carpeta del grupo, así que quita la cuenta (o sácala de los grupos) antes de eliminar `~/.local/share/ccam`.
- **Dos cuentas en una carpeta.** Las cuentas que comparten el historial escriben en los mismos archivos. Si una segunda cuenta arranca en una carpeta donde ya se está ejecutando otra, ccam avisa y pregunta.
- **Ediciones manuales.** Si `members` incluye un nombre que no es una cuenta, ccam lo ignora y `ccam doctor` lo señala. `local`, `on`, `off` y `none` no se pueden usar como nombres de grupo.

## Páginas relacionadas

- [Servidores MCP compartidos](/features/mcp)
- [Copiar una configuración existente](/features/migrate)
- [El panel](/features/dashboard)
- [Cómo funciona ccam](/docs/how-it-works)
- [Referencia de comandos](/docs/commands)
