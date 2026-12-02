package source

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

//go:embed typescript.cjs
var compilerScript string

const maxCompilerBytes = 32 << 20
const maxCompilerFiles = 1000

type scriptInput struct {
	File         string `json:"file"`
	Source       string `json:"source"`
	RouteExports bool   `json:"route_exports,omitempty"`
}

type scriptOutput struct {
	Diagnostics  int                  `json:"diagnostics"`
	Endpoints    []inventory.Endpoint `json:"endpoints"`
	Truncated    bool                 `json:"truncated"`
	Issues       []ParseIssue         `json:"issues,omitempty"`
	RouteMethods []string             `json:"route_methods,omitempty"`
}

type boundedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.buf.Len() {
		return 0, errors.New("AST output exceeds limit")
	}
	return b.buf.Write(p)
}

func analyzeScripts(compiler string, inputs []scriptInput) ([]scriptOutput, error) {
	return AnalyzeScriptBatch(context.Background(), compiler, inputs)
}

// ScriptInput and ScriptOutput describe source text supplied by an authorized caller.
type ScriptInput = scriptInput
type ScriptOutput = scriptOutput

// AnalyzeScriptBatch performs bounded, offline analysis of supplied script text.
func AnalyzeScriptBatch(parent context.Context, compiler string, inputs []ScriptInput) ([]ScriptOutput, error) {
	if compiler != BundledCompiler {
		if !filepath.IsAbs(compiler) {
			return nil, errors.New("provide an absolute path to a trusted TypeScript compiler JS file")
		}
		info, err := os.Stat(compiler)
		if err != nil || !info.Mode().IsRegular() {
			return nil, errors.New("TypeScript compiler file unavailable")
		}
	}
	if len(inputs) > maxCompilerFiles {
		return nil, errors.New("AST input exceeds file limit")
	}
	total := 0
	for _, input := range inputs {
		total += len(input.Source)
		if total > maxCompilerBytes || len(input.Source) > maxFile {
			return nil, errors.New("AST input exceeds source limit")
		}
	}
	data, err := json.Marshal(inputs)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	defer cancel()
	node := "node"
	if compiler == BundledCompiler {
		var cleanup func()
		node, compiler, cleanup, err = unpackRuntime()
		if err != nil {
			return nil, err
		}
		defer cleanup()
	}
	cmd := exec.CommandContext(ctx, node, "--max-old-space-size=384", "-e", compilerScript, "--", compiler)
	cmd.Stdin = bytes.NewReader(data)
	cmd.Env = []string{}
	for _, entry := range os.Environ() {
		key := strings.ToUpper(strings.SplitN(entry, "=", 2)[0])
		if !strings.HasPrefix(key, "NODE_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	var out boundedBuffer
	out.limit = 32 << 20
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("TypeScript AST worker failed: %w", err)
	}
	var results []scriptOutput
	if err := json.Unmarshal(out.buf.Bytes(), &results); err != nil || len(results) != len(inputs) {
		return nil, errors.New("invalid TypeScript AST worker output")
	}
	return results, nil
}
