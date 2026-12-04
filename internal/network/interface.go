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
