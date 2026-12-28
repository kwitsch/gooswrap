package os_test

import (
	oos "os"
	"slices"
	"testing"

	"github.com/kwitsch/gooswrap"
	"github.com/kwitsch/gooswrap/os"
)

func TestNumbers(t *testing.T) {
	type data = gooswrap.VirtualData
	for name, tt := range map[string]struct {
		get, real func() int
		set       func(*data, int) error
	}{
		"Getegid":     {os.Getegid, oos.Getegid, (*data).SetEgid},
		"Geteuid":     {os.Geteuid, oos.Geteuid, (*data).SetEuid},
		"Getgid":      {os.Getgid, oos.Getgid, (*data).SetGid},
		"Getpagesize": {os.Getpagesize, oos.Getpagesize, (*data).SetPagesize},
		"Getpid":      {os.Getpid, oos.Getpid, (*data).SetPid},
		"Getppid":     {os.Getppid, oos.Getppid, (*data).SetPpid},
		"Getuid":      {os.Getuid, oos.Getuid, (*data).SetUid},
	} {
		t.Run("os/"+name, func(t *testing.T) {
			gooswrap.ToOs()
			equal(t, tt.get(), tt.real())
		})
		t.Run("virtual/"+name, func(t *testing.T) {
			must(t, tt.set(virtual(t), 991))
			equal(t, tt.get(), 991)
		})
	}
}

func TestGetgroups(t *testing.T) {
	t.Run("os", func(t *testing.T) {
		gooswrap.ToOs()
		want, err := oos.Getgroups()
		must(t, err)
		got, err := os.Getgroups()
		must(t, err)
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("virtual", func(t *testing.T) {
		must(t, virtual(t).SetGroups([]int{994}))
		got, err := os.Getgroups()
		must(t, err)
		if !slices.Equal(got, []int{994}) {
			t.Errorf("got %v, want [994]", got)
		}
	})
}

func TestGetwd(t *testing.T) {
	t.Run("os", func(t *testing.T) {
		gooswrap.ToOs()
		want, err := oos.Getwd()
		must(t, err)
		got, err := os.Getwd()
		must(t, err)
		equal(t, got, want)
	})
	t.Run("virtual", func(t *testing.T) {
		virtual(t)
		got, err := os.Getwd()
		must(t, err)
		equal(t, got, "/")
	})
}

func TestHostname(t *testing.T) {
	t.Run("os", func(t *testing.T) {
		gooswrap.ToOs()
		want, err := oos.Hostname()
		must(t, err)
		got, err := os.Hostname()
		must(t, err)
		equal(t, got, want)
	})
	t.Run("virtual", func(t *testing.T) {
		virtual(t)
		got, err := os.Hostname()
		must(t, err)
		equal(t, got, "virtual")
	})
}

// Args was never set.
func TestArgs(t *testing.T) {
	if !slices.Equal(os.Args, oos.Args) {
		t.Errorf("got %v, want %v", os.Args, oos.Args)
	}
}
