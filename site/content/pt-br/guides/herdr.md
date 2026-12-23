---
title: "Usar o herdr e o app Herdr com o ccam"
description: "Use o ccam no herdr ou no app Herdr. Veja qual conta cada painel usa, recupere as conversas depois de reiniciar e passe trabalho a outras contas."
updated: 2026-12-23
order: 0
translation: machine
sourceHash: "068b2e3b14d8"
---

O [herdr](https://github.com/ogulcancelik/herdr) e o app Herdr colocam várias sessões do Claude Code em uma só tela. O ccam funciona com os dois, então cada sessão mantém a própria conta. Você ganha três coisas:

- Dá para saber com qual conta cada sessão roda.
- Depois de uma reinicialização, a sessão volta com a mesma conta, na mesma conversa.
- Uma sessão pode passar uma tarefa para as suas outras contas, em uma janela em que você acompanha o trabalho.

Sem o ccam, nada disso acontece:

- Toda sessão é só `claude`, então você não distingue as contas.
- Depois de uma reinicialização, o herdr reabre uma sessão com um simples `claude --resume`. Isso usa `~/.claude` em vez da pasta da conta, então a conversa não é encontrada ou abre com a conta errada.
- Depois de uma reinicialização, o app Herdr traz um terminal de volta como um shell vazio.
- Uma tarefa passada a outra conta roda fora da sua vista.

## Qual dos dois você usa?

São dois programas diferentes.

| | herdr | App Herdr |
| --- | --- | --- |
| O que é | Um multiplexador de terminal para agentes de programação. O comando dele é `herdr`. | Um app de desktop. O motor dele é o herdr-core. Os comandos dele são `herdr-app` e `hc`. |
| O Claude Code roda em | Um painel | Um terminal (uma aba) |
| Você está dentro dele quando | `echo $HERDR_ENV` imprime `1` | `echo $HC_TERMINAL_ID` imprime um endereço como `t1w` |

Se o herdr roda dentro de um terminal do app Herdr, o ccam o trata como herdr. Esta página dá uma vez só os passos que são iguais e marca os que diferem.

Os exemplos usam duas contas, `c2` e `c3`. Use os nomes das suas próprias contas; o `ccam list` os mostra.

## Configurar

Faça isto uma vez em cada computador em que o herdr ou o app Herdr roda, na ordem abaixo. Uma sessão que não está no herdr nem no app Herdr não é afetada, e não há configuração para ativar.

### Verificar as versões

Execute isto em um shell:

```sh
ccam --version
herdr status
hc --version
```

- **ccam 0.21.0 ou posterior.** A 0.20.0 basta para o herdr. O app Herdr precisa da 0.21.0. Execute `ccam update` para ter o ccam mais recente.
- **herdr 0.9.2 ou posterior.** Um herdr mais antigo ignora o comando de restauração. O `herdr status` mostra duas versões, a do cliente e a do servidor em execução, em `server:`. A que vale é a do servidor. Depois de `herdr update`, as duas podem diferir até o servidor reiniciar.
- **O app Herdr.** Este guia foi testado com o app Herdr 0.1.21 e o motor dele, o herdr-core 0.1.23. O `hc --version` imprime a versão do herdr-core.

Você só precisa da linha do programa que usa.

### Garantir que os painéis encontrem o ccam

Os hooks do plugin executam `ccam hook herdr`, e uma restauração executa `ccam run …` em um novo shell no painel. Os dois precisam do `ccam` no `PATH` do shell que o herdr ou o app Herdr inicia. Abra um novo painel ou terminal e execute:

```sh
command -v ccam
```

Ele deve imprimir um caminho, como `/home/you/.local/bin/ccam`. Se não imprimir nada, adicione a pasta em que o ccam está ao `PATH` no arquivo de inicialização do seu shell, como `~/.zshrc` ou `~/.bashrc`. O script de instalação põe o ccam em `~/.local/bin`, e o `go install`, em `~/go/bin`. Depois abra um novo painel: um que já estava aberto mantém o `PATH` antigo.

No app Herdr, `herdr-core` ou `hc` também precisa estar nesse `PATH` (`command -v hc`). O herdr não precisa de mais nada, porque ele diz a cada painel onde está o próprio `herdr`.

### Instalar os plugins

Inicie uma sessão com o ccam, por exemplo `ccam c2`, e instale os plugins dentro do Claude Code:

```sh
/plugin install ccam-herdr --marketplace jhyunwoo/ccam
```

```sh
/plugin install ccam --marketplace jhyunwoo/ccam
```

- `ccam-herdr` dá nome à conta na barra lateral do herdr ou no rótulo do terminal, e envia o comando de restauração. Ele executa `ccam hook herdr` quando uma sessão começa e quando um turno termina.
- `ccam` serve para passar trabalho às suas outras contas em uma janela própria ([abaixo](#hand-work-to-your-other-accounts)). A skill dele diz ao Claude Code quando e como fazer isso. Pule-o se você só quer o nome e a restauração.

Instale-os uma vez só. Todas as contas que compartilham extensões por um grupo, como faz o grupo `default`, os carregam ([plugin do Claude Code](/docs/install#claude-code-plugin)). Para ver quais contas os carregam, execute `ccam ext` em um shell:

```console
$ ccam ext
Plugins
                   c2       c3       c4
  ccam-herdr@ccam  default  default  -
  ccam@ccam        default  default  -
```

Um nome de grupo como `default` indica que a conta carrega o plugin desse grupo, e `account`, que o carrega da própria pasta. `-` indica que a conta não o carrega: inicie essa conta (`ccam c4`) e instale os plugins nela também. `(off)` indica que o plugin está instalado, mas desativado. Ative-o em `/plugin` em uma sessão dessa conta.

Uma sessão que já estava rodando quando você instalou os plugins pode não carregá-los até ser iniciada de novo.

### Deixar de fora a integração do herdr com o Claude Code

O herdr tem uma integração própria com o Claude Code (`herdr integration install claude`). Não a use com o ccam. Ela também reabre painéis, então as duas tentariam. O comando do ccam vai primeiro. Mas um painel que o ccam ainda não informou, por exemplo um que ainda espera o primeiro turno terminar, volta ao `claude --resume` do próprio herdr. Esse abre com `~/.claude`, possivelmente com a conta errada.

A integração é um hook `SessionStart` que executa `herdr-agent-state.sh`. O herdr o grava na pasta do Claude Code do shell em que você o instala. Em um shell comum, essa pasta é `~/.claude`, que só um `claude` simples lê, então ali ele não prejudica as sessões do ccam. Em um shell dentro de uma sessão do ccam, como a própria ferramenta Bash do Claude Code, é a pasta dessa conta. O `ccam migrate` também copia o hook junto com o `~/.claude/settings.json`. Para encontrá-lo nas suas contas:

```sh
grep -l herdr-agent-state ~/.local/share/ccam/profiles/*/settings.json
```

Cada arquivo que isso imprime carrega a integração. Abra-o e apague a entrada `SessionStart` cujo comando executa `herdr-agent-state.sh`. Quando o arquivo é compartilhado por um grupo, o caminho é um link para `~/.local/share/ccam/groups/`, e a mudança vale para todas as contas desse grupo. O padrão cobre as contas que o ccam criou. Uma conta que você registrou com `ccam import` mantém a pasta que já tinha, que o `ccam list --json` mostra.

### Iniciar cada sessão com o ccam

Abra um painel ou um terminal e inicie o Claude Code com o ccam, como de costume. No herdr, com as teclas padrão, `ctrl+b` e depois `v` ou `-` divide o painel, e `ctrl+b` e depois `c` abre uma aba.

```sh
ccam c2
ccam c3 --model opus
ccam "$(ccam pick)"
```

O `ccam c2` inicia a conta `c2`. O `ccam "$(ccam pick)"` inicia a conta com mais espaço, então painéis abertos um depois do outro se distribuem pelas suas contas ([Escolher uma conta para scripts](/features/pick)).

Só uma sessão que o ccam inicia tem conta. Um `claude` simples não é do ccam, e o ccam não faz nada por ele. Isso inclui a aba Claude do menu + do app Herdr, que inicia um `claude` simples. No app Herdr, execute `ccam c2` em um terminal ou abra uma aba que o inicia para você:

```sh
herdr-app do tab.new --name c2 --folder "$PWD" --argv '["ccam","c2"]'
```

Isso abre uma aba chamada `c2`, na pasta atual, que executa `ccam c2`. Se você pede ao Claude Code que abra outro Claude Code para você, a skill do plugin do ccam faz o mesmo, então a nova sessão tem conta.

No herdr, não inicie o Claude Code com `herdr agent start --kind claude`. Ele digita um `claude` simples no painel, então essa sessão não tem conta, e o ccam não define para ela nome na barra lateral nem comando de restauração.

### Verificar se funciona

Inicie `ccam c2` em um painel ou terminal, envie um prompt e espere a resposta.

- **No herdr,** o nome do painel na barra lateral muda de `claude` para `claude · c2`.
- **No app Herdr,** execute `hc get $HC_TERMINAL_ID` nesse terminal. Digite `!` antes para executá-lo no prompt do Claude Code. A saída deve ter `"ccam.account":"c2"` em `labels`. Deve ter também `"keep":true`, de que um terminal precisa para voltar depois de uma reinicialização ([abaixo](#get-the-conversation-back-after-a-restart)).

Para testar uma restauração no herdr, pare o servidor dele com `herdr server stop` e execute `herdr` de novo. Isso encerra todos os programas de todos os painéis do herdr, então faça isso quando nada mais estiver rodando lá. O painel deve abrir como `ccam run c2 --resume …` na mesma conversa. Desanexar com `ctrl+b` e depois `q` não para nada, então não exige restauração. O herdr reabre painéis de agentes, a menos que o `~/.config/herdr/config.toml` desative isso:

```toml
[session]
resume_agents_on_restore = false
```

Remova essa linha se você a tiver. O app Herdr restaura na próxima reinicialização do motor dele ou do computador.

Se algo estiver faltando, veja [Problemas e soluções](#problems-and-fixes).

## Ver qual conta uma sessão usa

**No herdr,** o nome do painel na barra lateral muda de `claude` para `claude · c2` em poucos segundos. É o mesmo texto que o ccam coloca no título do terminal. O herdr remove o nome quando o Claude Code sai.

**No app Herdr,** o terminal ganha um rótulo, `ccam.account=c2`. Execute isto no terminal para vê-lo:

```sh
hc get $HC_TERMINAL_ID
```

A barra lateral do app continua mostrando o nome da aba ou o título do Claude Code para a sua própria sessão, porque o app não tem lugar para um programa pôr ali o nome de uma conta. A conta aparece nas linhas auxiliares dos agentes ([abaixo](#hand-work-to-your-other-accounts)). Se a sessão continua como outra conta, por exemplo em um limite de uso, o rótulo muda junto.

## Recuperar a conversa depois de reiniciar

Depois que um turno termina, o ccam informa ao herdr ou ao app Herdr como reabrir a sessão. Ao reiniciar, esse programa executa este comando na pasta da sessão:

```console
ccam run c2 --resume 3f2c… --add-dir ../lib --permission-mode bypassPermissions --allow-dangerously-skip-permissions --effort high
```

A conversa abre como `c2`, e você volta de onde parou.

- **No herdr,** isso acontece quando o herdr reinicia. Cada painel que o ccam informou reabre com o comando dele.
- **No app Herdr,** isso acontece quando o motor do app reinicia ou o computador é reiniciado, e só para um terminal mantido. Um terminal mantido que o ccam não informou reabre como um shell vazio na pasta dele. Um terminal que não é mantido não é restaurado.

Os terminais que você abre na janela do app são mantidos. Um aberto de outra forma, por exemplo pelo app de celular, pode não ser. O `hc get $HC_TERMINAL_ID` mostra se um terminal é mantido, e isto o ativa:

```sh
hc keep $HC_TERMINAL_ID
```

### O que uma restauração traz de volta

A sessão volta como estava:

- **Modo de permissão e esforço.** O modo em que a sessão estava quando o turno terminou, inclusive um que você mudou com Shift+Tab, e o nível de esforço dela. O `default` também é escrito, para que a configuração `permissions.defaultMode` da conta não dê outro modo à sessão restaurada.
- **Opções de inicialização que o `--resume` não traz de volta.** As opções que você passou ao iniciar a sessão, como `--add-dir`, `--mcp-config`, `--settings`, `--plugin-dir` e as opções de ferramentas e de prompt de sistema. O prompt, o `--worktree` e as opções que escolhem uma conversa ficam de fora. Os servidores MCP compartilhados não precisam de opção no comando, porque o `ccam run` os adiciona de novo.
- **`--no-auto-switch`.** Uma sessão que você iniciou com essa opção continua [na conta dela](/features/auto-switch#keep-one-session-on-its-account) também depois da restauração.
- **Modo bypass só se a sessão pudesse entrar nele.** Ele volta se a sessão começou no modo `bypassPermissions` (`--dangerously-skip-permissions` ou `--permission-mode bypassPermissions`) ou com `--allow-dangerously-skip-permissions`. Uma sessão iniciada sem elas é restaurada sem bypass, seja qual for o conteúdo do arquivo da conversa. O ccam lê isso das opções de inicialização do próprio processo do Claude Code, e não da entrada do hook, das variáveis de ambiente dele ou do arquivo da conversa, que um comando executado na sessão poderia forjar ou editar.
- **O Windows traz menos.** Lá o ccam não consegue ler as opções de inicialização de outro processo, então o comando leva o modo de permissão e o esforço, mas nenhuma opção de inicialização e nunca o bypass. O app Herdr no Windows recebe o rótulo e nenhuma restauração.

O ccam monta o comando do mesmo jeito que faz na troca para outra conta (`relay`, `auto_switch`), então uma restauração e uma troca tratam as mesmas opções da mesma forma. Se uma opção passa dos limites de um comando de restauração (um `'` em um prompt de sistema no herdr, ou mais de 64 argumentos em qualquer um dos dois), o comando mantém só o modo, o esforço e `--no-auto-switch`.

## Passar trabalho para as suas outras contas

A partir de uma sessão do Claude Code no herdr ou no app Herdr, o `ccam agent --pane "<task>"` executa a tarefa como um Claude Code interativo em uma janela própria, como uma das suas contas. Pode ser a conta da própria sessão. Você acompanha o trabalho, responde às solicitações de permissão dele, e a resposta volta para a sua sessão.

Você raramente digita esse comando. Com o plugin `ccam` instalado, peça ao Claude Code em palavras comuns, por exemplo "revise essa mudança em uma das minhas outras contas e deixe eu acompanhar". A skill do plugin faz o Claude Code iniciar o agente com `--pane`, no herdr e no app Herdr. O `/ccam:agent-driven-development` faz isso para cada tarefa de um plano. O plugin `ccam-herdr` não é necessário para isso.

**No herdr,** o agente abre em um novo painel ao lado do seu, sem tomar o foco. A barra lateral o chama de `claude · c3 · agent`. O herdr mostra uma notificação quando ele espera por você. O painel continua aberto quando o agente termina, e uma continuação pode reaproveitá-lo.

**No app Herdr,** o agente abre em um terminal auxiliar sob a sua sessão. A barra lateral o mostra como uma linha com o nome da conta, `c3`. Se já há um terminal aberto com esse nome, a linha é `c3-2`.

- Clique na linha para ver o que o agente está fazendo e responder às solicitações de permissão dele.
- Quando ele espera por você, o app marca a aba e o espaço dele como precisando de você.
- Quando ele respondeu, o ccam o encerra e remove o terminal, então a linha some. A sua sessão recebe a resposta.
- Em um limite de uso, o agente continua como outra conta em um novo terminal, e o ccam remove o antigo.
- Se a execução falha ou você a interrompe, o terminal continua para você poder lê-lo com `hc read <terminal>`.
- Uma continuação com `--resume` abre um novo terminal.

A sua sessão vê estas linhas no app Herdr:

```console
$ ccam agent --pane "review the parser change"
ccam: agent runs as c3 in Herdr terminal t5k; session 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f
ccam: the agent in Herdr terminal t5k is waiting for you
The change drops the last token of every line …
ccam: agent finished as c3; follow up with: ccam agent --pane --resume 3f2c9a2e-5b1d-4c2a-9e8f-1a2b3c4d5e6f "…"
```

A segunda linha aparece quando o agente para em uma solicitação de permissão. No herdr, essas duas linhas indicam o painel em vez do terminal: `ccam: agent runs as c3 in herdr pane w1:p4; session …` e `ccam: the agent in pane w1:p4 is waiting for you`.

Se você pede ao Claude Code que inicie outro Claude Code, ele o inicia pelo ccam e não com `hc run … claude`, então o agente recebe uma conta e os limites do ccam. No app Herdr, o ccam só mexe nos terminais que abriu. Ele nunca para nem reinicia o motor do app. [No herdr](/features/agent#in-herdr) descreve em detalhes como o `--pane` funciona.

## Limites

- **Antes de o primeiro turno terminar.** O Claude Code grava o arquivo da conversa depois do seu primeiro prompt, e uma conversa que não existe não pode ser retomada. Uma reinicialização antes disso não restaura a sessão. O rótulo da conta ou o nome na barra lateral já aparece.
- **Logo depois de `/clear`.** A nova sessão ainda não tem arquivo de conversa, então o comando de restauração anterior continua até o próximo turno terminar. Uma reinicialização nesse intervalo abre a conversa de antes do `/clear`.
- **Sessões `claude -w`.** O Claude Code guarda a conversa sob o worktree, e o comando de restauração roda na pasta da sessão, então o `--resume` pode não encontrá-la. A opção `--worktree` não é repassada.
- **Um painel de onde o Claude Code já saiu (herdr).** O herdr pode descartar o nome da barra lateral enviado quando uma nova sessão começa em um painel assim. O nome aparece depois que o primeiro turno termina.
- **Uma sessão aberta com `--resume` ou `--continue` (herdr).** O ccam envia o comando no início, mas o herdr pode ainda não ter notado o Claude Code e recusá-lo. O fim do primeiro turno o envia de novo. Uma reinicialização antes disso não restaura o painel.
- **Versão mais antiga do herdr.** Antes da 0.9.2, o herdr ignora o comando de restauração.
- **Um terminal criado antes de o app Herdr dar um token aos terminais.** Esse terminal recebe o rótulo, mas o ccam não consegue assinar um registro de restauração para ele. Abra um novo terminal.
- **Outro remetente de registros de restauração (app Herdr).** Se o Claude Code ou outro programa passa a enviar o próprio registro de restauração para a mesma sessão, vale o mais recente. O ccam envia um depois de cada turno, então em geral o do ccam é o que fica.

Isso segue a documentação e o código-fonte do herdr 0.9.5 e do herdr-core 0.1.23. Qualquer um dos dois pode mudar a forma como aceita os relatórios.

## Problemas e soluções

### Um erro de hook aparece em todo início de sessão e fim de turno

O plugin é mais novo que o seu ccam, que ainda não conhece o `ccam hook herdr` (o `ccam hook --help` mostra os hooks que o seu ccam tem). Execute `ccam update`.

### A barra lateral ainda mostra `claude` (herdr)

Verifique se `echo $HERDR_ENV` imprime `1` no painel, se você iniciou a sessão com `ccam <name>` (um `claude` simples não é do ccam) e se a conta carrega o plugin: o `ccam ext` o lista. Em um painel de onde o Claude Code já saiu, o nome aparece quando o primeiro turno termina ([Limites](#limits)).

### O terminal não tem o rótulo `ccam.account` (app Herdr)

Verifique se `echo $HC_TERMINAL_ID` imprime um endereço, se você iniciou a sessão com `ccam <name>` e não pela aba Claude do menu +, e se a conta carrega o plugin (`ccam ext`). O rótulo precisa de `herdr-core` ou `hc` no `PATH` que o Claude Code enxerga. Um shell que você alcançou com ssh a partir de um terminal do app tem `HC_TERMINAL_ID`, mas pode não ter nenhum dos dois, e aí o ccam não faz nada.

### Depois de reiniciar, o painel abriu com a conta errada ou não abriu (herdr)

A conversa ainda não tinha um turno concluído, ou o herdr é mais antigo que a 0.9.2, ou há `resume_agents_on_restore = false` na configuração do herdr ([acima](#check-that-it-works)), ou a integração do próprio herdr com o Claude Code reabriu um painel que o ccam ainda não tinha informado ([acima](#leave-out-herdr-s-claude-code-integration)). Para continuar manualmente, execute `ccam c2 --resume` na pasta do painel.

### Depois de reiniciar, o terminal é um shell vazio ou sumiu (app Herdr)

Um shell vazio significa que a conversa ainda não tinha um turno concluído, ou que o terminal foi criado antes de o app dar um token aos terminais, ou que a sessão não foi iniciada pelo ccam. Um terminal que sumiu não era mantido: execute `hc keep $HC_TERMINAL_ID` da próxima vez ([acima](#get-the-conversation-back-after-a-restart)). Para continuar manualmente, execute `ccam c2 --resume` na pasta.

### A sessão restaurada está sem uma opção

O comando leva as opções com que o processo do Claude Code foi iniciado. Uma opção que você definiu depois, por exemplo com `/add-dir`, não está entre elas. Um comando que passa dos limites de um comando de restauração (veja [O que uma restauração traz de volta](#what-a-restore-brings-back)) mantém só o modo e o esforço.

### `--pane needs herdr or the Herdr app`

O `ccam agent --pane` sai com o código 2 e esta mensagem quando não roda a partir de uma sessão do Claude Code dentro do herdr ou do app Herdr. Inicie a sessão em um painel ou terminal. No app Herdr, `herdr-core` ou `hc` também precisa estar no `PATH`.

### Um terminal auxiliar continuou aberto (app Herdr)

O ccam mantém o terminal de um agente que falhou ou que você interrompeu, para você ver o motivo. Leia-o com `hc read t5k` e remova-o com `hc rm t5k` quando terminar. O ccam remove o próprio terminal depois de uma resposta ou quando o agente continua como outra conta em um limite de uso.

### O ccam não conseguiu iniciar o agente em um terminal (app Herdr)

O ccam diz uma de três coisas:

- `herdr-core could not start the agent in a Herdr terminal (…)` ou `the Herdr terminal did not start ccam`. Nada rodou em um terminal. O ccam remove o terminal que abriu e executa a tarefa em segundo plano, como o `ccam agent` faz sem `--pane`.
- `the agent's ccam in Herdr terminal t5k failed; see it with: hc read t5k`. O ccam iniciou no terminal, mas falhou antes de o Claude Code rodar, por exemplo porque o `claude` não foi encontrado. O ccam sai com `1` e deixa o terminal, que mostra o erro.
- `herdr-core did not see the agent's Claude Code start in Herdr terminal t5k, so ccam stopped it`. O ccam sai com `1` e deixa o terminal para você ler.

## O que o ccam faz

O `ccam hook herdr` é executado no início de uma sessão e no fim de cada turno. Ele para em uma sessão em que ninguém está sentado (`claude -p`, sessões em segundo plano), nos workers do `ccam agent`, no turno de um subagente e em uma sessão que o ccam não iniciou.

- **No herdr,** ele executa `herdr pane report-metadata … --display-agent "claude · c2"` para o nome e, quando o arquivo da conversa existe e pertence à conta, `herdr pane report-agent-session … -- ccam run c2 --resume <id> …` para o comando de restauração.
- **No app Herdr,** ele executa `hc label <terminal> ccam.account=c2` e grava um registro de restauração para o mesmo comando no terminal do Claude Code. O registro é assinado com o token do próprio terminal, então o app só o aceita de um programa nesse terminal.

Cada chamada a `herdr` ou `hc` recebe 2 segundos, qualquer falha é ignorada e o hook nunca imprime nada, então um programa ausente ou lento nunca aparece como erro de hook. Ele só define o nome, o rótulo e o comando de restauração. O estado mostrado para o Claude Code (working, idle, blocked) continua sendo do herdr e do app: o ccam nunca o informa. Quando o Claude Code sai, os dois esquecem o comando de restauração. Enviá-lo de novo a cada turno é inofensivo e é assim que um relatório recusado ganha outra chance.

## Relacionados

- [Trocar de conta](/features/launch)
- [Subagentes em outras contas: no herdr](/features/agent#in-herdr)
- [Escolher uma conta para scripts](/features/pick)
- [Continuar ao atingir o limite](/features/next)
- [Instalar o ccam](/docs/install)
