#!/bin/bash
# Demo 23: AsyncAPI 3.x Kafka adapter (PROTO-021) — ingest, publish, bounded consume.
#
# Gate this script serves: PROTO-007 §8 demo-queue requirement (board row
# PROTO-023): a real-binary demo leg for the Kafka transport, appended to the
# demo/ queue (next free ordinal, run-all picks it up without renumbering).
#
# Fixture ownership: FULLY network-free. The broker is the test-only in-process
# Kafka wire-protocol stub (pkg/protocol/asyncapi/kafkatest) served through
# demo/services/kafka-broker-harness (a Go test wrapper, because
# kafkatest.Start needs a *testing.T), compiled via `go test`. Loopback
# listener only — no containers, no external broker, no external network. The
# REAL bin/openapi-cli drives every step; the binary itself never links the
# stub (the kafkatest closure guard keeps it that way).
set -euo pipefail
cd "$(dirname "$0")/../.."
GREEN='\033[0;32m'; RED='\033[0;31m'; NC='\033[0m'
pass() { echo -e "${GREEN}✓ PASS${NC}: $1"; }
fail() {
  echo -e "${RED}✗ FAIL${NC}: $1"
  # run-all.sh suppresses each leg's output, so a hosted-CI red would otherwise
  # carry no reason at all. Surface it on the step summary when one exists.
  if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    { echo "### demo 23 asyncapi-kafka FAILED"; echo '```'; echo "$1"; echo '```'; } >>"$GITHUB_STEP_SUMMARY" 2>/dev/null || true
  fi
  exit 1
}

echo "═══════════════════════════════════════════"
echo " Demo 23: AsyncAPI Kafka transport (PROTO-021)"
echo "═══════════════════════════════════════════"

BIN=./bin/openapi-cli
[ -x "$BIN" ] || fail "$BIN not found — run 'go build -o bin/openapi-cli ./cmd/openapi-cli' first"

# Knobs (sane defaults; overridable per host).
TOPIC="${DEMO_KAFKA_TOPIC:-users-signedup}"
CONSUME_TIMEOUT="${DEMO_KAFKA_CONSUME_TIMEOUT:-15s}"
MAX_LIFE="${DEMO_KAFKA_HARNESS_MAX_LIFE:-120s}"

WORK=$(mktemp -d)
ADDR_FILE="$WORK/broker.addr"
STOP_FILE="$WORK/broker.stop"
HARNESS_LOG="$WORK/harness.log"
HARNESS_PID=""
cleanup() {
  # Graceful first: the stop file lets the harness exit 0 through its own
  # cleanup; kill is the fallback if it is stuck past its poll interval.
  touch "$STOP_FILE" 2>/dev/null || true
  if [ -n "$HARNESS_PID" ]; then
    for _ in $(seq 1 20); do
      kill -0 "$HARNESS_PID" 2>/dev/null || break
      sleep 0.1
    done
    kill "$HARNESS_PID" 2>/dev/null || true
  fi
  rm -rf "$WORK"
}
trap cleanup EXIT

# ── AsyncAPI 3.x fixture (loopback broker address injected below) ────────────
# Same document shape the PROTO-021 unit tests use: one kafka server, one
# channel; the send operation's message requires userId (publish must supply
# it), while the receive operation references a message with no required
# fields — a receive's only declared inputs are channel parameters, and this
# channel's address is static (users-signedup), so consume takes no args.
cat > "$WORK/asyncapi-kafka-demo.json" <<'EOF'
{
  "asyncapi": "3.0.0",
  "info": {"title": "Muster Demo Signups", "version": "1.0.0"},
  "servers": {"demo": {"host": "KAFKA_ADDR_PLACEHOLDER", "pathname": "", "protocol": "kafka"}},
  "channels": {
    "signup": {"address": "users-signedup", "messages": {
      "UserSignedUp": {"payload": {"type": "object", "properties": {"userId": {"type": "string"}}, "required": ["userId"]}},
      "UserSignedUpSeen": {"payload": {"type": "object", "properties": {"userId": {"type": "string"}}}}
    }}
  },
  "operations": {
    "announceSignup": {"action": "send", "channel": {"$ref": "#/channels/signup"}, "messages": [{"$ref": "#/channels/signup/messages/UserSignedUp"}], "operationId": "sendUserSignedUp_v1"},
    "watchSignups": {"action": "receive", "channel": {"$ref": "#/channels/signup"}, "messages": [{"$ref": "#/channels/signup/messages/UserSignedUpSeen"}]}
  }
}
EOF
FIXTURE="$WORK/asyncapi-kafka-demo.json"

# ── Broker harness: the test-only stub, served for the REAL binary ───────────
echo "── Step 0: start the loopback Kafka broker (kafkatest stub via go test)"
DEMO_KAFKA_HARNESS=1 \
DEMO_KAFKA_HARNESS_ADDR_FILE="$ADDR_FILE" \
DEMO_KAFKA_HARNESS_TOPIC="$TOPIC" \
DEMO_KAFKA_HARNESS_STOP_FILE="$STOP_FILE" \
DEMO_KAFKA_HARNESS_MAX_LIFE="$MAX_LIFE" \
  go test ./demo/services/kafka-broker-harness -run TestServeKafkaStubBroker -count=1 -v \
  >"$HARNESS_LOG" 2>&1 &
HARNESS_PID=$!

BROKER_ADDR=""
for _ in $(seq 1 200); do
  if [ -s "$ADDR_FILE" ]; then
    BROKER_ADDR=$(cat "$ADDR_FILE")
    [ -n "$BROKER_ADDR" ] && break
  fi
  if ! kill -0 "$HARNESS_PID" 2>/dev/null; then
    fail "Kafka harness exited before readiness marker: $(cat "$HARNESS_LOG")"
  fi
  sleep 0.25
done
[ -n "$BROKER_ADDR" ] || fail "Kafka harness did not emit its address within the wait window: $(cat "$HARNESS_LOG")"
kill -0 "$HARNESS_PID" 2>/dev/null || fail "Kafka harness exited after readiness marker: $(cat "$HARNESS_LOG")"
case "$BROKER_ADDR" in
  127.0.0.1:*) ;; # loopback only — the demo must never dial a foreign host
  *) fail "Kafka harness bound a non-loopback address: $BROKER_ADDR" ;;
esac
sed -i "s|KAFKA_ADDR_PLACEHOLDER|$BROKER_ADDR|" "$FIXTURE"
pass "Kafka broker harness ready at $BROKER_ADDR (loopback, topic \"$TOPIC\", max life $MAX_LIFE)"

# ── 1. Ingest: discover the document's operations ────────────────────────────
echo "── Step 1: ingest the AsyncAPI 3.x fixture (protocol asyncapi list)"
LIST_OUT=$("$BIN" protocol asyncapi list --doc "$FIXTURE") || fail "ingest errored: $LIST_OUT"
echo "$LIST_OUT" | grep -q '"id": "sendUserSignedUp_v1"' || fail "send operation not discovered: $LIST_OUT"
echo "$LIST_OUT" | grep -q '"id": "receive-signup-UserSignedUpSeen"' || fail "receive operation not discovered: $LIST_OUT"
echo "$LIST_OUT" | grep -q '"kind": "event-source"' || fail "receive operation must render as event-source: $LIST_OUT"
pass "ingest → sendUserSignedUp_v1 + receive-signup-UserSignedUpSeen (event-source) over users-signedup"

# ── 2. Publish: two messages through the REAL binary ─────────────────────────
echo "── Step 2: publish (protocol asyncapi publish)"
for user in u-alice u-bob; do
  PUB_OUT=$("$BIN" protocol asyncapi publish --doc "$FIXTURE" --operation sendUserSignedUp_v1 \
    --args "{\"userId\":\"$user\",\"_key\":\"$user\"}") || fail "publish $user errored: $PUB_OUT"
  echo "$PUB_OUT" | grep -q '"topic": "users-signedup"' || fail "publish ack missing topic: $PUB_OUT"
  echo "$PUB_OUT" | grep -q '"ack": "leader"' || fail "publish ack missing leader ack: $PUB_OUT"
done
pass "publish ×2 → leader-acked on users-signedup (u-alice, u-bob)"

# ── 3. Bounded consume: drains the two records, exit 0, NDJSON ───────────────
# Both bounds are explicit: --max-messages (count cap) and --timeout (wall
# clock). The topic has exactly 2 records, so the drain path completes first.
echo "── Step 3: bounded consume — drain (protocol asyncapi consume)"
set +e
DRAIN_OUT=$("$BIN" protocol asyncapi consume --doc "$FIXTURE" --operation receive-signup-UserSignedUpSeen \
  --max-messages 10 --timeout "$CONSUME_TIMEOUT" --args '{}' 2>&1)
DRAIN_RC=$?
set -e
[ "$DRAIN_RC" -eq 0 ] || fail "drained consume must exit 0, got $DRAIN_RC: $DRAIN_OUT"
LINES=$(echo "$DRAIN_OUT" | grep -c .)
[ "$LINES" -eq 3 ] || fail "expected 3 NDJSON lines (2 items + envelope), got $LINES: $DRAIN_OUT"
echo "$DRAIN_OUT" | grep -q '"payload":{"userId":"u-alice"}' || fail "item 1 payload wrong: $DRAIN_OUT"
echo "$DRAIN_OUT" | grep -q '"payload":{"userId":"u-bob"}' || fail "item 2 payload wrong: $DRAIN_OUT"
echo "$DRAIN_OUT" | grep -q '"status":"complete"' || fail "final envelope must be complete: $DRAIN_OUT"
echo "$DRAIN_OUT" | grep -q '"kind":"event-source"' || fail "envelope must carry kind event-source: $DRAIN_OUT"
pass "bounded drain → exit 0, 2 NDJSON items + complete envelope (--max-messages 10, --timeout $CONSUME_TIMEOUT)"

# ── 4. Bounded consume: the max-messages cap binds, exit code 4 ──────────────
echo "── Step 4: bounded consume — cap binds (exit code 4 = max-items)"
PUB_OUT=$("$BIN" protocol asyncapi publish --doc "$FIXTURE" --operation sendUserSignedUp_v1 \
  --args '{"userId":"u-carol","_key":"u-carol"}') || fail "publish u-carol errored: $PUB_OUT"
set +e
CAP_OUT=$("$BIN" protocol asyncapi consume --doc "$FIXTURE" --operation receive-signup-UserSignedUpSeen \
  --max-messages 1 --timeout "$CONSUME_TIMEOUT" --args '{}' 2>&1)
CAP_RC=$?
set -e
[ "$CAP_RC" -eq 4 ] || fail "capped consume must exit 4 (max-items cap), got $CAP_RC: $CAP_OUT"
echo "$CAP_OUT" | grep -q '"limit_reason":"max-items"' || fail "envelope must carry the max-items limit reason: $CAP_OUT"
echo "$CAP_OUT" | grep -q '"payload":{"userId":"u-alice"}' || fail "capped consume must replay from earliest: $CAP_OUT"
pass "cap bound → exit 4 with limit_reason max-items after exactly 1 item (reads from earliest)"

echo ""
pass "Demo 23 complete: AsyncAPI Kafka leg verified end to end (ingest → publish → bounded consume, network-free)"
