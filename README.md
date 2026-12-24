# hark

[![Release](https://img.shields.io/github/v/release/dukex/hark)](https://github.com/dukex/hark/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/dukex/hark.svg)](https://pkg.go.dev/github.com/dukex/hark)
[![License: MIT](https://img.shields.io/badge/license-MIT-yellow.svg)](LICENSE)

**Your coding agent should hear what happens to your work, not wait for you to paste it in.**

Site: [hark.dukex.sh](https://hark.dukex.sh)

## Why

A good teammate notices when a deploy waits for their approval, someone asks for their review in another repository, a colleague pings them in Slack or a task comes due, and gets on with it. Your coding agent doesn't. Tools and MCP servers answer when the agent asks, so the agent only learns what you paste into the chat.

You shouldn't need a hosted agent product, a server or a new account to fix that. The Claude Code you already run, on your own machine, with your own tokens, should be able to react to your work as it happens.

## How

Claude Code can run a command in the background as a Monitor and wake up on every line that command prints. hark is that command. It checks your accounts once a minute and prints one line per event, with fixed fields and a `hark help` written for the agent. The agent reads the line, tells you what it means and offers to handle it.

Nothing runs outside your machine, and hark only reads. The one change it makes is marking the GitHub notifications it printed as read, and the setup prompt tells the agent to ask you before it replies, closes or changes anything.

## What

`hark` is a free, open source CLI in Go, MIT licensed, for Linux and macOS.

```
$ hark github
2026-11-23T10:04:00Z github ci.approval_requested acme/api "erin requested your review to deploy to an environment"
2026-11-23T10:05:00Z github pr.updated acme/lib#126 watching "review_requested" https://github.com/acme/lib/pull/126
2026-11-23T10:40:00Z github pr.changes_requested acme/checkout#15 @carol "move the migration to its own PR (2 inline comments)" https://github.com/acme/checkout/pull/15#pullrequestreview-7
$ hark slack
2026-11-23T10:12:00Z slack slack.mentioned #deploys @ana "<@U012AB> can the refund change wait for the new payments client?" https://example.slack.com/archives/C01/p1732356300000100
$ hark todoist
2026-11-23T11:00:00Z todoist task.due "Send the payments migration plan" https://app.todoist.com/app/task/6X7rM8
```

`hark github` covers every repository you work in, not one pull request: a deploy waiting for you in `acme/api`, a review asked of you in `acme/lib`, changes requested on your own pull request in `acme/checkout`. Each service runs as its own monitor with the same fields, so the agent handles a Slack mention or a task due today the same way.

![hark github printing a requested change, a failed CI run and a new comment, one line each](docs/demo.gif)

- **Works with:** Claude Code (Monitor) and Copilot CLI (`--exit-on-event`). Not Codex yet, see [research/codex.md](research/codex.md).
- **Watches:** GitHub, Slack, Todoist, Jira, Linear, Datadog and Discord, one monitor per service.
- **Needs:** your own tokens, which `hark login` keeps in your keychain. No server, no webhooks, no account.

## Next to Claude Code's own pull request watch

Claude Code can already follow a pull request you are working on: auto-fix in a cloud session and `/steward` in your terminal pick up the review comments and failing checks of a pull request you choose. hark hears what happens outside that pull request: on GitHub the deploys waiting for your approval, review requests, issues and other people's pull requests across every repository, and beyond GitHub your Slack mentions and DMs, Todoist tasks, Jira and Linear issues, Datadog alerts and Discord mentions. They work together: hark tells your agent that Carol asked for changes on another pull request, and you can start a watch on it.

## Quick start

Paste this into Claude Code. It starts with GitHub, which needs no setup if you use `gh`:

```text
Listen to my GitHub with hark while we work.

If `hark` is missing, install it with
`curl -fsSL https://hark.dukex.sh/install | sh`. Run `hark help` and follow it.
Start the GitHub monitor with `--since <yesterday's date>` and tell me what
still needs me from then. After that, tell me when something needs me: a review,
a question on my pull requests, a failed build, a deploy waiting for my
approval. Keep the rest to yourself. Ask me before you reply, close or change
anything.
```

Your agent installs hark, tells you what still needs you since yesterday, and speaks up when something new does. hark marks the GitHub notifications it prints as read, including the ones the agent decides not to mention.

If `gh` isn't logged in, your agent asks you to run `hark login github` in your own terminal. When you want Slack, Todoist, Jira, Linear, Datadog or Discord too, [add the other services](#use-it-from-claude-code-or-another-agent).

## Install

```
curl -fsSL https://hark.dukex.sh/install | sh
```

It downloads the latest release for your OS and architecture (Linux or macOS, amd64 or arm64), checks it against `checksums.txt` and installs it to `~/.local/bin`. Set `HARK_INSTALL_DIR` to install elsewhere, or `HARK_DOWNLOAD_URL=https://github.com/dukex/hark/releases/download/v0.1.0` to pin a version.

With Go: `go install github.com/dukex/hark/cmd/hark@latest`.

`hark --version` (or `-v`) prints the installed version.

### Connecting your accounts

Run `hark login <provider>` for each service you use, in your own terminal:

```
$ hark login jira
JIRA_URL (your Jira Cloud site, like https://example.atlassian.net): https://example.atlassian.net
JIRA_EMAIL (the e-mail of your Atlassian account): you@example.com
JIRA_API_TOKEN (id.atlassian.com, Security, API tokens):
jira saved to the macOS Keychain. Run `hark doctor` to check it.
```

It asks for each value the provider needs, without echoing tokens, and saves them in the macOS Keychain, or in the Secret Service keyring through `secret-tool` on Linux. Without a keychain it saves them in `~/.config/hark/credentials`, readable only by you. Run it again to replace a value. GitHub needs no login if you use `gh`.

hark reads each value from the keychain first, then from that file, and only then from an environment variable of the same name, so tokens you already export keep working. Each provider section below lists the values and where to get them.

### Checking the setup

`hark doctor` checks every provider and exits with 1 if a configured one is broken:

```
hark 0.8.0
datadog
  - not configured: run `hark login datadog`, or set DD_API_KEY, DD_APP_KEY (...)
discord
  - not configured: run `hark login discord`, or set DISCORD_TOKEN and DISCORD_USER_ID (...)
github
  ✓ token: logged in as you
  ✓ notifications: readable
jira
  - not configured: run `hark login jira`, or set JIRA_URL, JIRA_EMAIL, JIRA_API_TOKEN (...)
linear
  - not configured: run `hark login linear`, or set LINEAR_API_KEY (...)
slack
  ✓ token: logged in as you on acme
  ✓ search: 4 mentions and 12 DMs in the last 7 days
  ✓ state: /home/you/.local/state/hark/slack.json
todoist
  ✓ token: valid
  ✗ activity log: GET /api/v1/activities: 403 Forbidden
  ✓ state: /home/you/.local/state/hark/todoist.json
```

Providers that are not configured are listed but don't fail the check.

### Updates

On every start, a released hark checks the latest GitHub release. When it is newer, hark downloads it, verifies the checksum, replaces its own binary and restarts with the same arguments, printing `hark: updated 0.1.0 to v0.2.0, restarting` on stderr. If the check fails, hark warns and keeps running the version it has. Set `HARK_NO_UPDATE=1` to turn it off. Builds from source (`go install`, `go build`) never update themselves on start.

`hark update` updates on demand and exits, printing `hark updated 0.6.0 to v0.7.0` or `hark 0.7.0 is up to date`. It also replaces a build from source with the latest release.

## Use it from Claude Code or another agent

The [quick start](#quick-start) prompt covers GitHub. For the other services, run `hark login <provider>` for each one you use, then paste this prompt into a new session instead. It says what to do with each kind of event, so it is also the one to edit when you want the agent to treat an event differently.

Both prompts also work in Copilot CLI, which has no monitor but wakes the agent when a background command exits: there the agent runs hark with `--exit-on-event` and starts it again after each batch of events.

```text
Watch my Datadog, Discord, GitHub, Jira, Linear, Slack and Todoist activity with hark while we work.

1. If `hark` is not on PATH, install it with
   `curl -fsSL https://hark.dukex.sh/install | sh`.
   Then run `hark help` and read it: it describes every line hark prints,
   every flag and how to restart a monitor without losing events.
2. Run `hark doctor`. If a provider shows `✗`, tell me what failed. Only start
   monitors for providers whose checks all pass. To set up one that is not
   configured, tell me to run `hark login <provider>` in my own terminal;
   never ask me to paste a token here.
   Start a background monitor running `hark github 2>&1`, described as
   "GitHub activity on my issues and PRs", with the longest timeout allowed.
   When it expires, start it again. If more than an hour passed since it
   stopped, add `--since <time of its last line that is not an error>`, so
   nothing in between is lost. If your tool has no monitor but wakes you
   when a background command exits (Copilot CLI does), add `--exit-on-event`
   and run it as a detached background command instead: it exits after
   printing new events, so handle them and start it again right away, with
   `--since <time of its last line that is not an error>`. With neither, run
   it in the background and read its output every few minutes.
3. Each line is one event:
   `<time> github <kind> <repo>#<number> @<actor> [watching] "<text>" <url>`.
   - `issue.commented` / `pr.commented` without `watching`: someone commented on
     my issue or PR. Read the whole comment (`gh issue view` or `gh pr view
     --comments`), tell me what it asks for, and if it is about the work in this
     session, propose the change.
   - `pr.reviewed`, `pr.changes_requested` without `watching`: someone reviewed
     my PR. Read the review and its inline comments (`gh pr view --comments`
     and `gh api repos/<repo>/pulls/<number>/comments`) and tell me what it asks for.
   - `pr.approved`, `issue.closed`, `pr.closed`, `pr.merged`, `pr.opened`: tell me
     in one line.
   - Lines with `watching`: threads I follow but did not open. Mention them only
     if they @mention me or touch what we are working on.
   - `*.updated`: other activity, the text is GitHub's reason (for example
     `review_requested`). Tell me about review requests.
   - `ci.failed`: a workflow failed. Tell me which one and on which branch, and
     offer to read the logs (`gh run list --repo <repo> --branch <branch>`).
   - `ci.approval_requested`: someone is waiting for me to approve a deploy. Tell me.
   - `ci.succeeded`, `ci.cancelled`, `ci.skipped`: stay quiet unless I am
     waiting for that workflow.
   - `error`: hark keeps retrying and prints a repeated error only once. Tell me
     what failed.
   - A line starting with `hark:` means hark stopped. Show it to me.
4. If doctor shows jira working, start another monitor the same way with
   `hark jira 2>&1`, described as "Jira activity on my issues". Jira, Linear,
   Slack, Discord, Todoist and Datadog resume where they stopped on their own,
   so re-arm them without `--since`:
   - `jira.mentioned`, `jira.assigned`: tell me right away.
   - `jira.commented`: tell me what it asks for.
   - `jira.transitioned`: tell me in one line.
   If doctor shows linear working, start `hark linear 2>&1`, described as
   "Linear inbox":
   - `linear.mentioned`, `linear.assigned`: tell me right away.
   - `linear.commented`: tell me what it asks for.
   - `linear.transitioned`: tell me in one line.
   - Other `linear.*` kinds: stay quiet unless they touch this session's work.
   If doctor shows todoist working, start one more with `hark todoist 2>&1`,
   described as "Todoist activity":
   - `task.due`: remind me of what is due today, once.
   - `task.commented`: tell me what the comment says.
   - `task.created`, `task.completed`, `task.rescheduled`: stay quiet unless
     the task is about the work in this session.
   If doctor shows slack working, start `hark slack 2>&1`, described as
   "Slack mentions and DMs":
   - `slack.mentioned`, `slack.dm`: tell me who wrote, where, and what they
     ask for. Do not answer in Slack.
   If doctor shows discord working, start `hark discord 2>&1`, described as
   "Discord mentions and replies":
   - `discord.mentioned`, `discord.replied`: tell me who wrote, in which
     server, and what they ask for. Do not answer in Discord.
   If doctor shows datadog working, ask me which services or teams I own and
   start `hark datadog --filter '<that>' 2>&1`, described as "Datadog
   monitors": without a filter it reports every monitor in the organization.
   - `datadog.alert`, `datadog.no_data`: tell me right away, with the monitor.
   - `datadog.warn`: tell me in one line.
   - `datadog.recovered`: tell me in one line if I was told it was down.
   If I ask to watch only some repos, projects, channels, tasks or services,
   pass `--filter` with the provider's own syntax (see the hark README).
5. Never reply, react, close, mute or change anything on GitHub, Jira, Linear,
   Slack, Discord, Todoist or Datadog without asking me first.
```

## Options

`hark help` (or `hark` alone) prints the full command line reference, written for agents.

`hark <provider> [--since TIME] [--filter RULES] [--exit-on-event]`

### `--since`

`--since TIME` reports events from TIME instead of the default start below. TIME is what hark prints at the start of each line (`2026-11-23T10:05:00Z`, any RFC 3339 offset works) or a date (`2026-11-23`, midnight in your time zone). Jira, Linear, Slack, Discord, Todoist and Datadog already resume from their saved cursor, so `--since` is for going further back or skipping ahead. GitHub has no cursor and starts one hour back, so after a longer gap pass the time of the last line you saw. Use an event line: `error` and `task.due` lines carry the time hark printed them, and resuming from an `error` skips what failed to load.

### `--filter`

`--filter RULES` reports only what matches RULES, written in each provider's own syntax. `error` lines are always printed, and an invalid filter stops hark on start.

| Provider | RULES | Example |
|----------|-------|---------|
| `github` | qualifiers from the github.com notifications search: `repo:owner/name`, `org:owner`, `reason:` (`mention`, `review-requested`, `author`..., with `-` or `_`), `is:issue`, `is:pr`, `is:ci`, `author:<login>` or `author:bot` (any login ending in `[bot]`), each negated with `-` (`-repo:acme/legacy`). Different qualifiers must all match, a repeated one matches any of its values. `OR` matches either side and binds looser than a space, and parentheses group. | `--filter 'org:acme -is:ci'`, `--filter 'org:acme -author:bot'`, `--filter 'org:acme -repo:acme/noisy OR reason:author'` |
| `jira` | JQL, added with AND to the issues you follow | `--filter 'project = PROJ AND priority = High'`, `--filter 'project != OPS'` |
| `linear` | a Linear API `NotificationFilter` as JSON, where `type` is the notification type | `--filter '{"type":{"in":["issueMention","issueCommentMention"]}}'`, `--filter '{"type":{"nin":["issueNewComment"]}}'` |
| `discord` | parameters of Discord's Search Guild Messages, as a query string, added to both searches in every server | `--filter 'author_type=-bot'`, `--filter 'channel_id=41771983423143938'` |
| `slack` | Slack search modifiers, added to the mention and DM searches | `--filter 'in:#deploys'`, `--filter '-in:#random'` |
| `todoist` | a Todoist filter, as in the app | `--filter '#Work & p1'`, `--filter '!#Personal'` |
| `datadog` | Datadog event search, added to `source:alert` | `--filter 'service:checkout'`, `--filter 'team:payments -env:staging'` |

Exclude with `--filter`, not with `grep -v` after hark: GitHub notifications hark prints are marked as read, so a line dropped by a pipe disappears from your unread list unseen.

On GitHub, notifications the filter drops stay unread, and `reason:` only matches notifications, never your own actions. `author:` is who wrote each event, so hark has to open the thread to check it: a thread whose events all come from an author the filter drops, like a review bot's comment, is marked as read, since unread ones would fill the page of 50 notifications hark reads. On Todoist, each minute with activity costs two extra requests to find the tasks that match, and `task.due` lists only tasks due today that match.

### `--exit-on-event`

`--exit-on-event` makes hark exit with status 0 after the first poll that printed an event. It is for agents that have no monitor but are woken when a background command exits, such as Copilot CLI: the agent runs `hark github --exit-on-event 2>&1` as a detached background command, goes idle, and when hark exits it handles the lines and starts hark again. While nothing happens, hark keeps polling and the agent makes no model calls.

hark exits only once the poll is done: GitHub has marked its notifications as read and the other providers have saved their cursor, so the next start picks up right after. `error` lines don't make it exit. On GitHub, pass `--since` with the time of the last event line when starting again, or your own actions made in between are skipped.

## Rate limits and refused tokens

Every service limits how often hark can call it. When a service answers with a rate limit (a 429, a 403 or 503 with `Retry-After`, or a 403 with no requests left), hark sends nothing more to that host until the time the service gives, in `Retry-After` or in its rate limit headers (`X-RateLimit-Remaining` and `X-RateLimit-Reset` on GitHub and Datadog, `X-RateLimit-Requests-Remaining` and `X-RateLimit-Requests-Reset` on Linear). When the service doesn't say, hark waits a minute, then 2, 4, 8 and 16 minutes while the limit lasts. It prints one `error` line for the whole wait:

```
2026-11-23T10:30:00Z github error "api.github.com asked to slow down, the next request goes at 2026-11-23T10:42:00Z"
```

A response that says no requests are left also makes hark wait for the reset before the next one, so it doesn't spend the limit on a request that would fail.

When a service refuses the token (a 401, Slack's `invalid_auth`, `token_expired`, `token_revoked`, `not_authed` or `account_inactive`, or Datadog's 403), polling again won't help, so hark prints the `error` line and stops, exit 1:

```
hark: slack rejected the token (search.messages: token_revoked): run `hark login slack` in your own terminal, then start hark again
```

The setup prompt tells the agent to show you any `hark:` line. Starting that monitor again without a new token stops the same way.

## GitHub

`hark github` uses `GITHUB_TOKEN`, or the token from `gh auth token`. Set `HARK_GITHUB_API` for GitHub Enterprise.

GitHub has no per-user webhooks, so hark polls every minute:

- `/notifications` for activity by others on issues and PRs you authored or watch. Threads authored by someone else are marked `watching`.
- `/users/{you}/events` for your own actions, which GitHub never notifies you about.

hark reads only unread notifications and marks each thread as read once it has printed it, so a restarted hark, or a second consumer, never sees the same notification twice. On startup it picks up unread notifications from the last hour, or from `--since`, which covers the gap while a monitor is re-armed; older unread ones are left untouched. Notifications already marked as read, by hark or on github.com, are not reported again even if they fall after `--since`. Threads hark does not report (releases, discussions) stay unread. Opening a thread on github.com marks it as read too, so hark skips it.

Known limits:

- GitHub delays the events API by 30 seconds up to a few hours, so your own actions can show up late.
- Each poll reports only the latest comment on a thread. Two comments within a minute show as one.
- Each poll reads one page of 50 notifications. Threads hark handles are marked as read and leave the page, so a `--since` far back takes a few polls to catch up. Threads it skips (releases, discussions, or dropped by `--filter`) stay unread and keep their place, so 50 of them hide anything older.

| Kind | When |
|------|------|
| `issue.commented`, `pr.commented` | someone comments |
| `issue.closed`, `pr.closed`, `pr.merged` | someone, or you, closes or merges |
| `pr.opened` | you open a PR |
| `pr.reviewed`, `pr.approved`, `pr.changes_requested` | someone reviews your PR, or one you watch; the text is the review body, or its first inline comment, plus the inline comment count. `pr.approved` and `pr.changes_requested` also come when you approve or request changes, with the PR title as text |
| `issue.updated`, `pr.updated` | other thread activity, with the notification reason as text |
| `ci.failed`, `ci.succeeded`, `ci.cancelled`, `ci.skipped` | a workflow run you get notified about finished; the text is GitHub's title, with workflow and branch |
| `ci.approval_requested` | someone asked you to approve a deployment |
| `error` | a request failed or got no answer for a minute; hark keeps polling and prints the same error only once until another event arrives |

## Jira

`hark jira` needs `JIRA_URL` (for example `https://yourcompany.atlassian.net`), `JIRA_EMAIL` and `JIRA_API_TOKEN`, from id.atlassian.com, Security, API tokens. Every minute it searches the issues you are assigned to, reported or watch, and reads their comments and history. Your own actions are skipped.

Like Todoist, it keeps its cursor in `~/.local/state/hark/jira.json` and the first run picks up the last hour. `--since` replaces the saved cursor.

| Kind | When |
|------|------|
| `jira.commented` | someone comments; the text starts with their name |
| `jira.mentioned` | a comment @mentions you |
| `jira.transitioned` | the status changes, for example `In Progress to Done` |
| `jira.assigned` | someone assigns the issue to you |
| `error` | a request failed or got no answer for a minute; hark keeps polling and prints the same error only once until another event arrives |

Mentions on issues you don't follow are not reported.

## Linear

`hark linear` needs `LINEAR_API_KEY`, a personal API key from Linear, Settings, Security & access, Personal API keys. Every minute it reads your Linear inbox notifications, archived ones included, so what you clear in the app while hark is stopped is still reported.

It keeps its cursor in `~/.local/state/hark/linear.json` and the first run picks up the last hour. `--since` replaces the saved cursor.

| Kind | When |
|------|------|
| `linear.mentioned` | someone mentions you in an issue (the text is the title) or a comment (the text is the comment) |
| `linear.assigned` | someone assigns an issue to you |
| `linear.commented` | someone comments on an issue you are subscribed to |
| `linear.transitioned` | the status changes; the text ends with the status the issue has now |
| `linear.<type>` | any other notification, like `linear.unassigned_from_you` or `linear.emoji_reaction` |
| `error` | a request failed or got no answer for a minute; hark keeps polling and prints the same error only once until another event arrives |

What reaches your inbox depends on your notification settings in Linear. A notification created more than 5 minutes before Linear returns it is missed.

## Slack

`hark slack` needs `SLACK_TOKEN`, a user token (`xoxp-`) with the `search:read` scope:

1. At [api.slack.com/apps](https://api.slack.com/apps), Create New App, From scratch, in your workspace.
2. In OAuth & Permissions, under User Token Scopes (not Bot Token Scopes), add `search:read`.
3. Install to Workspace (some workspaces need an admin to approve it) and copy the User OAuth Token.

Every minute it runs two Slack searches, `<@you>` for mentions and `to:me` for DMs, and reports what others wrote. Your own messages are skipped. It keeps its cursor in `~/.local/state/hark/slack.json`, the first run picks up the last hour, and `--since` replaces the saved cursor.

| Kind | When |
|------|------|
| `slack.mentioned` | someone @mentions you, in a channel or a DM |
| `slack.dm` | someone writes to you in a DM or group DM |
| `error` | a request failed or got no answer for a minute; hark keeps polling and prints the same error only once until another event arrives |

Search sees a message once Slack indexes it, usually within a minute; one indexed more than 5 minutes late is missed. Slack can return only one of several matches that sit close together, and the search filters set in your Slack app apply. Threads you are in are reported only when they mention you. `hark doctor` shows how many mentions and DMs the search found in the last 7 days, so you can tell whether it sees your DMs.

## Discord

`hark discord` reads Discord through a bot of your own, because Discord does not allow automating a user account. The bot sees only the servers it was added to, and never your DMs. To set it up:

1. At [discord.com/developers/applications](https://discord.com/developers/applications), create an application. On its Bot page, reset the token and copy it to `DISCORD_TOKEN`, and turn on Message Content Intent.
2. On the OAuth2 page, in the URL Generator, pick the `bot` scope and the View Channels and Read Message History permissions. Open the generated URL and add the bot to each server you want to watch. Adding a bot needs the Manage Server permission there, so in a server you don't run, ask an admin.
3. In Discord, turn on Settings, Advanced, Developer Mode, then right-click your name and Copy User ID into `DISCORD_USER_ID`.

`hark doctor` shows the bot, whether Message Content Intent is on, whose mentions it watches, which servers it is in, and how many mentions search finds there in the last 7 days.

Every minute, for each server, it runs Discord's message search twice: messages that mention you, and replies to your messages. Each server keeps its own cursor in `~/.local/state/hark/discord.json`, so a server that fails, like one where the bot lost access, does not hold back the others. The first run picks up the last hour. `--since` replaces every cursor.

| Kind | When |
|------|------|
| `discord.mentioned` | someone else's message @mentions you; the text starts with the server name |
| `discord.replied` | someone else replies to your message without mentioning you |
| `error` | a request failed or got no answer for a minute, for example a server that is still being indexed for search; hark keeps polling and prints the same error only once until another event arrives |

Search finds a message once Discord indexes it. A message indexed more than 5 minutes after it was sent is missed. `@everyone`, `@here` and role mentions are not reported.

## Todoist

`hark todoist` needs `TODOIST_API_TOKEN`, from Todoist settings, Integrations, Developer. It polls the activity log every minute, which depends on your Todoist plan having activity history.

hark keeps its cursor in `~/.local/state/hark/todoist.json` (or `$XDG_STATE_HOME/hark`), so a restart continues where it stopped without repeating events. The first run picks up the last hour. `--since` replaces the saved cursor.

| Kind | When |
|------|------|
| `task.created` | a task is added |
| `task.completed` | a task is completed |
| `task.rescheduled` | a task's due date changes; the text ends with the new date, or `removed` |
| `task.commented` | someone comments on a task |
| `task.due` | once a day, for each task due today |
| `error` | a request failed or got no answer for a minute; hark keeps polling and prints the same error only once until another event arrives |

## Datadog

`hark datadog` needs `DD_API_KEY` and `DD_APP_KEY` (an application key that can read events), from Organization Settings, and `DD_SITE` if your site is not `datadoghq.com` (for example `datadoghq.eu` or `us5.datadoghq.com`). Every minute it reads the monitor alert events (`source:alert`) of the whole organization, so pass `--filter` with the services, teams or tags you own. A filter with a tag that does not exist is not an error, it just matches nothing.

It keeps its cursor in `~/.local/state/hark/datadog.json` and the first run picks up the last hour. `--since` replaces the saved cursor.

| Kind | When |
|------|------|
| `datadog.alert` | a monitor, or one group of a multi alert monitor, goes into Alert |
| `datadog.warn` | it goes into Warn |
| `datadog.no_data` | it stops receiving data |
| `datadog.recovered` | it goes back to OK |
| `error` | a request failed or got no answer for a minute; hark keeps polling and prints the same error only once until another event arrives |

The text is the event title, the link opens the monitor. Re-notifications, and transitions that keep the same state, are not reported. Each poll looks 5 minutes back for events Datadog indexed late; anything later than that is missed.

## Adding a provider

Implement `hark.Provider` and register a constructor in `providers` in `cmd/hark/main.go`. The constructor returns an error wrapping `errNotConfigured` when credentials are missing, so `hark doctor` can tell "not configured" from "broken". List the values it reads in `logins` in `cmd/hark/credentials.go`, so `hark login` asks for them and hark looks them up in the keychain.

```go
type Provider interface {
	Watch(ctx context.Context, emit func(Event)) error
	Doctor(ctx context.Context) []Check
}
```

Send requests through `http.DefaultClient`, which follows rate limits for you. Pass an unexpected status through `hark.StatusError`, or `hark.Rejected` for a service that refuses a token in another way, and put the error in the `Err` of the `error` event, so hark stops when the token is refused.

## License

hark is free and open source under the [MIT License](LICENSE).
