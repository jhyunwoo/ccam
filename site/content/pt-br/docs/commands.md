---
title: "Referência de comandos"
metaTitle: "Referência de comandos do ccam"
description: "Todos os comandos e opções do ccam, de ccam add e ccam <name> até ccam usage, ccam next e ccam doctor."
updated: 2026-12-30
order: 5
translation: machine
sourceHash: "ca733840b25d"
---

Coloque `--dry-run` antes de um comando para ver o que ele faria, sem executá-lo, por exemplo `ccam --dry-run work`. A opção funciona ao iniciar o Claude Code (`ccam <name>`, `ccam run`, `ccam next`, `ccam agent`, `ccam attach`, `ccam ccusage`) e com `group`, `migrate`, `folder`, `shortcut`, `pick`, `config`, `update`, `uninstall` e `doctor --fix`. Os comandos que só leem, como `list`, `usage`, `share` e `ext`, aceitam a opção e, de todo modo, não alteram nada. Os demais a recusam em vez de executar, inclusive o `group rename`.

<!-- commands -->

## Adicionar e remover contas

- `ccam add` abre o assistente: nome, login, grupos e atalho.
- `ccam add work --group default --group team` adiciona `work` sem o assistente e coloca a conta nos dois grupos.
- `ccam add side --shortcut ccside` também cria o comando `ccside`, que inicia `side`.
- `ccam add ci --no-login` cria `ci` sem fazer login; faça login depois com `ccam login ci`.
- `ccam add gw --api --base-url https://llm.example.com --auth bearer --key-from env:GW_KEY` adiciona uma conta que usa uma chave de API em vez de um login do Claude. O ccam lê a chave a cada inicialização e nunca a guarda ([Contas com chave de API](/features/api)).
- `ccam add ci --token-from env:CLAUDE_TOKEN_CI` adiciona uma conta que faz login com um token do `claude setup-token`, lido a cada inicialização do mesmo modo ([Contas com setup-token](/features/api#setup-token-accounts)).
- `ccam login --expired` faz login, uma por uma, em todas as contas cujo login não funciona mais, inclusive nos casos em que o Claude Code apagou o login.
- `ccam logout side` faz logout de `side` e pergunta antes quando os logins dos servidores MCP vão junto com o login.
- `ccam rename work job` renomeia `work` para `job`. No macOS, a pasta mantém o nome, porque o Acesso às Chaves guarda o login pelo caminho da pasta.
- `ccam remove side` pergunta antes, faz logout de uma conta gerenciada (uma cuja pasta o ccam criou, e não uma registrada com `ccam import`), a menos que outra conta tenha o mesmo login, e move a pasta dela para `~/.local/share/ccam/trash`. Remover uma conta importada tira a conta dos grupos e deixa na pasta dela uma cópia de cada item compartilhado.
- `ccam import ~/.claude-old --name old` registra como `old` uma pasta que você já tem, no lugar onde ela está; o ccam nunca move nem copia um login.

Sem uma pasta, o `ccam import` procura `~/.claude` e `~/.claude-*` e pergunta sobre cada uma. Uma pasta que falha aparece como `Skipped <path>: <reason>`, e as outras são registradas. Se o nome de uma pasta já estiver em uso, importe essa pasta sozinha com `ccam import <folder> --name <name>`.

O `ccam rename`, o `ccam remove` e os comandos `ccam group` se recusam a alterar uma conta enquanto o Claude Code estiver rodando como essa conta, não importa como ele foi iniciado (inclusive em sessões em segundo plano). Encerre a sessão antes. Eles também se recusam enquanto houver uma alteração de grupos inacabada: ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.

O `ccam list --json` imprime todas as contas com o número (slot), o atalho, o e-mail e a pasta de cada uma. O array `groups` lista os grupos da conta, e o objeto `share` associa cada item (`mcp`, `settings`, `memory`, `extensions`, `history`) ao grupo de onde ele vem, ou a `local`.

## Iniciar o Claude Code

`ccam <name|number> [arguments]` inicia o Claude Code como essa conta. O ccam não lê os argumentos que vêm depois do nome: repassa todos ao `claude`, na mesma ordem, e a entrada padrão, o código de saída e os sinais se comportam exatamente como no próprio `claude`. Um `--` depois do nome é opcional.

Com argumentos, mas sem nome de conta, como em `ccam -p "summarise"`, o `ccam` usa a conta definida para a pasta atual ou, se não houver uma, a conta padrão:

- `ccam folder work ~/code/company` faz de `work` a conta usada em `~/code/company` e em todas as pastas abaixo dela.
- `ccam folder` lista essas pastas e a conta usada na pasta atual.
- `ccam folder --remove ~/code/company` remove a entrada dessa pasta.
- `ccam use work` torna `work` a conta padrão.

O `--fallback` antes do nome da conta, como em `ccam --fallback work -p "fix the tests"`, serve para execuções com `-p`/`--print`. Quando a conta atinge o limite de uso, o ccam executa o mesmo comando de novo como a conta logada que tem mais espaço e imprime só a saída da execução que terminou. Veja [Contas por pasta](/features/folder) e [Executar de novo no limite](/features/next#run-again-at-the-limit).

O `--no-auto-switch` antes do nome da conta, como em `ccam --no-auto-switch work`, mantém essa sessão na conta dela em um limite de uso, enquanto `auto_switch = true` move as outras. Veja [Manter uma sessão na conta dela](/features/auto-switch#keep-one-session-on-its-account).

Um atalho como `ccwork` inicia a conta dele do mesmo jeito: `ccwork --resume` faz o mesmo que `ccam work --resume`. Veja [Atalhos](/docs/commands#shortcuts), mais abaixo.

## Atalhos

- `ccam shortcut work ccwork` cria o atalho `ccwork` para `work` ou renomeia o atalho que a conta já tem.
- `ccam shortcut work` mostra o atalho.
- `ccam shortcut work --remove` exclui o atalho.

Um atalho é um comando com o nome que você escolher e que inicia o Claude Code como uma conta. Assim como o `ccam work`, ele repassa todos os argumentos ao Claude Code sem alterações, então `ccwork --resume` e `ccwork -p "hi"` funcionam como você espera. Ele é um link para o ccam em `~/.local/bin`.

Os atalhos são opcionais. O assistente do `ccam add` pergunta se você quer criar um, o `ccam add <name> --shortcut <command>` cria um sem perguntar e o `ccam list` mostra o atalho de cada conta, ou `-` quando ela não tem.

Os nomes usam os caracteres a-z, 0-9, `.`, `-` e `_`. O nome não pode ser um comando do ccam, o atalho de outra conta nem o nome de outro programa no seu `PATH`, e também não pode ser um arquivo em `~/.local/bin` que o ccam não criou, como uma cópia ou um link do ccam feito por você. Um atalho editado à mão no `config.toml` que quebre essas regras, que seja `claude` ou `ccam` ou que tenha sido dado a duas contas impede o carregamento do `config.toml`, e o erro informa a conta.

O `ccam rename` mantém o nome do atalho, e o `ccam remove` exclui o atalho junto com a conta. O `ccam shims install` recria os links de todas as contas, por exemplo depois que você move o ccam; um arquivo no caminho de um atalho não impede os outros.

## Uso e troca de conta

- `ccam usage` (ou `ccam u`) mostra o uso de 5 horas e o uso semanal de todas as contas. `--watch` redesenha a tela a cada 60 segundos, `--json` imprime os dados para scripts e `--source claude` deixa a consulta com o Claude Code, para que o ccam não envie nenhum token. `--usable-first` coloca primeiro as contas com espaço.
- `ccam usage import` assume o uso que outro computador mediu ([Uso de outro computador](/features/usage#usage-from-another-computer)).
- `ccam tokens` conta os tokens que cada conta e cada prompt enviaram e receberam nas últimas 24 horas, e quanto custaram a preços de API ([`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens)).
- `ccam next --continue` continua a última conversa desta pasta como a próxima conta; com `--brief`, começa uma conversa nova a partir de um resumo da última.
- `ccam next --auto` inicia a conta com mais espaço. `--max-usage 80` dá preferência às contas abaixo de 80%, e `--wait` espera um reinício quando nenhuma conta tem espaço.
- `ccam next -c --auto --dsp` faz as duas coisas e inicia o Claude Code com `--dangerously-skip-permissions`.
- `ccam pick` imprime a conta com mais espaço para um script, e `ccam "$(ccam pick)" -p "…"` inicia um worker nela.
- `ccam agent "…"` funciona como um subagente que executa uma tarefa como outra conta, e `ccam agent --resume <id> "…"` dá continuidade a esse agente.
- `ccam agents` lista as sessões em segundo plano de todas as contas, e `ccam attach 49ec0028` abre uma delas, pelo ID ou pelo nome, como a conta que a iniciou.
- `ccam ccusage claude daily` mostra, com o ccusage, os tokens e os custos do Claude Code em todas as contas, e `ccam ccusage -a work blocks --active` mostra o bloco de 5 horas atual de uma conta.

**Assentos dos planos Team e Enterprise.** A escolha automática de conta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, a tecla `n` do painel e, depois que você o ativar, o [`auto_switch`](/features/auto-switch)) também alterna entre assentos da mesma organização Claude Team ou Enterprise, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com isso.

- `next --auto`, `--fallback`, `ccam pick` e `ccam agent` escolhem do mesmo jeito ([Como o ccam escolhe uma conta](/docs/account-selection)): primeiro as contas abaixo de `auto_max_usage` (`config.toml`, padrão 100), pela `auto_strategy` (`headroom`, `expiring`, `expiring-weekly` ou `balance`; a aba Settings do painel a define), contando a janela semanal do `--model`. Eles nunca escolhem uma conta em 100% (uma janela que o Claude Code informou como cheia conta como 100% até reiniciar) nem um login com chave de API, e ficam dentro da organização da conta de onde partem (`--cross-org` ou `cross_org = true` para procurar além dela). Com `use_priority = true`, vêm primeiro as contas de menor número de `priority` que ainda têm espaço ([Prioridade](/docs/account-selection#priority)).
- `--wait` recebe o valor depois de `=` (`--wait=2h`); escrito com espaço, é recusado com uma dica. Quando não há conta para escolher, esses comandos saem com o código 75 ou, com `--wait`, esperam a primeira conta reiniciar.
- `ccam next --continue` leva uma conversa adiante mesmo entre contas que não compartilham o histórico: nesse caso, o Claude Code copia a conversa para a nova conta. Com `--brief`, a nova conta começa uma conversa nova, a partir de um resumo da última que o ccam escreve sem usar um modelo ([`--brief`](/features/next#brief)).
- Diferente do `ccam <name>`, o `ccam next` lê as próprias opções, então as opções do Claude Code vão depois de `--`; sem ele, o ccam para com `unknown flag`.
- `ccam agent` executa uma tarefa com `claude -p` nesta pasta como uma conta diferente da que o chamou, no modo de permissão e no nível de esforço da sessão de origem, e imprime a última resposta do Claude. Quando essa conta atinge o limite, a conversa continua como outra conta ([Subagentes em outras contas](/features/agent)). Dentro do herdr ou do app Herdr, o `--pane` executa a tarefa como um Claude Code interativo em um novo painel ou terminal e pode usar também a conta que o chamou ([No herdr](/features/agent#in-herdr)).
- Dentro do Claude Code, o `/ccam:switch [account]` do plugin passa uma conversa adiante, e o `ccam hook` é o que os hooks do plugin executam.
- Com `auto_switch = true` no `config.toml` (Linux e macOS; desativado por padrão), o hook de limite também encerra uma sessão interativa que o ccam iniciou e a continua em outra conta com espaço, mas só em uma do mesmo tipo: outro assento da mesma organização ou outro plano pessoal ([`auto_switch`](/features/auto-switch)).

Veja [Continuar ao atingir o limite](/features/next), [Escolher uma conta para scripts](/features/pick), [Subagentes em outras contas](/features/agent) e [Sessões em segundo plano de todas as contas](/features/agents).

## Configurações

- `ccam config` lista todas as configurações e seus valores, e `ccam config --help` explica cada uma.
- `ccam config set auto_max_usage 80` altera uma configuração, depois de verificar o valor.
- `ccam config set work.auto false` deixa `work` fora das escolhas automáticas; o `ccam work` ainda a inicia.
- `ccam config set work.slot 1` altera o número de `work`. Um número que já está em uso é trocado.
- `ccam config unset auto_max_usage` devolve uma configuração ao padrão.

As configurações de uma conta se escrevem `<account>.<setting>`: `auto`, `max_usage`, `priority` e `slot`. O `ccam config get <setting>` imprime um valor para um script, e o `ccam config path` imprime onde fica o `config.toml`. O que as configurações das escolhas automáticas fazem está em [Como o ccam escolhe uma conta](/docs/account-selection#settings).

## Barra de menus e Claude Desktop

- `ccam menubar install` coloca o uso de todas as contas na barra de menus do macOS, por meio do [SwiftBar](https://github.com/swiftbar/SwiftBar) (`brew install swiftbar`). O menu também abre o Claude Code como uma conta, define a conta padrão e ativa ou desativa as escolhas automáticas de uma conta. O `ccam menubar uninstall` remove tudo isso.
- `ccam desktop work` abre uma janela do Claude Desktop para `work`, ao lado da sua janela normal e das de suas outras contas. O `ccam desktop` lista as janelas, e o `ccam desktop work --delete` exclui a pasta de uma delas.

O `ccam desktop` é experimental e funciona no macOS e no Windows. Cada janela é o app instalado, iniciado em uma pasta de dados própria com `--user-data-dir`. A Anthropic não documenta essa opção para o Claude Desktop, então uma versão futura pode deixar de aceitá-la. Faça login uma vez em cada janela: o ccam não copia nenhum login e não verifica em qual conta você faz login. O seu Claude Desktop normal e os dados dele não são lidos nem alterados. No Windows, o app precisa estar instalado por usuário, e uma janela fechada continua rodando até você escolher **File** e depois **Exit**.

## Compartilhamento

- `ccam group` lista os grupos, o que cada um compartilha e as contas de cada um.
- `ccam group add team --items history --members work,side` cria o grupo `team`, que compartilha o histórico de conversas entre `work` e `side`.
- `ccam group set default --add history` faz todas as contas do `default` começarem a compartilhar o histórico.
- `ccam group join team personal` coloca `personal` em `team`.
- `ccam group leave team side --fresh` tira `side` de `team`; com `--fresh`, a conta começa sem os itens do grupo, em vez de ficar com uma cópia deles.
- `ccam share work` mostra o que `work` compartilha e por meio de qual grupo.

Um grupo compartilha itens entre as contas dele. Uma conta pode estar em vários grupos, mas cada item vem de um único grupo. Veja [compartilhamento entre contas](/features/share).

## Copiar uma configuração existente

- `ccam migrate` copia o `~/.claude` para o grupo `default`.
- `ccam --dry-run migrate` mostra o plano sem copiar nada.
- `ccam migrate ~/.claude-work --group work --settings --mcp` copia para o grupo `work` só o `settings.json` e os servidores MCP de `~/.claude-work`.
- `ccam migrate --history --yes` copia só o histórico de conversas, sem perguntar.

O `ccam migrate` copia `settings.json`, `CLAUDE.md`, extensões e servidores MCP de usuário de uma pasta do Claude Code para um grupo, e assim todas as contas que compartilham esses itens passam a tê-los. A pasta de origem só é lida.

- `--settings`, `--memory`, `--extensions`, `--mcp` e `--history` copiam só os itens indicados. Sem elas, em um terminal, uma lista de seleção deixa você escolher, com tudo marcado menos o histórico de conversas; fora de um terminal, tudo é copiado, menos o histórico de conversas.
- `--mcp` também funciona quando o `~/.claude` está vazio ou não existe, mas o `~/.claude.json` tem servidores.
- `-g` ou `--group` escolhe o grupo.
- `-y` ou `--yes` copia sem perguntar e mantém a cópia do grupo quando um arquivo é diferente.

Os logins de servidores MCP não são copiados, porque um login copiado desconecta quem já o tinha; o plano indica as contas que precisam fazer login com `/mcp`. Veja [copiar uma configuração existente](/features/migrate).

## Servidores MCP

- `ccam mcp add fs -- npx -y @modelcontextprotocol/server-filesystem ~/code` adiciona, para todas as contas do grupo, um servidor que executa um comando.
- `ccam mcp add docs --url https://mcp.example.com/mcp --header "Authorization: Bearer $TOKEN"` adiciona um servidor remoto, com um cabeçalho enviado em cada solicitação.
- `ccam mcp add-json db '{"type":"stdio","command":"db-mcp"}'` adiciona um servidor a partir do JSON que o `claude mcp add-json` aceita.
- `ccam mcp list` lista os servidores de todos os grupos e os que só uma conta tem.
- `ccam mcp import work gh` leva para o grupo de `work` o servidor `gh`, que só essa conta tem.
- `ccam mcp remove fs` remove um servidor do grupo.

O `ccam mcp import <account>` leva para o grupo da conta os servidores que só ela tem, inclusive os que valem só para uma pasta (`claude mcp add` simples), que passam a carregar em todas as pastas. Um servidor cujo nome o grupo já usa para uma definição diferente fica de fora; adicione `--force` para substituir a cópia do grupo, da qual o ccam faz backup antes.

## Manutenção

- `ccam doctor` verifica a configuração do ccam sem alterar nada; `ccam doctor --fix` repara o que é seguro reparar, com backups ([Verificar e reparar](/features/doctor)).
- `ccam statusline install` coloca o nome da conta e o uso dela na linha de status do Claude Code.
- `ccam ext` mostra as skills, os comandos, os servidores MCP e os hooks de todas as contas, além dos problemas que impedem que eles carreguem.
- `ccam shims install` recria os links dos atalhos.
- `ccam update` instala a versão mais recente do ccam, e `ccam update --check` só informa se existe uma versão mais nova.
- `ccam uninstall` remove todas as contas, as pastas do ccam e o próprio ccam.
- `ccam version`, `ccam -v` e `ccam --version` imprimem a versão.
- `ccam completion bash` imprime um script de preenchimento automático para o bash; `zsh`, `fish` e `powershell` funcionam do mesmo jeito.

O `ccam update` verifica o checksum SHA-256 da versão antes de substituir o ccam, e `--version v0.2.0` instala uma versão específica. Uma cópia do ccam instalada pelo pacote `.deb` é atualizada com o apt. Veja [atualização](/docs/install#update).

O `ccam uninstall` lista o que vai remover e pergunta antes: todas as contas, do mesmo jeito que o `ccam remove`, os comandos de atalho, as pastas do ccam e o comando `ccam`. Uma pasta importada fica onde está. Veja [desinstalação](/docs/install#uninstall).

## Arquivos

| Caminho | Conteúdo |
| --- | --- |
| `~/.config/ccam/config.toml` | Contas, grupos e configurações (`theme`, `usage_source`, `relay`, `auto_switch`, `cross_org` …). As configurações ficam no início, acima do primeiro `[[group]]`, `[[profile]]` ou `[[folder]]`: uma configuração abaixo de uma tabela pertence a essa tabela, então o ccam avisa sobre ela a cada inicialização e no `ccam doctor`, e os comandos que salvam a configuração se recusam a rodar até que ela seja movida. Quando o ccam salva o arquivo, ele mantém os comentários acima e depois das configurações, das tabelas e das contas; também os de uma conta ou de um grupo que você renomeia; os de uma conta que você remove são descartados, e os comentários dentro de um valor que ocupa várias linhas também |
| `~/.local/share/ccam/profiles/<name>/` | O `CLAUDE_CONFIG_DIR` de cada conta |
| `~/.local/share/ccam/desktop/<name>/` | A pasta de dados da janela do Claude Desktop de cada conta |
| `~/.local/share/ccam/groups/<group>/` | Configurações, servidores MCP, extensões e histórico compartilhados |
| `~/.local/state/ccam/` | Cache de uso, registros de limite, bloqueios, notas e outros estados (veja a lista abaixo da tabela) |
| `~/.local/bin/<shortcut>` | Comandos de atalho como `ccwork`, que são links para o ccam |

A pasta de estado guarda:

- o cache de uso e os registros de limite (`usage/<name>.json`, `usage/<name>.limit.json`);
- os horários de último uso;
- os marcadores de sessão e os bloqueios (`locks/`);
- os atalhos que o ccam criou (`shortcuts.json`);
- uma alteração de grupos que não terminou (`group-change.json`);
- o que o `~/.claude` e o `~/.claude.json` continham na última vez que o ccam olhou, para que o painel ofereça só o que mudou desde então (`claude-home.json`);
- as notas que o `/ccam:switch` e o hook de limite deixam (`handoff/<account>/<session>.json`);
- quando o `ccam pick`, o `ccam agent` ou o `auto_switch` escolheu cada conta pela última vez (`picks/<name>`; uma escolha vale por 2 minutos);
- quando uma conversa passou para outra conta, e para qual, guardado por 180 dias (`moves/<session id>`);
- os tokens de cada hora que a [aba Tokens](/features/dashboard#the-tokens-tab) do painel mostra (`token-hours.json`);
- os resumos do `--brief`, guardados por 7 dias (`brief/<session>.md`);
- as conversas que o `ccam agent` executou, guardadas por 30 dias (`agent/<session id>.json`).

Definir `XDG_CONFIG_HOME`, `XDG_DATA_HOME` ou `XDG_STATE_HOME` muda o local dessas pastas. No Windows, `~` é `%USERPROFILE%` e os atalhos são `<shortcut>.exe`.
