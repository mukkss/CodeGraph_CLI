package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/php"
)

// PHPAdapter handles PHP source files.
//
// Traits and enums are reported as KindClass because the parser has no trait
// or enum kind; they enclose their methods the same way classes do. Qualified
// calls such as \App\helper() are recorded under their final name segment.
// Dynamic calls such as
// $fn(), call_user_func() and $obj->$name() have no static callee name and
// are not recorded.
type PHPAdapter struct {
	BaseAdapter
}

// NewPHPAdapter creates a PHP adapter with table-driven config.
func NewPHPAdapter() *PHPAdapter {
	return &PHPAdapter{
		BaseAdapter: BaseAdapter{
			Opts: DefaultParseOptions(),
			Config: LangConfig{
				SymbolRules: []SymbolRule{
					{NodeType: "function_definition", Kind: parser.KindFunction},
					{NodeType: "class_declaration", Kind: parser.KindClass},
					{NodeType: "trait_declaration", Kind: parser.KindClass},
					{NodeType: "enum_declaration", Kind: parser.KindClass},
					{NodeType: "interface_declaration", Kind: parser.KindInterface},
					{NodeType: "method_declaration", Kind: parser.KindMethod},
				},
				CallRules: []CallRule{
					{NodeType: "function_call_expression", FuncField: "function"},
					{NodeType: "member_call_expression", FuncField: "name"},
					{NodeType: "nullsafe_member_call_expression", FuncField: "name"},
					{NodeType: "scoped_call_expression", FuncField: "name"},
				},
				FuncScopes: []FuncScope{
					{NodeType: "function_definition"},
					{NodeType: "method_declaration"},
				},
			},
		},
	}
}

func (a *PHPAdapter) Language() *sitter.Language {
	return php.GetLanguage()
}
