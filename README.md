# timeline

`timeline` turns a folder of dated Markdown event files into a newest-first list and an ISO-week log. It writes data files only, as JSON and Markdown, so each repo draws its own page from them.

The file format is the contract, and [docs/format.md](docs/format.md) describes it: what an event file holds, how the command finds its date, and the exact shape of every file it writes. A repo can follow the format without the command.

## Install the command with Go

```bash
go install github.com/behaviorengineering/timeline/cmd/timeline@latest
timeline version
```

Running `timeline` with no arguments prints a short guide, and `timeline help` lists every command and flag.

## Use the packages from Go

The public packages live under `pkg/`, so another Go module can parse event files and build the same outputs in its own process.

```bash
go get github.com/behaviorengineering/timeline@latest
```

## Work on this repo with make

| Command | What it does |
| --- | --- |
| `make format` | Formats the code with gofumpt. |
| `make lint` | Runs golangci-lint with the settings in `.golangci.yml`. |
| `make vet` | Runs `go vet`. |
| `make test` | Runs the tests with the race detector. |
| `make build` | Builds the command into `bin/timeline`. |
| `make hooks-install` | Installs the Lefthook git hooks. |

Releases are `v*` tags. Each releasable merge to `main` tags the next patch version, and a maintainer tags minor and major versions by hand.

## Licence

Apache 2.0. See [LICENSE](LICENSE).
