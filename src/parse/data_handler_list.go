package parse

import (
	"github.com/marciojalber/dml4/src/lexer"
)

type DataHandlerGetList struct {
	StateHandlerBasic
	state    uint8
	hasValue bool
}

func (self *DataHandlerGetList) parse() {
	tk := self.parser.getToken()

	if self.state == 0 {
		if tk.Kind == lexer.T_EOL {
			return
		}

		self.state = 1

		switch tk.Kind {
		case lexer.T_CLOSE_BRACKET:
			if self.hasValue {
				self.parser.addIR("list-end")
			} else {
				tot_tks := len(self.parser.irs)
				self.parser.irs[tot_tks-1] = "list-empty"
			}

			self.parser.subHandler()

		case lexer.T_OPEN_CURLY,
			lexer.T_OPEN_BRACKET,
			lexer.T_VAL_BOOL,
			lexer.T_VAL_FLOAT,
			lexer.T_VAL_INT,
			lexer.T_VAL_NIL,
			lexer.T_VAL_STR:

			if self.hasValue {
				self.parser.addIR("items-sep")
			}
			self.hasValue = true

			self.parser.addHandler(&DataHandlerValue{})
			self.parser.getHandler().parse()

		default:
			self.expected("some value or ]")
		}
		return
	}

	self.state = 0
	switch tk.Kind {
	case lexer.T_CLOSE_BRACKET:
		self.parser.addIR("list-end")
		self.parser.subHandler()

	case lexer.T_EOL,
		lexer.T_SEP:

	default:
		self.expected(", or ]")
	}
}
