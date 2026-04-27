package main

import (
	"context"
	"log"
	"os"

	mcpSDK "github.com/modelcontextprotocol/go-sdk/mcp"
	"logcat-mcp/adb"
	"logcat-mcp/mcp"
)

func main() {
	// Allow ADB path override via environment variable
	if adbPath := os.Getenv("ADB_PATH"); adbPath != "" {
		adb.SetConfig(adb.Config{Path: adbPath})
	}

	server := mcpSDK.NewServer(
		&mcpSDK.Implementation{
			Name:    "logcat-mcp",
			Version: "1.0.0",
		},
		&mcpSDK.ServerOptions{},
	)

	mcp.RegisterTools(server)

	log.Println("Starting logcat-mcp server on stdio transport")
	if err := server.Run(context.Background(), &mcpSDK.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
