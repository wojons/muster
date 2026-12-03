# Command Reference

Complete reference for the `openapi-cli` binary. Two other binaries ship
alongside it and have their own command surfaces: the daemon
(`openapi-daemon`, see [Daemon Commands](#daemon-commands)) and the MCP server
(`openapi-mcp`, see [MCP Server](#mcp-server)). `make build` builds all three
into `bin/`.

## Global Options

Every command accepts `-h, --help`, and every command inherits the global
`--profile` flag:

| Flag | Description | Default |
|------|-------------|---------|
| `-h, --help` | Show help | - |
| `--profile <name>` | Configuration profile to use (overrides `MUSTER_PROFILE` and the persisted default) | persisted default |

`-v, --version` is a root-only flag (`openapi-cli -v`). On `request`, `-v` means
`--verbose`, so use `openapi-cli version` when a subcommand is in play.

## Discovery Commands

### `discover`

Fetch an OpenAPI 3.x specification from a URL and display all operations
grouped by tag, with method, path, and operationId. No commands are persisted.

```bash
openapi-cli discover <url>
```

**Examples**:
```bash
openapi-cli discover https://petstore3.swagger.io/api/v3/openapi.json
openapi-cli discover http://localhost:9800/openapi.json
```

## CLI Generation Commands

### `generate`

Generate CLI commands dynamically from an OpenAPI 3.0 or 3.1 specification.
Swagger 2.0 documents are also accepted: they are converted to the
OpenAPI 3.x model on ingest (`openapi-cli discover` prints a
"converted from Swagger/OpenAPI 2.0" note; a document that parses but
declares no operations is refused instead of persisting an empty command
store).
The generator parses the spec and creates Cobra commands for each API operation.
Accepts either a local file path or a remote URL (http/https).

Commands are persisted to storage and loaded on subsequent CLI invocations.

```bash
openapi-cli generate [<spec-path-or-url>] [flags]
```

**Options**:
- `-u, --base-url <url>` - Base URL for the API (e.g., `https://api.example.com`). Takes precedence over the `servers[0]` URL declared in the spec; when it displaces one, `generate` prints which server it overrode.
- `--list` - Enumerate the persisted command store: it prints the store metadata (profile, store path, spec path, hash, generated at, command count) and then every persisted command, grouped by HTTP method, one `path → command name` line per operation — so you can find a generated command's name without guessing
- `--clear` - Remove the persisted command store

**Examples**:
```bash
openapi-cli generate petstore.json
openapi-cli generate https://petstore3.swagger.io/api/v3/openapi.json
openapi-cli generate openapi.yaml --base-url https://api.example.com/v1
openapi-cli generate --list
openapi-cli generate --clear
```

**`--list` output**: after generating from a petstore spec with `GET /pets`,
`POST /pets`, `GET /pets/{petId}` and `DELETE /pets/{petId}` operations, the
enumeration groups the persisted commands by method (GET, POST, PUT, DELETE,
...), sorted by path within each group:

```text
$ openapi-cli generate --list
Profile:      (none — legacy profile-less store)
Store path:   ~/.local/share/openapi-cli/commands.json
Spec path:    petstore.yaml
Spec hash:    863b4ec8ed0892c6
Generated at: 2026-12-01T14:17:21-05:00
Command count: 4
Commands (4):
  GET:
    /pets                                    → list-pets
    /pets/{petId}                            → get-pet-by-id
  POST:
    /pets                                    → create-pet
  DELETE:
    /pets/{petId}                            → delete-pet-by-id
```

The `Profile:` line shows the active profile (or the legacy profile-less
store); with an empty store the metadata block is followed by
`No persisted commands found.` instead of a listing.

**Overwrite warning**: If you run `generate` with a different spec than the one
currently persisted, the CLI prints a warning to stderr before overwriting the
store. Running `generate` with the same spec (same hash) does not warn.

### `init`

Write a default configuration file to the user config directory
(`~/.config/muster/config.yaml` on Linux) if one does not exist yet. Safe to
run repeatedly: an existing config file is never overwritten.

```bash
openapi-cli init
```

`init` writes configuration only — to create CLI commands from a spec, use
`generate`.

## Inventory Commands

### `inventory`

Manage OpenAPI spec inventories. Each inventory maps a remote host URL to a
local inventory file.

```bash
openapi-cli inventory [command]
```

**Subcommands**:

| Command | Description |
|---------|-------------|
| `add` | Add an inventory (`--host <url> --file <path>`) |
| `list` | List configured inventories |
| `remove` | Remove an inventory (`--host <url>`) |

**Examples**:
```bash
openapi-cli inventory add --host https://api.example.com --file ./inventory.json
openapi-cli inventory list
openapi-cli inventory remove --host https://api.example.com
```

## gRPC Commands

The `grpc` group talks to gRPC servers through the protocol adapter seam
described in [specs/PROTOCOLS.md](../../specs/PROTOCOLS.md). One discovery
source model feeds all three verbs; invocation covers all four RPC kinds
(unary, server-streaming, client-streaming, bidirectional). Implementation:
`internal/builtin/grpc.go` (commands) and `pkg/protocol/grpc` (adapter).

Discovery source `<uri>` forms (accepted by `discover`, `schema`, and
`call --source`):

| Form | Meaning |
|------|---------|
| `file.proto` | .proto source, resolved against the current directory |
| `dir1:dir2=file.proto` | .proto file resolved against `dir1` (then cwd); `dir1:dir2` are the import paths for its includes |
| `file.pb` (any non-`.proto` file) | compiled `FileDescriptorSet` (descriptor set) |
| `grpc://host:port` | live server reflection |

Every verb also accepts `-h, --help` and the global `--profile` flag.

### `grpc discover`

Ingest a source and list the operations (RPCs) it exposes: one entry per
operation with its kind, operation ID, and full method path, sorted by ID.
A source with no `service` declaration lists no operations — operations are
RPCs; the types themselves are the `grpc schema` surface.

```bash
openapi-cli grpc discover <uri>
```

**Examples** (using fixtures shipped in this repository, so they are runnable
as soon as the CLI is built or installed):

```bash
openapi-cli grpc discover "pkg/protocol/grpc/testdata:pkg/protocol/grpc/testdata=main.proto"
openapi-cli grpc discover pkg/protocol/grpc/testdata/multi_all.pb
openapi-cli grpc discover grpc://localhost:9000
```

The first prints, for example:

```text
unary            mainpkg.Main-Do
         /mainpkg.Main/Do
```

A descriptor set built without `protoc --include_imports` is not
self-contained: the CLI fails early with a message naming the missing import
and the remedy (rebuild the set with `--include_imports`, or supply the
missing files as `.proto` sources / an import-path URI).

### `grpc schema`

Ingest a source and list the protobuf type graph it declares: one line per
type (kind, fully-qualified name, field or enum-value count) plus a total.
Unlike `discover`, a source with no service is still fully described —
message and enum declarations are the schema surface.

```bash
openapi-cli grpc schema <uri> [flags]
```

**Options**:
- `-o, --output <format>` - `text` (default) prints the type listing; `json` prints the whole schema set as JSON (types keyed by fully-qualified name, each with its fields — type, format, ref, repeated/map details — enum values, oneof group, and source stamps)

**Examples**:

```bash
openapi-cli grpc schema pkg/protocol/grpc/testdata/msgs_only.proto
openapi-cli grpc schema msgs_only.proto -o json
openapi-cli grpc schema grpc://localhost:9000
```

The first prints:

```text
enum     only.Flavor                              2 values
message  only.Other                               1 field
message  only.Thing                               2 fields
message  only.Third                               1 field
4 types
```

### `grpc call`

Invoke one gRPC method end-to-end: unary, server-streaming,
client-streaming, or bidirectional. The operation ID uses the
`service-method` form printed by `grpc discover` (e.g. `kv.KeyValue-Get`).

```bash
openapi-cli grpc call <service-method> [flags]
```

**Options**:
- `--source <uri>` - Discovery source (required; same forms as `grpc discover`). A `grpc://host:port` source also supplies the invocation target
- `--target <host:port>` - Invocation target. Optional when `--source grpc://host:port`; otherwise required — the call errors with `no invocation target` if neither names one
- `--arg <key=value>` - Request message field for unary/server-streaming methods (repeatable; values are strings, `true`/`false` parse as bools)
- `--messages <json|@file|@->` - Request message STREAM for client-streaming/bidi methods: an inline JSON array of objects, `@file.json`, or `@-` for stdin
- `--max-messages <n>` - Streaming bound: stop after this many response items (default 1000; `0` selects the default). There is no unbounded setting
- `--timeout <duration>` - Wall-clock bound for one streaming call, sending included (default 30s; `0` selects the default); also the request deadline for unary calls
- `--token <token>` - Bearer token attached as the standard `authorization` metadata header
- `--header <key:value>` - Raw metadata header (repeatable)
- `-o, --output <format>` - `json` (default, pretty-printed) or `raw` (compact JSON)

**Rules**:
- `--arg` and `--messages` are mutually exclusive (rejected as ambiguous). A method that takes one request message rejects `--messages`.
- On a client-streaming/bidi method, `--arg` seeds a ONE-message request stream and no flags at all sends an empty stream; the CLI prints a stderr note saying which it is doing.

**Examples**:

```bash
# Unary against a .proto source:
openapi-cli grpc call kv.KeyValue-Get --source kv.proto --target localhost:9000 --arg key=demo
# Unary via reflection (the source names the target, no --target needed):
openapi-cli grpc call kv.KeyValue-Get --source grpc://localhost:9000 --arg key=demo
# Server-streaming, capped at 5 items:
openapi-cli grpc call kv.KeyValue-Watch --source kv.proto --target localhost:9000 --arg prefix=k --max-messages 5
# Client-streaming / bidi: the request stream as a JSON array (@file.json and @- also work):
openapi-cli grpc call kv.KeyValue-Upload --source kv.proto --target localhost:9000 --messages '[{"key":"a"},{"key":"b"}]'
```

Every streaming call returns a **bounded transcript envelope**, never a live
stream (the bound flags above; specs/PROTOCOLS.md §4.5):

```json
{
  "kind": "server-stream",
  "status": "complete",
  "items": [],
  "items_truncated": false,
  "trailer": {"received": 3, "messages_sent": 3, "max_messages": 1000,
              "duration_ms": 12, "limit_reason": "", "metadata": {}}
}
```

Hitting `--max-messages` or `--timeout` is a clean stop: status
`"truncated"`, `items_truncated` true, `trailer.limit_reason` naming the
bound, exit code 0. A caller cancellation or deadline ends the stream
immediately with status `"cancelled"` and a non-zero exit; a mid-stream
server error prints the partial transcript, then fails with the mapped error
code.

For the full contract text (cancellation, backpressure, trailer metadata),
run `openapi-cli grpc call --help`.

## Protocol Commands

Protocol families other than OpenAPI and gRPC mount under the `protocol`
group (specs/PROTOCOLS.md §5.1; root OpenAPI verbs stay at the top level).
The GraphQL adapter is covered in the
[GraphQL Adapter guide](graphql-adapter.md); the SOAP/WSDL adapter is
covered in the [SOAP/WSDL Adapter guide](soap-adapter.md); the AsyncAPI
adapter is covered in the [AsyncAPI Adapter guide](asyncapi-adapter.md);
the JSON-RPC adapter is documented below. Implementation:
`internal/builtin/protocol.go`.

### `protocol jsonrpc`

Discover JSON-RPC 2.0 methods from an OpenRPC discovery document and execute
them over HTTP POST. One command, three modes:

| Mode | Flags | Behavior |
|------|-------|----------|
| Discovery | `--doc` | Fetch the OpenRPC document (local file path or http(s) URL) and print each method as a neutral operation (JSON list) |
| Document-backed call | `--doc --method` | Look the method up in the document and execute it against `--endpoint`, defaulting to the document's `servers[0].url` |
| Endpoint-only call | `--endpoint --method` (no `--doc`) | Send the JSON-RPC 2.0 request straight to `--endpoint` — no document fetch, no method lookup; both flags are required in this mode |

```bash
openapi-cli protocol jsonrpc [flags]
```

**Options**:
- `--doc <path-or-url>` - OpenRPC discovery document (file path or http(s) URL); enables discovery and document-backed calls
- `--endpoint <url>` - JSON-RPC endpoint URL (default: the document's `servers[0].url`); required for a call with no `--doc`
- `--method <name>` - Method to execute; omit it (with `--doc`) to only list discovered operations
- `--args <json>` - Method arguments as a JSON object (default `{}`)
- `--timeout <duration>` - Per-call timeout, default 30s (applies only when the call has no other deadline)

Batches are not implemented (optional in JSON-RPC 2.0); every call is a
single request.

**Examples** (verified against a local OpenRPC document naming
`servers[0].url = http://127.0.0.1:9999` and a trivial echo server):

```bash
# Discovery — lists methods with id, kind, parameters, and source stamps:
openapi-cli protocol jsonrpc --doc ./openrpc.json
# Document-backed call — --endpoint defaults to servers[0].url:
openapi-cli protocol jsonrpc --doc ./openrpc.json --method echo --args '{"msg":"hi"}'
# Endpoint-only call — no discovery document involved:
openapi-cli protocol jsonrpc --endpoint http://127.0.0.1:9999 --method echo --args '{"msg":"direct"}'
```

Discovery output is a JSON array; one entry looks like:

```json
[
  {
    "id": "echo",
    "kind": "unary",
    "summary": "Echo the message",
    "parameters": [
      {"name": "msg", "in": "payload", "type": "string", "required": true, "description": ""}
    ],
    "source": {"full_method": "echo", "server": "http://127.0.0.1:9999"}
  }
]
```

Calls print the decoded `result` as pretty-printed JSON
(`{"msg": "hi"}` for the examples above).

Usage errors name the missing flag — for example, an endpoint-only
invocation without `--method` fails with
`--method is required when --doc is omitted (...)`, and a `--doc`-backed
call with an unknown method lists the methods that were discovered.

Run `openapi-cli protocol jsonrpc --help` for the full mode contract.

### `protocol soap`

Ingest a WSDL 1.1 `<definitions>` or WSDL 2.0 `<description>` document and
invoke its operations as one SOAP envelope per POST. One command, three uses:

| Mode | Flags | Behavior |
|------|-------|----------|
| Discovery | `--wsdl` | Ingest the document (file path or http(s) URL; no server contact) and print every operation as a neutral JSON list with typed parts and source stamps |
| Call | `--wsdl --operation` | Build the version-appropriate envelope (SOAP 1.1 or 1.2) and send one POST to `--endpoint`, defaulting to the `wsdl:service` address |
| Dry run | `--operation` + `--document` | Print the request envelope (Content-Type, SOAPAction, XML) instead of calling |

```bash
openapi-cli protocol soap [flags]
```

**Options** (all nine flags):
- `--wsdl <path-or-url>` - WSDL 1.1 or 2.0 document (file path or http(s) URL; required)
- `--operation <id>` - Operation in Service-Operation form; omit it to only list discovered operations
- `--endpoint <url>` - Invocation endpoint (default: the `wsdl:service` address)
- `--args <json>` - Operation arguments as a JSON object (default `{}`); repeated fields take arrays; `"_output":"xml"` selects raw XML
- `--soap-version <1.1|1.2>` - Force the SOAP envelope version (default: the WSDL binding's)
- `--addressing` - Add the WS-Addressing 1.0 header block (`wsa:Action`, `wsa:To`, `wsa:MessageID`)
- `--document` - Print the request envelope instead of calling
- `--timeout <duration>` - Per-call timeout, default 30s (applies only when the call has no other deadline)
- `-o, --output <json|raw>` - Output format (default `json`)

SOAP 1.1 posts `text/xml` with a `SOAPAction` header; SOAP 1.2 posts
`application/soap+xml` with an `action` content-type parameter. SOAP faults
map onto Muster's error codes with the fault code preserved: Client/Sender →
`BAD_REQUEST`, Server/Receiver → `INTERNAL_ERROR`. WS-Security and
MTOM/XOP are out of scope and documented in the
[SOAP/WSDL Adapter guide](soap-adapter.md).

```bash
# Discovery — lists operations with id, parts, soap_version, soap_action, endpoint:
openapi-cli protocol soap --wsdl ./service.wsdl
# Call — --endpoint defaults to the wsdl:service address:
openapi-cli protocol soap --wsdl ./service.wsdl --operation EchoService-Echo --args '{"message":"hi"}'
# Dry run — print the envelope without contacting the endpoint:
openapi-cli protocol soap --wsdl ./service.wsdl --operation EchoService-Echo --document
```

Run `openapi-cli protocol soap --help` for the full flag contract.

### `protocol asyncapi`

Discover and invoke operations from an AsyncAPI 3.x document over Kafka.
Operation action `send` becomes a one-message `publish`; action `receive`
becomes a bounded `consume` collect (subscribe, drain the messages retained
when the collect began, close every subscription, return). Three
subcommands:

| Subcommand | Behavior |
|---|---|
| `list` | Ingest the document (file path or http(s) URL) and print each operation as a neutral JSON list |
| `publish` | Publish ONE message for a `send` operation; the topic is the channel address with `{parameter}` expressions resolved from `--args` |
| `consume` | Bounded collect for a `receive` operation; prints NDJSON per message then the transcript envelope |

```bash
openapi-cli protocol asyncapi list --doc ./service.yaml
openapi-cli protocol asyncapi publish --doc ./service.yaml \
  --operation sendUserSignedUp_v1 \
  --args '{"userId":"u1","email":"u@x","_key":"u1"}'
openapi-cli protocol asyncapi consume --doc ./service.yaml \
  --operation receiveUserSignedUp_v1 --max-messages 100 --timeout 15s
```

**Options** (the 12 functional flags plus `-h, --help`; `--profile` is the
shared global flag):

| Flag | Type / default | Effect |
|---|---|---|
| `--doc` | string, required | AsyncAPI 3.x document (file path or http(s) URL) |
| `--operation` | string | Operation to invoke; omit to list discovered operations |
| `--brokers` | strings | Kafka broker addresses (default: the selected server's host) |
| `--server` | string | AsyncAPI server to select when the document declares several |
| `--args` | string, `{}` | Operation arguments as a JSON object (channel parameters, message headers, payload fields; `"_key"` selects the Kafka message key) |
| `--max-messages` | int, `1000` | `consume` maximum messages to collect |
| `--timeout` | duration, `30s` | `consume` wall-clock bound |
| `--sasl-mechanism` | string | SASL mechanism: `plain`, `scram-sha256`, `scram-sha512` |
| `--sasl-username` | string | SASL username |
| `--sasl-password` | string | SASL password (prefer `--auth` to read it from the keychain) |
| `--auth` | string | Keychain credential name whose secret is used as the SASL password (shared `pkg/auth` store) |
| `--tls` | bool | Use TLS for the broker connections |
| `-h, --help` | bool | Help for the subcommand |

`consume` is deliberately bounded and never long-lived: it collects up to
`--max-messages` within `--timeout`, then closes every subscription and
returns. Defaults are 1000 messages / 30 seconds, and there is no unbounded
mode. Output is NDJSON: one JSON object per received message (topic,
partition, offset, key, headers, payload), then a final line carrying the
full transcript envelope (`kind`, `status`, `items_truncated`, `trailer`).

Exit codes for `consume`: `0` = drained (the collect reached the messages
retained when it began); `3` = timed out (the max-duration bound fired);
`4` = max-messages cap fired; `1` = broker error, cancellation or usage
failure. The transcript is printed on every ending.

**Known limit:** consumer groups, offset commits, and durable subscriptions
are not executed. A `receive` operation whose Kafka binding declares a
`groupId` is refused with a validation error naming the unsupported field.
See the [AsyncAPI Adapter guide](asyncapi-adapter.md) for the full contract.

## API Interaction Commands

### `request`

Send HTTP requests with support for various methods, headers, and output formats.

```bash
openapi-cli request <method> <url> [flags]
```

**Options**:
- `--auth <name>` - Attach a stored credential by name (see `auth add`; bearer → `Authorization: Bearer <secret>`, api-key → `X-API-Key: <secret>`; explicit `-H` with the same header overrides)
- `-b, --body <string>` - Request body for POST/PUT requests
- `-H, --header <strings>` - Add HTTP header (format: `'Key: Value'`; repeatable)
- `-o, --output <format>` - Output format (`json`, `yaml`, `table`; default: `table`)
- `-p, --param <strings>` - Add query parameter (format: `'key=value'`; repeatable)
- `--timeout <duration>` - Request timeout (default: `30s`)
- `-v, --verbose` - Verbose output
- `--wasm-plugin <path>` - Path to WASM plugin for response transformation

**Examples**:
```bash
openapi-cli request GET https://petstore.swagger.io/v2/pet/1
openapi-cli request POST https://api.example.com/pet --body '{"name":"Fluffy"}'
openapi-cli request GET https://api.example.com/pet/findByStatus --param status=available
openapi-cli request GET https://api.example.com/pet/1 --output json
openapi-cli request GET https://api.example.com/tasks --auth myapi
```

### Typed and generated commands (`--body`/`-b`)

Generated commands (created by `generate`) support a raw JSON body flag on
operations that take a JSON request body (POST/PUT/PATCH methods). The flag
is added only when the operation has a JSON request body; if the spec itself
declares a property or parameter named `body`, that spec-declared flag wins
and the raw flag is not added.

The value is a raw JSON string (quote it in your shell). It is validated as
JSON and sent verbatim as the request body with `Content-Type:
application/json` — it is neither wrapped nor merged with other flags. When
`--body` is set it overrides the individual per-property body flags and
satisfies all required body properties in one shot (you do not need to pass
each required property flag). The same flag and semantics apply to commands
reloaded from the persisted command store. File input (e.g. `@file`) is not
supported — only inline JSON.

**Examples**:
```bash
openapi-cli myapi pet create --body '{"name":"Fluffy"}'
openapi-cli myapi pet update 42 --body '{"name":"Fluffy","status":"sold"}'
```

The command path is `<app-name> <resource> <operation>`; the app name comes
from the spec used with `generate`. Run `openapi-cli <app-name> <resource>
<operation> --help` to see the flags of a generated command, including
`--body` when the operation accepts a JSON body.

## DSL Commands

### `dsl run`

Execute a `.star` Starlark script with built-in HTTP functions:
`http_get(url)`, `http_post(url, body)`, `http_put(url, body)`, `http_delete(url)`.

```bash
openapi-cli dsl run <file.star> [flags]
```

**Examples**:
```bash
openapi-cli dsl run demo/scripts/workflow.star
```

## Daemon Commands

The daemon is a **separate binary** (`openapi-daemon`, built from `cmd/daemon`
to `bin/openapi-daemon`). `openapi-cli daemon` is a thin wrapper that locates
and launches that binary; it holds no daemon logic itself and exposes only
three subcommands. The two surfaces differ in subcommands and in the name of
the socket flag (`--socket` on the wrapper, `--socket-path` on the binary).

Operational detail — the socket route table, health endpoints, and the auth
exemption — lives in [Daemon Operations](daemon-operations.md).

### Single-daemon guard

Both entry points take the **same** guard before they bind the socket, so a
second start is refused instead of silently replacing the listener of the daemon
that is already running:

- **One OS-level lock.** The guard is an exclusive `flock` (Unix) / exclusive
  open (Windows) on `<socket>.lock`, taken *before* the socket is bound and held
  for the daemon's whole lifetime. The winner writes its PID into the lock file;
  a loser never reaches the bind. It is an atomic lock, not a check-then-bind
  window, and it never kills anything by guessing.
- **One derivation, both surfaces.** `openapi-daemon start`, `openapi-daemon
  proxy` and `openapi-cli daemon start` compute the lock path from the socket
  path the same way, so either surface refuses the duplicate. The wrapper probes
  the lock first because the daemon it spawns has its stderr discarded — the
  refusal has to be printed by the process the operator is actually running.
- **Refusal.** Exit code 1 and `Error: daemon already running (PID <pid>)` on
  stderr, naming the live holder. The running daemon's PID file is not rewritten
  (content and mtime unchanged) and its socket is untouched. `--foreground` is
  refused the same way; before the guard it unlinked the live socket and blocked
  forever on the stolen path.
- **Stale sockets only.** A socket file that answers a connect belongs to a live
  process and is never removed; only a file with no listener behind it is
  unlinked before bind.
- **Reaping.** `stop` and `restart` resolve the daemon from the lock first and
  the PID file second, send SIGTERM to that recorded PID only, wait for it to
  exit, then remove the PID file and the socket. With nothing recorded alive and
  no listener on the socket, `stop` cleans up and reports `Daemon is not
  running`. A socket that still answers while no daemon is recorded fails closed
  rather than unlinking a live listener.
- **Status.** `status` reports `Running: true` with the live PID and its start
  time, or `Running: false` with no PID line and no zero-time placeholder. It
  never reports the PID of the CLI process itself, which is what the removed
  in-process `Controller` fallback used to do.

### `daemon` (openapi-cli wrapper)

Manage the daemon process for background API proxying and persistent
connections.

```bash
openapi-cli daemon [command]
```

**Subcommands**:

| Command | Description |
|---------|-------------|
| `start` | Start the daemon (`--socket <path>`, `--backend-url <url>`) |
| `status` | Show daemon status (`--socket <path>`) |
| `stop` | Stop the daemon and clean up resources (`--socket <path>`) |

There is no `restart`, `reload`, or `proxy` subcommand on the wrapper — use the
`openapi-daemon` binary for those. The socket flag is `--socket`; passing
`--socket-path` here fails with the command's usage text (exit code 1).

Default socket: `/tmp/openapi-cli.sock`; the PID file is `<socket>.pid`.

`start` locates the daemon binary next to the CLI executable (or under
`./bin`), falling back to `go build -o bin/openapi-daemon ./cmd/daemon` in a
source checkout. With `--backend-url` it runs `openapi-daemon proxy
--backend-url <url> --socket-path <socket>`, i.e. a pure forward proxy — the
socket then serves **no** `/health` routes. Without `--backend-url` the daemon
serves only its own status/health routes. A second start is refused by the
[shared guard](#single-daemon-guard): exit code 1 and
`Error: daemon already running (PID <pid>)` on stderr, with the running
daemon's PID file and socket left untouched.

**Examples** (each group is a start → status → stop cycle):
```bash
# Default socket
openapi-cli daemon start
openapi-cli daemon status
openapi-cli daemon stop

# Custom socket
openapi-cli daemon start --socket /tmp/my-daemon.sock
openapi-cli daemon status --socket /tmp/my-daemon.sock
openapi-cli daemon stop --socket /tmp/my-daemon.sock

# Proxy mode: the wrapper launches `openapi-daemon proxy` (a pure forward
# proxy — no daemon /health routes on this socket)
openapi-cli daemon start --backend-url http://127.0.0.1:8080 --socket /tmp/my-daemon.sock
openapi-cli daemon stop --socket /tmp/my-daemon.sock
```

### `openapi-daemon` (standalone binary)

The daemon's own command surface. It is not a subcommand of `openapi-cli`.

```bash
openapi-daemon [start|stop|status|restart|reload|proxy] [flags]
```

**Subcommands**:

| Command | Description |
|---------|-------------|
| `start` | Start the daemon process (daemonizes; `--foreground` stays attached) |
| `stop` | Stop the daemon process |
| `status` | Show daemon status |
| `restart` | Restart the daemon process |
| `reload` | Reload the daemon process |
| `proxy` | Start as an HTTP proxy on the Unix socket (requires `--backend-url`) |

`restart` and `reload` both run stop-then-start; with nothing running they
report `Daemon is not running; starting fresh` and start one. `proxy` without
`--backend-url` fails with `handler is required; use --backend-url to specify
the backend URL` (exit code 1).

Two ways to get a reverse proxy on the socket:

- `start --backend-url <url>` daemonizes like a plain `start` and keeps the
  daemon's own `/health`, `/health/live` and `/health/ready` routes in front of
  the backend.
- `proxy --backend-url <url>` is the **foreground** variant: it does not
  daemonize (it stays attached and returns only on SIGTERM), and it forwards
  **every** socket path to the backend, `/health` included.

`start` daemonizes and returns to the shell; `--foreground` (or
`MUSTER_DAEMON_CHILD=1`) keeps it attached. A second `start` — foreground or
daemonized, plain or `--backend-url` — is refused by the
[shared guard](#single-daemon-guard) with `Error: daemon already running
(PID <pid>)` and exit code 1: the earlier daemon keeps the socket and its PID
file. `proxy` mode takes the same guard, so it cannot steal a live daemon's
socket either.

**Flags** (as listed by `openapi-daemon --help`; this binary uses the standard
Go `flag` package, so one or two leading dashes both work and flags may appear
before or after the subcommand):

| Flag | Description | Default |
|------|-------------|---------|
| `-backend-url <url>` | Backend URL for proxy mode | - |
| `-socket-path <path>` | Path for the Unix domain socket | `/tmp/openapi-cli.sock` |
| `-pid-file <path>` | Path for the PID file | `<socket-path>.pid` |
| `-foreground` | Run `start` in the foreground instead of daemonizing | daemonize |
| `-backend-auth-type <type>` | Credential type injected upstream: `bearer` or `api-key` | `bearer` |
| `-backend-token-file <path>` | File holding the upstream credential injected on every proxied request (env `MUSTER_BACKEND_TOKEN_FILE`) | - |
| `-client-token-file <path>` | File holding the token socket clients must present; required when `-backend-token-file` is set (env `MUSTER_DAEMON_CLIENT_TOKEN_FILE`) | - |
| `-wasm-plugin <path>` | Path to a WASM plugin for response transformation | - |
| `-version` | Print version information and exit | - |

`-backend-token-file` requires `-client-token-file`: a daemon that injects an
upstream credential refuses to start without gating its own socket. Each
credential file must hold exactly one non-empty line.

Running `openapi-daemon` with no subcommand — or with an unrecognized one —
prints the banner and the subcommand list and exits 0. That banner's
`default: /tmp/muster-daemon.sock` line is stale; the real default is the
`/tmp/openapi-cli.sock` shown in the flag list of `openapi-daemon --help`.
`openapi-daemon <subcommand> --help` prints the same global usage and flags.

**Examples**:
```bash
openapi-daemon --help
openapi-daemon -version
openapi-daemon start
openapi-daemon start --socket-path /tmp/openapi-cli.sock
openapi-daemon start --backend-url http://127.0.0.1:8080
openapi-daemon status
openapi-daemon restart
openapi-daemon stop
```

## Configuration Commands

### `config`

View and modify OpenAPI CLI configuration.

```bash
openapi-cli config [command]
```

**Subcommands**:

| Command | Description |
|---------|-------------|
| `profile` | Manage configuration profiles (`create`, `list`, `show`, `switch`, `delete`) |
| `show` | Show current configuration |

**Examples**:
```bash
openapi-cli config show
openapi-cli config profile list
openapi-cli config profile switch production
```

## Authentication Commands

### `auth`

Manage authentication credentials stored in the system keychain.
Credentials are keyed by name and stored with a type (`api-key`, `bearer`, `basic`).
Secrets live in the OS keychain; metadata is kept in config.

```bash
openapi-cli auth [command]
```

**Subcommands**:

| Command | Description |
|---------|-------------|
| `add` | Store a credential (`--name <name> --type <type> --value <value>`) |
| `list` | List stored credentials |
| `remove` | Remove a credential (`<name>`) |
| `mtls` | Manage mutual TLS credentials (`generate`, `configure`, `info`) |

Stored credentials are attached to requests with `--auth <name>` (on the
`request` command and on generated typed commands). `bearer` credentials
attach as `Authorization: Bearer <secret>`, `api-key` credentials as
`X-API-Key: <secret>`. The secret itself is never printed — verbose output
renders it masked (`Authorization: Bearer ***`).

**Examples**:
```bash
openapi-cli auth add --name myapi --type api-key --value sk-abc123
openapi-cli auth list
openapi-cli auth remove myapi
openapi-cli auth mtls generate
openapi-cli request GET https://api.example.com/tasks --auth myapi
```

## Audit Commands

### `audit`

View audit log events recorded by the CLI, daemon, and MCP server.
Events are persisted as JSON lines in the audit log file.

```bash
openapi-cli audit [command]
```

**Subcommands**:

| Command | Description |
|---------|-------------|
| `log` | Show recent audit events (`--filter <text>`, `--limit <n>`) |
| `info` | Show audit configuration and statistics (including the enforced `Retention:`) |
| `prune` | Enforce retention: rotate rows older than the window (`--days <n>`, `--dry-run`) |
| `show` | Show recent audit events (`--limit <n>`) |
| `status` | Show audit logging status |
| `verify` | Verify the audit log hash-chain integrity (`--sink <path>` checks a specific log file) |

**Chain verification**: `audit verify` walks the sink and recomputes every
record's hash link. A failure means the log was altered after it was written: a
modified record (hash mismatch), a removed, inserted or reordered record (chain
break), or a partial line (not a JSON audit record). `--sink` checks a specific
file and defaults to the configured audit log path (`MUSTER_AUDIT_LOG`, else the
default sink under the config directory); a sink that does not exist yet
verifies trivially as `0 records, chain intact`.

**Retention**: the default window is 365 days (`RetentionDays`), the value
`audit info` reports. Expired rows are rotated into
`<audit log>.archive-<unixnano>.jsonl` and the active log is rewritten with a
valid hash chain; retention is enforced on `audit prune` and whenever a writer
opens the sink. `audit log --limit N` reads only the newest `N` rows off the end
of the file, so its cost does not grow with the size of the log.

**Examples**:
```bash
openapi-cli audit log --limit 20
openapi-cli audit log --filter "error"
openapi-cli audit prune --dry-run
openapi-cli audit prune
openapi-cli audit status
openapi-cli audit verify
openapi-cli audit verify --sink /var/log/muster/audit.jsonl
```

## Tenant Commands

### `tenant`

Manage the tenant context recorded for this CLI installation.

A tenant is a local label. The selection and its metadata (display name,
tier, timestamp) are stored in `tenants.json` under the config directory, and
that file is the single source of truth every tenant reader resolves from:
`show`, `current` and `list` always agree, in the same process or in the next
one. The config file's `default_profile` is only a fallback for installs that
never ran `tenant set`.

Tenants do not gate or partition anything today: no quotas are enforced per
tenant, audit records are not partitioned per tenant (a tenant mutation emits
one audit event that names it), and the request pipeline reads the config
file, not the tenant store. A tenant whose id matches a config profile is
displayed with that profile's tier.

```bash
openapi-cli tenant [command]
```

**Subcommands**:

| Command | Description |
|---------|-------------|
| `add` | Register a tenant without activating it (`<tenant-id>`, `--name`, `--tier`) |
| `current` | Show the active tenant with name, tier, and timestamp |
| `list` | List known tenants (the active one is marked `*`) |
| `set` | Set the active tenant (`<tenant-id>`) |
| `show` | Print the active tenant id (same resolution as `current`) |
| `switch` | Switch current tenant (`<tenant-id>`) |

**Examples**:
```bash
openapi-cli tenant add production --name "Production" --tier pro
openapi-cli tenant list
openapi-cli tenant set production
openapi-cli tenant current
```

## Webhook Commands

### `webhook`

Manage webhook subscriptions for API events. Subscriptions are stored in the
local config directory as inventory-only metadata; Muster does not deliver
event notifications for these subscriptions.

```bash
openapi-cli webhook [command]
```

**Subcommands**:

| Command | Description |
|---------|-------------|
| `create` | Create a webhook subscription (`--name <n> --url <u> --events <list>`) |
| `delete` | Remove a webhook subscription (`<id>`) |
| `list` | List webhook subscriptions |
| `subscribe` | Subscribe to an API event (`<url> <event-type>`) |
| `test` | Test connectivity to a webhook URL (`<id>`) |

**Examples**:
```bash
openapi-cli webhook create --name "my-hook" --url https://example.com/cb --events "api.request,api.error"
openapi-cli webhook list
openapi-cli webhook test wh_abc123
```

## WASM Module Commands

### `modules`

Manage and execute WebAssembly modules. Modules run in the wazero sandbox
(pure Go, no CGO) with resource limits enforced by the execution sandbox.

```bash
openapi-cli modules [command]
```

**Subcommands**:

| Command | Description |
|---------|-------------|
| `run` | Load and execute a WASM module (`<file.wasm> [args...] --fn <name>`) |

**Examples**:
```bash
openapi-cli modules run add.wasm 5 10 --fn add
```

## Utility Commands

### `version`

Print detailed version information about the OpenAPI CLI.

```bash
openapi-cli version [flags]
```

**Options**:
- `--output` - Output in JSON format

**Examples**:
```bash
openapi-cli version
openapi-cli version --output
```

### `completion`

Generate shell completion scripts for bash, zsh, fish, or PowerShell.

```bash
openapi-cli completion [bash|zsh|fish|powershell]
```

**Examples**:
```bash
openapi-cli completion bash > /etc/bash_completion.d/openapi-cli
openapi-cli completion zsh > "${fpath[1]}/_openapi-cli"
openapi-cli completion fish > ~/.config/fish/completions/openapi-cli.fish
```

Generated commands complete too: persisted commands are loaded from the
command store and registered as regular subcommands on every invocation, so
their names are offered by tab completion alongside the built-in commands in
all four shells — bash bakes a `commands+=(...)` entry and a dedicated
completion function for each persisted command into the script, while the
zsh/fish/powershell scripts resolve names at runtime through the CLI's
`__complete` command. After generating from a petstore spec, `list-pets`,
`create-pet`, `get-pet-by-id` and `delete-pet-by-id` all complete.

### `help`

Show help for any command.

```bash
openapi-cli help [command]
```

## MCP Server

The MCP server is a separate binary (`openapi-mcp`, built from `cmd/mcp-server`
to `bin/openapi-mcp`), not a subcommand of `openapi-cli` — there is no
`openapi-cli mcp-server` command. Build it with `make build` and run it
directly:

```bash
./bin/openapi-mcp --help
```

It parses its own flags with the standard Go `flag` package: `-spec`,
`-base-url`, `-auth-type`, `-auth-token-file`, `-openrpc-doc`, `-wasm-plugin`,
`-audit`, `-log-level`, `-log-output`, and `-version`. `openapi-mcp --help`
lists each one with its description and default.

## Output Formats

The `request` command and every generated command (e.g. `get-pet` after
generating from a spec) accept `-o, --output`:

| Format | Behavior |
|--------|----------|
| `table` (default) | Human-readable table: arrays become rows with key headers; single objects become key/value rows |
| `json` | Pretty-printed JSON (2-space indent) |
| `yaml` | YAML rendering |

```bash
openapi-cli request GET https://petstore3.swagger.io/api/v3/pet/findByStatus?status=available -o json
openapi-cli get-pet 83165 -o yaml
```

Generated commands additionally accept `--raw` (`-r`) to dump the response
body verbatim, bypassing formatting. The generated command flags `--output`/`-o`,
`--raw`/`-r`, and `--body`/`-b` are reserved for Muster controls. If a spec
parameter or body property uses one of those names, the API field is renamed
with a deterministic numeric suffix (`output-2`, `raw-2`, `body-2`, then `-3`,
and so on); generated help shows the renamed flag.

```bash
openapi-cli get-pet 83165 --raw
```

Notes:

- Formatting applies to successful JSON responses. A non-JSON or empty body is
  printed as-is regardless of `--output`.
- On HTTP errors the response body is still printed, followed by an
  `HTTP error: <status>` message (exit code 1, see Exit Codes below).
- `--output`/`--raw` are provided by the command generator; commands reloaded
  from the persisted store currently print the raw body, do not apply
  `--output` formatting, and forward `--raw` as a `?raw=true` query parameter
  (loader gaps, tracked on the project board).

## Exit Codes

The CLI emits only the four codes below. Every command exits 0 on success and
1 on any error — usage, unknown command or verb, request failure, broker error,
cancellation. The two non-zero truncation codes belong to one command,
`protocol asyncapi consume`.

| Code | Meaning | Producer |
|------|---------|----------|
| 0 | Success | every command that completes |
| 1 | Generic error — usage, unknown command, request or broker failure, cancellation | every failure path (`cmd/openapi-cli/main.go`: an error without a distinctive `ExitCode()` exits 1), e.g. `openapi-cli request` with no arguments, or a request whose host refuses the connection |
| 3 | Timed out — the `--timeout` max-duration bound fired | `openapi-cli protocol asyncapi consume` |
| 4 | Max-messages cap — `--max-messages` reached before the stream drained | `openapi-cli protocol asyncapi consume` |

Codes 3 and 4 are owned by `protocol asyncapi consume`; its `--help` text
documents the same ladder ("0 = drained ... 3 = timed out ... 4 = max-messages
cap"), so the two surfaces agree. No other code is emitted: a usage error, an
auth failure, a timeout and an interrupted run all exit 1.

## Config File Locations

The loader reads exactly these files, in ascending priority (later wins); the
paths and priorities come from `pkg/config/types.go`:

| Priority | Source |
|---|---|
| 1 | `/etc/muster/config.yaml` (system) |
| 2 | `~/.config/muster/config.yaml` (user; `config profile` persists here) |
| 3 | `./.muster.yaml` (project) |
| 4 | the path in `$MUSTER_CONFIG` (extra file) |
| 5 | `~/.muster/config.yaml` (legacy user location) |

`openapi-cli config show` prints the resolved `Config Dir`, `Cache Dir` and
`Data Dir`. A project file at any other name is not read at all.

## Common Workflows

### Discover and generate from a spec
```bash
openapi-cli discover https://petstore3.swagger.io/api/v3/openapi.json
openapi-cli generate https://petstore3.swagger.io/api/v3/openapi.json
```

### Quick API test
```bash
openapi-cli request GET https://petstore.swagger.io/v2/pet/1
```

### Run as daemon

The daemon serves HTTP over a Unix socket. `make build` puts all three binaries
in `bin/`.

```bash
# Plain mode: the socket answers the daemon's own root/health routes and
# returns the canned root JSON for every other path.
openapi-daemon start --socket-path /tmp/openapi-cli.sock
curl --unix-socket /tmp/openapi-cli.sock http://localhost/health
openapi-daemon stop

# Proxy mode: `start --backend-url` daemonizes a reverse proxy and keeps the
# daemon's own /health routes in front of it.
openapi-daemon start --backend-url http://127.0.0.1:8080 --socket-path /tmp/openapi-cli.sock
curl --unix-socket /tmp/openapi-cli.sock http://localhost/pet/1
openapi-daemon stop

# `proxy` is the foreground variant — it does not return until it is signalled,
# so run it in its own terminal (or with `&`). It forwards every path to the
# backend, /health included.
openapi-daemon proxy --backend-url http://127.0.0.1:8080

# The same start/status/stop cycle through the CLI wrapper (--socket).
openapi-cli daemon start --socket /tmp/openapi-cli.sock
openapi-cli daemon status --socket /tmp/openapi-cli.sock
openapi-cli daemon stop --socket /tmp/openapi-cli.sock
```

### With environment variables
```bash
export API_KEY=secret
openapi-cli request GET https://api.example.com/pet/1 -H "X-API-Key: $API_KEY"
```

## Quick Config Examples

### Minimal config
```yaml
openapi-cli:
  spec:
    path: openapi.yaml
```

### With auth
```yaml
openapi-cli:
  spec:
    base_url: https://api.example.com/v1
  auth:
    type: apikey
    apikey:
      value: ${API_KEY}
```

### Full config
```yaml
openapi-cli:
  spec:
    path: ./api/openapi.yaml
    base_url: https://api.example.com/v1
  http:
    timeout: 30s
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
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| Command not found | `export PATH=$HOME/.local/bin:$PATH` |
| Permission denied | `chmod +x /usr/local/bin/openapi-cli` |
| Unknown command | Run `openapi-cli --help` for the real command list |
| 401 errors | `openapi-cli auth add --name myapi --type api-key --value <key>`, then add `--auth myapi` to the request |
| Timeout | `openapi-cli request ... --timeout 60s` |
| Debug info | Check `openapi-cli audit log` for recent events |

## Links

- [Full Documentation](../guides/) - All guides
- [Installation](../guides/installation.md) - Install guide
- [CLI Completion Record](cli-completion-record.md) - Opt-in `muster_cli_*` Prometheus textfile for `openapi-cli` invocations (env vars, paths, permissions)
- [Quickstart](../guides/quickstart.md) - Get started
- [Configuration](../guides/configuration.md) - Config options
- [API Reference](../api/) - API docs
