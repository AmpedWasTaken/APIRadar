package inventory

import "testing"

func TestReportDiff(t *testing.T) {
	a, err := ParseReport([]byte(`{"endpoints":[{"method":"GET","path":"/items","parameters":[]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseReport([]byte(`{"endpoints":[{"method":"GET","path":"/items","parameters":[{"name":"limit","in":"query","source":"har"}]},{"method":"POST","path":"/items"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	d := Diff(a, b)
	if len(d.Changed) != 1 || len(d.Added) != 1 || len(d.Removed) != 0 {
		t.Fatalf("unexpected diff: %+v", d)
	}
	if s := Stats(b); s.Entries != 2 || s.Parameters != 1 || s.Methods["POST"] != 1 {
		t.Fatalf("unexpected stats: %+v", s)
	}
	if _, err := ParseReport([]byte(`{}`)); err == nil {
		t.Fatal("invalid report accepted")
	}
}
