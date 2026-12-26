---
title: Several Claude Code accounts in VS Code
description: Give each folder its own Claude account in the Claude Code extension for VS Code, with one VS Code profile per ccam account. What works there and what does not.
updated: 2026-12-27
order: 2
translation: source
---

The Claude Code extension for VS Code uses `~/.claude`, whatever accounts ccam has. With one VS Code profile per account, each folder opens with its own account:

- Two windows can run two accounts at the same time.
- VS Code remembers the profile of a folder, also after a restart.
- The extension uses the login ccam already has. You do not sign in again.

In VS Code's integrated terminal you need none of this: `ccam work` works there as in any terminal.

## Set it up

Do this once per account. The example uses the account `work` and the folder `~/code/company`.

**1. Find the account's folder.** `ccam list --json` prints it as `dir`:

```console
$ ccam list --json | grep '"dir"'
    "dir": "/home/me/.local/share/ccam/profiles/work",
```

**2. Make a VS Code profile.** Open the Command Palette, run **Profiles: New Profile…**, name it `work` and copy from the Default profile, so your extensions and settings come along.

**3. Point the profile at the account.** In a window that uses the new profile, run **Preferences: Open User Settings (JSON)** and add this, with the path from step 1:

```json
{
  "claudeCode.environmentVariables": [
    { "name": "CLAUDE_CONFIG_DIR", "value": "/home/me/.local/share/ccam/profiles/work" }
  ]
}
```

Write the full path: the extension ignores `~` and relative paths. On Windows, double each backslash: `"C:\\Users\\me\\.local\\share\\ccam\\profiles\\work"`.

**4. Open the folder with the profile.**

```sh
code --profile work ~/code/company
```

You need `--profile` only the first time. From then on VS Code opens that folder with the profile `work`, however you open it.

**5. Check the account.** In the Claude Code panel, type `/` and choose **Status**. It shows the account you are signed in as.

## What works there

| | In VS Code |
| --- | --- |
| Login | The account's own, the same as `ccam work` |
| Shared settings, `CLAUDE.md`, skills, plugins and conversation history | Yes, they are linked into the account's folder ([sharing](/features/share)) |
| Shared MCP servers | Only after ccam copies them into the account's `.claude.json`, see below |
| Moving a conversation to another account | No. Since version 2.1.347 the extension [refuses](https://github.com/anthropics/claude-code/issues/117760) to continue a conversation under another sign-in; it offers a copy |
| `auto_switch`, `relay`, `ccam folder` | No, they work when ccam starts Claude Code |
| [API accounts](/features/api) | No, ccam passes their settings when it starts Claude Code |

**MCP servers.** ccam normally passes shared servers when it starts Claude Code, and here VS Code starts it. Put `mcp_strategy = "sync"` at the top of `~/.config/ccam/config.toml` and close the VS Code windows and sessions of that account, because ccam does not write to an account in use. Then run `ccam work` once: ccam copies the shared servers into the account's `.claude.json`. Do the same after you change the shared servers.

## What to avoid

- **Switch account in the extension.** It signs the folder itself in to another account, so `ccam work` uses that account too. Open a folder with another profile instead.
- **`CLAUDE_CONFIG_DIR=… code <folder>`.** It looks as if it works. But every folder you open later in the same VS Code gets that account too, and after a restart the account is gone.
- **`claudeCode.claudeProcessWrapper`.** With a wrapper, sessions start in the default permission mode, and the extension can no longer delete sessions or read the terminal.
- **The project's `.vscode/settings.json`.** VS Code ignores `claudeCode.environmentVariables` there.

Checked with VS Code 1.151 and the Claude Code extension 2.1.358 on macOS.
