---
title: "Comprobar y reparar"
description: "Comprueba enlaces compartidos, permisos, inicios de sesión y la versión de Claude Code con ccam doctor, y repara lo que sea seguro con ccam doctor --fix."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

`ccam doctor` revisa tu instalación de ccam: el binario de Claude Code, la carpeta, el inicio de sesión y los enlaces compartidos de cada cuenta, los servidores MCP compartidos, el endpoint de uso y tus comandos de atajo. `ccam doctor --fix` repara lo que puede arreglar sin perder datos y, antes de reemplazar un archivo, lo mueve a una carpeta de copias de seguridad. Ejecútalo cuando `ccam <name>` se detenga por un problema con un enlace compartido, después de restaurar archivos a mano o después de actualizar Claude Code.

## Uso

### Comprobarlo todo

```sh
ccam doctor
```

`ccam doctor` ejecuta todas las comprobaciones sin cambiar nada, y no admite argumentos. La primera línea marca todas las cuentas a la vez, para que veas dónde están los problemas antes de leer nada más. Debajo, cada cuenta tiene su recuadro, y los resultados que no son de ninguna cuenta (Claude Code, variables de entorno, plugins, servidores MCP, atajos, reglas de carpeta, grupos y ajustes, `auto_switch`) van en un recuadro `General`. El título de cada recuadro muestra la peor marca de la cuenta y cuántos problemas tiene. Cada fila es un área comprobada, siempre `Folder`, `Login` y `Share links` en ese orden y después las demás, con una marca: `✔` correcto, `ℹ` información, `⚠` advertencia, `✘` error. Una carpeta sin problemas muestra `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

En una terminal, los recuadros se ajustan a su ancho, los mensajes largos continúan en la línea siguiente y se usan los colores de la propia terminal (`NO_COLOR` los desactiva). Un recuadro nunca mide menos de 29 columnas, así que ninguna palabra queda cortada en una terminal estrecha. Si la salida va a una tubería o a un archivo, no lleva colores y ningún mensaje se parte ni se recorta, de modo que `ccam doctor | grep settings.json` encuentra la línea completa; en ese caso, todos los recuadros miden lo que la línea más larga. La pestaña Health del panel muestra los mismos recuadros.

El código de salida es `1` si queda sin arreglar al menos un resultado `✘`, y `0` en los demás casos. Las advertencias y la información nunca hacen fallar la ejecución. Cuando falla sin `--fix`, ccam termina con una línea en blanco y `` `ccam doctor --fix` repairs what it can. ``. Una configuración que no se puede cargar también termina con `1` y un error `ccam:`.

### Reparar lo que es seguro reparar

```sh
ccam doctor --fix
```

`--fix` ejecuta las mismas comprobaciones y después repara lo que puede sin perder datos: los archivos que reemplaza van antes a una carpeta de copias de seguridad, y cada reparación se describe en [Cómo funciona](#how-it-works). Cada resultado reparado termina en `→ fixed` y deja de contar como problema:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Vista previa de una reparación

```sh
ccam --dry-run doctor --fix
```

Con `--dry-run`, ccam ejecuta todas las comprobaciones pero no repara nada, aunque pongas `--fix`. Imprime los resultados de `ccam doctor` y agrega lo que `--fix` apartaría:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Cómo funciona

Las comprobaciones se ejecutan en un orden fijo, y los resultados aparecen en un recuadro por cuenta. ccam carga `~/.config/ccam/config.toml` y ejecuta las comprobaciones; cada resultado indica la cuenta a la que pertenece y el área comprobada, y ccam los reparte en los recuadros. Una ejecución de prueba nunca arregla nada, ni siquiera con `--fix`.

<!-- motion:doctor-checks -->

El bloque central se ejecuta una vez por cuenta. Estas son las comprobaciones y lo que hace `--fix` en cada una:

1. **Versión de Claude Code**. Localiza el binario `claude` igual que al iniciar una cuenta y ejecuta `claude --version`. Es un error que falte el binario, que `claude_bin` no sea un archivo ejecutable o que `--version` falle. No se repara.
2. **Credenciales en el entorno**. Avisa si está definida `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` o `ANTHROPIC_AUTH_TOKEN`: todas las cuentas que inicies desde ese shell la heredan, y Claude Code la usa antes que el inicio de sesión de la propia cuenta. No se repara; elimina tú la variable.
3. **Carpeta**. Que falte la carpeta de la cuenta es un error, y ahí terminan las comprobaciones de esa cuenta. Unos permisos con algún bit activado para el grupo o para otros son una advertencia; `--fix` ejecuta `chmod 0700`. Un `~/.claude` importado que tiene su propio `.claude.json` además de `~/.claude.json` se indica como información: en ese caso, `ccam main` y `claude` a secas guardan por separado los datos de inicio de sesión y los servidores MCP. Windows no tiene bits de permisos, así que allí se omiten esta comprobación y la de `0600` de más abajo; la carpeta de tu perfil de usuario ya la protege su lista de control de acceso.
4. **Archivo de inicio de sesión**. `.credentials.json` se comprueba con `lstat`. Un enlace simbólico es un error, porque cada cuenta debe tener su propio token, y no se repara. Un modo distinto de `0600` es una advertencia; `--fix` ejecuta `chmod 0600`.

   Después se lee el inicio de sesión (en macOS, primero del Llavero). Si no hay inicio de sesión, o el archivo no contiene ninguno, aparece una advertencia que remite a `ccam login <name>`. Un token de actualización vencido, o un inicio de sesión que Claude Code borró después de que el servidor lo rechazara, da el error `` login expired → `ccam login <name>` ``; un token de acceso vencido es solo información, porque Claude Code lo renueva en el siguiente inicio. Un inicio de sesión guardado en el Administrador de credenciales de Windows también es información, porque ccam no puede leerlo. Un inicio de sesión válido muestra el correo con el que la carpeta tiene ahora la sesión iniciada y el plan (`login valid (dev@company.com, Claude Team · Acme)`). Nada de esto se repara; `ccam login --expired` inicia sesión en todas las cuentas que lo necesitan.
5. **Enlaces compartidos**. Compara con los grupos de la cuenta cada ruta que un elemento puede compartir, usando solo `lstat` y `readlink`. Detecta cinco casos: un enlace que falta, un enlace que apunta a otro sitio, un archivo real donde debería haber un enlace, un enlace que sobra de un elemento que ahora es local y un enlace correcto cuya carpeta de grupo no existe (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; esto no se comprueba al iniciar). Un enlace que falta y una carpeta de grupo que falta son advertencias; los demás casos, errores.

   También avisa si se quedó a medias una copia de vuelta desde el grupo: `--fix` coloca en su sitio la copia completa que tenía preparada, pero si desde entonces un inicio volvió a crear la ruta, indica la carpeta que guarda la copia completa para que lo resuelvas tú. Las rutas que una versión posterior de ccam agregó a un elemento (`file-history/`, `tasks/` y `paste-cache/` en el historial, `keybindings.json` en la configuración) son solo una advertencia mientras la cuenta conserve su propia copia: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. Un inicio nunca se detiene por ellas.
6. **Entradas desconocidas**. Lista los nombres del primer nivel de la carpeta de la cuenta que ccam no conoce, como pista de que la estructura de Claude Code ha cambiado. Es solo información.
7. **Rutas de plugins**. Los registros de plugins (`installed_plugins.json`, `known_marketplaces.json`) guardan rutas absolutas. En la carpeta `plugins/` de cada grupo, las rutas que pasan por la carpeta de una cuenta se rompen cuando esa cuenta se quita o cambia de nombre. `--fix` las reescribe para que apunten a la carpeta del grupo, con una sola escritura atómica del archivo de registro.
8. **Servidores MCP**. Carga una vez el `mcp.json` de cada grupo. Un archivo que no se puede leer es un error; un servidor con una definición no válida, una advertencia. Los servidores del `~/.claude.json` de `claude` a secas que ninguna cuenta carga dan una advertencia con el comando `ccam migrate --mcp` que los copia (con `--group <a|b>` si varios grupos comparten MCP). Los servidores que solo tiene una cuenta de un grupo aparecen como información, con el comando `ccam mcp import` que los comparte, y una cuenta que no ha iniciado sesión en servidores MCP en los que otras cuentas sí lo han hecho recibe una advertencia para que lo haga con `/mcp` (ccam nunca copia esos inicios de sesión). No se repara.
9. **Formato de la respuesta de uso**. Consulta el endpoint de uso sin caché, una cuenta tras otra hasta que alguna responde, con un único tiempo de espera de 4 segundos para todo. Con `usage_source = "claude"`, en su lugar le pregunta al Claude Code de una cuenta. Si la respuesta ya no se puede interpretar, avisa de que `ccam usage` recurre a la caché de la línea de estado; si no respondió ninguna cuenta, lo indica como información (`could not check the usage response format: …`). Es la única comprobación que usa la red.
10. **Atajos**. Solo si alguna cuenta tiene un atajo. Los enlaces que faltan en `~/.local/bin` son una advertencia, igual que los atajos creados por ccam que todavía ejecutan una versión anterior de ccam, ya reemplazada o movida (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). `--fix` crea y renueva solo los enlaces que ccam creó y anotó en `~/.local/state/ccam/shortcuts.json`, y nunca toca otros archivos. La advertencia termina en `→ fixed` solo si se pudieron crear todos esos enlaces; si alguno no, se agrega el motivo. Un atajo que ejecuta otro ccam que sigue instalado funciona, así que `ccam doctor` lo lista solo como información; `--fix` lo hace apuntar a este binario de ccam. Una carpeta bin que no está en `PATH` es una advertencia y no se repara.
11. **Carpetas**. Solo si hay entradas de [`ccam folder`](/features/folder). Una entrada cuya cuenta no existe es un error, y una entrada cuya carpeta ya no existe, una advertencia. Ninguna de las dos se repara, porque quitar una entrada cambiaría qué cuenta se inicia allí.
12. **Grupos y ajustes**. Son advertencias: un miembro de un grupo que no es una cuenta, una cuenta cuyo nombre ha pasado a ser un comando de ccam (iníciala con `ccam run <name>` o cámbiale el nombre), un valor desconocido de `theme` o `usage_source`, y las líneas de `config.toml` que ccam no lee. Estas últimas suelen ser un ajuste escrito debajo de una tabla `[[group]]`, `[[profile]]` o `[[folder]]`, que por eso pasa a formar parte de esa tabla (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`); los comandos que cambian la configuración se niegan a hacerlo hasta que se corrija. No se repara.
13. **Inicios de sesión**. Lee en el `.claude.json` de cada carpeta con qué cuenta tiene la sesión iniciada. Es una advertencia que una carpeta tenga ahora la sesión iniciada en una cuenta distinta de la que anotó `ccam login` (por ejemplo, después de usar `/login` dentro de una sesión); una cuenta sin ese registro, como una importada o creada por una versión anterior de ccam, se compara por el correo anotado. También es una advertencia que una carpeta tenga la sesión iniciada en la misma cuenta de Claude que otra: las dos comparten sus límites de uso. Una carpeta que tiene el mismo token de inicio de sesión que otra, es decir, una carpeta copiada (incluido el `~/.claude` de `claude` a secas), es un error, porque la primera que lo renueve cerrará la sesión de la otra; ejecuta `ccam login <name>` para que tenga uno propio. No se repara.
14. **`auto_switch`**. Solo si `auto_switch = true`. En el recuadro `General`, una línea informativa explica qué hace `auto_switch` y enlaza a [su descripción](/features/auto-switch). Por cada plan con asientos que haya entre las cuentas (Claude Team, Claude Enterprise), una línea nombra esas cuentas, explica que `auto_switch` mueve una sesión entre asientos de una misma organización, cita la regla de Anthropic sobre los asientos con el enlace al centro de ayuda y deja la decisión en tus manos. Las versiones de Claude Code anteriores a la 2.1.214, que no les pasan su proceso a los hooks (`CLAUDE_PID`), aparecen ahí como advertencia, porque con ellas no se puede mover ninguna sesión.

    Una cuenta sin el plugin de ccam, o con el plugin desactivado, recibe en su propio recuadro una advertencia con el comando que lo arregla en Claude Code: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (o `/plugin enable ccam@ccam`). Las cuentas con clave de API quedan fuera. En Windows, la única línea es `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` No se repara.

Antes que las cuentas, se comprueba si un **cambio de grupo** se quedó a medias, lo que aparece como error en el recuadro `General`: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. `--fix` lo termina en el orden en que se planificó, con las respuestas que se dieron a sus conflictos; mientras tanto, no empieza ningún otro cambio de grupo, cambio de nombre ni eliminación. Hasta que se termina, ccam solo crea los enlaces que faltan en las cuentas afectadas. Si no se puede terminar, el error explica que eliminar ese archivo supone renunciar al resto del cambio.

`ccam --dry-run doctor --fix` muestra el orden (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) y lo que apartaría la parte de cada cuenta. Un cambio de grupo que otro proceso de ccam está haciendo en ese momento aparece como información y, mientras dura, `--fix` no repara ningún enlace compartido (`its share links are not repaired while another ccam changes the groups; …`). Mientras repara, `--fix` mantiene el bloqueo `~/.local/state/ccam/group-change.lock`, y vuelve a leer `config.toml` después de terminar un cambio.

### Reparar enlaces compartidos

Al iniciar una cuenta, ccam crea en el momento el enlace que falte, pero se detiene ante cualquier cosa que pueda hacer perder datos y te remite aquí:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Ante cualquier problema con los enlaces compartidos, `--fix` vuelve a planificar lo que comparte la cuenta, tomando su configuración actual como estado anterior y como estado nuevo a la vez, y ejecuta ese plan. ccam deduce cada paso de lo que hay en el disco y obtiene el mismo plan que daría un cambio con `ccam group`, así que la reparación sigue las mismas reglas que unirse a un grupo.

<!-- motion:doctor-repair -->

Aquí `settings.json` es un archivo real. Como el grupo ya tiene un `settings.json` distinto, el conflicto toma su opción predeterminada, `keep group`, y se queda la copia del grupo. El archivo de la cuenta pasa a `.ccam-backup/<time>/settings.json`, dentro de la carpeta de la cuenta, y ccam enlaza la ruta con el grupo. `--fix` lo indica: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Otros casos:

- Si el grupo todavía no tiene copia, el archivo de la cuenta pasa al grupo y se convierte en su primer contenido.
- En una carpeta, los archivos que el grupo no tiene pasan al grupo. Los que son idénticos a la copia del grupo se eliminan, y los que difieren van a la copia de seguridad y se nombran en una nota (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Si falta la carpeta del grupo, se crea primero.
- En `history.jsonl`, la opción predeterminada es `merge by line`: primero las líneas del grupo y después las tuyas nuevas. La copia anterior del grupo se guarda en `.ccam-backup/<time>/group/`.
- Un enlace a otro grupo se reemplaza. Un enlace a una carpeta ajena a ccam va a la copia de seguridad, y su contenido sirve de punto de partida para el grupo si este está vacío.
- Un enlace que quedó de un elemento que ahora es local se quita, y la cuenta recibe una copia del contenido del grupo.

Salvo quitar enlaces y eliminar archivos idénticos a la copia del grupo, cada paso mueve datos al grupo o a la carpeta de copias de seguridad. No se pierde nada.

## Seguridad y casos límite

- `ccam doctor` a secas nunca cambia nada. En los scripts, usa `--dry-run` junto con `--fix` para ir sobre seguro.
- En una cuenta en ejecución, sin importar cómo se haya iniciado Claude Code, `doctor --fix` solo crea los enlaces y las carpetas de grupo que faltan, con lo que no se pierde nada. Si queda algo más, agrega `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, porque la sesión sigue escribiendo en los archivos que una reparación movería.
- Si falla la reparación de los enlaces compartidos, ccam muestra `could not repair share links: <error>` para esa cuenta y omite su comprobación de entradas desconocidas. Las demás cuentas se siguen comprobando.
- Si un cambio de `ccam group` falla a medias, los grupos nuevos ya están guardados y el cambio queda anotado en `~/.local/state/ccam/group-change.json`; ccam te pide que lo termines con `ccam doctor --fix`, que hace el resto, incluidos los pasos de MCP.
- Un `.credentials.json` que es un enlace simbólico, un inicio de sesión vencido y las credenciales del entorno se señalan, pero nunca se cambian.
- Las reescrituras de los registros de plugins son atómicas, pero no se copian a `.ccam-backup/`.

## Páginas relacionadas

- [Compartir entre cuentas](/features/share)
- [Copiar una configuración existente](/features/migrate)
- [Referencia de comandos](/docs/commands)
