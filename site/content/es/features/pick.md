---
title: "Elegir una cuenta para scripts"
description: "ccam pick imprime la cuenta con más margen para un script, da cuentas distintas a los workers que se inician a la vez y sale con 75 si ninguna tiene margen."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

`ccam pick` imprime el nombre de la cuenta con la sesión iniciada que tiene más margen, para que un script pueda iniciar Claude Code con ella. Los workers que se inician a la vez reciben cada uno una cuenta distinta mientras haya suficientes cuentas con margen, así que un lote de trabajos `claude -p` se reparte entre tus cuentas en lugar de agotar una sola.

## Uso

### Iniciar un trabajo con la cuenta elegida

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

`ccam pick` solo imprime el nombre de la cuenta, así que `ccam "$(ccam pick)"` inicia Claude Code con esa cuenta. Códigos de salida: `0` con un nombre en la salida estándar, `75` (`EX_TEMPFAIL`) cuando ninguna cuenta tiene margen o ninguna tiene la sesión iniciada, y `1` para otros errores, como una opción incorrecta. Comprueba el `75` en tu script, o deja que el trabajo espere con `--wait` (más abajo).

**Asientos de Team y Enterprise.** La selección automática de cuenta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, la tecla `n` del panel y, si lo activas, [`auto_switch`](/features/auto-switch)) también cambia entre asientos de una misma organización de Claude Team o Enterprise, lo que puede infringir los términos de Anthropic. Lee las [preguntas frecuentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) y consúltalo con tu organización y con Anthropic antes de confiar en ella.

### Repartir trabajos en paralelo

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Cada `ccam pick` recuerda su elección durante 2 minutos, y la siguiente elección deja fuera esa cuenta mientras otras tengan margen. Por eso, los tres trabajos de arriba arrancan con tres cuentas distintas si hay tres con margen ([Cómo funciona](#how-it-works)).

### Ver por qué se eligió una cuenta

```sh
ccam pick --json
```

`--json` imprime la cuenta, su uso de 5 horas y semanal, de dónde salen las cifras y por qué se eligió:

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Cambiar cómo elige

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: tiene en cuenta también la ventana semanal de ese modelo, como `opus`, para que una cuenta que ha agotado su asignación de Opus no se elija para un trabajo con Opus.
- `--max-usage <1-100>`: las cuentas por debajo de este uso van primero. Sin esta opción, se usa `auto_max_usage` y, si no está definido, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` toma la cuenta con menos uso semanal entre las que están a 3 puntos o menos del uso de 5 horas más bajo; `expiring`, la que antes restablece su ventana de 5 horas; `expiring-weekly`, la que antes restablece su ventana semanal, y `balance`, la que tiene más cuota semanal restante por día, con prioridad para las que tienen menos sesiones en ejecución. Sin esta opción, se usa `auto_strategy` y, si no está definido, `headroom`.
- `--cross-org`: elige también cuentas de otras organizaciones. Sin esta opción, decide `cross_org`, que está desactivado salvo que lo actives.

`ccam --dry-run pick` elige de la misma forma, pero no registra la elección, así que la siguiente puede elegir la misma cuenta.

### Cuando ninguna cuenta tiene margen

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

`--wait` espera a que se restablezca la primera cuenta en lugar de salir con el código 75, como máximo 5 horas o el tiempo que indiques. El valor va después de `=`: `--wait 30m` se rechaza con la sugerencia `--wait takes its value after '=': --wait=30m`.

Si la cuenta llega a su límite durante el trabajo, `--fallback` antes del nombre de la cuenta vuelve a ejecutar el trabajo con otra cuenta ([Volver a ejecutar al llegar al límite](/features/next#run-again-at-the-limit)).

## Cómo funciona

1. ccam lista las cuentas con la sesión iniciada (las cuentas con clave de API y los inicios de sesión de Console no tienen límites y quedan fuera) de la organización de la cuenta que iniciaría esta carpeta (consulta [organizaciones](/docs/account-selection#staying-in-one-organization)); también queda fuera una carpeta con la sesión iniciada en la misma cuenta de Claude que esa.
2. Toma un bloqueo (`~/.local/state/ccam/picks.lock`), para que las elecciones que se ejecutan a la vez se hagan una tras otra.
3. Consulta a la vez el uso de todas las cuentas, igual que `ccam usage`, con la caché de 60 segundos. Una ventana que Claude Code informó como llena cuenta como 100 % hasta su restablecimiento ([el registro de límite](/features/usage#the-limit-record)), así que una cuenta que acaba de llegar a su límite queda excluida aunque sus cifras guardadas todavía muestren margen.
4. Primero se dejan fuera las cuentas elegidas en los últimos 2 minutos, ya sea por `ccam pick`, por `ccam agent` o porque [`auto_switch`](/features/auto-switch) movió allí una sesión (`~/.local/state/ccam/picks/<name>`; una elección con una marca de tiempo futura no cuenta), y las [reglas de elección](/docs/account-selection#choosing-by-usage) de `ccam next --auto` eligen entre el resto: primero las que están por debajo de `auto_max_usage`, según la estrategia, y nunca una cuenta al 100 %. Si así se salta la cuenta que las reglas elegirían de otro modo, el `reason` de `--json` lo indica: `30% of its 5 hours used; work was picked a moment ago`.
5. Si todas las cuentas con margen se eligieron hace poco, los siguientes workers van adonde queda más margen para cada uno: ccam divide el margen de una cuenta (hasta `auto_max_usage`) entre los workers enviados a ella en los últimos 2 minutos, incluido el nuevo. Con 80, 80 y 40 puntos de margen, diez workers se reparten en 4, 4 y 2.
6. Se registra la elección, se libera el bloqueo y se imprime el nombre.

El plazo de 2 minutos importa porque el uso de un trabajo nuevo tarda un poco en reflejarse en las cifras: sin él, cinco workers iniciados a la vez verían todos la misma cuenta como la de más margen.

## Seguridad y casos límite

- `ccam pick` solo lee el uso y escribe la hora de la elección; nunca renueva ni lee tokens más allá de lo que hace `ccam usage`.
- Una elección no reserva la cuenta. Pasados 2 minutos, dos scripts todavía pueden arrancar con la misma cuenta; usa `--fallback` para que el trabajo siga cuando esa cuenta llegue a su límite.
- La espera con `--wait` no retiene ningún bloqueo, así que otras elecciones siguen adelante entretanto.
- `ccam pick` no se limita a devolver la cuenta asignada a la carpeta con [`ccam folder`](/features/folder): elige por uso, y solo usa la cuenta de la carpeta para saber en qué organización debe quedarse.

## Páginas relacionadas

- [Cómo elige ccam una cuenta](/docs/account-selection)
- [Volver a ejecutar al llegar al límite](/features/next#run-again-at-the-limit)
- [Subagentes en otras cuentas](/features/agent)
- [Uso de todas las cuentas](/features/usage)
- [Cuentas con clave de API](/features/api)
