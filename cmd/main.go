package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

type projectAST struct {
	Errors map[string][]string          `json:"errors"`
	Lines  map[string]map[token.Pos]int `json:"lines"`
	Trees  map[string]*ast.File         `json:"trees"`
}

func parseFile(fset *token.FileSet, path string) (*ast.File, error) {
	return parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
}

func parseManifest(input io.Reader, projectMode bool) (projectAST, error) {
	var files []string
	if err := json.NewDecoder(input).Decode(&files); err != nil {
		return projectAST{}, err
	}
	result := projectAST{
		Trees:  make(map[string]*ast.File, len(files)),
		Errors: make(map[string][]string),
		Lines:  make(map[string]map[token.Pos]int),
	}
	for _, file := range files {
		filename := filepath.FromSlash(file)
		if projectMode {
			if absolute, err := filepath.Abs(filename); err == nil {
				filename = absolute
			}
		}

		fset := token.NewFileSet()
		tree, err := parseFile(fset, filename)
		if err != nil {
			if !projectMode {
				return projectAST{}, err
			}
			result.Errors[file] = []string{err.Error()}
			continue
		}
		result.Trees[file] = tree
		if projectMode && len(tree.Imports) > 0 {
			lines := make(map[token.Pos]int, len(tree.Imports))
			for _, spec := range tree.Imports {
				position := spec.Pos()
				lines[position] = fset.PositionFor(position, false).Line
			}
			result.Lines[file] = lines
		}
	}
	return result, nil
}

func parseDirectory(path string, includeVendor bool) (map[string]*ast.File, error) {
	trees := make(map[string]*ast.File)
	err := fs.WalkDir(os.DirFS(path), ".", func(name string, entry fs.DirEntry, err error) error {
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
	return trees, err
}

func run(args []string, input io.Reader, output io.Writer) error {
	encoder := json.NewEncoder(output)
	if len(args) == 1 && (args[0] == "--files-from-stdin" || args[0] == "--project-files") {
		projectMode := args[0] == "--project-files"
		result, err := parseManifest(input, projectMode)
		if err != nil {
			return err
		}
		if projectMode {
			return encoder.Encode(result)
		}
		return encoder.Encode(result.Trees)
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
	if info.IsDir() {
		trees, err := parseDirectory(path, includeVendor)
		if err != nil {
			return err
		}
		return encoder.Encode(trees)
	}
	tree, err := parseFile(token.NewFileSet(), path)
	if err != nil {
		return err
	}
	return encoder.Encode(tree)
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
