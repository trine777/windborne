package migrations

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

type File struct {
	Version string
	Name    string
	Dir     string
	Path    string
}

type Pair struct {
	Version string
	Up      File
	Down    File
}

func ListPairs(fsys fs.FS, dir string) ([]Pair, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	ups := map[string]File{}
	downs := map[string]File{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		version, direction, ok := parse(name)
		if !ok {
			continue
		}
		file := File{Version: version, Name: name, Dir: dir, Path: filepath.ToSlash(filepath.Join(dir, name))}
		switch direction {
		case "up":
			ups[version] = file
		case "down":
			downs[version] = file
		}
	}

	versions := make([]string, 0, len(ups)+len(downs))
	seen := map[string]bool{}
	for version := range ups {
		versions = append(versions, version)
		seen[version] = true
	}
	for version := range downs {
		if !seen[version] {
			versions = append(versions, version)
		}
	}
	sort.Strings(versions)

	pairs := make([]Pair, 0, len(versions))
	for _, version := range versions {
		up, hasUp := ups[version]
		down, hasDown := downs[version]
		if !hasUp || !hasDown {
			return nil, fmt.Errorf("migration %s must have both up and down files", version)
		}
		pairs = append(pairs, Pair{Version: version, Up: up, Down: down})
	}
	return pairs, nil
}

func parse(name string) (version, direction string, ok bool) {
	if strings.HasSuffix(name, ".up.sql") {
		return strings.TrimSuffix(name, ".up.sql"), "up", true
	}
	if strings.HasSuffix(name, ".down.sql") {
		return strings.TrimSuffix(name, ".down.sql"), "down", true
	}
	return "", "", false
}
