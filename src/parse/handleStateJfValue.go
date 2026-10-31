package parse

import (
	"fmt"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

func (self *Parser) handleStateJfValue(tk lexer.Token) {
	switch tk.Kind {
	case lexer.T_OPEN_CURLY:
		self.addIR("obj-ini")
		self.changeStateJfObject()

	case lexer.T_OPEN_BRACKET:
		self.addIR("list-ini")
		self.changeStateJfList()

	case lexer.T_VAL_BOOL,
		lexer.T_VAL_FLOAT,
		lexer.T_VAL_INT,
		lexer.T_VAL_NIL,
		lexer.T_VAL_STR:

		ir := "val-push "
		switch tk.Kind {
		case lexer.T_VAL_STR:
			ir += tk.Kind.GetValName() + " " + strings.Trim(fmt.Sprint([]byte(tk.Val)), "[]")
		case lexer.T_VAL_NIL:
			ir += "nil"
		default:
			ir += "num " + tk.Val
		}

		self.addIR(ir)
		self.shiftState()
	}
}
