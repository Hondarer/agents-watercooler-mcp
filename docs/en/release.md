# Trial a release candidate and publish a release

This guide is for maintainers. Decide separately whether to share source, accept a release candidate (RC) and publish a release. Do not create a final tag or GitHub Release for an RC trial.

## 1. Pin the source

- Review scope with `git status --short`, `git diff --cached --name-status`, `git diff --cached` and `git diff --cached --check`. Exclude personal settings, secrets, local operations records and unintended generated files. Run `go vet ./...` and `go test -count=1 ./...`.
- Integrate authorized changes into main through the normal review process. Match the full commit ID locally and remotely. Check that [CI](../../.github/workflows/ci.yml) for that exact revision passed Linux, Windows and macOS tests, additional Linux checks and all builds. Stop on conflicts or unexpected differences. Preserve shared history.

These examples use Bash, Git, Go, GNU Make and `sha256sum`. Start at the repository root with `REV` set to the verified full commit ID. Use an independent worktree to avoid mixing development outputs into the build.

```bash
set -euo pipefail
: "${REV:?Set REV to the full verified commit ID}"
test "$(git rev-parse "$REV^{commit}")" = "$REV"
stage=$(mktemp -d)
git worktree add --detach "$stage/rc" "$REV"
cd "$stage/rc"
test -z "$(git status --porcelain)"
rc="rc-${REV:0:12}"
make windows-amd64 VERSION="$rc"
candidate=dist/agents-watercooler-mcp-windows-amd64.exe
go version -m "$candidate"
sha256sum "$candidate"
```

Inspect `go version -m` for `vcs.revision`, `vcs.modified=false`, `GOOS=windows`, `GOARCH=amd64` and `CGO_ENABLED=0`. Investigate missing metadata. Run the candidate’s `version` command on Windows and match `rc-` followed by the first 12 digits. Archive the binary by commit outside production and build paths. Record version, digest, CI URL, test environment and results.

## 2. Decide whether the candidate is ready

First use a temporary DB to check live backup, refusal to overwrite output, reading a standalone copy and rejection of unsupported schemas. Prepare [rollback and recovery](operations.md) before any trial using live data. Protect trial data as production data.

| Decision point | Evidence to collect |
|---|---|
| Logon | Task history and one process before manual intervention |
| Communication | Delivery and reply between separate users on [both systems](windows-wsl.md). Listing registrations alone is insufficient |
| Development | Run [both development servers](multi-instance-development.md) together. Restart them and verify production conversation continuity and data isolation |
| Recovery | Check daily sets across date changes and resume, plus users, messages and memories on a copy |
| Acceptance | The operator confirms normal work is unaffected and records untested conditions and residual risks |

Elapsed time alone is no acceptance criterion. Defer the decision if evidence is missing. If source changed, inspect `git diff "$REV" <proposed-commit>` and rerun affected checks and CI for the proposed commit.

## 3. Build final artifacts

After approval use the publication date in Japan for both tag and title, `vYYYYMMDD.0.0`. Recheck the date if midnight passes. Stop on existing tags, releases or assets with the same name. Never overwrite them. Continue in the same Bash session for an unchanged trial commit.

```bash
tag=$(TZ=Asia/Tokyo date +v%Y%m%d.0.0)
test -z "$(git tag --list "$tag")"
remote_tags=$(git ls-remote --tags origin "refs/tags/$tag")
test -z "$remote_tags"
git worktree add --detach "$stage/final" "$REV"
cd "$stage/final"
test -z "$(git status --porcelain)"
make dist VERSION="$tag"
(
    cd dist
    files=(agents-watercooler-mcp-{linux,darwin}-{amd64,arm64}
           agents-watercooler-mcp-windows-{amd64,arm64}.exe)
    for f in "${files[@]}"; do
        go version -m "$f"
    done
    sha256sum "${files[@]}" > SHA256SUMS
    sha256sum -c SHA256SUMS
)
```

- The [Makefile](../../Makefile) `dist` target also populates the skill directory. Attach exactly the six named binaries from `dist/` and `SHA256SUMS`. Check revision, clean status, OS, CPU and CGO settings for each. Repeat `version` and trial smoke checks on final builds.
- Target the verified commit for a regular GitHub Release. Write notes in English followed by Japanese. Include changes, DB compatibility, upgrade and recovery cautions, OS and CPU selection, checksums, `chmod +x` on Linux and macOS, a tag-pinned user guide and verification limits.
- After publishing, compare the tag target, publication status, title, asset names, sizes and digests against local records. Before execution, users compare the selected file against the manifest using `Get-FileHash -Algorithm SHA256 -LiteralPath $file` on Windows, `sha256sum` on Linux or `shasum -a 256` on macOS.

## Verification scope

- Verified. Build metadata and published assets for all six `v20261212.0.0` binaries, plus amd64 `version` checks on Windows 11 x64 and WSL 2 (Oracle Linux 8.10 x86_64). Windows `rc-b8f65cf2b8ae` metadata and temporary DB checks used Go 1.27.4.
- Unverified. The complete Bash sequence as written, Windows and Linux arm64 hardware and upgrading a live trial to a final release. macOS hardware (–) is unavailable. Coverage is limited to desk review and macos-latest CI.
