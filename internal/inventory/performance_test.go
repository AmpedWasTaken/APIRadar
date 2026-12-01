package inventory

import (
	"fmt"
	"testing"
)

func TestSnapshotIsolation(t *testing.T) {
	var dst Inventory
	e := Endpoint{
		Method:             "GET",
		Path:               "/items",
		Evidence:           []string{"har"},
		TemplateCandidates: []string{"/{name}"},
		Parameters:         []Parameter{{Name: "limit", In: "query"}},
	}
	dst.Add(e)
	first := dst.Endpoints()
	first[0].Parameters[0].Name = "changed"
	first[0].Evidence[0] = "changed"
	dst.Add(e)
	got := dst.Endpoints()[0]
	if len(got.Parameters) != 1 || got.Parameters[0].Name != "limit" ||
		got.Evidence[0] != "har" || len(got.TemplateCandidates) != 1 {
		t.Fatalf("snapshot mutation or lost metadata: %+v", got)
	}
}

func BenchmarkInventoryMerge(b *testing.B) {
	params := make([]Parameter, 1000)
	for i := range params {
		params[i] = Parameter{Name: fmt.Sprintf("field_%d", i), In: "body", Source: "har"}
	}
	e := Endpoint{Method: "POST", Path: "/items", Parameters: params}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dst := New()
		for j := 0; j < 20; j++ {
			dst.Add(e)
		}
		_ = dst.Endpoints()
	}
}
