package kv

import "context"

type Config struct {
}

type Client struct {
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	// Not implemented yet
	return &Client{}, nil
}

func (kv *Client) Startup() error {
	return nil
}

func (kv *Client) Shutdown() error {
	return nil
}
