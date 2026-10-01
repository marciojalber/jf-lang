package lexer

import (
	"fmt"
)

type Token struct {
	Kind TokenKind
	Lin  uint32
	Col  uint32
	Val  string
}

func NewToken(lin, col uint32, kind TokenKind) Token {
	return Token{
		Kind: kind,
		Lin:  lin,
		Col:  col,
	}
}

func (self Token) IsOneOf(tokens ...TokenKind) bool {
	for _, tk := range tokens {
		if tk == self.Kind {
			return true
		}
	}

	return false
}

func (self Token) String() string {
	msg := "LIN %d, COL %d, %s: %s"
	return fmt.Sprintf(msg, self.Lin, self.Col, self.Kind.String(), string(self.Val))
}
