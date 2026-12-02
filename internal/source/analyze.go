package source

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

const maxFile = 2 << 20
const maxFiles = 10000
const maxSourceBytes = 128 << 20

type Result struct {
	Endpoints        []inventory.Endpoint `json:"endpoints"`
	Files            int                  `json:"files_analyzed"`
	Skipped          int                  `json:"files_skipped"`
	Truncated        bool                 `json:"truncated"`
	ScriptParser     string               `json:"script_parser"`
	ParseDiagnostics int                  `json:"parse_diagnostics"`
	Issues           []ParseIssue         `json:"parse_issues,omitempty"`
	BytesRead        int                  `json:"bytes_read"`
}

// Analyze reads explicitly supplied local source files without executing code.
func Analyze(root string) (Result, error) {
	return AnalyzeWithCompiler(root, "")
}

func AnalyzeWithCompiler(root, compiler string) (Result, error) {
	result := Result{Endpoints: []inventory.Endpoint{}, ScriptParser: "lexical"}
	var scripts []scriptInput
	var scriptBytes int
	if compiler != "" {
		result.ScriptParser = "typescript-ast"
	}
	info, err := os.Lstat(root)
	if err != nil {
		return result, err
	}
	if !info.IsDir() {
		return result, fmt.Errorf("source path must be a directory")
	}
	dst := inventory.New()
	nextProject := isNextProject(root)
	err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if file != root {
				if nextProject && entry.Name() == ".next" {
					return filepath.SkipDir
				}
				switch entry.Name() {
				case ".git", "vendor", "node_modules":
					return filepath.SkipDir
				}
			}
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 || !supportedSource(entry.Name()) {
			return nil
		}
		if result.Files+result.Skipped+len(scripts) >= maxFiles {
			result.Truncated = true
			return filepath.SkipAll
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > maxFile {
			result.Skipped++
			result.Truncated = true
			return nil
		}
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(f, maxFile+1))
		f.Close()
		if err != nil {
			return err
		}
		if len(data) > maxFile {
			result.Skipped++
			return nil
		}
		if result.BytesRead+len(data) > maxSourceBytes {
			result.Truncated = true
			return filepath.SkipAll
		}
		result.BytesRead += len(data)
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		var entries []inventory.Endpoint
		if strings.EqualFold(filepath.Ext(file), ".go") {
			set := token.NewFileSet()
			tree, err := parser.ParseFile(set, file, data, parser.SkipObjectResolution)
			if err != nil {
				result.Skipped++
				result.Truncated = true
				return nil
			}
			entries = routes(set, tree, rel)
		} else if compiler != "" {
			if len(scripts) >= maxCompilerFiles || scriptBytes+len(data) > maxCompilerBytes {
				result.Skipped++
				result.Truncated = true
				return nil
			}
			_, appRoute, route := nextRoute(rel)
			scripts = append(scripts, scriptInput{File: rel, Source: string(data), RouteExports: nextProject && route && appRoute})
			scriptBytes += len(data)
			return nil
		} else {
			entries = scriptReferences(data, rel)
			if nextProject {
				addNextRoute(dst, rel, nil)
			}
		}
		result.Files++
		for _, e := range entries {
			dst.Add(e)
		}
		return nil
	})
	if err != nil {
		return result, err
	}
	if len(scripts) > 0 {
		parsed, err := analyzeScripts(compiler, scripts)
		if err != nil {
			return result, err
		}
		for i, file := range parsed {
			result.Issues = appendIssues(result.Issues, scripts[i].File, file.Issues)
			result.ParseDiagnostics += file.Diagnostics
			if file.Diagnostics > 0 {
				result.Skipped++
				result.Truncated = true
				continue
			}
			result.Files++
			if nextProject {
				addNextRoute(dst, scripts[i].File, file.RouteMethods)
			}
			result.Truncated = result.Truncated || file.Truncated
			for _, endpoint := range file.Endpoints {
				dst.Add(endpoint)
			}
		}
	}
	result.Endpoints = dst.Endpoints()
	return result, nil
}

func supportedSource(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".go":
		return !strings.HasSuffix(name, "_test.go")
	case ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".mts", ".cts":
		return true
	default:
		return false
	}
}

func routes(set *token.FileSet, tree *ast.File, file string) []inventory.Endpoint {
	var result []inventory.Endpoint
	// Resolve direct net/http package aliases, not arbitrary receiver methods.
	aliases := map[string]bool{}
	for _, imp := range tree.Imports {
		if imp.Path.Value == `"net/http"` {
			name := "http"
			if imp.Name != nil {
				name = imp.Name.Name
			}
			aliases[name] = true
		}
	}
	ast.Inspect(tree, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		fn, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || (fn.Sel.Name != "Handle" && fn.Sel.Name != "HandleFunc") {
			return true
		}
		pkg, ok := fn.X.(*ast.Ident)
		if !ok || !aliases[pkg.Name] {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		if e, ok := declaration(lit.Value); ok {
			e.Sources = []string{fmt.Sprintf("%s:%d", file, set.Position(call.Pos()).Line)}
			result = append(result, e)
		}
		return true
	})
	return result
}
