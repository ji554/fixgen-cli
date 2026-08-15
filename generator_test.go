package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const sampleSchema = `{
  "name": "orders",
  "fields": [
    {"name": "id", "type": "uuid", "required": true},
    {"name": "state", "type": "string", "required": true, "enum": ["new", "paid", "shipped"]},
    {"name": "total", "type": "float", "required": true, "min": 1, "max": 99},
    {"name": "items", "type": "int", "required": true, "min": 1, "max": 5},
    {"name": "note", "type": "string", "min_len": 1, "max_len": 2}
  ]
}`

func writeTempSchema(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "schema.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write schema: %v", err)
	}
	return path
}

func loadSample(t *testing.T) *Schema {
	t.Helper()
	s, err := LoadSchema(writeTempSchema(t, sampleSchema))
	if err != nil {
		t.Fatalf("load schema: %v", err)
	}
	return s
}

func TestRecordsAreDeterministic(t *testing.T) {
	s := loadSample(t)
	first, err := NewGenerator(9).Records(s, 5)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	second, err := NewGenerator(9).Records(s, 5)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	a, _ := json.Marshal(first)
	b, _ := json.Marshal(second)
	if string(a) != string(b) {
		t.Fatalf("same seed produced different output")
	}
}

func TestDifferentSeedsDiffer(t *testing.T) {
	s := loadSample(t)
	a, err := NewGenerator(1).Records(s, 3)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	b, err := NewGenerator(2).Records(s, 3)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	if string(x) == string(y) {
		t.Fatalf("seeds 1 and 2 produced identical output")
	}
}

func TestCountIsHonoured(t *testing.T) {
	s := loadSample(t)
	records, err := NewGenerator(4).Records(s, 7)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(records) != 7 {
		t.Fatalf("want 7 records, got %d", len(records))
	}
	if _, err := NewGenerator(4).Records(s, -1); err == nil {
		t.Fatalf("negative count should fail")
	}
}

func TestBoundsAndEnums(t *testing.T) {
	s := loadSample(t)
	records, err := NewGenerator(11).Records(s, 20)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	allowed := map[string]bool{"new": true, "paid": true, "shipped": true}
	for i, rec := range records {
		if state, ok := rec["state"].(string); ok && !allowed[state] {
			t.Fatalf("record %d: state %q outside enum", i, state)
		}
		if total, ok := rec["total"].(float64); ok && (total < 1 || total > 99) {
			t.Fatalf("record %d: total %v outside bounds", i, total)
		}
		if items, ok := rec["items"].(int64); ok && (items < 1 || items > 5) {
			t.Fatalf("record %d: items %v outside bounds", i, items)
		}
		if id, ok := rec["id"].(string); !ok || len(id) != 36 {
			t.Fatalf("record %d: bad uuid %v", i, rec["id"])
		}
	}
}
