package os_test

import (
	oos "os"
	"slices"
	"strings"
	"testing"

	"github.com/kwitsch/gooswrap"
	"github.com/kwitsch/gooswrap/os"
)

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

func TestEnvironment(t *testing.T) {
	for mode, prepare := range map[string]func(t *testing.T){
		"os": func(t *testing.T) {
			t.Helper()
			gooswrap.ToOs()
			restoreEnv(t)
			must(t, oos.Setenv("tk1", "tv1"))
		},
		"virtual": func(t *testing.T) {
			t.Helper()
			virtual(t).Env["tk1"] = "tv1"
		},
	} {
		// lookup reads around the function under test.
		lookup := func(key string) (string, bool) {
			if mode == "os" {
				return oos.LookupEnv(key)
			}
			value, ok := gooswrap.Wrapper.Virtual.Env[key]
			return value, ok
		}
		t.Run(mode+"/"+"Clearenv", func(t *testing.T) {
			prepare(t)
			equal(t, len(os.Environ()) > 0, true)
			os.Clearenv()
			equal(t, len(os.Environ()), 0)
			_, ok := lookup("tk1")
			equal(t, ok, false)
		})
		t.Run(mode+"/"+"Environ", func(t *testing.T) {
			prepare(t)
			equal(t, slices.Contains(os.Environ(), "tk1=tv1"), true)
		})
		t.Run(mode+"/"+"ExpandEnv", func(t *testing.T) {
			prepare(t)
			equal(t, os.ExpandEnv("$tk1 ${tk1}"), "tv1 tv1")
		})
		t.Run(mode+"/"+"Getenv", func(t *testing.T) {
			prepare(t)
			equal(t, os.Getenv("tk1"), "tv1")
			equal(t, os.Getenv("tk2"), "")
		})
		t.Run(mode+"/"+"LookupEnv", func(t *testing.T) {
			prepare(t)
			value, ok := os.LookupEnv("tk1")
			equal(t, ok, true)
			equal(t, value, "tv1")
			_, ok = os.LookupEnv("tk2")
			equal(t, ok, false)
		})
		t.Run(mode+"/"+"Setenv", func(t *testing.T) {
			prepare(t)
			must(t, os.Setenv("tk2", "tv2"))
			value, ok := lookup("tk2")
			equal(t, ok, true)
			equal(t, value, "tv2")
		})
		t.Run(mode+"/"+"Unsetenv", func(t *testing.T) {
			prepare(t)
			must(t, os.Unsetenv("tk1"))
			_, ok := lookup("tk1")
			equal(t, ok, false)
		})
	}
}

func TestVirtualEnvironmentLeavesTheProcessAlone(t *testing.T) {
	restoreEnv(t)
	virtual(t)
	must(t, os.Setenv("tk3", "tv3"))
	_, ok := oos.LookupEnv("tk3")
	equal(t, ok, false)
	os.Clearenv()
	equal(t, len(oos.Environ()) > 0, true)
}
