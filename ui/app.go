package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/iRootPro/glide/api"
	"github.com/iRootPro/glide/keys"
	"github.com/iRootPro/glide/ui/components"
	"github.com/iRootPro/glide/ui/styles"
	"github.com/iRootPro/glide/ui/views"
)

// App is the root Bubble Tea model.
type App struct {
	client *api.Client
	stack  []views.View
	bar    components.StatusBar
	gk     keys.GlobalKeyMap

	width, height int
	err           error
}

func NewApp(client *api.Client, initial views.View) App {
	return App{
		client: client,
		stack:  []views.View{initial},
		bar:    components.NewStatusBar(),
		gk:     keys.DefaultGlobal(),
	}
}

func (a App) Init() tea.Cmd {
	if len(a.stack) == 0 {
		return nil
	}
	return a.top().Init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
	case tea.KeyMsg:
		if a.err != nil {
			switch msg.String() {
			case "enter", "esc", "q":
				a.err = nil
				return a, nil
			}
			return a, nil
		}
		switch {
		case key.Matches(msg, a.gk.Quit):
			return a, tea.Quit
		case key.Matches(msg, a.gk.Back):
			if len(a.stack) > 1 {
				a.stack = a.stack[:len(a.stack)-1]
				return a, nil
			}
			return a, tea.Quit
		}
	case views.PushViewMsg:
		a.stack = append(a.stack, msg.View)
		return a, msg.View.Init()
	case views.PopViewMsg:
		if len(a.stack) > 1 {
			a.stack = a.stack[:len(a.stack)-1]
		}
		return a, nil
	case views.ErrMsg:
		a.err = msg.Err
		return a, nil
	}

	if len(a.stack) == 0 {
		return a, nil
	}
	top := a.top()
	updated, cmd := top.Update(msg)
	a.stack[len(a.stack)-1] = updated
	return a, cmd
}

func (a App) View() string {
	if len(a.stack) == 0 {
		return "no view"
	}

	top := a.top()
	barHeight := 2
	bodyHeight := a.height - barHeight
	if bodyHeight < 1 {
		bodyHeight = 1
	}

	body := top.View(a.width, bodyHeight)

	bar := a.bar.
		WithWidth(a.width).
		WithBreadcrumb(a.breadcrumb()).
		WithHelp(a.helpBindings()).
		View()

	content := lipgloss.JoinVertical(lipgloss.Left, body, bar)

	if a.err != nil {
		overlay := styles.ErrorBox.Render("Error: " + a.err.Error() + "\n\n(press enter/esc to dismiss)")
		return lipgloss.Place(
			a.width, a.height,
			lipgloss.Center, lipgloss.Center,
			overlay,
		)
	}

	return styles.App.Render(content)
}

func (a App) top() views.View {
	return a.stack[len(a.stack)-1]
}

func (a App) breadcrumb() []string {
	out := make([]string, 0, len(a.stack))
	for _, v := range a.stack {
		out = append(out, v.Title())
	}
	return out
}

func (a App) helpBindings() []key.Binding {
	global := []key.Binding{a.gk.Back, a.gk.Quit, a.gk.Help}
	var view []key.Binding
	if len(a.stack) > 0 {
		view = a.top().ShortHelp()
	}
	all := make([]key.Binding, 0, len(global)+len(view))
	all = append(all, view...)
	all = append(all, global...)
	return all
}

// Join is a small helper for subpackages that want to build view layouts.
func Join(parts ...string) string {
	return strings.Join(parts, "\n")
}
