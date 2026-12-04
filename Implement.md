# Implementation Guidelines & Coding Standards

## 1. Go Stack & Approved Libraries
- **Go Version:** Go 1.23+
- **CLI Framework:** `github.com/spf13/cobra`
- **YAML Parser:** `gopkg.in/yaml.v3`
- **Container SDK:** `github.com/moby/moby/client` (`client.New(client.FromEnv)` with `PingOptions{NegotiateAPIVersion: true}`; note `github.com/docker/docker/client` was superseded by `github.com/moby/moby/client`)
- **Cloudflare SDK:** `github.com/cloudflare/cloudflare-go` (or direct `net/http` REST client to keep binary size small and avoid SDK breaking changes)
- **Terminal UI / Progress:** `github.com/charmbracelet/lipgloss` (minimal styling) or standard clean CLI output. Avoid heavy full-screen TUI loops in V1 so CI/CD and scripts remain clean.

## 2. Strict Rules & Guardrails
1. **Never Store Secrets in `mc.yaml`, `mc.lock`, or Container Labels:**
   - Read `CF_API_TOKEN` exclusively from environment variables (or `.env` via godotenv if present, ensuring `.env` is in `.gitignore`).
   - Store the generated RCON password exclusively in `.mc-data/server.properties` (permission `0600`) and read it from disk on `craftpod cmd` / `craftpod down`.
2. **Atomic File Operations:**
   - Download files to a temporary file inside `~/.craftpod/cache/tmp/<uuid>.part`, verify cryptographic hash (`sha256:<hex>` or `sha512:<hex>`), then atomically `os.Rename` into `~/.craftpod/cache/blobs/<algo>/<hex>.jar`.
   - Never overwrite active `.jar` files in `.mc-data/` while the container state is `running`.
3. **Context & Timeouts:**
   - Every network call (API resolution, Docker socket call, RCON command) must accept `context.Context`.
   - Set proper timeouts (e.g., 15s for metadata APIs, 5m for large JAR downloads, 30s for graceful shutdown).
4. **Actionable Error Messages:**
   - Wrap errors with context: `fmt.Errorf("resolving modrinth addon %q: %w", slug, err)`.
   - If Docker/Podman socket connection fails, print a clear hint telling the user which socket path was tried and how to start Docker Desktop or Podman Machine.

## 3. CLI Commands Specification (V1)
- `craftpod init` — Generates a starter `mc.yaml` and `.gitignore` (ignoring `.mc-data/` and `.env`).
- `craftpod lock` — Resolves `mc.yaml` against PaperMC/Fabric/Modrinth APIs and writes `mc.lock` without downloading JARs.
- `craftpod sync` — Ensures `mc.lock` exists, downloads missing artifacts to global cache, verifies hashes, and populates `.mc-data/` (`server.jar`, `plugins/` or `mods/`, `eula.txt`, `server.properties`).
- `craftpod up [-d]` — Runs `sync` if needed, allocates ports, starts the container via `RuntimeDriver`, runs `ExposeDriver`, and provisions DNS records via `DNSDriver`. Prints the final connection address and status.
- `craftpod down` — Removes DNS records, reads RCON credentials from `.mc-data/server.properties`, triggers graceful RCON `save-all flush` & `stop`, stops/removes the container, and releases exposed ports.
- `craftpod status` — Inspects container labels and runtime status, displaying uptime, local port, RCON port, and public domain.
- `craftpod logs [-f]` — Streams container stdout/stderr.
- `craftpod cmd "<command>"` — Reads RCON credentials from `.mc-data/server.properties`, executes a server command via the local RCON bridge, and prints the response.