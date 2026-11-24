package parse

import (
	"encoding/binary"
	"fmt"
	"strconv"

	"github.com/marciojalber/dml4/src/lexer"
)

type ExprState uint8

const (
	ExprStateNone ExprState = iota
	ExprStateValue
	ExprStateIndex
	ExprStateMethod
)

type Op uint8

const (
	OpSum Op = iota
	OpSub
	OpMul
	OpDiv
	OpRem
)

func (self *Parser) evaluateExpr() (lexer.TokenKind, string) {
	tot := len(self.scanner.Tokens())
	kind := lexer.T_VAL_NIL
	valRes := "nil"
	self.cursor++

	var (
		state ExprState
		value Value
		ok    bool
	)

loop_for:
	for self.cursor < tot {
		// Get token
		tk := self.getToken()
		if tk.Ignore {
			self.cursor++
			continue
		}

		switch state {
		case ExprStateNone:
			switch tk.Kind {

			case lexer.T_VAL_BOOL,
				lexer.T_VAL_STR,
				lexer.T_VAL_INT,
				lexer.T_VAL_FLOAT,
				lexer.T_OPEN_BRACKET:
				value = self.getExprValue()
				state = ExprStateValue

			case lexer.T_IDENT:
				value, ok = self.values[tk.Val]
				if !ok {
					msg := "Value [%s] was not set"
					msg = fmt.Sprintf(msg, tk.Val)
					self.addError(msg)
					state = 0
					return lexer.T_VAL_NIL, "nil"
				}
				state = ExprStateValue

			case lexer.T_CLOSE_PAREN:
				break loop_for

			default:
				// @todo error
			}

		case ExprStateValue:
			switch tk.Kind {
			case lexer.T_DOT:
				state = ExprStateIndex

			case lexer.T_ACCESS:
				state = ExprStateMethod

			case lexer.T_CLOSE_PAREN:
				break loop_for

			default:
				// @todo error
			}

		case ExprStateIndex:
			switch tk.Kind {

			case lexer.T_IDENT:
				if value.Kind != lexer.T_VAL_MAP {
					self.addError("Trying to access key from non map value")
					break
				}

				idx, ok := value.ValMap[tk.Val]
				if !ok {
					self.addError("Trying to access inexistent key [" + tk.Val + "] from map value")
					break
				}

				value = value.ValList[idx]

			case lexer.T_VAL_INT:
				if value.Kind != lexer.T_VAL_LIST {
					self.addError("Trying to access index from non list value")
					state = ExprStateValue
					break
				}

				// @revise Supposed val limited at int
				val64, _ := strconv.ParseInt(tk.Val, 10, 64)
				val := int(val64)
				len_list := len(value.ValList)

				if val >= len_list {
					msg := "Trying to access index out of range [%d of %d]"
					msg = fmt.Sprintf(msg, val, len_list-1)
					self.addError(msg)
					state = ExprStateValue
					break
				}

				fmt.Println(len_list, "-", val)
				if val < 0 {
					if len_list+val < 0 {
						msg := "Trying to access reversed index] out of range [%d of %d]"
						msg = fmt.Sprintf(msg, val, len_list-1)
						self.addError(msg)
						state = ExprStateValue
						break
					}
					val = len_list + val
				}

				value = value.ValList[val]
				state = ExprStateValue

			case lexer.T_CLOSE_PAREN:
				self.expected("value index")
				break loop_for

			default:
				// @todo error
			}

		case ExprStateMethod:
			switch tk.Kind {
			case lexer.T_IDENT:
				switch tk.Val {
				case "len":
					self.evaluateExprMethodLen(&value)

				case "kind":
					evaluateExprMethodKind(&value)

				case "str":
					evaluateExprMethodStr(&value)

				default:
					msg := "There is no method called [" + tk.Val + "]"
					self.addError(msg)
				}

			case lexer.T_CLOSE_PAREN:
				self.expected("some method")
				break loop_for

			default:
				// @todo error
			}
			state = ExprStateValue
		}

		self.cursor++
	}

	if value.Kind != 0 {
		kind = value.Kind
		valRes = value.ToString()
	}

	state = 0
	return kind, valRes
}

func (self *Parser) evaluateExprMethodLen(value *Value) {
	var val int64
	switch value.Kind {
	case lexer.T_VAL_STR:
		val = int64(value.Extra)
	case lexer.T_VAL_LIST, lexer.T_VAL_MAP:
		val = int64(len(value.ValList))
	default:
		msg := "Trying to get .len of [%s]"
		msg = fmt.Sprintf(msg, value.Kind.Name())
		self.addError(msg)
	}

	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(val))
	*value = Value{
		Kind:     lexer.T_VAL_INT,
		ValBytes: b[:],
	}
}

func evaluateExprMethodKind(value *Value) {
	val := value.Kind.GetValName()
	if value.Kind == lexer.T_VAL_LIST {
		val += "[" + value.ListKind.GetValName() + "]"
	}
	b := []byte(val)
	*value = Value{
		Kind:     lexer.T_VAL_STR,
		Extra:    uint32(len(b)),
		ValBytes: b,
	}
}

func evaluateExprMethodStr(value *Value) {
	val := []byte(value.ToString())
	*value = Value{
		Kind:     lexer.T_VAL_STR,
		Extra:    uint32(len(val)),
		ValBytes: val,
	}
}
