# API Documentation

Complete API reference for OpenAPI CLI APIs and protocols.

## Quick Links

- [REST API](rest-api.md) - OpenAPI CLI REST interfaces
- [MCP Protocol](mcp-protocol.md) - Model Context Protocol
- [Reference Card](reference-card.md) - Quick reference

## Overview

OpenAPI CLI provides several APIs for integration:

- **REST API** - For HTTP-based integration
- **MCP** - For AI assistant integration
- **CLI Commands** - For shell scripts and automation
- **WASM Modules** - For custom logic execution
- **Starlark DSL** - For scripting and automation

## REST API

There is no TCP REST API. `openapi-cli` is a command-line client; its only HTTP
server is `openapi-daemon`, which binds an HTTP/1.1 server to a **Unix domain
socket** (`--socket`, default `/tmp/openapi-cli.sock`). In proxy mode
(`--backend-url <url>`) every path except the local health routes is forwarded
to that backend. The `openapi-mcp` binary speaks the Model Context Protocol on
stdio and listens on no port at all.

The only TCP listener in the product is the daemon's Prometheus metrics endpoint
(`127.0.0.1:9110`, `/metrics` only). There is no `--port`/`--host` flag and no
API-key/OAuth2/mTLS layer on the daemon: single-user access is enforced by the
socket file's `0600` mode plus the optional client-token file.

```bash
openapi-daemon start --backend-url https://api.example.com
curl --unix-socket /tmp/openapi-cli.sock http://localhost/health
```

See [Daemon HTTP API Reference](rest-api.md) for the three handler sets
(status-only, proxy with local health, pure proxy) and the routes each serves.

## Model Context Protocol (MCP)

OpenAPI CLI implements the Model Context Protocol for integration with AI assistants like Claude.

### Capabilities

```yaml
capabilities:
  roots:
    listChanged: true
  sampling: {}
  tools:
    listChanged: true
```

### Tools

All API endpoints are exposed as MCP tools with auto-generated descriptions.

Example tool definitions are generated from your OpenAPI spec:

```json
{
  "name": "pet_findId",
  "description": "Find pet by ID",
  "inputSchema": {
    "type": "object",
    "properties": {
      "petId": {
        "type": "integer",
        "description": "ID of pet to return"
      }
    },
    "required": ["petId"]
  }
}
```

### Resource Support

Resources represent OpenAPI endpoints with metadata for structured data access:

```json
{
  "uri": "mcp://openapi-cli/openapi.yaml#/paths//pet/~/get",
  "name": "Pet API",
  "description": "Pet management endpoints",
  "mimeType": "application/json"
}
```

### Running MCP Server

```bash
./bin/openapi-mcp --spec openapi.yaml
```

For integration with Claude Desktop:

```json
{
  "mcpServers": {
    "openapi-cli": {
      "command": "/path/to/bin/openapi-mcp",
      "args": ["--spec", "/path/to/openapi.json"]
    }
  }
}
```

## Command-Line Interface

### Interactive Mode

```bash
# OpenAPI CLI does not have a built-in interactive mode.
# Use shell aliases or scripts for repeated operations:

alias get-pet='openapi-cli request GET https://petstore.swagger.io/v2/pet/1'
```

### Command Output Formats

**JSON**:
```bash
openapi-cli request GET https://petstore.swagger.io/v2/pet/1 --output json
```

**Table**:
```bash
openapi-cli request GET https://petstore.swagger.io/v2/pet/1 --output table
```

**YAML**:
```bash
openapi-cli request GET https://petstore.swagger.io/v2/pet/1 --output yaml
```

### Error Handling

Exit codes:

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Generic error |
| 2 | Invalid arguments |
| 3 | Not found |
| 4 | API error |
| 5 | Auth error |
| 6 | Validation error |
| 7 | Timeout |
| 8 | Out of memory |
| 127 | Interrupted |

## WASM Integration

### Running WASM Modules

```bash
openapi-cli modules run module.wasm 5 10 --fn add
```

### WASM Capabilities

Configurable sandbox options:

```yaml
wasm:
  allowed_domains:
    - example.com
  sandbox:
    filesystem: false
    network: true
  max_memory: 128MB
  max_cpu: 1
```

## Starlark DSL

### Running Scripts

```bash
openapi-cli dsl run script.star
```

The script itself names the URLs it calls: the Starlark environment provides
`http_get`, `http_post`, `http_put` and `http_delete` (each returning
`(status, body)`) plus `json(value)`, and the CLI adds no spec or base URL of its
own. The only flag is `-V/--verbose`, which prints the global variable bindings
after the script finishes.

### Script Example

```python
# script.star — the URL is part of the script, not a CLI flag
status, body = http_get("https://api.example.com/pet/1")
print(status, body)
```

See the [Starlark DSL guide](../guides/starlark-dsl.md) for the full builtin list.

## Authentication APIs

### OAuth2 Flows

- **Authorization Code**: Web applications
- **PKCE**: Mobile and single-page apps
- **Client Credentials**: Service-to-service
- **Device Code**: Headless devices

### Token Management

```bash
# Store credentials
openapi-cli auth add --name myapi --type api-key --value YOUR_KEY

# Check status
openapi-cli auth list

# Remove credentials
openapi-cli auth remove myapi
```

### Credential Storage

Credentials are stored securely:
- macOS: Keychain
- Linux: Secret Service (libsecret)
- Windows: Credential Manager
- Fallback: Encrypted file

```bash
openapi-cli auth add --name myapi --type api-key --value secret
openapi-cli auth list
```

## Configuration API

### Get Configuration

```bash
openapi-cli config show
```

### Set Values

Configuration is managed through the config file directly or via profiles:

```bash
openapi-cli config profile switch production
```

### Environment Variables

All config values can be overridden:

```bash
export MUSTER_SPEC_PATH=/path/to/openapi.yaml
export MUSTER_HTTP_TIMEOUT=60
export MUSTER_LOG_LEVEL=debug
```

## Error Responses

### Format

```json
{
  "error": {
    "code": "INVALID_SPEC",
    "message": "OpenAPI specification is invalid",
    "details": {
      "line": 10,
      "column": 5,
      "error": "Missing required field"
    }
  }
}
```

### Error Codes

| Code | Description |
|------|-------------|
| INVALID_SPEC | Invalid OpenAPI specification |
| AUTH_FAILED | Authentication failed |
| TIMEOUT | Request timeout |
| NOT_FOUND | Resource not found |
| VALIDATION_ERROR | Input validation failed |
| SERVER_ERROR | Internal server error |

## Rate Limiting

Configure rate limits for API protection:

```yaml
rate_limit:
  enabled: true
  rate_per_sec: 10
  burst: 100
```

`rate_per_sec` is the number of tokens the limiter adds per second and `burst`
is the maximum number of tokens it accumulates; the implementation is a single
token bucket, so there is no algorithm selector to configure.

## Caching

### Cache Configuration

```yaml
cache:
  enabled: true
  ttl: 3600s
  location: ~/.cache/muster
  max_size: 1GB
```

### Cache Management

```bash
# Clear cache
rm -rf ~/.cache/muster/

# Check cache
ls -la ~/.cache/muster/
```

## Logging

### Log Configuration

```yaml
log:
  level: info
  format: json
  output: stderr
```

### Structured Logging

```json
{
  "level": "info",
  "timestamp": "2026-03-02T10:00:00Z",
  "message": "Making API request",
  "method": "GET",
  "url": "https://api.example.com/pet/1"
}
```

## Daemon API

### Unix Socket Interface

```bash
# Start daemon (binds an HTTP/1.1 server to a Unix domain socket)
openapi-cli daemon start --socket /tmp/openapi-cli.sock

# Make request via Unix socket
curl --unix-socket /tmp/openapi-cli.sock http://localhost/pet/find-id?petId=1
```

### Proxy Mode

```bash
# Forward every path except the local health routes to a backend
openapi-cli daemon start --socket /tmp/openapi-cli.sock --backend-url https://api.example.com

# Make request through the socket; the daemon proxies it upstream
curl --unix-socket /tmp/openapi-cli.sock http://localhost/pet/find-id?petId=1
```

`openapi-cli daemon start` accepts only `--socket` and `--backend-url`. There is
no `--type`, `--port` or `--host` flag, and the daemon never opens a TCP API
listener; the standalone `openapi-daemon` binary adds `-foreground`,
`-pid-file` and `-metrics-addr` (`127.0.0.1:9110`, `/metrics` only).

## Versioning

API versioning follows semantic versioning (`MAJOR.MINOR.PATCH`):

- **MAJOR**: Breaking changes
- **MINOR**: New features (backwards compatible)
- **PATCH**: Bug fixes

Check version:

```bash
openapi-cli --version
# openapi-cli 1.0.0
```

## Related Documentation

- [REST API Reference](rest-api.md) - Detailed endpoint documentation
- [MCP Protocol](mcp-protocol.md) - Model Context Protocol details
- [Command Reference](../guides/commands.md) - Complete CLI command list
- [Architecture Overview](../architecture/overview.md) - System design

## Support

- **GitHub Issues**: [Report bugs](https://github.com/wojons/muster/issues)
- **Discussions**: [Ask questions](https://github.com/wojons/muster/discussions)
- **Documentation**: [Full docs](https://github.com/wojons/muster/tree/main/docs)
