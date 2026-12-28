package os_test

import (
	"testing"

	"github.com/kwitsch/gooswrap"
)

func virtual(t *testing.T) *gooswrap.VirtualData {
	t.Helper()
	gooswrap.NewVirtual()
	t.Cleanup(gooswrap.ToOs)
	return gooswrap.Wrapper.Virtual
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func equal[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
