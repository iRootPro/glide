package components

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/iRootPro/glide/ui/styles"
)

// Spinner wraps bubbles/spinner with a fixed style.
type Spinner struct {
	s spinner.Model
}

func NewSpinner() Spinner {
	m := spinner.New()
	m.Spinner = spinner.Dot
	m.Style = lipgloss.NewStyle().Foreground(styles.ColorAccent)
	return Spinner{s: m}
}

func (s Spinner) Init() tea.Cmd {
	return s.s.Tick
}

func (s Spinner) Update(msg tea.Msg) (Spinner, tea.Cmd) {
	var cmd tea.Cmd
	s.s, cmd = s.s.Update(msg)
	return s, cmd
}

func (s Spinner) View() string {
	return s.s.View()
}
