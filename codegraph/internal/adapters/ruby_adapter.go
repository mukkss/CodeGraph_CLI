package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/ruby"
)

// RubyAdapter handles Ruby source files.
type RubyAdapter struct {
	BaseAdapter
}

// NewRubyAdapter creates a Ruby adapter with table-driven config.
func NewRubyAdapter() *RubyAdapter {
	return &RubyAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SupportsImports: true,
				SymbolRules: []SymbolRule{
					{NodeType: "class", Kind: parser.KindClass},
					{NodeType: "module", Kind: parser.KindModule},
					{NodeType: "method", Kind: parser.KindMethod},
					{NodeType: "singleton_method", Kind: parser.KindMethod},
				},
				CallRules: []CallRule{
					{NodeType: "call", FuncField: "method"},
					{NodeType: "method_call", FuncField: "method"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "method"},
					{NodeType: "singleton_method"},
				},
				ImportRules: []ImportRule{
					// Ruby uses call nodes for require/require_relative
					// Filtered in ExtractCalls override
				},
			},
		},
	}
}

func (a *RubyAdapter) Language() *sitter.Language {
	return ruby.GetLanguage()
}
