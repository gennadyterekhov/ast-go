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
	"slices"
)

func parseFile(path string) (*ast.File, error) {
	return parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments|parser.SkipObjectResolution)
}

func run(args []string) error {
	if slices.Equal(args, []string{"--files-from-stdin"}) {
		var files []string
		if err := json.NewDecoder(os.Stdin).Decode(&files); err != nil {
			return err
		}
		trees := make(map[string]*ast.File, len(files))
		for _, file := range files {
			tree, err := parseFile(filepath.FromSlash(file))
			if err != nil {
				return err
			}
			trees[file] = tree
		}
		return json.NewEncoder(os.Stdout).Encode(trees)
	}
	const vendorFlag = "--include-vendor"
	flagIndex := slices.Index(args, vendorFlag)
	includeVendor := flagIndex >= 0
	if includeVendor {
		args = slices.Delete(args, flagIndex, flagIndex+1)
	}
	if len(args) != 1 || args[0] == vendorFlag {
		return fmt.Errorf("usage: ast-go [--include-vendor] FILE|DIR")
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
		if !includeVendor && entry.IsDir() && entry.Name() == "vendor" {
			return fs.SkipDir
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
