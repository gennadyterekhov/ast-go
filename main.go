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

func parseFile(fset *token.FileSet, path string) (*ast.File, error) {
	return parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
}

func run(args []string) error {
	if len(args) == 1 && (args[0] == "--files-from-stdin" || args[0] == "--project-files") {
		var files []string
		if err := json.NewDecoder(os.Stdin).Decode(&files); err != nil {
			return err
		}
		trees := make(map[string]*ast.File, len(files))
		problems := make(map[string][]string)
		lines := make(map[string]map[token.Pos]int)
		for _, file := range files {
			fset := token.NewFileSet()
			filename := filepath.FromSlash(file)
			if args[0] == "--project-files" {
				if absolute, err := filepath.Abs(filename); err == nil {
					filename = absolute
				}
			}
			tree, err := parseFile(fset, filename)
			if err != nil {
				if args[0] != "--project-files" {
					return err
				}
				problems[file] = []string{err.Error()}
				continue
			}
			trees[file] = tree
			if args[0] == "--project-files" && len(tree.Imports) > 0 {
				lineByPosition := make(map[token.Pos]int, len(tree.Imports))
				for _, spec := range tree.Imports {
					lineByPosition[spec.Pos()] = fset.PositionFor(spec.Pos(), false).Line
				}
				lines[file] = lineByPosition
			}
		}
		encoder := json.NewEncoder(os.Stdout)
		if args[0] == "--project-files" {
			return encoder.Encode(map[string]any{"trees": trees, "errors": problems, "lines": lines})
		}
		return encoder.Encode(trees)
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
		tree, err := parseFile(token.NewFileSet(), path)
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
		tree, err := parseFile(token.NewFileSet(), filepath.Join(path, filepath.FromSlash(name)))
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
