---
title: "Como o ccam escolhe uma conta"
description: "Sem um nome de conta, o ccam escolhe uma pela pasta, por revezamento ou pelo uso. Veja as regras de ccam next, --fallback, ccam pick, ccam agent e auto_switch."
updated: 2026-12-27
order: 4
translation: machine
sourceHash: "c9b799d5ac8f"
---

Quando você informa uma conta, por exemplo em `ccam work` ou com um atalho como `ccwork`, o ccam inicia essa conta. Em qualquer outra inicialização, ele escolhe uma por você seguindo uma de três regras: a pasta em que você está, o revezamento entre as contas ou quanto cada conta já usou dos próprios limites. Esta página explica as três regras, qual comando usa cada uma, as prioridades que você pode dar às contas e quais contas nunca são escolhidas.

## Quais comandos escolhem por você

| Comando | Como escolhe | Outras organizações |
| --- | --- | --- |
| `ccam -p "…"`, `ccam run`, `ccam --dry-run` | A conta da pasta ou, se não houver, a conta padrão ([abaixo](#starting-without-an-account-name)) | Não há escolha: a conta já está definida |
| `ccam next` | A conta seguinte à última que você usou ([revezamento](#taking-turns)) | Sim; com `--continue`, só com `cross_org = true` |
| `ccam next --auto`, a tecla `n` do painel | A conta com mais espaço ([pelo uso](#choosing-by-usage)) | Só com `--cross-org` ou `cross_org = true` |
| `ccam --fallback` | A conta que você informar, ou a da pasta; quando ela atinge o limite, a próxima pelo uso ([detalhes](/features/next#run-again-at-the-limit)) | Só com `cross_org = true` |
| `ccam pick` | Pelo uso, e workers iniciados juntos recebem contas diferentes ([detalhes](#spreading-parallel-work)) | Só com `--cross-org` ou `cross_org = true` |
| `ccam agent` | Pelo uso, nunca a conta que o chama, exceto com `--pane` ([No herdr](/features/agent#in-herdr)) | Só com `--cross-org` ou `cross_org = true` |
| [`auto_switch`](/features/auto-switch) | Pelo uso, com mais condições ([detalhes](#when-auto-switch-chooses)) | Nunca |
| `/ccam:switch` com `relay = true` | A conta que você informar ou, se não houver, pelo uso | Pergunta a você antes |

**Assentos dos planos Team e Enterprise.** As escolhas automáticas (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, a tecla `n` do painel e, depois que você o ativar, o [`auto_switch`](/features/auto-switch)) também alternam entre assentos da mesma organização Claude Team ou Enterprise, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com isso.

## Iniciar sem um nome de conta

Uma inicialização sem nome de conta usa:

1. a conta definida com [`ccam folder`](/features/folder) para a pasta em que você está ou para a pasta mais próxima acima dela;
2. se não houver, a conta padrão, que o `ccam use` define;
3. se não houver conta padrão, a conta com o menor número no `ccam list`.

Estas inicializações não informam nenhuma conta: `ccam -p "…"` e qualquer outra cujo primeiro argumento seja uma opção do Claude Code, `ccam run` e `ccam --dry-run` sozinhos e a primeira tentativa de `ccam --fallback -p "…"`. O painel (`ccam` sozinho) abre com o cursor nessa conta.

O `ccam next` ignora as pastas. O `ccam pick` só usa a conta da pasta para saber em qual organização ficar.

## Revezamento

Sem opções, o `ccam next` reveza as contas na ordem dos números. Toda inicialização pelo ccam grava o horário em `~/.local/state/ccam/last-used/<name>`, então o ccam sabe qual conta você usou por último. A partir dela, ele avança pelos números, volta da última para a primeira e fica com a primeira conta que tem login feito:

<!-- motion:next-rotate -->

Como `work` foi a última conta iniciada, o percurso começa depois dela. `side` não tem login e fica de fora, e a escolhida é `lab`. Se `lab` também estivesse sem login, o percurso daria a volta até `personal` (o `% len` do diagrama).

- O revezamento nunca devolve a conta de onde você partiu. Se nenhuma outra conta tiver login, ele para com `no logged-in account other than <name>`.
- Ele não olha o uso, então pode cair em uma conta que já atingiu o limite. O `--auto` evita isso.
- Com `--continue`, o percurso começa na conta que tem a conversa e pula as contas de outra organização, a menos que `cross_org = true` ([abaixo](#staying-in-one-organization)).
- Uma simulação (`ccam --dry-run next`) não registra nenhuma inicialização, então não faz o revezamento avançar.
- Com as [prioridades](#priority) ativadas, o percurso segue primeiro a prioridade e, entre contas com a mesma prioridade, o número.

## Escolha pelo uso

O `ccam next --auto`, a tecla `n` do painel, o `--fallback`, o `ccam pick`, o `ccam agent`, o `auto_switch` e o relay escolhem a conta com mais espaço, ou seja, a que tem mais sobrando dos próprios limites. O ccam consulta o uso de todas as candidatas ao mesmo tempo, como faz o [`ccam usage`](/features/usage), e avalia cada conta pela janela de 5 horas e pela janela semanal. Quando um modelo é informado (o `--model` do Claude Code, do `ccam pick` ou do `ccam agent`), a janela semanal própria desse modelo também conta (`opus`, `sonnet`, `haiku` ou `fable` no nome). O relay e o `auto_switch` contam o modelo em que a conversa roda; para que um `ccam next --continue --auto` digitado por você conte o modelo, adicione-o depois de `--` (`-- --model opus`).

O ccam divide as contas em três faixas:

<!-- motion:next-auto -->

1. **Com espaço**: todas as janelas estão abaixo de `auto_max_usage` (padrão 100). A estratégia escolhe entre essas contas.
2. **Acima do máximo**: abaixo de 100%, mas em `auto_max_usage` ou acima. Essas contas só entram quando nenhuma tem espaço, e então quem escolhe é a estratégia `headroom`. Quando o trabalho é distribuído entre as contas, uma conta escolhida há pouco fica por último, mesmo que isso signifique pegar uma acima de `auto_max_usage` ([abaixo](#spreading-parallel-work)).
3. **Cheia**: uma janela em 100%, ou um uso de 5 horas que o ccam não conhece. Essas contas nunca são escolhidas, com uma exceção: o `--fallback` e o `ccam agent`, quando este continua depois de um limite, tentam por último as contas de uso desconhecido.

Escolha a estratégia na aba Settings do [painel](/features/dashboard), que a salva como `auto_strategy` no `config.toml`; `--strategy` a substitui em um único comando:

| Estratégia | Escolhe | Indicada para |
| --- | --- | --- |
| `headroom` (padrão) | Entre as contas que estão a até 3 pontos do menor uso de 5 horas, a que usou menos da semana. Uma conta em 12% ganha de uma em 10% quando usou menos da semana, mas uma em 14% não ganha | Ter o máximo de espaço agora |
| `expiring` | A conta cuja janela de 5 horas reinicia mais cedo | Aproveitar a cota de 5 horas antes que ela reinicie sem uso |
| `expiring-weekly` | A conta cuja janela semanal reinicia mais cedo. Uma conta de reinício semanal desconhecido fica por último, e o uso de 5 horas desempata | Aproveitar a cota semanal antes que ela reinicie sem uso |
| `balance` | A conta com mais cota semanal sobrando por dia até a semana dela reiniciar, descontando cada sessão do ccam em execução nela | Gastar as cotas semanais por igual em várias sessões |

Os números seguem as regras do `ccam usage`: números com menos de 60 segundos são reaproveitados, e uma conta que não responde, ou cujo token de acesso expirou, é avaliada pelos números salvos. Uma janela salva cujo horário de reinício já passou conta como 0%. Com a origem padrão, `live`, a consulta de cada conta tem até 3 segundos, e a escolha nunca renova um login; com `usage_source = "claude"`, o próprio Claude Code consulta os números (em até 20 segundos, ou 50 quando o token está para expirar) e renova o token ao iniciar.

Uma janela em que o Claude Code recusou uma solicitação conta como 100% até reiniciar, digam o que disserem os números: o [plugin do ccam](/docs/install#claude-code-plugin) registra o limite ([o registro de limite](/features/usage#the-limit-record)). Assim, uma conta que acabou de atingir o limite não é escolhida de novo antes do reinício, mesmo quando os números salvos dela são antigos. Só uma consulta de uso feita 5 minutos ou mais depois do limite, e que mostre espaço nessa janela, libera a conta mais cedo, como depois de um reinício de limite (o `/limit-reset` do Claude Code).

Ao contrário do revezamento, o `--auto` pode escolher a última conta que você usou, se ela ainda for a que tem mais espaço.

## Prioridade

Você pode dizer ao ccam quais contas usar primeiro. Dê a uma conta uma prioridade, um número inteiro igual ou maior que 1: o número menor é usado primeiro. As prioridades só contam enquanto `use_priority = true`, então você pode desativá-las sem perdê-las. No [painel](/features/dashboard), `p` na aba Accounts define a prioridade da conta selecionada e `Use priorities` na aba Settings ativa e desativa as prioridades; ou edite o `config.toml`:

```toml
use_priority = true

[[profile]]
name = "personal"
slot = 1
priority = 1   # used first

[[profile]]
name = "work"
slot = 2
priority = 2
```

- **Escolha pelo uso**: entre as contas com espaço (abaixo de 100%, com o uso de 5 horas conhecido), só são consideradas as de menor número de prioridade. Uma conta é usada até ficar cheia, mesmo além de `auto_max_usage`; `auto_max_usage` e a estratégia escolhem então entre as contas da mesma prioridade, como acima. Quando todas as contas do menor número estão cheias, passa-se ao número seguinte.
- **Revezamento**: o `ccam next` simples percorre as contas em ordem de prioridade e, depois, por número.
- As contas sem prioridade vêm depois de todas as que têm uma.
- Quando a prioridade decidiu a escolha, o motivo informa: `priority 1; 60% of its 5 hours used, the least`.
- O `--fallback` tenta por último, na mesma ordem, as contas com uso desconhecido.
- A distribuição de trabalho em paralelo continua valendo: uma conta escolhida nos últimos 2 minutos vai por último, seja qual for a prioridade.

## Contas que nunca são escolhidas

O `ccam next`, o `--auto`, o `--fallback`, o `ccam pick`, o `ccam agent` e o `auto_switch` deixam de fora:

- contas sem um login que funcione: que nunca fizeram login, que fizeram logout ou cujo login expirou por completo (o `ccam login <name>` resolve isso);
- contas que você tirou com `ccam config set <name>.auto false` ou com `t` na aba Accounts do painel. O `ccam <name>` ainda as inicia, e o `auto_switch` ainda tira as sessões delas do lugar quando chegam ao limite;
- contas que usam uma chave de API, inclusive logins do Console, já que elas não têm limites de plano ([Contas com chave de API](/features/api));
- nas escolhas pelo uso, contas em 100% e contas cujo uso de 5 horas é desconhecido (mas veja a faixa Cheia, acima);
- contas que usam um token do `claude setup-token`, a menos que você permita outras organizações, já que o ccam não sabe de quem é a assinatura do token ([Contas com setup-token](/features/api#setup-token-accounts));
- no `ccam agent`, a conta que o chama, exceto com `--pane` ([No herdr](/features/agent#in-herdr)).

A tecla `n` do painel e a última linha do `ccam usage` olham só para os números de uso e não verificam o login, então podem indicar uma conta com o login expirado. O `ccam next --auto` pula essa conta.

## Ficar em uma só organização

As escolhas pelo uso e o `ccam next --continue` ficam entre contas do mesmo tipo da conta que você deixa: assentos da mesma organização Claude Team ou Enterprise, ou planos pessoais (Pro e Max). Assim, um trabalho de uma conta da empresa não continua em uma conta particular, nem o contrário. A conta que você deixa é a da conversa, com `--continue`; a última que você usou, no `ccam next --auto`; a da pasta, no `ccam pick`; a que fez a chamada, no `ccam agent`; e a que está sob o cursor, no painel.

- O ccam sabe a organização de cada conta pelo `.claude.json` dela ou, quando esse arquivo não informa, pelo que o `ccam login` registrou. Uma conta cuja organização o ccam não consegue identificar pode ser combinada com qualquer outra.
- Duas pastas logadas na mesma conta do Claude compartilham os limites dela, então uma nunca substitui a outra, mesmo com `cross_org`.
- O `--cross-org`, ou `cross_org = true` no `config.toml`, permite que o ccam escolha também em outras organizações. O `--fallback` e a tecla `n` do painel seguem apenas `cross_org = true`.
- O `auto_switch` nunca sai da organização, seja qual for o valor de `cross_org`.
- Depois do `/ccam:switch`, uma troca para outra organização sempre espera o seu sim ([detalhes](/features/next#inside-claude-code)).

Quando essa regra não deixa nenhuma conta para uma escolha pelo uso, o ccam avisa: `` no logged-in account to pick among <name>'s (<organization>); --cross-org also looks at the others ``.

## Distribuir trabalho em paralelo

O uso de um job novo demora um pouco para aparecer nos números, então workers iniciados juntos veriam todos a mesma conta como a de mais espaço. O `ccam pick` e o `ccam agent` registram cada escolha em `~/.local/state/ccam/picks/<name>` e colocam as contas escolhidas nos últimos 2 minutos depois das outras. Por isso, workers iniciados juntos recebem contas diferentes enquanto houver contas suficientes com espaço. Quando todas as contas com espaço foram escolhidas há pouco, os próximos workers são distribuídos de acordo com o espaço que resta em cada conta, contando as escolhas recentes ([Como funciona](/features/pick#how-it-works)). O `auto_switch` registra as trocas que faz da mesma forma.

As escolhas acontecem uma de cada vez, sob um bloqueio (`~/.local/state/ccam/picks.lock`), então dois scripts que começam juntos veem a escolha um do outro. Uma escolha não reserva a conta; use `--fallback` em um job que precise sobreviver a um limite. A estratégia `balance` também distribui as sessões, já que cada sessão em execução desconta da própria conta.

## Quando o auto_switch escolhe

O [`auto_switch`](/features/auto-switch) escolhe pelo uso, como o `--auto` (`auto_max_usage`, `auto_strategy` e o modelo da conversa), entre contas do mesmo tipo da conta que ele deixa. Além disso, a conta precisa:

- ter um login que o Claude Code consiga renovar;
- não estar logada na mesma conta do Claude que a conta que ele deixa;
- não usar uma chave de API;
- ter um plano que o ccam conheça;
- não estar com os créditos de uso ativados, até onde a consulta de uso do próprio ccam mostra;
- ter marcado esta pasta como confiável no Claude Code;
- se a conversa roda como um agente, compartilhar os agentes da conta que ele deixa: as pastas `agents` e `plugins` e o `settings.json` precisam ser exatamente os mesmos (por meio de um grupo) ou não existir em nenhuma das duas contas.

Uma conta para a qual outra sessão foi movida nos últimos 2 minutos fica depois das outras. A escolha precisa sair em cerca de 6 segundos; quando as consultas de uso demoram mais, a sessão fica onde está. Com `usage_source = "claude"`, o `auto_switch` decide só pelos números salvos e, como nesse caso o ccam não consegue saber se os créditos de uso estão ativados, considera que estão desativados.

## Quando nenhuma conta tem espaço

Quando uma escolha pelo uso não encontra nada, o ccam sai com o código 75 (`EX_TEMPFAIL`), para que um script consiga distinguir "tente mais tarde" de uma falha; já o revezamento para com `no logged-in account other than <name>` e o código 1. A mensagem é `no logged-in account to pick` quando nenhuma conta tem login, e `` no account with known usage and headroom (see `ccam usage`) `` quando todas as contas estão cheias ou têm uso desconhecido.

Com `--wait`, o `ccam next --auto`, o `ccam pick` e o `ccam agent` esperam em vez de sair. O ccam aguarda o primeiro reinício de janela entre as contas cheias (30 segundos depois do horário de reinício, quando a consulta de uso já mostra a nova janela), imprime `ccam: no account has room; waiting until 15:10` e escolhe de novo. Quando nenhuma conta informa quando reinicia, ele verifica de novo depois de 10 minutos. O `--wait` sozinho espera até 5 horas, e `--wait=2h` define o limite; o valor vem depois de `=`. Se nada se liberar a tempo, o ccam sai com 75. O `--fallback` espera do mesmo jeito, com `--wait` antes do nome da conta ([detalhes](/features/next#run-again-at-the-limit)).

O `auto_switch` nunca espera: quando nenhuma outra conta tem espaço, o Claude Code lida com o limite como sempre ([o que você vê](/features/auto-switch#when-nothing-moves)).

## Configurações

As configurações que valem para todas as contas ficam no início do `config.toml`, acima do primeiro `[[group]]`, `[[profile]]` ou `[[folder]]`. Uma configuração colocada abaixo de um deles pertence àquela tabela: o ccam avisa sobre isso a cada inicialização, e os comandos que salvam a configuração se recusam a rodar até que ela seja movida. O `ccam config set <setting> <value>` altera uma configuração sem abrir o arquivo.

```toml
# ~/.config/ccam/config.toml
auto_max_usage = 80        # keep 20% of each account for interactive work
auto_max_weekly = 97       # a line of its own for the weekly windows
auto_strategy = "expiring" # or "headroom" (the default), "expiring-weekly" or "balance"
cross_org = false          # true: --auto, pick and agent may choose in other organizations
use_priority = true        # each account's priority = N counts (lower first)
```

| Configuração | Para um único comando | Padrão |
| --- | --- | --- |
| `auto_max_usage` | `--max-usage <1-100>` | 100 |
| `auto_max_weekly` | nenhuma | nenhum: o `auto_max_usage` vale para todas as janelas |
| `max_usage` de uma conta | `--max-usage <1-100>` | nenhum: vale o `auto_max_usage` |
| `auto` de uma conta | nenhuma | `true` |
| `auto_strategy` | `--strategy headroom\|expiring\|expiring-weekly\|balance` ou a aba Settings do painel | `headroom` |
| `cross_org` | `--cross-org` | `false` |
| `use_priority` | nenhuma | `false` |

## Relacionados

- [Continuar ao atingir o limite](/features/next)
- [Troca automática de conta](/features/auto-switch)
- [Uso de todas as contas](/features/usage)
- [Escolher uma conta para scripts](/features/pick)
- [Subagentes em outras contas](/features/agent)
