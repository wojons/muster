# Configuration Guide

Complete guide to customizing OpenAPI CLI behavior.

## Configuration Overview

OpenAPI CLI merges configuration in priority order (later wins):

1. **System Config** (`/etc/muster/config.yaml`) - system-wide settings, lowest priority
2. **User Config** (`~/.config/muster/config.yaml`) - per-user settings; the
   `config profile` commands persist here
3. **Project Config** (`./.muster.yaml`) - project-specific settings
4. **Extra File** (the path in `$MUSTER_CONFIG`) - an additional override layer
5. **Legacy User Config** (`~/.muster/config.yaml`) - old home-directory
   location, highest file priority when it exists
6. **Environment Variables** - `MUSTER_*` overrides (table below)
7. **Command-line Flags** - Highest precedence

## Configuration File Format

Configuration files are plain YAML. The example below uses only keys the
configuration loader (`pkg/config`) actually reads:

```yaml
# $HOME/.config/muster/config.yaml

# Active profile when neither --profile nor MUSTER_PROFILE is set
default_profile: development

# Per-environment settings; manage them with `openapi-cli config profile ...`
# (create/switch/delete). Profile keys the loader reads: base_url, auth_type,
# timeout, auth_config.<key>, default_flags.<key>, headers.<key>
profiles:
  development:
    base_url: https://api.dev.example.com/v1
    auth_type: apikey
  production:
    base_url: https://api.example.com/v1
    auth_type: apikey
    timeout: 45s
    headers:
      X-Tenant: prod

# Outbound HTTP behaviour (`request` verb and generated commands)
max_retries: 3            # attempts INCLUDING the first; 0 disables retries;
                          # MUSTER_MAX_RETRIES overrides
request:
  http_version: auto      # auto | 1.1 | 2 | 3; --http-version overrides

# Client-side rate limiting (applies to `request` and generated commands)
rate_limit:
  enabled: false
  rate_per_sec: 10
  burst: 20

# Response cache (applies to `request` and generated commands). These are the
# keys the cache block reads; "Cache Configuration" below explains each one.
cache:
  enabled: false          # off by default (zero value)
  ttl: 0s                 # entry lifetime; 0 = entries never expire (zero value)
  max_size: 0             # in-memory LRU entry cap; 0 = unlimited (zero value)
  type: memory            # memory | redis | disk
  disk_path: ""           # backing directory for a disk-backed cache
  redis:                  # connection details for `type: redis`
    address: localhost:6379
    password: ""
    db: 0

# Command aliases: when argv[1] names a key here, the CLI rewrites it with
# the mapped command before dispatch (see "Command Aliases" below)
aliases:
  pets: request GET https://petstore.example.com/v1/pets
```

There is no `spec.path`, `http.*` or `output.*` key: the spec file is passed
positionally to `generate` / `discover`, the request timeout is the
`MUSTER_HTTP_TIMEOUT` environment variable, and output formatting is
controlled per invocation with command flags.

## Configuration Locations

### Global Configuration

```bash
# User config file (also created for you by `config profile create`/`switch`)
mkdir -p ~/.config/muster
cat > ~/.config/muster/config.yaml << EOF
default_profile: development
max_retries: 5
request:
  http_version: auto
EOF
```

### Project Configuration

```bash
# Project config file (in your project directory; overrides the user file)
cat > .muster.yaml << EOF
default_profile: staging
rate_limit:
  enabled: true
  rate_per_sec: 5
  burst: 10
EOF
```

### Environment Variables

These environment variables are read by the process that consumes them — usually
at startup, after the configuration files are loaded and before command-line flags,
which win where the two disagree (`MUSTER_COMMAND_CACHE` is read when the generated
command cache is resolved, and `MUSTER_TENANT_ID` when a metric label is rendered):

```bash
export MUSTER_BASE_URL=https://api.example.com/v1
export MUSTER_HTTP_TIMEOUT=60
export MUSTER_LOG_LEVEL=debug
export MUSTER_AUDIT_ENABLED=1
```

This table is the complete set of `MUSTER_`-prefixed variables read by shipped
(non-test) code in this repository — by `openapi-cli` and the commands it generates,
by `mcp-server`, and by `daemon`. A `MUSTER_`-prefixed name that is not in this table
is not read by a released binary. Where a variable matters to only one binary, the
effect cell names it. Variables that exist only for `_test.go` files are listed under
[Test-only variables](#test-only-variables) and have no effect in a release.
`scripts/check-env-docs.sh` re-derives this table from the source and fails when a
shipped variable is missing, so the completeness claim is checked, not asserted.
"Default" is the behavior when the variable is unset.

| Variable | Effect | Default |
|----------|--------|---------|
| `MUSTER_AUDIT_ENABLED` | `1` or `true` enables audit logging (commands and mutations are recorded) | Audit disabled |
| `MUSTER_AUDIT_LOG` | Path of the audit sink (JSON lines) used by every writer and by the `audit log` / `audit show` / `audit info` commands | `<config dir>/muster/audit.jsonl` |
| `MUSTER_AUTH_TOKEN` | Sends `Authorization: Bearer <token>` on generated commands and on every outbound request made by `mcp-server` (each tool call and OpenRPC/JSON-RPC request); also overrides the `auth_token` configuration value. `--auth-token-file` (mcp-server) supersedes it | No token |
| `MUSTER_AUTH_TYPE` | Outbound credential type for `mcp-server`'s upstream requests: `bearer` (the `Authorization: Bearer` form) or `api-key` (the `X-API-Key` form); `--auth-type` wins over it | `bearer` |
| `MUSTER_BACKEND_TOKEN_FILE` | Path to a file holding the upstream credential `daemon` injects on every proxied request (read once at start, never logged); used when `--backend-token-file` is absent | Unset (no upstream credential injected) |
| `MUSTER_BASE_URL` | Base URL used for API operations (`--base-url` wins; the spec's `servers[]` URL is used when neither is set) | From spec |
| `MUSTER_CLI_METRICS_PATH` | Exact destination for `openapi-cli`'s completion record (node_exporter textfile format). Opt-in: with neither this nor `MUSTER_TEXTFILE_DIR` set, the CLI publishes nothing | Unset (no record published) |
| `MUSTER_COMMAND_CACHE` | Path of the generated-command cache; overrides the per-uid default so deployments and tests can redirect it | `<tmp>/muster-cache-commands-<uid>.json` |
| `MUSTER_CONFIG` | Additional config file to load, above the user and project files, and the file the `config profile` commands read and write | Unset (source skipped) |
| `MUSTER_CONFIG_FILE` | Same role as `MUSTER_CONFIG`; consulted after it when resolving the file the profile commands write to | Unset |
| `MUSTER_DAEMON_CHILD` | `1` makes `daemon start` serve in the foreground instead of spawning a detached child | Unset (`start` daemonizes) |
| `MUSTER_DAEMON_CLIENT_TOKEN_FILE` | Path to a file holding the token socket clients must present to `daemon`; read when `--client-token-file` is absent, and required whenever an upstream credential is configured | Unset |
| `MUSTER_DATABASE_URL` | Overrides the `database_url` configuration value | Unset |
| `MUSTER_HOST` | Overrides the `host` configuration value | Unset |
| `MUSTER_HTTP_TIMEOUT` | Timeout for generated API calls, in **seconds** (a Go duration like `2s` is also accepted) | `30` (absent, invalid or non-positive values fall back to 30, with a warning for invalid ones) |
| `MUSTER_HTTP_VERSION` | Overrides `request.http_version` (`auto`, `1.1`, `2`, `3`); the `request` verb's `--http-version` flag overrides both | `auto` |
| `MUSTER_LOG_FORMAT` | Overrides `log_format` (`json` or `text`) | Unset |
| `MUSTER_LOG_LEVEL` | Overrides `log_level` (`debug`, `info`, `warn`, `error`) | Unset |
| `MUSTER_MAX_RETRIES` | Attempt ceiling for outbound HTTP requests, in **attempts including the first** (so `3` = one try plus two retries). Transient statuses — 429, 500, 502, 503, 504 — are retried, and a `Retry-After` header sets the minimum wait. `0` disables retries (exactly one attempt); absent or unparseable values fall back to 3. Applies to the `request` verb and to generated commands | `3` |
| `MUSTER_MCP_METRICS_PATH` | Exact destination for `mcp-server`'s Prometheus textfile record; wins over `MUSTER_TEXTFILE_DIR` | `/var/lib/node_exporter/textfile/muster_mcp.prom` |
| `MUSTER_PROFILE` | Active configuration profile (`--profile` flag > `MUSTER_PROFILE` > persisted `default_profile`) | Unset (persisted default, or none) |
| `MUSTER_STRICT_VALIDATION` | `1` or `true` makes `mcp-server` refuse to start when the OpenAPI spec fails schema validation. An explicitly passed `-strict-validation` wins in either direction (`-strict-validation=false` overrides an inherited `=1`) | Unset (warn on stderr, then continue) |
| `MUSTER_TENANT_ID` | Value of the `tenant_id` label on `daemon` metrics; the daemon is single-tenant today and the label exists so multi-tenancy needs no metric rename | `default` |
| `MUSTER_TEXTFILE_DIR` | Collector directory shared by both textfile records: `<dir>/muster_mcp.prom` for `mcp-server` and `<dir>/muster_cli.prom` for `openapi-cli`. An exact `*_METRICS_PATH` wins over it | Unset (`mcp-server` uses `/var/lib/node_exporter/textfile/muster_mcp.prom`; `openapi-cli` publishes nothing) |
| `MUSTER_TEXTFILE_MODE` | Octal permission bits for published textfile records, e.g. `0640`; unparsable values fall back to the default rather than publishing an unreadable record | `0644` |
| `MUSTER_TIMEOUT` | Overrides `timeout` (a duration such as `45s`; an unparseable value is ignored) | Unset |
| `MUSTER_VERBOSE` | `1` or `true` turns verbose output on; any other value leaves it off | Unset |

### Test-only variables

These names appear only in `_test.go` files (or the docker-compose test fixtures) in
this repository. Exporting one in front of a released binary does nothing; they are
listed here so that a mechanical sweep of `MUSTER_` names does not mistake them for
shipped configuration.

| Variable | Read by |
|----------|---------|
| `MUSTER_AUDIT_LOGW` | `internal/audit/audit_test.go` |
| `MUSTER_CONFIG_DIR` | `test/production/production_simulation_test.go` |
| `MUSTER_SECCOMP_PROBE`, `MUSTER_SECCOMP_TESTS` | `pkg/platform/seccomp_sandbox_test.go` |
| `MUSTER_TENANT_CLI_HELPER` | `internal/builtin/tenant_cli_test.go` |
| `MUSTER_TEST_WAVE` | `demo/test-suites/shared-binary-fixture_test.go` |
| `MUSTER_API_HTTP_PORT`, `MUSTER_API_METRICS_PORT`, `MUSTER_DAEMON_PORT`, `MUSTER_DB_PORT`, `MUSTER_GRAFANA_PORT`, `MUSTER_NGINX_HTTP_PORT`, `MUSTER_NGINX_HTTPS_PORT`, `MUSTER_PROMETHEUS_PORT`, `MUSTER_REDIS_PORT` | `test/docker/compose_default_test.go` (compose fixtures) |

## Configuration Commands

### View Current Configuration

`openapi-cli config show` prints a fixed summary: the resolved directory
paths, the CLI version, the persisted default profile, and the command-store
location. It defines no flags of its own — the only local flag is
`-h`/`--help`, and `--profile` is a global flag — and extra positional words
are silently ignored. A bare run prints six lines:

```text
Config Dir: /home/kara/.config/muster
Cache Dir: /home/kara/.cache/muster
Data Dir: /home/kara/.local/share/muster
Version: 1.0.0
Default Profile:
Command Store: /home/kara/.local/share/openapi-cli/commands.json
```

That block is a verbatim run on a Linux host; the directory paths follow
`$HOME`, so they differ per user. `Default Profile:` is empty when no default
is persisted. When a profile is active — selected with the `--profile` flag,
the `MUSTER_PROFILE` environment variable, or a persisted `default_profile` —
an `Active Profile:` line appears and the `Command Store:` path moves under
that profile:

```text
$ openapi-cli config show --profile production
Config Dir: /home/kara/.config/muster
Cache Dir: /home/kara/.cache/muster
Data Dir: /home/kara/.local/share/muster
Version: 1.0.0
Default Profile:
Active Profile: production (source: flag)
Command Store: /home/kara/.local/share/openapi-cli/profiles/production/commands.json
```

The flag surface is exactly what `config show --help` lists.

`config show` does **not** print merged configuration values (`max_retries`,
`cache.*`, `rate_limit.*`, and the rest). To see what a value will actually
be, read the YAML files in the priority order described under *Set a
Configuration Value* below — later files win — and overlay the `MUSTER_*`
environment variables from the table above; environment variables are applied
after every file.

```bash
# List the configured profiles; '*' marks the active one
openapi-cli config profile list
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

There is no separate `config validate` / `config lint` command. Configuration
is read when a command runs; `config show` reports directory paths, version,
and the profile selection, not the merged option values — see
[Configuration Validation](#configuration-validation) below for how to check
an effective value.

## Authentication Configuration

### API Key Authentication

There is no `auth.type` / `auth.apikey` configuration key. API keys are
stored as named credentials and attached per request:

```bash
# Store the credential (value prompted if omitted)
openapi-cli auth add --name myapi --type api-key --value "$API_KEY"

# Attach it to a request
openapi-cli request GET https://api.example.com/v1/pets --auth myapi
```

Per-environment auth belongs in a profile: `config profile create prod
--set auth_type=apikey`.

### OAuth2 Authentication

OAuth2 credentials are stored the same way; the client secret goes to the
keychain:

```bash
openapi-cli auth add --name google --type oauth2 \
  --client-id YOUR_CLIENT_ID \
  --token-url https://auth.example.com/oauth/token \
  --scope read --scope write
```

### mTLS Authentication

Generate client material with `openapi-cli auth mtls generate`. The certificate
and private key are written under the config directory —
`<config dir>/mtls/<profile>/cert.pem` and `key.pem` (profile is the active
profile name, or `default`) — and the written paths are printed, so the files
never land in the current working directory. Pass `--dir <dir>` to choose a
different location, then point `cert_path`/`key_path` at the result:

```bash
openapi-cli auth mtls generate
openapi-cli auth mtls configure \
  --cert <config dir>/mtls/default/cert.pem \
  --key <config dir>/mtls/default/key.pem \
  --ca /path/to/ca.pem --enable
```

### Managing Credentials

```bash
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

There is no `output:` configuration block — output format is chosen per
invocation with the `-o/--output` flag (`json`, `yaml`, `table`; default
`table`):

```bash
openapi-cli request GET https://api.example.com/v1/pets -o json
```

## HTTP Configuration

There is no `http:` configuration block. The outbound HTTP knobs are:

```bash
# Request timeout for generated API calls: integer seconds or a Go duration
export MUSTER_HTTP_TIMEOUT=30

# Attempt ceiling for retries (attempts INCLUDING the first; 0 disables)
export MUSTER_MAX_RETRIES=5

# Transport version policy: auto | 1.1 | 2 | 3
export MUSTER_HTTP_VERSION=auto
```

```yaml
# Same knobs as configuration-file keys ($HOME/.config/muster/config.yaml)
max_retries: 5
request:
  http_version: auto
```

Connection keep-alive is always on (the shared HTTP client keeps idle
connections pooled); TLS certificates are always verified — there is no
`verify_ssl` key or disable switch, and proxy settings come from the standard
environment (`HTTP_PROXY` / `HTTPS_PROXY` / `NO_PROXY`) via Go's default
transport.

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

There is no `proxy` configuration key. Outbound HTTP honours the standard
proxy environment variables via Go's default transport:

```bash
export HTTPS_PROXY=http://proxy.example.com:8443
export NO_PROXY=localhost,127.0.0.1
```

## MCP Server Configuration

```yaml
mcp:
  enabled: true
  server_name: muster-mcp
  server_version: 1.0.0
  capabilities:
    - tools
    - resources
    - prompts
```

Starting the MCP server:

```bash
openapi-mcp --spec ./openapi.json
```

## Daemon Configuration

```yaml
daemon:
  enabled: false
  socket_path: /tmp/openapi-cli.sock
  pid_file: /var/run/openapi-cli.pid
  log_file: /var/log/openapi-cli.log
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

The response cache is configured under `cache:`. Every key below is a
`mapstructure` tag of `CacheConfig` (and of `RedisConfig` for the `redis`
sub-block) in `pkg/config/types.go`:

```yaml
cache:
  enabled: false          # bool; off by default (zero value)
  ttl: 0s                 # duration; 0 = entries never expire (zero value)
  max_size: 0             # in-memory LRU entry cap; 0 or less = unlimited (zero value)
  type: memory            # memory | redis | disk (per the source comment)
  disk_path: ""           # backing directory for a disk-backed cache
  redis:                  # connection details used by `type: redis`
    address: localhost:6379
    password: ""
    db: 0
```

- `enabled` — when `true` the `request` verb (and the commands generated from
  it) wrap the HTTP client with a response cache. The zero value is `false`,
  so caching is off unless a file turns it on.
- `ttl` — how long a cached response remains valid. The zero value (`0s`) means
  entries never expire; a positive duration sets the entry lifetime.
- `max_size` — cap for the in-memory LRU cache. `0` (or a negative value) means
  no limit. When the cap is reached, storing a new entry evicts the
  least-recently-used one; expired entries are dropped on access and by a
  background sweep. Note what the number counts: the field's source comment
  says bytes, but its only consumer (`cache.NewMemoryCache`) treats it as a
  maximum number of ENTRIES — `max_size: 100` keeps at most 100 responses, and
  `104857600` is effectively unbounded rather than 100 MiB.
- `type` — which cache backend to use. Legal values per the source comment are
  `memory`, `redis` and `disk`; the zero value is empty. How entries are dropped
  belongs to the backend, not to a key of its own: the in-memory backend removes
  the least-recently-used entry when `max_size` is reached and expires entries
  after `ttl`. Be aware of the wiring in this tree: the `request` path always
  constructs the in-memory cache and never reads `type`, so `redis` and `disk`
  are accepted by the loader but do not select a different backend yet —
  `cache.NewRedisCache` returns `ErrRedisNotImplemented` and there is no
  disk-backed cache implementation.
- `disk_path` — directory a disk-backed cache would use. The zero value (`""`)
  is unset, and like `type: disk` it is not consumed by the current cache
  wiring.
- `redis.address`, `redis.password`, `redis.db` — the `RedisConfig` connection
  block: host:port, auth password and database index. Parsed by the loader, but
  not consumed while the Redis backend is a stub.

The cache applies to the `request` verb and generated commands; there is no
cache-management verb — clearing the cache is a filesystem operation (delete
the directory printed on the `Cache Dir:` line of `openapi-cli config show`),
and a CLI cache purge is a candidate feature request. To turn the cache off
use `cache.enabled: false`.
The in-memory cache is constructed per request, so a cached entry never
outlives the command invocation that stored it.

## Logging Configuration

```yaml
logging:
  level: info             # debug, info, warn, error
  format: json            # json or text
  output: stderr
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

Show the active profile and where it came from: the `Active Profile:` line of
the summary printed by `openapi-cli config show` (see *View Current
Configuration* above). The line names the profile and its source — `flag` for
`--profile`, `env` for `MUSTER_PROFILE`, `persisted` for the config file's
`default_profile` — for example `Active Profile: production (source: flag)`
after `openapi-cli config show --profile production`.

## Advanced Configuration

### WASM Runtime Settings

There are no `wasm:` configuration keys — the loader does not read a `wasm`
block. WASM modules are managed per invocation with the `modules` command:

```bash
openapi-cli modules run <file.wasm> [args...]
```

### Starlark DSL Configuration

There are no `dsl:` configuration keys — the loader does not read a `dsl`
block. DSL scripts are run directly:

```bash
openapi-cli dsl run <file.star>
```

### Rate Limiting

```yaml
rate_limit:
  enabled: true
  rate_per_sec: 10
  burst: 100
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
command. Configuration files are read when a command starts. `config show`
prints the resolved directory paths, version, and profile selection, not the
merged option values:

```bash
openapi-cli config show

# List the configured profiles and which one is active
openapi-cli config profile list
```

To confirm an effective value, read the YAML files in the priority order
described under *Set a Configuration Value* above — later files win — and
overlay the `MUSTER_*` environment variables from the table above, which are
applied after every file. A layered config source that is present but
unparsable is skipped while loading and the remaining defaults survive, so an
edit that appears to have no effect usually means the file no longer parses:
validate the YAML.

## Example Configuration Files

### Minimal Configuration

```yaml
# .muster.yaml or ~/.config/muster/config.yaml
max_retries: 5
```

### Complete Production Configuration

```yaml
default_profile: production

profiles:
  production:
    base_url: https://api.example.com/v1
    auth_type: apikey
    timeout: 45s
    headers:
      X-Tenant: prod

max_retries: 3
request:
  http_version: auto

rate_limit:
  enabled: true
  rate_per_sec: 50
  burst: 100

cache:
  enabled: true
  max_size: 1000          # in-memory LRU entry cap (0 = unlimited)
  ttl: 3600s
```

## Next Steps

- [Command Reference](commands.md) - All available commands
- [REST API Authentication](../api/rest-api.md#authentication) - Authentication methods and setup
- [MCP Server Guide](../api/mcp-protocol.md) - MCP protocol details
