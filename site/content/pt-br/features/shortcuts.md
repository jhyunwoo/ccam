---
title: "Comandos de atalho"
description: "Dê a uma conta um comando próprio, como ccwork, com ccam shortcut, e recrie os links em ~/.local/bin com ccam shims install."
updated: 2026-11-29
order: 8
translation: machine
sourceHash: "c0028a6ba8c7"
---

Um atalho é um comando, com o nome que você escolher, que inicia o Claude Code como uma conta: `ccwork --resume` faz o mesmo que `ccam work --resume`. Ele é um link para o ccam em `~/.local/bin`, então funciona no bash, no zsh, em scripts e em qualquer outra coisa que execute programas do `PATH`. Os atalhos são opcionais; crie um para as contas que você inicia com frequência.

## Uso

### Criar um atalho

```sh
ccam shortcut work ccwork
ccam shortcut 2 ccside
ccam add side --shortcut ccside
```

O `ccam shortcut work ccwork` cria o comando `ccwork`, que inicia o Claude Code como `work`; o `ccam shortcut 2 ccside` faz o mesmo para a conta de número 2. Ao adicionar uma conta, o `--shortcut` cria o atalho dela no mesmo passo:

```console
$ ccam shortcut work ccwork
✓ shortcut for work: ccwork
```

Cada conta tem no máximo um atalho, guardado como `shortcut` em `~/.config/ccam/config.toml`. O assistente do `ccam add` pergunta `Create a shortcut command for <name>? [y/N]` e depois `Shortcut name [cc<name>]:`. Fora do assistente, o `ccam add` só cria um atalho com `--shortcut`. O `ccam list` mostra o atalho de cada conta, ou `-`.

Regras para o nome, verificadas nesta ordem:

- ter de 1 a 64 caracteres entre `a-z`, `0-9`, `.`, `-` e `_`, começando com uma letra ou um dígito;
- não ser `ccam`, `claude` nem um comando do ccam, como `run` ou `usage`;
- não ser o atalho de outra conta;
- não ser um arquivo que já existe em `~/.local/bin`, a menos que seja um link criado pelo ccam (como o atalho desta mesma conta);
- não ser o nome de outro executável no seu `PATH`.

O `config.toml` passa pelas mesmas regras quando é carregado. Se você editar um atalho à mão e ele ficar fora do padrão, for `claude` ou `ccam` ou estiver em uso por duas contas, todos os comandos falham com uma mensagem que indica a conta, até você corrigir o problema.

Com `--dry-run`, o `ccam shortcut` verifica o nome e imprime `Would set the shortcut of work to ccwork.` sem salvar nada nem criar links.

### Ver, renomear e remover um atalho

```sh
ccam shortcut work
ccam shortcut work ccw
ccam shortcut work --remove
```

Sem um comando, o `ccam shortcut work` mostra o atalho da conta. Informar um novo comando renomeia o atalho: o ccam exclui o link antigo e cria o novo. O `--remove` exclui o atalho e o link dele. Com `--dry-run`, a remoção imprime `Would remove ccwork, the shortcut of work.` e não altera nada.

```console
$ ccam shortcut work ccw
✓ shortcut for work: ccw (was ccwork)
$ ccam shortcut work --remove
✓ ccw removed; work has no shortcut now
$ ccam shortcut work
work: none (add one with `ccam shortcut work ccwork`)
```

Informar um comando junto com `--remove` gera o erro `give a command or --remove, not both`. Definir o nome que a conta já tem imprime `work: ccwork (unchanged)` e recria o link, se ele estiver faltando.

### Usar um atalho

```sh
ccwork -p "summarise" --output-format json
```

Um atalho repassa todos os argumentos ao Claude Code, do mesmo jeito que o `ccam <name>` faz com o que vem depois do nome. Isso inclui `--dry-run` e `--help`: para simular uma inicialização, use `ccam --dry-run work`.

### Recriar os links

```sh
ccam shims install
```

O `ccam shims install` cria todos os links de atalho que faltam e aponta os desatualizados para o binário do ccam com que você executa o comando, por exemplo depois de mover o ccam. Um arquivo no caminho de um atalho não impede os outros. O comando não aceita argumentos e recusa `--dry-run` com `` ccam: --dry-run is not supported by `ccam shims install`; nothing was changed ``.

## Como funciona

Antes de salvar o nome de um atalho, o ccam o compara com a pasta bin e com todas as outras pastas do `PATH`:

<!-- motion:shortcuts-check -->

O nome passa pelas verificações em ordem. Ao lado de cada uma aparece um nome que ela recusa: `Work` não segue o padrão, `run` é um comando do ccam, `ccside` pertence a outra conta, `ccfile` é um arquivo que já existe em `~/.local/bin` e `git` esconderia o `/usr/bin/git`. Só um nome que passa por todas as verificações é salvo e ganha um link.

1. O ccam compara o nome com `^[a-z0-9][a-z0-9._-]{0,63}$` e, depois, com os nomes dos comandos do próprio ccam e com os atalhos das outras contas. Ele verifica `~/.local/bin/<name>` e, em todas as outras pastas do `PATH`, recusa um arquivo executável com esse nome que não seja um link para o ccam.
2. Salva o `config.toml` por meio de um arquivo temporário, `fsync` e `rename`.
3. Exclui o link do atalho antigo, mas só se ele for um link para o ccam.
4. Percorre todos os atalhos configurados, em ordem de nome, e cria cada link que falta: um link simbólico para o caminho real do binário do ccam. Um arquivo no caminho de um atalho não impede os outros; o erro indica cada um.

O ccam registra cada link que cria, e o binário que cada link executa, em `~/.local/state/ccam/shortcuts.json`. Um link é considerado do ccam quando aponta para o caminho do ccam ou quando o link e o caminho do ccam levam ao mesmo arquivo. Um link registrado cujo binário foi movido ou substituído desde então (o binário do ccam foi para outra pasta, uma reinstalação) está desatualizado, e o ccam o aponta para este binário do ccam. Um link registrado para outra cópia instalada do ccam fica como está. Toda remoção e toda verificação antes de sobrescrever passam por esses testes, então o ccam não mexe em arquivos que não criou, como a sua própria cópia do ccam ou um link que você mesmo fez.

Quando você executa um atalho, o nome que você digitou é tudo de que o ccam precisa:

<!-- motion:shortcuts-link -->

O shell encontra `ccwork` no `PATH`, o kernel segue o link e inicia o binário do ccam, e o nome com que ele foi iniciado (`argv[0]`) continua sendo `ccwork`. Quando é iniciado com qualquer nome diferente de `ccam`, o ccam carrega o `config.toml` uma vez e procura a conta cujo `shortcut` é esse nome. Depois, segue os mesmos passos do [`ccam <name>`](/features/launch), com a configuração já carregada, e repassa os seus argumentos ao `claude` sem alterações.

Por que um link simbólico, e não um alias de shell ou um script wrapper? Um link simbólico funciona em qualquer shell e em scripts, evita iniciar um shell a mais, o que custaria cerca de 1 a 2 ms, e a inicialização continua lendo um só arquivo. O `scripts/perf-check.sh` mede um atalho com o `hyperfine` e cobra dele o mesmo limite de 10 ms (p95) do `ccam <name>`.

### No Windows

Um atalho é o `ccwork.exe` em `%USERPROFILE%\.local\bin`, e o ccam descarta o `.exe` (sem diferenciar maiúsculas de minúsculas) antes da busca, então `ccwork`, `ccwork.exe` e `CCWORK.EXE` iniciam a mesma conta, `work`. Primeiro, o ccam cria um link simbólico, que o Windows permite no Modo de Desenvolvedor ou para um administrador. Sem essa permissão, ele cria um hard link: um segundo nome para o mesmo arquivo `ccam.exe`, que não exige nenhum privilégio. Um hard link é considerado do ccam quando é o mesmo arquivo que o `ccam.exe`.

Um hard link sempre executa o arquivo a partir do qual foi criado, então, quando o `ccam update` coloca um arquivo novo no lugar do `ccam.exe`, ele renova todos os atalhos que são hard links e imprime `✓ shortcut ccwork renewed`. Executar o `install.ps1` de novo faz o mesmo por meio do `ccam shims install` (`OK 2 shortcuts now run the new ccam`), e o `ccam shims install` e o `ccam doctor --fix` também fazem isso com qualquer atalho que seja uma cópia de uma versão mais antiga do ccam. A verificação do nome procura `<name>` com cada extensão de `PATHEXT` (`.exe`, `.cmd` etc.) nas outras pastas do `PATH`.

Digite o atalho em um shell (PowerShell, cmd.exe, Git Bash). Um link simbólico aberto pelo Explorador de Arquivos, pela caixa de diálogo Executar ou pelo `Start-Process` inicia como o `ccam` simples, que abre o painel em vez da conta.

## Segurança e casos especiais

- **Um link que nenhuma conta usa.** Se um link para o ccam em `~/.local/bin` tem um nome que nenhuma conta usa, por exemplo depois que você editou `shortcut` no `config.toml` à mão, o ccam não recorre à conta padrão. Ele para com `` ccam: ccold is not the shortcut of any account (see `ccam list`, `ccam shortcut`) ``. Defina o nome de novo com `ccam shortcut` ou exclua o link.
- **Arquivos existentes.** O ccam nunca substitui um arquivo que não criou. O `ccam shims install` informa `<path> already exists and is not a ccam link, so it was left alone` e cria os outros links mesmo assim. Nesse caso, o `ccam add` e o `ccam import` imprimem `shortcut: ccwork (not created; see above)`.
- **Um binário do ccam movido.** Se você mover o binário do ccam, os links que o ccam criou passam a apontar para um caminho que não existe mais. O `ccam shims install` (ou o `ccam doctor --fix`) os aponta para o binário do ccam com que você executa o comando.
- **Renomear e remover.** O `ccam rename` mantém o nome do atalho, e o link continua funcionando, porque aponta para o ccam, que procura o nome no `config.toml`. O `ccam remove` exclui o link da conta. O `ccam shortcut <account> <new>` exclui o link antigo antes de criar o novo.
- **PATH.** Quando o ccam cria um link e `~/.local/bin` não está no seu `PATH`, ele imprime `Note: /home/me/.local/bin is not in PATH. Add it to ~/.bashrc or ~/.zshrc:`, seguido da linha `export PATH=...` que você deve adicionar. No Windows, em vez disso, ele imprime a linha do PowerShell que adiciona a pasta ao `PATH` do seu usuário.
- **Verificar depois.** O `ccam doctor` informa `missing shortcuts in /home/me/.local/bin: ccwork` e os atalhos que executam uma versão mais antiga do ccam, e avisa quando a pasta não está no `PATH`. O `ccam doctor --fix` cria os links que faltam e renova os desatualizados, e só diz `→ fixed` para os que criou. Um atalho que executa outro ccam ainda instalado funciona, então o `ccam doctor` o lista só como informação; o `ccam doctor --fix` o aponta para o binário do ccam com que você executa o comando, e o `ccam add` e o `ccam import` o mostram como ``shortcut: ccwork (runs another ccam, <path>; `ccam doctor --fix` points it at this one)``.

## Relacionados

- [Trocar de conta](/features/launch)
- [Adicionar contas](/features/accounts)
- [Referência de comandos](/docs/commands#shortcuts)
- [Instalar o ccam](/docs/install)
