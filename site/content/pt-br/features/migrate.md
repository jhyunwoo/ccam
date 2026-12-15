---
title: "Copiar uma configuração existente"
description: "Copie as configurações, o CLAUDE.md, as extensões e os servidores MCP de um ~/.claude existente para um grupo do ccam com o ccam migrate."
updated: 2026-12-15
order: 12
translation: machine
sourceHash: "0f97e5a6c58b"
---

Se você já usava o Claude Code antes do ccam, a sua configuração está em `~/.claude` e em `~/.claude.json`. O `ccam migrate` copia essa configuração para um grupo de compartilhamento, e assim todas as contas que compartilham esses itens pelo grupo começam com a configuração que você já tem. A pasta de origem é só lida, e o `claude` simples continua funcionando como antes. Execute o comando uma vez, depois do seu primeiro `ccam add`; quando o `~/.claude.json` tem servidores MCP, o primeiro `ccam add` cita esses servidores na dica que mostra.

Depois disso, o [painel](/features/dashboard#copying-what-claude-gained) vigia o `~/.claude` sozinho: quando uma ferramenta instala ali uma skill, um plugin ou um servidor MCP, ele oferece copiar as novidades para todas as contas. O `ccam migrate` continua sendo o jeito de copiar manualmente, item por item ou para um grupo que você escolhe.

## Uso

### Copiar com a lista de seleção

```sh
ccam migrate
```

O `ccam migrate` copia de `~/.claude` para o grupo `default`. Em um terminal, sem opções de item e sem `--yes`, o ccam mostra primeiro uma lista de seleção:

```console
 Copy into group default

 From /home/me/.claude
 Choose what to copy (Space to toggle)
 ❯ [✔] MCP servers
   [✔] settings.json
   [✔] global CLAUDE.md
   [✔] skills, agents, commands, plugins
   [ ] conversation history

 space to toggle · enter to show the plan · esc to cancel
```

Espaço (ou `x`) marca ou desmarca o item sob o cursor, as setas ou `j`/`k` movem o cursor, Enter mostra o plano, e Esc, `q` ou Ctrl+C imprimem `Cancelled.`. Os itens para os quais a origem não tem nada aparecem como `not found`. Se você desmarcar tudo, o ccam imprime `Nothing selected.` e para.

Depois, o ccam imprime o plano e pergunta antes de copiar:

```console
$ ccam migrate --yes
Copy from /home/me/.claude into group default (/home/me/.local/share/ccam/groups/default):
  mcp         ~/.claude.json  new: fs, linear
              sign-ins        not copied (a sign-in works for one account only); sign in with /mcp: linear in personal, work
  settings    settings.json   new: 61 B
              not found, skipped: keybindings.json
  memory      CLAUDE.md       new: 11 B
  extensions  agents/         add 1 file the group lacks (6 B)
              skills/         add 1 file the group lacks (13 B)
              not found, skipped: commands/, plugins/, output-styles/, rules/
  Conversation history (projects/, history.jsonl) is not included; add --history to copy it.
✓ Copied into group default: 2 MCP servers, settings.json, CLAUDE.md, agents/, skills/
MCP sign-ins are not copied (a sign-in works for one account only). Sign in with /mcp to linear in personal, work.
Group default: personal, work
```

Um grupo só afeta as contas que fazem parte dele, e só nos itens que ele compartilha; por isso o resumo lista as contas do grupo. Quando o grupo não compartilha um dos itens copiados, ou quando algumas contas não estão nele, o ccam imprime os comandos `ccam group set <group> --add <items>` e `ccam group join <group> <accounts>`, que resolvem isso.

### Ver o plano antes

```sh
ccam --dry-run migrate
```

O `--dry-run` imprime o plano e para antes de qualquer pergunta ou cópia. A lista de seleção continua aparecendo, para que você possa conferir o resultado de uma seleção.

### Escolher os itens sem a lista de seleção

```sh
ccam migrate --settings --mcp
ccam migrate --history --yes
```

As opções de item copiam só os itens que você informar, e o ccam não mostra a lista de seleção:

- `--settings`: `settings.json`;
- `--memory`: o `CLAUDE.md` global;
- `--extensions`: `agents/`, `commands/`, `skills/`, `plugins/`, `output-styles/` e `rules/`;
- `--mcp`: os servidores MCP de usuário (`mcpServers` no `.claude.json`);
- `--history`: o histórico de conversas (`projects/` e `history.jsonl`).

`-y` ou `--yes` copia sem perguntar e, em caso de conflito, mantém a cópia do grupo. Quando você não informa opções de item e o ccam não mostra a lista de seleção, seja porque não há terminal, seja porque você usou `--yes`, ele copia tudo menos o histórico de conversas. O histórico fica de fora por padrão porque `projects/` pode ser grande.

### Copiar de outra pasta ou para outro grupo

```sh
ccam migrate ~/.claude-work --group work
```

O argumento de pasta indica a pasta do Claude Code de onde copiar; sem ele, o ccam usa `~/.claude`. `-g` ou `--group` indica o grupo de destino; sem essa opção, o destino é o `default`. Os nomes `on`, `off`, `local` e `none` são recusados, por exemplo com `"off" cannot be a group name`.

## Como funciona

O ccam monta um plano completo antes de copiar qualquer coisa: escolhe os itens, lê a origem e o grupo e planeja cada caminho. Nada é gravado até você confirmar.

1. **Encontrar a origem.** O ccam recusa um caminho que não existe, que não é uma pasta ou que não tem nenhuma entrada conhecida do Claude Code. Quando só os servidores MCP vão ser copiados, um `~/.claude` vazio ou inexistente não é problema, desde que o `~/.claude.json` tenha servidores. O ccam localiza o `.claude.json` que pertence à pasta: dentro dela ou, no caso de um `~/.claude` que não tem esse arquivo dentro, o `~/.claude.json` ao lado. É ali que o Claude Code guarda o arquivo quando `CLAUDE_CONFIG_DIR` não está definida.
2. **Associar itens a caminhos.** Todos os caminhos vêm da mesma lista de permissões que os grupos usam. Os servidores MCP são lidos do `.claude.json` com uma busca só por essa chave, sem analisar o arquivo inteiro.
3. **Copiar, nunca mover.** Os arquivos vão para `~/.local/share/ccam/groups/<group>/` por meio de um arquivo temporário, criado ao lado do destino e depois renomeado, então uma cópia interrompida nunca deixa um arquivo pela metade. Os servidores MCP vão para o `mcp.json` do grupo sob o bloqueio dele: um servidor que outro processo do ccam adicionar nesse meio-tempo é mantido, e as cópias feitas para o [Remote Control](/guides/remote-control) são atualizadas em seguida.

Cada item associa um caminho da origem a um caminho do grupo:

<!-- motion:migrate-items -->

As duas linhas do histórico aparecem tracejadas porque só são copiadas com `--history`. O `.credentials.json` e o `.claude.json` estão na lista do ccam de arquivos que nunca são compartilhados e nunca chegam ao grupo: o ccam para com um erro interno se um deles aparecer entre os caminhos, e a varredura das pastas pula os dois pelo nome.

O ccam atribui um estado a cada caminho, e é esse estado que cada linha do plano descreve:

<!-- motion:migrate-states -->

- **Missing** (ausente): o caminho não existe na origem, ou é um arquivo onde se esperava uma pasta. Aparece uma vez por item como `not found, skipped`.
- **Linked** (vinculado): o caminho de origem já aponta para a cópia do grupo, por exemplo quando a origem é a pasta de uma conta do ccam.
- **Same** (igual): o grupo já tem um conteúdo idêntico.
- **New** (novo): o grupo não tem esse caminho, então ele é copiado inteiro.
- **Merge** (mesclar): uma pasta que existe dos dois lados. O ccam só acrescenta os arquivos que faltam no grupo; os arquivos diferentes ficam como estão no grupo, e o plano diz `group copies kept`. Em `plugins/`, os registros `installed_plugins.json` e `known_marketplaces.json` são mesclados, e os caminhos absolutos dos plugins são reescritos para apontar para a pasta do grupo.
- **Conflict** (conflito): um arquivo que existe dos dois lados com conteúdo diferente. Você escolhe arquivo por arquivo entre `keep group` e `use mine`, além de `merge JSON` para arquivos `.json` (uma mesclagem profunda em que o grupo vence quando os valores divergem) ou `merge by line` para o `history.jsonl`. Um servidor MCP com definição diferente também é um conflito, com `keep group` ou `use mine`. A primeira opção da lista é a padrão quando você pressiona Enter; com `--yes`, a cópia do grupo é sempre mantida.

A lista de seleção é do mesmo tipo que o `ccam add` usa; o ccam marca os itens ausentes verificando os caminhos e a lista de servidores MCP.

### Logins de MCP

Os servidores MCP que fazem login com OAuth guardam os tokens no arquivo de login, o `.credentials.json`, em `mcpOAuth`, e não na lista de servidores. O ccam não copia esses tokens. Um login copiado tem o mesmo token de renovação que o original, e o servidor troca esse token na primeira renovação: todos os outros que tinham o token, inclusive o `~/.claude` de origem, ficam desconectados daquele servidor. Por isso, para cada servidor copiado em que a origem tem login, a linha `sign-ins` do plano lista as contas do grupo que precisam fazer login por conta própria com `/mcp`, e o resumo repete essa lista. Uma entrada sem token não é um login e não aparece na lista, assim como uma conta que já tem o próprio login ou um servidor cuja definição o grupo mantém. Nenhum arquivo de login é gravado.

## Segurança e casos especiais

- A origem é só lida. Nenhum arquivo dela é movido, transformado em link ou alterado, e o login da origem nunca é gravado, nem mesmo no macOS, onde ele pode ser lido do Acesso às Chaves.
- Antes de substituir um arquivo do grupo, seja por `use mine`, por uma mesclagem ou por novos servidores MCP em um `mcp.json` que já existe, o ccam salva a cópia do grupo em `<group>/.ccam-backup/<time>/`. O nome da pasta é único em cada execução, então duas execuções no mesmo segundo não sobrescrevem os backups uma da outra. O resumo mostra o caminho.
- Com `--yes`, todo conflito mantém a cópia do grupo, e o ccam explica como escolher: execute o mesmo comando sem `--yes`.
- Se nada for mudar, o ccam imprime `Nothing to copy.`; se todos os conflitos mantiverem a cópia do grupo, imprime `Nothing to copy: the group keeps its own copies.`
- Se uma cópia falhar no meio do caminho, o ccam para com `The source folder was not changed. Group files replaced so far are saved in`, seguido da pasta de backup. Executar o comando de novo copia os arquivos que não foram copiados por completo.
- Quando vários grupos compartilham MCP, os comandos sugeridos pelo `ccam doctor`, pelo `ccam ext` e pelo `ccam mcp list` ficam no formato `ccam migrate --mcp --group <a|b>`.
- Uma origem que não existe termina com `no Claude Code folder at <path>. Give the folder to copy from: ccam migrate <folder>`.

## Relacionados

- [Compartilhamento entre contas](/features/share)
- [Verificar e reparar](/features/doctor)
- [Usar várias contas do Claude Code no mesmo computador](/guides/multiple-claude-code-accounts)
- [CLAUDE_CONFIG_DIR explicado](/guides/claude-config-dir)
