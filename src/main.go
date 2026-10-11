package main

import (
	"fmt"

	"github.com/marciojalber/dml4/src/basegen"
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
		// GenData[basegen.CodeGenerator]{fname: "game/levels.4dml", gen: &gogen.CodeGen{}},
	}

	for _, item := range targets {
		switch gen := item.(type) {

		case GenData[basegen.DataGenerator]:
			doParse(gen.fname, gen.gen, aliases)

		case GenData[basegen.CodeGenerator]:
			doParse(gen.fname, gen.gen, aliases)
		}
	}
}

func doParse(fname string, gen any, aliases map[string]string) {
	scanner = lexer.NewScanner(fname, aliases)
	ok := scanner.Scan()
	scanner.DebugTokens()

	if !ok {
		scanner.DebugErrors()
		return
	}

	parser := parse.NewParser(scanner.Tokens(), gen)
	msg := lexer.CBlue + "PARSING %s\n" + lexer.CNormal
	msg = fmt.Sprintf(msg, fname)
	fmt.Println(msg)
	parser.Parse()
	parser.DebugValues()
	parser.DebugContent()
}
