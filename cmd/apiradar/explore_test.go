package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func TestExplore(t *testing.T) {
	entries := []inventory.Endpoint{
		{Method: "GET", Path: "/products", Evidence: []string{"har"}},
		{Method: "GET", Path: "/orders", Evidence: []string{"openapi"}},
	}
	var out bytes.Buffer
	if err := explore(entries, strings.NewReader("/orders\n1\nq\n"), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Records 1-1 of 1", "Evidence: declared", "/orders"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %q: %s", want, out.String())
		}
	}
}

func TestExploreEOF(t *testing.T) {
	var out bytes.Buffer
	if err := explore(nil, strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
}
