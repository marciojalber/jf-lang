package lexer

import "fmt"

type TKind uint8

const (
	T_Unkwon TKind = iota
	T_Ident
	T_String
	T_Comment
	T_Do
	T_End
	T_Bool
	T_Nil
	T_Config
)

func (self TKind) Debug() string {
	switch self {

	case T_Unkwon:
		return "T_Unkwon"

	case T_Ident:
		return "T_Ident"

	case T_String:
		return "T_String"

	case T_Comment:
		return "T_Comment"

	case T_Do:
		return "T_Do"

	case T_End:
		return "T_End"

	case T_Bool:
		return "T_Bool"

	case T_Nil:
		return "T_Nil"

	case T_Config:
		return "T_Config"

	default:
		return fmt.Sprintf("[%d: UNDEFINED]", self)
	}
}

func GetKeywordKind(token Token) TKind {
	if token.Kind != T_Unkwon {
		return token.Kind
	}

	switch string(token.Val) {
	case "config":
		return T_Config
	case "do":
		return T_Do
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
