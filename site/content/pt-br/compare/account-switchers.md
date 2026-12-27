---
title: "Trocar de conta no Claude Code: ccam e alternativas"
description: "O ccam comparado a Paradev, claude-swap, CCS, clausona, clauth, CAAM, cux e outras ferramentas de troca de conta do Claude Code: recursos, preço e velocidade."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "3ca94f6b28a7"
---

As ferramentas para trocar de conta no Claude Code seguem uma de duas abordagens. A maioria troca o login dentro da única pasta `~/.claude`, e por isso só uma conta fica ativa por vez. Outras, como o ccam, dão a cada conta uma pasta própria com `CLAUDE_CONFIG_DIR`: assim, todas as contas continuam com login feito e várias podem rodar ao mesmo tempo. O ccam ainda acrescenta configurações e servidores MCP compartilhados e continua uma conversa na pasta de outra conta. O Paradev é um app de desktop para rodar vários agentes de programação, com a troca de conta como um dos recursos.

Em resumo: o ccam é a melhor opção se você usa o Claude Code em um terminal com várias contas e quer uma ferramenta grátis, sem cadastro e, por padrão, sem nada rodando ao lado. O Paradev serve melhor se você quer um só app para o Claude Code, o Codex e outros agentes. Uma ferramenta que troca o login serve se uma sessão em andamento deve mudar de conta antes de chegar ao limite. [Qual escolher?](#which-one-fits) traz os detalhes.

## Trocar o login ou usar pastas separadas?

**Trocar o login** mantém um único conjunto de configurações, servidores MCP e histórico, porque só existe uma pasta. A troca é rápida, e uma sessão em andamento pode passar a usar o novo login, embora versões recentes do Claude Code possam segurar essa sessão até você confirmar a troca de conta. Por outro lado, só uma conta fica ativa por vez, para todos os terminais e editores ao mesmo tempo.

Para fazer a troca, a ferramenta guarda uma cópia do login de cada uma das outras contas e a coloca no lugar quando é a vez dela. O Claude Code substitui o token de renovação de um login sempre que o renova, então cada cópia salva precisa acompanhar as sessões em execução. Contas desconectadas ou que pedem `/login` de novo depois de uma troca estão entre os problemas que esses projetos mais corrigem.

**Pastas separadas** é o método que a [documentação do Claude Code descreve](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Todas as contas continuam com login feito, e você pode ter uma sessão de trabalho e uma pessoal abertas lado a lado. Cada login fica na própria pasta, onde o Claude Code o renova normalmente. O preço é que cada pasta começa com configurações, servidores MCP e histórico próprios, a menos que alguma ferramenta os compartilhe.

## Como as ferramentas se comparam

Dados tirados da documentação e do código-fonte de cada projeto em 26 de dezembro de 2026. Nenhuma das outras ferramentas foi instalada nem executada para esta página.

| Ferramenta | Abordagem | Várias contas ao mesmo tempo | Uso de 5 horas e semanal | Ao atingir um limite | Plataformas |
| --- | --- | --- | --- | --- | --- |
| ccam | Pastas separadas | Sim | Sim, `ccam usage` | Uma notificação de desktop, com o plugin do ccam; `ccam next --auto --continue` leva a conversa para a conta com mais espaço, com ou sem histórico compartilhado; `/ccam:switch` passa a conversa para a conta que você indicar ou para a próxima; o `auto_switch` opcional (Linux, macOS) faz isso sozinho; `ccam --fallback` executa de novo jobs `-p`; `ccam pick` distribui os workers | Linux, macOS, Windows |
| [Paradev](https://paradev.com) | App de desktop; uma pasta por conta, ou logins guardados no roteador do Paradev | Sim | Sim, no app | Contas Local: novos agentes começam na primeira conta da sua ordem que tenha espaço, e em uma conversa interrompida você escolhe **Switch account**; contas Managed: o roteador dele tenta as contas em ordem | macOS; Linux (experimental) |
| [claude-swap](https://github.com/realiti4/claude-swap) | Troca o login; pastas separadas com `cswap run` | Sim, com `cswap run` | Sim | `cswap auto` troca o login ao passar de um limiar (90% por padrão); a sessão em andamento continua depois que você confirma, ou sem perguntar se você desativar essa confirmação | Linux, macOS, Windows |
| [CCS](https://github.com/kaitranntt/ccs) | Pastas separadas; um proxy local para contas em pool | Sim | Em parte: o app dele na barra de menus do macOS; para contas do proxy, também um comando e o painel web | Contas adicionadas ao proxy assumem umas das outras; contas com pasta própria, não | Linux, macOS, Windows |
| [clausona](https://github.com/larcane97/clausona) | Pastas separadas | Sim | Sim | Rotas escolhem uma conta com cota antes de o `clausona run` começar, podem esperar um reinício e distribuem contas diferentes entre os workers; uma sessão em andamento fica como está | Linux, macOS, Windows |
| [clauth](https://github.com/uwuclxdy/clauth) | Troca o login; pastas separadas com `clauth start` | Sim, com `clauth start` | Sim | Cadeia de reserva opcional que troca pouco antes do limite, enquanto o app de terminal ou o daemon dele estiver rodando | Linux, macOS, Windows |
| [CAAM](https://github.com/Dicklesworthstone/coding_agent_account_manager) | Troca o login ou usa perfis isolados | Sim, com perfis isolados | Sim | `caam run` tenta de novo comandos não interativos em outra conta | Linux, macOS, Windows |
| [cux](https://github.com/inulute/cux) | Troca o login e encapsula o `claude` | Não, uma conta ativa | Sim | Troca o login, reinicia o Claude Code e retoma a mesma conversa | Linux, macOS, Windows |
| [CCSwitcher](https://github.com/XueshiQiao/CCSwitcher) | Troca o login | Não | Sim | Troca opcional ao passar de um limiar | macOS |
| [Claude Switcher](https://github.com/Symbioose/claude-account-switcher) | Troca o login | Não | Sim | Troca opcional em 100% | macOS |

O ccswap é um fork do claude-swap que também gerencia logins do Codex. [claude-account](https://github.com/hamzarehmandeveloper/claude-account), [claude-multiprofile](https://github.com/jmdarre-v/claude-multiprofile) e [claude-code-profiles](https://github.com/quinnjr/claude-code-profiles) também dão a cada conta uma pasta própria. Várias dessas ferramentas também cuidam de outros agentes de programação, como o Codex e o Gemini.

## Preço e licença

| Ferramenta | Preço | Licença | Cadastro com o criador |
| --- | --- | --- | --- |
| ccam | Grátis, todos os recursos | MIT | Não |
| Paradev | Plano gratuito: app de desktop, linha de comando e workspaces locais, com várias contas. [Planos pagos](https://paradev.com/pricing): o Pro, $20 por usuário por mês ($16 cobrados anualmente), acrescenta acesso remoto, apps de celular, automações e workspaces na nuvem; Team $60 ($54 cobrados anualmente); Ultra $200; Enterprise sob consulta | MIT | Sim, com GitHub ou Google, também no plano gratuito |
| claude-swap, CCS, clausona, clauth, CCSwitcher | Grátis | MIT | Não |
| CAAM | Grátis | MIT com uma cláusula adicional (rider) que não concede nenhum direito à OpenAI nem à Anthropic | Não |
| cux | Grátis | GPL-3.0 | Não |
| Claude Switcher | Grátis | MIT, segundo o README; o repositório não tem arquivo de licença | Não |

As assinaturas do Claude são pagas à Anthropic em todos os casos. Nenhuma ferramenta desta página inclui uso do Claude.

## Recurso por recurso

"–" significa que nem a documentação nem o código-fonte mostram o recurso. As condições estão na célula.

| Recurso | ccam | Paradev | claude-swap | CCS | clausona | clauth | CAAM | cux | CCSwitcher | Claude Switcher |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Várias contas ao mesmo tempo | Sim | Sim | Sim | Sim | Sim | Sim | Sim | Não | Não | Não |
| Move sozinho uma sessão em andamento | Opcional, no limite (Linux, macOS) | Contas Managed, pelo roteador | Opcional | Contas do proxy | – | Opcional | Opcional, no tmux ou no WezTerm | Sim | Opcional | Opcional |
| Troca uma sessão em andamento antes do limite | Não | – | Sim | – | – | Sim | – | Com um limiar mais baixo | Sim | – |
| A mesma conversa na próxima conta | Sim, como cópia, sem histórico compartilhado | Sim | Sim | Com histórico compartilhado | Com histórico compartilhado | Sim | Com histórico compartilhado | Sim | Sim | Sim |
| Executa de novo um job `claude -p` no limite | Sim | – | – | – | – | – | Sim | – | – | – |
| Escolhe uma conta com espaço para um novo agente ou script | Sim, pelo uso | Sim, na sua ordem | Sim, trocando o login | Contas do proxy | Sim, pelo uso | Sim | Sim, pelo uso | – | – | – |
| Escolher o que as contas compartilham | Cada item, por grupo | Lista fixa | Configurações e histórico | Configurações e histórico | Histórico | Tudo ou nada | Extensões, item a item | Uma pasta | Uma pasta | Uma pasta |
| Uma conta por pasta de projeto | Sim | – | Sim | – | Sim | – | Sim | Sim | – | – |
| Chaves de API | Sim | Sim | Sim, menos com `cswap run` | Sim | Sim | Sim | Sim | – | – | – |
| Contagem de tokens ou custos | Tokens; custos pelo ccusage | Ambos | Tokens | Ambos | Ambos | Ambos | Ambos | Tokens | Ambos | – |
| Outros agentes de programação | Não | Codex e muitos outros | Não | Codex, Droid | Codex | Codex | Codex, Gemini e outros | – | Não | Codex |
| Interface além dos comandos | Painel no terminal, barra de menus com o SwiftBar | App de desktop | Painel no terminal, barra de menus | Painel web, barra de menus | Painel no terminal | Painel no terminal | Painéis no terminal e na web | – | Barra de menus, widgets | Barra de menus |
| Cria um git worktree por agente | Só em sessões do Remote Control | Sim | Só em sessões do Remote Control | – | Com os plugins dele | – | – | – | – | – |
| Saída JSON para scripts | Sim | Sim | Sim | Sim | Sim | Sim | Sim | Alguns comandos | – | – |

## O que cada ferramenta oferece e se o ccam tem

| Ferramenta | Em que se destaca | No ccam |
| --- | --- | --- |
| Paradev | Uma janela para vários agentes: um worktree por tarefa, diffs e pull requests, workspaces na nuvem, apps de celular, automações | Várias contas, o uso delas, configuração e histórico compartilhados: sim. Pelo celular: com o [Remote Control do Claude Code](/guides/remote-control). Worktrees, diffs, workspaces na nuvem e automações: não |
| claude-swap | Troca antes do limite; uma janela do Claude Desktop por conta; exportação e importação de contas | Uma janela do Claude Desktop por conta, com `ccam desktop` (macOS, Windows; experimental). Move uma sessão só depois do limite; sem exportação |
| CCS | Modelos de terceiros e locais, um painel web, um proxy que distribui solicitações | [Contas com chave de API](/features/api) para endpoints no formato da Anthropic, um painel no terminal; sem proxy |
| clausona | Rotas que escolhem uma conta por execução, servidores MCP ativados ou desativados por conta, plugins que rodam frotas de workers | `ccam pick` e `ccam next --auto` escolhem pelo uso, os grupos decidem quem recebe os servidores MCP, o [`ccam agent`](/features/agent) roda subagentes em outras contas |
| clauth | Uma cadeia de reserva, passar um prompt para outra conta de dentro do Claude Code, perguntas de permissão no celular | `auto_switch` depois do limite, `ccam agent`; pelo celular, com o Remote Control |
| CAAM | Vários agentes, novas tentativas de `claude -p`, tempos de espera e notas de saúde, sincronização por SSH | Novas tentativas com `--fallback` e um registro de limite que pula contas cheias; sem outros agentes, sem sincronização |
| cux | Continua sozinho uma sessão interrompida, um pool de contas por projeto, novas tentativas depois de erros da API | `auto_switch` e [uma conta por pasta](/features/folder); sem pools, sem novas tentativas depois de erros da API |
| CCSwitcher, Claude Switcher | Uso e troca na barra de menus do macOS | Uso no terminal, no [painel](/features/dashboard) e na linha de status do Claude Code, e na barra de menus com `ccam menubar`, que precisa do SwiftBar |

## Orca, T3 Code e cc-switch

Esses três aplicativos de desktop fazem muito mais do que trocar de conta, por isso não estão nas tabelas acima. Todos são gratuitos, usam a licença MIT e rodam no macOS, no Windows e no Linux. As informações foram tiradas da documentação e do código-fonte deles em 26 de dezembro de 2026; nenhum foi instalado ou executado.

- **[Orca](https://github.com/stablyai/orca)** roda muitos tipos de agentes em uma só janela e tem um aplicativo para celular. Cada conta do Claude que você adiciona ganha a própria pasta, e a escolha de outra conta vale para sessões novas. Ele mostra o uso de todas as contas e pode passar uma sessão para a próxima ao atingir um limite; a documentação descreve isso para o Codex, e o código-fonte também abrange o Claude. Envia dados de uso sob identificadores aleatórios, a menos que você desative isso.
- **[T3 Code](https://github.com/pingdotgg/t3code)** controla o Claude Code, o Codex e outros agentes pelo desktop, pelo navegador ou pelo celular. Para uma segunda conta do Claude, você cria uma pasta, faz login nela com `CLAUDE_CONFIG_DIR` e a adiciona nas configurações. Uma conversa fica na pasta em que começou, e de propósito não há troca automática de conta. Envia alguns dados de uso, a menos que você desative isso.
- **[cc-switch](https://github.com/farion1231/cc-switch)** troca o provedor e o modelo usados pelo Claude Code, pelo Codex e por outras ferramentas. Com várias assinaturas do Claude, ele troca o login de todos os terminais e editores de uma vez ou abre um terminal na pasta própria de uma conta. Mostra a cota restante e, por decisão de projeto, não muda de conta quando uma está acabando.

O ccam cuida só das contas, no terminal que você já usa: compartilha a configuração item por item, continua uma conversa com outra conta e escolhe contas para scripts. Para um aplicativo em torno dos seus agentes, escolha o Orca ou o T3 Code; para trocar de provedor e de modelo com frequência, o cc-switch.

## Paradev ou ccam?

O Paradev (antes chamado Superset) é um espaço de trabalho, e o ccam é um iniciador. Os dois podem dar a cada conta uma pasta própria, mostrar o uso de 5 horas e semanal de todas as contas, compartilhar configurações, extensões e servidores MCP e continuar uma conversa em outra conta. Eles diferem nestes pontos:

- **Onde você trabalha.** A ordem de contas do Paradev vale para agentes iniciados pelo Paradev: no app, nos terminais dele ou pela linha de comando dele. O ccam funciona em qualquer terminal e em scripts, inclusive no Windows.
- **No limite.** Com contas Local, o Paradev inicia novos agentes na primeira conta da sua ordem que tenha espaço, e você mesmo move uma conversa interrompida. Com contas Managed, o roteador dele tenta as contas em ordem. O ccam escolhe pelo espaço de cada conta, executa de novo jobs `claude -p` com `--fallback` e move sozinho uma sessão interrompida se você ativar o `auto_switch` (Linux, macOS).
- **Para onde vão os logins.** O formulário do Paradev para adicionar uma conta começa em **Managed**, que guarda o login no roteador do Paradev para que ele também funcione em workspaces na nuvem. As solicitações do Claude Code passam então por esse roteador, segundo as [notas para desenvolvedores do Paradev](https://github.com/ParadevAI/Paradev/blob/4e4809569259cf7e92ab67707d2b4f73b6a220aa/docs/agent-tooling.md), embora as perguntas frequentes dele digam que o Paradev nunca passa chamadas de modelo por um proxy. **Local** mantém o login no seu computador. Com o ccam, o login sempre fica no seu computador, e as solicitações vão direto para o endpoint da conta.
- **Compartilhamento.** O Paradev compartilha uma lista fixa. No ccam, você escolhe item por item e conta por conta.
- **Cadastro e telemetria.** O Paradev exige login e envia dados de uso, a menos que você desative. O ccam não tem nenhum dos dois.
- **Tudo ao redor do agente.** Worktrees, diffs, pull requests, um navegador, workspaces na nuvem e apps de celular estão no Paradev e não no ccam.

## Como elas são feitas

| Ferramenta | Escrita em | Enquanto o Claude Code roda | Copia logins de um lugar para outro | O que as contas podem compartilhar |
| --- | --- | --- | --- | --- |
| ccam | Go, um único binário estático | Nada, por padrão: o ccam se substitui pelo `claude` (no Windows, onde isso não é possível, ele espera o Claude Code terminar); com `relay` ou `auto_switch` ativado, o ccam continua rodando ao lado das sessões interativas, e com `--fallback` e `ccam agent` ele fica como processo pai | Não | Grupos: cada um define os itens que compartilha e as contas que participam dele; uma conta pode estar em vários |
| Paradev | TypeScript, um app de desktop (Electron) | O app e o serviço dele em segundo plano; as contas Managed acrescentam o roteador do Paradev | Contas Local: não; as contas Managed ficam guardadas no roteador | Uma lista fixa a partir do `~/.claude`: configurações, `CLAUDE.md`, extensões, servidores MCP, histórico |
| claude-swap | Python 3.12+, instalado com uv ou pipx | Nada com `cswap run` (no Windows, ele espera o Claude Code); o `cswap auto` e o app da barra de menus continuam rodando | Sim, quando troca o login e nas pastas do `cswap run` | Com `cswap run`: configurações, `CLAUDE.md`, skills, comandos, agentes e regras juntos, menos plugins; o histórico pode ser desativado; servidores MCP copiados a cada inicialização |
| CCS | Node.js 18+ ou Bun | O CCS fica como processo pai; os pools acrescentam um proxy local | Não, nas pastas das contas; os pools guardam os próprios logins | Compartilhado ou local, conta por conta, com histórico em grupos de contexto; servidores MCP copiados |
| clausona | TypeScript, Node.js 20+ | O `claude` simples passa por uma função de shell; o `clausona run` mantém o Node como processo pai; um processo Node fica em segundo plano depois de cada saída | Não, mas renova por conta própria os tokens das contas ociosas para ler o uso delas | Tudo, menos os arquivos de cada conta, a partir de uma conta principal; conversas opcionais; servidores adicionados com `claude mcp add` não são compartilhados |
| clauth | Rust | Com `clauth start`, o clauth fica como processo pai; o app de terminal ou o daemon dele, para a troca automática | Sim, quando troca o login | Todo o `~/.claude`, ou nada |
| CAAM | Go | Depende do modo; há um daemon opcional | Sim, nos modos cofre e shallow | Depende do modo: uma pasta, extensões escolhidas ou histórico compartilhado com configurações separadas |
| cux | Go | Um wrapper fica em volta do `claude` | Sim | Tudo: uma única pasta |
| CCSwitcher, Claude Switcher | Apps de macOS (Swift, Python) | O app da barra de menus | Sim | Tudo: uma única pasta |

## Velocidade e tamanho

Só o ccam foi medido para esta página. Os outros números são os que cada projeto publica e medem coisas diferentes, então não servem para classificar as ferramentas. Os tamanhos de download são os da versão mais recente em 26 de dezembro de 2026.

| Ferramenta | Velocidade publicada | Download |
| --- | --- | --- |
| ccam | Cerca de 4 ms a mais em cada inicialização | 4 a 5 MB |
| Paradev | – | 240 a 275 MB |
| claude-swap | – | Pacote Python; precisa do Python |
| CCS | – | Pacote npm; precisa do Node.js ou do Bun |
| clausona | Um décimo de segundo ou mais quando o próprio clausona inicia; o `claude` simples costuma iniciar a partir de um script em cache, sem ele | 1,5 MB; precisa do Node.js |
| clauth | – | 21 a 30 MB |
| CAAM | Cerca de 50 ms para trocar um login | 11 a 12 MB, compactado |
| cux | Cerca de 2 segundos para reiniciar o Claude Code na próxima conta | 6,5 a 7 MB |
| CCSwitcher | – | 7,5 MB |
| Claude Switcher | – | 16 MB |

## O que o ccam faz bem

### Os logins ficam onde o Claude Code os colocou

O ccam nunca copia um login do Claude de um lugar para outro. O login de cada conta fica na pasta dela ou, no macOS, no item do Acesso às Chaves próprio dessa pasta, e quem o renova é o Claude Code. Não existe cópia salva que possa ficar dessincronizada. Um `~/.claude` que você já tinha e registrou com `ccam import` mantém o item do Acesso às Chaves que o `claude` simples usa, então o login continua funcionando nos dois casos.

O ccam só renova um token expirado no painel e com `ccam usage --refresh`. Para um login no Acesso às Chaves do macOS, ele inicia o Claude Code por um instante e faz com que ele renove o token. Qualquer outro login o próprio ccam renova, exceto em um `~/.claude` importado: antes, ele obtém um bloqueio e se recusa a continuar enquanto aquela conta estiver em execução, não importa como o Claude Code foi iniciado (inclusive sessões em segundo plano e o daemon delas), e enquanto o próprio Claude Code estiver renovando aquele login. Assim, ele nunca troca o token de uma conta que tem uma sessão ativa.

### Por padrão, nada roda entre você e o Claude Code

O ccam lê um arquivo, verifica os links e se substitui pelo `claude` (`exec`). Por padrão, enquanto você trabalha, não existe processo do ccam, wrapper, proxy nem daemon: a entrada padrão, os sinais e o código de saída são do Claude Code, e as solicitações dele vão direto para a Anthropic. O Windows não consegue substituir um processo, então lá o ccam inicia o Claude Code no mesmo console e espera o código de saída dele, sem fazer mais nada. Com `relay = true` ou `auto_switch = true`, o ccam continua rodando da mesma forma ao lado das sessões interativas, para poder continuar uma conversa em outra conta; as solicitações do Claude Code continuam indo direto para a Anthropic.

Iniciar uma conta desse jeito acrescenta cerca de 4 ms, menos de 6 ms no percentil 95, com pico de memória de 12 MB ([`scripts/perf-check.sh`](https://github.com/jhyunwoo/ccam/blob/main/scripts/perf-check.sh) com hyperfine, 300 execuções). No mesmo notebook, só iniciar o interpretador Python leva 13 ms, e o Node.js, 31 ms, antes de qualquer programa fazer alguma coisa.

### Os grupos decidem o que é compartilhado

Servidores MCP, `settings.json`, `CLAUDE.md`, extensões (agentes, comandos, skills, plugins) e histórico de conversas são cinco itens separados. Um grupo define os itens que compartilha e as contas que fazem parte dele. Assim, duas contas de trabalho podem compartilhar o histórico em um grupo `work` enquanto uma conta pessoal fica com o próprio, e as três compartilham os mesmos servidores MCP pelo `default`. O `ccam group set work --add memory` atualiza todas as contas do grupo em um único plano; o [painel](/features/dashboard) faz o mesmo com caixas de seleção e deixa em cinza um item que uma conta já recebe de outro grupo.

- Os servidores MCP são passados com `--mcp-config` na inicialização, então, por padrão, uma inicialização nunca mexe no `.claude.json`, o arquivo que o Claude Code reescreve enquanto roda. O ccam só grava nele nos passos que avisam isso, com o bloqueio do Claude Code e com backup: no Remote Control, depois de perguntar; quando uma conta sai do compartilhamento de MCP ou volta a ele; quando o `ccam mcp` altera servidores que foram copiados para lá; quando você copia servidores do `~/.claude`; e no `ccam mcp import`. O `ccam mcp add` adiciona um servidor uma única vez para o grupo inteiro.
- Os outros itens são links para a pasta do grupo, então uma mudança feita em uma conta aparece na hora nas outras. Nada é copiado na inicialização.
- Logins, o `.claude.json` e o estado de execução nunca são compartilhados.

### Toda alteração aparece antes e tem backup

O `ccam group` e o `ccam migrate` mostram um plano e perguntam antes de mover qualquer coisa. Quando um arquivo é diferente na conta e no grupo, você escolhe: manter o do grupo, usar o seu ou mesclar o JSON. Dentro de pastas, a cópia do grupo fica, e o plano lista os arquivos diferentes. Os originais vão para `.ccam-backup/<time>/`. Uma conta removida é desconectada, e a pasta dela vai para uma lixeira. Os arquivos são substituídos com uma única renomeação, então uma gravação interrompida deixa o arquivo antigo intacto. O `--dry-run` mostra o que a inicialização, o compartilhamento, a migração, os atalhos, as atualizações e os reparos fariam. O `ccam doctor --fix` repara links quebrados e permissões.

### A mesma conversa na próxima conta

O `ccam next --auto --continue` consulta o uso de todas as contas ao mesmo tempo, abre a que tem mais espaço e continua a conversa. Com o histórico compartilhado, é a mesma conversa; sem ele, o Claude Code copia a conversa para a nova conta (`--resume <file> --fork-session`), e o ccam informa quantos tokens a primeira resposta vai ler de novo.

Quando um limite interrompe uma sessão, o hook do plugin do ccam mostra uma notificação nos terminais que aceitam uma, e o `/ccam:switch` passa a conversa adiante. Por padrão, quem decide quando trocar é você. Com o `auto_switch` ativado (Linux, macOS), o próprio ccam move a sessão, mas só depois que o Claude Code a interrompe em um limite, e só para uma conta do mesmo tipo da que ela deixa: outro assento da mesma organização ou outro plano pessoal ([detalhes](/features/auto-switch)).

Nada fica monitorando o seu uso em segundo plano e, por padrão, as escolhas por uso ficam dentro da mesma organização Team ou Enterprise, ou entre planos pessoais, desde que o ccam conheça os planos das duas contas. Assim, uma conversa da empresa não vai parar por acidente em uma conta pessoal. Com o `ccam statusline`, a linha de status sugere o comando quando uma conta chega a 90%.

Scripts não podem esperar por você, então o `ccam --fallback work -p "…"` faz a troca por eles: quando a conta atinge o limite, o mesmo comando roda de novo como a conta com mais espaço, e só a saída da execução que terminou é impressa. Uma falha que não seja de limite de uso é repassada como está. Para workers em paralelo, o `ccam pick` entrega a cada um uma conta diferente com espaço, e os dois comandos saem com o código 75 quando não sobra espaço em nenhuma conta.

### A conta certa em cada pasta

O `ccam folder work ~/code/company` faz com que toda inicialização sem nome de conta dentro dessa pasta use `work`, enquanto o resto dos seus projetos continua com a conta padrão. Essa configuração fica no mesmo `config.toml` que toda inicialização já lê, então não custa tempo nenhum.

### Um binário, downloads verificados

O ccam é um binário estático de cerca de 12 MB, sem runtime para instalar, para Linux, macOS e Windows. Os scripts de instalação (`install.sh`, `install.ps1`) e o `ccam update` conferem cada download com os checksums SHA-256 da versão, e o ccam nunca se atualiza sem perguntar. Não há telemetria: as únicas solicitações que ele faz são as consultas de uso das suas contas à Anthropic, em paralelo, com tempo limite de 3 segundos e cache de 60 segundos; as renovações de logins expirados no painel e com `ccam usage --refresh`; a verificação no GitHub que o painel faz ao abrir, para saber se há uma versão mais nova; e os downloads que você pede. Com `usage_source = "claude"`, até essas consultas passam pelo Claude Code, e o ccam não envia nenhum token.

## Onde outras ferramentas fazem mais

- O Paradev é um espaço de trabalho completo: cria worktrees, mostra diffs e pull requests, roda agentes na nuvem e tem apps de celular. O ccam só executa o Claude Code.
- claude-swap, clauth e CCSwitcher conseguem trocar o login sob uma sessão em andamento antes de a conta chegar ao limite, e o cux, por padrão, reinicia a sessão na próxima conta. O ccam troca execuções `-p` com `--fallback` e só move sozinho uma sessão interativa com o `auto_switch` ativado (Linux, macOS), e mesmo assim só depois que o Claude Code a interrompe em um limite. Fora isso, quem move a sessão é você, com uma notificação no limite e o `/ccam:switch`.
- No Windows sem o Modo de Desenvolvedor, o ccam compartilha pastas, mas não arquivos avulsos como o `settings.json` (nesse caso, o primeiro `ccam add` compartilha só servidores MCP e extensões); nessa situação, o claude-swap e o CCS copiam esses arquivos.
- CCSwitcher, Claude Switcher, claude-swap e CCS têm um app próprio na barra de menus do macOS; o menu do ccam precisa do SwiftBar.
- Paradev, CCS, clausona, CAAM, clauth, ccswap e Claude Switcher também gerenciam o Codex e outros agentes de programação.
- O clausona também ativa e desativa servidores MCP por conta (o ccam decide isso por grupo), calcula por conta própria o custo local em tokens (o ccam conta os tokens com `ccam tokens` e deixa os custos com o [ccusage](https://ccusage.com): `ccam ccusage`) e traz plugins do Claude Code que rodam frotas de workers no tmux e em outros terminais.
- CAAM, CCSwitcher e Claude Switcher podem ser instalados com o Homebrew, e clauth e CAAM assinam os checksums das versões que publicam. O ccam também é instalado com o Homebrew e verifica os checksums sem assinatura.

## Qual escolher?

Nenhuma ferramenta é a melhor para todo mundo. Para rodar várias contas do Claude Code a partir de um terminal, recomendamos o ccam, e nós o desenvolvemos, então confira as tabelas de acordo com as suas necessidades.

- **ccam**: contas lado a lado, uma configuração compartilhada, a mesma conversa na próxima conta e, por padrão, nada rodando junto com o Claude Code. Grátis, sem cadastro, no Linux, no macOS e no Windows.
- **Paradev**: vários tipos de agente em um só app de desktop, com worktrees e revisão de código, no macOS. Grátis para trabalho local; acesso remoto, apps de celular e a nuvem são pagos.
- **claude-swap, clauth ou CCSwitcher**: uma sessão em andamento que troca de conta antes do limite. O claude-swap e o clauth também podem rodar contas lado a lado; o CCSwitcher é um app da barra de menus do macOS com uma conta ativa.
- **CCS**: modelos de terceiros e locais ao lado das suas contas do Claude, e o Codex.
- **clausona, clauth ou CAAM**: contas do Codex também, gerenciadas a partir de um terminal.
- **[Aliases de shell simples](/compare/aliases)**: duas contas sem nada compartilhado.

Poder ou não usar mais de uma conta depende dos termos que valem para cada uma. Leia esses termos antes de começar.

**Assentos dos planos Team e Enterprise.** A escolha automática de conta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, a tecla `n` do painel e, depois que você o ativar, o [`auto_switch`](/features/auto-switch)) também alterna entre assentos da mesma organização Claude Team ou Enterprise, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com isso.
