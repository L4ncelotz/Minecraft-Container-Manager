package runtime_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/moby/moby/client"
)

func TestSpikeRuntimeSocket(t *testing.T) {
	if os.Getenv("CRAFTPOD_RUN_SPIKES") != "1" {
		t.Skip("set CRAFTPOD_RUN_SPIKES=1 to run live container socket spike test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cli, err := client.New(client.FromEnv)
	if err != nil {
		t.Fatalf("create docker/podman client: %v", err)
	}
	defer cli.Close()

	ping, err := cli.Ping(ctx, client.PingOptions{NegotiateAPIVersion: true})
	if err != nil {
		t.Fatalf("ping container socket (%s): %v", cli.DaemonHost(), err)
	}
	t.Logf("Connected to container daemon host=%s api=%s os=%s",
		cli.DaemonHost(), ping.APIVersion, ping.OSType)

	result, err := cli.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		t.Fatalf("list containers: %v", err)
	}
	t.Logf("Found %d container(s)", len(result.Items))
	for _, c := range result.Items {
		shortID := c.ID
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}
		t.Logf("  id=%s image=%s state=%s names=%v", shortID, c.Image, c.State, c.Names)
	}
}
