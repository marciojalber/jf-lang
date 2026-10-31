package lexer

import (
	"fmt"
	"strconv"
)

type Lang uint8

const (
	LangJF Lang = iota
	LangSQL
)

func (self Lang) Name() string {
	switch self {
	case LangJF:
		return "jf"
	case LangSQL:
		return "SQL"
	default:
		return ""
	}
}

func (self Lang) Ext() string {
	switch self {
	case LangJF:
		return "jf"
	case LangSQL:
		return "sql"
	default:
		return ""
	}
}

type Token struct {
	FileIdx    int
	Lang       Lang
	Ignore     bool
	Lin        int
	Col        int
	Ini        int
	End        int
	Kind       TokenKind
	Len        int
	ScopeLevel uint8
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
