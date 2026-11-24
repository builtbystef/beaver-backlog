# Beaver Backlog — Design

A task tracker that lives inside the project it tracks. One directory of
markdown files, a CLI, and a local web UI, all built for humans and coding
agents to use together. No external service, and no database.

This document records the decisions made before writing code. It is the
reference for what v1 is and is not.

## Goals

- Replace GitHub Issues / Jira / Linear / scattered notes for personal and
  small-team software projects.
- The backlog is plain files in the repo, version-controlled with the code.
- Humans and coding agents share the same tool through the CLI or the web UI.
- One static binary, no runtime dependencies, clean and small.

## Non-goals for v1

- JSON output mode, MCP server, or any programmatic API contract.
- Git integration of any kind (auto-commit, branches, hooks).
- Sprints, milestones, estimates, due dates, manual board ordering.
- Archive folder for finished tasks.
- Project configuration file.
- Compatibility with Backlog.md or other existing tools.
- npm / Homebrew packaging.

## Storage

### Location

- Directory `backlog/` at the project root.
- Every command except `init` locates it by walking up from the current
  directory, like git does. If none is found the command fails with
  `no backlog found, run beaver-backlog init`.
- The directory is the only source of truth. No cache, index, or database.

### Parallel checkouts

- The backlog is part of the working tree, so its state is per checkout.
  A `start` in one worktree or branch is invisible to the others until it
  is merged, and `serve` shows only the checkout it was started in.
- Status is therefore not a lock. Two agents in separate worktrees can
  both pick the same unblocked task. Whoever dispatches parallel agents
  hands each one a distinct task ID. This is accepted for v1.

### Task files

- One file per task: `backlog/<id>-<slug>.md`.
- A file is a task only if its name matches `^[23456789abcdefghjkmnpqrstuvwxyz]{4}-.+\.md$`.
  Other files in the directory (such as `README.md`) are ignored.
- An unrelated file whose name happens to match (`spec-auth.md`,
  `team-notes.md`) is treated as a task and reported as one whose
  frontmatter does not parse. That is the signal to move or rename it.
- File content: YAML frontmatter followed by a free-form markdown body.
  There are no required sections or structure in the body.

### Writes

- Every write goes to `.tmp-<random>` in `backlog/` and is then renamed
  over the target, so readers and the file watcher never see a
  half-written task. The temp name cannot match the task pattern.
- Files whose name starts with `.` are ignored everywhere, including by
  `doctor`.

### IDs

- 4 characters from the alphabet `23456789abcdefghjkmnpqrstuvwxyz`
  (lowercase, no `0/o`, `1/l/i`). Random, no prefix, no sequence.
- Parsed from the filename only; not duplicated in frontmatter.
- Generated at creation, regenerated on collision with an existing file.
- Random IDs mean parallel branches and parallel agent worktrees
  practically never mint the same ID. The space is 31^4 (about 923,000)
  and the collision check only sees the local checkout, so a duplicate
  across branches is possible and merges cleanly in git because the
  slugs differ. `doctor` reports it; the fix is to rename one file by
  hand and update the references to it. There is no re-ID command in v1.
- In frontmatter, IDs are always strings. The tool reads the raw scalar
  text whatever YAML would infer (`2345` and `2e45` are valid IDs, not
  numbers) and always writes IDs double-quoted.
- Every command that takes an ID accepts any unambiguous prefix.

### Slug and renames

- Slug derived from the title: lowercase ASCII, words joined by `-`,
  max 60 characters.
- A title that yields an empty slug (no ASCII letters or digits, such as
  a non-Latin script or emoji) gets the literal slug `task`:
  `<id>-task.md`.
- Changing a task's title (CLI or UI) renames the file to match. Git detects
  this as a rename because the content barely changes.
- Agents are told to reference tasks by ID, never by path.

### Frontmatter schema

| Field        | Type            | Required | Notes                                        |
|--------------|-----------------|----------|----------------------------------------------|
| `title`      | string          | yes      |                                              |
| `status`     | enum            | yes      | `todo`, `in-progress`, `done`, `canceled`     |
| `priority`   | enum            | yes      | `low`, `medium`, `high`, `critical`           |
| `labels`     | list of strings | no       |                                              |
| `assignee`   | string          | no       | free text; a human name or an agent name      |
| `parent`     | task ID         | no       | makes this a subtask; one level deep          |
| `blocked_by` | list of task IDs| no       |                                              |
| `created`    | RFC 3339 UTC    | yes      | `2026-10-24T09:14:02Z`                        |
| `updated`    | RFC 3339 UTC    | yes      | rewritten when the tool changes the task      |

Rules:

- The tool writes fields in the order above.
- Optional fields are omitted when empty.
- Defaults on create: `status: todo`, `priority: medium`.
- Unknown keys are preserved on every write, with their values, order,
  comments, and quoting style, so people and agents can extend tasks
  with their own fields.
- A tool write re-encodes the whole frontmatter, which normalizes
  layout: blank lines between keys are dropped, block lists are
  re-indented to 2 spaces, and spacing before inline comments is
  collapsed. Long lines are not wrapped. The body is never touched.
- "Blocked" is not a status. A task is blocked when any ID in `blocked_by`
  refers to an existing task that is not `done` or `canceled`. An ID with
  no matching task does not block, so deleting a task never strands the
  work that waited on it.
- Subtasks are one level deep: a task with a `parent` cannot itself be a
  parent. The tool refuses a write that would break this.
- `updated` is rewritten only when the tool actually changes the task; a
  command that changes nothing leaves the file untouched. Direct file
  edits do not bump it, so it is display and sort data, not a version.
- Two branches that both change the same task through the tool will
  conflict on the `updated` line when merged. Either side is a correct
  resolution.

Example:

```markdown
---
title: Fix login timeout on slow connections
status: in-progress
priority: high
labels: [auth, bug]
assignee: claude
blocked_by: ["m4qd"]
created: 2026-10-24T09:14:02Z
updated: 2026-10-24T11:40:19Z
---

Users on 3G see a spinner forever because the auth token request has a 5s
timeout. Raise it and show an error state.
```

## CLI

- Binary name: `beaver-backlog`. Users who want something shorter add a
  shell alias (`alias bbl=beaver-backlog`). No second binary is shipped.
- Human-readable output only. There is no JSON mode in v1; earlier
  experience showed agents read the markdown output more easily and the
  JSON was noisier. Programmatic consumers can be served later through
  the HTTP API or an added flag.
- Honors `NO_COLOR`. No spinners or interactive prompts.
- Exit code 0 on success, 1 on any failure.

### Commands

```
beaver-backlog init                      create backlog/ and write the AGENTS.md pointer
beaver-backlog add "title" [flags]       create a task, print its id
beaver-backlog ls [term] [filters]       list tasks
beaver-backlog show <id>                 print the task file verbatim
beaver-backlog edit <id> [flags]         change fields; with no flags, open $EDITOR
beaver-backlog start <id>                status -> in-progress
beaver-backlog done <id>                 status -> done
beaver-backlog cancel <id>               status -> canceled
beaver-backlog reopen <id>               status -> todo
beaver-backlog rm <id>                   delete the task file
beaver-backlog doctor                    validate the backlog directory
beaver-backlog serve [--port N] [--open] run the local web UI
```

### `init`

- Creates `backlog/` with a short `README.md` explaining the format. The
  README keeps the directory present in git while empty and is never
  parsed as a task.
- Appends a two-line pointer to `AGENTS.md` at the project root, creating
  the file if missing. Only `AGENTS.md` is written; it is the one
  standard file coding agents read. `CLAUDE.md` is never read or touched.
- Idempotent: running it again changes nothing.

### `add`

- `add "title"` creates the task and prints the new ID.
- Flags: `--body <text>` (or `--body -` to read stdin), `--priority`,
  `--label` (repeatable, sets the list), `--assignee`, `--parent`,
  `--blocked-by` (repeatable), `--status`.
- Body is empty unless provided. No template sections are seeded.

### `ls`

- One aligned line per task: `id  status  priority  title`.
  Labels and assignee are shown when filtering by them or with `-l`.
- Blocked tasks carry a marker. Subtasks are indented under their parent.
  A subtask whose parent is filtered out is printed unindented at the
  top level.
- Default sort: priority descending, then `created` ascending.
- `done` and `canceled` are hidden unless `--all`.
- Filters: `--status`, `--label`, `--assignee`, `--unblocked`,
  `--parent <id>`, plus an optional free-text term that matches titles
  only. Body search is left to `grep`.

### `show`

- Prints the file exactly as it is on disk: frontmatter and body, no
  reformatting, no colorization.

### `edit`

- Flags: `--title` (also renames the file), `--body` / `--body -`,
  `--status`, `--priority`, `--assignee`, `--parent` (`""` clears),
  `--label <x>` adds, `--unlabel <x>` removes, `--blocked-by <id>` adds,
  `--unblock <id>` removes.
- An empty string clears any optional scalar: `--assignee ""` and
  `--parent ""` remove the field. Required fields reject `""`.
- With no flags, opens the file in `$VISUAL`, then `$EDITOR`, then `vi`.
  When the editor exits the file is re-parsed. If the content changed,
  `updated` is bumped and the file is renamed if the title changed. If
  it no longer parses, the file is left as the editor saved it and the
  command exits 1 pointing at `doctor`.

### Status shortcuts and `rm`

- `start`, `done`, `cancel`, `reopen` set the status and touch `updated`.
- `start` on a blocked task and `done` on a parent with open subtasks go
  through but print a one-line warning.
- `rm` deletes without confirmation. The file is under version control.
  If other tasks still name the deleted ID in `parent` or `blocked_by`,
  `rm` prints a warning listing them. It does not refuse and does not
  rewrite those tasks.

### `doctor`

Walks `backlog/`, parses every task file, prints findings grouped as
errors and warnings. Exit 1 if there are errors. Report only; no `--fix`.

Errors:

- Frontmatter does not parse.
- Missing required field.
- Invalid `status` or `priority` value.
- Duplicate ID across two files. The message says to rename one file by
  hand and update the references to it.
- `parent` or `blocked_by` refers to a nonexistent ID.
- `parent` refers to a task that itself has a parent. This covers
  nesting deeper than one level, self-reference, and cycles.
- `blocked_by` cycle, including a task that lists itself.

Warnings:

- Slug does not match the current title (only possible via hand edits).
- `blocked_by` refers to a `done` or `canceled` task.
- Non-task files in the directory other than `README.md` and dotfiles.

Reference checks run in `doctor` only. Commands do not check for
`blocked_by` cycles on write.

### Malformed files in normal commands

`ls`, the web UI, and every other reader skip a file that does not parse,
print a one-line warning on stderr pointing at `doctor`, and continue.
Never crash, never silently hide.

## Agent integration

- `init` writes the pointer to `AGENTS.md`:

  ```
  This project tracks work with Beaver Backlog (tasks live in `backlog/`).
  Run `beaver-backlog --help` before reading or changing the backlog.
  ```

- The root `--help` text carries a short workflow section at the top
  (find unblocked work, `start` it, work, `done` it; reference tasks by
  ID; the body is free-form markdown you may edit directly; status is
  per checkout and is not a lock, so when working in parallel take only
  the task ID you were given) followed by
  the command reference. The help is the single entry point; nothing
  else is copied into the repo so nothing goes stale.
- Agents may edit task files directly with their file tools. The body has
  no imposed structure; a developer's prompts or skills decide whether to
  keep a progress log, acceptance criteria, etc.

## Web UI

Served by `beaver-backlog serve`.

- Binds `127.0.0.1` on port 4242 by default, falls to the next free port
  if taken so several projects can run side by side. `--port` overrides.
  Prints the URL; `--open` launches the browser.
- Views: board (one column per status), list, task detail.
- Full create, edit, delete.
- Board: dragging a card between columns changes only its status. Within
  a column cards are ordered by the selected sort; there is no manual
  ordering and no `rank` field.
- Filters (status, label, assignee, title search) and sort (priority,
  created, updated) are stored in the URL query string so views are
  bookmarkable. Nothing is stored server-side.
- Task detail: an edit form with current state and a save button.
  Status and priority as selects, labels as a tag input, assignee as
  text, parent as text with ID autocomplete. Body in a plain textarea
  holding the raw markdown, with a toggle to a rendered preview.
- The body is never re-serialized: what is typed is what is written, so
  there is no formatting normalization and no parse failure on bodies
  containing stray `<tag>` or `{`. A WYSIWYG editor was rejected for
  those two reasons.
- Live updates: the server watches `backlog/` with fsnotify, debounces
  events by about 100 ms, and sends a "changed" ping over Server-Sent
  Events. The UI re-fetches. Cards are keyed by ID so a renamed file
  re-renders in place.
- Conflicts: every read returns a version token, the SHA-256 of the
  file bytes. The UI sends it back on save and delete; the server
  rejects the request if the file's current hash differs and the UI
  shows "changed on disk, reload". No merging. `updated` is not used
  for this because direct file edits do not change it.
- Theme follows the system light/dark preference.

### HTTP API

- Small JSON API under `/api/` used by the SPA: list, get, create,
  update, delete, and the SSE event stream.
- Built with Huma on the standard library `ServeMux` (`humago` adapter).
  Operations are declared with typed Go input and output structs, and
  Huma derives an OpenAPI 3.1 spec from them. The SSE stream is
  registered through `huma/sse`, so its event type is in the spec too.
- Huma validates request shape (types, enums, required fields) against
  the schema. `internal/core` still enforces every rule itself, because
  the CLI goes through it without Huma.
- Errors use Huma's RFC 9457 problem-details JSON, including the
  stale-hash rejection.
- Internal and unversioned in v1. The spec exists to type the frontend
  and is not a published contract. It is not served at runtime: the
  built-in docs UI (which loads from a CDN), `/openapi.json`, and
  `/schemas` are all disabled.
- Binding to loopback does not stop a web page in the user's browser
  from reaching the API, so the server also checks every request:
  - `Host` must be `127.0.0.1:<port>` or `localhost:<port>`, otherwise
    403. This blocks DNS rebinding.
  - Mutating requests (anything but GET/HEAD) must carry an `Origin`
    matching the server's own, and any request with a body must have
    `Content-Type: application/json`, otherwise 403. This blocks
    cross-site requests. A bodyless `DELETE` is exempt from the
    `Content-Type` rule because the Hey API fetch client drops
    `Content-Type` when there is no body, and a cross-site `DELETE` already needs a CORS
    preflight that the server never grants.
  - These checks are plain `net/http` middleware wrapping the mux, in
    front of Huma.
- All logic lives in the core package; the API and the CLI are thin
  interfaces over it. A future JSON mode or MCP server plugs in the same
  way.

## Stack

Mirrors Beaver Blueprint wherever the backlog has no reason to differ.

- Go 1.27, Cobra for the CLI, Huma v2 mounted on standard library
  `net/http` through its `humago` adapter. Viper is not used: there is
  no configuration to load.
- YAML through `go.yaml.in/yaml/v4`, maintained by the YAML org.
  Frontmatter is decoded into a `yaml.Node`, edited in place, and
  re-encoded by a dumper with `WithIndent(2)` and `WithLineWidth(-1)`
  (v4 wraps at 80 columns by default). Alternatives tested and rejected:
  - `go.yaml.in/yaml/v3`: same node API and identical output with those
    options, but maintenance only; new work lands in v4.
  - `goccy/go-yaml`: keeps blank lines and indentation, but replacing a
    value drops its inline comment and new nodes have to be built by
    parsing snippets.
- `fsnotify` for watching.
- Frontend: React 19, TypeScript 7, Tailwind 4, Base UI
  (`@base-ui/react`) for components, `@dnd-kit/react` for the board,
  `react-markdown` for the body preview. `@dnd-kit/react` is the
  maintained successor to `@dnd-kit/core`, which has had no release
  since 2024; it is pre-1.0, and the board only needs dragging between
  columns. Preact was considered and rejected because Base UI does not
  support it; bundle size is irrelevant for a localhost tool.
- Frontend toolchain: Vite+ (`vp`), following the `carbon-fiber`
  template. It wraps Vite 8 with Rolldown for dev and build, Oxfmt for
  formatting, Oxlint for linting, and tsgolint (on the TypeScript 7
  native compiler) for type-aware lint and type checking, all configured
  in `web/vite.config.ts`. `vp check` is the single static check. No
  ESLint or Prettier: typescript-eslint does not support TypeScript 7.
- Package manager: pnpm, with carbon-fiber's supply-chain policy in
  `web/pnpm-workspace.yaml` (4-day minimum release age, no dependency
  build scripts, no exotic transitive sources, no trust downgrades,
  strict engines). `web/` is self-contained: nothing JavaScript lives at
  the repository root.
- API client: Hey API (`@hey-api/openapi-ts` with its bundled
  `@hey-api/client-fetch` plugin) turns the spec into TypeScript types, an
  SDK function per operation, and a fetch client. `openapi-typescript`
  and `openapi-fetch` were the original plan; they were dropped because
  `openapi-typescript` is in maintenance mode. The SSE stream is consumed
  with a plain `EventSource`; its payload type comes from the same
  generated files.
- Frontend built to `web/dist` and embedded with `go:embed` by
  `web/embed.go`. End users never need Node.

### Versions

Checked 2026-11-24 and pinned exactly. Each is the newest release that
satisfies the 4-day minimum release age; where the newest is younger,
the previous release is used and the newest is noted.

Go (`go.mod`):

| Dependency                          | Version | Notes                                  |
|-------------------------------------|---------|----------------------------------------|
| Go                                  | 1.27    | latest 1.27.4                          |
| `github.com/spf13/cobra`            | v1.10.2 |                                        |
| `github.com/danielgtaylor/huma/v2`  | v2.41.0 | with the `humago` adapter and `sse`    |
| `go.yaml.in/yaml/v4`                | v4.0.0  |                                        |
| `github.com/fsnotify/fsnotify`      | v1.10.1 |                                        |

Frontend (`web/package.json`):

| Dependency              | Version                     | Notes                                       |
|-------------------------|-----------------------------|---------------------------------------------|
| Node                    | 26.13.1 (LTS)               | `web/.node-version`, `engines >=26`         |
| pnpm                    | 12.22.0                     | latest 12.23.0 too new                      |
| `vite-plus`             | 1.6.0                       | held back from 1.7.0+; see below            |
| `vite`                  | `@voidzero-dev/vite-plus-core@1.6.0` | npm alias; bump with `vite-plus` |
| `typescript`            | 7.0.2                       | editor and tooling; `vp check` uses tsgolint |
| `react`, `react-dom`    | 19.3.1                      |                                             |
| `@types/react`, `@types/react-dom` | 19.3.0           |                                             |
| `@vitejs/plugin-react`  | 6.3.0                       |                                             |
| `tailwindcss`, `@tailwindcss/vite` | 4.3.5            |                                             |
| `@base-ui/react`        | 1.9.0                       |                                             |
| `@dnd-kit/react`        | 0.5.3                       | pre-1.0                                     |
| `react-markdown`        | 10.1.0                      |                                             |
| `@hey-api/openapi-ts`   | 0.0.0-next-20260930190945   | prerelease; see below                       |

Tools: just 1.59.0, goreleaser v2.20.3, golangci-lint v2.15.0.

Two pins need care:

- `@hey-api/openapi-ts` stable (0.99.0) imports the TypeScript compiler's
  JS API, which TypeScript 7 no longer ships, and its peer range cannot
  be satisfied alongside TypeScript 7. The `next` prerelease does not
  depend on `typescript` and generates code that type-checks under 7.
  Move to the first stable release that does the same.
- vite-plus stays on 1.6.0. From 1.7.0 it type-checks with `tsrs`, and
  pnpm's trust policy rejects that package as a possible takeover because
  the npm name belonged to an unrelated publisher before the Oxc project
  took it over. Staying on 1.6.0 keeps the policy free of exclusions.
  When moving past it, note that 1.7.0 also switches the core alias to
  Vite-style versions (`vite-plus-core@8.3.x`).

### Repository layout

```
cmd/beaver-backlog/          main package
internal/core/               discovery, parsing, writing, IDs, slugs, validation
internal/cli/                Cobra commands (thin layer over internal/core)
internal/server/             Huma API, SSE, request checks, static file serving
internal/server/openapigen/  writes web/openapi.json
web/                         Vite+ React app; web/dist is embedded by web/embed.go
web/openapi.json             generated, committed
web/src/api/generated/       Hey API client, generated, committed
DESIGN.md                    this file
justfile                     build tasks
.goreleaser.yaml             release config
.github/                     CI workflow and Dependabot
LICENSE                      MIT
```

`internal/server` takes the UI as an `fs.FS` and does not import `web`,
so `openapigen` builds before `web/dist` exists.

### Development workflow

- `just web` builds the frontend; `just openapi` regenerates the OpenAPI
  document and TypeScript client; `just build` runs both then builds the
  Go binary. The Go build fails loudly if `web/dist` is missing.
- `just check` runs `go vet`, golangci-lint, and `vp check`; `just test`
  runs the Go tests; `just ci` adds the codegen diff check. CI runs
  `just ci` with SHA-pinned actions.
- During UI development `just dev` (`vp dev`) proxies `/api` to a
  running `beaver-backlog serve`. The proxy rewrites `Host` and `Origin`
  to the server's own so the request checks pass; the server has no dev
  mode that relaxes them.
- Releases via goreleaser: linux, macOS, Windows on amd64 and arm64.
  Linux is the day-to-day tested platform. `go install` is not
  supported: `web/dist` is gitignored, so the module source has no built
  UI to embed and the build fails. Install from a release binary, or
  clone and run `just build`.

## Testing

- `internal/core`: golden-file tests for parsing and writing, table
  tests for ID and slug generation, validation tests mirroring `doctor`.
  The golden files include numeric-looking IDs (`2345`, `2e45`) in
  `parent` and `blocked_by`.
- `internal/cli`: command tests against a temporary directory.
- `internal/server`: `httptest` cases for the stale-hash rejection and
  the `Host` / `Origin` / `Content-Type` checks.
- API drift: `just openapi-check` regenerates and fails on
  `git diff --exit-code` over `web/openapi.json` and
  `web/src/api/generated`, so a Go change that alters the API without
  regenerating fails, and the TypeScript type check catches frontend
  code the change breaks.
- Frontend: `vp check` (format, lint, type check) only; no component
  tests in v1.

## Sibling project

Beaver Blueprint is a planned sibling tool shipped as its own binary from
its own repository. Beaver Backlog's internals are kept as clean packages
so shared code (markdown/frontmatter handling, directory discovery,
embedded-UI plumbing) can be extracted into a shared module later if
duplication becomes a problem.

## Prior art consulted

- Backlog.md: markdown tasks in `backlog/tasks`, Bun runtime, sequential
  IDs, web kanban, MCP. Borrowed: `init` writing an agent pointer, the
  one-file-per-task layout. Rejected: runtime dependency, sequential IDs,
  the larger model (docs, decisions, acceptance criteria).
- git-bug: issues stored as commit chains in git refs. Rejected: opaque
  to humans and agents.
- agent-browser: flat verb commands, help as the entry point for agents,
  terse output. Borrowed: those three.
