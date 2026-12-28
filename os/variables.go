package os

import (
	"errors"
	oos "os"

	"github.com/spf13/afero"
)

// Errors of the standard library.
var (
	// ErrInvalid indicates an invalid argument.
	// Methods on File will return this error when the receiver is nil.
	ErrInvalid = oos.ErrInvalid // "invalid argument"

	ErrPermission = oos.ErrPermission // "permission denied"
	ErrExist      = oos.ErrExist      // "file already exists"
	ErrNotExist   = oos.ErrNotExist   // "file does not exist"
	ErrClosed     = oos.ErrClosed     // "file already closed"

	ErrNoDeadline       = oos.ErrNoDeadline       // "file type does not support deadline"
	ErrDeadlineExceeded = oos.ErrDeadlineExceeded // "i/o timeout"
)

// The standard streams of the process, in both modes.
var (
	Stdin  = oos.Stdin
	Stdout = oos.Stdout
	Stderr = oos.Stderr
)

// Args holds the command-line arguments, in both modes.
var Args = oos.Args

// ErrProcessDone indicates that a process has finished.
var ErrProcessDone = oos.ErrProcessDone

// Errors of the virtual mode.
var (
	ErrFileClosed   = afero.ErrFileClosed
	ErrOutOfRange   = afero.ErrOutOfRange
	ErrTooLarge     = afero.ErrTooLarge
	ErrNotSupported = errors.New("not supported in virtual mode")
)
