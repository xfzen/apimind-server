package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"apimind/internal/contract"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type Manifest struct {
	Version string         `json:"version"`
	Tools   []ManifestTool `json:"tools"`
}

type ManifestTool struct {
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	InputSchema  json.RawMessage `json:"inputSchema"`
	OutputSchema json.RawMessage `json:"outputSchema"`
	ReadOnlyHint bool            `json:"readOnlyHint"`
}

func GenerateManifest(ctx context.Context) ([]byte, error) {
	server := newServer(contract.NewService(contract.Deps{}), nil, devRequestContextFromToolRequest)
	clientTransport, serverTransport := mcpsdk.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect MCP manifest server: %w", err)
	}
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "apimind-manifest-generator", Version: "0.1.0"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		_ = serverSession.Close()
		return nil, fmt.Errorf("connect MCP manifest client: %w", err)
	}

	result, listErr := clientSession.ListTools(ctx, nil)
	closeErr := clientSession.Close()
	waitErr := serverSession.Wait()
	if listErr != nil {
		return nil, fmt.Errorf("list MCP tools: %w", listErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close MCP manifest client: %w", closeErr)
	}
	if waitErr != nil {
		return nil, fmt.Errorf("wait for MCP manifest server: %w", waitErr)
	}

	manifest := Manifest{Version: ContractVersion, Tools: make([]ManifestTool, 0, len(result.Tools))}
	seen := make(map[string]bool)
	for _, tool := range result.Tools {
		if tool.Name == "" || tool.Description == "" {
			return nil, fmt.Errorf("MCP tool name and description are required")
		}
		if seen[tool.Name] {
			return nil, fmt.Errorf("duplicate MCP tool %q", tool.Name)
		}
		seen[tool.Name] = true
		inputSchema, err := canonicalSchema(tool.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("encode input schema for %s: %w", tool.Name, err)
		}
		outputSchema, err := canonicalSchema(tool.OutputSchema)
		if err != nil {
			return nil, fmt.Errorf("encode output schema for %s: %w", tool.Name, err)
		}
		readOnly := tool.Annotations != nil && tool.Annotations.ReadOnlyHint
		manifest.Tools = append(manifest.Tools, ManifestTool{
			Name: tool.Name, Description: tool.Description,
			InputSchema: inputSchema, OutputSchema: outputSchema, ReadOnlyHint: readOnly,
		})
	}
	sort.Slice(manifest.Tools, func(i, j int) bool { return manifest.Tools[i].Name < manifest.Tools[j].Name })
	content, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode MCP manifest: %w", err)
	}
	return append(content, '\n'), nil
}

func canonicalSchema(schema any) (json.RawMessage, error) {
	if schema == nil {
		return nil, fmt.Errorf("schema is empty")
	}
	content, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}
	var object map[string]any
	if err := json.Unmarshal(content, &object); err != nil {
		return nil, fmt.Errorf("schema must be a JSON object: %w", err)
	}
	if len(object) == 0 {
		return nil, fmt.Errorf("schema is empty")
	}
	return content, nil
}
