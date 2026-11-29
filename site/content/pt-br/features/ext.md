---
title: "Inspecionar extensões"
description: "O ccam ext mostra quais skills, comandos, plugins, servidores MCP e hooks cada conta carrega, de onde vem cada um e o que está com problema."
updated: 2026-11-29
order: 16
translation: machine
sourceHash: "9f5705204b5f"
---

O `ccam ext` responde à pergunta: "Por que esta skill (ou este servidor MCP) funciona em uma conta e não na outra?" Para cada conta, ele lista as extensões que o Claude Code carrega e de onde vem cada uma: de um grupo de compartilhamento, da pasta da própria conta ou do projeto em que você está. Abaixo da tabela aparece o que impede uma extensão de carregar como você espera. O comando não altera nada.

## Uso

```sh
ccam ext
ccam ext work
```

O `ccam ext` mostra todas as contas lado a lado, e o `ccam ext work` mostra só `work` (pelo nome ou pelo número):

```console
$ ccam ext
Skills
          personal   work
  half    account !  -
  review  -          default

Commands
          personal  work
  deploy  default   default

MCP servers
       personal   work
  ctx  default !  default

Hooks (commands per event)
              personal     work
  PreToolUse  1 (default)  1 (default)

This project (/home/me/code/app):
  commands: ship
  MCP servers: fs

Sources: a group name (shared), account (its own folder), local (its own, for this folder only), - (not loaded); (off): installed, not turned on.
! personal: MCP server ctx is defined differently in group default's mcp.json and .claude.json
! personal: half: no SKILL.md, so Claude Code does not load it
```

Cada célula indica a origem do item naquela conta: o grupo de compartilhamento (`default`), `account` quando o item fica na pasta da própria conta, `local` para um servidor MCP que a conta tem só para esta pasta, ou `-` quando a conta não tem o item. Um plugin instalado, mas não ativado, mostra `(off)` depois da origem. O `!` marca um item com problema, explicado abaixo da tabela; os problemas que não pertencem a nenhuma conta, como servidores que só o `claude` simples tem, vêm por último, sem nome de conta.

```sh
ccam ext --json
```

O `--json` imprime o mesmo relatório para scripts (`accounts`, o projeto, `problems`), com `remote` nos servidores MCP que o Claude Code acessa pela rede. Sem nenhuma conta, ele imprime o relatório com `accounts: []`.

## O que ele lê

| Tipo | Onde | Origem mostrada |
| --- | --- | --- |
| Skills | cada pasta em `skills/` que tenha um `SKILL.md` | o grupo para o qual `skills/` aponta, ou `account` |
| Comandos, agentes | arquivos `.md` em `commands/` e `agents/`, com as subpastas como `folder/name` | o grupo, ou `account` |
| Plugins | `plugins/installed_plugins.json`, ativados ou desativados pelo `enabledPlugins` nas configurações da conta e do projeto; um plugin instalado para um único projeto só aparece nesse projeto | o grupo, ou `account`; `(off)` quando não está ativado |
| Servidores MCP | o `mcp.json` do grupo (quando o MCP é compartilhado), o `.claude.json` da conta (os servidores próprios dela e os que ela tem só para esta pasta) e os servidores dos plugins dela, como `plugin:<plugin>:<server>` | o grupo, `account` ou `local` |
| Hooks | `hooks` no `settings.json`, contados por evento | o grupo, ou `account` |
| Este projeto | `.claude/skills`, `.claude/commands`, `.claude/agents`, `.claude/settings.json`, `.claude/settings.local.json` e `.mcp.json` na pasta atual | listados uma vez; para uma conta que não marcou a pasta como confiável, os servidores do `.mcp.json` aparecem como problema |

## Problemas que ele aponta

- **Links quebrados**: um link em `skills/`, `commands/` ou `agents/` cujo destino não existe mais, ou uma pasta compartilhada (`skills`, `commands`, `agents`, `plugins`) que aponta para um lugar inexistente (repare com `ccam doctor --fix`, que recria uma pasta de grupo que esteja faltando).
- **Uma pasta de skill sem `SKILL.md`**: o Claude Code a ignora.
- **Um servidor MCP definido de formas diferentes em dois lugares**: no `mcp.json` do grupo e no `.claude.json` da conta, ou em um deles e no `.mcp.json` do projeto. Definições idênticas nos dois lugares (como as que o `mcp_strategy = "sync"` grava) não são problema. Para mover o servidor próprio de uma conta para o grupo, use `ccam mcp import <account> <server>`.
- **Um `installed_plugins.json` que não é JSON válido**, um plugin que o `enabledPlugins` não cita e um plugin cuja pasta não existe.
- **Servidores que só uma conta carrega**: um servidor que está só no `.claude.json` desta conta, e que as outras contas do grupo dela não carregam, e um servidor no escopo local da conta para esta pasta (o que o `claude mcp add` faz quando não recebe `-s user`). Cada um vem acompanhado do comando `ccam mcp import` que o compartilha. Os servidores do `~/.claude.json` do `claude` simples que nenhuma conta carrega vêm com o comando `ccam migrate --mcp`.
- **Um servidor de projeto aguardando aprovação**: a conta ainda não marcou a pasta como confiável, então o Claude Code pergunta uma vez e, até lá, os servidores do `.mcp.json` do projeto ficam esperando. O problema diz onde aprová-los: em `"enabledMcpjsonServers"`, no `settings.json` das contas do grupo de configurações ou no desta conta. A confiança dada ao worktree principal de um repositório git também vale para os outros worktrees dele.
- **Logins e conectores**: um servidor MCP que precisa de login nesta conta enquanto outra conta já fez login nele (um login vale para uma única conta; faça login com `/mcp`), e conectores do claude.ai que outra conta já usou e esta ainda não.

## Segurança e casos especiais

- O `ccam ext` não altera nada e não faz nenhuma solicitação de rede. Ele lê os nomes dos servidores e a contagem de hooks, nunca os valores de `env` nem os cabeçalhos das definições de MCP. Para verificar os logins, lê os nomes dos logins de MCP guardados no login de cada conta (no macOS, no Acesso às Chaves), nunca os tokens, e só nas contas que carregam um servidor que outra conta também carrega.
- Ele mostra o que está no disco. Um servidor bloqueado por configurações gerenciadas continua aparecendo; um plugin desativado nas configurações mostra `(off)`.
- Execute o comando na pasta do projeto para incluir a pasta `.claude` e o `.mcp.json` dele.

## Relacionados

- [Compartilhamento entre contas](/features/share)
- [Servidores MCP compartilhados](/features/mcp)
- [Verificar e reparar](/features/doctor)
