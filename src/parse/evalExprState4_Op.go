package parse

import (
	"fmt"

	"github.com/marciojalber/dml4/src/lexer"
)

func (self *Parser) evalExprStateOp(tk lexer.Token) bool {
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
		self.evalState = EvalStateValue
		curValue, ok := self.values[tk.Val]
		if ok {
			self.evalValues = append(self.evalValues, curValue)
		} else {
			msg := "Value [%s] was not set"
			msg = fmt.Sprintf(msg, tk.Val)
			self.addError(msg)
			self.evalValues = append(self.evalValues, Value{
				Kind: lexer.T_VAL_NIL,
			})
		}

	case lexer.T_CLOSE_PAREN:
		return true

	default:
		self.expected("some value")
	}

	return false
}
