package components

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/key"
)

func TestStatusBarRendersBreadcrumb(t *testing.T) {
	bar := NewStatusBar().
		WithWidth(80).
		WithBreadcrumb([]string{"Projects", "acme/hello", "Pipelines"})

	out := bar.View()
	for _, crumb := range []string{"Projects", "acme/hello", "Pipelines"} {
		if !strings.Contains(out, crumb) {
			t.Errorf("breadcrumb %q missing from output:\n%s", crumb, out)
		}
	}
}

func TestStatusBarRendersHelpBindings(t *testing.T) {
	bindings := []key.Binding{
		key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	}
	bar := NewStatusBar().WithWidth(80).WithHelp(bindings)

	out := bar.View()
	if !strings.Contains(out, "r") || !strings.Contains(out, "refresh") {
		t.Errorf("r/refresh missing: %s", out)
	}
	if !strings.Contains(out, "?") || !strings.Contains(out, "help") {
		t.Errorf("?/help missing: %s", out)
	}
}

func TestStatusBarDefaultBreadcrumb(t *testing.T) {
	out := NewStatusBar().WithWidth(40).View()
	if !strings.Contains(out, "glide") {
		t.Errorf("expected default 'glide' breadcrumb, got: %s", out)
	}
}
