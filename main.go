package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "fixgen:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("fixgen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	count := fs.Int("count", 1, "number of records to emit")
	seed := fs.Int64("seed", 0, "seed for deterministic output")
	out := fs.String("out", "-", "output path, - writes to stdout")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: fixgen <schema.json|url> [--count N] [--seed N] [--out FILE]")
	}
	if err := fs.Parse(args); err != nil {
		fs.Usage()
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected exactly one schema argument")
	}
	schema, err := LoadSchema(fs.Arg(0))
	if err != nil {
		return err
	}
	records, err := NewGenerator(*seed).Records(schema, *count)
	if err != nil {
		return err
	}
	var w io.Writer = os.Stdout
	if *out != "-" {
		f, err := os.Create(*out)
		if err != nil {
			return err
		}
		defer f.Close()
		w = f
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	payload := map[string]any{
		"schema":  schema.Name,
		"count":   len(records),
		"records": records,
	}
	return enc.Encode(payload)
}
