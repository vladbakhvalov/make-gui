# make-gui

Interactive TUI for Makefiles — browse targets, search, and run them without memorizing names.

![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green)

```
┌─ Use the arrow keys to navigate: ↓ ↑ → ←  and / toggles search ─┐
│  ★ test — Run unit tests                                         │
│    build — Build the project                                     │
│    clean                                                         │
│    deploy — Deploy to production                                 │
│    lint — Run linter                                             │
└──────────────────────────────────────────────────────────────────-┘
 Hotkeys: Enter run | d details | f favorite | r refresh | q quit
```

## Features

- **Target discovery** — introspects `make -prRn` output (works with `include`, variables, conditionals)
- **`##` descriptions** — parses `target: ## Help text` from Makefile source and shows inline
- **Fuzzy search** — press `/` to filter targets by name or description
- **Favorites** — press `f` to star frequently used targets (persisted in `.make-menu.json`)
- **Hotkeys** — `Enter` run, `d` details, `f` favorite, `r` refresh, `q` quit — all from the main menu
- **Streaming output** — stdout/stderr streamed in real time during execution
- **Vim keys** — `j`/`k` navigation alongside arrow keys

## Installation


```bash
git clone 
cd make-gui
go build -o make-gui ./cmd/make-gui
```

## Usage

```bash
# Interactive mode (default) — opens TUI menu
make-gui

# List targets and exit
make-gui --list

# Specify working directory
make-gui --dir /path/to/project

# Use a custom Makefile
make-gui -f Makefile.custom

# Use a different make binary
make-gui --make gmake

# Dry-run — show command without executing
make-gui --dry-run
```

### Flags

| Flag | Description |
|------|-------------|
| `--list` | Print targets to stdout and exit |
| `--dir` | Working directory (default: current) |
| `-f` | Path to Makefile |
| `--make` | Path to make binary (default: `make`) |
| `--dry-run` | Print the command instead of running it |

### TUI Hotkeys

| Key | Action |
|-----|--------|
| `↑`/`↓`, `j`/`k` | Navigate |
| `Enter` | Run selected target |
| `/` | Toggle search mode |
| `d` | Show target details |
| `f` | Toggle favorite |
| `r` | Refresh target list |
| `q`, `Ctrl+C` | Quit |

## Adding Descriptions to Your Makefile

Use the `##` convention to add human-readable descriptions:

```make
build: cmd/main.go ## Build the binary
test:              ## Run unit tests
lint:              ## Run linter
deploy: build      ## Deploy to production
clean:
```

Targets with `##` comments will show descriptions next to their names in the TUI.

## Development

```bash
# Run tests
go test ./...

# Run with verbose output
go test ./... -v

# Build
go build -o make-gui ./cmd/make-gui
```

## License

MIT
