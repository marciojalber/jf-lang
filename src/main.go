package main

import (
	"github.com/marciojalber/dml4/src/lexer"
	"github.com/marciojalber/dml4/src/parsing"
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

	parser := parsing.NewParser(scanner.Tokens())
	parser.Parse()
	parser.DebugAST()
}
