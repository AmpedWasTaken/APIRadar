package crawl

import (
	"reflect"
	"testing"
)

func TestHTMLReferences(t *testing.T) {
	data := []byte(`<!-- <a href="/fake"> -->
<a href=/items>Items</a><SCRIPT SRC="/app.js"></SCRIPT>
<link href="/style.css"><script>const s = '<a href="/fake2">';</script>
<a title="a > b" href="/products?x=1&amp;y=2">Products</a>`)
	got, limited := htmlReferences(data)
	want := []string{"/items", "/app.js", "/style.css", "/products?x=1&y=2"}
	if limited || !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected HTML references: %v (limited=%v)", got, limited)
	}
}
