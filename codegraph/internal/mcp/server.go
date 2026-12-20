package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	ctxengine "github.com/mukkss/CodeGraph_CLI/codegraph/internal/context"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/drift"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/pathfind"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/store"
)

// --- JSON-RPC types ---

type Request struct {
	Jsonrpc string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	Jsonrpc string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Notification struct {
	Jsonrpc string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// --- MCP capability types ---

type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type Capabilities struct {
	Tools     map[string]interface{} `json:"tools"`
	Resources map[string]interface{} `json:"resources,omitempty"`
}

type InitializeResult struct {
	ProtocolVersion string       `json:"protocolVersion"`
	Capabilities    Capabilities `json:"capabilities"`
	ServerInfo      ServerInfo   `json:"serverInfo"`
}

type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema InputSchema `json:"inputSchema"`
}

type InputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties,omitempty"`
	Required   []string            `json:"required,omitempty"`
}

type Property struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

type ToolsListResult struct {
	Tools []Tool `json:"tools"`
}

type ToolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type ToolCallResult struct {
	Content []ContentItem `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

type ContentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// --- Tool definitions ---

func allTools() []Tool {
	return []Tool{
		{
			Name:        "query_symbols",
			Description: "List all symbols (functions, classes, structs, methods) indexed in the repository graph.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"filter": {
						Type:        "string",
						Description: "Optional substring filter on symbol name",
					},
				},
			},
		},
		{
			Name:        "get_callers",
			Description: "Find all symbols that call the specified symbol. Use this to understand what code depends on a function before changing it.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"symbol": {
						Type:        "string",
						Description: "Name of the symbol to find callers for",
					},
				},
				Required: []string{"symbol"},
			},
		},
		{
			Name:        "get_callees",
			Description: "Find all symbols called by the specified symbol. Use this to understand what a function depends on.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"symbol": {
						Type:        "string",
						Description: "Name of the symbol to find callees for",
					},
				},
				Required: []string{"symbol"},
			},
		},
		{
			Name:        "get_impact_radius",
			Description: "Compute the blast radius of changing a symbol — returns direct and all transitive callers. Use this before refactoring to understand the full change impact.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"symbol": {
						Type:        "string",
						Description: "Name of the symbol that is changing",
					},
				},
				Required: []string{"symbol"},
			},
		},
		{
			Name:        "list_files",
			Description: "List all files indexed in the repository graph, with their detected language.",
			InputSchema: InputSchema{
				Type: "object",
			},
		},
		{
			Name:        "get_context",
			Description: "Generate AI-ready minimal context for a task. Returns only the files and symbols most relevant to the given task description — use this to reduce token usage before starting any coding task.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"task": {
						Type:        "string",
						Description: "Natural language description of the task, e.g. 'fix login bug' or 'refactor database layer'",
					},
				},
				Required: []string{"task"},
			},
		},
		{
			Name:        "find_path",
			Description: "Find the shortest chain of call edges between two symbols. By default follows outgoing calls from 'from' to 'to'; set undirected to follow edges in either direction. Returns an error when no path exists.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"from": {
						Type:        "string",
						Description: "Symbol the path starts at",
					},
					"to": {
						Type:        "string",
						Description: "Symbol the path ends at",
					},
					"undirected": {
						Type:        "boolean",
						Description: "Follow call edges in either direction (default false)",
					},
				},
				Required: []string{"from", "to"},
			},
		},
		{
			Name:        "detect_drift",
			Description: "Run architectural drift analysis on the repository. Detects circular dependencies, god files, and coupling regressions compared to the previous snapshot.",
			InputSchema: InputSchema{
				Type: "object",
			},
		},
	}
}

// --- Tool dispatch ---

// CallTool dispatches a tool call by name with raw JSON arguments. It is the
// same entry point the MCP server uses and is exported for tests.
func CallTool(name string, rawArgs json.RawMessage) (string, error) {
	return dispatchTool(name, rawArgs)
}

func dispatchTool(name string, rawArgs json.RawMessage) (string, error) {
	switch name {
	case "query_symbols":
		var args struct {
			Filter string `json:"filter"`
		}
		_ = json.Unmarshal(rawArgs, &args)
		return toolQuerySymbols(args.Filter)

	case "get_callers":
		var args struct {
			Symbol string `json:"symbol"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil || args.Symbol == "" {
			return "", fmt.Errorf("symbol argument required")
		}
		return toolGetCallers(args.Symbol)

	case "get_callees":
		var args struct {
			Symbol string `json:"symbol"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil || args.Symbol == "" {
			return "", fmt.Errorf("symbol argument required")
		}
		return toolGetCallees(args.Symbol)

	case "get_impact_radius":
		var args struct {
			Symbol string `json:"symbol"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil || args.Symbol == "" {
			return "", fmt.Errorf("symbol argument required")
		}
		return toolGetImpactRadius(args.Symbol)

	case "list_files":
		return toolListFiles()

	case "get_context":
		var args struct {
			Task string `json:"task"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil || args.Task == "" {
			return "", fmt.Errorf("task argument required")
		}
		return toolGetContext(args.Task)

	case "find_path":
		var args struct {
			From       string `json:"from"`
			To         string `json:"to"`
			Undirected bool   `json:"undirected"`
		}
		if err := json.Unmarshal(rawArgs, &args); err != nil || args.From == "" || args.To == "" {
			return "", fmt.Errorf("from and to arguments required")
		}
		return toolFindPath(args.From, args.To, args.Undirected)

	case "detect_drift":
		return toolDetectDrift()

	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
}

// DispatchTool runs a single tool call without the stdio transport.
// It exposes the same dispatch used by Serve so handlers can be tested directly.
func DispatchTool(name string, rawArgs json.RawMessage) (string, error) {
	return dispatchTool(name, rawArgs)
}

// --- Tool implementations ---

func toolQuerySymbols(filter string) (string, error) {
	symbols, err := store.ListSymbols()
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	count := 0
	for _, s := range symbols {
		if filter != "" && !strings.Contains(strings.ToLower(s.Name), strings.ToLower(filter)) {
			continue
		}
		sb.WriteString(fmt.Sprintf("%-10s %-25s %s:%d\n", s.Kind, s.Name, s.Path, s.Line))
		count++
	}

	if count == 0 {
		return "No symbols found.", nil
	}
	return fmt.Sprintf("Found %d symbols:\n\n%s", count, sb.String()), nil
}

func toolGetCallers(symbol string) (string, error) {
	callers, err := store.GetCallers(symbol)
	if err != nil {
		return "", err
	}
	if len(callers) == 0 {
		return fmt.Sprintf("No callers found for symbol '%s'.", symbol), nil
	}
	return fmt.Sprintf("Callers of '%s':\n- %s", symbol, strings.Join(callers, "\n- ")), nil
}

func toolGetCallees(symbol string) (string, error) {
	callees, err := store.GetCallees(symbol)
	if err != nil {
		return "", err
	}
	if len(callees) == 0 {
		return fmt.Sprintf("No callees found for symbol '%s'.", symbol), nil
	}
	return fmt.Sprintf("'%s' calls:\n- %s", symbol, strings.Join(callees, "\n- ")), nil
}

func toolGetImpactRadius(symbol string) (string, error) {
	direct, err := store.GetCallers(symbol)
	if err != nil {
		return "", err
	}
	transitive, err := store.GetTransitiveCallers(symbol)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Impact radius for '%s':\n\n", symbol))

	sb.WriteString("Direct callers:\n")
	if len(direct) == 0 {
		sb.WriteString("  (none)\n")
	} else {
		for _, c := range direct {
			sb.WriteString(fmt.Sprintf("  - %s\n", c))
		}
	}

	sb.WriteString("\nTransitive impact:\n")
	if len(transitive) == 0 {
		sb.WriteString("  (none)\n")
	} else {
		for _, c := range transitive {
			sb.WriteString(fmt.Sprintf("  - %s\n", c))
		}
	}

	return sb.String(), nil
}

func toolListFiles() (string, error) {
	files, err := store.ListFiles()
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "No files indexed. Run 'codegraph build' first.", nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Indexed %d files:\n\n", len(files)))
	for _, f := range files {
		sb.WriteString(fmt.Sprintf("%-12s %s\n", f.Language, f.Path))
	}
	return sb.String(), nil
}

func toolFindPath(from, to string, undirected bool) (string, error) {
	g, err := store.LoadPathGraph()
	if err != nil {
		return "", err
	}
	chain, err := pathfind.Find(g.Nodes, g.Edges, from, to, undirected)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Path from '%s' to '%s' (%d hop(s)):\n", from, to, len(chain)-1))
	for i, name := range chain {
		loc := g.Locations[name]
		sb.WriteString(fmt.Sprintf("%d. %s (%s:%d)\n", i+1, name, loc.Path, loc.Line))
	}
	return sb.String(), nil
}

func toolGetContext(task string) (string, error) {
	result, err := ctxengine.Generate(task, "auto")
	if err != nil {
		return "", err
	}
	return result.Summary, nil
}

func toolDetectDrift() (string, error) {
	report, err := drift.Analyze()
	if err != nil {
		return "", err
	}
	return drift.RenderReport(report), nil
}

func sendResponse(enc *json.Encoder, resp Response) {
	_ = enc.Encode(resp)
}

func sendError(enc *json.Encoder, id interface{}, code int, msg string) {
	sendResponse(enc, Response{
		Jsonrpc: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: msg},
	})
}

// Serve starts the MCP stdio server and blocks until stdin is closed.
func Serve() error {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	enc := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		var req Request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			sendError(enc, nil, -32700, "parse error: "+err.Error())
			continue
		}

		switch req.Method {
		case "initialize":
			sendResponse(enc, Response{
				Jsonrpc: "2.0",
				ID:      req.ID,
				Result: InitializeResult{
					ProtocolVersion: "2024-11-05",
					Capabilities: Capabilities{
						Tools: map[string]interface{}{},
					},
					ServerInfo: ServerInfo{
						Name:    "codegraph",
						Version: "1.0.0",
					},
				},
			})

		case "notifications/initialized":
			// No response needed for notifications

		case "tools/list":
			sendResponse(enc, Response{
				Jsonrpc: "2.0",
				ID:      req.ID,
				Result:  ToolsListResult{Tools: allTools()},
			})

		case "tools/call":
			var params ToolCallParams
			if err := json.Unmarshal(req.Params, &params); err != nil {
				sendError(enc, req.ID, -32602, "invalid params: "+err.Error())
				continue
			}

			text, err := dispatchTool(params.Name, params.Arguments)
			if err != nil {
				sendResponse(enc, Response{
					Jsonrpc: "2.0",
					ID:      req.ID,
					Result: ToolCallResult{
						Content: []ContentItem{{Type: "text", Text: err.Error()}},
						IsError: true,
					},
				})
				continue
			}

			sendResponse(enc, Response{
				Jsonrpc: "2.0",
				ID:      req.ID,
				Result: ToolCallResult{
					Content: []ContentItem{{Type: "text", Text: text}},
				},
			})

		case "ping":
			sendResponse(enc, Response{
				Jsonrpc: "2.0",
				ID:      req.ID,
				Result:  map[string]interface{}{},
			})

		default:
			sendError(enc, req.ID, -32601, "method not found: "+req.Method)
		}
	}

	return scanner.Err()
}
