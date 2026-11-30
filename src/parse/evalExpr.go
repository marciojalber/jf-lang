package parse

import (
	"fmt"
	"strconv"

	"github.com/marciojalber/dml4/src/lexer"
)

type evalHandler struct {
	evalState  EvalState
	evalPreced uint8
	evalValues []Value
	evalOps    []Operator
}

type EvalState uint8

const (
	EvalStateNone EvalState = iota
	EvalStateValue
	EvalStateOp
	EvalStateIndex
	EvalStateMethod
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

	self.evalValues = []Value{}
	self.evalOps = []Operator{}

loop_for:
	for self.cursor < tot {
		tk := self.getToken()
		if tk.Ignore {
			self.cursor++
			continue
		}

		lastValue := len(self.evalValues) - 1

	switch_state:
		switch self.evalState {
		case EvalStateNone:
			switch tk.Kind {

			case lexer.T_OPEN_PAREN:
				self.evalPreced += 10

			case lexer.T_VAL_BOOL,
				lexer.T_VAL_STR,
				lexer.T_VAL_INT,
				lexer.T_VAL_FLOAT,
				lexer.T_OPEN_BRACKET,
				lexer.T_OPEN_CURLY:
				self.evalValues = append(self.evalValues, self.getExprValue())
				self.evalState = EvalStateValue

			case lexer.T_IDENT:
				curValue, ok := self.values[tk.Val]
				if !ok {
					msg := "Value [%s] was not set"
					msg = fmt.Sprintf(msg, tk.Val)
					self.addError(msg)
					self.evalState = 0
					return lexer.T_VAL_NIL, "nil"
				}
				self.evalValues = append(self.evalValues, curValue)
				self.evalState = EvalStateValue

			case lexer.T_CLOSE_PAREN:
				break loop_for

			default:
				self.expected("some value")
				// @todo error
			}

		case EvalStateValue:
			switch tk.Kind {
			case lexer.T_DOT:
				self.evalState = EvalStateIndex

			case lexer.T_ACCESS:
				self.evalState = EvalStateMethod

			case lexer.T_CLOSE_PAREN:
				if self.evalPreced != 0 {
					self.evalPreced -= 10
					self.evalValues, self.evalOps = self.evaluateExprCalculate(0, self.evalValues, self.evalOps)
				} else {
					break loop_for
				}

			case lexer.T_PLUS:
				preced := PrecedSum + self.evalPreced
				self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
				self.evalOps = append(self.evalOps, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				self.evalState = EvalStateOp

			case lexer.T_MINUS:
				preced := PrecedSub + self.evalPreced
				self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
				self.evalOps = append(self.evalOps, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				self.evalState = EvalStateOp

			case lexer.T_MUL:
				preced := PrecedMul + self.evalPreced
				self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
				self.evalOps = append(self.evalOps, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				self.evalState = EvalStateOp

			case lexer.T_DIV:
				preced := PrecedDiv + self.evalPreced
				self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
				self.evalOps = append(self.evalOps, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				self.evalState = EvalStateOp

			case lexer.T_REMIND:
				preced := PrecedRem + self.evalPreced
				self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
				self.evalOps = append(self.evalOps, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				self.evalState = EvalStateOp

			case lexer.T_POW:
				preced := PrecedPow + self.evalPreced
				self.evalValues, self.evalOps = self.evaluateExprCalculate(preced, self.evalValues, self.evalOps)
				self.evalOps = append(self.evalOps, Operator{
					Kind:   tk.Kind,
					Preced: preced,
				})
				self.evalState = EvalStateOp

			default:
				self.expected("end of expression, prop/fn call or some operator")
				// @todo error
			}

		case EvalStateIndex:
			switch tk.Kind {

			case lexer.T_IDENT:
				if self.evalValues[lastValue].Kind != lexer.T_VAL_MAP {
					self.addError("Trying to access key from non map value")
					self.evalState = EvalStateValue
					break
				}

				val, ok := self.stockMap[self.evalValues[lastValue].Pos][tk.Val]
				if !ok {
					self.addError("Trying to access inexistent key [" + tk.Val + "] from map value")
					break
				}

				self.evalValues[lastValue] = val
				self.evalState = EvalStateValue

			case lexer.T_VAL_INT:
				switch self.evalValues[lastValue].Kind {
				case lexer.T_VAL_LIST,
					lexer.T_VAL_LIST_BOOL,
					lexer.T_VAL_LIST_STR,
					lexer.T_VAL_LIST_INT,
					lexer.T_VAL_LIST_FLOAT:
				default:
					self.addError("Trying to access index from non list value")
					self.evalState = EvalStateValue
					break switch_state
				}

				// @revise Supposed val limited at int
				valIdx, _ := strconv.Atoi(tk.Val)
				var len_list int
				switch self.evalValues[lastValue].Kind {
				case lexer.T_VAL_LIST_BOOL:
					len_list = len(self.stockListBytes[self.evalValues[lastValue].Pos])
				case lexer.T_VAL_LIST_STR:
					len_list = len(self.stockListStr[self.evalValues[lastValue].Pos])
				case lexer.T_VAL_LIST_INT:
					len_list = len(self.stockListInt[self.evalValues[lastValue].Pos])
				case lexer.T_VAL_LIST_FLOAT:
					len_list = len(self.stockListFloat[self.evalValues[lastValue].Pos])
				}

				if valIdx >= len_list {
					msg := "Trying to access index out of range [%d of %d]"
					msg = fmt.Sprintf(msg, valIdx, len_list-1)
					self.addError(msg)
					self.evalState = EvalStateValue
					break
				}

				if valIdx < 0 {
					if len_list+valIdx < 0 {
						msg := "Trying to access reversed index] out of range [%d of %d]"
						msg = fmt.Sprintf(msg, valIdx, len_list-1)
						self.addError(msg)
						self.evalState = EvalStateValue
						break
					}
					valIdx = len_list + valIdx
				}

				switch self.evalValues[lastValue].Kind {

				case lexer.T_VAL_LIST_BOOL:
					idx := uint32(len(self.stockBytes))
					self.stockBytes = append(self.stockBytes, self.stockListBytes[self.evalValues[lastValue].Pos][valIdx])
					self.evalValues[lastValue] = Value{
						Kind: lexer.T_VAL_BOOL,
						Pos:  idx,
					}

				case lexer.T_VAL_LIST_STR:
					idx := uint32(len(self.stockStr))
					self.stockStr = append(self.stockStr, self.stockListStr[self.evalValues[lastValue].Pos][valIdx])
					self.evalValues[lastValue] = Value{
						Kind: lexer.T_VAL_STR,
						Pos:  idx,
					}

				case lexer.T_VAL_LIST_INT:
					idx := uint32(len(self.stockInt))
					self.stockInt = append(self.stockInt, self.stockListInt[self.evalValues[lastValue].Pos][valIdx])
					self.evalValues[lastValue] = Value{
						Kind: lexer.T_VAL_INT,
						Pos:  idx,
					}

				case lexer.T_VAL_LIST_FLOAT:
					idx := uint32(len(self.stockFloat))
					self.stockFloat = append(self.stockFloat, self.stockListFloat[self.evalValues[lastValue].Pos][valIdx])
					self.evalValues[lastValue] = Value{
						Kind: lexer.T_VAL_INT,
						Pos:  idx,
					}
				}
				self.evalState = EvalStateValue

			case lexer.T_CLOSE_PAREN:
				self.expected("value index")
				break loop_for

			default:
				// @todo error
			}

		case EvalStateMethod:
			switch tk.Kind {
			case lexer.T_IDENT:
				switch tk.Val {
				case "len":
					idx := uint32(len(self.stockInt))
					value := self.evalValues[lastValue]
					switch self.evalValues[lastValue].Kind {

					case lexer.T_VAL_STR:
						self.stockInt = append(self.stockInt, int64(len(self.stockStr[value.Pos])))
						self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST:
						self.stockInt = append(self.stockInt, 0)
						self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST_BOOL:
						self.stockInt = append(self.stockInt, int64(len(self.stockListBytes[value.Pos])))
						self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST_STR:
						self.stockInt = append(self.stockInt, int64(len(self.stockListStr[value.Pos])))
						self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST_INT:
						self.stockInt = append(self.stockInt, int64(len(self.stockListInt[value.Pos])))
						self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_LIST_FLOAT:
						self.stockInt = append(self.stockInt, int64(len(self.stockListFloat[value.Pos])))
						self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

					case lexer.T_VAL_MAP:
						self.stockInt = append(self.stockInt, int64(len(self.stockMap[value.Pos])))
						self.evalValues[lastValue] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
					}

				case "kind":
					value := self.evalValues[lastValue]
					val := value.Kind.GetValName()
					idx := uint32(len(self.stockStr))
					self.stockStr = append(self.stockStr, val)
					self.evalValues[lastValue] = Value{
						Kind: lexer.T_VAL_STR,
						Pos:  idx,
					}

				case "bool":
					var val byte
					switch self.evalValues[lastValue].Kind {
					case lexer.T_VAL_NIL,
						lexer.T_VAL_LIST:
					case lexer.T_VAL_BOOL:
						if self.stockBytes[self.evalValues[lastValue].Pos] == 1 {
							val = 1
						}
					case lexer.T_VAL_STR:
						switch self.stockStr[self.evalValues[lastValue].Pos] {
						case "", "0", "false":
						default:
							val = 1
						}
					case lexer.T_VAL_INT:
						if self.stockInt[self.evalValues[lastValue].Pos] != 0 {
							val = 1
						}
					case lexer.T_VAL_FLOAT:
						if self.stockInt[self.evalValues[lastValue].Pos] != 0 {
							val = 1
						}
					case lexer.T_VAL_LIST_BOOL:
						val = 1
					case lexer.T_VAL_LIST_STR:
						val = 1
					case lexer.T_VAL_LIST_INT:
						val = 1
					case lexer.T_VAL_LIST_FLOAT:
						val = 1
					case lexer.T_VAL_MAP:
						if len(self.stockMap[self.evalValues[lastValue].Pos]) != 0 {
							val = 1
						}
					}

					idx := uint32(len(self.stockBytes))
					self.stockBytes = append(self.stockBytes, val)
					self.evalValues[lastValue] = Value{
						Kind: lexer.T_VAL_BOOL,
						Pos:  idx,
					}

				case "str":
					val := self.ToString(self.evalValues[lastValue])
					idx := uint32(len(self.stockStr))
					self.stockStr = append(self.stockStr, val)

					self.evalValues[lastValue] = Value{
						Kind: lexer.T_VAL_STR,
						Pos:  idx,
					}

				case "int":
					var val int64
					switch kind := self.evalValues[lastValue].Kind; kind {
					case lexer.T_VAL_NIL:
					case lexer.T_VAL_BOOL:
						if self.stockBytes[self.evalValues[lastValue].Pos] == 1 {
							val = 1
						}
					case lexer.T_VAL_STR:
						val, _ = strconv.ParseInt(self.stockStr[self.evalValues[lastValue].Pos], 10, 64)
					case lexer.T_VAL_INT:
						val = self.stockInt[self.evalValues[lastValue].Pos]
					case lexer.T_VAL_FLOAT:
						val = int64(self.stockFloat[self.evalValues[lastValue].Pos])
					case lexer.T_VAL_LIST,
						lexer.T_VAL_LIST_BOOL,
						lexer.T_VAL_LIST_STR,
						lexer.T_VAL_LIST_INT,
						lexer.T_VAL_LIST_FLOAT,
						lexer.T_VAL_MAP:

						msg := "Value of type [%s] can't be cast to int"
						msg = fmt.Sprintf(msg, kind.GetValName())
						self.addError(msg)
					}

					idx := uint32(len(self.stockInt))
					self.stockInt = append(self.stockInt, val)
					self.evalValues[lastValue] = Value{
						Kind: lexer.T_VAL_INT,
						Pos:  idx,
					}

				case "float":
					var val float64
					switch kind := self.evalValues[lastValue].Kind; kind {
					case lexer.T_VAL_NIL:
					case lexer.T_VAL_BOOL:
						if self.stockBytes[self.evalValues[lastValue].Pos] == 1 {
							val = 1.0
						}
					case lexer.T_VAL_STR:
						val, _ = strconv.ParseFloat(self.stockStr[self.evalValues[lastValue].Pos], 10)
					case lexer.T_VAL_INT:
						val = float64(self.stockInt[self.evalValues[lastValue].Pos])
					case lexer.T_VAL_FLOAT:
						val = self.stockFloat[self.evalValues[lastValue].Pos]
					case lexer.T_VAL_LIST,
						lexer.T_VAL_LIST_BOOL,
						lexer.T_VAL_LIST_STR,
						lexer.T_VAL_LIST_INT,
						lexer.T_VAL_LIST_FLOAT,
						lexer.T_VAL_MAP:

						msg := "Value of type [%s] can't be cast to int"
						msg = fmt.Sprintf(msg, kind.GetValName())
						self.addError(msg)
					}

					idx := uint32(len(self.stockFloat))
					self.stockFloat = append(self.stockFloat, val)
					self.evalValues[lastValue] = Value{
						Kind: lexer.T_VAL_FLOAT,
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
			self.evalState = EvalStateValue

		case EvalStateOp:
			switch tk.Kind {

			case lexer.T_VAL_BOOL,
				lexer.T_VAL_STR,
				lexer.T_VAL_INT,
				lexer.T_VAL_FLOAT,
				lexer.T_OPEN_BRACKET,
				lexer.T_OPEN_CURLY:
				curValue := self.getExprValue()
				self.evalValues = append(self.evalValues, curValue)
				self.evalState = EvalStateValue

			case lexer.T_IDENT:
				curValue, ok := self.values[tk.Val]
				if !ok {
					msg := "Value [%s] was not set"
					msg = fmt.Sprintf(msg, tk.Val)
					self.addError(msg)
					self.evalState = 0
					return lexer.T_VAL_NIL, "nil"
				}
				self.evalValues = append(self.evalValues, curValue)
				self.evalState = EvalStateValue

			case lexer.T_CLOSE_PAREN:
				break loop_for

			default:
				self.expected("some value")
				// @todo error
			}
		}

		self.cursor++
	}

	self.evalValues, _ = self.evaluateExprCalculate(0, self.evalValues, self.evalOps)

	if len(self.evalValues) != 0 && self.evalValues[0].Kind != 0 {
		kind = self.evalValues[0].Kind
		valRes = self.ToString(self.evalValues[0])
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

	self.evalState = 0
	return kind, valRes
}
