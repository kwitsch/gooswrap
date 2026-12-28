package os_test

import (
	"errors"
	"io/fs"
	oos "os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kwitsch/gooswrap"
	"github.com/kwitsch/gooswrap/os"
)

// modes holds a function for each mode that enters it with an empty working
// directory.
var modes = map[string]func(t *testing.T){
	"os": func(t *testing.T) {
		t.Helper()
		t.Chdir(t.TempDir())
		// A new wrapper takes over the directory: should a path go wrong, it
		// must not reach the sources of this package.
		gooswrap.NewVirtual()
		gooswrap.ToOs()
	},
	"virtual": func(t *testing.T) {
		t.Helper()
		virtual(t)
		must(t, os.Mkdir("/work", 0o700))
		must(t, os.Chdir("/work"))
	},
}

func exists(t *testing.T, name string) bool {
	t.Helper()
	if gooswrap.Wrapper.IsVirtual() {
		name = gooswrap.Wrapper.GetPath(name)
	}
	ok, err := gooswrap.Wrapper.Util.Exists(name)
	must(t, err)
	return ok
}

func content(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	must(t, err)
	return string(data)
}

func TestFiles(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			must(t, os.MkdirAll("a/b", 0o700))
			must(t, os.WriteFile("a/b/file", []byte("content"), 0o600))
			equal(t, content(t, "a/b/file"), "content")

			must(t, os.Rename("a/b/file", "a/file"))
			equal(t, exists(t, "a/b/file"), false)
			equal(t, content(t, "a/file"), "content")

			must(t, os.Remove("a/file"))
			equal(t, exists(t, "a/file"), false)

			must(t, os.RemoveAll("a"))
			equal(t, exists(t, "a"), false)
			must(t, os.RemoveAll("a"))
		})
	}
}

func TestMetadata(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			must(t, os.WriteFile("file", nil, 0o600))
			must(t, os.Chmod("file", 0o640))
			mtime := time.Unix(1000, 0)
			must(t, os.Chtimes("file", mtime, mtime))
			must(t, os.Chown("file", oos.Getuid(), oos.Getgid()))
			must(t, os.Lchown("file", oos.Getuid(), oos.Getgid()))

			info, err := fs.Stat(os.DirFS("."), "file")
			must(t, err)
			equal(t, info.Mode().Perm(), 0o640)
			equal(t, info.ModTime().Equal(mtime), true)
			equal(t, os.SameFile(info, info), !gooswrap.Wrapper.IsVirtual())
		})
	}
}

// A relative directory became the working directory as it was, so that later
// relative names were looked up in the wrong place.
func TestChdirRelative(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			start, err := os.Getwd()
			must(t, err)
			must(t, os.MkdirAll("a/b", 0o700))
			must(t, os.Chdir("a"))
			must(t, os.Chdir("b"))
			must(t, os.WriteFile("file", []byte("content"), 0o600))
			equal(t, gooswrap.Wrapper.WorkingDirectory, filepath.Join(start, "a", "b"))
			equal(t, content(t, filepath.Join(start, "a", "b", "file")), "content")

			must(t, os.Chdir("../.."))
			equal(t, content(t, "a/b/file"), "content")
		})
	}
}

func TestChdirMissing(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			before := gooswrap.Wrapper.WorkingDirectory
			if err := os.Chdir("missing"); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("got error %v, want ErrNotExist", err)
			}
			equal(t, gooswrap.Wrapper.WorkingDirectory, before)
		})
	}
}

// These names were joined with the working directory, which was then removed.
func TestRemoveKeepsTheWorkingDirectory(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			wd, err := os.Getwd()
			must(t, err)

			if err := os.Remove(""); !errors.Is(err, os.ErrNotExist) {
				t.Errorf(`Remove(""): got error %v, want ErrNotExist`, err)
			}
			equal(t, exists(t, wd), true)

			must(t, os.WriteFile("file", nil, 0o600))
			if err := os.RemoveAll(""); err != nil {
				t.Errorf(`RemoveAll(""): %v`, err)
			}
			equal(t, exists(t, "file"), true)
			if err := os.RemoveAll("."); !errors.Is(err, syscall.EINVAL) {
				t.Errorf(`RemoveAll("."): got error %v, want EINVAL`, err)
			}
			equal(t, exists(t, "file"), true)
		})
	}
}

// MkdirTemp used the real file system in virtual mode.
func TestMkdirTemp(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			must(t, os.Mkdir("tmp", 0o700))
			for pattern, affix := range map[string][2]string{
				"name":   {"name", ""},
				"a*b*.d": {"a*b", ".d"},
			} {
				name, err := os.MkdirTemp("tmp", pattern)
				must(t, err)
				base := filepath.Base(name)
				if !strings.HasPrefix(base, affix[0]) || !strings.HasSuffix(base, affix[1]) || len(base) <= len(affix[0]+affix[1]) {
					t.Errorf("pattern %q: got %q", pattern, base)
				}
				equal(t, exists(t, name), true)
			}
			if _, err := os.MkdirTemp("tmp", "a/b"); err == nil {
				t.Error("a pattern with a separator was accepted")
			}
		})
	}
}

func TestMkdirTempDefaultDirectory(t *testing.T) {
	virtual(t)
	name, err := os.MkdirTemp("", "name")
	must(t, err)
	equal(t, filepath.Dir(name), gooswrap.VirtualTempDir)
	equal(t, exists(t, name), true)
	if _, err := oos.Stat(name); !errors.Is(err, oos.ErrNotExist) {
		t.Errorf("%s exists on the real file system: %v", name, err)
	}
}

// DirFS read the real file system in virtual mode.
func TestDirFS(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			must(t, os.MkdirAll("dir/sub", 0o700))
			must(t, os.WriteFile("dir/sub/file", []byte("content"), 0o600))
			data, err := fs.ReadFile(os.DirFS("dir"), "sub/file")
			must(t, err)
			equal(t, string(data), "content")
		})
	}
}

// Truncate changed the real file system in virtual mode.
func TestTruncate(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			must(t, os.WriteFile("file", []byte("content"), 0o600))
			must(t, os.Truncate("file", 3))
			equal(t, content(t, "file"), "con")
			if err := os.Truncate("missing", 3); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("got error %v, want ErrNotExist", err)
			}
		})
	}
}

func TestLinks(t *testing.T) {
	t.Run("os", func(t *testing.T) {
		gooswrap.ToOs()
		t.Chdir(t.TempDir())
		must(t, os.WriteFile("file", []byte("content"), 0o600))
		must(t, os.Link("file", "hard"))
		must(t, os.Symlink("file", "soft"))
		equal(t, content(t, "hard"), "content")
		target, err := os.Readlink("soft")
		must(t, err)
		equal(t, target, "file")

		r, w, err := os.Pipe()
		must(t, err)
		must(t, r.Close())
		must(t, w.Close())
	})
	t.Run("virtual", func(t *testing.T) {
		virtual(t)
		_, readlinkErr := os.Readlink("soft")
		_, _, pipeErr := os.Pipe()
		for name, err := range map[string]error{
			"Link":     os.Link("file", "hard"),
			"Symlink":  os.Symlink("file", "soft"),
			"Readlink": readlinkErr,
			"Pipe":     pipeErr,
		} {
			if !errors.Is(err, os.ErrNotSupported) {
				t.Errorf("%s: got error %v, want ErrNotSupported", name, err)
			}
		}
	})
}

func TestErrorFunctions(t *testing.T) {
	equal(t, os.IsExist(oos.ErrExist), true)
	equal(t, os.IsNotExist(oos.ErrNotExist), true)
	equal(t, os.IsPermission(oos.ErrPermission), true)
	equal(t, os.IsTimeout(oos.ErrDeadlineExceeded), true)
	equal(t, os.IsNotExist(oos.ErrExist), false)

	equal(t, os.NewSyscallError("open", nil), nil)
	if err := os.NewSyscallError("open", syscall.ENOENT); !errors.Is(err, syscall.ENOENT) {
		t.Errorf("got error %v, want ENOENT", err)
	}
	equal(t, os.IsPathSeparator('/'), true)
	equal(t, os.IsPathSeparator('a'), false)
}
