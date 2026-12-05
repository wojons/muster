# Troubleshooting Guide

Common issues and solutions for OpenAPI CLI.

## Installation Issues

### Permission Denied (Linux/macOS)

**Error**:
```
bash: /usr/local/bin/openapi-cli: Permission denied
```

**Causes**:
- Binary is not executable
- Insufficient permissions

**Solutions**:

1. **Fix permissions**:
   ```bash
   chmod +x /usr/local/bin/openapi-cli
   ```

2. **Install to user directory** (no sudo needed):
   ```bash
   mkdir -p ~/.local/bin
   INSTALL_DIR=~/.local/bin bash scripts/install.sh
   export PATH="$HOME/.local/bin:$PATH"
   ```

   The installer script resolves the release, verifies the download's
   sha256 checksum, and installs the release binaries. If you need a
   specific version, pin it with `VERSION=v0.2.0` (or newer); there is no
   bare per-binary download asset — releases ship versioned tarballs
   (`muster-v<version>-<os>-<arch>.tar.gz`), so fetching a raw binary URL
   directly does not work.

3. **Check file permissions**:
   ```bash
   ls -la /usr/local/bin/openapi-cli
   # Should show: -rwxr-xr-x
   ```

### Command Not Found

**Error**:
```
command not found: openapi-cli
```

**Causes**:
- Binary not in PATH
- Installation not complete
- Shell not restarted

**Solutions**:

1. **Check installation location**:
   ```bash
   which openapi-cli || find /usr/local -name openapi-cli
   ```

2. **Add to PATH** (add to `~/.bashrc`, `~/.zshrc`, or `~/.profile`):
   ```bash
   echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
   source ~/.bashrc
   ```

3. **Verify PATH**:
   ```bash
   echo $PATH | grep -o '[^:]*bin'
   ```

### macOS Gatekeeper Blocking

**Error**:

```
"openapi-cli" can't be opened because Apple cannot check it for malicious software.
```

**Solution**:

```bash
# Remove quarantine attribute
xattr -d com.apple.quarantine /usr/local/bin/openapi-cli

# Or allow the entire location
sudo xattr -d -r com.apple.quarantine /usr/local/bin/
```

### Windows Smartscreen Warning

**Solution**:

1. Click "More info"
2. Click "Run anyway"

Or use PowerShell:

```powershell
Unblock-File -Path C:\Path\To\openapi-cli.exe
```

## Specification Issues

### Invalid OpenAPI Specification

**Error**:
```
Error: Invalid OpenAPI specification
```

**Causes**:
- Syntax errors in YAML/JSON
- Missing required fields
- Type mismatches
- Invalid references

**Solutions**:

1. **Validate the specification**:
   ```bash
   openapi-cli generate your-spec.yaml
   # If the spec parses successfully, commands are generated.
   # If it fails, the error message will indicate the problem.
   ```

2. **Check common issues**:
   - Indentation in YAML (use 2 spaces)
   - Missing `openapi` or `swagger` version
   - Invalid `$ref` references
   - Missing required fields

3. **Use online validator**:
   - https://validator.swagger.io/
   - https://apitools.dev/swagger-parser/online/

4. **Example of valid specification**:
   ```yaml
   openapi: 3.0.3
   info:
     title: Sample API
     version: 1.0.0
   paths:
     /pets:
       get:
         summary: List pets
         responses:
           '200':
             description: Success
   ```

### Specification Not Found

**Error**:
```
Error: Specification not found: openapi.yaml
```

**Solutions**:

1. **Check file path**:
   ```bash
   ls -la openapi.yaml
   # Use the absolute path
   openapi-cli generate /full/path/to/openapi.yaml
   ```

2. **Point the command that loads the spec at the file** (the spec path is a
   positional argument of `generate` / `discover`; there is no spec-path
   flag, config key, or environment variable):
   ```bash
   openapi-cli generate ./api/openapi.yaml    # parse the spec, register its commands
   openapi-cli discover ./api/openapi.yaml    # inspect the spec without generating
   ```

3. **Verify encoding**:
   ```bash
   file openapi.yaml
   # Should show: ASCII text or UTF-8 Unicode text
   ```

### Large Specification Slow Loading

**Cause**: Large specifications (10MB+) can be slow to parse.

**Solutions**:

1. **Increase cache**:
   ```yaml
   cache:
     enabled: true
     max_size: 10GB
   ```

2. **Split specification**:
   (Not yet implemented — use `generate` to work with the full spec.)

3. **Generate CLI commands**:
   ```bash
   openapi-cli generate openapi.yaml  # Pre-generates commands
   ```

## Configuration Issues

### Configuration Not Loading

**Error**:
```
Error: Configuration file not found
```

**Solutions**:

1. **Check default locations**:
   ```bash
   # List config files found
   openapi-cli config show --help
   ```

2. **Switch to a named profile**:
   ```bash
   openapi-cli config profile switch <profile-name>
   ```

3. **Validate configuration**:
   ```bash
   openapi-cli config show
   ```

### Environment Variables Not Working

**Solution**:

1. **Use the variables the CLI actually reads** (flat `MUSTER_*` names from
   the table in docs/guides/configuration.md):
   ```bash
   # Correct
   export MUSTER_MAX_RETRIES=5      # HTTP attempt ceiling (retries)
   export MUSTER_HTTP_TIMEOUT=30    # request timeout: 30 seconds
   export MUSTER_PROFILE=staging    # active profile for the session

   # Incorrect (silently ignored — only the documented MUSTER_* names are read)
   export SPEC_PATH=openapi.yaml
   export MUSTER_SPEC_PATH=openapi.yaml
   ```

   The spec file has no environment override and no config key — pass its
   path positionally: `openapi-cli generate openapi.yaml`.

2. **Variable expansion in config**:
   ```yaml
   auth:
     apikey:
       value: ${API_KEY}  # Works
   ```

3. **Verify values**:
   ```bash
   openapi-cli config show
   ```

### Profile Not Found

**Output** (an unknown profile is not fatal — the command prints the name and
exits 0):
```
Profile 'production' not found
```

**Solution**:

1. **Check available profiles** (`'*'` marks the active one):
   ```bash
   openapi-cli config profile list
   ```

2. **Define profile in config**:
   ```yaml
   profiles:
     production:
       base_url: https://api.prod.example.com
       auth_type: apikey
   ```

3. **Set profile from environment**:
   ```bash
   export MUSTER_PROFILE=production
   ```

## HTTP/API Issues

### Connection Timeout

**Error**:
```
Error: Request timeout after 30s
```

**Solutions**:

1. **Increase timeout**: there is no `set` verb under `config` — the knob is
   the `MUSTER_HTTP_TIMEOUT` environment variable (integer seconds or a Go
   duration such as `60s`), for one command or the whole session:
   ```bash
   MUSTER_HTTP_TIMEOUT=60s openapi-cli request GET https://api.example.com/v1/pets
   ```

2. **Check network**:
   ```bash
   ping api.example.com
   traceroute api.example.com
   ```

3. **Test with curl**:
   ```bash
   curl -v https://api.example.com/v1/pets
   ```

### SSL/TLS Errors

**Error**:
```
Error: x509: certificate signed by unknown authority
```

**Solutions**:

1. **Keep SSL verification on (the CLI cannot turn it off)**: the HTTP
   clients always verify certificates — there is no `verify_ssl` config key
   and no disable switch. Certificate problems are fixed, never bypassed.

2. **Add your private CA**: export the extra certificate so Go's trust store
   picks it up at startup (session-wide) or inline it for one command:
   ```bash
   export SSL_CERT_FILE=/path/to/ca.crt
   ```

3. **Check certificate**:
   ```bash
   openssl s_client -connect api.example.com:443
   ```

### 401 Unauthorized

**Cause**: Missing or invalid authentication.

**Solutions**:

1. **Check which credentials are stored**:
   ```bash
   openapi-cli auth list
   ```

2. **Store credentials** (if none exist):
   ```bash
   openapi-cli auth add --name myapi --type api-key --value YOUR_KEY
   ```

3. **Attach the stored credential to the request with --auth**:
   ```bash
   openapi-cli request GET https://api.example.com/tasks --auth myapi
   openapi-cli <resource> <operation> --auth myapi
   ```

   `bearer` credentials are sent as `Authorization: Bearer <secret>`;
   `api-key` credentials as `X-API-Key: <secret>`. The stored secret is
   never printed — verbose output renders it masked
   (`Authorization: Bearer ***`).

4. **Or send a manual header** (explicit `-H` overrides `--auth`):
   ```bash
   openapi-cli request GET https://api.example.com/tasks \
     -H "X-API-Key: YOUR_KEY"
   ```

### 429 Too Many Requests

**Cause**: Rate limiting by API provider.

**Solutions**:

1. **Nothing to do for a short window**: `429` is retried automatically (up to
   the attempt ceiling, 3 by default). If the response carries `Retry-After`,
   that value is printed on stderr and used as the minimum wait before the
   next attempt:

   ```
   retry: HTTP 429 from GET https://api.example.com/items — honouring Retry-After: 3s
   retry: HTTP 429 from GET https://api.example.com/items — attempt 1 of 3, retrying
   ```

2. **Give it more room**: raise the attempt ceiling for one command, or for a
   session. There is no `set` verb under `config` — the knob is the environment
   variable or the configuration file key:

   ```bash
   MUSTER_MAX_RETRIES=5 openapi-cli request GET https://api.example.com/items
   ```

   ```yaml
   # top-level key in the config file (e.g. $HOME/.config/muster/config.yaml)
   max_retries: 5
   ```

3. **Slow the caller down**: if the API also advertises a quota you keep
   exceeding, enable client-side rate limiting so the retries are not spent
   re-earning the same rejection:

   ```yaml
   rate_limit:
     enabled: true
     rate_per_sec: 10
     burst: 100
   ```

### 500 Server Error

**Solutions**:

1. **Let the retry do its job**: `500`, `502`, `503` and `504` are retried
   automatically. Check stderr first — it names the attempt and whether the
   ceiling was reached (`attempt 3 of 3, no attempts left`), which separates a
   brief blip from a consistently broken endpoint. Once the ceiling is
   exhausted the command reports the last response as usual
   (`request failed with status 500`) and still exits non-zero.

2. **Retry with a higher ceiling**:

   ```bash
   MUSTER_MAX_RETRIES=5 openapi-cli request GET https://api.example.com/items
   ```

3. **Check API status**:

   ```bash
   openapi-cli request GET https://api.example.com/health
   ```

3. **Check API logs** if available

## MCP Server Issues

### MCP Server Not Starting

**Error**:
```
Error: Failed to start MCP server
```

**Solutions**:

1. **Check spec file**:
   ```bash
   openapi-cli generate openapi.yaml
   ```

2. **Check port availability**:
   ```bash
   lsof -i :8080
   ```

3. **Run with debug**:
   ```bash
   ./bin/openapi-mcp --help
   ```

### MCP Server Not Responding

**Solution**:

Check in Claude Desktop or other MCP client configuration:

```json
{
  "mcpServers": {
    "openapi-cli": {
      "command": "/path/to/bin/openapi-mcp",
      "args": ["--spec", "/full/path/to/openapi.yaml"]
    }
  }
}
```

Verify with:

```bash
echo '{"jsonrpc":"2.0","method":"initialize","params":{},"id":1}' | ./bin/openapi-mcp
```

## WASM Issues

### WASM Module Not Loading

**Error**:
```
Error: Failed to load WASM module
```

**Solutions**:

1. **Check WASM format**:
   ```bash
   file module.wasm
   # Should show: WebAssembly (wasm) binary
   ```

2. **Recompile with correct targets**:
   ```bash
   # Go
   GOARCH=wasm GOOS=js go build -o module.wasm main.go
   
   # Rust
   rustc --target wasm32-unknown-unknown -O module.wasm
   ```

3. **Check WASM compatibility**:
   ```bash
   openapi-cli modules run module.wasm
   ```

### Out of Memory

**Error**:
```
Error: WASM module out of memory
```

**Solution**:

Run the module with the `modules` command (there is no `wasm:` configuration
key — memory limits are a property of the module invocation, not the config
file):

```bash
openapi-cli modules run module.wasm
```

### WASM Timeout

**Solution**:

Increase timeout:

```bash
openapi-cli modules run module.wasm
```

## Daemon Issues

### Daemon Not Starting

**Error**:
```
Error: Failed to start daemon
```

**Solutions**:

1. **Check PID file**:
   ```bash
   ls -la /var/run/openapi-cli.pid
   cat /var/run/openapi-cli.pid
   ```

2. **Check socket permissions**:
   ```bash
   ls -la /tmp/openapi-cli.sock
   # Should show writable by current user
   ```

3. **Check logs**:
   ```bash
   # Logs shown in stderr or log file
   openapi-cli daemon status
   ```

### Daemon Already Running

**Error**:
```
Error: Daemon already running (PID: 12345)
```

**Solution**:

1. **Stop existing daemon**:
   ```bash
   openapi-cli daemon stop
   ```

2. **Force stop**:
   ```bash
   openapi-cli daemon stop
   ```

3. **Kill manually**:
   ```bash
   kill $(cat /var/run/openapi-cli.pid)
   ```

### Socket Connection Refused

**Solution**:

1. **Check daemon status**:
   ```bash
   openapi-cli daemon status
   ```

2. **Check socket path**:
   ```bash
   ls -la /tmp/openapi-cli.sock
   ```

3. **Restart daemon**:
   ```bash
   openapi-cli daemon stop && openapi-cli daemon start
   ```

## Cache Issues

### Cache Not Working

**Solutions**:

1. **Check cache status**:
   ```bash
   ls -la ~/.cache/muster/
   ```

2. **Clear cache**:
   ```bash
   rm -rf ~/.cache/muster/
   ```

3. **Check cache directory**:
   ```bash
   ls -la ~/.cache/muster
   ```

## Logging Issues

### No Debug Output

**Solution**:

Enable debug mode:

```bash
openapi-cli request GET https://petstore.swagger.io/v2/pet/1
```

Or set log level:

```bash
export MUSTER_LOG_LEVEL=debug
```

### Logs Not Written to File

**Solution**:

Configure the log file with the `logging:` configuration block
(`$HOME/.config/muster/config.yaml`):

```yaml
logging:
  level: debug
  output: /var/log/openapi-cli.log
```

Check permissions:

```bash
ls -la /var/log/
# Create log directory if needed
sudo mkdir -p /var/log/
sudo chmod 1777 /var/log/
```

## System Check/Diagnostics

Run system diagnostics:

```bash
openapi-cli version
openapi-cli config show
openapi-cli audit status
```

This will check:
- Installation and version
- Configuration
- Audit logging status
- File system permissions
- Network connectivity

## Getting More Help

### Verbose Debug Output

```bash
openapi-cli request GET https://petstore.swagger.io/v2/pet/1 --verbose
```

### Contact Support

1. Check [GitHub Issues](https://github.com/wojons/muster/issues)
2. Join [GitHub Discussions](https://github.com/wojons/muster/discussions)
3. Collect diagnostic info:

   ```bash
   openapi-cli version > diagnostics.txt
   openapi-cli config show > config.txt
   cat diagnostics.txt config.txt > support-request.txt
   ```

### Bug Reporting

When reporting bugs, include:

- OpenAPI CLI version (`openapi-cli --version`)
- Operating system and version
- Configuration (`openapi-cli config show`)
- Trace/Debug output with `--debug` flag
- Steps to reproduce the issue

## Common Gotchas

1. **YAML indentation**: Always use 2 spaces, never tabs
2. **Environment variables**: Use `MUSTER_` prefix
3. **File paths**: Use absolute paths or ensure current directory is correct
4. **Timeouts**: May need to increase for slow APIs
5. **Authentication**: Always test auth before using in scripts
6. **Caching**: Clear cache if spec changes don't appear

## Platform-Specific Issues

### Linux

**Library missing**:
```bash
# Error: libssl.so.1.1: cannot open shared object file
sudo apt-get install libssl1.1
```

### macOS

**Xcode Command Line Tools needed**:
```bash
xcode-select --install
```

### Windows

**PowerShell execution policy**:
```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
```
