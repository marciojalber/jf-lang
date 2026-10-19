package lexer

import (
	"fmt"
	"strconv"
)

type TokenKind uint8

const (
	T_NONE TokenKind = iota

	// With content
	T_IDENT
	T_CMT_LINE
	T_CMT_MULTILINE
	T_COMP_CONST

	// Types
	T_TYPE_STR
	T_TYPE_BOOL
	T_TYPE_INT
	T_TYPE_FLOAT
	T_TYPE_ADDR

	// Value types
	T_VAL_STR
	T_VAL_BOOL
	T_VAL_INT
	T_VAL_FLOAT
	T_VAL_NIL

	// Signs
	T_SIGN_CMT_LINE
	T_SIGN_CMT_MULTILINE
	T_SIGN_CMTMULT_CLOSE
	T_SIGN_COMP_CONST
	T_SIGN_LABEL
	T_SIGN_STR

	// Scope
	T_OPEN_CURLY
	T_CLOSE_CURLY
	T_OPEN_PAREN
	T_OPEN_ARGS
	T_CLOSE_PAREN
	T_OPEN_ATTRIB
	T_OPEN_BRACKET
	T_CLOSE_BRACKET

	// Others
	T_ASSIGN
	T_DOT
	T_SEP

	// Operators
	T_PLUS

	// Keywords
	T_CONST
	T_DEF
	T_FUNC
	T_DO
	T_END
	T_EXPORT
	T_MOD
	T_STRUCT

	// Exception
	T_EOL
	T_INVALID = 99
)

func (self TokenKind) Name() string {
	switch self {

	case T_NONE:
		return "T_NONE"

	case T_INVALID:
		return "T_INVALID"

	case T_IDENT:
		return "T_IDENT"

	case T_TYPE_STR:
		return "T_TYPE_STR"

	case T_TYPE_BOOL:
		return "T_TYPE_BOOL"

	case T_TYPE_INT:
		return "T_TYPE_INT"

	case T_TYPE_FLOAT:
		return "T_TYPE_FLOAT"

	case T_TYPE_ADDR:
		return "T_TYPE_ADDR"

	case T_VAL_STR:
		return "T_VAL_STR"

	case T_CMT_LINE:
		return "T_CMT_LINE"

	case T_CMT_MULTILINE:
		return "T_CMT_MULTILINE"

	case T_COMP_CONST:
		return "T_COMP_CONST"

	case T_EOL:
		return "T_EOL"

	case T_SIGN_CMT_LINE:
		return "T_SIGN_CMT_LINE"

	case T_SIGN_CMT_MULTILINE:
		return "T_SIGN_CMT_MULTILINE"

	case T_SIGN_CMTMULT_CLOSE:
		return "T_SIGN_CMTMULT_CLOSE"

	case T_SIGN_COMP_CONST:
		return "T_SIGN_COMP_CONST"

	case T_SIGN_LABEL:
		return "T_SIGN_LABEL"

	case T_SIGN_STR:
		return "T_SIGN_STR"

	case T_OPEN_CURLY:
		return "T_OPEN_CURLY"

	case T_CLOSE_CURLY:
		return "T_CLOSE_CURLY"

	case T_OPEN_PAREN:
		return "T_OPEN_PAREN"

	case T_OPEN_ARGS:
		return "T_OPEN_ARGS"

	case T_CLOSE_PAREN:
		return "T_CLOSE_PAREN"

	case T_OPEN_ATTRIB:
		return "T_OPEN_ATTRIB"

	case T_OPEN_BRACKET:
		return "T_OPEN_BRACKET"

	case T_CLOSE_BRACKET:
		return "T_CLOSE_BRACKET"

	case T_ASSIGN:
		return "T_ASSIGN"

	case T_DOT:
		return "T_DOT"

	case T_SEP:
		return "T_SEP"

	case T_PLUS:
		return "T_PLUS"

	case T_VAL_BOOL:
		return "T_VAL_BOOL"

	case T_VAL_INT:
		return "T_VAL_INT"

	case T_VAL_FLOAT:
		return "T_VAL_FLOAT"

	case T_VAL_NIL:
		return "T_VAL_NIL"

	case T_CONST:
		return "T_CONST"

	case T_DEF:
		return "T_DEF"

	case T_FUNC:
		return "T_FUNC"

	case T_DO:
		return "T_DO"

	case T_END:
		return "T_END"

	case T_EXPORT:
		return "T_EXPORT"

	case T_MOD:
		return "T_MOD"

	case T_STRUCT:
		return "T_STRUCT"

	default:
		return fmt.Sprintf("[%d: UNDEFINED]", self)
	}
}

func (self TokenKind) StrCod() string {
	switch self {

	case T_NONE:
		return strconv.Itoa(int(T_NONE))

	case T_INVALID:
		return strconv.Itoa(int(T_INVALID))

	case T_IDENT:
		return strconv.Itoa(int(T_IDENT))

	case T_TYPE_STR:
		return strconv.Itoa(int(T_TYPE_STR))

	case T_TYPE_BOOL:
		return strconv.Itoa(int(T_TYPE_BOOL))

	case T_TYPE_INT:
		return strconv.Itoa(int(T_TYPE_INT))

	case T_TYPE_FLOAT:
		return strconv.Itoa(int(T_TYPE_FLOAT))

	case T_TYPE_ADDR:
		return strconv.Itoa(int(T_TYPE_ADDR))

	case T_VAL_STR:
		return strconv.Itoa(int(T_VAL_STR))

	case T_CMT_LINE:
		return strconv.Itoa(int(T_CMT_LINE))

	case T_CMT_MULTILINE:
		return strconv.Itoa(int(T_CMT_MULTILINE))

	case T_COMP_CONST:
		return strconv.Itoa(int(T_COMP_CONST))

	case T_EOL:
		return strconv.Itoa(int(T_EOL))

	case T_SIGN_CMT_LINE:
		return strconv.Itoa(int(T_SIGN_CMT_LINE))

	case T_SIGN_CMT_MULTILINE:
		return strconv.Itoa(int(T_SIGN_CMT_MULTILINE))

	case T_SIGN_CMTMULT_CLOSE:
		return strconv.Itoa(int(T_SIGN_CMTMULT_CLOSE))

	case T_SIGN_COMP_CONST:
		return strconv.Itoa(int(T_SIGN_COMP_CONST))

	case T_SIGN_LABEL:
		return strconv.Itoa(int(T_SIGN_LABEL))

	case T_SIGN_STR:
		return strconv.Itoa(int(T_SIGN_STR))

	case T_OPEN_CURLY:
		return strconv.Itoa(int(T_OPEN_CURLY))

	case T_CLOSE_CURLY:
		return strconv.Itoa(int(T_CLOSE_CURLY))

	case T_OPEN_PAREN:
		return strconv.Itoa(int(T_OPEN_PAREN))

	case T_OPEN_ARGS:
		return strconv.Itoa(int(T_OPEN_ARGS))

	case T_CLOSE_PAREN:
		return strconv.Itoa(int(T_CLOSE_PAREN))

	case T_OPEN_ATTRIB:
		return strconv.Itoa(int(T_OPEN_ATTRIB))

	case T_OPEN_BRACKET:
		return strconv.Itoa(int(T_OPEN_BRACKET))

	case T_CLOSE_BRACKET:
		return strconv.Itoa(int(T_CLOSE_BRACKET))

	case T_ASSIGN:
		return strconv.Itoa(int(T_ASSIGN))

	case T_DOT:
		return strconv.Itoa(int(T_DOT))

	case T_SEP:
		return strconv.Itoa(int(T_SEP))

	case T_PLUS:
		return strconv.Itoa(int(T_PLUS))

	case T_VAL_BOOL:
		return strconv.Itoa(int(T_VAL_BOOL))

	case T_VAL_INT:
		return strconv.Itoa(int(T_VAL_INT))

	case T_VAL_FLOAT:
		return strconv.Itoa(int(T_VAL_FLOAT))

	case T_VAL_NIL:
		return strconv.Itoa(int(T_VAL_NIL))

	case T_CONST:
		return strconv.Itoa(int(T_CONST))

	case T_DEF:
		return strconv.Itoa(int(T_DEF))

	case T_FUNC:
		return strconv.Itoa(int(T_FUNC))

	case T_DO:
		return strconv.Itoa(int(T_DO))

	case T_END:
		return strconv.Itoa(int(T_END))

	case T_EXPORT:
		return strconv.Itoa(int(T_EXPORT))

	case T_MOD:
		return strconv.Itoa(int(T_MOD))

	case T_STRUCT:
		return strconv.Itoa(int(T_STRUCT))

	default:
		return fmt.Sprintf("[%d: UNDEFINED]", self)
	}
}

type TokenKindBySize struct {
	Length   int
	Patterns []TokenPattern
}

type TokenPattern struct {
	Pattern string
	Kind    TokenKind
}

var (
	symbols = []TokenKindBySize{
		{
			Length: 2,
			Patterns: []TokenPattern{
				{
					Pattern: T_SIGN_CMT_LINE.Pattern(),
					Kind:    T_SIGN_CMT_LINE,
				},
				{
					Pattern: T_SIGN_CMT_MULTILINE.Pattern(),
					Kind:    T_SIGN_CMT_MULTILINE,
				},
				{
					Pattern: T_SIGN_CMTMULT_CLOSE.Pattern(),
					Kind:    T_SIGN_CMTMULT_CLOSE,
				},
				{
					Pattern: T_OPEN_ATTRIB.Pattern(),
					Kind:    T_OPEN_ATTRIB,
				},
			},
		},
		{
			Length: 1,
			Patterns: []TokenPattern{
				{
					Pattern: T_ASSIGN.Pattern(),
					Kind:    T_ASSIGN,
				},
				{
					Pattern: T_DOT.Pattern(),
					Kind:    T_DOT,
				},
				{
					Pattern: T_SEP.Pattern(),
					Kind:    T_SEP,
				},

				// Operators
				{
					Pattern: T_PLUS.Pattern(),
					Kind:    T_PLUS,
				},

				// Signs
				{
					Pattern: T_SIGN_COMP_CONST.Pattern(),
					Kind:    T_SIGN_COMP_CONST,
				},
				{
					Pattern: T_SIGN_LABEL.Pattern(),
					Kind:    T_SIGN_LABEL,
				},
				{
					Pattern: T_SIGN_STR.Pattern(),
					Kind:    T_SIGN_STR,
				},

				// Scopes
				{
					Pattern: T_OPEN_CURLY.Pattern(),
					Kind:    T_OPEN_CURLY,
				},
				{
					Pattern: T_CLOSE_CURLY.Pattern(),
					Kind:    T_CLOSE_CURLY,
				},
				{
					Pattern: T_OPEN_PAREN.Pattern(),
					Kind:    T_OPEN_PAREN,
				},
				{
					Pattern: T_CLOSE_PAREN.Pattern(),
					Kind:    T_CLOSE_PAREN,
				},
				{
					Pattern: T_OPEN_BRACKET.Pattern(),
					Kind:    T_OPEN_BRACKET,
				},
				{
					Pattern: T_CLOSE_BRACKET.Pattern(),
					Kind:    T_CLOSE_BRACKET,
				},
			},
		},
	}
)

func (self TokenKind) Pattern() string {
	switch self {

	case T_SIGN_CMT_LINE:
		return "//"

	case T_SIGN_CMT_MULTILINE:
		return "/*"

	case T_SIGN_CMTMULT_CLOSE:
		return "*/"

	case T_SIGN_STR:
		return "`"

	case T_SIGN_COMP_CONST:
		return "#"

	case T_ASSIGN:
		return "="

	case T_DOT:
		return "."

	case T_SEP:
		return ","

	case T_PLUS:
		return "+"

	case T_SIGN_LABEL:
		return ":"

	case T_OPEN_CURLY:
		return "{"

	case T_CLOSE_CURLY:
		return "}"

	case T_OPEN_ARGS:
		return "("

	case T_OPEN_PAREN:
		return "("

	case T_CLOSE_PAREN:
		return ")"

	case T_OPEN_ATTRIB:
		return "@["

	case T_OPEN_BRACKET:
		return "["

	case T_CLOSE_BRACKET:
		return "]"

	case T_DO:
		return "do"

	case T_END:
		return "end"

	default:
		return ""
	}
}

func (self TokenKind) GetKeywordKind(val string) TokenKind {
	switch val {

	case "true", "false":
		return T_VAL_BOOL

	case "nil":
		return T_VAL_NIL

	case "const":
		return T_CONST

	case "def":
		return T_DEF

	case "func":
		return T_FUNC

	case "do":
		return T_DO

	case "end":
		return T_END

	case "export":
		return T_EXPORT

	case "mod":
		return T_MOD

	case "struct":
		return T_STRUCT

	case "str":
		return T_TYPE_STR

	case "bool":
		return T_TYPE_BOOL

	case "int":
		return T_TYPE_INT

	case "float":
		return T_TYPE_FLOAT

	default:
		return T_IDENT
	}
}

func (self TokenKind) GetValName() string {
	switch self {
	case T_VAL_STR:
		return "str"
	case T_VAL_BOOL:
		return "bool"
	case T_VAL_INT:
		return "int"
	case T_VAL_FLOAT:
		return "float"
	case T_VAL_NIL:
		return "nil"
	default:
		return ""
	}
}

func (self TokenKind) GetScopeCloser() TokenKind {
	switch self {

	case T_OPEN_ARGS:
		return T_CLOSE_PAREN

	case T_OPEN_PAREN:
		return T_CLOSE_PAREN

	case T_OPEN_CURLY:
		return T_CLOSE_CURLY

	case T_OPEN_ATTRIB, T_OPEN_BRACKET:
		return T_CLOSE_BRACKET

	case T_DO:
		return T_END

	default:
		return 0
	}
}
