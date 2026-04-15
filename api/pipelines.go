package api

import (
	"context"
	"fmt"

	gitlab "gitlab.com/gitlab-org/api/client-go"

	"github.com/iRootPro/glide/models"
)

type ListPipelinesOptions struct {
	Page    int64
	PerPage int64
	Status  string // optional: "running", "success", "failed", ...
	Ref     string // optional: filter by branch/tag
}

// ListPipelines returns a page of pipelines for a project.
func (c *Client) ListPipelines(ctx context.Context, projectID int64, opts ListPipelinesOptions) (Page[models.Pipeline], error) {
	perPage := opts.PerPage
	if perPage <= 0 {
		perPage = 30
	}
	page := opts.Page
	if page <= 0 {
		page = 1
	}

	glOpts := &gitlab.ListProjectPipelinesOptions{
		ListOptions: gitlab.ListOptions{Page: page, PerPage: perPage},
		OrderBy:     gitlab.Ptr("id"),
		Sort:        gitlab.Ptr("desc"),
	}
	if opts.Status != "" {
		glOpts.Status = gitlab.Ptr(gitlab.BuildStateValue(opts.Status))
	}
	if opts.Ref != "" {
		glOpts.Ref = gitlab.Ptr(opts.Ref)
	}

	pipelines, resp, err := c.gl.Pipelines.ListProjectPipelines(projectID, glOpts, gitlab.WithContext(ctx))
	if err != nil {
		return Page[models.Pipeline]{}, fmt.Errorf("list pipelines: %w", err)
	}

	out := make([]models.Pipeline, 0, len(pipelines))
	for _, p := range pipelines {
		out = append(out, pipelineInfoToDomain(p))
	}

	var next int64
	if resp != nil {
		next = resp.NextPage
	}
	return Page[models.Pipeline]{Items: out, NextPage: next}, nil
}

// GetPipeline fetches full details (including user and duration) for a pipeline.
func (c *Client) GetPipeline(ctx context.Context, projectID, pipelineID int64) (models.Pipeline, error) {
	p, _, err := c.gl.Pipelines.GetPipeline(projectID, pipelineID, gitlab.WithContext(ctx))
	if err != nil {
		return models.Pipeline{}, fmt.Errorf("get pipeline %d: %w", pipelineID, err)
	}
	return pipelineToDomain(p), nil
}

// RunPipeline creates a new pipeline on the given ref with optional CI variables.
func (c *Client) RunPipeline(ctx context.Context, projectID int64, ref string, vars map[string]string) (models.Pipeline, error) {
	opt := &gitlab.CreatePipelineOptions{Ref: gitlab.Ptr(ref)}
	if len(vars) > 0 {
		pvs := make([]*gitlab.PipelineVariableOptions, 0, len(vars))
		for k, v := range vars {
			pvs = append(pvs, &gitlab.PipelineVariableOptions{
				Key:   gitlab.Ptr(k),
				Value: gitlab.Ptr(v),
			})
		}
		opt.Variables = &pvs
	}

	p, _, err := c.gl.Pipelines.CreatePipeline(projectID, opt, gitlab.WithContext(ctx))
	if err != nil {
		return models.Pipeline{}, fmt.Errorf("run pipeline on %s: %w", ref, err)
	}
	return pipelineToDomain(p), nil
}

// RetryPipeline retries a failed pipeline.
func (c *Client) RetryPipeline(ctx context.Context, projectID, pipelineID int64) error {
	_, _, err := c.gl.Pipelines.RetryPipelineBuild(projectID, pipelineID, gitlab.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("retry pipeline %d: %w", pipelineID, err)
	}
	return nil
}

// CancelPipeline cancels a running pipeline.
func (c *Client) CancelPipeline(ctx context.Context, projectID, pipelineID int64) error {
	_, _, err := c.gl.Pipelines.CancelPipelineBuild(projectID, pipelineID, gitlab.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("cancel pipeline %d: %w", pipelineID, err)
	}
	return nil
}

func pipelineInfoToDomain(p *gitlab.PipelineInfo) models.Pipeline {
	dp := models.Pipeline{
		ID:        p.ID,
		IID:       p.IID,
		ProjectID: p.ProjectID,
		Status:    p.Status,
		Ref:       p.Ref,
		Source:    p.Source,
		SHA:       p.SHA,
		WebURL:    p.WebURL,
	}
	if p.CreatedAt != nil {
		dp.CreatedAt = *p.CreatedAt
	}
	if p.UpdatedAt != nil {
		dp.UpdatedAt = *p.UpdatedAt
	}
	return dp
}

func pipelineToDomain(p *gitlab.Pipeline) models.Pipeline {
	dp := models.Pipeline{
		ID:        p.ID,
		IID:       p.IID,
		ProjectID: p.ProjectID,
		Status:    p.Status,
		Ref:       p.Ref,
		Source:    string(p.Source),
		SHA:       p.SHA,
		WebURL:    p.WebURL,
		Duration:  p.Duration,
	}
	if p.CreatedAt != nil {
		dp.CreatedAt = *p.CreatedAt
	}
	if p.UpdatedAt != nil {
		dp.UpdatedAt = *p.UpdatedAt
	}
	if p.User != nil {
		dp.Author = p.User.Username
	}
	return dp
}
