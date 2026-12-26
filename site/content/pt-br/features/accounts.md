---
title: "Adicionar contas"
description: "Adicione contas do Claude Code com ccam add, faça login em uma máquina remota, registre pastas existentes com ccam import e liste, renomeie ou remova contas."
updated: 2026-12-26
order: 1
translation: machine
sourceHash: "710d1d1f0a06"
---

Cada conta do ccam é uma pasta de configuração separada do Claude Code, com o próprio login. O `ccam add` cria uma conta e faz o login dela, e o `ccam import` registra uma pasta que você já tem, como `~/.claude`. Esta página também explica como listar, renomear e remover contas.

## Uso

Sempre que um comando aceita `<name|number>`, você pode informar o nome da conta ou o número do slot dela (a coluna `#` do `ccam list`). O `ccam list` e o `ccam completion` não alteram nada, por isso aceitam `--dry-run`. Os comandos que alteram contas (`add`, `login`, `logout`, `use`, `rename`, `remove` e `import`) recusam essa opção com `` --dry-run is not supported by `ccam add`; nothing was changed `` (com o nome do comando em questão).

### Adicionar uma conta

```sh
ccam add
```

Em um terminal e sem opções, o `ccam add` abre um assistente, que passa por estas etapas:

1. o nome da conta, a menos que você já tenha informado um;
2. como a conta faz login: com um login do Claude agora, com uma chave de API ou com um login do Claude mais tarde;
3. em quais grupos entrar, com `default` marcado (se ainda não houver grupos, ele mostra o que o grupo `default` vai compartilhar);
4. `Create a shortcut command for work? [y/N]`;
5. um resumo para você confirmar.

`Esc` volta uma etapa. Depois do resumo, o ccam cria a conta e, se você escolheu o login do Claude agora, inicia o `claude auth login`, que abre a página de login no navegador.

```sh
ccam add work --shortcut ccwork
ccam add side --no-login --group default --group team
```

Qualquer uma das opções `--group`, `--no-group`, `--shortcut` ou `--no-login`, assim como a execução sem um terminal (a partir de um pipe, por exemplo), pula o assistente e, nesse caso, o nome passa a ser obrigatório. O ccam trata cada opção assim:

- `--shortcut <command>`: o ccam confere o nome do comando com as [regras de atalhos](/features/shortcuts) antes de criar qualquer coisa e cria o comando em `~/.local/bin` como último passo. Sem essa opção, nenhum atalho é criado.
- `--group <group>`: a conta entra nesse grupo em vez do `default`. Repita a opção para entrar em vários grupos. O ccam cria o `default` quando ele não existe, mas recusa qualquer outro grupo que ainda não exista e indica o `ccam group add`.
- `--no-group`: a conta não entra em nenhum grupo e não compartilha nada.
- `--no-login`: o ccam cria a conta sem fazer login. Faça login depois com `ccam login <name>`.
- `--api --key-from <source>`: a conta usa uma chave de API em vez de um login do Claude ([Contas com chave de API](/features/api)).

Os nomes de conta têm de 1 a 32 caracteres entre `a-z`, `0-9`, `-` e `_` e começam com uma letra ou um dígito. Um nome não pode ter só dígitos, porque `ccam 2` significa o slot 2. Também não pode ser um comando do ccam (`add`, `list`, `ls`, `run`, `use`, `next`, `usage`, `u`, `share`, `mcp`, `login`, `logout`, `rename`, `remove`, `rm`, `import`, `migrate`, `doctor`, `shims`, `shortcut`, `completion`, `help`, `version`, `statusline`, `update`, `uninstall`, `folder`, `pick`, `ext`, `group`, `groups`, `hook`, `agent`, `agents`, `attach`, `ccusage`), então `ccam <name>` nunca é ambíguo.

A primeira conta que você adiciona vira a conta padrão. Sem `--group`, uma conta nova entra no grupo `default`. A primeira conta cria esse grupo, que compartilha servidores MCP, configurações, `CLAUDE.md` e extensões; consulte [compartilhamento entre contas](/features/share). No Windows, só é possível criar links para arquivos no Modo de Desenvolvedor. Sem ele, a primeira conta cria o `default` só com `mcp` e `extensions` e avisa (`Note: files can be linked on Windows only in Developer Mode (Settings > System > For developers), so group default shares only mcp, extensions. …`), e o ccam recusa `--group` com um grupo que compartilha configurações, memória ou histórico.

### Fazer login em uma máquina remota

Por SSH, a parte do `claude auth login` que acontece no navegador pode falhar. O Claude Code espera o login em um servidor de retorno na máquina remota (`http://localhost:<port>/callback`), mas o navegador que conclui o login roda no seu computador, onde esse endereço não leva a lugar nenhum, e o navegador mostra um erro como `ERR_CONNECTION_REFUSED`. Mesmo assim, o endereço contém o código de uso único, então o ccam consegue entregá-lo:

<!-- motion:accounts-relay -->

O ccam não entrega o seu terminal ao Claude Code. Ele liga a entrada padrão do Claude Code a um pipe e copia para esse pipe cada linha que você digita, então um código colado no prompt `Paste code here` do Claude Code continua chegando. Quando uma linha é um endereço de retorno, o ccam só a aceita se o host for `localhost`, `127.0.0.1` ou `[::1]`, houver uma porta, o caminho for `/callback` e tanto `code` quanto `state` estiverem presentes; o `http://` pode ser omitido. Em seguida, o ccam acessa esse endereço no servidor, com um tempo limite de 10 segundos e sem seguir redirecionamentos, como o navegador teria feito. A solicitação chega ao servidor de retorno do `claude auth login` que está esperando (a linha tracejada no diagrama). O Claude Code recebe o código e salva o login; no Linux, em `.credentials.json`, na pasta da conta. Uma linha colada nunca faz o ccam contatar outro host.

Antes de o login começar, o ccam mostra isto:

```text
On a remote machine? If your browser ends up on an http://localhost:…/callback page that does not load, paste that address here.
```

Se der certo, ele mostra `→ Passed the sign-in to Claude Code on this machine.`

Enquanto o login espera uma entrada em um terminal, o ccam desliga o eco e o modo de linha do terminal e mostra um `*` para cada caractere digitado, para que um código ou endereço de retorno colado não apareça na tela. O próprio ccam cuida da edição da linha: `Enter` envia a linha, `Backspace` apaga um caractere e `Ctrl+D` em uma linha vazia encerra a entrada. O terminal volta ao normal quando o login termina, e também com `Ctrl+C`, `SIGTERM` ou `SIGHUP`, que continuam encerrando o ccam. Sem um terminal na entrada padrão e na saída de erro padrão, as linhas são copiadas à medida que chegam.

### Registrar uma pasta que você já tem

```sh
ccam import
ccam import ~/.claude-ops --name ops
```

O `ccam import` registra uma pasta no lugar onde ela está, como `dir` no `config.toml`, em vez de criar uma nova. Ele nunca a move nem a copia: com um token de renovação copiado, as cópias desconectariam umas às outras.

Sem uma pasta como argumento, ele procura pastas `~/.claude` e `~/.claude-*` ainda não registradas e pergunta sobre cada uma; `-y` ou `--yes` importa todas as pastas encontradas sem perguntar. Os nomes vêm da pasta (`~/.claude` vira `main`, `~/.claude-work` vira `work`, `~/.claude-2` vira `acct2`). Se o ccam não conseguir tirar um nome da pasta, ou se o nome já estiver em uso, ele lista a pasta junto com o comando `--name` que você deve executar. Uma pasta encontrada que falha aparece como `Skipped <path>: <reason>`, e as outras são importadas.

O `ccam import ~/.claude-ops --name ops` registra só essa pasta, como `ops`; sem `--name`, o nome vem da pasta, como acima. `--name` só funciona junto com uma pasta, então `ccam import --name ops` é recusado com `--name needs a folder: ccam import <folder> --name ops`.

O ccam faz todas as perguntas primeiro, depois recarrega o `config.toml` e registra as pastas, então as alterações que outros comandos do ccam salvaram nesse meio-tempo são mantidas. As linhas `✓` aparecem depois que tudo é salvo.

Sem `CLAUDE_CONFIG_DIR`, o Claude Code guarda o `.claude.json` na sua pasta pessoal, ao lado de `~/.claude`. Por isso, quando você importa o `~/.claude` e ele não tem um `.claude.json` próprio, o ccam cria o link `~/.claude/.claude.json` apontando para `~/.claude.json`. Assim, o `claude` simples e o `ccam main` enxergam a mesma conta.

Se o `~/.claude` tiver um `.claude.json` próprio além do `~/.claude.json`, o ccam mantém os dois e avisa. O `ccam main` usaria o de dentro, e o `claude` simples, o de fora, cada um com os próprios dados de login e servidores MCP. Para ficar com um só, troque o arquivo de dentro por um link (o [doctor](/features/doctor) também aponta isso).

Quando a pasta tem o mesmo login de uma conta registrada (uma pasta copiada), o ccam avisa: a que renovar o login primeiro desconecta a outra, então execute `ccam login <name>` antes de usá-la.

Contas importadas não ficam em nenhum grupo até você adicioná-las a um (`ccam group join <group> <name>`), e nenhum atalho é criado para elas.

### Listar as contas e escolher a padrão

```sh
ccam list
ccam list --json
ccam use 2
```

O `ccam list` (ou `ccam ls`) mostra o slot, o nome, o atalho, o e-mail, os grupos e o último uso de cada conta, com `*` antes da conta padrão. O e-mail é o do login atual da pasta (lido do `.claude.json` dela); quando ele difere do que o ccam registrou, o registrado aparece em seguida como `(was …)`:

```console
$ ccam list
   #  Name      Shortcut  Email             Groups        Last used
*  1  work      ccwork    user@example.com  default team  -
   2  personal  -         me@side.dev       default       -
```

```console
$ ccam list
   #  Name      Shortcut  Email                                     Groups   Last used
*  1  work      ccwork    other@company.com (was work@example.com)  default  2m ago
```

O `ccam list` acrescenta uma coluna `Organization` quando as contas pertencem a mais de uma organização (planos pessoais aparecem como `personal`).

O `ccam list --json` imprime as contas em JSON, para scripts. Cada conta é um objeto com `slot`, `shortcut`, `name`, `email` (o do login atual, como na tabela), `default`, `dir`, `last_used` (omitido quando a conta nunca foi iniciada), `groups`, `share`, `plan` e `org`. O `share` associa cada item (`mcp`, `settings`, `memory`, `extensions`, `history`) ao grupo de onde ele vem, ou a `"local"`.

O `ccam use 2` torna padrão a conta do slot 2, ou seja, a conta que inicia quando você não informa nenhum nome de conta e nenhuma [pasta](/features/folder) tem uma conta definida. Ele só altera `default` no `config.toml` e não aceita opções.

### Fazer login de novo e sair da conta

```sh
ccam login work
ccam login --expired
```

O `ccam login work` faz login de novo na conta existente `work`, do mesmo jeito que o `ccam add` ([Como funciona](#how-it-works), passos 5 e 6). O Claude Code usa o e-mail só como sugestão para a página de login, então você pode acabar conectado a uma conta do Claude diferente da anterior; o ccam compara o novo login com `[profile.login]` e avisa (`ccam: this login is other@company.com, but work was dev@company.com before.`). Ele mantém o novo login e explica como desfazer: ``To undo it, run `ccam login work` again and sign in as dev@company.com.``

Um login em outra conta do Claude também descarta o [registro de limite](/features/usage#the-limit-record) da conta, já que aqueles limites eram da outra conta. Quando outra conta do ccam está conectada à mesma conta do Claude, o ccam avisa que as duas compartilham os limites de uso.

O `ccam login --expired` faz login, uma por vez, em todas as contas que nunca fizeram login ou cujo login expirou, seja porque o token de renovação expirou, seja porque o Claude Code apagou o login depois que o servidor o recusou. Antes de abrir o primeiro navegador, ele verifica se o `config.toml` pode ser salvo. `--expired` é a única opção do `ccam login`.

```sh
ccam logout side
```

O `ccam logout side` executa `claude auth logout` na conta e apaga o e-mail salvo; o registro do login permanece, para que o próximo login seja comparado com ele. O Claude Code revoga o login e exclui o que guarda para a conta, inclusive os logins dos servidores MCP. Por isso, o ccam avisa e pergunta antes quando:

- a conta tem logins de servidores MCP;
- a conta está em execução (as sessões dela também são desconectadas);
- a pasta de outra conta tem o mesmo login (uma pasta copiada), que o logout também revoga.

Por exemplo:

```console
$ ccam logout side
Logging out also removes side's MCP server sign-ins (linear); sign in to them again with /mcp.
Log out side? [y/N]
```

`-y` ou `--yes` faz logout sem perguntar. Para entrar como outra conta do Claude, basta o `ccam login <name>`, que mantém os logins de MCP.

### Renomear e remover contas

```sh
ccam rename side personal
ccam remove personal
```

O `ccam rename side personal` dá à conta `side` o nome `personal`. A pasta, o estado que o ccam guarda com o nome da conta e as notas de sessão passam para o novo nome; se a conta era a padrão, continua sendo, e o atalho mantém o próprio nome e continua funcionando. O comando não aceita opções.

O `ccam remove personal` pergunta antes. Depois, se foi o ccam que criou a pasta da conta, faz logout dela, move a pasta para a lixeira em `~/.local/share/ccam/trash/` e exclui o atalho da conta. `-y` ou `--yes` remove sem perguntar. Uma conta registrada com `ccam import` mantém a pasta e o login ([Segurança e casos especiais](#safety-and-edge-cases)).

Os dois comandos se recusam a rodar enquanto o Claude Code estiver em execução como a conta. A seção [Renomear e remover](#rename-and-remove) lista o que muda de lugar, em que ordem, e quando a pasta mantém o nome antigo.

### Preenchimento automático no shell

```sh
ccam completion zsh > "${fpath[1]}/_ccam"
```

O `ccam completion zsh` imprime um script de preenchimento automático para o zsh que também completa os nomes das contas; o exemplo o salva na primeira pasta do `fpath` do zsh. `bash`, `fish` e `powershell` funcionam do mesmo jeito, e qualquer outro shell falha com `only bash, zsh, fish and powershell are supported`.

## Como funciona

Adicionar uma conta cria a pasta dela, coloca a conta nos grupos, salva a configuração, faz o login e cria o atalho, nessa ordem. Quando você executa `ccam add work --shortcut ccwork`, o ccam segue estes passos:

<!-- motion:accounts-add -->

1. O ccam verifica o nome e o atalho antes de criar qualquer coisa.
2. O ccam cria `~/.local/share/ccam/profiles/work/` com o modo `0700` e dá à conta o menor número de slot livre, então o número de uma conta removida é reaproveitado. A primeira conta vira a padrão.
3. A conta entra nos grupos dela (`default`, a menos que `--group` ou `--no-group` diga outra coisa; a primeira conta cria o `default`), e o ccam cria na pasta nova, ainda vazia, links para esses grupos, por exemplo de `settings.json` para `groups/default/settings.json`. Se isso falhar, a pasta nova é removida, porque uma pasta que sobrasse bloquearia todas as novas tentativas com `folder already exists`.
4. A conta é salva em `~/.config/ccam/config.toml` por meio de um arquivo temporário, `fsync` e `rename`, para que uma falha nunca deixe uma configuração gravada pela metade.
5. O ccam inicia o `claude auth login` com `CLAUDE_CONFIG_DIR` apontando para a pasta da conta e `--email` com o último e-mail da conta, para que a página de login já venha preenchida. Se o login falhar, a conta continua lá, e o ccam mostra o erro e pede que você execute `ccam login work` mais tarde.
6. O ccam lê `oauthAccount` em `profiles/work/.claude.json`: o e-mail, os IDs da conta e da organização, o nome da organização e o plano (`claude_max`, `claude_team` …). Esse arquivo pode ter vários megabytes, então o ccam procura só essa chave em vez de analisar o arquivo inteiro. Esses dados ficam guardados em `[profile.login]`, no `config.toml`.
7. O ccam cria o link `~/.local/bin/ccwork` para o binário do ccam, que, ao iniciar, procura `argv[0]` no `config.toml`, e registra o link em `~/.local/state/ccam/shortcuts.json`. Se não for possível criar o link, a conta é adicionada mesmo assim, o ccam explica o motivo (`Could not create shortcuts: …`) e o resumo mostra `shortcut: ccwork (not created; see above)`.

Um login pode levar minutos, e outro processo do ccam pode salvar a configuração nesse meio-tempo. Por isso, os comandos que esperam recarregam o `config.toml`, aplicam a única alteração que fazem (aqui, o e-mail) e salvam. Pelo mesmo motivo, o `ccam remove` recarrega a configuração depois da pergunta.

### Renomear e remover

O `ccam rename` e o `ccam remove` atuam na pasta da conta e no que o ccam guarda com o nome da conta em outros lugares:

- `~/.local/state/ccam/last-used/<name>`;
- `~/.local/state/ccam/mcp/<name>`;
- os caches de uso `~/.local/state/ccam/usage/<name>.json` e `<name>.statusline.json`;
- o registro de limite `<name>.limit.json`;
- as notas de sessão em `~/.local/state/ccam/handoff/<name>/`.

O `ccam remove work` cuida desses itens nesta ordem:

<!-- motion:accounts-remove -->

1. Primeiro, o `ccam remove` se recusa a continuar se a conta estiver em execução; depois, pergunta e verifica de novo após a sua resposta (isso detecta uma sessão iniciada enquanto a pergunta estava aberta).
2. Verifica se o `config.toml` pode ser salvo antes de alterar qualquer coisa.
3. Se a conta compartilha extensões, o ccam reescreve o `installed_plugins.json` e o `known_marketplaces.json` do grupo, porque o Claude Code guarda caminhos absolutos de plugins que podem passar pela pasta desta conta.
4. Em seguida, uma conta gerenciada (uma conta cuja pasta o ccam criou, e não uma registrada com `ccam import`) é desconectada: o `claude auth logout` roda na pasta dela, para que nenhum login válido fique esperando na lixeira (ou, no macOS, em um item do Acesso às Chaves com o nome da pasta, que uma futura conta com esse nome herdaria). Esse passo é pulado para uma conta com chave de API e quando a pasta de outra conta tem o mesmo login, que o logout também revogaria. Se o logout falhar, o ccam informa a falha e a remoção continua.
5. O ccam move a pasta para `~/.local/share/ccam/trash/<name>-<time>/`, a conta sai do `config.toml`, esses caminhos são excluídos para que uma futura conta com o mesmo nome não os herde, e o link do atalho é removido: `✓ side removed (folder moved to /home/you/.local/share/ccam/trash/side-20261023-212306; logged out first)`.

Se, no fim, o `config.toml` não puder ser salvo, a pasta volta da lixeira. Para recuperar uma conta removida, mova a pasta de volta da lixeira e faça login de novo.

O `ccam rename` renomeia a pasta e reescreve os caminhos de plugins no `plugins/` dela, trocando a pasta antiga pela nova. Ele passa esses caminhos para o novo nome e mantém a conta como padrão, se ela já era. Também atualiza as notas de sessão, para que o `ccam next --continue` continue a encontrá-las. O atalho mantém o nome. Se a reescrita dos plugins falhar, ou se o `config.toml` não puder ser salvo, a pasta volta ao nome antigo.

No macOS, e no Windows quando o Claude Code guarda os logins no Gerenciador de Credenciais, a pasta em si mantém o nome antigo, porque o login e os logins de MCP ficam guardados sob o caminho da pasta, e uma pasta movida perderia o login. A configuração então registra a pasta como `folder` ao lado do novo nome, e o ccam avisa `its folder stays …: the macOS Keychain keeps the login under the folder's path`.

## Segurança e casos especiais

- O `ccam rename` e o `ccam remove` se recusam a rodar enquanto a conta estiver em execução, com ``work is running; quit its Claude Code sessions first (`ccam agents` lists them, `ccam work stop <id>` ends a background one)``, porque a sessão continua gravando na pasta. A verificação cobre o Claude Code iniciado de qualquer forma: pelo ccam, pelo `claude` simples, por uma IDE, por sessões em segundo plano e pelo daemon delas.
- O `ccam rename`, o `ccam remove` e o `ccam logout` se recusam a rodar enquanto outro processo do ccam renova ou altera aquele login: ``another ccam process is using the login of work right now (a refresh, rename, remove or logout); try again in a moment``.
- Enquanto outro processo do ccam estiver alterando os grupos, o `ccam rename` e o `ccam remove` se recusam com `another ccam process is changing the groups right now; try again when it is done`; se uma alteração parou no meio, com ``the last group change stopped halfway; finish it with `ccam doctor --fix` first``.
- Em uma conta importada, o `ccam remove` mantém a pasta e o login dela, para o `claude` simples. Se a conta estiver em grupos, primeiro ela sai deles como faz o `ccam group leave`: cada item compartilhado vira, na pasta, uma cópia do que está no grupo, e os servidores MCP do grupo vão para o `.claude.json` dela. Depois, o registro da conta é desfeito: `✓ main unregistered (folder ... left in place; it left its groups with a copy of what they share)`. Os backups do `.claude.json` dela que o ccam criou vão para `<folder>/.ccam-backup/mcp-<time>`; se não puderem ser movidos, ficam em `~/.local/state/ccam/mcp/<name>/backups`, e a mensagem avisa. O seu `~/.claude` não vai para a lixeira.
- Duas contas não podem ter a mesma pasta: um `config.toml` que cite uma pasta duas vezes não carrega.
- O `ccam add` recusa um nome cuja pasta já existe em `profiles/` e indica o `ccam import`. No macOS, ele também para quando o Acesso às Chaves ainda guarda um login ou logins de MCP para o caminho da nova pasta, deixados por uma versão mais antiga do ccam, e indica o comando `security delete-generic-password` que os remove. Se o `config.toml` não puder ser salvo, a nova pasta é removida.
- O `ccam import` recusa uma pasta que já está registrada, um caminho que não é uma pasta e um nome que já está em uso. O ccam também avisa quando a pasta é uma cópia do `~/.claude` (com o mesmo login), mesmo que o próprio `~/.claude` não esteja registrado.
- O `ccam logout` pergunta antes quando a conta está em execução; o `ccam login` não verifica isso.
- Se o ccam não conseguir repassar o login ao Claude Code, por exemplo porque o login já terminou, ele mostra `ccam: could not pass the sign-in to Claude Code:` com o motivo. Um erro HTTP geralmente significa que o código expirou; comece o login de novo.

## Relacionados

- [Configuração inicial](/docs/quick-start)
- [Trocar de conta](/features/launch)
- [Comandos de atalho](/features/shortcuts)
- [Compartilhamento entre contas](/features/share)
- [Contas com chave de API](/features/api)
