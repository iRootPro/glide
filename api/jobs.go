package api

import (
	"context"
	"fmt"
	"io"

	gitlab "gitlab.com/gitlab-org/api/client-go"

	"github.com/iRootPro/glide/models"
)

// ListJobs returns all jobs of a pipeline in API order (GitLab returns them
// newest stage first). The view groups them by Stage.
func (c *Client) ListJobs(ctx context.Context, projectID, pipelineID int64) ([]models.Job, error) {
	opts := &gitlab.ListJobsOptions{
		ListOptions: gitlab.ListOptions{PerPage: 100},
	}
	jobs, _, err := c.gl.Jobs.ListPipelineJobs(projectID, pipelineID, opts, gitlab.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("list jobs for pipeline %d: %w", pipelineID, err)
	}

	out := make([]models.Job, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, jobToDomain(j))
	}
	return out, nil
}

// GetJob fetches a single job (including current status, used to decide when
// to stop follow-mode polling).
func (c *Client) GetJob(ctx context.Context, projectID, jobID int64) (models.Job, error) {
	j, _, err := c.gl.Jobs.GetJob(projectID, jobID, gitlab.WithContext(ctx))
	if err != nil {
		return models.Job{}, fmt.Errorf("get job %d: %w", jobID, err)
	}
	return jobToDomain(j), nil
}

// RetryJob retries a single job.
func (c *Client) RetryJob(ctx context.Context, projectID, jobID int64) error {
	_, _, err := c.gl.Jobs.RetryJob(projectID, jobID, gitlab.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("retry job %d: %w", jobID, err)
	}
	return nil
}

// CancelJob cancels a running job.
func (c *Client) CancelJob(ctx context.Context, projectID, jobID int64) error {
	_, _, err := c.gl.Jobs.CancelJob(projectID, jobID, gitlab.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("cancel job %d: %w", jobID, err)
	}
	return nil
}

// GetJobTrace fetches the full job log as a single string.
// The GitLab API returns the entire log on every request, so callers that
// want incremental updates must diff against their previous value themselves.
func (c *Client) GetJobTrace(ctx context.Context, projectID, jobID int64) (string, error) {
	reader, _, err := c.gl.Jobs.GetTraceFile(projectID, jobID, gitlab.WithContext(ctx))
	if err != nil {
		return "", fmt.Errorf("get trace for job %d: %w", jobID, err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("read trace for job %d: %w", jobID, err)
	}
	return string(data), nil
}

func jobToDomain(j *gitlab.Job) models.Job {
	dj := models.Job{
		ID:       j.ID,
		Name:     j.Name,
		Stage:    j.Stage,
		Status:   j.Status,
		Duration: j.Duration,
		Runner:   j.Runner.Description,
		WebURL:   j.WebURL,
	}
	if j.StartedAt != nil {
		dj.StartedAt = *j.StartedAt
	}
	if j.FinishedAt != nil {
		dj.FinishedAt = *j.FinishedAt
	}
	return dj
}
