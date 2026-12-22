---
title: "Perguntas frequentes"
metaTitle: "Perguntas frequentes: várias contas do Claude Code"
description: "Respostas sobre o ccam, contas do Claude Code, limites de uso, compartilhamento, privacidade e sistemas compatíveis."
updated: 2026-12-22
order: 6
translation: machine
sourceHash: "8a178916aab6"
---

## O ccam é uma ferramenta oficial da Anthropic?

Não. O ccam é um projeto de código aberto não oficial, sem afiliação com a Anthropic nem endosso dela. Ele usa a configuração `CLAUDE_CONFIG_DIR`, que o [Claude Code documenta](https://code.claude.com/docs/en/env-vars) para executar várias contas lado a lado.

## Posso usar várias contas do Claude Code?

Depende dos termos de cada conta e, no caso de contas de trabalho, da política da sua organização: os [Termos do Consumidor](https://www.anthropic.com/legal/consumer-terms) da Anthropic valem para Pro e Max, os [Termos Comerciais](https://www.anthropic.com/legal/commercial-terms) valem para Team e Enterprise, e a [Política de Uso](https://www.anthropic.com/legal/aup) vale para todos. Confira esses termos antes de usar várias contas. O ccam não aumenta, não junta nem esconde os limites de uma conta, e cada conta continua parando nos próprios limites. Ele leva o seu trabalho para outra conta sua quando você pede, ou faz isso sozinho ao atingir um limite, se você ativar o [`auto_switch`](/features/auto-switch) (Linux e macOS). Verifique se isso é permitido para as suas contas antes de usar o recurso; a decisão é sua.

**Assentos dos planos Team e Enterprise.** A escolha automática de conta (`ccam next`, `--fallback`, `ccam pick`, [`ccam agent`](/features/agent), a tecla `n` do painel e o [`auto_switch`](/features/auto-switch), se você o ativar) também alterna entre assentos da mesma organização Claude Team ou Enterprise. A central de ajuda da Anthropic diz "Each seat on a Team plan is assigned to one named individual, and only that person may use it" (cada assento de um plano Team é atribuído a uma pessoa identificada, e só essa pessoa pode usá-lo) e "Users can't route their work through another user's account to use that user's remaining usage" (os usuários não podem passar o próprio trabalho pela conta de outro usuário para aproveitar o uso que resta a esse usuário) ([planos Team](https://support.claude.com/en/articles/12004354-purchase-and-manage-seats-on-team-plans#h_b8a7d07129); o mesmo vale para os [planos Enterprise](https://support.claude.com/en/articles/13393991-purchase-and-manage-seats-on-enterprise-plans#h_fa6b9cade0)). Por isso, usar a escolha automática entre assentos pode violar os termos da Anthropic. Usá-la nesse caso é uma decisão sua: consulte a sua organização e a Anthropic antes de contar com ela. Os planos pessoais (Pro, Max) são tratados no parágrafo anterior.

## O ccam contorna os limites de uso?

Nenhuma conta passa do próprio limite: cada uma mantém os limites dela e para neles, e o ccam não os aumenta, não os junta nem os esconde. O ccam mostra esses limites e permite continuar em outra conta sua quando uma delas se esgota; com o `auto_switch` ativado, ele faz isso sozinho (veja a próxima pergunta). Entre assentos de uma mesma organização Team ou Enterprise, continuar em outro assento consome o uso que resta a esse assento, e a central de ajuda da Anthropic proíbe isso quando o assento é de outro usuário (veja Assentos dos planos Team e Enterprise, acima).

## O ccam pode trocar de conta sozinho quando uma sessão atinge o limite?

Só se você ativar essa opção. Com `auto_switch = true` no início do `~/.config/ccam/config.toml` (Linux e macOS; desativado por padrão e experimental), quando o Claude Code interrompe uma sessão interativa (iniciada pelo ccam) em um limite de 5 horas, semanal, do Opus, do Sonnet ou do Fable, o ccam encerra a sessão e continua a conversa como outra conta sua com espaço: outro assento da mesma organização Team ou Enterprise, ou outro plano pessoal (Pro, Max). Ele nunca troca antes do limite, nunca monitora o seu uso em segundo plano e nunca leva trabalho para fora de uma organização Team ou Enterprise nem para dentro de uma.

Em assentos, ele leva o seu trabalho de um assento para outro, o que pode violar os termos da Anthropic (veja Assentos dos planos Team e Enterprise, acima). Para planos pessoais, os termos da Anthropic não deixam isso claro: os Termos do Consumidor proíbem acessar os Serviços "through automated or non-human means" (por meios automatizados ou não humanos), a menos que a Anthropic permita isso explicitamente, e uma troca envia uma mensagem em seu nome. Ativar o recurso é uma decisão sua.

A página do [`auto_switch`](/features/auto-switch) lista todas as condições e o que uma troca custa.

## Como usar duas contas do Claude Code no mesmo computador?

Dê a cada conta uma pasta de configuração própria com `CLAUDE_CONFIG_DIR`. O ccam faz isso por você: execute `ccam add` para cada conta e depois inicie as contas com `ccam personal` e `ccam work`, ou com atalhos com o nome que você escolher, como `ccwork`. A [Configuração inicial](/docs/quick-start) mostra o passo a passo, e o [guia](/guides/multiple-claude-code-accounts) também explica como fazer isso manualmente.

## Como continuar uma conversa em outra conta?

Execute `ccam next --continue` na pasta: ele leva a última conversa da pasta para a próxima conta (com `--auto`, para a que tem mais espaço). Dentro do Claude Code, o `/ccam:switch` do [plugin do ccam](/docs/install#claude-code-plugin) faz o mesmo com a sessão em que você está. Quando as duas contas compartilham o histórico de conversas (`ccam group set default --add history`, ou um grupo só delas: `ccam group add pair --items history --members work,side`), a nova conta abre essa mesma conversa; caso contrário, o Claude Code copia a conversa para o histórico da nova conta. Adicione `--brief` para que a nova conta comece a partir de um resumo curto, em vez da conversa inteira. Todas as opções estão em [Continuar ao atingir o limite](/features/next).

## O ccam vê ou envia o meu login?

O ccam nunca compartilha nem copia o seu login do Claude entre contas, e nunca copia os logins de servidores MCP. Ele lê o token de acesso de uma conta só para consultar o uso dessa conta no endpoint de uso da Anthropic: no `ccam usage`, no painel, no `ccam doctor` e na escolha automática (`ccam next --auto`, `ccam pick`, `ccam agent`, `--fallback` e o `auto_switch` quando uma sessão atinge o limite). Ele só renova um token expirado no painel e com `ccam usage --refresh`, e faz com que o Claude Code renove um login que está no Acesso às Chaves do macOS. Com `usage_source = "claude"`, ele não envia token nenhum e lê o login guardado (o arquivo ou o item do Acesso às Chaves do macOS) só para saber se ele ainda funciona. O `ccam ext` e o `ccam doctor` leem os nomes dos logins de MCP de uma conta, nunca os tokens. O ccam não tem telemetria. Fora essas consultas, a única solicitação que ele faz por conta própria é a verificação que o painel faz no GitHub em busca de uma versão mais nova do ccam, que não leva nada sobre você nem sobre as suas contas.

## Como fazer login em um servidor remoto?

Execute `ccam add` ou `ccam login <name>` na sessão SSH, como de costume. O Claude Code espera o login no servidor, então o navegador do seu computador vai parar em uma página `http://localhost:<port>/callback?code=…` que não carrega. Copie esse endereço do navegador e cole no terminal: o ccam o repassa ao Claude Code no servidor, que conclui o login. O endereço contém um código de uso único, então não o compartilhe.

## Onde as minhas contas ficam guardadas?

Em `~/.local/share/ccam/profiles/<name>/`, uma pasta por conta. No macOS, o Claude Code guarda o login em si no Acesso às Chaves, com um nome derivado dessa pasta; por isso, nesse sistema, o `ccam rename` mantém o nome antigo da pasta.

## O que acontece com o meu ~/.claude atual?

Nada, a menos que você execute `ccam import` ou `ccam migrate`. A importação registra a pasta no lugar onde ela está, então o `claude` simples e o `ccam <name>` continuam usando a mesma conta e as mesmas configurações. O `ccam migrate` copia as configurações, o `CLAUDE.md`, as extensões e os servidores MCP dela para o grupo compartilhado `default` e só lê a pasta.

## Em quais sistemas o ccam funciona?

Linux (Ubuntu, Debian, Fedora, Arch, Alpine e outras distribuições), macOS e Windows 10 e 11, nativamente ou dentro do WSL. No Windows, compartilhar arquivos como o `settings.json` exige o Modo de Desenvolvedor. Sem ele, as pastas compartilhadas continuam funcionando, e o primeiro `ccam add` cria o grupo `default` só com servidores MCP e extensões ([compartilhamento no Windows](/features/share#on-windows)).

## Por que um servidor MCP aparece em uma conta só?

Os servidores adicionados dentro de uma sessão com `claude mcp add` ficam guardados só para essa conta e, sem `-s user`, só para a pasta atual. O ccam avisa na próxima vez que você iniciar a conta, e o `ccam mcp list` e o `ccam ext` mostram esses servidores. Para levar um deles ao grupo compartilhado, use `ccam mcp import <account> <server>`.

## O ccam deixa o Claude Code mais lento?

Iniciar o Claude Code pelo ccam acrescenta cerca de 4 milissegundos, medidos com `scripts/perf-check.sh` em um notebook. O ccam lê um arquivo pequeno, verifica os links compartilhados e depois se substitui pelo `claude`, então, por padrão, ele não fica rodando enquanto você trabalha. O Windows não consegue substituir um processo, então lá o ccam inicia o Claude Code e espera até ele terminar, sem fazer mais nada. Com `relay` ou `auto_switch` ativado, o ccam continua rodando da mesma forma ao lado de cada sessão interativa, para poder continuar a conversa em outra conta.

## Como atualizar o ccam?

Execute `ccam update`. Ele baixa a versão mais recente, verifica o checksum e substitui o arquivo `ccam`; o `ccam update --check` só informa se existe uma versão mais nova. O painel também avisa quando há uma versão mais nova, e `U` a instala depois de perguntar; o ccam nunca se atualiza sozinho. Se você instalou o pacote `.deb`, instale o novo `.deb` com o apt. Veja [atualização](/docs/install#update).

## Como desinstalar o ccam?

Execute `ccam uninstall`. Ele lista o que vai ser removido e pede confirmação. Em seguida, faz logout de todas as contas e as remove, junto com os comandos de atalho, `~/.config/ccam`, `~/.local/share/ccam`, `~/.local/state/ccam` e o comando `ccam`. Um `~/.claude` importado fica onde está, com uma cópia do que compartilhava nos grupos dele. Veja [instalação](/docs/install#uninstall).
