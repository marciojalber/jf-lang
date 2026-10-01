package main

import (
	"fmt"

	"github.com/marciojalber/dml4/src/lexer"
)

var (
	handler *lexer.TokenHandler
)

func main() {
	fname := "game/levels.dml4"
	handler = lexer.NewTokenHandler(fname)
	handler.CaptureTokens()
	handler.IdentifyTokens()

	for _, t := range handler.Tokens() {
		fmt.Println(t.String())
	}
}
