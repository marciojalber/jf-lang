package lexer

import (
	"fmt"
	"strconv"
)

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

func (self Token) Debug() string {
	lin := "    " + strconv.Itoa(self.Lin)
	lin = lin[len(lin)-5:]

	col := strconv.Itoa(self.Col) + "    "
	col = col[:5]

	kind := self.Kind.Name() + "                "
	kind = kind[:20]

	if len(self.Val) == 0 {
		return fmt.Sprintf("[%s:%s %s]", lin, col, kind)
	}

	return fmt.Sprintf("[%s:%s %s] %s", lin, col, kind, self.Val)
}
