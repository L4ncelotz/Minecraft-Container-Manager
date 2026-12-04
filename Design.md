# Design & Architecture: `craftpod`

## 1. Overview
`craftpod` is a declarative, single-binary CLI orchestrator for Minecraft servers written in Go. It manages server runtimes (Docker/Podman), deterministic package resolution (`mc.yaml` -> `mc.lock`), and automated public network routing (Expose drivers + Cloudflare DNS `A` and `SRV` records) without requiring an external database.

## 2. Core Principles
- **Stateless Database (Container Labels as State):** No SQLite or external DB. Non-secret runtime states, project IDs, and allocated ports are stored directly in Docker/Podman container labels (`craftpod.*`). RCON passwords are never stored in container labels; they live exclusively in `.mc-data/server.properties` (`0600`).
- **Global Content-Addressable Cache:** All server JARs, plugins, and mods are downloaded to `~/.craftpod/cache/tmp/<uuid>.part`, verified against their cryptographic hash (`<algo>:<hex>`), atomically moved to `~/.craftpod/cache/blobs/<algo>/<hex>.jar`, and copied to the project's `.mc-data/` directory.
- **Pluggable Drivers:** Core orchestration communicates strictly through Go interfaces (`RuntimeDriver`, `SoftwareResolver`, `AddonSource`, `ExposeDriver`, `DNSDriver`).
- **Safe Lifecycle Updates:** Updates are staged in cache first. File replacements in `.mc-data/` only occur when the server is stopped or after a graceful RCON shutdown (`save-all flush` -> `stop`).

## 3. Project Directory Layout
```text
craftpod/
├── cmd/
│   └── craftpod/
│       └── main.go              # CLI entrypoint (Cobra)
├── internal/
│   ├── config/
│   │   ├── manifest.go          # mc.yaml parser & validation
│   │   └── lockfile.go          # mc.lock reader/writer
│   ├── cache/
│   │   └── store.go             # Content-addressable download cache (sha256/sha512)
│   ├── resolver/
│   │   ├── interface.go         # SoftwareResolver & AddonSource interfaces
│   │   ├── papermc.go           # Paper & Purpur API v2 client
│   │   ├── fabric.go            # Fabric Meta API client
│   │   └── modrinth.go          # Modrinth API v2 client
│   ├── runtime/
│   │   ├── interface.go         # RuntimeDriver interface
│   │   ├── docker.go            # Docker Engine SDK implementation
│   │   └── podman.go            # Podman rootless/SELinux wrapper
│   ├── network/
│   │   ├── interface.go         # ExposeDriver & DNSDriver interfaces
│   │   ├── direct.go            # Public IP detection & host port allocation
│   │   └── cloudflare.go        # Cloudflare A + SRV record provisioning
│   ├── rcon/
│   │   └── client.go            # Internal RCON client for graceful stop/backup
│   └── orchestrator/
│       └── engine.go            # Coordinates Sync -> Up -> Expose -> DNS
├── go.mod
├── AGENT.md
├── Design.md
├── Discovery.md
├── Implement.md
└── Todo.md
```

## 4. Declarative Schemas

### `mc.yaml` (User Intent - Committed to Git)
```yaml
version: "1"
server:
  name: "continental-smp"
  software: "paper"          # paper | purpur | fabric
  mc_version: "1.21.1"
  memory: "6G"
  jvm_preset: "aikar"        # aikar | none
  eula: true

runtime:
  engine: "auto"             # auto | docker | podman
  host_port: 0               # 0 = auto-allocate free host port, or explicit e.g. 25565
  restart_policy: "unless-stopped"

network:
  expose: "direct"           # local | direct | upnp | playit
  dns:
    provider: "cloudflare"   # none | cloudflare (Requires CF_API_TOKEN env)
    zone: "example.com"
    domain: "smp.example.com"

properties:
  online-mode: true
  view-distance: 10
  simulation-distance: 8
  motd: "Managed by craftpod"

addons:
  - source: "modrinth"
    slug: "chunky"
    version: "latest"
  - source: "modrinth"
    slug: "spark"
    version: "latest"
  - source: "url"
    name: "custom-plugin"
    url: "https://example.com/plugin.jar"
    hash: "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
```

### `mc.lock` (Deterministic State - Auto-generated JSON)
```json
{
  "lock_version": 1,
  "generated_at": "2026-11-19T00:00:00Z",
  "server": {
    "software": "paper",
    "mc_version": "1.21.1",
    "build": "119",
    "java_tag": "eclipse-temurin:21-jre-alpine",
    "download_url": "https://api.papermc.io/v2/projects/paper/versions/1.21.1/builds/119/downloads/paper-1.21.1-119.jar",
    "hash": "sha256:..."
  },
  "addons": [
    {
      "slug": "chunky",
      "source": "modrinth",
      "version_id": "1.4.16",
      "filename": "Chunky-1.4.16.jar",
      "download_url": "https://cdn.modrinth.com/data/...",
      "hash": "sha512:..."
    }
  ]
}
```

## 5. Core Go Interfaces

```go
package resolver

import "context"

type ResolvedArtifact struct {
    Name        string
    Version     string
    Filename    string
    DownloadURL string
    Hash        string // Format: "<algo>:<hex>", e.g. "sha256:..." or "sha512:..."
}

type SoftwareResolver interface {
    ResolveServer(ctx context.Context, mcVersion string, build string) (*ResolvedArtifact, error)
}

type AddonSource interface {
    ResolveAddon(ctx context.Context, slug string, mcVersion string, loader string, versionConstraint string) (*ResolvedArtifact, error)
}
```

```go
package runtime

import (
    "context"
    "io"
)

type ContainerSpec struct {
    ProjectName string
    Image       string
    MemoryLimit int64
    Command     []string
    Env         map[string]string
    Labels      map[string]string
    DataDir     string // Host path to .mc-data
    HostPort    int    // Bound to 25565/tcp in container
    RCONPort    int    // Bound to 127.0.0.1:RCONPort -> 25575/tcp
}

type ContainerStatus struct {
    ID       string
    State    string // running, exited, missing
    HostPort int
    RCONPort int
    Labels   map[string]string
}

type RuntimeDriver interface {
    Name() string
    EnsureImage(ctx context.Context, image string) error
    Up(ctx context.Context, spec ContainerSpec) (*ContainerStatus, error)
    Down(ctx context.Context, projectName string) error
    Status(ctx context.Context, projectName string) (*ContainerStatus, error)
    StreamLogs(ctx context.Context, projectName string, follow bool, out io.Writer) error
}
```

```go
package network

import "context"

type Endpoint struct {
    PublicIP   string
    PublicPort int
    Hostname   string // Used if tunnel provides a hostname instead of raw IP
}

type ExposeDriver interface {
    Expose(ctx context.Context, localPort int) (*Endpoint, error)
    Unexpose(ctx context.Context, localPort int) error
}

type DNSDriver interface {
    Publish(ctx context.Context, zone string, domain string, ep Endpoint) error
    Unpublish(ctx context.Context, zone string, domain string) error
}
```
