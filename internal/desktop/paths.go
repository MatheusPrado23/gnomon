package desktop

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	// dbPathEnv overrides the database path (useful in development).
	dbPathEnv  = "GNOMON_BD"
	appDirName = "Gnomon"
	dbFileName = "gnomon.db"
	// LogFileName is the name of the app log, kept next to the database.
	LogFileName = "gnomon.log"

	// Names used before the app was renamed from Apontador to Gnomon.
	legacyAppDirName  = "Apontador"
	legacyDBFileName  = "apontador.db"
	legacyLogFileName = "apontador.log"
)

// ErrLegacyDataNotMoved reports that the data folder of the old Apontador
// could not be renamed to Gnomon (on Windows, an old Apontador still running
// keeps it open). PrepareDatabasePath then returns the database path inside
// the old folder, and the move is tried again on the next start.
var ErrLegacyDataNotMoved = errors.New("legacy data folder not moved")

// ResolveDatabasePath returns the path of the SQLite database
// (docs/arquitetura.md §6): the value of GNOMON_BD when it is set and not
// blank, otherwise <userConfigDir>/Gnomon/gnomon.db (on Windows,
// %APPDATA%\Gnomon\gnomon.db). getenv and userConfigDir are os.Getenv and
// os.UserConfigDir in production.
func ResolveDatabasePath(getenv func(string) string, userConfigDir func() (string, error)) (string, error) {
	if p, ok := databaseOverride(getenv); ok {
		return p, nil
	}
	dir, err := userConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve database path: %w", err)
	}
	return filepath.Join(dir, appDirName, dbFileName), nil
}

// PrepareDatabasePath resolves the database path like ResolveDatabasePath and,
// for the default path, first brings over the data of the old Apontador:
//
//   - <cfg>/Apontador becomes <cfg>/Gnomon when only the old folder exists;
//   - inside <cfg>/Gnomon, apontador.db and its -wal and -shm files become
//     gnomon.db*, unless gnomon.db already exists; the database file goes
//     last, because SQLite finds the WAL by the database name, so a stop
//     halfway leaves gnomon.db missing and the next start finishes the job;
//   - apontador.log becomes gnomon.log, unless gnomon.log already exists.
//
// Nothing is created and no existing file is overwritten. When the folder
// cannot be renamed, the path inside the old folder is returned with an error
// wrapping ErrLegacyDataNotMoved: the app can run on it. Any other error is
// returned with an empty path. With GNOMON_BD set there is no migration.
// rename is os.Rename in production.
func PrepareDatabasePath(getenv func(string) string, userConfigDir func() (string, error), rename func(oldpath, newpath string) error) (string, error) {
	if p, ok := databaseOverride(getenv); ok {
		return p, nil
	}
	cfg, err := userConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve database path: %w", err)
	}
	dir := filepath.Join(cfg, appDirName)
	legacyDir := filepath.Join(cfg, legacyAppDirName)

	if missing(dir) && isDir(legacyDir) {
		if err := rename(legacyDir, dir); err != nil {
			return filepath.Join(legacyDir, legacyDBFileName), fmt.Errorf("%w: %w", ErrLegacyDataNotMoved, err)
		}
	}
	if err := renameLegacyFiles(dir, rename); err != nil {
		return "", fmt.Errorf("rename legacy data files: %w", err)
	}
	return filepath.Join(dir, dbFileName), nil
}

// renameLegacyFiles gives the files in dir their new names.
func renameLegacyFiles(dir string, rename func(oldpath, newpath string) error) error {
	if missing(filepath.Join(dir, dbFileName)) && present(filepath.Join(dir, legacyDBFileName)) {
		for _, suffix := range []string{"-wal", "-shm", ""} {
			err := renameIfFree(rename, filepath.Join(dir, legacyDBFileName+suffix), filepath.Join(dir, dbFileName+suffix))
			if err != nil {
				return err
			}
		}
	}
	return renameIfFree(rename, filepath.Join(dir, legacyLogFileName), filepath.Join(dir, LogFileName))
}

// renameIfFree renames oldpath to newpath when oldpath exists and newpath
// does not.
func renameIfFree(rename func(oldpath, newpath string) error, oldpath, newpath string) error {
	if !present(oldpath) || !missing(newpath) {
		return nil
	}
	return rename(oldpath, newpath)
}

// databaseOverride returns GNOMON_BD when it is set and not blank.
func databaseOverride(getenv func(string) string) (string, bool) {
	p := getenv(dbPathEnv)
	return p, strings.TrimSpace(p) != ""
}

// missing reports whether nothing exists at p. An unreadable path is not
// missing, so it is never overwritten.
func missing(p string) bool {
	_, err := os.Lstat(p)
	return errors.Is(err, fs.ErrNotExist)
}

// present reports whether something exists at p.
func present(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func isDir(p string) bool {
	info, err := os.Lstat(p)
	return err == nil && info.IsDir()
}
