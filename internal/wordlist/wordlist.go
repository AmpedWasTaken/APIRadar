// Package wordlist compares collected metadata against local vocabulary.
package wordlist

import (
	"bufio"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strings"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

//go:embed data/api-endpoints.txt
var bundled string

const (
	maxBytes = 4 << 20
	maxWords = 100000
)

type Dictionary struct {
	words  map[string]struct{}
	SHA256 string
}

type Summary struct {
	Kind            string `json:"kind"`
	DictionarySize  int    `json:"dictionary_size"`
	DictionaryHash  string `json:"dictionary_sha256"`
	InventoryTerms  int    `json:"inventory_terms"`
	MatchedTerms    int    `json:"matched_terms"`
	UnmatchedTerms  int    `json:"unmatched_terms"`
	MatchingEntries int    `json:"matching_entries"`
	TotalEntries    int    `json:"total_entries"`
}

func Bundled() (Dictionary, error) {
	return Load(strings.NewReader(bundled), "endpoint")
}

func normalize(value, kind string) string {
	value = strings.TrimSpace(value)
	if kind == "endpoint" {
		if !strings.HasPrefix(value, "//") {
			value = strings.TrimPrefix(value, "/")
		}
	}
	return value
}

func Load(r io.Reader, kind string) (Dictionary, error) {
	if kind != "endpoint" && kind != "parameter" {
		return Dictionary{}, fmt.Errorf("invalid dictionary kind")
	}
	raw, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return Dictionary{}, err
	}
	if len(raw) > maxBytes {
		return Dictionary{}, fmt.Errorf("dictionary exceeds 4 MiB")
	}
	d := Dictionary{words: map[string]struct{}{}, SHA256: fmt.Sprintf("%x", sha256.Sum256(raw))}
	scanner := bufio.NewScanner(strings.NewReader(string(raw)))
	scanner.Buffer(make([]byte, 4096), 16384)
	for scanner.Scan() {
		word := normalize(scanner.Text(), kind)
		if word == "" || strings.HasPrefix(word, "#") {
			continue
		}
		d.words[word] = struct{}{}
		if len(d.words) > maxWords {
			return Dictionary{}, fmt.Errorf("dictionary exceeds 100000 unique terms")
		}
	}
	if err := scanner.Err(); err != nil {
		return Dictionary{}, err
	}
	if len(d.words) == 0 {
		return Dictionary{}, fmt.Errorf("empty dictionary")
	}
	return d, nil
}

// Compare reports aggregate exact-match statistics only. It never schedules
// requests, creates endpoint candidates or claims coverage of undiscovered APIs.
func Compare(entries []inventory.Endpoint, d Dictionary, kind string) Summary {
	s := Summary{Kind: kind, DictionarySize: len(d.words), DictionaryHash: d.SHA256, TotalEntries: len(entries)}
	seen := map[string]bool{}
	for _, e := range entries {
		matched := false
		add := func(raw string) {
			term := normalize(raw, kind)
			if term == "" {
				return
			}
			_, ok := d.words[term]
			matched = matched || ok
			if seen[term] {
				return
			}
			seen[term] = true
			if ok {
				s.MatchedTerms++
			} else {
				s.UnmatchedTerms++
			}
		}
		if kind == "endpoint" {
			add(e.Path)
		} else if kind == "parameter" {
			for _, p := range e.Parameters {
				add(p.Name)
			}
		}
		if matched {
			s.MatchingEntries++
		}
	}
	s.InventoryTerms = len(seen)
	return s
}

// LabPaths returns normalized literal paths from the pinned bundled dataset.
// The caller must enforce the direct loopback lab restriction.
func LabPaths() ([]string, error) {
	d, err := Bundled()
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(d.words))
	for term := range d.words {
		u, err := url.Parse("/" + term)
		if err != nil || u.Host != "" || u.Scheme != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || strings.ContainsAny(term, "\\%?#") || strings.HasPrefix(term, "/") {
			continue
		}
		valid := true
		for _, part := range strings.Split(term, "/") {
			if part == "." || part == ".." {
				valid = false
				break
			}
		}
		if valid {
			paths = append(paths, u.Path)
		}
	}
	sort.Strings(paths)
	return paths, nil
}
