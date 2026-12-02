# POLIS V6

> Deterministic, evidence-driven software delivery for AI-assisted engineering.

POLIS is a Go CLI and delivery protocol for validating, packaging, inspecting,
signing, and safely applying code changes.

![POLIS banner](./polis-banner.png)

## Why POLIS

- Makes requirements, tests, evidence, and change scope explicit.
- Checks proposed Red probe paths against the locked test scope before capture.
- Applies configurable validation with strict, safe defaults.
- Runs configured project gates locally without producing a delivery package.
- Produces verifiable `.polis` delivery packages and detached signatures.
- Preserves repository integrity through isolated validation and transactional apply.
- Includes a portable offline runtime for coding agents without the source tree.

## Choose the agent workflow

For a task involving locked proof or a package, start with the
[agent routing guide](docs/workflows/agent-routing.md). Use your installed
`polis help <command>` to confirm syntax and availability.

- **Remote/web agent handing a change to another checkout:** a producer with the
  source checkout and POLIS runtime builds a disposable `.polis` package outside
  the repository; the consumer verifies, preflights, and applies it. See the
  [remote delivery guide](docs/workflows/web-agent-delivery.md).
- **Local coding agent already working in the checkout:** use locked development
  proof and `polis workspace validate`; no delivery package is needed or created.
  See the [local workspace guide](docs/workflows/local-agent-workspace.md).

Chat text alone is not evidence that a package was built. A web assistant without
checkout/runtime access can help prepare a change, but an authorized producer
must execute POLIS to create a verifiable package.

## Installation

### Go installation (recommended)

Requirements: Go 1.23 or newer and Git.

```bash
go install github.com/MarcosAlves90/polis/v6/cmd/polis@latest
polis help
polis doctor
```

For a reproducible installation, pin the release instead of using `@latest`:

```bash
go install github.com/MarcosAlves90/polis/v6/cmd/polis@v6.12.0
```

See the [installation guide](docs/installation.md) for `PATH` setup on Linux,
macOS, and Windows, plus upgrade, removal, and source-checkout instructions.

### Offline runtime

Download the `polis-<tag>-offline-<GOOS>-<GOARCH>.zip` asset that matches your
platform from the [latest release](https://github.com/MarcosAlves90/polis/releases/latest).
Releases include native host builds plus Linux amd64 and Windows amd64 variants.
Extract it and run `bin/polis` (or `bin/polis.exe` on Windows).

The offline runtime requires Git and the matching OS/CPU architecture. It does
not require Go or another language runtime for POLIS operations. Read the
[offline runtime guide](spec/POLIS-OFFLINE.md) before transferring it to an AI.

### Source checkout

For development or a checked-out revision:

```bash
git clone https://github.com/MarcosAlves90/polis.git
cd polis
go install ./cmd/polis
polis doctor
```

## Documentation

- [First change quickstart](docs/quickstart.md)
- [Usage and V6 workflows](docs/usage.md)
- [CLI command reference](docs/commands.md)
- [Policy and validation](docs/policy-and-validation.md)
- [Development proof and delivery](docs/development-proof.md)
- [Repository retention](docs/retention.md)
- [Gate execution and progress](docs/gates-and-progress.md)
- [Artifact trust](docs/artifact-trust.md)
- [Installation guide](docs/installation.md)
- [Offline runtime guide](spec/POLIS-OFFLINE.md)
- [POLIS Specification V6](spec/POLIS-SPEC-v6.md)
- [GitHub release process](docs/releases.md)
- [Architecture and design decisions](docs/sdd/)
- [Changelog](CHANGELOG.md)

Start with the [first change quickstart](docs/quickstart.md) to choose local
validation or remote package handoff. The [usage index](docs/usage.md) links to
focused operational references; normative rules remain in the specification.
