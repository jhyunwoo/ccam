---
title: "Atajos"
description: "Crea un comando propio para una cuenta, como ccwork, con ccam shortcut, y vuelve a crear los enlaces de ~/.local/bin con ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Un atajo es un comando, con un nombre que eliges tú, que inicia Claude Code con una cuenta concreta: `ccwork --resume` hace lo mismo que `ccam work --resume`. Es un enlace a ccam en `~/.local/bin`, así que funciona en bash, en zsh, en scripts y en cualquier otro sitio que ejecute programas desde `PATH`. Los atajos son opcionales; crea uno para las cuentas que inicias a menudo.

## Uso

### Crear un atajo

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

`ccam shortcut work ccwork` crea el comando `ccwork`, que inicia Claude Code con la cuenta `work`; `ccam shortcut 2 ccside` hace lo mismo con la cuenta número 2. Al agregar una cuenta, `--shortcut` crea su atajo en el mismo paso:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Una cuenta tiene como mucho un atajo, que se guarda como `shortcut` en `~/.config/ccam/config.toml`. El asistente de `ccam add` pregunta `Create a shortcut command for <name>? [y/N]` y después `Shortcut name [cc<name>]:`. Fuera del asistente, `ccam add` solo crea un atajo con `--shortcut`. `ccam list` muestra el atajo de cada cuenta, o `-`.

El nombre debe cumplir estas reglas, que se comprueban en este orden:

- tener de 1 a 64 caracteres entre `a-z`, `0-9`, `.`, `-` y `_`, y empezar por una letra o un dígito;
- no ser `ccam`, `claude` ni un comando de ccam como `run` o `usage`;
- no ser el atajo de otra cuenta;
- no ser un archivo que ya exista en `~/.local/bin`, salvo que sea un enlace que creó ccam (como el atajo de esta misma cuenta);
- no ser el nombre de otro ejecutable de tu `PATH`.

Al cargar `config.toml`, ccam lo comprueba con las mismas reglas. Si editas un atajo a mano y deja de cumplir el patrón, pasa a ser `claude` o `ccam`, o lo usan dos cuentas, todos los comandos fallan con un mensaje que nombra la cuenta hasta que lo corrijas.

Con `--dry-run`, `ccam shortcut` comprueba el nombre e imprime `Would set the shortcut of work to ccwork.` sin guardar ni enlazar nada.

### Ver, renombrar y quitar un atajo

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

`ccam shortcut work` sin comando muestra el atajo de la cuenta. Si indicas un comando nuevo, el atajo cambia de nombre: ccam elimina el enlace anterior y crea el nuevo. `--remove` elimina el atajo y su enlace. Con `--dry-run`, la eliminación imprime `Would remove ccwork, the shortcut of work.` y no cambia nada.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Si indicas un comando y `--remove` a la vez, ccam se detiene con `give a command or --remove, not both`. Si pones el nombre que la cuenta ya tiene, imprime `work: ccwork (unchanged)` y vuelve a crear su enlace si falta.

### Usar un atajo

```sh
ccwork -p "summarise" --output-format json
```

Un atajo le pasa todos los argumentos a Claude Code, igual que `ccam <name>` hace con lo que va después del nombre. Eso incluye `--dry-run` y `--help`: para ver una vista previa de un inicio, usa `ccam --dry-run work`.

### Volver a crear los enlaces

```sh
ccam shims install
```

`ccam shims install` crea todos los enlaces de atajos que faltan y hace que los desactualizados apunten al binario de ccam con el que lo ejecutas, por ejemplo después de mover ccam. Un archivo que estorba a un atajo no impide crear los demás. No admite argumentos y rechaza `--dry-run` con `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Cómo funciona

Antes de guardar el nombre de un atajo, ccam lo compara con la carpeta bin y con todas las demás carpetas de `PATH`:

<!-- motion:shortcuts-check -->

El nombre pasa por las comprobaciones una tras otra. Junto a cada una aparece un nombre que rechaza: `Work` no cumple el patrón, `run` es un comando de ccam, `ccside` pertenece a otra cuenta, `ccfile` es un archivo que ya existe en `~/.local/bin` y `git` ocultaría `/usr/bin/git`. Solo se guarda y se enlaza un nombre que pasa todas las comprobaciones.

1. ccam compara el nombre con `^[a-z0-9][a-z0-9._-]{0,63}$` y después con los nombres de los comandos de ccam y con los atajos de las demás cuentas. Mira `~/.local/bin/<name>` y, en todas las demás carpetas de `PATH`, rechaza un archivo ejecutable con ese nombre que no sea un enlace a ccam.
2. ccam guarda `config.toml` mediante un archivo temporal, `fsync` y `rename`.
3. ccam elimina el enlace del atajo anterior, pero solo si es un enlace a ccam.
4. ccam recorre todos los atajos configurados por orden de nombre y crea cada enlace que falta, un enlace simbólico a la ruta real del binario de ccam. Un archivo que estorba a un atajo no impide crear los demás; el error enumera cada archivo que estorba.

ccam registra en `~/.local/state/ccam/shortcuts.json` cada enlace que crea y el binario que ejecuta cada uno. Un enlace cuenta como propio de ccam si apunta a la ruta de ccam, o si el enlace y la ruta de ccam llevan al mismo archivo. Un enlace registrado cuyo binario se ha movido o reemplazado desde entonces (porque el binario de ccam pasó a otra carpeta o porque se reinstaló) está desactualizado, y ccam lo hace apuntar a este binario de ccam. Un enlace registrado a otra copia instalada de ccam se deja como está. Cada eliminación y cada comprobación antes de sobrescribir pasan por estas pruebas, así que ccam no toca archivos que no creó, como tu propia copia de ccam o un enlace que hiciste tú.

Cuando ejecutas un atajo, a ccam le basta con el nombre que escribiste:

<!-- motion:shortcuts-link -->

El shell encuentra `ccwork` en `PATH`, el kernel sigue el enlace e inicia el binario de ccam, y el nombre con el que se inició (`argv[0]`) sigue siendo `ccwork`. Cuando se inicia con cualquier nombre que no sea `ccam`, ccam carga `config.toml` una vez y busca la cuenta cuyo `shortcut` es ese nombre. Después sigue los mismos pasos que [`ccam <name>`](/features/launch), con la configuración ya cargada, y le pasa tus argumentos a `claude` sin tocarlos.

¿Por qué un enlace simbólico y no un alias del shell o un script envoltorio? Un enlace simbólico funciona en cualquier shell y en los scripts, evita iniciar un shell adicional, que costaría entre 1 y 2 ms, y el inicio sigue leyendo un solo archivo. `scripts/perf-check.sh` mide un atajo con `hyperfine` frente al mismo límite de 10 ms (p95) que `ccam <name>`.

### En Windows

Un atajo es `ccwork.exe` en `%USERPROFILE%\.local\bin`, y ccam quita la extensión `.exe` (sin distinguir mayúsculas de minúsculas) antes de buscar la cuenta, así que `ccwork`, `ccwork.exe` y `CCWORK.EXE` inician todos `work`. ccam intenta primero crear un enlace simbólico, que Windows permite en el modo de desarrollador o a un administrador. Sin ese permiso, crea un enlace duro: un segundo nombre para el mismo archivo `ccam.exe`, que no necesita ningún privilegio. Un enlace duro cuenta como propio de ccam si es el mismo archivo que `ccam.exe`.

Un enlace duro siempre ejecuta el archivo a partir del cual se creó, así que, cuando `ccam update` pone un archivo nuevo en lugar de `ccam.exe`, renueva todos los atajos que son enlaces duros e imprime `✓ shortcut ccwork renewed`. Volver a ejecutar `install.ps1` hace lo mismo mediante `ccam shims install` (`OK 2 shortcuts now run the new ccam`), y también lo hacen `ccam shims install` y `ccam doctor --fix` con cualquier atajo que sea una copia de una versión anterior de ccam. La comprobación del nombre busca `<name>` con cada extensión de `PATHEXT` (`.exe`, `.cmd`, etc.) en las demás carpetas de `PATH`.

Escribe los atajos en un shell (PowerShell, cmd.exe, Git Bash). Un enlace simbólico que abres desde el Explorador de archivos, el cuadro de diálogo Ejecutar o `Start-Process` se inicia como `ccam` a secas, que abre el panel en lugar de la cuenta.

## Seguridad y casos límite

- **Un enlace que no es de ninguna cuenta.** Si un enlace a ccam en `~/.local/bin` tiene un nombre que no usa ninguna cuenta, por ejemplo porque editaste `shortcut` a mano en `config.toml`, ccam no recurre a la cuenta predeterminada. Se detiene con `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Vuelve a poner el nombre con `ccam shortcut` o elimina el enlace.
- **Archivos existentes.** ccam nunca reemplaza un archivo que no creó. `ccam shims install` muestra `<path> already exists and is not a ccam link, so it was left alone` y crea los demás enlaces de todos modos. En ese caso, `ccam add` y `ccam import` imprimen `shortcut: ccwork (not created; see above)`.
- **Un binario de ccam movido.** Si mueves el binario de ccam, los enlaces que creó ccam apuntan a una ruta que ya no existe. `ccam shims install` (o `ccam doctor --fix`) los hace apuntar al binario de ccam con el que lo ejecutas.
- **Renombrar y quitar.** `ccam rename` conserva el nombre del atajo, y el enlace sigue funcionando, porque apunta a ccam y ccam busca el nombre en `config.toml`. `ccam remove` elimina el enlace de la cuenta. `ccam shortcut <account> <new>` elimina el enlace anterior antes de crear el nuevo.
- **PATH.** Si ccam crea un enlace y `~/.local/bin` no está en tu `PATH`, imprime `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:` seguido de la línea `export PATH=...` que tienes que agregar. En Windows imprime, en su lugar, la línea de PowerShell que agrega la carpeta al `PATH` de tu usuario.
- **Comprobar más tarde.** `ccam doctor` informa de `missing shortcuts in /home/me/.local/bin: ccwork` y de los atajos que ejecutan una versión anterior de ccam, y avisa si la carpeta no está en `PATH`. `ccam doctor --fix` crea los enlaces que faltan y renueva los desactualizados, y solo dice `→ fixed` en los que creó. Un atajo que ejecuta otro ccam que sigue instalado funciona, así que `ccam doctor` solo lo muestra a título informativo; `ccam doctor --fix` lo hace apuntar al binario de ccam con el que lo ejecutas, y `ccam add` y `ccam import` lo muestran como ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Páginas relacionadas

- [Cambiar de cuenta](/features/launch)
- [Agregar cuentas](/features/accounts)
- [Referencia de comandos](/docs/commands#shortcuts)
- [Instalar ccam](/docs/install)
