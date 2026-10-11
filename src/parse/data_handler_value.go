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
		self.parser.changeHandler(&DataHandlerGetObject{})

	case lexer.T_OPEN_BRACKET:
		self.parser.changeHandler(&DataHandlerGetList{})

	case lexer.T_VAL_BOOL,
		lexer.T_VAL_FLOAT,
		lexer.T_VAL_INT,
		lexer.T_VAL_NIL,
		lexer.T_VAL_STR:
		if tk.Kind == lexer.T_VAL_STR {
			ir := "push " + tk.Kind.StrCod() + " "
			self.parser.addIR(ir + strings.Trim(fmt.Sprint([]byte(tk.Val)), "[]"))
			self.parser.subHandler()
			return
		}

		self.parser.addIR("push " + tk.Kind.StrCod() + " " + tk.Val)
		self.parser.subHandler()
	}
}
