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
	stack := [9]uint32{
		uint32(len(self.stockBytes)),
		uint32(len(self.stockInt)),
		uint32(len(self.stockFloat)),
		uint32(len(self.stockStr)),
		uint32(len(self.stockListBytes)),
		uint32(len(self.stockListInt)),
		uint32(len(self.stockListFloat)),
		uint32(len(self.stockListStr)),
		uint32(len(self.stockMap)),
	}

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

	switch_state:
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
					state = ExprStateValue
					break
				}

				val, ok := self.stockMap[values[lastValue].Pos][tk.Val]
				if !ok {
					self.addError("Trying to access inexistent key [" + tk.Val + "] from map value")
					break
				}

				values[lastValue] = val
				state = ExprStateValue

			case lexer.T_VAL_INT:
				switch values[lastValue].Kind {
				case lexer.T_VAL_LIST,
					lexer.T_VAL_LIST_BOOL,
					lexer.T_VAL_LIST_STR,
					lexer.T_VAL_LIST_INT,
					lexer.T_VAL_LIST_FLOAT:
				default:
					self.addError("Trying to access index from non list value")
					state = ExprStateValue
					break switch_state
				}

				// @revise Supposed val limited at int
				valIdx, _ := strconv.Atoi(tk.Val)
				var len_list int
				switch values[lastValue].Kind {
				case lexer.T_VAL_LIST_BOOL:
					len_list = len(self.stockListBytes[values[lastValue].Pos])
				case lexer.T_VAL_LIST_STR:
					len_list = len(self.stockListStr[values[lastValue].Pos])
				case lexer.T_VAL_LIST_INT:
					len_list = len(self.stockListInt[values[lastValue].Pos])
				case lexer.T_VAL_LIST_FLOAT:
					len_list = len(self.stockListFloat[values[lastValue].Pos])
				}

				if valIdx >= len_list {
					msg := "Trying to access index out of range [%d of %d]"
					msg = fmt.Sprintf(msg, valIdx, len_list-1)
					self.addError(msg)
					state = ExprStateValue
					break
				}

				if valIdx < 0 {
					if len_list+valIdx < 0 {
						msg := "Trying to access reversed index] out of range [%d of %d]"
						msg = fmt.Sprintf(msg, valIdx, len_list-1)
						self.addError(msg)
						state = ExprStateValue
						break
					}
					valIdx = len_list + valIdx
				}

				switch values[lastValue].Kind {

				case lexer.T_VAL_LIST_BOOL:
					idx := uint32(len(self.stockBytes))
					self.stockBytes = append(self.stockBytes, self.stockListBytes[values[lastValue].Pos][valIdx])
					values[lastValue] = Value{
						Kind: lexer.T_VAL_BOOL,
						Pos:  idx,
					}

				case lexer.T_VAL_LIST_STR:
					idx := uint32(len(self.stockStr))
					self.stockStr = append(self.stockStr, self.stockListStr[values[lastValue].Pos][valIdx])
					values[lastValue] = Value{
						Kind: lexer.T_VAL_STR,
						Pos:  idx,
					}

				case lexer.T_VAL_LIST_INT:
					idx := uint32(len(self.stockInt))
					self.stockInt = append(self.stockInt, self.stockListInt[values[lastValue].Pos][valIdx])
					values[lastValue] = Value{
						Kind: lexer.T_VAL_INT,
						Pos:  idx,
					}

				case lexer.T_VAL_LIST_FLOAT:
					idx := uint32(len(self.stockFloat))
					self.stockFloat = append(self.stockFloat, self.stockListFloat[values[lastValue].Pos][valIdx])
					values[lastValue] = Value{
						Kind: lexer.T_VAL_INT,
						Pos:  idx,
					}
				}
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
					idx := uint32(len(self.stockInt))
					value := values[lastValue]
					switch values[lastValue].Kind {

					case lexer.T_VAL_STR:
						self.stockInt = append(self.stockInt, int64(len(self.stockStr[value.Pos])))
						values[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST:
						self.stockInt = append(self.stockInt, 0)
						values[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST_BOOL:
						self.stockInt = append(self.stockInt, int64(len(self.stockListBytes[value.Pos])))
						values[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST_STR:
						self.stockInt = append(self.stockInt, int64(len(self.stockListStr[value.Pos])))
						values[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST_INT:
						self.stockInt = append(self.stockInt, int64(len(self.stockListInt[value.Pos])))
						values[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST_FLOAT:
						self.stockInt = append(self.stockInt, int64(len(self.stockListFloat[value.Pos])))
						values[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_MAP:
						self.stockInt = append(self.stockInt, int64(len(self.stockMap[value.Pos])))
						values[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
					}

				case "kind":
					value := values[lastValue]
					val := value.Kind.GetValName()
					idx := uint32(len(self.stockStr))
					self.stockStr = append(self.stockStr, val)
					values[lastValue] = Value{
						Kind: lexer.T_VAL_STR,
						Pos:  idx,
					}

				case "str":
					val := self.ToString(values[lastValue])
					idx := uint32(len(self.stockStr))
					self.stockStr = append(self.stockStr, val)

					values[lastValue] = Value{
						Kind: lexer.T_VAL_STR,
						Pos:  idx,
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
		valRes = self.ToString(values[0])
	}

	self.stockBytes = self.stockBytes[:stack[0]]
	self.stockInt = self.stockInt[:stack[1]]
	self.stockFloat = self.stockFloat[:stack[2]]
	self.stockStr = self.stockStr[:stack[3]]
	self.stockListBytes = self.stockListBytes[:stack[4]]
	self.stockListInt = self.stockListInt[:stack[5]]
	self.stockListFloat = self.stockListFloat[:stack[6]]
	self.stockListStr = self.stockListStr[:stack[7]]
	self.stockMap = self.stockMap[:stack[8]]

	state = 0
	return kind, valRes
}
