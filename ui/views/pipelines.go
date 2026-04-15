package views

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/iRootPro/glide/api"
	"github.com/iRootPro/glide/keys"
	"github.com/iRootPro/glide/models"
	"github.com/iRootPro/glide/ui/components"
	"github.com/iRootPro/glide/ui/styles"
)

type pipelineItem struct{ p models.Pipeline }

func (i pipelineItem) Title() string {
	status := styles.StatusStyle(i.p.Status).Render(padStatus(i.p.Status))
	return fmt.Sprintf("%s  #%d  %s", status, i.p.IID, i.p.Ref)
}

func (i pipelineItem) Description() string {
	age := "—"
	if !i.p.CreatedAt.IsZero() {
		age = humanDuration(time.Since(i.p.CreatedAt)) + " ago"
	}
	sha := i.p.SHA
	if len(sha) > 8 {
		sha = sha[:8]
	}
	return fmt.Sprintf("%s  %s", age, sha)
}

func (i pipelineItem) FilterValue() string {
	return i.p.Ref + " " + i.p.Status
}

type pipelinesLoadedMsg struct {
	items []models.Pipeline
}

type pipelineActionDoneMsg struct {
	verb string // "retry" | "cancel"
	id   int64
}

// PipelinesView lists pipelines for a given project.
type PipelinesView struct {
	client          *api.Client
	project         models.Project
	logPollInterval time.Duration
	list            list.Model
	gk              keys.GlobalKeyMap
	confirm         components.Confirm
	pending         pendingAction
	ready           bool
	actionKey       retryCancelKeys
}

type retryCancelKeys struct {
	retry  key.Binding
	cancel key.Binding
}

// pendingAction remembers which pipeline the user is confirming on.
type pendingAction struct {
	verb string // "retry" | "cancel"
	id   int64
}

func NewPipelinesView(client *api.Client, project models.Project, logPollInterval time.Duration) *PipelinesView {
	gk := keys.DefaultGlobal()
	del := list.NewDefaultDelegate()

	l := list.New(nil, del, 0, 0)
	l.Title = "Pipelines: " + project.PathWithNamespace
	l.Styles.Title = styles.ListTitle
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.KeyMap.Quit = key.NewBinding()
	l.KeyMap.ForceQuit = key.NewBinding()

	return &PipelinesView{
		client:          client,
		project:         project,
		logPollInterval: logPollInterval,
		list:            l,
		gk:              gk,
		confirm:         components.NewConfirm(),
		actionKey: retryCancelKeys{
			retry:  key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "retry")),
			cancel: key.NewBinding(key.WithKeys("C"), key.WithHelp("C", "cancel")),
		},
	}
}

func (v *PipelinesView) Init() tea.Cmd {
	return v.fetch()
}

func (v *PipelinesView) fetch() tea.Cmd {
	client := v.client
	projectID := v.project.ID
	return func() tea.Msg {
		page, err := client.ListPipelines(context.Background(), projectID, api.ListPipelinesOptions{PerPage: 30})
		if err != nil {
			return ErrMsg{Err: err}
		}
		return pipelinesLoadedMsg{items: page.Items}
	}
}

func (v *PipelinesView) Update(msg tea.Msg) (View, tea.Cmd) {
	// Let the confirm modal consume keys first when visible.
	if v.confirm.Visible() {
		var cmd tea.Cmd
		var consumed bool
		v.confirm, cmd, consumed = v.confirm.Update(msg)
		if consumed {
			return v, cmd
		}
	}

	switch msg := msg.(type) {
	case pipelinesLoadedMsg:
		items := make([]list.Item, 0, len(msg.items))
		for _, p := range msg.items {
			items = append(items, pipelineItem{p: p})
		}
		v.list.SetItems(items)
		v.ready = true
		return v, nil

	case components.ConfirmMsg:
		if !msg.Yes {
			v.pending = pendingAction{}
			return v, nil
		}
		pending := v.pending
		v.pending = pendingAction{}
		return v, v.runAction(pending)

	case pipelineActionDoneMsg:
		return v, v.fetch()

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, v.gk.Refresh):
			v.ready = false
			return v, v.fetch()
		case key.Matches(msg, v.gk.Enter):
			if p, ok := v.selected(); ok {
				return v, PushCmd(NewJobsView(v.client, v.project.ID, p, v.logPollInterval))
			}
			return v, nil
		case key.Matches(msg, v.actionKey.retry):
			if p, ok := v.selected(); ok {
				v.pending = pendingAction{verb: "retry", id: p.ID}
				v.confirm = v.confirm.Ask("retry", fmt.Sprintf("Retry pipeline #%d on %s?", p.IID, p.Ref))
			}
			return v, nil
		case key.Matches(msg, v.actionKey.cancel):
			if p, ok := v.selected(); ok {
				v.pending = pendingAction{verb: "cancel", id: p.ID}
				v.confirm = v.confirm.Ask("cancel", fmt.Sprintf("Cancel pipeline #%d on %s?", p.IID, p.Ref))
			}
			return v, nil
		}
	}

	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	return v, cmd
}

func (v *PipelinesView) runAction(pa pendingAction) tea.Cmd {
	client := v.client
	projectID := v.project.ID
	return func() tea.Msg {
		var err error
		switch pa.verb {
		case "retry":
			err = client.RetryPipeline(context.Background(), projectID, pa.id)
		case "cancel":
			err = client.CancelPipeline(context.Background(), projectID, pa.id)
		default:
			return nil
		}
		if err != nil {
			return ErrMsg{Err: err}
		}
		return pipelineActionDoneMsg{verb: pa.verb, id: pa.id}
	}
}

func (v *PipelinesView) selected() (models.Pipeline, bool) {
	sel := v.list.SelectedItem()
	if sel == nil {
		return models.Pipeline{}, false
	}
	item, ok := sel.(pipelineItem)
	if !ok {
		return models.Pipeline{}, false
	}
	return item.p, true
}

func (v *PipelinesView) View(width, height int) string {
	v.list.SetSize(width, height)
	var body string
	if !v.ready {
		body = lipgloss.NewStyle().Padding(1, 2).Render("Loading pipelines…")
	} else {
		body = v.list.View()
	}

	if v.confirm.Visible() {
		return v.confirm.View(width, height)
	}
	return body
}

func (v *PipelinesView) Title() string { return "Pipelines" }

func (v *PipelinesView) ShortHelp() []key.Binding {
	if v.confirm.Visible() {
		return v.confirm.DefaultKeys()
	}
	return []key.Binding{v.gk.Enter, v.actionKey.retry, v.actionKey.cancel, v.gk.Refresh, v.gk.Filter}
}

// padStatus right-pads a status string to a fixed width so that columns align.
func padStatus(s string) string {
	const w = 9
	if len(s) >= w {
		return s
	}
	return s + strings.Repeat(" ", w-len(s))
}

// humanDuration is a minimal "time ago" formatter.
func humanDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}
