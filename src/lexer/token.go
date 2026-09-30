package lexer

import (
	"fmt"
)

type Token struct {
	Kind TKind
	Lin  uint32
	Col  uint32
	Val  []byte
}

func NewToken(lin, col uint32, kind TKind) Token {
	return Token{
		Kind: kind,
		Lin:  lin,
		Col:  col,
	}
}

func (self Token) Debug() string {
	msg := "LIN %d, COL %d, %s: %s"
	return fmt.Sprintf(msg, self.Lin, self.Col, self.Kind.Debug(), string(self.Val))
}
