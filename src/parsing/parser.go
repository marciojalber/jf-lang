package parsing

import "github.com/marciojalber/dml4/src/lexer"

type Parser struct {
	Tokens []lexer.Token
}

func NewParser(tokens []lexer.Token) Parser {
	return Parser{
		Tokens: tokens,
	}
}

func (self Parser) Parse() {

}

func (self Parser) DebugAST() {

}
