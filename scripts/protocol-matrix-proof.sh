#!/usr/bin/env bash
# PROTO-024 — matrix-row-to-artifact proof runner.
#
# Runs ONE existing, network-free `go test` proof command per landed
# specs/PROTOCOLS.md roadmap row (the §2 matrix rows the board row PROTO-024
# marks landed). The per-row commands are the same strings cited in
# .coding-hermes/evidence/PROTO-024-matrix-table.md; this script exists so the
# whole landed matrix is provable at HEAD with a single command:
#
#     scripts/protocol-matrix-proof.sh
#
# Gate-arm precondition (board PROTO-024): `git grep -c landed
# specs/PROTOCOLS.md` > 0. Non-landed rows (AMQP/MQTT/NATS/WebSocket
# transports, GraphQL subscriptions until PROTO-022 closes, all DEFER rows,
# the WebDAV profile) are named gates in the table, NOT commands here.
set -u
cd "$(dirname "$0")/.."

fail=0
row() {
  id="$1"; shift
  desc="$1"; shift
  echo "== $id $desc"
  printf '$ %s\n' "$*"
  if "$@"; then
    echo "-- $id PASS"
  else
    echo "-- $id FAIL"
    fail=1
  fi
  echo
}

row L-0 "OpenAPI 3.x adapter (order 0, already done)" \
  go test -short ./pkg/openapi/
row L-1 "gRPC unary (PROTO-002)" \
  go test -short -run 'UnaryRoundTrip|ErrorMapping|TestDiscover_(ProtoSource|Reflection)' ./pkg/protocol/grpc/
row L-2 "gRPC streaming, all 4 kinds (PROTO-003)" \
  go test -short -run 'ServerStream|ClientStream|Bidi|StreamTranscript' ./pkg/protocol/grpc/
row L-3 "JSON-RPC 2.0 / OpenRPC (PROTO-004)" \
  go test -short ./pkg/protocol/jsonrpc/
row L-4 "GraphQL queries/mutations (PROTO-005)" \
  go test -short -run 'TestDiscover_LiveIntrospection_OverLoopback|TestDiscover_SDLOverHTTP|TestIngest_SDL_ProducesTypedOperations|TestIngest_IntrospectionJSON_ProducesTypedOperations|TestExecute_QueryRoundTrip_OverLoopback|TestExecute_MutationWithInputObjectAndEnum|TestExecute_GraphQLErrorMapping' ./pkg/protocol/graphql/
row L-5 "AsyncAPI 3.x Kafka transport (PROTO-021)" \
  go test -short ./pkg/protocol/asyncapi/
row L-6 "SOAP 1.1/2.0 via WSDL (PROTO-008)" \
  go test -short ./pkg/protocol/soap/
row L-7 "Swagger/OpenAPI 2.0 conversion (PROTO-006)" \
  go test -short -run 'Swagger2' ./pkg/openapi/
row L-8 "HTTP/1.1 -> HTTP/2 transport selection (PROTO-014)" \
  go test -short -run 'TestProtocol_|TestDefaultTransport_ExplicitlyEnablesHTTP2|TestNegotiatedProtocol_HTTP2IsObservedFromTheResponse|TestHTTP2PathImportsTheStandardLibraryOnly' ./pkg/client/
row L-9 "HTTP/3 transport selection (PROTO-015)" \
  go test -short -run 'TestHTTP3_|TestHTTP2_TransportAgainstH3OnlyEndpointFails|TestProtocol_Policy3UsesHTTP3AndReportsAFallback' ./pkg/client/

if [ "$fail" -eq 0 ]; then
  echo "PROTO-024 matrix proof: ALL LANDED ROWS PASS"
else
  echo "PROTO-024 matrix proof: FAILURES PRESENT" >&2
fi
exit "$fail"
