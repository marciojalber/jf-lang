package parse

import (
	"fmt"
	"strconv"

	"github.com/marciojalber/dml4/src/basegen"
	"github.com/marciojalber/dml4/src/lexer"
)

func (self *Parser) handleConst() {
	name := self.consume()
	val := self.consume()

	switch val.Kind {

	case lexer.T_VAL_BOOL:
		if val.Val == "true" {
			self.Consts[name.Val] = basegen.Value{
				Kind: lexer.T_VAL_BOOL,
				Int:  1,
			}
		} else {
			self.Consts[name.Val] = basegen.Value{
				Kind: lexer.T_VAL_BOOL,
				Int:  0,
			}
		}

	case lexer.T_VAL_INT:
		val_int, _ := strconv.Atoi(val.Val)
		self.Consts[name.Val] = basegen.Value{
			Kind: lexer.T_VAL_INT,
			Int:  int64(val_int),
		}

	case lexer.T_VAL_FLOAT:
		val_float, _ := strconv.ParseFloat(val.Val, 64)
		self.Consts[name.Val] = basegen.Value{
			Kind:  lexer.T_VAL_FLOAT,
			Float: float64(val_float),
		}

	case lexer.T_VAL_STR:
		self.Consts[name.Val] = basegen.Value{
			Kind: lexer.T_VAL_STR,
			Str:  val.Val,
		}

	default:
		msg := fmt.Sprintf("Type '%s' don't supported for consts.", val.Val)
		self.addError(msg, val.Lin, val.Col)
	}
}
