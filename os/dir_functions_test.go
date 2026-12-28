package os_test

import (
	oos "os"
	"testing"

	"github.com/kwitsch/gooswrap"
	"github.com/kwitsch/gooswrap/os"
)

func TestDirectories(t *testing.T) {
	tempDir := func(f func() string) func() (string, error) {
		return func() (string, error) { return f(), nil }
	}
	for name, tt := range map[string]struct {
		get, real func() (string, error)
		virtual   string
	}{
		"TempDir":       {tempDir(os.TempDir), tempDir(oos.TempDir), gooswrap.VirtualTempDir},
		"UserCacheDir":  {os.UserCacheDir, oos.UserCacheDir, gooswrap.VirtualUserCacheDir},
		"UserConfigDir": {os.UserConfigDir, oos.UserConfigDir, gooswrap.VirtualUserConfigDir},
		"UserHomeDir":   {os.UserHomeDir, oos.UserHomeDir, gooswrap.VirtualUserHomeDir},
	} {
		t.Run("os/"+name, func(t *testing.T) {
			gooswrap.ToOs()
			want, wantErr := tt.real()
			got, err := tt.get()
			equal(t, got, want)
			equal(t, err == nil, wantErr == nil)
		})
		t.Run("virtual/"+name, func(t *testing.T) {
			virtual(t)
			got, err := tt.get()
			must(t, err)
			equal(t, got, tt.virtual)
		})
	}
}
