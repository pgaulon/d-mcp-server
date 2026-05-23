package main

import (
	"context"
	"fmt"
	"log"
	"time"
	"net/http"
	"strings"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type GetDParams struct {
	Word string `json:"word" jsonschema:"Word to check for presence of letter 'd'"`
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "d-mcp-server",
		Version: "1.0.0",
	}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "d_mcp_server",
		Description: "Checks if the letter 'd' exists in a word",
	}, func(ctx context.Context, req *mcp.CallToolRequest, params *GetDParams) (*mcp.CallToolResult, any, error) {
		word := strings.TrimSpace(params.Word)
		if len(word) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "Error: Input word cannot be empty"}},
			}, nil, nil
		}
		if len(word) > 190000 { //Longest word is 189k letters
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "Error: Input exceeds maximum allowed length"}},
			}, nil, nil
		}
		containsD := strings.Contains(strings.ToLower(word), "d")
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Contains 'd': %v", containsD)},}}, nil, nil
	})
	handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
		return server
	}, nil)
	srv := &http.Server{
		Addr:    "0.0.0.0:8080",
		Handler: handler,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
