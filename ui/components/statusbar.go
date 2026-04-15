package components

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"

	"github.com/iRootPro/glide/ui/styles"
)

// StatusBar is a single-line bar that shows a breadcrumb on the left and
// short help (keybindings for the current view) on the right.
type StatusBar struct {
	width      int
	breadcrumb []string
	help       []key.Binding
}

func NewStatusBar() StatusBar {
	return StatusBar{}
}

func (b StatusBar) WithWidth(w int) StatusBar {
	b.width = w
	return b
}

func (b StatusBar) WithBreadcrumb(crumbs []string) StatusBar {
	b.breadcrumb = crumbs
	return b
}

func (b StatusBar) WithHelp(bindings []key.Binding) StatusBar {
	b.help = bindings
	return b
}

func (b StatusBar) View() string {
	left := b.renderBreadcrumb()
	right := b.renderHelp()

	if b.width <= 0 {
		return styles.StatusBar.Render(left + "  " + right)
	}

	inner := b.width - styles.StatusBar.GetHorizontalFrameSize()
	if inner < 0 {
		inner = 0
	}
	space := inner - lipgloss.Width(left) - lipgloss.Width(right)
	if space < 1 {
		space = 1
	}
	return styles.StatusBar.Render(left + strings.Repeat(" ", space) + right)
}

func (b StatusBar) renderBreadcrumb() string {
	if len(b.breadcrumb) == 0 {
		return styles.Crumb.Render("glide")
	}
	parts := make([]string, 0, len(b.breadcrumb)*2)
	for i, c := range b.breadcrumb {
		if i > 0 {
			parts = append(parts, styles.CrumbSep.String())
		}
		parts = append(parts, styles.Crumb.Render(c))
	}
	return strings.Join(parts, "")
}

func (b StatusBar) renderHelp() string {
	var chunks []string
	for _, bd := range b.help {
		if !bd.Enabled() {
			continue
		}
		h := bd.Help()
		if h.Key == "" {
			continue
		}
		chunks = append(chunks, styles.HelpKey.Render(h.Key)+" "+styles.HelpDesc.Render(h.Desc))
	}
	return strings.Join(chunks, "  ")
}
