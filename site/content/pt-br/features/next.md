---
title: "Continuar ao atingir o limite"
description: "Quando uma conta atinge o limite de uso, o ccam next --continue leva a conversa a outra conta, o /ccam:switch a passa adiante e o --fallback reexecuta jobs -p."
updated: 2026-12-15
order: 4
translation: machine
sourceHash: "35e434494015"
---

Quando um limite de uso interrompe o Claude Code, você pode esperar o reinício ou continuar na hora como outra das suas contas. O ccam oferece quatro formas de continuar:

- O `ccam next --continue` abre a última conversa desta pasta como outra conta, com ou sem histórico compartilhado entre as duas ([veja abaixo](#continue)). O `ccam next` simples abre uma sessão nova como a próxima conta.
- Dentro do Claude Code, o [plugin do ccam](#inside-claude-code) avisa quando um limite interrompe uma sessão, e o `/ccam:switch` passa a conversa adiante.
- Com a [troca automática de conta](/features/auto-switch) ativada (Linux e macOS), o ccam move sozinho uma sessão interativa que o Claude Code interrompe no limite.
- Para scripts que executam `claude -p`, o `ccam --fallback` executa o comando de novo como outra conta ([veja abaixo](#run-again-at-the-limit)).

## Uso

### Trocar para a próxima conta

```sh
ccam next
```

O `ccam next` inicia uma nova sessão do Claude Code como a próxima conta: a conta logada que vem depois da última que você usou, pela ordem dos números ou, com `use_priority = true`, pela ordem de [prioridade](/docs/account-selection#priority). O ccam imprime a troca como `→ <from> → <to>` na saída de erro padrão e depois inicia o Claude Code como a nova conta, do mesmo jeito que o `ccam <name>`. `<from>` é a última conta que você usou ou, com `--continue`, a conta à qual a conversa pertence.

**Assentos dos planos Team e Enterprise.** A escolha automática de conta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, a tecla `n` do painel e, depois que você o ativar, o [`auto_switch`](/features/auto-switch)) também alterna entre assentos da mesma organização Claude Team ou Enterprise, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com isso.

### Escolher a conta com mais espaço

```sh
ccam next --auto
ccam next --auto --max-usage 80
ccam next --auto --strategy balance
```

O `--auto` consulta o uso de todas as contas ao mesmo tempo, como o `ccam usage` faz, e escolhe a conta logada com mais espaço, pulando as contas em 100% ([como](/docs/account-selection#choosing-by-usage)). A linha `→` então informa o motivo da escolha. Duas opções mudam a forma como ele classifica as contas:

- `--max-usage <1-100>`: as contas abaixo desse uso vêm primeiro, e as outras só entram quando nenhuma está abaixo dele. Sem a opção, vale o `auto_max_usage` do `config.toml` ou, se ele não estiver definido, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: `headroom` escolhe, entre as contas que estão a até 3 pontos do menor uso de 5 horas, a de menor uso semanal; `expiring`, a conta cuja janela de 5 horas reinicia primeiro; `expiring-weekly`, a conta cuja semana reinicia primeiro; e `balance`, a que tem mais cota semanal restante por dia ([estratégias](/docs/account-selection#choosing-by-usage)). Sem a opção, vale o `auto_strategy` ou, se ele não estiver definido, `headroom`.

```sh
ccam next --auto --cross-org
ccam next --auto --wait
```

- `--cross-org`: também escolhe contas de outra organização. Sem essa opção, o ccam fica na organização da conta que você está deixando, a menos que `cross_org = true` ([organizações](/docs/account-selection#staying-in-one-organization)).
- `--wait[=<duration>]`: quando nenhuma conta tem espaço, espera a primeira reiniciar em vez de sair com o código 75. O ccam espera no máximo 5 horas, ou o tempo que você informar (`--wait=2h`). O valor vai depois do `=`: `--wait 2h` é recusado com a dica `--wait takes its value after '=': --wait=2h` ([detalhes](/docs/account-selection#when-no-account-has-room)).

Essas quatro opções só funcionam junto com `--auto`.

### Continuar a conversa

```sh
ccam next --continue
ccam next -c --auto
ccam next -c --brief
```

O `--continue` (`-c`) abre na nova conta a última conversa desta pasta, em vez de uma sessão nova, com ou sem histórico compartilhado entre as duas contas. Junto com `--auto`, a conversa vai para a conta com mais espaço. A seção [`--continue`](#continue), mais abaixo, explica como o ccam encontra a conversa e a leva para a outra conta.

O `--brief` só funciona com `--continue`. Em vez de retomar a conversa inteira, a nova conta começa uma conversa nova a partir de um resumo que o ccam escreve da anterior, e assim não precisa ler a conversa toda de novo ([`--brief`](#brief)).

### Passar opções para o Claude Code

```sh
ccam next -c --auto --dsp
ccam next -c --auto -- --model opus
```

A `--dsp` inicia o Claude Code com `--dangerously-skip-permissions`, como se você tivesse dado essa opção depois de `--`. Diferente do `ccam <name>`, que repassa tudo o que vem depois do nome, o `ccam next` lê os próprios argumentos. Por isso, as outras opções do Claude Code, como `--model`, vão depois de `--`, e o ccam as passa para o `claude` sem alterações; com `--continue`, os argumentos de `--resume` vêm antes delas. Sem o `--`, o ccam para com `ccam: unknown flag: --model`.

### Simular a escolha

```sh
ccam --dry-run next --auto
```

O `--dry-run` imprime `→ <from> → <to>` e a linha de comando que o ccam executaria, sem iniciar o Claude Code nem registrar uma inicialização, então o revezamento não avança. Junto com `--continue`, ele também diz qual conversa continuaria:

```console
$ ccam --dry-run next --auto --continue
→ personal → work (12% of its 5 hours used, the least)
  continuing "Fix the flaky tests" (about 182k tokens); work does not share personal's history, so Claude Code copies it into work
CLAUDE_CONFIG_DIR=/home/you/.local/share/ccam/profiles/work CCAM_PROFILE=work /usr/local/bin/claude --resume /home/you/.local/share/ccam/profiles/personal/projects/-home-you-code-app/4f1c….jsonl --fork-session
```

## Como funciona

Cada inicialização pelo ccam grava o horário em `~/.local/state/ccam/last-used/<name>`, e o `ccam next` lê esses arquivos para saber qual conta você usou por último.

1. O ccam lista as contas que têm um login válido: um login do Claude no `.credentials.json`, ou, no macOS, no Acesso às Chaves, que não expirou por completo nem foi apagado pelo Claude Code. As contas que usam uma chave de API não têm limites de plano e nunca são escolhidas.
2. Sem `--auto`, o ccam reveza as contas: começa depois da última conta usada e pega a próxima conta logada pela ordem dos números; com `use_priority = true`, pela ordem de prioridade e depois pelo número. Com `--continue`, ele começa pela conta que tem a conversa e fica na organização dela, a menos que `cross_org = true`.
3. Com `--auto`, o ccam consulta o uso de todas as contas ao mesmo tempo, como o `ccam usage` faz, e pega a que tem mais espaço; com `use_priority = true`, só são consideradas as contas de menor número de prioridade que ainda têm espaço. Ficam de fora as contas em 100%, as contas de outra organização (a menos que você passe `--cross-org`) e as pastas logadas na mesma conta do Claude.
4. Depois, o ccam inicia a conta escolhida exatamente como o `ccam <name>` faria: verifica os links da conta, aplica o compartilhamento de MCP, registra a sessão e se substitui pelo Claude Code ([Trocar de conta](/features/launch)).

A página [Como o ccam escolhe uma conta](/docs/account-selection) explica as duas regras passo a passo, com as configurações que as alteram (`auto_max_usage`, `auto_strategy`, `cross_org`, `use_priority`) e o que acontece quando nenhuma conta tem espaço: o ccam sai com o código 75 ou, com `--wait`, espera o primeiro reinício.

### --continue

1. O ccam procura a última conversa desta pasta em todas as contas: entre os arquivos `<session>.jsonl` em `projects/<folder>/` (o nome da pasta é a pasta de trabalho, com os links resolvidos e todo caractere que não seja letra ou dígito trocado por `-`, do jeito que o Claude Code a nomeia), o que tem o prompt ou a resposta mais recente. Sessões sem nenhum dos dois, como uma sessão que só executou `/mcp`, `/usage` ou `/status`, ou um arquivo vazio, são puladas. Se uma sessão deixou uma nota (por um limite de uso ou um `/ccam:switch`, veja abaixo) e nenhuma conversa tem um prompt ou uma resposta mais de 2 minutos depois dela, o ccam usa exatamente essa sessão; as linhas que o Claude Code grava no `/exit` não contam.
2. A conta à qual a conversa pertence é a conta que você está deixando, e a nova conta é escolhida como acima, dentro da mesma organização, a menos que `cross_org = true` (ou `--cross-org` com `--auto`). Quando várias contas compartilham esse histórico, a conversa pertence àquela cujo `.claude.json` diz que executou a conversa por último (`lastSessionId`); se nenhuma disser, à conta usada por último.
3. Se a nova conta compartilha esse histórico (a mesma pasta de grupo), o ccam inicia `claude --resume <session id>`, exatamente aquela conversa (o `--continue` abriria a mais recente da pasta, fosse qual fosse).
4. Caso contrário, ele inicia `claude --resume <the conversation's file> --fork-session`: o Claude Code copia a conversa inteira, com um novo ID de sessão, para o histórico da nova conta, e a original fica como estava. A partir daí, o `--continue` da nova conta encontra essa cópia.
5. A menos que você passe `--agent` depois de `--`, o ccam também repassa o agente com o qual a conversa roda: a configuração `agent` do `.claude/settings.local.json` ou do `.claude/settings.json` da pasta, ou do `settings.json` da conta; se não houver, o agente indicado na última linha `agent-setting` da conversa. O Claude Code não traz o agente de volta quando copia uma conversa (passo 4) e seguiria com o agente padrão dele, que tem todas as ferramentas. Quando a nova conta não compartilha os agentes, os plugins e as configurações da antiga (as mesmas pastas `agents` e `plugins` e o mesmo `settings.json`, por meio de um grupo), o ccam acrescenta uma linha depois da que fala da troca: `work does not share personal's agents, plugins and settings, so it may not have agent "reviewer" or may define it differently: the conversation may go on without that agent's tool limits`.

O ccam informa o tamanho da conversa, porque a nova conta lê tudo de novo na primeira resposta. Os caches de prompt nunca são compartilhados entre organizações, e cada plano pessoal é uma organização própria; por isso, quando as duas contas pertencem a organizações diferentes, o ccam acrescenta `prompt caches are not shared between organizations, so the first reply reads it all again`. Quando a conta antiga tem login em servidores MCP em que a nova não tem, o ccam os indica: `work is not signed in to MCP servers that personal is signed in to: linear (sign in with /mcp there; sign-ins are not shared)`. Compartilhar `history` em um grupo evita a cópia, mantém uma só conversa e também compartilha os checkpoints a partir dos quais o `/rewind` restaura o código (`file-history/`).

### --brief

O `--continue` retoma a conversa inteira, e a nova conta lê tudo de novo na primeira resposta. Já o `ccam next --continue --brief` inicia uma conversa nova, a partir de um resumo que o ccam escreve da antiga sem recorrer a um modelo:

```console
$ ccam next --auto --continue --brief
→ personal → work (12% of its 5 hours used, the least)
  starting a new conversation with ccam's summary of "Fix the flaky tests" instead of resuming it (about 182k tokens)
  summary (6k characters): /home/you/.local/state/ccam/brief/4f1c….md
```

O resumo traz, nesta ordem e só quando há algo a dizer:

1. o título da conversa;
2. o caminho da transcrição, para o Claude pesquisar nela quando precisar de um detalhe;
3. o seu primeiro pedido, quando houve mais de quatro;
4. o resumo que o Claude Code escreveu na última vez que compactou a conversa;
5. os seus quatro últimos pedidos, com comandos `!` e comandos de barra do jeito que você os digitou;
6. a última resposta do Claude;
7. a lista de tarefas;
8. os 10 arquivos que o Claude alterou por último;
9. o `git status --short --branch` da pasta, com até 800 caracteres.

A lista de tarefas guarda no máximo 10 itens: primeiro saem os itens concluídos, depois as etapas mais distantes, para que a etapa atual e as seguintes fiquem. Partes longas são cortadas no meio, e o resumo inteiro fica abaixo de 16.000 caracteres.

O ccam salva o resumo como `~/.local/state/ccam/brief/<session>.md`, legível só por você, e o próximo `--brief` remove os resumos com mais de 7 dias. O Claude Code começa com um único prompt e anexa o arquivo que ele menciona: `Read @"<the summary>", the summary ccam wrote of my earlier Claude Code conversation, which is not loaded here. Then reply with one or two sentences on where the work stands, and wait for my next message.` Um prompt que você passe depois de `--` toma o lugar da última frase (`Then: <your prompt>`), e as suas outras opções depois de `--` vêm em seguida.

O Claude Code encerra uma menção em um `"` e a corta em um `#`; por isso, quando o caminho do resumo tem um desses caracteres, o ccam o menciona pelo caminho relativo à pasta de trabalho. Quando esse caminho também tem um deles, o prompt cita o arquivo pelo nome, e o Claude o lê com a ferramenta Read, que pede permissão antes, porque o arquivo está fora das pastas de trabalho (em uma execução `-p` no modo Manual, o Claude Code nega a leitura e o Claude continua sem o resumo).

O `ccam --dry-run next --continue --brief` imprime o resumo e não salva nada. A conversa antiga fica como estava, e a nova só sabe o que o resumo diz; por isso, use `--brief` quando a tarefa importar mais do que cada detalhe do caminho até ali. Sem `--continue`, o ccam para com `--brief works with --continue`; quando não consegue ler a conversa ou não encontra nada nela para resumir, ele para e avisa que o `ccam next --continue` sem `--brief` a retoma inteira. O [relay](#relay) e o [`auto_switch`](#auto-switch) sempre retomam a conversa inteira. A opção `--brief` do próprio Claude Code vai depois de `--`, como as outras opções dele.

## Dentro do Claude Code

O [plugin do ccam](/docs/install#claude-code-plugin) adiciona dois hooks (Claude Code 2.1.78 ou posterior):

- Quando um turno para em um limite de uso, ele deixa uma nota para a conversa e mostra uma notificação na área de trabalho nos terminais compatíveis (iTerm2, WezTerm, Windows Terminal, kitty, Ghostty): ``ccam: work hit its 5-hour limit (resets 3:45pm). `ccam next --continue` continues the conversation on another account.``

  Ele reconhece todas as mensagens que o Claude Code trata como limite de uso: os limites de 5 horas, semanal, genérico e de modelo (`You've hit your session limit`, `You've hit your limit`, `You've reached your …` para a cota de um modelo), créditos de uso e limites de gasto, e uma organização que bloqueou a conta.

  Quando o Claude Code grava a solicitação recusada na conversa, o hook também registra a janela cheia até o reinício dela ([o registro de limite](/features/usage#the-limit-record)), exceto em um bloqueio definido por uma organização, que os administradores dela podem remover a qualquer momento. Uma limitação breve do servidor ou o limite de taxa de uma chave de API não é um limite de uso e é ignorado, assim como as sessões sem supervisão (execuções `-p` e sessões em segundo plano). Um subagente ou agente de workflow que para em um limite de uso conta como parada da própria sessão, mesmo enquanto a conversa principal só espera por ele: o Claude Code grava essa solicitação recusada no arquivo do próprio agente, na pasta `subagents` da sessão, e o hook a lê ali. Quando vários agentes param ao mesmo tempo, a sessão recebe uma só nota e uma só notificação.

  O Claude Code 2.1.234 e versões posteriores também esperam na sessão e continuam sozinhos depois de um reinício de 5 horas; a notificação dá a você a opção de trocar de conta em vez de esperar, e, com o [`auto_switch`](/features/auto-switch) ativado (Linux e macOS), o ccam troca por você quando outra conta tem espaço. Quando nenhuma outra conta pode assumir, porque nenhuma outra pertence à mesma organização Team ou Enterprise ou nenhuma é outro plano pessoal (com `cross_org` ativado, qualquer outra conta do Claude pode), a notificação termina de outro jeito: `You have no other personal plans, so ccam cannot move this conversation.` ou `You have no other accounts in Acme, so ccam cannot move this conversation.`
- O `/ccam:switch [account]` deixa uma nota para a conversa e encerra o turno antes de qualquer solicitação: digite `/exit` e depois execute `ccam next --continue` para continuar a conversa na conta que você indicou (ou na próxima). Em uma sessão que ainda não tem conversa, ele avisa que não há nada para continuar. Ele só roda quando é você quem digita: a partir da versão 0.3.2 do plugin, o Claude não consegue executar o `/ccam:switch`, e um job que o Claude agende (CronCreate, ScheduleWakeup ou `.claude/scheduled_tasks.json`) entrega o comando ao Claude como texto comum.

  Quando a conta que você indica está fora da organização da conversa (um assento de outra organização Team ou Enterprise, um plano pessoal no lugar de um assento ou o contrário, ou uma conta com chave de API em qualquer um dos lados), o `ccam next --continue` pergunta antes, independentemente do que diga o `cross_org`: `ccam: /ccam:switch named home, a personal plan, but this conversation is on work, a Claude Team seat in Acme. Move it to home? [y/N]`. Ele faz a mesma pergunta antes de usar uma conta que ele próprio escolheu, quando você não indica nenhuma e o `cross_org = true` permite pegar uma conta de outra organização: `ccam: the account picked for /ccam:switch is home, a personal plan, …`. Só `y` ou `yes` move a conversa; no Linux e no macOS, as teclas digitadas antes da pergunta são descartadas primeiro. Qualquer outra resposta, ou a falta de um terminal onde perguntar, deixa a conversa e a nota onde estão: ``the conversation stays on work, a Claude Team seat in Acme: it moves to home, a personal plan, only when you answer yes on a terminal. `ccam next --continue` asks again, and `ccam work --resume <session id>` continues it as work`` (quando a conta foi escolhida pelo ccam, o `ccam next --continue` escolhe de novo). Como nas escolhas automáticas, uma conta cuja organização o ccam não consegue identificar combina com qualquer uma.

A nota fica em `~/.local/state/ccam/handoff/<account>/<session>.json`, um arquivo por sessão, para que duas sessões da mesma conta nunca sobrescrevam a nota uma da outra. Ela é mantida por 12 horas e usada uma única vez, quando a próxima sessão está para começar; uma inicialização que falha a deixa para a próxima tentativa. A nota pertence à pasta em que a sessão começou, mesmo depois de um `cd` no shell do Claude Code. O `ccam rename` atualiza os nomes dentro dela; se a conta indicada na nota tiver sido removida, o ccam avisa e escolhe como de costume.

### Relay

Com `relay = true` no início do `config.toml`, o ccam continua rodando ao lado das sessões interativas, em vez de se substituir pelo Claude Code, e, depois de um `/ccam:switch`, continua sozinho a conversa daquela sessão (uma nota deixada por outra sessão não é usada): o hook encerra o Claude Code, e o ccam executa `ccam next --continue` com a nota daquela sessão. Se nenhuma conta foi indicada, ele pega a que tem mais espaço, levando em conta o modelo da conversa; quando `cross_org = true` permite que essa seja uma conta de outra organização, ele faz a pergunta acima antes de mover a conversa para lá. No Windows, o hook não consegue encerrar o Claude Code: digite `/exit`, e o ccam continua a conversa. O hook também não encerra o Claude Code quando a conta de destino fica fora da organização da conversa: ele mostra `ccam: type /exit; ccam then asks whether to continue this conversation on home, a personal plan (work is a Claude Team seat in Acme).`, e o ccam faz a pergunta acima depois que você digitar `/exit`. Isso custa um processo do ccam esperando por sessão, e é por isso que o relay vem desativado por padrão.

A sessão continuada pelo relay mantém o que retomar uma conversa não restaura: opções como `--add-dir`, `--mcp-config`, as listas de ferramentas, `--settings`, `--plugin-dir` e as opções de prompt de sistema, o modo de permissão da conversa, o nível de esforço da sessão e o agente com o qual a conversa roda (veja [`--continue`](#continue)). O próprio Claude Code restaura `--model` e `--name` a partir da conversa. Todo o resto (`--worktree`, `--debug`, `--remote-control`, opções que o ccam não conhece) aparece em `ccam: not carried over: …`. A troca nunca faz a pergunta do histórico compartilhado, e o que você digitou enquanto ela rodava é descartado; a única pergunta dela é a que vem antes de uma conta de outra organização.

O relay só continua a conversa quando o Claude Code terminou do jeito que o `/ccam:switch` pediu: não quando você digitou `/exit` antes, pressionou Ctrl+C enquanto ele terminava ou o ccam recebeu um SIGHUP ou outro sinal, nem quando o terminal sumiu. Nesses casos, a nota fica, e o `ccam next --continue` continua a conversa depois. O hook não encerra uma sessão iniciada pelo relay de uma versão mais antiga do ccam, nem uma sessão sem supervisão (execuções `-p` e sessões em segundo plano); essas sessões recebem a mensagem do `/exit`. O `claude remote-control` roda sem relay.

### `auto_switch`

Com `auto_switch = true` no início do `config.toml` (Linux e macOS), o ccam faz a troca sozinho quando o Claude Code interrompe uma sessão interativa em um limite de uso e outra conta do mesmo tipo tem espaço: o hook do plugin encerra o Claude Code, e o ccam continua a conversa nessa conta, do mesmo jeito que o [relay](#relay) faz depois de um `/ccam:switch`. O recurso vem desativado por padrão e é experimental, e ativá-lo pode violar os [termos do seu plano](/features/auto-switch#anthropic-s-terms). A página [Troca automática de conta](/features/auto-switch) explica como ativá-lo, quando ele move uma sessão, quanto custa uma troca, o que ele nunca faz e o que dizem os termos da Anthropic.

## Executar de novo no limite

O `ccam next` serve para uma sessão interativa que parou. Uma execução não interativa, como `claude -p` em um script ou em um job agendado, não pode esperar por você; por isso, um `--fallback` antes do nome da conta deixa o ccam fazer a troca por ela:

```sh
ccam --fallback work -p "fix the failing tests" --output-format json
ccam --fallback -p "summarise" < notes.txt
ccam run --fallback work -p "review the diff"
```

Sem o nome da conta, como na segunda linha, a primeira tentativa roda como a conta da pasta ou como a conta padrão. O `ccam run --fallback work` é a forma longa de `ccam --fallback work`.

```console
$ ccam --fallback personal -p "summarise" < notes.txt
ccam: personal reached its usage limit; running the command again as work
Summary: …
```

1. O `--fallback` só funciona junto com `-p` ou `--print`; caso contrário, o ccam para e indica `ccam next --auto --continue`.
2. A entrada padrão vinda de um pipe é lida uma vez, até 10 MiB, e entregue a todas as tentativas. Como o Claude Code, o ccam espera no máximo 3 segundos para ela começar a chegar (exceto com `--input-format stream-json`); se um pipe fica aberto, mas não envia nada, a execução segue sem entrada, e o ccam avisa isso na saída de erro padrão.
3. O ccam inicia o `claude` como processo filho em vez de usar `exec`, retém a saída padrão dele e repassa a saída de erro à medida que ela chega.
4. Quando o `claude` sai com 0, ou falha por outro motivo, a saída retida e o código de saída são repassados sem alteração. O mesmo vale para uma execução encerrada por um sinal (código de saída acima de 128): alguém pediu que ela parasse, então ela não roda de novo.
5. Uma falha conta como limite de uso quando a mensagem do Claude Code diz isso (com qualquer uma das mensagens de limite de uso que o [hook](#inside-claude-code) reconhece, inclusive dentro da saída de `--output-format json` ou `stream-json`) ou quando o uso da conta mostra a janela de 5 horas, a semanal ou a do `--model` em 100% (contando um registro de limite).
6. Nesse caso, a saída dessa tentativa é descartada e o mesmo comando roda como outra conta logada: primeiro a que o `--auto` escolheria ([como](/docs/account-selection#choosing-by-usage)), depois as contas cujo uso não pode ser consultado, pela ordem dos números (com `use_priority = true`, primeiro por prioridade). As contas em 100% são puladas, as contas com login por chave de API nunca são tentadas, e cada conta é tentada no máximo uma vez.
7. Com `-c`, `--continue`, `-r` ou `--resume` entre os argumentos, só são tentadas contas do mesmo grupo de histórico, para que a conversa possa ser encontrada.
8. Só são tentadas contas da mesma organização, como com `--auto` (`cross_org = true` remove essa restrição).

A próxima conta é escolhida pelas mesmas regras do `--auto` (`auto_max_usage`, `auto_strategy`, a janela do `--model`). Quando não sobra nenhuma conta, o ccam imprime a saída da última tentativa, avisa que nenhuma conta logada ainda tem espaço e sai com o código 75. Com `--wait` antes do nome da conta (`ccam --fallback --wait=2h work -p …`), ele espera o reinício da primeira conta e depois pode tentar todas as contas de novo; antes disso, sempre espera pelo menos uma vez, para que uma conta que acabou de atingir o limite não rode de novo na hora. A duração limita o tempo total de espera da execução, e não cada espera. Escrita com espaço (`--wait 30m`), ela é recusada com a mesma dica do `ccam next`. Um `--` antes dos argumentos do Claude Code funciona como em qualquer inicialização (`ccam --fallback work -- -p …`). O `ccam --dry-run --fallback work -p …` imprime o comando da primeira tentativa.

Sessões interativas não trocam de conta sozinhas, a menos que você ative o [`auto_switch`](/features/auto-switch). Com `ccam statusline install`, a linha de status acrescenta `→ ccam next --auto --continue` quando o uso de 5 horas ou o semanal chega a 90%, a menos que ela encapsule um comando de linha de status seu ([Uso de todas as contas](/features/usage)).

## Segurança e casos especiais

- Contas sem login nunca são escolhidas. Sem outra conta logada, o `ccam next` simples para com `no logged-in account other than <name>`.
- Com `--continue` e nenhuma conversa na pasta: `no account has a conversation in <folder> to continue`.
- Com `--auto`, quando a regra da organização não deixa nenhuma conta: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.
- Com `--auto` e nenhuma conta logada: `no logged-in account to pick`. Quando todas as contas estão cheias ou com uso desconhecido: `` no account with known usage and headroom (see `ccam usage`) ``. Os dois casos terminam com o código de saída 75.
- `--max-usage`, `--strategy`, `--wait` e `--cross-org` só funcionam com `--auto`, e um valor fora de 1-100 ou uma estratégia desconhecida é recusado.
- Um fork copia a conversa, não o resto do estado da conta: os checkpoints do `file-history/` da conta original não vêm junto, a menos que o histórico seja compartilhado.
- O `--auto` faz solicitações de rede mesmo com `--dry-run`. Ele só lê, e nunca grava arquivos de token.
- A conta escolhida inicia pelo mesmo caminho que o `ccam <name>`, então as mesmas verificações valem, inclusive o aviso quando outra sessão do Claude Code que compartilha o mesmo histórico já está rodando nesta pasta.
- O `last-used` só é gravado quando o Claude Code realmente inicia. O `--dry-run` não mexe nele, então uma simulação não faz o revezamento avançar.
- O `--fallback` retém a saída padrão até uma tentativa terminar, então uma saída em streaming, como a de `--output-format stream-json`, chega toda de uma vez no final. Um cliente que envia entrada `stream-json` em streaming e espera respostas antes de enviar mais não pode usar o `--fallback`. Os arquivos que a primeira tentativa alterou antes de atingir o limite continuam alterados; a tentativa seguinte começa o prompt de novo.

## Relacionados

- [Como o ccam escolhe uma conta](/docs/account-selection)
- [Troca automática de conta](/features/auto-switch)
- [Uso de todas as contas](/features/usage)
- [Compartilhamento entre contas](/features/share)
- [O que fazer ao atingir o limite de uso do Claude Code](/guides/usage-limit-workflow)
