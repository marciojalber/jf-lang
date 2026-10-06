package main

import (
	"github.com/marciojalber/dml4/src/lexer"
	"github.com/marciojalber/dml4/src/parse"
	"github.com/marciojalber/dml4/src/transpile"
)

var (
	scanner *lexer.TokenHandler
)

func main() {
	fname := "game/levels.4dml"
	scanner = lexer.NewScanner(fname)
	ok := scanner.Scan()
	scanner.DebugTokens()

	if !ok {
		scanner.DebugErrors()
	}

	parser := parse.NewParser(scanner.Tokens())
	parser.Parse()
	parser.DebugSTMT()

	transpiler := transpile.NewTranspiler(parser.STMTs())
	transpiler.Transpile()
	transpiler.DebugCode()
}
