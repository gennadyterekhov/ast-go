package main

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"os"
)

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: ast-go FILE")
	}

	tree, err := parser.ParseFile(token.NewFileSet(), args[0], nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}

	return json.NewEncoder(os.Stdout).Encode(tree)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
