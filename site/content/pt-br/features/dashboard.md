---
title: "O painel"
description: "No terminal, o ccam abre um painel em tela cheia com contas, grupos, regras de pasta, extensões e verificações; toda alteração mostra o plano antes."
updated: 2026-12-30
order: 10
translation: machine
sourceHash: "a910039104e5"
---

Quando a entrada e a saída padrão são um terminal, o `ccam` sem argumentos abre um painel em tela cheia; fora de um terminal, ele imprime a saída do `ccam list`. O painel mostra todas as contas com o uso e os grupos de cada uma e faz o mesmo que os comandos: inicia contas, adiciona contas, faz login, altera grupos, define regras de pasta, lista sessões em segundo plano, verifica e repara. Ao iniciar uma conta ou se conectar a uma sessão em segundo plano, o painel fecha. Ao adicionar uma conta ou fazer login, ele cede o terminal por um momento e depois volta.

```console
 ccam v0.14.0 · 3 accounts · 2 groups               ✔ default · ▸ this folder · • running

 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Your Claude accounts and their usage limits; enter launches the selected one.

 All accounts (2 of 3)  5-hour ████░░░░  48%   Weekly ██████░░  70%   Fable ████░░░░  49%
    # Account       5-hour        Weekly        Fable         Last  Groups
   1. personal ✔  ↻  72% 1h 40m    41% 3d 6h     88% 3d 6h    -     default
 ❯ 2. work      ▸•   25% 4h 12m   100% 22m       10% 5d 2h    -     default team
   3. side          ✘ not logged in                           -     no group

 enter to launch · n for most room · r to refresh · a to add · ? for shortcuts
```

A linha abaixo dos nomes das abas resume em uma frase para que serve a aba atual. Em um terminal mais largo, a aba Accounts também mostra o e-mail de cada conta. Em um terminal com cerca de 92 colunas ou mais, o fim da linha de abas indica, em todas as abas, se o [`auto_switch`](/features/auto-switch) está ativado (Linux e macOS; o Windows o ignora); a [aba Settings](#the-settings-tab) o ativa ou desativa. Quando ele está ativado, a aba Health lista o que ainda falta para funcionar: o Claude Code 2.1.214 ou posterior e o plugin do ccam ativado em todas as contas que fazem login com uma assinatura do Claude. Enquanto as [prioridades](/docs/account-selection#priority) estão ativadas, a linha das abas também mostra `priority on` quando há espaço, e a aba Accounts ganha uma coluna `Prio` (`-` para nenhuma). Quando as contas são escolhidas por uma [estratégia](/docs/account-selection#choosing-by-usage) diferente da padrão, a linha das abas a nomeia quando há espaço: `by weekly reset`, `by 5-hour reset` ou `by balance`. Um terminal estreito remove primeiro `priority on` e depois a estratégia.

Sempre que abre, o painel consulta o GitHub em segundo plano para saber se existe uma versão mais recente do ccam. O primeiro quadro nunca espera essa resposta, e nada aparece quando você está sem conexão. Se houver uma versão nova, uma linha abaixo do título a recomenda:

```console
 ● ccam 0.10.2 is available (you have 0.10.1) · press U to update
```

`U` pede confirmação e depois atualiza do mesmo jeito que o [`ccam update`](/features/update): confere os checksums SHA-256 da versão e substitui o ccam em um único passo. O painel aberto continua sendo a versão antiga, então saia e inicie o `ccam` de novo. Quando não é possível atualizar pelo painel, por exemplo em uma cópia do ccam instalada pelo pacote `.deb`, o painel mostra a mesma orientação que o `ccam update` e mantém a oferta.

O painel desenha o primeiro quadro só com o `config.toml`, em bem menos de 100 ms, e o uso vai aparecendo conforme cada conta responde. Cada limite tem a própria coluna: a janela de 5 horas, a janela semanal de todos os modelos e a janela semanal própria do Fable; `-` indica que a conta não tem essa janela. Cada coluna mostra a porcentagem usada e quanto falta para a janela reiniciar (`1h 40m`, `3d 6h`), em contagem regressiva enquanto o painel fica aberto. Em um terminal com cerca de 94 colunas ou mais, uma barra aparece antes da porcentagem. A porcentagem fica amarela em 80% e vermelha em 100%. `↻` marca uma conta que tem um reinício de limite ainda não usado, que o `/limit-reset` do Claude Code pode aproveitar. O ccam só sabe disso pelo que o Claude Code salvou na pasta da conta na última vez que rodou ali, e só se isso aconteceu nos últimos três dias. Por isso, uma conta sem a marca ainda pode ter um, e o painel não sabe dizer quantos. Se uma consulta falhar, os valores em cache aparecem esmaecidos. Uma janela que o Claude Code informou como cheia mostra 100% até reiniciar.

Uma conta cujo token de acesso expirou, como acontece depois de algumas horas sem uso, mostra primeiro os valores em cache esmaecidos. Enquanto isso, o ccam renova o token, como faz o [`ccam usage --refresh`](/features/usage#expired-logins), e depois mostra os valores atuais. Quando não foi possível renovar o token, os valores continuam esmaecidos ou, se não há nenhum, aparece um `⚠ token expired` esmaecido. Fora do Acesso às Chaves do macOS, por exemplo, o ccam não renova o login de uma conta em execução. Quando a pasta de outra conta guarda o mesmo login, o ccam só o renova quando você aperta `r`, porque a renovação faz logout da outra conta. `⚠ login expired` significa que a conta precisa de `ccam login`.

Com duas ou mais contas, a linha acima da tabela mostra quanto dos limites de todas as contas está em uso: para cada janela, a média das porcentagens das contas que a informam, e uma conta no limite conta como 100%. `All accounts (2 of 3)` significa que uma conta não tem dados (ainda carregando, sem login ou com chave de API); o Fable só considera as contas que têm uma janela do Fable. Em um terminal com menos de cerca de 75 colunas, essa linha mostra as porcentagens sem barras, e abaixo de cerca de 62 colunas ela começa com `All (2 of 3)`. Quando as contas não cabem todas na tela, essa linha e os títulos das colunas ficam acima delas, e `↑ 2 more` e `↓ 1 more` contam as contas fora da vista.

## Abas

| Aba | O que mostra | Teclas |
| --- | --- | --- |
| Accounts | número, nome, e-mail, uso de 5 horas, semanal e do Fable com o tempo até cada reinício, último uso e grupos; `✔` marca a conta padrão, `▸` a conta desta pasta, `•` uma conta em execução (inclusive com o Claude Code iniciado sem o ccam: o `claude` simples, uma IDE, sessões em segundo plano e o daemon delas) e `↻` uma conta com um reinício de limite não usado | abaixo |
| Agents | o que o [`ccam agents`](/features/agents) lista: as sessões em segundo plano e as sessões abertas de todas as contas, com estado, pasta e hora de início (abaixo) | `enter` conectar (como o `ccam attach`), `x` parar, `r` recarregar |
| Tokens | os tokens enviados e recebidos por hora ou por dia, de todas as contas ou de uma só, em um gráfico e em uma tabela (abaixo) | `d` horas ou dias, `a` a próxima conta, `↑`/`↓` mover, `r` contar de novo |
| Groups | cada grupo, o que ele compartilha e as contas dele, além das contas sem grupo | `enter` editar, `n` novo, `e` renomear, `x` remover |
| Folders | as regras do [`ccam folder`](/features/folder) e a que vale aqui, mesmo que você tenha chegado à pasta por um link simbólico (regras novas são salvas com os links já resolvidos) | `n` usar uma conta aqui, `enter` alterar, `x` remover |
| Extensions | o que o [`ccam ext`](/features/ext) mostra: cada extensão uma única vez, com os grupos de onde vem; `off:` com as contas em que um plugin não está ativado; os servidores próprios da conta que valem só para esta pasta; a seção `This folder's project`; e os problemas que não pertencem a nenhuma conta | `r` recarregar |
| Sign-ins | os servidores MCP em que cada conta ainda precisa fazer login, com um link de login e o estado dele (abaixo) | `enter` abrir o link, `o` abrir todos os links em espera, `p` colar a URL de redirecionamento, `x` pular, `r` verificar de novo |
| Health | o relatório do [`ccam doctor`](/features/doctor), com uma caixa por conta (abaixo) | `f` reparar a caixa selecionada, `F` reparar tudo (`doctor --fix`), `↑`/`↓` passar de uma caixa a outra |
| Settings | se as [prioridades](/docs/account-selection#priority) estão ativadas, como as contas são [escolhidas por uso](/docs/account-selection#choosing-by-usage) e se o [`auto_switch`](/features/auto-switch) está ativado (abaixo) | `↑`/`↓` mover, `enter` ativar ou desativar, ou escolher |

`←`/`→` ou `Tab` trocam de aba, e `?` lista as teclas da aba atual. `r` atualiza o uso sem passar pelo cache de curta duração, renova os tokens de acesso expirados e recarrega as abas Agents, Tokens, Extensions, Sign-ins e Health. `q` ou `Esc` fecham o painel. Antes de sair ou de iniciar uma conta, o painel espera a resposta de uma renovação que já foi enviada, porque o servidor pode ter substituído o token de renovação, e o login atualizado só vem nessa resposta.

## Teclas da aba Accounts

| Tecla | O que faz |
| --- | --- |
| `Enter` | Inicia o Claude Code como a conta selecionada |
| `1`–`9` | Vai até a conta com esse número; digite `1` `2` em sequência rápida para chegar à 12. Só o `Enter` inicia a conta |
| `↑`/`↓`, `k`/`j` | Move a seleção |
| `n` | Inicia a conta que o [`ccam next --auto`](/features/next) escolheria ([como ele escolhe](/docs/account-selection#choosing-by-usage)) |
| `o` | Inicia com opções: `--continue`, `--resume`, outros argumentos ou uma simulação |
| `u` | Mostra os detalhes do uso: as janelas de 5 horas, semanal e por modelo com os reinícios, se a conta tem um reinício de limite não usado e de onde vêm os números |
| `a` | Adiciona uma conta (com o assistente descrito abaixo) |
| `l` | Faz login de novo |
| `s` | Escolhe os grupos da conta |
| `d` | Torna a conta padrão |
| `f` | Usa a conta na pasta atual |
| `e` | Renomeia a conta |
| `c` | Define ou remove o comando de atalho da conta |
| `p` | Define a [prioridade](/docs/account-selection#priority) da conta: 1 ou mais, o número menor é usado primeiro; vazio para nenhuma. As prioridades só contam enquanto estão ativadas na [aba Settings](#the-settings-tab) |
| `x` | Remove a conta (pergunta antes, com No selecionado) |

## A aba Health

Quando você abre a aba Health, ela executa as verificações do [`ccam doctor`](/features/doctor) e desenha a mesma tela: uma primeira linha com uma marca para cada conta e, abaixo, uma caixa por conta. Cada linha de uma caixa corresponde a uma área verificada, começando por `Folder`, `Login` e `Share links`, com uma marca: `✔` OK, `ℹ` informação, `⚠` aviso ou `✘` erro. Assim você vê na hora qual conta tem problema e onde. Os resultados que não pertencem a nenhuma conta ficam em uma caixa `General`.

```console
 ✘ personal   ⚠ work

 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

 4 problems; f repairs the selected box, F all of them (ccam doctor --fix).
```

`↑`/`↓` passam de uma caixa para a outra, e a caixa selecionada ganha uma borda na cor de destaque. `f` repara só a caixa selecionada, como o `ccam doctor --fix` faria: na caixa de uma conta, repara apenas essa conta; na caixa `General`, os resultados que não pertencem a nenhuma conta (caminhos de plugins e atalhos). As demais contas são apenas verificadas de novo. Antes de reparar, o painel pede confirmação (``Like `ccam doctor --fix`: missing links and group folders are made, and a real file where a link belongs is backed up first; where the group has its own copy, the account then sees the group's. Nothing is lost.``), e uma caixa sem nada a reparar mostra só `nothing to repair in <name>`. `F` repara tudo de uma vez, como o `ccam doctor --fix`, e `r` verifica de novo.

## A aba Agents

A aba Agents mostra o mesmo que o [`ccam agents`](/features/agents) imprime: as sessões em segundo plano e as sessões abertas de todas as contas, com a conta a que cada uma pertence. Ela consulta o Claude Code de todas as contas ao mesmo tempo (`claude agents --json`, com tempo limite de 15 segundos para cada uma) quando você a abre pela primeira vez, ao pressionar `r`, depois de parar uma sessão e depois de uma alteração na configuração. Até todas as contas responderem, ela mostra `Asking every account's Claude Code for its sessions…`.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Background agents and open sessions of every account; enter attaches to one.

    Account   ID        Name   State          Folder      Started
 ❯  work      -         -      open (busy)    ~/code/web  now
    personal  49ec0028  probe  blocked, idle  ~/code/app  12m

 ✘ lab: could not list its sessions: exit status 1 'claude agents --json' is
   not available in this environment.

 enter to attach · x to stop · r to reload · ? for shortcuts
```

`State` traz o estado de uma sessão em segundo plano e o que o processo dela está fazendo, ou `open` no caso de uma sessão interativa, como no `ccam agents`. Se não for possível consultar uma conta, uma linha `✘` abaixo da lista mostra o que o Claude Code respondeu, como a da conta `lab` acima, que está com a visão de agentes desativada. As sessões em segundo plano já encerradas ficam de fora (o `ccam agents --all` as lista). Quando todas as contas respondem e nenhuma tem sessões, a aba mostra ``No sessions. Start one in the background with `ccam <account> --bg "…"`.`` Em um terminal estreito, a aba esconde primeiro `Started`, depois `Name` e por fim `Folder`, e corta os caminhos de pasta longos pela esquerda.

`Enter` em uma sessão em segundo plano fecha o painel e abre a sessão neste terminal, como a conta a que ela pertence, do mesmo jeito que o `ccam attach <id>`. O painel não volta depois (no Claude Code, `←` leva à visão de agentes e `Ctrl+Z` ao shell). Uma sessão aberta não tem ID, então `Enter` e `x` só avisam que é preciso escolher uma sessão em segundo plano. `x` pede confirmação, com `No, keep it` selecionado: ``It runs as personal. Like `ccam personal stop 49ec0028`, Claude Code stops it and keeps its conversation, which `ccam attach 49ec0028` opens again.`` Se você confirmar, o ccam executa `claude stop <id>` como essa conta, mostra ``49ec0028 (personal) stopped; `ccam attach 49ec0028` opens it again`` ou o motivo da falha e lê a lista de novo.

## A aba Tokens

A aba Tokens mostra quantos tokens as contas usaram em cada hora e quanto custaram a preços de API, para você ver quando o trabalho aconteceu e como ele varia ao longo dos dias. Ela conta as mesmas solicitações que o [`ccam tokens`](/features/usage#tokens-per-prompt-ccam-tokens), a partir das conversas deste computador: não as do claude.ai, nem as das mesmas contas em outro computador.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 Tokens sent and received per hour on this computer; cost at API list prices.

 Tokens per hour · all accounts · 24h 1.0B ($1,046) · 7d 6.7B ($5,180) · counted at 14:30

 246.5M │          █
        │          █▂                 ▂     ▆                                             ▁
        │    ▁▆    ██                 █▂  ▁ █                  ▄ ▁▅▅ ▂                   ▄█
        │    ███ ▄▅██▆   ▇            ██ ▇████               ▁▂█ ███▄█   ▁           ▃▅▁ ██
        │   ▂███▅█████▄ ▅█▇         ▃▇██▅█████▅ ▆▇█         ▃███▆█████▅ ▇█▅         ▄███▇██
      0 └─────────────────────────────────────────────────────────────────────────────────▲
                12:00       12-27       12:00       12-28       12:00       12-29

    Hour          Tokens       Cost     Sent  Received  From cache  Requests
 ❯  12-29 14:00   155.2M    $181.06   154.4M    878.4k         89%       460
    12-29 13:00   122.3M    $161.37   121.6M    683.2k         87%       362
    12-29 12:00    41.1M     $94.98    40.9M    195.2k         74%       120
   ↓ 141 more

 d for days · a for one account · r to count again · ? for shortcuts
```

A hora mais recente fica à direita no gráfico e no topo da tabela, e `▲` marca a hora selecionada. `Tokens` é a soma de `Sent` e `Received`. `Cost` é quanto eles custam em dólares americanos pelos preços de tabela da API do Claude, uma estimativa para comparar: uma assinatura não é cobrada com base nela. `Sent` é tudo o que uma solicitação leva: a entrada nova, o que é lido do cache de prompts e o que é gravado nele; `From cache` é a parte que foi lida dele. `d` alterna entre horas (os últimos 30 dias) e dias, e `a` passa de todas as contas para cada conta que tem tokens. `?` representa as solicitações cuja conta nada indica, e as de contas removidas. Em um terminal com menos de 22 linhas, a tabela aparece sem o gráfico.

O Claude Code apaga as conversas antigas, depois de 30 dias, a menos que `cleanupPeriodDays` diga outra coisa; por isso, o ccam guarda os números de cada hora em `~/.local/state/ccam/token-hours.json`: horários, nomes de contas, contagens e custos, nunca o texto de um prompt ou de uma resposta. Na primeira vez que você abre a aba, o ccam lê os últimos 30 dias, o que pode levar alguns segundos; depois disso, só o que chegou desde então. Ele conta quando você abre a aba e com `r`, e nada roda em segundo plano, então abra a aba pelo menos uma vez a cada 30 dias para não deixar lacunas.

## A aba Sign-ins

Cada conta guarda os próprios logins nos servidores MCP, então um servidor que cinco contas carregam exige cinco logins. A aba Sign-ins reúne todos eles em uma única tela e inicia os logins por você. Quando você abre a aba, e ao pressionar `r`, o ccam executa `claude mcp list` como cada uma das contas ao mesmo tempo, na pasta atual e com tempo limite de 60 segundos para cada uma, e fica com os servidores que ele informa como `Needs authentication`: os servidores próprios da conta, os servidores de projeto aprovados da pasta, os servidores de plugins e os conectores do claude.ai. Os servidores que uma conta recebe apenas de um grupo com a estratégia padrão, `mcp_strategy = "flag"`, não aparecem na lista, porque o ccam só os entrega ao Claude Code ao iniciar uma sessão, e nem o `claude mcp list` nem o `claude mcp login` os enxergam. Os servidores de grupo copiados para o `.claude.json` da conta, com `mcp_strategy = "sync"` ou para o Remote Control, aparecem na lista ([compartilhamento de MCP](/features/mcp#how-it-works)).

As linhas aparecem conforme cada conta responde, abaixo de `Checking 3 accounts…`. Depois que todas as contas respondem, o ccam executa `claude mcp login <server> --no-browser` como a conta de cada linha, seis por vez; as demais mostram `queued` até abrir uma vaga.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 MCP servers each account still has to sign in to; open the links to sign in.

 ❯  personal  linear                                                          ✓ signed in
    personal  plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 3:41
    side      linear                ✗ the login ended without storing a token
    work      claude.ai Gmail       https://claude.ai/api/organizations/x/m…  open link
              sign in to claude.ai as me@work.example first
    work      plugin:sentry:sentry  https://mcp.sentry.dev/oauth/authorize?…  waiting 4:11

 enter open link · o open all · p paste redirect URL · x skip · r check again
```

Cada link é um hiperlink de terminal, que a maioria dos terminais abre com Ctrl+clique ou Cmd+clique. `Enter` abre o link selecionado no navegador, e `o` pede confirmação e depois abre todos os links em espera; o ccam nunca abre uma aba do navegador por conta própria. O Claude Code espera cinco minutos pelo navegador, e o estado mostra a contagem regressiva desse tempo. Quando ele acaba, o ccam inicia o login de novo e a linha recebe um link novo, enquanto o painel continuar aberto.

Depois que você aprova no navegador, a linha passa a mostrar `✓ signed in`. O ccam sabe disso pelo token que a conta salvou, não pela forma como o login terminou. Um login começa revogando o token que já existe para o servidor, por isso o ccam só inicia um login para um servidor em que a conta não tem token e confere isso de novo logo antes de cada início; quando não consegue ler os logins da conta, a linha falha em vez disso. Um servidor para o qual a conta já tem token antes de o ccam iniciar qualquer login para ele, como quando o endereço do servidor mudou desde que o token foi salvo, não recebe link: a linha dele mostra `has a token already; sign in again with /mcp in Claude Code`.

Uma linha com falha mostra `✗` e uma linha de texto com o motivo. Três tempos limite esgotados seguidos, cada um menos de dois minutos e meio depois do próprio início, também encerram a linha dessa forma. `x` pula um login até a próxima verificação, e `r` verifica todas as contas de novo e reinicia as linhas com falha e as puladas.

Um conector do claude.ai vem com a conta do Claude, então contas que são a mesma conta do Claude compartilham uma única linha de conector. O link dele faz login com a conta do claude.ai que estiver logada no navegador naquele momento, por isso a linha diz qual conta usar (`sign in to claude.ai as me@work.example first`), e `o` deixa os links de conectores de fora: abra cada um com `Enter`. O ccam não consegue ver quando o login de um conector termina. O estado muda de `open link` para `opened` assim que `Enter` abre o link, a próxima verificação deixa de listar um conector já logado, e o conector passa a funcionar a partir da próxima inicialização do Claude Code.

Em uma máquina acessada por SSH, o navegador roda em outro computador. Depois que você aprova, ele vai para um endereço `http://localhost:…/callback?code=…&state=…` que não carrega, e a aba mostra `On a remote machine, press p and paste the address from the browser after approving.` `p` recebe esse endereço e o repassa ao login que está esperando. Antes, o ccam confere se o endereço pertence ao link atual da linha selecionada e recusa um endereço de outra linha ou de um link expirado com `this redirect URL belongs to another sign-in or an expired link`. Um conector não tem endereço para colar.

Os logins continuam rodando enquanto você olha outras abas. Eles param quando o painel fecha, inclusive quando ele cede o terminal para adicionar uma conta ou fazer login. Uma conta que não pôde ser verificada ganha uma linha abaixo da lista, como `could not check: claude mcp list did not finish within 1m0s`. Quando nenhum login é necessário, a aba mostra `Every account is signed in to every MCP server it loads.`

## A aba Settings

A aba Settings reúne as escolhas que valem para todas as contas, e não para uma só. `↑`/`↓` passam de uma das seis linhas para outra, e `Enter` altera a linha sob o cursor. Cada alteração é salva no `config.toml` na hora, e a linha de status diz o que mudou.

```console
 Accounts Agents Tokens Groups Folders Extensions Sign-ins Health Settings  auto_switch off
 How ccam chooses accounts and what it does at a usage limit.

 Priority
 ❯ [✔] Use priorities        lowest priority number first (p on Accounts)

 Choose accounts by
   (●) Most room now         the least 5-hour use, then weekly
   ( ) Weekly reset soonest  waste no weekly quota
   ( ) 5-hour reset soonest  waste no 5-hour quota
   ( ) Even weekly use       the most weekly quota left per day

 At a usage limit
   [ ] auto_switch           move a session to another account with room

 enter to change · ↑/↓ to move · ? for shortcuts
```

- `Use priorities` ativa ou desativa o `use_priority`. Você define o número de uma conta com `p` na aba Accounts, e os números só contam enquanto essa opção está ativada ([Prioridade](/docs/account-selection#priority)). A linha de status diz `priority is on: the lowest number with room goes first` ou `priority is off: accounts are chosen by usage alone`.
- As quatro linhas sob `Choose accounts by` são as [estratégias](/docs/account-selection#choosing-by-usage), e a marcada é a que está em uso. `Enter` em outra linha a escolhe e a salva como `auto_strategy`: `Most room now` é `headroom`, `Weekly reset soonest` é `expiring-weekly`, `5-hour reset soonest` é `expiring` e `Even weekly use` é `balance`. Como `headroom` é o padrão, escolher `Most room now` remove `auto_strategy` do arquivo. A linha de status diz, por exemplo, `accounts are now chosen by weekly reset soonest (expiring-weekly)`. `Enter` na linha marcada não grava nada. Quando o `config.toml` tem uma `auto_strategy` que o ccam não conhece, nenhuma linha fica marcada, e escolher qualquer linha a substitui.
- `auto_switch` ativa ou desativa a configuração de mesmo nome (Linux e macOS). `Enter` a desativa na hora. Ao ativar, o painel pergunta antes, porque a configuração move as suas sessões entre contas, e decidir se isso está de acordo com os termos da Anthropic cabe a você ([detalhes](/features/auto-switch#anthropic-s-terms)). Vale para as sessões iniciadas a partir de então. O Windows ignora a configuração: a linha fica esmaecida e mostra `ignored on Windows`, e `Enter` avisa isso e não salva nada.

## Alterar grupos

Na aba Groups, `Enter` abre o editor, com os itens à esquerda e as contas à direita: `Tab` alterna entre os dois lados e `Space` marca ou desmarca. Um item que uma das contas já recebe de outro grupo aparece em cinza, com o motivo, e o mesmo vale para uma conta que receberia um item duas vezes, já que cada item só pode vir de um grupo. `Enter` mostra o plano:

```console
 ──────────────────────────────────────────────────────────────────────────────
  Groups of side

  ● side  +history (group team)
    ⎿  link     projects, history.jsonl: profiles/side → groups/team

  Do you want to apply this plan?
  ❯ 1. Yes
    2. No
```

Se um arquivo for diferente da cópia do grupo, o ccam pergunta antes o que fazer (manter a do grupo, usar a minha ou mesclar). Depois, a alteração roda em segundo plano com o mesmo código do [`ccam group`](/features/share): o ccam salva primeiro a configuração, move os dados de cada conta em ordem e guarda os originais em `.ccam-backup/`. Uma conta que deixa de compartilhar MCP mantém os servidores do grupo no próprio `.claude.json`.

O ccam recusa uma alteração que moveria os dados de uma conta em execução e diz qual é a conta, mesmo que ela tenha sido iniciada com o plano já aberto. Também recusa, com `the groups changed while this plan waited; nothing was moved, make the change again`, um plano que ficou desatualizado porque outro processo do ccam alterou os grupos. Enquanto outro processo do ccam altera os grupos, uma nova alteração, renomeação ou remoção mostra `another ccam process is changing the groups right now`. Se uma alteração parou no meio, essas ações esperam até que `F` na aba Health (ou o `ccam doctor --fix`) a conclua.

## Adicionar uma conta

`a` abre o mesmo assistente que o `ccam add` usa em um terminal:

1. O nome da conta.
2. Como ela faz login: com uma assinatura do Claude agora (no navegador), com uma [chave de API](/features/api) ou com uma assinatura do Claude mais tarde.
3. Para uma chave de API: de onde o ccam lê a chave a cada inicialização (`env:NAME` ou `command:COMMAND`), o endpoint, como a chave é enviada e o modelo.
4. Os grupos em que a conta entra, com `default` marcado (se ainda não existir nenhum grupo, o que o grupo `default` vai compartilhar).
5. Um comando de atalho, se você quiser.
6. Um resumo para você confirmar.

`Esc` volta uma etapa; na primeira etapa, fecha o assistente.

## Remover uma conta

`x` pergunta antes de fazer qualquer coisa, com No selecionado, e explica o que a remoção faz: `It is logged out first (its login is revoked), then its folder goes to ccam's trash; the groups' shared files stay.` Uma conta com chave de API não tem login a revogar e, quando outra conta tem o mesmo login, o ccam não faz o logout. Uma conta importada mantém a pasta: `It was imported, so its folder /home/me/.claude stays where it is: it leaves its groups first and keeps a copy of what they share, then ccam forgets it.`

## Cores

As cores seguem os papéis da interface de terminal do Claude Code, para que o ccam combine com ele, e cada nome de grupo recebe uma cor derivada do próprio nome. O ccam pergunta ao terminal qual é a cor de fundo e escolhe um tema claro ou escuro. Para escolher o tema você mesmo, defina-o no início do `config.toml`, acima do primeiro `[[group]]`, `[[profile]]` ou `[[folder]]`:

```toml
theme = 'dark'   # auto (default), dark, light, dark-daltonized, light-daltonized, dark-ansi, light-ansi
```

Os temas `-daltonized` são para daltonismo do tipo vermelho-verde, e os temas `-ansi` usam as 16 cores do próprio terminal. `NO_COLOR` desativa as cores.

## Copiar o que o ~/.claude ganhou

Algumas ferramentas instalam suas skills, plugins, hooks ou servidores MCP em `~/.claude` e `~/.claude.json`, onde o `claude` simples os lê, mas as contas do ccam não. A cada abertura do painel, o ccam compara esses arquivos, em segundo plano, com o que viu da última vez. Quando algo novo chegaria às contas, ele pergunta uma vez, assim que nenhum outro diálogo estiver aberto:

```console
 ──────────────────────────────────────────────────────────────────────────────
  ~/.claude changed

  Since ccam last looked, ~/.claude gained:
    skills/        new: find-skills, review
    settings.json  adds hooks.SessionStart
    MCP servers    new: linear
  Copy them into every account (personal, work, side)?

  ❯ 1. Copy into every account
    2. No, skip these changes
```

- `1` copia. Cada item vai para o grupo que o compartilha, então todos os membros o recebem uma vez, e para a pasta de cada conta que não recebe o item de nenhum grupo. A linha de status diz quais contas o receberam.
- `2` anota o que o `~/.claude` contém agora e não copia nada: `skipped; ccam asks again when ~/.claude changes`.
- `Esc` fecha o diálogo e não anota nada, então o próximo painel pergunta de novo.

Na primeira vez, o ccam ainda não tem registro, então o diálogo se chama `Copy from ~/.claude` e lista o que o `~/.claude` tem e as contas não. Se nada fosse mudar, o painel não pergunta nada.

O que ele copia: `settings.json`, `keybindings.json`, `CLAUDE.md`, as pastas `agents`, `commands`, `skills`, `plugins`, `output-styles` e `rules`, e os servidores MCP de usuário do `~/.claude.json`: os itens que um [grupo](/features/share) pode compartilhar, sem o histórico de conversas. Ele não exclui o que foi removido do `~/.claude` e deixa de fora `hooks/`, `skills/synced/` e os tokens de login.

- Um arquivo que uma conta alterou fica como está. O ccam só substitui um arquivo enquanto a cópia da conta ainda for a que o ccam viu por último no `~/.claude`; caso contrário, a linha de status termina com `1 file differs in the accounts and stays as it is`. O `settings.json` e o `keybindings.json` são mesclados: as chaves novas são adicionadas e os valores da própria conta prevalecem. Os caminhos nos registros de plugins passam a apontar para a pasta do grupo ou da conta.
- Um marketplace de plugins (`plugins/marketplaces/<name>`) é um único checkout, então o ccam o atualiza por inteiro ou não atualiza: só enquanto a conta ainda tiver tudo como o ccam viu por último no `~/.claude`. Se a conta alterou qualquer arquivo dele, o marketplace inteiro fica como a conta o tem; se falta à conta um marketplace que o ccam viu antes, nada dele é copiado. Um marketplace novo no `~/.claude` chega a todas as contas.
- Um arquivo substituído ou mesclado é copiado antes para `.ccam-backup/<time>/` na pasta daquele grupo ou conta.
- O `.claude.json` de uma conta em execução não é gravado enquanto o Claude Code também pode gravá-lo: os servidores MCP esperam, a linha de status diz `MCP servers wait until no session runs in side`, e o próximo painel, depois que a sessão terminar, pergunta de novo.
- O `~/.claude` e o `~/.claude.json` são apenas lidos. O ccam guarda seu registro em `~/.local/state/ccam/claude-home.json`.

## Segurança e casos especiais

- O painel chama as mesmas funções que os comandos, então todas as regras continuam valendo: plano antes de mover dados, recusa para contas em execução, backups e tokens de login que nunca saem da conta.
- O painel não tem simulação. O `ccam --dry-run` sem nome de conta mostra como a conta desta pasta seria iniciada, e `o` em uma conta oferece a simulação só daquela inicialização.
- O terminal volta ao normal antes de o Claude Code iniciar ou de o login abrir.
- Se a tela for pequena demais para um diálogo, as linhas da aba são as primeiras a sumir, e o texto que não cabe é cortado com `…` em vez de quebrar. Em uma tela baixa, somem em seguida as linhas em branco e a descrição da aba, para que a linha com as dicas de teclas continue visível. Com menos de 40 colunas ou 8 linhas, o painel mostra apenas `Too small: ccam needs 40x8 (now 36x7)`.
- Se você pressionar `Ctrl+C` enquanto uma alteração, uma remoção, uma atualização ou um reparo estiver em andamento, o painel espera a operação terminar, e a linha de status mostra `ccam quits when it is done.`
- Depois que `U` atualiza o ccam, a oferta não aparece de novo quando o painel volta de uma adição de conta ou de um login.

## Relacionados

- [Compartilhamento entre contas](/features/share)
- [Trocar de conta](/features/launch)
- [Adicionar contas](/features/accounts)
- [Uso de todas as contas](/features/usage)
