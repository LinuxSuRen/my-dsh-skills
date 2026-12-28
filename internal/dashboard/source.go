// Package dashboard implements the local web UI that lists the skills
// found in every known skill directory and moves them between the
// active directory and a backup directory when they are disabled.
package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	skills "github.com/linuxsuren/my-dsh-skills"
)

// Source is one skill directory the dashboard browses. Built-in skills
// come from the binary itself and are read-only; every other source is
// a directory on disk.
type Source struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Path       string `json:"path"`
	BackupPath string `json:"backupPath"`
	Writable   bool   `json:"writable"`
	Builtin    bool   `json:"builtin"`
	Exists     bool   `json:"exists"`
}

// BuiltinSourceID is the identifier of the embedded skill source.
const BuiltinSourceID = "builtin"

const backupSuffix = ".disabled"

// DefaultSources returns the embedded skill source followed by the
// well-known tool directories and any extra directories supplied by the
// user. Duplicate directories are collapsed, keeping the first source.
func DefaultSources(home string, extraDirs []string) ([]Source, error) {
	sources := []Source{{
		ID:      BuiltinSourceID,
		Label:   "内置技能",
		Builtin: true,
		Exists:  true,
	}}

	labels := map[string]string{
		skills.ToolAgents:   "Agent Skills（共享）",
		skills.ToolDSH:      "DSH",
		skills.ToolOpenCode: "OpenCode",
		skills.ToolCodex:    "Codex",
	}
	seen := make(map[string]bool)
	for _, tool := range []string{skills.ToolAgents, skills.ToolDSH, skills.ToolOpenCode, skills.ToolCodex} {
		dir, err := skills.TargetDirIn(home, tool)
		if err != nil {
			return nil, err
		}
		dir = filepath.Clean(dir)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		sources = append(sources, localSource(tool, labels[tool], dir))
	}

	for i, dir := range extraDirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, fmt.Errorf("resolve extra skill directory %q: %w", dir, err)
		}
		abs = filepath.Clean(abs)
		if seen[abs] {
			continue
		}
		seen[abs] = true
		sources = append(sources, localSource(
			fmt.Sprintf("custom-%d", i+1),
			fmt.Sprintf("自定义目录（%s）", filepath.Base(abs)),
			abs,
		))
	}

	return sources, nil
}

func localSource(id, label, dir string) Source {
	return Source{
		ID:         id,
		Label:      label,
		Path:       dir,
		BackupPath: dir + backupSuffix,
		Writable:   true,
		Exists:     dirExists(dir),
	}
}

func dirExists(dir string) bool {
	info, err := os.Stat(dir)
	return err == nil && info.IsDir()
}
