# gitlab-tui — Project Specification

Terminal UI для GitLab, написанный на Go.

---

## Референсы и вдохновение

### gh-dash — главный референс
**Репозиторий:** https://github.com/dlvhdr/gh-dash  
**Сайт:** https://gh-dash.dev  
**Слоган:** "A rich terminal UI for GitHub that doesn't break your flow"

10k+ звёзд, один из лучших TUI для git-хостингов. При принятии решений по UX, навигации и дизайну — смотреть сюда в первую очередь.

**Что брать как референс:**
- Общий визуальный стиль и плотность информации на экране
- Подход к навигации между секциями
- Как организован keymap и help overlay
- Дизайн статусов и лейблов
- Конфигурация через YAML — у них очень удобная модель с секциями и фильтрами
- Как устроен diff viewer (они используют `delta` как внешний инструмент — нам стоит рассмотреть тот же подход для Phase 3)

**Библиотеки которые они используют и нам стоит добавить:**
- `github.com/charmbracelet/glamour` — рендер Markdown (описания MR, комментарии, README)
- `github.com/spf13/cobra` — CLI флаги (`--config`, `--project`, `--help`)
- `github.com/charmbracelet/vhs` — запись GIF демо для README (не в рантайме, для документации)

---

## Цели проекта

Удобная работа с GitLab прямо из терминала без браузера:
- Просматривать проекты, MRы, пайплайны и джобы
- Мониторить CI/CD статусы в реальном времени
- Запускать/перезапускать/отменять пайплайны и джобы
- Читать логи джоб с live follow-режимом
- Делать code review: просматривать диффы, оставлять inline-комментарии, работать с тредами

---

## Технологический стек

| Назначение | Библиотека |
|---|---|
| TUI framework | `github.com/charmbracelet/bubbletea` |
| Стилизация | `github.com/charmbracelet/lipgloss` |
| Готовые компоненты | `github.com/charmbracelet/bubbles` (list, viewport, textinput, spinner, textarea) |
| GitLab API клиент | `github.com/xanzy/go-gitlab` |
| Syntax highlighting | `github.com/alecthomas/chroma/v2` |
| Конфиг | `gopkg.in/yaml.v3` |

---

## Конфигурация

Файл: `~/.config/gitlab-tui/config.yaml`

```yaml
gitlab_url: "https://gitlab.yourcompany.com"
token: "glpat-xxxxxxxxxxxxxxxxxxxx"
default_project: ""      # опционально: открывать этот проект при старте
refresh_interval: 30     # секунд, авто-обновление списков
log_poll_interval: 2     # секунд, polling логов в follow-режиме
```

При первом запуске, если конфиг не найден — показать wizard с запросом URL и токена.

---

## Roadmap

### Phase 1 — MVP: Projects → Pipelines → Jobs → Logs
### Phase 2 — Merge Requests
### Phase 3 — Code Review (diff + inline comments + threads)

---

## Phase 1: Projects → Pipelines → Jobs → Logs

### Projects View

**Данные:**
- Список проектов пользователя (starred + member, с пагинацией)
- Поля: название, namespace, last activity, default branch, stars count

**UX:**
- `/` — поиск/фильтр по имени прямо в списке
- `Enter` — открыть проект (перейти к Pipelines)
- `r` — обновить список
- Пагинация: загружать следующую страницу при скролле к концу

---

### Pipelines View

**Данные:**
- Список пайплайнов выбранного проекта
- Поля: ID, ветка/тег, статус, автор, время создания, длительность

**Статусы (цвет через Lipgloss):**
- `running` → синий + spinner
- `success` → зелёный ✓
- `failed` → красный ✗
- `canceled` → серый
- `pending` → жёлтый
- `skipped` → серый

**UX:**
- `Enter` — провалиться в джобы пайплайна
- `R` — retry пайплайна (с подтверждением)
- `C` — cancel пайплайна (с подтверждением)
- `n` — запустить новый пайплайн (форма: branch + переменные key=value)
- `r` — обновить список
- Фильтр по статусу: `f` → выбрать статус

**Run new pipeline форма:**
- Поле ввода branch (с автодополнением из веток проекта)
- Добавление переменных: `+` добавить строку KEY=VALUE
- `Enter` — запустить, `Esc` — отмена

---

### Jobs View

**Данные:**
- Джобы выбранного пайплайна, сгруппированные по stages
- Поля: имя джобы, статус, длительность, имя runner-а

**UX:**
- Визуальное разделение по stage (заголовок stage + джобы под ним)
- `Enter` / `l` — открыть логи джобы
- `R` — retry джобы
- `C` — cancel джобы
- `r` — обновить

---

### Logs View

**Данные:**
- Полный ANSI-лог джобы через GitLab API (`GET /projects/:id/jobs/:job_id/trace`)

**UX:**
- Рендерить ANSI escape-коды нативно (цвета, bold и т.д.)
- Follow mode: если джоба в статусе `running` — polling каждые N секунд (log_poll_interval из конфига), автоскролл вниз
- Follow mode автоматически отключается когда джоба завершается
- `f` — вручную toggle follow mode
- `g` — прыгнуть в начало лога
- `G` — прыгнуть в конец лога
- `/` — поиск по логу (highlight совпадений, `n`/`N` для навигации)
- `Esc` — назад к джобам

---

## Phase 2: Merge Requests

### MRs List View

**Данные:**
- Список MRов проекта
- Поля: ID, title, автор, source → target branch, pipeline статус, approvals (X/Y), labels, created_at

**UX:**
- Табы вверху: `Open` / `Merged` / `Closed` (переключение `Tab`/`Shift+Tab`)
- Фильтры: All / Assigned to me / Created by me / Reviewer (`f` → выбор)
- `Enter` — открыть детали MR
- `a` — approve MR (с подтверждением)
- `r` — обновить

---

### MR Detail View

**Данные:**
- Заголовок и описание MR (рендерить markdown если возможно)
- Статус: open/merged/closed, draft или нет
- Approvals: кто апрувнул, сколько нужно
- Pipeline: статус + shortcut для перехода
- Список изменённых файлов с +/- строк

**UX:**
- `d` — открыть diff view (Phase 3)
- `a` — approve / unapprove
- `p` — перейти к пайплайну MR
- `c` — оставить общий комментарий к MR
- `t` — показать треды/discussions

---

## Phase 3: Code Review

### Diff View

**Данные:**
- Список изменённых файлов в MR
- Unified diff для каждого файла
- Inline комментарии привязанные к строкам

**UX:**
- Слева: file tree / список файлов (`[` / `]` для переключения файлов)
- Справа: diff с подсветкой синтаксиса через `chroma`
- Добавленные строки — зелёный фон, удалённые — красный
- Inline комментарии показываются прямо под строкой к которой привязаны
- `c` на строке — создать новый inline комментарий
- `Enter` на комментарии — открыть тред
- Переключение unified/side-by-side: `s`

---

### Discussions / Threads View

**Функциональность:**
- Показывать все треды MR (resolved и unresolved)
- Для каждого треда: список сообщений, статус resolved/unresolved
- `r` — ответить на тред
- `v` — resolve / unresolve тред
- `e` — редактировать свой комментарий
- Переход к строке в диффе к которой привязан тред: `Enter`

---

## Архитектура

### Навигация

Stack-based навигация: внутри `app.go` хранится `[]View` как стек.
- `Push(view)` — перейти вглубь
- `Pop()` / `Esc` — вернуться назад
- Breadcrumb в statusbar отражает текущий путь: `Projects > my-org/my-repo > Pipelines > #1234 > Jobs > build`

### Bubble Tea модель

```
App (root model)
 ├── viewStack []View        // стек активных view
 ├── statusBar StatusBar     // всегда видна
 ├── loading bool            // глобальный спиннер
 └── err error               // глобальный error overlay
```

Каждый View реализует интерфейс:
```go
type View interface {
    Init() tea.Cmd
    Update(msg tea.Msg) (View, tea.Cmd)
    View() string
    ShortHelp() []key.Binding   // для statusbar
}
```

### Async IO

Все API-вызовы выполняются через `tea.Cmd` (горутины). В `Update()` никакого блокирующего IO.

Паттерн:
```go
// Запуск запроса
func fetchPipelines(projectID int) tea.Cmd {
    return func() tea.Msg {
        pipelines, err := api.GetPipelines(projectID)
        if err != nil {
            return errMsg{err}
        }
        return pipelinesLoadedMsg{pipelines}
    }
}
```

### API слой

Тонкая обёртка над `go-gitlab`. Каждый файл отвечает за один ресурс.
Возвращают доменные модели из `models/`, не напрямую gitlab-объекты.
Это позволит в будущем легко заменить/мокировать API.

---

## Структура проекта

```
gitlab-tui/
├── main.go
├── go.mod
├── go.sum
├── config/
│   └── config.go              # Загрузка ~/.config/gitlab-tui/config.yaml
│                              # Wizard при первом запуске
├── api/
│   ├── client.go              # Инициализация go-gitlab клиента, singleton
│   ├── projects.go            # ListProjects, SearchProjects
│   ├── pipelines.go           # ListPipelines, RunPipeline, RetryPipeline, CancelPipeline
│   ├── jobs.go                # ListJobs, GetJobLog, RetryJob, CancelJob
│   ├── mrs.go                 # ListMRs, GetMR, ApproveMR, UnapproveMR, GetMRDiff
│   └── discussions.go         # ListDiscussions, CreateNote, ReplyToThread, ResolveThread, EditNote
├── models/
│   ├── project.go
│   ├── pipeline.go
│   ├── job.go
│   ├── mr.go
│   └── discussion.go
├── ui/
│   ├── app.go                 # Root Bubble Tea model, view stack, роутинг
│   ├── views/
│   │   ├── projects.go
│   │   ├── pipelines.go
│   │   ├── jobs.go
│   │   ├── logs.go
│   │   ├── mrs.go
│   │   ├── mr_detail.go
│   │   └── diff.go
│   ├── components/
│   │   ├── statusbar.go       # Breadcrumb слева + хоткеи справа
│   │   ├── spinner.go         # Loading overlay
│   │   ├── confirm.go         # Модалка подтверждения ("Retry pipeline #1234?")
│   │   └── textarea.go        # Ввод комментария / переменных пайплайна
│   └── styles/
│       └── theme.go           # Все Lipgloss стили, цвета статусов
└── keys/
    └── keymap.go              # Глобальный keymap + per-view кеймапы
```

---

## Глобальный Keymap

| Клавиша | Действие |
|---|---|
| `Esc` / `Backspace` | Назад (pop view) |
| `q` | Выход из приложения |
| `?` | Help overlay (все хоткеи текущего view) |
| `r` | Refresh текущего view |
| `/` | Поиск / фильтр |
| `Enter` | Выбрать / провалиться |
| `↑` / `↓` / `j` / `k` | Навигация по списку |
| `g` | Перейти в начало списка |
| `G` | Перейти в конец списка |

### Per-view хоткеи

**Pipelines:**

| Клавиша | Действие |
|---|---|
| `n` | Запустить новый пайплайн |
| `R` | Retry пайплайна |
| `C` | Cancel пайплайна |
| `f` | Фильтр по статусу |

**Jobs:**

| Клавиша | Действие |
|---|---|
| `l` | Открыть логи |
| `R` | Retry джобы |
| `C` | Cancel джобы |

**Logs:**

| Клавиша | Действие |
|---|---|
| `f` | Toggle follow mode |
| `g` / `G` | Начало / конец |
| `/` | Поиск по логу |

**MRs:**

| Клавиша | Действие |
|---|---|
| `a` | Approve / Unapprove |
| `Tab` | Переключить таб (Open/Merged/Closed) |
| `f` | Фильтр (assigned/created/reviewer) |

**Diff:**

| Клавиша | Действие |
|---|---|
| `c` | Новый inline комментарий на строке |
| `[` / `]` | Предыдущий / следующий файл |
| `s` | Переключить unified/side-by-side |
| `Enter` | Открыть тред комментария |

---

## Технические решения

### Логи
GitLab API возвращает весь лог целиком при каждом запросе (`GET /jobs/:id/trace`).
При follow-режиме — делаем polling каждые `log_poll_interval` секунд через `tea.Tick`.
Трекаем длину предыдущего лога чтобы делать append только новых строк в viewport.
Останавливаем polling когда статус джобы переходит в terminal state (success/failed/canceled).

### ANSI в логах
Используем `bubbles/viewport` который нативно рендерит ANSI escape-коды.
Для поиска по логу — стрипаем ANSI через `github.com/acarl005/stripansi` перед поиском,
но рендерим оригинальный текст с highlight на найденных позициях.

### Syntax highlighting в диффе
`chroma` для определения языка по расширению файла и подсветки.
Применяем highlight к строкам diff, сохраняя при этом +/- маркеры и цвета добавления/удаления.
Приоритет: если строка добавлена (зелёный фон) — syntax colors поверх фона.

### Error handling
Глобальный error overlay: если `tea.Cmd` возвращает `errMsg` — показываем overlay с текстом ошибки.
`Enter` / `Esc` закрывает overlay. Не крашим приложение на API ошибках.

### Размер терминала
Подписываемся на `tea.WindowSizeMsg` в root App, прокидываем размеры во все активные view.
Все компоненты должны адаптироваться под текущий размер окна.

---

## Порядок разработки (рекомендуемый)

1. `config/` — загрузка конфига, wizard
2. `api/client.go` + `api/projects.go` — базовый клиент
3. `ui/app.go` — root model, view stack, statusbar
4. `ui/views/projects.go` — первый рабочий view
5. `api/pipelines.go` + `ui/views/pipelines.go`
6. `api/jobs.go` + `ui/views/jobs.go`
7. `ui/views/logs.go` — с follow mode
8. --- Phase 1 готова ---
9. `api/mrs.go` + `ui/views/mrs.go` + `ui/views/mr_detail.go`
10. --- Phase 2 готова ---
11. `api/discussions.go` + `ui/views/diff.go`
12. --- Phase 3 готова ---
