package views

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/iRootPro/glide/api"
	"github.com/iRootPro/glide/keys"
	"github.com/iRootPro/glide/models"
	"github.com/iRootPro/glide/ui/styles"
)

// projectItem adapts models.Project to bubbles/list.Item.
type projectItem struct{ p models.Project }

func (i projectItem) Title() string       { return i.p.PathWithNamespace }
func (i projectItem) Description() string { return i.descLine() }
func (i projectItem) FilterValue() string { return i.p.PathWithNamespace }

func (i projectItem) descLine() string {
	if i.p.DefaultBranch == "" {
		return fmt.Sprintf("★ %d", i.p.Stars)
	}
	return fmt.Sprintf("%s  ★ %d", i.p.DefaultBranch, i.p.Stars)
}

type projectsLoadedMsg struct {
	items []models.Project
}

type projectsErrMsg struct{ err error }

// ProjectsView is the first screen — the user's accessible projects.
type ProjectsView struct {
	client          *api.Client
	logPollInterval time.Duration
	list            list.Model
	gk              keys.GlobalKeyMap
	ready           bool
}

func NewProjectsView(client *api.Client, logPollInterval time.Duration) *ProjectsView {
	gk := keys.DefaultGlobal()
	del := list.NewDefaultDelegate()

	l := list.New(nil, del, 0, 0)
	l.Title = "Projects"
	l.Styles.Title = styles.ListTitle
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.KeyMap.Quit = key.NewBinding()    // handled globally in app
	l.KeyMap.ForceQuit = key.NewBinding() // ditto

	return &ProjectsView{client: client, logPollInterval: logPollInterval, list: l, gk: gk}
}

func (v *ProjectsView) Init() tea.Cmd {
	return v.fetch()
}

func (v *ProjectsView) fetch() tea.Cmd {
	client := v.client
	return func() tea.Msg {
		page, err := client.ListProjects(context.Background(), api.ListProjectsOptions{PerPage: 50})
		if err != nil {
			return projectsErrMsg{err}
		}
		return projectsLoadedMsg{items: page.Items}
	}
}

func (v *ProjectsView) Update(msg tea.Msg) (View, tea.Cmd) {
	switch msg := msg.(type) {
	case projectsLoadedMsg:
		items := make([]list.Item, 0, len(msg.items))
		for _, p := range msg.items {
			items = append(items, projectItem{p: p})
		}
		v.list.SetItems(items)
		v.ready = true
		return v, nil
	case projectsErrMsg:
		return v, ErrCmd(msg.err)
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, v.gk.Refresh):
			v.ready = false
			return v, v.fetch()
		case key.Matches(msg, v.gk.Enter):
			sel := v.list.SelectedItem()
			if item, ok := sel.(projectItem); ok {
				return v, PushCmd(NewPipelinesView(v.client, item.p, v.logPollInterval))
			}
			return v, nil
		}
	}

	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	return v, cmd
}

func (v *ProjectsView) View(width, height int) string {
	v.list.SetSize(width, height)
	if !v.ready {
		return lipgloss.NewStyle().Padding(1, 2).Render("Loading projects…")
	}
	return v.list.View()
}

func (v *ProjectsView) Title() string { return "Projects" }

func (v *ProjectsView) ShortHelp() []key.Binding {
	return []key.Binding{v.gk.Enter, v.gk.Refresh, v.gk.Filter}
}
