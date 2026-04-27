package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	mcpSDK "github.com/modelcontextprotocol/go-sdk/mcp"
	"logcat-mcp/adb"
)

// formatEntry converts a LogEntry to readable text line.
func formatEntry(e LogEntry) string {
	return fmt.Sprintf("[%s] %s pid=%d tid=%d %s: %s",
		e.Level, e.Timestamp, e.PID, e.TID, e.Tag, e.Message)
}

func handleSearchLogs(ctx context.Context, req *mcpSDK.CallToolRequest, args SearchLogsInput) (*mcpSDK.CallToolResult, any, error) {
	if args.Limit == 0 {
		args.Limit = 50
	}

	filter := adb.LogcatFilter{}
	entries, err := adb.ReadLogs(filter, 1000)
	if err != nil {
		return nil, nil, err
	}

	var matched []LogEntry
	query := strings.ToLower(args.Query)
	for _, e := range entries {
		if strings.Contains(strings.ToLower(e.Message), query) ||
			strings.Contains(strings.ToLower(e.Tag), query) {
			matched = append(matched, LogEntry{
				Timestamp: e.Timestamp,
				PID:       e.PID,
				TID:       e.TID,
				Level:     e.Level,
				Tag:       e.Tag,
				Message:   e.Message,
			})
			if len(matched) >= args.Limit {
				break
			}
		}
	}

	if args.Format == "json" {
		return nil, SearchLogsOutput{Entries: matched}, nil
	}

	var lines []string
	for _, e := range matched {
		lines = append(lines, formatEntry(e))
	}
	return &mcpSDK.CallToolResult{
		Content: []mcpSDK.Content{
			&mcpSDK.TextContent{Text: strings.Join(lines, "\n")},
		},
	}, nil, nil
}

func handleFilterLogs(ctx context.Context, req *mcpSDK.CallToolRequest, args FilterLogsInput) (*mcpSDK.CallToolResult, any, error) {
	filter := adb.LogcatFilter{
		Package: args.Package,
		Tag:     args.Tag,
		Level:   args.Level,
	}
	entries, err := adb.ReadLogs(filter, 100)
	if err != nil {
		return nil, nil, err
	}

	result := make([]LogEntry, len(entries))
	for i, e := range entries {
		result[i] = LogEntry{
			Timestamp: e.Timestamp,
			PID:       e.PID,
			TID:       e.TID,
			Level:     e.Level,
			Tag:       e.Tag,
			Message:   e.Message,
		}
	}

	if args.Format == "json" {
		return nil, map[string]any{"entries": result}, nil
	}

	var lines []string
	for _, e := range result {
		lines = append(lines, formatEntry(e))
	}
	return &mcpSDK.CallToolResult{
		Content: []mcpSDK.Content{
			&mcpSDK.TextContent{Text: strings.Join(lines, "\n")},
		},
	}, nil, nil
}

func handleClearLogs(ctx context.Context, req *mcpSDK.CallToolRequest, _ struct{}) (*mcpSDK.CallToolResult, any, error) {
	if err := adb.ClearLogs(); err != nil {
		return nil, nil, err
	}
	return nil, map[string]string{"status": "cleared"}, nil
}

func handleSetLogLevel(ctx context.Context, req *mcpSDK.CallToolRequest, args SetLogLevelInput) (*mcpSDK.CallToolResult, any, error) {
	if err := adb.SetLogLevel(args.Level, ""); err != nil {
		return nil, nil, err
	}
	return nil, map[string]string{"status": "log level set to " + args.Level}, nil
}

func handleFollowLogs(ctx context.Context, req *mcpSDK.CallToolRequest, args FollowLogsInput) (*mcpSDK.CallToolResult, any, error) {
	var filter adb.LogcatFilter
	if args.Filter != nil {
		filter = adb.LogcatFilter{
			Package: args.Filter.Package,
			Tag:     args.Filter.Tag,
			Level:   args.Filter.Level,
		}
	}

	entries, err := adb.StreamLogs(filter, 50)
	if err != nil {
		return nil, nil, err
	}

	result := make([]LogEntry, len(entries))
	for i, e := range entries {
		result[i] = LogEntry{
			Timestamp: e.Timestamp,
			PID:       e.PID,
			TID:       e.TID,
			Level:     e.Level,
			Tag:       e.Tag,
			Message:   e.Message,
		}
	}

	if args.Format == "json" {
		return nil, map[string]any{"entries": result}, nil
	}

	var lines []string
	for _, e := range result {
		lines = append(lines, formatEntry(e))
	}
	return &mcpSDK.CallToolResult{
		Content: []mcpSDK.Content{
			&mcpSDK.TextContent{Text: strings.Join(lines, "\n")},
		},
	}, nil, nil
}

func handleExportLogs(ctx context.Context, req *mcpSDK.CallToolRequest, args ExportLogsInput) (*mcpSDK.CallToolResult, any, error) {
	filter := adb.LogcatFilter{}
	entries, err := adb.ReadLogs(filter, 500)
	if err != nil {
		return nil, nil, err
	}

	var output string
	switch args.Format {
	case "text":
		var lines []string
		for _, e := range entries {
			lines = append(lines, e.Timestamp+" "+e.Level+"/"+e.Tag+": "+e.Message)
		}
		output = strings.Join(lines, "\n")
	case "json":
		data, _ := json.Marshal(entries)
		output = string(data)
	default:
		return nil, nil, &json.UnmarshalFieldError{}
	}

	return &mcpSDK.CallToolResult{
		Content: []mcpSDK.Content{
			&mcpSDK.TextContent{Text: output},
		},
	}, nil, nil
}

// RegisterTools registers all logcat tools with the MCP server.
func RegisterTools(server *mcpSDK.Server) {
	mcpSDK.AddTool(server, SearchLogsTool, handleSearchLogs)
	mcpSDK.AddTool(server, FilterLogsTool, handleFilterLogs)
	mcpSDK.AddTool(server, ClearLogsTool, handleClearLogs)
	mcpSDK.AddTool(server, SetLogLevelTool, handleSetLogLevel)
	mcpSDK.AddTool(server, FollowLogsTool, handleFollowLogs)
	mcpSDK.AddTool(server, ExportLogsTool, handleExportLogs)
}
