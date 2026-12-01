# Configuration Guide

Complete guide to customizing OpenAPI CLI behavior.

## Configuration Overview

OpenAPI CLI uses a hierarchical configuration system:

1. **Global Config** (`~/.config/openapi-cli/config.yaml`) - System-wide settings
2. **Project Config** (`./openapi-cli.yaml`) - Project-specific settings
3. **Environment Variables** - Override any config value
4. **Command-line Flags** - Highest precedence

## Configuration File Format

By default, OpenAPI CLI looks for `openapi-cli.yaml` in your project (or current directory):

```yaml
openapi-cli:
  # API Specification
  spec:
    path: ./openapi.json
    base_url: https://api.example.com/v1

  # Command Generation
  cli:
    commands:
      # Customize command naming
      naming:
        verb_first: false
        include_path: true
        separator: '-'

  # Request/Response Settings
  http:
    timeout: 30s
    # Attempts including the first: 3 = one try plus up to two retries on
    # 429/500/502/503/504. 0 disables retries. MUSTER_MAX_RETRIES overrides.
    max_retries: 3
    verify_ssl: true

  # Output Formatting
  output:
    format: table
    colors: true
    timezone: UTC

  # Authentication
  auth:
    type: apikey
    apikey:
      header: X-API-Key
      # Load from environment for security
      value: ${API_KEY}

  # MCP Server
  mcp:
    enabled: true
    port: 8080

  # Daemon Mode
  daemon:
    enabled: false
    socket: /tmp/openapi-cli.sock

  # WASM Runtime
  wasm:
    enabled: true
    max_memory: 128MB
    max_cpu: 1

  # Caching
  cache:
    enabled: true
    ttl: 3600s
    location: ~/.cache/openapi-cli

  # Logging
  log:
    level: info
    format: json
    output: stderr
```

## Configuration Locations

### Global Configuration

```bash
# Global config location
mkdir -p ~/.config/openapi-cli
cat > ~/.config/openapi-cli/config.yaml << EOF
openapi-cli:
  http:
    timeout: 60s
  output:
    format: json
EOF
```

### Project Configuration

```bash
# Project config location (in your project directory)
cat > openapi-cli.yaml << EOF
openapi-cli:
  spec:
    path: ./api/openapi.yaml
    base_url: https://api.example.com/v1
EOF
```

### Environment Variables

These environment variables are read at startup — after the configuration files
and before command-line flags, which win where the two disagree:

```bash
export MUSTER_BASE_URL=https://api.example.com/v1
export MUSTER_HTTP_TIMEOUT=60
export MUSTER_LOG_LEVEL=debug
export MUSTER_AUDIT_ENABLED=1
```

This is the complete set the CLI reads; a `MUSTER_`-prefixed name that is not in
this table has no effect. "Default" is the behavior when the variable is unset.

| Variable | Effect | Default |
|----------|--------|---------|
| `MUSTER_AUDIT_ENABLED` | `1` or `true` enables audit logging (commands and mutations are recorded) | Audit disabled |
| `MUSTER_AUDIT_LOG` | Path of the audit sink (JSON lines) used by every writer and by the `audit log` / `audit show` / `audit info` commands | `<config dir>/muster/audit.jsonl` |
| `MUSTER_AUTH_TOKEN` | Sends `Authorization: Bearer <token>` on generated commands and on every outbound request made by `mcp-server` (each tool call and OpenRPC/JSON-RPC request); also overrides the `auth_token` configuration value. `--auth-token-file` (mcp-server) supersedes it | No token |
| `MUSTER_BASE_URL` | Base URL used for API operations (`--base-url` wins; the spec's `servers[]` URL is used when neither is set) | From spec |
| `MUSTER_CONFIG` | Additional config file to load, above the user and project files, and the file the `config profile` commands read and write | Unset (source skipped) |
| `MUSTER_CONFIG_FILE` | Same role as `MUSTER_CONFIG`; consulted after it when resolving the file the profile commands write to | Unset |
| `MUSTER_DAEMON_CHILD` | `1` makes `daemon start` serve in the foreground instead of spawning a detached child | Unset (`start` daemonizes) |
| `MUSTER_DATABASE_URL` | Overrides the `database_url` configuration value | Unset |
| `MUSTER_HOST` | Overrides the `host` configuration value | Unset |
| `MUSTER_HTTP_TIMEOUT` | Timeout for generated API calls, in **seconds** (a Go duration like `2s` is also accepted) | `30` (absent, invalid or non-positive values fall back to 30, with a warning for invalid ones) |
| `MUSTER_HTTP_VERSION` | Overrides `request.http_version` (`auto`, `1.1`, `2`, `3`); the `request` verb's `--http-version` flag overrides both | `auto` |
| `MUSTER_LOG_FORMAT` | Overrides `log_format` (`json` or `text`) | Unset |
| `MUSTER_LOG_LEVEL` | Overrides `log_level` (`debug`, `info`, `warn`, `error`) | Unset |
| `MUSTER_MAX_RETRIES` | Attempt ceiling for outbound HTTP requests, in **attempts including the first** (so `3` = one try plus two retries). Transient statuses — 429, 500, 502, 503, 504 — are retried, and a `Retry-After` header sets the minimum wait. `0` disables retries (exactly one attempt); absent or unparseable values fall back to 3. Applies to the `request` verb and to generated commands | `3` |
| `MUSTER_PROFILE` | Active configuration profile (`--profile` flag > `MUSTER_PROFILE` > persisted `default_profile`) | Unset (persisted default, or none) |
| `MUSTER_TIMEOUT` | Overrides `timeout` (a duration such as `45s`; an unparseable value is ignored) | Unset |
| `MUSTER_VERBOSE` | `1` or `true` turns verbose output on; any other value leaves it off | Unset |

## Configuration Commands

### View Current Configuration

```bash
# Show all configuration
openapi-cli config show

# Show specific section
openapi-cli config show http

# Show resolved configuration (merged from all sources)
openapi-cli config show --resolved
```

### Set a Configuration Value

There is no `set` verb under `config` — `config` only reads (`config show`)
and manages named profiles (`config profile ...`). To set a value, write the
key into the YAML file the configuration loader reads, then confirm with
`openapi-cli config show`. Files are merged in priority order —
`/etc/muster/config.yaml` (system-wide, lowest), then
`$HOME/.config/muster/config.yaml` (the standard user file and where profile
commands persist), then `.muster.yaml` in the working directory (project), the
path in `$MUSTER_CONFIG` (an extra override layer), and the legacy
`$HOME/.muster/config.yaml` (highest) — with later files winning. For one
command or session, export the matching `MUSTER_*` variable from the table
above instead of editing a file.

```yaml
# $HOME/.config/muster/config.yaml — edit with any editor
max_retries: 5      # HTTP attempt ceiling (retries); 0 disables retries
log_format: json
```

Values tied to one environment (base URL, auth type, headers) belong in a
named profile, persisted through the CLI so the rest of the file is preserved
(see *Profiles* below):

```bash
openapi-cli config profile create prod \
  --set base_url=https://api.example.com/v1 --set auth_type=apikey
openapi-cli config profile switch prod
```

### Unset a Configuration Value

Delete the key from the config file to fall back to its built-in default; an
environment override is cleared with `unset VAR` (there are no `unset`/`reset`
verbs under `config`).

```bash
# Reset the entire user configuration: delete the user config file. Stored
# profiles go with it — re-create them afterwards with `config profile create`.
rm $HOME/.config/muster/config.yaml
```

### Configuration Validation

There is no separate `config validate` / `config lint` command. Configuration is
read when a command runs and the resolved result is shown by `config show` —
see [Configuration Validation](#configuration-validation) below.

## Authentication Configuration

### API Key Authentication

```yaml
auth:
  type: apikey
  apikey:
    header: X-API-Key
    # From environment (recommended for security)
    value: ${API_KEY}
EOF

api_key_from_env_value: ${API_KEY}
```

### OAuth2 Authentication

```yaml
auth:
  type: oauth2
  oauth2:
    client_id: ${OAUTH_CLIENT_ID}
    client_secret: ${OAUTH_CLIENT_SECRET}
    token_url: https://auth.example.com/oauth/token
    scopes:
      - read
      - write
```

### mTLS Authentication

```yaml
auth:
  type: mtls
  mtls:
    cert_path: ${TLS_CERT_PATH}
    key_path: ${TLS_KEY_PATH}
    ca_path: ${TLS_CA_PATH}
```

Generate client material with `openapi-cli auth mtls generate`. The certificate
and private key are written under the config directory —
`<config dir>/mtls/<profile>/cert.pem` and `key.pem` (profile is the active
profile name, or `default`) — and the written paths are printed, so the files
never land in the current working directory. Pass `--dir <dir>` to choose a
different location, then point `cert_path`/`key_path` at the result.

### Managing Credentials

```bash
# Login to OAuth2 provider
openapi-cli auth login --provider google --client-id YOUR_CLIENT_ID

# Store credentials securely
openapi-cli auth add --name myapi --type api-key --value my-secret

# List stored credentials
openapi-cli auth list

# Remove credentials
openapi-cli auth remove myapi
```

### Using Stored Credentials (`--auth`)

Credentials stored with `auth add` are attached to outgoing requests with
`--auth <name>` — on the `request` command and on generated typed
commands:

```bash
openapi-cli request GET https://api.example.com/tasks --auth myapi
```

The credential type decides the header: `bearer` attaches as
`Authorization: Bearer <secret>`, `api-key` as `X-API-Key: <secret>`,
`basic` as `Authorization: Basic <base64 user:password>`. An explicit
`-H "Header: Value"` with the same name overrides the stored credential.
Secrets are never echoed — verbose output renders the credential masked
(`Authorization: Bearer ***`).

## Output Configuration

### Output Formats

Available output formats: `json`, `yaml`, `table`, `text`

```yaml
output:
  format: table
  colors: true
  pretty: true
```

### Table Formatting

```yaml
output:
  table:
    max_width: 120
    truncate: true
    alignments:
      id: right
      name: left
      price: right
```

### JSON/YAML Formatting

```yaml
output:
  json:
    indent: 2
    sort_keys: true
  yaml:
    indent: 2
    min_line_width: 80
```

## HTTP Configuration

```yaml
http:
  timeout: 30s
  max_retries: 3
  verify_ssl: true
  keep_alive: true
  max_idle_conns: 100
  idle_conn_timeout: 90s
```

### Retries

Both the `request` verb and generated commands retry transient failures by
default. The rule set is small and the same on both paths:

| What is retried | What is not |
|---|---|
| `429`, `500`, `502`, `503`, `504` and transport errors (connection reset, timeout, DNS failure) | every other status, including `400`, `401`, `403`, `404`, `409` and `422` |

- The attempt ceiling is the top-level `max_retries` key, overridden by
  `MUSTER_MAX_RETRIES`. It counts **attempts including the first**, so the
  default `3` is one try plus at most two retries.
- `max_retries: 0` (or `MUSTER_MAX_RETRIES=0`) disables retries entirely: the
  request is sent exactly once, which is the pre-retry behaviour.
- Backoff between attempts is exponential with jitter, starting at 100ms.
- `Retry-After` is honoured, not just logged: the value (delay-seconds or an
  HTTP-date) becomes the minimum wait before the next attempt, and the value
  is printed on stderr. It deliberately overrides the shorter computed
  backoff — the server knows its own window better than the client does.
- Each retry is reported on stderr, including the final attempt that gives
  up, so a slow command is explainable after the fact:

```
retry: HTTP 503 from GET https://api.example.com/flaky — attempt 1 of 3, retrying
retry: HTTP 503 from GET https://api.example.com/flaky — attempt 2 of 3, retrying
retry: HTTP 503 from GET https://api.example.com/flaky — attempt 3 of 3, no attempts left
```

When the ceiling is exhausted the command still reports the response it got —
`request failed with status 503`, with the body printed as it is without
retries. The retries themselves are on stderr, so an exhausted ceiling is
visible without changing the error contract callers already parse.

There is no `set` verb under `config` — `config` only reads (`config show`)
and manages named profiles (`config profile ...`). Set the ceiling with the
`MUSTER_MAX_RETRIES` environment variable or the top-level `max_retries` key
in the configuration file. The `retry_delay` / `retry_backoff` keys found in older
samples are not consulted by the retry path; backoff is the exponential
policy described above.

### Proxy Configuration

```yaml
http:
  proxy:
    http: http://proxy.example.com:8080
    https: http://proxy.example.com:8443
    no_proxy:
      - localhost
      - 127.0.0.1
```

## MCP Server Configuration

```yaml
mcp:
  enabled: true
  port: 8080
  host: 0.0.0.0
  spec_path: ./openapi.json
  capabilities:
    tools: true
    resources: true
    prompts: true
```

Starting the MCP server:

```bash
openapi-mcp --spec ./openapi.json
```

## Daemon Configuration

```yaml
daemon:
  enabled: false
  socket: /tmp/openapi-cli.sock
  pid_file: /var/run/openapi-cli.pid
  log_file: /var/log/openapi-cli.log
  auto_start: false
```

Managing the daemon:

```bash
# Start daemon
openapi-cli daemon start

# Check status
openapi-cli daemon status

# Stop daemon
openapi-cli daemon stop
openapi-daemon stop
```

## Cache Configuration

```yaml
cache:
  enabled: true
  ttl: 3600s
  location: ~/.cache/openapi-cli
  max_size: 1GB
  eviction: lru  # lru or ttl
```

Cache management:

```bash
# Clear cache
openapi-cli cache clear

# Show cache stats
openapi-cli cache stats

# Disable for a command
openapi-cli pet get --cache=false
```

## Logging Configuration

```yaml
log:
  level: info  # debug, info, warn, error
  format: json  # json or text
  output: stderr  # stderr, stdout, or path to file
  timestamps: true
  caller: false
```

Structured logging example (JSON format):

```json
{
  "level": "info",
  "timestamp": "2026-03-02T10:00:00Z",
  "message": "Making API request",
  "method": "GET",
  "url": "https://api.example.com/pet/1"
}
```

## Command Aliases

Create custom aliases for common commands:

```yaml
aliases:
  get-pet: pet find-id --petId 1
  all-pets: pet find-status --status available
  create-order: store order
```

Using aliases:

```bash
openapi-cli get-pet
openapi-cli all-pets
```

An alias is expanded before the CLI looks the command up: the mapped command
line is split on whitespace, and any arguments you pass after the alias are
appended. So `create-order --dry-run` runs `store order --dry-run`. Only the
first word of the invocation is treated as an alias — global flags that come
before the command (`openapi-cli --profile staging get-pet`) keep their usual
meaning.

## Profiles

A profile is a named bundle of settings for one environment: base URL, auth
type, timeout, default flags and headers. Create one with
`config profile create`, prefilling keys with repeatable `--set` pairs:

```bash
# Create a profile with its keys set in one command
openapi-cli config profile create staging \
  --set base_url=https://staging-api.example.com/v1 \
  --set auth_type=bearer \
  --set timeout=60s

# Create a profile now and fill it in later
openapi-cli config profile create development
```

`--set` takes a dot-path key (`key=value`) and stores the value as a string.
The keys the configuration loader reads are `base_url`, `auth_type`,
`timeout`, plus one level of nesting for the map-valued groups:
`auth_config.<key>`, `default_flags.<key>`, `headers.<key>`. Profile names are
case-insensitive and stored lowercased. Creating a profile does not activate
it — see *Using profiles* below — and creating a name that already exists fails
instead of overwriting it.

The command writes into the `profiles:` block of your config file with a
read-modify-write that preserves every other key, including the persisted
`default_profile` written by `config profile switch`. Hand-editing that block
stays supported; this is the shape the command produces (keys sorted, values
kept as strings):

```yaml
profiles:
  development: {}
  staging:
    auth_type: bearer
    base_url: https://staging-api.example.com/v1
    timeout: 60s
```

Inspect and remove what you created:

```bash
openapi-cli config profile list        # every profile; '*' marks the active one
openapi-cli config profile show staging
openapi-cli config profile delete staging
```

Using profiles:

The active profile is resolved in this order: `--profile` flag >
`MUSTER_PROFILE` environment variable > the persisted `default_profile`
in your config file > none.

```bash
# Persist a default profile (writes default_profile into your config
# file; the choice survives across commands and restarts)
openapi-cli config profile switch production

# Load a specific profile for one command (global flag, highest priority)
openapi-cli --profile production pet get

# Profile from environment (overrides the persisted default)
export MUSTER_PROFILE=production
openapi-cli pet get
```

Show the active profile and where it came from:

```bash
openapi-cli config show
# ...
# Default Profile: production
# Active Profile: production (source: persisted)
```

## Advanced Configuration

### WASM Runtime Settings

```yaml
wasm:
  enabled: true
  max_memory: 128MB
  max_cpu: 1
  allowed_domains:
    - wasm.example.com
  sandbox:
    filesystem: false
    network: true
  modules:
    - name: http-client
      path: ./wasm/http-client.wasm
```

### Starlark DSL Configuration

```yaml
dsl:
  enabled: true
  stdlib: true
  max_execution_time: 60s
  allowed_imports:
    - http
    - json
    - time
    - io
```

### Rate Limiting

```yaml
rate_limit:
  enabled: true
  requests_per_second: 10
  burst: 100
  algorithm: token_bucket
```

### HTTP Transport Version

```yaml
request:
  http_version: auto   # auto (default) | 1.1 | 2 | 3
```

`request.http_version` selects the HTTP transport version policy for outbound
requests (`MUSTER_HTTP_VERSION` overrides it; the `request` verb's
`--http-version` flag overrides both):

- `auto` (default) — negotiate opportunistically. Over TLS the client uses
  HTTP/2 when the peer offers it; cleartext is HTTP/1.1 by construction (the
  stdlib has no h2c). `auto` never fails on version.
- `1.1` / `2` — the named version is REQUIRED. A peer that settles for another
  one fails with `PROTOCOL_MISMATCH`, whose details carry `requested`,
  `observed` and `reason` (`server-offered-http/1.1`, `plaintext-endpoint`).
- `3` — HTTP/3 preferred. The request is attempted over QUIC and, when the peer
  cannot be reached that way — no QUIC listener, a middlebox that drops UDP, a
  peer that will not do TLS 1.3 — it is retried over HTTP/2 **and the fallback
  is reported** (on the verbose line below, and as `fallback{from,to,reason}` on
  the library's protocol record). A cleartext `http://` endpoint can satisfy
  policy `3` with no fallback at all (QUIC mandates TLS 1.3 and the stdlib has
  no h2c), so it fails with `PROTOCOL_MISMATCH` (`plaintext-endpoint`).
  HTTP/3 here is a version, not a speed claim: measured on loopback it is not
  faster than HTTP/2, and nothing depends on it being so.

`openapi-cli request … -v` reports the version the request actually used on
stderr, alongside `Request:` and `Status:`, and names the fallback when one
happened:

```
HTTP: HTTP/2.0 (wire, requested auto)
HTTP: HTTP/3.0 (wire, requested 3)
HTTP: HTTP/2.0 (wire, requested 3, fallback HTTP/3.0→HTTP/2.0: idle-timeout)
```

The version is read from the exchange that reached the network — never from the
response object, which the response cache rebuilds, and never from the
configuration, so what is printed is what was used.

## Configuration Validation

There is no separate `config validate` / `config check` / `config hierarchy`
command. Configuration files are read when a command starts, and the effective
merged result is printed by:

```bash
# Show the resolved configuration (config/cache/data dirs, version,
# default and active profile)
openapi-cli config show

# List the configured profiles and which one is active
openapi-cli config profile list
```

`config show` is the source of truth for what the current invocation actually
resolved. A config source that is present but unparsable is skipped while
loading — the remaining defaults survive — so if an edit is not reflected in
`config show`, check that the file still parses.

## Example Configuration Files

### Minimal Configuration

```yaml
openapi-cli:
  spec:
    path: openapi.yaml
```

### Complete Production Configuration

```yaml
openapi-cli:
  spec:
    path: ./api/openapi.yaml
    base_url: https://api.example.com/v1

  http:
    timeout: 30s
    max_retries: 3
    verify_ssl: true

  auth:
    type: oauth2
    oauth2:
      client_id: ${OAUTH_CLIENT_ID}
      client_secret: ${OAUTH_CLIENT_SECRET}
      token_url: https://auth.example.com/oauth/token

  output:
    format: table
    colors: true

  mcp:
    enabled: true

  log:
    level: info
    format: json

  cache:
    enabled: true
    ttl: 3600s
```

## Next Steps

- [Command Reference](commands.md) - All available commands
- [REST API Authentication](../api/rest-api.md#authentication) - Authentication methods and setup
- [MCP Server Guide](../api/mcp-protocol.md) - MCP protocol details
