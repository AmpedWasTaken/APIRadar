package inventory

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var pathVariable = regexp.MustCompile(`\{([a-zA-Z_][a-zA-Z0-9_.-]*)\}`)

// OpenAPIDraft exports one inventory origin. Evidence is retained in extensions;
// it is not promoted to an assertion about the server's full API contract.
func OpenAPIDraft(entries []Endpoint, origin string) (map[string]any, error) {
	paths := map[string]any{}
	excluded := 0
	for _, e := range entries {
		if e.Origin != origin {
			continue
		}
		method := strings.ToLower(e.Method)
		switch method {
		case "get", "post", "put", "patch", "delete", "head", "options", "trace":
		default:
			excluded++
			continue
		}
		if !strings.HasPrefix(e.Path, "/") || strings.ContainsAny(e.Path, "?# \t\r\n") ||
			strings.ContainsAny(pathVariable.ReplaceAllString(e.Path, ""), "{}") {
			excluded++
			continue
		}
		responses := map[string]any{}
		for _, code := range e.DeclaredStatusCodes {
			if code >= 100 && code <= 599 {
				responses[strconv.Itoa(code)] = map[string]any{"description": "Declared response"}
			}
		}
		for _, code := range e.StatusCodes {
			if code >= 100 && code <= 599 {
				if _, exists := responses[strconv.Itoa(code)]; !exists {
					responses[strconv.Itoa(code)] = map[string]any{"description": "Recorded response"}
				}
			}
		}
		if len(responses) == 0 {
			responses["default"] = map[string]any{"description": "Response not inventoried"}
		}
		parameters := []map[string]any{}
		for _, match := range pathVariable.FindAllStringSubmatch(e.Path, -1) {
			found := false
			for _, p := range parameters {
				if p["name"] == match[1] {
					found = true
				}
			}
			if !found {
				parameters = append(parameters, map[string]any{
					"name": match[1], "in": "path", "required": true, "schema": map[string]any{},
				})
			}
		}
		op := map[string]any{
			"responses":         responses,
			"x-apiradar-record": e,
		}
		if len(parameters) > 0 {
			op["parameters"] = parameters
		}
		item, ok := paths[e.Path].(map[string]any)
		if !ok {
			item = map[string]any{}
			paths[e.Path] = item
		}
		item[method] = op
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no exportable operations for selected origin")
	}
	doc := map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":       "APIRadar inventory",
			"version":     "0.1.0",
			"description": "Partial draft from recorded or declared evidence. Review before use.",
		},
		"paths":               paths,
		"x-apiradar-excluded": excluded,
	}
	if origin != "" {
		doc["servers"] = []map[string]string{{"url": origin}}
	}
	return doc, nil
}
