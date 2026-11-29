---
title: "Actualizar ccam"
description: "ccam update reemplaza ccam por la última versión de GitHub tras comprobar su SHA-256; --check solo informa y --version instala la versión que indiques."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

`ccam update` descarga una versión de ccam desde GitHub, la comprueba con el `checksums.txt` de esa versión y reemplaza el binario en ejecución con un solo cambio de nombre. Úsalo si instalaste ccam con el script de instalación o desde un archivo comprimido. El [panel](/features/dashboard) también consulta en GitHub la última versión cada vez que se abre y te la ofrece con `U`, que sigue los mismos pasos después de preguntarte. Los demás comandos nunca contactan con GitHub, así que funcionan igual sin conexión.

## Uso

### Instalar la última versión

```sh
ccam update
```

`ccam update` pregunta a GitHub cuál es la última versión, la descarga, la comprueba y reemplaza ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Si no hay ninguna versión más reciente, ccam imprime `ccam 0.4.0 is up to date.` y no cambia nada.

### Comprobar si hay una versión más reciente

```sh
ccam update --check
```

`--check` solo indica si hay una versión más reciente, y no descarga nada:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Instalar una versión concreta

```sh
ccam update --version v0.3.0
```

`--version` instala la versión que indicas, más reciente o más antigua que la que tienes, así que también sirve para volver a una versión anterior. La etiqueta debe tener la forma `vMAJOR.MINOR.PATCH`, con un sufijo opcional de versión preliminar o de compilación; la `v` inicial se puede omitir. Cualquier otra cosa falla, por ejemplo con `--version takes a release tag such as v0.3.0, not "1.2"`. Si indicas la versión que ya tienes, ccam imprime `ccam 0.4.0 is already installed.` `--check` y `--version` no se pueden usar juntas.

### Vista previa de una actualización

```sh
ccam --dry-run update
```

Con `--dry-run`, ccam busca la última etiqueta (salvo que `--version` indique una) y hace las mismas comprobaciones sobre el binario; después imprime lo que descargaría, verificaría y reemplazaría, sin descargar nada:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Cómo funciona

ccam comprueba la descarga antes de tocar el binario instalado, y reemplaza el binario con un solo cambio de nombre. Nada de este código se ejecuta cuando inicias Claude Code.

1. ccam localiza el binario en ejecución y resuelve los enlaces simbólicos hasta su ruta real. Lo que se reemplaza es esa ruta real.
2. Sin `--version`, ccam solicita `<releases>/latest` sin seguir la redirección y lee la etiqueta del encabezado `Location` (`…/tag/v0.5.0`). Así usa la página de versiones en lugar de la API de GitHub, de modo que no le afecta el límite de 60 solicitudes por hora de la API. Si la consulta no termina en 10 segundos, se abandona.
3. ccam comprueba la etiqueta con un patrón estricto. Una etiqueta acaba en las URL de descarga y en un comando de shell que se imprime, así que no pasa nada que contenga `/`, `%`, espacios o caracteres especiales del shell. Después, ccam la compara con la versión en ejecución; una versión preliminar va antes que su versión final.
4. ccam decide si puede reemplazar el binario (consulta más abajo).
5. ccam descarga a la vez `ccam_<os>_<arch>.tar.gz` (en Windows, `ccam_windows_<arch>.zip`) y `checksums.txt`, con 2 minutos para las dos descargas. Cada descarga tiene un tope de 256 MB.
6. El SHA-256 del archivo comprimido tiene que coincidir con su línea de `checksums.txt` antes de que pase nada más. Si falta la línea o la suma de verificación es distinta, la actualización se detiene con `nothing was changed`.
7. ccam lee el archivo comprimido y toma el primer archivo normal llamado `ccam` (`ccam.exe` en el zip de Windows). Se ignoran los directorios, los enlaces y las demás entradas, y el binario también tiene un tope de 256 MB.
8. ccam escribe el binario nuevo en un archivo temporal `.ccam.tmp*` junto al binario, con los bits de permisos del archivo anterior, lo vuelca al disco y le cambia el nombre para que ocupe el lugar del anterior.

La variable de entorno `CCAM_RELEASES_URL` sustituye a `https://github.com/jhyunwoo/ccam/releases`, para usar un espejo o para hacer pruebas. Tiene que seguir la misma estructura: `<url>/latest` redirige a `<url>/tag/<tag>`, y los archivos de cada versión están en `<url>/download/<tag>/<asset>`.

Todo el proceso, desde la búsqueda de la etiqueta hasta el cambio de nombre:

<!-- motion:update-pipeline -->

El archivo comprimido y `checksums.txt` se descargan en paralelo, y no se escribe nada hasta que coincide la suma de verificación. Como el cambio de nombre es atómico, un fallo o un disco lleno dejan el binario anterior o el nuevo, nunca la mitad de uno. Los comandos de atajo como `~/.local/bin/ccwork` son enlaces simbólicos al binario de ccam, así que ejecutan la versión nueva sin ningún cambio.

En Windows, el archivo de un programa en ejecución no se puede reemplazar ni eliminar, solo cambiar de nombre. ccam escribe el binario nuevo en `ccam.exe.new`, cambia el nombre del `ccam.exe` en ejecución a `ccam.exe.old` y el del archivo nuevo a `ccam.exe`. Si falla el último paso, el binario anterior recupera su nombre. La siguiente actualización elimina los archivos `ccam.exe.old` que puede; si todavía hay una sesión ejecutándose desde un `ccam.exe.old` anterior, el binario en ejecución pasa a llamarse `ccam.exe.old-<time>`. Los atajos que son enlaces duros en lugar de enlaces simbólicos ([Atajos](/features/shortcuts)) se renuevan justo después, para que también ejecuten la versión nueva; esto abarca los enlaces duros que creó ccam a cualquier versión anterior de ccam, no solo al binario que se acaba de reemplazar.

### Instalaciones gestionadas por paquetes

Una copia de ccam instalada desde el `.deb` pertenece a apt, y reemplazarla a espaldas de apt dejaría la base de datos de paquetes desincronizada con el archivo. Antes de descargar, ccam comprueba a quién pertenece el binario:

<!-- motion:update-managed -->

1. Un binario en `/usr/bin`, `/bin`, `/usr/sbin` o `/sbin` se considera gestionado por un paquete.
2. En cualquier otro sitio, si `dpkg` está instalado y `dpkg -S <path>` funciona, también se considera gestionado por un paquete.
3. Si no, ccam crea y elimina un archivo temporal `.ccam-update-*` junto al binario para asegurarse de que puede escribir ahí.

Con un binario gestionado por un paquete, ccam se detiene e imprime los pasos para apt:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

En sistemas que no son Linux, solo se imprime la línea del script de instalación: en Windows, `irm https://ccam.dev/install.ps1 | iex`. Si no se puede escribir en la carpeta, ccam sugiere volver a ejecutar el script de instalación, que instala ccam en `~/.local/bin`.

## Seguridad y casos límite

- Una compilación de desarrollo indica `dev` como versión y no tiene ninguna versión publicada con la que compararse, así que `ccam update` y `ccam update --check` la rechazan. `ccam update --version vX.Y.Z` instala encima una versión publicada. Para las compilaciones hechas con `go install`, consulta [Instalar ccam](/docs/install#other-ways-to-install).
- Una descarga fallida, la falta de un archivo para tu plataforma o una suma de verificación que no coincide dejan el binario instalado como estaba.
- Una versión que no existe falla con `there is no release <tag>`. Cuando GitHub responde con un HTTP 403 o 429, ccam indica que probablemente se trata de un límite de solicitudes y te pide que vuelvas a intentarlo más tarde.
- `--check` solo lee. No comprueba si el binario está gestionado por un paquete ni si se puede escribir en él.
- `--version` con una etiqueta más antigua sirve para volver a una versión anterior.

## Páginas relacionadas

- [Instalar ccam](/docs/install)
- [Referencia de comandos](/docs/commands)
- [Preguntas frecuentes](/docs/faq)
