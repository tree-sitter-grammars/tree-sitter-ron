package tree_sitter_ron_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_ron "github.com/tree-sitter-grammars/tree-sitter-ron/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_ron.Language())
	if language == nil {
		t.Errorf("Error loading Rusty Object Notation (RON) grammar")
	}
}
