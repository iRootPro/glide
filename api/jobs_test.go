package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const fixtureJobsList = `[
  {
    "id": 500,
    "name": "compile",
    "stage": "build",
    "status": "success",
    "duration": 12.3,
    "runner": {"id": 1, "description": "shared-runner-1"},
    "started_at": "2026-01-02T03:04:05Z",
    "finished_at": "2026-01-02T03:04:17Z",
    "web_url": "https://gitlab.example.com/acme/hello/-/jobs/500"
  },
  {
    "id": 501,
    "name": "lint",
    "stage": "test",
    "status": "running",
    "duration": 0,
    "runner": {"id": 2, "description": "shared-runner-2"}
  }
]`

func TestListJobsMapping(t *testing.T) {
	var gotPath string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, fixtureJobsList)
	})

	c := newTestClient(t, h)
	jobs, err := c.ListJobs(context.Background(), 7, 100)
	if err != nil {
		t.Fatalf("ListJobs: %v", err)
	}
	if gotPath != "/api/v4/projects/7/pipelines/100/jobs" {
		t.Errorf("path = %q", gotPath)
	}
	if len(jobs) != 2 {
		t.Fatalf("got %d jobs, want 2", len(jobs))
	}
	j0 := jobs[0]
	if j0.Name != "compile" || j0.Stage != "build" || j0.Status != "success" {
		t.Errorf("mapping: %+v", j0)
	}
	if j0.Runner != "shared-runner-1" {
		t.Errorf("Runner = %q", j0.Runner)
	}
	if j0.Duration != 12.3 {
		t.Errorf("Duration = %v", j0.Duration)
	}
	if j0.StartedAt.IsZero() || j0.FinishedAt.IsZero() {
		t.Errorf("timestamps not parsed: %+v", j0)
	}
}

func TestRetryAndCancelJob(t *testing.T) {
	calls := []string{}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id": 500, "status": "pending", "runner": {"id":0,"description":""}}`)
	})

	c := newTestClient(t, h)
	if err := c.RetryJob(context.Background(), 7, 500); err != nil {
		t.Fatal(err)
	}
	if err := c.CancelJob(context.Background(), 7, 500); err != nil {
		t.Fatal(err)
	}

	joined := strings.Join(calls, ", ")
	if !strings.Contains(joined, "POST /api/v4/projects/7/jobs/500/retry") {
		t.Errorf("retry not called: %s", joined)
	}
	if !strings.Contains(joined, "POST /api/v4/projects/7/jobs/500/cancel") {
		t.Errorf("cancel not called: %s", joined)
	}
}

func TestGetJobTrace(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v4/projects/7/jobs/500/trace" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "line 1\nline 2\nline 3\n")
	})

	c := newTestClient(t, h)
	trace, err := c.GetJobTrace(context.Background(), 7, 500)
	if err != nil {
		t.Fatalf("GetJobTrace: %v", err)
	}
	if !strings.Contains(trace, "line 2") {
		t.Errorf("trace missing content: %q", trace)
	}
}

// Ensure that a subsequent trace fetch returning a longer payload is the
// full string (not a delta) — view layer is responsible for diffing.
func TestGetJobTraceIsFullEachCall(t *testing.T) {
	calls := 0
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			fmt.Fprint(w, "line 1\nline 2\n")
		} else {
			fmt.Fprint(w, "line 1\nline 2\nline 3\nline 4\n")
		}
	})

	c := newTestClient(t, h)
	first, err := c.GetJobTrace(context.Background(), 7, 500)
	if err != nil {
		t.Fatal(err)
	}
	second, err := c.GetJobTrace(context.Background(), 7, 500)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(second, first) {
		t.Errorf("second fetch should be a superset of first\nfirst:  %q\nsecond: %q", first, second)
	}
	if len(second) <= len(first) {
		t.Errorf("second should be longer: %d vs %d", len(second), len(first))
	}
}
