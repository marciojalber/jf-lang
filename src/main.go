package main

import (
	"github.com/marciojalber/dml4/src/lexer"
	"github.com/marciojalber/dml4/src/parse"
)

var (
	scanner *lexer.TokenHandler
)

func main() {
	fname := "game/levels.4dml"
	aliases := map[string]string{
		"modulo":   "mod",
		"definir":  "def",
		"exportar": "export",
	}

	scanner = lexer.NewScanner(fname, aliases)
	ok := scanner.Scan()
	scanner.DebugTokens()

	if !ok {
		scanner.DebugErrors()
	}

	parser := parse.NewParser(scanner.Tokens())
	parser.Parse()
	parser.DebugCode()
}
