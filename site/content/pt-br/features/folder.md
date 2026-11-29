---
title: "Contas por pasta"
description: "Com o ccam folder, uma pasta e tudo abaixo dela usam uma conta, como work para o código da empresa, quando você inicia o Claude Code sem nome de conta."
updated: 2026-11-29
order: 9
translation: machine
sourceHash: "c3c62f05b28d"
---

O `ccam folder` define a conta de uma pasta, como `work` para o código da sua empresa. Depois de `ccam folder work ~/code/company`, toda inicialização sem nome de conta em `~/code/company` ou nas subpastas dela inicia o Claude Code como `work`. Fora dessa pasta, a conta padrão continua iniciando como antes. Quando você informa uma conta, com `ccam personal` ou com um atalho como `ccpersonal`, é sempre essa conta que inicia.

## Uso

### Definir a conta de uma pasta

```sh
ccam folder work ~/code/company
ccam folder personal
```

O `ccam folder work ~/code/company` faz de `work` a conta de `~/code/company` e de todas as pastas abaixo dela. Informe a conta pelo nome ou pelo número e a pasta como caminho relativo ou absoluto; sem pasta, como na segunda linha, o ccam usa a pasta atual. A pasta é salva com os links simbólicos já resolvidos, e definir a mesma pasta de novo substitui a conta dela. Com `--dry-run`, o ccam imprime a alteração sem salvar nada.

```console
$ ccam folder work ~/code/company
✓ /home/me/code/company → work
  ccam without an account name starts work here and in every folder below.
```

### Ver as pastas

```sh
ccam folder
```

Sem argumentos, o `ccam folder` lista as pastas que têm uma conta e, em seguida, mostra qual conta uma inicialização usaria na pasta atual e por quê:

```console
$ cd ~/code/company/api && ccam folder
/home/me/code/company → work

Here (/home/me/code/company/api): work, set for /home/me/code/company
```

### Remover a conta de uma pasta

```sh
ccam folder --remove ~/code/company
```

O `--remove` exclui a entrada exatamente dessa pasta ou, se você não informar nenhuma, da pasta atual. Em uma subpasta que só herda a conta de uma pasta acima dela, o ccam indica a pasta pai e não remove nada.

### Iniciar o Claude Code na pasta

```sh
cd ~/code/company/api && ccam -p "summarise the open issues"
```

Dentro de `~/code/company`, esse comando roda como `work`. Estas inicializações usam a conta da pasta:

- `ccam -p "…"` e qualquer outra inicialização cujo primeiro argumento seja uma opção do Claude Code
- `ccam run` sem nome e `ccam --dry-run`
- `ccam --fallback -p "…"`, na primeira tentativa
- o painel (`ccam` sozinho), que abre com o cursor na conta da pasta, mesmo quando você chegou à pasta por um link simbólico

## Como funciona

Cada pasta é uma entrada `[[folder]]` no `~/.config/ccam/config.toml`, o arquivo que toda inicialização já lê de qualquer jeito:

```toml
[[folder]]
path = '/home/me/code/company'
account = 'work'
```

1. O `ccam folder` converte a pasta em um caminho absoluto, com os links simbólicos resolvidos, e salva esse caminho. Definir a mesma pasta de novo substitui a conta dela.
2. Uma inicialização sem nome consulta as entradas de pasta. Se não houver nenhuma, ela usa a conta padrão na hora.
3. Caso contrário, compara o diretório de trabalho com cada `path` como texto: vale a própria pasta ou uma pasta abaixo dela, nunca uma pasta que apenas começa com as mesmas letras (`/code/company` não cobre `/code/companyx`). A entrada mais profunda vence, então `~/code` pode ser `personal` enquanto `~/code/company` é `work`.
4. Só quando o diretório de trabalho, do jeito que veio, não corresponde a nenhuma entrada é que o ccam resolve os links simbólicos dele e compara de novo.
5. No Windows e no macOS, a comparação não diferencia maiúsculas de minúsculas, como costumam fazer os sistemas de arquivos dessas plataformas.

Nenhum arquivo além do `config.toml` é lido, então iniciar dentro de uma pasta não acrescenta tempo mensurável (4,0 ms com ou sem entradas, medidos com `hyperfine` em 300 execuções).

## Segurança e casos especiais

- O `ccam rename` leva as entradas de pasta para o novo nome, e o `ccam remove` exclui as entradas da conta removida.
- Uma entrada cuja conta não existe mais interrompe as inicializações sem nome nessa pasta: `<folder> is set to account "<name>", which does not exist. Change it with ccam folder`. O `ccam doctor` aponta essas entradas e também as entradas cuja pasta não existe mais.
- O `ccam next` escolhe por revezamento ou pelo uso e não olha as pastas.

## Relacionados

- [Trocar de conta](/features/launch)
- [Comandos de atalho](/features/shortcuts)
- [Adicionar contas](/features/accounts)
- [Referência de comandos](/docs/commands)
