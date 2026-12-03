# Verdict: DOC-30

**Task:** Fix WASM invocation in architecture overview
**Evaluated:** 2026-12-03T01:14:28.064026
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: docs/architecture/overview.md contains openapi-cli modules run module.wasm --fn process in the WASM Modules section, the string openapi-cli wasm is absent from docs/ and README.md, and docs/_build/architecture/overview.html is regenerated from the corrected source. FAILIF: docs/architecture/overview.md still documents a wasm subcommand, the tracked generated overview.html still contains the retired invocation, or the documented flag is not --fn.**
  - docs/architecture/overview.md:351 contains 'openapi-cli modules run module.wasm --fn process' in the WASM Modules section. grep -rn 'openapi-cli wasm' docs/ README.md returned exit 1 (no matches). docs/_build/architecture/overview.html:375 (tracked in git per `git ls-files`) contains the corrected invocation and no longer contains 'wasm run'/'--function' (grep exit 1). The flag is --fn, confirmed at internal/builtin/modules.go:99 (StringVar(&fnName, "fn", "_start", ...)); the command is 'modules run' (modules.go:38), not a 'wasm' subcommand.
- ✓ **The documented invocation matches the actual shipped CLI command structure (modules run <file.wasm> with --fn flag), not a fabricated subcommand.**
  - internal/builtin/modules.go:38 Use 'run <file.wasm> [args...]', :99 --fn flag default _start; root.go:118 adds newModulesCommand (no 'wasm' subcommand). Documentation matches the shipped CLI exactly.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.024s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: docs/architecture/overview.md contains openapi-cli modules run module.wasm --fn process in the WASM Modules section, the string openapi-cli wasm is absent from docs/ and README.md, and docs/_build/architecture/overview.html is regenerated from the corrected source. FAILIF: docs/architecture/overview.md still documents a wasm subcommand, the tracked generated overview.html still contains the retired invocation, or the documented flag is not --fn.: docs/architecture/overview.md:351 contains 'openapi-cli modules run module.wasm --fn process' in the WASM Modules section. grep -rn 'openapi-cli wasm' docs/ README.md returned exit 1 (no matches). docs/_build/architecture/overview.html:375 (tracked in git per `git ls-files`) contains the corrected invocation and no longer contains 'wasm run'/'--function' (grep exit 1). The flag is --fn, confirmed at internal/builtin/modules.go:99 (StringVar(&fnName, "fn", "_start", ...)); the command is 'modules run' (modules.go:38), not a 'wasm' subcommand.
  ✓ The documented invocation matches the actual shipped CLI command structure (modules run <file.wasm> with --fn flag), not a fabricated subcommand.: internal/builtin/modules.go:38 Use 'run <file.wasm> [args...]', :99 --fn flag default _start; root.go:118 adds newModulesCommand (no 'wasm' subcommand). Documentation matches the shipped CLI exactly.
The WASM invocation in the architecture overview was correctly fixed to the shipped `openapi-cli modules run module.wasm --fn process` command, the retired `wasm` subcommand string is absent from docs/ and README.md, and the tracked generated HTML was regenerated to match.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.024s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: docs/architecture/overview.md contains openapi-cli modules run module.wasm --fn process in the WASM Modules section, the string openapi-cli wasm is absent from docs/ and README.md, and docs/_build/architecture/overview.html is regenerated from the corrected source. FAILIF: docs/architecture/overview.md still documents a wasm subcommand, the tracked generated overview.html still contains the retired invocation, or the documented flag is not --fn.: docs/architecture/overview.md:351 contains 'openapi-cli modules run module.wasm --fn process' in the WASM Modules section. grep -rn 'openapi-cli wasm' docs/ README.md returned exit 1 (no matches). docs/_build/architecture/overview.html:375 (tracked in git per `git ls-files`) contains the corrected invocation and no longer contains 'wasm run'/'--function' (grep exit 1). The flag is --fn, confirmed at internal/builtin/modules.go:99 (StringVar(&fnName, "fn", "_start", ...)); the command is 'modules run' (modules.go:38), not a 'wasm' subcommand.
  ✓ The documented invocation matches the actual shipped CLI command structure (modules run <file.wasm> with --fn flag), not a fabricated subcommand.: internal/builtin/modules.go:38 Use 'run <file.wasm> [args...]', :99 --fn flag default _start; root.go:118 adds newModulesCommand (no 'wasm' subcommand). Documentation matches the shipped CLI exactly.
The WASM invocation in the architecture overview was correctly fixed to the shipped `openapi-cli modules run module.wasm --fn process` command, the retired `wasm` subcommand string is absent from docs/ and README.md, and the tracked generated HTML was regenerated to match.

Review scope: repo-read (whole worktree; criteria source: task+derived)

Overall: PASS ✓
