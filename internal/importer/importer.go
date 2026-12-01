package importer

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

type namedValue struct {
	Name  string
	Value string
}
type harRequest struct {
	Method      string
	URL         string
	QueryString []namedValue
	Headers     []namedValue
	PostData    struct {
		MimeType string
		Text     string
		Params   []namedValue
	}
}

func HAR(data []byte, dst *inventory.Inventory) error {
	var doc struct {
		Log *struct {
			Entries []struct {
				Request  harRequest
				Response struct {
					Status  int
					Content struct {
						MimeType string
						Text     string
						Encoding string
					}
				}
			}
		}
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("HAR: %w", err)
	}
	if doc.Log == nil {
		return fmt.Errorf("HAR: missing log")
	}
	for _, entry := range doc.Log.Entries {
		r := entry.Request
		u, err := url.Parse(r.URL)
		if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || !method(r.Method) {
			continue
		}
		e := inventory.Endpoint{Origin: u.Scheme + "://" + u.Host, Method: r.Method, Path: u.EscapedPath(), Evidence: []string{"har"}}
		if e.Path == "" {
			e.Path = "/"
		}
		add := func(name, location, kind string) {
			if name != "" {
				e.Parameters = append(e.Parameters, inventory.Parameter{Name: name, In: location, Type: kind, Source: "har"})
			}
		}
		for name := range u.Query() {
			add(name, "query", "")
		}
		for _, p := range r.QueryString {
			add(p.Name, "query", "")
		}
		for _, h := range r.Headers {
			add(strings.ToLower(h.Name), "header", "")
			if indicator := authIndicator(h.Name, h.Value); indicator != "" {
				e.AuthIndicators = append(e.AuthIndicators, indicator)
			}
		}
		if mediaType := safeMediaType(r.PostData.MimeType); mediaType != "" {
			e.RequestMediaTypes = []string{mediaType}
		}
		for _, p := range r.PostData.Params {
			add(p.Name, "body", "")
		}
		if strings.Contains(strings.ToLower(r.PostData.MimeType), "json") {
			var value any
			d := json.NewDecoder(strings.NewReader(r.PostData.Text))
			d.UseNumber()
			if d.Decode(&value) == nil {
				fields(value, "", 0, func(n, t string) { add(n, "body", t) })
			}
		}
		if entry.Response.Status >= 100 && entry.Response.Status <= 599 {
			e.StatusCodes = []int{entry.Response.Status}
		}
		if m := entry.Response.Content.MimeType; m != "" {
			e.MediaTypes = []string{strings.TrimSpace(strings.SplitN(m, ";", 2)[0])}
		}
		if c := entry.Response.Content; strings.Contains(strings.ToLower(c.MimeType), "json") && c.Text != "" {
			body := c.Text
			if c.Encoding == "base64" {
				decoded, err := base64.StdEncoding.DecodeString(body)
				if err != nil {
					body = ""
				} else {
					body = string(decoded)
				}
			} else if c.Encoding != "" {
				body = ""
			}
			var value any
			d := json.NewDecoder(strings.NewReader(body))
			d.UseNumber()
			if d.Decode(&value) == nil {
				fields(value, "", 0, func(n, t string) {
					e.ResponseFields = append(e.ResponseFields, inventory.Parameter{Name: n, In: "response", Type: t, Source: "har"})
				})
			}
		}
		dst.Add(e)
	}
	return nil
}

func fields(value any, path string, depth int, add func(string, string)) {
	if depth > 16 {
		return
	}
	kind := ""
	switch v := value.(type) {
	case map[string]any:
		kind = "object"
		for k, child := range v {
			next := k
			if path != "" {
				next = path + "." + k
			}
			fields(child, next, depth+1, add)
		}
	case []any:
		kind = "array"
		for _, child := range v {
			fields(child, path+"[]", depth+1, add)
		}
	case string:
		kind = "string"
	case json.Number:
		kind = "number"
	case bool:
		kind = "boolean"
	case nil:
		kind = "null"
	}
	if path != "" && kind != "" {
		add(path, kind)
	}
}

func method(s string) bool {
	switch strings.ToUpper(s) {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "TRACE", "CONNECT":
		return true
	}
	return false
}

type schema struct {
	Ref        string `json:"$ref"`
	Type       string
	Properties map[string]schema
	Required   []string
	Items      *schema
	AllOf      []schema
}
type parameter struct {
	Ref      string `json:"$ref"`
	Name     string
	In       string
	Required bool
	Schema   schema
}
type media struct{ Schema schema }
type body struct {
	Ref     string `json:"$ref"`
	Content map[string]media
}
type operation struct {
	Parameters  []parameter
	RequestBody body
	Responses   map[string]body
}
type document struct {
	OpenAPI    string
	Paths      map[string]map[string]json.RawMessage
	Components struct {
		Schemas       map[string]schema
		Parameters    map[string]parameter
		RequestBodies map[string]body
		Responses     map[string]body
	}
}

// componentName accepts only local component references. No network or filesystem reads.
func componentName(ref, group string) string {
	prefix := "#/components/" + group + "/"
	if !strings.HasPrefix(ref, prefix) {
		return ""
	}
	name := strings.TrimPrefix(ref, prefix)
	if name == "" || strings.Contains(name, "/") {
		return ""
	}
	return strings.ReplaceAll(strings.ReplaceAll(name, "~1", "/"), "~0", "~")
}

func resolveParameter(p parameter, d document) (parameter, bool) {
	seen := map[string]bool{}
	for p.Ref != "" {
		n := componentName(p.Ref, "parameters")
		if n == "" || seen[n] || len(seen) >= 16 {
			return p, false
		}
		seen[n] = true
		next, ok := d.Components.Parameters[n]
		if !ok {
			return p, false
		}
		p = next
	}
	return p, true
}
func resolveBody(b body, group string, lookup map[string]body) body {
	seen := map[string]bool{}
	for b.Ref != "" {
		n := componentName(b.Ref, group)
		if n == "" || seen[n] || len(seen) >= 16 {
			return body{}
		}
		seen[n] = true
		next, ok := lookup[n]
		if !ok {
			return body{}
		}
		b = next
	}
	return b
}
func resolveSchema(s schema, d document) schema {
	seen := map[string]bool{}
	for s.Ref != "" {
		n := componentName(s.Ref, "schemas")
		if n == "" || seen[n] || len(seen) >= 16 {
			return schema{}
		}
		seen[n] = true
		next, ok := d.Components.Schemas[n]
		if !ok {
			return schema{}
		}
		s = next
	}
	return s
}

func OpenAPI(data []byte, dst *inventory.Inventory) error {
	var doc document
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("OpenAPI: %w", err)
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.") || doc.Paths == nil {
		return fmt.Errorf("expected OpenAPI 3.x JSON with paths")
	}
	for path, item := range doc.Paths {
		if !strings.HasPrefix(path, "/") {
			continue
		}
		var common []parameter
		if raw := item["parameters"]; raw != nil {
			if err := json.Unmarshal(raw, &common); err != nil {
				return fmt.Errorf("path parameters: %w", err)
			}
		}
		for m, raw := range item {
			if !method(m) {
				continue
			}
			var op operation
			if err := json.Unmarshal(raw, &op); err != nil {
				return fmt.Errorf("operation: %w", err)
			}
			e := inventory.Endpoint{Method: m, Path: path, Evidence: []string{"openapi"}}
			params := map[[2]string]parameter{}
			for _, group := range [][]parameter{common, op.Parameters} {
				for _, p := range group {
					p, ok := resolveParameter(p, doc)
					if ok && p.Name != "" && p.In != "" {
						params[[2]string{p.Name, p.In}] = p
					}
				}
			}
			for _, p := range params {
				e.Parameters = append(e.Parameters, inventory.Parameter{Name: p.Name, In: p.In, Type: resolveSchema(p.Schema, doc).Type, Required: p.Required, Source: "openapi"})
			}
			request := resolveBody(op.RequestBody, "requestBodies", doc.Components.RequestBodies)
			for mediaType, c := range request.Content {
				if mediaType = safeMediaType(mediaType); mediaType != "" {
					e.RequestMediaTypes = append(e.RequestMediaTypes, mediaType)
				}
				schemaFields(c.Schema, "", "body", 0, doc, &e.Parameters)
			}
			for code, response := range op.Responses {
				if n, err := strconv.Atoi(code); err == nil && n >= 100 && n <= 599 {
					e.DeclaredStatusCodes = append(e.DeclaredStatusCodes, n)
				}
				response = resolveBody(response, "responses", doc.Components.Responses)
				for _, c := range response.Content {
					schemaFields(c.Schema, "", "response", 0, doc, &e.ResponseFields)
				}
			}
			dst.Add(e)
		}
	}
	return nil
}

// Depth and field budgets limit recursive or unusually large schemas.
func schemaFields(s schema, path, location string, depth int, d document, out *[]inventory.Parameter) {
	if depth > 16 || len(*out) >= 10000 {
		return
	}
	s = resolveSchema(s, d)
	for _, child := range s.AllOf {
		schemaFields(child, path, location, depth+1, d, out)
	}
	for name, child := range s.Properties {
		if len(*out) >= 10000 {
			return
		}
		p := name
		if path != "" {
			p = path + "." + name
		}
		required := false
		for _, r := range s.Required {
			if r == name {
				required = true
				break
			}
		}
		*out = append(*out, inventory.Parameter{Name: p, In: location, Type: resolveSchema(child, d).Type, Required: required, Source: "openapi"})
		schemaFields(child, p, location, depth+1, d, out)
	}
	if s.Items != nil {
		schemaFields(*s.Items, path+"[]", location, depth+1, d, out)
	}
}

// JSONFields returns structural field names and types, never field values.
func JSONFields(data []byte) []inventory.Parameter {
	var value any
	d := json.NewDecoder(strings.NewReader(string(data)))
	d.UseNumber()
	if d.Decode(&value) != nil {
		return nil
	}
	var result []inventory.Parameter
	fields(value, "", 0, func(n, t string) {
		if len(result) < 10000 {
			result = append(result, inventory.Parameter{Name: n, In: "response", Type: t, Source: "http"})
		}
	})
	return result
}
