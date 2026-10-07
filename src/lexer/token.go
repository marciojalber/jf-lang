package lexer

type Token struct {
	Lin        int
	Col        int
	Ini        int
	End        int
	Kind       TokenKind
	Len        int
	Ignore     bool
	ScopeLevel uint8
	StmtOrder  uint16
	Val        string
}

func (self Token) IsOneOf(tokens ...TokenKind) bool {
	for _, tk := range tokens {
		if tk == self.Kind {
			return true
		}
	}

	return false
}
