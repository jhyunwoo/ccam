---
title: "Atualizar o ccam"
description: "O ccam update troca o ccam pela versão mais recente do GitHub depois de conferir o SHA-256; --check só informa, e --version instala a tag indicada."
updated: 2026-11-29
order: 18
translation: machine
sourceHash: "528c176166d9"
---

O `ccam update` baixa uma versão do ccam do GitHub, confere o download com o `checksums.txt` da versão e substitui o binário em execução com uma única renomeação. Use-o se você instalou o ccam com o script de instalação ou a partir de um arquivo compactado. O [painel](/features/dashboard) também consulta o GitHub em busca da versão mais recente sempre que abre e a oferece na tecla `U`, que executa os mesmos passos depois de pedir confirmação. Os outros comandos nunca acessam o GitHub, então funcionam do mesmo jeito sem internet.

## Uso

### Instalar a versão mais recente

```sh
ccam update
```

O `ccam update` pergunta ao GitHub qual é a versão mais recente, baixa essa versão, confere o download e substitui o ccam:

```console
$ ccam update
→ downloading https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
✓ Updated ccam 0.4.0 → 0.5.0 (/home/you/.local/bin/ccam)
```

Se não houver uma versão mais nova, o ccam imprime `ccam 0.4.0 is up to date.` e não altera nada.

### Verificar se há uma versão mais nova

```sh
ccam update --check
```

O `--check` só informa se existe uma versão mais nova e não baixa nada:

```console
$ ccam update --check
ccam 0.5.0 is available (you have 0.4.0). Run `ccam update`.
```

### Instalar uma versão específica

```sh
ccam update --version v0.3.0
```

O `--version` instala a versão que você indicar, seja ela mais nova ou mais antiga que a sua; é também assim que você volta para uma versão anterior. A tag precisa ter o formato `vMAJOR.MINOR.PATCH`, com um sufixo opcional de pré-lançamento ou de build, e o `v` inicial pode ser omitido. Qualquer outro formato falha, por exemplo com `--version takes a release tag such as v0.3.0, not "1.2"`. Se a tag indicar a versão que você já tem, o ccam imprime `ccam 0.4.0 is already installed.` Não é possível usar `--check` e `--version` juntos.

### Simular uma atualização

```sh
ccam --dry-run update
```

Com `--dry-run`, o ccam consulta a tag mais recente (a menos que o `--version` indique uma) e faz as mesmas verificações no binário. Depois, imprime o que baixaria, verificaria e substituiria, sem baixar nada:

```console
$ ccam --dry-run update
Would update ccam 0.4.0 → 0.5.0:
  download  https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/ccam_linux_amd64.tar.gz
  verify    with https://github.com/jhyunwoo/ccam/releases/download/v0.5.0/checksums.txt
  replace   /home/you/.local/bin/ccam
```

## Como funciona

O ccam confere o download antes de mexer no binário instalado e substitui o binário com uma única renomeação. Nada desse código roda quando você inicia o Claude Code.

1. O ccam localiza o binário em execução e resolve os links simbólicos até chegar ao caminho real. É esse caminho real que vai ser substituído.
2. Sem `--version`, o ccam solicita `<releases>/latest` sem seguir o redirecionamento e lê a tag no cabeçalho `Location` (`…/tag/v0.5.0`). Como isso usa a página de versões, e não a API do GitHub, o limite de 60 solicitações por hora da API não se aplica. A consulta tem um tempo limite de 10 segundos.
3. O ccam confere a tag com um padrão estrito. A tag vai parar em URLs de download e em um comando de shell impresso na tela, por isso nada com `/`, `%`, espaços ou caracteres especiais do shell passa. Depois, o ccam compara a tag com a versão em execução; um pré-lançamento fica antes da versão final correspondente.
4. O ccam decide se pode mesmo substituir o binário (veja abaixo).
5. O ccam baixa `ccam_<os>_<arch>.tar.gz` (no Windows, `ccam_windows_<arch>.zip`) e `checksums.txt` ao mesmo tempo, com um prazo de 2 minutos para os dois. Cada download tem um limite de 256 MB.
6. O SHA-256 do arquivo compactado precisa bater com a linha dele no `checksums.txt` antes de qualquer outra coisa. Se a linha não existir ou o checksum for diferente, a atualização para com `nothing was changed`.
7. O ccam lê o arquivo compactado e pega o primeiro arquivo comum chamado `ccam` (`ccam.exe`, no zip do Windows). Diretórios, links e outras entradas são ignorados, e o binário também tem um limite de 256 MB.
8. O ccam grava o novo binário em um arquivo temporário `.ccam.tmp*` ao lado do binário atual, com os bits de permissão do arquivo antigo, força a gravação em disco e o renomeia por cima do antigo.

A variável de ambiente `CCAM_RELEASES_URL` substitui `https://github.com/jhyunwoo/ccam/releases`, para usar um espelho ou para testes. O endereço precisa seguir a mesma estrutura: `<url>/latest` redireciona para `<url>/tag/<tag>`, e os arquivos da versão ficam em `<url>/download/<tag>/<asset>`.

O processo inteiro, da consulta da tag até a renomeação:

<!-- motion:update-pipeline -->

O arquivo compactado e o `checksums.txt` são baixados em paralelo, e nada é gravado até o checksum bater. A renomeação é atômica, então uma falha ou um disco cheio deixa o binário antigo ou o novo, nunca metade de um. Comandos de atalho como `~/.local/bin/ccwork` são links simbólicos para o binário do ccam, então passam a executar a nova versão sem nenhuma alteração.

No Windows, o arquivo de um programa em execução não pode ser substituído nem excluído, só renomeado. O ccam grava o novo binário em `ccam.exe.new`, renomeia o `ccam.exe` em execução para `ccam.exe.old` e renomeia o arquivo novo para `ccam.exe`. Se o último passo falhar, o binário antigo volta ao nome original. A próxima atualização exclui os arquivos `ccam.exe.old` que conseguir; se uma sessão ainda estiver rodando a partir de um `ccam.exe.old` anterior, o binário em execução passa a se chamar `ccam.exe.old-<time>`. Os atalhos que são hard links, e não links simbólicos ([Comandos de atalho](/features/shortcuts)), são renovados logo em seguida e também passam a executar a nova versão. Isso vale para hard links de qualquer versão mais antiga do ccam que o próprio ccam criou, e não só do binário que acabou de ser substituído.

### Instalações gerenciadas por pacote

Uma cópia do ccam instalada pelo `.deb` pertence ao apt, e substituí-la sem o apt saber deixaria o banco de dados de pacotes fora de sincronia com o arquivo. Antes de baixar, o ccam verifica quem é o dono do binário:

<!-- motion:update-managed -->

1. Um binário em `/usr/bin`, `/bin`, `/usr/sbin` ou `/sbin` é considerado gerenciado por pacote.
2. Em qualquer outro lugar, se o `dpkg` estiver instalado e o `dpkg -S <path>` der certo, o binário também é considerado gerenciado por pacote.
3. Caso contrário, o ccam cria e remove um arquivo temporário `.ccam-update-*` ao lado do binário para confirmar que consegue gravar ali.

Se o binário for gerenciado por pacote, o ccam para e imprime os passos do apt:

```console
$ ccam update
ccam: /usr/bin/ccam was installed by a package, so `ccam update` leaves it alone.
To update the .deb, download ccam_0.5.0_linux_amd64.deb from https://github.com/jhyunwoo/ccam/releases/tag/v0.5.0 and run:
  sudo apt install ./ccam_0.5.0_linux_amd64.deb
Or install a copy in ~/.local/bin with the install script:
  curl -fsSL https://ccam.dev/install.sh | sh
```

Em sistemas que não são Linux, só aparece a linha do script de instalação: no Windows, `irm https://ccam.dev/install.ps1 | iex`. Quando não é possível gravar na pasta, o ccam sugere executar de novo o script de instalação, que instala o ccam em `~/.local/bin`.

## Segurança e casos especiais

- Um build de desenvolvimento informa a versão `dev` e não tem uma versão publicada para comparar, então o `ccam update` e o `ccam update --check` o recusam. O `ccam update --version vX.Y.Z` instala uma versão por cima dele. Para builds feitos com `go install`, consulte [Instalar o ccam](/docs/install#other-ways-to-install).
- Um download que falha, a falta de um arquivo para a sua plataforma ou um checksum que não bate deixam o binário instalado como estava.
- Uma versão que não existe falha com `there is no release <tag>`. Quando o GitHub recusa com HTTP 403 ou 429, o ccam avisa que provavelmente é um limite de taxa e pede que você tente de novo mais tarde.
- O `--check` só lê. Ele não verifica se o binário é gerenciado por pacote nem se é possível gravar nele.
- O `--version` com uma tag mais antiga é a forma de voltar a uma versão anterior.

## Relacionados

- [Instalar o ccam](/docs/install)
- [Referência de comandos](/docs/commands)
- [Perguntas frequentes](/docs/faq)
