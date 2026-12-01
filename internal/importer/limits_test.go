package importer

import (
	"fmt"
	"strings"
	"testing"
)

func TestJSONFieldLimits(t *testing.T) {
	if got := JSONFields([]byte(`{"a":1} {"b":2}`)); len(got) != 0 {
		t.Fatalf("accepted trailing JSON: %+v", got)
	}
	data := "[" + strings.Repeat(`{"id":1},`, 2000) + `{"id":"text"}]`
	fields := JSONFields([]byte(data))
	if len(fields) != 3 {
		t.Fatalf("expected distinct field records, got %+v", fields)
	}
	var large strings.Builder
	large.WriteByte('{')
	for i := 0; i < maxFieldRecords+100; i++ {
		if i > 0 {
			large.WriteByte(',')
		}
		fmt.Fprintf(&large, "%q:1", fmt.Sprintf("field_%05d", i))
	}
	large.WriteByte('}')
	first := JSONFields([]byte(large.String()))
	second := JSONFields([]byte(large.String()))
	if len(first) != maxFieldRecords || len(second) != len(first) {
		t.Fatal("field budget not enforced")
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatal("non-deterministic field selection")
		}
	}
}

func FuzzJSONFields(f *testing.F) {
	f.Add([]byte(`{"items":[{"name":"example"}]}`))
	f.Add([]byte(`{"broken":`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			return
		}
		if got := JSONFields(data); len(got) > maxFieldRecords {
			t.Fatal("field limit exceeded")
		}
	})
}
