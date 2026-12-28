# Changelog

## [Unreleased]

## [1.1.0] - 2026-12-28

- `jirafs --version` and `jirafs version` print the build version, commit and Go version; the `-v` alias is removed.
  `bin/build --version` prints the version that would be embedded, and `BUILD_VERSION` overrides it.

## [1.0.0] - 2026-11-28

First stable release. `jirafs` mirrors Jira issues as Markdown files, shows what
would change, and writes back only on explicit `--apply`.

### Core workflow

- `jirafs init` sets up an instance and project (`--set-current`, `--git`);
  `jirafs use` selects the active project.
- `jirafs pull [scope|KEY]` mirrors issues into local files. Named scopes are
  JQL-backed (`my-issues`, `current-sprint`, custom), refresh is incremental
  per scope, and per-issue failures are isolated.
- `jirafs diff [KEY...]` previews changes (`--exit-code`, summary output).
- `jirafs push [KEY|file...]` writes to Jira only with `--apply`. It creates
  draft issues idempotently, checks createmeta for missing required fields,
  and applies status changes through transitions.
- `jirafs status` lists `conflicted`, `modified` and `draft` files offline;
  `--porcelain` is script-friendly. `jirafs doctor` diagnoses config, auth and
  endpoints.
- `jirafs new` (with `--prompt` / `--from` for AI-assisted creation),
  `jirafs archive`, and `jirafs board`.
- `--dry-run` on push, pull, new and archive commands.

### Safety and conflicts

- Three-way merge of local edits with remote on `pull`, using a stored base
  snapshot per issue; conflicts are recorded in frontmatter, shown in
  `status`, block `push`, and are resolved with
  `jirafs resolve --keep local|remote`. Backups are written before merging.
- Per-field conflict detection against the base snapshot.
- Gone issues are archived and moved issues renamed on `pull`.

### Git-backed mirror (opt-in)

- `git: true` / `jirafs init --git` commits what `pull` and `push --apply`
  write, leaving user-edited files uncommitted, and uses the last sync commit
  as merge base.

### Jira and credentials

- Fields: summary, description, labels, priority, assignee, fix versions,
  links, sub-tasks, parent, custom fields, recent comments (read-only).
- Credential refs: `env://`, `file://`, `op://`; auth types `basic`,
  `atlassian_api_token`, `bearer_token`.
- HTTP: 30s timeout, retry on 429/503 with `Retry-After`, TLS verification,
  token-paginated `search/jql` with v2 fallback, full field errors on 400.
- Opt-in `jira-connect` adapter.

### Tooling

- `bin/jirafs` cached checkout launcher, `bin/install --link`, `bin/setup`,
  `bin/workflows`, and generated CLI docs (`bin/gendocs`).
- `jirafs --version` reports the git-described build version.

### Fixes in this cycle

- Incremental pull window no longer starts after the cursor in any timezone.
- `pull` supports verbose progress output.
- Retry attempts are reported without a synthetic response header, and
  `context.Canceled` stays matchable.
