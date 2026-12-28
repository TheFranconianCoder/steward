---
name: Wails Release
description: Cut and publish a Steward Wails desktop release from main — preflight the branch, build the Steward packaging artifacts into bin/, write the release notes, publish the GitHub release, and verify its assets.
---

# Wails Release

Publish a new Steward release from `main` using the packaging tasks described in
`README.md`. The artifacts are built locally, uploaded to GitHub, and tagged at the
already-pushed `main` commit. **Nothing is committed and no tag is moved.**

## Preconditions

- `mise install` has run in the repository (Go, Node, pnpm, Task, GitHub CLI).
- The Wails3 CLI (`wails3`) is available on `PATH`.
- `gh auth login` has been done for `github.com`.
- `origin` points at `https://github.com/TheFranconianCoder/steward`.
- The working tree is clean and `main` is level with `origin/main`.
- `task check` passes.

## Steps

### 1. Inspect

From the repository root:

```bash
git status --porcelain
git rev-parse --abbrev-ref HEAD
git rev-list --count '@{u}..HEAD'
gh auth status
task check
```

Also inspect the commit subjects since the last tag. The first release has no tag
yet, so fall back to the full history:

```bash
previous="$(git describe --tags --abbrev=0 2>/dev/null || true)"
if [ -n "$previous" ]; then
  git log --no-merges --oneline "$previous..HEAD"
else
  git log --no-merges --oneline
fi
```

If the branch is not `main`, the tree is dirty, commits are unpushed, or `gh` is not
authenticated, fix the cause or stop and tell the user. Never work around a failed
precondition.

### 2. Choose the version

Ask the user for `MAJOR.MINOR.PATCH` unless they already gave one. For the first
release, propose `0.1.0` unless the user named another version. For later releases,
propose a version from the commit subjects (Conventional Commits): a breaking change
→ major, any `feat` → minor, otherwise patch. State the proposal; do not publish a
version the user has not confirmed.

Use the same version without the `v` prefix for every task below. Keep the version
metadata aligned in the commit being released:

- `Taskfile.yml` (`vars.VERSION` default)
- `build/config.yml` (`info.version`)
- `build/windows/wails.exe.manifest` (`assemblyIdentity` version)
- `frontend/package.json` (`version`)
- `cmd/steward/main.go` (`Version` fallback)
- `README.md` (if its build example names the version)

### 3. Build the release artifacts

Remove stale release files from `bin/`, then run the packaging tasks with the
confirmed version and build both architectures:

```bash
VERSION=X.Y.Z task package:linux
VERSION=X.Y.Z GOARCH=arm64 task package:linux
VERSION=X.Y.Z task build:windows
VERSION=X.Y.Z GOARCH=arm64 task build:windows
VERSION=X.Y.Z task package:macos:zip
task release:checksums
```

Do not replace these tasks with ad hoc `go build` commands. Confirm that `bin/`
contains these six files:

- `steward-linux-amd64`
- `steward-linux-arm64`
- `steward-windows-amd64.exe`
- `steward-windows-arm64.exe`
- `steward-darwin-universal.zip`
- `SHA256SUMS`

Verify the version stamp and bundle contents:

```bash
bin/steward-linux-amd64 --version
unzip -l bin/steward-darwin-universal.zip
grep -A1 CFBundleShortVersionString bin/Steward.app/Contents/Info.plist
cat bin/SHA256SUMS
```

`bin/steward-linux-amd64 --version` prints `steward X.Y.Z`, the zip contains
`Steward.app` as its single top-level entry, and `Info.plist` carries `X.Y.Z`.

### 4. Write the notes

Draft a release title and markdown description in temporary files outside the
repository. Follow these rules:

1. **Title**: catchy but professional. No slang, no exclamation marks, no exaggeration.
2. **Description**: group the changes into categories — `Features`, `Fixes`,
   `Refactoring`, `Performance`, `Documentation` — and keep only the categories that
   apply. A first release may also carry a short **Known limitations** section.
3. **Content only.** No diff links, no commit hashes, no "see the full changelog", no
   thank-you filler.
4. **Do not invent changes.** Every bullet must come from the commit history; for the
   initial release, the initial commit and the user's release summary are the source.
5. **English.** All repository artifacts are English.
6. **User-facing.** Say what changed for the reader of the app, not which package was
   touched when the two differ.

Show the title and the notes to the user before publishing when the user asked to
review them; a plain "release it" authorizes step 5.

### 5. Publish

Check that the tag does not already exist locally or on the remote:

```bash
git rev-parse -q --verify "refs/tags/vX.Y.Z"
gh api "repos/TheFranconianCoder/steward/git/matching-refs/tags/vX.Y.Z" --jq '.[].ref'
```

Create the GitHub release with the six assets from `bin/`:

```bash
commit="$(git rev-parse HEAD)"
gh release create "vX.Y.Z" \
  --target "$commit" \
  --title "vX.Y.Z: <title>" \
  --notes-file "<notes file>" \
  bin/steward-linux-amd64 \
  bin/steward-linux-arm64 \
  bin/steward-windows-amd64.exe \
  bin/steward-windows-arm64.exe \
  bin/steward-darwin-universal.zip \
  bin/SHA256SUMS
git tag "vX.Y.Z" "$commit"
```

### 6. Verify

```bash
gh release view vX.Y.Z --repo TheFranconianCoder/steward
```

Report the release URL and the asset list to the user. Remove temporary note files.

## Rules

- **Never commit or push.** A release tags the commit that is already on
  `origin/main`; if the work is not committed yet, say so and stop.
- **Never delete, move or re-create an existing tag.**
- **Never publish from a dirty tree or a feature branch.**
- **Use the packaging tasks** (`package:linux`, `build:windows`, `package:macos:zip`,
  `release:checksums`); do not upload raw cross-built binaries from another directory.
- **Do not mark the release as a prerelease** unless the user asks for one.
- There are **no GitHub workflows**: the release is built and published from the
  developer machine.
