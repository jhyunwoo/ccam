---
title: "ccam comparado com aliases de shell"
description: "Aliases de shell com CLAUDE_CONFIG_DIR e o ccam lado a lado, recurso por recurso, para quem usa várias contas do Claude Code."
updated: 2026-10-26
order: 1
translation: machine
sourceHash: "c30d84bceba0"
---

Um alias de shell para cada conta é o jeito mais simples de usar várias contas do Claude Code. O ccam faz a mesma coisa por baixo dos panos e acrescenta compartilhamento, troca de conta e acompanhamento do uso.

## A configuração com aliases

Adicione uma linha para cada conta extra no `~/.bashrc` ou no `~/.zshrc`, abra um terminal novo e execute o alias uma vez para fazer login:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

O `claude` continua sendo a sua primeira conta, e o `claude-work` inicia a segunda. É o método que a [documentação do Claude Code descreve](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts).

## A configuração com o ccam

Instale o ccam e adicione a conta, neste exemplo já com um comando de atalho próprio:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add work --shortcut ccwork
```

O `ccam work` e o `ccwork` iniciam a conta, e os dois também funcionam em scripts.

## Lado a lado

| | Alias de shell | ccam |
| --- | --- | --- |
| Logins separados | Sim | Sim |
| Configuração de cada conta | Editar o `~/.bashrc` e fazer login | `ccam add` |
| Funciona em scripts e outros programas | Não, aliases só existem no shell | Sim, `ccam work` e atalhos como `ccwork` são comandos de verdade |
| Configurações, `CLAUDE.md` e extensões compartilhados | Copiar ou criar links à mão | Sim, escolhidos item por item, com backups |
| Servidores MCP compartilhados | À mão, conta por conta | `ccam mcp add` uma única vez |
| Continuar uma conversa em outra conta | Não | `ccam next --continue` |
| Uso de todas as contas | Não | `ccam usage` |
| Escolher a conta com mais espaço | Não | `ccam next --auto` |
| Executar de novo um job `-p` como outra conta ao atingir o limite | Não | `ccam --fallback` |
| Uma conta para cada pasta de projeto | Não | `ccam folder` |
| Nome da conta na linha de status | Não | `ccam statusline install` |
| Reparar links quebrados | À mão | `ccam doctor --fix` |
| Software extra | Nenhum | Um único binário estático |

Escolha aliases se você tem duas contas e não quer compartilhar nada entre elas. Escolha o ccam se quer que as contas funcionem como uma única configuração. Dá para começar com aliases e passar para o ccam depois: o `ccam import` registra as pastas `~/.claude-*` que você já tem, no lugar onde elas estão.

[Como usar várias contas no mesmo computador](/guides/multiple-claude-code-accounts) explica as duas abordagens passo a passo, e [o ccam e outras ferramentas de troca de conta](/compare/account-switchers) compara o ccam com ferramentas que trocam um único login.
