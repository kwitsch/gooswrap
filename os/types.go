// Package os mirrors a part of the standard package os on top of the mode of
// gooswrap.
package os

import (
	oos "os"

	"github.com/spf13/afero"
)

// The types below are defined on top of the types of the standard library and
// are not aliases: the struct types and FileMode do not have the methods of
// their originals.

// File is an open file.
type File afero.File

// DirEntry is based on [os.DirEntry] of the standard library.
type DirEntry oos.DirEntry

// FileInfo is based on [os.FileInfo] of the standard library.
type FileInfo oos.FileInfo

// FileMode is based on [os.FileMode] of the standard library.
type FileMode oos.FileMode

// LinkError is based on [os.LinkError] of the standard library.
type LinkError oos.LinkError

// PathError is based on [os.PathError] of the standard library.
type PathError oos.PathError

// ProcAttr is based on [os.ProcAttr] of the standard library.
type ProcAttr oos.ProcAttr

// Process is based on [os.Process] of the standard library.
type Process oos.Process

// ProcessState is based on [os.ProcessState] of the standard library.
type ProcessState oos.ProcessState

// Signal is based on [os.Signal] of the standard library.
type Signal oos.Signal

// SyscallError is based on [os.SyscallError] of the standard library.
type SyscallError oos.SyscallError
