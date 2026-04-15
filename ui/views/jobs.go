package views

import (
	"context"
	"fmt"
	"sort"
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

type jobItem struct{ j models.Job }

func (i jobItem) Title() string {
	status := styles.StatusStyle(i.j.Status).Render(padStatus(i.j.Status))
	stage := styles.ItemMuted.Render(fmt.Sprintf("[%s]", i.j.Stage))
	return fmt.Sprintf("%s  %s  %s", status, stage, i.j.Name)
}

func (i jobItem) Description() string {
	dur := "—"
	if i.j.Duration > 0 {
		dur = humanDuration(time.Duration(i.j.Duration * float64(time.Second)))
	}
	runner := i.j.Runner
	if runner == "" {
		runner = "—"
	}
	return fmt.Sprintf("%s  ·  runner: %s", dur, runner)
}

func (i jobItem) FilterValue() string {
	return i.j.Stage + " " + i.j.Name + " " + i.j.Status
}

type jobsLoadedMsg struct {
	items []models.Job
}

type jobActionDoneMsg struct{}

// JobsView lists the jobs of a pipeline, grouped visually by stage.
type JobsView struct {
	client          *api.Client
	projectID       int64
	pipeline        models.Pipeline
	logPollInterval time.Duration

	list    list.Model
	gk      keys.GlobalKeyMap
	confirm components.Confirm
	pending pendingAction
	ready   bool

	actionKey retryCancelKeys
	openKey   key.Binding
}

func NewJobsView(client *api.Client, projectID int64, pipeline models.Pipeline, logPollInterval time.Duration) *JobsView {
	gk := keys.DefaultGlobal()
	del := list.NewDefaultDelegate()

	l := list.New(nil, del, 0, 0)
	l.Title = fmt.Sprintf("Jobs for pipeline #%d  (%s)", pipeline.IID, pipeline.Ref)
	l.Styles.Title = styles.ListTitle
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	l.KeyMap.Quit = key.NewBinding()
	l.KeyMap.ForceQuit = key.NewBinding()

	return &JobsView{
		client:          client,
		projectID:       projectID,
		pipeline:        pipeline,
		logPollInterval: logPollInterval,
		list:            l,
		gk:              gk,
		confirm:         components.NewConfirm(),
		actionKey: retryCancelKeys{
			retry:  key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "retry")),
			cancel: key.NewBinding(key.WithKeys("C"), key.WithHelp("C", "cancel")),
		},
		openKey: key.NewBinding(key.WithKeys("l", "enter"), key.WithHelp("↵/l", "logs")),
	}
}

func (v *JobsView) Init() tea.Cmd {
	return v.fetch()
}

func (v *JobsView) fetch() tea.Cmd {
	client := v.client
	projectID := v.projectID
	pipelineID := v.pipeline.ID
	return func() tea.Msg {
		jobs, err := client.ListJobs(context.Background(), projectID, pipelineID)
		if err != nil {
			return ErrMsg{Err: err}
		}
		return jobsLoadedMsg{items: jobs}
	}
}

func (v *JobsView) Update(msg tea.Msg) (View, tea.Cmd) {
	if v.confirm.Visible() {
		var cmd tea.Cmd
		var consumed bool
		v.confirm, cmd, consumed = v.confirm.Update(msg)
		if consumed {
			return v, cmd
		}
	}

	switch msg := msg.(type) {
	case jobsLoadedMsg:
		sorted := groupByStage(msg.items)
		items := make([]list.Item, 0, len(sorted))
		for _, j := range sorted {
			items = append(items, jobItem{j: j})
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

	case jobActionDoneMsg:
		return v, v.fetch()

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, v.gk.Refresh):
			v.ready = false
			return v, v.fetch()
		case key.Matches(msg, v.openKey):
			if j, ok := v.selected(); ok {
				return v, PushCmd(NewLogsView(v.client, v.projectID, j, v.logPollInterval))
			}
			return v, nil
		case key.Matches(msg, v.actionKey.retry):
			if j, ok := v.selected(); ok {
				v.pending = pendingAction{verb: "retry", id: j.ID}
				v.confirm = v.confirm.Ask("retry", fmt.Sprintf("Retry job %q?", j.Name))
			}
			return v, nil
		case key.Matches(msg, v.actionKey.cancel):
			if j, ok := v.selected(); ok {
				v.pending = pendingAction{verb: "cancel", id: j.ID}
				v.confirm = v.confirm.Ask("cancel", fmt.Sprintf("Cancel job %q?", j.Name))
			}
			return v, nil
		}
	}

	var cmd tea.Cmd
	v.list, cmd = v.list.Update(msg)
	return v, cmd
}

func (v *JobsView) runAction(pa pendingAction) tea.Cmd {
	client := v.client
	projectID := v.projectID
	return func() tea.Msg {
		var err error
		switch pa.verb {
		case "retry":
			err = client.RetryJob(context.Background(), projectID, pa.id)
		case "cancel":
			err = client.CancelJob(context.Background(), projectID, pa.id)
		default:
			return nil
		}
		if err != nil {
			return ErrMsg{Err: err}
		}
		return jobActionDoneMsg{}
	}
}

func (v *JobsView) selected() (models.Job, bool) {
	sel := v.list.SelectedItem()
	if sel == nil {
		return models.Job{}, false
	}
	item, ok := sel.(jobItem)
	if !ok {
		return models.Job{}, false
	}
	return item.j, true
}

func (v *JobsView) View(width, height int) string {
	v.list.SetSize(width, height)
	var body string
	if !v.ready {
		body = lipgloss.NewStyle().Padding(1, 2).Render("Loading jobs…")
	} else {
		body = v.list.View()
	}
	if v.confirm.Visible() {
		return v.confirm.View(width, height)
	}
	return body
}

func (v *JobsView) Title() string { return "Jobs" }

func (v *JobsView) ShortHelp() []key.Binding {
	if v.confirm.Visible() {
		return v.confirm.DefaultKeys()
	}
	return []key.Binding{v.openKey, v.actionKey.retry, v.actionKey.cancel, v.gk.Refresh}
}

// groupByStage stable-sorts jobs so that jobs with the same Stage are adjacent
// while preserving the order GitLab returned them within each stage.
func groupByStage(in []models.Job) []models.Job {
	if len(in) == 0 {
		return in
	}
	out := make([]models.Job, len(in))
	copy(out, in)

	// Assign each stage the index of its first appearance — this keeps the
	// first-seen stage at the top, matching pipeline visualisation order.
	order := map[string]int{}
	for i, j := range out {
		if _, ok := order[j.Stage]; !ok {
			order[j.Stage] = i
		}
	}
	sort.SliceStable(out, func(i, k int) bool {
		return order[out[i].Stage] < order[out[k].Stage]
	})
	return out
}
