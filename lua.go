package tpaac

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	luaImportRE = regexp.MustCompile(`^---@import\s+"(.+)"`)
)

type LuaBundle struct {
	Scripts       map[string]string
	SharedScripts map[string]string
	Message       string
}

type LuaBundler struct {
	projectDir    string
	srcDir        string
	scripts       map[string]string
	sharedScripts map[string]string
}

func NewLuaBundler(projectDir string) *LuaBundler {
	return &LuaBundler{
		projectDir:    projectDir,
		srcDir:        filepath.Join(projectDir, "lua"),
		scripts:       map[string]string{},
		sharedScripts: map[string]string{},
	}
}

func (b *LuaBundler) Script(src string) (string, error) {
	luaPath, outPath, err := normalizeLuaPath(src, "luaScript")
	if err != nil {
		return "", err
	}
	if script, ok := b.scripts[outPath]; ok {
		return script, nil
	}

	content, err := b.loadLuaSource(luaPath, "luaScript")
	if err != nil {
		return "", err
	}
	b.scripts[outPath] = content
	return content, nil
}

func (b *LuaBundler) SharedScript(name, src string) (map[string]any, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("sharedScript name must not be empty")
	}
	if _, exists := b.sharedScripts[name]; exists {
		return nil, fmt.Errorf("duplicate sharedScript name %q", name)
	}

	luaPath, _, err := normalizeLuaPath(src, "sharedScript")
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(luaPath, "lua/shared/") {
		return nil, fmt.Errorf("invalid sharedScript path %q: use a project-relative lua/shared/*.lua path", src)
	}

	content, err := b.loadLuaSource(luaPath, "sharedScript")
	if err != nil {
		return nil, err
	}
	if containsLuaRequireCall(content) {
		return nil, fmt.Errorf("sharedScript %q cannot call require: TouchOSC Shared Scripts cannot include other Shared Scripts", name)
	}

	b.sharedScripts[name] = content
	return map[string]any{"name": name, "source": content}, nil
}

func (b *LuaBundler) loadLuaSource(luaPath, kind string) (string, error) {
	if info, err := os.Stat(b.srcDir); err != nil || !info.IsDir() {
		return "", fmt.Errorf("cannot bundle Lua: referenced %s paths but no lua/ directory exists", kind)
	}

	srcFile := filepath.Join(b.projectDir, luaPath)
	if _, err := os.Stat(srcFile); err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("cannot find %s %q", kind, luaPath)
		}
		return "", err
	}

	return resolveLuaImports(srcFile, b.srcDir, map[string]bool{})
}

func (b *LuaBundler) Bundle() LuaBundle {
	message := "No referenced Lua scripts found"
	switch {
	case len(b.scripts) != 0 && len(b.sharedScripts) == 0:
		message = fmt.Sprintf("Bundled %d referenced Lua script(s) in memory", len(b.scripts))
	case len(b.scripts) == 0 && len(b.sharedScripts) != 0:
		message = fmt.Sprintf("Bundled %d Shared Script(s) in memory", len(b.sharedScripts))
	case len(b.scripts) != 0 && len(b.sharedScripts) != 0:
		message = fmt.Sprintf("Bundled %d referenced Lua script(s) and %d Shared Script(s) in memory", len(b.scripts), len(b.sharedScripts))
	}
	return LuaBundle{Scripts: b.scripts, SharedScripts: b.sharedScripts, Message: message}
}

func normalizeLuaScriptPath(luaPath string) (string, error) {
	normalized, _, err := normalizeLuaPath(luaPath, "luaScript")
	return normalized, err
}

func normalizeLuaPath(luaPath, kind string) (string, string, error) {
	if filepath.IsAbs(luaPath) || strings.Contains(luaPath, "\\") {
		return "", "", fmt.Errorf("invalid %s path %q: use a project-relative lua/*.lua path", kind, luaPath)
	}

	normalized := filepath.ToSlash(filepath.Clean(luaPath))
	parts := strings.Split(luaPath, "/")
	if normalized == "." ||
		strings.HasPrefix(normalized, "../") ||
		strings.Contains(normalized, "/../") ||
		contains(parts, ".") ||
		contains(parts, "..") ||
		!strings.HasPrefix(normalized, "lua/") ||
		!strings.HasSuffix(normalized, ".lua") {
		return "", "", fmt.Errorf("invalid %s path %q: use a project-relative lua/*.lua path", kind, luaPath)
	}

	return normalized, normalized[len("lua/"):], nil
}

func normalizeLuaImportPath(modulePath, filePath string) (string, error) {
	if filepath.IsAbs(modulePath) || strings.Contains(modulePath, "\\") {
		return "", fmt.Errorf("invalid import %q in %s", modulePath, filePath)
	}

	normalized := filepath.ToSlash(filepath.Clean(modulePath))
	parts := strings.Split(modulePath, "/")
	if normalized == "." ||
		strings.HasPrefix(normalized, "../") ||
		strings.Contains(normalized, "/../") ||
		contains(parts, ".") ||
		contains(parts, "..") ||
		strings.HasSuffix(normalized, ".lua") {
		return "", fmt.Errorf("invalid import %q in %s", modulePath, filePath)
	}

	return normalized, nil
}

func resolveLuaImports(filePath, baseDir string, alreadyInlined map[string]bool) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	lines := strings.SplitAfter(string(data), "\n")
	var output strings.Builder
	for _, line := range lines {
		match := luaImportRE.FindStringSubmatch(line)
		if match == nil {
			output.WriteString(line)
			continue
		}

		modulePath, err := normalizeLuaImportPath(match[1], filePath)
		if err != nil {
			return "", err
		}
		if alreadyInlined[modulePath] {
			continue
		}
		alreadyInlined[modulePath] = true

		moduleFile := filepath.Join(baseDir, modulePath+".lua")
		if _, err := os.Stat(moduleFile); err != nil {
			if os.IsNotExist(err) {
				return "", fmt.Errorf("cannot resolve import %q in %s", modulePath, filePath)
			}
			return "", err
		}

		output.WriteString(fmt.Sprintf("-- [bundled: %s]\n", modulePath))
		inlined, err := resolveLuaImports(moduleFile, baseDir, alreadyInlined)
		if err != nil {
			return "", err
		}
		output.WriteString(inlined)
		output.WriteString(fmt.Sprintf("-- [/bundled: %s]\n", modulePath))
	}

	return output.String(), nil
}

func contains(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

func containsLuaRequireCall(source string) bool {
	for i := 0; i < len(source); {
		if source[i] == '-' && i+1 < len(source) && source[i+1] == '-' {
			i += 2
			if i+1 < len(source) && source[i] == '[' && source[i+1] == '[' {
				if end := strings.Index(source[i+2:], "]]"); end >= 0 {
					i += end + 4
					continue
				}
				return false
			}
			if end := strings.IndexByte(source[i:], '\n'); end >= 0 {
				i += end + 1
				continue
			}
			return false
		}
		if source[i] == '\'' || source[i] == '"' {
			quote := source[i]
			i++
			for i < len(source) {
				if source[i] == '\\' {
					i += 2
					continue
				}
				if source[i] == quote {
					i++
					break
				}
				i++
			}
			continue
		}
		if isLuaIdentifierStart(source[i]) {
			start := i
			i++
			for i < len(source) && isLuaIdentifierPart(source[i]) {
				i++
			}
			if source[start:i] == "require" {
				for i < len(source) && (source[i] == ' ' || source[i] == '\t' || source[i] == '\r' || source[i] == '\n') {
					i++
				}
				if i < len(source) && (source[i] == '(' || source[i] == '\'' || source[i] == '"' || source[i] == '[') {
					return true
				}
			}
			continue
		}
		i++
	}
	return false
}

func isLuaIdentifierStart(char byte) bool {
	return char == '_' || (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
}

func isLuaIdentifierPart(char byte) bool {
	return isLuaIdentifierStart(char) || (char >= '0' && char <= '9')
}
