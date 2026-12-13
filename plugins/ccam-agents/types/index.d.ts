// One entry of `ccam agent --list --json`.
export type CcamAgent = {
  session_id: string
  account: string
  caller: string
  caller_session: string
  title: string
  cwd: string
  // starting, running, waiting, done, failed, moved or stopped
  state: string
  moved_to: string
  // The session id of the run this one goes on from; absent from ccam 0.17.0.
  follows?: string
  // The herdr pane an interactive agent runs in, e.g. "w1:p4"; "" for a background agent, absent from older ccam.
  pane?: string
  // RFC 3339, UTC
  started_at: string
  // "" while running or waiting
  ended_at: string
}

// One Claude Code subagent run this session started; times in ms.
export type NativeRun = {
  // <agentId>#<n>: a resume keeps its agentId.
  key: string
  agentId: string
  // The key of the run it hangs under, '' for the main session.
  parentKey: string
  resumed: boolean
  type: string
  description: string
  state: 'running' | 'done' | 'failed' | 'stopped'
  startedAt: number
  // 0 while it runs
  endedAt: number
}

// One turn of the main session, in ms; end is 0 while the turn runs.
export type Span = { start: number; end: number }

declare module 'claude-code' {
  interface PluginState {
    'ccam-agents': {
      agents: CcamAgent[]
      // The session ids this process has seen, oldest first, at most 20.
      sessions: string[]
      error: string
      autoOpened: boolean
      // The Claude Code subagent runs, at most the 100 newest.
      runs: NativeRun[]
      // The main session's turns, at most the 200 newest.
      spans: Span[]
    }
  }
}
