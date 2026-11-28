# circe

**A rule-based release recommender.**

circe helps OSS maintainers decide whether to release after Dependabot updates.
It reads local Git history, reports dependency changes, and recommends a release
when at least one production dependency update is found.

circe does not choose version numbers, create releases, or call external APIs.
It works alongside tagpr or any other release process that uses Git tags.

## Installation

### Pre-built binaries

Download an archive for your platform from
[GitHub Releases](https://github.com/rin2yh/circe/releases/latest).
Archives are available for macOS, Linux, and Windows on amd64 and arm64.
Extract the archive and place `circe` (`circe.exe` on Windows) on your `PATH`.
Each release includes `checksums.txt` for verifying downloads.

With [mise](https://mise.jdx.dev/), install the latest release globally:

```sh
mise use -g github:rin2yh/circe
```

### Go install

Requires Go 1.27.3 or later:

```sh
go install github.com/rin2yh/circe@latest
```

Ensure your Go binary directory (`$(go env GOPATH)/bin` by default) is on `PATH`.
To build from a local checkout, run `go build -o circe .` instead.

All installation methods require Git 2.31 or later on `PATH` at runtime.
Run `circe --version` to verify installation, then run `circe` from the
repository you want to inspect.

## Usage

```sh
circe
circe v0.4.0..HEAD
circe 2026.11.26..HEAD
circe --json
circe v0.4.0..HEAD --json
```

The default range starts after the nearest tag reachable from `HEAD`, as selected
by `git describe --tags --abbrev=0 HEAD`, and ends at `HEAD`. Lightweight and
annotated tags are supported; tag names need not follow SemVer. An explicit Git
revision expression is required when no reachable tag exists. Git's range
semantics apply, including `..` and `...`.

```text
a1b2c3d  deps      build(deps): bump goldmark (#244)
e4f5a6b  deps-dev  build(deps-dev): bump vite (#247)

Release recommended.
```

Changes appear in Git log order, newest first. Text output uses abbreviated SHAs;
JSON uses full SHAs. If there are no production dependency updates, the final
line is `No release recommended.` If there are no matching changes, only that
line is printed.

```json
{
  "recommended": false,
  "changes": []
}
```

Each JSON change contains `sha`, `type` (`deps` or `deps-dev`), and `message`
(the commit subject). Both formats use the same classification result.

Exit status is `0` for a completed decision, whether or not a release is
recommended, and `1` for execution errors. Results go to stdout; errors go to
stderr. Use `circe --help` for a usage summary.

Use `circe --version` to print the version and build revision.

## Rules

1. Identify Dependabot by the commit's author email: GitHub noreply addresses
   for `dependabot` or `dependabot[bot]` (with an optional numeric account prefix),
   or the legacy `dependabot@github.com` address. The committer is not used.
2. Classify Conventional Commits subjects with a `deps` or `deps-dev` scope,
   such as `build(deps): bump goldmark` or `chore(deps-dev): bump vite`.
   A breaking-change marker after the scope is supported.
3. Exclude commits whose changed files are all under `.github/workflows/`.
   Commits also changing other paths remain eligible. Merge changes are compared
   with the first parent; renamed files are checked at both source and destination.
4. Report both dependency types and recommend a release if any change is `deps`.

The author information and subject must survive merging for an update to be
detected. Human-authored commits, Renovate updates, and other commit formats
are ignored. Dependency version increments and package contents are not analyzed.

Dependabot does not distinguish production and development dependencies for
every ecosystem (including Go Modules); circe follows the commit scope rather
than inferring dependency usage. Workflow-only changes are excluded even if they
affect build artifacts. Feature additions, bug fixes, security impact, and the
benefit of a dependency update are outside this decision.

The default range considers every reachable tag a potential release boundary.
Specify the range yourself if the repository contains other kinds of tags.
For shallow clones, make sure the required tags and history are available locally.

## Name

Circe is named after the figure in Greek mythology who advised Odysseus on his
voyage. The tool offers guidance for a release, while the maintainer makes the
final decision.

## GitHub Actions

Use `rin2yh/circe` to run the recommendation and expose step outputs. Checkout
must include tags and full history. The action installs Go using `setup-go` and
builds circe from the action's own source revision. Linux and macOS runners with
Bash, Git, and jq are supported.

```yaml
permissions:
  contents: read

steps:
  - uses: actions/checkout@v7.0.1
    with:
      fetch-depth: 0
  - uses: rin2yh/circe@main # Pin a commit SHA in production.
    id: circe
  - if: steps.circe.outputs.recommended == 'true'
    run: echo 'Release recommended.'
```

The optional `range` input accepts a Git revision expression; without it a
reachable tag is required. `working-directory` defaults to `.`. Outputs are
`recommended` (`true` or `false`) and `changes` (a compact JSON array). The action
also writes a recommendation and change count to the job summary. A negative
recommendation succeeds; Git or execution errors fail the step. The action does
not create or merge releases.

To install the CLI without running a recommendation, use the setup action:

```yaml
- uses: rin2yh/circe/setup@main # Pin a commit SHA in production.
- run: circe --version
```

The setup action adds circe to `PATH` for subsequent steps. Both actions build
from source and require no release downloads or API token.

For a sticky pull request comment, set `comment: 'true'` and grant the calling
job `pull-requests: write`. The action creates one bot comment and updates it on
subsequent runs. This option requires a `pull_request` event and GitHub CLI on
`PATH` (provided by GitHub-hosted Linux runners). Serialize runs for each PR
with workflow concurrency to avoid competing updates. Fork PRs and Dependabot
PRs normally have read-only tokens; enable commenting only for trusted PRs.

For example, run only on tagpr release PRs:

```yaml
on:
  pull_request:
    types: [opened, reopened, synchronize, labeled]
permissions:
  contents: read
  pull-requests: write
concurrency:
  group: circe-${{ github.event.pull_request.number }}
  cancel-in-progress: false
jobs:
  recommend:
    if: contains(github.event.pull_request.labels.*.name, 'tagpr')
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v7.0.1
        with:
          fetch-depth: 0
      - uses: rin2yh/circe@main
        with:
          comment: 'true'
```
