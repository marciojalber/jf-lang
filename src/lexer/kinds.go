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
    T_INCLUDE
    T_LANG_CHANGE
    T_LABEL
    T_PARAM
    
    // Value types
    T_VAL_NIL
    T_VAL_BOOL
    T_VAL_STR
    T_VAL_INT
    T_VAL_FLOAT
    T_VAL_LIST
    T_VAL_LIST_BOOL
    T_VAL_LIST_STR
    T_VAL_LIST_INT
    T_VAL_LIST_FLOAT
    T_VAL_MAP
    
    // Signs
    T_CMT_LINE_SQL
    T_SIGN_CMT_LINE
    T_SIGN_CMT_MULTILINE
    T_SIGN_CMTMULT_CLOSE
    T_SIGN_COMP_CONST
    T_SIGN_LABEL
    T_SIGN_STR1
    T_SIGN_STR2
    T_SIGN_STR3
    
    // Scope
    T_INI_MODESQL
    T_INI_INCLUDE
    T_END_INCLUDE
    T_OPEN_CURLY
    T_CLOSE_CURLY
    T_OPEN_PAREN
    T_OPEN_ARGS
    T_CLOSE_PAREN
    T_OPEN_INTEROP
    T_CLOSE_INTEROP
    T_OPEN_ATTRIB
    T_OPEN_BRACKET
    T_CLOSE_BRACKET
    
    // Comparators
    T_EQUAL
    T_DIFF
    T_GRT
    T_GRT_EQ
    T_LESS
    T_LESS_EQ
    
    // Others
    T_QUESTION
    T_ACCESS
    T_DBL_ARROW
    T_ARROW
    T_ASSIGN
    T_VARIADIC
    T_RANGE
    T_DOT
    T_SEP
    T_STMT_END
    
    // Operators
    T_PLUS
    T_MINUS
    T_MUL
    T_DIV
    T_REMIND
    T_POW
    
    // Keywords
    T_DO
    T_END
    T_TYPE_STR
    T_TYPE_BOOL
    T_TYPE_INT
    T_TYPE_FLOAT
    T_EXPORT
    T_RENDER
    T_SET
    
    // Exceptions
    T_EOL
    T_INVALID = 99
)

func (self TokenKind) Name() string {
	switch self { 

    // With content
    case T_IDENT:
        return "T_IDENT"
    case T_CMT_LINE:
        return "T_CMT_LINE"
    case T_CMT_MULTILINE:
        return "T_CMT_MULTILINE"
    case T_COMP_CONST:
        return "T_COMP_CONST"
    case T_INCLUDE:
        return "T_INCLUDE"
    case T_LANG_CHANGE:
        return "T_LANG_CHANGE"
    case T_LABEL:
        return "T_LABEL"
    case T_PARAM:
        return "T_PARAM"

    // Value types
    case T_VAL_NIL:
        return "T_VAL_NIL"
    case T_VAL_BOOL:
        return "T_VAL_BOOL"
    case T_VAL_STR:
        return "T_VAL_STR"
    case T_VAL_INT:
        return "T_VAL_INT"
    case T_VAL_FLOAT:
        return "T_VAL_FLOAT"
    case T_VAL_LIST:
        return "T_VAL_LIST"
    case T_VAL_LIST_BOOL:
        return "T_VAL_LIST_BOOL"
    case T_VAL_LIST_STR:
        return "T_VAL_LIST_STR"
    case T_VAL_LIST_INT:
        return "T_VAL_LIST_INT"
    case T_VAL_LIST_FLOAT:
        return "T_VAL_LIST_FLOAT"
    case T_VAL_MAP:
        return "T_VAL_MAP"

    // Signs
    case T_CMT_LINE_SQL:
        return "T_CMT_LINE_SQL"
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
    case T_SIGN_STR1:
        return "T_SIGN_STR1"
    case T_SIGN_STR2:
        return "T_SIGN_STR2"
    case T_SIGN_STR3:
        return "T_SIGN_STR3"

    // Scope
    case T_INI_MODESQL:
        return "T_INI_MODESQL"
    case T_INI_INCLUDE:
        return "T_INI_INCLUDE"
    case T_END_INCLUDE:
        return "T_END_INCLUDE"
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
    case T_OPEN_INTEROP:
        return "T_OPEN_INTEROP"
    case T_CLOSE_INTEROP:
        return "T_CLOSE_INTEROP"
    case T_OPEN_ATTRIB:
        return "T_OPEN_ATTRIB"
    case T_OPEN_BRACKET:
        return "T_OPEN_BRACKET"
    case T_CLOSE_BRACKET:
        return "T_CLOSE_BRACKET"

    // Comparators
    case T_EQUAL:
        return "T_EQUAL"
    case T_DIFF:
        return "T_DIFF"
    case T_GRT:
        return "T_GRT"
    case T_GRT_EQ:
        return "T_GRT_EQ"
    case T_LESS:
        return "T_LESS"
    case T_LESS_EQ:
        return "T_LESS_EQ"

    // Others
    case T_QUESTION:
        return "T_QUESTION"
    case T_ACCESS:
        return "T_ACCESS"
    case T_DBL_ARROW:
        return "T_DBL_ARROW"
    case T_ARROW:
        return "T_ARROW"
    case T_ASSIGN:
        return "T_ASSIGN"
    case T_VARIADIC:
        return "T_VARIADIC"
    case T_RANGE:
        return "T_RANGE"
    case T_DOT:
        return "T_DOT"
    case T_SEP:
        return "T_SEP"
    case T_STMT_END:
        return "T_STMT_END"

    // Operators
    case T_PLUS:
        return "T_PLUS"
    case T_MINUS:
        return "T_MINUS"
    case T_MUL:
        return "T_MUL"
    case T_DIV:
        return "T_DIV"
    case T_REMIND:
        return "T_REMIND"
    case T_POW:
        return "T_POW"

    // Keywords
    case T_DO:
        return "T_DO"
    case T_END:
        return "T_END"
    case T_TYPE_STR:
        return "T_TYPE_STR"
    case T_TYPE_BOOL:
        return "T_TYPE_BOOL"
    case T_TYPE_INT:
        return "T_TYPE_INT"
    case T_TYPE_FLOAT:
        return "T_TYPE_FLOAT"
    case T_EXPORT:
        return "T_EXPORT"
    case T_RENDER:
        return "T_RENDER"
    case T_SET:
        return "T_SET"

    // Exceptions
    case T_EOL:
        return "T_EOL"
    case T_INVALID:
        return "T_INVALID"
	
    default:
		return fmt.Sprintf("[%d: UNDEFINED]", self)
	}
}

func (self TokenKind) StrCod() string {
	switch self { 

    // With content
    case T_IDENT:
        return strconv.Itoa(int(T_IDENT))
    case T_CMT_LINE:
        return strconv.Itoa(int(T_CMT_LINE))
    case T_CMT_MULTILINE:
        return strconv.Itoa(int(T_CMT_MULTILINE))
    case T_COMP_CONST:
        return strconv.Itoa(int(T_COMP_CONST))
    case T_INCLUDE:
        return strconv.Itoa(int(T_INCLUDE))
    case T_LANG_CHANGE:
        return strconv.Itoa(int(T_LANG_CHANGE))
    case T_LABEL:
        return strconv.Itoa(int(T_LABEL))
    case T_PARAM:
        return strconv.Itoa(int(T_PARAM))

    // Value types
    case T_VAL_NIL:
        return strconv.Itoa(int(T_VAL_NIL))
    case T_VAL_BOOL:
        return strconv.Itoa(int(T_VAL_BOOL))
    case T_VAL_STR:
        return strconv.Itoa(int(T_VAL_STR))
    case T_VAL_INT:
        return strconv.Itoa(int(T_VAL_INT))
    case T_VAL_FLOAT:
        return strconv.Itoa(int(T_VAL_FLOAT))
    case T_VAL_LIST:
        return strconv.Itoa(int(T_VAL_LIST))
    case T_VAL_LIST_BOOL:
        return strconv.Itoa(int(T_VAL_LIST_BOOL))
    case T_VAL_LIST_STR:
        return strconv.Itoa(int(T_VAL_LIST_STR))
    case T_VAL_LIST_INT:
        return strconv.Itoa(int(T_VAL_LIST_INT))
    case T_VAL_LIST_FLOAT:
        return strconv.Itoa(int(T_VAL_LIST_FLOAT))
    case T_VAL_MAP:
        return strconv.Itoa(int(T_VAL_MAP))

    // Signs
    case T_CMT_LINE_SQL:
        return strconv.Itoa(int(T_CMT_LINE_SQL))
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
    case T_SIGN_STR1:
        return strconv.Itoa(int(T_SIGN_STR1))
    case T_SIGN_STR2:
        return strconv.Itoa(int(T_SIGN_STR2))
    case T_SIGN_STR3:
        return strconv.Itoa(int(T_SIGN_STR3))

    // Scope
    case T_INI_MODESQL:
        return strconv.Itoa(int(T_INI_MODESQL))
    case T_INI_INCLUDE:
        return strconv.Itoa(int(T_INI_INCLUDE))
    case T_END_INCLUDE:
        return strconv.Itoa(int(T_END_INCLUDE))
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
    case T_OPEN_INTEROP:
        return strconv.Itoa(int(T_OPEN_INTEROP))
    case T_CLOSE_INTEROP:
        return strconv.Itoa(int(T_CLOSE_INTEROP))
    case T_OPEN_ATTRIB:
        return strconv.Itoa(int(T_OPEN_ATTRIB))
    case T_OPEN_BRACKET:
        return strconv.Itoa(int(T_OPEN_BRACKET))
    case T_CLOSE_BRACKET:
        return strconv.Itoa(int(T_CLOSE_BRACKET))

    // Comparators
    case T_EQUAL:
        return strconv.Itoa(int(T_EQUAL))
    case T_DIFF:
        return strconv.Itoa(int(T_DIFF))
    case T_GRT:
        return strconv.Itoa(int(T_GRT))
    case T_GRT_EQ:
        return strconv.Itoa(int(T_GRT_EQ))
    case T_LESS:
        return strconv.Itoa(int(T_LESS))
    case T_LESS_EQ:
        return strconv.Itoa(int(T_LESS_EQ))

    // Others
    case T_QUESTION:
        return strconv.Itoa(int(T_QUESTION))
    case T_ACCESS:
        return strconv.Itoa(int(T_ACCESS))
    case T_DBL_ARROW:
        return strconv.Itoa(int(T_DBL_ARROW))
    case T_ARROW:
        return strconv.Itoa(int(T_ARROW))
    case T_ASSIGN:
        return strconv.Itoa(int(T_ASSIGN))
    case T_VARIADIC:
        return strconv.Itoa(int(T_VARIADIC))
    case T_RANGE:
        return strconv.Itoa(int(T_RANGE))
    case T_DOT:
        return strconv.Itoa(int(T_DOT))
    case T_SEP:
        return strconv.Itoa(int(T_SEP))
    case T_STMT_END:
        return strconv.Itoa(int(T_STMT_END))

    // Operators
    case T_PLUS:
        return strconv.Itoa(int(T_PLUS))
    case T_MINUS:
        return strconv.Itoa(int(T_MINUS))
    case T_MUL:
        return strconv.Itoa(int(T_MUL))
    case T_DIV:
        return strconv.Itoa(int(T_DIV))
    case T_REMIND:
        return strconv.Itoa(int(T_REMIND))
    case T_POW:
        return strconv.Itoa(int(T_POW))

    // Keywords
    case T_DO:
        return strconv.Itoa(int(T_DO))
    case T_END:
        return strconv.Itoa(int(T_END))
    case T_TYPE_STR:
        return strconv.Itoa(int(T_TYPE_STR))
    case T_TYPE_BOOL:
        return strconv.Itoa(int(T_TYPE_BOOL))
    case T_TYPE_INT:
        return strconv.Itoa(int(T_TYPE_INT))
    case T_TYPE_FLOAT:
        return strconv.Itoa(int(T_TYPE_FLOAT))
    case T_EXPORT:
        return strconv.Itoa(int(T_EXPORT))
    case T_RENDER:
        return strconv.Itoa(int(T_RENDER))
    case T_SET:
        return strconv.Itoa(int(T_SET))

    // Exceptions
    case T_EOL:
        return strconv.Itoa(int(T_EOL))
    case T_INVALID:
        return strconv.Itoa(int(T_INVALID))
	
    default:
		return fmt.Sprintf("[%d: UNDEFINED]", self)
	}
}

func (self TokenKind) GetKeywordKind(val string) TokenKind {
	switch val {

	case "true", "false":
		return T_VAL_BOOL

	case "nil":
		return T_VAL_NIL

    case "do":
        return T_DO

    case "end":
        return T_END

    case "str":
        return T_TYPE_STR

    case "bool":
        return T_TYPE_BOOL

    case "int":
        return T_TYPE_INT

    case "float":
        return T_TYPE_FLOAT

    case "export":
        return T_EXPORT

    case "render":
        return T_RENDER

    case "set":
        return T_SET

	default:
		return T_IDENT
	}
}

func (self TokenKind) GetValName() string {
	switch self { 

    case T_VAL_NIL:
        return "nil"

    case T_VAL_BOOL:
        return "bool"

    case T_VAL_STR:
        return "str"

    case T_VAL_INT:
        return "int"

    case T_VAL_FLOAT:
        return "float"

    case T_VAL_LIST:
        return "list[nil]"

    case T_VAL_LIST_BOOL:
        return "list[bool]"

    case T_VAL_LIST_STR:
        return "list[str]"

    case T_VAL_LIST_INT:
        return "list[int]"

    case T_VAL_LIST_FLOAT:
        return "list[float]"

    case T_VAL_MAP:
        return "map"
	
    default:
		return ""
	}
}

func (self TokenKind) GetScopeCloser() TokenKind {
	switch self { 

    case T_INI_MODESQL:
        return T_CLOSE_CURLY

    case T_OPEN_ARGS:
        return T_CLOSE_PAREN

    case T_OPEN_PAREN:
        return T_CLOSE_PAREN

    case T_OPEN_CURLY:
        return T_CLOSE_CURLY

    case T_OPEN_ATTRIB, T_OPEN_BRACKET:
        return T_CLOSE_BRACKET

    case T_OPEN_INTEROP:
        return T_CLOSE_INTEROP

    case T_DO:
        return T_END

	default:
		return 0
	}
}

func (self TokenKind) Pattern() string {
	switch self { 
    
    case T_CMT_LINE_SQL:
        return "--"
    
    case T_SIGN_CMT_LINE:
        return "//"
    
    case T_SIGN_CMT_MULTILINE:
        return "/*"
    
    case T_SIGN_CMTMULT_CLOSE:
        return "*/"
    
    case T_SIGN_COMP_CONST:
        return "#"
    
    case T_SIGN_LABEL:
        return ":"
    
    case T_SIGN_STR1:
        return "\""
    
    case T_SIGN_STR2:
        return "'"
    
    case T_SIGN_STR3:
        return "`"
    
    case T_INI_MODESQL:
        return "@sql{"
    
    case T_INI_INCLUDE:
        return "<:"
    
    case T_END_INCLUDE:
        return ":>"
    
    case T_OPEN_CURLY:
        return "{"
    
    case T_CLOSE_CURLY:
        return "}"
    
    case T_OPEN_PAREN:
        return "("
    
    case T_OPEN_ARGS:
        return "("
    
    case T_CLOSE_PAREN:
        return ")"
    
    case T_OPEN_INTEROP:
        return "{{"
    
    case T_CLOSE_INTEROP:
        return "}}"
    
    case T_OPEN_ATTRIB:
        return "@["
    
    case T_OPEN_BRACKET:
        return "["
    
    case T_CLOSE_BRACKET:
        return "]"
    
    case T_EQUAL:
        return "=="
    
    case T_DIFF:
        return "!="
    
    case T_GRT:
        return ">"
    
    case T_GRT_EQ:
        return ">="
    
    case T_LESS:
        return "<"
    
    case T_LESS_EQ:
        return "<="
    
    case T_QUESTION:
        return "?"
    
    case T_ACCESS:
        return "::"
    
    case T_DBL_ARROW:
        return "=>"
    
    case T_ARROW:
        return "->"
    
    case T_ASSIGN:
        return "="
    
    case T_VARIADIC:
        return "..."
    
    case T_RANGE:
        return ".."
    
    case T_DOT:
        return "."
    
    case T_SEP:
        return ","
    
    case T_STMT_END:
        return ";"
    
    case T_PLUS:
        return "+"
    
    case T_MINUS:
        return "-"
    
    case T_MUL:
        return "*"
    
    case T_DIV:
        return "/"
    
    case T_REMIND:
        return "%"
    
    case T_POW:
        return "**"
    
    case T_DO:
        return "do"
    
    case T_END:
        return "end"
    
    case T_TYPE_STR:
        return "str"
    
    case T_TYPE_BOOL:
        return "bool"
    
    case T_TYPE_INT:
        return "int"
    
    case T_TYPE_FLOAT:
        return "float"
    
    case T_EXPORT:
        return "export"
    
    case T_RENDER:
        return "render"
    
    case T_SET:
        return "set"
	
    default:
		return ""
	}
}

type TokenKindBySize struct {
	Length   int
	Patterns []TokenKind
}

var (
	symbols = []TokenKindBySize{
		{
			Length: 5,
			Patterns: []TokenKind{ 
                T_INI_MODESQL,
            },
        },
		{
			Length: 4,
			Patterns: []TokenKind{ 
            },
        },
		{
			Length: 3,
			Patterns: []TokenKind{ 
                T_VARIADIC,
            },
        },
		{
			Length: 2,
			Patterns: []TokenKind{ 
                T_CMT_LINE_SQL,
                T_SIGN_CMT_LINE,
                T_SIGN_CMT_MULTILINE,
                T_SIGN_CMTMULT_CLOSE,
                T_INI_INCLUDE,
                T_END_INCLUDE,
                T_OPEN_INTEROP,
                T_CLOSE_INTEROP,
                T_OPEN_ATTRIB,
                T_EQUAL,
                T_DIFF,
                T_GRT_EQ,
                T_LESS_EQ,
                T_ACCESS,
                T_DBL_ARROW,
                T_ARROW,
                T_RANGE,
                T_POW,
            },
        },
		{
			Length: 1,
			Patterns: []TokenKind{ 
                T_SIGN_COMP_CONST,
                T_SIGN_LABEL,
                T_SIGN_STR1,
                T_SIGN_STR2,
                T_SIGN_STR3,
                T_OPEN_CURLY,
                T_CLOSE_CURLY,
                T_OPEN_PAREN,
                T_CLOSE_PAREN,
                T_OPEN_BRACKET,
                T_CLOSE_BRACKET,
                T_GRT,
                T_LESS,
                T_QUESTION,
                T_ASSIGN,
                T_DOT,
                T_SEP,
                T_STMT_END,
                T_PLUS,
                T_MINUS,
                T_MUL,
                T_DIV,
                T_REMIND,
            },
        },
    }
)
