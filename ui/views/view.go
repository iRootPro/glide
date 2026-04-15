package views

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

// View is the interface every screen implements. Views are kept in a stack
// on ui.App — Esc pops, Enter usually pushes.
type View interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (View, tea.Cmd)
	View(width, height int) string
	Title() string
	ShortHelp() []key.Binding
}

// PushViewMsg asks the app to push a new view onto the stack.
type PushViewMsg struct{ View View }

// PopViewMsg asks the app to pop the current view.
type PopViewMsg struct{}

// ErrMsg surfaces an error from a tea.Cmd; the app renders it as an overlay.
type ErrMsg struct{ Err error }

func (e ErrMsg) Error() string { return e.Err.Error() }

// PushCmd returns a tea.Cmd that pushes the given view.
func PushCmd(v View) tea.Cmd {
	return func() tea.Msg { return PushViewMsg{View: v} }
}

// PopCmd returns a tea.Cmd that pops the current view.
func PopCmd() tea.Cmd {
	return func() tea.Msg { return PopViewMsg{} }
}

// ErrCmd returns a tea.Cmd that surfaces an error.
func ErrCmd(err error) tea.Cmd {
	return func() tea.Msg { return ErrMsg{Err: err} }
}
