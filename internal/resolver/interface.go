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
