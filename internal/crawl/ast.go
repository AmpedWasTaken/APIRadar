package crawl

import (
	"context"
	"path"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
	"github.com/AmpedWasTaken/APIRadar/internal/source"
)

const maxASTFiles = 128
const maxASTBytes = 16 << 20

type ASTCoverage struct {
	Enabled     bool                `json:"enabled"`
	Analyzed    int                 `json:"analyzed"`
	Skipped     int                 `json:"skipped"`
	Diagnostics int                 `json:"diagnostics"`
	Failed      bool                `json:"failed"`
	Issues      []source.ParseIssue `json:"parse_issues,omitempty"`
}

func scriptMediaType(kind string) bool {
	switch kind {
	case "application/javascript", "text/javascript", "application/ecmascript", "text/ecmascript":
		return true
	default:
		return false
	}
}

// Some static hosts serve script files with a generic content type.
func scriptResourceMediaType(kind, name string) bool {
	if scriptMediaType(kind) {
		return true
	}
	if kind != "" && kind != "application/octet-stream" && kind != "text/plain" {
		return false
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".js", ".mjs", ".cjs":
		return true
	}
	return false
}

func (r *Result) runLexical(script source.ScriptInput, dst *inventory.Inventory) {
	r.Coverage.LexicalScripts++
	for _, endpoint := range source.ScriptReferences([]byte(script.Source), script.File) {
		dst.Add(endpoint)
	}
}

// The parser receives only resources already downloaded by the crawler.
// Runtime origin is not known for source references, so keep it unspecified.
func (r *Result) runAST(ctx context.Context, compiler string, scripts []source.ScriptInput, dst *inventory.Inventory) {
	results, err := source.AnalyzeScriptBatch(ctx, compiler, scripts)
	if err != nil {
		r.AST.Failed = true
		r.AST.Skipped += len(scripts)
		r.Truncated = true
		for _, script := range scripts {
			if ctx.Err() != nil {
				break
			}
			r.runLexical(script, dst)
		}
		return
	}
	for i, result := range results {
		for _, issue := range result.Issues {
			if len(r.AST.Issues) >= 100 {
				break
			}
			issue.File = scripts[i].File
			r.AST.Issues = append(r.AST.Issues, issue)
		}
		r.AST.Diagnostics += result.Diagnostics
		if result.Diagnostics > 0 {
			r.AST.Skipped++
			r.Truncated = true
			r.runLexical(scripts[i], dst)
			continue
		}
		r.AST.Analyzed++
		r.Truncated = r.Truncated || result.Truncated
		for _, endpoint := range result.Endpoints {
			endpoint.Origin = ""
			dst.Add(endpoint)
		}
	}
}
