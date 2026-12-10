# AI usage logs

Full conversations (prompts and responses) for the Eneba Marketplace project.

## Two layers

Every transcript is written twice, from the same source, by the same hook run:

| Layer | File | Contains |
|---|---|---|
| **Clean log** (read this) | `ai-logs/<name>.md` | User messages and assistant text replies, verbatim and timestamped. Each tool call is one stub line, `[Tool: key argument]` (for example `[Write: c:\...\README.md]` or `[PowerShell: git status]`). Each tool result is `[Result: ok]` or `[Result: error]`. |
| **Full log** (evidence) | `ai-logs/raw/<name>.full.md` | The same messages, plus the complete input of every tool call and the complete tool result, each in a fenced block. Results are labelled `tool_result`. Readable text, no unicode escapes. |

Both layers skip system-reminder and local-command noise that Claude Code injects into messages (`system-reminder`, `local-command-caveat`, `command-name`, `command-message`, `command-args`, local command output).

Use the clean log to follow what was asked and answered. Use the full log when you need to see exactly what a tool call contained or returned.

## Files

| File | Content | How it is produced |
|---|---|---|
| `00-planning-claude-chat.md` | Planning chat | Exported manually by the owner |
| `00-orchestrator.md`, `raw/00-orchestrator.full.md` | Main session (team-lead and owner) | `Stop` hook, appended after every turn |
| `<agent>.md`, `raw/<agent>.full.md` | One pair per agent (`backend-developer`, `frontend-developer`, `qa-tester`, and `team-lead` if it runs as a subagent) | `SubagentStop` hook plus the agent's own logging rule |
| `timeline.md` | One line per task: time, agent, task, outcome | Written by the team-lead |
| `raw/` | The full logs above. At the end of the project, raw session transcripts converted to markdown can be added here as a backup | Hook, then manual export |

## How logging works

- `.claude/settings.json` registers hooks that call `scripts/log-hook.ps1`.
- `SubagentStop` logs the finished subagent's transcript under the agent's name. `Stop` logs the main session as `00-orchestrator`.
- Only new transcript lines are appended each time. Progress is kept in `ai-logs/.state/` (generated, do not commit). A half-written last line is left for the next run.
- Tasks are labelled `Task #N -> agent` so the timeline and the logs cross-reference.
- Each agent definition also contains the rule to append its full prompt and response at the end of every task.
- The same script blocks `git` and `gh` commands that change anything (`PreToolUse` hook), because only the owner does git work.

## Secret redaction

The script redacts only values that look like real secrets, in both layers:

- `JWT_SECRET=` followed by 32 or more base64/hex-like characters.
- The password in a `postgres://user:password@host` URL when it is 16 or more characters.

Values containing placeholder words (`example`, `change`, `your`, `secret`, `xxx`, `random`, `<...>`, `${...}`, `...`) are left alone, so documentation examples such as `JWT_SECRET=change-me` and `postgres://user:password@localhost` stay readable. This is a safety net only: API keys and other secrets are not detected.

## Before pushing

Search both layers for secrets (API keys, DB URLs, JWT secret) and remove anything found.
