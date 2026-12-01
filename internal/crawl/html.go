package crawl

import (
	"bytes"
	"io"

	"golang.org/x/net/html"
)

// htmlReferences reads actual link attributes, ignoring text, comments and
// raw script bodies. The caller still enforces the existing crawl policy.
func htmlReferences(data []byte) ([]string, bool) {
	z := html.NewTokenizer(bytes.NewReader(data))
	z.SetMaxBuf(maxBody)
	var refs []string

	for {
		switch z.Next() {
		case html.ErrorToken:
			return refs, z.Err() != io.EOF
		case html.StartTagToken, html.SelfClosingTagToken:
			token := z.Token()
			var attribute string
			switch token.Data {
			case "a", "link":
				attribute = "href"
			case "script":
				attribute = "src"
			default:
				continue
			}
			for _, attr := range token.Attr {
				if attr.Key != attribute || attr.Namespace != "" {
					continue
				}
				if len(refs) >= maxMatches {
					return refs, true
				}
				refs = append(refs, attr.Val)
				break
			}
		}
	}
}
