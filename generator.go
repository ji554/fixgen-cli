package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

var words = []string{
	"alpha", "bravo", "cobalt", "delta", "ember", "flux", "gamma", "harbor",
	"iris", "juniper", "kilo", "lumen", "maple", "nova", "onyx", "pixel",
	"quartz", "river", "sable", "tundra",
}

// Generator produces deterministic records for a fixed seed.
type Generator struct {
	seed int64
	rnd  *rand.Rand
}

// NewGenerator returns a generator whose output depends only on seed.
func NewGenerator(seed int64) *Generator {
	return &Generator{seed: seed, rnd: rand.New(rand.NewSource(seed))}
}

// Records builds count records from the schema.
func (g *Generator) Records(s *Schema, count int) ([]map[string]any, error) {
	if count < 0 {
		return nil, fmt.Errorf("count must be >= 0")
	}
	out := make([]map[string]any, 0, count)
	for i := 0; i < count; i++ {
		rec, err := g.Record(s, i)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

// Record builds one record; index feeds the uuid hash.
func (g *Generator) Record(s *Schema, index int) (map[string]any, error) {
	rec := make(map[string]any, len(s.Fields))
	for _, f := range s.Fields {
		if !f.Required && g.rnd.Intn(4) == 0 {
			continue
		}
		v, err := g.value(f, index)
		if err != nil {
			return nil, err
		}
		rec[f.Name] = v
	}
	return rec, nil
}

func (g *Generator) value(f FieldSpec, index int) (any, error) {
	if len(f.Enum) > 0 {
		return f.Enum[g.rnd.Intn(len(f.Enum))], nil
	}
	switch f.Type {
	case "string":
		return g.text(f), nil
	case "int":
		return g.intRange(f), nil
	case "float":
		return g.floatRange(f), nil
	case "bool":
		return g.rnd.Intn(2) == 1, nil
	case "timestamp":
		base := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		return base.Add(time.Duration(g.rnd.Int63n(365*24)) * time.Hour).Format(time.RFC3339), nil
	case "uuid":
		return g.uuid(f.Name, index), nil
	}
	return nil, fmt.Errorf("field %q: unsupported type %q", f.Name, f.Type)
}

func (g *Generator) text(f FieldSpec) string {
	lo, hi := 1, 3
	if f.MinLen != nil {
		lo = *f.MinLen
	}
	if f.MaxLen != nil {
		hi = *f.MaxLen
	}
	if lo < 1 {
		lo = 1
	}
	if hi < lo {
		hi = lo
	}
	parts := make([]string, lo+g.rnd.Intn(hi-lo+1))
	for i := range parts {
		parts[i] = words[g.rnd.Intn(len(words))]
	}
	return strings.Join(parts, "-")
}

func (g *Generator) intRange(f FieldSpec) int64 {
	lo, hi := int64(0), int64(1000)
	if f.Min != nil {
		lo = int64(*f.Min)
	}
	if f.Max != nil {
		hi = int64(*f.Max)
	}
	if hi < lo {
		hi = lo
	}
	return lo + g.rnd.Int63n(hi-lo+1)
}

func (g *Generator) floatRange(f FieldSpec) float64 {
	lo, hi := 0.0, 1.0
	if f.Min != nil {
		lo = *f.Min
	}
	if f.Max != nil {
		hi = *f.Max
	}
	if hi < lo {
		hi = lo
	}
	return lo + g.rnd.Float64()*(hi-lo)
}

func (g *Generator) uuid(name string, index int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%s", g.seed, index, name)))
	h := hex.EncodeToString(sum[:16])
	return h[0:8] + "-" + h[8:12] + "-4" + h[13:16] + "-a" + h[17:20] + "-" + h[20:32]
}
