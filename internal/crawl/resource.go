package crawl

import (
	"html"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

const maxMatches = 5000

var htmlLinks = regexp.MustCompile("(?is)<(?:a|link|script)\\b[^>]*?\\s(?:href|src)\\s*=\\s*(?:\"([^\"]*)\"|'([^']*)')")
var scriptImports = regexp.MustCompile("(?m)\\b(?:import\\s*(?:\\(\\s*|[^;\\r\\n]*?\\sfrom\\s+)?|export\\s+[^;\\r\\n]*?\\sfrom\\s+)[\"']([^\"'\\r\\n]+)[\"']")
var cssImports = regexp.MustCompile("(?i)@import\\s+(?:url\\(\\s*)?[\"']([^\"']+)[\"']")
var quoted = regexp.MustCompile("[\"'\x60]((?:https?://[^\\s\"'\x60]+|/[^\\s\"'\x60]*))[\"'\x60]")

func analyzeResource(root, u *url.URL, kind string, data []byte) ([]inventory.Endpoint, []*url.URL, bool) {
	var endpoints []inventory.Endpoint
	var links []*url.URL
	limited := false
	content := string(data)
	addLink := func(raw string, staticOnly bool) {
		ref, err := url.Parse(html.UnescapeString(raw))
		if err != nil || ref.RawQuery != "" || ref.ForceQuery || raw == "" || strings.HasPrefix(raw, "#") {
			return
		}
		if staticOnly && !(strings.HasPrefix(raw, "./") || strings.HasPrefix(raw, "../") || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://")) {
			return
		}
		v := u.ResolveReference(ref)
		if !valid(v) || !sameOrigin(root, v) {
			return
		}
		if staticOnly && (!staticResource(v.Path) || apiPath(v.Path)) {
			return
		}
		links = append(links, clean(v))
	}
	matches := func(re *regexp.Regexp) [][]string {
		m := re.FindAllStringSubmatch(content, maxMatches+1)
		if len(m) > maxMatches {
			limited = true
			m = m[:maxMatches]
		}
		return m
	}
	isHTML := kind == "text/html" || kind == "application/xhtml+xml"
	isJS := kind == "application/javascript" || kind == "text/javascript" || kind == "application/ecmascript" || kind == "text/ecmascript"
	isCSS := kind == "text/css"
	isJSON := kind == "application/json" || strings.HasSuffix(kind, "+json")
	if isHTML {
		for _, m := range matches(htmlLinks) {
			raw := m[1]
			if raw == "" {
				raw = m[2]
			}
			addLink(raw, false)
		}
	}
	if isHTML || isJS {
		for _, m := range matches(scriptImports) {
			addLink(m[1], true)
		}
	}
	if isCSS || isHTML {
		for _, m := range matches(cssImports) {
			addLink(m[1], true)
		}
	}
	if isHTML || isJS || isJSON || isCSS {
		for _, m := range matches(quoted) {
			raw := html.UnescapeString(m[1])
			ref, err := url.Parse(raw)
			if err != nil {
				continue
			}
			v := u.ResolveReference(ref)
			if !valid(v) || !sameOrigin(root, v) {
				continue
			}
			if staticResource(v.Path) && !apiPath(v.Path) {
				addLink(raw, true)
			}
			if !apiPath(v.Path) {
				continue
			}
			e := inventory.Endpoint{Origin: origin(v), Method: "UNKNOWN", Path: v.EscapedPath(), Evidence: []string{"resource-reference"}, Sources: []string{u.EscapedPath()}}
			for name := range v.Query() {
				e.Parameters = append(e.Parameters, inventory.Parameter{Name: name, In: "query", Source: "resource-reference"})
			}
			endpoints = append(endpoints, e)
		}
	}
	return endpoints, links, limited
}

func staticResource(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".js", ".mjs", ".cjs", ".css", ".json", ".webmanifest":
		return true
	}
	return false
}
func apiPath(p string) bool {
	for _, part := range strings.Split(strings.ToLower(p), "/") {
		if part == "api" || part == "graphql" {
			return true
		}
	}
	return false
}
