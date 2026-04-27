package mcp

import (
	mcpSDK "github.com/modelcontextprotocol/go-sdk/mcp"
)

// LogEntry mirrors adb.LogEntry for JSON serialization.
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	PID       int    `json:"pid"`
	TID       int    `json:"tid"`
	Level     string `json:"level"`
	Tag       string `json:"tag"`
	Message   string `json:"message"`
}

// SearchLogsInput is the input for the search_logs tool.
type SearchLogsInput struct {
	Query  string `json:"query" jsonschema:"text search query to match in log messages"`
	Limit  int    `json:"limit,omitempty" jsonschema:"maximum number of entries to return, default 50"`
	Format string `json:"format,omitempty" jsonschema:"output format: text or json (default text)"`
}

// FilterLogsInput is the input for the filter_logs tool.
type FilterLogsInput struct {
	Package string `json:"package,omitempty" jsonschema:"package name to filter by"`
	Tag     string `json:"tag,omitempty" jsonschema:"log tag to filter by"`
	Level   string `json:"level,omitempty" jsonschema:"minimum log level (V/D/I/W/E)"`
	Format  string `json:"format,omitempty" jsonschema:"output format: text or json (default text)"`
}

// SetLogLevelInput is the input for the set_log_level tool.
type SetLogLevelInput struct {
	Level string `json:"level" jsonschema:"log level: V, D, I, W, or E"`
}

// FollowLogsInput is the input for the follow_logs tool.
type FollowLogsInput struct {
	Filter *FilterLogsInput `json:"filter,omitempty" jsonschema:"optional logcat filter"`
	Format string           `json:"format,omitempty" jsonschema:"output format: text or json (default text)"`
}

// ExportLogsInput is the input for the export_logs tool.
type ExportLogsInput struct {
	Format string `json:"format" jsonschema:"output format: text or json"`
}

// SearchLogsOutput is the output schema for search_logs.
type SearchLogsOutput struct {
	Entries []LogEntry `json:"entries" jsonschema:"matching log entries"`
}

// Tool definitions (Name, Description only — InputSchema auto-generated from struct tags).
var (
	SearchLogsTool = &mcpSDK.Tool{
		Name:        "search_logs",
		Description: "Full-text search through Android logcat entries",
	}

	FilterLogsTool = &mcpSDK.Tool{
		Name:        "filter_logs",
		Description: "Filter logcat entries by package, tag, or log level",
	}

	ClearLogsTool = &mcpSDK.Tool{
		Name:        "clear_logs",
		Description: "Clear the Android log buffer (adb logcat -c)",
	}

	SetLogLevelTool = &mcpSDK.Tool{
		Name:        "set_log_level",
		Description: "Set the minimum log level (V/D/I/W/E) for a tag",
	}

	FollowLogsTool = &mcpSDK.Tool{
		Name:        "follow_logs",
		Description: "Get a batch of recent log entries (polling model, not streaming)",
	}

	ExportLogsTool = &mcpSDK.Tool{
		Name:        "export_logs",
		Description: "Export log entries to text or JSON format",
	}
)
