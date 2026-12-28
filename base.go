// Package gooswrap switches the packages gooswrap/os and gooswrap/ioutil
// between the real operating system and a virtual environment for tests.
//
// The mode is global and not synchronized: do not switch it while other
// goroutines use the wrapper, and do not run tests that switch it in parallel.
package gooswrap

import (
	oos "os"
	"path"
	"regexp"
	"strings"

	"github.com/spf13/afero"
)

// WrapperStore is the state of the wrapper.
type WrapperStore struct {
	// Fs is the file system in use: the real one or one in memory.
	Fs afero.Fs
	// Util offers the helper functions of afero for Fs.
	Util *afero.Afero
	// WorkingDirectory is the current directory of the virtual mode. In os
	// mode it is informational: the process has its own current directory.
	WorkingDirectory string
	// Virtual holds the values of the virtual mode. It is nil in os mode.
	Virtual *VirtualData
}

// Wrapper is the state that all functions use. It starts in os mode.
var Wrapper = newWrapper(false)

var windowsDrive = regexp.MustCompile("^[A-Z]:.*")

// NewVirtual switches to a new, empty virtual environment.
func NewVirtual() {
	Wrapper = newWrapper(true)
}

// ToOs switches to the real operating system.
func ToOs() {
	if Wrapper.IsVirtual() {
		Wrapper = newWrapper(false)
	}
}

func newWrapper(virtual bool) *WrapperStore {
	wrapper := &WrapperStore{WorkingDirectory: "/"}
	if virtual {
		wrapper.Fs = afero.NewMemMapFs()
		wrapper.Virtual = newVirtualData()
	} else {
		wrapper.Fs = afero.NewOsFs()
		if dir, err := oos.Getwd(); err == nil {
			wrapper.WorkingDirectory = dir
		}
	}
	wrapper.Util = &afero.Afero{Fs: wrapper.Fs}
	return wrapper
}

// IsVirtual reports whether the wrapper is in virtual mode.
func (ws *WrapperStore) IsVirtual() bool {
	return ws.Virtual != nil
}

// GetPath returns fpath unchanged if it is absolute, and joined with the
// working directory otherwise.
func (ws *WrapperStore) GetPath(fpath string) string {
	if strings.HasPrefix(fpath, "/") || windowsDrive.MatchString(fpath) {
		return fpath
	}
	return path.Join(ws.WorkingDirectory, fpath)
}
