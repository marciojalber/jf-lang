package parse

import "github.com/marciojalber/dml4/src/lexer"

type DataHandlerGetObject struct {
	StateHandlerBasic
	state    uint8
	hasValue bool
}

func (self *DataHandlerGetObject) parse() {
	tk := self.parser.getToken()

	switch self.state {

	// Object initialized
	case 0:
		if tk.Kind == lexer.T_EOL {
			return
		}

		self.state = 1

		switch tk.Kind {
		case lexer.T_CLOSE_CURLY:
			if self.hasValue {
				self.parser.addIR("obj-end")
			} else {
				tot_tks := len(self.parser.irs)
				self.parser.irs[tot_tks-1] = "obj-empty"
			}
			self.parser.subHandler()

		case lexer.T_IDENT:
			if self.hasValue {
				self.parser.addIR("items-sep")
			}
			self.hasValue = true

			self.parser.addIR("obj-prop " + tk.Val)

		default:
			self.expected("some prop name or }")
		}
		return

	// Prop added
	case 1:
		self.state = 2

		switch tk.Kind {
		case lexer.T_OPEN_CURLY,
			lexer.T_OPEN_BRACKET,
			lexer.T_VAL_BOOL,
			lexer.T_VAL_FLOAT,
			lexer.T_VAL_INT,
			lexer.T_VAL_NIL,
			lexer.T_VAL_STR:

			self.parser.addHandler(&DataHandlerValue{})
			self.parser.getHandler().parse()

		default:
			self.expected("some value")
		}

	// Value added
	case 2:
		self.state = 0

		switch tk.Kind {
		case lexer.T_CLOSE_CURLY:
			self.parser.addIR("obj-end")
			self.parser.subHandler()

		case lexer.T_EOL,
			lexer.T_SEP:

		default:
			self.expected(", or }")
		}
	}
}
