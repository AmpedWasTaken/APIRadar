package importer

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func TestAuthMetadata(t *testing.T) {
	dst := inventory.New()
	data := []byte(`{"log":{"entries":[{"request":{"method":"POST","url":"https://example.test/items","headers":[{"name":"Authorization","value":"Bearer private-value"},{"name":"Cookie","value":"session=private-value"}],"postData":{"mimeType":"application/json; charset=utf-8","text":"{}"}}}]}}`)
	if err := HAR(data, dst); err != nil {
		t.Fatal(err)
	}
	entries := dst.Endpoints()
	if len(entries) != 1 || len(entries[0].AuthIndicators) != 2 || len(entries[0].RequestMediaTypes) != 1 || entries[0].RequestMediaTypes[0] != "application/json" {
		t.Fatalf("unexpected metadata: %+v", entries)
	}
	raw, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "private-value") {
		t.Fatal("credential value leaked")
	}
	if authIndicator("Authorization", "private-value") != "authorization-header-present" {
		t.Fatal("unknown scheme must not be copied")
	}
}
