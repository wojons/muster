# Verdict: DOC-24-R2

**Task:** Document AsyncAPI protocol adapter
**Evaluated:** 2026-12-03T01:09:23.441325
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.**
  - docs/guides/asyncapi-adapter.md exists (119 lines). docs/guides/commands.md:406 contains '### `protocol asyncapi`'. Both pages name exactly 13 flags matching the live help output from `go run ./cmd/openapi-cli protocol asyncapi consume --help` (exit 0): --args, --auth, --brokers, --doc, -h/--help, --max-messages, --operation, --sasl-mechanism, --sasl-password, --sasl-username, --server, --timeout, --tls. Bounded-collect defaults documented as 1000 messages / 30s match pkg/protocol/asyncapi/transcript.go:23-24 (DefaultMaxMessages=1000, DefaultMaxDuration=30*time.Second). Exit ladder 0/3/4/1 documented in both files matches internal/builtin/asyncapi.go exitCodeDrained=0/exitCodeTimedOut=3/exitCodeMaxItemsCap=4/exitCodeError=1. Consumer-group limitation documented ('consumer groups, offset commits, and durable subscriptions are not executed') matches pkg/protocol/asyncapi/kafka.go:558-560 which rejects a Kafka binding declaring groupId. No page promises consumer groups, offset commits, or durable subscriptions — both explicitly state they are NOT executed.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.011s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.: docs/guides/asyncapi-adapter.md exists (119 lines). docs/guides/commands.md:406 contains '### `protocol asyncapi`'. Both pages name exactly 13 flags matching the live help output from `go run ./cmd/openapi-cli protocol asyncapi consume --help` (exit 0): --args, --auth, --brokers, --doc, -h/--help, --max-messages, --operation, --sasl-mechanism, --sasl-password, --sasl-username, --server, --timeout, --tls. Bounded-collect defaults documented as 1000 messages / 30s match pkg/protocol/asyncapi/transcript.go:23-24 (DefaultMaxMessages=1000, DefaultMaxDuration=30*time.Second). Exit ladder 0/3/4/1 documented in both files matches internal/builtin/asyncapi.go exitCodeDrained=0/exitCodeTimedOut=3/exitCodeMaxItemsCap=4/exitCodeError=1. Consumer-group limitation documented ('consumer groups, offset commits, and durable subscriptions are not executed') matches pkg/protocol/asyncapi/kafka.go:558-560 which rejects a Kafka binding declaring groupId. No page promises consumer groups, offset commits, or durable subscriptions — both explicitly state they are NOT executed.
The AsyncAPI adapter documentation is complete and accurate: both docs files exist, name all 13 flags exactly as the live help output reports them, and correctly document the bounded-collect defaults (1000/30s), the 0/3/4/1 exit ladder, and the consumer-group/offset-commit/durable-subscription limitation without promising unsupported features.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.011s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.: docs/guides/asyncapi-adapter.md exists (119 lines). docs/guides/commands.md:406 contains '### `protocol asyncapi`'. Both pages name exactly 13 flags matching the live help output from `go run ./cmd/openapi-cli protocol asyncapi consume --help` (exit 0): --args, --auth, --brokers, --doc, -h/--help, --max-messages, --operation, --sasl-mechanism, --sasl-password, --sasl-username, --server, --timeout, --tls. Bounded-collect defaults documented as 1000 messages / 30s match pkg/protocol/asyncapi/transcript.go:23-24 (DefaultMaxMessages=1000, DefaultMaxDuration=30*time.Second). Exit ladder 0/3/4/1 documented in both files matches internal/builtin/asyncapi.go exitCodeDrained=0/exitCodeTimedOut=3/exitCodeMaxItemsCap=4/exitCodeError=1. Consumer-group limitation documented ('consumer groups, offset commits, and durable subscriptions are not executed') matches pkg/protocol/asyncapi/kafka.go:558-560 which rejects a Kafka binding declaring groupId. No page promises consumer groups, offset commits, or durable subscriptions — both explicitly state they are NOT executed.
The AsyncAPI adapter documentation is complete and accurate: both docs files exist, name all 13 flags exactly as the live help output reports them, and correctly document the bounded-collect defaults (1000/30s), the 0/3/4/1 exit ladder, and the consumer-group/offset-commit/durable-subscription limitation without promising unsupported features.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
