package lexer

type Token struct {
	Lin    int
	Col    int
	Kind   TokenKind
	Ignore bool
	Len    int
	Val    string
}

func (self Token) IsOneOf(tokens ...TokenKind) bool {
	for _, tk := range tokens {
		if tk == self.Kind {
			return true
		}
	}

	return false
}
