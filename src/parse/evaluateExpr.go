package parse

import (
	"encoding/binary"
	"fmt"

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
		case ExprStateMethod:
			if tk.Kind == lexer.T_IDENT {
				switch tk.Val {
				case "len":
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
					value = Value{
						Kind:     lexer.T_VAL_INT,
						ValBytes: b[:],
					}

				case "kind":
					val := value.Kind.Name()
					if value.Kind == lexer.T_VAL_LIST {
						val += "[" + value.ListKind.Name() + "]"
					}
					b := []byte(val)
					value = Value{
						Kind:     lexer.T_VAL_STR,
						Extra:    uint32(len(b)),
						ValBytes: b,
					}

				case "str":
					val := []byte(value.String())
					value = Value{
						Kind:     lexer.T_VAL_STR,
						Extra:    uint32(len(val)),
						ValBytes: val,
					}
				}
			} else {
				// @todo error
			}
			state = ExprStateValue
		}

		self.cursor++
	}

	if value.Kind != 0 {
		kind = value.Kind
		valRes = value.String()
	}

	state = 0
	return kind, valRes
}
