import { atom, read, update } from 'claude-code'
import type { EngineInterface, ProcessRunResult, Register, Timer } from 'claude-code'

import type { CcamAgent } from '../types'

const PANE = 'ccam-agents'
const TITLE = 'ccam agents'
const PERIOD = 2000
// After ccam turns out missing or too old to list agents.
const SLOW_PERIOD = 60_000
const MAX_SESSIONS = 20

const agents = atom({ plugin: 'ccam-agents', key: 'agents' } as const, [])
const sessions = atom({ plugin: 'ccam-agents', key: 'sessions' } as const, [])
const error = atom({ plugin: 'ccam-agents', key: 'error' } as const, '')
const autoOpened = atom({ plugin: 'ccam-agents', key: 'autoOpened' } as const, false)

const isLive = (one: CcamAgent) => one.state === 'running' || one.state === 'waiting'

const twoDigits = (n: number) => String(n).padStart(2, '0')

// How long the agent ran (until now while it runs), as 42s, 2m10s or 1h05m;
// "-" for one that ended without writing when.
const elapsed = (one: CcamAgent, now: number) => {
  const end = one.ended_at !== '' ? Date.parse(one.ended_at) : isLive(one) ? now : NaN
  const seconds = Math.max(0, Math.floor((end - Date.parse(one.started_at)) / 1000))
  if (Number.isNaN(seconds)) {
    return '-'
  }
  if (seconds < 60) {
    return `${seconds}s`
  }
  if (seconds < 3600) {
    return `${Math.floor(seconds / 60)}m${twoDigits(seconds % 60)}s`
  }

  return `${Math.floor(seconds / 3600)}h${twoDigits(Math.floor(seconds / 60) % 60)}m`
}

// The first line of a failure's stderr with control characters dropped, so
// the pane never draws an escape sequence.
const firstLine = (text: string) =>
  (text.split('\n').find(line => line.trim() !== '') ?? '')
    .replace(/[\u0000-\u001f\u007f-\u009f]/g, '')
    .trim()

const parse = (stdout: string): CcamAgent[] | undefined => {
  try {
    const value: unknown = JSON.parse(stdout)

    return Array.isArray(value) ? (value as CcamAgent[]) : undefined
  } catch {
    return undefined
  }
}

const setError = async ($: EngineInterface, text: string) => {
  if ((await read($, error)) !== text) {
    await update($, error, () => text)
  }
}

// The poll's own bookkeeping, which nothing draws.
let timer: Timer | undefined
let period = 0
let isPolling = false
// null until this copy of the module has set the status once.
let shownStatus: string | undefined | null = null

const schedule = ($: EngineInterface, ms: number) => {
  if (ms === period) {
    return
  }
  timer?.cancel()
  period = ms
  timer = $.clock.every(ms, () => void poll($))
}

const poll = async ($: EngineInterface) => {
  if (isPolling) {
    return
  }
  isPolling = true
  try {
    schedule($, await look($))
  } finally {
    isPolling = false
  }
}

// Asks ccam for this session's agents and answers the wait until the next
// look.
const look = async ($: EngineInterface): Promise<number> => {
  // A headless claude -p draws nowhere, and a desktop session may attach a
  // surface later, so every look asks again.
  if ((await $.session.surfaces()).length === 0) {
    return PERIOD
  }
  const { transcriptPath } = await $.session.info()
  const id = (transcriptPath.split(/[\\/]/).pop() ?? '').replace(/\.jsonl$/, '')
  if (id === '') {
    return PERIOD
  }
  // /clear and /resume change the id: keep asking for the earlier ones too.
  let ids = await read($, sessions)
  if (!ids.includes(id)) {
    ids = [...ids, id].slice(-MAX_SESSIONS)
    await update($, sessions, () => ids)
  }

  let ran: ProcessRunResult
  try {
    ran = await $.process.run([
      'ccam', 'agent', '--list', ...ids.flatMap(one => ['--session', one]), '--json',
    ])
  } catch {
    await setError($, 'ccam was not found on the PATH.')
    return SLOW_PERIOD
  }
  if (ran.exitCode !== 0) {
    if (ran.stderr.includes('unknown flag: --list')) {
      await setError($, 'This needs a newer ccam: run ccam update.')
      return SLOW_PERIOD
    }
    await setError(
      $,
      `ccam agent --list failed: ${firstLine(ran.stderr) || `exit code ${ran.exitCode}`}`,
    )
    return PERIOD
  }
  const list = parse(ran.stdout)
  if (list === undefined) {
    await setError($, 'ccam agent --list did not print a JSON list.')
    return PERIOD
  }

  await setError($, '')
  if (JSON.stringify(list) !== JSON.stringify(await read($, agents))) {
    await update($, agents, () => list)
  }
  if (list.length > 0 && !(await read($, autoOpened))) {
    await update($, autoOpened, () => true)
    // Not awaited: an open nobody asked for may wait for a wide terminal.
    void $.ui.open({ id: PANE, title: TITLE }).catch(() => undefined)
  }
  const running = list.filter(one => one.state === 'running').length
  const status =
    running === 0 ? undefined : `ccam: ${running} ${running === 1 ? 'agent' : 'agents'} running`
  if (status !== shownStatus) {
    $.ui.status(status)
    shownStatus = status
  }
  // A running agent's time moves on.
  if (list.some(isLive)) {
    $.ui.invalidate('ui.render')
  }

  return PERIOD
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    schedule($, PERIOD)
    await $.command.register({
      name: 'ccam-agents',
      description: 'Show the ccam agents this session started and the account each runs as',
    })

    return next(e)
  })

  on('command.run', { command: 'ccam-agents' }, async $ => {
    await $.ui.open({ id: PANE, title: TITLE })

    return { text: 'Opened the ccam agents pane.' }
  })

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) => {
    const { Box, Text } = $.ui.resolve(e)
    const [list, problem, now] = await Promise.all([
      read($, agents),
      read($, error),
      $.clock.now(),
    ])
    const room = Math.max(1, (e.viewport?.rows ?? 24) - 4 - (problem === '' ? 0 : 1))
    const rows = [...list]
      .sort((a, b) => Date.parse(b.started_at) - Date.parse(a.started_at))
      .slice(0, room)
      .map(one => ({ one, cells: [one.state, one.account, elapsed(one, now)] }))
    const widths = [0, 1, 2].map(i => Math.max(0, ...rows.map(row => row.cells[i]?.length ?? 0)))
    const line = ({ one, cells }: (typeof rows)[number]) => {
      const title =
        one.state === 'moved' && one.moved_to !== '' ? `${one.title} → ${one.moved_to}` : one.title

      return [...cells.map((cell, i) => cell.padEnd(widths[i] ?? 0)), title].join('  ').trimEnd()
    }

    return (
      <Box flexDirection="column">
        {problem !== '' && <Text color="warning">{problem}</Text>}
        {rows.length === 0 && <Text dimColor>No ccam agents in this session yet.</Text>}
        {rows.map(row => (
          <Text dimColor={!isLive(row.one)} wrap="truncate-end">
            {line(row)}
          </Text>
        ))}
      </Box>
    )
  })
}
