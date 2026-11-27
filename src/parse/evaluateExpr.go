package parse

import (
	"fmt"
	"strconv"

	"github.com/marciojalber/dml4/src/lexer"
)

type ExprState uint8

const (
	ExprStateNone ExprState = iota
	ExprStateValue
	ExprStateOp
	ExprStateIndex
	ExprStateMethod
)

const (
	PrecedSum uint8 = 0
	PrecedSub uint8 = 0

	PrecedMul uint8 = 1
	PrecedDiv uint8 = 1
	PrecedRem uint8 = 1
	PrecedPow uint8 = 1

	PrecedComp uint8 = 2

	PrecedNeg uint8 = 3
)

type Operator struct {
	Kind   lexer.TokenKind
	Preced uint8
}

func (self *Parser) evaluateExpr() (lexer.TokenKind, string) {
	tot := len(self.scanner.Tokens())
	kind := lexer.T_VAL_NIL
	valRes := "nil"
	self.cursor++

	var (
		state       ExprState
		stackValues = [][]Value{}
		/*
			stackOps    = [][]Operator{}
		*/
		values           = []Value{}
		precedence uint8 = 0
		ops              = []Operator{}
	)

loop_for:
	for self.cursor < tot {
		// Get token
		tk := self.getToken()
		if tk.Ignore {
			self.cursor++
			continue
		}

		lastValue := len(values) - 1
		switch state {
		case ExprStateNone:
			switch tk.Kind {

			case lexer.T_VAL_BOOL,
				lexer.T_VAL_STR,
				lexer.T_VAL_INT,
				lexer.T_VAL_FLOAT,
				lexer.T_OPEN_BRACKET,
				lexer.T_OPEN_CURLY:
				values = append(values, self.getExprValue())
				state = ExprStateValue

			case lexer.T_IDENT:
				curValue, ok := self.values[tk.Val]
				if !ok {
					msg := "Value [%s] was not set"
					msg = fmt.Sprintf(msg, tk.Val)
					self.addError(msg)
					state = 0
					return lexer.T_VAL_NIL, "nil"
				}
				values = append(values, curValue)
				state = ExprStateValue

			case lexer.T_CLOSE_PAREN:
				break loop_for

			default:
				self.expected("some value")
				// @todo error
			}

		case ExprStateValue:
			switch tk.Kind {
			case lexer.T_DOT:
				state = ExprStateIndex

			case lexer.T_ACCESS:
				state = ExprStateMethod

			case lexer.T_CLOSE_PAREN:
				tot_stackValues := len(stackValues)
				if tot_stackValues != 0 {
					values, ops = self.evaluateExprCalculate(0, values, ops)
					values = append(stackValues[tot_stackValues-1], values...)
				} else {
					break loop_for
				}

			case lexer.T_PLUS:
				preced := PrecedSum + precedence
				values, ops = self.evaluateExprCalculate(preced, values, ops)
				ops = append(ops, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				state = ExprStateOp

			case lexer.T_MINUS:
				preced := PrecedSub + precedence
				values, ops = self.evaluateExprCalculate(preced, values, ops)
				ops = append(ops, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				state = ExprStateOp

			case lexer.T_MUL:
				preced := PrecedMul + precedence
				values, ops = self.evaluateExprCalculate(preced, values, ops)
				ops = append(ops, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				state = ExprStateOp

			case lexer.T_DIV:
				preced := PrecedDiv + precedence
				values, ops = self.evaluateExprCalculate(preced, values, ops)
				ops = append(ops, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				state = ExprStateOp

			case lexer.T_REMIND:
				preced := PrecedRem + precedence
				values, ops = self.evaluateExprCalculate(preced, values, ops)
				ops = append(ops, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				state = ExprStateOp

			case lexer.T_POW:
				preced := PrecedPow + precedence
				values, ops = self.evaluateExprCalculate(preced, values, ops)
				ops = append(ops, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				state = ExprStateOp

			default:
				self.expected("end of expression, prop/fn call or some operator")
				// @todo error
			}

		case ExprStateIndex:
			switch tk.Kind {

			case lexer.T_IDENT:
				if values[lastValue].Kind != lexer.T_VAL_MAP {
					self.addError("Trying to access key from non map value")
					break
				}

				idx, ok := values[lastValue].ValMap[tk.Val]
				if !ok {
					self.addError("Trying to access inexistent key [" + tk.Val + "] from map value")
					break
				}

				values[lastValue] = values[lastValue].ValList[idx]
				state = ExprStateValue

			case lexer.T_VAL_INT:
				if values[lastValue].Kind != lexer.T_VAL_LIST && values[lastValue].Kind != lexer.T_VAL_MAP {
					self.addError("Trying to access index from non list value")
					state = ExprStateValue
					break
				}

				// @revise Supposed val limited at int
				val64, _ := strconv.ParseInt(tk.Val, 10, 64)
				val := int(val64)
				len_list := len(values[lastValue].ValList)

				if val >= len_list {
					msg := "Trying to access index out of range [%d of %d]"
					msg = fmt.Sprintf(msg, val, len_list-1)
					self.addError(msg)
					state = ExprStateValue
					break
				}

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

				values[lastValue] = values[lastValue].ValList[val]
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
					values[lastValue] = self.evaluateExprMethodLen(values[lastValue])

				case "kind":
					values[lastValue] = evaluateExprMethodKind(values[lastValue])

				case "str":
					values[lastValue] = Value{
						Kind:   lexer.T_VAL_STR,
						ValStr: values[lastValue].ToString(),
					}

				default:
					msg := "There is no method called [" + tk.Val + "]"
					self.addError(msg)
				}

			case lexer.T_CLOSE_PAREN:
				self.expected("some prop or method")
				break loop_for

			default:
				// @todo error
			}
			state = ExprStateValue

		case ExprStateOp:
			switch tk.Kind {

			case lexer.T_VAL_BOOL,
				lexer.T_VAL_STR,
				lexer.T_VAL_INT,
				lexer.T_VAL_FLOAT,
				lexer.T_OPEN_BRACKET,
				lexer.T_OPEN_CURLY:
				curValue := self.getExprValue()
				values = append(values, curValue)
				state = ExprStateValue

			case lexer.T_IDENT:
				curValue, ok := self.values[tk.Val]
				if !ok {
					msg := "Value [%s] was not set"
					msg = fmt.Sprintf(msg, tk.Val)
					self.addError(msg)
					state = 0
					return lexer.T_VAL_NIL, "nil"
				}
				values = append(values, curValue)
				state = ExprStateValue

			case lexer.T_CLOSE_PAREN:
				break loop_for

			default:
				self.expected("some value")
				// @todo error
			}
		}

		self.cursor++
	}

	values, _ = self.evaluateExprCalculate(0, values, ops)

	if len(values) != 0 && values[0].Kind != 0 {
		kind = values[0].Kind
		valRes = values[0].ToString()
	}

	state = 0
	return kind, valRes
}
