# condition-generic

[![Latest Release](https://img.shields.io/github/v/release/SemRels/condition-generic?label=version&color=blue)](https://github.com/SemRels/condition-generic/releases/latest)
[![CI](https://github.com/SemRels/condition-generic/actions/workflows/ci.yml/badge.svg)](https://github.com/SemRels/condition-generic/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/SemRels/condition-generic)](LICENSE)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/SemRels/condition-generic/badge)](https://scorecard.dev/viewer/?uri=github.com/SemRels/condition-generic)
[![REUSE status](https://api.reuse.software/badge/github.com/SemRels/condition-generic)](https://api.reuse.software/info/github.com/SemRels/condition-generic)

Runs one or more shell commands and passes only when every configured command
exits successfully.

This plugin is distributed as the standalone Go binary
`semrel-plugin-condition-generic`. semrel starts the binary and talks to it over the semrel gRPC plugin
protocol (see [Protocol](#protocol)). Install the binary in
`~/.semrel/plugins/` or anywhere on your `$PATH`.

## Installation

```sh
semrel plugin install @semrel/condition-generic
```

This installs the binary from the registry and records its checksums in
`.semrel.lock`. See the [plugin documentation] for configuration, prerequisites,
and dry-run behavior.

### Binary

```bash
go install github.com/SemRels/condition-generic/cmd/plugin@latest
```

### Docker

Pre-built, multi-platform images (linux/amd64, linux/arm64) are published to the
GitHub Container Registry on every release:

```bash
docker pull ghcr.io/semrels/condition-generic:latest
```

Images are signed with [cosign](https://github.com/sigstore/cosign) and include
a full SBOM attestation. Verify the signature:

```bash
cosign verify ghcr.io/semrels/condition-generic:latest \
  --certificate-identity-regexp 'https://github.com/SemRels/condition-generic/.github/workflows/container.yml.*' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```


## Configuration

```yaml
plugins:
  - uses: "@semrel/condition-generic"
    phase: condition
    args:
      command: |
        test -f .github/workflows/container.yml
        git diff --quiet HEAD
```

## Options

Every option can be set as an entry under `args` in `.semrel.yaml`. semrel
passes `args` to the plugin in the gRPC release context. You can also set the
environment variable shown in the table directly (for example as a CI secret)
instead of using `args`; an entry in `args` takes precedence over the
environment variable.

| Argument | Environment variable | Required | Description | Default |
| --- | --- | --- | --- | --- |
| `command` | `SEMREL_PLUGIN_COMMAND` | Primary, required if not using env-var mode | One or more newline-separated shell commands. Each non-empty line is executed independently via `sh -c`, and all commands must exit with status 0 for the condition to pass. | None |
| `env_var` | `SEMREL_PLUGIN_ENV_VAR` | Legacy, optional | Environment variable name to compare for backward-compatible equality checks. Used only when `SEMREL_PLUGIN_COMMAND` is not set. | None |
| `env_value` | `SEMREL_PLUGIN_ENV_VALUE` | Legacy, optional | Expected value for `SEMREL_PLUGIN_ENV_VAR`. Used only when `SEMREL_PLUGIN_COMMAND` is not set. | Empty string |

## `SEMREL_*` release context used

This plugin does not consume any `SEMREL_*` release context variables directly.

User commands run with the plugin's environment plus the release context
(`SEMREL_VERSION`, `SEMREL_TAG_NAME`, `SEMREL_BRANCH`, `SEMREL_DRY_RUN`, ...) and
the plugin settings as `SEMREL_PLUGIN_<KEY>`, so a command can check for
example `test "$SEMREL_BRANCH" = main`.

## Example behavior

Semrel executes each configured command before releasing. If every non-empty
command line exits with 0 the pipeline continues; otherwise the release is
blocked at the first failing command. For backward compatibility, if
`SEMREL_PLUGIN_COMMAND` is not configured, the plugin falls back to comparing
`SEMREL_PLUGIN_ENV_VAR` against `SEMREL_PLUGIN_ENV_VALUE`.

## Testing locally

Build the plugin and call it through semrel, which starts it the same way a
release does:

```sh
task build
semrel plugin call ./bin/plugin --phase condition --arg command='test -f go.mod'
semrel plugin call ./bin/plugin --phase condition --arg command='test -f go.mod' --dry-run --json
```

`semrel plugin call` prints the plugin output and exits non-zero when the
condition fails.

## Protocol

This plugin speaks only the semrel gRPC plugin protocol
([ADR-001](https://github.com/SemRels/semrel/blob/main/docs/adr/ADR-001-grpc-plugin-transport.md),
hashicorp/go-plugin). It requires a semrel core with gRPC plugin support
([SemRels/semrel#432](https://github.com/SemRels/semrel/pull/432)); the legacy
env/stdout/exit-code protocol is no longer supported. Running the binary
directly prints a hint and exits with code 2; `plugin --version` prints the
plugin version.

## License

Apache-2.0

[plugin documentation]: https://www.semrel.io/plugins/conditions/condition-generic/
