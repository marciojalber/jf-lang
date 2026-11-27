package parse

import (
	"encoding/binary"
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
		} else {
			switch values[last_op].Kind {

			case lexer.T_VAL_STR:
				switch curOp.Kind {
				case lexer.T_PLUS:
					values[last_op].ValStr += values[tot_ops].ValStr
				case lexer.T_MINUS:
					values[last_op].ValStr = strings.ReplaceAll(values[last_op].ValStr, values[tot_ops].ValStr, "")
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
				val2 := binary.LittleEndian.Uint64(values[tot_ops].ValBytes[:])
				val1 := binary.LittleEndian.Uint64(values[last_op].ValBytes[:])
				switch curOp.Kind {
				case lexer.T_PLUS:
					val1 += val2
				case lexer.T_MINUS:
					val1 -= val2
				case lexer.T_MUL:
					val1 *= val2
				case lexer.T_DIV:
					val1 /= val2
				case lexer.T_REMIND:
					val1 %= val2
				case lexer.T_POW:
					val1 = uint64(math.Pow(float64(val1), float64(val2)))
				}
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], val1)
				values[last_op].ValBytes = b

			case lexer.T_VAL_FLOAT:
				val2 := math.Float64frombits(binary.LittleEndian.Uint64(values[tot_ops].ValBytes[:]))
				val1 := math.Float64frombits(binary.LittleEndian.Uint64(values[last_op].ValBytes[:]))
				switch curOp.Kind {
				case lexer.T_PLUS:
					val1 += val2
				case lexer.T_MINUS:
					val1 -= val2
				case lexer.T_MUL:
					val1 *= val2
				case lexer.T_DIV:
					val1 /= val2
				case lexer.T_REMIND:
					val1 = math.Mod(val1, val2)
				case lexer.T_POW:
					val1 = math.Pow(val1, val2)
				}
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], math.Float64bits(val1))
				values[last_op].ValBytes = b

			default:
				values[last_op] = values[tot_ops]
			}
		}

		values = values[:tot_ops]
	}

	return values, ops
}
