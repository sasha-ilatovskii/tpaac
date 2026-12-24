package tpaac

import (
	"embed"
	"fmt"
	"path/filepath"

	"github.com/google/go-jsonnet"
	"github.com/google/go-jsonnet/ast"
)

//go:embed lib/*.libsonnet
var stdlibFS embed.FS

func LoadProjectJsonnet(projectFile string, luaBundler *LuaBundler) (string, error) {
	projectDir := filepath.Dir(projectFile)

	vm := jsonnet.MakeVM()
	vm.Importer(&embeddedImporter{projectDir: projectDir, embedded: stdlibFS})
	vm.NativeFunction(&jsonnet.NativeFunction{
		Name:   "tpaacLuaScript",
		Params: ast.Identifiers{"src"},
		Func: func(args []any) (any, error) {
			src, ok := args[0].(string)
			if !ok {
				return nil, fmt.Errorf("luaScript expects a string")
			}
			return luaBundler.Script(src)
		},
	})
	vm.NativeFunction(&jsonnet.NativeFunction{
		Name:   "tpaacLayoutRow",
		Params: ast.Identifiers{"frame", "weights", "gap"},
		Func:   nativeLayoutRow,
	})
	vm.NativeFunction(&jsonnet.NativeFunction{
		Name:   "tpaacLayoutColumn",
		Params: ast.Identifiers{"frame", "weights", "gap"},
		Func:   nativeLayoutColumn,
	})
	vm.NativeFunction(&jsonnet.NativeFunction{
		Name:   "tpaacLayoutGrid",
		Params: ast.Identifiers{"frame", "columns", "rows", "gapX", "gapY"},
		Func:   nativeLayoutGrid,
	})
	vm.NativeFunction(&jsonnet.NativeFunction{
		Name:   "tpaacLayoutText",
		Params: ast.Identifiers{"frame", "content", "opts"},
		Func:   nativeLayoutText,
	})
	vm.NativeFunction(&jsonnet.NativeFunction{
		Name:   "tpaacSharedScript",
		Params: ast.Identifiers{"name", "src"},
		Func: func(args []any) (any, error) {
			name, ok := args[0].(string)
			if !ok {
				return nil, fmt.Errorf("sharedScript name expects a string")
			}
			src, ok := args[1].(string)
			if !ok {
				return nil, fmt.Errorf("sharedScript source expects a string")
			}
			return luaBundler.SharedScript(name, src)
		},
	})

	manifested, err := vm.EvaluateFile(projectFile)
	if err != nil {
		return "", fmt.Errorf("could not load Jsonnet: %w", err)
	}
	return manifested, nil
}
