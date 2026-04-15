package components

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/iRootPro/glide/ui/styles"
)

// ConfirmMsg is emitted when the user answers the confirmation modal.
// OnYes is the Cmd the owner wanted to run; it's returned as part of the
// message so the owner can chain it.
type ConfirmMsg struct {
	ID  string
	Yes bool
}

// Confirm is a lightweight Y/N modal. Owners construct it with a prompt and
// an ID; they keep it in their model and render it as an overlay. When the
// user presses y/enter or n/esc the modal sends ConfirmMsg back through the
// tea.Cmd loop.
type Confirm struct {
	id      string
	prompt  string
	visible bool
}

func NewConfirm() Confirm {
	return Confirm{}
}

func (c Confirm) Visible() bool { return c.visible }

// Ask makes the modal visible. Call as: m.confirm = m.confirm.Ask(id, "Retry pipeline #1234?")
func (c Confirm) Ask(id, prompt string) Confirm {
	c.id = id
	c.prompt = prompt
	c.visible = true
	return c
}

func (c Confirm) Hide() Confirm {
	c.visible = false
	return c
}

// Update handles y/n/enter/esc while visible. Returns the updated modal,
// a tea.Cmd (which may emit ConfirmMsg), and a bool indicating whether the
// event was consumed (so the owner can skip its own handling).
func (c Confirm) Update(msg tea.Msg) (Confirm, tea.Cmd, bool) {
	if !c.visible {
		return c, nil, false
	}
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return c, nil, false
	}
	switch km.String() {
	case "y", "Y", "enter":
		id := c.id
		c = c.Hide()
		return c, func() tea.Msg { return ConfirmMsg{ID: id, Yes: true} }, true
	case "n", "N", "esc":
		id := c.id
		c = c.Hide()
		return c, func() tea.Msg { return ConfirmMsg{ID: id, Yes: false} }, true
	}
	return c, nil, true
}

func (c Confirm) View(width, height int) string {
	if !c.visible {
		return ""
	}
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorAccent).
		Padding(1, 2).
		Render(c.prompt + "\n\n" +
			styles.HelpKey.Render("y") + " " + styles.HelpDesc.Render("yes") +
			"   " +
			styles.HelpKey.Render("n/esc") + " " + styles.HelpDesc.Render("no"))

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

// DefaultKeys exposes the bindings for short-help rendering.
func (c Confirm) DefaultKeys() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "yes")),
		key.NewBinding(key.WithKeys("n", "esc"), key.WithHelp("n", "no")),
	}
}
