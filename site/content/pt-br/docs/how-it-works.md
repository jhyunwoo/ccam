---
title: "Como o ccam funciona"
description: "Como o ccam mantém cada conta do Claude Code na própria pasta, inicia o Claude Code em cerca de 4 ms, compartilha arquivos por links e sabe o uso de cada conta."
updated: 2026-12-22
order: 3
translation: machine
sourceHash: "d1b119bdb5a0"
---

O ccam é um inicializador. Ele dá a cada conta uma pasta de configuração própria do Claude Code, inicia o Claude Code com essa pasta e depois sai de cena: o Claude Code cuida de todo o resto, como sempre. Conhecer as poucas peças envolvidas ajuda a prever o que o ccam faz: qual conta um comando usa, o que as contas compartilham, de onde vêm os números de uso e quando o ccam continua em execução.

## Uma conta é uma pasta

O Claude Code guarda o login, as configurações e o histórico de conversas em uma pasta, `~/.claude` por padrão, e usa outra quando `CLAUDE_CONFIG_DIR` indica uma. Cada conta do ccam é uma pasta assim: `~/.local/share/ccam/profiles/<name>/`, no caso de uma conta que o ccam criou, ou uma pasta que você registrou com `ccam import` sem tirá-la do lugar, como `~/.claude`. O guia [CLAUDE_CONFIG_DIR explicado](/guides/claude-config-dir) lista o que fica nessa pasta.

O login fica onde o Claude Code o colocou: no `.credentials.json` dentro da pasta ou, no macOS, no Acesso às Chaves, em um item com o caminho da pasta. O ccam nunca copia nem move um login. O `~/.config/ccam/config.toml` lista as contas, os grupos e as regras de pasta, e é o único arquivo de configuração que uma inicialização lê.

## Como o ccam inicia o Claude Code

Toda inicialização segue os mesmos passos, da linha de comando até o Claude Code:

<!-- motion:launch -->

1. O ccam lê o `config.toml` e encontra a conta pelo nome ou pelo número. Sem um nome, usa a conta da pasta ou a conta padrão ([Como o ccam escolhe uma conta](/docs/account-selection#starting-without-an-account-name)).
2. Em seguida, localiza o executável `claude`. O caminho fica em cache em `~/.local/state/ccam/claude-path`, com o horário de modificação do arquivo e um hash do `PATH`, então o ccam só procura no `PATH` de novo quando um dos dois muda. Para usar um caminho seu, defina `claude_bin` no `config.toml` (o `~/` é expandido); se ele não apontar para um arquivo executável, a inicialização para com `claude_bin X is not an executable file. Check claude_bin in config.toml` antes de gravar qualquer coisa. Um `claude` que seja o próprio ccam é recusado, porque entraria em loop.
3. Confere os links entre a pasta da conta e os grupos dela, com uma ou duas chamadas de sistema por item. Um link que falta é criado na hora. Qualquer coisa que possa causar perda de dados interrompe a inicialização e indica o `ccam doctor --fix`.
4. Acrescenta os servidores MCP do grupo como um único argumento `--mcp-config=<path>`, antes dos seus próprios argumentos ([Servidores MCP compartilhados](/features/mcp)).
5. Registra a sessão em `~/.local/state/ccam/locks/profile-<name>/`, para que os outros comandos do ccam saibam que a conta está em execução, e avisa quando outra sessão que compartilha o histórico de conversas desta conta está rodando na mesma pasta. Se o registro não puder ser gravado, a inicialização continua: `ccam: could not mark the session as running (…); starting Claude Code anyway`. Para saber se uma conta está em execução, o ccam também lê os registros do próprio Claude Code na pasta da conta, então percebe até o Claude Code iniciado sem o ccam: o `claude` simples, uma IDE, sessões em segundo plano.
6. Muda o título do terminal para `claude · <name>`, grava o horário da inicialização em `~/.local/state/ccam/last-used/<name>` e se substitui pelo `claude` com `exec`.

O Claude Code inicia com `CLAUDE_CONFIG_DIR` apontando para a pasta da conta e `CCAM_PROFILE` com o nome da conta. O ccam descarta os valores herdados dessas variáveis e também um `CCAM_RELAY` herdado. No macOS e no Windows, para um `~/.claude` registrado com `ccam import`, ele também deixa `CLAUDE_SECURESTORAGE_CONFIG_DIR` vazio, para que a conta e o `claude` simples usem o mesmo login guardado (no Acesso às Chaves ou no Gerenciador de Credenciais).

Como o ccam se substitui pelo `claude`, ele não fica na memória: as teclas que você pressiona, os sinais e o código de saída são os do próprio Claude Code, e os argumentos chegam ao Claude Code exatamente como você os digitou, nunca por meio de uma string de shell. O Windows não tem `exec`, então lá o ccam inicia o `claude.exe` como processo filho, com o mesmo ambiente, os mesmos argumentos e o mesmo console, espera o processo terminar e sai com o código de saída dele. O Ctrl+C chega ao Claude Code direto pelo console, por isso o ccam o ignora enquanto espera.

O que precisa ser feito depois de uma sessão, como perceber um servidor MCP que você adicionou com `claude mcp add`, fica para a próxima inicialização.

Um atalho como `ccwork` segue o mesmo caminho. O ccam reconhece um atalho pelo nome com que foi chamado e reconhece `ccam <name>` pelo primeiro argumento; só um comando do ccam, como `ccam usage`, passa pelo analisador completo de comandos:

<!-- motion:launch-route -->

O ccam acrescenta cerca de 4 ms antes de o Claude Code iniciar, abaixo do teto de 10 ms que o `scripts/perf-check.sh` impõe. Para ver quanto tempo leva cada passo, defina `CCAM_TRACE=1`:

```console
$ CCAM_TRACE=1 ccam --dry-run work >/dev/null
ccam trace: start                 2.830ms (total 2.830ms)
ccam trace: load config           0.397ms (total 3.227ms)
ccam trace: prepare               0.112ms (total 3.339ms)
ccam trace: check links           0.238ms (total 3.578ms)
ccam trace: prelaunch             0.083ms (total 3.661ms)
```

## Compartilhamento por grupos

Um grupo compartilha itens escolhidos entre as contas dele por meio de uma pasta, `~/.local/share/ccam/groups/<group>/`. Em cada conta, um item compartilhado é um link para a cópia do grupo, então uma alteração feita em uma conta aparece em todas. Os itens são os servidores MCP, o `settings.json`, o `CLAUDE.md` global, as extensões (agentes, comandos, skills, plugins, estilos de saída e regras) e o histórico de conversas. A sua primeira conta cria o grupo `default`, que compartilha tudo, menos o histórico de conversas.

Os arquivos de login `.credentials.json` e `.claude.json` nunca são compartilhados: o ccam só cria links para os caminhos de uma lista fixa, e esses dois não estão nela. Antes de mover qualquer coisa, o ccam mostra um plano e guarda um backup do que vai substituir. A página [Compartilhamento entre contas](/features/share) explica os grupos em detalhes.

## De onde vêm os números de uso

O `ccam usage` consulta o endpoint de uso da Anthropic para todas as contas ao mesmo tempo, cada uma com o próprio login, e espera no máximo 3 segundos por conta. Números com menos de 60 segundos são reaproveitados. Quando uma conta não responde, o ccam mostra os últimos números que salvou, inclusive os que a linha de status salvou enquanto você trabalhava. Com `usage_source = "claude"`, o próprio Claude Code consulta os números, e o ccam não envia nenhum token.

Quando o Claude Code interrompe uma sessão em um limite de uso, o plugin do ccam registra qual janela ficou cheia e quando ela reinicia. Até lá, essa janela conta como 100%, digam o que disserem os outros números, a menos que uma consulta de uso feita 5 minutos ou mais depois do limite volte a mostrar espaço nela. Assim, o ccam não escolhe essa conta de novo cedo demais. A página [Uso de todas as contas](/features/usage) explica as origens dos números, o cache e o registro de limite.

## O plugin do Claude Code

O [plugin do ccam](/docs/install#claude-code-plugin) conecta o Claude Code ao ccam:

- Um hook roda quando um turno para em um limite de uso. Ele mostra uma notificação, registra o limite e anota a conversa, para que o `ccam next --continue` continue exatamente aquela conversa. Com o [`auto_switch`](/features/auto-switch) ativado, ele também inicia a troca para outra conta.
- O `/ccam:switch` anota a conversa e encerra o turno, para que ela continue em outra conta ([Continuar ao atingir o limite](/features/next#inside-claude-code)).
- O `/ccam:usage` e o `/ccam:ext` mostram, dentro do Claude Code, o uso e as extensões de todas as contas.
- Uma skill ensina o Claude a usar o ccam: qual conta tem espaço, como executar tarefas como outra conta com o [`ccam agent`](/features/agent) e quando não mexer nas configurações do ccam.

Sem o plugin, todo o resto funciona, mas, em uma sessão interativa, o ccam só fica sabendo de um limite pelos números de uso; o `--fallback` e o `ccam agent` continuam lendo o limite na própria saída do Claude Code.

## Quando o ccam continua em execução

Por padrão, nada do ccam fica rodando enquanto você trabalha, porque ele se substitui pelo Claude Code. Só nestes casos ele continua em execução:

- com `relay = true` ou `auto_switch = true` (Linux e macOS), ao lado de cada sessão interativa, para poder continuar a conversa como outra conta depois do `/ccam:switch` ou ao atingir um limite ([Relay](/features/next#relay));
- com `--fallback`, que roda o `claude -p` como processo filho para poder repetir o comando como outra conta ([Executar de novo no limite](/features/next#run-again-at-the-limit));
- no `ccam agent`, que executa o `claude -p` como outra conta e imprime a resposta do Claude;
- no Windows, que não tem `exec`, enquanto espera o Claude Code terminar.

## O que o ccam nunca faz

- Nunca roda em segundo plano nem fica de olho no seu uso. O `auto_switch` só age depois que o Claude Code interrompe uma sessão no limite dela.
- Nunca copia, compartilha nem repassa um login, e nunca copia os logins dos servidores MCP. Só renova um token de acesso expirado no painel e com `ccam usage --refresh`, e mesmo assim só para contas que não estão em execução. Um login no Acesso às Chaves do macOS é renovado pelo Claude Code, que o ccam inicia por um instante.
- Não move os arquivos de uma conta enquanto o Claude Code estiver rodando como ela: alterações de grupo, renomeações e remoções são recusadas até você encerrar a sessão.
- Não tem telemetria. As únicas solicitações que faz por conta própria são as consultas de uso, cada uma com o login da própria conta, e a verificação que o painel faz no GitHub em busca de uma versão mais nova do ccam.

## Arquivos que o ccam mantém

- `~/.config/ccam/config.toml`: contas, grupos, regras de pasta e configurações.
- `~/.local/share/ccam/profiles/<name>/`: a pasta do Claude Code de cada conta.
- `~/.local/share/ccam/groups/<group>/`: o que cada grupo compartilha.
- `~/.local/state/ccam/`: caches de uso e registros de limite, horários de inicialização, marcadores de sessão, notas para o `ccam next --continue` e outros dados de estado.
- `~/.local/state/ccam/claude-home.json`: o que o ccam viu por último em `~/.claude` e `~/.claude.json`, para que o painel ofereça só o que mudou desde então.
- `~/.local/bin/<shortcut>`: os comandos de atalho, que são links para o ccam.

As variáveis `XDG_CONFIG_HOME`, `XDG_DATA_HOME` e `XDG_STATE_HOME` mudam o lugar dessas pastas. A [referência de comandos](/docs/commands#files) lista todos os arquivos.

## Relacionados

- [Como o ccam escolhe uma conta](/docs/account-selection)
- [Trocar de conta](/features/launch)
- [Compartilhamento entre contas](/features/share)
- [CLAUDE_CONFIG_DIR explicado](/guides/claude-config-dir)
