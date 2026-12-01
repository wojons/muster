# PROTO-024 — Protocol matrix: row-to-artifact table

- Board row: **PROTO-024** (P2) on kanban card `t_430b330e`
- Wave: `muster-foreman-2026-12-01-18-27-09`; branch `wt/PROTO-024`, verified at HEAD `844ef91a78705d12af2a3784e9c13882a40232af`
- Delivery note (adaptation): the row requires this table to be appended to the kanban card; because the wave worker cannot write to the card, the finished table is committed here at `.coding-hermes/evidence/PROTO-024-matrix-table.md` for the foreman to append verbatim.

## Gate arm

- `git grep -c landed specs/PROTOCOLS.md` → **9** (required: > 0) ✔
- Every proof command in the finished table below exits **0** at the closing commit (see §3).

Single-command artifact for the whole landed matrix: `scripts/protocol-matrix-proof.sh` (committed in this row's worktree; runs every L-row command of §1, exit 0 only when all pass).

## 1. Landed rows — one runnable proof command each

Every command below is network-free (`-short`, in-process fixtures) and was run at this HEAD with exit 0 (log in §3).

| ID | specs/PROTOCOLS.md matrix row | Board row / PROTO | Runnable proof command (exit 0 at HEAD) | What it proves |
|----|-------------------------------|-------------------|------------------------------------------|----------------|
| L-0 | §2 row 1 — OpenAPI 3.x (order 0, "already done") | pre-PROTO-002 engine | `go test -short ./pkg/openapi/` | the current engine: OpenAPI 3.x ingest, parse and generate pipeline |
| L-1 | §2 row 2 — gRPC unary | PROTO-002 | `go test -short -run 'UnaryRoundTrip\|ErrorMapping\|TestDiscover_(ProtoSource\|Reflection)' ./pkg/protocol/grpc/` | `.proto`-source and reflection discovery; unary round-trip over `bufconn`; error mapping (`InvalidArgument`→`CodeBadRequest`, `DeadlineExceeded`→`CodeTimeout`) |
| L-2 | §2 row 3 — gRPC streaming (all 4 kinds) | PROTO-003 | `go test -short -run 'ServerStream\|ClientStream\|Bidi\|StreamTranscript' ./pkg/protocol/grpc/` | server-streaming, client-streaming and bidi over `bufconn` plus the §4.5 transcript envelope and the cap/duration truncation proofs (unary covered by L-1) |
| L-3 | §2 row 4 — JSON-RPC 2.0 + OpenRPC | PROTO-004 | `go test -short ./pkg/protocol/jsonrpc/` | OpenRPC discovery, loopback `httptest` invocation, JSON-RPC error-object → AppError mapping table, wire-bytes golden conformance |
| L-4 | §2 row 5 — GraphQL queries/mutations | PROTO-005 | `go test -short -run 'TestDiscover_LiveIntrospection_OverLoopback\|TestDiscover_SDLOverHTTP\|TestIngest_SDL_ProducesTypedOperations\|TestIngest_IntrospectionJSON_ProducesTypedOperations\|TestExecute_QueryRoundTrip_OverLoopback\|TestExecute_MutationWithInputObjectAndEnum\|TestExecute_GraphQLErrorMapping' ./pkg/protocol/graphql/` | introspection AND SDL ingestion both produce operations; query/mutation round-trips over a loopback `httptest` GraphQL server; `errors`-array mapping |
| L-5 | §2 row 7 — AsyncAPI 3.x (Kafka transport) | PROTO-021 | `go test -short ./pkg/protocol/asyncapi/` | AsyncAPI 3.x ingest (JSON/YAML, in-document refs), bounded publish with ack metadata, bounded-collect consume with distinct exit codes, in-process Kafka wire stub (`kafkatest`) and kafka-go reference-client conformance |
| L-6 | §2 row 8 — SOAP 1.1/2.0 via WSDL | PROTO-008 | `go test -short ./pkg/protocol/soap/` | WSDL 1.1 and SOAP 1.2 discovery, envelope bytes golden-compared against reference, SOAP Fault → AppError mapping, loopback `httptest` round-trip |
| L-7 | §2 row 10 — Swagger/OpenAPI 2.0 conversion | PROTO-006 | `go test -short -run 'Swagger2' ./pkg/openapi/` | the `openapi2conv` path including `TestParser_Parse_Swagger2ParityWithHandUpgraded3` (converted `demo/openapi-specs/petstore-v2.json` equals the hand-upgraded v3 document) |
| L-8 | §2 row 15 — HTTP/2 client transport (h2) | PROTO-014 | `go test -short -run 'TestProtocol_\|TestDefaultTransport_ExplicitlyEnablesHTTP2\|TestNegotiatedProtocol_HTTP2IsObservedFromTheResponse\|TestHTTP2PathImportsTheStandardLibraryOnly' ./pkg/client/` | h2 negotiated by the default client and read from the wire (never configuration); 1 MiB PUT arrives intact; h1.1-only peer served and reported `HTTP/1.1`; policy/mismatch and hand-built-transport anti-gaming cells |
| L-9 | §2 row 16 — HTTP/3 client transport (QUIC/h3) | PROTO-015 | `go test -short -run 'TestHTTP3_\|TestHTTP2_TransportAgainstH3OnlyEndpointFails\|TestProtocol_Policy3UsesHTTP3AndReportsAFallback' ./pkg/client/` | `HTTP/3.0` over the UDP loopback fixture, no cross-version fallback in either direction, the reported h2 fallback cell, TLS-cap and cleartext refusal cells |

## 2. Non-landed rows — named gates (no runnable proof command is claimed for these rows)

| Gate name | specs/PROTOCOLS.md row | Status today | Gate that arms it (definition — not a runnable command in this table) |
|-----------|------------------------|--------------|------------------------------------------------------------------------|
| `G-ASYNCAPI-AMQP` | §2 row 7, AMQP transport | not landed | §6 order 6 ("remaining transports follow one at a time"): AsyncAPI 3.x AMQP binding end-to-end — publish/consume over a loopback broker with §4.5(4) bounded collect, behind its own board row |
| `G-ASYNCAPI-MQTT` | §2 row 7, MQTT transport | not landed | same order-6 gate pattern, MQTT binding, one board row per transport |
| `G-ASYNCAPI-NATS` | §2 row 7, NATS transport | not landed | same order-6 gate pattern, NATS binding (spec §4.6 recommends the in-memory `nats-server` fixture) |
| `G-ASYNCAPI-WEBSOCKET` | §2 row 7, WebSocket transport | not landed | same order-6 gate pattern, WebSocket binding |
| `G-GRAPHQL-SUBSCRIPTIONS` | §2 row 6 — GraphQL subscriptions | implementation exists (`pkg/protocol/graphql/subscribe.go`, PROTO-022) but the board row has **not closed**; per the acceptance criteria this row is held as a gate *until PROTO-022 closes* | §6 order 5: bounded-collect subscription over the in-process `graphql-transport-ws` server, demo leg `demo/demos/22-graphql-subscriptions.sh`; the arming proof command is recorded in §4 note (b) and is NOT an artifact command of this table until PROTO-022 closes |
| `G-GRPCWEB-CONNECT` | §2 row 9 — gRPC-Web/Connect | DEFER | re-evaluation gate: revisit only if a Connect-only backend appears (per row 9's written reason) |
| `G-THRIFT` | §2 row 11 — Thrift | DEFER | re-evaluation gate: only if the gRPC adapter shows demand for a second binary IDL |
| `G-CAPNPROTO` | §2 row 12 — Cap'n Proto | DEFER | re-evaluation gate: only if a discovery-document convention comparable to gRPC reflection/OpenRPC emerges |
| `G-FLATBUFFERS` | §2 row 13 — FlatBuffers | DEFER | re-evaluation gate: only if FlatBuffers grows a discovery surface of its own |
| `G-TRPC` | §2 row 14 — tRPC | DEFER | re-evaluation gate: only if a machine-readable discovery-document convention emerges |
| `G-WEBDAV-PROFILE` | §2 row 17 — WebDAV application profile (ADOPT, order 11) | not landed | §6 order 11 gate: in-process `httptest` WebDAV fixture — a `PROPFIND`/`LOCK` body reaches the wire with non-zero length, `Depth` header sent, manifest-produced stable IDs; demo leg `demo/demos/21-webdav-surface.sh` |

## 3. Verification log — run at HEAD `844ef91a78705d12af2a3784e9c13882a40232af`

```
$ git grep -c landed specs/PROTOCOLS.md
specs/PROTOCOLS.md:9                     # > 0 ✔

$ go build ./...                         # exit 0
$ go vet ./...                           # exit 0

$ GOFLAGS="-count=1" scripts/protocol-matrix-proof.sh   # exit 0, fully uncached
ok  github.com/wojons/muster/pkg/openapi        0.154s   (L-0)
ok  github.com/wojons/muster/pkg/protocol/grpc  0.041s   (L-1)
ok  github.com/wojons/muster/pkg/protocol/grpc  0.441s   (L-2)
ok  github.com/wojons/muster/pkg/protocol/jsonrpc 0.929s (L-3)
ok  github.com/wojons/muster/pkg/protocol/graphql 0.021s (L-4)
ok  github.com/wojons/muster/pkg/protocol/asyncapi 10.361s (L-5)
ok  github.com/wojons/muster/pkg/protocol/soap  0.015s   (L-6)
ok  github.com/wojons/muster/pkg/openapi        0.140s   (L-7)
ok  github.com/wojons/muster/pkg/client         0.550s   (L-8)
ok  github.com/wojons/muster/pkg/client         2.732s   (L-9)
PROTO-024 matrix proof: ALL LANDED ROWS PASS
```

## 4. Notes

- (a) The demo legs named by the spec (`demo/demos/11-proto-schema.sh`, `19-http2-transport.sh`, `20-http3-transport.sh`, `21-soap-adapter.sh`, `22-graphql-subscriptions.sh`, `23-asyncapi-kafka.sh`) remain the end-to-end CLI-level evidence for the corresponding rows; this table cites the `go test` gates because they are the network-free, always-runnable proof surface required here ("runnable at HEAD" with exit 0).
- (b) Informational, not a landed-row artifact: `go test -short -run 'TestSubscribe' ./pkg/protocol/graphql/` currently passes (the PROTO-022 implementation is in-tree) and stays pinned as the arming proof for `G-GRAPHQL-SUBSCRIPTIONS` — it is converted from gate to artifact command only when PROTO-022 closes.
- (c) Fence: this row modified only `scripts/protocol-matrix-proof.sh` and `.coding-hermes/evidence/PROTO-024-matrix-table.md`. No spec text changes were needed: every matrix row cites `specs/PROTOCOLS.md` §2/§6 as it stands at this HEAD.
