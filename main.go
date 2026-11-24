package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
)

func parseFile(path string) (*ast.File, error) {
	return parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments|parser.SkipObjectResolution)
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: ast-go FILE|DIR")
	}

	path := args[0]
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(os.Stdout)
	if !info.IsDir() {
		tree, err := parseFile(path)
		if err != nil {
			return err
		}
		return encoder.Encode(tree)
	}

	trees := make(map[string]*ast.File)
	err = fs.WalkDir(os.DirFS(path), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() || filepath.Ext(name) != ".go" {
			return nil
		}
		tree, err := parseFile(filepath.Join(path, filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		trees[name] = tree
		return nil
	})
	if err != nil {
		return err
	}
	return encoder.Encode(trees)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
