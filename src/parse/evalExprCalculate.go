package parse

import (
	"fmt"
	"math"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

// @todo !
// @todo == != < <= > >=
func (self *Parser) evaluateExprCalculate(preced uint8, values []Value, ops []Operator) ([]Value, []Operator) {
	for {
		tot_ops := len(ops)
		if tot_ops == 0 {
			break
		}

		last_op := tot_ops - 1
		curOp := ops[last_op]
		if curOp.Preced < preced {
			break
		}

		ops = ops[:last_op]

		if values[last_op].Kind != values[tot_ops].Kind {
			msg := "Don't allowed operation between [%s] and [%s]"
			msg = fmt.Sprintf(msg, values[last_op].Kind.GetValName(), values[tot_ops].Kind.GetValName())
			self.addError(msg)
			values[last_op] = values[tot_ops]
			values = values[:tot_ops]
			continue
		}

		pos1 := values[last_op].Pos
		pos2 := values[tot_ops].Pos

		switch values[last_op].Kind {
		case lexer.T_VAL_NIL:
			idxBool := uint32(len(self.storeBytes))
			switch curOp.Kind {

			case lexer.T_EQUAL:
				self.storeBytes = append(self.storeBytes, 1)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF,
				lexer.T_LESS,
				lexer.T_LESS_EQ,
				lexer.T_GRT,
				lexer.T_GRT_EQ:
				self.storeBytes = append(self.storeBytes, 1)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_PLUS:
				self.addError("It is not allowed to sum nil values")

			case lexer.T_MINUS:
				self.addError("It is not allowed to subtract nil values")

			case lexer.T_MUL:
				self.addError("It is not allowed to multiple nil values")

			case lexer.T_DIV:
				self.addError("It is not allowed to divide nil values")

			case lexer.T_REMIND:
				self.addError("It is not allowed to get reminder from nil values")

			case lexer.T_POW:
				self.addError("It is not allowed to get pow between nil values")
			}

		case lexer.T_VAL_BOOL:
			idxBool := uint32(len(self.storeBytes))

			switch curOp.Kind {
			case lexer.T_EQUAL:
				var val byte
				if self.storeBytes[pos1] == self.storeBytes[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF:
				var val byte
				if self.storeBytes[pos1] != self.storeBytes[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS:
				var val byte
				if self.storeBytes[pos1] == 0 && self.storeBytes[pos2] == 1 {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS_EQ:
				var val byte
				if self.storeBytes[pos1] == 0 || self.storeBytes[pos1] == self.storeBytes[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_GRT:
				var val byte
				if self.storeBytes[pos1] == 1 || self.storeBytes[pos2] == 0 {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_GRT_EQ:
				var val byte
				if self.storeBytes[pos1] == 1 || self.storeBytes[pos1] == self.storeBytes[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_PLUS:
				self.addError("It is not allowed to sum bool values")

			case lexer.T_MINUS:
				self.addError("It is not allowed to subtract bool values")

			case lexer.T_MUL:
				self.addError("It is not allowed to multiple bool values")

			case lexer.T_DIV:
				self.addError("It is not allowed to divide bool values")

			case lexer.T_REMIND:
				self.addError("It is not allowed to get reminder from bool values")

			case lexer.T_POW:
				self.addError("It is not allowed to get pow between bool values")
			}

		case lexer.T_VAL_STR:
			idxBool := uint32(len(self.storeBytes))
			idx := uint32(len(self.storeStr))

			switch curOp.Kind {
			case lexer.T_EQUAL:
				var val byte
				if self.storeStr[pos1] == self.storeStr[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF:
				var val byte
				if self.storeStr[pos1] != self.storeStr[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS:
				var val byte
				if self.storeStr[pos1] < self.storeStr[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS_EQ:
				var val byte
				if self.storeStr[pos1] <= self.storeStr[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_GRT:
				var val byte
				if self.storeStr[pos1] > self.storeStr[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_GRT_EQ:
				var val byte
				if self.storeStr[pos1] >= self.storeStr[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_PLUS:
				self.storeStr = append(self.storeStr, self.storeStr[pos1]+self.storeStr[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idx}

			case lexer.T_MINUS:
				idx := uint32(len(self.storeStr))
				self.storeStr = append(self.storeStr, strings.ReplaceAll(self.storeStr[pos1], self.storeStr[pos2], ""))
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idx}

			case lexer.T_MUL:
				self.addError("It is not allowed to multiple string values")

			case lexer.T_DIV:
				self.addError("It is not allowed to divide string values")

			case lexer.T_REMIND:
				self.addError("It is not allowed to get reminder from string values")

			case lexer.T_POW:
				self.addError("It is not allowed to get pow between string values")
			}

		case lexer.T_VAL_INT:
			idxBool := uint32(len(self.storeBytes))
			idx := uint32(len(self.storeInt))

			switch curOp.Kind {
			case lexer.T_EQUAL:
				var val byte
				if self.storeInt[pos1] == self.storeInt[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF:
				var val byte
				if self.storeInt[pos1] != self.storeInt[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS:
				var val byte
				if self.storeInt[pos1] < self.storeInt[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS_EQ:
				var val byte
				if self.storeInt[pos1] <= self.storeInt[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_GRT:
				var val byte
				if self.storeInt[pos1] > self.storeInt[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_GRT_EQ:
				var val byte
				if self.storeInt[pos1] >= self.storeInt[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_PLUS:
				self.storeInt = append(self.storeInt, self.storeInt[pos1]+self.storeInt[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

			case lexer.T_MINUS:
				self.storeInt = append(self.storeInt, self.storeInt[pos1]-self.storeInt[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

			case lexer.T_MUL:
				self.storeInt = append(self.storeInt, self.storeInt[pos1]*self.storeInt[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

			case lexer.T_DIV:
				idx = uint32(len(self.storeFloat))
				self.storeFloat = append(self.storeFloat, float64(self.storeInt[pos1])/float64(self.storeInt[pos2]))
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

			case lexer.T_REMIND:
				self.storeInt = append(self.storeInt, self.storeInt[pos1]%self.storeInt[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}

			case lexer.T_POW:
				self.storeInt = append(self.storeInt, int64(math.Pow(float64(self.storeInt[pos1]), float64(self.storeInt[pos2]))))
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
			}

		case lexer.T_VAL_FLOAT:
			idxBool := uint32(len(self.storeBytes))
			idx := uint32(len(self.storeFloat))

			switch curOp.Kind {
			case lexer.T_EQUAL:
				var val byte
				if self.storeFloat[pos1] == self.storeFloat[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF:
				var val byte
				if self.storeFloat[pos1] != self.storeFloat[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS:
				var val byte
				if self.storeFloat[pos1] < self.storeFloat[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS_EQ:
				var val byte
				if self.storeFloat[pos1] <= self.storeFloat[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_GRT:
				var val byte
				if self.storeFloat[pos1] > self.storeFloat[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_GRT_EQ:
				var val byte
				if self.storeFloat[pos1] >= self.storeFloat[pos2] {
					val = 1
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_PLUS:
				self.storeFloat = append(self.storeFloat, self.storeFloat[pos1]+self.storeFloat[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}

			case lexer.T_MINUS:
				self.storeFloat = append(self.storeFloat, self.storeFloat[pos1]-self.storeFloat[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}

			case lexer.T_MUL:
				self.storeFloat = append(self.storeFloat, self.storeFloat[pos1]*self.storeFloat[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}

			case lexer.T_DIV:
				self.storeFloat = append(self.storeFloat, self.storeFloat[pos1]/self.storeFloat[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}

			case lexer.T_REMIND:
				self.storeFloat = append(self.storeFloat, math.Mod(self.storeFloat[pos1], self.storeFloat[pos2]))
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}

			case lexer.T_POW:
				self.storeFloat = append(self.storeFloat, math.Pow(self.storeFloat[pos1], self.storeFloat[pos2]))
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}
			}

		case lexer.T_VAL_LIST:
			idxBool := uint32(len(self.storeBytes))
			values[last_op] = values[tot_ops]

			switch curOp.Kind {
			case lexer.T_EQUAL:
				self.storeBytes = append(self.storeBytes, 1)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF:
				self.storeBytes = append(self.storeBytes, 0)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS,
				lexer.T_LESS_EQ,
				lexer.T_GRT,
				lexer.T_GRT_EQ:
				self.addError("This kind of comparasion is not allowed between lists")

			case lexer.T_PLUS:
				self.addError("It is not allowed to sum lists")

			case lexer.T_MINUS:
				self.addError("It is not allowed to subtract lists")

			case lexer.T_MUL:
				self.addError("It is not allowed to multiple lists")

			case lexer.T_DIV:
				self.addError("It is not allowed to divide lists")

			case lexer.T_REMIND:
				self.addError("It is not allowed to get reminder between list values")

			case lexer.T_POW:
				self.addError("It is not allowed to get pow between list values")
			}

		case lexer.T_VAL_LIST_BOOL:
			idxBool := uint32(len(self.storeBytes))

			switch curOp.Kind {
			case lexer.T_EQUAL:
				var val byte = 1
				if len(self.storeListBytes[pos1]) != len(self.storeListBytes[pos2]) {
					val = 0
				} else {
					for idx := range self.storeListBytes[pos1] {
						if self.storeListBytes[pos1][idx] != self.storeListBytes[pos2][idx] {
							val = 0
							break
						}
					}
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF:
				var val byte = 0
				if len(self.storeListBytes[pos1]) != len(self.storeListBytes[pos2]) {
					val = 1
				} else {
					for idx := range self.storeListBytes[pos1] {
						if self.storeListBytes[pos1][idx] != self.storeListBytes[pos2][idx] {
							val = 1
							break
						}
					}
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS,
				lexer.T_LESS_EQ,
				lexer.T_GRT,
				lexer.T_GRT_EQ:
				self.addError("This kind of comparasion is not allowed between lists")

			case lexer.T_PLUS:
				self.addError("It is not allowed to sum lists")

			case lexer.T_MINUS:
				self.addError("It is not allowed to subtract lists")

			case lexer.T_MUL:
				self.addError("It is not allowed to multiple lists")

			case lexer.T_DIV:
				self.addError("It is not allowed to divide lists")

			case lexer.T_REMIND:
				self.addError("It is not allowed to get reminder between list values")

			case lexer.T_POW:
				self.addError("It is not allowed to get pow between list values")
			}

		case lexer.T_VAL_LIST_STR:
			idxBool := uint32(len(self.storeBytes))

			switch curOp.Kind {
			case lexer.T_EQUAL:
				var val byte = 1
				if len(self.storeListStr[pos1]) != len(self.storeListStr[pos2]) {
					val = 0
				} else {
					for idx := range self.storeListStr[pos1] {
						if self.storeListStr[pos1][idx] != self.storeListStr[pos2][idx] {
							val = 0
							break
						}
					}
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF:
				var val byte = 0
				if len(self.storeListStr[pos1]) != len(self.storeListStr[pos2]) {
					val = 1
				} else {
					for idx := range self.storeListStr[pos1] {
						if self.storeListStr[pos1][idx] != self.storeListStr[pos2][idx] {
							val = 1
							break
						}
					}
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS,
				lexer.T_LESS_EQ,
				lexer.T_GRT,
				lexer.T_GRT_EQ:
				self.addError("This kind of comparasion is not allowed between lists")

			case lexer.T_PLUS:
				self.addError("It is not allowed to sum lists")

			case lexer.T_MINUS:
				self.addError("It is not allowed to subtract lists")

			case lexer.T_MUL:
				self.addError("It is not allowed to multiple lists")

			case lexer.T_DIV:
				self.addError("It is not allowed to divide lists")

			case lexer.T_REMIND:
				self.addError("It is not allowed to get reminder between list values")

			case lexer.T_POW:
				self.addError("It is not allowed to get pow between list values")
			}

		case lexer.T_VAL_LIST_INT:
			idxBool := uint32(len(self.storeBytes))

			switch curOp.Kind {
			case lexer.T_EQUAL:
				var val byte = 1
				if len(self.storeListInt[pos1]) != len(self.storeListInt[pos2]) {
					val = 0
				} else {
					for idx := range self.storeListInt[pos1] {
						if self.storeListInt[pos1][idx] != self.storeListInt[pos2][idx] {
							val = 0
							break
						}
					}
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF:
				var val byte = 0
				if len(self.storeListInt[pos1]) != len(self.storeListInt[pos2]) {
					val = 1
				} else {
					for idx := range self.storeListInt[pos1] {
						if self.storeListInt[pos1][idx] != self.storeListInt[pos2][idx] {
							val = 1
							break
						}
					}
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS,
				lexer.T_LESS_EQ,
				lexer.T_GRT,
				lexer.T_GRT_EQ:
				self.addError("This kind of comparasion is not allowed between lists")

			case lexer.T_PLUS:
				self.addError("It is not allowed to sum lists")

			case lexer.T_MINUS:
				self.addError("It is not allowed to subtract lists")

			case lexer.T_MUL:
				self.addError("It is not allowed to multiple lists")

			case lexer.T_DIV:
				self.addError("It is not allowed to divide lists")

			case lexer.T_REMIND:
				self.addError("It is not allowed to get reminder between list values")

			case lexer.T_POW:
				self.addError("It is not allowed to get pow between list values")
			}

		case lexer.T_VAL_LIST_FLOAT:
			idxBool := uint32(len(self.storeBytes))

			switch curOp.Kind {
			case lexer.T_EQUAL:
				var val byte = 1
				if len(self.storeListFloat[pos1]) != len(self.storeListFloat[pos2]) {
					val = 0
				} else {
					for idx := range self.storeListFloat[pos1] {
						if self.storeListFloat[pos1][idx] != self.storeListFloat[pos2][idx] {
							val = 0
							break
						}
					}
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_DIFF:
				var val byte = 0
				if len(self.storeListFloat[pos1]) != len(self.storeListFloat[pos2]) {
					val = 1
				} else {
					for idx := range self.storeListFloat[pos1] {
						if self.storeListFloat[pos1][idx] != self.storeListFloat[pos2][idx] {
							val = 1
							break
						}
					}
				}
				self.storeBytes = append(self.storeBytes, val)
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}

			case lexer.T_LESS,
				lexer.T_LESS_EQ,
				lexer.T_GRT,
				lexer.T_GRT_EQ:
				self.addError("This kind of comparasion is not allowed between lists")

			case lexer.T_PLUS:
				self.addError("It is not allowed to sum lists")

			case lexer.T_MINUS:
				self.addError("It is not allowed to subtract lists")

			case lexer.T_MUL:
				self.addError("It is not allowed to multiple lists")

			case lexer.T_DIV:
				self.addError("It is not allowed to divide lists")

			case lexer.T_REMIND:
				self.addError("It is not allowed to get reminder between list values")

			case lexer.T_POW:
				self.addError("It is not allowed to get pow between list values")
			}

		case lexer.T_VAL_MAP:
			// idxBool := uint32(len(self.storeBytes))

			switch curOp.Kind {
			case lexer.T_EQUAL:
				/*
					var val byte = 1
					if len(self.storeListBytes[pos1]) != len(self.storeListBytes[pos2]) {
						val = 0
					} else {
						for idx := range self.storeListBytes[pos1] {
							if self.storeListBytes[pos1][idx] != self.storeListBytes[pos2][idx] {
								val = 0
								break
							}
						}
					}
					self.storeBytes = append(self.storeBytes, val)
					values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}
				*/

			case lexer.T_DIFF:
				/*
					var val byte = 0
					if len(self.storeListBytes[pos1]) != len(self.storeListBytes[pos2]) {
						val = 1
					} else {
						for idx := range self.storeListBytes[pos1] {
							if self.storeListBytes[pos1][idx] != self.storeListBytes[pos2][idx] {
								val = 1
								break
							}
						}
					}
					self.storeBytes = append(self.storeBytes, val)
					values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idxBool}
				*/

			case lexer.T_LESS,
				lexer.T_LESS_EQ,
				lexer.T_GRT,
				lexer.T_GRT_EQ:
				self.addError("This kind of comparasion is not allowed between map")

			case lexer.T_PLUS:
				self.addError("It is not allowed to sum map")

			case lexer.T_MINUS:
				self.addError("It is not allowed to subtract map")

			case lexer.T_MUL:
				self.addError("It is not allowed to multiple map")

			case lexer.T_DIV:
				self.addError("It is not allowed to divide map")

			case lexer.T_REMIND:
				self.addError("It is not allowed to get reminder between map values")

			case lexer.T_POW:
				self.addError("It is not allowed to get pow between map values")
			}
		}

		values = values[:tot_ops]
	}

	return values, ops
}
