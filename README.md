# Q-Reminder

<p align="center">
  <img src="Q-Reminder.png" width="140" alt="Q-Reminder icon">
</p>

Q-Reminder is an ultra-lightweight, offline-first desktop reminder app for Windows.
It lives quietly in the system tray, catches up on anything you missed while your PC
was off, and keeps every reminder in a local SQLite database. No account, no cloud,
no telemetry.

Built with **Go + Fyne** and **go-sqlite3**, with a custom dark/light theme and a
Samsung-Reminder-style task list.

## Highlights

- **Categories, priorities and checklists** – organise reminders the way you think.
- **Repeating reminders** – daily and weekly schedules with automatic catch-up.
- **Rich notes** – write Markdown notes inside a reminder and preview them in the editor.
- **Offline catch-up** – on startup, a “While you were away” summary lists reminders
  that became due while the computer was off.
- **System tray** – closing the window keeps Q-Reminder running in the tray. The tray
  menu can open the app, create a reminder, jump to Today, check for updates or quit.
- **Non-intrusive due popups** – native notifications plus a dismissible in-app toast
  with **Done** and **Snooze 10m** actions.
- **Dark / light theme** – a full custom palette, instant toggle, remembered between runs.
- **GitHub auto-update** – checks the latest release, downloads the Windows build,
  verifies its SHA-256 digest and can replace itself and restart.
- **Star on GitHub** – a support link in Settings points to
  [github.com/Quotient52/Q-Reminder](https://github.com/Quotient52/Q-Reminder).

## Requirements

| Tool | Notes |
| --- | --- |
| Go | 1.23 or newer |
| C compiler | Required by `github.com/mattn/go-sqlite3` (CGO). On Windows, MSYS2 **UCRT64** gcc works well: `C:\msys64\ucrt64\bin`. |
| windres | Optional, from the same MinGW toolchain, used to embed the `.exe` icon and version info. |

## Install

Download the latest package from
[GitHub Releases](https://github.com/Quotient52/Q-Reminder/releases):

- **Q-Reminder-Setup-1.0.1.exe** — per-user Windows installer (no administrator
  rights required). Adds Start Menu/optional desktop shortcuts and an optional
  “start with Windows” task.
- **Q-Reminder-1.0.1-windows-amd64.exe** — portable executable; just run it.

User data is preserved in `%APPDATA%\Q-Reminder` and is not removed by the
installer or uninstaller.

## Build

From the project directory:

```powershell
# Release build (no console window), tests included, icon embedded
.\build.ps1 -Test

# Or double-click / run:
.\build.bat

.\Q-Reminder.exe
```

The script finds Go and gcc, generates `Q-Reminder.ico` from `Q-Reminder.png` when
needed, compiles the Windows resource (`.syso`) for the executable icon, and writes
`Q-Reminder.exe`.

Useful options:

```powershell
.\build.ps1 -Console          # keep a console for logs while debugging
.\build.ps1 -Version 1.2.0    # embed a version in the binary and file properties
.\build.ps1 -NoIcon           # skip ico/windres generation
.\build.ps1 -Go C:\Go\bin\go.exe
```

### Plain `go build`

If you prefer the standard command:

```powershell
$env:CGO_ENABLED = "1"
$env:Path = "C:\msys64\ucrt64\bin;$env:Path"

go build -trimpath -ldflags "-H=windowsgui -s -w" -o Q-Reminder.exe .
```

`Q-Reminder.png` in the project root is the source artwork. At runtime the embedded
icon is used for the window and tray. Run `.\build.ps1` once to generate
`Q-Reminder.ico` and `rsrc_windows_amd64.syso`; a later plain `go build` will then
also carry the executable icon.

### Build the Windows installer

With Inno Setup 6 installed:

```powershell
.\build.ps1
.\build-installer.ps1
```

The per-user installer is written to `dist\Q-Reminder-Setup-1.0.1.exe`.
The installer script lives in `installer\Q-Reminder.iss` and can also be compiled
directly with `ISCC.exe installer\Q-Reminder.iss`.

## Run and use

- Launch `Q-Reminder.exe`. The main window opens; closing it hides it in the tray
  (configurable in **Settings → Close to system tray**).
- Click **New reminder** or press `Ctrl+N` to add a reminder.
- `Ctrl+F` focuses search; `Ctrl+,` opens settings.
- Click the circle on a reminder to complete it. Repeating reminders stay open and
  move to their next occurrence automatically.
- Snooze from the due toast, from a task’s editor, or by clicking **Overdue** in the
  sidebar to see everything that needs attention.
- **Settings → Manage categories** lets you add, rename, recolour or delete categories.
  Deleting a category keeps its reminders and makes them uncategorised.
- Use the theme button in the top bar or sidebar to switch between the dark and light
  palettes.

### Where data lives

By default:

```text
%APPDATA%\Q-Reminder\q-reminder.db
```

The exact path is shown in **Settings → Data**. Use a portable data directory with:

```powershell
.\Q-Reminder.exe -data-dir C:\path\to\data
```

Everything is stored locally: reminders, checklists, categories and preferences.
SQLite runs with foreign keys, WAL mode and a busy timeout.

### Markdown notes

Notes use Markdown, rendered by Fyne’s rich text widget. Supported syntax includes
headings, **bold**, *italic*, lists, quotes, code and links. Toggle **Preview** in the
editor to see the result without leaving the reminder.

## Auto-update and support

Q-Reminder checks the latest GitHub release for
`Quotient52/Q-Reminder`:

```text
https://api.github.com/repos/Quotient52/Q-Reminder/releases/latest
```

The check runs a few seconds after startup (unless disabled) and any time you press
**Settings → Check for updates** or the tray menu’s update item.

1. The newest tag is compared with the running version using semantic-version rules.
2. A Windows `.exe` asset is selected, preferring portable `Q-Reminder` builds for
   amd64 over installers or arm64 builds.
3. The download is written to `%TEMP%\Q-Reminder-updates` and verified against the
   `sha256` digest published by GitHub when present.
4. **Install & restart** launches a small PowerShell helper which waits for
   Q-Reminder to exit, replaces the executable and relaunches it.

If automatic downloads are disabled, you are offered a **Download & install** button
instead. **Later** remembers the dismissed version so the same release is not
downloaded again automatically.

> Releases and the update feed both come from
> [github.com/Quotient52/Q-Reminder](https://github.com/Quotient52/Q-Reminder).
> The portable `Q-Reminder-<version>-windows-amd64.exe` asset is preferred for
> automatic updates; setup packages are ignored by the updater.

Updates need a published release with an `.exe` asset and network access to GitHub.
GitHub rate limits are reported in the settings status; try again later.

## How the offline catch-up works

Every open reminder has a `due_at` timestamp and a `notified_at` marker.

- On startup, `CollectDue(now)` finds reminders with `due_at <= now` and no
  notification marker.
- One-off reminders are marked notified and remain visible as overdue.
- Repeating reminders advance to the next future occurrence (keeping the original
  wall-clock time), and their `missed_count` is increased.
- The resulting events are shown in the **While you were away** dialog and a
  summary notification. The live scheduler uses the same routine every 15 seconds
  and shows a due toast instead.

Because the comparison is done against the persisted database at startup, powering
the PC off has no effect on missed reminders.

## Project layout

| Path | Responsibility |
| --- | --- |
| `main.go` | Entry point, flags, data directory, Fyne app bootstrap. |
| `internal/model` | Reminder, category, subtask and priority types. |
| `internal/store` | SQLite schema, CRUD, filters, stats, due processing. |
| `internal/recur` | Daily/weekly schedule maths and completion advancement. |
| `internal/updater` | GitHub release check, version compare, checksum download, self-replace. |
| `internal/ui` | Fyne window, custom theme, cards, editor, settings, tray, toasts. |
| `internal/assets` | Embedded PNG icons, scaled on demand. |
| `internal/version` | Version/commit/build-date variables set with `-ldflags`. |
| `tools/makeicon` | Converts `Q-Reminder.png` into a multi-size Windows `.ico`. |
| `installer/Q-Reminder.iss` | Inno Setup script for the per-user Windows installer. |
| `build.ps1` / `build.bat` | One-command release build with icon embedding. |
| `build-installer.ps1` | Compiles the installer into `dist/`. |

The database schema is created automatically on first run and seeds three starter
categories: Personal, Work and Ideas. All timestamps are stored as Unix seconds and
displayed in local time.

## Tests

```powershell
$env:CGO_ENABLED = "1"
$env:Path = "C:\msys64\ucrt64\bin;$env:Path"
go test ./internal/...
```

The root package is compiled by `go build`; testing only the library packages avoids
rebuilding the OpenGL/cgo test variant. The test suite covers:

- recurrence advancement, missed-occurrence counts and early/late completion;
- task/category CRUD, filters, search, stats and cascade behaviour;
- offline catch-up idempotency, one-off vs repeating transitions and snoozing;
- semantic version comparison, release parsing, asset selection and checksum
  verification using a local HTTP test server.

UI widgets are exercised by building the application; no network is required for
tests. The updater tests never contact GitHub.

## Troubleshooting

**`gcc: not found` / CGO errors** – install MSYS2 and the UCRT64 toolchain, then
ensure `C:\msys64\ucrt64\bin` is on `PATH`. In PowerShell for the current session:

```powershell
$env:Path = "C:\msys64\ucrt64\bin;$env:Path"
$env:CGO_ENABLED = "1"
```

**No window after launch** – release builds use `-H=windowsgui` and start in the tray.
Look for the Q-Reminder icon near the clock. Build with `.\build.ps1 -Console` to see
logs. The first run may open the missed-reminders dialog after a second.

**No desktop notifications** – check **Settings → Desktop notifications**. Windows
notification settings must allow the app; Fyne sends notifications through
PowerShell’s Windows Runtime bridge.

**Update check says “no published releases”** – the update repository needs at least
one published (non-draft, non-prerelease) GitHub release.

**Icon looks generic in Explorer** – run `.\build.ps1` so `windres` can embed
`Q-Reminder.ico` into `rsrc_windows_amd64.syso`. The runtime window/tray icon comes
from the embedded PNG and always works.

**Reset the app** – quit from the tray, back up and delete
`%APPDATA%\Q-Reminder\q-reminder.db`, then start again.

## Privacy

Q-Reminder stores reminders only in the local SQLite file. The only network request
is the optional GitHub release check/download. No analytics, accounts or cloud sync.

Released under the MIT License. See [LICENSE](LICENSE).
