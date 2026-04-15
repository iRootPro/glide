package api

import (
	"context"
	"fmt"

	gitlab "gitlab.com/gitlab-org/api/client-go"

	"github.com/iRootPro/glide/models"
)

// ListProjectsOptions controls pagination and scoping for ListProjects.
// Membership and Starred default to true when both are false — i.e. "projects
// the user has access to", matching the UX described in SPEC.md.
type ListProjectsOptions struct {
	Page       int64
	PerPage    int64
	Membership bool
	Starred    bool
	Search     string
}

// Page is a generic paginated result.
type Page[T any] struct {
	Items    []T
	NextPage int64 // 0 when there are no more pages
}

// ListProjects returns a page of projects accessible to the current user.
func (c *Client) ListProjects(ctx context.Context, opts ListProjectsOptions) (Page[models.Project], error) {
	membership := opts.Membership
	starred := opts.Starred
	if !membership && !starred {
		membership = true
	}

	perPage := opts.PerPage
	if perPage <= 0 {
		perPage = 20
	}
	page := opts.Page
	if page <= 0 {
		page = 1
	}

	glOpts := &gitlab.ListProjectsOptions{
		ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage},
		Membership:  gitlab.Ptr(membership),
		Starred:     gitlab.Ptr(starred),
		OrderBy:     gitlab.Ptr("last_activity_at"),
		Sort:        gitlab.Ptr("desc"),
	}
	if opts.Search != "" {
		glOpts.Search = gitlab.Ptr(opts.Search)
	}

	projects, resp, err := c.gl.Projects.ListProjects(glOpts, gitlab.WithContext(ctx))
	if err != nil {
		return Page[models.Project]{}, fmt.Errorf("list projects: %w", err)
	}

	out := make([]models.Project, 0, len(projects))
	for _, p := range projects {
		out = append(out, toDomainProject(p))
	}

	var next int64
	if resp != nil {
		next = resp.NextPage
	}
	return Page[models.Project]{Items: out, NextPage: next}, nil
}

// SearchProjects is a convenience wrapper around ListProjects with a query.
func (c *Client) SearchProjects(ctx context.Context, query string) ([]models.Project, error) {
	page, err := c.ListProjects(ctx, ListProjectsOptions{Search: query, PerPage: 50})
	if err != nil {
		return nil, err
	}
	return page.Items, nil
}

func toDomainProject(p *gitlab.Project) models.Project {
	dp := models.Project{
		ID:                p.ID,
		Name:              p.Name,
		PathWithNamespace: p.PathWithNamespace,
		DefaultBranch:     p.DefaultBranch,
		Stars:             int(p.StarCount),
		WebURL:            p.WebURL,
	}
	if p.Namespace != nil {
		dp.Namespace = p.Namespace.FullPath
	}
	if p.LastActivityAt != nil {
		dp.LastActivityAt = *p.LastActivityAt
	}
	return dp
}
