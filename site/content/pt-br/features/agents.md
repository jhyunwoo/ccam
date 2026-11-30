---
title: "Sessões em segundo plano de todas as contas"
description: "O ccam agents reúne em uma tabela os agentes em segundo plano e as sessões abertas do Claude Code de todas as suas contas, e o ccam attach abre uma pelo ID."
updated: 2026-11-29
order: 14
translation: machine
sourceHash: "39ba698776aa"
---

O Claude Code guarda as sessões em segundo plano (`claude --bg`, a visão de agentes) separadas por conta: o `claude agents` só mostra as sessões da conta com que está rodando. O `ccam agents` consulta todas as contas de uma vez e lista as sessões juntas, e o `ccam attach <id|name>` abre uma sessão em segundo plano como a conta que a iniciou, seja ela qual for.

## Uso

### Iniciar uma sessão em segundo plano

```sh
ccam work --bg "fix the flaky test"
```

O `--bg` é uma opção do próprio Claude Code. O ccam a repassa como qualquer argumento que vem depois do nome da conta, então a sessão roda em segundo plano como `work`.

### Listar as sessões de todas as contas

```sh
ccam agents
ccam agents --all
ccam agents --json
```

O `ccam agents` consulta todas as contas ao mesmo tempo e lista as sessões delas em uma única tabela, das mais recentes para as mais antigas:

```console
$ ccam agents
Account   ID        Name   State           Folder      Started
work      -         -      open (busy)     ~/code/web  just now
personal  49ec0028  probe  blocked, idle   ~/code/app  12m ago
Open a background session with `ccam attach <id>`.
```

A coluna `State` mostra o estado da sessão em segundo plano (`working`, `blocked`, `done`, `failed`, `stopped`) e o que o processo dela está fazendo (`busy`, `waiting`, `idle`); uma sessão interativa aberta aparece como `open`.

O `--all` lista também as sessões em segundo plano concluídas, com falha ou interrompidas. O `--json` imprime as sessões em JSON, para scripts, cada uma com a `account` a que pertence.

### Abrir uma sessão

```sh
ccam attach 49ec0028
ccam attach 49ec
ccam attach probe
```

O `ccam attach <id|name>` abre uma sessão em segundo plano como a conta que a iniciou. Basta um prefixo do ID que não se repita em outra sessão, como na segunda linha. Uma palavra que não é prefixo de ID é comparada com os nomes das sessões, sem diferenciar maiúsculas de minúsculas, como na terceira.

Tudo o que vem depois do ID vai para o `claude attach` sem alterações, inclusive as opções: `ccam attach 49ec --dry-run` entrega o `--dry-run` ao Claude Code. Para imprimir o comando em vez de executá-lo, coloque o `--dry-run` antes do ID (`ccam --dry-run attach 49ec` ou `ccam attach --dry-run 49ec`).

## Como funciona

1. Para cada conta, o ccam executa `claude agents --json` (com `--all`, se você usou essa opção) com o `CLAUDE_CONFIG_DIR` da conta, em paralelo e com um tempo limite de 15 segundos para cada uma. Isso lê a lista de sessões da própria conta e não inicia o serviço em segundo plano do Claude Code.
2. Cada entrada recebe o nome da conta, e a lista é ordenada pelo horário de início, da sessão mais recente para a mais antiga. Uma conta que não responde é citada na saída de erro padrão e fica de fora da lista; nesse caso, o ccam sai com o código 1, para que um script não confunda uma falha com uma lista vazia.
3. O `ccam attach` procura `jobs/<id>` na pasta de cada conta, onde o Claude Code guarda as sessões em segundo plano, e executa `claude attach <id>` como essa conta, do mesmo jeito que o `ccam <name>` inicia o Claude Code. Uma palavra que não é prefixo de ID é comparada com os nomes das sessões sem diferenciar maiúsculas de minúsculas; uma palavra que parece um ID nunca é tratada como nome.

## Segurança e casos especiais

- Os IDs das sessões em segundo plano pertencem a uma conta: o `claude attach` executado como outra conta não os encontra, e é isso que o `ccam attach` resolve.
- Se sessões de duas contas tiverem o mesmo prefixo de ID ou a mesma palavra no nome, o `ccam attach` lista essas sessões e pede um ID ou um nome mais longo.
- O ccam passa os servidores MCP compartilhados ao Claude Code com `--mcp-config=<file>` em um único argumento, que o `claude agents` e o `claude attach` aceitam; as sessões em segundo plano continuam usando esse arquivo quando reiniciam.
- O serviço em segundo plano de uma conta com chave de API pega a chave do shell que o iniciou. Inicie pelo ccam a primeira sessão em segundo plano de uma conta assim (`ccam gw --bg …`), para que o serviço receba a chave.

## Relacionados

- [Trocar de conta](/features/launch)
- [Escolher uma conta para scripts](/features/pick)
- [O painel](/features/dashboard)
