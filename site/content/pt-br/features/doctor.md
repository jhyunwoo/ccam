---
title: "Verificar e reparar"
description: "Verifique links de compartilhamento, permissões de arquivos, logins e a versão do Claude Code com ccam doctor e repare o que for seguro com ccam doctor --fix."
updated: 2026-11-29
order: 17
translation: machine
sourceHash: "15b1b632c81d"
---

O `ccam doctor` verifica a sua instalação do ccam: o binário do Claude Code, a pasta, o login e os links de compartilhamento de cada conta, os servidores MCP compartilhados, o endpoint de uso e os seus comandos de atalho. O `ccam doctor --fix` repara o que dá para reparar sem perder dados e, antes de substituir um arquivo, move esse arquivo para uma pasta de backup. Execute-o quando o `ccam <name>` parar por causa de um problema nos links de compartilhamento, depois de restaurar arquivos manualmente ou depois de atualizar o Claude Code.

## Uso

### Verificar tudo

```sh
ccam doctor
```

O `ccam doctor` executa todas as verificações sem alterar nada e não aceita argumentos. A primeira linha traz uma marca para cada conta, para você ver onde estão os problemas antes de ler o resto. Abaixo dela, cada conta ganha uma caixa, e os resultados que não pertencem a nenhuma conta (Claude Code, variáveis de ambiente, plugins, servidores MCP, atalhos, regras de pasta, grupos e configurações, `auto_switch`) ficam em uma caixa `General`. O título da caixa mostra a pior marca da conta e quantos problemas ela tem. Cada linha dentro da caixa é uma área verificada, com uma marca: `✔` OK, `ℹ` informação, `⚠` aviso, `✘` erro. As primeiras linhas são sempre `Folder`, `Login` e `Share links`, nessa ordem, e depois vêm as demais. Uma pasta sem nenhum problema mostra `✔ Folder  OK`.

```console
$ ccam doctor
 ⚠ General   ✘ personal   ⚠ work

 ╭─ ⚠ General · 1 problem ───────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp              │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✘ personal · 3 problems ─────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700)                │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600)     │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link             │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯

`ccam doctor --fix` repairs what it can.
```

Em um terminal, as caixas se ajustam à largura da janela, as mensagens longas quebram de linha e o ccam usa as cores do próprio terminal (`NO_COLOR` as desativa). Uma caixa nunca fica mais estreita que 29 colunas, para que nenhuma palavra seja cortada em um terminal estreito. Quando a saída vai para um pipe ou um arquivo, ela sai sem cores e nenhuma mensagem é quebrada ou cortada, então `ccam doctor | grep settings.json` encontra a linha inteira; nesse caso, todas as caixas ficam com a largura da linha mais longa. A aba Health do painel mostra as mesmas caixas.

O código de saída é `1` quando sobra pelo menos um resultado `✘` sem reparo, e `0` nos outros casos. Avisos e informações nunca fazem a execução falhar. Quando a execução falha sem `--fix`, o ccam termina com uma linha em branco e `` `ccam doctor --fix` repairs what it can. ``. Uma configuração que não pode ser carregada também termina com `1` e um erro `ccam:`.

### Reparar o que é seguro reparar

```sh
ccam doctor --fix
```

O `--fix` executa as mesmas verificações e depois repara o que consegue sem perder dados: os arquivos que ele substitui vão antes para uma pasta de backup, e cada reparo está descrito em [Como funciona](#how-it-works). Todo resultado reparado termina em `→ fixed` e deixa de contar como problema:

```console
$ ccam doctor --fix
 ✔ General   ✔ personal   ⚠ work

 ╭─ ✔ General ───────────────────────────────────────────────────────────────╮
 │ ✔ Claude Code  Claude Code 2.1.309 (Claude Code)                          │
 │                (/home/me/.local/bin/claude)                               │
 │ ⚠ Shortcuts    missing shortcuts in /home/me/.local/bin: ccp → fixed      │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ✔ personal ──────────────────────────────────────────────────────────────╮
 │ ⚠ Folder       folder permissions are 755 (should be 0700) → fixed        │
 │ ℹ              unknown entries (ccam knows the folder layout of Claude    │
 │                Code 2.1.309; it may have changed): newthing               │
 │ ⚠ Login        .credentials.json permissions are 644 (should be 0600) →   │
 │                fixed                                                      │
 │ ✔              login valid (me@example.com, Claude Team · Acme)           │
 │ ✘ Share links  /home/me/.local/share/ccam/profiles/personal/settings.json │
 │                : set to shared but is a real file, not a link → fixed     │
 │ ℹ              settings.json differed from the group's copy, which it now │
 │                uses; this account's copy is in                            │
 │                /home/me/.local/share/ccam/profiles/personal/.ccam-        │
 │                backup/20261023-212553/settings.json                       │
 │ ✔ Usage        usage lookup OK                                            │
 ╰───────────────────────────────────────────────────────────────────────────╯
 ╭─ ⚠ work · 1 problem ──────────────────────────────────────────────────────╮
 │ ✔ Folder       OK                                                         │
 │ ⚠ Login        not logged in → `ccam login work`                          │
 │ ✔ Share links  share links OK                                             │
 ╰───────────────────────────────────────────────────────────────────────────╯
```

### Simular um reparo

```sh
ccam --dry-run doctor --fix
```

Com `--dry-run`, o ccam executa todas as verificações, mas não repara nada, mesmo com `--fix`. Ele imprime os resultados do `ccam doctor` e acrescenta o que o `--fix` moveria para o backup:

```text
ℹ settings.json differs from the group's copy: --fix would use the group's, and move this account's copy to /home/me/.local/share/ccam/profiles/personal/.ccam-backup/20261023-212543/settings.json
```

## Como funciona

As verificações rodam em uma ordem fixa, e os resultados aparecem em uma caixa por conta. O ccam carrega o `~/.config/ccam/config.toml` e executa as verificações. Cada resultado informa a conta a que pertence e a área verificada, e o ccam distribui os resultados pelas caixas. Uma simulação nunca repara nada, mesmo com `--fix`.

<!-- motion:doctor-checks -->

O bloco do meio roda uma vez para cada conta. Estas são as verificações e o que o `--fix` faz em cada uma:

1. **Versão do Claude Code**. Localiza o binário `claude` do mesmo jeito que a inicialização e executa `claude --version`. É um erro quando o binário não existe, quando o `claude_bin` não é um arquivo executável ou quando o `--version` falha. Não há reparo.
2. **Credenciais no ambiente**. Avisa quando `CLAUDE_CODE_OAUTH_TOKEN`, `ANTHROPIC_API_KEY` ou `ANTHROPIC_AUTH_TOKEN` está definida: todas as contas iniciadas a partir desse shell herdam a variável, e o Claude Code a usa no lugar do login da própria conta. Não há reparo; remova a variável você mesmo.
3. **Pasta**. Se a pasta da conta não existir, é um erro, e as verificações dessa conta param ali. Permissões com algum bit ativo para o grupo ou para outros usuários geram um aviso; o `--fix` executa `chmod 0700`. Um `~/.claude` importado que tem um `.claude.json` próprio além do `~/.claude.json` aparece como informação, porque nesse caso o `ccam main` e o `claude` simples guardam dados de login e servidores MCP separados. O Windows não tem bits de permissão, então essa verificação e a do `0600`, mais abaixo, são puladas lá; a pasta no seu perfil de usuário fica protegida pela lista de controle de acesso.
4. **Arquivo de login**. O ccam verifica o `.credentials.json` com `lstat`. Um link simbólico é um erro, porque cada conta precisa ter o próprio token, e não é reparado. Um modo diferente de `0600` gera um aviso; o `--fix` executa `chmod 0600`.

   Em seguida, o ccam lê o login (no macOS, primeiro no Acesso às Chaves). Um login ausente, ou um arquivo de login sem nenhum login dentro, gera um aviso que indica o `ccam login <name>`. Um token de renovação expirado, ou um login que o Claude Code apagou depois que o servidor o recusou, gera o erro `` login expired → `ccam login <name>` ``. Já um token de acesso expirado é só uma informação, porque o Claude Code o renova na próxima inicialização. Um login guardado no Gerenciador de Credenciais do Windows também aparece como informação, porque o ccam não consegue lê-lo. Um login válido mostra o e-mail com que a pasta está conectada agora e o plano (`login valid (dev@company.com, Claude Team · Acme)`). Nenhum desses casos é reparado; o `ccam login --expired` faz login em todas as contas que precisam.
5. **Links de compartilhamento**. Compara com os grupos da conta todos os caminhos que um item pode compartilhar, usando só `lstat` e `readlink`. Aponta cinco tipos de problema: um link que falta, um link que aponta para outro lugar, um arquivo real onde deveria haver um link, um link que sobrou de um item que agora é local e um link correto cuja pasta de grupo não existe (`the group folder it links to is missing (…), so Claude Code cannot save there (ccam doctor --fix makes it)`; a inicialização não verifica este último). Link faltando e pasta de grupo faltando geram avisos; os demais casos são erros.

   O relatório também aponta quando a cópia do conteúdo do grupo de volta para a conta parou no meio. Nesse caso, o `--fix` coloca no lugar uma cópia completa que já estava preparada, mas, se uma inicialização recriou o caminho nesse meio-tempo, ele informa a pasta que guarda a cópia completa para você resolver por conta própria. Caminhos que uma versão mais nova do ccam acrescentou a um item (`file-history/`, `tasks/` e `paste-cache/` no histórico, `keybindings.json` nas configurações) geram só um aviso enquanto a conta ainda tiver a própria cópia: `is not shared with the group yet (ccam doctor --fix shares it; if the group has its own copy, that one is kept and this one backed up)`. A inicialização nunca para por causa deles.
6. **Entradas desconhecidas**. Lista os nomes do primeiro nível da pasta da conta que o ccam não conhece, como sinal de que a estrutura do Claude Code mudou. É só informação.
7. **Caminhos de plugins**. Os registros de plugins (`installed_plugins.json`, `known_marketplaces.json`) guardam caminhos absolutos. No `plugins/` de cada grupo, os caminhos que passam pela pasta de uma conta quebram quando essa conta é removida ou renomeada. O `--fix` reescreve esses caminhos para a pasta do grupo, em uma única gravação atômica do arquivo de registro.
8. **Servidores MCP**. Carrega uma vez o `mcp.json` de cada grupo. Um arquivo que não pode ser lido é um erro; um servidor com definição inválida gera um aviso. Servidores do `~/.claude.json` do `claude` simples que nenhuma conta carrega geram um aviso com o comando `ccam migrate --mcp` que os copia (com `--group <a|b>` quando vários grupos compartilham MCP). Servidores que só uma conta do grupo tem aparecem como informação, com o comando `ccam mcp import` que os compartilha. Uma conta que não fez login em servidores MCP em que outras contas já fizeram recebe um aviso para fazer login com `/mcp` (o ccam nunca copia esses logins). Não há reparo.
9. **Formato da resposta de uso**. Consulta o endpoint de uso sem cache, uma conta depois da outra, até alguma responder, tudo dentro de um único tempo limite de 4 segundos. Com `usage_source = "claude"`, em vez disso, pergunta ao Claude Code de uma das contas. Se a resposta não puder mais ser interpretada, avisa que o `ccam usage` passa a usar o cache da linha de status; quando nenhuma conta responde, isso aparece como informação (`could not check the usage response format: …`). É a única verificação que usa a rede.
10. **Atalhos**. Só quando alguma conta tem atalho. Links que faltam em `~/.local/bin` geram um aviso, assim como os atalhos que o ccam criou e que ainda executam uma versão antiga dele, que foi substituída ou movida (`shortcuts in <bin> that run another ccam (one replaced or moved): …`). O `--fix` cria e renova apenas os links que o próprio ccam criou e registrou em `~/.local/state/ccam/shortcuts.json`, e nunca mexe em outros arquivos. O aviso só termina em `→ fixed` quando todos esses links foram criados; se algum não pôde ser criado, o motivo aparece junto. Um atalho que executa outro ccam ainda instalado funciona, então o `ccam doctor` o lista só como informação; o `--fix` faz esse atalho apontar para este binário do ccam. Uma pasta bin que não está no `PATH` gera um aviso e não é reparada.
11. **Pastas**. Só quando existem entradas do [`ccam folder`](/features/folder). Uma entrada cuja conta não existe é um erro, e uma entrada cuja pasta sumiu gera um aviso. Nenhuma das duas é reparada, porque remover uma entrada mudaria a conta que inicia ali.
12. **Grupos e configurações**. Geram avisos: um membro de grupo que não é uma conta, uma conta cujo nome virou um comando do ccam (inicie-a com `ccam run <name>` ou renomeie-a), um `theme` ou `usage_source` desconhecido e linhas do `config.toml` que o ccam não lê. Esse último caso costuma ser uma configuração colocada abaixo de uma tabela `[[group]]`, `[[profile]]` ou `[[folder]]`, o que a torna parte dessa tabela (`config.toml line 43: relay is read as part of the [profile.login] table above it; settings for all accounts go above the first [[group]], [[profile]] or [[folder]]`). Os comandos que alteram a configuração se recusam a rodar até isso ser corrigido. Não há reparo.
13. **Logins**. Lê no `.claude.json` de cada pasta com qual conta ela está conectada. Uma pasta que agora está conectada a uma conta diferente da que o `ccam login` registrou (por exemplo, depois de um `/login` dentro de uma sessão) gera um aviso; uma conta sem registro de login, como uma importada ou criada por uma versão antiga do ccam, é comparada pelo e-mail registrado. Uma pasta conectada à mesma conta do Claude que outra também gera um aviso, porque as duas dividem os limites de uso. Uma pasta com o mesmo token de login que outra, ou seja, uma pasta copiada (inclusive o `~/.claude` do `claude` simples), é um erro, porque a que renovar o token primeiro desconecta a outra; execute `ccam login <name>` para que ela tenha o próprio login. Não há reparo.
14. **`auto_switch`**. Só quando `auto_switch = true`. Uma informação na caixa `General` explica o que o `auto_switch` faz, com link para [a descrição dele](/features/auto-switch). Para cada plano com assentos entre as contas (Claude Team, Claude Enterprise), uma linha cita essas contas, explica que o `auto_switch` move uma sessão entre assentos de uma mesma organização, reproduz a regra da Anthropic sobre assentos com o link da central de ajuda e deixa a escolha com você. Versões do Claude Code anteriores à 2.1.214, que não informam aos hooks o processo do Claude Code (`CLAUDE_PID`), geram um aviso ali, já que nenhuma sessão pode ser movida.

    Uma conta sem o plugin do ccam, ou com o plugin desativado, recebe na própria caixa um aviso com o comando que resolve isso no Claude Code: `auto_switch is on, but work does not have the ccam plugin, so its sessions are not moved. In Claude Code as work: /plugin install ccam --marketplace jhyunwoo/ccam` (ou `/plugin enable ccam@ccam`). As contas com chave de API ficam de fora. No Windows, a única linha é `auto_switch is ignored on Windows; with relay = true, /ccam:switch followed by /exit still moves a conversation to another account.` Não há reparo.

Antes das contas, uma **alteração de grupos** que parou no meio aparece como erro na caixa `General`: ``the last group change stopped halfway (ccam doctor --fix finishes it; noted in ~/.local/state/ccam/group-change.json)``. O `--fix` conclui a alteração na ordem planejada, com as respostas já dadas aos conflitos dela; até lá, nenhuma outra alteração de grupos, renomeação ou remoção começa. Enquanto ela não termina, o ccam só cria os links que faltam nas contas envolvidas. Se não for possível concluí-la, o erro explica que remover aquele arquivo abandona o resto da alteração.

O `ccam --dry-run doctor --fix` mostra a ordem (`--fix finishes it in its order (b, a, c), with the answers given to its conflicts`) e o que a parte de cada conta moveria para o backup. Uma alteração de grupos que outro processo do ccam está fazendo neste momento aparece como informação e, enquanto ela estiver em andamento, o `--fix` não repara nenhum link de compartilhamento (`its share links are not repaired while another ccam changes the groups; …`). Durante os reparos, o `--fix` mantém o bloqueio `~/.local/state/ccam/group-change.lock` e, depois de concluir uma alteração, lê o `config.toml` de novo.

### Reparar links de compartilhamento

Ao iniciar uma conta, o ccam cria na hora um link que falta, mas para diante de qualquer coisa que possa causar perda de dados e encaminha você para o reparo:

```console
$ ccam work
ccam: stopped because of share link problems:
  /home/me/.local/share/ccam/profiles/work/CLAUDE.md: set to shared but is a real file, not a link
Repair them with `ccam doctor --fix`, then run again
```

Para qualquer problema nos links de compartilhamento, o `--fix` planeja de novo o compartilhamento da conta, usando as configurações atuais tanto como estado antigo quanto como estado novo, e executa o plano. O ccam deduz cada passo do que está no disco e chega ao mesmo plano que uma alteração com `ccam group` geraria, então o reparo segue as mesmas regras de quando uma conta entra em um grupo.

<!-- motion:doctor-repair -->

Neste exemplo, `settings.json` é um arquivo real. Como o grupo já tem um `settings.json` diferente, o conflito fica com a escolha padrão, `keep group`, e a cópia do grupo permanece. O arquivo da conta vai para `.ccam-backup/<time>/settings.json`, dentro da pasta da conta, e o ccam transforma o caminho em um link para o grupo. O `--fix` avisa: `settings.json differed from the group's copy, which it now uses; this account's copy is in …`. Outros casos:

- Se o grupo ainda não tem uma cópia, o arquivo da conta vai para o grupo e vira o primeiro conteúdo dele.
- Em uma pasta, os arquivos que o grupo não tem vão para o grupo. Os arquivos idênticos à cópia do grupo são excluídos, e os diferentes vão para o backup, citados em uma nota (`projects: 1 file differs from the group's copy (-w/memory/MEMORY.md); the group's is kept, the account's stays in …`).
- Se a pasta do grupo não existir, ela é criada antes.
- Para o `history.jsonl`, o padrão é `merge by line`: primeiro as linhas do grupo, depois as suas linhas novas. A cópia anterior do grupo fica salva em `.ccam-backup/<time>/group/`.
- Um link para outro grupo é substituído. Um link para uma pasta fora do ccam vai para o backup, e o conteúdo dela serve de ponto de partida para o grupo, se ele estiver vazio.
- Um link que sobrou de um item que agora é local é removido, e a conta recebe uma cópia do conteúdo do grupo.

Tirando a remoção de links e a exclusão de arquivos idênticos à cópia do grupo, todos os passos movem dados para o grupo ou para a pasta de backup. Nada se perde.

## Segurança e casos especiais

- O `ccam doctor` sem opções nunca altera nada. Em scripts, use `--dry-run` junto com `--fix` para ter certeza.
- Em uma conta em execução, não importa como o Claude Code foi iniciado, o `doctor --fix` só cria os links e as pastas de grupo que faltam, sem risco de perder nada. Se sobrar mais alguma coisa, ele acrescenta `` is running; quit Claude Code there, then run `ccam doctor --fix` again to repair the rest ``, porque a sessão continua gravando nos arquivos que um reparo moveria.
- Se o reparo do compartilhamento falhar, o ccam informa `could not repair share links: <error>` para essa conta e pula a verificação de entradas desconhecidas dela. As outras contas continuam sendo verificadas.
- Se uma alteração com `ccam group` falhar no meio, os novos grupos já estão salvos e a alteração fica anotada em `~/.local/state/ccam/group-change.json`. O ccam pede que você termine com o `ccam doctor --fix`, que executa o resto da alteração, inclusive os passos de MCP.
- Um `.credentials.json` que é link simbólico, um login expirado e credenciais em variáveis de ambiente aparecem no relatório, mas nunca são alterados.
- As reescritas dos registros de plugins são gravadas atomicamente, mas sem cópia em `.ccam-backup/`.

## Relacionados

- [Compartilhamento entre contas](/features/share)
- [Copiar uma configuração existente](/features/migrate)
- [Referência de comandos](/docs/commands)
