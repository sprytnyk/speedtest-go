---
name: release
description: Release speedtest-go with a signed tag, reproducible archives, a Docker image, signed checksums and GitHub release notes.
---

# Release speedtest-go

Use `$release` or `$release 5.6.0`. Follow the user's permissions for commits,
pushes, GitHub access, downloads, running third-party code and publication.
Stop on a failed check or rejected push. Never move a published tag or
rewrite pushed history.

## Prepare master

- Check `git status --short --branch`. Fetch from `origin` with approval and
  confirm that `master` includes `origin/master`. Commit approved changes
  separately under the user's Git rules. Keep unrelated changes, secrets,
  scratch files and `dist/` out of the release.
- Record `PREVIOUS_TAG` with `git describe --tags --abbrev=0 --match 'v[0-9]*'`.
  Review the changes since that tag. Check [README.md](../../../README.md)
  for changes to installation, settings, test behaviour, storage and privacy.
  Refresh screenshots only on request. Run `shellcheck scripts/build-release.sh`
  if the [build script](../../../scripts/build-release.sh) changed.
- Use the requested version or explain the next semantic version. Increase
  the major version for breaking changes, the minor version for new features
  and the patch version otherwise. Replace `X.Y.Z` throughout. Confirm that
  `vX.Y.Z` is unused locally and on `origin` and that `dist/vX.Y.Z` is new.
- Require a clean tracked tree. Check signatures with
  `git log --format='%h %G? %s' PREVIOUS_TAG..HEAD`. Verify any GitHub-signed
  merges and Dependabot commits against their own signers. Use signing
  subkey `0x5CAFBA6459067347` of `0xC00C0F0D647BD3C6` for local commits,
  the tag and checksums.

## Verify and tag the existing commit

Check that `go version` matches the toolchain in [go.mod](../../../go.mod).
Require no output from `gofmt -l .` and run `go vet ./...` and
`go test -race ./...` with the required approvals.

Record the commit with `git rev-parse HEAD`. Verify it with
`git verify-commit HEAD` and push any unpublished commits with
`git push origin master`. Check the [Go workflow](../../../.github/workflows/go.yml)
for that exact push to `master`. Both `check` and `vulncheck` must pass.
If the commit was already pushed, use its existing successful run.

The tag supplies the version. Confirm that local and remote `master` still
point to the checked commit. Tag it directly, without a version bump commit.
Replace `SUMMARY` with a short description of the release.

```sh
git tag -s -u '0x5CAFBA6459067347!' -m 'vX.Y.Z' -m 'SUMMARY' vX.Y.Z HEAD
git verify-tag vX.Y.Z
git rev-parse 'vX.Y.Z^{commit}'
```

Check the tag's signer and commit before running
`git push origin refs/tags/vX.Y.Z`. This starts
[Release builds](../../../.github/workflows/release.yml) and
[Docker](../../../.github/workflows/docker-publish.yml). Docker publishes
`ghcr.io/sprytnyk/speedtest-go:vX.Y.Z` and `latest` even for a draft release.

## Compare the builds

Run `scripts/build-release.sh dist/vX.Y.Z` locally. Check that the Linux
amd64 archive contains `speedtest-backend`. Extract that binary into a new
scratch directory and check that `-version` prints `speedtest-go X.Y.Z`.

Find both tag runs with the command below. Match the tag and the recorded
commit. Wait for both runs to succeed. Manual runs are for rehearsal only.

```sh
gh run list --branch vX.Y.Z --event push --json databaseId,workflowName,headSha,status,conclusion
```

Use the **Release builds** run ID for `RUN_ID` and a new empty scratch
directory for `CI_DIR`. Download with approval. Never run the downloaded
binaries. Expect six archives and `SHA256SUMS` in each directory. Linux
and macOS (`darwin`) use `.tar.gz` and Windows uses `.zip`, each for
`amd64` and `arm64`. Check that every file is regular and the manifest
lists exactly those six archive names for this version.

```sh
gh run download RUN_ID -n speedtest-go_X.Y.Z -D CI_DIR
diff dist/vX.Y.Z/SHA256SUMS CI_DIR/SHA256SUMS
(cd CI_DIR && sha256sum --strict -c SHA256SUMS)
```

If the builds differ, report the affected files and both Go versions.
Otherwise run these commands in `dist/vX.Y.Z` and verify the signer.

```sh
sha256sum --strict -c SHA256SUMS &&
  gpg --local-user '0x5CAFBA6459067347!' --armor --detach-sign SHA256SUMS &&
  gpg --verify SHA256SUMS.asc SHA256SUMS
```

## Publish

Write `RELEASE_NOTES.md` beside the archives. Lead with breaking changes
and migration steps. Summarize features, fixes, removals and packaging
changes since `PREVIOUS_TAG`. Name the Go version if it changed. Include
the commands below and the comparison link with both tags filled in.

```sh
docker pull ghcr.io/sprytnyk/speedtest-go:vX.Y.Z
gpg --verify SHA256SUMS.asc SHA256SUMS && sha256sum --ignore-missing -c SHA256SUMS
```

`https://github.com/sprytnyk/speedtest-go/compare/PREVIOUS_TAG...vX.Y.Z`

Show the notes. Unless the user already chose, ask whether to publish,
save a draft or leave the files local. For an approved release or draft,
run these commands in `dist/vX.Y.Z`. Add `--draft` for a draft.

```sh
gh release create vX.Y.Z --verify-tag --title 'librespeed-go vX.Y.Z' \
  --notes-file RELEASE_NOTES.md ./*.tar.gz ./*.zip SHA256SUMS SHA256SUMS.asc
gh release view vX.Y.Z --json url,isDraft,assets
```

Verify the draft status and all eight assets. Report the version, commit,
CI results, signatures, checksum comparison, local directory, release URL
if published and any skipped checks.
