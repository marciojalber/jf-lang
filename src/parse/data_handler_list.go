package parse

import (
	"fmt"
	"strings"

	"github.com/marciojalber/dml4/src/lexer"
)

type DataHandlerGetList struct {
	StateHandlerBasic
	state uint8
}

func (self *DataHandlerGetList) parse() {
	tk := self.parser.getToken()

	if self.state == 2 {
		// Value or ]
		self.state = 0
		return
	}

	if self.state == 1 {
		// , or ]
		self.state++
		return
	}

	self.state++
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
