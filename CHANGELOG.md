# Changelog

All notable changes to this project are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
While the version is below `1.0.0`, breaking changes may land in a minor release.

## [Unreleased]

## [0.4.4] - 2026-12-30

### Changed

- `apt install snowball` no longer brings in the distribution's `npm`, which pulled in several
  hundred packages. Install Node.js 22 with npm first, as the user manual explains. To remove
  the packages 0.4.3 brought in, first install Node.js from NodeSource, unless you already use
  another one, for example from nvm. Then run `sudo apt remove npm` and `sudo apt autoremove`.

## [0.4.3] - 2026-12-30

### Changed

- `apt install snowball` now also brings in `npm`, `unzip` and the libraries Chrome needs
  (as recommended packages), so rendering works on a minimal Debian or Ubuntu system.
- `snowball doctor` warns when Node.js is older than 22.13, the oldest version mermaid-cli
  supports. It is only a warning: builds still run.

### Fixed

- `doctor`'s and `setup`'s install hints assumed Homebrew; they now cover Debian and Ubuntu
  too. The error for a failed mermaid-cli install pointed at a README section that no
  longer exists.
- The user manual said `setup` puts the whole toolchain into snowball's own cache, and that
  it checks for the libraries Chrome needs. It does neither.
- The README's `brew trust` command named the wrong formula.
- `snowball setup` finished without installing Chrome when npm was version 12, which blocks
  packages' install scripts by default, so `check` and `build` failed with "Could not find
  chrome-headless-shell". If you hit this, upgrade and run `snowball setup` again.
- `snowball doctor` could show a warning from Node.js in place of a tool's version.

## [0.4.2] - 2026-12-30

### Added

- `.deb` packages for Debian and Ubuntu (amd64 and arm64), attached to each release and
  installable with `apt` from the Cloudsmith repository `codcod/snowball`.

## [0.4.1] - 2026-12-29

### Fixed

- **Upgrading Ruby broke rendering, and `snowball setup` could not repair it.** The
  cached `Gemfile.lock` could pin precompiled gems (nokogiri, ffi) that reject the new
  Ruby, so `bundle install` failed; `setup` now drops the stale lockfile and resolves
  again. `snowball doctor`, and the check before every render, now also verify that the
  gem set loads under the current Ruby instead of reporting `toolchain ok`.

## [0.4.0] - 2026-08-31

### Changed

- Aligned snowball's own release tooling with morty and summer, closing the gap found by a
  cross-repo review of the three Go children's release files: pinned the release forge
  explicitly in `.goreleaser.yaml` (`release.github: {owner: codcod, name: snowball}`),
  declaring intent to use GitHub (the pin alone does not override goreleaser's env-based
  forge detection — the justfile's `env -u GITLAB_TOKEN` guard remains the actual mitigation
  against a stray token, see RELEASING.md); set `project_name: snowball`; adopted
  `mode: replace` + `replace_existing_artifacts: true` under `release:` so
  a `workflow_dispatch` re-run of an existing tag overwrites already-published assets instead
  of failing with `422 already_exists` (proven live on morty); added `dist-check`,
  `dist-snapshot` and `show-version` recipes to the `justfile`; added a `concurrency:` guard
  to both `release.yml` (never cancel an in-flight release) and `ci.yml`; and added
  `goreleaser-check`/`ci-surface` (actionlint) jobs to `ci.yml`, validating
  `.goreleaser.yaml` and the repo's own workflow YAML on every push/PR. `RELEASING.md` is
  updated to match (re-run section, GitLab-token warning, a cross-reference to pickle's and
  morty/summer's process).

### Fixed

- `docs-release.yml` has never actually attached the AsciiDoc user manual to any of
  snowball's 8 releases (`v0.1.0`–`v0.3.0`). Its `release: published` trigger never fires
  because `release.yml` creates the GitHub release with the default `secrets.GITHUB_TOKEN`,
  and GitHub does not chain further workflow runs off events raised by that token (confirmed
  live — zero `docs-release` runs in snowball's own Actions history). The change added a
  `workflow_run` trigger keyed to `release.yml`'s completion as a second path and kept
  `release: published` for a human-published release. It also switched the job from
  `ubuntu-latest` to `macos-latest`, since it needs a preinstalled Homebrew that only the
  macOS runner image has — confirmed live on morty ("brew: command not found"), where this
  job had never run to completion before either.
- `scaffold`'s GitHub-owner detection resolved a confidently wrong owner from a look-alike or
  embedded host (e.g. `mygithub.com`, `notgithub.com`, or `github.com` appearing later in an
  unrelated remote's path) because its regex matched "github.com" anywhere in the URL instead
  of anchoring it to the start; those hosts now correctly resolve to the `TODO-owner`
  placeholder, same as GitHub Enterprise already did.
- Scaffolding a subdirectory of an unrelated git checkout silently inherited that checkout's
  GitHub owner (git's own upward search for a remote, following `git -C <root>`); a note now
  names the enclosing repository whenever it differs from the scaffold root, so the owner is
  never silently taken from somewhere else.
- `--homebrew` silently did nothing when `.goreleaser.yaml` already existed — the `brews:` tap
  block the user asked for was never appended, and nothing was printed to say so. A note now
  explains the no-op and points at `--force`.

### Added

- Adopted snowball's own docs/release scaffold on itself: `docs/user-manual.adoc` (+ an
  `introduction.adoc` chapter and `docs/attributes.adoc`), a matching PDF theme
  (`docs/pdf-theme/snowball-theme.yml`), `snowball.yaml`, the `docs-check`/`docs-build`
  justfile recipes, and `.github/workflows/docs-release.yml`. This follows the same pattern
  morty and summer adopted from snowball's `scaffold` output.
  `README.md` is trimmed to install/quick-start and now points at the manual for everything
  else.
- `scaffold` now generates `.github/workflows/ci.yml`, `release.yml` and `.goreleaser.yaml` by
  default, instead of leaving each adopter to hand-copy and re-type that YAML from scratch with
  no shared source to fix once. The generated `ci-surface` job installs `actionlint` after
  `actions/setup-go` — an ordering that has to be exact, because without `setup-go` the
  `go install` still succeeds but its target `GOPATH/bin` never reaches `$GITHUB_PATH`, and the
  next step dies with `actionlint: command not found`. Two new flags come with it.
  `--no-release-workflow` skips all three new files as one bundle, so `ci.yml`'s
  `goreleaser-check` job is never written without a `.goreleaser.yaml` for it to validate.
  `--homebrew` (opt-in) additionally appends a `brews:` tap block, which assumes a
  `homebrew-tap` repo and a `HOMEBREW_TAP_GITHUB_TOKEN` secret a brand-new adopter is unlikely
  to have yet. `.goreleaser.yaml`'s GitHub owner is derived, best-effort, from `git remote
  get-url origin`; without a parseable `origin`, it falls back to the placeholder
  `TODO-owner` plus a printed note. The generated workflows assume a Go project laid out as
  `./cmd/<project-name>` with a `go.mod` at the repo root.

## [0.3.0] - 2026-08-23

### Added

- **`snowball scaffold`**: lays down a minimal AsciiDoc docs skeleton
  (`docs/user-manual.adoc` + one placeholder chapter + shared attributes), a
  matching PDF theme, a generated `snowball.yaml`, additive `docs-check`/
  `docs-build` justfile recipes (only appended to an existing justfile — it
  never creates one), and a GitHub-only release-attach workflow
  (`--no-workflow` to skip it). It supports `--project-name`, `--force` and
  `--dry-run`; a dry run writes nothing at all. `snowball check` and
  `snowball build` both succeed immediately on the scaffolded tree.
- **`snowball init --project-name`**: names the book in the starter config it
  writes (default: the current directory's name), for symmetry with
  `scaffold`.
- **`snowball docs-prompt`**: prints a self-contained prompt to stdout. An AI
  coding agent can use it to replace `scaffold`'s placeholder docs content with
  real, project-specific content. The prompt names the scaffolded files, the
  placeholder markers to remove, and what "done" looks like.

### Changed

- **`snowball init`'s starter config now describes exactly one book and sets
  no `theme:` key**, instead of referencing a second book and a PDF theme
  file that `init` never creates. The previous default failed `snowball
  check`/`build` immediately. The missing second book was a hard error, and
  the missing theme file made asciidoctor-pdf silently fall back to its
  built-in theme while still exiting non-zero. Existing `snowball.yaml`
  files are unaffected; this changes only what a fresh `init` writes.
- **The book's `out:` in `init`'s starter config is now `<project-name>-user-manual`**
  (previously the fixed `users-manual`), matching the name `scaffold` has
  always used and making the output filename depend on the project rather
  than being the same for every fresh `init`.

## [0.2.2] - 2026-08-09

### Fixed

- **`snowball setup` failed with a raw `exec: "bundle": executable file not
  found in $PATH` when bundler was missing**, instead of an actionable error.
  `setup` now preflights the tools it needs already present (ruby, gem, node,
  npm) and fails naming whichever is missing; when bundler itself is missing
  it bootstraps it with `gem install --no-document bundler` instead of
  requiring the user to install it first. `snowball doctor` and `snowball
  build`/`watch`/`check` now find a bootstrapped bundler too — previously a
  vendored bundler would have been invisible to both.

### Changed

- **The pinned gem set (and, when needed, bundler) now install into
  snowball's own cache** (`snowball/toolchain/gems` under the user cache
  directory — `~/.cache` on Linux, `~/Library/Caches` on macOS — via
  `GEM_HOME`) instead of wherever the ambient `gem`/`bundle` happened to
  point. Nothing is written outside snowball's cache and nothing needs `sudo`.
  The first `snowball setup` after upgrading re-installs the gem set there.

## [0.2.1] - 2026-07-27

### Fixed

- **`snowball -v` printed help instead of the version.** 0.2.0 gave the `-v`
  shorthand to its new `--verbose` flag, taking it from `--version` — cobra
  assigns `-v` to `--version` whenever the shorthand is free, which is what
  0.1.x shipped. The result was silent: `snowball -v` emitted help text and
  still exited 0, so a script reading the version captured the help output
  instead of failing. `--verbose` is now long-form only.

  Anyone on 0.2.0 should upgrade; anyone coming from 0.1.x can skip it.

## [0.2.0] - 2026-07-27

### Breaking

- **`attributes` in `snowball.yaml` is now a map of AsciiDoc attributes, not a
  path to a shared `.adoc` file.** The old form was documented and written by
  `snowball init`, but was never passed to asciidoctor — setting it did nothing.
  It is now a load error carrying a migration hint. To keep including a shared
  file, use `include::docs/attributes.adoc[]` in the book master instead:

  ```yaml
  # before (silently ignored)
  attributes: docs/attributes.adoc

  # after
  attributes:
    toc: left
    sectnums: ""
  ```

### Migrating from 0.1.x

`attributes` is the only key that changed. `books`, `theme`, `formats`,
`revision`, `mermaid` and `failure-level` carry over untouched, with the same
defaults, so a 0.1.x config needs at most one edit. It fails loudly at load,
so nothing can slip through silently:

```
Error: parse snowball.yaml: `attributes` must be a map of AsciiDoc attributes, not a path.
```

**1. Convert `attributes`.** Either inline the contents of the file:

```yaml
attributes:
  toc: left              # was :toc: left
  sectnums: ""           # was a bare :sectnums:
  toc-title: false       # was :!toc-title: (unset)
  product-version: "2026.1"
```

…or delete the `attributes:` key entirely and include the file from each book
master, which is the idiomatic AsciiDoc route and better for a large or shared
attribute set:

```adoc
= My Manual
:doctype: book

include::attributes.adoc[]
```

Both produce identical output.

**2. Expect your documents to change.** Because 0.1.x never passed the
attributes file to asciidoctor, attributes you set there were silently dropped.
The same project rendering `Version is {product-version} here.`:

| | output |
|---|---|
| 0.1.4 | `Version is {product-version} here.` |
| 0.2.0 | `Version is 2026.1 here.` |

Attributes set long ago will take effect for the first time. Diff your output
before shipping.

**3. Expect larger EPUBs.** Mermaid diagrams now render into EPUB instead of
being emitted as literal source, so books with diagrams need a working Chrome
for EPUB builds, not just PDF.

**4. Builds are parallel by default.** Progress output is grouped per book
rather than strictly ordered. Pass `-j 1` to restore the 0.1.x serial
behaviour if anything parses that output.

**5. Upgrade to 0.2.1, not 0.2.0.** Command-line flags are otherwise unchanged
from 0.1.x, but 0.2.0 briefly reassigned `-v` from `--version` to `--verbose`,
so `snowball -v` printed help instead of the version. 0.2.1 restores it.

### Added

- `attributes` are now passed through to every render as `-a` flags, in all of
  PDF, EPUB and `check`. `key: value` becomes `-a key=value`, `key: ""` becomes
  a bare `-a key`, and `key: false` becomes `-a key!` (explicitly unset). Keys
  are emitted in sorted order so the invocation is reproducible. Attributes
  snowball derives from other settings — `revnumber`, `revdate`,
  `mermaid-format`, `mermaid-puppeteer-config`, `pdf-theme`, `pdf-themesdir` —
  are rejected at load rather than silently overwritten.
- `snowball watch` re-renders whenever a source changes, running the toolchain
  check and the mermaid preflight once at startup instead of per rebuild. It
  watches each book's whole source tree, so edits to `include::`d chapters
  trigger a rebuild. A failed build is reported without stopping the watch.
- `snowball clean` removes the `.pdf`/`.epub` files a build would produce,
  honouring `--book`, `--pdf`/`--epub` and `-o`, and does not require the
  toolchain to be installed. `--cache` additionally drops `.asciidoctor` cache
  directories. Generated diagram images are deliberately left alone: they sit
  next to the sources and cannot be told apart from hand-authored ones.
- `-j`/`--jobs` renders multiple books concurrently, defaulting to at most 4.
  `-j 1` forces the previous serial behaviour. On a 4-book, 2-format project
  this took a cold build from 12.4s to 4.8s.
- `-q`/`--quiet` suppresses progress output, holding each command's output and
  replaying it only if that render fails — silent on success without hiding the
  cause of a failure.
- `-v`/`--verbose` logs every command snowball runs. (Claiming `-v` was a
  mistake — it belonged to `--version`. Corrected in 0.2.1.)

### Changed

- `snowball.yaml` is now discovered by walking up from the working directory,
  the way git, cargo and npm locate their manifests, so `cd docs/ && snowball
  build` works. An explicit `--config` is still taken literally.
- Concurrency is per book, never per format. asciidoctor-diagram writes
  generated images and its `.asciidoctor` cache next to the source, so the two
  formats of one book share those files and must not render simultaneously.
  Serialising them is also faster, because the second format reuses the diagram
  cache the first populated.

### Fixed

- **EPUB output silently omitted mermaid diagrams.** `renderEPUB` passed
  `mermaid-format` but never loaded `-r asciidoctor-diagram`, leaving the
  attribute inert: the diagram was written into the EPUB as its literal source
  text, with no image and a zero exit code, while the same book rendered
  correctly to PDF.
- `snowball doctor` no longer reports tool versions with trailing whitespace.
  The probe trimmed its whole output before splitting on the first newline, so
  the trim only ever reached the end of the last line.

## [0.1.4] - 2026-07-27

### Added

- Windows binaries to the release matrix.

### Changed

- Homebrew distribution switched from a cask to a formula.

## [0.1.3] - 2026-07-25

### Changed

- CI runners bumped to the Node.js 24 based actions.
- Dependabot now tracks GitHub Actions and Go modules.
- The release workflow can be triggered manually via `workflow_dispatch`.

## [0.1.2] - 2026-07-25

### Changed

- Homebrew distribution switched from a formula to a cask. (Reverted in 0.1.4.)

## [0.1.1] - 2026-07-25

### Added

- Homebrew tap publishing.

## [0.1.0] - 2026-07-25

Initial release. A single Go binary that renders AsciiDoc book masters to PDF
and EPUB by orchestrating the native asciidoctor toolchain, configured through
`snowball.yaml`, with `build`, `check`, `doctor`, `setup`, `init` and `version`
commands.

[Unreleased]: https://github.com/codcod/snowball/compare/v0.4.4...HEAD
[0.4.4]: https://github.com/codcod/snowball/compare/v0.4.3...v0.4.4
[0.4.3]: https://github.com/codcod/snowball/compare/v0.4.2...v0.4.3
[0.4.2]: https://github.com/codcod/snowball/compare/v0.4.1...v0.4.2
[0.4.1]: https://github.com/codcod/snowball/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/codcod/snowball/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/codcod/snowball/compare/v0.2.2...v0.3.0
[0.2.2]: https://github.com/codcod/snowball/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/codcod/snowball/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/codcod/snowball/compare/v0.1.4...v0.2.0
[0.1.4]: https://github.com/codcod/snowball/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/codcod/snowball/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/codcod/snowball/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/codcod/snowball/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/codcod/snowball/releases/tag/v0.1.0
