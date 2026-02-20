---
name: go-code-guidelines
description: Write idiomatic, concise Go code following official style guides. Use when writing Go code, refactoring, naming packages/types/functions, organizing code structure, or making code shorter and more readable.
---

# Go Code Guidelines

## Core Principles

Go emphasizes **explicit over implicit**, **simplicity over cleverness**, and **composition over inheritance**. Code should be readable, maintainable, and idiomatic.

## Formatting

**Always use `gofmt` or `goimports`**. These tools handle all mechanical formatting automatically. Don't debate formatting—let the tools handle it.

- Use tabs for indentation (gofmt default)
- No line length limit, but wrap long lines naturally
- Parentheses only when necessary (control structures don't need them)

## Naming Conventions

### Package Names

- **Lowercase only**, no underscores or mixedCaps: `http`, `time`, `fmt`
- **Short and clear**: `bufio` not `buffered_io`
- **Simple nouns**: `list`, `http`, `time`
- **Avoid repetition**: Package `http` exports `Server`, not `HTTPServer` (clients use `http.Server`)
- **Avoid meaningless names**: Don't use `util`, `common`, `misc`, `api`, `types`, `interfaces`

**Bad:**
```go
package util
package common
package api
```

**Good:**
```go
package stringset
package auth
package user
```

### Variable Names

- **Short for local variables**: `i`, `r`, `c` (not `index`, `reader`, `lineCount`)
- **More descriptive for globals**: `serverConfig`, `maxRetries`
- **Receiver names**: 1-2 letters, consistent (`c` for Client, `s` for Service)
- **Don't use generic names**: Avoid `me`, `this`, `self`

**Rule**: The further from declaration, the more descriptive the name must be.

### Function Names

- **Exported**: MixedCaps starting with capital (`NewFile`, `ParseConfig`)
- **Unexported**: MixedCaps starting with lowercase (`parseConfig`, `validateInput`)
- **Getters**: No `Get` prefix (`Owner()` not `GetOwner()`)
- **Constructors**: `New` for main type, `NewType` for others (`New()` returns `*List`, `NewTicker()` returns `*Ticker`)

### Interface Names

- **Single method**: Method name + `-er` suffix (`Reader`, `Writer`, `Formatter`)
- **Multi-method**: Descriptive name, no `I` prefix or `Interface` suffix

### Type Names

- **Exported types**: MixedCaps (`User`, `Config`, `HTTPClient`)
- **Unexported types**: MixedCaps starting lowercase (`user`, `config`)
- **Constants**: Use `MaxLength` not `maxLength` or `MAX_LENGTH` (unless unexported)

### Initialisms

- **Consistent case**: `URL`, `ID`, `HTTP`, `XML` (not `Url`, `Id`, `Http`)
- **In names**: `appID`, `xmlHTTPRequest` or `XMLHTTPRequest` (not `appId`, `xmlHttpRequest`)

## Code Organization

### File Size and Structure

**Keep files under 300 lines**. Large files are hard to navigate and maintain.

**File organization within a file:**
1. Package declaration and imports
2. Constants and variables
3. Types
4. Constructors (`New*` functions)
5. Public methods
6. Private methods

**When a file exceeds 300 lines:**
- Split by responsibility into separate files
- Group related functionality together
- Use sub-packages or internal packages for organization
- Keep related types and functions together

### Directory and Package Organization

**For Encore services, organize code into logical sub-packages using folders:**

```
service/
  service.go          # Main service struct and initialization (< 300 lines)
  api.go              # API endpoints (< 300 lines)
  types.go            # Request/response types (< 300 lines)
  internal/           # Internal sub-packages
    tools/            # Group related tools in a folder
      shop.go         # Shop-related tools
      product.go      # Product-related tools
      theme.go        # Theme-related tools
      media.go        # Media-related tools
    agent/            # Agent-related code
      agent.go
      prompts.go
    retrieval/         # RAG/retrieval logic
      search.go
      format.go
    embeddings/        # Embedding operations
      save.go
      query.go
  migrations/
    1_create_table.up.sql
```

**Guidelines:**
- **Use folders to group related files** - don't use suffixes like `_tools`, `_utils`, `_helpers`
- **Group by domain/functionality**, not by type (prefer `tools/shop.go` over `shop_tools.go`)
- **Main service file** (`service.go`): Service struct, initialization, core API endpoints
- **Separate files by domain**: `api.go`, `types.go`, `agent.go`, etc.
- **Use `internal/` sub-packages** for complex functionality that doesn't need to be exported
- **Each file should have a single, clear purpose**
- **Group related types and functions** in the same file
- **Keep related code together** - don't split unnecessarily

**Naming convention:**
- ✅ **Good**: `tools/shop.go`, `tools/product.go`, `agent/prompts.go`
- ❌ **Bad**: `shop_tools.go`, `product_tools.go`, `agent_prompts.go`

**Why use folders instead of suffixes:**
- **Better organization**: Related files grouped together visually in file explorer
- **Clearer package boundaries**: Each folder is a separate package with its own namespace
- **Easier navigation**: IDEs show folder structure, making it easier to find related code
- **Follows Go conventions**: Package name matches directory name (standard Go practice)
- **Reduces file name clutter**: No need for suffixes like `_tools`, `_utils`, `_helpers`
- **Scalability**: Easy to add more files without cluttering root directory
- **Import clarity**: `import "encore.app/service/internal/tools"` is clearer than many `_tools.go` files

**Example:**
```go
// Instead of:
ai/
  shop_tools.go
  product_tools.go
  theme_tools.go
  media_tools.go

// Use:
ai/
  internal/
    tools/
      shop.go
      product.go
      theme.go
      media.go
```

**Package structure:**
- Files in `internal/tools/` use `package tools`
- Import from main package: `import agenttools "encore.app/ai/internal/tools"`
- Export types/functions with capital letters for cross-package access

**Example refactoring:**

**Before (one large file):**
```
service.go (500 lines)
  - Service struct
  - 10 API endpoints
  - 20 types
  - Agent logic
  - RAG logic
```

**After (organized files):**
```
service/
  service.go (100 lines)      # Service struct, initService
  api.go (150 lines)           # API endpoints
  types.go (80 lines)          # Request/response types
  internal/
    agent/
      agent.go (200 lines)     # Agent execution
      prompts.go (150 lines)   # Prompt building
    retrieval/
      search.go (200 lines)    # RAG search
      format.go (100 lines)    # Context formatting
```

### Package Design

- **Small, focused packages**: One clear responsibility
- **Consumer-defined interfaces**: Interfaces belong where they're used, not where they're implemented
- **Concrete return types**: Return concrete types, not interfaces (unless interface is needed)

**Bad:**
```go
// In producer package
type Thinger interface { Thing() bool }
func NewThinger() Thinger { return defaultThinger{} }
```

**Good:**
```go
// In producer package
type Thinger struct{}
func (t Thinger) Thing() bool { return true }
func NewThinger() Thinger { return Thinger{} }

// In consumer package
type Thinger interface { Thing() bool }
func UseThing(t Thinger) { ... }
```

### Folder Structure

```
project-root/
  go.mod
  service1/
    service1.go
    service1_test.go
    migrations/
      1_create_table.up.sql
  service2/
    service2.go
```

- Package name matches directory name
- All files in same directory use same package name
- Use `internal/` for packages that shouldn't be imported externally

## Making Code Concise

### Error Handling

**Indent error flow, keep happy path flat:**

```go
// Bad
if err != nil {
    return err
} else {
    // normal code
}

// Good
if err != nil {
    return err
}
// normal code
```

**Early returns:**
```go
f, err := os.Open(name)
if err != nil {
    return err
}
d, err := f.Stat()
if err != nil {
    f.Close()
    return err
}
codeUsing(f, d)
```

### Short Variable Declarations

Use `:=` for local variables. Reuse `err` in same scope:

```go
f, err := os.Open(name)
// ...
d, err := f.Stat()  // err is reassigned, d is new
```

### Defer

Use `defer` for cleanup, place near resource acquisition:

```go
f, err := os.Open(filename)
if err != nil {
    return "", err
}
defer f.Close()  // Near the open
```

### Multiple Return Values

Use multiple returns instead of in-band errors:

```go
// Bad
func Lookup(key string) string  // Returns "" on error

// Good
func Lookup(key string) (value string, ok bool)
```

### Named Returns

Use sparingly—only when they clarify meaning:

```go
// Good: clarifies which is which
func Location() (lat, long float64, err error)

// Bad: unnecessary verbosity
func Parent() (node *Node)  // Just use *Node
```

**Naked returns**: OK in short functions (<5 lines), avoid in longer functions.

### Empty Slices

Prefer `var t []string` over `t := []string{}` (nil slice is idiomatic).

### Control Structures

**If with initialization:**
```go
if err := file.Chmod(0664); err != nil {
    return err
}
```

**For loops:**
```go
// Range over slice
for i, v := range items {
    // ...
}

// Only need index
for i := range items {
    // ...
}

// Only need value
for _, v := range items {
    // ...
}
```

**Switch:**
```go
// Expressionless switch (replaces if-else chain)
switch {
case x < 0:
    return -x
case x == 0:
    return 0
default:
    return x
}
```

## Refactoring Best Practices

### Code Smells to Fix

1. **Duplicate code**: Extract into functions
2. **Long functions**: Break into smaller, focused functions
3. **Bad naming**: Use clear, descriptive names
4. **Comment abuse**: Better naming > extensive comments
5. **Too many parameters**: Consider struct or builder pattern

### Refactoring Checklist

- [ ] Preserve behavior (tests shouldn't need changes)
- [ ] Keep functions short and focused
- [ ] Extract repeated logic
- [ ] Improve names for clarity
- [ ] Remove unnecessary comments
- [ ] Use `gofmt` after changes

### Function Length

No hard limit, but:
- **Short functions** (<10 lines): Easier to test and understand
- **Medium functions** (10-30 lines): Usually fine
- **Long functions** (>50 lines): Consider breaking up

## Error Handling

### Error Values

- **Always check errors**: Don't discard with `_`
- **Wrap errors with context**: Use `fmt.Errorf("operation failed: %w", err)`
- **Use `errors.Is()` and `errors.As()`**: Not equality checks
- **Error strings**: Lowercase, no punctuation (unless proper noun)

```go
// Bad
return fmt.Errorf("Something bad happened!")

// Good
return fmt.Errorf("failed to parse config: %w", err)
```

### Error Flow

Keep error handling at minimal indentation:

```go
x, err := f()
if err != nil {
    return err
}
// Use x here (happy path)
```

## Context Usage

- **First parameter**: `func F(ctx context.Context, ...)`
- **Don't store in structs**: Pass as parameter
- **Don't create custom Context types**: Use `context.Context`
- **Default to passing Context**: Only use `context.Background()` when you have a good reason

## Concurrency

- **Prefer synchronous functions**: Return results directly
- **Document goroutine lifetimes**: Make clear when they exit
- **Use `errgroup`**: Not bare `sync.WaitGroup`
- **Avoid goroutine leaks**: Ensure goroutines can exit

## Comments

### Doc Comments

- **Full sentences**: Start with name being described, end with period
- **All exported names**: Must have doc comments
- **Package comments**: Adjacent to package declaration, no blank line

```go
// Package math provides basic constants and mathematical functions.
package math

// Request represents a request to run a command.
type Request struct { ... }

// Encode writes the JSON encoding of req to w.
func Encode(w io.Writer, req *Request) { ... }
```

### Inline Comments

- **Explain why, not what**: Code should be self-explanatory
- **Avoid obvious comments**: `i++ // increment i` is unnecessary

## Testing

- **Table-driven tests**: For multiple test cases
- **Helpful failures**: Show what was wrong, what was expected
- **Test names**: `TestFunctionName` or `TestFunctionName_Scenario`

```go
func TestParse(t *testing.T) {
    tests := []struct {
        name string
        input string
        want string
        wantErr bool
    }{
        {"valid", "test", "test", false},
        {"empty", "", "", true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := Parse(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("Parse() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

## Common Patterns

### Constructor Pattern

```go
func NewFile(fd int, name string) *File {
    if fd < 0 {
        return nil
    }
    return &File{fd: fd, name: name}
}
```

### Zero Values

Design types so zero value is useful:

```go
type Buffer struct {
    buf []byte
}

// Zero value is empty buffer ready to use
var b Buffer
b.Write([]byte("hello"))
```

### Receiver Choice

**Use pointer receiver when:**
- Method modifies receiver
- Receiver is large struct
- Receiver contains sync primitives (Mutex, etc.)
- Consistency (if one method uses pointer, all should)

**Use value receiver when:**
- Small, immutable types
- Basic types (int, string)
- Consistency (if one uses value, all should)

**Don't mix**: Choose one style per type.

## Encore Microservices

### Service Structure

Encore uses a monorepo design where services are organized as Go packages:

```
app-name/
  encore.app
  service1/
    service1.go
    service1_test.go
    migrations/
      1_create_table.up.sql
  service2/
    service2.go
```

**Key principles:**
- **Package = Service**: Package name becomes service name
- **One API per service minimum**: At least one `//encore:api` annotation defines a service
- **Sub-packages are internal**: Cannot define APIs, used for code organization within service
- **System directories**: For large apps, group related services (logical grouping, no runtime behavior)

### Service Initialization

Use `//encore:service` annotation for custom initialization:

```go
type Service struct {
    // Dependencies
}

func initService() (*Service, error) {
    // Initialization code
    return &Service{}, nil
}

//encore:api public
func (s *Service) MyAPI(ctx context.Context) error {
    return nil
}
```

**Graceful shutdown:**
```go
func (s *Service) Shutdown(force context.Context) {
    // Graceful phase: several seconds
    // Forced phase: when force context canceled
}
```

### API Definition

**Function signatures:**
```go
// Full signature
func Foo(ctx context.Context, p *Params) (*Response, error)

// Response only
func Foo(ctx context.Context) (*Response, error)

// Request only
func Foo(ctx context.Context, p *Params) error

// Minimal
func Foo(ctx context.Context) error
```

**Access levels:**
- `public`: Accessible to anyone
- `private`: Only within app and cron jobs
- `auth`: Public but requires authentication

**Request/response locations:**
- `header`: HTTP headers via `header` tag
- `query`: Default for GET/HEAD/DELETE, snake_case, basic types/slices
- `body`: Default for other methods, `json` tag, complex types

### Inter-Service Communication

Call APIs like regular functions with automatic type checking:

```go
import "encore.app/hello"

//encore:api public
func MyAPI(ctx context.Context) error {
    resp, err := hello.Ping(ctx, &hello.PingParams{Name: "World"})
    if err != nil {
        return err
    }
    log.Println(resp.Message)
    return nil
}
```

**Best practices:**
- Always pass `context.Context` as first parameter
- Use structured errors (`encore.dev/beta/errs`)
- Keep APIs focused and small
- Prefer composition over complex service dependencies

## Encore Testing

### Running Tests

**Always use `encore test` instead of `go test`:**

```bash
# Run all tests
encore test

# Run tests in specific directory
encore test ./service1

# Run tests in all subdirectories
encore test ./...

# Run specific test
encore test -run TestFunctionName

# Run with verbose output
encore test -v
```

**Important**: Encore requires an extra compilation step, so `go test` won't work. Always use `encore test`.

### Test Environment

**Encore automatically optimizes test databases:**
- Removes durability overhead (no `fsync`)
- Uses in-memory filesystems
- Creates separate database cluster for tests
- Makes integration tests nearly as fast as unit tests

**Service structs**: Initialized on-demand when first API call is made, then reused across tests for performance.

### Integration Testing Focus

**Encore applications prioritize integration tests over unit tests** because:
- Code is primarily business logic (databases, API calls)
- Encore eliminates boilerplate
- Integration tests better verify functionality
- Test databases are optimized for speed

**Example integration test:**
```go
package service1

import (
    "context"
    "testing"
    "encore.dev/et"
    "encore.app/service1"
)

func TestCreateUser(t *testing.T) {
    ctx := context.Background()
    
    // Call API directly - no mocks needed
    resp, err := service1.CreateUser(ctx, &service1.CreateUserParams{
        Name: "Test User",
    })
    
    if err != nil {
        t.Fatalf("CreateUser failed: %v", err)
    }
    
    if resp.ID == "" {
        t.Error("Expected user ID, got empty string")
    }
}
```

### Temporary Test Databases

**Default**: Tests reuse same database (faster, but tests must not interfere).

**For isolated tests**, use temporary database:

```go
import "encore.dev/et"

func TestIsolated(t *testing.T) {
    db := et.NewTestDatabase(t)
    // Use db - fully migrated, no data from other tests
    // Database is automatically cleaned up after test
}
```

### Service Instance Isolation

**Default**: Service structs are shared across tests (faster).

**For isolated service instance:**
```go
func TestIsolated(t *testing.T) {
    et.EnableServiceInstanceIsolation()
    // This test gets its own service instance
}
```

### Test Tracing

**View test traces in Encore dashboard:**
- Open `http://localhost:9400` during test execution
- See all API calls, database queries, spans
- Understand root cause of test failures easily

### Mocking

**Mock endpoints** for isolated testing:

```go
import "encore.dev/et"

func TestWithMock(t *testing.T) {
    t.Parallel()
    
    // Mock endpoint - only affects this test
    et.MockEndpoint(products.GetPrice, func(ctx context.Context, p *products.PriceParams) (*products.PriceResponse, error) {
        return &products.PriceResponse{Price: 100}, nil
    })
    
    // Test code here
}
```

**Mock entire service:**
```go
func TestWithMockService(t *testing.T) {
    t.Parallel()
    
    et.MockService[products.Interface]("products", &myMockService{
        // Custom implementation
    })
}
```

**Mock for all tests in package:**
```go
func TestMain(m *testing.M) {
    et.MockEndpoint(products.GetPrice, func(...) {
        return &products.PriceResponse{Price: 100}, nil
    })
    os.Exit(m.Run())
}
```

### Understanding Test Failures

**Test traces show:**
- Which API was called
- Database queries executed
- Request/response data
- Timing information
- Error details

**Use dashboard at `localhost:9400`** to debug test failures visually.

### IDE Integration

**GoLand/IntelliJ**: Official Encore plugin supports running tests with debug mode and breakpoints.

**VS Code**: Use `encore test` command. For debugging, see Encore debugging docs.

## Encore MCP (Model Context Protocol)

### Overview

Encore provides an MCP server that enables AI tools (like Cursor) to access contextual information about your application. MCP acts as a standardized interface for AI applications.

### Starting MCP Server

**In your Encore app directory:**
```bash
encore mcp start
```

**Output:**
```
MCP Service is running!

MCP SSE URL:        http://localhost:9900/sse?app=your-app-id
MCP stdio Command:  encore mcp run --app=your-app-id
```

### Integration with Cursor

**Create `.cursor/mcp.json`:**
```json
{
    "mcpServers": {
        "encore-mcp": {
            "command": "encore",
            "args": ["mcp", "run", "--app=your-app-id"]
        }
    }
}
```

**Benefits:**
- AI can understand your app's architecture
- Access database schemas and queries
- Inspect APIs, services, middleware
- View traces and metrics
- Read source files
- Make API calls for testing

### MCP Tools Available

**Database**: Query databases, get schemas
**API**: Inspect endpoints, call APIs, view auth handlers
**Trace**: Retrieve request traces with spans
**Source**: Access source files and metadata
**PubSub**: Inspect topics and subscriptions
**Storage**: List bucket contents
**Cache**: Inspect keyspaces
**Metrics**: View application metrics
**Cron**: Check scheduled jobs
**Secrets**: View secret metadata
**Docs**: Search Encore documentation

### Common Use Cases

**AI can now:**
- Generate code aligned with your architecture
- Provide context-aware design suggestions
- Debug using local trace data
- Execute tasks like "Add endpoint, call it, verify in traces"
- Understand service dependencies
- Query databases for testing

## Encore Development Workflow

### Service Already Running

**Important**: When developing with Encore, the service is typically already running via `encore run`. This means:

- **Hot reload**: Code changes automatically reload
- **Dashboard available**: `http://localhost:9400` shows traces, metrics, API docs
- **MCP server**: Can be started separately with `encore mcp start`
- **Tests**: Run with `encore test` (doesn't require running service)

**Workflow:**
1. Start Encore: `encore run` (keeps running, watches for changes)
2. Make code changes (auto-reloads)
3. Test APIs via dashboard or `curl`
4. Run tests: `encore test` (in separate terminal)
5. View traces: Open dashboard

**Don't restart service for:**
- Code changes (auto-reloads)
- Running tests (`encore test` handles setup)
- Database migrations (run automatically)

**Restart service for:**
- Configuration changes
- New dependencies
- Infrastructure changes

## Additional Resources

- [Effective Go](https://go.dev/doc/effective_go) - Official Go style guide
- [Go Code Review Comments](https://go.dev/s/comments) - Common review feedback
- [Google Go Style Guide](https://google.github.io/styleguide/go/index.html) - Comprehensive style decisions
- [Package Names](https://go.dev/blog/package-names) - Naming conventions
- [Encore Testing Docs](https://encore.dev/docs/go/develop/testing) - Encore testing guide
- [Encore MCP Docs](https://encore.dev/docs/go/cli/mcp) - MCP server documentation
