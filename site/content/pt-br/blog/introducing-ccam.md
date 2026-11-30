---
title: "Conheça o ccam"
description: "Por que o ccam existe, o que ele faz por quem tem várias contas do Claude Code e como ele faz isso sem atrapalhar."
updated: 2026-11-29
order: 1
translation: machine
sourceHash: "1c216080e7ca"
---

O ccam é uma pequena ferramenta de linha de comando para quem usa mais de uma conta do Claude Code no mesmo computador: uma conta pessoal e outra de trabalho, ou várias contas para um projeto longo.

## O problema

O Claude Code aceita várias contas por meio do [`CLAUDE_CONFIG_DIR`](/guides/claude-config-dir): uma pasta por conta. Na prática, cada pasta é uma ilha. Configurações, `CLAUDE.md`, servidores MCP, agentes e skills precisam ser configurados de novo em cada pasta e mantidos em sincronia à mão. As conversas ficam onde começaram. E, quando uma conta atinge o limite de uso, você só descobre ao tentar usá-la.

## O que o ccam faz

- O `ccam add` cria a pasta, inicia o login e, se você quiser, dá à conta um atalho com o nome que você escolher, como `ccwork`.
- O `ccam work` e o `ccwork` iniciam o Claude Code como essa conta e repassam todos os argumentos sem alterações.
- Servidores MCP, configurações, `CLAUDE.md` e extensões são compartilhados por meio de links, item por item e conta por conta. Os logins nunca são compartilhados.
- O `ccam usage` mostra o uso de 5 horas e o uso semanal de todas as contas; o `ccam next --continue` retoma a conversa na próxima conta.

## Sem atrapalhar

Uma ferramenta que você executa antes de cada sessão não deveria custar nada que você perceba. O ccam lê um arquivo de configuração, verifica cada link compartilhado com uma ou duas chamadas de sistema e depois se substitui pelo `claude`. Isso acrescenta cerca de 4 milissegundos e, por padrão, o ccam não fica rodando enquanto você trabalha.

Ele também cuida bem dos seus arquivos. Toda alteração no compartilhamento mostra um plano antes de começar e guarda os originais em uma pasta de backup. O `ccam doctor` verifica links, permissões e logins, e repara o que dá para reparar com segurança.

## Experimente

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add
```

A [configuração inicial](/docs/quick-start) mostra passo a passo como adicionar duas contas, e o guia [como usar várias contas do Claude Code](/guides/multiple-claude-code-accounts) explica a abordagem com e sem o ccam.

O ccam é de código aberto e não oficial: não tem afiliação com a Anthropic nem endosso dela. Os termos que valem para cada conta definem se você pode usar mais de uma. Comentários e traduções são bem-vindos no [GitHub](https://github.com/jhyunwoo/ccam).
