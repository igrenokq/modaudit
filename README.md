# modaudit

Walk a tree, find every go.mod, and report replace directives and requirements that are missing versions.

## Quick start

```
go run . . --strict
```

```
./go.mod:9: replace-directive: replace github.com/a/b => ../local/b
./go.mod:6: missing-version: require github.com/c/d has no version
2 issue(s) across 1 manifest(s)
```

Exit code is 1 when anything is reported and 0 when the tree is clean.

## How it works

modaudit walks each path argument (default `.`), skips `.git`, `vendor`, and `node_modules`, and parses every go.mod it finds.

- `module` directives set the reported module path
- `require`, `replace`, and `exclude` are read in single-line and block form
- `//` comments are stripped before parsing
- `--strict` promotes every replace directive to a finding
- `replace` targets that are not local paths must carry a version

## Options

| flag | default | meaning |
| --- | --- | --- |
| `--strict` | off | report every replace directive |
| `--json` | off | emit a JSON array instead of text |

Exit codes: `0` clean, `1` findings, `2` bad invocation or unreadable path.

## Output

Text output is one line per finding: `file:line: kind: message`.

```json
[
  {
    "file": "./go.mod",
    "line": 9,
    "kind": "replace-directive",
    "message": "replace github.com/a/b => ../local/b"
  }
]
```

## Layout

```
main.go       flag parsing and directory walk
audit.go      go.mod parser and rule checks
report.go     text and JSON writers
audit_test.go table tests for parser and rules
```

## Development

```
go install github.com/igrenokq/modaudit@latest
go vet ./...
go test ./...
```

Tests use table-driven cases so a new rule lands as a row instead of a new function.

## Limitations

- versions are checked syntactically, not resolved against a proxy
- go.sum files are ignored
- retract directives are skipped

## License

MIT, see LICENSE.
