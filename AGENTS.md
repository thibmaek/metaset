# AGENTS.md

Guidance for coding agents working in this repository.

## Project Overview

- Purpose: terminal app that infers DJ track metadata from filenames and writes tags to audio files.
- Stack: Go 1.26, Bubble Tea TUI, OpenAI API–compatible chat endpoint.
- Entry point: `cmd/metaset/main.go`.
- Core flow:
  - scan a directory for audio files (`internal/audio`); path is first CLI arg or current directory
  - single-screen TUI: left sidebar (file list), right preview (metadata + hints)
  - infer metadata via AI lazily per file on first focus (`internal/ai`)
  - edit tags in preview with keys (a/t/g/y), save current file with `s` (`internal/app`)
  - write tags for the focused file only (`internal/tagger`)

## Repository Layout

- `cmd/metaset`: application bootstrap.
- `internal/app`: Bubble Tea model; single layout (sidebar + preview), key handling, lazy AI per file, save-current-file.
- `internal/ai`: OpenAI API client and response parsing.
- `internal/audio`: file discovery and extension filtering.
- `internal/tagger`: tag writing (MP3, MP4/m4a, FLAC, OGG/Opus via audiometa).
- `internal/config`: env-based runtime configuration.
- `internal/domain`: shared types (`Metadata`, `FileItem`).

## Runtime Configuration

Loaded from environment (and `.env` via `godotenv` in `main`):

- `METASET_OPENAI_BASE_URL` (default: `http://localhost:4000`)
- `METASET_OPENAI_API_KEY` (optional, used as bearer token)
- `METASET_OPENAI_MODEL` (default: `gpt-4o-mini`)

## Common Commands

Prefer `make` for build and clean; use `go` only when there is no make target.

- Run app: `go run ./cmd/metaset [path]` (path optional; defaults to current directory)
- Build: `make build` (single binary to `bin/metaset`). Cross-builds: `make build_all`.
- Clean: `make clean`
- Run tests: `go test ./...`
- Format code: `gofmt -w .`
- Nix shell (optional): `nix develop`

## Coding Standards

- Keep packages focused by layer (`app`, `ai`, `audio`, `tagger`, `config`, `domain`).
- Prefer small, explicit structs over generic maps for metadata payloads.
- Return typed/sentinel errors where behavior differs (for example unsupported file formats).
- Keep TUI update functions deterministic and side effects inside `tea.Cmd` functions.
- Preserve current user-facing language style in UI strings unless asked to change it.
- Avoid introducing heavy dependencies for small helper behavior.

## AI / API Integration Rules

- Keep `internal/ai` resilient to non-perfect model output.
  - Accept fenced JSON responses.
  - Validate/normalize fields before use.
  - Do not suggest or set genre via AI or web search; leave genre empty when unset (no fallback genre).
- Do not require an API key if local OpenAI API–compatible setups omit auth.
- Keep network timeouts explicit on HTTP clients.

## TUI Behavior (internal/app)

- Single screen: left pane = file list (navigate with up/down or j/k), right pane = preview for focused file.
- AI metadata is inferred lazily once per file when first focused; results are cached.
- Edit keys (preview pane): `a` artist, `t` title, `g` genre picker, `y` year. Enter confirms edit, Esc cancels.
- `s` writes tags for all files with unsaved edits; feedback shown in preview per file.
- `q` or Ctrl+C quits. No multi-screen flow; all interaction is in this layout.

## Tag Writing Rules

- Writer uses `github.com/gcottom/audiometa/v3` and supports MP3, MP4 (m4a/m4b/m4p), FLAC, and OGG (Vorbis/Opus). Unsupported extensions (e.g. raw `.aac`) are skipped with `ErrUnsupportedFormat`.
- Do not silently ignore write failures; aggregate and report them in summaries.
- Save key writes all dirty (edited) files; keep behavior idempotent.

## Agent Workflow Expectations

When making changes:

1. Read affected package(s) end-to-end before editing.
2. Keep changes minimal and consistent with existing naming and flow.
3. Run `gofmt -w` on touched Go files.
4. Run `go test ./...` after substantive changes.
5. Use `make build` (or `make build_all`) for builds; use `make clean` for build artifacts.
6. If behavior changes, update this file when guidance should change too.

When adding new features:

- Prefer extension through existing package boundaries rather than creating cross-layer coupling.
- Add tests for parsing, config defaults, and pure logic where practical.
- For new formats, prefer extending the audiometa-supported set or document unsupported extensions clearly.

## Safety Notes

- Never commit secrets from `.env`.
- Assume this may be a dirty working tree; do not revert unrelated local changes.
- Avoid destructive git commands unless explicitly requested.
