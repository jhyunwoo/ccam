---
title: "Skills e plugins"
metaTitle: "Skills e plugins do ccam para o Claude Code"
description: "Instale os plugins do ccam para o Claude Code e veja o que cada skill e comando faz, quando usar e o que dizer ao Claude para iniciá-lo."
updated: 2026-12-22
order: 7
translation: machine
sourceHash: "834faec1b4ae"
---

O `ccam` é um comando que você digita em um terminal. Os plugins dele o levam para dentro do Claude Code, e assim você pode pedir com palavras simples: "qual conta tem espaço?", "use minhas outras contas para isso", "por que esta skill não aparece aqui?" O Claude então executa para você o comando `ccam` certo.

São três plugins. A maioria das pessoas precisa só do primeiro.

| Plugin | Para que serve | O que ele adiciona |
| --- | --- | --- |
| `ccam` | Trabalhar com suas contas de dentro do Claude Code | a skill `ccam`, `/ccam:usage`, `/ccam:switch`, `/ccam:ext`, `/ccam:agent-driven-development` e um aviso ao atingir um limite de uso |
| `ccam-agents` | Acompanhar os agentes que trabalham para a sua sessão | um painel ao lado da conversa, `/ccam-agents` |
| `ccam-herdr` | Usar o ccam no herdr ou no app Herdr | nomes de conta na barra lateral do herdr e nos terminais do app Herdr, conversas que voltam depois de uma reinicialização |

Uma skill é um conjunto de instruções que o Claude lê quando o seu pedido combina com ela, então você não precisa lembrar o nome. O que começa com `/` você digita. O Claude também pode iniciar sozinho o `/ccam:usage`, o `/ccam:ext` e o `/ccam:agent-driven-development` quando o pedido se encaixa. O `/ccam:switch` só roda quando você o digita.

## Qual devo usar?

| Você quer | Use |
| --- | --- |
| ver qual conta tem espaço | [`/ccam:usage`](#ccam-usage-see-every-account-s-usage), ou pergunte ao Claude |
| continuar esta conversa em outra conta | [`/ccam:switch`](#ccam-switch-continue-on-another-account) |
| pedir que suas outras contas façam partes de uma tarefa grande | [a skill `ccam`](#the-ccam-skill-ask-in-plain-words): "use minhas outras contas para isso" |
| executar um plano escrito, com uma revisão depois de cada tarefa | [`/ccam:agent-driven-development`](#ccam-agent-driven-development-carry-out-a-plan) |
| descobrir por que uma skill ou um servidor MCP não aparece em uma conta | [`/ccam:ext`](#ccam-ext-find-out-what-is-missing) |
| ver quais agentes estão rodando e com qual conta | [`ccam-agents`](#the-ccam-agents-plugin-watch-the-agents) |
| distinguir suas contas no herdr ou no app Herdr | [`ccam-herdr`](#the-ccam-herdr-plugin-names-and-restores) |

## Instalar os plugins

Primeiro você precisa do próprio ccam ([Instalar o ccam](/docs/install)), e o `ccam` precisa estar no `PATH` que o Claude Code enxerga. Os comandos abaixo exigem o Claude Code 2.1.292 ou mais recente; o `claude update` instala a versão mais nova.

### 1. Instalar

Inicie o Claude Code com o ccam, por exemplo `ccam work`, e digite isto no prompt dele:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Instale os outros dois só se quiser:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

```text
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

Você também pode instalar pelo shell. O ccam passa tudo o que vem depois do nome da conta para o Claude Code:

```sh
ccam work plugin install ccam --marketplace jhyunwoo/ccam
```

Uma sessão que já estava aberta pode não carregar o plugin até você iniciá-la de novo.

### 2. Ver quais contas têm o plugin

Contas que compartilham as extensões e o `settings.json` por meio de um grupo, como faz o grupo `default`, carregam todas um plugin instalado uma única vez. O `ccam ext` mostra quem o tem:

```console
$ ccam ext
Plugins
             personal  work     side
  ccam@ccam  default   default  -
```

`default` significa que a conta recebe o plugin desse grupo, e `account` significa que a conta o tem na própria pasta. `-` significa que ela não tem o plugin: inicie essa conta (`ccam side`) e instale lá também. `(off)` significa que ele está instalado, mas desativado; ative-o com `/plugin` em uma sessão dessa conta.

### 3. Atualizar ou remover

Para obter uma nova versão, digite `/plugin`, abra o plugin na aba **Installed** e escolha **Update now**, ou execute isto em um shell:

```sh
ccam work plugin update ccam@ccam
```

Os plugins vêm do mesmo repositório que o ccam, e uma skill nova pode usar uma opção nova do ccam, então execute também o `ccam update`.

Para remover um plugin, digite isto em uma sessão. Para desativá-lo por um tempo, use a aba **Installed**.

```text
/plugin uninstall ccam@ccam
```

Inicie a sessão de novo depois de uma atualização. Contas que compartilham o plugin por um grupo compartilham também essas mudanças: o que você atualiza, desativa ou remove em uma delas muda para todas.

## A skill ccam: peça em palavras simples

Esta é a skill mais usada, e você não a chama. O Claude a lê quando você fala das suas contas, de um limite de uso ou de trabalho em paralelo. Ela ensina ao Claude qual comando `ccam` responde à sua pergunta e quais ele deve deixar para você.

**Use quando**

- você vai começar algo grande e quer saber qual conta tem espaço para isso;
- uma tarefa é tão grande que esgotaria o limite de 5 horas desta conta;
- você tem vários trabalhos independentes, como testes para corrigir em três pacotes;
- você quer uma segunda opinião sobre uma alteração, dada por um agente que não viu a sua conversa;
- uma skill ou um servidor MCP funciona em uma conta, mas não em outra.

**O que dizer**

```text
Which of my accounts has the most room right now?
```

```text
Use my other accounts for this: review internal/api, internal/db and internal/web
separately, then give me one list of problems.
```

```text
Have an agent on another account review my uncommitted changes. It should only read.
```

No segundo e no terceiro pedido, o Claude inicia agentes com o [`ccam agent`](/features/agent). Cada um roda como outra das suas contas, na mesma pasta e com o mesmo modo de permissão da sessão, e o uso dele conta nessa conta. O Claude espera as respostas e as reúne.

**Antes de repartir o trabalho**

- **Deixe os agentes fazerem alterações.** Um agente não pode pedir permissão a você. No modo de permissão padrão, ele pode ler, mas não pode alterar arquivos nem rodar testes. Se ele precisar, mude antes a sua sessão para `acceptEdits` ou `auto` com Shift+Tab. No `acceptEdits`, um agente só executa os comandos que as suas regras `permissions.allow` permitem.
- **Saiba quais contas podem ajudar.** O ccam usa só contas do mesmo tipo: a partir de um assento Team ou Enterprise, outros assentos da mesma organização; a partir de um plano pessoal, os seus outros planos pessoais. Contas com chave de API não são usadas.
- **Confira os termos.** Executar trabalho em outro assento pode violar os termos da Anthropic. Leia antes as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts).

Para o Claude fazer isso sem que você peça a cada vez, escreva no seu `CLAUDE.md`:

```markdown
For big tasks, hand independent parts to my other accounts with `ccam agent`.
```

**Bom saber**

- Um agente não vê a sua conversa. O Claude escreve para ele uma tarefa que se entende sozinha; portanto, quanto mais claro você disser o que quer, melhor o resultado.
- Agentes que alteram o mesmo arquivo ao mesmo tempo sobrescrevem o trabalho um do outro. Peça partes que não se sobreponham.
- No herdr e no app Herdr, cada agente abre em um painel ou terminal próprio. Lá você pode responder às perguntas de permissão dele, e ele também pode rodar como a conta que você está usando.
- Repartir o trabalho tem um custo próprio de tempo e de uso. Para uma tarefa pequena, deixe o Claude fazer direto.
- A skill faz o Claude sugerir, em vez de executar, comandos que fazem login ou movem arquivos, como `ccam add`, `ccam login` ou `ccam migrate`. Ela também diz ao Claude que nunca ative a [troca automática de conta](/features/auto-switch) por você.

## /ccam:usage: ver o uso de todas as contas

O Claude consulta o uso de 5 horas e o semanal de todas as suas contas e diz, em uma ou duas frases, qual tem mais espaço, quais estão perto de um limite e quando esse limite reinicia.

**Use quando** você quiser conferir rápido sem sair da conversa: antes de uma tarefa longa, antes de passar trabalho para outras contas ou quando as respostas começam a mencionar um limite.

```text
/ccam:usage
```

**Bom saber**

- Para a tabela completa, digite `! ccam usage` no prompt do Claude Code ou execute `ccam usage` em um shell. Isso funciona também no limite, quando o Claude não consegue mais escrever um resumo.
- Para manter os números sempre à vista, coloque-os na [linha de status](/features/usage#usage-in-the-status-line).

## /ccam:switch: continuar em outra conta

Passa esta conversa para outra conta. Você continua de onde parou, com a conversa inteira.

**Use quando**

- esta conta atingiu o limite, ou está perto, e você não quer esperar o reinício;
- você começou uma conversa na conta errada e quer continuá-la na certa. A original fica na primeira conta, a menos que as duas contas compartilhem o histórico.

```text
/ccam:switch
/ccam:switch side
```

Depois digite `/exit` e execute isto na mesma pasta:

```sh
ccam next --continue
```

Se você não indicou uma conta, o ccam usa a próxima da ordem, mesmo que ela esteja quase cheia. Para ir para a que tem mais espaço, execute isto em vez disso:

```sh
ccam next --auto --continue
```

**Bom saber**

- Funciona também no limite, porque encerra o turno antes de enviar qualquer coisa ao Claude.
- Só você pode executá-lo. O Claude não consegue trocar de conta sozinho com este comando.
- O ccam pergunta antes quando a conta indicada fica fora da organização desta conversa, por exemplo um plano pessoal quando você trabalha em um assento Team.
- Com `relay = true` no `config.toml`, o ccam faz o `/exit` e o segundo comando por você no Linux e no macOS ([Relay](/features/next#relay)).
- Para uma conversa muito longa, o `ccam next --continue --brief` inicia uma nova a partir de um resumo, o que custa bem menos para a outra conta.

O plugin também avisa quando uma sessão para em um limite, com uma notificação na área de trabalho nos terminais que a aceitam. Veja [Continuar ao atingir o limite](/features/next#inside-claude-code).

## /ccam:ext: descobrir o que está faltando

O Claude verifica quais skills, comandos, plugins, servidores MCP e hooks cada conta carrega e de onde vem cada um. Depois diz o que está quebrado e qual comando corrige.

**Use quando**

- uma skill, um comando ou um servidor MCP funciona em uma conta, mas não em outra;
- você acabou de instalar algo e quer saber quais contas o receberam;
- um servidor MCP pede que você faça login de novo em uma conta.

```text
/ccam:ext
```

**Bom saber**

- Ele só olha. Para a lista completa, execute `ccam ext` em um shell. Para reparar links quebrados, execute `ccam doctor --fix`; para compartilhar um servidor que uma conta adicionou por conta própria, execute `ccam mcp import <account> <server>`.
- [Inspecionar extensões](/features/ext) explica cada coluna e cada problema que ele pode informar.

## /ccam:agent-driven-development: executar um plano

Executa um plano de implementação escrito, tarefa por tarefa, usando as suas outras contas. Para cada tarefa, um agente escreve o código, testa e faz o commit, e outro agente o revisa. Os problemas importantes são corrigidos e revisados de novo antes de a próxima tarefa começar, em até cinco rodadas. Os pequenos, e os que continuam abertos depois disso, ficam anotados para o final, quando mais um agente revisa o branch inteiro.

**Use quando**

- você tem um plano com várias tarefas que não dependem muito umas das outras;
- o trabalho é longo demais para o limite de uma conta;
- você quer cada etapa revisada por um agente que não a escreveu.

**Use outra coisa quando** ainda não há plano (peça ao Claude que escreva um antes), a alteração é pequena ou as tarefas são tão emaranhadas que precisam ser feitas de uma só vez. Uma revisão depois de cada tarefa gasta mais uso do que fazer tudo em uma conversa.

**Como usar**

1. Tenha um plano em um arquivo, em um repositório git com pelo menos um commit. Cada tarefa precisa de um título como `## Task 1: Add the parser`, com a palavra `Task` em inglês. Você pode pedir isso ao Claude: `Write an implementation plan to docs/plan.md, with a heading "## Task N: …" for each task.`
2. Leia o plano e corrija-o. Depois disso, o Claude trabalha nele sem perguntar a cada etapa.
3. Defina o modo de permissão como `acceptEdits`, `auto` ou `bypassPermissions` com Shift+Tab. Os agentes recebem o mesmo modo da sua sessão e, no modo padrão, não podem alterar arquivos. No `acceptEdits`, as contas também precisam de regras `permissions.allow` para os seus comandos de teste e de commit.
4. Inicie:

```text
/ccam:agent-driven-development docs/plan.md
```

**Bom saber**

- Ele trabalha em um git worktree separado ou em um branch, não no `main`, a menos que você concorde com isso.
- Ele para e pergunta antes de qualquer coisa que não possa ser desfeita, que envolva segurança ou que vá além do próprio branch, como um merge ou um push para um branch compartilhado, e quando o plano está confuso demais para seguir. Todo o resto ele decide sozinho. No fim, lista essas decisões e pergunta o que fazer com o branch.
- O progresso fica em `.ccam/add/` no seu repositório, que o git ignora. Para continuar depois de uma pausa, digite o mesmo comando na mesma pasta.
- Podem ajudar as mesmas contas da [skill `ccam`](#the-ccam-skill-ask-in-plain-words), e valem os mesmos termos.
- Quando nenhuma outra conta tem espaço, o subagente da própria sessão faz essa etapa.
- Ele é adaptado de uma skill do plugin superpowers (subagent-driven development). Você não precisa desse plugin.

## O plugin ccam-agents: acompanhar os agentes

Abre ao lado da conversa um painel que mostra, em árvore, os agentes que trabalham para esta sessão: agentes das suas outras contas, com a conta em que cada um roda, e os subagentes do próprio Claude Code. Cada um mostra o estado, há quanto tempo roda e a tarefa. A linha de status mostra quantos estão rodando.

**Use quando** você entrega trabalho a vários agentes ao mesmo tempo, ou executa um plano, e quer ver o que está acontecendo sem perguntar ao Claude.

```text
/ccam-agents
```

**Bom saber**

- O painel abre sozinho no primeiro agente quando o terminal tem pelo menos 144 colunas de largura. O comando o abre em qualquer largura.
- Ele exige uma versão do Claude Code compatível com mods. Sem isso, o `ccam agent --list` imprime os agentes que rodaram nas suas outras contas.
- [Painel de agentes](/docs/install#agents-pane) explica os símbolos.

## O plugin ccam-herdr: nomes e restauração

Para quem executa várias sessões lado a lado no herdr ou no app Herdr. A barra lateral do herdr mostra com qual conta cada sessão roda. O app Herdr guarda a conta como um rótulo no terminal, que o `hc get $HC_TERMINAL_ID` imprime; a barra lateral dele não a mostra. Depois de uma reinicialização, uma sessão que terminou pelo menos um turno volta como a mesma conta, na mesma conversa (não no app Herdr no Windows).

**Use quando** você mantém várias contas abertas ao mesmo tempo no herdr ou no app Herdr. Fora desses dois programas, ele não faz nada.

Não há comando para digitar: ele funciona a partir da próxima sessão que você iniciar com `ccam <name>`. [Usar o herdr e o app Herdr com o ccam](/guides/herdr) traz as versões necessárias e uma verificação de que ele funciona.

## Juntando tudo

**Antes de uma tarefa grande.** Digite `/ccam:usage`. Se esta conta está quase cheia, comece o trabalho em outra (`ccam side`) ou peça ao Claude que reparta o trabalho entre as suas outras contas.

**Um limite no meio do trabalho.** Digite `/ccam:switch`, depois `/exit` e execute `ccam next --auto --continue`. Para o ccam fazer tudo isso por você, leia antes sobre a [troca automática de conta](/features/auto-switch), inclusive o que dizem os termos da Anthropic.

**Uma funcionalidade que leva o dia todo.** Peça um plano ao Claude, leia-o e execute `/ccam:agent-driven-development`. Com o `ccam-agents` instalado, você acompanha o progresso no painel.

**Um servidor MCP novo que só uma conta tem.** Digite `/ccam:ext` e execute o comando que o Claude sugerir.

## Se uma skill não reage

1. Digite `/` e procure `ccam:` na lista. Se não houver nada, o plugin não está carregado: execute `ccam ext` em um shell e olhe a parte `Plugins`.
2. Inicie a sessão de novo. Um plugin instalado ou atualizado com a sessão aberta pode ainda não estar carregado.
3. Digite `! ccam version` no prompt do Claude Code. Se o comando não for encontrado, adicione a pasta do ccam ao seu `PATH` ([Instalar o ccam](/docs/install)) e inicie o Claude Code de novo.
4. Se o Claude faz o trabalho sozinho embora você queira que suas outras contas o façam, diga isso pelo nome: "use o `ccam agent`". Você também pode digitar `/ccam:ccam` para o Claude ler a skill.
5. Execute `ccam doctor`. Ele encontra links quebrados, logins e caminhos de plugin.
