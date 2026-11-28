# Contributing

## Setup

Requires Go 1.27.3 or later, Git 2.31 or later, and mise on `PATH`.

Install the pinned development tools (golangci-lint, actionlint, and GoReleaser)
with mise:

```sh
mise install
```

## Checks

```sh
mise run build
mise run test
mise run lint
mise run lint-workflows
mise run release-check
```

Run `mise run ci` for all checks, or `mise run fmt` to format Go code.

`mise run lint` also rejects Go comments with gocritic/ruleguard. When a comment is
necessary, add a suppression to its comment group and explain the exception:

```go
// Resolve the tag to a commit before constructing the revision range.
//
//nolint:gocritic // Git treats a tag named HEAD ambiguously.
```

The suppression must name `gocritic` and include a reason after `//`;
`nolintlint` rejects suppressions without either.

Integration tests create temporary Git repositories to exercise real histories,
tag selection, author detection, workflow exclusion, and CLI output and exits.
The test task writes `coverage.out`; CI reports coverage with octocov.

## Release preparation

The release setup follows pumlv: tagpr maintains a release pull request on `main`.
Merging it creates a version tag and a draft GitHub Release. A dependent job in
the same workflow tests the tagged source, builds with GoReleaser, and publishes
the draft with archives and `checksums.txt` attached.

The release job is in the same workflow because tags created with the default
`GITHUB_TOKEN` do not start a separate tag-triggered workflow. See the
[tagpr setup guide](https://junkyard.song.mu/tagpr/getting-started/).

Before the first release:

1. Create and push the repository when ready, using `main` as the default branch.
2. In Settings > Actions > General, enable **Allow GitHub Actions to create and
   approve pull requests**.
3. Require the CI checks before merging pull requests. Review and approve the CI
   run on release pull requests created by tagpr when GitHub requires it.
4. Review the first release PR and set the intended initial version in
   `version/version.go`, for example `0.1.0`. The initial `0.0.0` value is a
   placeholder for tagpr's first update.

The `.tagpr` configuration uses `tagpr:major` and `tagpr:minor` labels to select
larger increments; the version file can also be edited in the release PR.
Do not merge the release PR until ready to publish. circe's recommendation logic
does not control this workflow or choose circe's own release version.

From a Git checkout, build a local snapshot without publishing:

```sh
mise run release-snapshot
```

GoReleaser writes six binaries and archives under `dist/`: macOS/Linux use
`tar.gz`, and Windows uses `zip`. Each archive includes the README and MIT license.
The version and short Git revision are embedded for `circe --version`.

After publication, users can download the archives from GitHub Releases or use:

```sh
mise use -g github:rin2yh/circe
```

## Workflow dependencies

The Actions lockfile records direct and transitive action dependencies. After
adding or updating a workflow's `uses:`, regenerate and verify it with the
GitHub CLI extension:

```sh
gh extension install github/gh-actions-lock --pin v0.4.1
gh actions-lock
gh actions-lock --verify
```

Dependabot checks Go modules and GitHub Actions weekly. Trivy checks dependency
vulnerabilities and licenses on every pull request and on a weekly schedule.

## Dependabot auto-merge

Dependabot pull requests targeting `main` have squash auto-merge enabled by
`.github/workflows/dependabot-automerge.yml`, including major version updates.
The workflow only calls the GitHub API and never checks out pull request code.
Other authors' pull requests are not automatically merged.

The active `main` ruleset requires a pull request, successful CI checks, and
resolved review conversations. It also blocks force pushes and branch deletion.
Required checks cover Linux tests, cross-compilation for all six release targets,
lint and release configuration, workflow dependency verification, and Trivy scans.
No approving review is required, so Dependabot updates can merge unattended.
Failed checks prevent auto-merge; fix or close the update instead of bypassing
the ruleset. Repository settings enable auto-merge and delete merged branches.
