package views

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/iRootPro/glide/ui/styles"
)

// placeholderView is a temporary screen used during staged development — it
// lets navigation work before the next view is implemented.
type placeholderView struct {
	title string
	body  string
}

// NewPlaceholder returns a placeholder view, typically pushed via PushCmd.
func NewPlaceholder(title, body string) View {
	return &placeholderView{title: title, body: body}
}

func (p *placeholderView) Init() tea.Cmd { return nil }

func (p *placeholderView) Update(msg tea.Msg) (View, tea.Cmd) {
	return p, nil
}

func (p *placeholderView) View(width, height int) string {
	style := lipgloss.NewStyle().
		Foreground(styles.ColorMuted).
		Padding(2, 4).
		Width(width).
		Height(height)
	content := styles.Crumb.Render(p.title) + "\n\n" + p.body
	return style.Render(content)
}

func (p *placeholderView) Title() string            { return p.title }
func (p *placeholderView) ShortHelp() []key.Binding { return nil }
