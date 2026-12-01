# Installation Guide

Muster is a dynamic OpenAPI CLI, MCP server, and daemon. The project source
lives in the private repository `github.com/wojons/muster` — there are no
published Homebrew taps, Docker Hub images, package repositories, or
pre-built release binaries at this time. Installation is **build from
source**.

> **Access caveat**: the repository is private. You need access to
> `github.com/wojons/muster` (an org member or collaborator with read
> access) before any of the commands below will work. See the README for
> the current status of public distribution.

## Prerequisites

- **Go ≥ the version declared in `go.mod`** (currently 1.26.11; older toolchains get a hard toolchain error)
- **A C compiler** — `gcc` or `clang`. SQLite support is a CGO package
  (`github.com/mattn/go-sqlite3`) and `make` builds with `CGO_ENABLED=1`, so
  without one `make build-cli` stops with
  `cgo: C compiler "gcc" not found` (a bare `go build` does not fail — Go
  silently disables cgo and the driver's cgo files are excluded). Install with
  `sudo apt-get install -y gcc` (Debian/Ubuntu) or
  `xcode-select --install` (macOS)
- **pkg-config + libseccomp development files** — the daemon links
  `github.com/seccomp/libseccomp-golang`, which resolves through
  `pkg-config libseccomp`; without `pkg-config` and `libseccomp.pc` on the
  path the build stops with a cgo/pkg-config error. Install with
  `sudo apt-get install -y pkg-config libseccomp-dev` (Debian/Ubuntu) or
  `brew install libseccomp pkg-config` (macOS, via Homebrew; on Linux also
  `sudo dnf install libseccomp-devel pkgconf-pkg-config` on Fedora)
- **git** (for cloning the repository)
- **make** (optional — you can also invoke `go build` directly)
- **Disk Space**: ~100MB free space
- **Network**: Internet connection for module downloads on first build

> **Toolchain bump procedure (single source of truth: `go.mod`).** When the `go`
> directive in `go.mod` is bumped, update every user-facing version claim in the
> same change: `README.md` (Prerequisites + demo requirements),
> `docs/guides/installation.md` (Prerequisites + troubleshooting),
> `docs/README.md` (build section), and `AGENTS.md` (Quick Commands "Go version"
> line). Search with `grep -rn "1\.26\." README.md AGENTS.md docs/` and rewrite
> any stale floor before committing — the last two toolchain bumps (GAP-033,
> GAP-033-R2) both drifted the docs because the bump commit touched only
> `go.mod`.

## Build from source (all platforms)

### 1. Clone the repository

```bash
git clone https://github.com/wojons/muster.git
cd muster
```

### 2. Build the CLI

Using make (recommended):

```bash
make build-cli
```

Or directly with Go:

```bash
go build -o bin/openapi-cli ./cmd/openapi-cli
```

The binary lands at `bin/openapi-cli` (the `bin/` directory is
gitignored, so it is created locally and never committed).

### 3. Add the binary to your PATH

```bash
# macOS / Linux
export PATH="$PWD/bin:$PATH"        # add to ~/.bashrc, ~/.zshrc, or ~/.profile to persist
```

Windows (PowerShell):

```powershell
$env:Path += ";$PWD\bin"
# Persist permanently (run as Administrator):
setx PATH "%PATH%;$PWD\bin"
```

### 4. Verify

```bash
openapi-cli --version
# Expected output: openapi-cli 1.0.0 (or the current version)

openapi-cli --help
```

## Building the other components

The repo also ships an MCP server and a background daemon. Build them the
same way:

```bash
make build-mcp      # -> bin/openapi-mcp
make build-daemon   # -> bin/openapi-daemon
```

Or directly:

```bash
go build -o bin/openapi-mcp ./cmd/mcp-server
go build -o bin/openapi-daemon ./cmd/daemon
```

## Troubleshooting

### Command Not Found

**Error**:

```
command not found: openapi-cli
```

**Solutions**:

1. **Check PATH**:
   ```bash
   which openapi-cli  # Should show the bin/ path
   echo $PATH         # Verify bin/ is in PATH
   ```

2. **Use the full path**:
   ```bash
   $PWD/bin/openapi-cli --version
   ```

### Go toolchain error

**Error**:

```
go.mod requires go >= 1.26.10
```

**Solution**: your installed Go is older than the version in `go.mod`.
Upgrade to the Go version declared in your checked-out `go.mod` (currently 1.26.11; see https://go.dev/dl).

### First build is slow / network errors

The first `make build-cli` downloads all Go module dependencies. If module
downloads fail, check:

```bash
go env GOPROXY        # should be a reachable proxy, e.g. https://proxy.golang.org,direct
```

## Upgrading an existing install

Build from source installs do not self-update: re-run the build and replace
the binary (see the guide
[upgrade-verification.md](upgrade-verification.md) for the tagged
release → HEAD verification the repo ships, including the v0.1.0 module-path
stamping caveat):

```bash
git pull && make build-cli        # rebuild the new version over the old install
scripts/verify-upgrade-path.sh    # prove a tagged upgrade works end to end
```

### Source upgrades from v0.1.0 / v0.1.1: build with the tag's own declared toolchain

The v0.1.x release tags do **not** carry a `toolchain` directive in their
`go.mod` — they predate it — so they declare only the minimum `go` version:
`go 1.26.1` (v0.1.0) and `go 1.26.6` (v0.1.1). That is fine on the toolchains
of that era, but building those tags on a *newer* host Go can fail even though
HEAD builds clean:

- **wasmtime-go/v8**: the v0.1.x dependency pins ship a prebuilt static
  library (`libwasmtime.a`) containing LLVM bitcode sections
  (`.llvmbc`, LTO). Go toolchains at **1.27 or newer** reject that object
  format, so the build dies inside the wasmtime package. HEAD is unaffected
  (current dependency pins are not affected by the format change on the
  toolchains HEAD declares).
- **libseccomp**: the v0.1.x trees link `libseccomp-golang` through
  `pkg-config`; a host without `pkg-config` + `libseccomp-dev` fails before
  compilation starts (see [Prerequisites](#prerequisites)).

**Fix: run the build with the toolchain the tag's own `go.mod` declares.** Go
selects toolchains automatically since 1.21, but a tag with no `toolchain`
directive and a minimum `go` line below your installed version may let a
too-new toolchain through. Pin it explicitly via `GOTOOLCHAIN`:

```bash
# v0.1.0 declares go 1.26.1 in its own go.mod:
git checkout v0.1.0
GOTOOLCHAIN=go1.26.1 go build ./...

# v0.1.1 declares go 1.26.6:
git checkout v0.1.1
GOTOOLCHAIN=go1.26.6 go build ./...   # or step 0.1.0 -> 0.1.1 -> HEAD
```

> **Rule of thumb**: for any tagged build, set `GOTOOLCHAIN` to the version in
> *that tag's* `go.mod` when building on a host with a different Go. For
> current tags and HEAD, follow the single-source-of-truth version from the
> repo root `go.mod` (see the toolchain bump procedure under
> [Prerequisites](#prerequisites)). Re-run each step with its own toolchain,
> then rebuild HEAD with the current declared toolchain to finish the
> upgrade.

## Uninstallation

The build-from-source install leaves nothing outside the repo clone:

```bash
# Remove the built binary (or the whole clone)
rm -f bin/openapi-cli
rm -rf ~/.config/openapi-cli/     # CLI config (if you ran init)
rm -rf ~/.cache/openapi-cli/      # cached inventory data (if any)
```

## Next Steps

- [Quickstart Guide](quickstart.md) - Start using OpenAPI CLI
- [Configuration Guide](configuration.md) - Customize your setup
- [Command Reference](commands.md) - Explore all commands

## Additional Resources

- [GitHub Repository](https://github.com/wojons/muster) - Source code and issues
- [Documentation Index](../README.md) - Full documentation
