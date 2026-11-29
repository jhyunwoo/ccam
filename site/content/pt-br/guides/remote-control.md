---
title: "Usar o Remote Control com o ccam"
description: "Inicie o Remote Control do Claude Code como qualquer conta com ccam <name> rc: opções, por que o ccam propõe copiar servidores MCP e como resolver problemas."
updated: 2026-11-29
order: 3
translation: machine
sourceHash: "e00b1dda83c0"
---

O `ccam work rc` inicia o Remote Control do Claude Code como a conta `work`, para você controlar as sessões deste computador pelo claude.ai/code ou pelo app do Claude no celular. Funciona como o `claude rc`, com uma diferença: se a conta compartilha servidores MCP, o ccam pergunta uma vez se deve copiá-los para o `.claude.json` da conta, porque as sessões do Remote Control só leem servidores desse arquivo.

## Como iniciar

```sh
ccam work rc
ccam 2 rc
ccam work remote-control
```

O `ccam work rc` inicia o Remote Control como a conta `work`, e o `ccam 2 rc`, como a conta de número 2 no `ccam list`. `remote-control` é o nome longo de `rc`. Um [atalho](/features/shortcuts) funciona do mesmo jeito: `ccwork rc` equivale a `ccam work rc`. Execute o comando na pasta em que você quer trabalhar e depois abra o claude.ai/code ou o app do Claude, com login na mesma conta do Claude que a conta `work` usa.

```sh
ccam work rc --name laptop
ccam work rc --spawn worktree
```

As opções que vêm depois de `rc` vão para o Remote Control sem alterações: `--name laptop` dá nome à sessão mostrada no claude.ai/code, e `--spawn worktree` inicia cada sessão nova no próprio git worktree ([opções do Remote Control](#remote-control-options)).

```sh
ccam --dry-run work rc
```

O `--dry-run` antes da conta imprime o comando em vez de executá-lo ([opções do ccam](#ccam-options-and-settings)).

## Opções

Há dois tipos de opção aqui: as do ccam, que vêm antes do nome da conta ou ficam nas configurações do ccam, e as do Remote Control, que vêm depois de `rc` e chegam ao Claude Code sem alterações.

### Opções e configurações do ccam

| Opção ou configuração | O que faz | Padrão |
| --- | --- | --- |
| `--dry-run` (antes da conta) | Imprime o ambiente e o comando, além do aviso de MCP, se houver. Não pergunta nem copia nada | desativado |
| `mcp_strategy = "sync"` no início do `~/.config/ccam/config.toml` | Copia os servidores do grupo para o `.claude.json` antes de toda inicialização, com ou sem Remote Control, então o ccam nunca pergunta nada | `"flag"` |
| `ccam group leave <group> work` | Tira a conta do grupo que compartilha MCP com ela. Os servidores do grupo são copiados para o `.claude.json` da conta como servidores dela, então o Remote Control recebe esses servidores e o ccam não pergunta nada; com `--fresh`, a conta fica só com os próprios servidores | no grupo `default` |

Quando a conta compartilha servidores MCP e o `.claude.json` dela não tem a lista atual do grupo, ou quando um servidor copiado sumiu desse arquivo, o ccam pergunta `Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]`. Com `y`, ele copia os servidores; com `N` ou Enter, a conta inicia sem eles.

### Opções do Remote Control

Tudo o que vem depois de `rc` pertence ao Claude Code. Estas são as opções do `claude remote-control` no Claude Code 2.1.304; o `ccam work rc --help` imprime a lista da sua versão.

| Opção | O que faz |
| --- | --- |
| `--name <name>` | Nome da sessão mostrado no claude.ai/code |
| `--remote-control-session-name-prefix <prefix>` | Prefixo dos nomes de sessão gerados (padrão: o nome do host) |
| `-c`, `--continue` | Reconecta à última sessão que o Remote Control registrou para esta pasta, até cerca de 4 horas depois |
| `--session-id <id>` | Reconecta a uma sessão específica |
| `--permission-mode <mode>` | Modo de permissão das sessões novas: `acceptEdits`, `auto`, `bypassPermissions`, `default`, `dontAsk` ou `plan` |
| `--spawn <mode>` | `same-dir` (padrão), `worktree` (um git worktree por sessão) ou `session` (uma única sessão; o Remote Control encerra quando ela termina) |
| `--capacity <N>` | Número máximo de sessões simultâneas nos modos `same-dir` e `worktree` (padrão: 32) |
| `--[no-]create-session-in-dir` | Cria uma primeira sessão na pasta atual ao iniciar (ativado por padrão) |
| `--[no-]chrome` | Claude in Chrome nas sessões novas (desativado por padrão) |
| `-d`, `--debug`, `--debug-file <path>`, `-v`, `--verbose` | Saída de depuração e saída detalhada |

O ccam lê o comando do Claude Code do mesmo jeito que o próprio Claude Code, pulando cada opção junto com o valor dela. Por isso, tanto `ccam work rc --name laptop` quanto `ccam work --model opus rc` iniciam o Remote Control. Uma opção que o ccam não conhece é tratada como uma opção sem valor; por segurança, coloque `rc` logo depois do nome da conta.

## O que o ccam faz

A inicialização segue o caminho de sempre ([Trocar de conta](/features/launch)), com uma mudança na etapa de MCP:

<!-- motion:launch-rc -->

1. O ccam encontra a conta, verifica os links de compartilhamento dela e localiza o `claude`, como em qualquer inicialização.
2. Percebe que o comando é `rc` ou `remote-control` e deixa o `--mcp-config` de fora.
3. Se a conta compartilha servidores MCP, compara o `mcp.json` do grupo com o `sync-stamp` em `~/.local/state/ccam/mcp/work/` e confere se todos os servidores do grupo ainda estão no `.claude.json`. Se o `.claude.json` já tiver os servidores atuais, ou se o grupo não tiver nenhum, vai direto para o passo 6.
4. Caso contrário, lista os servidores que faltariam nas sessões:

   ```console
   $ ccam work rc
   ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
   Copy them into .claude.json (a backup is kept; the account's own servers stay)? [y/N]
   ```

5. Com `y`, salva um backup do `.claude.json`, obtém o bloqueio do próprio Claude Code, acrescenta os servidores do grupo a `mcpServers` e mantém os outros servidores da conta. Se a conta tiver um servidor próprio com o mesmo nome de um servidor do grupo, o ccam fica com o da conta e avisa. Com `N`, sem terminal ou com a conta em execução, não altera nada e avisa:

   ```console
         Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
   ```

6. Registra a sessão, define `CLAUDE_CONFIG_DIR` com a pasta da conta e se substitui por `claude rc` com `exec`.

A partir daí, o Remote Control continua rodando como servidor. Toda sessão que ele inicia para você é um processo filho desse servidor e, por isso, roda como `work`: com o login, as configurações e o histórico de conversas de `work`, e gastando o limite de uso de `work`. O ccam considera a conta em execução enquanto um servidor do Remote Control iniciado por ele estiver rodando. Um servidor iniciado com o `claude remote-control` simples só conta enquanto tiver sessões; o ccam não enxerga um servidor que ainda não tem nenhuma.

A simulação mostra a diferença: uma inicialização normal leva os servidores do grupo como argumento, e o Remote Control não:

```console
$ ccam --dry-run work
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json
$ ccam --dry-run work rc
ccam: Remote Control sessions only get MCP servers stored in account work's .claude.json, not the shared MCP servers (ctx, fs).
      Starting without them. To copy them before every launch instead, set mcp_strategy = "sync" in ~/.config/ccam/config.toml
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude rc
```

## Por que funciona assim

**O Remote Control não aceita `--mcp-config`.** Nas inicializações normais, o ccam passa os servidores do grupo ao Claude Code como `--mcp-config=<path>` e nunca grava nos arquivos do Claude Code. O `claude remote-control` recusa essa opção antes do nome do comando e não aceita nenhuma depois dele. Por isso, antes do ccam 0.6.0, o `ccam work rc` falhava em todas as contas que compartilhavam servidores MCP. Agora o ccam deixa a opção de fora.

**As sessões do Remote Control só leem servidores do `.claude.json`.** As sessões que o Remote Control inicia não herdam opções da linha de comando. O único lugar em que elas encontram servidores MCP de usuário é o `.claude.json` da conta. Esse arquivo também guarda os dados de login da conta e o estado de cada pasta, então o ccam não pode transformá-lo em um link para uma cópia compartilhada, como faz com o `settings.json`. Copiar os servidores para dentro dele é a única forma de entregar a lista compartilhada às sessões.

**O ccam pergunta antes de gravar.** Com a estratégia flag, que é a padrão, o ccam não mexe no `.claude.json` ao iniciar uma conta. O Remote Control é a única inicialização em que ele precisa gravar nesse arquivo, por isso pergunta antes, guarda um backup e não toca em nada além de `mcpServers`. (Fora das inicializações, sair do compartilhamento de MCP ou voltar a ele e o `ccam mcp import` também gravam ali, como os planos deles informam.)

**Ele não grava enquanto a conta está em execução.** O Claude Code reescreve o `.claude.json` durante a sessão, e uma alteração feita de fora seria perdida ou sobrescrita. Por isso, o ccam pula a cópia quando qualquer sessão da conta está rodando, inclusive outro servidor do Remote Control e o Claude Code iniciado sem o ccam.

**Ele pergunta uma vez a cada mudança.** Depois de uma cópia, o `sync-stamp` guarda a data de modificação do `mcp.json` do grupo. O ccam só pergunta de novo quando esse arquivo muda, por exemplo depois de um `ccam mcp add`, ou quando um servidor copiado some do `.claude.json`. Se você responder `N`, ainda não existe cópia, então ele pergunta a cada inicialização do Remote Control.

**O `ccam mcp` mantém as cópias atualizadas.** Quando os nomes coincidem, uma entrada do `.claude.json` prevalece sobre o `--mcp-config`, então uma cópia antiga esconderia uma definição mais nova também nas inicializações normais. Por isso, o `ccam mcp add`, `add-json`, `remove` e `import`, e também o `ccam migrate`, atualizam as cópias de todas as contas que não estão em execução e avisam quando uma cópia mudou:

```console
$ ccam mcp add ctx --url https://mcp.context7.com/mcp
✓ ctx added in group default — applies from the next launch
✓ Updated the copy in account work's .claude.json (made for Remote Control)
```

**Sem terminal, a resposta é não.** O Remote Control muitas vezes roda a partir de um script, de um serviço ou com `nohup`, onde ninguém pode responder. Nesses casos, o ccam inicia sem os servidores em vez de ficar esperando.

## Problemas e soluções

### Os servidores MCP compartilhados não aparecem nas sessões do Remote Control

Você respondeu `N` à pergunta, não havia terminal ou a conta estava em execução. Pare o Remote Control, feche as outras sessões da conta e execute `ccam work rc` de novo em um terminal, respondendo `y`. Para não ver mais a pergunta, defina `mcp_strategy = "sync"` no `~/.config/ccam/config.toml`. Os servidores de uma sessão não mudam enquanto ela está rodando, então inicie uma sessão nova depois da cópia.

### "Account work is running, so its .claude.json is left alone"

Ainda há uma sessão de `work` aberta: um `ccam work` normal, um atalho ou outro servidor do Remote Control. Saia dela e execute `ccam work rc` de novo. Sessões de outras contas não contam.

### O ccam pergunta toda vez

Você ainda não copiou os servidores. Responda `y` uma vez ou defina `mcp_strategy = "sync"`. Se você nunca quiser os servidores no Remote Control, pare de compartilhar MCP com a conta sem ficar com eles: `ccam group leave default work --fresh`, ou deixe o MCP em um grupo próprio do qual a conta não faça parte. Um `ccam group leave` simples copia os servidores do grupo para o `.claude.json` da conta, e assim o Remote Control passa a tê-los.

### O `ccam work rc` falha na hora com um erro sobre `--mcp-config`

O seu ccam é anterior à versão 0.6.0 e passa `--mcp-config` para o Remote Control. Execute `ccam update`. Com um ccam atual, o mesmo erro indica que uma opção desconhecida com valor veio antes de `rc` e o ccam confundiu o valor com o comando; coloque `rc` logo depois do nome da conta.

### Uma alteração feita com `ccam mcp` não chega ao Remote Control

O `ccam mcp add` e o `remove` só atualizam as cópias das contas que não estão em execução, e avisam: `Note: account work is running, so the copy in its .claude.json stays as it was until its next Remote Control launch.` Pare o Remote Control e inicie-o de novo; o ccam percebe que o `mcp.json` mudou e pergunta outra vez.

### Um servidor meu é usado no lugar do servidor do grupo

Se a conta tem um servidor próprio com o mesmo nome de um servidor do grupo, a cópia o deixa onde está e avisa: `account work has its own MCP servers fs, so group default's servers with those names are not copied there`. Para usar o do grupo, remova o da conta (`claude mcp remove -s user <name>`). Para dar a sua versão a todas as contas, leve-a para o grupo com `ccam mcp import work <server> --force`. Os backups do `.claude.json` ficam em `~/.local/state/ccam/mcp/work/backups/`, que guarda os cinco mais recentes.

### Quero remover os servidores copiados

O `ccam mcp remove <server>` remove um servidor do grupo e de todas as cópias. Para voltar ao estado de antes da cópia, restaure o backup mais recente de `~/.local/state/ccam/mcp/work/backups/` enquanto nenhuma sessão da conta estiver rodando.

### O Remote Control pergunta se deve confiar na pasta, ou encerra sem terminal

A confiança em pastas fica guardada no `.claude.json` de cada conta, então uma pasta em que você confiou como `personal` é nova para `work`. Execute `ccam work` uma vez nessa pasta e aceite; depois, inicie o Remote Control ali.

### "You must be logged in with a Claude account that has a subscription"

O Remote Control exige um login com assinatura do Claude. Confira o e-mail da conta no `ccam list` e, se precisar, faça login de novo com `ccam login work`.

### A sessão não aparece no celular

O app do Claude ou o claude.ai/code está conectado a outra conta do Claude. Compare com o e-mail que o `ccam list` mostra para `work`.

### O ccam avisa que outra sessão do Claude Code compartilha o histórico de conversas nesta pasta

Outra conta do mesmo grupo de histórico está rodando na mesma pasta. Se as duas contas continuarem a mesma conversa, as sessões podem misturar o histórico. Responda `y` só se elas forem trabalhar em conversas diferentes, ou inicie o Remote Control em outra pasta.

## Relacionados

- [Trocar de conta](/features/launch)
- [Servidores MCP compartilhados](/features/mcp)
- [Compartilhamento entre contas](/features/share)
- [Adicionar contas](/features/accounts)
