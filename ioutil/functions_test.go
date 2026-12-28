package ioutil_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/kwitsch/gooswrap"
	"github.com/kwitsch/gooswrap/ioutil"
	"github.com/kwitsch/gooswrap/os"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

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
		gooswrap.NewVirtual()
		t.Cleanup(gooswrap.ToOs)
		must(t, os.Mkdir("/work", 0o700))
		must(t, os.Chdir("/work"))
	},
}

// The functions of this package ignored the working directory of the virtual
// mode, so that the os package did not find their files.
func TestFiles(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			must(t, ioutil.WriteFile("b", []byte("content"), 0o600))
			must(t, os.WriteFile("a", nil, 0o600))

			wd, err := os.Getwd()
			must(t, err)
			for _, name := range []string{"b", filepath.Join(wd, "b")} {
				data, err := ioutil.ReadFile(name)
				must(t, err)
				if string(data) != "content" {
					t.Errorf("%s: got %q", name, data)
				}
			}

			infos, err := ioutil.ReadDir(".")
			must(t, err)
			if len(infos) != 2 || infos[0].Name() != "a" || infos[1].Name() != "b" {
				t.Errorf("got %v, want a and b", infos)
			}
			if _, err := ioutil.ReadDir("missing"); !os.IsNotExist(err) {
				t.Errorf("got error %v, want ErrNotExist", err)
			}
		})
	}
}

func TestTemp(t *testing.T) {
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			enter(t)
			must(t, os.Mkdir("tmp", 0o700))

			file, err := ioutil.TempFile("tmp", "a*.txt")
			must(t, err)
			must(t, file.Close())
			// "*" was kept in the name of the directory.
			dir, err := ioutil.TempDir("tmp", "a*.txt")
			must(t, err)

			infos, err := ioutil.ReadDir("tmp")
			must(t, err)
			if len(infos) != 2 {
				t.Fatalf("got %d entries, want 2", len(infos))
			}
			for _, name := range []string{file.Name(), dir} {
				base := filepath.Base(name)
				if !strings.HasPrefix(base, "a") || !strings.HasSuffix(base, ".txt") || strings.Contains(base, "*") {
					t.Errorf("got %q", base)
				}
			}
		})
	}
}

func TestTempDefaultDirectory(t *testing.T) {
	gooswrap.NewVirtual()
	t.Cleanup(gooswrap.ToOs)
	file, err := ioutil.TempFile("", "a")
	must(t, err)
	dir, err := ioutil.TempDir("", "a")
	must(t, err)
	for _, name := range []string{file.Name(), dir} {
		if filepath.Dir(name) != gooswrap.VirtualTempDir {
			t.Errorf("got %q, want it in %s", name, gooswrap.VirtualTempDir)
		}
	}
}

func TestReaders(t *testing.T) {
	r := ioutil.NopCloser(strings.NewReader("content"))
	data, err := ioutil.ReadAll(r)
	must(t, err)
	must(t, r.Close())
	if string(data) != "content" {
		t.Errorf("got %q", data)
	}
	_, err = ioutil.Discard.Write(data)
	must(t, err)
}
