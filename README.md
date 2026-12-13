# ast-go

Export Go syntax trees as JSON for [degra](https://github.com/gennadyterekhov/degra).

Requires Go 1.23 or later to build.

```sh
go build -o ast-go ./cmd
./ast-go /path/to/main.go
./ast-go /path/to/project > ast.json
./ast-go --include-vendor /path/to/project > ast-with-vendor.json
```

A file produces one Go AST object. A directory produces an object keyed by slash-separated paths relative to that directory. The walk includes regular `.go` files and skips `vendor` subdirectories by default. Comments are parsed, and invalid UTF-8 bytes in JSON strings are replaced with U+FFFD.

`--files-from-stdin` reads a JSON array of paths and returns a path-to-AST object. `--project-files` reads the same manifest and returns `trees`, per-file `errors`, and `lines` mapping Go token positions to physical import line numbers. Relative manifest paths are resolved from the working directory. Command errors go to stderr with exit code 2.

Run tests with `go test ./...`. Run `make build_all` to build Linux, macOS, and Windows binaries in `dist/`.
