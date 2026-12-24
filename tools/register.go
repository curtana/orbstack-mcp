package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
)

// RegisterAll registers all OrbStack MCP tools on the server.
// exec runs docker; orb runs orbctl (used only by orbstack_status).
func RegisterAll(server *mcp.Server, exec, orb docker.Executor) {
	registerListContainers(server, exec)
	registerListResources(server, exec)
	registerGetLogs(server, exec)
	registerSearchLogs(server, exec)
	registerComposeLogs(server, exec)
	registerContainerExec(server, exec)
	registerRestartService(server, exec)
	registerContainerStats(server, exec)
	registerContainerInspect(server, exec)
	registerContainerHealth(server, exec)
	registerLogDiff(server, exec)
	registerComposeUpDown(server, exec)
	registerContainerEvents(server, exec)
	registerOrbstackStatus(server, orb, exec)
	registerContainerStartStop(server, exec)
	registerComposeService(server, exec)
	registerContainerRun(server, exec)
}
