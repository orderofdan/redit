# Go toolchain, linting, verify and task tooling for redit

Researched 2026-12-18 on the owner's Windows 11 PC (Git for Windows 2.55.0, Git Bash, WSL Ubuntu with git 2.43.0, system Go 1.27.0 with GOTOOLCHAIN=auto, gcc 16.1.0 from WinLibs installed per user through winget). Versions observed on that date: Go go1.27.5 (latest stable on go.dev/dl, with go1.26.12 as the previous line), golangci-lint v2.16.0 (released 2026-12-09), gofumpt v0.12.0, golang.org/x/tools v0.54.0 (deadcode), golang.org/x/vuln v1.11.0 (govulncheck), lefthook v2.3.3, GoReleaser v2.20.6, Backlog.md v1.57.4 (npm latest is also 1.57.4). All experiments ran in a throwaway module in the session scratch folder; nothing was installed into GOPATH/bin or globally.

## Answer: go.mod lines

Use these lines in the root go.mod:

```
go 1.27.0

toolchain go1.27.5
```

The `go` line is the minimum Go version anyone needs to build redit, and it also sets the language version. The `toolchain` line makes every `go` command run inside this module use go1.27.5 when the installed Go is older; with GOTOOLCHAIN=auto the go command downloads it into the module cache. On this PC the first command took 50 seconds to download go1.27.5 into `C:\Users\USER\go\pkg\mod\golang.org\toolchain@v0.0.1-go1.27.5.windows-amd64`, and later commands ran in about 0.15 seconds. Set the lines with `go get go@1.27.0 toolchain@go1.27.5` after `go mod init`. Bump only the toolchain line for patch releases (`go get toolchain@go1.27.6`), so users on any 1.27 release can still build.

## Answer: how tools are pinned and run

- golangci-lint lives alone in its own module, `tools/golangci-lint/go.mod`, started with `go -C tools/golangci-lint mod init github.com/OWNER/redit/tools/golangci-lint` plus `go -C tools/golangci-lint get go@1.27.0 toolchain@go1.27.5`, then filled with `go get -modfile=tools/golangci-lint/go.mod -tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0`. Alone, it builds with exactly the dependency versions its authors released (x/tools v0.53.0); sharing a module with deadcode forced x/tools v0.54.0 into it.
- deadcode and govulncheck share `tools/go.mod`: `go get -modfile=tools/go.mod -tool golang.org/x/tools/cmd/deadcode@v0.54.0 golang.org/x/vuln/cmd/govulncheck@v1.11.0`.
- gofumpt, goimports and golines are not pinned separately; golangci-lint v2.16.0 contains them (`golangci-lint fmt`).
- Tools run from the repo root with `go tool -modfile=tools/golangci-lint/go.mod golangci-lint run ./...` and `go tool -modfile=tools/go.mod deadcode ./cmd/...`. The root go.mod stays free of tool dependencies (checked: it stayed three lines).
- Each tool module is tidied in its own folder: `go -C tools mod tidy` and `go -C tools/golangci-lint mod tidy`. Do not run `go mod tidy -modfile=...` from the root; it fails (see the evidence).
- For speed, the dev program builds the tools once into a git-ignored `.tools/bin` folder with `go build -modfile=tools/golangci-lint/go.mod -o .tools/bin/ github.com/golangci/golangci-lint/v2/cmd/golangci-lint` (and the same for the other module), rebuilding when a `go.sum` under tools changes. Formatting one file then takes about 0.5 to 0.6 seconds instead of 1.7 seconds through `go tool`. Deleting `.tools` and the Go caches removes everything.
- The project's own checker is a main package at `internal/dev`, run as `go run ./internal/dev verify`. It cannot live under `tools/`, because `tools/go.mod` makes that folder a separate module (tested: `go run ./tools/covercheck` failed with "main module does not contain package").

## Answer: verify steps, in order

Update 2026-12-18: the dev program built in RD-1.2 differs from this list in four ways, recorded in decision 0007. Steps 5 and 6 are one `go test -race -coverprofile` run, and the coverage minimum is 90 percent, checked inside the dev program rather than by a separate `cover` command. It also runs `golangci-lint config verify` and checks that the three modules name the same go and toolchain versions and pin the right tools. deadcode reports a function only when every system that compiles its file reports it, because a function in a file such as `x_linux.go` is only seen on Linux. Short fuzzing (step 9) is left to the pre-push hook. Update 2026-12-18, RD-1.3: the pre-push hook runs verify on the pushed commit. Update 2026-12-19, RD-1.5: it then fuzzes each target for 10 seconds, found with `go test -list '^Fuzz' ./...` rather than a fixed list, and copies a failing input from the worktree into the working folder.

The dev program runs these and stops at the first failure. Commands are shown as the program runs them; `LINT` is `.tools/bin/golangci-lint`.

1. Module hygiene: `go mod tidy -diff`, `go -C tools mod tidy -diff`, `go -C tools/golangci-lint mod tidy -diff`, then `go mod verify`.
2. Formatting: `LINT fmt --diff ./...` (exits 1 and prints a diff when a file is not formatted).
3. Lint once per target OS, setting GOOS only on the linter process: `GOOS=windows LINT run ./...`, `GOOS=linux LINT run ./...`, `GOOS=darwin LINT run ./...`.
4. Compile for every release target: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...` and the same for linux/arm64, windows/amd64, windows/arm64, darwin/amd64 and darwin/arm64. With a pattern that matches several packages, go build compiles and discards the results (tested: no files were written).
5. Tests with coverage: `go test -count=1 -coverprofile=.tools/cover.out -coverpkg=./internal/... ./...`, then `go run ./internal/dev cover -profile .tools/cover.out -min 80 PACKAGE...` for the packages that carry a threshold.
6. Race detector: `go test -race ./...`. It needs cgo and a C compiler on Windows and Linux. This PC has one; CI on Linux has one. If `go env CC` cannot be found, the dev program must fail with a message saying so, not skip silently.
7. Dead code, once per GOOS, reporting only functions dead in every configuration: `GOOS=linux .tools/bin/deadcode -json ./cmd/... ./internal/dev` and likewise for windows and darwin. deadcode exits 0 even when it finds dead code, so the dev program fails on any reported function.
8. Vulnerabilities: `.tools/bin/govulncheck ./...`.
9. Short fuzzing, pre-push only: `go test -run '^$' -fuzz '^FuzzParse$' -fuzztime 10s ./internal/proto` for each fuzz target. The seed corpus already runs in step 5.

Steps 1 to 3 and the host-OS part of step 5 are fast enough for a pre-commit hook; the full list runs before push and before a task is marked done. Claude Code hook wiring is in [claude-code-setup.md](claude-code-setup.md); from this research, a single-file format through the prebuilt binary takes about 0.5 seconds and a lint of one package takes about 3.3 seconds warm, so the after-edit hook should format the edited file and lint only its package.

## Answer: git hooks

Use plain hooks, not lefthook: `git config core.hooksPath .githooks`, with `.githooks/pre-commit` and `.githooks/pre-push` as two-line sh scripts that `exec go run ./internal/dev guard --pre-commit` (or `--pre-push`). Git for Windows ran these hooks from both Git Bash and PowerShell, and a failing hook blocked the commit. Add `.gitattributes` with `* text=auto eol=lf` so the scripts keep LF endings, and commit them executable with `git update-index --chmod=+x .githooks/pre-commit .githooks/pre-push`, because Windows commits them as mode 100644 and Linux or macOS clones would then skip them. The dev program's `setup` command runs the `git config` line, since a clone does not carry it. Update 2026-12-18: the hooks run `go run ./internal/dev guard pre-commit` and `guard pre-push`, as subcommands (decision 0007).

## Answer: Backlog.md

Pin it in the repo with npm into a project folder, not globally: `tools/backlog/package.json` with `"devDependencies": { "backlog.md": "1.57.4" }` and its `package-lock.json` committed, installed by `npm ci --prefix tools/backlog`, run as `tools/backlog/node_modules/.bin/backlog`. The install is 127 MB in `node_modules` (git-ignored) and took 10 seconds. Initialise with `backlog init "redit" --defaults --agent-instructions claude --integration-mode cli`. The instructions Backlog.md writes into CLAUDE.md say to run plain `backlog`, so the CLAUDE.md for redit must name the local path, or the Claude Code session must have that folder on PATH.

## Answer: recommended .golangci.yml

Replace `github.com/OWNER/redit` with the real module path. The file passed `golangci-lint config verify` with v2.16.0 (tested with a placeholder module path).

```yaml
version: "2"

run:
  timeout: 5m
  tests: true
  relative-path-mode: gomod
  modules-download-mode: readonly

output:
  formats:
    text:
      path: stdout
      print-linter-name: true
      print-issued-lines: true
      colors: false
  sort-order:
    - file
    - linter

issues:
  max-issues-per-linter: 0
  max-same-issues: 0

linters:
  default: standard
  enable:
    # Bugs and correctness
    - bodyclose
    - copyloopvar
    - errorlint
    - exhaustive
    - gosec
    - nilerr
    - nilnesserr
    - noctx
    - unconvert
    - unparam
    - wastedassign
    - wrapcheck
    # Size, nesting and duplication
    - dupl
    - funlen
    - gocognit
    - nestif
    # Style and idiom
    - errname
    - gocritic
    - godot
    - intrange
    - misspell
    - modernize
    - perfsprint
    - predeclared
    - revive
    - usestdlibvars
    - usetesting
    # Architecture and hygiene
    - depguard
    - forbidigo
    - gochecknoinits
    - nolintlint
    # Tests
    - thelper
    - tparallel

  settings:
    govet:
      enable-all: true
      disable:
        - fieldalignment

    staticcheck:
      checks:
        - all
        - -ST1000

    errcheck:
      check-type-assertions: true
      check-blank: false

    dupl:
      threshold: 50

    funlen:
      lines: 40
      statements: 30
      ignore-comments: true

    gocognit:
      min-complexity: 15

    nestif:
      min-complexity: 4

    revive:
      enable-default-rules: true
      rules:
        - name: max-control-nesting
          arguments: [3]
        - name: argument-limit
          arguments: [5]
        - name: function-result-limit
          arguments: [3]
        - name: bare-return
        - name: confusing-results
        - name: deep-exit
        - name: defer
        - name: early-return
        - name: identical-branches
        - name: modifies-value-receiver
        - name: redundant-import-alias
        - name: unconditional-recursion
        - name: unnecessary-stmt
        - name: unused-receiver
        - name: use-any
        - name: use-errors-new
        - name: useless-break

    gocritic:
      enabled-tags:
        - diagnostic
        - style
        - performance
      disabled-checks:
        - whyNoLint
        - hugeParam
        - unnamedResult

    depguard:
      rules:
        core-is-pure:
          list-mode: lax
          files:
            - "**/internal/core/**"
            - "!$test"
          deny:
            - pkg: os
              desc: "core is pure: take data as arguments and return data; do I/O in an adapter package"
            - pkg: io/fs
              desc: "core is pure: no filesystem access"
            - pkg: io/ioutil
              desc: "deprecated, and core is pure"
            - pkg: net$
              desc: "core is pure: no network access (net/netip is allowed)"
            - pkg: net/http
              desc: "core is pure: no network access"
            - pkg: syscall
              desc: "core is pure: no system calls"
            - pkg: golang.org/x/sys
              desc: "core is pure: no system calls"
            - pkg: path/filepath
              desc: "core is pure: OS path rules belong in an adapter; use package path for slash paths"

    forbidigo:
      analyze-types: true
      forbid:
        - pattern: ^(fmt\.Print(|f|ln)|print|println)$
          msg: "write user-facing text through the output package"
        - pattern: ^os\.(Stdout|Stderr)$
          msg: "write user-facing text through the output package"
        - pattern: ^os\.Exit$
          msg: "only main may exit; return an error instead"

    nolintlint:
      require-explanation: true
      require-specific: true
      allow-unused: false

    exhaustive:
      default-signifies-exhaustive: true

    gosec:
      excludes:
        - G104

    wrapcheck:
      ignore-package-globs:
        - github.com/OWNER/redit/*

    godot:
      scope: declarations
      capital: true

    errorlint:
      errorf: true
      asserts: true
      comparison: true

    usetesting:
      os-temp-dir: true

  exclusions:
    generated: strict
    warn-unused: false
    rules:
      - path: _test\.go
        linters:
          - funlen
          - gocognit
          - wrapcheck
      - path: (internal/output/|internal/dev/)
        linters:
          - forbidigo
      - path: (^|/)main\.go$
        text: os\.Exit
        linters:
          - forbidigo
          - revive

formatters:
  enable:
    - gofumpt
    - goimports
    - golines
  settings:
    gofumpt:
      extra:
        group-params: true
        clothe-returns: true
    goimports:
      local-prefixes:
        - github.com/OWNER/redit
    golines:
      max-len: 100
      reformat-tags: false
```

## Go version pinning

The toolchain documentation says "The `go` line declares the minimum required Go version for using the module or workspace" and that the toolchain "refuses to load a module or workspace that declares a minimum required Go version greater than the toolchain's own version" ([go.dev/doc/toolchain](https://go.dev/doc/toolchain)). The `toolchain` line "declares a suggested toolchain to use with the module", and if it "is newer than the default Go toolchain, then the `go` command runs `<tname>` instead" (same page). With GOTOOLCHAIN=auto, toolchains are "packaged as special modules with module path `golang.org/toolchain`", downloaded like other modules and checked against the checksum database; downloads fail if GOSUMDB=off (same page).

Tested in the scratch module, with the system Go at 1.27.0:

- With `go 1.27.0` and `toolchain go1.27.5`, `go version` printed go1.27.5 after a 50-second download, then took 0.15 seconds on later runs. The toolchain landed in the module cache folder named above.
- With `GOTOOLCHAIN=local`, the same module used go1.27.0, which shows the `go` line alone does not force the patch release.
- With the `go` line set to 1.27.5 and `GOTOOLCHAIN=local`, the build failed with "go.mod requires go >= 1.27.5 (running go 1.27.0; GOTOOLCHAIN=local)". That is why the minimum should stay at 1.27.0: a 1.27.5 `go` line refuses every older 1.27 install that has switching turned off.
- `go get go@1.27.0 toolchain@go1.27.5` printed "downgraded go 1.27.5 => 1.27.0" and "added toolchain go1.27.5" and produced exactly the recommended lines. `go get go@1.27.5` afterwards printed "removed toolchain go1.27.5", matching the documented rule that a toolchain line equal to the go line "can be omitted and implied" ([go.dev/doc/toolchain](https://go.dev/doc/toolchain)).
- `go mod init` with the 1.27.0 system toolchain wrote `go 1.27.0`, and with GOTOOLCHAIN=go1.27.5 it wrote `go 1.27.5`. The Go 1.26 release notes say a 1.N.X toolchain should write `go 1.(N-1).0` ([go.dev/doc/go1.26](https://go.dev/doc/go1.26)); this PC did not behave that way, so always set the lines explicitly with `go get` after `go mod init`.
- A dependency can raise the go line: `go get` and `go mod tidy` "maintain the `go` line to be greater than or equal to the `go` line of any required dependency module" ([go.dev/doc/toolchain](https://go.dev/doc/toolchain)). This happened in the tools module: lefthook v2.3.3 declares go 1.27.4, and adding it raised the tools module to `go 1.27.4`; removing lefthook later did not lower it.
- Release binaries record the toolchain: `go version -m` on a cross-built binary printed go1.27.5.

## Go 1.21 to 1.27 features worth using

All of the following are stable in Go 1.27 unless marked.

- log/slog (structured logging) arrived in Go 1.21, with the min, max and clear built-ins ([go.dev/doc/go1.21](https://go.dev/doc/go1.21)). Go 1.26 added `slog.NewMultiHandler` ([go.dev/doc/go1.26](https://go.dev/doc/go1.26)).
- Per-iteration loop variables and range over integers came in Go 1.22 ([go.dev/doc/go1.22](https://go.dev/doc/go1.22)), which makes copyloopvar's fixes and intrange's suggestions apply.
- Range-over-function iterators and the iter package came in Go 1.23 ([go.dev/doc/go1.23](https://go.dev/doc/go1.23)).
- Go 1.24 added `os.Root`, whose "Methods ... do not permit paths that refer to locations outside the directory, including ones that follow symbolic links out of the directory"; `testing.B.Loop`; `T.Context` and `T.Chdir`; the `omitzero` JSON tag option; and a vet `tests` analyzer ([go.dev/doc/go1.24](https://go.dev/doc/go1.24)). Go 1.25 added `Root.MkdirAll`, `Root.ReadFile`, `Root.WriteFile`, `Root.Rename`, `Root.RemoveAll` and others ([go.dev/doc/go1.25](https://go.dev/doc/go1.25)). This is the right base for redit's file writes. Tested on go1.27.5: `os.OpenRoot(t.TempDir())` then `root.Open("../escape")` returned an error. Read in go1.27.5's `src/os/root_unix.go` on 2026-12-24 (RD-75): `Root.OpenFile` always adds `O_NOFOLLOW` itself and, when the open fails with ELOOP (EMLINK on FreeBSD), follows the link as long as it stays inside the root, so a caller's own `O_NOFOLLOW` changes nothing; only `O_CREATE|O_EXCL` refuses a link at the name. `os.OpenRoot` opens the folder for reading, so a folder the user may write and enter but not read cannot be opened as a root.
- Go 1.25 made `testing/synctest` generally available ("time is virtualized ... the clock moves forward instantaneously if all goroutines in the bubble are blocked"), added `sync.WaitGroup.Go`, container-aware GOMAXPROCS on Linux, the vet analyzers `waitgroup` and `hostport`, and `T.Output` and `T.Attr` ([go.dev/doc/go1.25](https://go.dev/doc/go1.25)). Go 1.27 adds `synctest.Sleep` and `httptest.NewTestServer`, which runs on an in-memory network for synctest ([go.dev/doc/go1.27](https://go.dev/doc/go1.27)). Tested: a `synctest.Test` that sleeps an hour passed instantly, and `time.Since` read exactly one hour.
- Go 1.26 rebuilt `go fix` as "the home of Go's modernizers", added `new(expr)`, `errors.AsType`, `T.ArtifactDir`, and made the Green Tea garbage collector the default ([go.dev/doc/go1.26](https://go.dev/doc/go1.26)).
- Go 1.27: `encoding/json/v2` and `encoding/json/jsontext` are now regular packages. The notes say "The `encoding/json` package is now backed by the v2 implementation", "The v1 API will continue to be supported and users are not required to migrate", and that `GOEXPERIMENT=nojsonv2` is a temporary opt-out ([go.dev/doc/go1.27](https://go.dev/doc/go1.27)). Go 1.27 also adds a `uuid` package, `strings.CutLast` and `bytes.CutLast`, generic methods, the `goroutineleak` profile, and makes time channels always synchronous (same page). Tested on go1.27.5: `import "encoding/json/v2"` and `import "uuid"` built and ran with no GOEXPERIMENT.
- `go fix -diff ./...` prints the modernizer changes and exits non-zero if there are any; `go tool fix help` on go1.27.5 lists 26 fixers, including rangeint, waitgroupgo, stringscut, testingcontext, errorsastype and newexpr. Tested: it proposed turning a three-clause loop into `for i := range x` and exited 1. golangci-lint's `modernize` linter runs the same x/tools analyzers ([golangci-lint changelog](https://github.com/golangci/golangci-lint/blob/main/CHANGELOG.md)), so verify relies on that; run `go fix ./...` by hand after each toolchain upgrade.
- `go vet` on go1.27.5 lists 35 analyzers, including hostport, waitgroup, stdversion and tests (from `go tool vet help`). Go 1.27 makes `go test` run stdversion by default and makes the printf check flag `%w` with a pointer-to-error-type ([go.dev/doc/go1.27](https://go.dev/doc/go1.27)).
- Go 1.27 requires macOS 13 Ventura or later ([go.dev/doc/go1.27](https://go.dev/doc/go1.27)), which sets the floor for redit's macOS helper.

## Pinning dev tools

Go 1.24 added `tool` directives: "Go modules can now track executable dependencies using `tool` directives in go.mod", with `go get -tool` to add them and `go tool NAME` to run them ([go.dev/doc/go1.24](https://go.dev/doc/go1.24)). The same notes say "Executables created by `go run` and the new behavior of `go tool` are now cached in the Go build cache."

golangci-lint discourages this. Its install page says "Using `go install`/`go get`, "tools pattern", and `tool` command/directives installations aren't guaranteed to work", "We recommend using binary installation", and "We don't recommend using `go tool`" ([golangci-lint.run install](https://golangci-lint.run/docs/welcome/install/local/)). Among its reasons: the build depends on the local Go version, and with tool directives "one tool's dependencies can change another tool's or your project's dependencies". If you do use `go tool`, the page says to isolate golangci-lint in a dedicated module or module file, and "You should never update golangci-lint dependencies manually." The recommended layout follows that advice: golangci-lint alone in its own module, built by the pinned go1.27.5, updated only with `go get -modfile=tools/golangci-lint/go.mod -tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint@vX.Y.Z`, never with `-u`. The alternative that the docs prefer, downloading the release binary, would need the dev program to fetch and checksum a file per OS; that is more code for the same pin.

What the tests showed:

- Putting golangci-lint v2.16.0, gofumpt, deadcode, govulncheck and lefthook in one tools module took 93 seconds for `go get` and left the root go.mod untouched. The shared module then raised golangci-lint's golang.org/x/tools from the v0.53.0 it declares to v0.54.0, and raised github.com/gobwas/glob to v1.0.0, which broke the lefthook build ("undefined: glob.Glob"). This is the pollution the golangci-lint page warns about, and it is why golangci-lint gets its own module.
- golangci-lint alone in its own module kept x/tools v0.53.0, and `go -C tools/golangci-lint mod tidy -diff` was clean afterwards.
- With a modfile named `tools/tools.mod` instead (so that `tools/` is not a module), `go mod tidy -modfile=tools/tools.mod` failed because it treated the repo's own packages as belonging to the tools module and tried to download `example.com/proj/internal/core`. A real `tools/go.mod` tidied with `go -C tools mod tidy` works, at the cost that no repo code can live under `tools/`.
- Timings on this PC with `go tool -modfile=...`: golangci-lint's first run took 93.5 seconds (compiling it) and the second 1.7 seconds; gofumpt 2.0 then 0.6 seconds; govulncheck 4.5 then 0.8 seconds. `go tool -n golangci-lint` (print the cached binary path) took 1.2 to 1.6 seconds. Building all tools into `.tools/bin` took 6.7 seconds with a warm cache.
- PowerShell gotcha: `go tool -modfile=tools/go.mod ...` typed unquoted in PowerShell fails with "-modfile=tools/go: file does not have .mod extension", because PowerShell splits the argument at the dot. Quote it: `go tool '-modfile=tools/go.mod' golangci-lint version`. Git Bash has no such problem.

`go run` caching, measured on a hello-world module after a source change: 1.9 seconds, then 0.67 and 0.40 seconds; a repeat set gave 1.35, 0.53, 0.45 and 0.57 seconds. With GOTOOLCHAIN=go1.27.5 set directly (no switch from the system Go) the warm runs were 0.34 seconds, so toolchain switching costs about 0.1 to 0.2 seconds per command. The built program itself starts in 24 to 34 milliseconds. `go run -x` showed the executable is kept in the build cache (`C:\Users\USER\AppData\Local\go-build\...\hello.exe`). A Go hook program therefore starts in about half a second.

## golangci-lint v2 configuration

The v2 file starts with `version: "2"`; `linters.default` takes `standard`, `all`, `none` or `fast`; linters are listed under `enable` and `disable`, configured under `linters.settings`, and silenced under `linters.exclusions` (with `generated`, `warn-unused`, `presets`, `rules` and `paths`); formatters (gci, gofmt, gofumpt, goimports, golines, swaggo) have their own `formatters` section ([configuration file](https://golangci-lint.run/docs/configuration/file/)). The `standard` set is errcheck, govet, ineffassign, staticcheck and unused. There is no GOOS setting; `run.build-tags` is "List of build tags, all linters use it" (same page).

Commands, all tested with v2.16.0:

- `golangci-lint config verify` validates against the embedded JSON schema. A misspelt key (`min-complexityy`) failed with exit code 3 and a message naming the key.
- `golangci-lint fmt PATH` rewrites files; `golangci-lint fmt --diff ./...` prints a diff and exits 1 when changes are needed, 0 when clean. A second `fmt` after the first produced no diff, so gofumpt, goimports and golines do not fight.
- `golangci-lint run` also reports formatting as issues ("File is not properly formatted (gofumpt)"), and `run --fix` applies both linter fixes and formatters. By default only one issue per line is shown (issues.uniq-by-line), so a formatting issue can hide behind another linter's issue on the same line.
- The gofumpt setting `extra-rules` is deprecated in v2.16.0; it printed a warning naming `extra.group-params` and `extra.clothe-returns`, which the recommended file uses.
- `warn-unused: true` printed a warning for every exclusion rule that matched nothing in that run, which is noise when linting one package, so the file turns it off.

Linting per OS: one run covers one GOOS. Tested on the sample module, which had an unchecked error in `open_windows.go` and another in `open_other.go` (`//go:build !windows`): the default run reported only the Windows file, and runs with GOOS=linux and GOOS=darwin reported only the other file. GOARCH=arm64 with GOOS=linux also worked. Important: `GOOS=linux go tool golangci-lint run` does not work, because GOOS also applies to building the tool; it built a Linux binary and failed with "executable file not found". Set GOOS on the already-built binary only (`.tools/bin/golangci-lint`). v2.16.0's changelog lists "fix: use GOOS/GOARCH as cache salt", so per-GOOS runs no longer share cached results ([changelog](https://github.com/golangci/golangci-lint/blob/main/CHANGELOG.md)). Timings: the first run of the full sample took 29 seconds, a warm run of the whole sample 9.9 seconds, and a warm run of one package 3.3 to 3.7 seconds.

Choices in the recommended file, with test results where tested:

- errcheck, govet, staticcheck, unused, ineffassign: from `default: standard`. govet uses `enable-all` without fieldalignment, which asks for struct field reordering for memory layout and is noise for a CLI. staticcheck runs all checks except ST1000 (package comment), because ST1000 reported once per file while revive's package-comments reported once per package (tested). errcheck checks type assertions. Tested: errcheck flagged `defer f.Close()` on a read-only file; prefer `os.ReadFile` or `Root.ReadFile` for reads rather than adding the std-error-handling preset, which also hides unchecked Close on written files ([false positives](https://golangci-lint.run/docs/linters/false-positives/)).
- revive: the 23 default rules plus extras. `max-control-nesting` set to 3 is the nearest match to the owner's three-level rule. Tested against revive v1.17.1: four nested `if`s and a classic `for` with three `if`s inside were reported ("control flow nesting exceeds 3"). Two quirks found by reading the rule's source ([max_control_nesting.go](https://github.com/mgechev/revive/blob/v1.17.1/rule/max_control_nesting.go)) and confirmed by test: `for ... range` loops do not count as a level at all, and each `else if` counts as one level deeper, so a flat chain of four `else if`s is reported (gocritic and staticcheck suggest a switch there anyway).
- nestif at 4: reported four nested ifs (complexity 6) but not three ifs inside a range loop (complexity 3). It backs up revive where range loops are involved.
- gocognit at 15: the docs give a default of 30 and recommend 10 to 20 ([settings](https://golangci-lint.run/docs/linters/configuration/)). It did not fire on the small samples; it is there to catch long branchy functions that stay under the nesting limit.
- funlen: 40 lines and 30 statements, comments ignored (defaults are 60 lines and 40 statements, per the settings page). Excluded in test files, where table literals are long.
- dupl at 50: dupl "uses a suffix tree for serialized ASTs" and "ignores values of AST nodes", so a token is one node in that serialized tree, and the threshold is the "minimum token sequence size as a clone" ([golangci/dupl](https://github.com/golangci/dupl)); golangci-lint's default is 150 ([settings](https://golangci-lint.run/docs/linters/configuration/)). Tested: two 9-line functions with identical structure but different names were reported at thresholds 30 and 40 and not at 50 or 70. So 50 catches copied blocks of roughly 10 lines and more. Lower it to 40 if that proves quiet; below that, small table tests and error-handling blocks will start to match. dupl stays on in tests on purpose.
- depguard: one rule set for `internal/core`, with test files left out by `"!$test"`. Tested: `pkg: os` also blocked `os/exec` (matching is by prefix), `pkg: net$` blocked `net` but allowed `net/netip`, and the `desc` text appeared in the message. `time` is not blocked because `time.Duration` is a pure type; inject a clock interface instead of calling `time.Now` in core.
- forbidigo: blocks `fmt.Print*`, `print`, `println`, `os.Stdout`, `os.Stderr` and `os.Exit` outside the output package and the dev program; `os.Exit` is allowed in files named main.go. `analyze-types: true` makes the match use the real package. Tested: it flagged `fmt.Println` in main.go, and an `os.Exit` in a second file of package main was reported (by revive's deep-exit; forbidigo's report on the same line was folded away by uniq-by-line).
- nolintlint: requires `//nolint:linter // reason` with a reason and a named linter; unused directives fail.
- errorlint: on, all three checks (errorf, asserts, comparison).
- wrapcheck: worth it, and tested as not noisy on realistic code: it flagged a bare `return nil, err` after `os.Open` and `return exec.Command(...).Run()`. Errors from redit's own packages are ignored through `ignore-package-globs`, so each error is wrapped once, at the boundary. Off in tests.
- gosec: worth it for a tool that writes files and runs programs. G104 is dropped because errcheck covers it. G204 (subprocess with variable) and G304 (file path from variable) will fire at the one place that starts the editor and wherever a path is opened; keep them and answer each with `//nolint:gosec // reason`, or route file access through `os.Root`. The `common-false-positives` preset would hide G204 and G304 everywhere, which defeats their purpose here ([false positives](https://golangci-lint.run/docs/linters/false-positives/)).
- exhaustive: on, with a default case counting as exhaustive. In v2.15.0 several options were renamed and the linter became a "slow" linter ([changelog](https://github.com/golangci/golangci-lint/blob/main/CHANGELOG.md)).
- thelper and tparallel: on. Tested: thelper flagged a helper without `t.Helper()`; usetesting flagged `os.MkdirTemp` in a test and suggested `t.TempDir()`.
- Also on: copyloopvar, intrange (tested), perfsprint, usestdlibvars, misspell, godot, modernize, bodyclose, noctx (asks for context-aware dialing, good for a network tool), nilerr, nilnesserr, unconvert, unparam, wastedassign, errname, predeclared, gochecknoinits.
- gocritic: diagnostic, style and performance tags, without whyNoLint (nolintlint does that job), hugeParam and unnamedResult. Tested: it suggested `func(a, b string)` for `func(a string, b string)` and a switch for an if-else chain.
- Formatters: gofumpt with the two extra rules, goimports with redit's module path as the local prefix, golines at 100 columns. Tested: a one-line function with a long call was split one argument per line, and imports were grouped.

Left out, and why:

- testifylint: only applies to testify. Use the standard library alone; it keeps redit dependency-free and the failure messages stay plain text.
- paralleltest: insists on `t.Parallel()` in every test, but tests that use `t.Setenv` or `t.Chdir` cannot be parallel, so it forces a nolint on each. tparallel catches the inconsistent cases.
- err113: reports every `fmt.Errorf` without `%w` as a "dynamic error", which is most messages in a CLI; noisy. errorlint and wrapcheck cover the useful part.
- mnd (magic numbers): fires on file modes such as 0o600, buffer sizes and timeouts; noisy. Named constants come out of review instead.
- forcetypeassert: duplicates errcheck's `check-type-assertions`.
- gochecknoglobals, varnamelen, wsl_v5, nlreturn, lll, exhaustruct_v5, ireturn: style-heavy, mostly noise for a small CLI; golines already limits line length.
- Linters added in 2025 and 2026 per the changelog: funcorder (v2.1.0), arangolint, embeddedstructfieldcheck and noinlineerr (v2.2.0), godoclint, unqueryvet and iotamixing (v2.5.0), modernize (v2.6.0), clickhouselint (v2.12.0); v2.12.0 also added the govet `inline` analyzer ([changelog](https://github.com/golangci/golangci-lint/blob/main/CHANGELOG.md)). Of these only modernize is enabled; arangolint, unqueryvet and clickhouselint are for specific databases, and the others are taste.

## Dead code

deadcode "uses Rapid Type Analysis (RTA) to build a call graph of all the functions reachable from the program's main function. Any functions that are not reachable are reported as dead code", and "Only executable (main) packages are considered starting points" (from `deadcode -h`, v0.54.0; also [pkg.go.dev](https://pkg.go.dev/golang.org/x/tools/cmd/deadcode) and the [Go blog](https://go.dev/blog/deadcode)). With `-test`, test executables are starting points too. Its help also says "The analysis is valid only for a single GOOS/GOARCH/-tags configuration ... Consider running the tool once for each configuration of interest" and suggests taking the intersection of results.

Tested on the sample: without `-test`, an exported function called only from a test was reported ("unreachable func: OnlyUsedByTests"); with `-test` it was not. An unexported unused function was reported by both deadcode and golangci-lint's `unused`. Exported functions that no main reaches were reported only by deadcode, which is the gap it fills. deadcode exited 0 in every case, including when it found dead code.

Recommendation: run deadcode without `-test`, from `./cmd/...` and `./internal/dev`, once each for GOOS windows, linux and darwin, using `-json`, and fail on functions reported in all three runs. Test-only helpers belong in `_test.go` files (for example an `export_test.go` in the package), so they are never production dead code.

## Coverage and the race detector

Tested: `go test -coverprofile=cover.out -coverpkg=./internal/... ./...` produced one profile covering every internal package, including those without tests (reported as 0.0%). `go tool cover -func=cover.out` listed per-function percentages and a total. There is no built-in per-package threshold, so the recommendation includes a small Go program; a version of about 75 lines was written and tested in the scratch module. It reads the profile, counts each block once (the same block can appear in several test binaries' output when `-coverpkg` is used, and a block is covered if any binary hit it), sums statements per package, prints one line per package such as "example.com/proj/internal/core: 17.6% (minimum 15.0%) ok", and exits 1 when any listed package is below the minimum. It does not need golang.org/x/tools/cover.

Integration coverage, Go 1.20 and later: `go build -cover -coverpkg=./... -o dist/redit-cover.exe ./cmd/redit`, run with `GOCOVERDIR=covdata`, then `go tool covdata percent -i=covdata` printed per-package percentages, and `go tool covdata textfmt -i=covdata -o=integ.out` produced a normal profile (tested). The docs also describe `go tool covdata merge` for combining runs from several machines ([go.dev/doc/build-cover](https://go.dev/doc/build-cover)). This suits end-to-end tests that run the built redit binary.

Race detector: "The race detector requires cgo to be enabled, and on non-Darwin systems requires an installed C compiler", it supports windows/amd64 (not windows/arm64), linux/amd64, linux/arm64, darwin/amd64 and darwin/arm64, and on Windows it needs mingw-w64 runtime version 8 or later, checked with `gcc --print-file-name libsynchronization.a` ([race detector](https://go.dev/doc/articles/race_detector)). Typical overhead is 5 to 10 times the memory and 2 to 20 times the time (same page). Tested on this PC:

- `go env CGO_ENABLED` printed 1 with gcc on PATH, and 0 when PATH was cut down to exclude gcc, matching the Go 1.20 change that disables cgo by default without a C toolchain ([go.dev/doc/go1.20](https://go.dev/doc/go1.20)).
- `go test -race` passed in 26.6 seconds on first build.
- `CGO_ENABLED=0 go test -race` failed: "-race requires cgo; enable cgo by setting CGO_ENABLED=1".
- With cgo on but gcc off PATH it failed: 'cgo: C compiler "gcc" not found'.
- `gcc --print-file-name libsynchronization.a` printed a full path, so the WinLibs gcc 16.1.0 qualifies. It is a per-user winget install, not something this research added.

## govulncheck and module checks

Tested: `go tool -modfile=tools/go.mod govulncheck ./...` printed "No vulnerabilities found." in 2.8 seconds and exited 0; `govulncheck -version` reported "Scanner: govulncheck@v1.11.0" and "Go: go1.27.5", so it scans against the pinned toolchain's standard library. Per its documentation it exits non-zero when it finds vulnerabilities that the code calls ([pkg.go.dev](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)); not tested, because nothing vulnerable was present.

`go mod tidy -diff` (Go 1.23 and later, [go.dev/doc/go1.23](https://go.dev/doc/go1.23)) exited 0 on clean modules and changes nothing on disk; it works per module, so run it for the root, `tools` and `tools/golangci-lint`. `go mod verify` printed "all modules verified" for the root and for `go -C tools mod verify`.

## Cross-compiling and releases

Tested: `CGO_ENABLED=0 GOOS=... GOARCH=... go build -trimpath -ldflags="-s -w"` built all six targets (linux/amd64, linux/arm64, windows/amd64, windows/arm64, darwin/amd64, darwin/arm64) in 7.3 to 9.7 seconds each on a cold cache for that target, each about 1.8 to 2.0 MB for the sample. `file` described both Linux binaries as "statically linked"; in WSL Ubuntu, `ldd` said "not a dynamic executable" and the linux/amd64 binary ran. `-s -w` drops the symbol table and DWARF, which only makes binaries smaller; it is optional.

Version stamping needs no ldflags since Go 1.24: "The `go build` command now sets the main module's version in the compiled binary based on the version control system tag and/or commit. A `+dirty` suffix will be appended if there are uncommitted changes" ([go.dev/doc/go1.24](https://go.dev/doc/go1.24)). redit reads it with `debug.ReadBuildInfo()` (`Main.Version`, plus the `vcs.revision` and `vcs.time` settings). Tested: on tag v0.1.0, `go version -m` showed `mod example.com/proj v0.1.0` with `vcs.modified=false`; with a staged change it showed `v0.1.0+dirty`.

Reproducibility, tested: two builds with `-trimpath` from the same commit gave the same SHA-256, and so did a build from a copy of the repo in another folder. One trap: untracked files count as modifications, so an untracked `dist/` folder made the stamp `+dirty` and changed the hash. `dist/`, `.tools/` and coverage files must be in `.gitignore`. `-buildvcs` defaults to on inside a git checkout; leave it on.

GoReleaser: current release v2.20.6 (GitHub, 2026-12-10). `goreleaser check` validates the file, `goreleaser release --snapshot --clean` builds everything locally without publishing, and `goreleaser build --single-target` builds for the current platform ([quick start](https://goreleaser.com/quick-start/)). For Homebrew, the `brews` section is deprecated since v2.10 in favour of `homebrew_casks` ([deprecations](https://goreleaser.com/deprecations/)), and the casks page warns that "Casks are supposed to be signed, even if they are coming from a tap", offering a post-install `xattr` hook for unsigned binaries with a warning that it bypasses macOS checks ([homebrew_casks](https://goreleaser.com/customization/homebrew_casks/)). Scoop uses the `scoops` section ([deprecations](https://goreleaser.com/deprecations/)); the `winget` section generates a manifest, commits it to a repository and can open a pull request to winget-pkgs ([winget](https://goreleaser.com/customization/winget/)). Recommendation: for the first releases, the dev program's own `release` command (the six `go build` lines above plus a SHA256SUMS file) is enough and needs no new tool. Adopt GoReleaser, pinned in `tools/go.mod` or its own module the same way, when Homebrew, Scoop or winget publishing is wanted. Checksums, SBOMs and signing in GoReleaser were not researched in depth.

## Git hooks

Tested in the scratch repo with Git for Windows 2.55.0:

- `git config core.hooksPath .githooks` with a `#!/bin/sh` pre-commit script that ran `go run ./internal/dev ...` worked from Git Bash. When the script failed, the commit was refused and the script's output was shown. The first commit with the hook took 8.6 seconds, mostly compiling the dev program.
- A hook with CRLF line endings, run by `git commit` from PowerShell, ran and its exit code 1 blocked the commit. The same CRLF script run directly in WSL Ubuntu failed with exit code 127 (the `#!/bin/sh` line ends in a carriage return). Hence the LF rule in `.gitattributes`.
- Files added on Windows were staged as mode 100644 even though Git Bash showed them executable, because the repo has `core.filemode=false`. Mark hooks executable in the index with `git update-index --chmod=+x`.

lefthook v2.3.3 was also tested. Its README offers `go install` and "as a go tool", `go get -tool github.com/evilmartians/lefthook/v2@v2.3.3`, and requires Go 1.27 or later ([lefthook README](https://github.com/evilmartians/lefthook)). Run through `go tool -modfile=...`, `lefthook install` wrote `.git/hooks/pre-commit` with the absolute path of the temporary executable it was running from (`C:/Users/USER/AppData/Local/Temp/go-build4228057466/b001/exe/lefthook.exe`). That folder was gone minutes later. The generated script then fell back to `go tool lefthook`, which only works with lefthook in the root go.mod, printed "Can't find lefthook in PATH", and exited 0, so a configured job `run: exit 1` did not block the commit. In other words lefthook failed open. It also could not share a tools module with golangci-lint (the glob conflict above). Plain `core.hooksPath` hooks are recommended: two tiny scripts, versioned in the repo, with all logic in the Go dev program.

## Backlog.md

Install options from the v1.57.4 README: `npm i -g backlog.md`, `bun add -g backlog.md`, `brew install backlog-md`, `nix run github:MrLesk/Backlog.md`, and `npx backlog.md init "My Project"` to try it without installing ([README at v1.57.4](https://github.com/MrLesk/Backlog.md/blob/v1.57.4/README.md)). The GitHub release also carries standalone executables for six platforms, each with a SHA-256 digest in the release metadata (for example `backlog-bun-windows-x64.exe`, 132.7 MB).

Tested:

- npm into a project folder: a `package.json` with `"backlog.md": "1.57.4"` and `npm install` installed two packages (`backlog.md` and `backlog.md-windows-x64`) into that folder's `node_modules` in 10 seconds, 127 MB, with a `package-lock.json`. `node_modules/.bin/backlog --version` printed 1.57.4. Nothing went global; npm's own download cache is used, like Go's module cache.
- The standalone Windows binary, downloaded with `gh release download v1.57.4 -R MrLesk/Backlog.md -p 'backlog-bun-windows-x64.exe'`, matched its published SHA-256 and printed 1.57.4. This is the alternative if npm is unwanted, but the version pin then lives in the dev program rather than a lock file.
- `backlog init "redit" --defaults --agent-instructions claude --integration-mode cli` ran without prompts in a fresh git repo. It created `backlog/config.yml` (with `auto_commit: false` and `remote_operations: true`) and added a marked block to the existing CLAUDE.md telling agents to run `backlog instructions overview` at the start of each conversation and not to edit task files by hand. It warned that remoteOperations is on but no remote exists. `backlog init --help` also lists `--backlog-dir`, `--config-location`, `--task-prefix`, `--no-git` and `--bypass-git-hooks`.
- Definition of Done exists in v1.57.4. The README documents a `definition_of_done:` list in the config file, `--dod` to add items and `--no-dod-defaults` to skip them ([README at v1.57.4](https://github.com/MrLesk/Backlog.md/blob/v1.57.4/README.md)). The CLI reference documents `--check-dod 1`, `--uncheck-dod` and `--remove-dod` ([CLI-INSTRUCTIONS.md at v1.57.4](https://github.com/MrLesk/Backlog.md/blob/v1.57.4/CLI-INSTRUCTIONS.md)). Adding two items to `definition_of_done` in `backlog/config.yml` made a new task show both under "Definition of Done".
- `backlog milestone add "M1 Server half"` created milestone m-0, and `backlog task create "Parse frame header" -d "..." --ac "Rejects short input" --ac "Fuzz test exists" -m "M1 Server half" --plain` printed the task with numbered criteria and the DoD items.
- `backlog task edit 1 --check-ac 1 --append-notes "Header parsing done"`, then `--check-ac 2 --check-dod 1 --check-dod 2 --final-summary "..." -s Done --plain` all worked and showed the checked boxes.
- `backlog task create "Spike: QUIC" --draft` made DRAFT-1, listed by `backlog draft list --plain`; the CLI reference also lists `backlog draft promote` and `backlog task demote`.
- Not enforced in v1.57.4: `backlog task edit 2 -s Done` on a task with an unchecked criterion succeeded with "Updated task TASK-2". The README on the main branch says moving to Done with unchecked items "requires `--force`" and refers to a 2.0 migration guide, so that gate belongs to an unreleased version. For now, the rule that criteria and DoD are checked before Done must come from CLAUDE.md and the dev program, not from Backlog.md.

## Testing conventions

- Use the standard library `testing` package only. It needs no dependency, and thelper, tparallel and usetesting cover the common mistakes.
- Golden files: keep expected output under `testdata/` and compare with a byte check, with an `-update` flag defined in the test package to rewrite them. Go 1.26's `T.ArtifactDir` gives a per-test folder for files a failing test should leave behind for inspection ([go.dev/doc/go1.26](https://go.dev/doc/go1.26)).
- Fuzzing the protocol parser: tested with a `FuzzParse` target on a length-prefixed frame. `go test -run '^$' -fuzz '^FuzzParse$' -fuzztime 10s ./internal/proto` ran about 1.3 million inputs in 10 seconds (27 seconds wall time including the instrumented build). `go test -fuzz Fuzz ./...` failed with "cannot use -fuzz flag with multiple packages", so verify runs one command per fuzz target. Plain `go test` runs the seed corpus and any saved failures in `testdata/fuzz` as normal tests.
- Timing: use `testing/synctest` (stable since Go 1.25) for timeouts, retries and keepalives, so tests do not sleep. Tested as above.
- External programs: put command execution behind a small interface in the adapter package, so core logic is tested with a fake. For testing the adapter itself, use the helper-process pattern from the os/exec tests: a `TestMain` that checks an environment variable and, when it is set, acts as the fake external program instead of running tests; the test then starts its own test binary as the child ([exec_test.go](https://go.dev/src/os/exec/exec_test.go), read from the go1.27.5 source in the module cache, where `TestMain` checks `GO_EXEC_TEST_PID` and `helperCommand` re-runs the test executable with a command name).

## Not tested

- The full verify sequence as one program; each step was run separately.
- golangci-lint's official release binary, and whether its results differ from the source-built one.
- govulncheck's exit code when a vulnerability is found, and scanning the tool modules themselves.
- GoReleaser itself: no config was written or run, and signing, checksums, SBOM, Homebrew cask, Scoop and winget publishing are from the docs only.
- Git hooks on macOS and on Linux outside WSL, and the hooks running from a fresh clone after `git update-index --chmod=+x`.
- Backlog.md on macOS and Linux, the bun install, `npx`, and the `--check-dod` behaviour beyond the one task above.
- golines and gofumpt on a large real codebase; only small samples were formatted.
- The dupl threshold on real redit code; 50 is a starting point from one sample.
- Coverage merging of unit and integration runs with `go tool covdata merge`.
- `go install github.com/OWNER/redit/cmd/...@version` by end users, including whether that path honours the toolchain line.
- The race detector on windows/arm64 (documented as unsupported) and on macOS.
- Claude Code hook integration; see claude-code-setup.md.
