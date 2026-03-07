# metaset

A TUI for editing metadata from downloaded DJ sets (e.g via yt-dlp). Infer metadata from filenames via AI and writes tags to audio files. Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and an OpenAI API–compatible chat endpoint. Compatible with any OpenAI API–compatible provider (e.g. [OpenRouter](https://openrouter.ai), [LiteLLM](https://github.com/LiteLLM/LiteLLM), or a local proxy).

## Features

- **Single-screen TUI**: Left sidebar (file list), right pane (metadata preview and hints).
- **Lazy AI inference**: Metadata is inferred from the filename when you first focus a file; results are cached.
- **Inline editing**: Edit artist, title, year, and genre from the preview; changes are written to disk only when you save.
- **Supported formats**: MP3, MP4 (m4a/m4b/m4p), FLAC, OGG (Vorbis/Opus). Unsupported extensions are skipped.

## Requirements

- **Go 1.26+**
- An **OpenAI API–compatible** endpoint (e.g. OpenRouter, LiteLLM proxy, or any provider exposing the OpenAI chat completions API).

## Quick start

```bash
# From the project root
go run ./cmd/metaset [path]
```

`path` is optional; it defaults to the current directory. The app scans that directory for audio files and shows them in the sidebar.

## Configuration

Configuration is read from the environment (and from `.env` via [godotenv](https://github.com/joho/godotenv) if present).

| Variable                      | Description                          | Default              |
|-------------------------------|--------------------------------------|----------------------|
| `METASET_OPENAI_BASE_URL`     | OpenAI API–compatible base URL       | `http://localhost:4000` |
| `METASET_OPENAI_API_KEY`      | Optional bearer token                | (none)               |
| `METASET_OPENAI_MODEL`        | Model name for inference             | `gpt-4o-mini`        |

API key is optional for local setups that don’t use auth.

## Key bindings

| Key        | Action |
|------------|--------|
| `↑` / `k`  | Move selection up |
| `↓` / `j`  | Move selection down |
| `a`        | Edit **artist** |
| `t`        | Edit **title** |
| `y`        | Edit **year** |
| `g`        | Open **genre** picker |
| `Enter`    | Confirm current edit |
| `Esc`      | Cancel current edit |
| `s`        | **Save** all files with unsaved edits |
| `i`        | Re-run AI inference for the focused file |
| `w`        | Web lookup for the focused file’s name |
| `W`        | Apply web suggestion to title/year |
| `q` / `Ctrl+C` | Quit |

## Build

```bash
make build
# or
go build -o bin/metaset ./cmd/metaset

# Cross-compile (macOS + Linux)
make build_all
```

Binaries land in `./bin/metaset` or `./bin/metaset-<os>-<arch>`.

## Nix

A development shell with Go 1.26 is provided:

```bash
nix develop
# or via direnv 
direnv allow
```

## Tests and format

```bash
go test ./...
gofmt -w .
```

## Project layout

| Path               | Purpose |
|--------------------|---------|
| `cmd/metaset`      | Application entry point |
| `internal/app`     | Bubble Tea model, layout, key handling, lazy AI, save |
| `internal/ai`      | OpenAI API client and response parsing |
| `internal/audio`   | File discovery and extension filtering |
| `internal/tagger`  | Tag writing (via audiometa) |
| `internal/config`  | Env-based runtime configuration |
| `internal/domain`  | Shared types (e.g. `Metadata`, `FileItem`) |

## License

See repository for license information.
