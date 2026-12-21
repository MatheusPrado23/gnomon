package desktop_test

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"apontador/internal/desktop"
)

func TestResolveDatabasePath_DefaultAndOverride(t *testing.T) {
	configDir := filepath.Join(string(filepath.Separator), "config")
	defaultPath := filepath.Join(configDir, "Gnomon", "gnomon.db")
	errNoConfigDir := errors.New("neither $XDG_CONFIG_HOME nor $HOME are defined")

	tests := []struct {
		name      string
		env       map[string]string
		configErr error
		want      string
		wantErr   error
	}{
		{name: "default", want: defaultPath},
		{name: "override", env: map[string]string{"GNOMON_BD": "/dev/gnomon-dev.db"}, want: "/dev/gnomon-dev.db"},
		{name: "override does not need the config dir", env: map[string]string{"GNOMON_BD": "/dev/gnomon-dev.db"}, configErr: errNoConfigDir, want: "/dev/gnomon-dev.db"},
		{name: "blank override is ignored", env: map[string]string{"GNOMON_BD": "  "}, want: defaultPath},
		{name: "legacy variable is ignored", env: map[string]string{"APONTADOR_DB": "/dev/apontador-dev.db"}, want: defaultPath},
		{name: "other variables are ignored", env: map[string]string{"APPDATA": "/elsewhere"}, want: defaultPath},
		{name: "config dir error propagates", configErr: errNoConfigDir, wantErr: errNoConfigDir},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(key string) string { return tt.env[key] }
			userConfigDir := func() (string, error) {
				if tt.configErr != nil {
					return "", tt.configErr
				}
				return configDir, nil
			}

			got, err := desktop.ResolveDatabasePath(getenv, userConfigDir)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ResolveDatabasePath() error = %v, want %v", err, tt.wantErr)
				}
				if got != "" {
					t.Errorf("ResolveDatabasePath() = %q with an error, want \"\"", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ResolveDatabasePath() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("ResolveDatabasePath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPrepareDatabasePath_MovesLegacyData(t *testing.T) {
	tests := []struct {
		name   string
		before map[string]string
		want   map[string]string
	}{
		{
			name: "legacy folder becomes Gnomon with renamed files",
			before: map[string]string{
				"Apontador/apontador.db":     "db",
				"Apontador/apontador.db-wal": "wal",
				"Apontador/apontador.db-shm": "shm",
				"Apontador/apontador.log":    "log",
			},
			want: map[string]string{
				"Gnomon/":              "",
				"Gnomon/gnomon.db":     "db",
				"Gnomon/gnomon.db-wal": "wal",
				"Gnomon/gnomon.db-shm": "shm",
				"Gnomon/gnomon.log":    "log",
			},
		},
		{
			name:   "legacy folder with the database only",
			before: map[string]string{"Apontador/apontador.db": "db"},
			want:   map[string]string{"Gnomon/": "", "Gnomon/gnomon.db": "db"},
		},
		{
			name: "both folders: nothing moves and the new one wins",
			before: map[string]string{
				"Apontador/apontador.db": "old",
				"Gnomon/gnomon.db":       "new",
			},
			want: map[string]string{
				"Apontador/":             "",
				"Apontador/apontador.db": "old",
				"Gnomon/":                "",
				"Gnomon/gnomon.db":       "new",
			},
		},
		{
			name:   "no folder: nothing is created",
			before: map[string]string{},
			want:   map[string]string{},
		},
		{
			// The folder and the WAL were renamed, then the app stopped before
			// the database file: the next start finishes the job.
			name: "interrupted migration finishes",
			before: map[string]string{
				"Gnomon/apontador.db":  "db",
				"Gnomon/gnomon.db-wal": "wal",
			},
			want: map[string]string{
				"Gnomon/":              "",
				"Gnomon/gnomon.db":     "db",
				"Gnomon/gnomon.db-wal": "wal",
			},
		},
		{
			name: "new files are never overwritten",
			before: map[string]string{
				"Gnomon/gnomon.db":     "new",
				"Gnomon/apontador.db":  "old",
				"Gnomon/gnomon.log":    "new log",
				"Gnomon/apontador.log": "old log",
			},
			want: map[string]string{
				"Gnomon/":              "",
				"Gnomon/gnomon.db":     "new",
				"Gnomon/apontador.db":  "old",
				"Gnomon/gnomon.log":    "new log",
				"Gnomon/apontador.log": "old log",
			},
		},
		{
			name:   "legacy name that is not a folder is left alone",
			before: map[string]string{"Apontador": "a file"},
			want:   map[string]string{"Apontador": "a file"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := t.TempDir()
			writeTree(t, cfg, tt.before)
			var targets []string
			rename := func(oldpath, newpath string) error {
				targets = append(targets, filepath.Base(newpath))
				return os.Rename(oldpath, newpath)
			}

			got, err := desktop.PrepareDatabasePath(noEnv, configDirAt(cfg), rename)
			if err != nil {
				t.Fatalf("PrepareDatabasePath() error = %v", err)
			}
			if want := filepath.Join(cfg, "Gnomon", "gnomon.db"); got != want {
				t.Errorf("PrepareDatabasePath() = %q, want %q", got, want)
			}
			if tree := readTree(t, cfg); !maps.Equal(tree, tt.want) {
				t.Errorf("files after PrepareDatabasePath() = %v, want %v", tree, tt.want)
			}
			// The database file moves last, so a stop halfway never leaves it
			// apart from its WAL under a name SQLite would not look for.
			if db := slices.Index(targets, "gnomon.db"); db >= 0 {
				for _, side := range []string{"gnomon.db-wal", "gnomon.db-shm"} {
					if i := slices.Index(targets, side); i > db {
						t.Errorf("renamed %s after gnomon.db (renames %v)", side, targets)
					}
				}
			}
		})
	}
}

func TestPrepareDatabasePath_OverrideSkipsMigration(t *testing.T) {
	cfg := t.TempDir()
	before := map[string]string{
		"Apontador/apontador.db":     "db",
		"Apontador/apontador.db-wal": "wal",
	}
	writeTree(t, cfg, before)
	override := filepath.Join(cfg, "dev", "gnomon-dev.db")
	getenv := func(key string) string {
		if key == "GNOMON_BD" {
			return override
		}
		return ""
	}
	rename := func(oldpath, newpath string) error {
		t.Errorf("rename(%q, %q) called with GNOMON_BD set", oldpath, newpath)
		return nil
	}

	got, err := desktop.PrepareDatabasePath(getenv, configDirAt(cfg), rename)
	if err != nil {
		t.Fatalf("PrepareDatabasePath() error = %v", err)
	}
	if got != override {
		t.Errorf("PrepareDatabasePath() = %q, want %q", got, override)
	}
	want := map[string]string{
		"Apontador/":                 "",
		"Apontador/apontador.db":     "db",
		"Apontador/apontador.db-wal": "wal",
	}
	if tree := readTree(t, cfg); !maps.Equal(tree, want) {
		t.Errorf("files after PrepareDatabasePath() = %v, want %v", tree, want)
	}
}

func TestPrepareDatabasePath_KeepsLegacyPathWhenMoveFails(t *testing.T) {
	cfg := t.TempDir()
	before := map[string]string{
		"Apontador/apontador.db":     "db",
		"Apontador/apontador.db-wal": "wal",
		"Apontador/apontador.log":    "log",
	}
	writeTree(t, cfg, before)
	// On Windows the folder cannot be renamed while an old Apontador keeps
	// the database open.
	errInUse := errors.New("the process cannot access the file because it is being used by another process")
	rename := func(oldpath, newpath string) error { return errInUse }

	got, err := desktop.PrepareDatabasePath(noEnv, configDirAt(cfg), rename)
	if !errors.Is(err, desktop.ErrLegacyDataNotMoved) {
		t.Fatalf("PrepareDatabasePath() error = %v, want %v", err, desktop.ErrLegacyDataNotMoved)
	}
	if want := filepath.Join(cfg, "Apontador", "apontador.db"); got != want {
		t.Errorf("PrepareDatabasePath() = %q, want %q", got, want)
	}
	want := map[string]string{
		"Apontador/":                 "",
		"Apontador/apontador.db":     "db",
		"Apontador/apontador.db-wal": "wal",
		"Apontador/apontador.log":    "log",
	}
	if tree := readTree(t, cfg); !maps.Equal(tree, want) {
		t.Errorf("files after PrepareDatabasePath() = %v, want %v", tree, want)
	}
}

func TestPrepareDatabasePath_ConfigDirErrorIsFatal(t *testing.T) {
	errNoConfigDir := errors.New("neither $XDG_CONFIG_HOME nor $HOME are defined")
	userConfigDir := func() (string, error) { return "", errNoConfigDir }

	got, err := desktop.PrepareDatabasePath(noEnv, userConfigDir, os.Rename)
	if !errors.Is(err, errNoConfigDir) {
		t.Fatalf("PrepareDatabasePath() error = %v, want %v", err, errNoConfigDir)
	}
	if errors.Is(err, desktop.ErrLegacyDataNotMoved) {
		t.Errorf("PrepareDatabasePath() error = %v, must not be %v", err, desktop.ErrLegacyDataNotMoved)
	}
	if got != "" {
		t.Errorf("PrepareDatabasePath() = %q with an error, want \"\"", got)
	}
}

func noEnv(string) string { return "" }

func configDirAt(dir string) func() (string, error) {
	return func() (string, error) { return dir, nil }
}

// writeTree creates the files of tree (slash-separated path → content) under
// root, with their parent folders.
func writeTree(t *testing.T, root string, tree map[string]string) {
	t.Helper()
	for name, content := range tree {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// readTree lists everything under root: files as slash-separated path →
// content, folders as path + "/" → "".
func readTree(t *testing.T, root string) map[string]string {
	t.Helper()
	tree := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			tree[rel+"/"] = ""
			return nil
		}
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		tree[rel] = string(content)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}
