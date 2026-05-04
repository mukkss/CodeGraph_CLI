package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/rust"
)

// RustAdapter handles Rust source files.
type RustAdapter struct {
	BaseAdapter
}

// NewRustAdapter creates a Rust adapter with table-driven config.
func NewRustAdapter() *RustAdapter {
	return &RustAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SupportsImports: true,
				SupportsMacros:  true,
				SymbolRules: []SymbolRule{
					{NodeType: "struct_item", Kind: parser.KindStruct},
					{NodeType: "enum_item", Kind: parser.KindClass},
					{NodeType: "function_item", Kind: parser.KindFunction},
					// impl blocks: we extract the impl target as a "class" for graph purposes
					{NodeType: "impl_item", Kind: parser.KindClass, NameField: "type"},
				},
				CallRules: []CallRule{
					{NodeType: "call_expression", FuncField: "function"},
					{NodeType: "macro_invocation", FuncField: "macro"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "function_item"},
				},
				ImportRules: []ImportRule{
					{NodeType: "use_declaration"},
				},
			},
		},
	}
}

func (a *RustAdapter) Language() *sitter.Language {
	return rust.GetLanguage()
}
