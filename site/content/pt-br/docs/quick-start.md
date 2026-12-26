---
title: "Configuração inicial"
metaTitle: "Configuração inicial: trocar de conta no Claude Code"
description: "Configure o ccam do zero: adicione suas contas do Claude Code, traga suas configurações, dê a cada uma um atalho como ccwork, ative o plugin e veja o uso."
updated: 2026-12-26
order: 2
translation: machine
sourceHash: "a786d54356d8"
---

Esta página parte de uma instalação nova e termina com contas que você troca digitando uma só palavra. Antes, [instale o ccam](/docs/install); ele precisa do Claude Code. Se você já usa o Claude Code, leia [Já usa o ~/.claude?](#already-using-claude), no fim desta página, antes de começar.

## 1. Adicione sua primeira conta

```sh
ccam add
```

O assistente pede um nome, como `personal` ou `work`, e pergunta quais itens a conta deve compartilhar com as suas outras contas e se deve criar um atalho (veja o passo 3). Depois, ele executa `claude auth login`, que abre o navegador para você fazer login. Em uma máquina remota, o navegador pode parar em uma página `http://localhost:…/callback` que não carrega; cole esse endereço no terminal, e o ccam conclui o login. Quando o login termina, aparece isto:

```console
✓ personal (me@example.com) added
  no shortcut (add one with `ccam shortcut personal ccpersonal`)
```

## 2. Traga as configurações que você já tem

Se você já usava o Claude Code, suas configurações, o `CLAUDE.md` e as extensões estão em `~/.claude`, e os servidores MCP estão em `~/.claude.json`. Depois da primeira conta, o assistente oferece copiar esses itens para o grupo compartilhado `default`, para que todas as contas os recebam. Se você recusou, ou adicionou a conta sem o assistente, execute o comando por conta própria:

```sh
ccam migrate
```

Nos dois casos, o ccam mostra o que vai copiar e pede confirmação antes. Ele só lê o `~/.claude`, nunca copia um login e deixa o histórico de conversas de fora, a menos que você adicione `--history`. Os detalhes estão em [copiar uma configuração existente](/features/share#copy-an-existing-setup).

## 3. Adicione a segunda conta

```sh
ccam add work
```

O assistente pula o nome, que você já informou na linha de comando, e mostra os grupos em que a conta pode entrar, com `default` marcado. Desta vez, dê à conta um atalho próprio, como `ccwork`, para iniciá-la com uma só palavra. Depois dos grupos, o assistente pergunta:

```console
 Create a shortcut command for work? [y/N]
 A command such as ccwork that opens Claude Code as this account.
```

Pressione `y` e digite um nome, ou pressione Enter para usar o sugerido:

```console
 Shortcut name [ccwork]: █
 a-z, 0-9, '.', '-' and '_'; Enter alone uses ccwork
```

Em seguida, faça login com a outra conta no navegador. O ccam confirma a conta e o atalho:

```console
✓ work (work@example.com) added
  shortcut: ccwork
```

## 4. Troque de conta

O `ccam work` inicia o Claude Code como a conta work. Se você pulou a pergunta do atalho, pode adicionar um a qualquer momento:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Agora, qualquer um destes comandos inicia o Claude Code como a conta work (`2` é o número dela no `ccam list`):

```sh
ccwork
ccam work
ccam 2
```

Executar só `ccam` abre o [painel](/features/dashboard): vá até uma conta com as setas ou digitando o número dela e pressione Enter. A página [Trocar de conta](/features/launch) mostra todas as formas de iniciar uma conta.

Tudo o que vem depois do atalho ou do nome da conta vai para o Claude Code sem alterações, então você continua usando as opções que já conhece:

```sh
ccwork --resume
ccam work -p "fix the failing test" --output-format json
cat error.log | ccwork -p "what caused this?"
```

## 5. Ative o plugin e a linha de status

Mais dois passos tornam mais fácil lidar com os limites de uso. Primeiro, instale o plugin do ccam dentro do Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

O plugin avisa quando uma sessão para em um limite de uso, registra o limite para que o ccam não escolha essa conta de novo cedo demais, adiciona o `/ccam:switch` e permite que o Claude passe partes de uma tarefa para as suas outras contas com `ccam agent`. Basta instalá-lo uma vez: o grupo `default` compartilha as extensões e o `settings.json`, então todas as contas dele recebem o plugin. O `ccam ext` mostra quais contas o carregam. [Skills e plugins](/docs/skills) explica para que serve cada skill e cada comando.

Depois, coloque o nome da conta e o uso dela na linha de status do Claude Code:

```sh
ccam statusline install
```

Agora a linha de status mostra, por exemplo, `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h` (uma barra e o tempo até o reinício para cada limite), e um limite não pega você de surpresa.

## 6. Escolha o que compartilhar

Por padrão, os servidores MCP, o `settings.json`, o `CLAUDE.md` global e as extensões (agentes, comandos, skills e plugins) são compartilhados entre as contas por meio do grupo `default`. O histórico de conversas, não. Adicione-o ao grupo se quiser continuar conversas de uma conta em outra:

```sh
ccam group set default --add history
```

Antes de alterar qualquer coisa, o ccam mostra o que vai mover em cada conta. Os detalhes estão em [compartilhamento entre contas](/features/share).

## 7. Acompanhe o uso e continue ao atingir o limite

```sh
ccam usage
ccam next --continue
```

O `ccam usage` mostra o uso de 5 horas e o uso semanal de todas as contas ([Uso de todas as contas](/features/usage)). Quando uma conta atinge o limite, o `ccam next --continue` abre a mesma conversa na próxima conta, e o `/ccam:switch` faz isso de dentro do Claude Code ([Continuar ao atingir o limite](/features/next)). No Linux e no macOS, a [troca automática de conta](/features/auto-switch) pode fazer isso por você. Em uma tarefa longa, o Claude também pode passar partes dela para as suas outras contas com o [`ccam agent`](/features/agent).

## Já usa o ~/.claude?

Registre essa pasta em vez de fazer login de novo:

```sh
ccam import
```

A pasta continua onde está, e o `claude` simples funciona como antes.
