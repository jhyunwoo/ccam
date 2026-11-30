---
title: "CLAUDE_CONFIG_DIR explicado"
description: "O que o CLAUDE_CONFIG_DIR faz no Claude Code, o que fica na pasta, onde o macOS guarda o login e quais arquivos as contas podem compartilhar."
updated: 2026-11-29
order: 4
translation: machine
sourceHash: "e6982b4bbd14"
---

O `CLAUDE_CONFIG_DIR` diz ao Claude Code qual pasta usar no lugar do `~/.claude`. Tudo o que é específico de uma conta fica nela: o login, as configurações, os servidores MCP, os plugins e o histórico de conversas. Basta apontar a variável para pastas diferentes para ter contas separadas.

```sh
CLAUDE_CONFIG_DIR=~/.claude-work claude
```

## O CLAUDE_CONFIG_DIR tem suporte oficial?

Sim. A lista de [variáveis de ambiente](https://code.claude.com/docs/en/env-vars) do Claude Code inclui essa variável como a forma de trocar a pasta de configuração, "útil para executar várias contas lado a lado", e o [guia de autenticação](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts) a usa para fazer login com várias contas. Você pode defini-la no shell ou nas configurações de usuário, mas não nas configurações de um projeto.

## O que fica dentro da pasta?

Verificado com o Claude Code 2.1.309:

| Caminho | Conteúdo | Pode ser compartilhado |
| --- | --- | --- |
| `.credentials.json` | Tokens de login (Linux, Windows), tokens OAuth de MCP | Não |
| `.claude.json` | Dados da conta, servidores MCP de usuário, estado de cada projeto | Não (os servidores MCP, à parte) |
| `settings.json` | Permissões, hooks, modelo, linha de status, plugins | Sim |
| `CLAUDE.md` | Instruções globais | Sim |
| `agents/`, `commands/`, `skills/`, `plugins/` | Extensões | Sim |
| `projects/` | Conversas em arquivos `.jsonl`, memória de cada projeto | Sim |
| `history.jsonl` | Histórico de prompts | Sim |
| `sessions/`, `shell-snapshots/`, `cache/` e outros | Estado de execução | Não |

## O que costuma causar confusão?

**Sem `CLAUDE_CONFIG_DIR`, o `.claude.json` não fica dentro do `~/.claude`.** Nesse caso, o Claude Code o guarda em `~/.claude.json`, ao lado da pasta. Se você passar a usar `CLAUDE_CONFIG_DIR=~/.claude`, o Claude Code vai procurar `~/.claude/.claude.json` e não vai encontrar a sua conta. O `ccam import` resolve isso criando um link entre os dois. Se o `~/.claude` já tiver um `.claude.json` próprio, de uma execução anterior com `CLAUDE_CONFIG_DIR=~/.claude`, o ccam deixa os dois arquivos como estão e avisa, porque só você sabe qual é o certo.

**No macOS, o login fica no Acesso às Chaves, e não na pasta.** O Claude Code o guarda com o nome `Claude Code-credentials`. Quando o `CLAUDE_CONFIG_DIR` está definido, o nome ganha no fim um `-` seguido dos 8 primeiros dígitos hexadecimais do SHA-256 do caminho da pasta. O nome da conta do item no Acesso às Chaves é `$USER`. Assim, cada pasta tem um item próprio no Acesso às Chaves, e uma pasta movida ou renomeada perde o login; é por isso que, no macOS, o `ccam rename` mantém o nome da pasta. Se o Acesso às Chaves recusar a gravação, o Claude Code recorre ao `.credentials.json` da pasta, como descreve [a documentação dele](https://code.claude.com/docs/en/authentication#credential-management).

**Nem todo login fica na pasta.** Um login do Claude Console sem chave de API fica guardado fora dela, então pastas separadas não conseguem manter separados dois logins desse tipo. Os logins do claude.ai e as chaves de API ficam guardados em cada pasta.

## Onde fica a pasta no Windows?

Por padrão, em `%USERPROFILE%\.claude`. O login fica no `.credentials.json` dentro dela ou, se o Claude Code estiver configurado para isso, no Gerenciador de Credenciais do Windows, com um nome derivado do caminho da pasta, como no macOS. Para cada conta extra, aponte o `CLAUDE_CONFIG_DIR` para outra pasta, do mesmo jeito que no Linux e no macOS.

## As pastas podem compartilhar arquivos?

Links simbólicos funcionam: o Claude Code lê e grava por meio de um `settings.json` ou de uma pasta `projects/` que seja um link, e mantém o link no lugar. A exceção são os servidores MCP, que dividem o `.claude.json` com o login; em vez de criar um link, passe esses servidores com `--mcp-config`.

O ccam se apoia exatamente nessas regras. Veja em [compartilhamento](/features/share) como ele cria os links entre as pastas e, no [guia de várias contas](/guides/multiple-claude-code-accounts), a visão geral.
