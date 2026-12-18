package dashboard

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	skills "github.com/linuxsuren/my-dsh-skills"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func writeSkill(t *testing.T, root, name, description string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create skill dir: %v", err)
	}
	content := "---\nname: " + name + "\ndescription: " + description + "\nwhenToUse: 测试用。\n---\n\n# " + name + "\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatalf("write SKILL.md: %v", err)
	}
	return dir
}

func newTestStore(t *testing.T) (*Store, Source) {
	t.Helper()
	home := t.TempDir()
	sources, err := DefaultSources(home, nil)
	if err != nil {
		t.Fatalf("DefaultSources: %v", err)
	}
	var agents Source
	for _, src := range sources {
		if src.ID == "agents" {
			agents = src
		}
	}
	if agents.Path == "" {
		t.Fatal("agents source missing")
	}
	if err := os.MkdirAll(agents.Path, 0o755); err != nil {
		t.Fatalf("create agents dir: %v", err)
	}
	return NewStore(sources, skills.FS(), testLogger()), agents
}

func findSkill(t *testing.T, state State, sourceID, name string) Skill {
	t.Helper()
	for _, skill := range state.Skills {
		if skill.SourceID == sourceID && skill.Name == name {
			return skill
		}
	}
	t.Fatalf("skill %q in source %q not found", name, sourceID)
	return Skill{}
}

func TestStateListsEnabledDisabledAndBuiltin(t *testing.T) {
	store, agents := newTestStore(t)
	writeSkill(t, agents.Path, "alpha", "Alpha skill.")
	writeSkill(t, agents.Path, "beta", "Beta skill.")
	writeSkill(t, agents.Path, "arch-dev-workflow", "Installed copy.")
	writeSkill(t, agents.BackupPath, "gamma", "Gamma skill.")

	state, err := store.State()
	if err != nil {
		t.Fatalf("State: %v", err)
	}

	alpha := findSkill(t, state, "agents", "alpha")
	if alpha.Status != StatusEnabled || alpha.Description != "Alpha skill." {
		t.Errorf("unexpected alpha: %+v", alpha)
	}
	gamma := findSkill(t, state, "agents", "gamma")
	if gamma.Status != StatusDisabled {
		t.Errorf("gamma status = %q, want disabled", gamma.Status)
	}
	if gamma.Path != filepath.Join(agents.BackupPath, "gamma") {
		t.Errorf("gamma path = %q", gamma.Path)
	}
	if state.Stats.Enabled != 3 || state.Stats.Disabled != 1 {
		t.Errorf("unexpected stats: %+v", state.Stats)
	}
	builtin, err := skills.All()
	if err != nil {
		t.Fatalf("skills.All: %v", err)
	}
	if state.Stats.Builtin != len(builtin) {
		t.Errorf("builtin count = %d, want %d", state.Stats.Builtin, len(builtin))
	}
	if state.Stats.Sources != 1 {
		t.Errorf("source count = %d, want 1", state.Stats.Sources)
	}

	beta := findSkill(t, state, "agents", "beta")
	if beta.InstalledIn != nil {
		t.Errorf("local skill should not carry installedIn: %+v", beta.InstalledIn)
	}
	builtinInstalled := findSkill(t, state, BuiltinSourceID, "arch-dev-workflow")
	if len(builtinInstalled.InstalledIn) != 1 || builtinInstalled.InstalledIn[0] != "agents" {
		t.Errorf("builtin installedIn = %v", builtinInstalled.InstalledIn)
	}
}

func TestSetEnabledMovesDirectoryToBackup(t *testing.T) {
	store, agents := newTestStore(t)
	source := writeSkill(t, agents.Path, "alpha", "Alpha skill.")

	state, err := store.SetEnabled("agents", "alpha", false)
	if err != nil {
		t.Fatalf("disable: %v", err)
	}
	if _, err := os.Stat(source); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("skill still in the active directory: %v", err)
	}
	backup := filepath.Join(agents.BackupPath, "alpha")
	if info, err := os.Stat(filepath.Join(backup, "SKILL.md")); err != nil || info.IsDir() {
		t.Fatalf("skill not moved to backup: %v", err)
	}
	if skill := findSkill(t, state, "agents", "alpha"); skill.Status != StatusDisabled {
		t.Errorf("status = %q, want disabled", skill.Status)
	}

	// Disabling an already disabled skill is idempotent.
	if _, err := store.SetEnabled("agents", "alpha", false); err != nil {
		t.Fatalf("disable twice: %v", err)
	}

	state, err = store.SetEnabled("agents", "alpha", true)
	if err != nil {
		t.Fatalf("enable: %v", err)
	}
	if _, err := os.Stat(filepath.Join(source, "SKILL.md")); err != nil {
		t.Errorf("skill not restored: %v", err)
	}
	if _, err := os.Stat(backup); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("backup still present: %v", err)
	}
	if skill := findSkill(t, state, "agents", "alpha"); skill.Status != StatusEnabled {
		t.Errorf("status = %q, want enabled", skill.Status)
	}
}

func TestSetEnabledRejectsBuiltinAndUnknownSource(t *testing.T) {
	store, _ := newTestStore(t)

	_, err := store.SetEnabled(BuiltinSourceID, "arch-dev-workflow", false)
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Code != CodeReadOnly {
		t.Fatalf("builtin disable error = %v, want read_only", err)
	}

	_, err = store.SetEnabled("nope", "alpha", false)
	if !errors.As(err, &apiErr) || apiErr.Code != CodeNotFound {
		t.Fatalf("unknown source error = %v, want not_found", err)
	}
}

func TestSetEnabledConflictWhenTargetExists(t *testing.T) {
	store, agents := newTestStore(t)
	writeSkill(t, agents.BackupPath, "alpha", "Old copy.")
	// A leftover directory without SKILL.md is invisible to the scan but
	// still occupies the target name.
	if err := os.MkdirAll(filepath.Join(agents.Path, "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Reinstalling while the disabled copy still exists must not clobber it.
	_, err := store.SetEnabled("agents", "alpha", true)
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Code != CodeConflict {
		t.Fatalf("enable conflict error = %v, want conflict", err)
	}
}

func TestDisableReplacesStaleBackup(t *testing.T) {
	store, agents := newTestStore(t)
	writeSkill(t, agents.BackupPath, "alpha", "Stale copy.")
	writeSkill(t, agents.Path, "alpha", "Fresh copy.")

	state, err := store.SetEnabled("agents", "alpha", false)
	if err != nil {
		t.Fatalf("disable: %v", err)
	}
	if skill := findSkill(t, state, "agents", "alpha"); skill.Status != StatusDisabled || skill.Description != "Fresh copy." {
		t.Errorf("unexpected skill after replace: %+v", skill)
	}
}

func TestScanReportsInvalidFrontmatterAndNameMismatch(t *testing.T) {
	store, agents := newTestStore(t)

	bad := filepath.Join(agents.Path, "broken")
	if err := os.MkdirAll(bad, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bad, "SKILL.md"), []byte("no frontmatter"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeSkill(t, agents.Path, "renamed-dir", "Mismatch.")
	renameTo := filepath.Join(agents.Path, "renamed-dir", "SKILL.md")
	content, err := os.ReadFile(renameTo)
	if err != nil {
		t.Fatal(err)
	}
	content = []byte(strings.Replace(string(content), "name: renamed-dir", "name: other-name", 1))
	if err := os.WriteFile(renameTo, content, 0o644); err != nil {
		t.Fatal(err)
	}

	state, err := store.State()
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if skill := findSkill(t, state, "agents", "broken"); skill.Error == "" {
		t.Error("broken skill should carry an error")
	}
	if skill := findSkill(t, state, "agents", "renamed-dir"); !strings.Contains(skill.Error, "name") {
		t.Errorf("name mismatch error = %q", skill.Error)
	}
}

func TestScanFollowsSymlinkedSkillDirectory(t *testing.T) {
	store, agents := newTestStore(t)
	target := writeSkill(t, t.TempDir(), "linked", "Linked skill.")
	if err := os.Symlink(target, filepath.Join(agents.Path, "linked")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	state, err := store.State()
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	skill := findSkill(t, state, "agents", "linked")
	if !skill.Symlink {
		t.Error("symlinked skill was not reported as a symlink")
	}
	if skill.Status != StatusEnabled {
		t.Errorf("status = %q", skill.Status)
	}
}

func TestContent(t *testing.T) {
	store, agents := newTestStore(t)
	writeSkill(t, agents.Path, "alpha", "Alpha skill.")

	content, err := store.Content("agents", "alpha", StatusEnabled)
	if err != nil {
		t.Fatalf("Content: %v", err)
	}
	if !strings.Contains(content, "Alpha skill.") {
		t.Errorf("unexpected content: %q", content)
	}

	builtin, err := store.Content(BuiltinSourceID, "arch-dev-workflow", StatusBuiltin)
	if err != nil {
		t.Fatalf("builtin Content: %v", err)
	}
	if !strings.Contains(builtin, "arch-dev-workflow") {
		t.Errorf("unexpected embedded content")
	}

	if _, err := store.Content("agents", "../etc", StatusEnabled); !errors.As(err, new(*Error)) {
		t.Fatalf("path traversal error = %v", err)
	}
}
