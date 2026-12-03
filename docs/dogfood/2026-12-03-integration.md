# Muster integration note — 2026-12-03

## Scope and promise

Tested `32eb08b8` from a `git archive` export. Muster promises that a user can turn an OpenAPI document into a typed, persistent CLI without writing code. The Task Forge demo (22 operations across 11 paths) is a realistic consumer for that promise.

## Working path

```bash
make build-cli
./bin/openapi-cli discover http://127.0.0.1:9801/openapi.json
./bin/openapi-cli generate http://127.0.0.1:9801/openapi.json
./bin/openapi-cli generate --list
./bin/openapi-cli create-project --name "Dogfood 2026-12-03"
./bin/openapi-cli list-projects -o json
./bin/openapi-cli completion bash > /tmp/openapi-cli.bash
```

What actually happened:

- `discover` printed all 22 operations grouped under the spec's single `Other` tag.
- `generate` registered 6 groups / 22 commands and printed the `generate --list` discovery hint.
- `generate --list` enumerated every command by HTTP method with `path -> name`.
- `create-project` returned id 1; `request GET .../tasks -o json` and `list-tasks -o json` returned HTTP 200.
- `completion bash` was 96,525 bytes and contained generated names.
- Profiles `pa` and `pb` keep separate stores (`profiles/pa/commands.json`, `profiles/pb/commands.json`); generating `pb` did not remove `pa`'s 22 commands.
- Opt-in metrics with `MUSTER_CLI_METRICS_PATH` are exact under concurrency: 40 parallel `version` invocations produced 40/40 records; unset env wrote nothing.

## Friction a user notices

1. The first quickstart check names `v0.1.0-...` while the current release is `v0.2.0` (DF-069).
2. The completion-record guide says its own tracked perf evidence is absent (DF-070).
3. A clean-machine install was not run this tick because the bunker harness was refused before agent spawn (DF-063-R2); prefer the published `v0.2.0` archive when validating the install promise.

## Right way to probe

Use an isolated `HOME` so the command store and metrics files cannot contaminate the host. Fetch the demo spec at `127.0.0.1` but expect the persisted base URL to be the spec's own `servers[0]` (`localhost`); that mismatch warning is informational. `config show` intentionally accepts no output flag — a `-o json` refusal is documented behavior, not a bug.
