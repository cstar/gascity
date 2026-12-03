package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/gastownhall/gascity/internal/beads"
	"github.com/gastownhall/gascity/internal/config"
)

// PortHarbour po-bvtt (2026-12-03): both bd binary resolvers loaded the whole
// city config on every bd call to read workspace.env (~2 s of one gc ready).
func TestWorkspaceEnvForBdLoadsTheCityOnceWhileUnchanged(t *testing.T) {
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
	write("[workspace]\nname = \"c\"\n\n[workspace.env]\nGC_TEST_MARK = \"one\"\n")
	loads := 0
	orig := workspaceEnvForBdLoadConfig
	workspaceEnvForBdLoadConfig = func(path string, w ...io.Writer) (*config.City, error) {
		loads++
		return orig(path, w...)
	}
	t.Cleanup(func() {
		workspaceEnvForBdLoadConfig = orig
		workspaceEnvForBdMu.Lock()
		delete(workspaceEnvForBdCache, city)
		workspaceEnvForBdMu.Unlock()
	})
	for i := 0; i < 4; i++ {
		if _, err := workspacePinnedBdBinaryOptional(city); err != nil {
			t.Fatalf("optional resolver: %v", err)
		}
		env, err := workspaceEnvForBd(city)
		if err != nil || env["GC_TEST_MARK"] != "one" {
			t.Fatalf("env = %v, %v", env, err)
		}
	}
	if loads != 1 {
		t.Fatalf("city config loaded %d times, want 1", loads)
	}
	write("[workspace]\nname = \"c\"\n\n[workspace.env]\nGC_TEST_MARK = \"two!\"\n")
	if env, _ := workspaceEnvForBd(city); env["GC_TEST_MARK"] != "two!" {
		t.Fatalf("after change env = %v, want GC_TEST_MARK=two!", env)
	}
	if loads != 2 {
		t.Fatalf("city config loaded %d times after a change, want 2", loads)
	}
}

// openStandaloneRigStores already holds the city config; each rig open
// reloaded it (~1.3 s of one gc ready on a 20-rig city).
func TestOpenStandaloneRigStoresPassesItsConfig(t *testing.T) {
	cfg := &config.City{Rigs: []config.Rig{{Name: "a", Path: "/r/a"}, {Name: "b", Path: "/r/b"}, {Name: "unbound"}}}
	var seen []*config.City
	orig := openStandaloneRigStore
	openStandaloneRigStore = func(storePath, cityPath string, c *config.City) (beads.Store, error) {
		seen = append(seen, c)
		return beads.NewMemStore(), nil
	}
	t.Cleanup(func() { openStandaloneRigStore = orig })
	stores, failures := openStandaloneRigStores(cfg, "/city")
	if len(failures) != 0 || len(stores) != 2 {
		t.Fatalf("stores=%d failures=%v", len(stores), failures)
	}
	for _, c := range seen {
		if c != cfg {
			t.Fatalf("rig store opened with %p, want the caller's config %p", c, cfg)
		}
	}
}
