# Agents

`timeline` reads a folder of dated Markdown event files and writes a newest-first list, one file per ISO week and an index of the weeks. It is a public module, so its code, tests, docs and commit messages name no host product, path or client.

## The format document is the contract

Read [docs/format.md](docs/format.md) before you change how the command reads event files or writes its outputs. A change to the format changes that page, the sample files in `testdata/samples/` and the tests in the same commit.

## Layout

- `cmd/timeline`: the entry point, which only calls `internal/cli`.
- `internal/cli`: the Cobra command tree.
- `pkg/`: the public packages that host modules import.
- `testdata/samples`: event files that follow the format, read by the tests.
- `testdata/invalid`: event files that break the format, read by the validate tests.

## Host-specific checks plug in

The packages take plain inputs, such as a `*time.Location` and a map of display names, and fall back to UTC and the codes themselves. A host passes its own values in, and its own checks stay in the host.

## Checks before a commit

Run `make format lint vet test`. Lefthook refuses commits on `main` and formats staged Go files.

## Release

Each releasable merge to `main` tags the next patch version through `scripts/auto-patch-decide.sh`. Tag minor and major versions by hand. Consumers pin the `go.mod` require and the submodule gitlink to the same tag.

## SonarCloud

This repository is scanned by SonarCloud. The SonarCloud organization is `behaviorengineering`. The project key is `behaviorengineering_timeline`.

SonarCloud uses Autoscan (automatic analysis) on `main` and on pull requests. The quality gate requires new-code security rating A.

This repository has no `providers/switchyard` submodule, so the Switchyard `sonar.exclusions` entry does not apply.
