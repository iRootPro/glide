package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// fixtureProjectsPage1 is a two-item GitLab /projects response.
const fixtureProjectsPage1 = `[
  {
    "id": 1,
    "name": "hello",
    "path_with_namespace": "acme/hello",
    "default_branch": "main",
    "star_count": 42,
    "web_url": "https://gitlab.example.com/acme/hello",
    "last_activity_at": "2026-01-02T03:04:05Z",
    "namespace": {"id": 10, "full_path": "acme"}
  },
  {
    "id": 2,
    "name": "world",
    "path_with_namespace": "acme/world",
    "default_branch": "master",
    "star_count": 0,
    "web_url": "https://gitlab.example.com/acme/world",
    "namespace": {"id": 10, "full_path": "acme"}
  }
]`

// newTestClient spins up an httptest.Server with the given handler and returns
// a Client pointing at it.
func newTestClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	c, err := newWithBaseURL("test-token", srv.URL, gitlab.WithCustomRetryMax(0))
	if err != nil {
		t.Fatalf("newWithBaseURL: %v", err)
	}
	return c
}

func TestListProjectsMappingAndDefaults(t *testing.T) {
	var gotQuery url.Values
	var gotAuth string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v4/projects" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		gotQuery = r.URL.Query()
		gotAuth = r.Header.Get("PRIVATE-TOKEN")
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Next-Page", "2")
		fmt.Fprint(w, fixtureProjectsPage1)
	})

	c := newTestClient(t, h)
	page, err := c.ListProjects(context.Background(), ListProjectsOptions{})
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}

	if gotAuth != "test-token" {
		t.Errorf("PRIVATE-TOKEN header = %q, want test-token", gotAuth)
	}
	if got := gotQuery.Get("membership"); got != "true" {
		t.Errorf("membership default = %q, want true", got)
	}
	if got := gotQuery.Get("per_page"); got != "20" {
		t.Errorf("per_page default = %q, want 20", got)
	}
	if got := gotQuery.Get("order_by"); got != "last_activity_at" {
		t.Errorf("order_by = %q", got)
	}

	if len(page.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(page.Items))
	}
	if page.NextPage != 2 {
		t.Errorf("NextPage = %d, want 2", page.NextPage)
	}

	p0 := page.Items[0]
	if p0.ID != 1 || p0.Name != "hello" || p0.PathWithNamespace != "acme/hello" {
		t.Errorf("mapping: got %+v", p0)
	}
	if p0.Namespace != "acme" {
		t.Errorf("Namespace = %q, want acme", p0.Namespace)
	}
	if p0.DefaultBranch != "main" || p0.Stars != 42 {
		t.Errorf("DefaultBranch/Stars mapping: %+v", p0)
	}
	if p0.LastActivityAt.IsZero() {
		t.Errorf("LastActivityAt not parsed")
	}
}

func TestListProjectsRespectsPagination(t *testing.T) {
	var gotQuery url.Values
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[]`)
	})

	c := newTestClient(t, h)
	_, err := c.ListProjects(context.Background(), ListProjectsOptions{Page: 3, PerPage: 50})
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	if gotQuery.Get("page") != "3" {
		t.Errorf("page = %q, want 3", gotQuery.Get("page"))
	}
	if gotQuery.Get("per_page") != "50" {
		t.Errorf("per_page = %q, want 50", gotQuery.Get("per_page"))
	}
}

func TestSearchProjectsPassesQuery(t *testing.T) {
	var gotQuery url.Values
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[]`)
	})

	c := newTestClient(t, h)
	if _, err := c.SearchProjects(context.Background(), "hello"); err != nil {
		t.Fatal(err)
	}
	if gotQuery.Get("search") != "hello" {
		t.Errorf("search = %q, want hello", gotQuery.Get("search"))
	}
}

func TestListProjectsUnauthorized(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"message": "401 Unauthorized"}`)
	})

	c := newTestClient(t, h)
	_, err := c.ListProjects(context.Background(), ListProjectsOptions{})
	if err == nil {
		t.Fatal("expected error on 401")
	}
}

func TestListProjectsServerError(t *testing.T) {
	calls := 0
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"message": "boom"}`)
	})

	c := newTestClient(t, h)
	_, err := c.ListProjects(context.Background(), ListProjectsOptions{})
	if err == nil {
		t.Fatal("expected error on 500")
	}
	// sanity check: client should have been called at least once (retries are fine)
	if calls < 1 {
		t.Errorf("handler called %d times", calls)
	}
}

// Guard: an empty server response must give NextPage=0, not the previous page.
func TestListProjectsNoNextPageHeader(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[]`)
	})

	c := newTestClient(t, h)
	page, err := c.ListProjects(context.Background(), ListProjectsOptions{Page: 5})
	if err != nil {
		t.Fatal(err)
	}
	if page.NextPage != 0 {
		t.Errorf("NextPage = %d, want 0", page.NextPage)
	}
}

