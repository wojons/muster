# Verdict: DOC-24-R2

**Task:** Document AsyncAPI protocol adapter
**Evaluated:** 2026-12-03T01:01:21.151456
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.**
  - docs/guides/asyncapi-adapter.md exists (119 lines). docs/guides/commands.md:406 contains '### protocol asyncapi' section. All 13 flags documented match the actual `go run ./cmd/openapi-cli protocol asyncapi consume --help` output exactly: --args, --auth, --brokers, --doc, -h/--help, --max-messages (default 1000), --operation, --sasl-mechanism, --sasl-password, --sasl-username, --server, --timeout (default 30s), --tls. Bounded-collect defaults 1000 messages/30s match pkg/protocol/asyncapi/transcript.go:23-24 (DefaultMaxMessages=1000, DefaultMaxDuration=30*time.Second). Exit ladder 0/3/4/1 matches internal/builtin/asyncapi.go (exitCodeDrained=0, exitCodeTimedOut=3, exitCodeMaxItemsCap=4, exitCodeError=1). Consumer-group limitation documented as 'not executed' and 'refused with a validation error', enforced at pkg/protocol/asyncapi/kafka.go:559-563 (groupId binding returns CodeValidation error). No promise of consumer groups, offset commits, or durable subscriptions anywhere in the docs.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.018s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.: docs/guides/asyncapi-adapter.md exists (119 lines). docs/guides/commands.md:406 contains '### protocol asyncapi' section. All 13 flags documented match the actual `go run ./cmd/openapi-cli protocol asyncapi consume --help` output exactly: --args, --auth, --brokers, --doc, -h/--help, --max-messages (default 1000), --operation, --sasl-mechanism, --sasl-password, --sasl-username, --server, --timeout (default 30s), --tls. Bounded-collect defaults 1000 messages/30s match pkg/protocol/asyncapi/transcript.go:23-24 (DefaultMaxMessages=1000, DefaultMaxDuration=30*time.Second). Exit ladder 0/3/4/1 matches internal/builtin/asyncapi.go (exitCodeDrained=0, exitCodeTimedOut=3, exitCodeMaxItemsCap=4, exitCodeError=1). Consumer-group limitation documented as 'not executed' and 'refused with a validation error', enforced at pkg/protocol/asyncapi/kafka.go:559-563 (groupId binding returns CodeValidation error). No promise of consumer groups, offset commits, or durable subscriptions anywhere in the docs.
The AsyncAPI adapter documentation is complete and accurate: the guide exists, commands.md has the protocol asyncapi section, all 13 flags match the live --help output, bounded-collect defaults (1000/30s) and exit ladder (0/3/4/1) are correct, and the consumer-group limitation is documented as refused rather than promised.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.018s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.: docs/guides/asyncapi-adapter.md exists (119 lines). docs/guides/commands.md:406 contains '### protocol asyncapi' section. All 13 flags documented match the actual `go run ./cmd/openapi-cli protocol asyncapi consume --help` output exactly: --args, --auth, --brokers, --doc, -h/--help, --max-messages (default 1000), --operation, --sasl-mechanism, --sasl-password, --sasl-username, --server, --timeout (default 30s), --tls. Bounded-collect defaults 1000 messages/30s match pkg/protocol/asyncapi/transcript.go:23-24 (DefaultMaxMessages=1000, DefaultMaxDuration=30*time.Second). Exit ladder 0/3/4/1 matches internal/builtin/asyncapi.go (exitCodeDrained=0, exitCodeTimedOut=3, exitCodeMaxItemsCap=4, exitCodeError=1). Consumer-group limitation documented as 'not executed' and 'refused with a validation error', enforced at pkg/protocol/asyncapi/kafka.go:559-563 (groupId binding returns CodeValidation error). No promise of consumer groups, offset commits, or durable subscriptions anywhere in the docs.
The AsyncAPI adapter documentation is complete and accurate: the guide exists, commands.md has the protocol asyncapi section, all 13 flags match the live --help output, bounded-collect defaults (1000/30s) and exit ladder (0/3/4/1) are correct, and the consumer-group limitation is documented as refused rather than promised.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
