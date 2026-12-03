package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/gastownhall/gascity/internal/config"
)

// PortHarbour po-bvtt (2026-12-03): every rig-scoped bd call of one gc ready
// reloaded the whole city config to name its scope; on a 20-rig city that was
// ~30 loads and 3.8 s of an 11 s command.
func TestProviderScopeOwnershipKeyLoadsTheCityOnceWhileUnchanged(t *testing.T) {
	city := t.TempDir()
	if err := os.MkdirAll(filepath.Join(city, ".gc"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(city, "city.toml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("[[rigs]]\nname = \"alpha\"\npath = \"rigs/alpha\"\n")
	loads := 0
	orig := providerScopeOwnershipLoadConfig
	providerScopeOwnershipLoadConfig = func(path string, w ...io.Writer) (*config.City, error) {
		loads++
		return orig(path, w...)
	}
	t.Cleanup(func() {
		providerScopeOwnershipLoadConfig = orig
		providerScopeOwnershipRigsMu.Lock()
		delete(providerScopeOwnershipRigsCache, city)
		providerScopeOwnershipRigsMu.Unlock()
	})
	rigDir := filepath.Join(city, "rigs", "alpha")
	for i := 0; i < 5; i++ {
		if got := providerScopeOwnershipKey(city, rigDir); got != "rig:alpha" {
			t.Fatalf("key = %q, want rig:alpha", got)
		}
	}
	if loads != 1 {
		t.Fatalf("city config loaded %d times for 5 keys, want 1", loads)
	}
	// A changed city.toml is seen at once (size differs).
	write("[[rigs]]\nname = \"beta\"\npath = \"rigs/alpha\"\n\n")
	if got := providerScopeOwnershipKey(city, rigDir); got != "rig:beta" {
		t.Fatalf("after rename key = %q, want rig:beta", got)
	}
	if loads != 2 {
		t.Fatalf("city config loaded %d times after a change, want 2", loads)
	}
	other := filepath.Join(city, "elsewhere")
	if got, want := providerScopeOwnershipKey(city, other), "path:"+normalizePathForCompare(other); got != want {
		t.Fatalf("unbound path key = %q, want %q", got, want)
	}
}
