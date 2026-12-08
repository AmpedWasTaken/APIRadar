package importer

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"sort"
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
		// HAR producers may omit the structured params array for form submissions.
		// Parse bounded raw form data, retaining names only (never values).
		if safeMediaType(r.PostData.MimeType) == "application/x-www-form-urlencoded" && len(r.PostData.Text) <= 1<<20 {
			if values, err := url.ParseQuery(r.PostData.Text); err == nil {
				for _, name := range sortedKeys(values) {
					add(name, "body", "")
				}
			}
		}
		if strings.Contains(strings.ToLower(r.PostData.MimeType), "json") {
			if value, ok := decodeJSON(r.PostData.Text); ok {
				for _, field := range collectFields(value, "body", "har") {
					e.Parameters = append(e.Parameters, field)
				}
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
			if value, ok := decodeJSON(body); ok {
				e.ResponseFields = collectFields(value, "response", "har")
			}
		}
		dst.Add(e)
	}
	return nil
}

const maxFieldRecords = 10000
const maxFieldVisits = 100000

func decodeJSON(data string) (any, bool) {
	var value any
	d := json.NewDecoder(strings.NewReader(data))
	d.UseNumber()
	if d.Decode(&value) != nil {
		return nil, false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return nil, false
	}
	return value, true
}

// Bound work as well as output, and retain deterministic distinct field records.
func collectFields(value any, location, source string) []inventory.Parameter {
	result := []inventory.Parameter{}
	seen := map[inventory.Parameter]struct{}{}
	visits := 0
	var walk func(any, string, int)
	walk = func(value any, path string, depth int) {
		if depth > 16 || visits >= maxFieldVisits || len(result) >= maxFieldRecords {
			return
		}
		visits++
		kind := ""
		switch value.(type) {
		case map[string]any:
			kind = "object"
		case []any:
			kind = "array"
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
			field := inventory.Parameter{Name: path, In: location, Type: kind, Source: source}
			if _, exists := seen[field]; !exists {
				seen[field] = struct{}{}
				result = append(result, field)
			}
		}
		switch v := value.(type) {
		case map[string]any:
			keys := make([]string, 0, len(v))
			for key := range v {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				if visits >= maxFieldVisits || len(result) >= maxFieldRecords {
					break
				}
				next := key
				if path != "" {
					next = path + "." + key
				}
				walk(v[key], next, depth+1)
			}
		case []any:
			for _, child := range v {
				if visits >= maxFieldVisits || len(result) >= maxFieldRecords {
					break
				}
				walk(child, path+"[]", depth+1)
			}
		}
	}
	walk(value, "", 0)
	return result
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
	for _, path := range sortedKeys(doc.Paths) {
		item := doc.Paths[path]
		if !strings.HasPrefix(path, "/") {
			continue
		}
		var common []parameter
		if raw := item["parameters"]; raw != nil {
			if err := json.Unmarshal(raw, &common); err != nil {
				return fmt.Errorf("path parameters: %w", err)
			}
		}
		for _, m := range sortedKeys(item) {
			raw := item[m]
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
			requestVisits := 0
			for _, mediaType := range sortedKeys(request.Content) {
				c := request.Content[mediaType]
				if mediaType = safeMediaType(mediaType); mediaType != "" {
					e.RequestMediaTypes = append(e.RequestMediaTypes, mediaType)
				}
				schemaFields(c.Schema, "", "body", 0, doc, &e.Parameters, &requestVisits)
			}
			responseVisits := 0
			for _, code := range sortedKeys(op.Responses) {
				response := op.Responses[code]
				if n, err := strconv.Atoi(code); err == nil && n >= 100 && n <= 599 {
					e.DeclaredStatusCodes = append(e.DeclaredStatusCodes, n)
				}
				response = resolveBody(response, "responses", doc.Components.Responses)
				for _, mediaType := range sortedKeys(response.Content) {
					c := response.Content[mediaType]
					schemaFields(c.Schema, "", "response", 0, doc, &e.ResponseFields, &responseVisits)
				}
			}
			dst.Add(e)
		}
	}
	return nil
}

const maxSchemaVisits = 20000

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Depth, field and work budgets limit recursive or unusually large schemas.
func schemaFields(s schema, path, location string, depth int, d document, out *[]inventory.Parameter, visits *int) {
	if depth > 16 || len(*out) >= maxFieldRecords || *visits >= maxSchemaVisits {
		return
	}
	*visits = *visits + 1
	s = resolveSchema(s, d)
	for _, child := range s.AllOf {
		if *visits >= maxSchemaVisits || len(*out) >= maxFieldRecords {
			return
		}
		schemaFields(child, path, location, depth+1, d, out, visits)
	}
	names := make([]string, 0, len(s.Properties))
	for name := range s.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		child := s.Properties[name]
		if len(*out) >= maxFieldRecords || *visits >= maxSchemaVisits {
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
		schemaFields(child, p, location, depth+1, d, out, visits)
	}
	if s.Items != nil {
		schemaFields(*s.Items, path+"[]", location, depth+1, d, out, visits)
	}
}

// JSONFields returns structural field names and types, never field values.
func JSONFields(data []byte) []inventory.Parameter {
	value, ok := decodeJSON(string(data))
	if !ok {
		return nil
	}
	return collectFields(value, "response", "http")
}
