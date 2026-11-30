package parse

import (
	"math"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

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
			values[last_op] = values[tot_ops]
			values = values[:tot_ops]
			continue
		}

		pos1 := values[last_op].Pos
		pos2 := values[tot_ops].Pos

		switch values[last_op].Kind {
		case lexer.T_VAL_NIL:
			values[last_op] = values[tot_ops]

		case lexer.T_VAL_BOOL:
			values[last_op] = values[tot_ops]

		case lexer.T_VAL_STR:
			idx := uint32(len(self.stockStr))

			switch curOp.Kind {
			case lexer.T_PLUS:
				self.stockStr = append(self.stockStr, self.stockStr[pos1]+self.stockStr[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idx}

			case lexer.T_MINUS:
				idx := uint32(len(self.stockStr))
				self.stockStr = append(self.stockStr, strings.ReplaceAll(self.stockStr[pos1], self.stockStr[pos2], ""))
				values[last_op] = Value{Kind: lexer.T_VAL_STR, Pos: idx}

			case lexer.T_MUL:
				// err

			case lexer.T_DIV:
				// err

			case lexer.T_REMIND:
				// err

			case lexer.T_POW:
				// err
			}

		case lexer.T_VAL_INT:
			idx := uint32(len(self.stockInt))
			switch curOp.Kind {
			case lexer.T_PLUS:
				self.stockInt = append(self.stockInt, self.stockInt[pos1]+self.stockInt[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
			case lexer.T_MINUS:
				self.stockInt = append(self.stockInt, self.stockInt[pos1]-self.stockInt[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
			case lexer.T_MUL:
				self.stockInt = append(self.stockInt, self.stockInt[pos1]*self.stockInt[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
			case lexer.T_DIV:
				idx = uint32(len(self.stockFloat))
				self.stockFloat = append(self.stockFloat, float64(self.stockInt[pos1])/float64(self.stockInt[pos2]))
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
			case lexer.T_REMIND:
				self.stockInt = append(self.stockInt, self.stockInt[pos1]%self.stockInt[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
			case lexer.T_POW:
				self.stockInt = append(self.stockInt, int64(math.Pow(float64(self.stockInt[pos1]), float64(self.stockInt[pos2]))))
				values[last_op] = Value{Kind: lexer.T_VAL_INT, Pos: idx}
			}

		case lexer.T_VAL_FLOAT:
			idx := uint32(len(self.stockFloat))
			switch curOp.Kind {
			case lexer.T_PLUS:
				self.stockFloat = append(self.stockFloat, self.stockFloat[pos1]+self.stockFloat[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}
			case lexer.T_MINUS:
				self.stockFloat = append(self.stockFloat, self.stockFloat[pos1]-self.stockFloat[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}
			case lexer.T_MUL:
				self.stockFloat = append(self.stockFloat, self.stockFloat[pos1]*self.stockFloat[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}
			case lexer.T_DIV:
				self.stockFloat = append(self.stockFloat, self.stockFloat[pos1]/self.stockFloat[pos2])
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}
			case lexer.T_REMIND:
				self.stockFloat = append(self.stockFloat, math.Mod(self.stockFloat[pos1], self.stockFloat[pos2]))
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}
			case lexer.T_POW:
				self.stockFloat = append(self.stockFloat, math.Pow(self.stockFloat[pos1], self.stockFloat[pos2]))
				values[last_op] = Value{Kind: lexer.T_VAL_FLOAT, Pos: idx}
			}

		case lexer.T_VAL_LIST:
			values[last_op] = values[tot_ops]

		case lexer.T_VAL_LIST_BOOL:
			values[last_op] = values[tot_ops]

		case lexer.T_VAL_LIST_STR:
			values[last_op] = values[tot_ops]

		case lexer.T_VAL_LIST_INT:
			values[last_op] = values[tot_ops]

		case lexer.T_VAL_LIST_FLOAT:
			values[last_op] = values[tot_ops]

		case lexer.T_VAL_MAP:
			values[last_op] = values[tot_ops]
		}

		values = values[:tot_ops]
	}

	return values, ops
}
