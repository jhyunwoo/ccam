---
title: "Escolher uma conta para scripts"
description: "O ccam pick entrega a um script a conta com mais espaço, dá contas diferentes a workers iniciados juntos e sai com o código 75 quando nenhuma tem espaço."
updated: 2026-12-26
order: 13
translation: machine
sourceHash: "7a4df80bbca1"
---

O `ccam pick` imprime o nome da conta logada que tem mais espaço, para que um script inicie o Claude Code com ela. Workers iniciados ao mesmo tempo recebem, cada um, uma conta diferente enquanto houver contas suficientes com espaço; assim, um lote de jobs `claude -p` se distribui pelas suas contas em vez de esgotar uma só.

## Uso

### Iniciar um job na conta escolhida

```sh
ccam "$(ccam pick)" -p "fix the failing tests"
```

O `ccam pick` imprime só o nome da conta, então `ccam "$(ccam pick)"` inicia o Claude Code como essa conta. Códigos de saída: `0`, com um nome na saída padrão; `75` (`EX_TEMPFAIL`), quando nenhuma conta tem espaço ou nenhuma está logada; e `1`, para outros erros, como uma opção inválida. Em um script, verifique o código `75` ou deixe o job esperar com `--wait` (veja abaixo).

**Assentos dos planos Team e Enterprise.** A escolha automática de conta (`ccam next`, `--fallback`, `ccam pick`, `ccam agent`, a tecla `n` do painel e, depois que você o ativar, o [`auto_switch`](/features/auto-switch)) também alterna entre assentos da mesma organização Claude Team ou Enterprise, o que pode violar os termos da Anthropic. Leia as [perguntas frequentes](/docs/faq#am-i-allowed-to-use-several-claude-code-accounts) e consulte a sua organização e a Anthropic antes de contar com isso.

### Distribuir jobs em paralelo

```sh
for task in parse lint docs; do
  ccam "$(ccam pick)" -p "do the $task task" > "$task.json" &
done; wait
```

Cada `ccam pick` guarda a escolha por 2 minutos, e a escolha seguinte deixa essa conta de fora enquanto outras tiverem espaço. Por isso, os três jobs acima começam em três contas diferentes quando três contas têm espaço ([Como funciona](#how-it-works)).

### Ver por que uma conta foi escolhida

```sh
ccam pick --json
```

O `--json` imprime a conta, o uso de 5 horas e o uso semanal dela, de onde vêm os números e por que ela foi escolhida:

```console
$ ccam pick --json
{
  "name": "work",
  "slot": 2,
  "email": "dev@company.com",
  "five_hour": { "percent": 12, "resets_at": "2026-10-20T15:10:00Z", "known": true },
  "weekly": { "percent": 41, "resets_at": "2026-10-24T09:00:00Z", "known": true },
  "source": "live",
  "reason": "12% of its 5 hours used, the least"
}
```

### Mudar a forma de escolher

```sh
ccam pick --model opus
ccam pick --max-usage 80 --strategy expiring
ccam pick --strategy balance
ccam pick --cross-org
```

- `--model <model>`: leva em conta também a janela semanal desse modelo, como `opus`, para que uma conta que já gastou a cota de Opus não seja escolhida para um job de Opus.
- `--max-usage <1-100>`: as contas abaixo desse uso vêm primeiro. Sem essa opção, vale o `auto_max_usage` e, se ele não estiver definido, 100.
- `--strategy headroom|expiring|expiring-weekly|balance`: o `headroom` fica com o menor uso semanal entre as contas que estão a até 3 pontos do menor uso de 5 horas; o `expiring`, com o reinício de 5 horas mais próximo; o `expiring-weekly`, com o reinício semanal mais próximo; e o `balance`, com a maior cota semanal restante por dia, dando preferência às contas com menos sessões em execução. Sem essa opção, vale o `auto_strategy` e, se ele não estiver definido, `headroom`.
- `--cross-org`: escolhe também contas de outras organizações. Sem essa opção, quem decide é o `cross_org`, que fica desativado a menos que você o defina.

O `ccam --dry-run pick` escolhe da mesma forma, mas não registra a escolha, então a próxima escolha pode cair na mesma conta.

### Quando nenhuma conta tem espaço

```sh
ccam pick --wait=2h
ccam --fallback "$(ccam pick)" -p "…"
```

Com `--wait`, em vez de sair com o código 75, o comando espera a primeira conta reiniciar, por no máximo 5 horas ou pelo tempo que você informar. O valor vem depois do `=`: `--wait 30m` é recusado com a dica `--wait takes its value after '=': --wait=30m`.

Se a conta atingir o limite durante o job, o `--fallback` antes do nome da conta executa o job de novo como outra conta ([Executar de novo no limite](/features/next#run-again-at-the-limit)).

## Como funciona

1. O ccam lista as contas logadas (contas com chave de API e logins do Console não têm limites e ficam de fora) que estão na organização da conta que esta pasta iniciaria (veja [organizações](/docs/account-selection#staying-in-one-organization)). Uma pasta logada na mesma conta do Claude que essa conta também fica de fora.
2. Obtém um bloqueio (`~/.local/state/ccam/picks.lock`), para que escolhas simultâneas aconteçam uma depois da outra.
3. Consulta o uso de todas as contas ao mesmo tempo, do mesmo jeito que o `ccam usage`, com o cache de 60 segundos. Uma janela que o Claude Code relatou como cheia vale 100% até o reinício ([o registro de limite](/features/usage#the-limit-record)), então uma conta que acabou de atingir o limite fica de fora mesmo que os números salvos dela ainda mostrem espaço.
4. As contas escolhidas nos últimos 2 minutos, seja pelo `ccam pick`, pelo `ccam agent` ou pelo [`auto_switch`](/features/auto-switch) ao mover uma sessão para elas (`~/.local/state/ccam/picks/<name>`; uma escolha com horário no futuro não conta), saem da disputa primeiro, e as [regras de escolha](/docs/account-selection#choosing-by-usage) do `ccam next --auto` decidem entre as restantes: primeiro as que estão abaixo de `auto_max_usage`, conforme a estratégia, e nunca uma conta em 100%. Se isso deixar de fora a conta que as regras escolheriam, o `reason` do `--json` avisa: `30% of its 5 hours used; work was picked a moment ago`.
5. Se todas as contas com espaço tiverem sido escolhidas há pouco, os próximos workers vão para onde sobra mais espaço para cada um: o ccam divide o espaço de uma conta (até `auto_max_usage`) pelo número de workers enviados a ela nos últimos 2 minutos, incluindo o novo. Com 80, 80 e 40 pontos de espaço, dez workers se dividem em 4, 4 e 2.
6. A escolha é registrada, o bloqueio é liberado e só então o nome é impresso.

Esse intervalo de 2 minutos é importante porque o uso de um job novo demora um pouco para aparecer nos números: sem ele, cinco workers iniciados juntos veriam todos a mesma conta como a de mais espaço.

## Segurança e casos especiais

- O `ccam pick` só lê o uso e grava o horário da escolha; ele nunca renova nem lê tokens além do que o `ccam usage` já faz.
- Uma escolha não reserva a conta. Passados 2 minutos, dois scripts ainda podem começar na mesma conta; use `--fallback` para se recuperar quando essa conta atingir o limite.
- A espera com `--wait` não segura nenhum bloqueio, então outras escolhas continuam acontecendo enquanto isso.
- O `ccam pick` não devolve simplesmente a conta definida para a pasta com o [`ccam folder`](/features/folder): ele escolhe pelo uso e só usa a conta da pasta para saber em qual organização ficar.

## Relacionados

- [Como o ccam escolhe uma conta](/docs/account-selection)
- [Executar de novo no limite](/features/next#run-again-at-the-limit)
- [Subagentes em outras contas](/features/agent)
- [Uso de todas as contas](/features/usage)
- [Contas com chave de API](/features/api)
