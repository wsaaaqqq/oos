# AGENTS.md — oos

Single-binary Go TUI to search across all OpenCode sessions from all projects at once — find any session by keyword and resume the conversation instantly.

## Commands

```bash
go build -o oos.exe .             # build
go vet ./...                       # lint
python scripts/sync-gitee.py       # sync GitHub relase → Gitee

# Release
git tag v1.x.x && git push --tags  # triggers .github/workflows/release.yml
```

No test suite. `go build` + `go vet` is the only verification. CI runs `go vet ./...` on push/PR to master.

## Architecture

```
session.go   — SQLite read-only: loads session + part tables, only at startup
filter.go    — keyword parsing + in-memory matching, called on every keystroke
tui.go       — bubbletea TUI: search bar, result list (3-column fixed-width), status bar
main.go      — entrypoint (version/upgrade/monitor flags), runs TUI
```

All files are `package main`. No internal packages.

## Database details

Path: `~/.local/share/opencode/opencode.db` (SQLite, read-only via `modernc.org/sqlite`).

Key tables:
- `session` — id, title, slug, directory, model (JSON), agent, parent_id, time_updated
- `part` — linked to `message` via `message_id`; `data` is JSON with `type`/`text` fields
- `message` — has `data` JSON with `role` but NO text content; actual text is in `part`

Sessions with `parent_id IS NOT NULL AND parent_id != ''` are subagent sessions (explore/general), excluded by SQL filter. Changing this requires updating the WHERE clause in `loadSessionRows`.

User's first question: first `part` row for the first user `message` with `type: "text"`. Stored as `Session.FirstUserMsg` for display and keyword matching.

`LoadAllMessages` queries all text parts across all sessions and builds the in-memory history index used by every search.

## Display quirks

Column widths are hardcoded constants in `tui.go`: `colTitle=24`, `colMsg=56`, `colTime=11`. Column separator is ` │ ` (3 cols). Total line width is 2 + 24 + 3 + 56 + 3 + 11 = 99 cols.

`displayWidth()` counts runes > 127 as 2 columns (CJK). This must match how the terminal renders wide chars, or columns misalign.

`truncateCols()` hard-cuts at display-width boundary with no ellipsis.

`highlightMatches()` must be called AFTER `truncateCols()` — if highlighting inserts ANSI codes first, truncation counts them as display width and breaks alignment.

Directory column uses `formatDir()`: leaf directory in full, parents abbreviated to first char moving right-to-left, `!` prefix if parts were dropped.

Message column uses `ctxSnippet()`: finds first matching keyword, shifts view so keyword is ~20% from left edge.

`findBestMsg()`: when keywords exist but not in `FirstUserMsg`, searches all loaded messages for first hit to display.

## Search flow

```
ParseKeys() → Filter (Include/Exclude via space-split + '!' prefix)
FilterSessions() → MatchSession() → sessionContains() OR msgsContain()
```

`msgMap()` returns `m.allMsgs` (the full history index). There is no search-mode toggle: history is always searched once loaded.

### Staged startup

Startup is staged so the list paints fast:

1. `loadSessionsCmd` → `LoadSessions(db, 100)`: the 100 most recent sessions plus their first user message. Rendered immediately; typing filters right away.
2. `loadMoreSessionsCmd` → `LoadSessionsExcluding(db, ids)`: the remaining sessions stream in and are merged (`mergeSessions`, deduped by ID, sorted by `time_updated`).
3. `loadMsgsCmd` → `LoadAllMessages`: full history, in one sequential scan.

The search bar tag has exactly two states: `last 100 session loaded` until **both** sessions and history are done, then `all session loaded`. Results may grow while loading (expected).

Filtering is NOT blocked while loading (there is no loading gate); early keystrokes match only the data loaded so far.

Performance gotcha: do **not** turn `LoadAllMessages` into per-session `session_id IN (...)` batches. Scoped queries use index seeks (random I/O) and measured ~34s cold vs ~13s for the single sequential scan on a 3GB db. `loadFirstUserTexts` *does* use `session_id IN (...)` (bounded by the 100-session batch), which is fine.

## User question picker (Alt+S)

- Available only with a selected session. `LoadUserQuestions(dbPath, sessionID)` reads all `role=user` messages and non-synthetic/non-ignored text parts from SQLite, newest first; do not use the paginated OpenCode TUI message cache.
- `questionMode`: 0=closed, 1=question list/filter, 2=action menu. Esc from action menu returns to the list; Esc from list returns to main results.
- Picker is centered at ~90% of terminal width/height, with 3 columns: sequence, question, timestamp. CJK width/truncation uses `displayWidth`/`truncateCols`/`padCols`.
- Actions: Enter opens a menu with Fork (OpenCode API `POST /session/:sessionID/fork`; boundary user message is excluded, so restore it to the new TUI input using `/tui/append-prompt`) or Copy question text. `Ctrl+D` anywhere in the picker immediately deletes the whole session.
- Fork uses a temporary loopback `opencode serve` with generated Basic Auth credentials; `ForkSessionAtMessage` must clean up that server on every path. The new TUI gets its own explicit loopback port and credentials so oos can append the restored prompt without submitting it.

## Keyboard handling

`Update` checks keys in this order: question picker → `Ctrl+K` action palette → `Ctrl+O` prefix → Alt/Option shortcuts → `Ctrl+D` → text input.

- `paletteItems` in `tui.go` is the single list behind the `Ctrl+K` menu; each row carries an action constant.
- Actions are mnemonic letters shared by the palette and the `Ctrl+O` prefix: `o` open, `u` user questions, `c` copy path, `m` monitor, `d` delete, `q` quit.
- Alt/Option keeps its historical letters (`S` questions, `Q` copy, `M` monitor). `shortcutKey` maps both Meta keys and the macOS composed characters (`optionAliases`) to the same action constants.
- The `Ctrl+O` prefix consumes exactly one key; anything unrecognized cancels it.

## Release

Do NOT tag or publish unless the user explicitly says "发版", "发布", "release", or similar.

### Versioning

`v<major>.<minor>.<bugfix>`

| bump | trigger | example |
|---|---|---|
| major | breaking changes / major feature overhaul | TUI rewrite |
| minor | new features / functional improvements | new shortcut, Enter-keep-open |
| bugfix | bug fixes only | cross-compile fix, fallback fix |

### Workflow

- `.goreleaser.yml` produces 6 binaries (windows/linux/darwin × amd64/arm64) as raw binaries (no archive, no zip)
- CI: `ci.yml` runs on push/PR to master, just `go build` + `go vet`
- Release: `release.yml` triggered by `v*` tag push, uses GoReleaser
- `PROMO.md` is promo copy for social platforms, not part of the tool
- `scripts/sync-gitee.py` syncs binaries from GitHub release to Gitee, using `git credential fill` for token

## Publishing to Gitee

Two repos: GitHub (`wsaaaqqq/oos`) and Gitee (`haitao666/oos`). Code syncs automatically via Gitee import. Release binaries must be uploaded manually.

Full release workflow:

```bash
# 1. Code is pushed to GitHub (already done)
# 2. Tag and push to trigger GitHub Release
git tag v1.0.2 && git push --tags
# → .github/workflows/release.yml builds 6 platform binaries via GoReleaser

# 3. Wait for GitHub Release to finish (~2 min)
gh run watch

# 4. Sync binaries to Gitee
python scripts/sync-gitee.py --tag v1.0.2
# → downloads all assets from GitHub Release, uploads to Gitee Release
# → skips assets that already exist (idempotent)
```

Gitee token: stored in Windows Credential Manager (`git:https://gitee.com`), retrieved by `git credential fill` inside the script. No manual token config needed.

## Gotchas

- `oos.exe` binary is NOT committed; `.gitignore` excludes `*.exe`
- GoReleaser uses `archives.format: binary`, meaning release assets are single files with no .zip/.tar.gz wrapper
- On macOS/Linux, Enter and Alt+M must launch via `tea.ExecProcess`, not `cmd.Start()`. A nil `Stdin`/`Stdout` in `os/exec` means /dev/null, so `Start()` runs the child detached from the terminal: nothing renders and the TUI gives no feedback
- macOS terminals default to sending Option+letter as a composed character (iTerm2 `Option Key Sends = 0` → `œ`/`ß`/`µ`), not ESC+letter, and tmux passes those characters through unchanged. `optionAliases` in `keys_darwin.go` maps them back to the Alt/Q/S/M actions; without it those shortcuts silently type into the search filter. The mapping is US-layout-specific (on a German layout `ß` is a normal key, so typing it triggers the picker)
- `install.sh`/`install.ps1` expect release assets named `oos_{os}_{arch}`, NOT `{project_name}_{os}_{arch}`
- The GoReleaser `name_template` is `oos_{{ .Os }}_{{ .Arch }}`
- On Windows, `openSessionBg()`/`spawnMonitor()` open a Windows Terminal tab via `wt -w 0 nt` (`-w 0` reuses the current window). They locate `wt.exe` under `%LOCALAPPDATA%\Microsoft\WindowsApps` instead of relying on PATH
- The new tab hosts a shell (`cmd /k` or `powershell -NoExit`, matching `parentShellName()` detected from oos's parent process) rather than `opencode` directly, so quitting opencode with Ctrl+C returns to a prompt and does not close the tab
