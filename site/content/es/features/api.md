---
title: "Cuentas con clave de API"
description: "ccam add --api agrega una cuenta con clave de API, de Anthropic o de un gateway; la clave se lee al iniciar, de una variable o un comando, y nunca se guarda."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Una cuenta con clave de API inicia Claude Code con una clave de API en lugar del inicio de sesión de una suscripción de Claude. La clave puede ser de la API de Anthropic o de cualquier endpoint compatible con el mismo formato Messages, como un gateway de LiteLLM u OpenRouter. ccam no guarda la clave: la lee cada vez que se inicia la cuenta, de una variable de entorno o de un comando, como un gestor de contraseñas, y solo se la entrega a ese proceso de Claude Code.

## Uso

```sh
ccam add api --api --key-from env:ANTHROPIC_KEY_WORK
ccam add gw --api --base-url https://llm.example.com --auth bearer \
  --model claude-sonnet-5-5 --key-from 'command:pass show llm/gateway-key'
ccam add mac --api --key-from 'command:security find-generic-password -s anthropic-api -w'
ccam gw -p "summarise the open issues"
ccam list
```

```console
$ ccam list
   #  Name      Shortcut  Email                   Groups   Last used
*  1  personal  -         me@example.com          default  2h ago
   2  gw        -         (API: llm.example.com)  default  -
```

Una cuenta con clave de API se une a los grupos como cualquier otra cuenta (de forma predeterminada, al grupo `default`, que comparte la configuración, `CLAUDE.md`, las extensiones y los servidores MCP), y funciona con los atajos, con `ccam folder` y con `ccam ext`.

## Opciones

| Opción | Qué hace | Valor predeterminado |
| --- | --- | --- |
| `--api` | Agrega una cuenta con clave de API en lugar de iniciar sesión | desactivada |
| `--key-from env:NAME` | Lee la clave de la variable de entorno `NAME` | |
| `--key-from command:COMMAND` | Ejecuta `COMMAND` (con `sh -c` o, en Windows, tal como lo escribiste, dentro de `cmd /d /s /c "…"` y con las comillas intactas) y usa la primera línea que imprime | |
| `--base-url <url>` | El endpoint (`ANTHROPIC_BASE_URL`) | La API de Anthropic |
| `--auth api-key\|bearer` | Envía la clave como `ANTHROPIC_API_KEY` (`x-api-key`) o como `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, que suelen pedir los gateways) | `api-key` |
| `--model <model>` | El modelo (`ANTHROPIC_MODEL`) | El predeterminado de Claude Code |

Los ajustes se guardan en `config.toml`:

```toml
[[profile]]
name = 'gw'
slot = 2

[profile.api]
base_url = 'https://llm.example.com'
key_from = 'command:pass show llm/gateway-key'
auth = 'bearer'
model = 'claude-sonnet-5-5'
```

## Cómo funciona

En cada inicio de la cuenta, después de las comprobaciones habituales y antes de que arranque Claude Code:

1. ccam lee la clave: con `env:`, del entorno; con `command:`, ejecutando el comando con un tiempo de espera de 30 segundos. Un comando puede pedir una contraseña en la terminal, y su salida de error también va a la terminal. Si la clave está vacía, el inicio se detiene con un mensaje que indica dónde se esperaba la clave.
2. Quita todas las variables heredadas que deciden cómo inicia sesión Claude Code o qué proveedor usa:
   - las claves y los tokens: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - el endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - los selectores de proveedor: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Así, una clave que definiste en tu shell para otra cosa no puede llegar a esta cuenta, y un inicio de sesión de suscripción no puede tener prioridad sobre su clave.
3. Define `ANTHROPIC_BASE_URL` y `ANTHROPIC_MODEL` si se indicaron, y la clave como `ANTHROPIC_API_KEY` o `ANTHROPIC_AUTH_TOKEN`.

Las cuentas con un inicio de sesión de suscripción conservan el entorno que heredan, como hasta ahora. En una sesión interactiva, Claude Code puede preguntar una vez si quieres usar la clave que encuentra en el entorno.

## Cuentas con setup-token

`claude setup-token` imprime un token de larga duración para una suscripción de Claude, pensado para computadoras donde no puedes iniciar sesión con un navegador. ccam puede iniciar una cuenta con un token así:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Igual que con una clave de API, ccam no guarda el token. Lo lee en cada inicio y se lo pasa a ese Claude Code como `CLAUDE_CODE_OAUTH_TOKEN`, después de quitar las mismas variables heredadas.

- El endpoint de uso no responde a un token así. `ccam usage` muestra lo que Claude Code informó en la línea de estado o al llegar a un límite, y `usage not known yet` hasta entonces.
- Las elecciones automáticas toman la cuenta solo cuando se conoce su uso de 5 horas, y solo con `--cross-org` o `cross_org = true`, porque ccam no puede saber de quién es la suscripción del token. `auto_switch` nunca mueve una sesión hacia ella ni desde ella.

## Seguridad y casos límite

- La clave nunca se escribe en `config.toml`, en una caché ni en un registro, y `ccam --dry-run gw` no la lee: una ejecución de prueba no ejecuta una fuente `command:`. En su lugar, la ejecución de prueba muestra el endpoint, el modelo y de dónde sale la clave:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Una variable heredada que el inicio quita aparece al principio como `env -u <name>`. Con una fuente `env:` cuya variable está vacía, la ejecución de prueba falla igual que fallaría el inicio.
- `ccam add --api` comprueba una fuente `env:` en el momento y avisa si la variable está vacía; una fuente `command:` no se ejecuta hasta el inicio.
- `ccam login` y `ccam logout` rechazan una cuenta con clave de API, porque no tiene inicio de sesión. `ccam doctor` muestra su endpoint y la fuente de su clave, y avisa si una variable `env:` está vacía.
- `ccam usage` muestra `no limits (API)` para ella. `ccam next --auto`, `--fallback` y `ccam pick` solo eligen entre cuentas de suscripción, porque una clave de API no tiene un límite de 5 horas ni semanal que comparar.
- Un `settings.json` compartido con un bloque `env` o con `apiKeyHelper` afecta a todas las cuentas del grupo, incluidas las cuentas con clave de API. Deja los ajustes del proveedor fuera de la configuración compartida, o pon la cuenta con clave de API en un grupo sin `settings`.
- Una clave o un token se quedan con su cuenta: cuando inicias otra cuenta desde dentro de una sesión de esta, ccam no se los pasa.

## Páginas relacionadas

- [Agregar cuentas](/features/accounts)
- [Cambiar de cuenta](/features/launch)
- [Referencia de comandos](/docs/commands)
