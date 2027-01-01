# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Documentation

- The guides name the test levels that each command runs, the level of an
  example, the lint rules that are off, and what a release needs.
- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.
- The testing guide names PostgreSQL 16, the oldest version that EVCore supports,
  in place of 19.

### Build System

- CI finishes the run of every push to `main`. After a force push, the API check
  compares with the commit that was replaced, not with the new one.
- `make format` wraps lines at 80 columns, the limit of `make lint`.
- `make api-diff` ignores a local `go.work`.
- `scripts/release.sh` checks the exact tag on origin, and the Release workflow does
  not create a tag that is missing.
- `scripts/release.sh` stops when the Full tests workflow did not pass for the
  files that it releases.
- CI and the Weekly workflow run the tests on the latest stable Go only. The
  other CI jobs still compile the module with the minimum version in `go.mod`.
- CI runs the short checks in one job. The Weekly workflow runs on Sundays and on
  `release/` branches, not on each merge to `main`. The Dependency Review
  workflow is removed; `govulncheck` still checks each pull request.
- The workflow Weekly is now Full tests, and Weekly Security is now Security.
- `make test-fuzz` fails when a package does not compile. Before, it left out the
  fuzz targets of that package and passed.
- CI also shows the compile errors of `go vet` at their line in the pull request.
- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff`, the check for a breaking change in CI and the annotations of
  CI handle a base without a `go.mod`, a long list of commits and a file name
  with a comma.
- `scripts/release.sh` and the Release workflow succeed when the other one
  creates the GitHub release first.
- The release notes keep a link whose label and definition differ in case.
- `make pkgsite` runs in the foreground, so it shows why it cannot start.

## [v0.1.0] - 2026-12-28

The first release. The API can change in any version before v1.0.0.

### ⚠ BREAKING CHANGES

- The repository `ocpi-sdk-go` is now `ocpisdk`. The module path is
  `github.com/evcorehq/ocpisdk`. The package name does not change.

### Build System

- Add the shared tooling of the EVCore Go repositories: CI, Makefile,
  release scripts, docs layout, AGENTS.md and the license files.
- Adopt the testing policy in [docs/testing.md](docs/testing.md): four test
  levels, set by file name and build constraint, and a coverage floor per
  package. CI checks both.
- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.
- `scripts/annotate-go-diagnostics.sh` escapes its messages in bash 3.2 of macOS
  too. Its tests failed there, so `scripts/release.sh` stopped before the tag.

### Documentation

- The package comment tells what the SDK will do, and which packages to use for
  a module until then.
- Follow the rename of `ocpi-core` to `ocpi` in the links.
