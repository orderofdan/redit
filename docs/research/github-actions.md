# GitHub Actions for redit's CI

Researched 2026-12-19 on the owner's Windows 11 PC, with gh logged in to the owner's account. Versions observed on that date: actions/checkout v7.0.1 (released 2026-07-20, commit 3d3c42e5aac5ba805825da76410c181273ba90b1), actions/setup-go v7.1.0 (released 2026-11-17, commit d8cbb8045d7f43706b9177cceb36c1f91a6644d5), runner images Ubuntu 26.04, macOS 26 arm64 and Windows Server 2025 (image 20261213). The repo was private at first, then made public (owner, 2026-12-19).

## Answer

- `ubuntu-latest` is Ubuntu 26.04 x64, `macos-latest` is macOS 26 on arm64, and `windows-latest` is Windows Server 2025 x64 with Visual Studio 2026 ([runner-images README](https://github.com/actions/runner-images)).
- The race detector works on all three without extra steps. Ubuntu has gcc, macOS needs no C compiler (decision 0007), and the Windows image lists "gcc 15.2.0" and its install script runs `Add-MachinePathItem "C:\mingw64\bin"` ([Windows2025-VS2026 readme](https://github.com/actions/runner-images/blob/main/images/windows/Windows2025-VS2026-Readme.md), [Install-Mingw64.ps1](https://github.com/actions/runner-images/blob/main/images/windows/scripts/build/Install-Mingw64.ps1)).
- setup-go v7 reads `go-version-file: go.mod` and "Supports both `go` and `toolchain` directives in `go.mod`. If the `toolchain` directive is present, its version is used", so the runner gets go1.27.5 ([setup-go README at v7.1.0](https://github.com/actions/setup-go/tree/v7.1.0)). Its cache key comes from `go.mod` unless `cache-dependency-path` is set; it accepts several files and globs, so redit lists `go.mod` and `**/go.sum`: the root module has no `go.sum` until it has a dependency.
- Line endings are not a problem on the Windows runner: `.gitattributes` sets `* text=auto eol=lf`, so the checkout has LF files and the formatting check sees what Linux sees.
- `paths-ignore` skips a run only when every changed file matches: "When all the path names match patterns in `paths-ignore`, the workflow will not run", and "If any path names do not match patterns in `paths-ignore`, even if some path names match the patterns, the workflow will run" ([workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax)). Skipped workflows leave required checks pending, which matters only if branch protection requires the check.
- Cost. Private repos on GitHub Free get "$12 USD" of included compute a month, expressed as money rather than minutes. Per minute, 2-core Linux costs $0.006, 2-core Windows $0.010 and macOS $0.062 ([Actions billing](https://docs.github.com/en/billing/concepts/product-billing/github-actions)). Public repos run standard runners free. With verify taking about 5 minutes on each system, one push costs about 31 cents on macOS, 5 cents on Windows and 3 cents on Linux, so the included amount covers about 30 pushes a month. This estimate is arithmetic, not measured; the first runs give real times.

## Choices for the workflow

- Pin each action to its full commit, with the version in a comment, so a moved tag cannot change what runs.
- `permissions: contents: read`, since verify only reads the repo.
- `concurrency` with `cancel-in-progress` for pull requests only, so a newer push to a pull request stops the older run, while every commit pushed to main gets a full result. Update 2026-12-19: this was first set for every push, to save cost; a public repo runs free, and a cancelled run on main would leave that commit unchecked.
- `timeout-minutes: 20`, because verify takes a few minutes and the default limit is 360 minutes.
- `fail-fast: false`, so a failure on one system still shows the result on the others.

## Not tested

- The run times and the cost per push on each system, until the first runs (measured since; see the update below).
- Whether govulncheck reaches its database from every runner; it needs the network (it did; see the update below).

## Update 2026-12-19, the first runs

The first run on the private repo did not start: every job failed with "The job was not started because recent account payments have failed or your spending limit needs to be increased." The owner made the repo public, where standard runners are free, so the cost estimate above matters only if it becomes private again.

Measured on the first runs: verify took about 2.5 minutes on ubuntu-latest, 4 minutes on macos-latest and 4.5 minutes on windows-latest, with an empty cache. govulncheck reached its database on all three. A force push that replaced main on the first repo, which was deleted and recreated afterwards, did not start a run, although it changed Go files. This was seen once, the cause is unknown and was not looked into, so it is unverified; a push of main to the new repo started a run as expected.

## Update 2026-12-19, paths with exclusions

Read on 2026-12-19 from GitHub's [workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax) page. `paths` accepts patterns that start with `!`, and order matters: "A matching negative pattern (prefixed with `!`) after a positive match will exclude the path" and "A matching positive pattern after a negative match will include the path again." "If you define a path with the `!` character, you must also define at least one path without the `!` character." "You cannot use `paths` and `paths-ignore` to filter the same event in a single workflow." A push of more than 1,000 commits, or a diff that times out, always runs the workflow. The workflow now uses `paths` so that Markdown under `internal/` and `cmd/` runs verify (decision 0007, RD-13).

Not confirmed: the page's cheat sheet lists `'**.js'` as matching `.js` files anywhere, but has no entry for `**.md` itself, and says nothing about renamed files; both are assumed to work as for `**.js` and as two separate paths. Nor does it say whether `**` matches names that start with a dot, such as `.golangci.yml` and `.github/workflows/verify.yml`; it says `**` "matches zero or more of any character", so they are assumed to match, but if they did not, a push that changes only such a file would no longer run CI. Not tested with real runs: one that changes only `internal/local/dist/README.md`, which should run verify, one that changes only `README.md`, which should not, and one that changes only a file whose name starts with a dot, which should.

## Update 2026-12-21, keeping the pins current

Nothing updated the pinned commits, so they would fall behind each new release of actions/checkout and actions/setup-go (both were current on this date, v7.0.1 and v7.1.0). `.github/dependabot.yml` now has Dependabot check the github-actions ecosystem once a week and open one grouped pull request for any action with a newer release. Dependabot updates a commit pin and the version comment after it ([Keeping your actions up to date with Dependabot](https://docs.github.com/en/code-security/dependabot/working-with-dependabot/keeping-your-actions-up-to-date-with-dependabot)); the options are in the [Dependabot options reference](https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference). Its commits start with `ci:` but cannot name a task, so merging one is a chore the owner or Claude does by hand after CI passes; a test in `internal/dev` keeps the configuration in place (RD-25). Not observed yet: Dependabot reading the file without errors, and its first pull request running verify on the three systems, which would also confirm that `**` matches paths under `.github`. Not decided: a `cooldown` so a release must be some days old before it is proposed.

## Update 2026-12-22, a cooldown, and Dependabot's first runs

Dependabot's `cooldown` delays a version update until the release is some days old, and applies to the github-actions ecosystem with `default-days` only; the `semver-major-days`, `semver-minor-days` and `semver-patch-days` keys do not apply to actions, and a cooldown never delays a security update ([Dependabot options reference](https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference), read 2026-12-22). The reference gives three days as the `default-days` when a cooldown leaves it out. `.github/dependabot.yml` now sets `default-days: 7`, so a bad action release has a week to be found and pulled before it is proposed (RD-32).

What the runs have shown: three "Dependabot Updates" runs on 2026-12-22 ended in success, so Dependabot read RD-25's configuration, before the cooldown, without errors; both pinned actions were already current, so none opened a pull request. Still not observed: a run that reads the cooldown, a pull request, whether `**` matches its `.github` paths so CI runs on it, and whether the version comment after a pin is updated with the commit.

## Update 2026-12-22, the release workflow (RD-5.2)

Researched from GitHub's documentation and checked on the Windows 11 PC with Go 1.27.5; the workflow itself runs only when a tag is pushed, so its first run is the first release.

- A reusable workflow: `verify.yml` gained `on: workflow_call`, and `release.yml` calls it as a job with `uses: ./.github/workflows/verify.yml`. Its top-level `permissions` can only narrow what the caller grants, and inside it the `github` context is the caller's, so `github.ref` is the tag ([Reusing workflow configurations](https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations)). The docs warn that a called workflow shares the caller's `github.workflow`, so a concurrency group built from it in both would cancel the caller; verify's group is `verify-` and the ref, and the release workflow has none. Whether a top-level `concurrency` in a called workflow behaves exactly as in a workflow of its own is not stated there.
- The tag filter `v[0-9]+.[0-9]+.[0-9]+`: `+` repeats the previous character and `.` is not special in the filter syntax, and the cheat sheet's own example is `v[12].[0-9]+.[0-9]+` ([Workflow syntax, filter pattern cheat sheet](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax)). That the pattern must match the whole tag, so `v0.1.0-rc.1` does not start the workflow, is not stated; if it did, the version check would stop it, since such a build says a development build.
- `gh release create TAG --verify-tag` aborts unless the tag already exists on GitHub ([gh release create](https://cli.github.com/manual/gh_release_create)); gh is preinstalled on GitHub's runners and reads `GH_TOKEN` ([Using GitHub CLI in workflows](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-github-cli)); `contents: write` allows creating a release.
- `actions/checkout` with `fetch-depth: 0` fetches all history and tags ([actions/checkout](https://github.com/actions/checkout)), and on a tag push checks out the tagged commit.
- Go 1.24 and later set the main module's version from the VCS tag, with `+dirty` for uncommitted changes ([Go 1.24 release notes](https://go.dev/doc/go1.24)). Checked here in a separate clone: a lightweight tag `v0.0.7` and an annotated tag `v0.0.8` on HEAD each gave `Version: redit-local 0.0.7, commit 0e7e8f02ec2d.` and `0.0.8`, and with no tag on HEAD the build said a development build.

Not tested: the workflow on GitHub, until the first release.

## Update 2026-12-22, a FreeBSD job (RD-52.3)

GitHub has no FreeBSD runner, so verify.yml has a job that boots FreeBSD 14.3 in a virtual machine on ubuntu-latest with [vmactions/freebsd-vm](https://github.com/vmactions/freebsd-vm) v1.6.1 (2026-12-13), pinned to its commit like the other actions, fetches the Go of go.mod's toolchain line from go.dev, and runs the tests of redit's packages, the ones verify builds for FreeBSD; a test keeps both in step. How long the machine takes to boot is not stated by the action; the job allows 30 minutes.

## Update 2026-12-23, FreeBSD tests as an ordinary user (RD-55)

vmactions/freebsd-vm runs `prepare` and `run` as root in the virtual machine, so the tests that need a permission refused skipped there. The job's `prepare` now adds a user, `tester`, with `pw useradd`, and `run` makes the checked-out repo readable to all and runs the tests through `su tester -c 'sh -es'`, which keeps the working folder and the environment but sets `HOME` and `SHELL` to the user's, so Go's caches go in the user's home, after checking that the user is not root. FreeBSD's `su` passes the arguments after the user's name to that user's shell, while `-c` before the name names a login class, so the order matters, unlike Linux's `su` ([su(1)](https://man.freebsd.org/cgi/man.cgi?query=su&sektion=1)).

