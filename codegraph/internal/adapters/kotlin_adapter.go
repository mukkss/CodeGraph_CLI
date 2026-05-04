package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/kotlin"
)

// KotlinAdapter handles Kotlin source files.
type KotlinAdapter struct {
	BaseAdapter
}

// NewKotlinAdapter creates a Kotlin adapter with table-driven config.
func NewKotlinAdapter() *KotlinAdapter {
	return &KotlinAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SupportsImports: true,
				SymbolRules: []SymbolRule{
					{NodeType: "class_declaration", Kind: parser.KindClass},
					{NodeType: "object_declaration", Kind: parser.KindClass},
					{NodeType: "function_declaration", Kind: parser.KindFunction},
				},
				CallRules: []CallRule{
					{NodeType: "call_expression"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "function_declaration"},
				},
				ImportRules: []ImportRule{
					{NodeType: "import_header"},
				},
			},
		},
	}
}

func (a *KotlinAdapter) Language() *sitter.Language {
	return kotlin.GetLanguage()
}
