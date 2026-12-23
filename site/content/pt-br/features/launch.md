---
title: "Trocar de conta"
description: "Inicie o Claude Code como qualquer conta com ccam <name>, o número dela, um atalho como ccwork ou o painel. Os argumentos vão para o claude sem alterações."
updated: 2026-12-23
order: 2
translation: machine
sourceHash: "014dfbe79986"
---

Para trocar de conta, inicie o Claude Code como a conta que você quer usar: com `ccam work`, com `ccam 2`, com um atalho como `ccwork` ou pelo painel. Tudo o que vem depois do nome vai para o `claude` sem alterações, então você pode usar o ccam em qualquer lugar onde digitaria `claude`: em um terminal, em um script ou com uma entrada enviada por pipe. Uma sessão fica na mesma conta até terminar; para levar uma conversa para outra conta, consulte [Continuar ao atingir o limite](/features/next).

## Uso

### Iniciar uma conta

```sh
ccam work
ccam 2
ccam run work
```

O `ccam work` inicia o Claude Code como a conta `work`, e o `ccam 2` inicia a conta de número 2 no `ccam list`. O `ccam run work` é a forma longa de `ccam work`; sem um nome, o `ccam run` inicia a conta da pasta ou a conta padrão ([veja abaixo](#without-an-account-name)). Os nomes de conta não podem ser nomes de comandos do ccam, como `add`, `list`, `run` ou `usage`, então `ccam <word>` nunca é ambíguo.

### Passar argumentos para o Claude Code

```sh
ccam work --resume
ccam work -p "fix the tests" --output-format json
cat log.txt | ccam work -p "find the cause"
```

O ccam não lê os argumentos que vêm depois do nome da conta. Ele os passa para o `claude` na mesma ordem: `ccam work --resume` executa `claude --resume` como `work`, e `ccam work --help` mostra a ajuda do Claude Code. Um `--` depois do nome é opcional. A entrada padrão, o código de saída e os sinais se comportam como no `claude`, então você pode enviar uma entrada por pipe e usar o comando em scripts.

O ccam só lê as próprias opções antes do nome da conta: `--dry-run` e `--fallback` (veja abaixo), `--no-auto-switch`, que [mantém a sessão na conta dela](/features/auto-switch#keep-one-session-on-its-account) quando o `auto_switch` está ativo, `-v` ou `--version` como primeiro argumento, que imprime `ccam <version>`, e `-h` ou `--help`, que mostra a ajuda do ccam quando escrito como `ccam --help` ou `ccam run --help`. Depois do nome, todos os argumentos pertencem ao Claude Code, inclusive `--dry-run` e `--help`.

### Comandos de atalho

Um atalho é um comando próprio de uma conta, como `ccwork` para `work`. O `ccam add` se oferece para criar um, e o `ccam shortcut` adiciona um depois:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

A partir daí, `ccwork --resume` faz o mesmo que `ccam work --resume`. A página [Comandos de atalho](/features/shortcuts) explica como renomear e remover atalhos e como eles funcionam no Windows.

### O painel

Sem argumentos, o `ccam` abre o [painel](/features/dashboard) quando a entrada e a saída padrão são um terminal; nos outros casos, imprime o mesmo que o `ccam list`. Vá até uma conta (com as setas ou digitando o número dela) e pressione `Enter` para iniciá-la; `n` inicia a conta com mais espaço, e `o` oferece `--continue`, `--resume` ou outros argumentos. O painel fecha antes de o Claude Code iniciar, então o terminal volta ao normal primeiro.

### Sem o nome da conta

```sh
ccam -p "summarise"
ccam use work
ccam folder work ~/code/company
```

Quando o primeiro argumento começa com `-` e não é uma das opções do próprio ccam, o ccam escolhe a conta para você e passa todos os argumentos ao Claude Code. Ele usa a conta definida para a pasta atual com [`ccam folder`](/features/folder) ou, se não houver uma, a conta padrão: a que você definiu com `ccam use` ou, se você não definiu nenhuma, a conta com o menor número ([detalhes](/docs/account-selection#starting-without-an-account-name)).

O `ccam use work` torna `work` a conta padrão. O `ccam folder work ~/code/company` faz de `work` a conta dessa pasta e de todas as pastas abaixo dela, qualquer que seja a conta padrão.

### Simular uma inicialização

```sh
ccam --dry-run work -p "fix the tests"
```

O `--dry-run` imprime o comando que o ccam executaria e sai sem iniciar o Claude Code. Funciona nas formas `ccam --dry-run work`, `ccam run --dry-run work` e `ccam --dry-run` (para a conta da pasta ou a padrão), e `--dry-run` e `--fallback` podem vir em qualquer ordem.

A simulação imprime uma única linha, que você poderia colar em um shell, ou no PowerShell no Windows. A linha começa com o que a inicialização muda no ambiente: sempre `CLAUDE_CONFIG_DIR` e `CCAM_PROFILE`, `env -u <name>` para cada variável descartada (como um `CCAM_RELAY` herdado) e, em uma [conta com chave de API](/features/api), o endpoint, o modelo e a origem da chave (`ANTHROPIC_API_KEY="$WORK_KEY"`), nunca a própria chave:

```console
$ ccam --dry-run work -p "fix the tests"
CLAUDE_CONFIG_DIR=/home/me/.local/share/ccam/profiles/work CCAM_PROFILE=work /home/me/.local/bin/claude --mcp-config=/home/me/.local/share/ccam/groups/default/mcp.json -p 'fix the tests'
```

```console
PS> ccam --dry-run work -p "fix the tests"
& { $saved = @{}; foreach ($k in 'CLAUDE_CONFIG_DIR','CCAM_PROFILE') { $saved[$k] = [Environment]::GetEnvironmentVariable($k) }; $env:CLAUDE_CONFIG_DIR='C:\Users\me\.local\share\ccam\profiles\work'; $env:CCAM_PROFILE='work'; try { $p = Start-Process -FilePath 'C:\Users\me\.local\bin\claude.exe' -ArgumentList '--mcp-config=C:\Users\me\.local\share\ccam\groups\default\mcp.json -p "fix the tests"' -NoNewWindow -Wait -PassThru; $global:LASTEXITCODE = $p.ExitCode } finally { foreach ($k in $saved.Keys) { [Environment]::SetEnvironmentVariable($k, $saved[$k]) } } }
```

A linha do PowerShell restaura as variáveis no final, como `VAR=x cmd` faz em um shell, e entrega a linha de comando ao Claude Code por meio de `Start-Process`, para que o Windows PowerShell 5.1 e o PowerShell 7 a executem do mesmo jeito. Quando uma inicialização define uma variável com valor vazio, uma linha `#` logo abaixo avisa que as versões do PowerShell anteriores à 7.5 removem uma variável assim, em vez de deixá-la vazia. Para um `claude.cmd` instalado pelo npm, a linha executa o comando `cmd.exe` que a inicialização usaria ([veja abaixo](#safety-and-edge-cases)), e um argumento que a inicialização recusaria ali também faz a simulação falhar.

### Executar de novo no limite

```sh
ccam --fallback work -p "fix the tests"
```

O `--fallback` serve para execuções com `-p` e `--print`. Quando a conta atinge o limite de uso, o ccam executa o mesmo comando de novo como a conta logada com mais espaço e repassa só a saída da execução que terminou ([como ele decide](/features/next#run-again-at-the-limit)). Sem `-p`, o ccam para e indica `ccam next --auto --continue`.

## Como funciona

Uma inicialização acrescenta cerca de 4 ms antes de o Claude Code iniciar. O ccam lê o `~/.config/ccam/config.toml`, encontra a conta, verifica os links entre a pasta da conta e os grupos dela, adiciona os servidores MCP do grupo, registra a sessão e se substitui pelo `claude`, com `CLAUDE_CONFIG_DIR` apontando para a pasta da conta e `CCAM_PROFILE` com o nome dela. Nada do ccam continua rodando, a menos que você ative o `relay` ou o [`auto_switch`](/features/auto-switch). A página [Como o ccam funciona](/docs/how-it-works#starting-claude-code) explica cada etapa.

### Remote Control

O `ccam work rc` (ou `ccam work remote-control`) inicia o Remote Control do Claude Code como `work`. As sessões do Remote Control só leem os servidores MCP do `.claude.json` da conta; por isso, quando a conta compartilha servidores MCP, o ccam se oferece para copiá-los para lá antes ([Usar o Remote Control com o ccam](/guides/remote-control)).

## Segurança e casos especiais

- Quando `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` ou `ANTHROPIC_AUTH_TOKEN` está definida no shell, o Claude Code pode usar essa chave ou esse token em vez do login da própria conta; por isso, o ccam avisa na saída de erro padrão antes de iniciar (`ccam: $ANTHROPIC_API_KEY is set, so Claude Code may use that key instead of work's login…`). Ele só lê essas variáveis; já uma [conta com chave de API](/features/api) as limpa.
- Com um nome ou número desconhecido, o ccam para com `no account "<name>"` e indica o `ccam list`. Se não houver nenhuma conta, o ccam pede que você adicione uma com `ccam add <name>`.
- Se um caminho compartilhado virou um arquivo comum ou aponta para o lugar errado, o ccam para com `stopped because of share link problems:`, lista os problemas e pede que você execute `ccam doctor --fix`. Ele não move dados durante a inicialização.
- Se outra sessão do Claude Code que compartilha o histórico de conversas com esta conta (no mesmo grupo) estiver rodando na mesma pasta, o ccam avisa que o histórico pode se misturar e pergunta `Run anyway? [y/N]`. A comparação das pastas resolve os links simbólicos. Sem um terminal (uma entrada padrão vinda de `/dev/null` conta como sem terminal), ou a partir de um job em segundo plano, ele mostra o aviso e continua. Uma nova execução `-p` começa uma conversa própria e não recebe aviso; `--version`, `--help` e subcomandos que não abrem conversa, como `mcp`, `auth` ou `plugin`, nem passam pela verificação.
- O `--dry-run` pula a sincronização de MCP, o aviso de servidor novo, a nota do `mcp list`, a verificação do histórico, o marcador de sessão, o título e o horário do último uso, e não faz o exec. Ele ainda verifica os links de compartilhamento e cria um link que esteja faltando, como uma inicialização normal faria.
- Se `work` já estiver em execução, o `ccam work rc` não mexe no `.claude.json`, avisa isso e inicia o Remote Control sem os servidores do grupo; execute o comando de novo depois que a sessão terminar para copiá-los. Com `--dry-run`, ele imprime a mensagem, mas não pergunta nem copia nada.
- Com `mcp_strategy = "sync"`, se a sincronização falhar, o ccam imprime `ccam: MCP sync failed (launching anyway): …`, e o Claude Code inicia com os servidores que já tinha.
- No Windows, um `claude.cmd` instalado pelo npm roda no `cmd.exe` com o caminho completo e cada argumento entre aspas, para que o `cmd.exe` não leia nenhum deles como sintaxe própria (`&`, `%PATH%`). Um argumento com quebra de linha não pode ser passado assim e é recusado, com a recomendação de instalar o Claude Code nativo.

## Relacionados

- [Comandos de atalho](/features/shortcuts)
- [Contas por pasta](/features/folder)
- [O painel](/features/dashboard)
- [Como o ccam funciona](/docs/how-it-works)
- [Usar o Remote Control com o ccam](/guides/remote-control)
- [Referência de comandos](/docs/commands)
