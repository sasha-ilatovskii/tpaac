package tpaac

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/go-jsonnet"
)

type embeddedImporter struct {
	projectDir string
	embedded   embed.FS
}

func (i *embeddedImporter) Import(importedFrom, importedPath string) (jsonnet.Contents, string, error) {
	if filepath.IsAbs(importedPath) {
		fullPath := filepath.Clean(importedPath)
		rel, err := filepath.Rel(i.projectDir, fullPath)
		if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			return jsonnet.Contents{}, "", fmt.Errorf("absolute imports are not supported outside the project: %s", importedPath)
		}
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return jsonnet.Contents{}, "", err
		}
		return jsonnet.MakeContents(string(data)), fullPath, nil
	}

	if strings.HasPrefix(importedPath, "tpaac/") {
		return i.importEmbedded(importedPath)
	}
	if importedPath == "tpaac.libsonnet" || importedPath == "node.libsonnet" || importedPath == "message.libsonnet" || importedPath == "layout.libsonnet" {
		return i.importEmbedded("lib/" + importedPath)
	}

	baseDir := i.projectDir
	if importedFrom != "" && !strings.HasPrefix(importedFrom, "lib/") {
		baseDir = filepath.Dir(importedFrom)
	}

	fullPath := filepath.Clean(filepath.Join(baseDir, importedPath))
	rel, err := filepath.Rel(i.projectDir, fullPath)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return jsonnet.Contents{}, "", fmt.Errorf("import escapes project directory: %s", importedPath)
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return jsonnet.Contents{}, "", err
	}
	return jsonnet.MakeContents(string(data)), fullPath, nil
}

func (i *embeddedImporter) importEmbedded(path string) (jsonnet.Contents, string, error) {
	data, err := i.embedded.ReadFile(path)
	if err != nil {
		return jsonnet.Contents{}, "", fmt.Errorf("cannot resolve TPAAC library import %q", path)
	}
	return jsonnet.MakeContents(string(data)), path, nil
}
