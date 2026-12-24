package tpaac

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type BuildOptions struct {
	Out string
}

type BuildResult struct {
	BundleMessage string
	OutputPath    string
}

type ValidateResult struct {
	BundleMessage string
}

func Build(inputPath string, options BuildOptions) (BuildResult, error) {
	projectFile, err := resolveProjectFile(inputPath)
	if err != nil {
		return BuildResult{}, err
	}

	projectDir := filepath.Dir(projectFile)
	projectName := strings.TrimSuffix(filepath.Base(projectFile), ".jsonnet")
	outPath := options.Out
	if outPath == "" {
		outPath = filepath.Join(projectDir, projectName+".tosc")
	} else if !filepath.IsAbs(outPath) {
		cwd, err := os.Getwd()
		if err != nil {
			return BuildResult{}, err
		}
		outPath = filepath.Join(cwd, outPath)
	}

	compiled, err := compileProject(projectFile)
	if err != nil {
		return BuildResult{}, err
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return BuildResult{}, err
	}
	if err := os.WriteFile(outPath, []byte(compiled.xml), 0o644); err != nil {
		return BuildResult{}, err
	}

	displayPath := outPath
	if cwd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(cwd, outPath); err == nil && !strings.HasPrefix(rel, "..") {
			displayPath = rel
		}
	}

	return BuildResult{BundleMessage: compiled.bundle.Message, OutputPath: displayPath}, nil
}

func Validate(inputPath string) (ValidateResult, error) {
	projectFile, err := resolveProjectFile(inputPath)
	if err != nil {
		return ValidateResult{}, err
	}

	compiled, err := compileProject(projectFile)
	if err != nil {
		return ValidateResult{}, err
	}

	return ValidateResult{BundleMessage: compiled.bundle.Message}, nil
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
