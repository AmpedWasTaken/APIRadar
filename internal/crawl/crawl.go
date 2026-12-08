package crawl

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/AmpedWasTaken/APIRadar/internal/importer"
	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
	"github.com/AmpedWasTaken/APIRadar/internal/source"
	"github.com/AmpedWasTaken/APIRadar/internal/wordlist"
)

type Config struct {
	URL          string
	Authorized   bool
	DiscoverBase bool
	LabFallback  bool
	Workers      int
	MaxPages     int
	MaxDepth     int
	Proxy        string
	Progress     func(Progress)
	Compiler     string
}

type Result struct {
	Endpoints  []inventory.Endpoint `json:"endpoints"`
	Requests   int                  `json:"requests"`
	Errors     int                  `json:"errors"`
	Truncated  bool                 `json:"truncated"`
	StopReason string               `json:"stop_reason,omitempty"`
	Resources  int                  `json:"resources_analyzed"`
	Coverage   Coverage             `json:"coverage"`
	AST        ASTCoverage          `json:"ast"`
}

type task struct {
	u        *url.URL
	depth    int
	fallback bool
	control  bool
}
type page struct {
	endpoints  []inventory.Endpoint
	links      []*url.URL
	failed     bool
	truncated  bool
	stopReason string
	analyzed   bool
	apiJSON    bool
	status     int
	oversized  bool
	script     *source.ScriptInput
	isScript   bool
	lexical    bool
}

const maxBody = 2 << 20

func Scan(ctx context.Context, c Config) (Result, error) {
	out := Result{Endpoints: []inventory.Endpoint{}, Coverage: Coverage{StatusCodes: map[int]int{}}}
	if !c.Authorized {
		return out, fmt.Errorf("confirm authorization with --authorized")
	}
	if c.Workers < 1 || c.Workers > 8 || c.MaxPages < 1 || c.MaxPages > 500 || c.MaxDepth < 0 || c.MaxDepth > 5 {
		return out, fmt.Errorf("invalid crawl limits")
	}
	root, err := url.Parse(c.URL)
	if err != nil || !valid(root) {
		return out, fmt.Errorf("expected HTTP(S) URL without credentials")
	}
	root = clean(root)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	if c.Proxy != "" {
		p, err := url.Parse(c.Proxy)
		if err != nil || p.Hostname() == "" || (p.Scheme != "http" && p.Scheme != "https") || p.RawQuery != "" || p.ForceQuery || p.Fragment != "" || (p.Path != "" && p.Path != "/") {
			return out, fmt.Errorf("expected a fixed HTTP(S) proxy URL")
		}
		transport.Proxy = http.ProxyURL(p)
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	dst := inventory.New()
	var scripts []source.ScriptInput
	var scriptBytes int
	out.AST.Enabled = c.Compiler != ""
	seen := map[string]bool{root.String(): true}
	queue := []task{{u: root, depth: 0}}
	var control page
	crawlQueue := func() {
		for len(queue) > 0 {
			if ctx.Err() != nil {
				out.Truncated = true
				out.StopReason = contextReason(ctx)
				break
			}
			n := c.Workers
			if n > len(queue) {
				n = len(queue)
			}
			batch := queue[:n]
			queue = queue[n:]
			pages := make([]page, n)
			var wg sync.WaitGroup
			for i, t := range batch {
				wg.Add(1)
				go func(i int, t task) { defer wg.Done(); pages[i] = fetch(ctx, client, root, t.u, c.Compiler != "") }(i, t)
			}
			wg.Wait()
			out.Requests += n
			for i, p := range pages {
				if batch[i].fallback {
					out.Coverage.FallbackRequests++
					if batch[i].control {
						control = p
					}
					if batch[i].control || !p.apiJSON {
						p.endpoints, p.links, p.script = nil, nil, nil
						p.isScript, p.lexical = false, false
					}
				}
				if p.isScript {
					out.Coverage.ScriptResources++
				}
				if p.lexical {
					out.Coverage.LexicalScripts++
				}
				if p.script != nil {
					if len(scripts) >= maxASTFiles || scriptBytes+len(p.script.Source) > maxASTBytes {
						out.AST.Skipped++
						out.Truncated = true
						out.runLexical(*p.script, dst)
					} else {
						scripts = append(scripts, *p.script)
						scriptBytes += len(p.script.Source)
					}
				}
				if p.status != 0 {
					out.Coverage.StatusCodes[p.status]++
				}
				if p.oversized {
					out.Coverage.Oversized++
				}
				if p.failed {
					out.Errors++
				}
				if p.analyzed {
					out.Resources++
				}
				if p.stopReason != "" && out.StopReason == "" {
					out.StopReason = p.stopReason
					out.Truncated = true
				}
				if p.truncated {
					out.Truncated = true
				}
				for _, e := range p.endpoints {
					dst.Add(e)
				}
				// Check the conventional API root only for an explicitly authorized origin-root scan.
				// This shares the normal queue, request budget, depth and stop conditions.
				if c.DiscoverBase && root.Path == "/" && batch[i].depth == 0 && p.analyzed {
					base := root.ResolveReference(&url.URL{Path: "/api"})
					p.links = append([]*url.URL{base}, p.links...)
				}
				for _, u := range p.links {
					if seen[u.String()] {
						out.Coverage.Duplicates++
						continue
					}
					if batch[i].depth >= c.MaxDepth {
						out.Coverage.DepthLimited++
						out.Truncated = true
						continue
					}
					if len(seen) >= c.MaxPages {
						out.Coverage.BudgetLimited++
						out.Truncated = true
						continue
					}
					seen[u.String()] = true
					queue = append(queue, task{u: u, depth: batch[i].depth + 1})
				}
			}
			if c.Progress != nil {
				c.Progress(Progress{Requests: out.Requests, Resources: out.Resources, Entries: dst.Len(), Queued: len(queue), Errors: out.Errors})
			}
			if out.StopReason != "" {
				break
			}
			// Pace batches, including when a server responds immediately.
			if len(queue) > 0 {
				select {
				case <-ctx.Done():
					out.Truncated = true
				case <-time.After(200 * time.Millisecond):
				}
			}
		}
	}
	crawlQueue()
	if len(scripts) > 0 {
		out.runAST(ctx, c.Compiler, scripts, dst)
	}
	initialScripts := len(scripts)
	if c.LabFallback && dst.Len() == 0 && !out.Truncated && out.Errors == 0 && out.StopReason == "" && ctx.Err() == nil && localLabFallback(root, c) && out.Resources > 0 && len(seen) < c.MaxPages {
		paths, err := wordlist.LabPaths()
		if err != nil {
			out.Coverage.FallbackReason = "dictionary_error"
		} else {
			out.Coverage.FallbackReason = "no_match"
			probe := func(path string, baseline bool) bool {
				u := root.ResolveReference(&url.URL{Path: path})
				if seen[u.String()] || len(seen) >= c.MaxPages || ctx.Err() != nil || out.StopReason != "" {
					return false
				}
				select {
				case <-ctx.Done():
					return false
				case <-time.After(200 * time.Millisecond):
				}
				seen[u.String()] = true
				queue = append(queue, task{u: u, depth: 1, fallback: true, control: baseline})
				crawlQueue()
				return true
			}
			if !probe("/__apiradar_missing_route__", true) || control.apiJSON || control.failed || control.truncated || (control.status != 404 && control.status != 410 && !control.analyzed) {
				out.Coverage.FallbackReason = "inconclusive_control"
			} else {
				for _, path := range paths {
					if ctx.Err() != nil || out.StopReason != "" || out.Errors > 0 {
						out.Coverage.FallbackReason = "stopped"
						break
					}
					if len(seen) >= c.MaxPages {
						out.Coverage.FallbackReason = "budget_limited"
						out.Truncated = true
						break
					}
					if probe(path, false) && dst.Len() > 0 {
						out.Coverage.FallbackReason = "match"
						break
					}
				}
			}
		}
	}
	if len(scripts) > initialScripts {
		// Reanalyze the combined virtual project for cross-file references.
		out.AST.Analyzed = 0
		out.AST.Diagnostics = 0
		out.AST.Issues = nil
		out.runAST(ctx, c.Compiler, scripts, dst)
	}
	if ctx.Err() != nil && out.StopReason == "" {
		out.StopReason = contextReason(ctx)
		out.Truncated = true
	}
	out.Coverage.Unvisited = len(queue)
	if out.Errors > 0 {
		out.Truncated = true
	}
	out.Endpoints = inventory.LinkTemplates(dst.Endpoints())
	return out, nil
}

func valid(u *url.URL) bool {
	return u != nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}
func clean(u *url.URL) *url.URL {
	v := *u
	v.Fragment = ""
	v.RawFragment = ""
	v.RawQuery = ""
	v.ForceQuery = false
	if v.Path == "" {
		v.Path = "/"
	}
	return &v
}
func sameOrigin(a, b *url.URL) bool {
	return a.Scheme == b.Scheme && strings.EqualFold(a.Host, b.Host)
}
func origin(u *url.URL) string { return u.Scheme + "://" + u.Host }

func fetch(ctx context.Context, client *http.Client, root, u *url.URL, collectScript bool) page {
	var p page
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		p.failed = true
		return p
	}
	req.Header.Set("User-Agent", "APIRadar/0.1")
	resp, err := client.Do(req)
	if err != nil {
		p.failed = true
		return p
	}
	defer resp.Body.Close()
	p.status = resp.StatusCode
	if resp.StatusCode == 429 {
		p.failed = true
		p.stopReason = "rate_limited"
		return p
	}
	if resp.StatusCode == 403 {
		p.failed = true
		p.stopReason = "access_denied"
		return p
	}
	if resp.StatusCode == http.StatusMovedPermanently || resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusSeeOther || resp.StatusCode == http.StatusTemporaryRedirect || resp.StatusCode == http.StatusPermanentRedirect {
		if next, err := resp.Location(); err == nil && valid(next) && sameOrigin(root, next) && next.RawQuery == "" && !next.ForceQuery {
			p.links = append(p.links, clean(next))
		}
		return p
	}
	if resp.StatusCode >= 500 {
		p.failed = true
		return p
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		p.failed = true
		return p
	}
	if len(data) > maxBody {
		p.oversized = true
		p.truncated = true
		return p
	}
	kind, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	kind = strings.ToLower(kind)
	if scriptResourceMediaType(kind, u.Path) {
		kind = "application/javascript"
	}
	if (kind == "application/json" || strings.HasSuffix(kind, "+json")) && resp.StatusCode >= 200 && resp.StatusCode < 300 && json.Valid(data) {
		p.apiJSON = true
		e := inventory.Endpoint{Origin: origin(u), Method: "GET", Path: u.EscapedPath(), Evidence: []string{"http"}, StatusCodes: []int{resp.StatusCode}, MediaTypes: []string{kind}, ResponseFields: importer.JSONFields(data)}
		p.endpoints = append(p.endpoints, e)
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			spec := inventory.New()
			if importer.OpenAPI(data, spec) == nil {
				for _, declared := range spec.Endpoints() {
					// The hosting origin does not prove the API server origin.
					p.endpoints = append(p.endpoints, declared)
				}
			}
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return p
	}
	p.analyzed = true
	if scriptMediaType(kind) {
		p.isScript = true
		if collectScript {
			p.script = &source.ScriptInput{File: u.EscapedPath(), Source: string(data)}
		} else {
			p.lexical = true
			p.endpoints = append(p.endpoints, source.ScriptReferences(data, u.EscapedPath())...)
		}
	}
	found, links, limited := analyzeResource(root, u, kind, data)
	p.endpoints = append(p.endpoints, found...)
	p.links = append(p.links, links...)
	p.truncated = p.truncated || limited
	return p
}
