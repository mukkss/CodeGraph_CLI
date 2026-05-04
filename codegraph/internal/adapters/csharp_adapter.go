package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/csharp"
)

// CSharpAdapter handles C# source files.
type CSharpAdapter struct {
	BaseAdapter
}

// NewCSharpAdapter creates a C# adapter with table-driven config.
func NewCSharpAdapter() *CSharpAdapter {
	return &CSharpAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SupportsImports: true,
				SymbolRules: []SymbolRule{
					{NodeType: "class_declaration", Kind: parser.KindClass},
					{NodeType: "interface_declaration", Kind: parser.KindInterface},
					{NodeType: "struct_declaration", Kind: parser.KindStruct},
					{NodeType: "enum_declaration", Kind: parser.KindClass},
					{NodeType: "method_declaration", Kind: parser.KindMethod},
					{NodeType: "constructor_declaration", Kind: parser.KindMethod},
				},
				CallRules: []CallRule{
					{NodeType: "invocation_expression", FuncField: "function"},
					{NodeType: "object_creation_expression", FuncField: "type"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "method_declaration"},
					{NodeType: "constructor_declaration"},
				},
				ImportRules: []ImportRule{
					{NodeType: "using_directive"},
				},
			},
		},
	}
}

func (a *CSharpAdapter) Language() *sitter.Language {
	return csharp.GetLanguage()
}
