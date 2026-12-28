package gooswrap_test

import (
	"errors"
	oos "os"
	"slices"
	"strings"
	"testing"

	"github.com/kwitsch/gooswrap"
)

func virtual(t *testing.T) *gooswrap.VirtualData {
	t.Helper()
	gooswrap.NewVirtual()
	t.Cleanup(gooswrap.ToOs)
	return gooswrap.Wrapper.Virtual
}

// restoreEnv undoes every change that the test makes to the environment.
func restoreEnv(t *testing.T) {
	t.Helper()
	env := oos.Environ()
	t.Cleanup(func() {
		oos.Clearenv()
		for _, entry := range env {
			key, value, _ := strings.Cut(entry, "=")
			if err := oos.Setenv(key, value); err != nil {
				t.Error(err)
			}
		}
	})
}

func TestOsMode(t *testing.T) {
	gooswrap.ToOs()

	t.Run("has correct working directory", func(t *testing.T) {
		want, err := oos.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		if got := gooswrap.Wrapper.WorkingDirectory; got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	t.Run("is not virtual", func(t *testing.T) {
		if gooswrap.Wrapper.IsVirtual() {
			t.Error("IsVirtual is true")
		}
	})
	t.Run("has no virtual data", func(t *testing.T) {
		if gooswrap.Wrapper.Virtual != nil {
			t.Error("Virtual is not nil")
		}
	})
	t.Run("can not execute functions for virtual", func(t *testing.T) {
		v := gooswrap.Wrapper.Virtual
		get := func(_ any, err error) error { return err }
		for name, err := range map[string]error{
			"SetEgid":         v.SetEgid(99),
			"SetEuid":         v.SetEuid(99),
			"SetGid":          v.SetGid(99),
			"SetGroups":       v.SetGroups([]int{99}),
			"SetPagesize":     v.SetPagesize(99),
			"SetPid":          v.SetPid(99),
			"SetPpid":         v.SetPpid(99),
			"SetUid":          v.SetUid(99),
			"SetHostname":     v.SetHostname("test"),
			"SyncEnv":         v.SyncEnv(),
			"InitDirectories": v.InitDirectories(),
			"Egid":            get(v.Egid()),
			"Euid":            get(v.Euid()),
			"Gid":             get(v.Gid()),
			"Groups":          get(v.Groups()),
			"Pagesize":        get(v.Pagesize()),
			"Pid":             get(v.Pid()),
			"Ppid":            get(v.Ppid()),
			"Uid":             get(v.Uid()),
			"Hostname":        get(v.Hostname()),
		} {
			if !errors.Is(err, gooswrap.ErrNotVirtual) {
				t.Errorf("%s: got error %v, want ErrNotVirtual", name, err)
			}
		}
	})
}

func TestVirtualMode(t *testing.T) {
	t.Run("has correct working directory", func(t *testing.T) {
		virtual(t)
		if got := gooswrap.Wrapper.WorkingDirectory; got != "/" {
			t.Errorf("got %q, want /", got)
		}
	})
	t.Run("is virtual", func(t *testing.T) {
		virtual(t)
		if !gooswrap.Wrapper.IsVirtual() {
			t.Error("IsVirtual is false")
		}
	})
	t.Run("has virtual data", func(t *testing.T) {
		if virtual(t) == nil {
			t.Error("Virtual is nil")
		}
	})
}

func TestVirtualNumbers(t *testing.T) {
	type data = gooswrap.VirtualData
	for name, tt := range map[string]struct {
		set     func(*data, int) error
		get     func(*data) (int, error)
		initial int
	}{
		"Egid":     {(*data).SetEgid, (*data).Egid, oos.Getegid()},
		"Euid":     {(*data).SetEuid, (*data).Euid, oos.Geteuid()},
		"Gid":      {(*data).SetGid, (*data).Gid, oos.Getgid()},
		"Pagesize": {(*data).SetPagesize, (*data).Pagesize, oos.Getpagesize()},
		"Pid":      {(*data).SetPid, (*data).Pid, oos.Getpid()},
		"Ppid":     {(*data).SetPpid, (*data).Ppid, oos.Getppid()},
		"Uid":      {(*data).SetUid, (*data).Uid, oos.Getuid()},
	} {
		t.Run(name, func(t *testing.T) {
			v := virtual(t)
			if got, err := tt.get(v); err != nil || got != tt.initial {
				t.Errorf("before: got %d, %v, want %d", got, err, tt.initial)
			}
			if err := tt.set(v, 99); err != nil {
				t.Fatal(err)
			}
			if got, err := tt.get(v); err != nil || got != 99 {
				t.Errorf("after: got %d, %v, want 99", got, err)
			}
		})
	}
}

func TestVirtualGroups(t *testing.T) {
	v := virtual(t)
	if got, err := v.Groups(); err != nil || len(got) != 0 {
		t.Errorf("before: got %v, %v, want none", got, err)
	}
	if err := v.SetGroups([]int{99}); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Groups(); err != nil || !slices.Equal(got, []int{99}) {
		t.Errorf("after: got %v, %v, want [99]", got, err)
	}
}

func TestVirtualHostname(t *testing.T) {
	v := virtual(t)
	if err := v.SetHostname("test"); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Hostname(); err != nil || got != "test" {
		t.Errorf("got %q, %v, want test", got, err)
	}
}

// The setters wrote to the current wrapper instead of their receiver, which
// was a nil pointer dereference after ToOs.
func TestSettersOfAnEarlierVirtualMode(t *testing.T) {
	old := virtual(t)
	gooswrap.ToOs()
	if err := old.SetPid(99); err != nil {
		t.Fatal(err)
	}
	if got, err := old.Pid(); err != nil || got != 99 {
		t.Errorf("got %d, %v, want 99", got, err)
	}

	current := virtual(t)
	if err := old.SetPid(98); err != nil {
		t.Fatal(err)
	}
	if got, err := current.Pid(); err != nil || got != oos.Getpid() {
		t.Errorf("current data changed: got %d, %v, want %d", got, err, oos.Getpid())
	}
}

func TestSyncEnv(t *testing.T) {
	restoreEnv(t)
	v := virtual(t)
	if len(v.Env) != 0 {
		t.Errorf("before: got %v, want an empty environment", v.Env)
	}

	oos.Clearenv()
	want := map[string]string{
		"key": "value",
		// Variables with "=" in the value were dropped.
		"options": "a=1,b=2",
		"empty":   "",
	}
	for key, value := range want {
		if err := oos.Setenv(key, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := v.SyncEnv(); err != nil {
		t.Fatal(err)
	}
	if len(v.Env) != len(want) {
		t.Errorf("got %v, want %v", v.Env, want)
	}
	for key, value := range want {
		if got, ok := v.Env[key]; !ok || got != value {
			t.Errorf("%s: got %q, %t, want %q", key, got, ok, value)
		}
	}
}

func TestInitDirectories(t *testing.T) {
	v := virtual(t)
	check := func(want bool) {
		t.Helper()
		for _, dir := range []string{
			gooswrap.VirtualTempDir,
			gooswrap.VirtualUserCacheDir,
			gooswrap.VirtualUserConfigDir,
			gooswrap.VirtualUserHomeDir,
		} {
			if got, err := gooswrap.Wrapper.Util.DirExists(dir); err != nil || got != want {
				t.Errorf("%s exists: got %t, %v, want %t", dir, got, err, want)
			}
		}
	}
	check(false)
	if err := v.InitDirectories(); err != nil {
		t.Fatal(err)
	}
	check(true)

	// It created the directories on the real file system in this case. A new
	// virtual environment stands in for that here.
	virtual(t)
	if err := v.InitDirectories(); !errors.Is(err, gooswrap.ErrNotVirtual) {
		t.Errorf("earlier data: got error %v, want ErrNotVirtual", err)
	}
	check(false)
}

func TestGetPath(t *testing.T) {
	ws := &gooswrap.WrapperStore{WorkingDirectory: "/work"}
	for in, want := range map[string]string{
		"/abs/file": "/abs/file",
		`C:\file`:   `C:\file`,
		"file":      "/work/file",
		"../file":   "/file",
		".":         "/work",
	} {
		if got := ws.GetPath(in); got != want {
			t.Errorf("GetPath(%q): got %q, want %q", in, got, want)
		}
	}
}
