package main

import (
	"context"

	"github.com/abhaar/mcp-server/v2/tools/eth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "getBalance",
			Version: "1.0.0",
		},
		nil,
	)

	mcp.AddTool(server, &mcp.Tool{Name: "balanceGetter", Description: "get ethereum balance"}, eth.GetBalance)
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		panic(err)
	}
}
