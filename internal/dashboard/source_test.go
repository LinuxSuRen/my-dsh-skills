package dashboard

import (
	"path/filepath"
	"testing"
)

func TestDefaultSources(t *testing.T) {
	home := t.TempDir()
	extra := filepath.Join(home, "extra-skills")
	sources, err := DefaultSources(home, []string{extra, extra, filepath.Join(home, ".agents", "skills"), ""})
	if err != nil {
		t.Fatalf("DefaultSources: %v", err)
	}

	byID := make(map[string]Source, len(sources))
	for _, src := range sources {
		byID[src.ID] = src
	}
	if !byID[BuiltinSourceID].Builtin {
		t.Error("builtin source missing")
	}
	for _, id := range []string{"agents", "dsh", "opencode", "codex"} {
		src, ok := byID[id]
		if !ok {
			t.Fatalf("source %q missing", id)
		}
		if !filepath.IsAbs(src.Path) {
			t.Errorf("source %q path is not absolute: %s", id, src.Path)
		}
		if src.BackupPath != src.Path+".disabled" {
			t.Errorf("source %q backup path = %q", id, src.BackupPath)
		}
		if !src.Writable {
			t.Errorf("source %q should be writable", id)
		}
	}

	if len(sources) != 6 {
		t.Fatalf("got %d sources, want 6", len(sources))
	}
	custom, ok := byID["custom-1"]
	if !ok {
		t.Fatal("custom source missing")
	}
	if custom.Path != extra {
		t.Fatalf("custom source path = %q, want %q", custom.Path, extra)
	}
}

func TestDefaultSourcesDeduplicatesExtraDirs(t *testing.T) {
	home := t.TempDir()
	extra := t.TempDir()
	sources, err := DefaultSources(home, []string{extra, extra})
	if err != nil {
		t.Fatalf("DefaultSources: %v", err)
	}
	var custom []Source
	for _, src := range sources {
		if src.ID == "custom-1" || src.ID == "custom-2" {
			custom = append(custom, src)
		}
	}
	if len(custom) != 1 {
		t.Fatalf("duplicate extra directory was not collapsed: %v", custom)
	}
}
