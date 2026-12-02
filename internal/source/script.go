package source

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

// This is a conservative lexical pass, not a complete JavaScript parser.
var scriptToken = regexp.MustCompile("(?s)//[^\\r\\n]*|/\\*.*?\\*/|\"(?:\\\\.|[^\"\\\\])*\"|'(?:\\\\.|[^'\\\\])*'|\\x60(?:\\\\.|[^\\x60\\\\])*\\x60|[A-Za-z_$][A-Za-z0-9_$]*|[^\\s]")

type scriptLexeme struct {
	text string
	line int
}

// ScriptReferences returns conservative request references from supplied source text.
// It does not execute the script or establish the runtime origin.
func ScriptReferences(data []byte, file string) []inventory.Endpoint {
	return scriptReferences(data, file)
}

func scriptReferences(data []byte, file string) []inventory.Endpoint {
	tokens := tokenizeScript(string(data))
	var result []inventory.Endpoint
	for i, t := range tokens {
		if i > 0 && tokens[i-1].text == "." {
			continue
		}
		var method string
		var arg int
		switch {
		case t.text == "fetch" && tokenIs(tokens, i+1, "("):
			method, arg = "UNKNOWN", i+2
			if tokenIs(tokens, arg+1, ")") {
				method = "GET"
			}
		case t.text == "axios" && tokenIs(tokens, i+1, ".") && tokenIs(tokens, i+3, "("):
			method = strings.ToUpper(tokens[i+2].text)
			switch method {
			case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
				arg = i + 4
			default:
				continue
			}
		default:
			continue
		}
		if arg >= len(tokens) || (!tokenIs(tokens, arg+1, ")") && !tokenIs(tokens, arg+1, ",")) {
			continue
		}
		raw, ok := literalString(tokens[arg].text)
		if !ok {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Host != "" || u.Scheme != "" || u.User != nil ||
			!strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || u.Fragment != "" {
			continue
		}
		e := inventory.Endpoint{
			Method:   method,
			Path:     u.EscapedPath(),
			Evidence: []string{"script-source-reference"},
			Sources:  []string{fmt.Sprintf("%s:%d", file, t.line)},
		}
		for name := range u.Query() {
			e.Parameters = append(e.Parameters, inventory.Parameter{
				Name: name, In: "query", Source: "script-source-reference",
			})
		}
		result = append(result, e)
	}
	return result
}

func tokenIs(tokens []scriptLexeme, i int, value string) bool {
	return i < len(tokens) && tokens[i].text == value
}

func literalString(s string) (string, bool) {
	if len(s) < 2 || (s[0] != '\'' && s[0] != '"') || s[len(s)-1] != s[0] {
		return "", false
	}
	value := s[1 : len(s)-1]
	if strings.ContainsAny(value, "\\\r\n") {
		return "", false
	}
	return value, true
}

func tokenizeScript(input string) []scriptLexeme {
	var tokens []scriptLexeme
	line, last := 1, 0
	for _, span := range scriptToken.FindAllStringIndex(input, -1) {
		line += strings.Count(input[last:span[0]], "\n")
		text := input[span[0]:span[1]]
		if !strings.HasPrefix(text, "//") && !strings.HasPrefix(text, "/*") {
			tokens = append(tokens, scriptLexeme{text: text, line: line})
		}
		line += strings.Count(text, "\n")
		last = span[1]
	}
	return tokens
}
