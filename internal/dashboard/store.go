package dashboard

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	skills "github.com/linuxsuren/my-dsh-skills"
)

// Skill statuses reported to the dashboard.
const (
	StatusEnabled  = "enabled"
	StatusDisabled = "disabled"
	StatusBuiltin  = "builtin"
)

// Skill is one skill entry shown in the dashboard. Name is the
// directory name, which is also the identifier used by the API.
type Skill struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	WhenToUse   string   `json:"whenToUse,omitempty"`
	SourceID    string   `json:"sourceId"`
	SourceLabel string   `json:"sourceLabel"`
	Path        string   `json:"path"`
	Status      string   `json:"status"`
	ReadOnly    bool     `json:"readOnly"`
	Error       string   `json:"error,omitempty"`
	Symlink     bool     `json:"symlink,omitempty"`
	ModTime     string   `json:"modTime,omitempty"`
	InstalledIn []string `json:"installedIn,omitempty"`
}

// Stats summarizes the current state.
type Stats struct {
	Enabled  int `json:"enabled"`
	Disabled int `json:"disabled"`
	Builtin  int `json:"builtin"`
	Sources  int `json:"sources"`
}

// State is the full payload served to the dashboard.
type State struct {
	Sources []Source `json:"sources"`
	Skills  []Skill  `json:"skills"`
	Stats   Stats    `json:"stats"`
}

// Store reads and mutates skill directories. A mutex serializes scans
// and mutations so the API never observes a half-moved directory.
type Store struct {
	mu      sync.Mutex
	sources []Source
	builtin fs.FS
	logger  *slog.Logger
}

// NewStore creates a store for the given sources. builtin must be the
// embedded skills filesystem rooted at the skills directory.
func NewStore(sources []Source, builtin fs.FS, logger *slog.Logger) *Store {
	if logger == nil {
		logger = slog.Default()
	}
	return &Store{sources: sources, builtin: builtin, logger: logger}
}

// State scans every source and returns the current dashboard state.
func (s *Store) State() (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state()
}

func (s *Store) state() (State, error) {
	state := State{Sources: make([]Source, 0, len(s.sources))}
	localSkills := make([]Skill, 0, 32)
	installedIn := make(map[string][]string)

	for _, src := range s.sources {
		if src.Builtin {
			state.Sources = append(state.Sources, src)
			continue
		}
		current := src
		current.Exists = dirExists(src.Path)
		state.Sources = append(state.Sources, current)
		if current.Exists {
			state.Stats.Sources++
		}

		enabled, err := s.scanDir(src, src.Path, StatusEnabled)
		if err != nil {
			return State{}, err
		}
		disabled, err := s.scanDir(src, src.BackupPath, StatusDisabled)
		if err != nil {
			return State{}, err
		}
		localSkills = append(localSkills, enabled...)
		localSkills = append(localSkills, disabled...)
		for _, skill := range enabled {
			installedIn[skill.Name] = append(installedIn[skill.Name], src.ID)
		}
	}

	builtinSkills, err := s.scanBuiltin(installedIn)
	if err != nil {
		return State{}, err
	}

	all := make([]Skill, 0, len(builtinSkills)+len(localSkills))
	all = append(all, localSkills...)
	all = append(all, builtinSkills...)
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Name != all[j].Name {
			return all[i].Name < all[j].Name
		}
		return all[i].SourceID < all[j].SourceID
	})

	state.Skills = all
	state.Stats.Builtin = len(builtinSkills)
	for _, skill := range all {
		switch skill.Status {
		case StatusEnabled:
			state.Stats.Enabled++
		case StatusDisabled:
			state.Stats.Disabled++
		}
	}
	return state, nil
}

func (s *Store) scanDir(src Source, dir, status string) ([]Skill, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		s.logger.Error("read skill directory", "dir", dir, "error", err)
		return nil, internalError(err)
	}

	skillsOut := make([]Skill, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if name == "" || strings.HasPrefix(name, ".") {
			continue
		}
		full := filepath.Join(dir, name)
		dirInfo, err := os.Stat(full)
		if err != nil || !dirInfo.IsDir() {
			continue
		}
		skillFile := filepath.Join(full, "SKILL.md")
		data, err := os.ReadFile(skillFile)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			s.logger.Warn("skip unreadable skill", "path", skillFile, "error", err)
			continue
		}
		fileInfo, err := os.Stat(skillFile)
		if err != nil {
			s.logger.Warn("skip unreadable skill", "path", skillFile, "error", err)
			continue
		}

		skill := Skill{
			Name:        name,
			SourceID:    src.ID,
			SourceLabel: src.Label,
			Path:        full,
			Status:      status,
			ReadOnly:    !src.Writable,
			Symlink:     entry.Type()&fs.ModeSymlink != 0,
			ModTime:     fileInfo.ModTime().UTC().Format(time.RFC3339),
		}
		meta, parseErr := skills.ParseFrontmatter(data)
		if parseErr != nil {
			s.logger.Warn("invalid skill frontmatter", "path", skillFile, "error", parseErr)
			skill.Error = "SKILL.md 的 frontmatter 无效"
		} else {
			skill.Description = meta.Description
			skill.WhenToUse = meta.WhenToUse
			if meta.Name != name {
				skill.Error = "frontmatter 中的 name 与目录名不一致"
			}
		}
		skillsOut = append(skillsOut, skill)
	}
	return skillsOut, nil
}

func (s *Store) scanBuiltin(installedIn map[string][]string) ([]Skill, error) {
	entries, err := fs.ReadDir(s.builtin, ".")
	if err != nil {
		s.logger.Error("read embedded skills", "error", err)
		return nil, internalError(err)
	}

	skillsOut := make([]Skill, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		data, err := fs.ReadFile(s.builtin, name+"/SKILL.md")
		if err != nil {
			s.logger.Warn("skip unreadable embedded skill", "name", name, "error", err)
			continue
		}
		skill := Skill{
			Name:        name,
			SourceID:    BuiltinSourceID,
			SourceLabel: "内置技能",
			Status:      StatusBuiltin,
			ReadOnly:    true,
		}
		meta, parseErr := skills.ParseFrontmatter(data)
		if parseErr != nil {
			s.logger.Warn("invalid embedded skill frontmatter", "name", name, "error", parseErr)
			skill.Error = "SKILL.md 的 frontmatter 无效"
		} else {
			skill.Description = meta.Description
			skill.WhenToUse = meta.WhenToUse
		}
		if ids := installedIn[name]; len(ids) > 0 {
			skill.InstalledIn = ids
		}
		skillsOut = append(skillsOut, skill)
	}
	return skillsOut, nil
}

// SetEnabled enables or disables a skill by moving its directory
// between the source directory and the backup directory. Disabling an
// already disabled skill or enabling an enabled one is a no-op so the
// API stays idempotent.
func (s *Store) SetEnabled(sourceID, name string, enabled bool) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	src, ok := s.findSource(sourceID)
	if !ok {
		return State{}, notFoundError()
	}
	if src.Builtin || !src.Writable {
		return State{}, readOnlyError()
	}

	state, err := s.state()
	if err != nil {
		return State{}, err
	}

	currentStatus, wantedStatus := StatusEnabled, StatusDisabled
	to := filepath.Join(src.BackupPath, name)
	if enabled {
		currentStatus, wantedStatus = StatusDisabled, StatusEnabled
		to = filepath.Join(src.Path, name)
	}

	var current *Skill
	alreadyWanted := false
	for i := range state.Skills {
		skill := &state.Skills[i]
		if skill.SourceID != sourceID || skill.Name != name {
			continue
		}
		switch skill.Status {
		case wantedStatus:
			alreadyWanted = true
		case currentStatus:
			current = skill
		}
	}
	if current == nil {
		if alreadyWanted {
			return state, nil
		}
		return State{}, notFoundError()
	}

	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		s.logger.Error("create skill directory", "dir", filepath.Dir(to), "error", err)
		return State{}, internalError(err)
	}
	if enabled {
		if _, err := os.Lstat(to); err == nil {
			return State{}, conflictError()
		} else if !errors.Is(err, fs.ErrNotExist) {
			s.logger.Error("inspect skill target", "path", to, "error", err)
			return State{}, internalError(err)
		}
	} else if err := os.RemoveAll(to); err != nil {
		// A previous backup of the same skill is replaced by the newly
		// disabled version; the old copy is stale by definition.
		s.logger.Error("replace previous skill backup", "path", to, "error", err)
		return State{}, internalError(err)
	}
	if err := os.Rename(current.Path, to); err != nil {
		s.logger.Error("move skill directory", "from", current.Path, "to", to, "error", err)
		return State{}, internalError(err)
	}

	action := "enable"
	if !enabled {
		action = "disable"
	}
	s.logger.Info("skill state changed", "action", action, "skill", name, "source", sourceID, "from", current.Path, "to", to)

	return s.state()
}

// Content returns the raw SKILL.md of one skill entry.
func (s *Store) Content(sourceID, name, status string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := s.state()
	if err != nil {
		return "", err
	}
	for _, skill := range state.Skills {
		if skill.SourceID != sourceID || skill.Name != name || skill.Status != status {
			continue
		}
		var data []byte
		if skill.SourceID == BuiltinSourceID {
			data, err = fs.ReadFile(s.builtin, name+"/SKILL.md")
		} else {
			data, err = os.ReadFile(filepath.Join(skill.Path, "SKILL.md"))
		}
		if err != nil {
			s.logger.Error("read skill content", "skill", name, "source", sourceID, "error", err)
			return "", internalError(err)
		}
		return string(data), nil
	}
	return "", notFoundError()
}

func (s *Store) findSource(id string) (Source, bool) {
	for _, src := range s.sources {
		if src.ID == id {
			return src, true
		}
	}
	return Source{}, false
}
