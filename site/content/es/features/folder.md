---
title: "Cuentas por carpeta"
description: "ccam folder hace que una carpeta y todo lo que contiene usen una cuenta, como work para el código de tu empresa, al iniciar Claude Code sin nombre de cuenta."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

`ccam folder` asigna una cuenta a una carpeta, como `work` para el código de tu empresa: después de `ccam folder work ~/code/company`, cualquier inicio sin nombre de cuenta en `~/code/company` o en sus subcarpetas inicia Claude Code con `work`. Fuera de ella, se sigue iniciando la cuenta predeterminada. Si nombras una cuenta, con `ccam personal` o con un atajo como `ccpersonal`, siempre se inicia esa cuenta.

## Uso

### Asignar una cuenta a una carpeta

```sh
ccam folder work ~/code/company
ccam folder personal
```

`ccam folder work ~/code/company` asigna `work` a `~/code/company` y a todas las carpetas que hay debajo. Indica la cuenta por nombre o por número, y la carpeta con una ruta relativa o absoluta; sin carpeta, como en la segunda línea, ccam usa la actual. ccam guarda la carpeta con los enlaces simbólicos resueltos, y si vuelves a asignar una carpeta, su cuenta se reemplaza. Con `--dry-run`, ccam imprime el cambio sin guardarlo.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Ver las carpetas

```sh
ccam folder
```

`ccam folder` sin argumentos lista las carpetas que tienen una cuenta asignada y, después, la cuenta que usaría un inicio en la carpeta actual y el motivo:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Quitar la cuenta de una carpeta

```sh
ccam folder --remove ~/code/company
```

`--remove` elimina la entrada de exactamente esa carpeta, o de la carpeta actual si no indicas ninguna. En una subcarpeta que solo hereda la cuenta de una carpeta superior, ccam nombra esa carpeta superior y no quita nada.

### Iniciar Claude Code en la carpeta

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

Dentro de `~/code/company`, esto se ejecuta con `work`. Estos inicios usan la cuenta de la carpeta:

- `ccam -p "…"` y cualquier otro inicio cuyo primer argumento sea una opción de Claude Code
- `ccam run` sin nombre, y `ccam --dry-run`
- `ccam --fallback -p "…"` en su primer intento
- el panel (`ccam` sin argumentos), que se abre con el cursor sobre la cuenta de la carpeta, aunque hayas llegado a la carpeta por un enlace simbólico

## Cómo funciona

Cada carpeta es una entrada `[[folder]]` en `~/.config/ccam/config.toml`, el archivo que cada inicio lee de todos modos:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. `ccam folder` convierte la carpeta en una ruta absoluta, con los enlaces simbólicos resueltos, y la guarda. Si vuelves a asignar una carpeta, su cuenta se reemplaza.
2. Un inicio sin nombre mira las entradas de carpeta. Si no hay ninguna, toma directamente la cuenta predeterminada.
3. Si las hay, compara el directorio de trabajo con cada `path` como cadenas de texto: la propia carpeta o una que esté debajo, nunca una carpeta que solo empieza por las mismas letras (`/code/company` no abarca `/code/companyx`). Gana la entrada más profunda, así que `~/code` puede ser `personal` mientras `~/code/company` es `work`.
4. Solo si el directorio de trabajo, tal cual, no coincide con ninguna entrada, ccam resuelve sus enlaces simbólicos y vuelve a comparar.
5. En Windows y macOS, la comparación no distingue mayúsculas de minúsculas, porque sus sistemas de archivos no suelen distinguirlas.

No se lee ningún archivo aparte de `config.toml`, así que iniciar dentro de una carpeta no agrega un tiempo medible (4.0 ms con entradas o sin ellas, según `hyperfine` en 300 ejecuciones).

## Seguridad y casos límite

- `ccam rename` pasa las entradas de carpeta al nombre nuevo, y `ccam remove` elimina las entradas de la cuenta que quitas.
- Una entrada cuya cuenta ya no existe detiene los inicios sin nombre en esa carpeta: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. `ccam doctor` señala esas entradas, y también las entradas cuya carpeta ya no existe.
- `ccam next` elige por turnos o por uso y no tiene en cuenta las carpetas.

## Páginas relacionadas

- [Cambiar de cuenta](/features/launch)
- [Atajos](/features/shortcuts)
- [Agregar cuentas](/features/accounts)
- [Referencia de comandos](/docs/commands)
