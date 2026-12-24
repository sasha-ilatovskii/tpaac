package tpaacmcp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type pathGuard struct {
	roots []string
}

func newPathGuard(roots []string) (*pathGuard, error) {
	if len(roots) == 0 {
		return nil, fmt.Errorf("at least one --root is required")
	}

	seen := map[string]bool{}
	var cleanRoots []string
	for _, root := range roots {
		if root == "" {
			return nil, fmt.Errorf("root cannot be empty")
		}
		abs, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}
		resolved, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return nil, fmt.Errorf("root %s: %w", root, err)
		}
		info, err := os.Stat(resolved)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("root %s is not a directory", root)
		}
		resolved = filepath.Clean(resolved)
		if !seen[resolved] {
			seen[resolved] = true
			cleanRoots = append(cleanRoots, resolved)
		}
	}

	return &pathGuard{roots: cleanRoots}, nil
}

func (g *pathGuard) allowPath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	resolved, err := resolveExistingPrefix(abs)
	if err != nil {
		return "", err
	}
	if !g.inRoot(resolved) {
		return "", fmt.Errorf("path %s is outside allowed roots: %s", path, strings.Join(g.roots, ", "))
	}
	return abs, nil
}

func (g *pathGuard) projectFile(path string) (string, error) {
	allowed, err := g.allowPath(path)
	if err != nil {
		return "", err
	}
	return resolveProjectFile(allowed)
}

func (g *pathGuard) projectDir(path string) (string, error) {
	projectFile, err := g.projectFile(path)
	if err != nil {
		return "", err
	}
	return filepath.Dir(projectFile), nil
}

func (g *pathGuard) projectRelative(projectPath, rel string, write bool) (string, error) {
	if rel == "" {
		return "", fmt.Errorf("path cannot be empty")
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("project file path must be relative")
	}
	cleanRel := filepath.Clean(rel)
	if cleanRel == "." || cleanRel == ".." || strings.HasPrefix(cleanRel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("project file path cannot escape the project")
	}
	ext := filepath.Ext(cleanRel)
	if ext != ".jsonnet" && ext != ".libsonnet" && ext != ".lua" {
		return "", fmt.Errorf("project file path must end in .jsonnet, .libsonnet, or .lua")
	}

	projectDir, err := g.projectDir(projectPath)
	if err != nil {
		return "", err
	}
	target := filepath.Join(projectDir, cleanRel)
	if _, err := g.allowPath(target); err != nil {
		return "", err
	}
	if write {
		parent := filepath.Dir(target)
		if _, err := g.allowPath(parent); err != nil {
			return "", err
		}
	}
	return target, nil
}

func (g *pathGuard) inRoot(path string) bool {
	for _, root := range g.roots {
		if path == root || strings.HasPrefix(path, root+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func resolveExistingPrefix(path string) (string, error) {
	current := filepath.Clean(path)
	var suffix []string
	for {
		if resolved, err := filepath.EvalSymlinks(current); err == nil {
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return filepath.Clean(resolved), nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("cannot resolve any existing parent for %s", path)
		}
		suffix = append(suffix, filepath.Base(current))
		current = parent
	}
}

func resolveProjectFile(inputPath string) (string, error) {
	if inputPath == "" {
		inputPath = "."
	}
	abs, err := filepath.Abs(inputPath)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err == nil && info.IsDir() {
		candidate := filepath.Join(abs, "project.jsonnet")
		if _, err := os.Stat(candidate); err != nil {
			if os.IsNotExist(err) {
				return "", fmt.Errorf("no project.jsonnet found in directory %s", abs)
			}
			return "", err
		}
		return candidate, nil
	}
	if !strings.HasSuffix(abs, ".jsonnet") {
		return "", fmt.Errorf("expected a .jsonnet file, got %s", abs)
	}
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("no Jsonnet file found at %s", abs)
		}
		return "", err
	}
	return abs, nil
}
