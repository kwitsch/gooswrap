package os

import (
	oos "os"

	"github.com/kwitsch/gooswrap"
)

// Getegid returns the effective group ID.
func Getegid() int {
	return getIntVal(oos.Getegid, gooswrap.Wrapper.Virtual.Egid)
}

// Geteuid returns the effective user ID.
func Geteuid() int {
	return getIntVal(oos.Geteuid, gooswrap.Wrapper.Virtual.Euid)
}

// Getgid returns the group ID.
func Getgid() int {
	return getIntVal(oos.Getgid, gooswrap.Wrapper.Virtual.Gid)
}

// Getgroups returns the group IDs.
func Getgroups() ([]int, error) {
	if gooswrap.Wrapper.IsVirtual() {
		return gooswrap.Wrapper.Virtual.Groups()
	}
	return oos.Getgroups()
}

// Getpagesize returns the page size.
func Getpagesize() int {
	return getIntVal(oos.Getpagesize, gooswrap.Wrapper.Virtual.Pagesize)
}

// Getpid returns the process ID.
func Getpid() int {
	return getIntVal(oos.Getpid, gooswrap.Wrapper.Virtual.Pid)
}

// Getppid returns the process ID of the parent.
func Getppid() int {
	return getIntVal(oos.Getppid, gooswrap.Wrapper.Virtual.Ppid)
}

// Getuid returns the user ID.
func Getuid() int {
	return getIntVal(oos.Getuid, gooswrap.Wrapper.Virtual.Uid)
}

// Getwd returns the current working directory.
func Getwd() (string, error) {
	if !gooswrap.Wrapper.IsVirtual() {
		return oos.Getwd()
	}
	return gooswrap.Wrapper.WorkingDirectory, nil
}

// Hostname returns the host name.
func Hostname() (string, error) {
	if !gooswrap.Wrapper.IsVirtual() {
		return oos.Hostname()
	}
	return gooswrap.Wrapper.Virtual.Hostname()
}

func getIntVal(of func() int, vf func() (int, error)) int {
	if gooswrap.Wrapper.IsVirtual() {
		if res, err := vf(); err == nil {
			return res
		}
	}

	return of()
}
