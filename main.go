package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
	"github.com/otsukatsuka/orbstack-mcp/tools"
)

func main() {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "orbstack-mcp",
			Version: "0.10.0",
		},
		nil,
	)

	exec := docker.NewCLI()
	orb := docker.NewOrbctlCLI()
	tools.RegisterAll(server, exec, orb)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
