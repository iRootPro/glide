package views

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/acarl005/stripansi"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/iRootPro/glide/api"
	"github.com/iRootPro/glide/models"
	"github.com/iRootPro/glide/ui/styles"
)

// traceLoadedMsg carries the full current trace and the latest job status.
type traceLoadedMsg struct {
	trace  string
	status string
}

// tickMsg is emitted by tea.Tick when follow-mode is on.
type tickMsg struct{}

// LogsView shows the full ANSI-coloured log for a job, with optional follow
// mode and substring search (non-ANSI-aware).
type LogsView struct {
	client       *api.Client
	projectID    int64
	job          models.Job
	pollInterval time.Duration

	viewport viewport.Model
	trace    string
	status   string

	follow  bool
	loading bool

	search    textinput.Model
	searching bool
	matches   []int // byte offsets in the plain (stripped) trace
	matchIdx  int

	ready bool

	keys logsKeys
}

type logsKeys struct {
	Follow key.Binding
	Top    key.Binding
	Bottom key.Binding
	Search key.Binding
	Next   key.Binding
	Prev   key.Binding
}

func defaultLogsKeys() logsKeys {
	return logsKeys{
		Follow: key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "follow")),
		Top:    key.NewBinding(key.WithKeys("g", "home"), key.WithHelp("g", "top")),
		Bottom: key.NewBinding(key.WithKeys("G", "end"), key.WithHelp("G", "bottom")),
		Search: key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		Next:   key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "next")),
		Prev:   key.NewBinding(key.WithKeys("N"), key.WithHelp("N", "prev")),
	}
}

func NewLogsView(client *api.Client, projectID int64, job models.Job, pollInterval time.Duration) *LogsView {
	if pollInterval <= 0 {
		pollInterval = 2 * time.Second
	}

	ti := textinput.New()
	ti.Prompt = "/"
	ti.Placeholder = "search…"
	ti.CharLimit = 200

	return &LogsView{
		client:       client,
		projectID:    projectID,
		job:          job,
		pollInterval: pollInterval,
		viewport:     viewport.New(0, 0),
		follow:       isRunning(job.Status),
		status:       job.Status,
		search:       ti,
		keys:         defaultLogsKeys(),
	}
}

func (v *LogsView) Init() tea.Cmd {
	return v.fetch()
}

func (v *LogsView) fetch() tea.Cmd {
	client := v.client
	projectID := v.projectID
	jobID := v.job.ID
	return func() tea.Msg {
		trace, err := client.GetJobTrace(context.Background(), projectID, jobID)
		if err != nil {
			return ErrMsg{Err: err}
		}
		// Grab the live status so that we can stop following as soon as the
		// job reaches a terminal state.
		job, err := client.GetJob(context.Background(), projectID, jobID)
		if err != nil {
			return ErrMsg{Err: err}
		}
		return traceLoadedMsg{trace: trace, status: job.Status}
	}
}

func (v *LogsView) scheduleTick() tea.Cmd {
	return tea.Tick(v.pollInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

func (v *LogsView) Update(msg tea.Msg) (View, tea.Cmd) {
	// Search input takes priority when open.
	if v.searching {
		return v.updateSearching(msg)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		v.viewport.Width = msg.Width
		v.viewport.Height = msg.Height

	case traceLoadedMsg:
		if msg.trace != v.trace {
			v.trace = msg.trace
			v.viewport.SetContent(v.trace)
			if v.follow {
				v.viewport.GotoBottom()
			}
			v.rebuildMatches()
		}
		v.status = msg.status
		v.ready = true
		v.loading = false
		if v.follow && !isTerminal(v.status) {
			return v, v.scheduleTick()
		}
		if isTerminal(v.status) {
			v.follow = false
		}
		return v, nil

	case tickMsg:
		if !v.follow || isTerminal(v.status) {
			return v, nil
		}
		v.loading = true
		return v, v.fetch()

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, v.keys.Follow):
			v.follow = !v.follow
			if v.follow && !isTerminal(v.status) {
				return v, v.scheduleTick()
			}
			return v, nil
		case key.Matches(msg, v.keys.Top):
			v.viewport.GotoTop()
			return v, nil
		case key.Matches(msg, v.keys.Bottom):
			v.viewport.GotoBottom()
			return v, nil
		case key.Matches(msg, v.keys.Search):
			v.searching = true
			v.search.SetValue("")
			return v, v.search.Focus()
		case key.Matches(msg, v.keys.Next):
			v.jumpMatch(+1)
			return v, nil
		case key.Matches(msg, v.keys.Prev):
			v.jumpMatch(-1)
			return v, nil
		}
	}

	var cmd tea.Cmd
	v.viewport, cmd = v.viewport.Update(msg)
	return v, cmd
}

func (v *LogsView) updateSearching(msg tea.Msg) (View, tea.Cmd) {
	switch km := msg.(type) {
	case tea.KeyMsg:
		switch km.String() {
		case "enter":
			v.searching = false
			v.search.Blur()
			v.rebuildMatches()
			v.jumpMatch(0)
			return v, nil
		case "esc":
			v.searching = false
			v.search.Blur()
			v.search.SetValue("")
			v.matches = nil
			return v, nil
		}
	}
	var cmd tea.Cmd
	v.search, cmd = v.search.Update(msg)
	return v, cmd
}

func (v *LogsView) View(width, height int) string {
	v.viewport.Width = width
	bodyHeight := height - 2 // one line header, one line search bar/help
	if bodyHeight < 1 {
		bodyHeight = 1
	}
	v.viewport.Height = bodyHeight

	if !v.ready {
		return lipgloss.NewStyle().Padding(1, 2).Render("Loading logs…")
	}

	header := v.renderHeader(width)
	bottom := v.renderBottom(width)
	return lipgloss.JoinVertical(lipgloss.Left, header, v.viewport.View(), bottom)
}

func (v *LogsView) renderHeader(width int) string {
	status := styles.StatusStyle(v.status).Render(v.status)
	follow := "off"
	if v.follow {
		follow = styles.StatusStyle("running").Render("on")
	}
	left := fmt.Sprintf("%s  %s  follow: %s", v.job.Name, status, follow)
	return lipgloss.NewStyle().
		Foreground(styles.ColorMuted).
		Width(width).
		Render(left)
}

func (v *LogsView) renderBottom(width int) string {
	if v.searching {
		return v.search.View()
	}
	if len(v.matches) > 0 {
		return styles.HelpDesc.Render(fmt.Sprintf("match %d/%d — n/N to navigate", v.matchIdx+1, len(v.matches)))
	}
	hint := ""
	if v.search.Value() != "" {
		hint = fmt.Sprintf("no matches for %q", v.search.Value())
	}
	return styles.HelpDesc.Render(hint)
}

func (v *LogsView) Title() string { return "Logs: " + v.job.Name }

func (v *LogsView) ShortHelp() []key.Binding {
	if v.searching {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("↵", "search")),
			key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
		}
	}
	return []key.Binding{v.keys.Follow, v.keys.Search, v.keys.Next, v.keys.Prev, v.keys.Top, v.keys.Bottom}
}

// rebuildMatches re-scans the current trace for the current search query.
func (v *LogsView) rebuildMatches() {
	query := v.search.Value()
	v.matches = nil
	v.matchIdx = 0
	if query == "" {
		return
	}
	plain := stripansi.Strip(v.trace)
	lower := strings.ToLower(plain)
	q := strings.ToLower(query)
	start := 0
	for {
		i := strings.Index(lower[start:], q)
		if i < 0 {
			break
		}
		v.matches = append(v.matches, start+i)
		start += i + len(q)
	}
}

// jumpMatch moves to the next (+1) or previous (-1) match. delta==0 jumps
// to the current match (used right after a fresh search).
func (v *LogsView) jumpMatch(delta int) {
	if len(v.matches) == 0 {
		return
	}
	if delta != 0 {
		v.matchIdx = (v.matchIdx + delta + len(v.matches)) % len(v.matches)
	}
	offset := v.matches[v.matchIdx]
	line := byteOffsetToLine(stripansi.Strip(v.trace), offset)
	v.viewport.SetYOffset(line)
}

func byteOffsetToLine(s string, offset int) int {
	if offset <= 0 {
		return 0
	}
	if offset > len(s) {
		offset = len(s)
	}
	return strings.Count(s[:offset], "\n")
}

func isRunning(status string) bool {
	switch status {
	case "running", "pending", "created", "waiting_for_resource":
		return true
	}
	return false
}

func isTerminal(status string) bool {
	switch status {
	case "success", "failed", "canceled", "skipped", "manual":
		return true
	}
	return false
}
