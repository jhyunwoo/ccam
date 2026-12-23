---
title: "Troca automática de conta"
description: "Com o auto_switch ativado, o ccam move uma sessão do Claude Code que parou no limite de uso para outra conta sua com espaço e continua a conversa lá."
updated: 2026-12-23
order: 5
translation: machine
sourceHash: "f66755ece864"
---

Com `auto_switch = true` (Linux e macOS), quando o Claude Code interrompe uma sessão em um limite de uso, o ccam move essa sessão sozinho para outra conta, e a conversa continua lá sem que você precise digitar nenhum comando. O recurso é experimental e vem desativado por padrão. Ativá-lo pode violar os termos do seu plano ([veja abaixo](#anthropic-s-terms)). Sem ele, você mesmo troca de conta com `ccam next --continue` ou `/ccam:switch` ([Continuar ao atingir o limite](/features/next)).

```console
ccam: personal hit its 5-hour limit; continuing this conversation as side
→ personal → side
  continuing "Fix the flaky tests" (about 182k tokens); prompt caches are not shared between organizations, so the first reply reads it all again; side does not share personal's history, so Claude Code copies it into side
```

**Assentos dos planos Team e Enterprise.** Nesses assentos, o `auto_switch` move o seu trabalho para outro assento da mesma organização, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com ele.

## Como ativar

1. Ative o [plugin do ccam](/docs/install#claude-code-plugin) em todas as contas e use o Claude Code 2.1.214 ou posterior, que passa o ID do próprio processo ao hook do plugin (`CLAUDE_PID`).
2. No [painel](/features/dashboard), abra a aba Settings, selecione `auto_switch`, pressione `Enter` e confirme; ou adicione você mesmo a configuração no início do `config.toml`, acima do primeiro `[[group]]`, `[[profile]]` ou `[[folder]]`:

   ```toml
   # ~/.config/ccam/config.toml
   auto_switch = true   # Linux and macOS; turns the relay on too
   ```

3. Inicie as novas sessões pelo ccam: com `ccam <name>`, com um atalho ou pelo painel. O `auto_switch` ativa o [relay](/features/next#relay), então o ccam continua rodando ao lado de cada sessão interativa em vez de se substituir pelo Claude Code. Isso custa um processo do ccam esperando por sessão.
4. Execute o `ccam doctor`. Enquanto o `auto_switch` estiver ativado, ele avisa sobre contas sem o plugin do ccam e sobre versões do Claude Code anteriores à 2.1.214 e, para assentos, repete a regra de assentos da Anthropic ([verificações](/features/doctor)).

No Windows, a configuração é ignorada, e o `ccam doctor` avisa isso. Lá, com `relay = true`, o `/ccam:switch` e o `/exit` continuam movendo uma conversa para outra conta.

## O que acontece no limite

1. O Claude Code interrompe um turno em um limite de uso. O hook do plugin escolhe outra conta com espaço e encerra o Claude Code.
2. O ccam, que roda ao lado da sessão, mostra uma notificação na área de trabalho nos terminais compatíveis, como `ccam: personal hit its 5-hour limit (resets 3:29am). Moving this conversation to side (12% of its 5 hours used, the least).`
3. O ccam imprime a primeira linha do exemplo acima e executa `ccam next --continue` para essa sessão como a conta escolhida. Esse comando imprime as outras duas linhas e inicia o Claude Code com as opções, o modo de permissão, o nível de esforço e o agente da sessão, como faz o relay.
4. A nova sessão começa com uma mensagem fixa, a única que uma troca envia em seu nome (uma troca depois de um `/ccam:switch` não envia nada):

```text
Your usage limit was reached and ccam moved this conversation to another account. Continue the task you were working on when the limit was reached; do not repeat work that is already complete.
```

Quando quem atingiu o limite foi um subagente, a mensagem é esta outra, porque os subagentes, os workflows e os comandos em segundo plano pararam junto com a sessão antiga:

```text
A subagent hit your usage limit and ccam moved this conversation to another account. The subagents, workflows and background commands that were running then have stopped, and their results may be missing: run again what the task still needs, then continue it; do not repeat work that is already complete.
```

Se a nova conta também atingir o limite, o mesmo acontece nela. Os registros de limite impedem que a cadeia volte para uma conta antes do reinício dela; por isso, quando todas as contas estão cheias, a sessão fica na última.

Para cancelar uma troca que já começou, pressione Ctrl+C enquanto o Claude Code fecha: ``ccam: switch cancelled. Run `ccam next --continue` later to continue the conversation.``

## Quando o ccam move uma sessão

O ccam só move uma sessão quando todas estas condições são atendidas:

1. O ccam iniciou a sessão em um terminal, sem [`--no-auto-switch`](#keep-one-session-on-its-account), e continua rodando ao lado dela. Isso vale para as sessões interativas que você inicia depois de ativar o `auto_switch`. Uma sessão iniciada antes disso, ou por uma versão mais antiga do ccam, recebe uma notificação que termina com ``This session started before auto_switch was on or under an older ccam, so ccam cannot move it: type /exit, then run `ccam next --continue`.`` Sessões sem supervisão (execuções `-p` e sessões em segundo plano), o `claude remote-control` e o Claude Code iniciado sem o ccam nunca são movidos.
2. A conta tem o plugin do ccam ativado e roda o Claude Code 2.1.214 ou posterior.
3. O Claude Code gravou na conversa a solicitação recusada, com o horário do reinício, e o limite é o de 5 horas, o semanal, o do Opus, o do Sonnet ou o do Fable dessa conta.
   - Quando um modelo Fable esgota a cota semanal, o Claude Code diz `You've hit your Fable limit` ou `You're out of usage credits`, e a solicitação recusada cita a janela semanal do Fable. Esse é o limite do Fable, e a próxima conta precisa ter espaço na própria janela semanal do Fable.
   - Um limite de gasto, o fim dos créditos de uso em qualquer outra solicitação, um bloqueio definido por uma organização, uma limitação do servidor e o limite de taxa de uma chave de API nunca movem uma sessão.
   - O limite de um subagente ou de um agente de workflow conta, mesmo enquanto a conversa principal só espera por ele. Quando esse limite é o semanal do Opus, do Sonnet ou do Fable, a sessão só é movida se a própria conversa rodar nesse modelo.
4. O ccam conhece o plano da conta, pelo `.claude.json` dela ou pelo que o `ccam login` registrou. Se não conhecer, a notificação termina com `ccam does not know personal's plan, so auto_switch leaves this session.`
5. A sessão não está conectada ao Remote Control. Em outra conta, ela não se reconectaria ao app de onde você a controla; por isso, a sessão fica onde está, e a notificação avisa isso.
6. O limite reinicia daqui a mais de 15 minutos. Se a espera for menor, o ccam deixa a sessão com o Claude Code: `ccam: personal hit its 5-hour limit, which resets in 9m; ccam leaves this session to wait for it.`
7. Você não digitou nenhum prompt desde o limite.
8. Outra conta tem espaço ([veja abaixo](#which-account-it-moves-to)).

## Para qual conta a sessão vai

O ccam escolhe como o [`ccam next --auto`](/docs/account-selection#choosing-by-usage), levando em conta o `auto_max_usage`, o `auto_strategy` e o modelo da conversa, mas só entre contas do mesmo tipo da que você deixa: outro assento da mesma organização Team ou Enterprise, ou outro plano pessoal (Pro ou Max). O `cross_org` e o `--cross-org` não valem aqui. A conta também precisa estar logada com um login que o Claude Code consiga renovar, ter um plano que o ccam conheça, estar com os créditos de uso desativados, ter marcado esta pasta como confiável no Claude Code e, quando a conversa roda como um agente, compartilhar esse agente. A página [Como o ccam escolhe uma conta](/docs/account-selection#when-auto-switch-chooses) lista todas as condições.

Uma janela com um [registro de limite](/features/usage#the-limit-record) conta como cheia, e uma conta para a qual outra sessão foi movida nos últimos 2 minutos fica depois das outras.

## Quando nada é movido

Quando nenhuma outra conta tem espaço, nada é movido, e o Claude Code lida com o limite como de costume: espera na sessão ou oferece as opções dele. A notificação diz qual conta se libera primeiro, por exemplo `ccam: personal hit its 5-hour limit (resets 3:29am). None of your other personal plans has room now; side frees up first, at 12:30am. Claude Code waits for personal here; /ccam:switch side after 12:30am moves it sooner.` Para assentos, ela diz `None of your other accounts in Acme has room now`.

Quando as últimas condições sobre a conta (pasta confiável, créditos de uso e agente) deixam de fora todas as contas com espaço, a notificação indica a conta e o motivo:

- `side has not trusted this folder yet, so the conversation was not moved there. Open the folder once as side to allow it.`
- `side has room but its usage credits are on, so auto_switch did not move the conversation there; /ccam:switch side moves it.`
- `This conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so auto_switch did not move it there.`

O hook descobre que uma conversa roda como um agente pela configuração `agent` ou pela linha com o nome do agente que o Claude Code grava na conversa de tempos em tempos e quando a sessão termina. Se, até então, só o `--agent` da sessão indica o agente e a conta escolhida não compartilha os agentes, o `ccam next --continue` não inicia nada e mantém a nota, e uma segunda notificação na área de trabalho diz ``ccam: this conversation runs as agent "reviewer", and side does not share personal's agents, plugins and settings, so ccam did not move it there.`` A mensagem na saída de erro padrão acrescenta: ``Its note stays: `ccam next --continue` continues it later, and `ccam personal --resume <session id>` continues it as personal after the reset``

## Manter uma sessão na conta dela

Uma troca reinicia o Claude Code, e os agentes e workflows em execução naquele momento param. Para um trabalho que precisa ficar em uma única sessão e em uma única conta, como uma longa varredura de segurança, inicie a sessão com `--no-auto-switch`:

```sh
ccam --no-auto-switch work
ccam run --no-auto-switch work --resume
```

A opção vem antes do nome da conta, então um atalho como o `ccwork` não consegue recebê-la; use `ccam --no-auto-switch work` no lugar. Ela vale só para essa sessão: o `auto_switch` continua ativo para as outras. Não dá para adicioná-la a uma sessão que já está rodando: digite `/exit` e depois retome a conversa com o segundo comando.

Em um limite de uso, a sessão fica onde está, e a notificação diz isso: `ccam: work hit its 5-hour limit (resets 3:45pm). This session was started with --no-auto-switch, so it stays on work.` O Claude Code então lida com o limite por conta própria; a partir da versão 2.1.234, ele espera na sessão e continua depois do reinício de um limite de 5 horas, a não ser que a sessão esteja conectada ao Remote Control: nesse caso, envie um prompt depois do reinício. O ccam registra o limite como de costume, então as escolhas automáticas pulam a conta até lá.

Você ainda pode mover a conversa por conta própria com `/ccam:switch` ou `ccam next --continue`. Depois do `/ccam:switch`, o relay inicia a sessão na nova conta também com `--no-auto-switch`; o `ccam next --continue` a inicia sem a opção. `--no-auto-switch` e `--fallback` não funcionam juntos.

## Quanto custa uma troca

- O Claude Code reinicia, o que leva alguns segundos.
- Os shells em segundo plano, os servidores de desenvolvimento e os agentes que o Claude iniciou param junto com a sessão antiga.
- A nova conta lê a conversa inteira de novo na primeira resposta, como no [`ccam next --continue`](/features/next#continue), e o ccam informa o tamanho dela. Uma troca nunca usa o [`--brief`](/features/next#brief).

## O que a troca automática nunca faz

O `auto_switch` nunca troca de conta antes de o Claude Code informar um limite, nunca acompanha o seu uso em segundo plano e nunca copia, renova ou repassa um login.

## Termos da Anthropic

Em assentos Team e Enterprise, o `auto_switch` move o seu trabalho para outro assento da mesma organização. A central de ajuda da Anthropic diz "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (cada assento de um plano Team é atribuído a uma pessoa identificada, e só essa pessoa pode usá-lo) e "Users can't route their work through another user's account to use that user's remaining usage" (os usuários não podem passar o próprio trabalho pela conta de outro usuário para aproveitar o uso que resta a esse usuário) ([planos Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); o mesmo vale para os [planos Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)).

Para planos pessoais (Pro, Max), os termos da Anthropic não dizem se as suas próprias contas podem assumir automaticamente o lugar umas das outras em um limite. Os [Termos do Consumidor](https://www.anthropic.com/legal/consumer-terms) proíbem acessar os Serviços "through automated or non-human means, whether through a bot, script, or otherwise" (por meios automatizados ou não humanos, seja por um bot, um script ou de outra forma), a menos que a Anthropic permita isso explicitamente, e uma troca envia em seu nome uma das mensagens fixas acima. A [Política de Uso](https://www.anthropic.com/legal/aup), em vigor desde 12 de novembro de 2026, inclui entre as coisas que proíbe "Intentionally bypass or interfere with capabilities, restrictions, or guardrails established within our products" (contornar ou atrapalhar intencionalmente recursos, restrições ou proteções estabelecidos nos nossos produtos).

O ccam não afirma que o `auto_switch` cumpre esses termos. Ativá-lo é uma decisão sua, e o risco também é seu: a Anthropic pode suspender uma conta, ou o acesso de uma organização Team ou Enterprise, quando entender que os termos foram violados.

## Relacionados

- [Continuar ao atingir o limite](/features/next)
- [Como o ccam escolhe uma conta](/docs/account-selection)
- [Uso de todas as contas](/features/usage)
- [Verificar e reparar](/features/doctor)
