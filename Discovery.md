# Technical Discovery & Edge Cases

## 1. Docker vs Podman Socket & Permission Quirks
- **Socket Locations:**
  - Windows Docker Desktop: `npipe:////./pipe/docker_engine`
  - Windows Podman Machine: `npipe:////./pipe/podman-machine-default` (or via `DOCKER_HOST`)
  - Linux Docker: `unix:///var/run/docker.sock`
  - Linux Rootless Podman: `unix:///run/user/$UID/podman/podman.sock`
- **SELinux & UID Mapping (Linux Podman):**
  - Rootless Podman on Fedora/RHEL with SELinux enabled will fail to write to bind-mounted host folders unless the mount carries the `:Z` relabel option.
  - `PodmanDriver` must automatically append `:Z` on Linux when SELinux is enforcing, and run the container with matching UID/GID or `--userns=keep-id` equivalent in HostConfig.
- **Bind Mount Path Normalization (Windows):**
  - Convert Windows backslashes (`F:\Minecraft Container Manager\.mc-data`) using `filepath.Abs` and verify compatibility with WSL2 backend mounts.
- **Moby Go Client SDK (`github.com/moby/moby/client v0.6.3`):**
  - `github.com/docker/docker/client` now redirects module identity to `github.com/moby/moby/client`.
  - Initialize with `client.New(client.FromEnv)` and call `cli.Ping(ctx, client.PingOptions{NegotiateAPIVersion: true})` for API version negotiation; `ContainerList` returns `ContainerListResult{Items}` using `client.ContainerListOptions{All: true}`.

## 2. External APIs & Hash Verification
- **PaperMC Fill v3 API (`https://fill.papermc.io/v3/projects/paper`):**
  - **Important (2026):** Legacy `api.papermc.io/v2` returns `410 Gone`. Must use Fill v3 (`https://fill.papermc.io/v3/projects/{project}/versions/{version}` -> `/builds/{build}`) and include an identifying `User-Agent` header.
  - Build response returns `downloads["server:default"].name`, `url`, and `checksums.sha256` (mapped to `sha256:<hex>`).
- **Modrinth API v2 (`https://api.modrinth.com/v2/project/{slug}/version`):**
  - Filter query params: `loaders=["paper"]` (or `"fabric"`) and `game_versions=["1.21.1"]`.
  - Returns `hashes.sha512` and `hashes.sha1` (does NOT return `sha256` directly in the JSON).
  - **Solution:** Store a unified `hash` string in `<algo>:<hex>` format (e.g., `sha256:<hex>` for PaperMC and `sha512:<hex>` for Modrinth) across `mc.yaml`, `mc.lock`, `ResolvedArtifact.Hash`, and `~/.craftpod/cache/blobs/<algo>/<hex>.jar`.
- **Java Version Matrix:**
  - MC 1.20.5+ -> Java 21 (`eclipse-temurin:21-jre-alpine`)
  - MC 1.18 - 1.20.4 -> Java 17 (`eclipse-temurin:17-jre-alpine`)
  - MC 1.17 -> Java 16 (`eclipse-temurin:16-jre-alpine`)
  - MC 1.16.5 and below -> Java 8 (`eclipse-temurin:8-jre-alpine`)

## 3. Cloudflare SRV Record Mechanics
- **DNS-Only Requirement:**
  - The `A` record created for a Minecraft host **MUST** have `proxied: false` (grey cloud). Cloudflare's default HTTP proxy drops raw TCP traffic on arbitrary ports.
- **SRV Record Payload Structure (Cloudflare API v4):**
  - Type: `SRV`
  - Name: `_minecraft._tcp.<subdomain>.<zone>` (e.g., `_minecraft._tcp.smp.example.com`)
  - Data object:
    ```json
    {
      "service": "_minecraft",
      "proto": "_tcp",
      "name": "smp.example.com",
      "priority": 0,
      "weight": 5,
      "port": 34120,
      "target": "node-ip.smp.example.com"
    }
    ```
- **Cleanup Strategy:**
  - Tag managed Cloudflare DNS records with `comment: "managed-by-craftpod:<project_name>"` so `craftpod down` can query and delete only the exact records it created without touching user records.

## 4. RCON & Safe Server Shutdown
- **Why Internal RCON:**
  - Sending `stop` via Docker stdin attach can silently fail if stdin isn't properly attached or buffered.
  - `craftpod` automatically injects `enable-rcon=true`, `rcon.port=25575`, and a randomly generated `rcon.password` into `.mc-data/server.properties` (file mode `0600`) before container boot. Never store the RCON password in container labels (`craftpod.*`).
  - The RCON port is bound strictly to `127.0.0.1:<random_port>` on the host so it is never exposed to the public internet.
  - On `craftpod cmd` and `craftpod down`, read the RCON password from `.mc-data/server.properties` on the host, connect via `127.0.0.1:<rcon_port>`, and for shutdown execute `save-all flush` -> `stop` -> wait up to 30s for container exit before forcing container stop.