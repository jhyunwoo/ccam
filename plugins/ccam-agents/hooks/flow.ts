import type { CcamAgent, NativeRun, Span } from '../types'

// The theme keys the pane draws with.
export type Tone =
  | 'success' | 'error' | 'warning' | 'inactive' | 'claude'
  | 'suggestion' | 'permission' | 'planMode' | 'autoAccept' | 'ide' | 'merged' | 'remember'

export type Piece = { text: string; color?: Tone; dim?: boolean }
export type Line = Piece[]

export type Flow = {
  ccam: CcamAgent[]
  runs: NativeRun[]
  spans: Span[]
  // The session's account, '' until known.
  account: string
  now: number
  columns: number
  // The line budget.
  rows: number
}

export const PALETTE: readonly Tone[] = [
  'suggestion', 'claude', 'permission', 'planMode', 'autoAccept', 'ide', 'merged', 'remember',
]

const TITLE_MAX = 28
const BAR_MIN = 12
// The narrowest title that keeps the elapsed column.
const TITLE_MIN = 8
const SPINNER = '⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏'
const EIGHTHS = '▏▎▍▌▋▊▉'

// Code points drawn two cells wide: CJK, Hangul and fullwidth forms, then
// emoji (U+1F000-U+1FAFF and the BMP ones shown as emoji by default).
const WIDE: readonly (readonly [number, number])[] = [
  [0x1100, 0x115f], [0x2e80, 0x303e], [0x3041, 0x33ff], [0x3400, 0x4dbf],
  [0x4e00, 0x9fff], [0xa000, 0xa4cf], [0xa960, 0xa97f], [0xac00, 0xd7a3],
  [0xf900, 0xfaff], [0xfe30, 0xfe4f], [0xff00, 0xff60], [0xffe0, 0xffe6],
  [0x20000, 0x3fffd],
  [0x1f000, 0x1faff],
  [0x231a, 0x231b], [0x23e9, 0x23ec], [0x23f0, 0x23f0], [0x23f3, 0x23f3],
  [0x25fd, 0x25fe], [0x2614, 0x2615], [0x2648, 0x2653], [0x267f, 0x267f],
  [0x2693, 0x2693], [0x26a1, 0x26a1], [0x26aa, 0x26ab], [0x26bd, 0x26be],
  [0x26c4, 0x26c5], [0x26ce, 0x26ce], [0x26d4, 0x26d4], [0x26ea, 0x26ea],
  [0x26f2, 0x26f3], [0x26f5, 0x26f5], [0x26fa, 0x26fa], [0x26fd, 0x26fd],
  [0x2705, 0x2705], [0x270a, 0x270b], [0x2728, 0x2728], [0x274c, 0x274c],
  [0x274e, 0x274e], [0x2753, 0x2755], [0x2757, 0x2757], [0x2795, 0x2797],
  [0x27b0, 0x27b0], [0x27bf, 0x27bf], [0x2b1b, 0x2b1c], [0x2b50, 0x2b50],
  [0x2b55, 0x2b55],
]

const widthOf = (char: string) => {
  const code = char.codePointAt(0) ?? 0
  // Control characters, the zero-width joiner and variation selector 16.
  if (code < 0x20 || (code >= 0x7f && code < 0xa0) || code === 0x200d || code === 0xfe0f) {
    return 0
  }
  // Nothing below U+1100 is wide.
  if (code < 0x1100) {
    return 1
  }

  return WIDE.some(([low, high]) => code >= low && code <= high) ? 2 : 1
}

export const cells = (text: string) => {
  let total = 0
  for (const char of text) {
    total += widthOf(char)
  }

  return total
}

// text cut to width cells, ending in … when cut.
export const clip = (text: string, width: number) => {
  if (cells(text) <= width) {
    return text
  }
  let out = ''
  let used = 0
  for (const char of text) {
    const next = widthOf(char)
    if (used + next > width - 1) {
      break
    }
    out += char
    used += next
  }

  return width > 0 ? `${out}…` : ''
}

export const accountColor = (name: string): Tone => {
  let hash = 0
  for (let i = 0; i < name.length; i++) {
    hash = (hash * 31 + name.charCodeAt(i)) >>> 0
  }

  return PALETTE[hash % PALETTE.length] ?? 'claude'
}

// A pane agent is starting until its Claude Code has taken the task up.
export const isLive = (state: string) => state === 'starting' || state === 'running' || state === 'waiting'

type Kind = 'running' | 'done' | 'failed' | 'moved' | 'stopped'
const KINDS: readonly Kind[] = ['running', 'done', 'failed', 'moved', 'stopped']
// The order counts leave a narrow header in: a failed or stopped run, which
// may be collapsed out of the tree, is counted the longest.
const DROP: readonly Kind[] = ['done', 'moved', 'running', 'stopped', 'failed']

const kindOf = (state: string): Kind =>
  isLive(state)
    ? 'running'
    : state === 'done' || state === 'failed' || state === 'moved'
      ? state
      : 'stopped'

const GLYPH: Record<Exclude<Kind, 'running'>, Piece> = {
  done: { text: '✓', color: 'success' },
  failed: { text: '✗', color: 'error' },
  moved: { text: '↪', color: 'warning' },
  stopped: { text: '■', color: 'inactive' },
}

// Record text without control characters, line separators or bidi
// controls, so no line carries an escape or turns the text around.
const clean = (text: string) =>
  text
    .replace(/[\u200e\u200f\u202a-\u202e\u2066-\u2069]/g, '')
    .replace(/[\u0000-\u001f\u007f-\u009f\u2028\u2029]+/g, ' ')
    .trim()

const twoDigits = (n: number) => String(n).padStart(2, '0')

// As 42s, 2m10s or 1h05m; "-" when not known.
const duration = (ms: number) => {
  const seconds = Math.max(0, Math.floor(ms / 1000))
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

const pad = (text: string, width: number) => text + ' '.repeat(Math.max(0, width - cells(text)))
const widthOfLine = (line: Line) => line.reduce((sum, piece) => sum + cells(piece.text), 0)

type Row = {
  key: string
  // The key of the row it hangs under; one not shown means the root.
  parent: string
  start: number
  // Now while it runs, NaN when not known.
  end: number
  kind: Kind
  title: string
  badge: string
  color: Tone
  children: Row[]
}

const rowsOf = (flow: Flow, home: Tone): Row[] => {
  const listed = new Map(flow.ccam.map(one => [one.session_id, one]))
  // The earliest run that follows a moved one goes on with its task; a later
  // one is a resume.
  const firstAfter = new Map<string, CcamAgent>()
  for (const one of flow.ccam) {
    const follows = one.follows ?? ''
    const was = firstAfter.get(follows)
    if (
      listed.get(follows)?.state === 'moved' &&
      (was === undefined || Date.parse(one.started_at) < Date.parse(was.started_at))
    ) {
      firstAfter.set(follows, one)
    }
  }
  const ccam = flow.ccam.map((one): Row => {
    const follows = one.follows ?? ''
    const title = clean(one.title) || '-'
    const account = clean(one.account)
    const afterMove = firstAfter.get(follows) === one

    return {
      key: `c:${one.session_id}`,
      parent: follows === '' ? '' : `c:${follows}`,
      start: Date.parse(one.started_at),
      end: one.ended_at !== '' ? Date.parse(one.ended_at) : isLive(one.state) ? flow.now : NaN,
      kind: kindOf(one.state),
      title: afterMove ? 'after limit' : follows === '' ? title : `↻ ${title}`,
      badge: account,
      color: accountColor(account),
      children: [],
    }
  })
  const native = flow.runs.map((run): Row => {
    const title =
      [clean(run.type), clean(run.description)].filter(part => part !== '').join(': ') || '-'

    return {
      key: `n:${run.key}`,
      parent: run.parentKey === '' ? '' : `n:${run.parentKey}`,
      start: run.startedAt,
      end: run.endedAt > 0 ? run.endedAt : isLive(run.state) ? flow.now : NaN,
      kind: kindOf(run.state),
      title: run.resumed ? `↻ ${title}` : title,
      badge: '·',
      color: home,
      children: [],
    }
  })

  return [...ccam, ...native]
}

// The top-level rows, each holding its children, siblings oldest first.
const treeOf = (rows: Row[]): Row[] => {
  const byKey = new Map(rows.map(row => [row.key, row]))
  const top: Row[] = []
  for (const row of rows) {
    ;(byKey.get(row.parent)?.children ?? top).push(row)
  }
  const order = (list: Row[]) => {
    list.sort((a, b) => a.start - b.start)
    list.forEach(row => order(row.children))
  }
  order(top)

  return top
}

type Entry = { row: Row; lead: string }

const walk = (list: Row[], above = ''): Entry[] =>
  list.flatMap((row, i) => {
    const last = i === list.length - 1

    return [
      { row, lead: above + (last ? '└─' : '├─') },
      ...walk(row.children, above + (last ? '  ' : '│ ')),
    ]
  })

const size = (row: Row): number => row.children.reduce((sum, child) => sum + size(child), 1)
const anyLive = (row: Row): boolean => row.kind === 'running' || row.children.some(anyLive)

// Hides the oldest finished top-level subtrees until the rows and the line
// that counts them fit the budget; live ones always stay.
const collapse = (top: Row[], budget: number) => {
  let count = top.reduce((sum, row) => sum + size(row), 0)
  let hidden = 0
  const kept = top.filter(row => {
    if (count + (hidden > 0 ? 1 : 0) <= budget || anyLive(row)) {
      return true
    }
    hidden += size(row)
    count -= size(row)

    return false
  })

  return { kept, hidden }
}

// Fills a bar from cell x0 to x1 (fractions of a cell, cut at cell 0) in
// eighths, or to its last cell with a ▶ head while live. The length counts
// from the true start, so equal times draw equal lengths; a run that ended
// with no end time draws one eighth.
const paint = (bar: string[], x0: number, x1: number, live: boolean) => {
  if (!Number.isFinite(x0)) {
    return
  }
  const start = Math.max(x0, 0)
  const from = Math.min(Math.floor(start), bar.length - 1)
  if (live) {
    bar.fill('█', from, bar.length - 1)
    bar[bar.length - 1] = '▶'
    return
  }
  const length = Number.isFinite(x1) ? Math.max(1, Math.round((x1 - start) * 8)) : 1
  const eighths = Math.min(length, (bar.length - from) * 8)
  const full = Math.floor(eighths / 8)
  bar.fill('█', from, from + full)
  if (eighths % 8 > 0) {
    bar[from + full] = EIGHTHS.charAt((eighths % 8) - 1)
  }
}

// Bar cells split into colored runs, trailing blanks dropped.
const barPieces = (bar: string[], color: Tone): Line =>
  [...bar.join('').trimEnd().matchAll(/ +|[^ ]+/g)].map(([run]) =>
    run.startsWith(' ') ? { text: run } : { text: run, color },
  )

// ◆ main, then the account after gap when known.
const mainPieces = (account: string, home: Tone, gap: string): Line =>
  account === ''
    ? [{ text: '◆', color: home }, { text: ' main' }]
    : [{ text: '◆', color: home }, { text: ' main' }, { text: gap }, { text: account, color: home }]

// The first line: the session, working or idle, and the state counts that
// fit, right-aligned, dropped in DROP order.
const header = (main: Line, rows: Row[], spans: Span[], columns: number): Line => {
  const last = spans.at(-1)
  const head: Line = [
    ...main,
    { text: '  ' },
    last !== undefined && last.end === 0
      ? { text: 'working', color: 'claude' }
      : { text: 'idle', color: 'inactive' },
  ]
  let kinds = KINDS.filter(kind => rows.some(row => row.kind === kind))
  for (const drop of DROP) {
    const tail = kinds.flatMap((kind, i): Line => {
      const n = rows.filter(row => row.kind === kind).length
      const color = kind === 'running' ? undefined : GLYPH[kind].color
      const piece: Piece = { text: `${n} ${kind}`, ...(color && { color }) }

      return i === 0 ? [piece] : [{ text: ' · ' }, piece]
    })
    const gap = columns - widthOfLine(head) - widthOfLine(tail)
    if (tail.length > 0 && gap >= 2) {
      return [...head, { text: ' '.repeat(gap) }, ...tail]
    }
    kinds = kinds.filter(kind => kind !== drop)
  }

  return head
}

// The line cut to width cells.
const fit = (line: Line, width: number): Line => {
  const out: Line = []
  let used = 0
  for (const piece of line) {
    const next = cells(piece.text)
    if (used + next <= width) {
      out.push(piece)
      used += next
      continue
    }
    const text = clip(piece.text, width - used)
    if (text !== '') {
      out.push({ ...piece, text })
    }
    break
  }

  return out
}

export const layout = (flow: Flow): Line[] => {
  const { columns, now } = flow
  const account = clean(flow.account)
  const home: Tone = account === '' ? 'claude' : accountColor(account)
  const all = rowsOf(flow, home)
  const head = header(mainPieces(account, home, ' · '), all, flow.spans, columns)
  // Nothing ran yet: no axis and no root row under the header.
  if (all.length === 0) {
    return [fit(head, columns)]
  }
  const top = treeOf(all)
  const entries = walk(top)
  const root = mainPieces(account, home, '  ')

  // Bars need BAR_MIN cells beside the tree (titles up to TITLE_MAX), the
  // badge and the elapsed column; else they go, then the elapsed column.
  const times = new Map(all.map(row => [row, duration(row.end - row.start)]))
  const badgeW = Math.max(0, ...all.map(row => cells(row.badge)))
  const timeW = Math.max(0, ...[...times.values()].map(cells))
  const leadW = Math.max(0, ...entries.map(entry => cells(entry.lead) + 2))
  const treeW = Math.max(
    0,
    ...entries.map(entry => cells(entry.lead) + 2 + Math.min(cells(entry.row.title), TITLE_MAX)),
  )
  const leftW = Math.max(widthOfLine(root), treeW + 2 + badgeW + timeW)
  const barW = columns - leftW - 1
  const wide = barW >= BAR_MIN
  const showTime = wide || columns - leadW - 2 - badgeW - timeW >= TITLE_MIN

  const { kept, hidden } = collapse(top, flow.rows - (wide ? 3 : 1))
  const shown = walk(kept)

  // The shared time axis, from the earliest shown start to now, so turns
  // hours earlier do not squeeze the bars; the turns only when no row shows.
  const starts = shown.map(entry => entry.row.start).filter(Number.isFinite)
  const t0 = Math.min(
    now - 60_000,
    ...(starts.length > 0 ? starts : flow.spans.map(span => span.start)),
  )
  const at = (t: number) => ((t - t0) / (now - t0)) * barW
  const blank = () => new Array<string>(barW).fill(' ')

  const lines: Line[] = [head]
  if (wide) {
    const label = ` ${duration(now - t0)} `
    const dashes = barW - 2 - cells(label)
    const axis =
      dashes >= 2
        ? `├${'─'.repeat(Math.floor(dashes / 2))}${label}${'─'.repeat(Math.ceil(dashes / 2))}┤`
        : `├${'─'.repeat(barW - 2)}┤`
    lines.push([{ text: ' '.repeat(leftW + 1) }, { text: axis, dim: true }])

    const bar = blank()
    // A turn that began before the axis is cut at its start; one that
    // ended before it draws nothing.
    for (const span of flow.spans) {
      if (span.end === 0 || span.end >= t0) {
        paint(bar, at(span.start), at(span.end), span.end === 0)
      }
    }
    const pieces = barPieces(bar, home)
    lines.push(
      pieces.length === 0
        ? root
        : [...root, { text: ' '.repeat(leftW - widthOfLine(root) + 1) }, ...pieces],
    )
  }
  if (hidden > 0) {
    lines.push([
      { text: kept.length > 0 ? '├─' : '└─', dim: true },
      { text: `… ${hidden} earlier finished`, dim: true },
    ])
  }

  const spinner = SPINNER.charAt(Math.floor(now / 1000) % SPINNER.length)
  for (const { row, lead } of shown) {
    const live = row.kind === 'running'
    const glyph: Piece =
      row.kind === 'running' ? { text: spinner, color: row.color } : GLYPH[row.kind]
    const time = (times.get(row) ?? '-').padStart(timeW)
    const room = wide
      ? leftW - 2 - badgeW - timeW - cells(lead) - 2
      : columns - cells(lead) - 3 - badgeW - (showTime ? 1 + timeW : 0)
    const line: Line = [
      { text: lead },
      glyph,
      { text: ` ${pad(clip(row.title, wide ? Math.min(room, TITLE_MAX) : room), room)}` },
      { text: ` ${pad(row.badge, badgeW)}`, color: row.color },
    ]
    if (wide) {
      const bar = blank()
      paint(bar, at(row.start), at(row.end), live)
      line.push({ text: ` ${time} ` }, ...barPieces(bar, row.color))
    } else if (showTime) {
      line.push({ text: ` ${time}` })
    }
    lines.push(live ? line : line.map(piece => (piece === glyph ? piece : { ...piece, dim: true })))
  }

  return lines.map(line => fit(line, columns))
}
