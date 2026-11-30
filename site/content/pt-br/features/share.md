---
title: "Compartilhamento entre contas"
description: "Grupos do ccam compartilham servidores MCP, settings.json, CLAUDE.md, extensões e histórico de conversas entre contas do Claude Code; os logins ficam separados."
updated: 2026-11-29
order: 7
translation: machine
sourceHash: "737df85c56b7"
---

Cada conta mantém o próprio login. Todo o resto pode ser compartilhado por meio de **grupos**: um grupo define os itens que compartilha e as contas que fazem parte dele, e o ccam transforma os arquivos de cada uma dessas contas em links para uma única pasta, `~/.local/share/ccam/groups/<group>/`, então uma alteração feita em uma conta aparece em todas elas.

## O que pode ser compartilhado

| Item | O que é compartilhado |
| --- | --- |
| `mcp` | Servidores MCP: o `mcp.json` do grupo, passado ao Claude Code na inicialização ([Servidores MCP compartilhados](/features/mcp)) |
| `settings` | `settings.json`: permissões, hooks, modelo, linha de status |
| `memory` | o `CLAUDE.md` global |
| `extensions` | `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/`, `rules/` |
| `history` | histórico de conversas: `projects/` e `history.jsonl`, para que outra conta possa continuar uma conversa |

A sua primeira conta cria o grupo `default`, que compartilha tudo, menos o histórico de conversas, e as contas seguintes entram nele, a menos que você diga o contrário. Se nenhum dos grupos de uma conta compartilha um item, esse item fica na pasta da própria conta.

Os arquivos de login `.credentials.json` e `.claude.json` nunca são compartilhados. O ccam só cria links para os caminhos de uma lista fixa, e esses dois não estão nela.

## Grupos

A alteração mais comum é adicionar o histórico ao grupo, para continuar em uma conta as conversas de outra:

```sh
ccam group set default --add history
```

A partir daí, todas as contas do `default` compartilham um único histórico de conversas. Uma conta pode estar em vários grupos, mas cada item vem de um só grupo. Para compartilhar o histórico entre `work` e `side`, mas não com as suas outras contas, deixe o histórico fora do `default` e dê às duas um grupo só delas. No `config.toml`, essa configuração fica assim:

```toml
[[group]]
name = 'default'
items = ['mcp', 'settings', 'memory', 'extensions']
members = ['personal', 'work', 'side']

[[group]]
name = 'team'
items = ['history']
members = ['work', 'side']
```

O `ccam share work` mostra o que uma conta compartilha e por meio de qual grupo. A aba **Groups** do [painel](/features/dashboard) faz as mesmas alterações; pressione `s` em uma conta para escolher os grupos dela.

## Uso

Informe as contas pelo nome ou pelo número, e os itens como uma lista separada por vírgulas de `mcp`, `settings`, `memory`, `extensions` e `history`. Ao adicionar uma conta, você escolhe os grupos dela com `ccam add --group <group>` (que pode ser repetido) ou com `--no-group` ([Adicionar contas](/features/accounts)).

### Ver os grupos

```sh
ccam group
ccam group show default
ccam share work
```

O `ccam group` (ou `ccam group list`) lista os grupos, o que cada um compartilha e as contas de cada um. O `ccam group show default` mostra também a pasta do grupo e os servidores MCP dele. O `ccam share work` olha pelo outro lado: o que uma conta compartilha e por meio de qual grupo.

```console
$ ccam group
Group    Shares                          Accounts
default  mcp settings memory extensions  personal, work, side
team     history                         work, side

$ ccam share work
Sharing for work
  mcp         MCP servers                        group default
  settings    settings.json                      group default
  memory      global CLAUDE.md                   group default
  extensions  agents, commands, skills, plugins  group default
  history     conversation history               group team
Groups: default, team. Change them with `ccam group`.
```

### Criar um grupo

```sh
ccam group add team --items history --members work,side
```

O `ccam group add` cria um grupo que compartilha os itens informados em `--items` entre as contas informadas em `--members`. Você pode deixar o `--members` de fora e adicionar contas depois com `ccam group join`. As cópias desses itens que estão nas contas vão para a pasta do grupo: a primeira cópia preenche a pasta, e as outras são mescladas a ela, com cada arquivo diferente guardado no backup da conta ([Quando uma conta começa a compartilhar](#when-an-account-starts-sharing)). O `--from <account>` escolhe de quem é a cópia que entra primeiro; sem ele, a conta padrão vem primeiro e, depois, as outras, por número.

### Alterar o que um grupo compartilha

```sh
ccam group set default --add history
ccam group set default --remove history --fresh
ccam group set team --items history,memory --from work
```

O `--add` faz todas as contas do grupo começarem a compartilhar os itens, e o `--remove` as faz parar; os dois podem ser usados juntos. O `--items` define a lista inteira de uma vez e não pode ser combinado com eles. Uma conta que deixa de compartilhar um item fica com uma cópia do conteúdo do grupo; com `--fresh`, ela começa sem ele (uma pasta importada ainda fica com uma cópia). O `--from` funciona como no `ccam group add`.

### Adicionar e tirar contas

```sh
ccam group join team personal
ccam group join team personal --replace
ccam group leave team side
```

O `ccam group join team personal` coloca `personal` em `team`, e ela passa a compartilhar os itens do grupo. Uma conta que já recebe um desses itens de outro grupo é recusada; o `--replace` a tira desse outro grupo antes. O `ccam group leave team side` tira `side` do grupo: ela fica com uma cópia dos itens do grupo, inclusive os servidores MCP, ou, com `--fresh`, começa sem eles ([Quando uma conta deixa de compartilhar](#when-an-account-stops-sharing)). Os dois comandos aceitam várias contas de uma vez.

### Renomear e remover um grupo

```sh
ccam group rename team pair
ccam group remove pair --leave
```

O `ccam group rename team pair` renomeia o grupo só na configuração e, por isso, nada muda de lugar. O `ccam group remove pair --leave` tira as contas do grupo, cada uma com uma cópia dos itens dele, e depois remove o grupo; sem `--leave`, um grupo que ainda tem contas é recusado ([detalhes](#renaming-removing-and-the-old-format)).

### Planos, perguntas e simulações

```sh
ccam --dry-run group set default --add history
```

Todo comando que move dados imprime um plano, pergunta sobre cada arquivo que difere da cópia do grupo e pergunta `Proceed? [y/N]` antes de alterar qualquer coisa:

```console
$ ccam group set default --add history
Plan (paths in /home/me/.local/share/ccam):
personal: +history (group default)
  move     projects, history.jsonl: profiles/personal → groups/default (first content of the group)
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/personal → groups/default
work: +history (group default)
  merge    new files in projects: profiles/work → groups/default
  conflict profiles/work/history.jsonl ↔ groups/default/history.jsonl: merge by line
  back up  projects, history.jsonl: profiles/work → profiles/work/.ccam-backup/20261023-213057
  link     projects, history.jsonl, file-history, tasks, paste-cache: profiles/work → groups/default
  Note: projects: 1 file differs from the group's copy (-home-me-code-app/s1.jsonl); the group's is kept, the account's stays in profiles/work/.ccam-backup/20261023-213057/projects
Proceed? [y/N]
```

O `--dry-run` imprime o plano e não altera nada; o `ccam group rename`, que não move nada, recusa essa opção. O `--prefer group|mine|merge` decide todos os conflitos do mesmo jeito, sem perguntar. Com `-y` ou `--yes`, o comando roda sem perguntar, e os conflitos seguem o `--prefer` ou, sem ele, o padrão de cada arquivo ([conflitos](#how-it-works)).

## Quando uma conta começa a compartilhar

Quando uma conta começa a compartilhar um item (porque entrou em um grupo ou porque o grupo dela passou a compartilhar o item), o ccam:

1. imprime um plano com cada arquivo que vai mover, copiar ou transformar em link, conta por conta, e pergunta antes de começar;
2. move os arquivos da conta para a pasta do grupo, se o grupo ainda estiver vazio, ou acrescenta os arquivos que o grupo ainda não tem;
3. quando o mesmo arquivo é diferente nos dois lados, pergunta se você quer manter a versão do grupo, usar a sua ou mesclar o JSON;
4. guarda o seu original em `.ccam-backup/<time>/`, dentro da pasta da conta;
5. troca o original por um link para o grupo.

Como os arquivos de conversa têm o ID da sessão como nome, os históricos de várias contas se juntam sem conflitos.

O ccam não altera uma conta enquanto o Claude Code estiver rodando como ela, seja qual for a forma como foi iniciado (inclusive sessões em segundo plano), porque a sessão continua gravando nos arquivos que estão sendo movidos. Encerre a sessão antes. O ccam verifica de novo logo antes de salvar e, assim, também percebe uma sessão iniciada enquanto ele esperava a sua resposta.

## Quando uma conta deixa de compartilhar

```sh
ccam group leave team work
ccam group set default --remove history
```

O `ccam group leave team work` tira uma conta de um grupo, e o `ccam group set default --remove history` faz um grupo inteiro deixar de compartilhar um item. Nos dois casos, o link é removido e a conta recebe uma cópia própria do conteúdo atual do grupo; os servidores MCP do grupo vão para o `.claude.json` da conta, ao lado dos servidores que já são dela. Para começar do zero, adicione `--fresh`; o plano então lista os servidores MCP que deixam de carregar. Uma pasta importada, como `~/.claude`, sempre fica com uma cópia. O grupo mantém o conteúdo para as outras contas.

## Copiar uma configuração existente

Se você usava o Claude Code antes do ccam, suas configurações estão em `~/.claude`, e seus servidores MCP, em `~/.claude.json`. O `ccam migrate` copia tudo isso para um grupo, e todas as contas que compartilham esses itens passam a recebê-los:

```sh
ccam migrate
```

O ccam mostra o que vai copiar e pergunta antes. Ele só lê o `~/.claude`, nunca copia um login e só copia o histórico de conversas com `--history`. A página [Copiar uma configuração existente](/features/migrate) explica a lista de seleção, as opções e os logins de MCP.

## Servidores MCP

O Claude Code guarda os servidores MCP no `.claude.json`, junto com o login; por isso, esse arquivo não pode ser compartilhado. Em vez disso, o ccam mantém os servidores de um grupo no `mcp.json` dele e inicia o Claude Code com `--mcp-config=<group>/mcp.json`:

```sh
ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code
ccam mcp list
```

Um servidor que você adiciona dentro de uma sessão com `claude mcp add` fica só naquela conta; na próxima inicialização dela, o ccam indica o servidor junto com o comando que o move para o grupo (`ccam mcp import work gh`). Os servidores que fazem login com OAuth guardam esse login nas credenciais de cada conta, então faça login neles uma vez em cada conta com `/mcp`. A página [Servidores MCP compartilhados](/features/mcp) explica os comandos, a estratégia `sync` e o Remote Control.

## Duas contas na mesma pasta

Contas que compartilham o histórico de conversas gravam nos mesmos arquivos. Se você iniciar uma segunda sessão do Claude Code em uma pasta onde outra conta do mesmo grupo já está rodando, o ccam avisa e pergunta se deve continuar.

## Como funciona

Os arquivos envolvidos:

- `~/.config/ccam/config.toml`: as entradas `[[group]]`, com `name`, `items`, `members` e, quando o nome da pasta é diferente, `dir`.
- `~/.local/share/ccam/profiles/<name>/`: o `CLAUDE_CONFIG_DIR` da conta.
- `~/.local/share/ccam/groups/<folder>/`: as cópias compartilhadas.

Ao ler o `config.toml`, o ccam converte os grupos de cada conta em uma pasta por item. Isso leva cerca de 25 µs para cinco contas, então uma inicialização continua lendo só o `config.toml`. Uma configuração em que uma conta receberia um item de dois grupos é um erro, e nada inicia até ela ser corrigida.

Uma alteração trabalha sobre uma cópia da configuração:

1. O comando edita a cópia, que confere as regras.
2. O ccam compara a configuração antiga com a nova e monta um plano para cada conta cujos itens mudam. Os planos são montados um depois do outro, e cada um vê o que os anteriores vão colocar nas pastas dos grupos, então só a primeira conta move a sua cópia para lá. A primeira cópia do grupo vem, nesta ordem: da pasta do grupo (se ela já tiver uma), da conta de `--from`, da conta padrão e, por fim, das outras contas, por número.
3. O ccam se recusa a continuar se uma dessas contas estiver em execução, seja qual for a forma como o Claude Code foi iniciado (``work is running; quit Claude Code there first, then change the groups (`ccam agents` lists the sessions)``), e também, no Windows sem o Modo de Desenvolvedor, se um arquivo precisar de um link.
4. O ccam resolve os conflitos (perguntando a você ou com `--prefer`), imprime o plano e pede confirmação.
5. Logo antes de salvar, o ccam verifica de novo. Se uma conta foi iniciada enquanto ele esperava as suas respostas, a alteração para; ela também para se outro processo do ccam alterou os mesmos grupos nesse meio-tempo (`the groups changed while this plan waited; nothing was moved, make the change again`). A nova configuração é salva antes de qualquer coisa mudar de lugar, e a alteração fica anotada em `~/.local/state/ccam/group-change.json`. Se um passo parar no meio, a anotação continua lá: o `ccam doctor --fix` conclui a alteração na mesma ordem, com as respostas que você deu, inclusive os passos de MCP, e até lá nenhuma outra alteração de grupo começa (``the last group change stopped halfway; finish it with `ccam doctor --fix` first``).
6. Os passos de MCP rodam primeiro. Quando contas tiram as extensões de um grupo, as listas de plugins do grupo passam a apontar para a pasta do grupo onde quer que os caminhos delas passem pela pasta de uma conta (`group plugin lists:` no plano). Depois, os planos rodam em ordem. Cada passo move dados para o grupo ou para a pasta de backup; só os arquivos idênticos à cópia do grupo são excluídos em vez de ir para o backup.

O ccam mantém uma lista de permissões com os caminhos que cada item abrange. O que não estiver nela nunca chega a um grupo. Além disso, o ccam marca `.credentials.json` e `.claude.json` como nunca compartilhados e para com um erro interno se algum dos dois aparecer na lista. O item `mcp` não tem caminhos: a lista de servidores fica dentro do `.claude.json`, por isso o [compartilhamento de MCP](/features/mcp) funciona pelo `mcp.json` do grupo.

Veja o que acontece com uma pasta, `projects/`, quando `side` começa a compartilhar o histórico e o grupo já tem conteúdo:

<!-- motion:share-on -->

Se o grupo ainda não tem nada nesse caminho, a conta é a primeira a compartilhá-lo, e a pasta dela vai para lá do jeito que está. Caso contrário, cada arquivo que falta no grupo é movido para ele, e os arquivos que existem dos dois lados ficam na pasta da conta, de modo que a versão do grupo é mantida. Os arquivos idênticos aos do grupo são excluídos, e o plano indica os que diferem (`Note: projects: 1 file differs from the group's copy (…); the group's is kept, the account's stays in …`).

Em seguida, a cópia que a conta tinha dessa pasta vai para `.ccam-backup/<time>/`, dentro da pasta da conta, e um link ocupa o lugar dela. Se a entrada do grupo for, ela mesma, um link para a entrada da conta que está entrando, o conteúdo da conta vai para o grupo no lugar desse link. Os arquivos de conversa têm o ID da sessão como nome, então os históricos de várias contas se juntam sem colisões. Os registros de `plugins/` guardam caminhos absolutos que passam pela pasta da conta; o ccam os aponta para a pasta do grupo e mescla as entradas da conta em um registro que o grupo já tenha.

Sair do grupo desfaz o link:

<!-- motion:share-off -->

Primeiro, o ccam copia o conteúdo atual do grupo para `.ccam-backup/incomplete-<name>`, na pasta da conta, e só substitui o link quando a cópia termina. Se a cópia for interrompida, o link continua no lugar, e o `ccam doctor --fix` copia de novo (o plano dessa conclusão mostra `restore <entry>: … (copied back from the group before a stop)`). O grupo mantém o conteúdo para as outras contas.

- O ccam só remove o link se ele ainda apontar para dentro da pasta de grupos como apontava quando o plano foi criado. Um caminho que mudou desde então, como um arquivo de verdade no lugar do link, fica como está, e a alteração para.
- Com `--fresh`, a cópia é pulada.
- Quando uma conta passa um item para um grupo cuja pasta ainda está vazia, ela leva junto uma cópia do que via, então não perde os arquivos. Essa cópia é montada em `<group>/.ccam-incomplete-<name>` até ficar completa.
- Uma conta que deixa de compartilhar MCP fica com os servidores do grupo: eles vão para o `.claude.json` dela (com um backup), exceto quando a conta já tem um servidor com o mesmo nome, que fica como está. Com `--fresh`, em vez disso, o plano lista os servidores que deixam de carregar. Entrar de novo remove as cópias que ninguém alterou.
- Sair de `extensions` também faz as listas de plugins do grupo apontarem para a pasta do grupo onde os caminhos delas passavam pela pasta da conta que sai; para as outras contas, os caminhos reescritos levam aos mesmos plugins.

Um arquivo avulso que existe dos dois lados com conteúdo diferente é um conflito:

<!-- motion:share-conflict -->

Em arquivos avulsos, como o `settings.json`, você escolhe; dentro de pastas, a cópia do grupo fica, e o plano indica os arquivos que diferem. As opções dependem do arquivo, e a primeira é a padrão:

| Arquivo | Opções |
| --- | --- |
| `history.jsonl` | `merge by line`, `keep group`, `use mine` |
| Outros arquivos `.json` | `keep group`, `use mine`, `merge JSON` |
| Qualquer outro arquivo | `keep group`, `use mine` |

O `merge JSON` mescla os objetos recursivamente, junta os arrays sem duplicatas e mantém o valor do grupo quando os dois lados definem a mesma chave de forma diferente, para que as outras contas não vejam nenhuma mudança. Toda opção, exceto `keep group`, salva antes a cópia do grupo em `.ccam-backup/<time>/group/`, na pasta da conta. O seu próprio arquivo sempre vai para o backup.

A cada inicialização, o ccam compara cada caminho da lista com os grupos da conta usando só `lstat` e `readlink`. Um link que falta é criado na hora. Um arquivo de verdade onde deveria haver um link, um link para o lugar errado ou um link obsoleto interrompe a inicialização e indica o `ccam doctor --fix`.

### Renomear, remover e o formato antigo

- O `ccam group rename` só altera a configuração. A pasta mantém o nome, e o grupo o registra como `dir`, então nada muda de lugar e nada pode se perder.
- O `ccam group remove` recusa um grupo que tem contas, a menos que você adicione `--leave`. Nesse caso, cada conta fica com uma cópia, e a pasta vai para `~/.local/share/ccam/trash/`, a menos que outro grupo a use.
- Antes dos grupos, o `config.toml` guardava uma tabela `[profile.share]` por conta. O ccam lê esse formato como grupos, sem mover nada. No primeiro salvamento, ele grava o formato novo e guarda o arquivo antigo como `config.toml.bak`. Os itens compartilhados pelas mesmas contas viram um grupo com o nome da pasta; os demais recebem nomes como `default-history` e continuam usando a mesma pasta.

### No Windows

O Windows só cria links simbólicos no Modo de Desenvolvedor (Configurações > Sistema > Para desenvolvedores) ou para um administrador. Sem essa permissão, uma pasta compartilhada vira uma junção de diretório, que funciona do mesmo jeito para o Claude Code. Um arquivo compartilhado (`settings.json`, `CLAUDE.md`, `history.jsonl`) só pode ser um link simbólico; por isso, uma alteração de grupo que precise de um é recusada antes de qualquer coisa mudar de lugar. Pelo mesmo motivo, o primeiro `ccam add` nesse sistema cria o grupo `default` só com `mcp` e `extensions` e avisa, e o `ccam add --group` para um grupo que compartilha configurações, memória ou histórico é recusado.

## Quando algo quebra

```sh
ccam doctor
ccam doctor --fix
```

Se um caminho compartilhado virou um arquivo comum, por exemplo depois que você restaurou um backup à mão, o ccam para antes de iniciar o Claude Code e indica o `ccam doctor --fix`. O reparo recria o link do caminho para o grupo: quando o grupo não tem cópia, o arquivo passa a ser a cópia do grupo; caso contrário, o grupo mantém a própria cópia, e a sua vai para um backup que o `--fix` indica. Uma alteração de grupo que parou no meio também é concluída pelo `ccam doctor --fix` ([Verificar e reparar](/features/doctor)).

## Segurança e casos especiais

- **Contas em execução.** Uma alteração é recusada enquanto o Claude Code estiver rodando como uma das contas que ela move, porque a sessão continua gravando nesses arquivos, tenha sido iniciada pelo ccam ou não (o `claude` simples, uma IDE, sessões em segundo plano). A verificação se repete logo antes de salvar. Sair e entrar afetam só a conta indicada; sair de `extensions` também reescreve caminhos nas listas de plugins do grupo, sem mudar o que eles significam para as outras contas. O `--dry-run` continua imprimindo o plano.
- **Backups.** Cada plano ganha a própria pasta `.ccam-backup/<time>/` na pasta da conta. O ccam nunca exclui essas pastas.
- **Seus próprios links.** Se um caminho já é um link criado por você, por exemplo para um repositório de dotfiles, e o grupo está vazio, o ccam copia o destino do link para o grupo e move o próprio link para o backup. O destino fica intocado.
- **Pastas importadas.** Uma conta registrada no lugar com `ccam import` (como `~/.claude`) é alterada ali mesmo, então o `claude` simples também vê a mudança; o plano avisa isso. Quando sai de um grupo, ela sempre fica com uma cópia, mesmo com `--fresh`, e o `ccam remove` a tira dos grupos dessa forma antes de esquecer a conta. Enquanto ela está em um grupo, os arquivos compartilhados dela ficam na pasta do grupo, então remova a conta (ou saia dos grupos) antes de excluir `~/.local/share/ccam`.
- **Duas contas em uma pasta.** Contas que compartilham o histórico gravam nos mesmos arquivos. Quando uma segunda conta inicia em uma pasta onde outra já está rodando, o ccam avisa e pergunta.
- **Edições manuais.** Se `members` lista um nome que não é uma conta, o ccam o ignora, e o `ccam doctor` informa o problema. Os nomes `local`, `on`, `off` e `none` não podem ser usados como nomes de grupo.

## Relacionados

- [Servidores MCP compartilhados](/features/mcp)
- [Copiar uma configuração existente](/features/migrate)
- [O painel](/features/dashboard)
- [Como o ccam funciona](/docs/how-it-works)
- [Referência de comandos](/docs/commands)
