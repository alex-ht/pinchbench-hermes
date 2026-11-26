// Package suite loads an ordered task suite and hashes its bytes.
package suite

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alex-ht/pinchbench-hermes/internal/task"
	"github.com/alex-ht/pinchbench-hermes/internal/tomlutil"
)

// Suite is a directory of tasks plus suite.toml.
type Suite struct {
	Name           string
	Description    string
	UpstreamCommit string
	Dir            string
	Tasks          []task.Task
	Hash           string
}

// Load reads suite.toml and each listed task. When the file has no task
// list, every child directory that contains task.toml is loaded, sorted by id.
func Load(dir string) (Suite, error) {
	path := filepath.Join(dir, "suite.toml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return Suite{}, err
	}
	m, err := tomlutil.Decode(string(raw))
	if err != nil {
		return Suite{}, fmt.Errorf("suite.toml: %w", err)
	}
	name, _ := tomlutil.String(m, "name")
	desc, _ := tomlutil.String(m, "description")
	commit, _ := tomlutil.String(m, "upstream_commit")
	ids, err := tomlutil.StringList(m, "tasks")
	if err != nil {
		return Suite{}, err
	}
	if len(ids) == 0 {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return Suite{}, err
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, e.Name(), "task.toml")); err == nil {
				ids = append(ids, e.Name())
			}
		}
		sort.Strings(ids)
	}
	var tasks []task.Task
	for _, id := range ids {
		t, err := task.Load(filepath.Join(dir, id))
		if err != nil {
			return Suite{}, err
		}
		if t.ID != id {
			return Suite{}, fmt.Errorf("suite lists %s but task.toml id is %s", id, t.ID)
		}
		tasks = append(tasks, t)
	}
	sum, err := HashDir(dir)
	if err != nil {
		return Suite{}, err
	}
	return Suite{
		Name:           name,
		Description:    desc,
		UpstreamCommit: commit,
		Dir:            dir,
		Tasks:          tasks,
		Hash:           sum,
	}, nil
}

// HashDir is a stable sha256 over every file under dir, path-sorted.
func HashDir(dir string) (string, error) {
	var paths []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		paths = append(paths, rel)
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, rel := range paths {
		fmt.Fprintf(h, "path %s\n", filepath.ToSlash(rel))
		f, err := os.Open(filepath.Join(dir, rel))
		if err != nil {
			return "", err
		}
		if _, err := io.Copy(h, f); err != nil {
			f.Close()
			return "", err
		}
		f.Close()
		fmt.Fprintln(h)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// Filter returns tasks whose ids are in the allow-list. Empty allow means all.
// Order follows the suite.
func Filter(tasks []task.Task, allow []string) ([]task.Task, error) {
	if len(allow) == 0 {
		return tasks, nil
	}
	want := map[string]bool{}
	for _, id := range allow {
		id = strings.TrimSpace(id)
		if id != "" {
			want[id] = true
		}
	}
	var out []task.Task
	seen := map[string]bool{}
	for _, t := range tasks {
		if want[t.ID] {
			out = append(out, t)
			seen[t.ID] = true
		}
	}
	for id := range want {
		if !seen[id] {
			return nil, fmt.Errorf("unknown task %s", id)
		}
	}
	return out, nil
}
