package source

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

var nextParam = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func isNextProject(root string) bool {
	name := filepath.Join(root, "package.json")
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxFile {
		return false
	}
	file, err := os.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxFile+1))
	if err != nil || len(data) > maxFile {
		return false
	}
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return false
	}
	return pkg.Dependencies["next"] != "" || pkg.DevDependencies["next"] != ""
}

// nextRoute recognizes conventional local Next.js file routes. It deliberately
// does not evaluate next.config, middleware, rewrites, or deployment settings.
func nextRoute(file string) (inventory.Endpoint, bool, bool) {
	parts := strings.Split(file, "/")
	if len(parts) > 0 && parts[0] == "src" {
		parts = parts[1:]
	}
	if len(parts) < 2 {
		return inventory.Endpoint{}, false, false
	}
	last := parts[len(parts)-1]
	ext := filepath.Ext(last)
	switch ext {
	case ".js", ".jsx", ".ts", ".tsx":
	default:
		return inventory.Endpoint{}, false, false
	}
	name := strings.TrimSuffix(last, ext)
	app := parts[0] == "app" && name == "route"
	pages := parts[0] == "pages" && len(parts) >= 3 && parts[1] == "api"
	if !app && !pages {
		return inventory.Endpoint{}, false, false
	}
	segments := append([]string(nil), parts[1:len(parts)-1]...)
	if pages && name != "index" {
		segments = append(segments, name)
	}
	e := inventory.Endpoint{
		Method:   "UNKNOWN",
		Evidence: []string{"next-route-file"},
		Sources:  []string{file},
	}
	var route []string
	for _, segment := range segments {
		if app && strings.HasPrefix(segment, "(") {
			if strings.HasSuffix(segment, ")") && !strings.HasPrefix(segment, "(.") {
				continue
			}
			return inventory.Endpoint{}, false, false
		}
		if app && (strings.HasPrefix(segment, "_") || strings.HasPrefix(segment, "@")) {
			return inventory.Endpoint{}, false, false
		}
		if strings.HasPrefix(segment, "[") {
			optional := strings.HasPrefix(segment, "[[...") && strings.HasSuffix(segment, "]]")
			catchAll := strings.HasPrefix(segment, "[...") && strings.HasSuffix(segment, "]")
			param := strings.Trim(segment, "[]")
			param = strings.TrimPrefix(param, "...")
			if !nextParam.MatchString(param) || (!optional && !catchAll && segment != "["+param+"]") {
				return inventory.Endpoint{}, false, false
			}
			suffix := ""
			if optional || catchAll {
				suffix = "..."
			}
			route = append(route, "{"+param+suffix+"}")
			e.Parameters = append(e.Parameters, inventory.Parameter{
				Name: param, In: "path", Required: !optional, Source: "next-route-file",
			})
			continue
		}
		if segment == "" || strings.ContainsAny(segment, "[]?#{}\\") {
			return inventory.Endpoint{}, false, false
		}
		route = append(route, segment)
	}
	e.Path = "/" + strings.Join(route, "/")
	return e, app, true
}

func addNextRoute(dst *inventory.Inventory, file string, methods []string) {
	e, app, ok := nextRoute(file)
	if !ok {
		return
	}
	if app && len(methods) > 0 {
		for _, method := range methods {
			declared := e
			declared.Method = method
			declared.Evidence = []string{"next-source", "next-route-file"}
			dst.Add(declared)
		}
		return
	}
	dst.Add(e)
}
