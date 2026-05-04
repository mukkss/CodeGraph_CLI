package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/cpp"
)

// CppAdapter handles C++ source files. Extends CAdapter with class support.
type CppAdapter struct {
	CAdapter // Embeds C adapter for shared struct/function logic
}

// NewCppAdapter creates a C++ adapter.
func NewCppAdapter() *CppAdapter {
	a := &CppAdapter{}
	a.Opts = DefaultParseOptions()
	a.Config = LangConfig{
		SupportsImports: true,
		SupportsMacros:  true,
		SymbolRules: []SymbolRule{
			{NodeType: "class_specifier", Kind: parser.KindClass},
			{NodeType: "struct_specifier", Kind: parser.KindStruct},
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
	}
	return a
}

func (a *CppAdapter) Language() *sitter.Language {
	return cpp.GetLanguage()
}
