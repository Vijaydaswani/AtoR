// Package workspacecatalog stores the user-level index of project workspaces.
package workspacecatalog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Entry struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	Home      string `json:"home"`
	UpdatedAt string `json:"updatedAt"`
}

func path() string {
	u, _ := os.UserHomeDir()
	return filepath.Join(u, ".ator", "workspaces.json")
}

func List() []Entry {
	b, err := os.ReadFile(path())
	if err != nil {
		return []Entry{}
	}
	var rows []Entry
	if json.Unmarshal(b, &rows) != nil {
		return []Entry{}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	return rows
}

func Register(name, root string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	rows := List()
	entry := Entry{Name: name, Path: root, Home: filepath.Join(root, ".ator"), UpdatedAt: time.Now().UTC().Format(time.RFC3339)}
	found := false
	for i := range rows {
		if rows[i].Path == root || rows[i].Name == name {
			rows[i] = entry
			found = true
			break
		}
	}
	if !found {
		rows = append(rows, entry)
	}
	if err := os.MkdirAll(filepath.Dir(path()), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path(), append(b, '\n'), 0600)
}

func Unregister(root string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	rows := List()
	kept := rows[:0]
	for _, row := range rows {
		if filepath.Clean(row.Path) != filepath.Clean(root) {
			kept = append(kept, row)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path()), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(kept, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path(), append(b, '\n'), 0600)
}
