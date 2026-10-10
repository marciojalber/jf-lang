package basegen

import "github.com/marciojalber/dml4/src/lexer"

type Value struct {
	Kind  lexer.TokenKind
	Int   int64
	Float float64
	Str   string
}
