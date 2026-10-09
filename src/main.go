package main

import (
	"github.com/marciojalber/dml4/src/lexer"
	"github.com/marciojalber/dml4/src/parse"
)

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
	targets := [][2]string{
		// {"game/levels.4dml", "go"},
		{"examples/curso_modulo.4dml", "json"},
	}

	for _, item := range targets {
		doParse(item[0], item[1], aliases)
	}
}

func doParse(fname, target string, aliases map[string]string) {
	scanner = lexer.NewScanner(fname, aliases)
	ok := scanner.Scan()
	scanner.DebugTokens()

	if !ok {
		scanner.DebugErrors()
	}

	parser := parse.NewParser(scanner.Tokens(), target)
	parser.Parse()
	parser.DebugCode()
}
