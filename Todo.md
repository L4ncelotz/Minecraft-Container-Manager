# Project Roadmap & Task Tracker (`Todo.md`)

## Phase 0: Project Setup & Validation Spikes
- [x] Initialize Go module (`go mod init github.com/estellez/craftpod`) and folder structure (`cmd/craftpod`, `internal/...`).
- [x] Create `.gitignore` (ignore `.mc-data/`, `bin/`, `.env`, `*.exe`).
- [ ] **Spike 1 (Runtime):** Write a small test connecting to Docker/Podman socket on host and listing containers with `github.com/moby/moby/client` (`client.New(client.FromEnv)` + `PingOptions{NegotiateAPIVersion: true}`). *(Test written in `internal/runtime/spike_test.go`; pending Docker Desktop daemon start)*
- [x] **Spike 2 (Resolver):** Test fetching PaperMC latest build metadata and Modrinth version metadata with `<algo>:<hex>` hash verification. *(Verified via `internal/resolver/spike_test.go` using PaperMC Fill v3 + Modrinth v2)*

## Phase 1: Config, Lockfile & Content-Addressable Cache (`craftpod init`, `craftpod lock`, `craftpod sync`)
- [ ] Implement `internal/config/manifest.go` to parse and validate `mc.yaml`.
- [ ] Implement `internal/config/lockfile.go` to read and write `mc.lock` deterministically.
- [ ] Implement `internal/resolver/papermc.go` (Paper & Purpur API v2, returning `sha256:<hex>`).
- [ ] Implement `internal/resolver/modrinth.go` (Modrinth API v2, returning `sha512:<hex>`).
- [ ] Implement `internal/cache/store.go` (concurrent download to `~/.craftpod/cache/tmp/<uuid>.part`, hash verification, atomic move to `~/.craftpod/cache/blobs/<algo>/<hex>.jar`, copy to `.mc-data/`).
- [ ] Implement `.mc-data/` bootstrapper: auto-generate `eula.txt` and merge `[properties]` + auto-RCON settings into `.mc-data/server.properties` (`0600`).
- [ ] Wire up `craftpod init`, `craftpod lock`, and `craftpod sync` CLI commands.

## Phase 2: Container Runtime & RCON Lifecycle (`craftpod up`, `craftpod down`, `craftpod logs`, `craftpod cmd`)
- [ ] Implement Java image selector based on `mc_version` + Aikar's JVM flags generator.
- [ ] Implement `internal/runtime/docker.go` (pull image, create container with `craftpod.*` labels — no secrets, bind mount `.mc-data` -> `/data`, bind game port and localhost-only RCON port).
- [ ] Implement `internal/runtime/podman.go` (auto-detect Podman socket, handle rootless UID/SELinux `:Z` flags).
- [ ] Implement `internal/rcon/client.go` reading credentials from `.mc-data/server.properties` for sending commands and executing graceful shutdown (`save-all flush` -> `stop`).
- [ ] Wire up `craftpod up`, `craftpod down`, `craftpod status`, `craftpod logs -f`, and `craftpod cmd`.

## Phase 3: Network Expose & Cloudflare Integration
- [ ] Implement dynamic free host port allocator when `host_port: 0`.
- [ ] Implement `internal/network/direct.go` (`ExposeDriver`: detect public IPv4 via `https://api.ipify.org` with manual override and warn user if behind CGNAT/firewall).
- [ ] Implement `internal/network/cloudflare.go` (`DNSDriver`: read `CF_API_TOKEN`, create/update unproxied `A` record + `_minecraft._tcp` `SRV` record tagged with `managed-by-craftpod:<project>`).
- [ ] Hook `ExposeDriver` and `DNSDriver` into `craftpod up` (provision) and `craftpod down` (cleanup).
- [ ] Add prominent CLI warning reminding user that DNS `SRV` does not hide origin IP.

## Phase 4: Hardening & V1.1 Extensions
- [ ] Add `internal/resolver/fabric.go` for Fabric Server Launcher JAR resolution.
- [ ] Add `craftpod backup` command (RCON `save-off` -> `save-all flush` -> archive `.mc-data/world` to `.tar.zst` -> RCON `save-on`).
- [ ] Add `upnp` or `playit` sidecar `ExposeDriver` for CGNAT environments.
