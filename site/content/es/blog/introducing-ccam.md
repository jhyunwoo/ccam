---
title: "Presentamos ccam"
description: "Por qué existe ccam, qué hace por quienes tienen varias cuentas de Claude Code y cómo hace su trabajo sin estorbar."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

ccam es una pequeña herramienta de línea de comandos para quienes usan más de una cuenta de Claude Code en la misma computadora: una cuenta personal y otra de trabajo, o varias cuentas para un mismo proyecto largo.

## El problema

Claude Code admite varias cuentas mediante [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir): una carpeta por cuenta. En la práctica, cada carpeta es una isla: en todas hay que volver a preparar la configuración, `CLAUDE.md`, los servidores MCP, los agentes y los skills, y mantenerlo todo sincronizado a mano. Las conversaciones se quedan donde empezaron. Y cuando una cuenta llega a su límite de uso, te enteras al intentar usarla.

## Qué hace ccam

- `ccam add` crea la carpeta, inicia sesión y, si quieres, le da a la cuenta un atajo con el nombre que elijas, como `ccwork`.
- `ccam work` y `ccwork` inician Claude Code con esa cuenta y le pasan todos los argumentos sin cambios.
- Los servidores MCP, la configuración, `CLAUDE.md` y las extensiones se comparten mediante enlaces, elemento por elemento y cuenta por cuenta. Los inicios de sesión nunca se comparten.
- `ccam usage` muestra el uso de 5 horas y semanal de todas las cuentas; `ccam next --continue` retoma la conversación en la siguiente cuenta.

## Sin estorbar

Una herramienta que ejecutas antes de cada sesión no debería tener un coste que se note. ccam lee un archivo de configuración, comprueba los enlaces compartidos con una o dos llamadas al sistema cada uno y después se reemplaza por `claude`. Agrega unos 4 milisegundos y, de forma predeterminada, no se está ejecutando mientras trabajas.

También cuida tus archivos. Cada cambio en lo que se comparte imprime antes un plan y guarda los originales en una carpeta de copias de seguridad. `ccam doctor` revisa enlaces, permisos e inicios de sesión, y repara lo que puede reparar sin riesgo.

## Pruébalo

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

La [configuración inicial](/docs/quick-start) te guía para agregar dos cuentas, y [cómo usar varias cuentas de Claude Code](/guides/multiple-claude-code-accounts) explica el método con ccam y sin él.

ccam es de código abierto y no oficial: no tiene relación con Anthropic ni cuenta con su respaldo. Que puedas usar más de una cuenta depende de los términos que rigen cada una. En [GitHub](https://github.com/jhyunwoo/ccam) puedes enviar comentarios y traducciones.
