package parse

import (
	"fmt"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

type DataHandlerValue struct {
	StateHandlerBasic
}

func (self *DataHandlerValue) parse() {
	tk := self.parser.getToken()

	switch tk.Kind {
	case lexer.T_OPEN_CURLY:
		self.parser.addIR("obj-ini")
		self.parser.changeHandler(&DataHandlerGetObject{})

	case lexer.T_OPEN_BRACKET:
		self.parser.addIR("list-ini")
		self.parser.changeHandler(&DataHandlerGetList{})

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

		self.parser.addIR(ir)
		self.parser.subHandler()
	}
}
