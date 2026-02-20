# Testing MCP Tools Integration

This document describes the unit tests for verifying that the AI agent correctly receives and can use MCP (Model Context Protocol) tools.

## Test Files

### `tools_test.go`
Contains unit tests for the `GetAgentTools` function:
- **TestGetAgentTools_ReturnsCorrectTools**: Verifies all expected tools are returned
- **TestGetAgentTools_WithoutShopID**: Tests tool retrieval without shop context
- **TestGetAgentTools_ToolNamesAreUnique**: Ensures no duplicate tool names
- **TestGetAgentTools_ToolDescriptionsAreValid**: Validates tool descriptions
- **TestMCPToolsIntegration**: Verifies system is ready for MCP tool integration
- **TestToolInterfaceCompatibility**: Ensures tools match MCP tool interface requirements

### `agent_tools_integration_test.go`
Contains integration tests for agent-tool interaction:
- **TestAgentReceivesTools**: Verifies tools can be passed to agent constructor
- **TestFallbackAgentReceivesTools**: Tests fallback agent tool name extraction
- **TestToolCallbacksReceiveToolInfo**: Tests tool callback mechanisms
- **TestToolNamesMatchExpectedFormat**: Validates tool naming conventions

## Running Tests

```bash
# Run all tool tests
go test ./ai -v -run TestGetAgentTools
go test ./ai -v -run TestMCP
go test ./ai -v -run TestTool

# Run with coverage
go test ./ai -cover -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## MCP Tool Integration

The current tool system is compatible with MCP tools. To add MCP browser tools (or other MCP tools):

1. **Create a tool** that implements the `tools.Tool` interface:
   ```go
   type MCPBrowserTool struct {
       Ctx context.Context
   }
   
   func (t *MCPBrowserTool) Name() string { return "browser_navigate" }
   func (t *MCPBrowserTool) Description() string { return "Navigates to a URL" }
   func (t *MCPBrowserTool) Call(ctx context.Context, input string) (string, error) {
       // Implementation
   }
   ```

2. **Add to GetAgentTools**:
   ```go
   list = append(list, &MCPBrowserTool{Ctx: ctx})
   ```

3. **The agent will automatically receive and use it** - no additional changes needed.

## Test Coverage

The tests verify:
- ✅ All expected tools are returned
- ✅ Tool names are unique and follow snake_case convention
- ✅ Tool descriptions are non-empty and informative
- ✅ Tools implement the required `tools.Tool` interface
- ✅ Tools can handle JSON input format
- ✅ Tools handle invalid input gracefully
- ✅ Tool callbacks receive correct information
- ✅ System is ready for MCP tool integration

## MCP Tool Requirements

For a tool to be MCP-compatible, it must implement:
- `Name() string` - Returns the tool name
- `Description() string` - Returns tool description
- `Call(ctx context.Context, input string) (string, error)` - Executes the tool

All current tools in `GetAgentTools` meet these requirements.

## Future Enhancements

- Add integration tests with actual MCP browser tools
- Test tool execution with real LLM (requires API keys)
- Add performance benchmarks for tool lookup
- Test tool error handling and recovery
