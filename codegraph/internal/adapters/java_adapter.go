package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/java"
)

// JavaAdapter handles Java source files.
type JavaAdapter struct {
	BaseAdapter
}

// NewJavaAdapter creates a Java adapter with table-driven config.
func NewJavaAdapter() *JavaAdapter {
	return &JavaAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SupportsImports: true,
				SymbolRules: []SymbolRule{
					{NodeType: "class_declaration", Kind: parser.KindClass},
					{NodeType: "interface_declaration", Kind: parser.KindInterface},
					{NodeType: "enum_declaration", Kind: parser.KindClass},
					{NodeType: "method_declaration", Kind: parser.KindMethod},
					{NodeType: "constructor_declaration", Kind: parser.KindMethod, NameField: "name"},
				},
				CallRules: []CallRule{
					{NodeType: "method_invocation", FuncField: "name"},
					{NodeType: "object_creation_expression", FuncField: "type"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "method_declaration"},
					{NodeType: "constructor_declaration"},
				},
				ImportRules: []ImportRule{
					{NodeType: "import_declaration"},
				},
			},
		},
	}
}

func (a *JavaAdapter) Language() *sitter.Language {
	return java.GetLanguage()
}
