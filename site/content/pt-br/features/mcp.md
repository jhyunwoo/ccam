---
title: "Servidores MCP compartilhados"
description: "Uma lista de servidores MCP por grupo, gerenciada com ccam mcp add, add-json, list, remove e import e passada com --mcp-config ou sincronizada em cada conta."
updated: 2026-11-29
order: 11
translation: machine
sourceHash: "09361c508190"
---

Use o `ccam mcp` para adicionar um servidor MCP uma vez só para todas as suas contas, e o `ccam mcp import` para compartilhar com as outras um servidor que você adicionou dentro de uma sessão. O Claude Code guarda os servidores MCP de usuário no `.claude.json`, o mesmo arquivo em que fica o login da conta, por isso esse arquivo não pode ser compartilhado entre contas. Em vez disso, o ccam mantém os servidores compartilhados em um arquivo do grupo, o `mcp.json`, e o entrega a todas as contas do grupo na inicialização.

## Uso

O `ccam mcp list` não altera nada e aceita `--dry-run`; o `add`, o `add-json`, o `remove` e o `import` recusam essa opção e não alteram nada. `-h` ou `--help` depois de qualquer um deles mostra a ajuda do comando.

### Adicionar um servidor

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp add db -e PGHOST=localhost -- pg-mcp
```

O `ccam mcp add <name> -- <command>` adiciona um servidor local (stdio): o Claude Code executa o comando que vem depois de `--`, com os argumentos dele. `-e` ou `--env KEY=VALUE` passa uma variável de ambiente para esse comando e pode ser repetido.

```sh
ccam mcp add ctx --url https://mcp.context7.com/mcp --header 'Authorization: Bearer …'
ccam mcp add docs --url https://example.com/sse --transport sse
```

O `--url` adiciona um servidor remoto, que o Claude Code acessa pela rede. O `--transport` define a forma de acesso: `http`, o padrão, ou `sse`. O `--header 'Name: value'` envia um cabeçalho HTTP em cada solicitação, como um token, e pode ser repetido. O `add` precisa de um comando depois de `--` ou de `--url`; sem nenhum dos dois, falha com `a command to run (after --) or --url is required`. O `--header` só vale para servidores `--url`, e o `--env`, só para servidores de comando.

Uma alteração vale a partir da próxima inicialização de cada conta; as sessões em execução continuam com os servidores com que começaram:

```console
$ ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
✓ fs added in group default — applies from the next launch
```

Adicionar um nome que o grupo já tem substitui a definição existente e imprime `updated` em vez de `added`. Os servidores só chegam a uma conta que faz parte desse grupo, e só se o grupo compartilhar MCP (`ccam group set <group> --add mcp`); quando o grupo não compartilha, o `add` avisa.

### Adicionar um servidor a partir de JSON

```sh
ccam mcp add-json gh '{"type":"http","url":"https://api.githubcopilot.com/mcp/"}'
```

O `ccam mcp add-json` recebe o mesmo JSON que o `claude mcp add-json`. A definição precisa ser um objeto com `command` ou `url`.

### Escolher o grupo

```sh
ccam mcp add tools -g team -- tools-mcp
```

`-g` ou `--group` coloca o servidor em outro grupo. Sem essa opção, o `add`, o `add-json` e o `remove` usam o grupo pelo qual as contas compartilham MCP, se houver um só; caso contrário, usam o `default`. O `import` sempre usa o grupo pelo qual a conta compartilha MCP, e o `list` mostra todos os grupos, então o `-g` não muda nada nesses dois.

### Listar e remover servidores

```sh
ccam mcp list
ccam mcp remove ctx
```

O `ccam mcp list` mostra os servidores de todos os grupos:

```console
$ ccam mcp list
group default (work, side)
  ctx                  http https://mcp.context7.com/mcp
  fs                   stdio npx -y @modelcontextprotocol/server-filesystem /home/me/code
only in account work: pg
only in account side, for /home/me/code/app only: notes
```

Abaixo dos grupos, ele aponta cada servidor que não chega às outras contas:

- `only in account work: pg`, para um servidor que uma conta adicionou só para si;
- `only in account side, for /home/me/code/app only: notes`, para um servidor adicionado para uma única pasta (o `claude mcp add` simples, veja abaixo);
- `account work has its own …, used in its sessions in place of the group's`, quando um servidor próprio da conta tem o nome de um servidor do grupo;
- o `.mcp.json` desta pasta, com as contas em que ele aguarda aprovação (`waiting for approval in`);
- os servidores que estão `in no account, only in ~/.claude.json (plain claude's)`, junto com o comando [`ccam migrate --mcp`](/features/migrate) que os copia.

O `ccam mcp remove ctx` tira o servidor do grupo e também das cópias que as inicializações do Remote Control fizeram no `.claude.json` das contas.

### Compartilhar os servidores próprios de uma conta

```sh
ccam mcp import work
ccam mcp import work gh --force
```

O `ccam mcp import work` move os servidores que só `work` tem, inclusive os que ela tem para uma única pasta, para o grupo pelo qual ela compartilha MCP, e depois de um backup os remove do `.claude.json` dela. Um servidor cujo nome o grupo já usa com outra definição fica de fora. Com `--force`, a definição do grupo é substituída, depois que o `mcp.json` antigo é salvo; com `--keep-local`, as entradas continuam no `.claude.json` da conta ([como](#leaving-and-joining)).

## Como funciona

Os arquivos envolvidos:

- `~/.local/share/ccam/groups/<group>/mcp.json`: os servidores compartilhados, no formato `{"mcpServers": {…}}`, que é o que o `--mcp-config` lê. O ccam grava esse arquivo com modo `0600`, porque as entradas de servidor costumam conter chaves de API, passando por um arquivo temporário que depois é renomeado. A gravação só acontece sob o bloqueio `<group>/.mcp.json.lock`, para que dois comandos `ccam mcp add` executados ao mesmo tempo mantenham, os dois, os seus servidores.
- `~/.local/share/ccam/profiles/<name>/.claude.json`: o arquivo do próprio Claude Code com os servidores da conta. O ccam lê só o valor `mcpServers`, procurando apenas essa chave, e nunca analisa o arquivo inteiro durante a inicialização.
- `~/.local/state/ccam/mcp/<name>/`: o arquivo `seen`, o `sync-stamp` (com um hash de cada cópia que o ccam gravou, para distinguir uma cópia que ninguém alterou de uma que você editou), o `sync-checked` (o que a estratégia sync viu por último), o `kept` (os servidores que a conta manteve ao sair do compartilhamento de MCP) e os backups do `.claude.json`.

Existem duas estratégias, definidas por `mcp_strategy` no `~/.config/ccam/config.toml`. A padrão é a estratégia flag:

<!-- motion:mcp-flag -->

1. O ccam encontra o grupo de MCP da conta e confere, com um único `stat`, que o `mcp.json` do grupo existe, sem analisar o conteúdo.
2. Coloca `--mcp-config=<path>` logo depois de `claude`, antes dos seus argumentos, então o `--mcp-config` ou o `--strict-mcp-config` que você passar continua valendo por cima.
3. Verifica se o `.claude.json` da conta mudou desde a última inicialização e só nesse caso analisa os servidores dele.
4. O ccam se substitui pelo Claude Code (`exec`).

O argumento entra logo depois de `claude`, antes dos seus:

<!-- motion:launch-mcp -->

O caminho vai em um único argumento, `--mcp-config=<path>`, e não em dois. O `--mcp-config` do Claude Code aceita vários valores, então `claude --mcp-config a.json "prompt"` leria o prompt como um segundo arquivo de configuração e falharia com `MCP config file not found`. A forma com um único argumento evita isso, e um prompt ou subcomando depois dela funciona normalmente. O ccam identifica o subcomando do Claude Code nos argumentos do mesmo jeito que o próprio Claude Code, pulando as opções junto com os valores delas, e deixa a flag de fora onde o Claude Code a recusa: no `remote-control` ou `rc` (veja abaixo), em um comando de sessão em segundo plano que vem primeiro (`attach`, `logs`, `stop`, `kill`, `respawn`, `rm`) e em `ccam work mcp list`, `get` e `remove`. Nesses três últimos, o ccam informa os servidores do grupo na saída de erro padrão:

```console
ccam: `claude mcp list` sees only account work's own MCP servers; its sessions also load group default's: ctx, fs
      See all of them with `ccam mcp list`; change the group's with `ccam mcp add|remove`.
```

Todos os outros subcomandos e todas as sessões recebem a flag. O Claude Code carrega os servidores de `--mcp-config` além dos da própria conta; quando dois têm o mesmo nome, vale a entrada do `.claude.json`. A estratégia flag só grava no `.claude.json` em três situações: para o Remote Control, quando uma conta sai do compartilhamento de MCP ou volta a ele ([abaixo](#leaving-and-joining)) e no `ccam mcp import`.

O `claude remote-control` (`rc`) não aceita `--mcp-config`, e as sessões dele só leem servidores do `.claude.json`. No `ccam work rc`, o ccam deixa a flag de fora e, em um terminal, pergunta se deve copiar os servidores do grupo para o `.claude.json`, com um backup, como faz a estratégia `sync`. A pergunta se repete até existir uma cópia e, depois disso, só volta quando o `mcp.json` do grupo mudar ou um servidor copiado sumir ([Remote Control](/guides/remote-control#what-ccam-does)). Como essa cópia vence o `--mcp-config` quando os nomes coincidem, o `ccam mcp add`, o `add-json`, o `remove` e o `import` atualizam as cópias que as outras contas do grupo têm:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account side's .claude.json (made for Remote Control)
```

A linha `✓ Updated` só aparece quando uma cópia mudou. Uma cópia criada por uma versão mais antiga do ccam é atualizada da mesma forma, e o mesmo acontece depois de um `ccam migrate`.

Um servidor adicionado dentro de uma sessão com `claude mcp add` vai só para o `.claude.json` daquela conta. O `claude mcp add` simples usa o escopo local: o servidor carrega só para aquela conta e só naquela pasta (`-s user` o deixa disponível para a conta em todas as pastas). O ccam não tem como perceber isso na hora, porque o Claude Code já substituiu o processo do ccam, então faz a verificação na próxima inicialização. O arquivo `seen` guarda o horário de modificação do `.claude.json` e os nomes dos servidores já avisados. Quando o horário muda, o ccam compara os nomes com o grupo e, nas duas estratégias, imprime uma dica para cada servidor novo, uma vez só e sem esperar resposta:

```console
ccam: MCP servers that only account work has: pg
      To share them with other accounts: ccam mcp import work pg
ccam: MCP servers that account work has for one folder only (claude mcp add without -s user): notes (/home/me/code/app)
      To share them with other accounts, in every folder: ccam mcp import work notes
```

A dica também aponta um servidor próprio da conta que tenha o nome de um servidor do grupo, já que, nas sessões dessa conta, é o servidor dela que vale.

Com `mcp_strategy = "sync"`, os servidores aparecem no `claude mcp list` e no `/mcp` como servidores de usuário comuns, e o ccam os grava no `.claude.json` de cada conta antes da inicialização:

<!-- motion:mcp-sync -->

1. O ccam compara o horário de modificação do `mcp.json` do grupo com o `sync-stamp`, e o `.claude.json` da conta com o que viu da última vez. Se nenhum dos dois mudou, nada mais acontece. Caso contrário, ele também confere se cada servidor do grupo continua no `.claude.json` e devolve as cópias que sumiram (`put back group default's MCP servers that were gone from account work's .claude.json: ctx`).
2. Pega o bloqueio do próprio Claude Code: a pasta `.claude.json.lock`, criada com `mkdir` ao lado do arquivo. Espera no máximo 2 segundos e trata como abandonado um bloqueio com mais de 10 segundos, como faz a biblioteca de bloqueio que o Claude Code usa.
3. Salva o `.claude.json` atual em `backups/`, na pasta de estado, e mantém os 5 mais recentes.
4. Grava cada servidor do grupo em `mcpServers`, remove os servidores que ele mesmo gravou antes e que o grupo não tem mais e, só se algo mudou, grava o arquivo de forma atômica, com o modo original. Só altera ou remove as cópias que gravou e em que ninguém mexeu desde então. Se a conta tiver um servidor próprio com o mesmo nome de um servidor do grupo, o ccam mantém o da conta e avisa uma vez: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`.
5. Registra o novo carimbo, com um hash de cada cópia, e o Claude Code inicia sem `--mcp-config`.

Quando uma sessão da conta está em execução, não importa como o Claude Code foi iniciado, a sincronização não acontece e o ccam imprime `ccam: account work is already running, skipping MCP sync`, porque o Claude Code reescreve o `.claude.json` enquanto roda. Se a sincronização falhar, o ccam imprime `ccam: MCP sync failed (launching anyway): …` e inicia mesmo assim.

### Sair e entrar

Uma conta que deixa de compartilhar MCP (`ccam group leave`, `ccam group set --remove mcp`, `ccam group remove --leave`) fica com os servidores do grupo: o plano os copia para o `.claude.json` dela, com um backup, e os servidores próprios que tenham os mesmos nomes continuam como estão. Com `--fresh`, ela não recebe nenhum, e o plano lista os servidores que deixam de carregar. Quando ela volta a entrar em um grupo que tem esses servidores, as cópias guardadas que ninguém alterou são removidas, para que as edições que o grupo fizer depois cheguem a ela.

O `ccam mcp import` move os servidores próprios de uma conta para o grupo dela:

<!-- motion:mcp-import -->

O ccam lê os servidores da conta, tanto os próprios quanto os que ela tem para uma única pasta, e compara cada um com o servidor de mesmo nome do grupo, ignorando a ordem das chaves e os espaços. Um servidor de pasta vira um servidor do grupo, válido em todas as pastas (`notes loaded for one folder of account work only; from the group, every account in it gets them in every folder`); um nome com duas definições de pasta diferentes é recusado. Os servidores de plugins não são oferecidos para importação, já que o próprio plugin os traz. Um servidor que o grupo não tem, ou que tem com a mesma definição, é copiado. Um servidor diferente fica de fora, porque a definição do grupo é a que todas as outras contas usam:

```console
Skipped gh: group default already has a different gh (`ccam mcp import work gh --force` replaces it)
✓ Copied to group default: pg
✓ Removed account work's own entries (.claude.json backed up)
```

Com `--force`, o servidor do grupo é substituído, e antes disso o `mcp.json` anterior é salvo em `.ccam-backup/<time>/mcp.json`, dentro da pasta do grupo. Depois, o ccam remove as entradas copiadas do `.claude.json` da conta, as próprias e as de pasta, em uma única gravação, sob o mesmo bloqueio e depois de um backup na pasta de estado. O ccam mantém o `mcp.json` do grupo bloqueado desde a leitura do arquivo até a remoção dessas entradas, para que ninguém tire o servidor do grupo nesse intervalo. Isso é necessário porque, com nomes iguais, a entrada da conta passaria na frente da entrada do grupo. Com `--keep-local`, as entradas continuam no `.claude.json` da conta.

## Segurança e casos especiais

- **Logins.** Os servidores que fazem login com OAuth guardam os tokens no `.credentials.json` de cada conta (`mcpOAuth`), e não na lista de servidores, então compartilhar um servidor não compartilha o login dele. Faça login uma vez em cada conta com `/mcp`. O ccam nunca copia logins, e o [`ccam migrate`](/features/migrate) também não: um token de renovação copiado desconecta todos os outros que têm o mesmo token. O [`ccam ext`](/features/ext) e o `ccam doctor` indicam os servidores em que uma conta não fez login enquanto outra fez, e o `ccam next --continue` diz quais deles faltam na nova conta. O grupo nunca recebe um arquivo de login.
- **Contas em execução.** O `import` copia para o grupo, mas deixa onde estão as entradas próprias de uma conta em execução e avisa; execute-o de novo quando a sessão terminar. A sincronização pula as contas em execução. Os dois também detectam sessões do Claude Code iniciadas sem o ccam.
- **Cópias para o Remote Control.** A cópia de uma conta em execução fica intocada: `Note: account side is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Com `mcp_strategy = "sync"`, não há nada para atualizar, porque toda inicialização sincroniza.
- **Arquivos corrompidos.** Se o `.claude.json` não for um JSON válido, a sincronização não mexe nele e informa o erro. Se não conseguir o bloqueio em 2 segundos, o ccam informa `could not lock … (Claude Code is writing the file)`.
- **Contas que não compartilham MCP.** O `import` se recusa e orienta você a colocar antes a conta em um grupo que compartilhe MCP (`ccam group join <group> side`).
- **Nomes de grupo.** O `-g` só aceita um nome de grupo, que vira uma pasta dentro de `groups/`; por isso, nomes como `../x` são recusados.

## Relacionados

- [Compartilhamento entre contas](/features/share)
- [Copiar uma configuração existente](/features/migrate)
- [Usar o Remote Control com o ccam](/guides/remote-control)
- [Referência de comandos](/docs/commands)
