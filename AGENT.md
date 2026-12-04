# AI Agent Instructions (`AGENT.md`)

You are working on **`craftpod`** — a declarative, stateless single-binary CLI orchestrator written in Go (1.23+) supporting Docker/Podman, deterministic lockfiles (`mc.yaml` -> `mc.lock`), and automated Cloudflare SRV / network exposure.

## 1. Context Map (Read Before Acting)
Do not guess architecture or invent patterns. Consult these files based on your current task:
- **`Design.md`** — Source of truth for directory structure, `mc.yaml` / `mc.lock` schemas, and core Go interfaces (`RuntimeDriver`, `SoftwareResolver`, `AddonSource`, `ExposeDriver`, `DNSDriver`).
- **`Discovery.md`** — Critical edge cases, Docker/Podman socket quirks, SELinux `:Z` rules, Modrinth SHA-512 vs SHA-256 handling, RCON lifecycle, and Cloudflare SRV record formatting.
- **`Implement.md`** — Approved Go dependencies, atomic file operation rules, CLI command specifications, and error-handling guardrails.
- **`Todo.md`** — Current development phase and task checklist.

## 2. Agent Execution Loop
For every task assigned to you:
1. **Check State:** Read `Todo.md` to identify the active phase and current uncompleted task.
2. **Verify Specs:** Check the corresponding interface or rule in `Design.md` and `Discovery.md`.
3. **Implement Incrementally:** Write clean, idiomatic Go code for one component or package at a time.
4. **Verify Compilation & Tests:** Run `go build ./...` and `go test ./...` after every change. Fix any compiler or linter errors immediately before moving on.
5. **Update Progress:** Mark completed items `[x]` in `Todo.md` and record any newly discovered API/OS quirks in `Discovery.md`.

## 3. Essential Commands
- **Build binary:** `go build -o bin/craftpod.exe ./cmd/craftpod` (Windows) or `go build -o bin/craftpod ./cmd/craftpod` (Linux)
- **Run all tests:** `go test -v -race ./...`
- **Tidy dependencies:** `go mod tidy`
- **Format & Vet:** `gofmt -s -w . && go vet ./...`

## 4. Non-Negotiable Constraints
- **No External Database:** Never introduce SQLite or external databases. State lives strictly in `mc.lock` and Docker/Podman container labels (`craftpod.*`).
- **No Secrets in Config/Git/Labels:** Never write API keys or RCON passwords into `mc.yaml`, `mc.lock`, or Docker/Podman container labels (`craftpod.*`). Read `CF_API_TOKEN` exclusively from environment variables, and store the generated RCON password solely in `.mc-data/server.properties` (`0600`).
- **No In-Place Live Overwrites:** Always download to `~/.craftpod/cache/tmp/<uuid>.part`, verify cryptographic hashes first (`~/.craftpod/cache/blobs/<algo>/<hex>.jar`), and never overwrite active `.jar` files in `.mc-data/` while the container is running.
- **Interface Boundaries:** Keep `internal/orchestrator` decoupled from concrete implementations. All external calls (Docker, Podman, PaperMC, Modrinth, Cloudflare) must go through the interfaces defined in `Design.md`.