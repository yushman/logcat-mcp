# Logcat MCP Server

A standalone MCP (Model Context Protocol) server that reads Android logcat via ADB. Works standalone or embedded in the
IntelliJ plugin.

## Tools

| Tool            | Description                            | Parameters                                                     |
|-----------------|----------------------------------------|----------------------------------------------------------------|
| `search_logs`   | Full-text search through log entries   | `query: string`, `limit?: number`, `format?: "text" \| "json"` |
| `filter_logs`   | Filter by tag or log level             | `tag?: string`, `level?: string`, `format?: "text" \| "json"`  |
| `clear_logs`    | Clear the Android log buffer           | none                                                           |
| `set_log_level` | Set minimum log level                  | `level: "V" \| "D" \| "I" \| "W" \| "E"`                       |
| `follow_logs`   | Get recent logs (batch, polling model) | `filter?: FilterLogsInput`, `format?: "text" \| "json"`        |
| `export_logs`   | Export logs to text or JSON            | `format: "text" \| "json"`                                     |

### Output Format

Log-reading tools (`search_logs`, `filter_logs`, `follow_logs`) default to **text** format:

```
[D] 04-27 10:30:15.123 pid=1234 tid=5678 MyTag: Debug message one
[I] 04-27 10:30:16.456 pid=1234 tid=5678 MyTag: Info message two
```

Structure: `[LEVEL] Timestamp pid=PID tid=TID Tag: Message`

Use `format="json"` to get structured JSON output.

## Quick Start

### Build

```bash
make build
```

### Run Standalone

```bash
make run
```

The server communicates over stdio. Connect an MCP client (e.g., Claude Desktop) to interact with it.

### Add to Claude Desktop

Edit your `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "logcat": {
      "command": "/path/to/logcat-mcp",
      "cwd": "/path/to/LogcatMcpPlugin/src-go"
    }
  }
}
```

### IntelliJ Plugin (Phase 2)

When the plugin is enabled, it spawns the Go binary automatically. Disable the plugin to kill it. See
`Plans/poc-plan.md` for the full roadmap.

## ADB Requirements

- `adb` must be available via PATH, or in a common SDK location, **or** via `ADB_PATH` env var
- A device or emulator must be connected (`adb devices` should show one)
- USB debugging must be enabled on the device

### ADB Path Configuration

The server searches for `adb` in this order:

1. **`ADB_PATH` environment variable** (if set)
2. **`adb` in PATH** (via `which adb`)
3. **Common SDK locations** per platform:

- **macOS**: `~/Library/Android/sdk/platform-tools/adb`, `/usr/local/android-sdk/platform-tools/adb`,
  `/opt/android-sdk/platform-tools/adb`
- **Linux**: `~/Android/Sdk/platform-tools/adb`, `/usr/local/android-sdk/platform-tools/adb`,
  `/opt/android-sdk/platform-tools/adb`, `/usr/lib/android-sdk/platform-tools/adb`
- **Windows**: `%LOCALAPPDATA%\Android\Sdk\platform-tools\adb.exe`, etc.

Example with custom ADB location:

```bash
ADB_PATH=/opt/android-sdk/platform-tools/adb make run
```

## Troubleshooting

**"adb not found"** — The server auto-detects ADB in PATH and common SDK locations. Set `ADB_PATH=/path/to/adb` if it's
elsewhere.

**"device not found"** — Make sure a device is connected: `adb devices`

**No logs returned** — Try `adb logcat -d` manually to verify logs exist.
