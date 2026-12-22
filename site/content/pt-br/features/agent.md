---
title: "Subagentes em outras contas"
description: "O ccam agent executa parte de uma tarefa do Claude Code em outra conta sua e devolve a resposta do Claude: uma tarefa longa aproveita o uso de várias contas."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "9e994d2f3275"
---

Os subagentes do próprio Claude Code rodam como a conta da sessão que os inicia e, por isso, gastam o uso dessa conta. O `ccam agent "<task>"` executa uma tarefa com `claude -p` na mesma pasta, mas como outra das suas contas, e imprime a última resposta do Claude. Chamado de dentro de uma sessão do Claude Code, ele funciona como um subagente que gasta o uso de outra conta. Assim, uma tarefa longa pode continuar além do ponto em que a conta da própria sessão já teria esgotado o uso. Dentro do [herdr ou do app Herdr](/guides/herdr), ele pode rodar em vez disso em um painel ou terminal próprio, onde você o acompanha e responde às solicitações de permissão dele ([No herdr](#in-herdr)).

## Uso

O Claude Code executa o comando pela ferramenta Bash. Com o [plugin do ccam](/docs/install#claude-code-plugin) instalado, basta pedir com palavras simples, por exemplo "use minhas outras contas para partes desta tarefa", ou colocar esse pedido no seu CLAUDE.md. A skill do plugin orienta o Claude Code a iniciar cada agente em segundo plano, a escrever uma tarefa que se entenda sem o resto da conversa e a dar aos agentes que editam arquivos uma parte própria da tarefa ou um git worktree próprio.

### Dar uma tarefa a um agente

```sh
ccam agent "find why TestParse fails and fix it; reply with what you changed"
ccam agent --json < task.md
```

O `ccam agent "<task>"` executa a tarefa com `claude -p` nesta pasta como outra conta e espera até ela terminar. As palavras que vêm depois das opções formam uma única tarefa; quando não há nenhuma, o ccam lê a tarefa da entrada padrão, como na segunda linha. A última resposta do Claude vai para a saída padrão, e as linhas que começam com `ccam:` vão para a saída de erro padrão e indicam a conta e a sessão:

```console
$ ccam agent "summarize what internal/usage does"
ccam: agent runs as work (12% of its 5 hours used); session 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
internal/usage looks up the 5-hour and weekly usage of every account …
ccam: agent finished as work; follow up with: ccam agent --resume 7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

Com `--json`, o comando imprime `{account, session_id, result, is_error, accounts}` no lugar disso, e `accounts` lista todas as contas em que a tarefa rodou.

Códigos de saída: o do próprio claude (`0` quando o agente terminou), `75` (`EX_TEMPFAIL`) quando nenhuma conta além da que chamou tem espaço (com `--pane`, quando nenhuma conta tem) e `1` para outros erros, como um agente tentando iniciar outro.

**Assentos dos planos Team e Enterprise.** O `ccam agent` escolhe a conta sozinho. Dentro de uma mesma organização Claude Team ou Enterprise, ele executa a tarefa em outro assento, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com ele.

### Escolher o modelo

```sh
ccam agent --model opus -- "-v breaks the parser: find out why"
```

O `--model` define o modelo com que o agente roda, e a janela semanal desse modelo também passa a contar na escolha da conta. Sem essa opção, o agente usa o modelo padrão da conta. Quando a tarefa começar com `-`, coloque-a depois de `--`, para que o ccam não a leia como uma opção.

### Continuar a conversa de um agente

```sh
ccam agent --resume 7f3c9a2e-… "now add a test for it"
```

O `--resume <id>` continua a conversa de um agente anterior com uma nova tarefa. O id é o da sessão indicada na primeira e na última linha `ccam:` do agente. O ccam executa essa continuação na pasta em que o agente rodou, como a conta que o executou, se ela ainda tiver espaço, ou então como outra ([Como funciona](#how-it-works), passo 5).

### Mudar a conta que executa o agente

```sh
ccam agent --strategy expiring "…"
ccam agent --wait=1h "…"
```

O `ccam agent` escolhe a conta do mesmo jeito que o [`ccam pick`](/features/pick) e aceita as mesmas opções:

- `--max-usage <1-100>`: as contas abaixo desse uso vêm primeiro. Sem essa opção, vale o `auto_max_usage` ou, se ele não estiver definido, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: a [regra de escolha](/docs/account-selection#choosing-by-usage). Sem essa opção, vale o `auto_strategy` ou, se ele não estiver definido, `headroom`.
- `--cross-org`: também roda como contas de outras organizações. Sem essa opção, quem decide é o `cross_org`, que fica desativado a menos que você o defina.
- `--wait[=<duration>]`: quando nenhuma conta tem espaço, espera a primeira reiniciar em vez de sair com o código 75, por no máximo 5 horas ou pelo tempo que você informar depois do `=`, como na segunda linha.

### Simular a escolha

```sh
ccam --dry-run agent "…"
```

O `--dry-run` imprime a conta que o ccam escolheria e o comando que executaria, sem executá-lo.

### Executar um plano inteiro em outras contas

A skill `/ccam:agent-driven-development` do plugin do ccam executa um plano de implementação como o desenvolvimento orientado por subagentes do superpowers: um implementador para cada tarefa, uma revisão depois de cada tarefa e uma revisão geral no fim. A diferença é que inicia cada um deles com o `ccam agent`, de modo que o uso do plano se espalha pelas suas outras contas, e não fica só na conta da sessão. Para corrigir o que uma revisão encontra, ela retoma o mesmo agente com `--resume`, e o agente mantém a conversa. Quando nenhuma conta tem espaço (código de saída 75), ela faz só esse trabalho com o subagente da própria sessão. Instale o plugin como descrito em [Plugin do Claude Code](/docs/install#claude-code-plugin) ou, se você já o tem, [atualize-o](/docs/skills#3-update-or-remove).

### Acompanhar os agentes

```sh
ccam agent --list
ccam agent --list --session "$CLAUDE_CODE_SESSION_ID"
ccam agent --list --json
```

O `ccam agent --list` mostra os agentes das últimas 24 horas, mais os que ainda estão rodando, não importa há quanto tempo começaram, do mais recente para o mais antigo: a conta, o estado, quando começou e a tarefa, que é a primeira linha da tarefa que você deu, cortada em 80 caracteres.

```console
$ ccam agent --list
Account  State               Started  Task
work     running pane w1:p4  3m ago   Task 4: add the --list flag to ccam agent
work     running             8m ago   Review task 3: spec compliance and code quality
side     moved               12m ago  Review task 3: spec compliance and code quality → work
side     done                42m ago  Task 3: record the title and the caller session
work     failed              1h ago   Task 2: print the agent state in a table
```

Os estados são:

- `starting`: um agente iniciado com `--pane` está abrindo o Claude Code dele no painel e ainda não assumiu a tarefa.
- `running`: o agente está trabalhando. Um agente em um painel do herdr ou em um terminal do app Herdr mostra `pane <id>` depois do estado, como na primeira linha acima.
- `waiting`: a conta dele atingiu o limite de uso e nenhuma outra tem espaço, então ele espera uma reiniciar (`--wait`).
- `done`: terminou.
- `failed`: terminou com um erro, ou não restou nenhuma conta para continuar.
- `moved`: a conta dele atingiu o limite de uso e a conversa continuou em outra conta. A coluna da tarefa termina em `→ <account>`, e a execução que continua é uma linha própria, como a segunda linha `work` acima.
- `stopped`: a execução foi interrompida, ou o `ccam agent` dela foi encerrado à força.

O `--session <id>` limita a lista aos agentes que aquela sessão do Claude Code iniciou, não importa há quanto tempo, e pode ser repetido; o `$CLAUDE_CODE_SESSION_ID` é o id da sessão que executa o comando. Sem agentes, o comando imprime `No agents for this session.` e, sem `--session`, `No agents in the last 24 hours.` O `--json` imprime uma lista de objetos (`[]` quando não há nenhum) com as chaves `session_id`, `account`, `caller`, `caller_session`, `title`, `cwd`, `state`, `moved_to`, `follows`, `pane`, `started_at` e `ended_at` (vazio enquanto o agente roda ou espera, ou quando ele foi encerrado à força). O `follows` é o id da sessão da execução que esta continua: aquela da qual ela seguiu em um limite de uso ou a que o `--resume` indicou; fica vazio em uma primeira execução. O `pane` é o painel do herdr, ou o terminal do app Herdr, de um agente iniciado com `--pane`, e fica vazio em qualquer outro:

```json
[
  {
    "session_id": "7f3c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f",
    "account": "work",
    "caller": "main",
    "caller_session": "c0ffee00-1111-4222-8333-444455556666",
    "title": "Task 4: add the --list flag to ccam agent",
    "cwd": "/home/me/project",
    "state": "running",
    "moved_to": "",
    "follows": "",
    "pane": "",
    "started_at": "2026-12-05T00:27:10Z",
    "ended_at": ""
  }
]
```

Dentro do Claude Code, o plugin `ccam-agents` mostra essa lista, para esta sessão, em um painel ao lado da conversa, como uma árvore com os próprios subagentes do Claude Code e com cada execução que continua outra logo abaixo dela, e o número de agentes rodando na linha de status; consulte [Painel de agentes](/docs/install#agents-pane).

## No herdr

O [herdr](https://github.com/ogulcancelik/herdr) é um multiplexador de terminal para agentes de programação, e o app Herdr é um app de desktop para rodá-los ([Usar o herdr e o app Herdr com o ccam](/guides/herdr)). A partir de uma sessão do Claude Code em um painel do herdr ou em um terminal do app Herdr, o `--pane` executa o agente como um Claude Code interativo em um novo painel ao lado do seu (no app Herdr, um terminal auxiliar sob a sua sessão), para você acompanhar o trabalho dele e responder às solicitações de permissão:

```sh
ccam agent --pane "review the parser change; reply with what is wrong"
ccam agent --pane --json < task.md
```

O painel abre sem tomar o foco, e a barra lateral do herdr o chama de `claude · <account> · agent`; o [plugin ccam-herdr](/guides/herdr) não é necessário para isso. Outros agentes da mesma sessão se empilham abaixo do painel de agente aberto mais recente, então o seu próprio painel estreita uma vez. No app Herdr, a barra lateral mostra o agente como uma linha auxiliar com o nome da conta dele, e você clica na linha para acompanhá-lo. As linhas da saída de erro padrão indicam o painel:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as side in herdr pane w1:p4; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in pane w1:p4 is waiting for you
The change drops the last token of every line …
ccam: agent finished as side; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

A segunda linha aparece quando o agente para em uma solicitação de permissão, e a terceira é a última resposta do agente. No app Herdr, as duas primeiras linhas indicam o terminal em vez do painel.

- **A conta.** O ccam a escolhe como o [`ccam pick`](/features/pick), com as mesmas opções de acima, e a conta da sessão que o chamou também é uma candidata. Quando é ela, a saída de erro padrão diz `(this session's account)`. Outras pastas logadas na mesma conta do Claude continuam de fora, e outras organizações também, a menos que você use `--cross-org`. Sem `--pane`, o `ccam agent` continua nunca rodando como a conta que o chamou. O agente recebe o modo de permissão e o nível de esforço da sessão que o chamou e nada além disso, como [abaixo](#how-it-works).
- **Solicitações de permissão.** Você as responde no painel. Quando o agente para em uma, o herdr mostra a notificação `ccam: agent on <account> needs you`, e o ccam imprime `ccam: the agent in pane <pane> is waiting for you`. O app Herdr marca a aba do terminal como precisando de você, em vez de mostrar uma notificação. O Claude Code que chamou o agente não responde por você.
- **Perguntas sobre a tarefa.** O agente roda sem a ferramenta AskUserQuestion, então escreve uma pergunta assim na resposta dele, que volta para a sessão que o chamou como resultado. Essa sessão responde com `--resume`.
- **Quando termina.** O ccam espera o turno do agente terminar e então encerra o Claude Code do agente; apertar Esc no painel para interromper o agente não é um fim, então o ccam continua esperando a próxima resposta dele. O painel continua aberto e mostra uma linha do ccam sobre como o agente terminou, depois a última resposta do agente. A saída é a mesma de quando não se usa `--pane`, e o `--json` acrescenta o painel: `{account, session_id, result, is_error, accounts, pane}`. No app Herdr, o ccam remove o terminal depois que o agente respondeu ou continuou como outra conta em um limite de uso, e o deixa depois de uma execução que falhou ou foi interrompida, para você poder ler no terminal o que aconteceu.
- **Continuar a conversa.** O `ccam agent --pane --resume <id> "<follow-up>"` reabre a conversa no mesmo painel quando esse painel ainda está aberto e o shell dele está no prompt. Se você fechou o painel ou iniciou outro programa nele, o ccam abre um novo painel no lugar. O ccam não fecha um painel do herdr quando o agente termina. Feche um com `herdr pane close <pane>` quando terminar de usá-lo; o ccam só mexe nos painéis que ele abriu. O app Herdr sempre abre um novo terminal para uma continuação.
- **No limite de uso,** a conversa continua em outra conta, como acontece sem `--pane`: no mesmo painel quando o shell dele volta ao prompt e, caso contrário, em um novo painel (sempre em um novo terminal no app Herdr). Depois que o `--wait` espera o reinício de uma conta, ela continua sempre em um novo painel, porque você pode ter usado o painel antigo nesse meio-tempo.
- **Quando o painel não consegue iniciar o ccam (herdr).** O ccam inicia o agente digitando um comando `ccam` curto no shell do painel, então o `ccam` precisa estar no `PATH` desse shell. Quando o painel não o inicia, o ccam fecha o painel que abriu para esta execução (um painel que o `--resume` reaproveitou continua aberto), explica o motivo na saída de erro padrão e executa a tarefa em segundo plano. Quando o ccam iniciou no painel mas o herdr não reconhece o Claude Code do agente, o ccam o encerra, fecha o painel e sai com `1`. Quando o ccam falhou no painel antes de o Claude Code rodar, por exemplo porque o `claude` não foi encontrado, o painel continua aberto com esse erro, e o ccam sai com `1`. O app Herdr inicia o ccam pelo caminho completo, sem shell, então lá o ccam não precisa estar em nenhum PATH. As falhas terminam do mesmo jeito: o terminal que não iniciou o ccam é removido e a tarefa roda em segundo plano, e um terminal em que o ccam ou o Claude Code falhou continua para você ler.
- **Fora do herdr e no Windows.** O `--pane` fora de um painel do herdr e de um terminal do app Herdr sai com `2`. No Windows, ele executa o agente em segundo plano e avisa isso na saída de erro padrão, já que lá um Claude Code só pode ser encerrado à força.

Com o [plugin do ccam](/docs/install#claude-code-plugin) instalado, a skill dele e o `/ccam:agent-driven-development` acrescentam `--pane` aos agentes que iniciam sempre que o Claude Code roda dentro do herdr ou do app Herdr, e fecham os painéis do herdr que abriram quando terminam de usá-los (o ccam remove sozinho um terminal do app Herdr). Se você já tem o plugin, [atualize-o](/docs/skills#3-update-or-remove).

## Como funciona

1. **A conta que chama fica de fora.** A conta da qual o `ccam agent` é chamado (a da sessão que o ccam iniciou ou, se não houver, a da pasta que `CLAUDE_CONFIG_DIR` indica ou, em último caso, a que esta pasta inicia) nunca executa o agente, exceto com [`--pane`](#in-herdr), nem outra pasta logada na mesma conta do Claude, que compartilha os limites dela. O agente fica na [organização](/docs/account-selection#staying-in-one-organization) da conta que chama, a menos que o `--cross-org` diga o contrário.
2. **A escolha segue o `ccam pick`.** O uso é consultado do mesmo jeito que no [`ccam pick`](/features/pick), e agentes iniciados com até 2 minutos de diferença entre si recebem contas diferentes enquanto houver contas suficientes com espaço.
3. **O agente roda com as permissões da sessão, nunca com mais.** Em um `claude -p`, não há ninguém para autorizar o uso de uma ferramenta; por isso, o agente recebe o modo de permissão e o nível de esforço da sessão que o chamou. Quando o comando é executado direto em um terminal, valem o modo padrão do Claude Code e as regras de permissão das suas configurações. O `ccam agent` não tem nenhuma opção que conceda mais permissões.
4. **No limite de uso, a conversa continua em outra conta.** Quando a conta do agente atinge o limite, o ccam registra o limite como o [hook do plugin](/features/usage#the-limit-record) faria e continua a mesma conversa como a conta com mais espaço: o Claude Code copia a conversa para lá (`--resume <file> --fork-session`), com a primeira mensagem "Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete." Cada conta é tentada uma vez.
5. **Toda conversa de agente fica registrada** em `~/.local/state/ccam/agent/<session id>.json` (por 30 dias): a conta, a pasta, o título da tarefa, a conta e a sessão do Claude Code que o chamaram, o estado, a sessão que ela continua (`follows`, quando segue de outra execução), o painel do herdr ou o terminal do app Herdr em que ele roda (`--pane`), e quando começou e terminou. Enquanto o agente roda, o `ccam agent` dele mantém um arquivo de bloqueio, `<session id>.lock`, ao lado do registro; é assim que o `--list` distingue um agente em execução de um que foi encerrado à força, e ele não lê a saída do agente. O `--resume <id>` continua a conversa na pasta dela, como a conta que a executou, se essa conta ainda tiver espaço, ou então como outra. O [`ccam next --continue`](/features/next) deixa de fora as conversas de agentes e, assim, continua retomando as suas.

## Segurança e casos especiais

- Um agente não pode iniciar agentes próprios: o ccam o marca com `CCAM_AGENT=1`, e o `ccam agent` se recusa a rodar ali.
- Parar o `ccam agent` (com Ctrl+C, com um sinal ou quando o Claude Code interrompe o comando) também para o agente. Com `--pane`, isso encerra o Claude Code do agente e deixa o painel ou terminal dele aberto.
- O agente não vê a conversa que o chamou, só a própria tarefa.
- Agentes que editam os mesmos arquivos ao mesmo tempo sobrescrevem o trabalho um do outro. Dê a cada um uma parte própria da tarefa ou um git worktree próprio.
- Quando a sessão que chamou os agentes passa para outra conta ([`auto_switch`](/features/auto-switch)), os agentes que ela iniciou param junto com ela. As conversas deles continuam guardadas: o `--resume <id>` as retoma.
- `agent` é um nome de comando, então nenhuma conta nova pode se chamar `agent`; uma conta que já tenha esse nome ainda inicia com `ccam run agent`.

## Relacionados

- [Como o ccam escolhe uma conta](/docs/account-selection)
- [Escolher uma conta para scripts](/features/pick)
- [Continuar ao atingir o limite](/features/next)
- [Sessões em segundo plano de todas as contas](/features/agents)
