---
title: Privacy policy
metaTitle: ccam privacy policy
description: What ccam keeps on your computer, which requests it sends and to whom, how to delete its data, and what the ccam.dev website records.
updated: 2027-01-01
published: 2027-01-01
order: 8
translation: source
---

This policy covers the ccam program on Linux, macOS and Windows, its Claude Code plugins and the website ccam.dev. It took effect on January 1, 2027.

ccam runs on your computer. It has no accounts of its own, no server that receives your data, no telemetry and no advertising. The developers of ccam do not receive your logins, your conversations or your usage.

## What ccam keeps on your computer

ccam reads and stores this data to start Claude Code as the account you choose and to show each account's usage:

- **Who each account is.** ccam copies the email address, the account ID, and the ID, name and plan type of the organization from Claude Code's files into `config.toml`. It uses them to list your accounts, to notice a sign-in to another account and to keep automatic choices within one organization.
- **Logins.** Claude Code stores each account's login, in the account's folder or in the system's credential store. ccam reads the access token to look up usage and the refresh token to renew an expired login. It writes a login only when it saves one it has renewed, and never copies a login to another account.
- **API keys and setup tokens.** ccam stores where to read a key or token from, such as the name of an environment variable, and not the key or token itself. It reads it when the account starts and passes it to that Claude Code.
- **Usage and activity.** ccam stores how much of each limit an account has used, token counts, when accounts were last used, and which conversations moved to another account.
- **Conversations.** Claude Code writes its conversation history into the account's folder. ccam reads it to continue a conversation and to count tokens. With `--brief`, ccam saves a summary that contains parts of the conversation.

The [list of files](/docs/commands#files) says where each of these is and how long the temporary ones are kept.

## What ccam sends, and to whom

ccam's own requests go over HTTPS to these services:

| Service | When | What is sent |
| --- | --- | --- |
| Anthropic, `api.anthropic.com` | When a command or the dashboard looks up usage, or ccam chooses an account by its usage | That account's access token |
| Anthropic, `platform.claude.com` | When the dashboard or `ccam usage --refresh` renews an expired login | That account's refresh token and the ID of the sign-in client |
| GitHub, `github.com` | When the dashboard or `ccam update` looks for a newer release, and when an update is downloaded | A request for the release, with nothing about you or your accounts |

As with any request, these services also see your IP address. Anthropic handles what it receives under its own [privacy policy](https://www.anthropic.com/legal/privacy), and GitHub under the [GitHub Privacy Statement](https://docs.github.com/en/site-policy/privacy-policies/github-privacy-statement).

With `usage_source = "claude"`, Claude Code looks up the usage and ccam sends no token for it. ccam does not sell your data or pass it on to anyone else.

## Programs ccam starts

ccam starts other programs for you, and each one handles data under its own terms:

- Claude Code and Claude Desktop send your prompts and files to Anthropic, or to the API endpoint you set for an account. ccam does not read or change that traffic.
- `ccam ccusage` runs ccusage, a separate project, and can download it from npm.
- MCP servers, hooks and plugins you add run inside Claude Code.

## Keeping and deleting your data

The data stays on your computer until you delete it:

- `ccam logout <name>` signs an account out.
- `ccam remove <name>` removes an account. Its folder moves to `~/.local/share/ccam/trash/`, where you can delete it for good. An account registered with `ccam import` keeps its folder and its login.
- `ccam uninstall` lists what it will delete, asks, and then removes every account and ccam's own folders. An imported folder stays. If Homebrew, winget or a `.deb` package installed ccam, run `ccam uninstall` first and then remove the program there: removing only the program leaves the data.

For data that Anthropic holds about your Claude account, contact Anthropic.

## The ccam.dev website

- Cloudflare hosts the site and processes the technical data of each request, such as the IP address, the browser and the page, to deliver and protect the site. This includes requests for the install scripts, whose request logs the developers can see. Cloudflare describes this in its [privacy policy](https://www.cloudflare.com/privacypolicy/).
- Visits are counted with Cloudflare Web Analytics, which sets no cookies.
- Your browser keeps the color theme you chose and whether you closed the language notice. They are not sent to the site.

## Changes and questions

When this policy changes, the date on this page changes too, and the [history of this page](https://github.com/jhyunwoo/ccam/commits/main/site/content/en/docs/privacy.md) on GitHub shows what was different. The English text is the original.

To ask a question about privacy, open an [issue on GitHub](https://github.com/jhyunwoo/ccam/issues). Issues are public, so leave out tokens and personal details.
