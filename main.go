package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/iRootPro/glide/api"
	"github.com/iRootPro/glide/config"
	"github.com/iRootPro/glide/ui"
	"github.com/iRootPro/glide/ui/views"
)

var (
	configPath string
	project    string
)

var rootCmd = &cobra.Command{
	Use:   "glide",
	Short: "Terminal UI for GitLab",
	Long:  "glide is a rich terminal UI for GitLab: projects, pipelines, jobs, logs, and merge requests.",
	RunE:  runRoot,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "path to config file (default: $XDG_CONFIG_HOME/glide/config.yaml)")
	rootCmd.PersistentFlags().StringVarP(&project, "project", "p", "", "open this project on start (overrides default_project from config)")
}

func runRoot(cmd *cobra.Command, args []string) error {
	cfg, err := loadOrWizard()
	if err != nil {
		return err
	}
	if project != "" {
		cfg.DefaultProject = project
	}

	client, err := api.New(cfg)
	if err != nil {
		return err
	}

	logPoll := time.Duration(cfg.LogPollInterval) * time.Second
	app := ui.NewApp(client, views.NewProjectsView(client, logPoll))
	p := tea.NewProgram(app, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}

func loadOrWizard() (*config.Config, error) {
	path, err := config.ResolvePath(configPath)
	if err != nil {
		return nil, err
	}

	cfg, err := config.Load(path)
	if err == nil {
		if verr := cfg.Validate(); verr != nil {
			return nil, fmt.Errorf("%s: %w", path, verr)
		}
		return cfg, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	fmt.Fprintf(os.Stderr, "No config found at %s — running setup wizard.\n\n", path)
	cfg, err = config.RunWizard(os.Stdin, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("wizard: %w", err)
	}
	if err := config.Save(path, cfg); err != nil {
		return nil, fmt.Errorf("save config: %w", err)
	}
	fmt.Fprintf(os.Stderr, "\nSaved config to %s\n\n", path)
	return cfg, nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "glide:", err)
		os.Exit(1)
	}
}
