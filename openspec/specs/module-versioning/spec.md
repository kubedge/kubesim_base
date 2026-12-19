# module-versioning Specification

## Purpose

How the multi-module sim base is tagged and consumed. The repo publishes several Go
modules from one repo (root + `config`, `connected`, `grpc/go`, `health`, `arpscan`), each
tagged independently (`<dir>/vX.Y.Z`, root `vX.Y.Z`); consumers pin them on separate
require lines. The procedure is codified in `bin/release.sh`.

## Requirements

### Requirement: Consumed sub-modules are tagged together with a lockstep internal edge

A release of the sim base SHALL tag all externally-consumed sub-module paths
(`config`, `connected`, `grpc/go`) with the same `<version>` in one release, and the
internal `grpc/go → config` require SHALL be bumped to that same `<version>` before
tagging, so a consumer can pin all three at one consistent version.

Releases SHALL be cut in dependency order — a module is tagged only after every in-repo
module it depends on has been tagged, pushed, and bumped in its `go.mod` — so
`go get <internal-dep>@<version>` always resolves (no chicken/egg). `bin/release.sh`
enforces this.

#### Scenario: a release produces consistent sub-module tags
- **WHEN** the sim base is released as `<version>`
- **THEN** `config/<version>`, `connected/<version>`, and `grpc/go/<version>` all exist and `grpc/go`'s `config` require equals `<version>`

#### Scenario: the release procedure is repeatable and chicken/egg-safe
- **WHEN** `bin/release.sh <version>` runs on a clean, up-to-date `main`
- **THEN** it tags `config` before `grpc/go`, bumps `grpc/go`'s `config` require to `<version>`, and refuses to re-tag or release a version not greater than the current highest
