# Verdict: DOC-24-R2

**Task:** Document AsyncAPI protocol adapter
**Evaluated:** 2026-12-03T01:12:17.354489
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.**
  - docs/guides/asyncapi-adapter.md exists (119 lines, read in full). docs/guides/commands.md:406 contains `### protocol asyncapi` section. Both pages name all 13 flags, verified against actual `./bin/openapi-cli protocol asyncapi consume --help` (exit 0): --doc, --operation, --brokers, --server, --args, --max-messages, --timeout, --sasl-mechanism, --sasl-username, --sasl-password, --auth, --tls, -h/--help. Bounded-collect defaults 1000 messages / 30s match pkg/protocol/asyncapi/transcript.go:23-24 (DefaultMaxMessages=1000, DefaultMaxDuration=30*time.Second). Exit ladder 0/3/4/1 matches internal/builtin/asyncapi.go exitCodeDrained=0/exitCodeTimedOut=3/exitCodeMaxItemsCap=4/exitCodeError=1. Consumer-group limitation documented as NOT executed, matching pkg/protocol/asyncapi/kafka.go:558-560 which rejects groupId with a validation error. No false promises of consumer groups/offset commits/durable subscriptions.
- ✓ **Every documented flag must actually exist in the help output (no documented flag absent from --help).**
  - Ran `./bin/openapi-cli protocol asyncapi consume --help` (exit 0); the 13 flags in the doc's flag table exactly match the 13 flags in the help output. No documented flag is absent and no extra flag is invented.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.012s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.: docs/guides/asyncapi-adapter.md exists (119 lines, read in full). docs/guides/commands.md:406 contains `### protocol asyncapi` section. Both pages name all 13 flags, verified against actual `./bin/openapi-cli protocol asyncapi consume --help` (exit 0): --doc, --operation, --brokers, --server, --args, --max-messages, --timeout, --sasl-mechanism, --sasl-username, --sasl-password, --auth, --tls, -h/--help. Bounded-collect defaults 1000 messages / 30s match pkg/protocol/asyncapi/transcript.go:23-24 (DefaultMaxMessages=1000, DefaultMaxDuration=30*time.Second). Exit ladder 0/3/4/1 matches internal/builtin/asyncapi.go exitCodeDrained=0/exitCodeTimedOut=3/exitCodeMaxItemsCap=4/exitCodeError=1. Consumer-group limitation documented as NOT executed, matching pkg/protocol/asyncapi/kafka.go:558-560 which rejects groupId with a validation error. No false promises of consumer groups/offset commits/durable subscriptions.
  ✓ Every documented flag must actually exist in the help output (no documented flag absent from --help).: Ran `./bin/openapi-cli protocol asyncapi consume --help` (exit 0); the 13 flags in the doc's flag table exactly match the 13 flags in the help output. No documented flag is absent and no extra flag is invented.
The AsyncAPI adapter documentation is complete and accurate: both the dedicated guide and the commands.md section name all 13 flags (verified against live --help output), the bounded-collect defaults (1000/30s), the exit ladder 0/3/4/1, and the consumer-group limitation, with no false promises.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.012s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.: docs/guides/asyncapi-adapter.md exists (119 lines, read in full). docs/guides/commands.md:406 contains `### protocol asyncapi` section. Both pages name all 13 flags, verified against actual `./bin/openapi-cli protocol asyncapi consume --help` (exit 0): --doc, --operation, --brokers, --server, --args, --max-messages, --timeout, --sasl-mechanism, --sasl-username, --sasl-password, --auth, --tls, -h/--help. Bounded-collect defaults 1000 messages / 30s match pkg/protocol/asyncapi/transcript.go:23-24 (DefaultMaxMessages=1000, DefaultMaxDuration=30*time.Second). Exit ladder 0/3/4/1 matches internal/builtin/asyncapi.go exitCodeDrained=0/exitCodeTimedOut=3/exitCodeMaxItemsCap=4/exitCodeError=1. Consumer-group limitation documented as NOT executed, matching pkg/protocol/asyncapi/kafka.go:558-560 which rejects groupId with a validation error. No false promises of consumer groups/offset commits/durable subscriptions.
  ✓ Every documented flag must actually exist in the help output (no documented flag absent from --help).: Ran `./bin/openapi-cli protocol asyncapi consume --help` (exit 0); the 13 flags in the doc's flag table exactly match the 13 flags in the help output. No documented flag is absent and no extra flag is invented.
The AsyncAPI adapter documentation is complete and accurate: both the dedicated guide and the commands.md section name all 13 flags (verified against live --help output), the bounded-collect defaults (1000/30s), the exit ladder 0/3/4/1, and the consumer-group limitation, with no false promises.

Review scope: repo-read (whole worktree; criteria source: task+derived)

Overall: PASS ✓
