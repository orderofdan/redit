---
status: accepted
date: 2026-12-22
---

# Publish releases from a tag with GitHub Actions, unsigned

## Context and Problem Statement

M4 makes redit installable without Go: `redit-local` for Windows, macOS and Linux on x86_64 and arm64, each with the server's `redit` inside it (decision 0009), and a checksum file to check them against. A release has to be built somewhere, published somewhere, and either signed or not. Unsigned programs downloaded with a browser get a warning: macOS refuses to open one until it is allowed in System Settings, Privacy & Security, or its quarantine attribute is removed, and Windows SmartScreen asks once before running it. Signing needs an Apple Developer account, about 99 US dollars a year, and a Windows code-signing certificate.

## Considered Options

- Where to build: GitHub Actions when a tag is pushed, against `go run ./internal/dev dist all` on the owner's PC and `gh release create` from there, against no public releases yet.
- Signing: unsigned with install instructions, against signing and notarizing the macOS builds, against signing those and the Windows builds too.

## Decision Outcome

Chosen by the owner on 2026-12-22: GitHub Actions on a tag, unsigned. Pushing a tag such as `v0.1.0` runs `.github/workflows/release.yml`. It first runs verify on Linux, Windows and macOS by calling `verify.yml`, then on Linux checks out all history and tags, takes the notes from that version's section of CHANGELOG.md with `go run ./internal/dev notes TAG`, runs `dist all`, checks that the built `redit-local version` says the tag's version and commit, and runs `gh release create` with the six programs and `SHA256SUMS`, named one by one. RD-5.3 adds install instructions to the README that say how to check a download against `SHA256SUMS` and how to get past the macOS quarantine and SmartScreen, and suggest `curl`, which macOS does not quarantine.

### Consequences

- Good: a release is built on GitHub's clean runners from the tagged commit, never from the state of one PC, and only after verify passed on the tag.
- Good: a build that is not exactly the tag, from a checkout without the tag, with changes, or with VCS stamping off, says a development build, and the version check stops the release.
- Good: a tag without notes in CHANGELOG.md stops the release before the builds, so Unreleased must be moved under the version first; otherwise the tag is deleted and pushed again.
- Good: no secrets are needed beyond the workflow's own token, with `contents: write` for the release job only.
- Bad: unsigned programs ask the user to get past a warning once on macOS and Windows; signing can be added later without changing the rest.
- Bad: a release waits for a macOS runner, which GitHub sometimes cannot provide for a while; a cancelled run is started again with `gh run rerun --failed`.
- Bad: the workflow can only be tried by pushing a tag, so the first release, RD-5.5, is also its first test.

## Update 2026-12-24, confirmed after the outside review

An outside review recommended signed releases. Signing needs a Windows code-signing certificate, about 70 to 300 US dollars a year, and Apple's Developer Program, 99 US dollars a year, for notarization. The owner chose to stay unsigned for v0.1.0, with checksums and the README's steps, and to revisit when there are other users.

## Update 2026-12-25, install scripts

The README's install commands became two install scripts, which the release workflow publishes with the programs (decision 0018, RD-5.7). They download with curl and check `SHA256SUMS` as the commands did, so what this record says about warnings and checksums still holds.

