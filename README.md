# fixgen-cli

Deterministic fixture payloads from a small JSON schema. The same schema and seed always produce byte-identical output, so snapshot tests and seeded databases stay reproducible.

## Quick start

Save this as `schema.json`:

```json
{
  "name": "orders",
  "fields": [
    {"name": "id", "type": "uuid", "required": true},
    {"name": "state", "type": "string", "required": true, "enum": ["new", "paid", "shipped"]},
    {"name": "total", "type": "float", "required": true, "min": 1, "max": 99},
    {"name": "items", "type": "int", "required": true, "min": 1, "max": 5},
    {"name": "note", "type": "string", "min_len": 1, "max_len": 2}
  ]
}
```

Then generate two records with a fixed seed:

```
go build -o fixgen .
./fixgen schema.json --count 2 --seed 9
```

```json
{
  "schema": "orders",
  "count": 2,
  "records": [
    {
      "id": "8f2c1d4a-4b0e-4a6f-a3d1-5c9e2b7a1f30",
      "state": "paid",
      "total": 42.5183,
      "items": 3
    },
    {
      "id": "c17b93e0-4d21-4f88-a9b4-2e6d70c5a812",
      "state": "new",
      "total": 7.9042,
      "items": 1,
      "note": "ember-river"
    }
  ]
}
```

## Field types

| Type | Notes |
| --- | --- |
| `string` | fixed word list, length bounded by `min_len` / `max_len` |
| `int` | inclusive `min` / `max`, defaults 0..1000 |
| `float` | `min` / `max`, defaults 0..1 |
| `bool` | even split |
| `timestamp` | RFC 3339 inside 2024 |
| `uuid` | hashed from seed, record index and field name |

A field with `enum` draws from that list and ignores its `type`.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--count` | `1` | records to emit |
| `--seed` | `0` | generator seed |
| `--out` | `-` | output file, `-` for stdout |

The schema argument is a local path or an `http(s)` URL; remote documents are fetched with a 10 second timeout and a 1 MiB read limit.

## How it works

The generator owns one `math/rand` source seeded from `--seed`. Fields are walked in schema order and optional fields are skipped on every fourth draw. UUIDs are hashed from the seed, the record index and the field name, so adding an unrelated field later does not shift existing ids.

## Development

```
go vet ./...
go test ./...
```

## Limitations

Generation is deterministic for a given Go release; a change to the `math/rand` sequence would shift existing fixtures. Optional fields are dropped pseudo-randomly rather than through per-field weights.
