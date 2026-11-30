---
title: "Sesiones en segundo plano de todas las cuentas"
description: "ccam agents lista en una tabla los agentes en segundo plano y las sesiones abiertas de Claude Code de todas tus cuentas, y ccam attach abre uno por su ID."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

Claude Code guarda las sesiones en segundo plano (`claude --bg`, la vista de agentes) por cuenta: `claude agents` solo muestra las sesiones de la cuenta con la que se ejecuta. `ccam agents` consulta todas las cuentas a la vez y las lista juntas, y `ccam attach <id|name>` abre una sesión en segundo plano con la cuenta que la inició, sea cual sea.

## Uso

### Iniciar una sesión en segundo plano

```sh
ccam work --bg "fix the flaky test"
```

`--bg` es una opción del propio Claude Code. ccam se la pasa como cualquier otro argumento que va después del nombre de la cuenta, así que la sesión se ejecuta en segundo plano con la cuenta `work`.

### Listar las sesiones de todas las cuentas

```sh
ccam agents
ccam agents --all
ccam agents --json
```

`ccam agents` consulta todas las cuentas a la vez y muestra sus sesiones en una sola tabla, de la más reciente a la más antigua:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

`State` es el estado de la sesión en segundo plano (`working`, `blocked`, `done`, `failed`, `stopped`) y lo que está haciendo su proceso (`busy`, `waiting`, `idle`); una sesión interactiva abierta muestra `open`.

`--all` lista también las sesiones en segundo plano que terminaron, fallaron o se detuvieron. `--json` imprime las sesiones en JSON para scripts, cada una con la `account` a la que pertenece.

### Abrir una sesión

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

`ccam attach <id|name>` abre una sesión en segundo plano con la cuenta que la inició. Basta con un prefijo del ID que no sea ambiguo, como en la segunda línea, y una palabra que no es un prefijo de ID se compara con los nombres de las sesiones, sin distinguir mayúsculas de minúsculas, como en la tercera.

Todo lo que va después del ID llega sin cambios a `claude attach`, opciones incluidas: `ccam attach 49ec --dry-run` le pasa `--dry-run` a Claude Code. Para imprimir el comando en su lugar, pon `--dry-run` antes del ID (`ccam --dry-run attach 49ec` o `ccam attach --dry-run 49ec`).

## Cómo funciona

1. Para cada cuenta, ccam ejecuta `claude agents --json` (con `--all` si lo indicaste) con el `CLAUDE_CONFIG_DIR` de la cuenta, en paralelo y con un tiempo de espera de 15 segundos para cada una. Así lee la lista de sesiones propia de la cuenta sin iniciar el servicio en segundo plano de Claude Code.
2. Cada entrada recibe el nombre de la cuenta, y la lista se ordena por hora de inicio, de la más reciente a la más antigua. Una cuenta que no responde se nombra en la salida de error estándar y se deja fuera, y entonces ccam sale con el código 1, para que un script no confunda un fallo con una lista vacía.
3. `ccam attach` busca `jobs/<id>` en la carpeta de cada cuenta, que es donde Claude Code guarda una sesión en segundo plano, y ejecuta `claude attach <id>` con esa cuenta, igual que `ccam <name>` inicia Claude Code. Una palabra que no es un prefijo de ID se compara con los nombres de las sesiones, sin distinguir mayúsculas de minúsculas; una palabra con aspecto de ID nunca se toma por un nombre.

## Seguridad y casos límite

- Los ID de las sesiones en segundo plano pertenecen a una sola cuenta: `claude attach` ejecutado con otra cuenta no los encuentra, y eso es justo lo que resuelve `ccam attach`.
- Si sesiones de dos cuentas comparten un prefijo de ID o una palabra del nombre, `ccam attach` las lista y te pide un ID o un nombre más largo.
- ccam le pasa a Claude Code sus servidores MCP compartidos con `--mcp-config=<file>` en un solo argumento, que `claude agents` y `claude attach` aceptan; las sesiones en segundo plano siguen usando ese archivo cuando se reinician.
- El servicio en segundo plano de una cuenta con clave de API toma la clave del shell que lo inició. Inicia con ccam la primera sesión en segundo plano de esa cuenta (`ccam gw --bg …`), para que el servicio tenga la clave.

## Páginas relacionadas

- [Cambiar de cuenta](/features/launch)
- [Elegir una cuenta para scripts](/features/pick)
- [El panel](/features/dashboard)
