import { expect, test } from 'claude-code/testing'

import type { CcamAgent, NativeRun } from '../types'
import { PALETTE, accountColor, cells, clip, layout } from './flow'
import type { Flow, Line } from './flow'

const at = (clock: string) => Date.parse(`2026-12-05T${clock}Z`)
const NOW = at('10:01:02')
// Two CJK ideographs, four cells.
const WIDE = '\u6f22\u5b57'
const ELAPSED = /\d+(s|m\d{2}s|h\d{2}m)\b/
const BLOCKS = /^[█▉▊▋▌▍▎▏▶]+$/
// A UTF-16 surrogate without its other half.
const LONE = /[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/
const ROCKET = '\u{1F680}'
// A check, a family of three joined into one emoji, and a star.
const EMOJI = '\u2705 ok \u{1F468}\u200D\u{1F469}\u200D\u{1F467} \u2B50\uFE0F'

const ccam = (fields: Partial<CcamAgent>): CcamAgent => ({
  session_id: 'a-1',
  account: 'c2',
  caller: 'home',
  caller_session: 's-1',
  title: 'Task 3: parser',
  cwd: '/repo',
  state: 'running',
  moved_to: '',
  follows: '',
  started_at: '2026-12-05T09:57:50Z',
  ended_at: '',
  ...fields,
})

const native = (fields: Partial<NativeRun>): NativeRun => ({
  key: 'n-1#1',
  agentId: 'n-1',
  parentKey: '',
  resumed: false,
  type: 'Explore',
  description: 'usages',
  state: 'running',
  startedAt: at('10:00:30'),
  endedAt: 0,
  ...fields,
})

// count finished top-level runs, a minute apart from 09:00.
const finished = (count: number) =>
  Array.from({ length: count }, (_, i) =>
    ccam({
      session_id: `d-${i}`,
      title: `Task ${i}`,
      state: 'done',
      started_at: new Date(at('09:00:00') + i * 60_000).toISOString(),
      ended_at: new Date(at('09:00:30') + i * 60_000).toISOString(),
    }),
  )

const flow = (fields: Partial<Flow>): Flow => ({
  ccam: [],
  runs: [],
  spans: [{ start: at('09:57:00'), end: 0 }],
  account: 'home',
  now: NOW,
  columns: 40,
  rows: 30,
  ...fields,
})

const text = (line: Line) => line.map(piece => piece.text).join('')
const texts = (fields: Partial<Flow>) => layout(flow(fields)).map(text)

// A run that moved after a limit and its continuation, and a subagent that
// started another.
const STORY: Partial<Flow> = {
  ccam: [
    ccam({
      state: 'moved',
      moved_to: 'c4',
      ended_at: '2026-12-05T10:00:00Z',
    }),
    ccam({
      session_id: 'a-2',
      account: 'c4',
      follows: 'a-1',
      started_at: '2026-12-05T10:00:00Z',
    }),
  ],
  runs: [
    native({ state: 'done', endedAt: at('10:00:50') }),
    native({
      key: 'n-2#1',
      agentId: 'n-2',
      parentKey: 'n-1#1',
      type: 'general-purpose',
      description: '',
      state: 'done',
      startedAt: at('10:00:35'),
      endedAt: at('10:00:45'),
    }),
  ],
}

test('nests continuations and subagents in start order', () => {
  const lines = texts({ ...STORY, columns: 40 })

  expect(lines).toHaveLength(5)
  expect(lines[0]).toMatch(/^◆ main · home  working/)
  expect(lines[1]).toMatch(/^├─↪ Task 3: parser +c2 +2m10s$/)
  expect(lines[2]).toMatch(/^│ └─. after limit +c4 +\d/)
  expect(lines[3]).toMatch(/^└─✓ Explore: usages +· /)
  expect(lines[4]).toMatch(/^  └─. general-purpose/)
})

test('a resumed run shows ↻ and its own title', () => {
  const lines = texts({
    ccam: [
      ccam({ state: 'done', ended_at: '2026-12-05T09:59:00Z' }),
      ccam({
        session_id: 'a-2',
        title: 'Task 3: review',
        follows: 'a-1',
        started_at: '2026-12-05T10:00:00Z',
      }),
    ],
    runs: [
      native({ state: 'done', endedAt: at('10:00:40') }),
      native({ key: 'n-1#2', parentKey: 'n-1#1', resumed: true, startedAt: at('10:00:50') }),
    ],
  })

  expect(lines[1]).toMatch(/^├─✓ Task 3: parser +c2/)
  expect(lines[2]).toMatch(/^│ └─. ↻ Task 3: review +c2/)
  expect(lines[3]).toMatch(/^└─✓ Explore: usages/)
  expect(lines[4]).toMatch(/^  └─. ↻ Explore: usages/)
})

test('only the first run after a move is after limit; a later resume keeps its title', () => {
  const lines = texts({
    ccam: [
      ccam({ state: 'moved', moved_to: 'c4', ended_at: '2026-12-05T10:00:00Z' }),
      // Listed before the continuation it came after.
      ccam({
        session_id: 'a-3',
        title: 'Task 3: review',
        follows: 'a-1',
        started_at: '2026-12-05T10:00:30Z',
      }),
      ccam({
        session_id: 'a-2',
        account: 'c4',
        follows: 'a-1',
        state: 'done',
        started_at: '2026-12-05T10:00:00Z',
        ended_at: '2026-12-05T10:00:20Z',
      }),
    ],
  })

  const rows = lines.filter(line => /Task 3|after limit/.test(line))

  expect(rows).toHaveLength(3)
  expect(rows[0]).toMatch(/^└─↪ Task 3: parser +c2 /)
  expect(rows[1]).toMatch(/^  ├─✓ after limit +c4 /)
  expect(rows[2]).toMatch(/^  └─. ↻ Task 3: review +c2 /)
})

test('a follows that names no listed run hangs under the root', () => {
  const lines = texts({
    ccam: [
      ccam({ state: 'done', ended_at: '2026-12-05T09:59:00Z' }),
      ccam({
        session_id: 'a-2',
        title: 'Task 3: review',
        follows: 'gone',
        started_at: '2026-12-05T10:00:00Z',
      }),
    ],
  })

  expect(lines).toHaveLength(3)
  expect(lines[1]).toMatch(/^├─✓ Task 3: parser/)
  expect(lines[2]).toMatch(/^└─. ↻ Task 3: review +c2/)
})

test('draws time bars on a wide pane and drops them on a narrow one', () => {
  const wide = texts({ ...STORY, columns: 80 })
  expect(wide.some(line => /├─+ \S+ ─+┤/.test(line))).toBe(true)
  expect(wide.some(line => /^[├└│ ].*[█▏]/.test(line))).toBe(true)

  const narrow = texts({ ...STORY, columns: 40 })
  expect(narrow.some(line => /┤/.test(line))).toBe(false)
  expect(narrow.some(line => /[█▉▊▋▌▍▎▏▶]/.test(line))).toBe(false)
})

test('root bar shows working spans', () => {
  const lines = layout(
    flow({
      columns: 80,
      ccam: [ccam({ started_at: new Date(NOW - 600_000).toISOString() })],
      spans: [
        { start: NOW - 600_000, end: NOW - 300_000 },
        { start: NOW - 60_000, end: 0 },
      ],
    }),
  )
  const root = lines.find(line => text(line).startsWith('◆ main  home'))
  const bars = (root ?? []).filter(piece => BLOCKS.test(piece.text))

  expect(bars.length).toBeGreaterThanOrEqual(2)
  expect(bars.every(piece => piece.color === accountColor('home'))).toBe(true)
  expect(bars.at(-1)?.text).toEndWith('▶')
})

// The time minutes before NOW, as a record writes it.
const ago = (minutes: number) => new Date(NOW - minutes * 60_000).toISOString()

// Each line's bar column, from where the axis starts; the axis itself.
const barsOf = (lines: string[]) => {
  const axis = lines.find(line => /^ +├─.*┤$/.test(line)) ?? ''
  const col = axis.indexOf('├')

  return { axis: axis.slice(col), bar: (line: string) => line.slice(col) }
}

// Six-letter titles, two-letter badges and six-cell times leave a 40-cell bar
// column at 61 columns: one cell a minute on a 40-minute axis.
const AXIS40 = 61

test('a bar sits on the axis by its start and end', () => {
  const lines = texts({
    columns: AXIS40,
    ccam: [
      ccam({ session_id: 'a-1', title: 'Task A', state: 'done', started_at: ago(40), ended_at: ago(20) }),
      ccam({ session_id: 'a-2', title: 'Task B', state: 'done', started_at: ago(10), ended_at: ago(4.75) }),
      ccam({ session_id: 'a-3', title: 'Task C', started_at: ago(20.5) }),
    ],
  })
  const { axis, bar } = barsOf(lines)
  const row = (title: string) => bar(lines.find(line => line.includes(title)) ?? '')

  expect(cells(axis)).toBe(40)
  expect(axis).toContain(' 40m00s ')
  expect(row('Task A')).toBe('█'.repeat(20))
  expect(row('Task B')).toBe(`${' '.repeat(30)}█████▎`)
  expect(row('Task C')).toBe(`${' '.repeat(19)}${'█'.repeat(20)}▶`)
})

test('old turns do not squeeze the bars: the axis starts at the first shown run', () => {
  const lines = texts({
    columns: AXIS40,
    ccam: [ccam({ title: 'Task A', started_at: ago(10) })],
    spans: [
      { start: NOW - 5 * 3_600_000, end: NOW - 4 * 3_600_000 },
      { start: NOW - 15 * 60_000, end: NOW - 5 * 60_000 },
      { start: NOW - 2 * 60_000, end: 0 },
    ],
  })
  const { axis, bar } = barsOf(lines)

  expect(cells(axis)).toBe(40)
  expect(axis).toContain(' 10m00s ')
  expect(bar(lines.find(line => line.includes('Task A')) ?? '')).toBe(`${'█'.repeat(39)}▶`)
  // The turn hours ago draws nothing; the one that began before the axis is
  // cut at its start.
  expect(bar(lines.find(line => line.startsWith('◆ main  home')) ?? '')).toBe(
    `${'█'.repeat(20)}${' '.repeat(12)}${'█'.repeat(7)}▶`,
  )
})

test('equal durations draw equal lengths wherever they start', () => {
  const lines = texts({
    columns: AXIS40,
    ccam: [
      ccam({ session_id: 'a-1', title: 'Task A', state: 'done', started_at: ago(40), ended_at: ago(30) }),
      ccam({ session_id: 'a-2', title: 'Task B', state: 'done', started_at: ago(38), ended_at: ago(36.5) }),
      ccam({ session_id: 'a-3', title: 'Task C', state: 'done', started_at: ago(29.25), ended_at: ago(27.75) }),
      // Stopped without an end time.
      ccam({ session_id: 'a-4', title: 'Task D', state: 'stopped', started_at: ago(19.5) }),
    ],
  })
  const { bar } = barsOf(lines)
  const row = (title: string) => bar(lines.find(line => line.includes(title)) ?? '')

  expect(row('Task B')).toBe(`${' '.repeat(2)}█▌`)
  expect(row('Task C')).toBe(`${' '.repeat(10)}█▌`)
  expect(row('Task D')).toBe(`${' '.repeat(20)}▏`)
})

test('with no runs there is no axis and no root row', () => {
  for (const columns of [40, 80]) {
    const lines = texts({ columns })

    expect(lines).toHaveLength(1)
    expect(lines[0]).toMatch(/^◆ main · home  working$/)
  }
})

test('every line fits the pane, wide titles included', () => {
  const fields: Partial<Flow> = {
    ccam: [
      ccam({ title: WIDE.repeat(40) }),
      ccam({ session_id: 'a-3', title: ROCKET.repeat(60) }),
      ccam({ session_id: 'a-4', title: EMOJI.repeat(10) }),
      ccam({
        session_id: 'a-2',
        title: 'x'.repeat(200),
        account: 'c3',
        state: 'done',
        started_at: '2026-12-05T09:58:00Z',
        ended_at: '2026-12-05T09:59:00Z',
      }),
    ],
    runs: [
      native({ description: WIDE.repeat(40) }),
      native({ key: 'n-2#1', parentKey: 'n-1#1', description: 'x'.repeat(200) }),
      native({ key: 'n-3#1', description: `${ROCKET}x`.repeat(40) }),
    ],
  }
  for (const columns of [16, 24, 40, 80, 120]) {
    const lines = texts({ ...fields, columns })
    for (const line of lines) {
      expect(cells(line)).toBeLessThanOrEqual(columns)
      expect(line).not.toMatch(LONE)
    }
  }

  expect(texts({ ...fields, columns: 16 }).some(line => ELAPSED.test(line))).toBe(false)
  expect(texts({ ...fields, columns: 24 }).some(line => ELAPSED.test(line))).toBe(true)
})

test('collapses the oldest finished runs and never a live one', () => {
  // The oldest run of all is the live one.
  const live = ccam({ session_id: 'l-1', title: 'Live task', started_at: '2026-12-05T08:59:00Z' })
  for (const columns of [40, 80]) {
    const lines = texts({ ccam: [live, ...finished(30)], columns, rows: 10 })
    const marks = lines.filter(line => /… \d+ earlier finished$/.test(line))

    expect(marks).toHaveLength(1)
    expect(lines[lines.findIndex(line => /earlier finished/.test(line)) - 1]).toStartWith('◆ main')
    expect(lines.some(line => line.includes('Live task'))).toBe(true)
    expect(lines.some(line => line.includes('Task 29'))).toBe(true)
    expect(lines.some(line => line.includes('Task 0 '))).toBe(false)
    expect(lines.length).toBeLessThanOrEqual(10)
  }

  // Live rows stay even when they cannot all fit.
  const crowd = Array.from({ length: 12 }, (_, i) =>
    ccam({ session_id: `l-${i}`, title: `Live ${i}` }),
  )
  const lines = texts({ ccam: crowd, rows: 5 })
  for (let i = 0; i < 12; i++) {
    expect(lines.some(line => line.includes(`Live ${i} `))).toBe(true)
  }
})

test('a failed run that collapsed is still counted in the header', () => {
  const failed = ccam({
    session_id: 'f-1',
    title: 'Failed task',
    state: 'failed',
    started_at: '2026-12-05T08:00:00Z',
    ended_at: '2026-12-05T08:01:00Z',
  })
  const live = ccam({ session_id: 'l-1', title: 'Live task' })
  const lines = texts({ ccam: [failed, ...finished(30), live], columns: 40, rows: 10 })

  expect(lines.some(line => line.includes('Failed task'))).toBe(false)
  expect(lines[0]).toMatch(/^◆ main · home  working +1 failed$/)
})

test('finished rows dim and glyphs color by state', () => {
  const ended = { ended_at: '2026-12-05T09:59:00Z' }
  const lines = layout(
    flow({
      columns: 80,
      ccam: [
        ccam({ session_id: 'a-1', title: 'Done one', state: 'done', ...ended }),
        ccam({ session_id: 'a-2', title: 'Failed one', state: 'failed', ...ended }),
        ccam({ session_id: 'a-3', title: 'Stopped one', state: 'stopped', ...ended }),
        ccam({ session_id: 'a-4', title: 'Moved one', state: 'moved', moved_to: 'c4', ...ended }),
        ccam({ session_id: 'a-5', title: 'Live one', account: 'c5' }),
      ],
    }),
  )
  const row = (title: string) => lines.find(line => text(line).includes(title)) ?? []

  const done = row('Done one')
  const glyph = done.find(piece => piece.text === '✓')
  expect(glyph?.color).toBe('success')
  expect(glyph?.dim).toBeFalsy()
  expect(done.find(piece => piece.text.includes('Done one'))?.dim).toBe(true)
  expect(done.filter(piece => piece !== glyph).every(piece => piece.dim === true)).toBe(true)

  expect(row('Failed one').find(piece => piece.text === '✗')?.color).toBe('error')
  expect(row('Stopped one').find(piece => piece.text === '■')?.color).toBe('inactive')
  expect(row('Moved one').find(piece => piece.text === '↪')?.color).toBe('warning')

  const liveRow = row('Live one')
  expect(liveRow.some(piece => piece.dim === true)).toBe(false)
  const spinner = liveRow.find(piece => /^[⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏]$/.test(piece.text))
  expect(spinner?.color).toBe(accountColor('c5'))
})

test('a pane agent that is starting is live, not stopped', () => {
  const lines = layout(
    flow({ columns: 80, ccam: [ccam({ title: 'Starting one', state: 'starting', account: 'c5' })] }),
  )
  const row = lines.find(line => text(line).includes('Starting one')) ?? []

  expect(row.some(piece => piece.text === '■')).toBe(false)
  expect(row.some(piece => piece.dim === true)).toBe(false)
  expect(row.find(piece => /^[⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏]$/.test(piece.text))?.color).toBe(accountColor('c5'))
})

test('account colors are stable', () => {
  expect(accountColor('c2')).toBe(accountColor('c2'))
  expect(PALETTE).toContain(accountColor('c2'))
  expect(PALETTE).toContain(accountColor(''))
})

test('a title cannot carry escapes', () => {
  const fields: Partial<Flow> = {
    ccam: [ccam({ title: 'Task\u001b[31m 3\nparser\u009b0m' })],
    runs: [native({ description: 'bad\r\u0007 text' })],
  }
  for (const columns of [40, 80]) {
    for (const line of texts({ ...fields, columns })) {
      expect(line).not.toMatch(/[\u0000-\u001f\u007f-\u009f]/)
    }
  }
})

test('a title cannot carry line separators or bidi controls', () => {
  const fields: Partial<Flow> = {
    ccam: [ccam({ title: 'Task\u202e 3\u2028parser\u2066x\u2069\u200e', account: 'c\u202d2' })],
    runs: [native({ description: 'bad\u200f\u2029text\u202a\u202c' })],
  }
  for (const columns of [40, 80]) {
    const lines = texts({ ...fields, columns })
    for (const line of lines) {
      expect(line).not.toMatch(/[\u2028\u2029\u200e\u200f\u202a-\u202e\u2066-\u2069]/)
    }
    expect(lines.some(line => line.includes('Task 3 parserx'))).toBe(true)
    expect(lines.some(line => line.includes('Explore: bad text'))).toBe(true)
  }
})

test('cells counts wide characters as two and clip ends in an ellipsis', () => {
  expect(cells(`${WIDE}x`)).toBe(5)
  expect(cells('\uff21')).toBe(2)
  expect(cells('a\u0007b')).toBe(2)
  expect(cells(ROCKET)).toBe(2)
  expect(cells('\u2705')).toBe(2)
  expect(cells('\u{1F468}\u200D\u{1F469}')).toBe(4)
  expect(cells('\u2B50\uFE0F')).toBe(2)
  // The pane's own glyphs stay one cell each.
  expect(cells('\u2713\u2717\u25A0\u25C6\u21AA\u21BB\u2500\u2588\u25B6\u280B')).toBe(10)
  expect(clip('abcdef', 4)).toBe('abc…')
  expect(clip('abc', 3)).toBe('abc')
  expect(clip(`${WIDE}${WIDE}`, 4)).toBe('\u6f22…')
  expect(clip(ROCKET.repeat(3), 4)).toBe(`${ROCKET}…`)
  expect(clip(ROCKET.repeat(3), 5)).toBe(`${ROCKET}${ROCKET}…`)
})
