package os

import (
	"errors"
	"io/fs"
	"math/rand/v2"
	oos "os"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/afero"

	"github.com/kwitsch/gooswrap"
)

// resolve makes name absolute in virtual mode. In os mode the name is left
// alone: the process resolves it, and joining it with a directory would turn
// "" or "." into the name of that directory.
func resolve(name string) string {
	if gooswrap.Wrapper.IsVirtual() {
		return gooswrap.Wrapper.GetPath(name)
	}
	return name
}

// Chdir changes the current working directory.
func Chdir(dir string) error {
	if !gooswrap.Wrapper.IsVirtual() {
		if err := oos.Chdir(dir); err != nil {
			return err
		}
		wd, err := oos.Getwd()
		if err != nil {
			return err
		}
		gooswrap.Wrapper.WorkingDirectory = wd
		return nil
	}
	dir = path.Clean(resolve(dir))
	exists, err := gooswrap.Wrapper.Util.DirExists(dir)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNotExist
	}
	gooswrap.Wrapper.WorkingDirectory = dir
	return nil
}

// Chmod changes the mode of the named file.
func Chmod(name string, mode FileMode) error {
	return gooswrap.Wrapper.Fs.Chmod(resolve(name), (fs.FileMode)(mode))
}

// Chown changes the numeric uid and gid of the named file.
func Chown(name string, uid, gid int) error {
	return gooswrap.Wrapper.Fs.Chown(resolve(name), uid, gid)
}

// Chtimes changes the access and modification times of the named file.
func Chtimes(name string, atime time.Time, mtime time.Time) error {
	return gooswrap.Wrapper.Fs.Chtimes(resolve(name), atime, mtime)
}

// DirFS returns a file system for the tree of files rooted at dir.
func DirFS(dir string) fs.FS {
	if gooswrap.Wrapper.IsVirtual() {
		return afero.NewIOFS(afero.NewBasePathFs(gooswrap.Wrapper.Fs, resolve(dir)))
	}
	return oos.DirFS(dir)
}

// Executable returns the path of the executable of the process, in both modes.
func Executable() (string, error) {
	return oos.Executable()
}

// Exit ends the process with the given code, in both modes.
func Exit(code int) {
	oos.Exit(code)
}

// Expand replaces ${var} or $var in s based on the mapping function.
func Expand(s string, mapping func(string) string) string {
	return oos.Expand(s, mapping)
}

// Lchown changes the numeric uid and gid of the named file without following a
// symbolic link.
func Lchown(name string, uid, gid int) error {
	if !gooswrap.Wrapper.IsVirtual() {
		return oos.Lchown(name, uid, gid)
	}
	return gooswrap.Wrapper.Fs.Chown(resolve(name), uid, gid)
}

// Link creates newname as a hard link to oldname. It returns [ErrNotSupported] in
// virtual mode.
func Link(oldname, newname string) error {
	if !gooswrap.Wrapper.IsVirtual() {
		return oos.Link(oldname, newname)
	}
	return ErrNotSupported
}

// Mkdir creates a directory.
func Mkdir(name string, perm FileMode) error {
	return gooswrap.Wrapper.Fs.Mkdir(resolve(name), (oos.FileMode)(perm))
}

// MkdirAll creates a directory together with all missing parents.
func MkdirAll(name string, perm FileMode) error {
	return gooswrap.Wrapper.Fs.MkdirAll(resolve(name), (oos.FileMode)(perm))
}

// MkdirTemp creates a new directory in dir and returns its name. A random string
// replaces the last "*" of pattern or is added to its end. An empty dir means
// the directory of [TempDir].
func MkdirTemp(dir, pattern string) (string, error) {
	if !gooswrap.Wrapper.IsVirtual() {
		return oos.MkdirTemp(dir, pattern)
	}
	// The function of afero does not support "*" in the pattern.
	if strings.ContainsRune(pattern, PathSeparator) {
		return "", &oos.PathError{Op: "mkdirtemp", Path: pattern, Err: errors.New("pattern contains path separator")}
	}
	if dir == "" {
		dir = TempDir()
	}
	prefix, suffix, _ := strings.CutLast(pattern, "*")
	for {
		name := path.Join(resolve(dir), prefix+strconv.FormatUint(uint64(rand.Uint32()), 10)+suffix)
		if err := gooswrap.Wrapper.Fs.Mkdir(name, 0o700); !oos.IsExist(err) {
			return name, err
		}
	}
}

// NewSyscallError returns err together with the name of the system call, or nil if err
// is nil.
func NewSyscallError(call string, err error) error {
	return oos.NewSyscallError(call, err)
}

// Pipe returns a connected pair of files. It returns [ErrNotSupported] in virtual
// mode.
func Pipe() (*oos.File, *oos.File, error) {
	if !gooswrap.Wrapper.IsVirtual() {
		return oos.Pipe()
	}
	return nil, nil, ErrNotSupported
}

// ReadFile returns the content of the named file.
func ReadFile(name string) ([]byte, error) {
	return gooswrap.Wrapper.Util.ReadFile(resolve(name))
}

// Readlink returns the destination of a symbolic link. It returns
// [ErrNotSupported] in virtual mode.
func Readlink(name string) (string, error) {
	if !gooswrap.Wrapper.IsVirtual() {
		return oos.Readlink(name)
	}
	return "", ErrNotSupported
}

// Remove removes the named file or directory.
func Remove(name string) error {
	if gooswrap.Wrapper.IsVirtual() && name == "" {
		return &oos.PathError{Op: "remove", Path: name, Err: ErrNotExist}
	}
	return gooswrap.Wrapper.Fs.Remove(resolve(name))
}

// RemoveAll removes name and everything below it. A name that does not exist is
// not an error.
func RemoveAll(name string) error {
	if gooswrap.Wrapper.IsVirtual() {
		// Like the real function: never remove the working directory by accident.
		if name == "" {
			return nil
		}
		if name == "." || strings.HasSuffix(name, "/.") {
			return &oos.PathError{Op: "RemoveAll", Path: name, Err: syscall.EINVAL}
		}
	}
	return gooswrap.Wrapper.Fs.RemoveAll(resolve(name))
}

// Rename moves oldpath to newpath.
func Rename(oldpath, newpath string) error {
	return gooswrap.Wrapper.Fs.Rename(resolve(oldpath), resolve(newpath))
}

// SameFile reports whether fi1 and fi2 describe the same file.
func SameFile(fi1, fi2 FileInfo) bool {
	return oos.SameFile(oos.FileInfo(fi1), oos.FileInfo(fi2))
}

// Symlink creates newname as a symbolic link to oldname. It returns
// [ErrNotSupported] in virtual mode.
func Symlink(oldname, newname string) error {
	if !gooswrap.Wrapper.IsVirtual() {
		return oos.Symlink(oldname, newname)
	}
	return ErrNotSupported
}

// Truncate changes the size of the named file.
func Truncate(name string, size int64) error {
	if !gooswrap.Wrapper.IsVirtual() {
		return oos.Truncate(name, size)
	}
	file, err := gooswrap.Wrapper.Fs.OpenFile(resolve(name), O_RDWR, 0)
	if err != nil {
		return err
	}
	return errors.Join(file.Truncate(size), file.Close())
}

// WriteFile writes data to the named file and creates it with perm if necessary.
func WriteFile(name string, data []byte, perm FileMode) error {
	return gooswrap.Wrapper.Util.WriteFile(resolve(name), data, (oos.FileMode)(perm))
}

// IsPathSeparator reports whether c is a directory separator.
func IsPathSeparator(c uint8) bool {
	return oos.IsPathSeparator(c)
}
