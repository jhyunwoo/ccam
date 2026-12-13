---
title: "Usar o herdr com o ccam"
description: "Veja com qual conta cada painel do herdr roda e reabra a conversa do painel com a mesma conta depois que o herdr reiniciar, com o plugin ccam-herdr."
updated: 2026-12-14
order: 5
translation: machine
sourceHash: "cc8eb04e59d7"
---

O [herdr](https://github.com/ogulcancelik/herdr) é um multiplexador de terminal para agentes de programação. Se você roda o Claude Code em vários painéis do herdr, cada um com uma conta diferente do ccam, duas coisas dão errado sem ajuda. A barra lateral mostra todos os painéis como `claude`, então você não sabe qual conta cada painel usa. E quando o herdr reinicia com a integração dele com o Claude Code instalada, ele reabre cada painel com um simples `claude --resume <id>`, que usa `~/.claude` em vez da pasta da conta: a conversa não é encontrada ou abre com a conta errada.

O plugin `ccam-herdr` resolve os dois problemas. Ele informa ao herdr com qual conta cada painel roda (a barra lateral mostra `claude · work`) e qual comando reabre a conversa com essa conta.

## Configurar

Você precisa do herdr 0.9.2 ou posterior, que aceita de um programa um comando de restauração, e de uma versão do ccam que inclua `ccam hook herdr` (mais nova que a 0.19.0). Execute `ccam update` para ter o ccam mais recente e instale o plugin dentro do Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

O plugin adiciona hooks para `SessionStart` e `Stop` que executam `ccam hook herdr`, então o `ccam` precisa estar no `PATH` que o Claude Code enxerga. Instale-o uma vez só: todas as contas que compartilham extensões por um grupo, como faz o grupo `default`, o carregam, e o `ccam ext` mostra quais são ([plugin do Claude Code](/docs/install#claude-code-plugin)). Nada mais muda: não há configuração para ativá-lo, e uma sessão que não está em um painel do herdr não é afetada.

## Iniciar sessões nos painéis

Execute o ccam em um painel do herdr como de costume:

```sh
ccam work
ccam side --model opus
ccam "$(ccam pick)"
```

O `ccam work` inicia a conta `work`. O `ccam "$(ccam pick)"` inicia a conta com mais espaço, então painéis abertos um depois do outro se distribuem pelas suas contas ([Escolher uma conta para scripts](/features/pick)). Em poucos segundos, o nome do painel na barra lateral do herdr muda de `claude` para `claude · work`, o mesmo texto que o ccam coloca no título do terminal. O herdr remove o nome quando o Claude Code sai.

## O que uma restauração traz de volta

Depois que um turno termina, o herdr sabe como reabrir o painel. Quando você reinicia o herdr, ele executa este comando na pasta do painel, que é a pasta a que a conversa pertence:

```console
ccam run work --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

A conversa abre como `work`, e a sessão volta como estava:

- **Modo de permissão e esforço.** O modo em que a sessão estava quando o turno terminou, inclusive um que você mudou com Shift+Tab, e o nível de esforço dela. O `default` também é escrito, para que a configuração `permissions.defaultMode` da conta não dê outro modo à sessão restaurada.
- **Opções de inicialização que o `--resume` não traz de volta.** As opções que você passou ao iniciar a sessão, como `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` e as opções de ferramentas e de prompt de sistema. O prompt, o `--worktree` e as opções que escolhem uma conversa ficam de fora. Os servidores MCP compartilhados não precisam de opção no comando, porque o `ccam run` os adiciona de novo.
- **Modo bypass só se a sessão pudesse entrar nele.** Ele volta se a sessão começou no modo `bypassPermissions` (`--dangerously-skip-permissions` ou `--permission-mode bypassPermissions`) ou com `--allow-dangerously-skip-permissions`. Uma sessão iniciada sem elas é restaurada sem bypass, seja qual for o conteúdo do arquivo da conversa. O ccam lê isso das opções de inicialização do próprio processo do Claude Code, e não da entrada do hook, das variáveis de ambiente dele ou do arquivo da conversa, que um comando executado na sessão poderia forjar ou editar.
- **O Windows traz menos.** Lá o ccam não consegue ler as opções de inicialização de outro processo, então o comando leva o modo de permissão e o esforço, mas nenhuma opção de inicialização e nunca o bypass.

O ccam monta o comando do mesmo jeito que faz na troca para outra conta (`relay`, `auto_switch`), então uma restauração e uma troca tratam as mesmas opções da mesma forma. Se uma opção passa dos limites do herdr para um comando de restauração (um `'` em um prompt de sistema, ou mais de 64 argumentos), o comando mantém só o modo e o esforço.

## Limites

- **Antes de o primeiro turno terminar.** O Claude Code grava o arquivo da conversa depois do seu primeiro prompt, e uma conversa que não existe não pode ser retomada. Se o herdr reiniciar antes disso, o painel não é restaurado. O nome na barra lateral já aparece.
- **Logo depois de `/clear`.** A nova sessão ainda não tem arquivo de conversa, então o herdr mantém o comando da conversa anterior ao `/clear` até o próximo turno terminar. Uma reinicialização nesse intervalo abre a conversa antiga.
- **Um painel de onde o Claude Code já saiu.** O herdr pode descartar o nome da barra lateral enviado quando uma nova sessão começa em um painel assim. O nome aparece depois que o primeiro turno termina.
- **Uma sessão aberta com `--resume` ou `--continue`.** O ccam envia o comando no início, mas o herdr pode ainda não ter notado o Claude Code e recusá-lo. O fim do primeiro turno o envia de novo. Uma reinicialização antes disso não restaura o painel.
- **Sessões `claude -w`.** O Claude Code guarda a conversa sob o worktree, e o herdr executa o comando de restauração na pasta do painel, então o `--resume` pode não encontrá-la. A opção `--worktree` não é repassada.
- **Versão mais antiga do herdr.** Antes da 0.9.2, o herdr ignora o comando de restauração.

Esses limites seguem a documentação e o código-fonte do herdr 0.9.5. O herdr pode mudar a forma como aceita os relatórios.

## A integração do herdr com o Claude Code

Você não precisa do `herdr integration install claude` com o ccam, e é melhor não usá-lo. Os dois reabririam um painel, o comando do ccam primeiro. Mas um painel que o ccam ainda não informou, como um que ainda espera o primeiro turno terminar, voltaria ao `claude --resume` do próprio herdr, que abre com `~/.claude`, possivelmente com a conta errada.

O `herdr agent start --kind claude` digita `claude` no shell do painel, então não passa pelo ccam: esse painel não tem conta, nem nome na barra lateral, nem comando de restauração vindo do ccam. Abra um painel e execute `ccam <name>` no shell dele. Para passar uma tarefa a outra conta em um painel, use o `ccam agent --pane` ([abaixo](#agents-on-other-accounts-in-a-pane)).

## Agentes em outras contas em um painel

A partir de uma sessão do Claude Code em um painel do herdr, o `ccam agent --pane "<task>"` executa a tarefa como um Claude Code interativo em um novo painel ao lado do seu, como uma das suas contas, inclusive a da própria sessão. A barra lateral chama o painel de `claude · <account> · agent`, você responde às solicitações de permissão do agente no painel, e o herdr mostra uma notificação quando ele espera por você. Isso precisa só do herdr e do ccam, não do plugin `ccam-herdr`. O ccam não dá ao herdr nenhum comando de restauração para esses painéis: depois que o herdr reinicia, o `ccam agent --pane --resume <id>` continua a conversa. Como isso funciona está descrito em [No herdr](/features/agent#in-herdr).

## O que o ccam faz

O `ccam hook herdr` é executado no início de uma sessão e no fim de cada turno:

1. Verifica se está rodando em um painel do herdr (`HERDR_ENV=1`, `HERDR_PANE_ID` e `HERDR_BIN_PATH` definidos). Fora do herdr, ele para antes de ler qualquer coisa.
2. Para em uma sessão em que ninguém está sentado (`claude -p`, sessões em segundo plano), nos workers do `ccam agent` (o `ccam agent --pane` define sozinho o nome do painel dele na barra lateral), no turno de um subagente e em uma sessão que não foi iniciada pelo ccam.
3. Informa ao herdr o nome do painel: `herdr pane report-metadata … --display-agent "claude · work"`.
4. Se o arquivo da conversa existe e pertence à conta, monta o comando de restauração a partir do modo da sessão, do esforço dela e das opções de inicialização do processo do Claude Code, e o informa: `herdr pane report-agent-session … -- ccam run work --resume <id> …`.

Ele fala com o herdr só pelo programa `herdr`, dá 2 segundos a cada chamada, ignora qualquer falha e nunca imprime nada, então um herdr ausente ou lento nunca aparece como erro de hook. Ele só define o nome e o comando de restauração. O que o herdr mostra como estado do agente (working, idle, blocked) continua sendo dele, tirado da tela. Quando o herdr vê o Claude Code sair, descarta os dois. O herdr aceita o mesmo relatório de novo sem mudar nada, então repeti-lo a cada turno é inofensivo e é assim que um relatório recusado ganha outra chance.

## Problemas e soluções

### Um erro de hook aparece em todo início de sessão e fim de turno

O plugin é mais novo que o seu ccam, que ainda não conhece o `ccam hook herdr` (o `ccam hook --help` mostra os hooks que o seu ccam tem). Execute `ccam update`.

### A barra lateral ainda mostra `claude`

Verifique se `echo $HERDR_ENV` imprime `1` no painel, se você iniciou a sessão com `ccam <name>` (um `claude` simples não é do ccam) e se a conta carrega o plugin: o `ccam ext` o lista. Em um painel de onde o Claude Code já saiu, o nome aparece quando o primeiro turno termina ([Limites](#limits)).

### Depois de reiniciar, o painel abriu com a conta errada ou não abriu

A conversa ainda não tinha um turno concluído, ou o herdr é mais antigo que a 0.9.2, ou a integração do próprio herdr com o Claude Code reabriu um painel que o ccam ainda não tinha informado ([acima](#the-herdr-integration-for-claude-code)). Para continuar manualmente, execute `ccam work --resume` na pasta do painel.

### A sessão restaurada está sem uma opção

O comando leva as opções com que o processo do Claude Code foi iniciado. Uma opção que você definiu depois, por exemplo com `/add-dir`, não está entre elas. Um comando que quebra as regras do herdr (veja [O que uma restauração traz de volta](#what-a-restore-brings-back)) mantém só o modo e o esforço.

## Relacionados

- [Trocar de conta](/features/launch)
- [Subagentes em outras contas: no herdr](/features/agent#in-herdr)
- [Escolher uma conta para scripts](/features/pick)
- [Continuar ao atingir o limite](/features/next)
- [Instalar o ccam](/docs/install)
