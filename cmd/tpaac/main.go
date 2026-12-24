package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/sasha-ilatovskii/tpaac"
	"github.com/sasha-ilatovskii/tpaac/internal/tpaacmcp"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 0
	}

	switch args[0] {
	case "build":
		opts, err := parseBuildArgs(args[1:])
		if err != nil {
			fail(err)
			return 1
		}
		result, err := tpaac.Build(opts.Target, tpaac.BuildOptions{Out: opts.Out})
		if err != nil {
			fail(err)
			return 1
		}
		fmt.Printf("%s\n", result.BundleMessage)
		fmt.Printf("built %s\n", result.OutputPath)
		return 0
	case "validate":
		if len(args) > 2 {
			fail(fmt.Errorf("unexpected argument %s", args[2]))
			return 1
		}
		target := "."
		if len(args) == 2 {
			target = args[1]
		}
		result, err := tpaac.Validate(target)
		if err != nil {
			fail(err)
			return 1
		}
		fmt.Printf("%s\n", result.BundleMessage)
		fmt.Println("validation passed")
		return 0
	case "version":
		fmt.Printf("tpaac %s\n", version)
		return 0
	case "mcp":
		opts, err := parseMCPArgs(args[1:])
		if err != nil {
			fail(err)
			return 1
		}
		server, err := tpaacmcp.New(tpaacmcp.Config{
			Roots:        opts.Roots,
			TemplatesDir: opts.TemplatesDir,
			Version:      version,
		})
		if err != nil {
			fail(err)
			return 1
		}
		if err := server.Run(context.Background()); err != nil {
			fail(err)
			return 1
		}
		return 0
	case "mcp-http":
		opts, err := parseMCPHTTPArgs(args[1:])
		if err != nil {
			fail(err)
			return 1
		}
		server, err := tpaacmcp.New(tpaacmcp.Config{
			Roots:        opts.Roots,
			TemplatesDir: opts.TemplatesDir,
			Version:      version,
			PublicURL:    opts.PublicURL,
		})
		if err != nil {
			fail(err)
			return 1
		}
		if err := server.RunHTTP(context.Background(), opts.Addr, opts.Token, opts.AllowTunnel); err != nil {
			fail(err)
			return 1
		}
		return 0
	default:
		usage()
		return 1
	}
}

type buildArgs struct {
	Target string
	Out    string
}

type mcpArgs struct {
	Roots        []string
	TemplatesDir string
}

type mcpHTTPArgs struct {
	mcpArgs
	Addr        string
	Token       string
	AllowTunnel bool
	PublicURL   string
}

func parseBuildArgs(args []string) (buildArgs, error) {
	parsed := buildArgs{Target: "."}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--out" || arg == "-o":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("%s requires a file path", arg)
			}
			parsed.Out = args[i+1]
			i++
		case strings.HasPrefix(arg, "--out="):
			parsed.Out = arg[len("--out="):]
			if parsed.Out == "" {
				return parsed, fmt.Errorf("--out requires a file path")
			}
		case len(arg) > 0 && arg[0] == '-':
			return parsed, fmt.Errorf("unknown option %s", arg)
		default:
			if parsed.Target != "." {
				return parsed, fmt.Errorf("unexpected argument %s", arg)
			}
			parsed.Target = arg
		}
	}

	return parsed, nil
}

func parseMCPArgs(args []string) (mcpArgs, error) {
	var parsed mcpArgs

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--root":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("%s requires a directory path", arg)
			}
			parsed.Roots = append(parsed.Roots, args[i+1])
			i++
		case strings.HasPrefix(arg, "--root="):
			root := arg[len("--root="):]
			if root == "" {
				return parsed, fmt.Errorf("--root requires a directory path")
			}
			parsed.Roots = append(parsed.Roots, root)
		case arg == "--templates-dir":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("%s requires a directory path", arg)
			}
			parsed.TemplatesDir = args[i+1]
			i++
		case strings.HasPrefix(arg, "--templates-dir="):
			parsed.TemplatesDir = arg[len("--templates-dir="):]
			if parsed.TemplatesDir == "" {
				return parsed, fmt.Errorf("--templates-dir requires a directory path")
			}
		case len(arg) > 0 && arg[0] == '-':
			return parsed, fmt.Errorf("unknown option %s", arg)
		default:
			return parsed, fmt.Errorf("unexpected argument %s", arg)
		}
	}

	if len(parsed.Roots) == 0 {
		return parsed, fmt.Errorf("mcp requires at least one --root")
	}
	return parsed, nil
}

func parseMCPHTTPArgs(args []string) (mcpHTTPArgs, error) {
	parsed := mcpHTTPArgs{Addr: "127.0.0.1:8787"}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--addr":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("%s requires an address", arg)
			}
			parsed.Addr = args[i+1]
			i++
		case strings.HasPrefix(arg, "--addr="):
			parsed.Addr = arg[len("--addr="):]
			if parsed.Addr == "" {
				return parsed, fmt.Errorf("--addr requires an address")
			}
		case arg == "--token":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("%s requires a token", arg)
			}
			parsed.Token = args[i+1]
			i++
		case strings.HasPrefix(arg, "--token="):
			parsed.Token = arg[len("--token="):]
			if parsed.Token == "" {
				return parsed, fmt.Errorf("--token requires a token")
			}
		case arg == "--public-url":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("%s requires a URL", arg)
			}
			parsed.PublicURL = args[i+1]
			i++
		case strings.HasPrefix(arg, "--public-url="):
			parsed.PublicURL = arg[len("--public-url="):]
			if parsed.PublicURL == "" {
				return parsed, fmt.Errorf("--public-url requires a URL")
			}
		case arg == "--allow-tunnel":
			parsed.AllowTunnel = true
		case arg == "--root":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("%s requires a directory path", arg)
			}
			parsed.Roots = append(parsed.Roots, args[i+1])
			i++
		case strings.HasPrefix(arg, "--root="):
			root := arg[len("--root="):]
			if root == "" {
				return parsed, fmt.Errorf("--root requires a directory path")
			}
			parsed.Roots = append(parsed.Roots, root)
		case arg == "--templates-dir":
			if i+1 >= len(args) {
				return parsed, fmt.Errorf("%s requires a directory path", arg)
			}
			parsed.TemplatesDir = args[i+1]
			i++
		case strings.HasPrefix(arg, "--templates-dir="):
			parsed.TemplatesDir = arg[len("--templates-dir="):]
			if parsed.TemplatesDir == "" {
				return parsed, fmt.Errorf("--templates-dir requires a directory path")
			}
		case len(arg) > 0 && arg[0] == '-':
			return parsed, fmt.Errorf("unknown option %s", arg)
		default:
			return parsed, fmt.Errorf("unexpected argument %s", arg)
		}
	}

	if len(parsed.Roots) == 0 {
		return parsed, fmt.Errorf("mcp-http requires at least one --root")
	}
	return parsed, nil
}

func usage() {
	fmt.Println("tpaac - declarative TouchOSC project builder")
	fmt.Println()
	fmt.Println("usage:")
	fmt.Println("  tpaac build <file.jsonnet> [--out <file.tosc>]")
	fmt.Println("  tpaac validate <file.jsonnet>")
	fmt.Println("  tpaac mcp --root <dir> [--templates-dir <dir>]")
	fmt.Println("  tpaac mcp-http [--addr <host:port>] --root <dir> [--templates-dir <dir>] [--token <token>] [--allow-tunnel] [--public-url <url>]")
	fmt.Println("  tpaac version")
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "tpaac: %s\n", err)
}
