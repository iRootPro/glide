package styles

import "github.com/charmbracelet/lipgloss"

// Palette used across views. Values are tuned for dark terminals — light
// theme support is out of scope for Phase 1.
var (
	ColorFg     = lipgloss.Color("252")
	ColorMuted  = lipgloss.Color("244")
	ColorAccent = lipgloss.Color("39")
	ColorBorder = lipgloss.Color("240")

	ColorSuccess  = lipgloss.Color("42")  // green
	ColorFailed   = lipgloss.Color("196") // red
	ColorRunning  = lipgloss.Color("39")  // blue
	ColorPending  = lipgloss.Color("220") // yellow
	ColorCanceled = lipgloss.Color("244") // gray
	ColorSkipped  = lipgloss.Color("240")
)

var (
	App = lipgloss.NewStyle().Foreground(ColorFg)

	Breadcrumb = lipgloss.NewStyle().Foreground(ColorMuted)
	Crumb      = lipgloss.NewStyle().Foreground(ColorAccent)
	CrumbSep   = lipgloss.NewStyle().Foreground(ColorBorder).SetString(" › ")

	StatusBar = lipgloss.NewStyle().
			Foreground(ColorMuted).
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			BorderForeground(ColorBorder).
			Padding(0, 1)

	HelpKey  = lipgloss.NewStyle().Foreground(ColorAccent).Bold(true)
	HelpDesc = lipgloss.NewStyle().Foreground(ColorMuted)

	ErrorBox = lipgloss.NewStyle().
			Foreground(lipgloss.Color("231")).
			Background(ColorFailed).
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorFailed)

	ListTitle = lipgloss.NewStyle().
			Foreground(ColorFg).
			Bold(true).
			Padding(0, 1)

	ItemName  = lipgloss.NewStyle().Foreground(ColorFg)
	ItemMuted = lipgloss.NewStyle().Foreground(ColorMuted)
)

// StatusStyle returns a style for a GitLab pipeline/job status string.
func StatusStyle(status string) lipgloss.Style {
	base := lipgloss.NewStyle().Bold(true)
	switch status {
	case "success":
		return base.Foreground(ColorSuccess)
	case "failed":
		return base.Foreground(ColorFailed)
	case "running":
		return base.Foreground(ColorRunning)
	case "pending", "created", "waiting_for_resource":
		return base.Foreground(ColorPending)
	case "canceled", "canceling":
		return base.Foreground(ColorCanceled)
	case "skipped", "manual":
		return base.Foreground(ColorSkipped)
	default:
		return base.Foreground(ColorMuted)
	}
}
