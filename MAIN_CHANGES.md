# Main Branch Changes Since hack Branch

**Analysis Date**: 2025-11-10  
**Commits in main since hack branched**: 26 commits  
**Changes**: 7,502 insertions, 577 deletions across 49 files

---

## Major Features Added

### 1. **Pipeline Migration Command** (`v3.14.0`)
- New `bk pipeline migrate` command to convert GitHub Actions workflows to Buildkite pipelines
- Uses AI-powered migration API endpoint
- Supports multiple vendors (GitHub Actions, GitLab CI, Jenkins, etc.)
- Job status polling with configurable timeout
- Output to file or stdout

### 2. **Build List Command** (`v3.10.0`)
- New `bk build list` command with extensive filtering options
- Supports filtering by branch, commit, creator, state, metadata
- Added `--no-limit` option to fetch all builds
- Fixes for duplicate builds in pagination

### 3. **Job Management** (`v3.11.0`)
- New `bk job list` command with filtering capabilities
- New `bk job cancel` command with GraphQL mutation
- Queue-based filtering for jobs
- Enhanced job viewing and management

### 4. **Agent Management** (`v3.10.0`)
- New `bk agent pause` command
- New `bk agent resume` command  
- Enhanced `bk agent list` with better filtering
- Added output format support (JSON/YAML) to agent commands

### 5. **Pipeline List Command**
- New `bk pipeline list` command
- Lists pipelines for an organization

### 6. **API Command Enhancement** (`v3.13.0`)
- Can now use GraphQL query files via `-f` flag
- Validates GraphQL syntax and operations
- Requires named operations for file-based queries

---

## Architecture Changes

### **CLI Framework Migration** 
- Migrated entrypoint from `cmd/bk/main.go` to `main.go`
- Integrated Kong for command parsing (major refactor)
- Moved generate.go to `cmd/generate/generate.go`

### **Pipeline Resolver Optimization** (`#552`)
- Optimized pipeline filtering by repository in API calls
- Performance improvements for pipeline resolution

---

## Bug Fixes

### **Block Steps Handling** (`v3.13.1`)
- Fixed handling of block steps in builds

### **Brew Formula Path** (`#543`)
- Fixed brew installation path

### **Build View Shorthand** (`#535`)
- Added `-p` shorthand for `--pipeline` flag in `bk build view`

---

## Dependency Updates

Multiple dependency bumps including:
- `github.com/buildkite/go-buildkite/v4`: 4.5.1 → 4.9.1
- `github.com/vektah/gqlparser/v2`: 2.5.30 → 2.5.31
- `github.com/charmbracelet/huh`: 0.7.0 → 0.8.0
- `github.com/charmbracelet/bubbletea`: 1.3.6 → 1.3.10
- `github.com/spf13/viper`: 1.20.1 → 1.21.0
- `github.com/spf13/cobra`: 1.9.1 → 1.10.1
- `golang.org/x/term`: 0.34.0 → 0.36.0
- `golang.org/x/sync`: 0.16.0 → 0.17.0
- Various other minor updates

---

## GraphQL Schema Updates

- Massive expansion of `internal/graphql/generated.go` (3,769 line changes)
- New GraphQL operations for:
  - Job cancellation
  - Job listing and filtering
  - User email queries
  - Enhanced agent queries

---

## Testing Additions

New test files added:
- `pkg/cmd/agent/list_test.go`
- `pkg/cmd/agent/pause_test.go`
- `pkg/cmd/agent/resume_test.go`
- `pkg/cmd/build/list_test.go`
- `pkg/cmd/job/cancel_test.go`
- `pkg/cmd/job/list_test.go`
- `pkg/cmd/pipeline/migrate_test.go`

---

## Notable Configuration Changes

- Added `genqlient.yaml` bindings
- Updated `.goreleaser.yaml` configuration
- Modified agent and build view to support multiple output formats

---

## Potential Conflicts with hack Branch

### **High Risk Areas:**

1. **`pkg/cmd/build/view.go`**: Both branches modified this file
   - hack: Added `--commit`, `--head`, `--wait` flags
   - main: Added `-p` shorthand for pipeline, output format support
   - **Merge conflict likely**

2. **`internal/build/models/view.go`**: Modified in main
   - May conflict with hack branch changes

3. **`pkg/cmd/validation/config.go`**: Modified in main
   - Added "pipeline migrate" to non-token commands
   - Potential conflict if hack branch also modified validation

4. **Main entry point restructure**: 
   - main moved `cmd/bk/main.go` → `main.go`
   - This is a significant architectural change

### **Medium Risk Areas:**

1. **GraphQL schema**: Massive regeneration in main
   - hack branch may need to regenerate if it uses GraphQL

2. **Dependencies**: Multiple version bumps
   - hack branch may need to update `go.mod`/`go.sum`

---

## Recommendation

Your hack branch will need careful merging, especially around:
1. `pkg/cmd/build/view.go` - conflicts are almost certain
2. The new main.go architecture change
3. Updated GraphQL generated code
4. Multiple dependency updates

Consider rebasing hack onto main to resolve conflicts incrementally rather than a single large merge.
