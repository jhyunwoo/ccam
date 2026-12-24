import { expect, mock, test } from 'claude-code/testing'
import type { Mounted } from 'claude-code/testing'
import type {
  AgentInfo, AgentReportInput, AgentSpawnInput, On, RenderSurface,
} from 'claude-code'

import type { CcamAgent } from '../types'
import { cells } from './flow'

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
  follows: '',
  started_at: '2026-12-05T09:57:50Z',
  ended_at: '',
  ...fields,
})

const ENGINE = { plugin: 'engine', tier: 'core' } as const

// An Agent tool call from the main loop, as the engine raises it.
const spawn = (fields: Partial<AgentSpawnInput> = {}): AgentSpawnInput => ({
  tool_use_id: 'tu-1',
  prompt: 'Find the usages.',
  description: 'usages',
  subagentType: 'Explore',
  provider: ENGINE,
  parentModel: 'opus',
  background: false,
  fork: false,
  ...fields,
})

const report = (fields: Partial<AgentReportInput> = {}): AgentReportInput => ({
  agentId: 'n-1',
  subagentType: 'Explore',
  provider: ENGINE,
  status: 'completed',
  text: 'Found three.',
  ...fields,
})

// The layout's lines as the pane draws them, one mono Text each.
const linesOf = async (ui: Pick<Mounted, 'findAll'>) =>
  (await ui.findAll({ type: 'Text' })).filter(text => text.props.mono === true).map(text => text.text)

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
    nextId: 'n-1',
    agents: [] as AgentInfo[],
    placed: true,
    panesFail: false,
    invalidations: 0,
    // The marks folder of a ccam that has one, and the marks in it.
    marksDir: '',
    marks: {} as Record<string, number>,
    marksFail: false,
    // A ccam that does not know --marks.
    unmarked: false,
  }
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('command.register', (_, e) => ({ value: { command: e.name } }))
  on('session.surfaces', () => ({ value: world.surfaces }))
  on('session.info', () => ({
    value: { transcriptPath: world.transcriptPath },
  }))
  on('fs.stat', (_, e) => {
    const mtimeMs = world.marks[e.path]
    if (world.marksFail || mtimeMs === undefined) {
      return { deny: `stat failed: ${world.marksFail ? 'EACCES' : 'ENOENT'}` }
    }

    return { value: { kind: 'file', size: 21, mtimeMs, isLink: false } }
  })
  on('process.run', async (_, e) => {
    world.runs.push(e.argv)
    let answer = world.answer
    if (world.unmarked && e.argv.includes('--marks')) {
      answer = { exitCode: 1, stdout: '', stderr: 'ccam: unknown flag: --marks\n' }
    } else if (world.marksDir !== '' && answer !== 'missing' && answer.exitCode === 0) {
      const agents: unknown = JSON.parse(answer.stdout)
      answer = { ...answer, stdout: JSON.stringify({ marks: world.marksDir, agents }) }
    }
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
  // A started subagent runs until a test says otherwise.
  on('agent.spawn', (_, e) => {
    const agentId = world.nextId
    world.agents = [
      ...world.agents.filter(one => one.id !== agentId),
      {
        id: agentId,
        description: e.description,
        type: e.subagentType,
        status: 'running',
        kind: 'local_agent',
        taskStatus: 'running',
        label: e.description,
        startTime: clock.now(),
        cwd: '/repo',
        tokenCount: 0,
        tokenSamples: [],
        hasRow: true,
      },
    ]

    return { model: 'm', agentId }
  })
  on('agent.report', (_, e) => ({ text: e.text }))
  on('agent.list', () => ({ value: world.agents }))
  on('ui.panes', () => {
    if (world.panesFail) {
      throw new Error('the panes are gone')
    }

    return {
      value: [{
        id: 'ccam-agents',
        title: 'ccam agents',
        isShown: true,
        isFocused: false,
        isPlaced: world.placed,
      }],
    }
  })
  on('ui.invalidate', () => {
    world.invalidations++

    return { value: undefined }
  })
  on('turn.start', (_, e) => ({ turnId: e.turnId }))
  on('turn.complete', (_, e) => ({ text: e.answer }))

  return { clock, world }
}

test("lists this session's agents on every surface", async ($, on) => {
  const { clock, world } = engine(on)
  world.answer = listing([agent({})])
  await $.session.start(START)
  await clock.advance(2000)

  expect(world.runs).toEqual([
    ['ccam', 'agent', '--list', '--session', 's-1', '--json', '--marks'],
  ])
  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const rows = (await linesOf(ui)).filter(line => line.includes('Task 3'))
    expect(rows).toHaveLength(1)
    expect(rows[0]).toMatch(/└─. Task 3: add parser tests +work +2m10s/)
    await ui.unmount()
  }
})

test('asks ccam every 10 s while none of its agents is live', async ($, on) => {
  const { clock, world } = engine(on)
  world.answer = listing([agent({ state: 'done', ended_at: '2026-12-05T09:59:00Z' })])
  await $.session.start(START)
  await clock.advance(2000)
  expect(world.runs).toHaveLength(1)

  await clock.advance(9_999)
  expect(world.runs).toHaveLength(1)
  await clock.advance(1)
  expect(world.runs).toHaveLength(2)
})

test('asks ccam every 2 s while one of its agents is live', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  for (const state of ['starting', 'running', 'waiting']) {
    world.answer = listing([agent({ state })])
    await clock.advance(10_000)
    const before = world.runs.length
    await clock.advance(6000)
    expect(world.runs).toHaveLength(before + 3)
  }
})

test('leaves ccam alone until it marks a change of an agent', async ($, on) => {
  const { clock, world } = engine(on)
  world.marksDir = '/state/agent/marks'
  await $.session.start(START)
  await clock.advance(2000)
  expect(world.runs).toHaveLength(1)
  await clock.advance(200_000)
  expect(world.runs).toHaveLength(1)

  // Another session's agents are no reason to ask.
  world.marks['/state/agent/marks/s-9'] = 1
  await clock.advance(20_000)
  expect(world.runs).toHaveLength(1)

  // An agent starts: asked at the next look, then every 10 s while it is
  // live, as one that is killed leaves no mark.
  world.marks['/state/agent/marks/s-1'] = 1
  world.answer = listing([agent({})])
  await clock.advance(2000)
  expect(world.runs).toHaveLength(2)
  await clock.advance(20_000)
  expect(world.runs).toHaveLength(4)

  // It ends: shown at the next look, and ccam is left alone again.
  world.marks['/state/agent/marks/s-1'] = 2
  world.answer = listing([agent({ state: 'done', ended_at: '2026-12-05T10:03:00Z' })])
  await clock.advance(2000)
  expect(world.runs).toHaveLength(5)
  await clock.advance(200_000)
  expect(world.runs).toHaveLength(5)

  // In case a mark went unwritten.
  await clock.advance(100_000)
  expect(world.runs).toHaveLength(6)
})

test('marks that cannot be read leave ccam asked every 10 s', async ($, on) => {
  const { clock, world } = engine(on)
  world.marksDir = '/state/agent/marks'
  world.marksFail = true
  await $.session.start(START)
  await clock.advance(20_000)
  const before = world.runs.length
  await clock.advance(60_000)
  expect(world.runs.length - before).toBeGreaterThanOrEqual(5)
  expect(world.runs.length - before).toBeLessThanOrEqual(6)
})

test('a ccam that could not start is asked again although no mark changes', async ($, on) => {
  const { clock, world } = engine(on)
  world.marksDir = '/state/agent/marks'
  await $.session.start(START)
  await clock.advance(4000)
  expect(world.runs).toHaveLength(1)

  // No process to spare just when an agent starts.
  world.marks['/state/agent/marks/s-1'] = 1
  world.answer = 'missing'
  await clock.advance(2000)
  expect(world.runs).toHaveLength(2)
  world.answer = listing([agent({})])
  await clock.advance(60_000)
  expect(world.runs).toHaveLength(3)
})

test('an older ccam is asked without --marks from then on', async ($, on) => {
  const { clock, world } = engine(on)
  world.unmarked = true
  world.answer = listing([agent({})])
  await $.session.start(START)
  await clock.advance(4000)
  const plain = ['ccam', 'agent', '--list', '--session', 's-1', '--json']
  expect(world.runs).toEqual([[...plain, '--marks'], plain, plain])
})

test('asks ccam at the next look when the conversation changes', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await clock.advance(2000)
  expect(world.runs).toHaveLength(1)

  world.transcriptPath = '/home/me/.claude/projects/-repo/s-2.jsonl'
  await clock.advance(2000)
  expect(world.runs).toHaveLength(2)
})

test('a listing that keeps failing is asked for every 10 s while no agent is live', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  for (const answer of [
    { exitCode: 1, stdout: '', stderr: 'ccam: cannot read the records\n' },
    { exitCode: 0, stdout: 'not json', stderr: '' },
  ]) {
    world.answer = answer
    await clock.advance(10_000)
    const before = world.runs.length
    await clock.advance(20_000)
    expect(world.runs).toHaveLength(before + 2)
  }
})

test('asks ccam at once when a surface attaches again', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await clock.advance(2000)
  expect(world.runs).toHaveLength(1)

  world.surfaces = []
  await clock.advance(20_000)
  expect(world.runs).toHaveLength(1)
  world.surfaces = ['desktop']
  await clock.advance(2000)
  expect(world.runs).toHaveLength(2)
})

test('opens the pane once at the first agent', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await clock.advance(2000)
  expect(world.opens).toEqual([])

  world.answer = listing([agent({})])
  await clock.advance(10_000)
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
    'ccam', 'agent', '--list', '--session', 's-1', '--session', 's-2', '--json', '--marks',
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
  world.answer = listing([agent({})])
  await clock.advance(1)
  expect(world.runs).toHaveLength(2)

  // Once ccam answers, the line goes and, with an agent live, the poll is
  // back to every 2 s.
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
      moved_to: 'cj',
      ended_at: '2026-12-05T09:59:20Z',
    }),
    agent({
      session_id: 'a-2',
      account: 'cj',
      title: 'Task 1: scaffold',
      follows: 'a-1',
      started_at: '2026-12-05T09:59:20Z',
    }),
  ])
  await $.session.start(START)
  await clock.advance(2000)

  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const rows = (await linesOf(ui)).filter(line => /Task 1|after limit/.test(line))
    expect(rows).toHaveLength(2)
    expect(rows[0]).toMatch(/^└─↪ Task 1: scaffold +work +1m30s /)
    expect(rows[0]).not.toContain('→')
    expect(rows[1]).toMatch(/^  └─. after limit +cj +40s /)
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

test('draws oldest first and fits the pane', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)

  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const empty = await ui.find({ type: 'Text', text: 'No agents in this session yet.' })
    expect(empty?.props.dimColor).toBe(true)
    // Right under the header.
    const shown = (await ui.findAll({ type: 'Text' }))
      .filter(text => text.props.mono === true || text.text === empty?.text)
      .map(text => text.text)
    expect(shown).toHaveLength(2)
    expect(shown[0]).toMatch(/^◆ main  idle/)
    expect(shown[1]).toBe('No agents in this session yet.')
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
    // Six body rows hold six lines: the header, the axis, the root and three.
    const short = await $.ui.mount({
      ...PANE,
      surface,
      props: { ...PANE.props, scroll: { offset: 0, bodyRows: 6 } },
    })
    const lines = await linesOf(short)
    expect(lines).toHaveLength(6)
    expect(lines[3]).toBe('├─… 2 earlier finished')
    expect(lines[4]).toMatch(/^├─✗ Task 2 +work +1m00s /)
    expect(lines[5]).toMatch(/^└─. Task 3 +work +2m10s /)
    expect(await short.find({ type: 'Text', text: 'No agents in this session yet.' })).toBeUndefined()
    await short.unmount()

    // Where the body's rows are not given, the viewport's less four.
    const { scroll: _, ...unsized } = PANE.props
    const old = await $.ui.mount({
      ...PANE,
      surface,
      props: unsized as typeof PANE.props,
      viewport: { columns: 120, rows: 10 },
    })
    expect(await linesOf(old)).toHaveLength(6)
    await old.unmount()

    // A stopped agent that never wrote its end has no time to show.
    const tall = await $.ui.mount({ ...PANE, surface })
    const all = await linesOf(tall)
    expect(all.slice(3)).toHaveLength(4)
    expect(all[3]).toMatch(/^├─■ Task 0 +work +- /)
    expect(all[4]).toMatch(/^├─✓ Task 1 +lab +4m02s /)
    expect(all[5]).toMatch(/^├─✗ Task 2 +work +1m00s /)
    expect(all[6]).toMatch(/^└─. Task 3 +work +2m10s /)
    for (const line of all) {
      expect(cells(line)).toBeLessThanOrEqual(PANE.props.bodyColumns)
    }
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
    const first = await ui.find({ type: 'Text' })
    expect(first?.text).toBe('ccam agent --list failed: ccam: [31mbad config')
    expect(first?.props.color).toBe('warning')
    const rows = (await linesOf(ui)).filter(line => line.includes('Task 3'))
    expect(rows[0]).toMatch(/└─. Task 3: add parser tests +work +2m12s/)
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
  world.answer = listing([agent({})])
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

test('shows Claude Code subagents under the run that started them', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await $.agent.spawn(spawn())
  await clock.settle()
  world.nextId = 'n-2'
  await $.agent.spawn(spawn({
    subagentType: 'general-purpose',
    description: 'deep look',
    parentAgentId: 'n-1',
  }))
  await clock.settle()

  // A subagent opens the pane as a ccam agent does.
  expect(world.opens).toEqual(['ccam-agents'])
  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const lines = await linesOf(ui)
    expect(lines.slice(3)).toHaveLength(2)
    expect(lines[3]).toMatch(/^└─. Explore: usages +· /)
    expect(lines[4]).toMatch(/^  └─. general-purpose: deep look +· /)
    await ui.unmount()
  }
})

test('a report ends the row with its state', async ($, on) => {
  const { clock } = engine(on)
  await $.session.start(START)
  await $.agent.spawn(spawn())
  await clock.settle()
  await clock.advance(1000)
  await $.agent.report(report({ status: 'failed' }))
  await clock.advance(4000)

  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    expect((await linesOf(ui))[3]).toMatch(/^└─✗ Explore: usages +· +1s /)
    await ui.unmount()
  }
})

test('a subagent that vanishes ends as stopped', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await $.agent.spawn(spawn())
  await clock.settle()
  world.agents = []
  await clock.advance(2000)

  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    expect((await linesOf(ui))[3]).toMatch(/^└─■ Explore: usages +· +2s /)
    await ui.unmount()
  }
  expect(world.statuses).toEqual(['ccam: 1 agent running', undefined])
  // Nothing is live any more, so nothing redraws.
  world.invalidations = 0
  await clock.advance(5000)
  expect(world.invalidations).toBe(0)
})

test('a resumed subagent gets a new row under its earlier run', async ($, on) => {
  const { clock } = engine(on)
  await $.session.start(START)
  await $.agent.spawn(spawn())
  await clock.settle()
  await $.agent.report(report())
  await clock.advance(1000)
  const resumed = await $.agent.spawn(spawn({ prompt: 'And the tests?', resume: { agentId: 'n-1' } }))
  await clock.settle()

  expect(resumed).toEqual({ model: 'm', agentId: 'n-1' })
  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const lines = await linesOf(ui)
    expect(lines.slice(3)).toHaveLength(2)
    expect(lines[3]).toMatch(/^└─✓ Explore: usages +· /)
    expect(lines[4]).toMatch(/^  └─. ↻ Explore: usages +· /)
    await ui.unmount()
  }
})

test('a resume stays live while the agent list still has the earlier run', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await $.agent.spawn(spawn())
  await clock.settle()
  await $.agent.report(report())
  await clock.advance(1000)
  await $.agent.spawn(spawn({ prompt: 'And the tests?', resume: { agentId: 'n-1' } }))
  await clock.settle()
  // The list still says how the earlier run ended.
  world.agents = world.agents.map(one => ({ ...one, status: 'completed' }))
  const resumed = async () => {
    const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
    const line = (await linesOf(ui))[4]
    await ui.unmount()

    return line
  }

  // The poll a second after the resume leaves it running.
  await clock.advance(1000)
  expect(await resumed()).toMatch(/^  └─[⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏] ↻ Explore: usages /)

  // A poll later, the list stands.
  await clock.advance(2000)
  expect(await resumed()).toMatch(/^  └─✓ ↻ Explore: usages /)
})

test('a failing refresh in the poll still sets the next wait', async ($, on) => {
  const { clock, world } = engine(on)
  world.answer = 'missing'
  await $.session.start(START)
  await $.agent.spawn(spawn())
  await clock.settle()
  world.panesFail = true

  await clock.advance(2000)
  expect(world.runs).toHaveLength(1)
  // ccam is missing: the next look is a minute later.
  await clock.advance(58_000)
  expect(world.runs).toHaveLength(1)
  await clock.advance(2000)
  expect(world.runs).toHaveLength(2)
})

test('hooks only observe', async ($, on) => {
  const { clock } = engine(on)
  await $.session.start(START)

  expect(await $.agent.spawn(spawn())).toEqual({ model: 'm', agentId: 'n-1' })
  await clock.settle()
  expect(await $.agent.report(report({ text: 'Done: 3 files.' }))).toEqual({ text: 'Done: 3 files.' })
  await $.agent.spawn(spawn({ isTeammate: true, description: 'teammate' }))
  await $.agent.spawn(spawn({ workflow: { runId: 'wf_1', agentIndex: 1 }, description: 'workflow' }))
  await clock.settle()

  const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
  const rows = (await linesOf(ui)).slice(3)
  expect(rows).toHaveLength(1)
  expect(rows[0]).toMatch(/^└─✓ Explore: usages /)
  await ui.unmount()
})

test("follows the main session's turns", async ($, on) => {
  const { clock } = engine(on)
  await $.session.start(START)
  const header = async () => {
    const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
    const line = (await linesOf(ui))[0]
    await ui.unmount()

    return line
  }
  expect(await header()).toMatch(/^◆ main  idle/)

  await $.turn.start({ text: 'go', turnId: 't-1' })
  await clock.settle()
  expect(await header()).toMatch(/^◆ main  working/)

  // A subagent's turns are its own.
  await $.turn.complete({
    turnId: 't-2', agentId: 'n-1', answer: '', durationMs: 5, isAborted: false, reason: 'answer',
  })
  await clock.settle()
  expect(await header()).toMatch(/^◆ main  working/)

  await $.turn.complete({
    turnId: 't-1', answer: 'ok', durationMs: 5, isAborted: false, reason: 'answer',
  })
  await clock.settle()
  expect(await header()).toMatch(/^◆ main  idle/)

  await $.turn.start({ text: '', turnId: 't-3', agentId: 'n-1' })
  await clock.settle()
  expect(await header()).toMatch(/^◆ main  idle/)
})

test('status counts both kinds', async ($, on) => {
  const { clock, world } = engine(on)
  world.answer = listing([agent({})])
  await $.session.start(START)
  await $.agent.spawn(spawn())
  await clock.advance(2000)

  expect(world.statuses.at(-1)).toBe('ccam: 2 agents running')
})

test('redraws once a second only while a run is live and the pane is placed', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await $.agent.spawn(spawn())
  await clock.settle()
  await clock.advance(3000)
  expect(world.invalidations).toBe(3)

  await $.agent.report(report())
  await clock.settle()
  world.invalidations = 0
  await clock.advance(5000)
  expect(world.invalidations).toBe(0)

  world.placed = false
  world.nextId = 'n-2'
  await $.agent.spawn(spawn())
  await clock.advance(5000)
  expect(world.invalidations).toBe(0)

  // Placed at the next poll, then the surface goes: nothing draws.
  world.placed = true
  await clock.advance(2000)
  expect(world.invalidations).toBeGreaterThan(0)
  world.surfaces = []
  await clock.advance(2000)
  world.invalidations = 0
  await clock.advance(5000)
  expect(world.invalidations).toBe(0)
})

test('keeps at most 100 subagent runs', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  for (let n = 1; n <= 101; n++) {
    world.nextId = `n-${n}`
    await $.agent.spawn(spawn({ description: `run ${n}` }))
    await clock.settle()
  }

  // Room for every row: the first spawn's is gone.
  const ui = await $.ui.mount({
    ...PANE,
    surface: 'terminal',
    props: { ...PANE.props, scroll: { offset: 0, bodyRows: 200 } },
  })
  const rows = (await linesOf(ui)).slice(3)
  expect(rows).toHaveLength(100)
  expect(rows[0]).toMatch(/^├─. Explore: run 2 /)
  expect(rows.at(-1)).toMatch(/^└─. Explore: run 101 /)
  await ui.unmount()
})

test('names the account once a ccam agent does', async ($, on) => {
  const { clock, world } = engine(on)
  await $.session.start(START)
  await clock.advance(2000)
  const header = async () => {
    const ui = await $.ui.mount({ ...PANE, surface: 'terminal' })
    const line = (await linesOf(ui))[0]
    await ui.unmount()

    return line
  }
  expect(await header()).toMatch(/^◆ main  idle/)

  // The newest agent that names its caller.
  world.answer = listing([
    agent({ caller: 'home' }),
    agent({ session_id: 'a-2', caller: '', started_at: '2026-12-05T09:59:00Z' }),
  ])
  await clock.advance(10_000)
  expect(await header()).toMatch(/^◆ main · home  idle/)
})

test('an older ccam without follows still draws', async ($, on) => {
  const { clock, world } = engine(on)
  const old = listing(
    [agent({}), agent({ session_id: 'a-2', title: 'Task 4', started_at: '2026-12-05T09:58:00Z' })]
      .map(({ follows: _, ...rest }) => rest),
  )
  expect(JSON.stringify(old)).not.toContain('follows')
  world.answer = old
  await $.session.start(START)
  await clock.advance(2000)

  for (const surface of SURFACES) {
    const ui = await $.ui.mount({ ...PANE, surface })
    const lines = await linesOf(ui)
    expect((await ui.find({ type: 'Text' }))?.text).toBe(lines[0])
    expect(lines.slice(3)).toHaveLength(2)
    expect(lines[3]).toMatch(/^├─. Task 3: add parser tests /)
    expect(lines[4]).toMatch(/^└─. Task 4 /)
    await ui.unmount()
  }
})
