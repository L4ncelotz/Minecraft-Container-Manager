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
