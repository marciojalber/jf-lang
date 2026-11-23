package parse

import (
	"fmt"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

func (self *Parser) handleStateJfVal(tk lexer.Token) {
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
		self.addValIR(tk.Kind, tk.Val)
		self.shiftState()

	case lexer.T_OPEN_PAREN:
		kind, val := self.evaluateExpr()
		self.addValIR(kind, val)
		self.shiftState()
	}
}

func (self *Parser) addValIR(kind lexer.TokenKind, val string) {
	ir := "val-push "
	switch kind {
	case lexer.T_VAL_STR:
		ir += kind.GetValName()
		if val != "" {
			ir += " " + strings.Trim(fmt.Sprint([]byte(val)), "[]")
		}
	case lexer.T_VAL_NIL:
		ir += "nil"
	default:
		ir += val
	}

	self.addIR(ir)
}
