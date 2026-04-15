# glide

Terminal UI for GitLab — projects, pipelines, jobs, logs, and merge requests, without leaving your terminal.

> Status: **Phase 1 (MVP) in progress.** See [SPEC.md](./SPEC.md) for the full roadmap.

## Build

```sh
go build ./...
```

## Run

```sh
./glide                     # uses ~/.config/glide/config.yaml
./glide --config ./my.yaml  # custom config path
./glide -p my-org/my-repo   # open a specific project on start
```

On first run glide will launch a config wizard to ask for your GitLab URL and personal access token.

## Test

```sh
go test ./...
```

## Stack

- [`bubbletea`](https://github.com/charmbracelet/bubbletea) + [`bubbles`](https://github.com/charmbracelet/bubbles) + [`lipgloss`](https://github.com/charmbracelet/lipgloss) — TUI
- [`gitlab.com/gitlab-org/api/client-go`](https://gitlab.com/gitlab-org/api/client-go) — official GitLab API client
- [`chroma/v2`](https://github.com/alecthomas/chroma) — syntax highlighting
- [`cobra`](https://github.com/spf13/cobra) — CLI flags
