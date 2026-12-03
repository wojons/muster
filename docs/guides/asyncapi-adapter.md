# AsyncAPI Adapter (PROTO-021)

Muster can ingest an AsyncAPI 3.x document, list the operations it exposes,
publish one message for a `send` operation, and run a bounded collect for a
`receive` operation over Kafka. The adapter implements the protocol seam
described in [specs/PROTOCOLS.md](../../specs/PROTOCOLS.md) §4.5(4): the
document is reduced to protocol-neutral operations, and each operation is a
single bounded network exchange.

```bash
openapi-cli protocol asyncapi [command]
```

## Commands

The adapter has three subcommands. `list` performs discovery only; `publish`
and `consume` require `--operation`.

```bash
# Discover the operations in a local AsyncAPI 3.x document (no broker contact):
openapi-cli protocol asyncapi list --doc service.yaml

# Discover from an http(s)-served document:
openapi-cli protocol asyncapi list --doc https://api.example.com/asyncapi.yaml

# Publish one message for a send operation. The topic is the channel address
# with {parameter} expressions resolved from --args; "_key" selects the Kafka
# message key:
openapi-cli protocol asyncapi publish --doc service.yaml \
  --operation sendUserSignedUp_v1 \
  --args '{"userId":"u1","email":"u@x","_key":"u1"}'

# Run a bounded collect for a receive operation: subscribe, collect up to
# --max-messages within --timeout, close every subscription, return:
openapi-cli protocol asyncapi consume --doc service.yaml \
  --operation receiveUserSignedUp_v1 --max-messages 100 --timeout 15s

# Select a declared server and use TLS/SASL when the broker requires them:
openapi-cli protocol asyncapi consume --doc service.yaml \
  --operation receiveUserSignedUp_v1 --server production \
  --sasl-mechanism scram-sha256 --sasl-username muster \
  --auth kafka-password --tls
```

`publish` and `consume` print machine-readable output: publish returns the
broker acknowledgement as JSON (topic, partition, offset); consume prints
NDJSON, one JSON object per received message (topic, partition, offset, key,
headers, payload), followed by a final line carrying the full transcript
envelope (`kind`, `status`, `items_truncated`, `trailer`).

## Flags

All thirteen flags of the command, as `--help` reports them (twelve
functional flags plus the help flag). The root-level `--profile` flag is
shared with every command.

| Flag | Type / default | Effect |
|---|---|---|
| `--doc` | string, required | AsyncAPI 3.x document (file path or http(s) URL) |
| `--operation` | string | Operation to invoke; omit to list discovered operations |
| `--brokers` | strings | Kafka broker addresses (default: the selected server's host) |
| `--server` | string | AsyncAPI server to select when the document declares several |
| `--args` | string, default `{}` | Operation arguments as a JSON object (channel parameters, message headers, payload fields; `"_key"` selects the Kafka message key) |
| `--max-messages` | int, default `1000` | `consume` maximum messages to collect |
| `--timeout` | duration, default `30s` | `consume` wall-clock bound |
| `--sasl-mechanism` | string | SASL mechanism: `plain`, `scram-sha256`, `scram-sha512` |
| `--sasl-username` | string | SASL username |
| `--sasl-password` | string | SASL password (prefer `--auth` to read it from the keychain) |
| `--auth` | string | Keychain credential name whose secret is used as the SASL password (shared `pkg/auth` store) |
| `--tls` | bool | Use TLS for the broker connections |
| `-h, --help` | bool | Help for the subcommand |

Authentication values are mapped into the Kafka dialer and are never
serialized into operations, logs, or transcripts.

## Bounded-collect contract

`consume` is deliberately bounded. It subscribes, collects every message
retained when the collect began (or until a bound fires), closes every
subscription, and returns. There is no unbounded mode and no long-lived
consume.

| Property | Contract |
|---|---|
| Message bound | `--max-messages`, default 1000 |
| Time bound | `--timeout`, default 30s |
| Output | NDJSON per message, then the transcript envelope |
| Exit `0` | Drained — the collect reached the messages retained when it began |
| Exit `3` | Timed out — the max-duration bound fired |
| Exit `4` | Max-messages cap fired |
| Exit `1` | Broker error, cancellation, or usage failure |

The transcript is printed on every ending, including the truncated and
timed-out cases.

## What ingestion produces

An AsyncAPI 3.x operation's action decides the command shape:

| Operation action | Adapter shape | Behavior |
|---|---|---|
| `send` | unary | Publish one message to the channel address |
| `receive` | event-source | Bounded collect; subscribe, drain, close, return |

The topic is the channel address with `{parameter}` expressions resolved from
the `--args` channel parameters. There is no long-lived consume mode, per
`specs/PROTOCOLS.md` §4.5(4).

## Known limits

* **Consumer groups, offset commits, and durable subscriptions are not
  executed.** A `receive` operation whose Kafka binding declares `groupId` is
  refused with a validation error naming the unsupported field. The adapter
  does not silently ignore the field.
* **One bounded exchange per invocation.** `publish` sends exactly one
  message; `consume` returns after its bounds fire. There is no session,
  chaining, or multi-operation transaction.
* **The document is the discovery source.** Listing reads the AsyncAPI
  document you pass to `--doc`; it does not contact the broker.
