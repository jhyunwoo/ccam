import { atom, read, update } from 'claude-code'
import type {
  AgentReportInput,
  AgentSpawnInput,
  AgentStatus,
  EngineInterface,
  ProcessRunResult,
  Register,
  Timer,
} from 'claude-code'

import type { CcamAgent, NativeRun } from '../types'
import { isLive, layout } from './flow'

const PANE = 'ccam-agents'
const TITLE = 'ccam agents'
const PERIOD = 2000
// Each run of ccam costs the computer a process, in every open session, so
// most looks leave it out: with a ccam that marks which sessions' agents
// changed, all until the mark changes (a look at a file, no process). As an
// agent that was killed leaves no mark, ccam is still asked every 10 s while
// one is live, and every 5 min otherwise, in case a mark went unwritten.
const MARKED_LIVE_LOOKS = 4
const MARKED_IDLE_LOOKS = 149
// With an older ccam: every 2 s while an agent is live, else every 10 s.
const IDLE_LOOKS = 4
// After ccam turns out missing or too old to list agents.
const SLOW_PERIOD = 60_000
// While a run is live: the spinner, the elapsed times and the bar heads move.
const REDRAW_PERIOD = 1000
const MAX_SESSIONS = 20
const MAX_RUNS = 100
const MAX_SPANS = 200

const agents = atom({ plugin: 'ccam-agents', key: 'agents' } as const, [])
const sessions = atom({ plugin: 'ccam-agents', key: 'sessions' } as const, [])
const error = atom({ plugin: 'ccam-agents', key: 'error' } as const, '')
const autoOpened = atom({ plugin: 'ccam-agents', key: 'autoOpened' } as const, false)
const runs = atom({ plugin: 'ccam-agents', key: 'runs' } as const, [])
const spans = atom({ plugin: 'ccam-agents', key: 'spans' } as const, [])

const ENDS = { completed: 'done', failed: 'failed', stopped: 'stopped' } as const

// The first line of a failure's stderr with control characters dropped, so
// the pane never draws an escape sequence.
const firstLine = (text: string) =>
  (text.split('\n').find(line => line.trim() !== '') ?? '')
    .replace(/[\u0000-\u001f\u007f-\u009f]/g, '')
    .trim()

// What ccam printed: the list, and with --marks the folder of the marks.
type Listing = { marks: string; agents: CcamAgent[] }

const parse = (stdout: string): Listing | undefined => {
  try {
    const value = JSON.parse(stdout) as CcamAgent[] | Partial<Listing> | null
    if (Array.isArray(value)) {
      return { marks: '', agents: value }
    }

    return Array.isArray(value?.agents)
      ? { marks: value.marks ?? '', agents: value.agents }
      : undefined
  } catch {
    return undefined
  }
}

// The session's account: the caller of its newest ccam agent that names one.
const accountOf = (list: readonly CcamAgent[]) =>
  list
    .filter(one => one.caller !== '')
    .sort((a, b) => Date.parse(a.started_at) - Date.parse(b.started_at))
    .at(-1)?.caller ?? ''

// The key of an agent's newest run; runs are kept in start order.
const newest = (list: readonly NativeRun[], agentId: string | undefined) =>
  agentId === undefined ? undefined : list.findLast(run => run.agentId === agentId)?.key

// What $.agent.list() says of a live run's agent: the state it ended in, or
// undefined while it may still run.
const endOf = (status: AgentStatus | undefined): NativeRun['state'] | undefined =>
  status === undefined || status === 'killed'
    ? 'stopped'
    : status === 'failed'
      ? 'failed'
      : status === 'completed'
        ? 'done'
        : undefined

const setError = async ($: EngineInterface, text: string) => {
  if ((await read($, error)) !== text) {
    await update($, error, () => text)
  }
}

// The poll's own bookkeeping, which nothing draws.
let timer: Timer | undefined
let period = 0
let isPolling = false
// How many more looks leave ccam out.
let idle = 0
// Where ccam marks the sessions whose agents changed, '' until it has said.
let marks = ''
// The marks of this session's ids as they were before ccam was last asked.
let seen = ''
// This ccam is older than the marks.
let isUnmarked = false
// null until this copy of the module has set the status once.
let shownStatus: string | undefined | null = null
let redraw: Timer | undefined

const stopRedraw = () => {
  redraw?.cancel()
  redraw = undefined
}

// The status entry, the pane's one unasked open and the redraw timer, from
// what is stored now.
const refresh = async ($: EngineInterface) => {
  const [list, native] = await Promise.all([read($, agents), read($, runs)])
  const running =
    list.filter(one => one.state === 'running').length +
    native.filter(run => isLive(run.state)).length
  const status =
    running === 0 ? undefined : `ccam: ${running} ${running === 1 ? 'agent' : 'agents'} running`
  if (status !== shownStatus) {
    $.ui.status(status)
    shownStatus = status
  }
  if (list.length + native.length > 0 && !(await read($, autoOpened))) {
    // Another refresh may be at the same place: only the first write opens.
    let isFirst = false
    await update($, autoOpened, was => {
      isFirst = !was
      return true
    })
    if (isFirst) {
      // Not awaited: an open nobody asked for may wait for a wide terminal.
      void $.ui.open({ id: PANE, title: TITLE }).catch(() => undefined)
    }
  }
  const live = list.some(one => isLive(one.state)) || native.some(run => isLive(run.state))
  const isPlaced = live && (await $.ui.panes()).some(pane => pane.id === PANE && pane.isPlaced)
  // Nothing awaited from here on, so two refreshes never start two timers.
  if (isPlaced) {
    redraw ??= $.clock.every(REDRAW_PERIOD, () => $.ui.invalidate('ui.render'))
  } else {
    stopRedraw()
  }
}

// Records a subagent run the main session or a subagent started.
const spawned = async ($: EngineInterface, e: AgentSpawnInput, agentId: string) => {
  const { subagentType, description, parentAgentId, resume } = e
  const now = await $.clock.now()
  await update($, runs, list => {
    const last = newest(list, agentId)
    const n = last === undefined ? 1 : Number(last.slice(last.lastIndexOf('#') + 1)) + 1
    const run: NativeRun = {
      key: `${agentId}#${n}`,
      agentId,
      parentKey: newest(list, resume?.agentId) ?? newest(list, parentAgentId) ?? '',
      resumed: resume !== undefined,
      type: subagentType,
      description,
      state: 'running',
      startedAt: now,
      endedAt: 0,
    }

    // The sort is stable: runs that started at once keep their order.
    return [...list, run].sort((a, b) => a.startedAt - b.startedAt).slice(-MAX_RUNS)
  })
  await refresh($)
}

// Ends an agent's newest run as its report says; an end time already set
// stays.
const reported = async (
  $: EngineInterface,
  agentId: string,
  status: AgentReportInput['status'],
) => {
  const now = await $.clock.now()
  await update($, runs, list => {
    const key = newest(list, agentId)

    return list.map(run =>
      run.key !== key
        ? run
        : { ...run, state: ENDS[status], endedAt: run.endedAt > 0 ? run.endedAt : now },
    )
  })
  await refresh($)
}

// Opens a span as a main session turn starts, or closes the open one as it
// ends.
const turned = async ($: EngineInterface, isStart: boolean) => {
  const now = await $.clock.now()
  await update($, spans, list =>
    isStart
      ? [...list, { start: now, end: 0 }].slice(-MAX_SPANS)
      : list.map(span => (span.end === 0 ? { ...span, end: now } : span)),
  )
  await refresh($)
}

// Ends the live runs whose agent ended without a report (an interrupt, a
// killed background agent, a reload mid-run), so none stays live forever.
const reconcile = async ($: EngineInterface) => {
  const now = await $.clock.now()
  // Read before the list is asked for, so a run recorded meanwhile is left.
  // A run younger than a poll is left too: a resume keeps its agentId, and
  // the list may still say how the earlier run ended.
  const live = (await read($, runs)).filter(
    run => isLive(run.state) && now - run.startedAt >= PERIOD,
  )
  if (live.length === 0) {
    return
  }
  const status = new Map((await $.agent.list()).map(one => [one.id, one.status]))
  const ends = new Map(
    live.flatMap(run => {
      const state = endOf(status.get(run.agentId))

      return state === undefined ? [] : [[run.key, state] as const]
    }),
  )
  if (ends.size === 0) {
    return
  }
  await update($, runs, list =>
    list.map(run => {
      const state = ends.get(run.key)

      // A report that came meanwhile stands.
      return state === undefined || !isLive(run.state) ? run : { ...run, state, endedAt: now }
    }),
  )
}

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

// Ends vanished subagent runs, asks ccam for this session's agents and
// answers the wait until the next look.
const look = async ($: EngineInterface): Promise<number> => {
  // A headless claude -p draws nowhere, and a desktop session may attach a
  // surface later, so every look asks again.
  if ((await $.session.surfaces()).length === 0) {
    stopRedraw()
    idle = 0
    return PERIOD
  }
  // A failed check or refresh waits for the next look; ccam is still asked
  // and its answer still sets the wait.
  await reconcile($).catch(() => undefined)
  try {
    return await askCcam($)
  } finally {
    await refresh($).catch(() => undefined)
  }
}

// Leaves ccam out of the next looks, by whether an agent in list is live.
const rest = (list: readonly CcamAgent[]) => {
  const live = list.some(one => isLive(one.state))
  idle =
    marks === '' ? (live ? 0 : IDLE_LOOKS) : live ? MARKED_LIVE_LOOKS : MARKED_IDLE_LOOKS
}

// The marks of ids as they stand; a session without agents has none. Where
// they cannot be looked at, ccam is asked as if it left none.
const marksOf = async ($: EngineInterface, ids: readonly string[]) => {
  if (marks === '') {
    return seen
  }
  try {
    const found = await Promise.all(
      ids.map(async id => {
        try {
          const { mtimeMs, size } = await $.fs.stat(`${marks}/${id}`)

          return `${id} ${mtimeMs} ${size};`
        } catch (failure) {
          if (/ failed: ENOENT$/.test(String(failure))) {
            return ''
          }
          throw failure
        }
      }),
    )

    return found.join('')
  } catch {
    marks = ''
    idle = Math.min(idle, IDLE_LOOKS)

    return seen
  }
}

const runList = ($: EngineInterface, ids: readonly string[]) =>
  $.process.run([
    'ccam', 'agent', '--list', ...ids.flatMap(one => ['--session', one]), '--json',
    ...(isUnmarked ? [] : ['--marks']),
  ])

const askCcam = async ($: EngineInterface): Promise<number> => {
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
    idle = 0
  }
  // Taken before ccam reads the records: a change in between shows next time.
  const current = await marksOf($, ids)
  if (idle > 0 && current === seen) {
    idle--
    return PERIOD
  }
  seen = current
  // Asked again at the next look unless ccam answers (rest).
  idle = 0

  let ran: ProcessRunResult
  try {
    ran = await runList($, ids)
    if (ran.exitCode !== 0 && ran.stderr.includes('unknown flag: --marks')) {
      isUnmarked = true
      ran = await runList($, ids)
    }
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
    marks = ''
    rest(await read($, agents))
    return PERIOD
  }
  const listing = parse(ran.stdout)
  if (listing === undefined) {
    await setError($, 'ccam agent --list did not print a JSON list.')
    marks = ''
    rest(await read($, agents))
    return PERIOD
  }

  await setError($, '')
  if (JSON.stringify(listing.agents) !== JSON.stringify(await read($, agents))) {
    await update($, agents, () => listing.agents)
  }
  marks = listing.marks
  rest(listing.agents)

  return PERIOD
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    schedule($, PERIOD)
    await $.command.register({
      name: 'ccam-agents',
      description:
        'Show the agents this session started: ccam agents on other accounts and Claude Code subagents',
    })

    return next(e)
  })

  // The agent and turn hooks only observe: they return what next returns,
  // and their own work runs unawaited, its failures dropped.
  on('agent.spawn', async ($, e, next) => {
    const result = await next(e)
    // Teammates idle between turns and workflow agents are not listed, so
    // neither gets a row.
    if (result.agentId !== undefined && !e.isTeammate && !e.workflow) {
      void spawned($, e, result.agentId).catch(() => undefined)
    }

    return result
  })

  on('agent.report', async ($, e, next) => {
    const result = await next(e)
    void reported($, e.agentId, e.status).catch(() => undefined)

    return result
  })

  // A turn with an agentId is a subagent's.
  on('turn.start', async ($, e, next) => {
    if (e.agentId === undefined) {
      void turned($, true).catch(() => undefined)
    }

    return next(e)
  })

  on('turn.complete', async ($, e, next) => {
    if (e.agentId === undefined) {
      void turned($, false).catch(() => undefined)
    }

    return next(e)
  })

  on('command.run', { command: 'ccam-agents' }, async $ => {
    await $.ui.open({ id: PANE, title: TITLE })

    return { text: 'Opened the ccam agents pane.' }
  })

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) => {
    const { Box, Text } = $.ui.resolve(e)
    const [ccam, native, turns, problem, now] = await Promise.all([
      read($, agents),
      read($, runs),
      read($, spans),
      read($, error),
      $.clock.now(),
    ])
    const lines = layout({
      ccam,
      runs: native,
      spans: turns,
      account: accountOf(ccam),
      now,
      columns: e.props.bodyColumns,
      // The body's room; an engine that does not give it, the viewport's
      // rows less the frame's.
      rows: Math.max(
        1,
        (e.props.scroll?.bodyRows ?? (e.viewport?.rows ?? 24) - 4) - (problem === '' ? 0 : 1),
      ),
    }).map(line => (
      <Text wrap="truncate-end" mono>
        {line.map(piece => (
          <Text color={piece.color} dimColor={piece.dim}>
            {piece.text}
          </Text>
        ))}
      </Text>
    ))

    return (
      <Box flexDirection="column">
        {problem !== '' && <Text color="warning">{problem}</Text>}
        {lines[0]}
        {ccam.length === 0 && native.length === 0 && (
          <Text dimColor>No agents in this session yet.</Text>
        )}
        {lines.slice(1)}
      </Box>
    )
  })
}
