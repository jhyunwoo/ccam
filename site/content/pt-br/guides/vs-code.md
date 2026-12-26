---
title: "Várias contas do Claude Code no VS Code"
description: "Dê a cada pasta a própria conta do Claude na extensão do Claude Code para VS Code, com um perfil do VS Code por conta do ccam. O que funciona e o que não."
updated: 2026-12-27
order: 2
translation: machine
sourceHash: "8e72ac43ccec"
---

A extensão do Claude Code para VS Code usa `~/.claude`, sejam quais forem as contas do ccam. Com um perfil do VS Code por conta, cada pasta abre com a própria conta:

- Duas janelas podem usar duas contas ao mesmo tempo.
- O VS Code lembra o perfil de cada pasta, mesmo depois de reiniciar.
- A extensão usa o login que o ccam já tem. Você não faz login de novo.

No terminal integrado do VS Code, nada disso é necessário: o `ccam work` funciona ali como em qualquer terminal.

## Como configurar

Faça isto uma vez por conta. O exemplo usa a conta `work` e a pasta `~/code/company`.

**1. Encontre a pasta da conta.** O `ccam list --json` a mostra como `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Crie um perfil do VS Code.** Abra a paleta de comandos, execute **Profiles: New Profile…**, dê ao perfil o nome `work` e copie-o do perfil padrão, para levar junto as suas extensões e configurações.

**3. Aponte o perfil para a conta.** Em uma janela que usa o novo perfil, execute **Preferences: Open User Settings (JSON)** e adicione isto, com o caminho do passo 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Escreva o caminho completo: a extensão ignora `~` e caminhos relativos. No Windows, duplique cada barra invertida: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Abra a pasta com o perfil.**

```sh
code --profile work ~/code/company
```

Você só precisa do `--profile` na primeira vez. Daí em diante, o VS Code abre essa pasta com o perfil `work`, não importa como você a abra.

**5. Confira a conta.** No painel do Claude Code, digite `/` e escolha **Status**. Ele mostra a conta com a qual você fez login.

## O que funciona ali

| | No VS Code |
| --- | --- |
| Login | O da própria conta, o mesmo do `ccam work` |
| Configurações compartilhadas, `CLAUDE.md`, skills, plugins e histórico de conversas | Sim, há links para eles na pasta da conta ([compartilhamento](/features/share)) |
| Servidores MCP compartilhados | Só depois que o ccam os copia para o `.claude.json` da conta, veja abaixo |
| Mover uma conversa para outra conta | Não. Desde a versão 2.1.347, a extensão [se recusa](https://github.com/anthropics/claude-code/issues/117760) a continuar uma conversa com outro login; ela oferece uma cópia |
| `auto_switch`, `relay`, `ccam folder` | Não, eles funcionam quando o ccam inicia o Claude Code |
| [Contas com chave de API](/features/api) | Não, o ccam passa as configurações delas quando inicia o Claude Code |

**Servidores MCP.** Normalmente, o ccam passa os servidores compartilhados quando inicia o Claude Code, mas aqui quem o inicia é o VS Code. Coloque `mcp_strategy = "sync"` no início do `~/.config/ccam/config.toml` e feche as janelas do VS Code e as sessões dessa conta, porque o ccam não grava em uma conta em uso. Depois, execute `ccam work` uma vez: o ccam copia os servidores compartilhados para o `.claude.json` da conta. Faça o mesmo sempre que mudar os servidores compartilhados.

## O que evitar

- **Switch account na extensão.** Isso faz login com outra conta na própria pasta, então o `ccam work` também passa a usar essa conta. Em vez disso, abra uma pasta com outro perfil.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** Parece funcionar. Mas toda pasta que você abrir depois no mesmo VS Code também recebe essa conta, e, depois de reiniciar, a conta some.
- **`claudeCode.claudeProcessWrapper`.** Com um wrapper, as sessões iniciam no modo de permissão padrão, e a extensão não consegue mais excluir sessões nem ler o terminal.
- **O `.vscode/settings.json` do projeto.** O VS Code ignora `claudeCode.environmentVariables` ali.

Verificado com o VS Code 1.151 e a extensão do Claude Code 2.1.358 no macOS.
