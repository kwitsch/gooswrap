package gooswrap

import (
	oos "os"
	"strings"
)

const defaultHostname string = "virtual"

// VirtualData holds the values of the virtual mode.
//
// Every method can be called on the nil pointer that [WrapperStore] holds in
// os mode. It then returns [ErrNotVirtual].
type VirtualData struct {
	egid     int
	euid     int
	gid      int
	groups   []int
	pagesize int
	pid      int
	ppid     int
	uid      int
	hostname string
	// Env is the virtual environment. It starts empty.
	Env map[string]string
}

// newVirtualData takes the IDs and the page size from the running process.
func newVirtualData() *VirtualData {
	return &VirtualData{
		egid:     oos.Getegid(),
		euid:     oos.Geteuid(),
		gid:      oos.Getgid(),
		groups:   make([]int, 0),
		pagesize: oos.Getpagesize(),
		pid:      oos.Getpid(),
		ppid:     oos.Getppid(),
		uid:      oos.Getuid(),
		hostname: defaultHostname,
		Env:      make(map[string]string),
	}
}

// SetEgid sets the virtual effective group ID.
func (v *VirtualData) SetEgid(egid int) error {
	if v == nil {
		return ErrNotVirtual
	}
	v.egid = egid
	return nil
}

// Egid returns the virtual effective group ID.
func (v *VirtualData) Egid() (int, error) {
	if v == nil {
		return 0, ErrNotVirtual
	}
	return v.egid, nil
}

// SetEuid sets the virtual effective user ID.
func (v *VirtualData) SetEuid(euid int) error {
	if v == nil {
		return ErrNotVirtual
	}
	v.euid = euid
	return nil
}

// Euid returns the virtual effective user ID.
func (v *VirtualData) Euid() (int, error) {
	if v == nil {
		return 0, ErrNotVirtual
	}
	return v.euid, nil
}

// SetGid sets the virtual group ID.
func (v *VirtualData) SetGid(gid int) error {
	if v == nil {
		return ErrNotVirtual
	}
	v.gid = gid
	return nil
}

// Gid returns the virtual group ID.
func (v *VirtualData) Gid() (int, error) {
	if v == nil {
		return 0, ErrNotVirtual
	}
	return v.gid, nil
}

// SetGroups sets the virtual group IDs.
func (v *VirtualData) SetGroups(groups []int) error {
	if v == nil {
		return ErrNotVirtual
	}
	v.groups = groups
	return nil
}

// Groups returns the virtual group IDs.
func (v *VirtualData) Groups() ([]int, error) {
	if v == nil {
		return make([]int, 0), ErrNotVirtual
	}
	return v.groups, nil
}

// SetPagesize sets the virtual page size.
func (v *VirtualData) SetPagesize(pagesize int) error {
	if v == nil {
		return ErrNotVirtual
	}
	v.pagesize = pagesize
	return nil
}

// Pagesize returns the virtual page size.
func (v *VirtualData) Pagesize() (int, error) {
	if v == nil {
		return 0, ErrNotVirtual
	}
	return v.pagesize, nil
}

// SetPid sets the virtual process ID.
func (v *VirtualData) SetPid(pid int) error {
	if v == nil {
		return ErrNotVirtual
	}
	v.pid = pid
	return nil
}

// Pid returns the virtual process ID.
func (v *VirtualData) Pid() (int, error) {
	if v == nil {
		return 0, ErrNotVirtual
	}
	return v.pid, nil
}

// SetPpid sets the virtual parent process ID.
func (v *VirtualData) SetPpid(ppid int) error {
	if v == nil {
		return ErrNotVirtual
	}
	v.ppid = ppid
	return nil
}

// Ppid returns the virtual parent process ID.
func (v *VirtualData) Ppid() (int, error) {
	if v == nil {
		return 0, ErrNotVirtual
	}
	return v.ppid, nil
}

// SetUid sets the virtual user ID.
func (v *VirtualData) SetUid(uid int) error {
	if v == nil {
		return ErrNotVirtual
	}
	v.uid = uid
	return nil
}

// Uid returns the virtual user ID.
func (v *VirtualData) Uid() (int, error) {
	if v == nil {
		return 0, ErrNotVirtual
	}
	return v.uid, nil
}

// SetHostname sets the virtual hostname.
func (v *VirtualData) SetHostname(hostname string) error {
	if v == nil {
		return ErrNotVirtual
	}
	v.hostname = hostname
	return nil
}

// Hostname returns the virtual hostname.
func (v *VirtualData) Hostname() (string, error) {
	if v == nil {
		return "", ErrNotVirtual
	}
	return v.hostname, nil
}

// SyncEnv copies the environment variables of the process to the virtual
// environment. Virtual variables that the process does not have are kept.
func (v *VirtualData) SyncEnv() error {
	if v == nil {
		return ErrNotVirtual
	}
	for _, entry := range oos.Environ() {
		// Windows has entries with an empty name such as "=C:=C:\dir".
		if key, value, ok := strings.Cut(entry, "="); ok && key != "" {
			v.Env[key] = value
		}
	}
	return nil
}

// InitDirectories creates [VirtualTempDir], [VirtualUserCacheDir],
// [VirtualUserConfigDir] and [VirtualUserHomeDir] in the virtual file system.
//
// It returns [ErrNotVirtual] if v no longer belongs to [Wrapper], so that it
// never creates them on the real file system.
func (v *VirtualData) InitDirectories() error {
	if v == nil || v != Wrapper.Virtual {
		return ErrNotVirtual
	}
	for _, dir := range []string{VirtualTempDir, VirtualUserCacheDir, VirtualUserConfigDir, VirtualUserHomeDir} {
		if err := Wrapper.Fs.MkdirAll(dir, 0o777); err != nil {
			return err
		}
	}
	return nil
}
