package main

import (
	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/generators/code/gogen"
	"github.com/marciojalber/dml4/src/generators/data/jsongen"
	"github.com/marciojalber/dml4/src/lexer"
	"github.com/marciojalber/dml4/src/parse"
)

type GenData[T any] struct {
	fname string
	gen   T
}

var (
	scanner *lexer.TokenHandler
)

func main() {
	aliases := map[string]string{
		"texto":   "str",
		"inteiro": "int",
		"decimal": "float",

		"definir":   "def",
		"modulo":    "mod",
		"estrutura": "struct",
		"exportar":  "export",
	}

	// Go
	targets := []any{
		GenData[basegen.DataGenerator]{fname: "examples/curso_modulo.4dml", gen: &jsongen.DataGen{}},
		GenData[basegen.CodeGenerator]{fname: "game/levels.4dml", gen: &gogen.CodeGen{}},
	}

	for _, item := range targets {
		switch gen := item.(type) {
		case GenData[basegen.DataGenerator]:
			doParse[basegen.DataGenerator](gen.fname, gen.gen, aliases)
		}
	}
}

func doParse[T any](fname string, gen T, aliases map[string]string) {
	scanner = lexer.NewScanner(fname, aliases)
	ok := scanner.Scan()
	scanner.DebugTokens()

	if !ok {
		scanner.DebugErrors()
		return
	}

	parser := parse.NewParser(scanner.Tokens(), gen)
	parser.Parse()
	parser.DebugValues()
	parser.DebugContent()
}
