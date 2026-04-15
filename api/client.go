package api

import (
	"fmt"

	gitlab "gitlab.com/gitlab-org/api/client-go"

	"github.com/iRootPro/glide/config"
)

const userAgent = "glide/0.1 (+https://github.com/iRootPro/glide)"

// Client is a thin wrapper around the official GitLab API client so that we
// can swap implementations in tests and keep domain types out of go-gitlab.
type Client struct {
	gl *gitlab.Client
}

// New constructs a Client from a validated config.
func New(cfg *config.Config) (*Client, error) {
	return newWithBaseURL(cfg.Token, cfg.GitlabURL)
}

func newWithBaseURL(token, baseURL string, extra ...gitlab.ClientOptionFunc) (*Client, error) {
	opts := []gitlab.ClientOptionFunc{
		gitlab.WithBaseURL(baseURL),
		gitlab.WithUserAgent(userAgent),
	}
	opts = append(opts, extra...)

	gl, err := gitlab.NewClient(token, opts...)
	if err != nil {
		return nil, fmt.Errorf("init gitlab client: %w", err)
	}
	return &Client{gl: gl}, nil
}
