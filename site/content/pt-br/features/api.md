---
title: "Contas com chave de API"
description: "O ccam add --api cria uma conta com chave de API para a API da Anthropic ou um gateway; a chave é lida ao iniciar, de uma variável ou comando, e nunca é salva."
updated: 2026-12-27
order: 15
translation: machine
sourceHash: "de43cf98c63b"
---

Uma conta com chave de API inicia o Claude Code com uma chave de API, e não com o login de uma assinatura do Claude. A chave pode ser da API da Anthropic ou de qualquer endpoint que use o mesmo formato Messages, como um gateway LiteLLM ou OpenRouter. O ccam não guarda a chave: ele a lê toda vez que a conta inicia, de uma variável de ambiente ou de um comando, como um gerenciador de senhas, e a passa só para aquele processo do Claude Code.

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

Uma conta com chave de API participa de grupos como qualquer outra conta (por padrão, do grupo `default`, que compartilha as configurações, o `CLAUDE.md`, as extensões e os servidores MCP) e funciona com atalhos, com o `ccam folder` e com o `ccam ext`.

## Opções

| Opção | O que faz | Padrão |
| --- | --- | --- |
| `--api` | Adiciona uma conta com chave de API em vez de fazer login | desativado |
| `--key-from env:NAME` | Lê a chave da variável de ambiente `NAME` | |
| `--key-from command:COMMAND` | Executa `COMMAND` (com `sh -c` ou, no Windows, como se fosse digitado em `cmd /d /s /c "…"`, com as aspas mantidas) e usa a primeira linha que ele imprimir | |
| `--base-url <url>` | O endpoint (`ANTHROPIC_BASE_URL`) | A API da Anthropic |
| `--auth api-key\|bearer` | Envia a chave como `ANTHROPIC_API_KEY` (`x-api-key`) ou como `ANTHROPIC_AUTH_TOKEN` (`Authorization: Bearer`, que é o que os gateways costumam pedir) | `api-key` |
| `--model <model>` | O modelo (`ANTHROPIC_MODEL`) | O padrão do Claude Code |

As configurações ficam guardadas no `config.toml`:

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

## Como funciona

Em cada inicialização da conta, depois das verificações de sempre e antes de o Claude Code iniciar:

1. O ccam lê a chave: com `env:`, do ambiente; com `command:`, executando o comando com um tempo limite de 30 segundos. O comando pode pedir uma senha no terminal, e a saída de erro dele também vai para o terminal. Uma chave vazia interrompe a inicialização com uma mensagem que diz onde a chave deveria estar.
2. Remove todas as variáveis herdadas que definem como o Claude Code faz login ou qual provedor ele usa:
   - as chaves e os tokens: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR`, `CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR`;
   - o endpoint: `ANTHROPIC_BASE_URL`, `ANTHROPIC_UNIX_SOCKET`, `ANTHROPIC_MODEL`;
   - as variáveis que escolhem o provedor: `CLAUDE_CODE_USE_BEDROCK`, `CLAUDE_CODE_USE_VERTEX`, `CLAUDE_CODE_USE_FOUNDRY`, `CLAUDE_CODE_USE_ANTHROPIC_AWS`, `CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD`, `CLAUDE_CODE_USE_MANTLE`, `CLAUDE_CODE_USE_GATEWAY`.

   Assim, uma chave definida no seu shell para outra finalidade não chega a esta conta, e o login de uma assinatura não consegue passar na frente da chave dela.
3. Define `ANTHROPIC_BASE_URL` e `ANTHROPIC_MODEL`, quando informados, e a chave como `ANTHROPIC_API_KEY` ou `ANTHROPIC_AUTH_TOKEN`.

As contas com login de assinatura continuam recebendo o ambiente herdado, como antes. Em uma sessão interativa, o Claude Code pode perguntar uma vez se deve usar a chave que encontrou no ambiente.

## Contas com setup-token

O `claude setup-token` imprime um token de longa duração de uma assinatura do Claude, para computadores em que você não pode fazer login pelo navegador. O ccam pode iniciar uma conta com um token assim:

```sh
ccam add ci --token-from env:CLAUDE_TOKEN_CI
ccam add ci --token-from 'command:pass show claude/ci'
```

Como acontece com uma chave de API, o ccam não guarda o token. Ele o lê a cada inicialização e o passa a esse Claude Code como `CLAUDE_CODE_OAUTH_TOKEN`, depois de remover as mesmas variáveis herdadas.

- O endpoint de uso não responde a um token desse tipo. O `ccam usage` mostra o que o Claude Code informou na linha de status ou em um limite e, até então, `usage not known yet`.
- As escolhas automáticas só consideram a conta quando o uso de 5 horas dela é conhecido, e só com `--cross-org` ou `cross_org = true`, já que o ccam não sabe de quem é a assinatura do token. O `auto_switch` nunca move uma sessão para essa conta nem a partir dela.

## Segurança e casos especiais

- A chave nunca é gravada no `config.toml`, em um cache ou em um log, e o `ccam --dry-run gw` não a lê: uma simulação não executa uma origem `command:`. Em vez da chave, a simulação mostra o endpoint, o modelo e de onde a chave vem:

  ```console
  $ ccam --dry-run gw -p hi
  CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/gw CCAM_PROFILE=gw ANTHROPIC_BASE_URL=https://llm.example.com ANTHROPIC_MODEL=claude-sonnet-5-5 ANTHROPIC_AUTH_TOKEN="$(pass show llm/gateway-key | head -n 1)" /home/me/.local/bin/claude -p hi
  ```

  Uma variável herdada que a inicialização remove aparece como `env -u <name>` no início. Com uma origem `env:` cuja variável está vazia, a simulação falha do mesmo jeito que a inicialização falharia.
- O `ccam add --api` confere uma origem `env:` na hora e avisa se a variável estiver vazia; uma origem `command:` só é executada na inicialização.
- O `ccam login` e o `ccam logout` recusam uma conta com chave de API, já que ela não tem login. O `ccam doctor` mostra o endpoint e a origem da chave dessa conta e avisa quando uma variável `env:` está vazia.
- O `ccam usage` mostra `no limits (API)` para ela. O `ccam next --auto`, o `--fallback` e o `ccam pick` só escolhem entre contas de assinatura, porque uma chave de API não tem limite de 5 horas nem limite semanal para comparar.
- Um `settings.json` compartilhado com um bloco `env` ou com `apiKeyHelper` vale para todas as contas do grupo, inclusive as contas com chave de API. Deixe as configurações de provedor fora das configurações compartilhadas ou coloque a conta com chave de API em um grupo sem `settings`.
- Uma chave ou um token fica com a conta dele: quando você inicia outra conta de dentro de uma sessão desta, o ccam não o repassa.

## Relacionados

- [Adicionar contas](/features/accounts)
- [Trocar de conta](/features/launch)
- [Referência de comandos](/docs/commands)
