// One entry of `ccam agent --list --json`.
export type CcamAgent = {
  session_id: string
  account: string
  caller: string
  caller_session: string
  title: string
  cwd: string
  // running, waiting, done, failed, moved or stopped
  state: string
  moved_to: string
  // RFC 3339, UTC
  started_at: string
  // "" while running or waiting
  ended_at: string
}

declare module 'claude-code' {
  interface PluginState {
    'ccam-agents': {
      agents: CcamAgent[]
      // The session ids this process has seen, oldest first, at most 20.
      sessions: string[]
      error: string
      autoOpened: boolean
    }
  }
}
