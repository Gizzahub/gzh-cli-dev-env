# gzh-cli-dev-env

## Development workflow — user decision 2026-11-18

- Use the CE task runtime for worktree lifecycle and integration:
  `ce task run-doctor`, `run-start <card-id> --type <type>`, work and push in
  the task worktree, `run-status`, then `run-finish` from the primary checkout.
  `.ce/task-runtime.yaml` is the tracked declaration; worktree placement comes
  from the machine's CE defaults. This replaces the 2026-11-06 plain-Git rule.
- This repository keeps no task board. Its cards live only in the
  gzh-cli-devbox board; name the run after that card's ID. `tasks/` is ignored
  here; do not create cards or receipts in this repository.
- Run the repository's applicable source checks and keep failures visible.
  Documentation and workflow-only changes require diff checks and relevant
  Markdown/configuration or workflow checks; do not require unrelated Go test
  suites for prose edits.
- GitLab CI is not required to build, test, or contribute. GitHub Actions and
  server-side branch rules are separate and must still be respected where present.
- Preserve in-file locked regions. Do not change machine-global installed tools
  or unrelated repositories as part of this repository's workflow.

This file provides LLM-optimized guidance for Claude Code when working with this repository.

______________________________________________________________________

Use [the CI declaration](dva.yml) and `dva ci --list --json` to choose a gate.
Follow `quality:verification-workflow` for evidence. The optional `dva ci context`
profile requires CE and checks resolved documentation references locally.

## Quick Start (30s scan)

**Library**: `gzh-cli-dev-env` (Development Environment Management)
**Architecture**: Interface-driven design (follows gzh-cli-git pattern)
**Go Version**: 1.26+ (development toolchain: 1.27.4; see `go.mod`)
**Main Branch**: `master`

Core principle: ServiceSwitcher interface for unified cloud/container/SSH environment switching.

______________________________________________________________________

## Top 10 Commands

| Command                 | Purpose               | When to Use           |
| ----------------------- | --------------------- | --------------------- |
| `make build`            | Build library         | After changes         |
| `make test`             | Run all tests         | Full test feedback    |
| `make fmt && make lint` | Format + lint         | Go source feedback    |
| `make dev`              | Quick dev cycle       | Rapid iteration       |
| `make cover`            | Coverage report       | Check coverage        |
| `go test ./pkg/... -v`  | Test specific package | Focused testing       |
| `make clean`            | Clean artifacts       | Fresh start           |
| `make info`             | Show project info     | Quick reference       |

______________________________________________________________________

## Core Interfaces

### ServiceSwitcher (pkg/environment/interfaces.go)

```go
type ServiceSwitcher interface {
    Name() string
    Switch(ctx context.Context, config interface{}) error
    GetCurrentState(ctx context.Context) (interface{}, error)
    Rollback(ctx context.Context, previousState interface{}) error
}
```

Implementations: AWSSwitcher, GCPSwitcher, AzureSwitcher, DockerSwitcher, KubernetesSwitcher, SSHSwitcher

### ServiceChecker (pkg/status/interfaces.go)

```go
type ServiceChecker interface {
    Name() string
    CheckStatus(ctx context.Context) (*ServiceStatus, error)
    CheckHealth(ctx context.Context) (*HealthStatus, error)
}
```

______________________________________________________________________

## Absolute Rules (DO/DON'T)

### DO

- ✅ Use interfaces for all service implementations
- ✅ Select verification for the change using the CI declaration above
- ✅ Maintain 80%+ test coverage for core logic
- ✅ Keep pkg/ dependencies minimal (stdlib preferred)
- ✅ Use context.Context for all operations

### DON'T

- ❌ Add external dependencies to pkg/ without review
- ❌ Put CLI-specific code in pkg/ (that goes in cmd/)
- ❌ Skip error handling for cloud API calls
- ❌ Store credentials in code or config

______________________________________________________________________

## Integration with gzh-cli

This library is consumed by gzh-cli as a wrapper:

```go
// In gzh-cli/cmd/dev_env_wrapper.go
import (
    "github.com/gizzahub/gzh-cli-dev-env/pkg/environment"
    "github.com/gizzahub/gzh-cli-dev-env/pkg/aws"
)

func newDevEnvCmd() *cobra.Command {
    switcher := environment.NewEnvironmentSwitcher()
    switcher.Register(aws.NewSwitcher())
    // ...
}
```

______________________________________________________________________

## Git Commit Format

```
{type}({scope}): {description}
```

**Types**: feat, fix, docs, refactor, test, chore
**Scope**: environment, status, aws, gcp, azure, docker, k8s, ssh, config, tui

______________________________________________________________________

**Last Updated**: 2026-10-27
**Status**: Initial scaffolding
