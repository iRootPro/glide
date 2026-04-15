package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const fixturePipelinesList = `[
  {
    "id": 100,
    "iid": 10,
    "project_id": 7,
    "status": "running",
    "source": "push",
    "ref": "main",
    "sha": "abc123",
    "web_url": "https://gitlab.example.com/acme/hello/-/pipelines/100",
    "created_at": "2026-01-02T03:04:05Z",
    "updated_at": "2026-01-02T03:04:06Z"
  },
  {
    "id": 99,
    "iid": 9,
    "project_id": 7,
    "status": "success",
    "source": "push",
    "ref": "feature/x",
    "sha": "def456",
    "web_url": "https://gitlab.example.com/acme/hello/-/pipelines/99",
    "created_at": "2026-01-02T02:00:00Z",
    "updated_at": "2026-01-02T02:10:00Z"
  }
]`

const fixturePipelineDetail = `{
  "id": 100,
  "iid": 10,
  "project_id": 7,
  "status": "running",
  "source": "push",
  "ref": "main",
  "sha": "abc123",
  "web_url": "https://gitlab.example.com/acme/hello/-/pipelines/100",
  "duration": 42,
  "user": {"id": 1, "username": "alice"},
  "created_at": "2026-01-02T03:04:05Z"
}`

func TestListPipelinesMapping(t *testing.T) {
	var gotPath string
	var gotQuery url.Values
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Next-Page", "2")
		fmt.Fprint(w, fixturePipelinesList)
	})

	c := newTestClient(t, h)
	page, err := c.ListPipelines(context.Background(), 7, ListPipelinesOptions{})
	if err != nil {
		t.Fatalf("ListPipelines: %v", err)
	}

	if gotPath != "/api/v4/projects/7/pipelines" {
		t.Errorf("path = %q", gotPath)
	}
	if got := gotQuery.Get("per_page"); got != "30" {
		t.Errorf("per_page default = %q, want 30", got)
	}
	if gotQuery.Get("order_by") != "id" || gotQuery.Get("sort") != "desc" {
		t.Errorf("order_by/sort = %q/%q", gotQuery.Get("order_by"), gotQuery.Get("sort"))
	}

	if len(page.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(page.Items))
	}
	if page.NextPage != 2 {
		t.Errorf("NextPage = %d", page.NextPage)
	}

	p0 := page.Items[0]
	if p0.ID != 100 || p0.Status != "running" || p0.Ref != "main" {
		t.Errorf("mapping: %+v", p0)
	}
	if p0.CreatedAt.IsZero() {
		t.Error("CreatedAt not parsed")
	}
}

func TestListPipelinesStatusFilter(t *testing.T) {
	var gotQuery url.Values
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[]`)
	})

	c := newTestClient(t, h)
	_, err := c.ListPipelines(context.Background(), 7, ListPipelinesOptions{Status: "failed", Ref: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if gotQuery.Get("status") != "failed" {
		t.Errorf("status = %q", gotQuery.Get("status"))
	}
	if gotQuery.Get("ref") != "main" {
		t.Errorf("ref = %q", gotQuery.Get("ref"))
	}
}

func TestGetPipelineMapping(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v4/projects/7/pipelines/100" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, fixturePipelineDetail)
	})

	c := newTestClient(t, h)
	p, err := c.GetPipeline(context.Background(), 7, 100)
	if err != nil {
		t.Fatalf("GetPipeline: %v", err)
	}
	if p.Author != "alice" {
		t.Errorf("Author = %q, want alice", p.Author)
	}
	if p.Duration != 42 {
		t.Errorf("Duration = %d, want 42", p.Duration)
	}
}

func TestRunPipelineSendsRefAndVariables(t *testing.T) {
	var gotMethod string
	var gotBody map[string]any
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, fixturePipelineDetail)
	})

	c := newTestClient(t, h)
	_, err := c.RunPipeline(context.Background(), 7, "main", map[string]string{"FOO": "bar"})
	if err != nil {
		t.Fatalf("RunPipeline: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotBody["ref"] != "main" {
		t.Errorf("ref = %v, want main", gotBody["ref"])
	}
	rawVars, ok := gotBody["variables"].([]any)
	if !ok || len(rawVars) != 1 {
		t.Fatalf("variables = %v", gotBody["variables"])
	}
	v0 := rawVars[0].(map[string]any)
	if v0["key"] != "FOO" || v0["value"] != "bar" {
		t.Errorf("var = %v", v0)
	}
}

func TestRetryAndCancelPipeline(t *testing.T) {
	calls := []string{}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, fixturePipelineDetail)
	})

	c := newTestClient(t, h)
	if err := c.RetryPipeline(context.Background(), 7, 100); err != nil {
		t.Fatal(err)
	}
	if err := c.CancelPipeline(context.Background(), 7, 100); err != nil {
		t.Fatal(err)
	}

	joined := strings.Join(calls, ", ")
	if !strings.Contains(joined, "POST /api/v4/projects/7/pipelines/100/retry") {
		t.Errorf("retry not called: %s", joined)
	}
	if !strings.Contains(joined, "POST /api/v4/projects/7/pipelines/100/cancel") {
		t.Errorf("cancel not called: %s", joined)
	}
}
