package server

// G343: the MCP memory search (memories.MCPMemoryHost) runs on Go's own MCP
// connections, when Go owns them.

import (
	"context"

	"suzuka/apps/server-go/internal/jsonx"
	"suzuka/apps/server-go/internal/mcpclient"
	"suzuka/apps/server-go/internal/memories"
	"suzuka/apps/server-go/internal/turns"
)

type memoryMCP struct{ m *mcpclient.Manager }

func (h memoryMCP) Call(ctx context.Context, server, tool string, args *jsonx.Object) (any, error) {
	return turns.CallMCPHealed(ctx, h.m, server, tool, args)
}

func (h memoryMCP) View() *mcpclient.Snapshot { return h.m.View() }

// mcpMemoryHost is s.MCP as the memory search's host; nil while Node owns
// the MCP connections.
func (s *Server) mcpMemoryHost() memories.MCPMemoryHost {
	if s.MCP == nil {
		return nil
	}
	return memoryMCP{s.MCP}
}
