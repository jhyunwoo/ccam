import { expect, mock, test } from 'claude-code/testing'
import type { On, RenderSurface } from 'claude-code'

import type { CcamAgent } from '../types'

const SURFACES = ['terminal', 'desktop'] as const
const START = { cwd: '/repo', surface: 'terminal', isInteractive: true } as const

const PANE = {
  plugin: 'ccam-agents',
  component: 'Pane',
  requestId: 'ccam-agents',
  props: {
    title: 'ccam agents',
    isFocused: false,
    bodyColumns: 80,
    placement: 'dock',
    scroll: { offset: 0, bodyRows: 20 },
    view: {},
  },
  viewport: { columns: 120, rows: 30 },
} as const

type Answer = { exitCode: number; stdout: string; stderr: string } | 'missing'

const listing = (agents: CcamAgent[]): Answer => ({
  exitCode: 0,
  stdout: `${JSON.stringify(agents, null, 2)}\n`,
  stderr: '',
})

const agent = (fields: Partial<CcamAgent>): CcamAgent => ({
  session_id: 'a-1',
  account: 'work',
  caller: 'home',
  caller_session: 's-1',
  title: 'Task 3: add parser tests',
  cwd: '/repo',
  state: 'running',
  moved_to: '',
  started_at: '2026-12-05T09:57:50Z',
  ended_at: '',
  ...fields,
})

// The engine beneath the plugin, and the ccam it runs. The first poll comes
// at 10:00:00, so an agent started at 09:57:50 has run 2m10s by then.
const engine = (on: On) => {
  const clock = mock.clock(on, { now: Date.parse('2026-12-05T09:59:58Z') })
  const world = {
    transcriptPath: '/home/me/.claude/projects/-repo/s-1.jsonl',
    surfaces: ['terminal'] as RenderSurface[],
    answer: listing([]),
    lateMs: 0,
    runs: [] as (readonly string[])[],
    opens: [] as string[],
    statuses: [] as (string | undefined)[],
    noise: [] as string[],
  }
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('session.surfaces', () => ({ value: world.surfaces }))
  on('session.info', () => ({
    value: { transcriptPath: world.transcriptPath },
  }))
  on('process.run', async (_, e) => {
    world.runs.push(e.argv)
    const answer = world.answer
    if (world.lateMs > 0) {
      await clock.sleep(world.lateMs)
    }
    if (answer === 'missing') {
      throw new Error('spawn ccam ENOENT')
    }

    return {
      value: { ...answer, isStdoutTruncated: false, isStderrTruncated: false },
    }
  })
  on('ui.open', (_, e) => {
    world.opens.push(e.id)

    return { value: { isPlaced: true } }
  })
  on('ui.status', (_, e) => {
    world.statuses.push(e.text)

    return { value: undefined }
  })
  on('ui.toast', (_, e) => {
    world.noise.push(e.text)

    return { value: undefined }
  })
  on('ui.log', (_, e) => {
    world.noise.push(e.text)

    return { value: undefined }
  })

  return { clock, world }
}

test("lists this session's agents on every surface", async ($, on) => {
  const { clock, world } = engine(on)
  world.answer = listing([agent({})])
  await $.session.start(START)
  await clock.advance(2000)

  expect(world.runs).toEqual([
    ['ccam', 'agent', '--list', '--session', 's-1', '--json'],
  ])
  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const row = await ui.find({
      type: 'Text',
      text: /running.*work.*Task 3: add parser tests/,
    })
    expect(row?.text).toBe('running  work  2m10s  Task 3: add parser tests')
    await ui.unmount()
  }
})

test('opens the pane once at the first agent', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await clock.advance(2000)
  expect(world.opens).toEqual([])

  world.answer = listing([agent({})])
  await clock.advance(2000)
  expect(world.opens).toEqual(['ccam-agents'])

  await clock.advance(2000)
  expect(world.opens).toEqual(['ccam-agents'])
})

test('status line counts running agents', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  const done = { state: 'done', ended_at: '2026-12-05T09:59:00Z' }

  world.answer = listing([agent({}), agent({ session_id: 'a-2' })])
  await clock.advance(2000)
  world.answer = listing([agent({}), agent({ session_id: 'a-2', ...done })])
  await clock.advance(2000)
  world.answer = listing([
    agent({ ...done }),
    agent({ session_id: 'a-2', ...done }),
  ])
  await clock.advance(2000)

  expect(world.statuses).toEqual([
    'ccam: 2 agents running',
    'ccam: 1 agent running',
    undefined,
  ])
})

test('remembers earlier session ids', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await clock.advance(2000)
  world.transcriptPath = '/home/me/.claude/projects/-repo/s-2.jsonl'
  await clock.advance(2000)

  expect(world.runs.at(-1)).toEqual([
    'ccam', 'agent', '--list', '--session', 's-1', '--session', 's-2', '--json',
  ])

  // At most 20 are kept: s-1 and s-2 give way to s-3 ... s-22.
  for (let n = 3; n <= 22; n++) {
    world.transcriptPath = `/home/me/.claude/projects/-repo/s-${n}.jsonl`
    await clock.advance(2000)
  }
  const sessions = world.runs.at(-1)?.filter((_, i, argv) => argv[i - 1] === '--session')
  expect(sessions).toHaveLength(20)
  expect(sessions?.[0]).toBe('s-3')
  expect(sessions?.at(-1)).toBe('s-22')
})

test('old ccam slows the poll and says so', async ($, on) => {
  const { clock, world } = engine(on)
  world.answer = { exitCode: 1, stdout: '', stderr: 'ccam: unknown flag: --list\n' }
  await $.session.start(START)
  await clock.advance(2000)

  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const line = await ui.find({ type: 'Text', text: /newer ccam/ })
    expect(line?.text).toBe('This needs a newer ccam: run ccam update.')
    await ui.unmount()
  }
  expect(world.noise).toEqual([])

  await clock.advance(59_999)
  expect(world.runs).toHaveLength(1)
  world.answer = listing([])
  await clock.advance(1)
  expect(world.runs).toHaveLength(2)

  // Once ccam answers, the line goes and the poll is back to every 2 s.
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  expect(await ui.find({ type: 'Text', text: /newer ccam/ })).toBeUndefined()
  await ui.unmount()
  await clock.advance(2000)
  expect(world.runs).toHaveLength(3)
})

test('a missing ccam slows the poll and says so', async ($, on) => {
  const { clock, world } = engine(on)
  world.answer = 'missing'
  await $.session.start(START)
  await clock.advance(2000)

  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const line = await ui.find({ type: 'Text', text: /PATH/ })
    expect(line?.text).toBe('ccam was not found on the PATH.')
    await ui.unmount()
  }
  expect(world.noise).toEqual([])

  await clock.advance(59_999)
  expect(world.runs).toHaveLength(1)
  await clock.advance(1)
  expect(world.runs).toHaveLength(2)
})

test('moved agents name the next account', async ($, on) => {
  const { clock, world } = engine(on)
  world.answer = listing([
    agent({
      title: 'Task 1: scaffold',
      state: 'moved',
      moved_to: 'lab',
      ended_at: '2026-12-05T09:59:20Z',
    }),
  ])
  await $.session.start(START)
  await clock.advance(2000)

  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const row = await ui.find({ type: 'Text', text: /moved.*→ lab/ })
    expect(row?.text).toBe('moved  work  1m30s  Task 1: scaffold → lab')
    await ui.unmount()
  }
})

test('/ccam-agents opens the pane', async ($, on) => {
  const { world } = engine(on)
  await $.session.start(START)
  const answer = await $.command.run({
    command: 'ccam-agents',
    args: '',
    origin: { kind: 'composer' },
    presentation: { isFullscreen: false, columns: 80 },
  })

  expect(world.opens).toEqual(['ccam-agents'])
  expect(answer.text).toBe('Opened the ccam agents pane.')
})

test('draws the newest first, dims finished rows and fits the pane', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)

  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const lines = await ui.findAll({ type: 'Text' })
    expect(lines.map(line => line.text)).toEqual([
      'No ccam agents in this session yet.',
    ])
    await ui.unmount()
  }

  world.answer = listing([
    agent({ session_id: 'a-0', title: 'Task 0', state: 'stopped', started_at: '2026-12-05T09:40:00Z' }),
    agent({ session_id: 'a-3', title: 'Task 3', started_at: '2026-12-05T09:57:50Z' }),
    agent({
      session_id: 'a-1',
      title: 'Task 1',
      account: 'lab',
      state: 'done',
      started_at: '2026-12-05T09:50:00Z',
      ended_at: '2026-12-05T09:54:02Z',
    }),
    agent({
      session_id: 'a-2',
      title: 'Task 2',
      state: 'failed',
      started_at: '2026-12-05T09:55:00Z',
      ended_at: '2026-12-05T09:56:00Z',
    }),
  ])
  await clock.advance(2000)

  for (const surface of SURFACES) {
    // Seven rows leave room for three.
    const short = await $.ui.mount({ ...PANE, surface, viewport: { columns: 120, rows: 7 } })
    const lines = await short.findAll({ type: 'Text' })
    expect(lines.map(line => line.text)).toEqual([
      'running  work  2m10s  Task 3',
      'failed   work  1m00s  Task 2',
      'done     lab   4m02s  Task 1',
    ])
    expect(lines.map(line => line.props.dimColor === true)).toEqual([false, true, true])
    await short.unmount()

    // A stopped agent that never wrote its end has no time to show.
    const tall = await $.ui.mount({ ...PANE, surface })
    const last = (await tall.findAll({ type: 'Text' })).at(-1)
    expect(last?.text).toBe('stopped  work  -      Task 0')
    await tall.unmount()
  }
})

test('a failed listing keeps the last list under the error', async ($, on) => {
  const { clock, world } = engine(on)
  world.answer = listing([agent({})])
  await $.session.start(START)
  await clock.advance(2000)

  world.answer = { exitCode: 1, stdout: '', stderr: '\nccam: \u001b[31mbad config\n' }
  await clock.advance(2000)
  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const lines = await ui.findAll({ type: 'Text' })
    expect(lines.map(line => line.text)).toEqual([
      'ccam agent --list failed: ccam: [31mbad config',
      'running  work  2m12s  Task 3: add parser tests',
    ])
    await ui.unmount()
  }

  world.answer = { exitCode: 0, stdout: 'not json', stderr: '' }
  await clock.advance(2000)
  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  const line = await ui.find({ type: 'Text' })
  expect(line?.text).toBe('ccam agent --list did not print a JSON list.')
  await ui.unmount()
  expect(world.runs).toHaveLength(3)
  expect(world.noise).toEqual([])
})

test('skips a poll while one is still running', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)

  world.lateMs = 5000
  await clock.advance(2000)
  await clock.advance(4000)
  expect(world.runs).toHaveLength(1)

  world.lateMs = 0
  await clock.advance(2000)
  expect(world.runs).toHaveLength(2)
})

test('a headless run never asks ccam, a surface that attaches later does', async ($, on) => {
  const { clock, world } = engine(on)
  world.surfaces = []
  await $.session.start({ cwd: '/repo', surface: null, isInteractive: false })
  await clock.advance(10_000)
  expect(world.runs).toEqual([])

  world.surfaces = ['desktop']
  await clock.advance(2000)
  expect(world.runs).toHaveLength(1)
})
