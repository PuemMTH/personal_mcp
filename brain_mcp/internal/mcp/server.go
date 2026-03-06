package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"brain_mcp/internal/domain"
	"brain_mcp/internal/service"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type Server struct {
	svc    *service.MemoryService
	mcpSrv *server.MCPServer
}

func NewServer(svc *service.MemoryService) *Server {
	s := &Server{svc: svc}

	s.mcpSrv = server.NewMCPServer(
		"brain-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	s.registerTools()
	return s
}

func (s *Server) ServeStdio() error {
	return server.ServeStdio(s.mcpSrv)
}

func (s *Server) ServeSSE(addr string) error {
	sse := server.NewSSEServer(s.mcpSrv, server.WithBaseURL("http://"+addr))
	return sse.Start(addr)
}

func (s *Server) registerTools() {
	s.mcpSrv.AddTool(
		mcp.NewTool("store_memory",
			mcp.WithDescription("Store a new memory or piece of knowledge in the brain"),
			mcp.WithString("content", mcp.Required(), mcp.Description("The content to remember")),
			mcp.WithString("summary", mcp.Description("A short summary of the content")),
			mcp.WithArray("tags", mcp.Description("Tags to categorize this memory")),
			mcp.WithString("cmd", mcp.Description("The AI command or tool name that triggered this memory (e.g. 'summarize', 'plan', 'debug')")),
		),
		s.handleStoreMemory,
	)

	s.mcpSrv.AddTool(
		mcp.NewTool("search_memories",
			mcp.WithDescription("Search memories by semantic similarity using a natural language query"),
			mcp.WithString("query",
				mcp.Required(),
				mcp.Description("Natural language query — will be embedded automatically"),
			),
			mcp.WithNumber("limit", mcp.Description("Max number of results (default 5)")),
		),
		s.handleSearchMemories,
	)

	s.mcpSrv.AddTool(
		mcp.NewTool("list_memories",
			mcp.WithDescription("List stored memories with pagination"),
			mcp.WithNumber("limit", mcp.Description("Number of results (default 20)")),
			mcp.WithNumber("offset", mcp.Description("Pagination offset")),
		),
		s.handleListMemories,
	)

	s.mcpSrv.AddTool(
		mcp.NewTool("get_memory",
			mcp.WithDescription("Retrieve a specific memory by ID"),
			mcp.WithString("id", mcp.Required(), mcp.Description("The memory UUID")),
		),
		s.handleGetMemory,
	)

	s.mcpSrv.AddTool(
		mcp.NewTool("delete_memory",
			mcp.WithDescription("Delete a memory by ID"),
			mcp.WithString("id", mcp.Required(), mcp.Description("The memory UUID to delete")),
		),
		s.handleDeleteMemory,
	)
}

func (s *Server) handleStoreMemory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	content, _ := req.Params.Arguments["content"].(string)
	summary, _ := req.Params.Arguments["summary"].(string)
	cmd, _ := req.Params.Arguments["cmd"].(string)

	// Default cmd to the tool name if caller didn't specify
	if cmd == "" {
		cmd = "store_memory"
	}

	var tags []string
	if raw, ok := req.Params.Arguments["tags"].([]interface{}); ok {
		for _, t := range raw {
			if str, ok := t.(string); ok {
				tags = append(tags, str)
			}
		}
	}

	m, err := s.svc.Store(ctx, &domain.CreateMemoryInput{
		Content: content,
		Summary: summary,
		Tags:    tags,
		Cmd:     cmd,
	})
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("store failed: %v", err)), nil
	}

	return jsonResult(m)
}

func (s *Server) handleSearchMemories(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query, _ := req.Params.Arguments["query"].(string)
	if query == "" {
		return mcp.NewToolResultError("query is required"), nil
	}

	limit := 5
	if l, ok := req.Params.Arguments["limit"].(float64); ok {
		limit = int(l)
	}

	results, err := s.svc.Search(ctx, &domain.SearchInput{
		Query: query,
		Limit: limit,
	})
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("search failed: %v", err)), nil
	}

	return jsonResult(results)
}

func (s *Server) handleListMemories(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	limit, offset := 20, 0
	if l, ok := req.Params.Arguments["limit"].(float64); ok {
		limit = int(l)
	}
	if o, ok := req.Params.Arguments["offset"].(float64); ok {
		offset = int(o)
	}

	memories, err := s.svc.List(ctx, limit, offset)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("list failed: %v", err)), nil
	}

	return jsonResult(memories)
}

func (s *Server) handleGetMemory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, _ := req.Params.Arguments["id"].(string)

	m, err := s.svc.Get(ctx, id)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("get failed: %v", err)), nil
	}

	return jsonResult(m)
}

func (s *Server) handleDeleteMemory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, _ := req.Params.Arguments["id"].(string)

	if err := s.svc.Delete(ctx, id); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("delete failed: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("memory %s deleted", id)), nil
}

func jsonResult(v any) (*mcp.CallToolResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return mcp.NewToolResultError("failed to serialize result"), nil
	}
	return mcp.NewToolResultText(string(b)), nil
}
