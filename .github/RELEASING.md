# Release runbook

## Normal release

Release from a reviewed commit on `main` by creating and pushing a new version
tag such as `v1.0.0`. The Release workflow intentionally has no manual trigger:
a tag push is the only event that can publish CLI archives and container images.

A version tag is `v<major>.<minor>.<patch>`, three numbers starting at `v1.0.0`.
Each release takes a higher number than the release before it, and every number
stays above the latest release of the official repository, `multica-ai/multica`.

The numbers follow this rule for two reasons. On a computer that already has the
official CLI, the Windows installer replaces it with this repository's CLI only
when the published version is higher than the installed one. The Update button
on the Runtimes page and the daemon's automatic upgrade work only with
three-part version numbers.

One tag names three things: the Git tag, the CLI version that `multica version`
prints, and the container image tag.

The workflow has three steps:

1. The verification job runs the Go tests and `govulncheck` before any
   publishing job starts. The vulnerability scan is fail-closed by default.
2. The release job builds the CLI for macOS, Windows and Linux on both amd64 and
   arm64. It publishes six archives named `multica-cli-<version>-<os>-<arch>`
   and `checksums.txt` to the GitHub release of the tag.
3. The image jobs build `multica-backend` and `multica-web` for linux/amd64 and
   linux/arm64 and push each as one multi-arch image to
   `ghcr.io/<owner>/`, tagged with the version.

The GitHub release is marked as the repository's latest release. The installers,
`multica update` and the download page all read it through `/releases/latest`.

Release notes use GoReleaser's GitHub changelog to credit commit authors and
recognized co-authors between the previous and current tags. Keep all commits,
including documentation, tests, and chores, so their authors are credited too.
Commit-subject `@` characters are separated from the following text with an HTML
comment; only the generated author mentions populate GitHub's Contributors list.

CI and release jobs require Go `~1.27.4`: at least 1.27.4, while accepting
newer 1.27 patches. This security floor is independent of the development
minimum in `server/go.mod`. A plain `1.27.x` can resolve to an older patch
while the `setup-go` version manifest catches up with an official Go release.
When raising the security floor, update all Go workflows and the pinned
Go builder image in `Dockerfile` together so shipped binaries also receive the
fixes.

## Emergency vulnerability-scan bypass

Use the bypass only when `govulncheck` itself or its live vulnerability database
is unavailable, or when maintainers have documented a confirmed false positive
that blocks an urgent release. Never use it to publish a release with an
unresolved reachable vulnerability.

1. Record the reason and maintainer approval in the release issue or pull
   request, and confirm no other release is in progress.
2. In **Settings → Secrets and variables → Actions → Variables**, set the
   repository variable `ALLOW_VULN_BYPASS_FOR_TAG` to the exact release tag,
   for example `v1.0.0`.
3. Re-run the failed Release workflow for that tag. A different tag, an empty
   value, or any typo keeps the scan enabled.
4. Confirm the verification log contains the explicit bypass warning and retain
   the workflow URL in the incident record.
5. Delete `ALLOW_VULN_BYPASS_FOR_TAG` immediately after the release run
   completes. The tag-scoped value prevents a concurrent release with another
   tag from inheriting the bypass.

Every Go binary retains its compiler version in the standard Go build metadata;
use `go version -m <binary>` when auditing a downloaded release artifact.
