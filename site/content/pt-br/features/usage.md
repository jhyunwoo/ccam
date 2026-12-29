---
title: "Uso de todas as contas"
description: "O ccam usage mostra de uma vez os limites de 5 horas, semanal e por modelo das contas do Claude Code, e o ccam statusline põe a conta e o uso no Claude Code."
updated: 2026-12-30
order: 3
translation: machine
sourceHash: "2df40c687862"
---

O `ccam usage` mostra, para todas as contas de uma vez, quanto de cada limite já foi usado: o limite de 5 horas, o limite semanal e o limite semanal próprio de cada modelo (como o Fable). Use-o antes de começar uma tarefa longa, ou quando o Claude Code avisar que um limite está perto, para ver qual conta ainda tem espaço. O `ccam statusline` coloca o nome da conta e o uso dela na linha de status do Claude Code enquanto você trabalha. Para ver os tokens e os custos estimados por trás desse uso, o `ccam ccusage` executa o [ccusage](https://ccusage.com) sobre as conversas de todas as contas ([veja abaixo](#tokens-and-costs-ccam-ccusage)).

## Uso

### Todas as contas de uma vez

```sh
ccam usage
ccam u
```

O `ccam usage`, ou `ccam u` na forma curta, consulta todas as contas e mostra quanto cada uma já usou de cada limite. Ele não recebe argumentos, mas aceita `--dry-run`, já que não altera nada além do próprio cache.

```console
$ ccam usage
 1 personal  9h 36m ago (cached)
   5-hour   ░░░░░░░░░░░░░░░░░░░░   0%
   Weekly   ██████████████░░░░░░  70%  resets in 2d 16h
   Fable    ██░░░░░░░░░░░░░░░░░░  12%  resets in 2d 16h
 2 work      just now (cached)
   5-hour   █████░░░░░░░░░░░░░░░  24%  resets in 2h 29m
   Weekly   ████████░░░░░░░░░░░░  41%  resets in 3d 11h
   Fable    ███████████░░░░░░░░░  55%  resets in 5d 2h
 3 side      access token expired; `ccam side` renews it when it starts
→ Most headroom: personal   (open it with ccam next --auto)
```

Cada conta ganha uma linha com o número, o nome e há quanto tempo os números dela foram obtidos; `(cached)` significa que eles vêm de um arquivo salvo, e não do endpoint. Abaixo dessa linha, cada limite tem a própria linha, com uma barra de 20 células, a porcentagem e o tempo até a janela reiniciar: `5-hour`, `Weekly` (todos os modelos) e depois a janela semanal própria de cada modelo, como `Fable`. Uma janela que a conta não tem aparece como `-`. A porcentagem fica amarela em 80% e vermelha em 100%. Em um terminal, todas as contas aparecem logo de início como `fetching…`, e as linhas de cada uma são desenhadas assim que ela responde.

Se o Claude Code recusou uma solicitação porque uma janela estava cheia, essa janela mostra 100% até reiniciar, a menos que uma consulta feita pelo menos 5 minutos depois do limite volte a mostrar espaço nela ([o registro de limite](#the-limit-record)).

Uma conta sem login mostra `not logged in → ccam login <name>`, e uma conta com chave de API mostra `no limits (API)`. Os logins expirados são explicados [mais abaixo](#expired-logins).

A última linha, que só aparece quando você tem mais de uma conta, indica a conta que o [`ccam next --auto`](/features/next) abriria, seguindo quase as mesmas regras: `auto_max_usage`, `auto_strategy`, as [prioridades](/docs/account-selection#priority) com `use_priority = true`, as sessões em execução e a organização da última conta usada, e nunca uma conta com alguma janela em 100% ([Como o ccam escolhe uma conta](/docs/account-selection#choosing-by-usage)). Diferente do `ccam next --auto`, ela não verifica o login, então pode indicar uma conta cujo login expirou. Com a estratégia padrão `headroom`, a linha diz `→ Most headroom: <name>`; com `expiring`, `expiring-weekly` ou `balance`, ou quando uma prioridade decidiu a escolha, ela dá o motivo, como `→ next --auto picks personal: its 5-hour window resets first, in 1h 12m (40% of its 5 hours used)`. Para continuar o trabalho nessa conta ao atingir um limite, consulte [Continuar ao atingir o limite](/features/next) e [Troca automática de conta](/features/auto-switch).

### Acompanhar os números

```sh
ccam usage --watch
ccam usage --watch=10
```

O `--watch` redesenha o relatório a cada 60 segundos até você pressionar Ctrl+C, e o `--watch=10`, a cada 10 segundos. Um valor de 0 ou menos também significa 60. O valor vai depois do `=`: `--watch 10` é recusado com uma dica.

### Contas com espaço primeiro

```sh
ccam usage --usable-first
```

O `--usable-first` lista primeiro as contas com espaço, depois as que estão em um limite, começando pela que volta a ficar disponível mais cedo, e por fim as de uso desconhecido. Sem ele, as contas aparecem em ordem de número.

Uma linha semanal termina com `ahead of pace` quando a conta usou, da semana dela, pelo menos 15 pontos a mais do que a parte da semana que já passou. A indicação não aparece no primeiro dia da semana.

### Detalhes e JSON

```sh
ccam usage -v
ccam usage --json
```

O `-v` (`--verbose`) adiciona uma linha `source:` abaixo de cada conta, com a origem dos números dela (o endpoint de uso, o Claude Code, a linha de status, um arquivo salvo ou o limite de uso que o Claude Code informou). Quando um registro de limite prevalece sobre os números, vem em seguida uma linha como `Weekly full: Claude Code reported the usage limit 1h 0m ago, so 100% until the reset`.

O `--json` imprime os relatórios em JSON, para scripts: `name`, `slot`, `status`, `limits` (com `credits` quando a conta tem créditos de uso ativados), `source`, `at`, `error`, além de `limited` e `limited_windows` quando um registro de limite coloca janelas em 100%. Sem contas, ele imprime `[]`.

### Escolher de onde vêm os números

```sh
ccam usage --source cache
ccam usage --source claude
ccam usage --no-cache
```

O `--source` define como o ccam obtém os números:

- `live` consulta o endpoint de uso com o login de cada conta. É o padrão, a menos que o `usage_source` no `config.toml` diga outra coisa.
- `claude` faz o próprio Claude Code consultar o uso, então o ccam não envia nenhum token ([veja abaixo](#usage-from-claude-code-itself)).
- `cache` mostra só os números salvos e não faz nenhuma solicitação de rede.

Qualquer outro valor falha com `--source must be live, claude or cache`. Uma consulta feita há menos de 60 segundos é reaproveitada em vez de repetida; o `--no-cache` consulta de novo mesmo assim, exceto para uma conta que o endpoint mandou esperar depois de solicitações demais ([De onde vêm os números](#where-the-numbers-come-from)).

### Uso consultado pelo próprio Claude Code

Com `usage_source = "claude"` no início do `config.toml` (acima do primeiro `[[group]]`, `[[profile]]` ou `[[folder]]`), ou com `--source claude`, o ccam não lê o token de login em momento algum. Para cada conta, ele inicia `claude -p --input-format stream-json --output-format stream-json --verbose --safe-mode --no-session-persistence` na pasta da conta e envia a solicitação `get_usage` do Claude Code pela entrada padrão (Claude Code 2.1.270 ou posterior). O Claude Code consulta o uso com o próprio login e responde com as janelas de 5 horas, semanal e por modelo.

O `--safe-mode` impede que os hooks, os servidores MCP e os plugins da conta iniciem, e nenhuma sessão é salva. Como cada conta exige uma inicialização do Claude Code (cerca de um segundo), essa origem é mais lenta que `live`. Todas as contas são consultadas ao mesmo tempo, cada uma com um tempo limite de 20 segundos, e o cache de 60 segundos vale como sempre.

Um login cujo token de acesso expirou, ou expira dentro de 5 minutos, ganha 50 segundos, porque o Claude Code renova o token ao iniciar e uma renovação interrompida pode fazer o login se perder. Se o ccam desistir de uma consulta, ele dá a essa renovação mais 5 segundos e só então pede ao Claude Code que saia com SIGTERM; com isso, o Claude Code espera mais 2 segundos por uma renovação que já começou (o Windows não tem SIGTERM, então lá o processo é encerrado).

Para um login que expirou por completo, o ccam mostra `` login expired → `ccam login <name>` `` sem iniciar o Claude Code. O Claude Code marca essa solicitação como experimental; por isso, se ele deixar de respondê-la, o ccam mostra os números salvos, e o `ccam doctor` informa o problema. Quando o Claude Code responde que a própria consulta falhou, o ccam mostra os números salvos com `the usage endpoint gave Claude Code no usage (it may be refusing lookups for now)`, e não um plano sem limites.

Com `--dry-run`, o ccam não inicia o Claude Code, porque o Claude Code grava na pasta da conta; em vez disso, mostra os números salvos. O `usage_source` aceita `live` ou `claude`; `cache` é só uma opção do `--source`.

### Uso de outro computador

```sh
ccam usage --json | ssh laptop ccam usage import - --hold 10m
```

Quando vários computadores rodam as mesmas contas, um deles pode consultar o uso para todos. O `ccam usage import` lê a saída do `ccam usage --json` de um arquivo, ou da entrada padrão com `-`, e associa as contas pelo e-mail e pela organização. Nenhum login é lido nem enviado. O `--hold 10m` impede que o computador que recebe consulte essas contas por conta própria durante 10 minutos (no máximo uma hora); o `--hold 0` encerra isso. Uma saída com mais de uma hora é recusada, e um limite que o Claude Code informou no computador que recebe permanece.

## Logins expirados

Um token de acesso dura algumas horas, e o Claude Code o renova ao iniciar. O `ccam usage` não faz essa renovação por você, porque renovar um login enquanto uma sessão do Claude Code o usa poderia desconectar essa sessão. Uma conta cujo token de acesso expirou mostra ``access token expired; `ccam <name>` renews it when it starts``, acima dos números salvos, se houver: inicie a conta uma vez com `ccam <name>`, e o Claude Code renova o token, ou passe `--refresh`. O [painel](/features/dashboard) renova os tokens expirados como o `--refresh` faz. Um login que expirou por completo, porque o token de renovação expirou ou porque o Claude Code o apagou depois que o servidor o recusou, mostra `` login expired → `ccam login <name>` `` e precisa de um novo login.

```sh
ccam usage --refresh
```

O `--refresh` renova os tokens de acesso expirados. Um login guardado no Acesso às Chaves do macOS é renovado pelo Claude Code, que o ccam inicia por um instante na pasta da conta; por isso funciona também para contas em execução e importadas, e em geral leva alguns segundos (no máximo 50). Qualquer outro login o próprio ccam renova, mas só nas contas sem nenhuma sessão do Claude Code em execução, não importa como essa sessão foi iniciada, e nunca em um `~/.claude` importado; isso pode levar até 30 segundos ([Renovar tokens](#renewing-tokens)). Essa opção não pode ser combinada com `--dry-run`, porque reescreve tokens de login: `--dry-run cannot be combined with --refresh, which rewrites login tokens`.

## Uso na linha de status

```sh
ccam statusline install
```

Depois disso, o Claude Code mostra o nome da conta e o uso dela na linha de status, por exemplo:

```text
[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h
```

Cada janela tem uma barra de 8 células, preenchida em oitavos de célula, depois a porcentagem e, após `↻`, o tempo que falta para ela reiniciar (`42m`, `1h52m`, `4d3h`). A barra e a porcentagem ficam verdes abaixo de 70%, amarelas a partir de 70% e vermelhas a partir de 90%; com `NO_COLOR` definida, ficam sem cor. O `Fable` é o limite semanal do Fable da conta, tirado dos números que o ccam salvou para ela (a linha de status nunca consulta o endpoint de uso), e só aparece quando esses números o incluem e o reinício dele ainda não passou. O ccam o esmaece quando esses números têm mais de uma hora, a menos que o [registro de limite](#the-limit-record) o mantenha em 100%; o esmaecimento continua com `NO_COLOR`, para que um número antigo não pareça atual. A partir de 90%, a linha também sugere `→ ccam next --auto --continue`, a menos que ela encapsule um comando de linha de status seu. Se uma conta já tem um comando de linha de status, o ccam o mantém e coloca o nome da conta na frente. A linha de status também salva os números que recebe, e o `ccam usage` os usa quando o endpoint não responde ([o coletor da linha de status](#the-status-line-collector)).

O `ccam statusline install` não aceita opções. Ele grava o comando `ccam statusline` no `settings.json` de cada conta. Esse comando lê da entrada padrão o JSON da linha de status do Claude Code, e a única opção dele é `--wrap <command>`: um comando de linha de status já existente, cuja primeira linha de saída recebe o nome da conta na frente. Os dois recusam `--dry-run` com `` --dry-run is not supported by `ccam statusline`; nothing was changed ``.

## Tokens e custos: `ccam ccusage`

O `ccam usage` mostra quanto de cada limite uma conta já usou. Já o [ccusage](https://ccusage.com) conta os tokens e os custos estimados nos registros de conversa do Claude Code. Sozinho, ele só procura esses registros em `~/.claude` e `~/.config/claude` (ou nas pastas que `CLAUDE_CONFIG_DIR` indica), então a única conta do ccam que ele enxerga é a que foi importada no próprio `~/.claude`. O `ccam ccusage` o executa com `CLAUDE_CONFIG_DIR` apontando para as pastas de todas as contas que têm conversas, e assim um único relatório cobre todas elas:

```sh
ccam ccusage
ccam ccusage daily --breakdown
ccam ccusage claude monthly --json
```

Sozinho, o `ccam ccusage` imprime o relatório diário do ccusage para todas as contas. O ccam lê primeiro as próprias opções e, a partir do primeiro argumento que não for dele, tudo vai para o ccusage do jeito que você digitou: `daily --breakdown` acrescenta o custo por modelo, e `claude monthly --json` cobre só o Claude Code, por mês, em JSON. O `ccam ccusage -- --help` mostra a ajuda do próprio ccusage. O único argumento que o ccam pode alterar é o `--config`, para `bun x` e `npx` (veja abaixo).

```sh
ccam ccusage -a work blocks --active
ccam ccusage -a work,side weekly
```

O `-a` (`--account`) limita o relatório às contas que você indicar, pelo nome ou pelo número, separadas por vírgula ou repetindo a opção. O `blocks --active` mostra o bloco de 5 horas atual, e cada conta tem o seu; por isso, indique uma única conta para ele.

Com o Bun no `PATH`, o ccam executa `bun x --bun ccusage`: o Bun roda o `ccusage` que você instalou, ou o baixa do npm, sem iniciar o Node.js. Sem o Bun, o ccam executa o `ccusage` se ele estiver instalado; senão, `npx ccusage@latest`, que o baixa. O Bun e o `npx` começam na pasta do próprio ccam (`~/.local/state/ccam/ccusage`), e não na pasta em que você está, então um projeto que esteja ali não consegue escolher o que eles executam por meio do `node_modules/.bin`, de um `bin` no `package.json` ou de um registry no `.npmrc` dele. O `ccam --dry-run ccusage` imprime o comando que executaria, com o `cd` para essa pasta, em vez de executá-lo. Quando nenhum deles está disponível, o ccam pede que você instale o Node.js, o Bun ou o ccusage. No Linux e no macOS, o ccusage toma o lugar do ccam; no Windows, o ccam espera por ele e termina com o código de saída dele. No WSL, o ccam ignora um `ccusage`, `bun` ou `npx` que esteja em uma unidade do Windows, já que ele rodaria como um programa do Windows, sem as pastas das contas; quando um `ccusage` do Windows vem primeiro ali, o ccam inicia o que está instalado no Linux, ou deixa o Bun baixar um.

- O relatório cobre as contas cujas pastas têm conversas (uma pasta `projects`). Uma conversa que várias contas compartilham por meio de um grupo conta uma vez só.
- Com `-a`, uma conta que compartilha o histórico por meio de um grupo traz as conversas do grupo inteiro, e o ccam diz de quem são: `ccam: work shares its conversation history with personal, so the report counts their conversations too`.
- O ccusage também inclui as outras ferramentas de programação que encontrar, como o Codex, a menos que você indique uma: `ccam ccusage claude daily` mostra só o Claude Code.
- Quando o ccam o executa, o ccusage só lê as configurações dele (`ccusage.json`) de `./.ccusage` e das pastas das contas. O `--config` indica outro arquivo: `ccam ccusage daily --config ~/.config/claude/ccusage.json`. Como o Bun e o `npx` começam na pasta do próprio ccam, o ccam passa a eles `./.ccusage/ccusage.json` com `--config` quando esse arquivo existe e você não indica nenhum, e transforma um `--config` relativo em caminho completo. Com isso, o ccusage lê outros caminhos relativos, como `--pi-path`, a partir da pasta do ccam; informe esses caminhos por completo.
- O ccusage leria uma pasta com vírgula no caminho como se fossem duas pastas, então o ccam a recusa e indica a conta; deixe essa conta de fora com `-a`.
- Como `ccusage` é um comando do ccam, uma conta chamada ccusage inicia com `ccam run ccusage`; o `ccam doctor` avisa isso.

## Tokens por prompt: `ccam tokens`

```sh
ccam tokens
ccam tokens --hours 72 --limit 0
ccam tokens -a work --json
```

O `ccam tokens` conta os tokens enviados e recebidos nas últimas 24 horas, primeiro por conta e depois para cada um dos 25 prompts mais recentes, a partir das conversas deste computador. O `--hours` olha mais para trás, o `--limit` define quantos prompts são listados (0 para só os totais) e o `-a` limita a uma conta. Ele mostra números, horários, modelos e nomes de pastas de projetos, nunca o texto de um prompt ou de uma resposta. Não precisa de nenhum outro programa; para relatórios por dia, semana ou mês, use o `ccam ccusage`. A [aba Tokens](/features/dashboard#the-tokens-tab) do painel mostra os tokens por hora e por dia, para acompanhar a tendência ao longo do tempo.

`COST` é quanto os tokens custam em dólares americanos pelos preços de tabela da API do Claude, solicitação por solicitação: entrada, leituras do cache, gravações no cache e saída, ao preço do modelo que respondeu. É uma estimativa para comparar; uma assinatura não é cobrada com base nela. Um `+` depois do valor indica que ele deixa de fora solicitações a um modelo cujo preço o ccam não conhece, e `-` que isso vale para todas elas. Os preços vêm com o ccam, então o `ccam update` traz os dos modelos novos.

Quando as contas compartilham o histórico, o ccam se guia pela conta que o Claude Code gravou na conversa e pela anotação própria de cada conversa que ele moveu. As solicitações cuja conta nenhuma das duas informa aparecem como `?`. Uma conversa que você retoma à mão como outra conta continua contando para a conta com que começou.

## Como funciona

### De onde vêm os números

Os números vêm de três lugares:

- O endpoint de uso da Anthropic, `GET https://api.anthropic.com/api/oauth/usage`, chamado com o login de cada conta. Ele não é documentado publicamente e pode mudar; o `ccam doctor` avisa quando o formato dele muda.
- Os valores que o Claude Code entrega ao comando de linha de status, que o `ccam statusline` salva.
- A consulta do próprio Claude Code, com `usage_source = "claude"` ([veja acima](#usage-from-claude-code-itself)).

O ccam consulta todas as contas ao mesmo tempo, cada uma em uma consulta separada, e redesenha as linhas de uma conta assim que ela responde. A conexão pode levar 2 segundos, e cada conta tem 3 segundos no total. Uma conta que falha ou não responde a tempo mostra os números salvos, e assim uma conta lenta nunca atrasa as outras. O ccam não segue redirecionamentos, já que um redirecionamento mandaria o token para outro lugar, e lê no máximo 1 MB de cada resposta.

<!-- motion:usage-fetch -->

`personal` e `work` respondem a tempo e mostram números atuais. `side` leva mais de 3 segundos, então o ccam mostra os números salvos dela. Depois, o ccam desenha um bloco por conta e escolhe a conta indicada na última linha.

Para cada conta, o ccam faz estas verificações, em ordem:

<!-- motion:usage-cache -->

1. Com `--source cache`, ele vai direto para os números salvos.
2. Sem `--no-cache`, ele usa o último resultado do endpoint, salvo em `~/.local/state/ccam/usage/<name>.json`, se esse resultado tiver sido medido há menos de 60 segundos, e o interpreta em relação ao momento atual: uma janela que reiniciou desde então mostra 0%, e um arquivo com data à frente do relógio não conta como recente. Executar `ccam usage` duas vezes seguidas custa uma solicitação por conta.
3. O ccam lê o login do `.credentials.json` (ou do Acesso às Chaves do macOS) sem alterá-lo, e só a parte `claudeAiOauth`. Sem um login de assinatura, o resultado é `not logged in`, ou `no limits (API)` quando o `.claude.json` contém uma chave de API. Um login cujo token de renovação expirou, ou que o Claude Code apagou, mostra `` login expired → `ccam login <name>` `` e não é consultado.
4. Um token de acesso expirado não é usado. Sem `--refresh`, a conta mostra os números salvos com ``access token expired; `ccam <name>` renews it when it starts``.
5. Caso contrário, o ccam chama o endpoint. Um 401 ou 403 conta como login expirado (`login expired: authentication failed (401)`), e qualquer outro status ou uma resposta que ele não consegue ler conta como erro; nos dois casos, ele recorre aos números salvos. Uma consulta interrompida por Ctrl+C mostra `cancelled`. Um 429 significa que o endpoint recebeu solicitações demais para essa conta: o ccam grava `<name>.pause` com o horário para consultar de novo (`Retry-After`, ou 5 minutos, no máximo uma hora), mostra os números salvos com `rate limited by the usage endpoint; asking again after 15:10` e não chama o endpoint para essa conta até lá, nem com `--no-cache`. Consultar de novo na hora só prolongaria o limite de taxa.
6. Uma resposta válida é gravada em `<name>.json` com o horário da medição.

Para os números salvos, o ccam pega a consulta salva mais recente (`<name>.json`, ou `<name>.claude.json` das consultas do Claude Code) e, quando o `<name>.statusline.json` foi gravado depois dela, sobrepõe a ela as janelas de 5 horas e semanal da linha de status; as janelas por modelo, que a linha de status não tem, ficam como a consulta as salvou. Uma janela que reiniciou depois que os números foram salvos mostra 0%, porque a porcentagem antiga não vale mais. É por isso que `personal`, no exemplo, mostra `0%` sem horário de reinício.

O endpoint tem dois formatos de resposta. O mais novo tem um array `limits` com as entradas `session` (5 horas), `weekly_all` e `weekly_scoped` (por modelo). O mais antigo tem os objetos `five_hour`, `seven_day`, `seven_day_opus` e `seven_day_sonnet`. O ccam lê os dois: o array `limits` prevalece, e os objetos antigos completam o que ele não cobre. Uma resposta sem nenhum limite é tratada como mudança de formato, e o `ccam doctor` avisa sobre isso.

### O registro de limite

Quando o Claude Code interrompe um turno em um limite de uso, o hook do [plugin do ccam](/docs/install#claude-code-plugin) lê na conversa a solicitação recusada: qual janela estava cheia (5 horas, semanal, Opus, Sonnet ou Fable) e quando ela reinicia. Ele grava isso em `~/.local/state/ccam/usage/<name>.limit.json`. O ccam sobrepõe esse registro a todos os outros dados, venham de onde vierem: cada janela registrada conta como 100% até o reinício, por mais antigos ou baixos que sejam os números salvos, então `ccam next --auto`, `ccam pick`, `--fallback` e o [`auto_switch`](/features/auto-switch) não escolhem a conta de novo antes disso.

Um limite pode acabar antes do horário de reinício, por exemplo quando você usa um reinício de limite (o `/limit-reset` do Claude Code). Por isso, se uma consulta ao endpoint de uso, feita pelo ccam ou pelo Claude Code 5 minutos ou mais depois do limite, mostrar essa janela abaixo de 100%, essa consulta prevalece sobre o registro nessa janela. A linha de status não conta. Os 5 minutos evitam que uma conta que acabou de ser recusada seja escolhida de novo com base em números que ainda não mostram o limite.

Quando não se sabe mais nada, a conta mostra só o registro (`source: the usage limit Claude Code reported` com `-v`). O hook não grava registro para sessões sem supervisão (execuções `-p` e sessões em segundo plano), embora o `ccam agent` registre os limites que as próprias execuções dele atingem. Também não grava registro para um bloqueio definido por uma organização (por exemplo, quando ela fica sem uso ou o limite de um grupo é $0), que os administradores dela podem remover a qualquer momento. Um `ccam login` em outra conta do Claude descarta o registro; excluir o arquivo também o apaga.

### Renovar tokens

Os tokens de renovação são rotativos: renovar um gera um novo token de renovação e invalida o antigo. Se o ccam renovasse o login enquanto o Claude Code estivesse rodando como a mesma conta, essa sessão seria desconectada. Por isso, o `ccam usage` lê os tokens e nunca os grava, a menos que você passe `--refresh`.

O ccam nunca grava no Acesso às Chaves do macOS. Para um login expirado ali, ele inicia o Claude Code na pasta da conta com a solicitação descrita [acima](#usage-from-claude-code-itself): o Claude Code renova o login ao iniciar, com os próprios bloqueios, e as sessões em execução da conta continuam com login. Depois, o ccam consulta o endpoint de uso com o token renovado. Só uma renovação de cada login roda por vez, e o `ccam rename`, o `remove` e o `logout` se recusam a rodar enquanto isso. Depois de um Ctrl+C, uma renovação que já começou ganha mais 5 segundos antes que o ccam peça ao Claude Code que saia. Se o login ainda estiver expirado depois disso, a conta mostra `token not renewed: still expired after running Claude Code`.

Para um login no `.credentials.json`, o ccam:

1. recusa as contas registradas no lugar com `ccam import`, já que o `claude` simples pode usar esse login sem o ccam saber;
2. usa um arquivo de bloqueio, `~/.local/state/ccam/locks/profile-<name>.refresh.lock`, para que dois processos do ccam nunca renovem o mesmo token; enquanto o bloqueio estiver ocupado, a conta mostra `token not renewed: another ccam process is using this login right now (a refresh, rename, remove or logout)`. O `ccam rename`, o `remove` e o `logout` também usam esse bloqueio e se recusam a rodar enquanto uma renovação está em andamento;
3. já com o bloqueio, recusa a renovação se uma sessão da conta estiver em execução, não importa como ela foi iniciada (pelo ccam, pelo `claude` simples, por uma IDE ou por uma sessão em segundo plano e o daemon por trás dela, que renova o login por conta própria), e pula a solicitação se outro processo já tiver renovado o token;
4. não envia nada enquanto o Claude Code mantém os próprios bloqueios de renovação na pasta da conta (`.oauth_refresh.lock`, `<folder>.lock`), sinal de que o Claude Code está renovando aquele login naquele momento;
5. envia o token de renovação ao endpoint de tokens e espera até 30 segundos pela resposta, o mesmo tempo que o Claude Code dá às próprias renovações. Depois de enviada, uma solicitação nunca é interrompida, nem por Ctrl+C: o servidor pode já ter trocado o token de renovação, e só a resposta dele traz o novo login. Ctrl+C ou um SIGHUP encerra as outras consultas, e o ccam sai (com o código 130, no caso do Ctrl+C) assim que a resposta é salva;
6. salva depois de obter o bloqueio de gravação do Claude Code (`.storage-write.lock`) e altera só os campos de token do `.credentials.json` como ele estiver nesse momento: o que o Claude Code gravou nesse meio-tempo (um login de MCP) permanece, um login que o Claude Code renovou nesse meio-tempo é mantido, e um logout nunca é desfeito. Quando a resposta informa a validade do novo token de renovação, o ccam a guarda como `refreshTokenExpiresAt`, como o Claude Code faz.

Quando uma renovação não acontece, o motivo aparece na linha da conta ou acima dos números salvos: por exemplo, `token not renewed: a session is running`, ou `login may be lost: …` quando uma solicitação foi enviada, mas a resposta não pôde ser usada ou salva, com a recomendação de executar `ccam login <name>` se o Claude Code depois pedir que você faça login.

### O coletor da linha de status

O Claude Code executa o comando de linha de status e envia a ele, por pipe, um documento JSON. O ccam lê desse documento o nome do modelo e `rate_limits`:

<!-- motion:usage-statusline -->

1. O ccam descobre a conta por `CCAM_PROFILE`, que ele mesmo define ao iniciar o Claude Code, ou, se essa variável não existir, comparando `CLAUDE_CONFIG_DIR` com as pastas das contas.
2. O ccam lê `rate_limits.five_hour` e `rate_limits.seven_day`. O JSON não traz limites de taxa para contas com chave de API, nem antes da primeira resposta da sessão; nesses casos, nada é salvo.
3. O ccam grava `~/.local/state/ccam/usage/<name>.statusline.json`. O `ccam usage` usa esse arquivo quando o endpoint não responde.
4. O ccam imprime `[name] model  5h <bar> N% ↻<left>  7d <bar> N% ↻<left>`. O modelo é omitido quando não se sabe qual é, e uma janela é omitida quando o uso dela não se sabe; `Fable <bar> N% ↻<left>` vem em seguida quando os números salvos têm essa janela (com um reinício que ainda não passou), e a parte do `↻` é omitida quando uma janela não tem reinício conhecido pela frente. Com `--wrap`, ele executa o seu comando por meio de `sh -c` com a mesma entrada e imprime a saída dele do jeito que o Claude Code mostra uma linha de status: todas as linhas que não estão em branco, com `[name]` na frente da primeira. Um comando que falha mostra só o nome da conta. No Windows, ele executa o comando como o Claude Code faz: com o Git Bash, se estiver instalado, ou com o PowerShell, se não estiver.
5. Quando o uso de 5 horas ou o semanal está em 90% ou mais e existe outra conta, uma segunda linha, abaixo da primeira, mostra `→ ccam next --auto --continue`, por exemplo `[work] Opus  5h ███████▌ 93% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`. A saída de um comando encapsulado não recebe essa dica.

O comando encapsulado não tem limite de tempo próprio: o Claude Code dá 10 minutos a um comando de linha de status e interrompe uma execução quando começa uma atualização mais nova, então um comando lento aparece como apareceria sem o ccam. Quando o Claude Code encerra o ccam, o comando também termina (no Linux e no macOS, junto com todos os processos que ele iniciou).

O `ccam statusline install` grava `statusLine` no `settings.json` de cada conta e mantém as outras chaves do objeto, como `padding`, `refreshInterval` e `hideVimModeIndicator`. Quando uma conta já tem um comando de linha de status, o ccam o mantém como `--wrap '<old command>'`; no Windows, como `--wrap-base64 <base64>`, que dispensa aspas nos dois shells. Se a linha de status já executa o ccam (de outro caminho, ou entre aspas do jeito que uma versão mais antiga gravava), o ccam a substitui em vez de encapsulá-la e mantém o comando que ela encapsula.

No Windows, o caminho do ccam é gravado com barras normais e com `~` para a pasta pessoal (`~/.local/bin/ccam.exe statusline`), formato que tanto o Git Bash quanto o PowerShell entendem. Um caminho que precisa de aspas é gravado por inteiro, no formato do shell que o Claude Code usa: `'…'` para o Git Bash, `& '…'` para o PowerShell. Um `settings.json` compartilhado por meio de um grupo é gravado uma única vez, pelo link, então todas as contas do grupo recebem a alteração. Executar o comando de novo imprime `(already set)` para os arquivos que já usam o ccam.

## Segurança e casos especiais

- O `ccam usage` nunca altera um arquivo de token, a menos que você passe `--refresh`. Quando um token de acesso expirar, inicie a conta uma vez com `ccam <name>`, e o Claude Code o renova. Um login que expirou por completo precisa de `ccam login <name>`.
- O `--refresh` nunca mexe no arquivo de login de uma conta em execução (mesmo quando o Claude Code foi iniciado sem o ccam) nem de uma conta importada, e deixa os logins do Acesso às Chaves a cargo do Claude Code. Uma renovação recusada mostra os números salvos e o motivo (`token not renewed: …`).
- O endpoint de uso não é documentado publicamente e pode mudar. Se isso acontecer, você continua vendo os números salvos, e o `ccam doctor` informa a mudança de formato.
- Sem números salvos e sem resposta, a linha da conta mostra `lookup failed:` e o motivo, por exemplo `no saved usage` com `--source cache`.
- Os arquivos de cache guardam só porcentagens e horários de reinício, nunca tokens.

## Relacionados

- [Como o ccam escolhe uma conta](/docs/account-selection)
- [Continuar ao atingir o limite](/features/next)
- [Troca automática de conta](/features/auto-switch)
- [O que fazer ao atingir o limite de uso do Claude Code](/guides/usage-limit-workflow)
- [Referência de comandos](/docs/commands)
