# Repository instructions

## Language

Keep this repository entirely in English: all text, code, identifiers, comments, log messages, documentation, commit messages, branch names, pull request titles and descriptions, issues, and review comments. This applies even when the conversation with the user is in another language.

## Project

A Go library that wraps `os` and `io/ioutil` with an optional virtual mode for tests. `README.md` describes its use and its limits.

| Path         | Content                                                                            |
| ------------ | ---------------------------------------------------------------------------------- |
| `base.go`    | the global `Wrapper`, switching between os mode and virtual mode                   |
| `virtual.go` | `VirtualData`: IDs, host name and environment of the virtual mode                  |
| `os/`        | the wrapped part of the package `os`                                               |
| `ioutil/`    | the wrapped package `io/ioutil`; uses `os/` where the standard library does so too |

Inside the repository the standard package `os` is imported as `oos`.

## Commands

```bash
go test ./...            # unit tests
go test -race ./...      # as in CI
golangci-lint run        # linters and format check
golangci-lint fmt        # format
go mod tidy -diff        # go.mod and go.sum are tidy
actionlint               # workflows
```

The race detector needs a 48-bit address space on arm64. On a Raspberry Pi it fails with `unsupported VMA range`; leave the race check to CI there.

Compare the exported API with `main` before a pull request. No output of the last command means no difference:

```bash
go run golang.org/x/exp/cmd/apidiff@latest -m -w /tmp/main.api github.com/kwitsch/gooswrap   # in a checkout of main
go run golang.org/x/exp/cmd/apidiff@latest -m /tmp/main.api github.com/kwitsch/gooswrap      # on the branch
```

`apidiff` must be built with at least the Go version from `go.mod`; set `GOTOOLCHAIN` if it is not.

## Behavior to preserve

- The module path and every exported identifier are the public interface, including names that a linter dislikes (`SetUid`, `O_RDONLY`) and the package `ioutil`, although the original is deprecated.
- In os mode a function behaves like its original. Pass names on unchanged: joining them with the working directory turns `RemoveAll("")` into the removal of that directory.
- In virtual mode nothing touches the real file system or the environment of the process. A function that cannot be virtualized returns `ErrNotSupported`. The exceptions are listed under "Limits" in `README.md`.
- In virtual mode every relative name is resolved against `Wrapper.WorkingDirectory`, in `os` and in `ioutil`.

## Tests

- Write the test before the logic wherever possible. A bug fix starts with a regression test that fails without the fix.
- Test file functions in both modes with the same test (`modes` in `os/functions_test.go`).
- Tests use the standard package `testing`. They work in `t.TempDir()`, restore the environment and do not run in parallel, because the mode is global.

## Go

- Prefer the standard library; a new dependency needs a reason, because every user of the library inherits it.
- Fix a linter finding instead of silencing it. A `//nolint` names its linter and gives the reason; exclusions in `.golangci.yml` have a comment.

## CI and releases

- `ci.yml` runs on every pull request and on `main`: linters, tests with the race detector, build for Windows and macOS. The tests run only on Linux.
- There are no releases; users get the state of `main`.
- Actions are pinned to a commit with the version as a comment; Dependabot updates them. The versions of `golangci-lint` and `actionlint` in `ci.yml` are raised by hand.

## Commits and pull requests

- Do not commit to `main`. Work on a branch and open a pull request.
- Name every change that a user of the library can notice in the pull request.
- Do not add a `Co-authored-by:` trailer or a `Generated with` footer.
