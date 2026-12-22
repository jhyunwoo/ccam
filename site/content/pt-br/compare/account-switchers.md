---
title: "Trocar de conta no Claude Code: ccam e alternativas"
description: "Como o ccam se compara a claude-swap, CCS, clausona, clauth, CAAM, cux e outras ferramentas de troca de conta do Claude Code, e qual abordagem escolher."
updated: 2026-12-22
order: 2
translation: machine
sourceHash: "a67314a8758c"
---

As ferramentas para trocar de conta no Claude Code seguem uma de duas abordagens. A maioria troca o login dentro da única pasta `~/.claude`, e por isso só uma conta fica ativa por vez. Outras, como o ccam, dão a cada conta uma pasta própria com `CLAUDE_CONFIG_DIR`: assim, todas as contas continuam com login feito e várias podem rodar ao mesmo tempo. O ccam ainda acrescenta configurações e servidores MCP compartilhados e continua uma conversa na pasta de outra conta.

## Trocar o login ou usar pastas separadas?

**Trocar o login** mantém um único conjunto de configurações, servidores MCP e histórico, porque só existe uma pasta. A troca é rápida, e uma sessão em andamento pode passar a usar o novo login. Por outro lado, só uma conta fica ativa por vez, para todos os terminais e editores ao mesmo tempo.

Para fazer a troca, a ferramenta guarda uma cópia do login de cada uma das outras contas e a coloca no lugar quando é a vez dela. O Claude Code substitui o token de renovação de um login sempre que o renova, então cada cópia salva precisa acompanhar as sessões em execução. Contas desconectadas ou que pedem `/login` de novo depois de uma troca estão entre os problemas que esses projetos mais corrigem.

**Pastas separadas** é o método que a [documentação do Claude Code descreve](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Todas as contas continuam com login feito, e você pode ter uma sessão de trabalho e uma pessoal abertas lado a lado. Cada login fica na própria pasta, onde o Claude Code o renova normalmente. O preço é que cada pasta começa com configurações, servidores MCP e histórico próprios, a menos que alguma ferramenta os compartilhe.

## Como as ferramentas se comparam

Dados tirados da documentação e do código-fonte de cada projeto em 20/10/2026 (clausona: v0.12.0-beta). "Não documentado" quer dizer que o projeto não fala do assunto, e não que o recurso falte.

| Ferramenta | Abordagem | Várias contas ao mesmo tempo | Uso de 5 horas e semanal | Ao atingir um limite | Plataformas |
| --- | --- | --- | --- | --- | --- |
| ccam | Pastas separadas | Sim | Sim, `ccam usage` | Uma notificação na sessão; `ccam next --auto --continue` ou `/ccam:switch` leva a conversa para a conta com mais espaço, com ou sem histórico compartilhado; o `auto_switch` opcional (Linux, macOS) faz isso sozinho; `ccam --fallback` executa de novo jobs `-p`; `ccam pick` distribui os workers | Linux, macOS, Windows |
| [claude-swap](https://github.com/realiti4/claude-swap) | Troca o login; pastas separadas com `cswap run` | Sim, com `cswap run` | Sim | `cswap auto` troca o login ao passar de um limiar; a sessão em andamento continua | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Pastas separadas | Sim | Em parte | Pools de contas repassam as solicitações para a próxima conta por um proxy local | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Pastas separadas | Sim | Sim | Rotas escolhem uma conta com cota antes de cada execução, podem esperar um reinício e distribuem contas diferentes entre os workers | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Troca o login; pastas separadas com `clauth start` | Sim, com `clauth start` | Sim | Passa para a próxima conta de uma cadeia de reserva | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Troca o login ou usa perfis isolados | Sim, com perfis isolados | Sim | `caam run` tenta de novo comandos não interativos em outra conta | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Troca o login e encapsula o `claude` | Não, uma conta ativa | Sim | Troca o login e retoma a mesma conversa | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Troca o login | Não | Sim | Troca opcional ao passar de um limiar | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Troca o login | Não | Sim | Troca opcional em 100% | macOS |

O ccswap é um fork do claude-swap que também gerencia logins do Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) e [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) também dão a cada conta uma pasta própria. Várias dessas ferramentas também cuidam de outros agentes de programação, como o Codex e o Gemini.

## Como elas são feitas

| Ferramenta | Escrita em | Enquanto o Claude Code roda | Copia logins de um lugar para outro | O que as contas podem compartilhar |
| --- | --- | --- | --- | --- |
| ccam | Go, um único binário estático | Nada, por padrão: o ccam se substitui pelo `claude` (no Windows, onde isso não é possível, ele espera o Claude Code terminar); com `relay` ou `auto_switch` ativado, o ccam continua rodando ao lado das sessões interativas | Não | Grupos: cada um define os itens que compartilha e as contas que participam dele; uma conta pode estar em vários |
| claude-swap | Python 3.12+, instalado com uv ou pipx | Nada com `cswap run`; o `cswap auto` e o app da barra de menus continuam rodando | Sim, quando troca o login | Com `cswap run`: configurações, `CLAUDE.md` e extensões juntos, histórico opcional; servidores MCP copiados a cada inicialização |
| CCS | Node.js 18+ ou Bun | O CCS fica como processo pai; os pools acrescentam um proxy local | Não, nas pastas das contas; os pools guardam os próprios logins | Compartilhado ou local, conta por conta, com histórico em grupos de contexto; servidores MCP copiados |
| clausona | TypeScript, Node.js 20+ | O `claude` simples passa por uma função de shell; o `clausona run` mantém o Node como processo pai; um processo Node fica em segundo plano depois de cada saída | Não, mas renova por conta própria os tokens das contas ociosas para ler o uso delas | Tudo, menos os arquivos de cada conta, a partir de uma conta principal; histórico opcional; servidores adicionados com `claude mcp add` não são compartilhados |
| clauth | Rust | O clauth fica como processo pai | Sim, quando troca o login | Todo o `~/.claude`, ou nada |
| CAAM | Go | Depende do modo; há um daemon opcional | Sim, no modo cofre | Definido pelo modo; servidores MCP copiados a cada inicialização |
| cux | Go | Um wrapper fica em volta do `claude` | Sim | Tudo: uma única pasta |
| CCSwitcher, Claude Switcher | Apps de macOS (Swift, Python) | O app da barra de menus | Sim | Tudo: uma única pasta |

## O que o ccam faz bem

### Os logins ficam onde o Claude Code os colocou

O ccam nunca copia um login do Claude de um lugar para outro. O login de cada conta fica na pasta dela ou, no macOS, no item do Acesso às Chaves próprio dessa pasta, e quem o renova é o Claude Code. Não existe cópia salva que possa ficar dessincronizada. Um `~/.claude` que você já tinha e registrou com `ccam import` mantém o item do Acesso às Chaves que o `claude` simples usa, então o login continua funcionando nos dois casos.

O ccam só renova um token expirado no painel e com `ccam usage --refresh`. Para um login no Acesso às Chaves do macOS, ele inicia o Claude Code por um instante e faz com que ele renove o token. Qualquer outro login o próprio ccam renova: antes, ele obtém um bloqueio e se recusa a continuar enquanto aquela conta estiver em execução, não importa como o Claude Code foi iniciado (inclusive sessões em segundo plano e o daemon delas), e enquanto o próprio Claude Code estiver renovando aquele login. Assim, ele nunca troca o token de uma conta que tem uma sessão ativa.

### Por padrão, nada roda entre você e o Claude Code

O ccam lê um arquivo, verifica os links e se substitui pelo `claude` (`exec`). Por padrão, enquanto você trabalha, não existe processo do ccam, wrapper, proxy nem daemon: a entrada padrão, os sinais e o código de saída são do Claude Code, e as solicitações dele vão direto para a Anthropic. O Windows não consegue substituir um processo, então lá o ccam inicia o Claude Code no mesmo console e espera o código de saída dele, sem fazer mais nada. Com `relay = true` ou `auto_switch = true`, o ccam continua rodando da mesma forma ao lado das sessões interativas, para poder continuar uma conversa em outra conta; as solicitações do Claude Code continuam indo direto para a Anthropic.

Iniciar uma conta desse jeito acrescenta cerca de 4 ms, menos de 6 ms no percentil 95, com pico de memória de 8 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) com hyperfine, 300 execuções). No mesmo notebook, só iniciar o interpretador Python leva 13 ms, e o Node.js, 31 ms, antes de qualquer programa fazer alguma coisa.

### Os grupos decidem o que é compartilhado

Servidores MCP, `settings.json`, `CLAUDE.md`, extensões (agentes, comandos, skills, plugins) e histórico de conversas são cinco itens separados. Um grupo define os itens que compartilha e as contas que fazem parte dele. Assim, duas contas de trabalho podem compartilhar o histórico em um grupo `work` enquanto uma conta pessoal fica com o próprio, e as três compartilham os mesmos servidores MCP pelo `default`. O `ccam group set work --add memory` atualiza todas as contas do grupo em um único plano; o [painel](/features/dashboard) faz o mesmo com caixas de seleção e deixa em cinza um item que uma conta já recebe de outro grupo.

- Os servidores MCP são passados com `--mcp-config` na inicialização, então, por padrão, uma inicialização nunca mexe no `.claude.json`, o arquivo que o Claude Code reescreve enquanto roda. O ccam só grava nele nos passos que avisam isso, com o bloqueio do Claude Code e com backup: no Remote Control, depois de perguntar; quando uma conta sai do compartilhamento de MCP ou volta a ele; e no `ccam mcp import`. O `ccam mcp add` adiciona um servidor uma única vez para o grupo inteiro.
- Os outros itens são links para a pasta do grupo, então uma mudança feita em uma conta aparece na hora nas outras. Nada é copiado na inicialização.
- Logins, o `.claude.json` e o estado de execução nunca são compartilhados.

### Toda alteração aparece antes e tem backup

O `ccam group` e o `ccam migrate` mostram um plano e perguntam antes de mover qualquer coisa. Quando um arquivo é diferente na conta e no grupo, você escolhe: manter o do grupo, usar o seu ou mesclar o JSON. Dentro de pastas, a cópia do grupo fica, e o plano lista os arquivos diferentes. Os originais vão para `.ccam-backup/<time>/`. Uma conta removida é desconectada, e a pasta dela vai para uma lixeira. Os arquivos são substituídos com uma única renomeação, então uma gravação interrompida deixa o arquivo antigo intacto. O `--dry-run` mostra o que a inicialização, o compartilhamento, a migração, os atalhos, as atualizações e os reparos fariam. O `ccam doctor --fix` repara links quebrados e permissões.

### A mesma conversa na próxima conta

O `ccam next --auto --continue` consulta o uso de todas as contas ao mesmo tempo, abre a que tem mais espaço e continua a conversa. Com o histórico compartilhado, é a mesma conversa; sem ele, o Claude Code copia a conversa para a nova conta (`--resume <file> --fork-session`), e o ccam informa quantos tokens a primeira resposta vai ler de novo.

Quando um limite interrompe uma sessão, o hook do plugin do ccam mostra uma notificação, e o `/ccam:switch` passa a conversa adiante. Por padrão, quem decide quando trocar é você. Com o `auto_switch` ativado (Linux, macOS), o próprio ccam move a sessão, mas só depois que o Claude Code a interrompe em um limite, e só para uma conta do mesmo tipo da que ela deixa: outro assento da mesma organização ou outro plano pessoal ([detalhes](/features/auto-switch)).

Nada fica monitorando o seu uso em segundo plano e, por padrão, as escolhas automáticas nunca levam trabalho para fora de uma organização Team ou Enterprise nem para dentro de uma. Assim, uma conversa da empresa nunca vai parar por acidente em uma conta pessoal. A linha de status sugere o comando quando uma conta chega a 90%.

Scripts não podem esperar por você, então o `ccam --fallback work -p "…"` faz a troca por eles: quando a conta atinge o limite, o mesmo comando roda de novo como a conta com mais espaço, e só a saída da execução que terminou é impressa. Uma falha que não seja de limite de uso é repassada como está. Para workers em paralelo, o `ccam pick` entrega a cada um uma conta diferente com espaço, e os dois comandos saem com o código 75 quando não sobra espaço em nenhuma conta.

### A conta certa em cada pasta

O `ccam folder work ~/code/company` faz com que toda inicialização sem nome de conta dentro dessa pasta use `work`, enquanto o resto dos seus projetos continua com a conta padrão. Essa configuração fica no mesmo `config.toml` que toda inicialização já lê, então não custa tempo nenhum.

### Um binário, downloads verificados

O ccam é um binário estático de cerca de 10 MB, sem runtime para instalar, para Linux, macOS e Windows. Os scripts de instalação (`install.sh`, `install.ps1`) e o `ccam update` conferem cada download com os checksums SHA-256 da versão, e o ccam nunca se atualiza sem perguntar. Não há telemetria: as únicas solicitações que ele faz são as consultas de uso das suas contas à Anthropic, em paralelo, com tempo limite de 3 segundos e cache de 60 segundos; a verificação no GitHub que o painel faz ao abrir, para saber se há uma versão mais nova; e os downloads que você pede. Com `usage_source = "claude"`, até essas consultas passam pelo Claude Code, e o ccam não envia nenhum token.

## Onde outras ferramentas fazem mais

- claude-swap, clauth, cux, CAAM e CCSwitcher conseguem trocar sozinhos a conta de uma sessão interativa em andamento quando uma conta passa de um limiar de uso. O ccam troca execuções `-p` com `--fallback` e só move sozinho uma sessão interativa com o `auto_switch` ativado (Linux, macOS), e mesmo assim só depois que o Claude Code a interrompe em um limite. Fora isso, quem move a sessão é você, com uma notificação no limite e o `/ccam:switch`.
- No Windows sem o Modo de Desenvolvedor, o ccam compartilha pastas, mas não arquivos avulsos como o `settings.json` (nesse caso, o primeiro `ccam add` compartilha só servidores MCP e extensões); nessa situação, o claude-swap e o CCS copiam esses arquivos.
- CCSwitcher, Claude Switcher e claude-swap mostram o uso na barra de menus do macOS.
- CCS, clausona, CAAM, clauth, ccswap e Claude Switcher também gerenciam o Codex e outros agentes de programação.
- O clausona também ativa e desativa extensões por conta (o `ccam ext` do ccam só as mostra), calcula por conta própria o custo local em tokens (o ccam deixa isso com o [ccusage](https://ccusage.com): `ccam ccusage`) e traz plugins do Claude Code que rodam frotas de workers no tmux e em outros terminais.
- CAAM, CCSwitcher e Claude Switcher podem ser instalados com o Homebrew, e clauth e CAAM assinam os checksums das versões que publicam. O ccam é instalado com o próprio script, com um `.deb` ou com `go install`, e verifica os checksums sem assinatura.

## Qual escolher?

Escolha uma ferramenta que troca o login se você usa uma conta por vez ou se quer que uma sessão em andamento troque de conta sem reiniciar, mesmo antes de atingir o limite. Escolha o ccam se você quer contas lado a lado, uma configuração compartilhada, a mesma conversa na próxima conta e, por padrão, nada rodando junto com o Claude Code, no Linux, no macOS ou no Windows. Se você não precisa compartilhar nada, [aliases de shell simples](/compare/aliases) bastam.

Os termos que valem para cada conta definem se você pode usar mais de uma. Leia esses termos antes de começar.

**Assentos dos planos Team e Enterprise.** A escolha automática de conta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, a tecla `n` do painel e, depois que você o ativar, o [`auto_switch`](/features/auto-switch)) também alterna entre assentos da mesma organização Claude Team ou Enterprise, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com isso.
