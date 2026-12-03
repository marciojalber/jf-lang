package parse

import (
	"fmt"
	"strconv"

	"github.com/marciojalber/dml4/src/lexer"
)

func (self *Parser) evalExprStateIndex(tk lexer.Token) bool {
	lastValue := len(self.evalValues) - 1

	switch tk.Kind {
	case lexer.T_IDENT:
		self.evalState = EvalStateValue

		if self.evalValues[lastValue].Kind != lexer.T_VAL_MAP {
			self.addError("Trying to access key from non map value")
			return false
		}

		val, ok := self.storeMap[self.evalValues[lastValue].Pos][tk.Val]
		nextTk := self.getNextToken()
		if nextTk.Kind == lexer.T_QUESTION {
			self.cursor++
			idx := uint32(len(self.storeBytes))
			var val byte
			if ok {
				val = 1
			}
			self.storeBytes = append(self.storeBytes, val)
			self.evalValues[lastValue] = Value{
				Kind: lexer.T_VAL_BOOL,
				Pos:  idx,
			}
			return false
		}

		if !ok {
			self.addError("Trying to access inexistent key [" + tk.Val + "] from map value")
			return false
		}

		self.evalValues[lastValue] = val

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
			return false
		}

		// @revise Supposed val limited at int
		valIdx, _ := strconv.Atoi(tk.Val)
		var len_list int
		switch self.evalValues[lastValue].Kind {
		case lexer.T_VAL_LIST_BOOL:
			len_list = len(self.storeListBytes[self.evalValues[lastValue].Pos])
		case lexer.T_VAL_LIST_STR:
			len_list = len(self.storeListStr[self.evalValues[lastValue].Pos])
		case lexer.T_VAL_LIST_INT:
			len_list = len(self.storeListInt[self.evalValues[lastValue].Pos])
		case lexer.T_VAL_LIST_FLOAT:
			len_list = len(self.storeListFloat[self.evalValues[lastValue].Pos])
		}

		var err string
		var hasErr bool

		if valIdx >= len_list {
			hasErr = true
			err = "Trying to access index out of range [%d of %d]"
		}

		if valIdx < 0 {
			if len_list+valIdx < 0 {
				hasErr = true
				err = "Trying to access reversed index out of range [%d of %d]"
			} else {
				valIdx = len_list + valIdx
			}
		}

		if hasErr {
			nextTk := self.getNextToken()
			if nextTk.Kind == lexer.T_QUESTION {
				self.cursor++
				idx := uint32(len(self.storeBytes))
				var val byte
				if !hasErr {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				self.evalValues[lastValue] = Value{
					Kind: lexer.T_VAL_BOOL,
					Pos:  idx,
				}
				return false
			}

			err = fmt.Sprintf(err, valIdx, len_list-1)
			self.addError(err)
			self.evalState = EvalStateValue
			return false
		}

		switch self.evalValues[lastValue].Kind {

		case lexer.T_VAL_LIST_BOOL:
			idx := uint32(len(self.storeBytes))
			self.storeBytes = append(self.storeBytes, self.storeListBytes[self.evalValues[lastValue].Pos][valIdx])
			self.evalValues[lastValue] = Value{
				Kind: lexer.T_VAL_BOOL,
				Pos:  idx,
			}

		case lexer.T_VAL_LIST_STR:
			idx := uint32(len(self.storeStr))
			self.storeStr = append(self.storeStr, self.storeListStr[self.evalValues[lastValue].Pos][valIdx])
			self.evalValues[lastValue] = Value{
				Kind: lexer.T_VAL_STR,
				Pos:  idx,
			}

		case lexer.T_VAL_LIST_INT:
			idx := uint32(len(self.storeInt))
			self.storeInt = append(self.storeInt, self.storeListInt[self.evalValues[lastValue].Pos][valIdx])
			self.evalValues[lastValue] = Value{
				Kind: lexer.T_VAL_INT,
				Pos:  idx,
			}

		case lexer.T_VAL_LIST_FLOAT:
			idx := uint32(len(self.storeFloat))
			self.storeFloat = append(self.storeFloat, self.storeListFloat[self.evalValues[lastValue].Pos][valIdx])
			self.evalValues[lastValue] = Value{
				Kind: lexer.T_VAL_INT,
				Pos:  idx,
			}
		}
		self.evalState = EvalStateValue

	case lexer.T_CLOSE_PAREN:
		self.expected("value index")
		if self.evalPreced != 0 {
			self.evalPreced -= evalPrecedAdd
			self.evalState = EvalStateValue
		} else {
			return true
		}

	default:
		// @todo error
	}

	return false
}
