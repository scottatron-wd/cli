# Copilot instructions for the Buildkite CLI (bk)

Use these notes to be productive immediately in this repo.

## Big picture
- Single binary Go CLI built with Cobra. Entrypoint: `cmd/bk/main.go`; root command wiring: `pkg/cmd/root/root.go`.
- A central `factory.Factory` (in `pkg/cmd/factory`) provides config, GraphQL and REST clients, git repo, and version.
- Errors are standardized via `internal/errors` and rendered with a custom handler in `cmd/bk/main.go`. Prefer returning errors; let the handler format/exit.
- Config comes from `internal/config` using Viper: user-scoped config in `~/.config/bk.yaml`; local repo config in `./.bk.yaml`. Tokens are user-only (never local).
- API access:
  - GraphQL via genqlient (`genqlient.yaml`), queries live in `internal/**/*.graphql` and `pkg/**/*.graphql`, codegen into `internal/graphql/generated.go`.
  - REST via `github.com/buildkite/go-buildkite/v4`.

## Everyday workflows
- Run: `go run cmd/bk/main.go --help`
- Test: `go test ./...`
- Lint (repo standard): `docker-compose -f .buildkite/docker-compose.yaml run golangci-lint golangci-lint run`
- Generate GraphQL types: `go generate` (see `generate.go`). If `schema.graphql` is missing it will fetch from Buildkite using `BUILDKITE_GRAPHQL_TOKEN`.
- Local env you’ll often need: `BUILDKITE_API_TOKEN`, `BUILDKITE_ORGANIZATION_SLUG`; optional overrides: `BUILDKITE_GRAPHQL_ENDPOINT`, `BUILDKITE_REST_API_ENDPOINT`.
- First-time setup for humans: `bk configure` writes user config and token.

## Command structure and conventions
- New commands follow: `func NewCmdX(f *factory.Factory) *cobra.Command` under `pkg/cmd/<x>/...`, then register in `pkg/cmd/root/root.go`.
- Apply configuration validation via `PersistentPreRunE: validation.CheckValidConfiguration(f.Config)`. If a command should work without a token, append its path to `pkg/cmd/validation/config.go:CommandsNotRequiringToken` (e.g. "pipeline validate").
- Use `f.GraphQLClient` for GraphQL and `f.RestAPIClient` for REST; always respect endpoints from `f.Config`.
- Prefer `internal/errors` helpers (e.g. `NewValidationError`, `NewAPIError`, `WithSuggestions`) over ad-hoc error strings; the main error handler maps to exit codes and prints tips.

## GraphQL specifics
- Put operations in a nearby `*.graphql` file (examples: `pkg/cmd/job/retry.graphql`, `internal/cluster/list_queues.graphql`).
- After changing queries or `schema.graphql`, run `go generate`. Generated types appear in `internal/graphql/generated.go`.
- Note: `genqlient.yaml` binds `JSON`/`YAML` scalars to `string` in this project.

## Config model (what goes where)
- User config (`~/.config/bk.yaml`): selected org and API tokens per org (see `internal/config.Config`).
- Local repo config (`.bk.yaml` at repo root): non-secret preferences (e.g., `pipelines:` list, `selected_org`). Tokens are never stored here.

## CI/release hints
- Buildkite pipeline runs lint, tests, and GoReleaser via `.buildkite/pipeline.yml` and `.buildkite/docker-compose.yaml`.
- Release is automated from `main` with tagging scripts in `.buildkite/`.

## When adding features, do
- Reuse `factory` for dependencies; avoid global state.
- Return typed CLI errors; don’t call `os.Exit`—main handles it.
- Add `.graphql` ops near the command and regenerate types.
- If a command must work unauthenticated, explicitly whitelist it in validation.
