---
title: "Instalar ccam"
metaTitle: "Instalar ccam en Linux, macOS y Windows"
description: "Instala ccam en Linux, macOS o Windows con un comando, Homebrew, un paquete .deb o go install, y actualízalo con ccam update. Requiere tener Claude Code."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

ccam inicia Claude Code por ti, así que primero instala [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) y comprueba que `claude --version` funciona.

En Linux o macOS, ejecuta esto en una terminal:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

El script descarga la versión correspondiente a tu sistema, comprueba su suma de verificación SHA-256 y coloca `ccam` en `~/.local/bin`, la misma carpeta donde ccam crea después los atajos que elijas, como `ccwork`. Si esa carpeta no está en tu `PATH`, el script imprime la línea que debes agregar a `~/.bashrc` o `~/.zshrc`.

En Windows, ejecuta esto en PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

El script descarga `ccam_windows_<arch>.zip`, comprueba su suma de verificación SHA-256 y coloca `ccam.exe` en `%USERPROFILE%\.local\bin`, la carpeta donde el instalador de Claude Code coloca `claude.exe`. Si esa carpeta todavía no está en el `PATH` de tu usuario, el script la agrega y deja como están las entradas que ya hubiera, como `%USERPROFILE%\bin`. Cuando termine, abre una terminal nueva.

## Sistemas compatibles

- Linux en x86-64 y ARM64: Ubuntu, Debian, Fedora, Arch, Alpine y otras distribuciones. El binario es estático y no tiene dependencias.
- macOS en Apple silicon e Intel.
- Windows 10 y 11 en x86-64 y ARM64, en PowerShell, Windows Terminal o Git Bash:
  - Las carpetas compartidas funcionan sin el modo de desarrollador.
  - Los archivos compartidos (`settings.json`, `CLAUDE.md`, `history.jsonl`) necesitan el modo de desarrollador (Configuración > Sistema > Para programadores), porque Windows solo permite crear enlaces a archivos en ese modo o a un administrador; consulta [compartir en Windows](/features/share#on-windows).
  - Sin el modo de desarrollador, el primer `ccam add` crea el grupo `default` solo con los servidores MCP y las extensiones, y explica cómo agregar el resto cuando actives el modo de desarrollador.
- En WSL, ccam funciona igual que en cualquier otro sistema Linux.

## Otras formas de instalar

**Homebrew.** En macOS y Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Los atajos como `ccwork` se siguen creando en `~/.local/bin`, así que esa carpeta debe estar en tu `PATH`. Siguen funcionando después de `brew upgrade`.

**Paquete para Debian y Ubuntu.** Descarga `ccam_<version>_linux_amd64.deb` de la [página de versiones](https://github.com/jhyunwoo/ccam/releases) e instálalo:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

El paquete instala `/usr/bin/ccam`.

**Desde el código fuente.** Con Go 1.26 o posterior:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Si instalas una etiqueta de versión (`@latest` o `@vX.Y.Z`), ccam muestra esa versión, y funcionan tanto `ccam update` como la actualización que ofrece el panel. Una compilación de `@main`, o de una copia local con commits posteriores a una etiqueta, se identifica como `dev`, y `ccam update` la rechaza salvo que pases `--version`.

**Una versión concreta.** Define `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Autocompletado del shell

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

El autocompletado abarca todos los comandos y opciones de `ccam`, incluidos los nombres de las cuentas.

## Plugin de Claude Code

Instala el plugin de ccam para aprovechar ccam al máximo: de él dependen la notificación y el registro de límite al llegar a un límite de uso, `/ccam:switch`, el [cambio automático de cuenta](/features/auto-switch) y el uso que Claude hace de [`ccam agent`](/features/agent). Además, le enseña al propio Claude Code a usar ccam: a comprobar qué cuenta tiene margen, a iniciar workers `claude -p` en paralelo en distintas cuentas con `ccam pick` y a explicar con `ccam ext` por qué falta un skill o un servidor MCP. Instálalo desde Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

El plugin agrega:

- un skill que sugiere los comandos que inician sesión o mueven archivos, pero nunca los ejecuta;
- los comandos `/ccam:usage`, `/ccam:ext` y `/ccam:switch`;
- el skill `/ccam:agent-driven-development`, que ejecuta las tareas de un plan y sus revisiones con [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), de modo que el uso del plan recaiga en tus otras cuentas (si ya tienes el plugin, [actualízalo](/docs/skills#3-update-or-remove));
- dos hooks ([detalles](/features/next#inside-claude-code)). Uno muestra una notificación en la terminal cuando una sesión se detiene por un límite de uso; en Linux y macOS, con [`auto_switch`](/features/auto-switch) activado, ccam mueve entonces la sesión a otra cuenta con margen. El otro permite que `/ccam:switch [account]` pase la conversación a otra cuenta.

Los hooks ejecutan `ccam`, así que tiene que estar en el `PATH` que ve Claude Code. Basta con instalar el plugin una vez: lo cargan todas las cuentas que comparten las extensiones y `settings.json` a través de un grupo, como hace el grupo `default`. `ccam ext` muestra qué cuentas lo cargan.

[Skills y plugins](/docs/skills) explica cada skill y cada comando: qué hace, cuándo usarlo y qué decirle a Claude.

## Panel de agentes

El plugin `ccam-agents` agrega un panel junto a la conversación que muestra quién trabaja para esta sesión, como un árbol en el orden en que se iniciaron las ejecuciones. La primera línea es la sesión principal, con su cuenta cuando una ejecución de [`ccam agent`](/features/agent#watching-agents) la nombra, y `working` o `idle`, y el recuento de las ejecuciones por estado. Debajo van las ejecuciones de `ccam agent` que inició esta sesión y los subagentes del propio Claude Code (la herramienta Agent), cada uno con su estado (un indicador giratorio mientras se ejecuta y luego `✓` terminado, `✗` fallido, `■` detenido), la cuenta en el caso de un agente de ccam, cuánto tiempo lleva en marcha y su tarea. Una ejecución que continúa tras otra, con otra cuenta al llegar a un límite de uso o mediante `--resume`, cuelga de la ejecución a la que sigue. La ejecución que siguió en un límite muestra `↪`, y su continuación se titula `after limit` con la nueva cuenta; una reanudación se marca con `↻`. En un panel ancho, cada fila tiene además una barra de tiempo sobre un eje compartido. Cuando hay más ejecuciones terminadas que filas, las más antiguas se agrupan en `… <n> earlier finished`. La línea de estado muestra `ccam: <n> agent(s) running` mientras haya alguna ejecución de cualquiera de los dos tipos. Instálalo desde Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Necesita una versión de Claude Code que ejecute mods (probado con la 2.1.336) y `ccam` en el `PATH`; con un ccam más antiguo, el panel dice `This needs a newer ccam: run ccam update.`, y sin `ccam` en el `PATH`, dice `ccam was not found on the PATH.` El panel se abre solo una vez, con la primera ejecución de cualquiera de los dos tipos de esta sesión, y únicamente si la terminal tiene al menos 144 columnas de ancho. `/ccam-agents` lo abre con cualquier ancho. Solo muestra las ejecuciones de esta sesión: los agentes de una sesión que pasó a otro proceso, como hacen [`auto_switch`](/features/auto-switch) y el relevo, no aparecen, y tampoco los compañeros de equipo (teammates) ni los agentes de workflow. La fila de un subagente de Claude Code dura lo mismo que el proceso de Claude Code, así que `/clear` la conserva y desaparece al reiniciar Claude Code.

## Comprobar la instalación

```sh
ccam version
ccam doctor
```

`ccam doctor` comprueba que puede encontrar Claude Code y que todas las carpetas de cuenta, los enlaces y los inicios de sesión están en orden. Después, sigue con la [configuración inicial](/docs/quick-start).

## Actualizar

```sh
ccam update --check
ccam update
```

`ccam update --check` solo te dice si hay una versión más reciente. `ccam update` descarga la versión para tu sistema, comprueba su suma de verificación SHA-256 con el `checksums.txt` de esa versión y después reemplaza el archivo `ccam` en un solo paso. Si la suma de verificación no coincide, no cambia nada. Los atajos como `ccwork` son enlaces a ccam, así que ejecutan la versión nueva de inmediato.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

El panel (`ccam` sin argumentos, en una terminal) también busca una versión nueva cada vez que se abre y, si la hay, te la ofrece: pulsa `U` y confirma. Ningún otro comando busca actualizaciones, y ccam nunca se actualiza sin preguntar. Para instalar una versión concreta, incluso una anterior, usa `--version`. `ccam --dry-run update` muestra qué se descargaría y qué se reemplazaría, sin cambiar nada.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Volver a ejecutar el script de instalación también actualiza la copia de `~/.local/bin`. Si compilaste ccam con `go install` a partir de una etiqueta de versión, puedes ejecutar `ccam update` o repetir el mismo comando `go install`.

**Windows.** `ccam update` descarga el `.zip` para Windows. En Windows no se puede reemplazar un programa en ejecución, así que el binario antiguo pasa a llamarse `ccam.exe.old`, y la siguiente actualización lo elimina; si todavía hay una sesión que se ejecuta desde un `ccam.exe.old` anterior, el nombre es `ccam.exe.old-<time>`. Justo después se renuevan los atajos que son enlaces duros. Volver a ejecutar `install.ps1` funciona igual, aunque una sesión de Claude Code siga ejecutándose desde el binario antiguo, e imprime `OK 2 shortcuts now run the new ccam` cuando renueva atajos que son enlaces duros.

**Homebrew.** `ccam update` deja en manos de Homebrew un ccam instalado con Homebrew. Actualízalo con:

```sh
brew upgrade ccam
```

**Paquete para Debian y Ubuntu.** `ccam update` no reemplaza un `/usr/bin/ccam` instalado con apt; en su lugar, muestra estos pasos. Descarga el nuevo `ccam_<version>_linux_amd64.deb` de la [página de versiones](https://github.com/jhyunwoo/ccam/releases) e instálalo encima del anterior:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Desinstalar

`ccam uninstall` quita ccam y todo lo que ha creado. Primero enumera lo que va a quitar y te pide confirmación:

```sh
ccam --dry-run uninstall
ccam uninstall
```

`ccam --dry-run uninstall` solo muestra esa lista y no quita nada. Sin esa opción, `ccam uninstall` hace lo siguiente:

- Cada cuenta se quita igual que con `ccam remove`. A las cuentas que están en las carpetas de ccam primero se les cierra la sesión, y después se eliminan junto con su carpeta, incluidos su historial de conversaciones y su configuración.
- Una carpeta `~/.claude` que hayas [importado](/docs/commands) se queda donde está, para que `claude` a secas la siga usando. Si está en un grupo, recupera una copia de todo lo que compartía. En su `settings.json`, la línea de estado de ccam deja paso a la línea de estado que ccam envolvía, si la había. Si tiene el plugin de ccam, ccam imprime el comando `/plugin uninstall` que debes ejecutar en Claude Code.
- Se eliminan los atajos, `~/.config/ccam`, `~/.local/share/ccam` (con la papelera de ccam) y `~/.local/state/ccam`, y por último el propio comando `ccam`.

ccam se niega a desinstalar mientras haya una cuenta en ejecución; cierra antes sus sesiones de Claude Code. Un `/usr/bin/ccam` instalado con apt se queda; quítalo después con `sudo apt remove ccam`. Uno instalado con Homebrew también se queda: `brew uninstall ccam`. En Windows, un programa en ejecución no puede eliminarse a sí mismo, así que `ccam uninstall` termina imprimiendo el comando `Remove-Item` para `ccam.exe`.
