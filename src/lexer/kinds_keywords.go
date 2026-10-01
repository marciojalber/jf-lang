package lexer

import "fmt"

type TokenKind uint8

const (
	T_Unkwon TokenKind = iota
	T_Ident
	T_String
	T_Comment

	// Scope
	T_Ini
	T_End

	// Value types
	T_Dot

	// Value types
	T_Bool
	T_Nil
	T_Config
)

type ListTokenPatterns struct {
	Length   int
	Patterns []TokenPattern
}

type TokenPattern struct {
	Val  string
	Kind TokenKind
}

var (
	symbols = []ListTokenPatterns{
		// 3
		// 2
		{
			Length: 1,
			Patterns: []TokenPattern{
				{
					Val:  ":",
					Kind: T_Ini,
				},
				{
					Val:  ".",
					Kind: T_Dot,
				},
			},
		},
	}
)

func (self TokenKind) String() string {
	switch self {

	case T_Unkwon:
		return "T_Unkwon"

	case T_Ident:
		return "T_Ident"

	case T_String:
		return "T_String"

	case T_Comment:
		return "T_Comment"

	case T_Ini:
		return "T_Ini"

	case T_End:
		return "T_End"

	case T_Bool:
		return "T_Bool"

	case T_Dot:
		return "T_Dot"

	case T_Nil:
		return "T_Nil"

	case T_Config:
		return "T_Config"

	default:
		return fmt.Sprintf("[%d: UNDEFINED]", self)
	}
}

func GetKeywordKind(token Token) TokenKind {
	if token.Kind != T_Unkwon {
		return token.Kind
	}

	switch string(token.Val) {
	case "config":
		return T_Config
	case "end":
		return T_End
	case "true", "false":
		return T_Bool
	case "nil":
		return T_Nil
	default:
		return T_Ident
	}
}
