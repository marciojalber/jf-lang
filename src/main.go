package main

import (
	"github.com/marciojalber/dml4/src/lexer"
)

var (
	scanner *lexer.TokenHandler
)

func main() {
	fname := "game/levels.4dml"
	scanner = lexer.NewScanner(fname)
	scanner.CaptureTokens()
	scanner.DebuTokens()
}
