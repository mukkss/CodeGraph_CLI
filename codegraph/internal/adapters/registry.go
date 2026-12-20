package adapters

import (
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/parser"
)

// Registry maps language name → adapter factory function.
// Adding a new language is as simple as adding an entry here.
var Registry = map[string]func() parser.LanguageAdapter{
	"go":         func() parser.LanguageAdapter { return NewGoAdapter() },
	"python":     func() parser.LanguageAdapter { return NewPythonAdapter() },
	"typescript": func() parser.LanguageAdapter { return NewTypeScriptAdapter() },
	"javascript": func() parser.LanguageAdapter { return NewTypeScriptAdapter() }, // TS adapter is a superset
	"java":       func() parser.LanguageAdapter { return NewJavaAdapter() },
	"rust":       func() parser.LanguageAdapter { return NewRustAdapter() },
	"c":          func() parser.LanguageAdapter { return NewCAdapter() },
	"cpp":        func() parser.LanguageAdapter { return NewCppAdapter() },
	"csharp":     func() parser.LanguageAdapter { return NewCSharpAdapter() },
	"ruby":       func() parser.LanguageAdapter { return NewRubyAdapter() },
	"kotlin":     func() parser.LanguageAdapter { return NewKotlinAdapter() },
	"php":        func() parser.LanguageAdapter { return NewPHPAdapter() },
}

// RegisterAll wires all adapters from the Registry into the engine.
func RegisterAll(engine *parser.Engine) {
	for lang, factory := range Registry {
		engine.RegisterAdapter(lang, factory())
	}
}
