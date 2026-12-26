---
title: "Instalar o ccam"
metaTitle: "Instalar o ccam no Linux, no macOS e no Windows"
description: "Instale o ccam no Linux, macOS ou Windows com um comando, Homebrew, um pacote .deb ou go install, e atualize com ccam update. Antes, instale o Claude Code."
updated: 2026-12-27
order: 1
translation: machine
sourceHash: "fb3980110aab"
---

O ccam inicia o Claude Code para você, então instale primeiro o [Claude Code](https://docs.claude.com/en/docs/claude-code/overview) e confirme que `claude --version` funciona.

No Linux ou no macOS, execute isto em um terminal:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
```

O script baixa a versão para o seu sistema, confere o checksum SHA-256 e coloca o `ccam` em `~/.local/bin`. É nessa pasta que o ccam também cria os atalhos que você escolher mais tarde, como `ccwork`. Se ela não estiver no seu `PATH`, o script mostra a linha que você deve adicionar ao `~/.bashrc` ou ao `~/.zshrc`.

No Windows, execute isto no PowerShell:

```powershell
irm https://ccam.dev/install.ps1 | iex
```

O script baixa o `ccam_windows_<arch>.zip`, confere o checksum SHA-256 e coloca o `ccam.exe` em `%USERPROFILE%\.local\bin`, a mesma pasta em que o instalador do Claude Code coloca o `claude.exe`. Se essa pasta ainda não estiver no `PATH` do seu usuário, o script a adiciona sem mexer em entradas já existentes, como `%USERPROFILE%\bin`. Depois, abra um novo terminal.

## Sistemas compatíveis

- Linux em x86-64 e ARM64: Ubuntu, Debian, Fedora, Arch, Alpine e outras distribuições. O binário é estático e não tem dependências.
- macOS em Apple silicon e Intel.
- Windows 10 e 11 em x86-64 e ARM64, no PowerShell, no Windows Terminal ou no Git Bash:
  - Pastas compartilhadas funcionam sem o Modo de Desenvolvedor.
  - Arquivos compartilhados (`settings.json`, `CLAUDE.md`, `history.jsonl`) exigem o Modo de Desenvolvedor (Configurações > Sistema > Para desenvolvedores), porque o Windows só permite criar links para arquivos nesse modo ou como administrador; consulte [compartilhamento no Windows](/features/share#on-windows).
  - Sem o Modo de Desenvolvedor, o primeiro `ccam add` cria o grupo `default` apenas com os servidores MCP e as extensões e explica como adicionar o resto depois que você ativar o Modo de Desenvolvedor.
- No WSL, o ccam funciona como em qualquer outro sistema Linux.

## Outras formas de instalar

**Homebrew.** No macOS e no Linux:

```sh
brew install jhyunwoo/tap/ccam
```

Atalhos como `ccwork` continuam sendo criados em `~/.local/bin`, então essa pasta precisa estar no seu `PATH`. Eles continuam funcionando depois do `brew upgrade`.

**Pacote para Debian e Ubuntu.** Baixe o `ccam_<version>_linux_amd64.deb` na [página de versões](https://github.com/jhyunwoo/ccam/releases) e instale-o:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

O pacote instala o `/usr/bin/ccam`.

**A partir do código-fonte.** Com Go 1.26 ou mais recente:

```sh
go install github.com/jhyunwoo/ccam/cmd/ccam@latest
```

Se você instalar uma tag de versão (`@latest` ou `@vX.Y.Z`), o ccam informa essa versão, e tanto o `ccam update` quanto a oferta de atualização do painel funcionam. Um build de `@main`, ou de um checkout local com commits posteriores a uma tag, informa `dev`, e o `ccam update` o recusa, a menos que você passe `--version`.

**Uma versão específica.** Defina `CCAM_VERSION`:

```sh
curl -fsSL https://ccam.dev/install.sh | CCAM_VERSION=v0.1.0 sh
```

```powershell
$env:CCAM_VERSION = 'v0.1.0'; irm https://ccam.dev/install.ps1 | iex
```

## Preenchimento automático no shell

```sh
ccam completion bash > ~/.local/share/bash-completion/completions/ccam
ccam completion zsh > "${fpath[1]}/_ccam"
ccam completion fish > ~/.config/fish/completions/ccam.fish
```

```powershell
ccam completion powershell >> $PROFILE
```

O preenchimento automático cobre todos os comandos e opções do `ccam`, inclusive os nomes das contas.

## Plugin do Claude Code

Instale o plugin do ccam para aproveitar o ccam ao máximo: dependem dele a notificação e o registro de limite quando um limite de uso é atingido, o `/ccam:switch`, a [troca automática de conta](/features/auto-switch) e o uso do [`ccam agent`](/features/agent) pelo Claude. O plugin também ensina o próprio Claude Code a usar o ccam: verificar qual conta tem espaço, iniciar workers `claude -p` em paralelo em contas diferentes com `ccam pick` e explicar com `ccam ext` por que falta uma skill ou um servidor MCP. Instale-o dentro do Claude Code:

```text
/plugin install ccam --marketplace jhyunwoo/ccam
```

Ele adiciona:

- uma skill que sugere comandos que fazem login ou movem arquivos, mas nunca os executa;
- os comandos `/ccam:usage`, `/ccam:ext` e `/ccam:switch`;
- a skill `/ccam:agent-driven-development`, que executa as tarefas de um plano e as revisões delas pelo [`ccam agent`](/features/agent#running-a-whole-plan-on-other-accounts), de modo que o uso do plano cai nas suas outras contas (se você já tem o plugin, [atualize-o](/docs/skills#3-update-or-remove));
- dois hooks ([detalhes](/features/next#inside-claude-code)). Um mostra uma notificação no terminal quando uma sessão para em um limite de uso; no Linux e no macOS, com o [`auto_switch`](/features/auto-switch) ativado, o ccam em seguida move a sessão para outra conta com espaço. O outro permite que o `/ccam:switch [account]` passe a conversa para outra conta.

Os hooks executam o `ccam`, então ele precisa estar no `PATH` que o Claude Code enxerga. Basta instalar o plugin uma vez: todas as contas que compartilham as extensões e o `settings.json` por meio de um grupo, como faz o grupo `default`, carregam o plugin. O `ccam ext` mostra quais contas o carregam.

[Skills e plugins](/docs/skills) explica cada skill e cada comando: o que ele faz, quando usar e o que dizer ao Claude.

## Painel de agentes

O plugin `ccam-agents` adiciona, ao lado da conversa, um painel que mostra quem está trabalhando para esta sessão, como uma única árvore na ordem em que as execuções começaram. A primeira linha é a sessão principal, com a conta dela quando uma execução do [`ccam agent`](/features/agent#watching-agents) a indica e `working` ou `idle`, e com a contagem das execuções por estado. Abaixo dela estão as execuções do `ccam agent` que esta sessão iniciou e os próprios subagentes do Claude Code (a ferramenta Agent), cada um com o estado (um spinner enquanto roda e depois `✓` concluído, `✗` com falha, `■` interrompido), a conta, no caso de um agente do ccam, há quanto tempo está rodando e a tarefa. Uma execução que continua depois de outra, em outra conta ao atingir um limite de uso ou por meio de `--resume`, fica pendurada sob a execução que ela segue. A execução que continuou em um limite mostra `↪`, e a continuação dela tem o título `after limit` com a nova conta; uma retomada é marcada com `↻`. Em um painel largo, cada linha também tem uma barra de tempo em um eixo compartilhado. Quando há mais execuções concluídas do que linhas, as mais antigas são recolhidas em `… <n> earlier finished`. A linha de status mostra `ccam: <n> agent(s) running` enquanto houver alguma execução de qualquer um dos dois tipos. Instale-o dentro do Claude Code:

```text
/plugin install ccam-agents --marketplace jhyunwoo/ccam
```

Ele exige uma versão do Claude Code que execute mods (testado com a 2.1.336) e o `ccam` no `PATH`; com um ccam mais antigo, o painel mostra `This needs a newer ccam: run ccam update.`, e sem o `ccam` no `PATH` mostra `ccam was not found on the PATH.` O painel abre sozinho uma única vez, na primeira execução de qualquer um dos dois tipos desta sessão, e somente quando o terminal tem pelo menos 144 colunas de largura. O `/ccam-agents` abre o painel em qualquer largura. Ele mostra só as execuções desta sessão: os agentes de uma sessão que passou para outro processo, como fazem o [`auto_switch`](/features/auto-switch) e o relay, não aparecem, e os teammates e os agentes de workflow também não. A linha de um subagente do Claude Code dura enquanto durar o processo do Claude Code, então o `/clear` a mantém, e ela some quando o Claude Code é reiniciado.

## Verificar a instalação

```sh
ccam version
ccam doctor
```

O `ccam doctor` verifica se o Claude Code é encontrado e se todas as pastas de conta, links e logins estão em ordem. Depois, siga para a [configuração inicial](/docs/quick-start).

## Atualizar

```sh
ccam update --check
ccam update
```

O `ccam update --check` só informa se existe uma versão mais recente. O `ccam update` baixa a versão para o seu sistema, compara o checksum SHA-256 com o `checksums.txt` da versão e então substitui o arquivo `ccam` de uma só vez. Se o checksum não bater, nada muda. Atalhos como `ccwork` são links para o ccam, então passam a executar a nova versão na hora.

```console
$ ccam update --check
ccam 0.3.0 is available (you have 0.2.0). Run `ccam update`.
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.3.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.2.0 → 0.3.0 (/home/me/.local/bin/ccam)
$ ccam update
ccam 0.3.0 is up to date.
```

O painel (`ccam` sem argumentos, em um terminal) também procura uma versão nova toda vez que abre e, quando encontra uma, oferece a atualização: pressione `U` e confirme. Nenhum outro comando procura atualizações, e o ccam nunca se atualiza sem perguntar. Para instalar uma versão específica, inclusive uma mais antiga, passe `--version`. O `ccam --dry-run update` mostra o que seria baixado e substituído, sem alterar nada.

```sh
ccam update --version v0.2.0
ccam --dry-run update
```

Executar o script de instalação de novo também atualiza a cópia em `~/.local/bin`. Se você compilou o ccam com `go install` a partir de uma tag de versão, pode executar o `ccam update` ou repetir o mesmo comando `go install`.

**Windows.** O `ccam update` baixa o `.zip` para Windows. No Windows, não é possível substituir um programa em execução, então o binário antigo é renomeado para `ccam.exe.old`, que a próxima atualização exclui; enquanto uma sessão ainda estiver rodando a partir de um `ccam.exe.old` anterior, o nome usado é `ccam.exe.old-<time>`. Os atalhos que são hard links são renovados logo em seguida. Executar o `install.ps1` de novo funciona do mesmo jeito, mesmo com uma sessão do Claude Code ainda rodando a partir do binário antigo, e mostra `OK 2 shortcuts now run the new ccam` quando renova atalhos que são hard links.

**Homebrew.** O `ccam update` deixa por conta do Homebrew um ccam instalado por ele. Atualize-o com:

```sh
brew upgrade ccam
```

**Pacote para Debian e Ubuntu.** O `ccam update` não substitui um `/usr/bin/ccam` instalado pelo apt e, em vez disso, mostra estes passos. Baixe o novo `ccam_<version>_linux_amd64.deb` na [página de versões](https://github.com/jhyunwoo/ccam/releases) e instale-o por cima do antigo:

```sh
sudo apt install ./ccam_*_linux_amd64.deb
```

## Desinstalar

O `ccam uninstall` remove o ccam e tudo o que ele criou. Antes, ele lista o que vai ser removido e pede confirmação:

```sh
ccam --dry-run uninstall
ccam uninstall
```

O `ccam --dry-run uninstall` só mostra essa lista e não remove nada. Sem essa opção, o `ccam uninstall` faz o seguinte:

- Cada conta é removida como faria o `ccam remove`. Uma conta que fica nas pastas do ccam é desconectada primeiro e excluída junto com a pasta, inclusive o histórico de conversas e as configurações.
- Uma pasta `~/.claude` que você [importou](/docs/commands) continua onde está, para o `claude` simples. Se ela estiver em um grupo, recebe de volta uma cópia de tudo o que compartilhava. A linha de status do ccam no `settings.json` dessa pasta dá lugar à linha de status que o ccam encapsulava, se havia uma. Se a pasta tiver o plugin do ccam, o ccam mostra o comando `/plugin uninstall` para você executar no Claude Code.
- Os atalhos, `~/.config/ccam`, `~/.local/share/ccam` (com a lixeira do ccam) e `~/.local/state/ccam` são excluídos e, por último, o próprio comando `ccam`.

O ccam se recusa a desinstalar enquanto alguma conta estiver em execução; antes, encerre as sessões do Claude Code dessa conta. Um `/usr/bin/ccam` instalado pelo apt continua lá; remova-o depois com `sudo apt remove ccam`. Um ccam instalado pelo Homebrew também continua lá: `brew uninstall ccam`. No Windows, um programa em execução não consegue excluir a si mesmo, então o `ccam uninstall` termina mostrando o comando `Remove-Item` para o `ccam.exe`.
