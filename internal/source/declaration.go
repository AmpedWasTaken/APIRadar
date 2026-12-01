package source

import (
	"strconv"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

// Recognize literal Go 1.22 ServeMux patterns. Unknown methods stay unknown.
func declaration(literal string) (inventory.Endpoint, bool) {
	pattern, err := strconv.Unquote(literal)
	if err != nil {
		return inventory.Endpoint{}, false
	}
	method := "UNKNOWN"
	if parts := strings.Fields(pattern); len(parts) == 2 {
		switch parts[0] {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "CONNECT", "TRACE":
			method, pattern = parts[0], parts[1]
		default:
			return inventory.Endpoint{}, false
		}
	}
	if !strings.HasPrefix(pattern, "/") || strings.ContainsAny(pattern, " \t\r\n?#") {
		return inventory.Endpoint{}, false
	}
	e := inventory.Endpoint{Method: method, Path: pattern, Evidence: []string{"go-source"}}
	for _, segment := range strings.Split(pattern, "/") {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			name := strings.TrimSuffix(segment[1:len(segment)-1], "...")
			if name != "" && name != "$" {
				e.Parameters = append(e.Parameters, inventory.Parameter{
					Name: name, In: "path", Required: true, Source: "go-source",
				})
			}
		}
	}
	return e, true
}
