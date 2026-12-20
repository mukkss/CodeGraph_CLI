package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/c"
)

// CAdapter handles C source files.
type CAdapter struct {
	BaseAdapter
}

// NewCAdapter creates a C adapter with table-driven config.
func NewCAdapter() *CAdapter {
	return &CAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SupportsImports: true,
				SupportsMacros:  true,
				SymbolRules: []SymbolRule{
					// Only definitions carry a body; `struct User u;` is a reference.
					{NodeType: "struct_specifier", Kind: parser.KindStruct, RequireField: "body"},
					{NodeType: "type_definition", Kind: parser.KindStruct},
					{NodeType: "function_definition", Kind: parser.KindFunction},
				},
				CallRules: []CallRule{
					{NodeType: "call_expression", FuncField: "function"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "function_definition", NameField: "declarator"},
				},
				ImportRules: []ImportRule{
					{NodeType: "preproc_include", PathField: "path"},
				},
			},
		},
	}
}

func (a *CAdapter) Language() *sitter.Language {
	return c.GetLanguage()
}
