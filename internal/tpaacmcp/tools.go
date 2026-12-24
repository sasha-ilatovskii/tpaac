package tpaacmcp

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sasha-ilatovskii/tpaac"
)

type ListRootsInput struct{}
type ListRootsOutput struct {
	Roots []string `json:"roots" jsonschema:"allowed filesystem roots"`
}

func (s *Server) ListRoots(context.Context, *mcp.CallToolRequest, ListRootsInput) (*mcp.CallToolResult, ListRootsOutput, error) {
	return nil, ListRootsOutput{Roots: append([]string(nil), s.guard.roots...)}, nil
}

type ListTemplatesInput struct{}
type ListTemplatesOutput struct {
	Templates []string `json:"templates" jsonschema:"available template names"`
}

func (s *Server) ListTemplates(context.Context, *mcp.CallToolRequest, ListTemplatesInput) (*mcp.CallToolResult, ListTemplatesOutput, error) {
	templates, err := s.listTemplates()
	return nil, ListTemplatesOutput{Templates: templates}, err
}

type InitProjectInput struct {
	Name     string `json:"name,omitempty" jsonschema:"project directory name inside the first allowed root"`
	Path     string `json:"path" jsonschema:"target project directory inside an allowed root"`
	Template string `json:"template" jsonschema:"template directory name from the configured templates directory"`
}
type InitProjectOutput struct {
	ProjectID   string   `json:"projectId"`
	ProjectPath string   `json:"projectPath"`
	ProjectFile string   `json:"projectFile"`
	Files       []string `json:"files,omitempty"`
}

func (s *Server) InitProject(_ context.Context, _ *mcp.CallToolRequest, input InitProjectInput) (*mcp.CallToolResult, InitProjectOutput, error) {
	target := input.Path
	if target == "" {
		if input.Name == "" {
			return nil, InitProjectOutput{}, fmt.Errorf("name or path is required")
		}
		target = filepath.Join(s.guard.roots[0], input.Name)
	}
	projectPath, projectFile, err := s.initProject(target, input.Template)
	if err != nil {
		return nil, InitProjectOutput{}, err
	}
	projectID, err := s.registerProject(projectPath)
	if err != nil {
		return nil, InitProjectOutput{}, err
	}
	files, err := listProjectFiles(projectPath)
	if err != nil {
		return nil, InitProjectOutput{}, err
	}
	_ = projectFile
	return nil, InitProjectOutput{ProjectID: projectID, ProjectPath: s.displayProjectPath(projectPath), ProjectFile: "project.jsonnet", Files: files}, nil
}

type OpenProjectInput struct {
	Path string `json:"path" jsonschema:"project directory or project.jsonnet path inside an allowed root"`
}
type OpenProjectOutput struct {
	ProjectID   string `json:"projectId"`
	ProjectPath string `json:"projectPath"`
	ProjectFile string `json:"projectFile"`
}

func (s *Server) OpenProject(_ context.Context, _ *mcp.CallToolRequest, input OpenProjectInput) (*mcp.CallToolResult, OpenProjectOutput, error) {
	projectFile, err := s.guard.projectFile(input.Path)
	if err != nil {
		return nil, OpenProjectOutput{}, err
	}
	projectDir := filepath.Dir(projectFile)
	projectID, err := s.registerProject(projectDir)
	if err != nil {
		return nil, OpenProjectOutput{}, err
	}
	return nil, OpenProjectOutput{ProjectID: projectID, ProjectPath: s.displayProjectPath(projectDir), ProjectFile: "project.jsonnet"}, nil
}

type ValidateProjectInput struct {
	ProjectID   string `json:"projectId,omitempty" jsonschema:"project handle returned by tpaac_init_project or tpaac_open_project"`
	ProjectFile string `json:"projectFile" jsonschema:"project.jsonnet path or project directory inside an allowed root"`
}
type ValidateProjectOutput struct {
	OK            bool     `json:"ok"`
	BundleMessage string   `json:"bundleMessage,omitempty"`
	Diagnostics   []string `json:"diagnostics"`
}

func (s *Server) ValidateProject(_ context.Context, _ *mcp.CallToolRequest, input ValidateProjectInput) (*mcp.CallToolResult, ValidateProjectOutput, error) {
	projectFile, _, err := s.projectFileForInput(input.ProjectID, input.ProjectFile)
	if err != nil {
		return nil, ValidateProjectOutput{OK: false, Diagnostics: diagnosticsFromError(err)}, nil
	}
	result, err := tpaac.Validate(projectFile)
	if err != nil {
		return nil, ValidateProjectOutput{OK: false, Diagnostics: diagnosticsFromError(err)}, nil
	}
	return nil, ValidateProjectOutput{OK: true, BundleMessage: result.BundleMessage, Diagnostics: []string{}}, nil
}

type BuildProjectInput struct {
	ProjectID   string `json:"projectId,omitempty" jsonschema:"project handle returned by tpaac_init_project or tpaac_open_project"`
	ProjectFile string `json:"projectFile" jsonschema:"project.jsonnet path or project directory inside an allowed root"`
	Out         string `json:"out,omitempty" jsonschema:"optional output .tosc path inside an allowed root"`
}
type BuildProjectOutput struct {
	OK            bool     `json:"ok"`
	BundleMessage string   `json:"bundleMessage,omitempty"`
	TOSC          string   `json:"tosc,omitempty"`
	DownloadURL   string   `json:"downloadUrl,omitempty"`
	Diagnostics   []string `json:"diagnostics"`
}

func (s *Server) BuildProject(_ context.Context, _ *mcp.CallToolRequest, input BuildProjectInput) (*mcp.CallToolResult, BuildProjectOutput, error) {
	projectFile, projectDir, err := s.projectFileForInput(input.ProjectID, input.ProjectFile)
	if err != nil {
		return nil, BuildProjectOutput{OK: false, Diagnostics: diagnosticsFromError(err)}, nil
	}
	out := ""
	if input.Out != "" {
		if filepath.IsAbs(input.Out) {
			out, err = s.guard.allowPath(input.Out)
		} else {
			out, err = s.projectOutputPath(projectDir, input.Out)
		}
		if err != nil {
			return nil, BuildProjectOutput{OK: false, Diagnostics: diagnosticsFromError(err)}, nil
		}
		if filepath.Ext(out) != ".tosc" {
			return nil, BuildProjectOutput{OK: false, Diagnostics: []string{"out must end in .tosc"}}, nil
		}
	}
	result, err := tpaac.Build(projectFile, tpaac.BuildOptions{Out: out})
	if err != nil {
		return nil, BuildProjectOutput{OK: false, Diagnostics: diagnosticsFromError(err)}, nil
	}
	toscRel := result.OutputPath
	if filepath.IsAbs(toscRel) {
		if rel, err := filepath.Rel(projectDir, toscRel); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			toscRel = filepath.ToSlash(rel)
		}
	}
	downloadURL := ""
	if baseURL := s.baseURL(); baseURL != "" {
		outputPath := result.OutputPath
		if !filepath.IsAbs(outputPath) {
			outputPath = filepath.Join(projectDir, outputPath)
		}
		id, filename := s.registerOutput(outputPath)
		downloadURL = fmt.Sprintf("%s/downloads/%s/%s", baseURL, id, filename)
	}
	return nil, BuildProjectOutput{OK: true, BundleMessage: result.BundleMessage, TOSC: filepath.ToSlash(toscRel), DownloadURL: downloadURL, Diagnostics: []string{}}, nil
}

type ReadProjectSummaryInput struct {
	ProjectID string `json:"projectId,omitempty" jsonschema:"project handle returned by tpaac_init_project or tpaac_open_project"`
	Path      string `json:"path" jsonschema:"project directory or project.jsonnet path inside an allowed root"`
}
type ProjectSummaryOutput struct {
	ProjectID     string             `json:"projectId"`
	ProjectPath   string             `json:"projectPath"`
	ProjectFile   string             `json:"projectFile"`
	JsonnetFiles  []string           `json:"jsonnetFiles"`
	LuaScripts    []string           `json:"luaScripts"`
	SharedScripts []SharedScriptInfo `json:"sharedScripts"`
	LuaImports    []string           `json:"luaImports"`
	Generated     struct {
		TOSC []string `json:"tosc"`
	} `json:"generated"`
}

type SharedScriptInfo struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func (s *Server) ReadProjectSummary(_ context.Context, _ *mcp.CallToolRequest, input ReadProjectSummaryInput) (*mcp.CallToolResult, ProjectSummaryOutput, error) {
	projectDir, err := s.projectDirForInput(input.ProjectID, input.Path)
	if err != nil {
		return nil, ProjectSummaryOutput{}, err
	}
	summary, err := s.projectSummary(projectDir)
	return nil, summary, err
}

type ReadProjectFileInput struct {
	ProjectID   string `json:"projectId,omitempty" jsonschema:"project handle returned by tpaac_init_project or tpaac_open_project"`
	ProjectPath string `json:"projectPath" jsonschema:"project directory or project.jsonnet path inside an allowed root"`
	Path        string `json:"path" jsonschema:"project-relative Jsonnet or Lua file path"`
}
type ReadProjectFileOutput struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func (s *Server) ReadProjectFile(_ context.Context, _ *mcp.CallToolRequest, input ReadProjectFileInput) (*mcp.CallToolResult, ReadProjectFileOutput, error) {
	path, err := s.projectRelativeForInput(input.ProjectID, input.ProjectPath, input.Path, false)
	if err != nil {
		return nil, ReadProjectFileOutput{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, ReadProjectFileOutput{}, err
	}
	return nil, ReadProjectFileOutput{Path: filepath.ToSlash(input.Path), Content: string(data)}, nil
}

type WriteProjectFileInput struct {
	ProjectID   string `json:"projectId,omitempty" jsonschema:"project handle returned by tpaac_init_project or tpaac_open_project"`
	ProjectPath string `json:"projectPath" jsonschema:"project directory or project.jsonnet path inside an allowed root"`
	Path        string `json:"path" jsonschema:"project-relative Jsonnet or Lua file path"`
	Content     string `json:"content" jsonschema:"complete replacement file content"`
}
type WriteProjectFileOutput struct {
	Path         string `json:"path"`
	BytesWritten int    `json:"bytesWritten"`
}

func (s *Server) WriteProjectFile(_ context.Context, _ *mcp.CallToolRequest, input WriteProjectFileInput) (*mcp.CallToolResult, WriteProjectFileOutput, error) {
	path, err := s.projectRelativeForInput(input.ProjectID, input.ProjectPath, input.Path, true)
	if err != nil {
		return nil, WriteProjectFileOutput{}, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, WriteProjectFileOutput{}, err
	}
	if err := os.WriteFile(path, []byte(input.Content), 0o644); err != nil {
		return nil, WriteProjectFileOutput{}, err
	}
	return nil, WriteProjectFileOutput{Path: filepath.ToSlash(input.Path), BytesWritten: len([]byte(input.Content))}, nil
}

type ListNodeHelpersInput struct{}
type ListNodeHelpersOutput struct {
	Helpers []HelperInfo `json:"helpers"`
}
type HelperInfo struct {
	Name        string `json:"name"`
	Signature   string `json:"signature"`
	Description string `json:"description"`
}

func (s *Server) ListNodeHelpers(context.Context, *mcp.CallToolRequest, ListNodeHelpersInput) (*mcp.CallToolResult, ListNodeHelpersOutput, error) {
	return nil, ListNodeHelpersOutput{Helpers: nodeHelpers}, nil
}

type ListMessageHelpersInput struct{}
type ListMessageHelpersOutput struct {
	Helpers []HelperInfo `json:"helpers"`
}

func (s *Server) ListMessageHelpers(context.Context, *mcp.CallToolRequest, ListMessageHelpersInput) (*mcp.CallToolResult, ListMessageHelpersOutput, error) {
	return nil, ListMessageHelpersOutput{Helpers: messageHelpers}, nil
}

type ListOptionKeysInput struct {
	ControlType string `json:"controlType,omitempty" jsonschema:"optional control type such as button, fader, xy, encoder, radio, grid, text, label, group, or box"`
}
type ListOptionKeysOutput struct {
	Options []OptionInfo `json:"options"`
}
type OptionInfo struct {
	Key         string   `json:"key"`
	Types       []string `json:"types"`
	Description string   `json:"description"`
}

func (s *Server) ListOptionKeys(_ context.Context, _ *mcp.CallToolRequest, input ListOptionKeysInput) (*mcp.CallToolResult, ListOptionKeysOutput, error) {
	var out []OptionInfo
	filter := strings.ToLower(input.ControlType)
	for _, opt := range optionKeys {
		if filter == "" || contains(opt.Types, filter) || contains(opt.Types, "all") {
			out = append(out, opt)
		}
	}
	return nil, ListOptionKeysOutput{Options: out}, nil
}

func (s *Server) listTemplates() ([]string, error) {
	if s.config.TemplatesDir == "" {
		return nil, fmt.Errorf("--templates-dir is required to list templates")
	}
	entries, err := os.ReadDir(s.config.TemplatesDir)
	if err != nil {
		return nil, err
	}
	var templates []string
	for _, entry := range entries {
		if entry.IsDir() {
			templates = append(templates, entry.Name())
		}
	}
	sort.Strings(templates)
	return templates, nil
}

func (s *Server) initProject(path, template string) (string, string, error) {
	if s.config.TemplatesDir == "" {
		return "", "", fmt.Errorf("--templates-dir is required to initialize projects")
	}
	if template == "" || filepath.IsAbs(template) || strings.Contains(template, "/") || strings.Contains(template, string(filepath.Separator)) || template == "." || template == ".." {
		return "", "", fmt.Errorf("template must be a single directory name")
	}
	src := filepath.Join(s.config.TemplatesDir, template)
	info, err := os.Stat(src)
	if err != nil {
		return "", "", err
	}
	if !info.IsDir() {
		return "", "", fmt.Errorf("template %s is not a directory", template)
	}
	dst, err := s.guard.allowPath(path)
	if err != nil {
		return "", "", err
	}
	if entries, err := os.ReadDir(dst); err == nil && len(entries) > 0 {
		return "", "", fmt.Errorf("target directory %s is not empty", dst)
	} else if err != nil && !os.IsNotExist(err) {
		return "", "", err
	}
	if err := copyDir(src, dst); err != nil {
		return "", "", err
	}
	projectFile := filepath.Join(dst, "project.jsonnet")
	if _, err := os.Stat(projectFile); err != nil {
		return "", "", fmt.Errorf("template %s did not create project.jsonnet", template)
	}
	return dst, projectFile, nil
}

func (s *Server) projectSummary(path string) (ProjectSummaryOutput, error) {
	projectFile, err := s.guard.projectFile(path)
	if err != nil {
		return ProjectSummaryOutput{}, err
	}
	projectDir := filepath.Dir(projectFile)
	var out ProjectSummaryOutput
	projectID, err := s.registerProject(projectDir)
	if err != nil {
		return ProjectSummaryOutput{}, err
	}
	out.ProjectID = projectID
	out.ProjectPath = s.displayProjectPath(projectDir)
	out.ProjectFile = "project.jsonnet"

	luaScriptRe := regexp.MustCompile(`t\.luaScript\(\s*["']([^"']+)["']\s*\)`)
	sharedScriptRe := regexp.MustCompile(`t\.sharedScript\(\s*["']([^"']+)["']\s*,\s*["']([^"']+)["']\s*\)`)
	luaImportRe := regexp.MustCompile(`---@import\s+"([^"]+)"`)
	seenScripts := map[string]bool{}
	seenSharedScripts := map[string]string{}
	seenImports := map[string]bool{}

	err = filepath.WalkDir(projectDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(projectDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		ext := filepath.Ext(path)
		switch ext {
		case ".jsonnet", ".libsonnet":
			out.JsonnetFiles = append(out.JsonnetFiles, rel)
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, match := range luaScriptRe.FindAllStringSubmatch(string(data), -1) {
				seenScripts[match[1]] = true
			}
			for _, match := range sharedScriptRe.FindAllStringSubmatch(string(data), -1) {
				seenSharedScripts[match[1]] = match[2]
			}
		case ".lua":
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, match := range luaImportRe.FindAllStringSubmatch(string(data), -1) {
				seenImports[match[1]] = true
			}
		case ".tosc":
			out.Generated.TOSC = append(out.Generated.TOSC, rel)
		}
		return nil
	})
	if err != nil {
		return ProjectSummaryOutput{}, err
	}
	for script := range seenScripts {
		out.LuaScripts = append(out.LuaScripts, script)
	}
	for name, path := range seenSharedScripts {
		out.SharedScripts = append(out.SharedScripts, SharedScriptInfo{Name: name, Path: path})
	}
	for imp := range seenImports {
		out.LuaImports = append(out.LuaImports, imp)
	}
	sort.Strings(out.JsonnetFiles)
	sort.Strings(out.LuaScripts)
	sort.Slice(out.SharedScripts, func(i, j int) bool {
		return out.SharedScripts[i].Name < out.SharedScripts[j].Name
	})
	sort.Strings(out.LuaImports)
	sort.Strings(out.Generated.TOSC)
	return out, nil
}

func (s *Server) projectFileForInput(projectID, path string) (string, string, error) {
	if projectID != "" {
		projectDir, err := s.projectDirForID(projectID)
		if err != nil {
			return "", "", err
		}
		return filepath.Join(projectDir, "project.jsonnet"), projectDir, nil
	}
	projectFile, err := s.guard.projectFile(path)
	if err != nil {
		return "", "", err
	}
	projectDir := filepath.Dir(projectFile)
	if _, err := s.registerProject(projectDir); err != nil {
		return "", "", err
	}
	return projectFile, projectDir, nil
}

func (s *Server) projectDirForInput(projectID, path string) (string, error) {
	if projectID != "" {
		return s.projectDirForID(projectID)
	}
	projectFile, err := s.guard.projectFile(path)
	if err != nil {
		return "", err
	}
	projectDir := filepath.Dir(projectFile)
	_, err = s.registerProject(projectDir)
	return projectDir, err
}

func (s *Server) projectRelativeForInput(projectID, projectPath, rel string, write bool) (string, error) {
	if projectID != "" {
		projectDir, err := s.projectDirForID(projectID)
		if err != nil {
			return "", err
		}
		return s.projectRelative(projectDir, rel, write)
	}
	return s.guard.projectRelative(projectPath, rel, write)
}

func (s *Server) projectRelative(projectDir, rel string, write bool) (string, error) {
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
	target := filepath.Join(projectDir, cleanRel)
	if _, err := s.guard.allowPath(target); err != nil {
		return "", err
	}
	if write {
		parent := filepath.Dir(target)
		if _, err := s.guard.allowPath(parent); err != nil {
			return "", err
		}
	}
	return target, nil
}

func (s *Server) projectOutputPath(projectDir, rel string) (string, error) {
	if rel == "" {
		return "", fmt.Errorf("out cannot be empty")
	}
	if filepath.IsAbs(rel) {
		return s.guard.allowPath(rel)
	}
	cleanRel := filepath.Clean(rel)
	if cleanRel == "." || cleanRel == ".." || strings.HasPrefix(cleanRel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("out cannot escape the project")
	}
	target := filepath.Join(projectDir, cleanRel)
	return s.guard.allowPath(target)
}

func listProjectFiles(projectDir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(projectDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(projectDir, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(files)
	return files, err
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, info.Mode().Perm())
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

func contains(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}
