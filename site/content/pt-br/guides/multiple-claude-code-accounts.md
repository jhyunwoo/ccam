---
title: "Usar várias contas do Claude Code no mesmo computador"
description: "Use várias contas do Claude Code lado a lado com CLAUDE_CONFIG_DIR, manualmente com aliases de shell ou automaticamente com o ccam, e troque entre elas."
updated: 2026-12-05
order: 1
translation: machine
sourceHash: "c43b5d54d15c"
---

Dê a cada conta uma pasta de configuração própria. O Claude Code descobre qual pasta usar pela variável de ambiente `CLAUDE_CONFIG_DIR`, e cada pasta guarda o próprio login, as configurações e o histórico. Assim, todas as contas continuam conectadas e você pode usá-las ao mesmo tempo. Dá para configurar isso manualmente com um alias de shell ou deixar o ccam cuidar de tudo.

## Como configurar manualmente?

É o método que a [documentação do Claude Code descreve](https://code.claude.com/docs/en/authentication#log-in-with-multiple-accounts). Adicione uma linha para cada conta extra no `~/.bashrc` ou no `~/.zshrc`:

```sh
alias claude-work='CLAUDE_CONFIG_DIR=~/.claude-work claude'
```

Abra um terminal novo e execute `claude-work`. Como a pasta é nova, o Claude Code pede que você faça login. A partir daí, `claude` é a sua primeira conta e `claude-work`, a segunda.

No Windows sem WSL, uma função do PowerShell no seu perfil (`notepad $PROFILE`) faz o mesmo:

```powershell
function claude-work { $env:CLAUDE_CONFIG_DIR = "$HOME\.claude-work"; try { claude @args } finally { Remove-Item Env:CLAUDE_CONFIG_DIR } }
```

## O que falta na abordagem com aliases?

Para duas contas, ela funciona bem. Alguns pontos a considerar:

- Cada pasta começa vazia: sem configurações, sem `CLAUDE.md`, sem servidores MCP, sem agentes nem skills. Você copia ou cria links para o que precisa e mantém as cópias sincronizadas por conta própria.
- Aliases só existem em shells interativos. Scripts, Makefiles e outros programas não os enxergam.
- Os servidores MCP ficam no `.claude.json`, junto com o login, então não basta criar um link para eles entre as pastas.
- As conversas ficam na conta em que começaram, então não dá para continuar uma conversa em outra conta.
- Não há nada que mostre o uso de todas as contas de uma vez.

## Posso trocar de conta com /login?

Pode, se você só troca de vez em quando. Digitar `/login` dentro do Claude Code [troca a conta](https://code.claude.com/docs/en/quickstart) da pasta em que você está. Só uma conta fica conectada por vez, então você precisa fazer login de novo a cada troca e não consegue usar duas contas lado a lado. Pastas separadas evitam esses dois problemas.

## Como configurar com o ccam?

O ccam automatiza a mesma ideia e acrescenta o que falta:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work --shortcut ccwork
```

Agora o `ccam personal` e o `ccam work` iniciam as duas contas, assim como o `ccwork`, o atalho que você deu à conta work. Como são programas de verdade, e não aliases, eles também funcionam em scripts. Execute só `ccam` para escolher uma conta em uma lista, e `ccam use work` para tornar uma delas a padrão.

Configurações, `CLAUDE.md`, servidores MCP e extensões são compartilhados desde o início. O `ccam next --continue` continua uma conversa na outra conta. Se você ativar o compartilhamento do histórico de conversas, as duas contas trabalham na mesma conversa em vez de em uma cópia. O `ccam usage` mostra o uso de 5 horas e o uso semanal de todas as contas de uma vez.

Se você já usa o `~/.claude`, execute `ccam import` em vez de adicionar essa conta de novo, ou `ccam migrate` para copiar as configurações, os servidores MCP e as extensões dele para o grupo compartilhado `default`.

## Como saber qual conta está em uso?

Dentro do Claude Code, o `/status` mostra a conta em que você está conectado. Com o ccam, execute `ccam statusline install` uma vez, e a linha de status passa a mostrar o tempo todo o nome da conta e o uso dela, por exemplo `[work] Opus  5h █▉░░░░░░ 24% ↻1h52m  7d ███▎░░░░ 41% ↻3d3h  Fable ▊░░░░░░░ 9% ↻3d3h`.

## Funciona no Windows e no WSL?

O Claude Code roda [nativamente no Windows e dentro do WSL](https://code.claude.com/docs/en/setup). O `CLAUDE_CONFIG_DIR` funciona nos dois, então, no Windows nativo, basta o alias ou a função do PowerShell mostrados acima. O ccam também roda nativamente no Windows: instale-o no PowerShell com `irm https://ccam.dev/install.ps1 | iex` ou, dentro do WSL, com o comando do Linux. Os atalhos viram `ccwork.exe`, e compartilhar arquivos como o `settings.json` exige o Modo de Desenvolvedor ([Instalar o ccam](/docs/install)).

## Solução de problemas

**O Claude Code pede login toda vez.** A primeira inicialização em uma pasta nova sempre pede. Se continuar pedindo, o login expirou ou foi removido: execute `ccam login work` (ou inicie o alias uma vez e faça login).

**Um servidor MCP aparece em uma conta só.** Os servidores adicionados dentro de uma sessão com `claude mcp add` pertencem a essa conta e, sem `-s user`, só àquela pasta. Para levar um deles a todas as contas, use `ccam mcp import work <server>`.

**As configurações são diferentes entre as contas.** O `ccam share work` mostra o que a conta compartilha e por meio de qual grupo; o `ccam group join default work` faz a conta compartilhar o que o `default` compartilha, depois de mostrar o que vai mudar. O `ccam doctor --fix` repara links quebrados e guarda um backup de cada arquivo que altera.

**Duas contas abrem a mesma conversa.** Evite trabalhar em uma mesma conversa com duas contas ao mesmo tempo. O ccam avisa quando você tenta fazer isso.

## Qual escolher?

Para duas contas sem nada compartilhado, um alias basta. Quando você quer configurações e servidores MCP compartilhados, mais contas, o uso de todas à vista ou continuar conversas, o ccam poupa você desse controle manual. A [comparação com aliases](/compare/aliases) lista as diferenças lado a lado, e [o ccam e outras ferramentas de troca de conta](/compare/account-switchers) trata das ferramentas que, em vez disso, trocam um único login.

Os termos que valem para cada conta definem se você pode usar mais de uma. Leia esses termos antes de começar.

**Assentos dos planos Team e Enterprise.** A escolha automática de conta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, a tecla `n` do painel e, depois que você o ativar, o [`auto_switch`](/features/auto-switch)) também alterna entre assentos da mesma organização Claude Team ou Enterprise, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com isso.
