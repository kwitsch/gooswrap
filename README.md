# gooswrap

[![CI](https://github.com/kwitsch/gooswrap/actions/workflows/ci.yml/badge.svg)](https://github.com/kwitsch/gooswrap/actions/workflows/ci.yml)

A thin Go wrapper around `os` and `io/ioutil` with a virtual mode for tests. In the normal mode the functions work on the real operating system. In virtual mode files live in memory ([afero](https://github.com/spf13/afero)), and environment variables, IDs and the host name are values that the test sets.

## Installation

```bash
go get github.com/kwitsch/gooswrap@main
```

There are no tagged releases.

## Usage

Replace the imports of the standard library:

```go
import (
	"github.com/kwitsch/gooswrap/ioutil"
	"github.com/kwitsch/gooswrap/os"
)
```

The program behaves as before: the wrapper starts in os mode. A test switches to the virtual mode:

```go
package example_test

import (
	"testing"

	"github.com/kwitsch/gooswrap"
	"github.com/kwitsch/gooswrap/os"
)

func TestVirtual(t *testing.T) {
	gooswrap.NewVirtual()
	t.Cleanup(gooswrap.ToOs)

	if err := gooswrap.Wrapper.Virtual.SetHostname("test-host"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("/config", []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}

	host, _ := os.Hostname()             // "test-host"
	content, _ := os.ReadFile("/config") // "content", not on the real disk
	t.Log(host, string(content))
}
```

The mode is global and not synchronized. Do not run tests that switch it in parallel.

## Virtual mode

`gooswrap.NewVirtual()` starts a new, empty environment, `gooswrap.ToOs()` returns to the real system.

| Value                                                           | At the start                                        | Change it with                                                                                    |
| --------------------------------------------------------------- | --------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| files                                                           | none                                                | the functions of `os` and `ioutil`, or directly `gooswrap.Wrapper.Fs` and `gooswrap.Wrapper.Util` |
| working directory                                               | `/`                                                 | `os.Chdir`                                                                                        |
| environment variables                                           | none                                                | `os.Setenv`, `Wrapper.Virtual.Env`; `Wrapper.Virtual.SyncEnv()` copies those of the process       |
| host name                                                       | `virtual`                                           | `Wrapper.Virtual.SetHostname`                                                                     |
| groups                                                          | none                                                | `Wrapper.Virtual.SetGroups`                                                                       |
| user, group and process IDs, page size                          | those of the process                                | `Wrapper.Virtual.SetUid`, `SetEuid`, `SetGid`, `SetEgid`, `SetPid`, `SetPpid`, `SetPagesize`      |
| `os.TempDir`, `UserCacheDir`, `UserConfigDir` and `UserHomeDir` | `/tmp`, `/user/cache`, `/user/config`, `/user/home` | fixed; `Wrapper.Virtual.InitDirectories()` creates them                                           |

The methods of `Wrapper.Virtual` return `gooswrap.ErrNotVirtual` in os mode.

## Limits

- `os` covers only a part of the standard package. For example `Open`, `Create`, `OpenFile`, `Stat` and `ReadDir` are missing; use `gooswrap.Wrapper.Fs` and `gooswrap.Wrapper.Util` for them, which work in both modes. They do not know the virtual working directory: pass absolute names, or names from `gooswrap.Wrapper.GetPath`.
- `Link`, `Symlink`, `Readlink` and `Pipe` return `os.ErrNotSupported` in virtual mode.
- `Exit`, `Executable`, `Args`, `Stdin`, `Stdout` and `Stderr` belong to the real process in both modes.
- The types are not aliases. For example `os.FileMode` of this package is not `fs.FileMode`: convert the constants, as in `os.MkdirAll(name, os.FileMode(os.ModePerm))`, and use the types of the standard library with `errors.As`.
- File permissions are stored but not enforced in virtual mode.

## Development

Requires the Go version from `go.mod`.

```bash
go test ./...
golangci-lint run
```

[AGENTS.md](AGENTS.md) describes the structure and the rules of the repository.

## License

[GNU Lesser General Public License v2.1](LICENSE)
