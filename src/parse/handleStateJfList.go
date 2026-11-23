package parse

import "github.com/marciojalber/dml4/src/lexer"

type StateJfListInstance struct {
	state    uint8
	hasValue bool
}

type handlerStateJfList struct {
	sListStack []StateJfListInstance
	sListLen   int
}

func (self *Parser) changeStateJfList() {
	self.sListStack = append(self.sListStack, StateJfListInstance{})
	self.sListLen++
	self.changeState(StateJfList)
}

func (self *Parser) handleStateJfList(tk lexer.Token) {
	if self.sListStack[self.sListLen-1].state == 0 {
		if tk.Kind == lexer.T_EOL {
			return
		}

		self.sListStack[self.sListLen-1].state = 1

		switch tk.Kind {
		case lexer.T_CLOSE_BRACKET:
			if self.sListStack[self.sListLen-1].hasValue {
				self.addIR("list-end")
			} else {
				tot_tks := len(self.irs)
				self.irs[tot_tks-1] = "list-empty"
			}

			self.sListLen--
			self.sListStack = self.sListStack[:self.sListLen]
			self.shiftState()

		case lexer.T_OPEN_CURLY,
			lexer.T_OPEN_BRACKET,
			lexer.T_VAL_NIL,
			lexer.T_VAL_BOOL,
			lexer.T_VAL_STR,
			lexer.T_VAL_INT,
			lexer.T_VAL_FLOAT,
			lexer.T_OPEN_PAREN:

			if self.sListStack[self.sListLen-1].hasValue {
				self.addIR("items-sep")
			}
			self.sListStack[self.sListLen-1].hasValue = true

			self.addState(StateJfVal)
			self.handleStateJfVal(tk)

		default:
			self.expected("some value or ]")
		}
		return
	}

	self.sListStack[self.sListLen-1].state = 0
	switch tk.Kind {
	case lexer.T_CLOSE_BRACKET:
		self.addIR("list-end")
		self.sListLen--
		self.sListStack = self.sListStack[:self.sListLen]
		self.shiftState()

	case lexer.T_EOL,
		lexer.T_SEP:

	default:
		self.expected(", or ]")
	}
}
