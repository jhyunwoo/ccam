---
title: "Copiar una configuración existente"
description: "Copia la configuración, CLAUDE.md, las extensiones y los servidores MCP de un ~/.claude que ya tienes a un grupo de ccam con ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Si usabas Claude Code antes de ccam, tu configuración está en `~/.claude` y en `~/.claude.json`. `ccam migrate` la copia a un grupo, para que todas las cuentas que comparten esos elementos a través del grupo empiecen con la configuración que ya tienes. La carpeta de origen solo se lee, y `claude` a secas sigue funcionando como antes. Ejecútalo una vez después de tu primer `ccam add`; si `~/.claude.json` tiene servidores MCP, el primer `ccam add` los menciona en su sugerencia final.

Después, el [panel](/features/dashboard#copying-what-claude-gained) vigila `~/.claude` por su cuenta: cuando una herramienta instala allí un skill, un plugin o un servidor MCP, ofrece copiar lo nuevo a todas las cuentas. `ccam migrate` sigue siendo la forma de copiar a mano, elemento por elemento o a un grupo que tú nombres.

## Uso

### Copiar con la lista de selección

```sh
ccam migrate
```

`ccam migrate` copia desde `~/.claude` al grupo `default`. En una terminal, sin opciones de elementos y sin `--yes`, ccam muestra primero una lista de selección:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Espacio (o `x`) marca o desmarca el elemento que está bajo el cursor, las flechas o `j`/`k` mueven el cursor, Enter muestra el plan, y Esc, `q` o Ctrl+C imprimen `Cancelled.`. Los elementos para los que el origen no tiene nada aparecen como `not found`. Si lo desmarcas todo, ccam imprime `Nothing selected.` y se detiene.

Después, ccam imprime el plan y pregunta antes de copiar:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Un grupo solo afecta a sus propias cuentas, y solo a los elementos que comparte, así que el resumen enumera las cuentas del grupo. Si el grupo no comparte alguno de los elementos copiados, o hay cuentas que no están en él, ccam imprime los comandos `ccam group set <group> --add <items>` y `ccam group join <group> <accounts>` que lo cambian.

### Vista previa del plan

```sh
ccam --dry-run migrate
```

`--dry-run` imprime el plan y se detiene antes de cualquier pregunta o copia. La lista de selección sigue apareciendo, así que puedes ver cómo quedaría una selección.

### Elegir elementos sin la lista de selección

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

Las opciones de elementos copian solo los elementos que nombras, y ccam no muestra la lista de selección:

- `--settings`: `settings.json`;
- `--memory`: el `CLAUDE.md` global;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` y `rules/`;
- `--mcp`: los servidores MCP de usuario (`mcpServers` en `.claude.json`);
- `--history`: el historial de conversaciones (`projects/` y `history.jsonl`).

`-y` o `--yes` copia sin preguntar y, ante un conflicto, conserva la copia del grupo. Si no indicas opciones de elementos y ccam no muestra la lista de selección, porque no hay terminal o porque usaste `--yes`, lo copia todo excepto el historial de conversaciones, que queda fuera de forma predeterminada porque `projects/` puede ocupar mucho.

### Copiar desde otra carpeta o a otro grupo

```sh
ccam migrate ~/.claude-work --group work
```

El argumento de carpeta indica la carpeta de Claude Code desde la que se copia; sin él, ccam usa `~/.claude`. `-g` o `--group` indica el grupo al que se copia; sin esta opción, `default`. Los nombres `on`, `off`, `local` y `none` se rechazan, por ejemplo con `"off" cannot be a group name`.

## Cómo funciona

ccam construye un plan completo antes de copiar nada: elige los elementos, lee el origen y el grupo, y planifica cada ruta. No se escribe nada hasta que confirmas.

1. **Encontrar el origen.** ccam rechaza una ruta que no existe, que no es una carpeta o que no contiene ninguna entrada de Claude Code conocida. Si solo copias servidores MCP, un `~/.claude` vacío o inexistente no es un problema, siempre que `~/.claude.json` tenga servidores. ccam busca el `.claude.json` que corresponde a la carpeta: dentro de ella o, en un `~/.claude` que no tiene uno dentro, el `~/.claude.json` que está a su lado. Ahí es donde lo guarda Claude Code cuando `CLAUDE_CONFIG_DIR` no está definida.
2. **Asignar rutas a los elementos.** Todas las rutas salen de la misma lista de rutas permitidas que usan los grupos. Los servidores MCP se leen de `.claude.json` buscando esa única clave, en lugar de analizar el archivo entero.
3. **Copiar, nunca mover.** Los archivos van a `~/.local/share/ccam/groups/<group>/` pasando por un archivo temporal junto al destino, que después se renombra, así que una copia interrumpida nunca deja un archivo a medias. Los servidores MCP van al `mcp.json` del grupo con su bloqueo tomado: se conserva cualquier servidor que otro proceso de ccam agregue entretanto, y después se actualizan las copias hechas para [Remote Control](/guides/remote-control).

Cada elemento asigna una ruta de origen a una ruta del grupo:

<!-- motion:migrate-items -->

Las dos filas del historial aparecen con línea discontinua porque solo se copian con `--history`. `.credentials.json` y `.claude.json` están en la lista de ccam de archivos que nunca se comparten, y nunca llegan al grupo: ccam se detiene con un error interno si alguno aparece alguna vez entre las rutas, y el recorrido de las carpetas se los salta por su nombre.

ccam le asigna un estado a cada ruta, y eso es lo que describe cada línea del plan:

<!-- motion:migrate-states -->

- **Missing** (falta): no está en el origen, o hay un archivo donde se espera una carpeta. Aparece una vez por elemento como `not found, skipped`.
- **Linked** (enlazada): la ruta de origen ya apunta a la copia del grupo, por ejemplo cuando el origen es la carpeta de una cuenta de ccam.
- **Same** (igual): el grupo ya tiene un contenido idéntico.
- **New** (nueva): el grupo no la tiene, así que se copia entera.
- **Merge** (combinación): una carpeta que existe en los dos lados. ccam solo agrega los archivos que le faltan al grupo; los que difieren se quedan como los tiene el grupo, y el plan dice `group copies kept`. En `plugins/`, se combinan los registros `installed_plugins.json` y `known_marketplaces.json`, y las rutas absolutas de los plugins se reescriben para que apunten a la carpeta del grupo.
- **Conflict** (conflicto): un archivo que existe en los dos lados con distinto contenido. Eliges archivo por archivo: `keep group`, `use mine` y, además, `merge JSON` en los archivos `.json` (una combinación profunda en la que gana el grupo cuando los valores chocan) o `merge by line` en `history.jsonl`. Un servidor MCP cuya definición difiere también es un conflicto, con `keep group` o `use mine`. La primera opción de la lista es la predeterminada al pulsar Enter; `--yes` siempre conserva la copia del grupo.

La lista de selección es del mismo tipo que la de `ccam add`; ccam marca los elementos que faltan comprobando las rutas y la lista de servidores MCP.

### Inicios de sesión de MCP

Los servidores MCP que inician sesión con OAuth guardan sus tokens en el archivo de inicio de sesión, `.credentials.json`, dentro de `mcpOAuth`, y no en la lista de servidores. ccam no los copia. Un inicio de sesión copiado tiene el mismo token de actualización que el original, y el servidor rota ese token en la primera renovación: a partir de ese momento, todos los demás que lo tienen, incluido el `~/.claude` de origen, pierden la sesión en ese servidor. Por eso, para cada servidor copiado en el que el origen tiene la sesión iniciada, la línea `sign-ins` del plan enumera las cuentas del grupo que tienen que iniciar sesión por sí mismas con `/mcp`, y el resumen lo repite. Una entrada sin token no es un inicio de sesión y no aparece, como tampoco una cuenta que ya tiene su propio inicio de sesión ni un servidor cuya definición conserva el grupo. No se escribe ningún archivo de inicio de sesión.

## Seguridad y casos límite

- El origen solo se lee. Ningún archivo suyo se mueve, se enlaza ni se cambia, y el inicio de sesión de origen nunca se escribe, tampoco en macOS, donde puede leerse del Llavero.
- Antes de reemplazar un archivo del grupo, ya sea por `use mine`, por una combinación o por servidores MCP nuevos en un `mcp.json` existente, la copia del grupo se guarda en `<group>/.ccam-backup/<time>/`. El nombre de la carpeta es único en cada ejecución, así que dos ejecuciones en el mismo segundo no sobrescriben la una las copias de seguridad de la otra. El resumen imprime la ruta.
- Con `--yes`, todos los conflictos conservan la copia del grupo, y ccam explica cómo elegir tú: ejecuta el mismo comando sin `--yes`.
- Si no fuera a cambiar nada, ccam imprime `Nothing to copy.`; si todos los conflictos conservan la copia del grupo, `Nothing to copy: the group keeps its own copies.`
- Si una copia falla a medias, ccam se detiene con `The source folder was not changed. Group files replaced so far are saved in` seguido de la carpeta de la copia de seguridad. Al volver a ejecutarlo, se copian los archivos que no se llegaron a copiar por completo.
- Cuando varios grupos comparten MCP, los comandos que sugieren `ccam doctor`, `ccam ext` y `ccam mcp list` son `ccam migrate --mcp --group <a|b>`.
- Si el origen no existe, ccam termina con `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Páginas relacionadas

- [Compartir entre cuentas](/features/share)
- [Comprobar y reparar](/features/doctor)
- [Usar varias cuentas de Claude Code en una computadora](/guides/multiple-claude-code-accounts)
- [Cómo funciona CLAUDE_CONFIG_DIR](/guides/claude-config-dir)
