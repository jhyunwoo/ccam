---
title: "O que fazer ao atingir o limite de uso do Claude Code"
description: "Espere o reinício ou continue a mesma conversa em outra conta do Claude Code na hora. Como funcionam os limites de 5 horas e semanal, passo a passo."
updated: 2026-11-29
order: 2
translation: machine
sourceHash: "3c9d6f6f4f66"
---

Quando uma conta atinge o limite de uso (que muita gente chama de rate limit), você tem duas opções: esperar o limite reiniciar ou continuar a mesma conversa agora em outra conta sua. Com o ccam, a segunda opção é um único comando: `ccam next --auto --continue`.

## Quais são os limites do Claude Code?

Nos planos Pro e Max, o Claude Code tem um [limite de sessão de 5 horas e um limite semanal](https://support.claude.com/en/articles/11145838-using-claude-code-with-your-pro-or-max-plan). Os dois são compartilhados com o Claude na web e nos apps, e o uso conta para ambos ao mesmo tempo. Quando um deles se esgota, o Claude Code [mostra uma mensagem](https://code.claude.com/docs/en/errors#youve-hit-your-session-limit) como "You've hit your session limit · resets 3:45pm". Trocar de modelo não adianta, porque os limites valem para todos os modelos.

## Opção 1: esperar o reinício

Se você tem uma conta só, espere. As versões recentes do Claude Code [esperam na sessão aberta](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset) e continuam a tarefa sozinhas assim que o limite reinicia. Dentro do Claude Code, o `/usage` mostra quanto dos limites do seu plano você já usou.

## Opção 2: continuar agora em outra conta

Se você tem uma segunda conta, pode continuar a mesma conversa na hora. Configure tudo uma vez:

```sh
curl -fsSL https://ccam.dev/install.sh | sh
ccam add personal
ccam add work
ccam group set default --add history
ccam statusline install
```

Agora a linha de status mostra a conta e o uso de 5 horas dela enquanto você trabalha, e o limite não pega você de surpresa.

Quando o limite chegar, saia do Claude Code (`/exit`) e execute:

```sh
ccam usage
```

```console
 1 personal  just now
   5-hour   ████████████████████ 100%  resets in 22m
   Weekly   ██████████████░░░░░░  68%  resets in 1d 9h
 2 work      just now
   5-hour   ██░░░░░░░░░░░░░░░░░░   8%  resets in 4h 12m
   Weekly   ████░░░░░░░░░░░░░░░░  19%  resets in 5d 2h
→ Most headroom: work   (open it with ccam next --auto)
```

Abra a conversa na conta com mais espaço:

```sh
ccam next --auto --continue
```

O Claude Code inicia como `work` com a conversa mais recente da pasta atual, incluindo tudo o que foi dito até ali. Com o histórico compartilhado (o `ccam group set default --add history` acima), as duas contas trabalham na mesma conversa. Sem ele, o Claude Code copia a conversa para `work`, e o ccam informa quantos tokens a primeira resposta vai ter que ler de novo.

Com o [plugin do ccam](/docs/install#claude-code-plugin) no Claude Code, uma sessão que para no limite mostra uma notificação e registra a janela cheia, para que o `ccam next --auto` não escolha essa conta de novo antes do reinício. O `/ccam:switch` (ou `/ccam:switch work`) anota a conversa para o `ccam next --continue`, que então continua exatamente aquela conversa.

**Assentos dos planos Team e Enterprise.** A escolha automática de conta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, a tecla `n` do painel e, depois que você o ativar, o [`auto_switch`](/features/auto-switch)) também alterna entre assentos da mesma organização Claude Team ou Enterprise, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com isso.

## O ccam troca de conta automaticamente?

Só se você ativar essa opção.

- Por padrão, o ccam não fica rodando enquanto você trabalha: ele dá lugar ao Claude Code assim que o inicia, então é você quem decide quando trocar. O `ccam next --auto` escolhe a conta com mais espaço dentro de uma mesma organização Team ou Enterprise, ou entre planos pessoais ([como o ccam escolhe](/docs/account-selection#choosing-by-usage)).
- Com `relay = true` no `config.toml`, o ccam fica rodando ao lado da sessão. Assim, o `/ccam:switch` continua a conversa sozinho e mantém as opções, o modo de permissão, o nível de esforço e o agente da sessão. Antes de levar a conversa para uma conta de outra organização, o ccam pergunta a você.
- Com `auto_switch = true` (Linux e macOS; experimental), o ccam também faz a troca por conta própria: quando o Claude Code para a sessão no limite e outra conta do mesmo tipo tem espaço, o ccam encerra a sessão e continua a conversa nessa outra conta ([condições e custos](/features/auto-switch)).

Algumas outras ferramentas trocam o login de uma sessão em andamento; [o ccam e outras ferramentas de troca de conta](/compare/account-switchers) explica a diferença.

## O que levar em conta

- Execute `ccam next --continue` na mesma pasta em que você estava trabalhando, porque as conversas ficam guardadas por pasta de projeto.
- Evite usar duas contas na mesma conversa ao mesmo tempo. O ccam avisa se você tentar.
- Sem histórico compartilhado, a conversa é copiada para a outra conta, e as duas cópias seguem caminhos separados; os checkpoints que o `/rewind` usa para restaurar o código ficam na primeira conta.
- A primeira mensagem na nova conta pode gastar mais do limite dela do que o normal, porque essa conta ainda não tem a conversa em cache. Para evitar isso, o `ccam next --continue --brief` inicia a conversa na nova conta a partir de um resumo curto.
- Os termos que valem para cada conta definem se você pode trocar de conta dessa forma.

Todas as opções estão em [Uso de todas as contas](/features/usage) e [Continuar ao atingir o limite](/features/next).
