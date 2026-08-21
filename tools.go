package main

import (
	"bufio"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type toolCall struct {
	Name  string `json:"name"`
	Query string `json:"query,omitempty"`
	Path  string `json:"path,omitempty"`
	Start int    `json:"start,omitempty"`
	End   int    `json:"end,omitempty"`
}

type toolResult struct {
	Call   toolCall `json:"call"`
	Output string   `json:"output"`
}

type tools struct {
	root string
}

func newTools(root string) *tools {
	return &tools{root: root}
}

func (t *tools) run(ctx context.Context, call toolCall) (string, error) {
	switch call.Name {
	case "search":
		return t.search(ctx, call.Query)
	case "read_file":
		return t.readFile(ctx, call.Path, call.Start, call.End)
	default:
		return "", fmt.Errorf("unknown tool %q", call.Name)
	}
}

func (t *tools) search(ctx context.Context, query string) (string, error) {
	if query == "" {
		return "", fmt.Errorf("query is required")
	}

	var matches []string
	err := filepath.WalkDir(t.root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		rel, err := filepath.Rel(t.root, path)
		if err != nil {
			return err
		}
		fileMatches, err := searchFile(path, rel, query, 20-len(matches))
		if err != nil {
			return err
		}
		matches = append(matches, fileMatches...)
		if len(matches) == 20 {
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "no matches\n", nil
	}
	return strings.Join(matches, "\n") + "\n", nil
}

func searchFile(path, name, query string, limit int) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var matches []string
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		if strings.Contains(scanner.Text(), query) {
			matches = append(matches, fmt.Sprintf("%s:%d:%s", name, line, scanner.Text()))
			if len(matches) == limit {
				break
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return matches, nil
}

func (t *tools) readFile(ctx context.Context, name string, start, end int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	path, err := t.resolvePath(name)
	if err != nil {
		return "", err
	}
	if start < 1 || end < start || end-start > 200 {
		return "", fmt.Errorf("invalid line range %d-%d", start, end)
	}

	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		if line > end {
			break
		}
		if line >= start {
			lines = append(lines, fmt.Sprintf("%d: %s", line, scanner.Text()))
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return strings.Join(lines, "\n") + "\n", nil
}

func (t *tools) resolvePath(name string) (string, error) {
	if name == "" || filepath.IsAbs(name) {
		return "", fmt.Errorf("invalid file path")
	}
	path := filepath.Join(t.root, filepath.Clean(name))
	rel, err := filepath.Rel(t.root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file path escapes repository")
	}
	return path, nil
}
